package auth

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"golang.org/x/crypto/bcrypt"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/do"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/entity"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/audit"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/policy"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/reqctx"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/token"
)

const (
	bcryptCost       = 12
	loginMaxFailures = 5
	loginWindow      = 15 * time.Minute
)

type Service struct {
	tokens  *token.Service
	policy  *policy.Service
	audit   *audit.Service
	limiter *limiter
}

type LoginResult struct {
	Pair *token.Pair
	User *entity.SysUser
}

func New(tokens *token.Service, policyService *policy.Service, auditService *audit.Service) *Service {
	return &Service{
		tokens:  tokens,
		policy:  policyService,
		audit:   auditService,
		limiter: newLimiter(),
	}
}

func (s *Service) Login(ctx context.Context, username, password, deviceName string) (*LoginResult, error) {
	ip, userAgent := requestMeta(ctx)
	limitKey := ip + ":" + strings.ToLower(username)
	if !s.limiter.Allow(limitKey, loginMaxFailures, loginWindow) {
		return nil, gerror.NewCode(consts.CodeRateLimited)
	}

	var user entity.SysUser
	if err := dao.SysUser.Ctx(ctx).
		Where(dao.SysUser.Columns().Username, username).
		Scan(&user); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, gerror.NewCode(consts.CodeDatabaseError, "读取用户失败")
	}
	if user.Id == 0 {
		s.limiter.Record(limitKey)
		s.recordFailure(ctx, 0, username, "user not found")
		return nil, gerror.NewCode(consts.CodeInvalidCredentials)
	}
	if user.LockedUntil != nil && user.LockedUntil.After(gtime.Now().UTC()) {
		s.recordFailure(ctx, user.Id, user.Username, "account locked")
		return nil, gerror.NewCode(consts.CodeAccountLocked)
	}
	// LockedUntil may keep a past timestamp when the account is not locked, so
	// only treat it as an expired lock when the failure count reached the
	// threshold. Resetting on every non-nil value would prevent lockout.
	if user.LockedUntil != nil && user.FailedLoginCount >= loginMaxFailures {
		user.FailedLoginCount = 0
	}
	if user.Status != 1 {
		s.recordFailure(ctx, user.Id, user.Username, "account disabled")
		return nil, gerror.NewCode(consts.CodeAccountDisabled)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		next := user.FailedLoginCount + 1
		lockedUntil := gtime.NewFromTime(time.Now().UTC().Add(-time.Minute))
		if next >= loginMaxFailures {
			lockedUntil = gtime.NewFromTime(time.Now().UTC().Add(loginWindow))
		}
		_, _ = dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Id, user.Id).Data(do.SysUser{
			FailedLoginCount: next,
			LockedUntil:      lockedUntil,
		}).Update()
		s.limiter.Record(limitKey)
		s.recordFailure(ctx, user.Id, user.Username, "invalid password")
		if next >= loginMaxFailures {
			return nil, gerror.NewCode(consts.CodeAccountLocked)
		}
		return nil, gerror.NewCode(consts.CodeInvalidCredentials)
	}

	_, _ = dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Id, user.Id).Data(do.SysUser{
		FailedLoginCount: 0,
		LockedUntil:      gtime.NewFromTime(time.Now().UTC().Add(-time.Minute)),
		LastLoginAt:      gtime.Now().UTC(),
	}).Update()
	s.limiter.Reset(limitKey)

	pair, err := s.tokens.Issue(ctx, user.Id, deviceName, ip, userAgent)
	if err != nil {
		return nil, err
	}
	if s.audit != nil {
		_ = s.audit.Record(ctx, audit.Event{
			ActorID:       user.Id,
			ActorUsername: user.Username,
			Action:        "auth.login",
			Result:        "success",
		})
	}
	return &LoginResult{Pair: pair, User: &user}, nil
}

func (s *Service) Refresh(ctx context.Context, refreshToken string) (*token.Pair, *entity.SysUser, error) {
	ip, userAgent := requestMeta(ctx)
	pair, user, err := s.tokens.Refresh(ctx, refreshToken, ip, userAgent)
	if err != nil {
		return nil, nil, err
	}
	return pair, user, nil
}

func (s *Service) Logout(ctx context.Context, user *reqctx.User) error {
	if user == nil {
		return nil
	}
	if err := s.tokens.RevokeAccess(ctx, user.AccessTokenHash); err != nil {
		return err
	}
	if err := s.tokens.RevokeFamily(ctx, user.FamilyID); err != nil {
		return err
	}
	if s.audit != nil {
		_ = s.audit.Record(ctx, audit.Event{
			ActorID:       user.ID,
			ActorUsername: user.Username,
			Action:        "auth.logout",
			Result:        "success",
		})
	}
	return nil
}

func (s *Service) Me(ctx context.Context, userID int64) (*entity.SysUser, []string, []string, error) {
	var user entity.SysUser
	if err := dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Id, userID).Scan(&user); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, nil, nil, err
	}
	if user.Id == 0 {
		return nil, nil, nil, gerror.NewCode(consts.CodeNotFound, "用户不存在")
	}
	roles, err := s.policy.RolesForUser(ctx, userID)
	if err != nil {
		return nil, nil, nil, err
	}
	permissionSet := make(map[string]struct{})
	superAdmin := false
	for _, role := range roles {
		if role == policy.SuperAdminRole {
			superAdmin = true
			continue
		}
		codes, err := s.policy.PermissionsForRole(ctx, role)
		if err != nil {
			return nil, nil, nil, err
		}
		for _, code := range codes {
			permissionSet[code] = struct{}{}
		}
	}
	if superAdmin {
		var codes []string
		if err = dao.SysPermission.Ctx(ctx).Fields(dao.SysPermission.Columns().Code).Scan(&codes); err != nil {
			return nil, nil, nil, err
		}
		for _, code := range codes {
			permissionSet[code] = struct{}{}
		}
	}
	permissions := make([]string, 0, len(permissionSet))
	for code := range permissionSet {
		permissions = append(permissions, code)
	}
	return &user, roles, permissions, nil
}

func (s *Service) ChangePassword(ctx context.Context, user *reqctx.User, oldPassword, newPassword string) error {
	if len([]rune(newPassword)) < 12 {
		return gerror.NewCode(consts.CodeValidationFailed, "新密码至少 12 位")
	}
	var entityUser entity.SysUser
	if err := dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Id, user.ID).Scan(&entityUser); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if entityUser.Id == 0 {
		return gerror.NewCode(consts.CodeNotFound, "用户不存在")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(entityUser.PasswordHash), []byte(oldPassword)); err != nil {
		return gerror.NewCode(consts.CodeInvalidCredentials, "原密码错误")
	}
	hash, err := HashPassword(newPassword)
	if err != nil {
		return err
	}
	if _, err = dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Id, user.ID).Data(do.SysUser{
		PasswordHash:       hash,
		MustChangePassword: 0,
	}).Update(); err != nil {
		return err
	}
	if err = s.tokens.RevokeAllForUser(ctx, user.ID); err != nil {
		return err
	}
	if s.audit != nil {
		_ = s.audit.Record(ctx, audit.Event{
			ActorID:       user.ID,
			ActorUsername: user.Username,
			Action:        "auth.password.change",
			Result:        "success",
		})
	}
	return nil
}

func (s *Service) recordFailure(ctx context.Context, actorID int64, username, reason string) {
	if s.audit == nil {
		return
	}
	_ = s.audit.Record(ctx, audit.Event{
		ActorID:       actorID,
		ActorUsername: username,
		Action:        "auth.login",
		Result:        "failure",
		Detail:        map[string]string{"reason": reason},
	})
}

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return "", gerror.NewCode(consts.CodeInternalError, "密码哈希失败")
	}
	return string(hash), nil
}

func requestMeta(ctx context.Context) (string, string) {
	request := g.RequestFromCtx(ctx)
	if request == nil {
		return "", ""
	}
	return request.GetClientIp(), request.UserAgent()
}

type limiter struct {
	mu       sync.Mutex
	attempts map[string][]time.Time
}

func newLimiter() *limiter {
	return &limiter{attempts: make(map[string][]time.Time)}
}

func (l *limiter) Allow(key string, max int, window time.Duration) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	cutoff := time.Now().Add(-window)
	values := l.attempts[key]
	kept := values[:0]
	for _, value := range values {
		if value.After(cutoff) {
			kept = append(kept, value)
		}
	}
	l.attempts[key] = kept
	return len(kept) < max
}

func (l *limiter) Record(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.attempts[key] = append(l.attempts[key], time.Now())
}

func (l *limiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.attempts, key)
}

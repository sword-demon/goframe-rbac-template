package auth

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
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

	auditActionLogin      = "auth.login"
	auditResultSuccess    = "success"
	auditResultFailure    = "failure"
	reasonInvalidPassword = "invalid password"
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

	var user entity.SysUser
	if err := dao.SysUser.Ctx(ctx).
		Where(dao.SysUser.Columns().Username, username).
		Scan(&user); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, gerror.WrapCode(consts.CodeDatabaseError, err, "读取用户失败")
	}
	if user.Id == 0 {
		if !s.limiter.Allow(limitKey, loginMaxFailures, loginWindow) {
			return nil, gerror.NewCode(consts.CodeRateLimited)
		}
		s.limiter.Record(limitKey)
		s.recordFailure(ctx, 0, username, "user not found")
		return nil, gerror.NewCode(consts.CodeInvalidCredentials)
	}
	if user.LockedUntil != nil && user.LockedUntil.After(gtime.Now().UTC()) {
		s.recordFailure(ctx, user.Id, user.Username, "account locked")
		return nil, gerror.NewCode(consts.CodeAccountLocked)
	}
	if user.LockedUntil != nil && user.FailedLoginCount >= loginMaxFailures {
		user.FailedLoginCount = 0
		s.limiter.Reset(limitKey)
	}
	if user.Status != 1 {
		s.recordFailure(ctx, user.Id, user.Username, "account disabled")
		return nil, gerror.NewCode(consts.CodeAccountDisabled)
	}
	if !s.limiter.Allow(limitKey, loginMaxFailures, loginWindow) {
		return nil, gerror.NewCode(consts.CodeRateLimited)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		locked, failureErr := s.recordPasswordFailure(ctx, user.Id)
		if failureErr != nil {
			return nil, failureErr
		}
		s.limiter.Record(limitKey)
		if locked {
			return nil, gerror.NewCode(consts.CodeAccountLocked)
		}
		return nil, gerror.NewCode(consts.CodeInvalidCredentials)
	}

	if _, err := dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Id, user.Id).Data(do.SysUser{
		FailedLoginCount: 0,
		LockedUntil:      gtime.NewFromTime(time.Now().UTC().Add(-time.Minute)),
		LastLoginAt:      gtime.Now().UTC(),
	}).Update(); err != nil {
		return nil, gerror.WrapCode(consts.CodeDatabaseError, err, "保存登录状态失败")
	}
	s.limiter.Reset(limitKey)

	pair, err := s.tokens.Issue(ctx, user.Id, deviceName, ip, userAgent)
	if err != nil {
		return nil, err
	}
	if s.audit != nil {
		_ = s.audit.Record(ctx, audit.Event{
			ActorID:       user.Id,
			ActorUsername: user.Username,
			Action:        auditActionLogin,
			Result:        auditResultSuccess,
		})
	}
	return &LoginResult{Pair: pair, User: &user}, nil
}

func (s *Service) recordPasswordFailure(ctx context.Context, userID int64) (bool, error) {
	locked := false
	err := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var user entity.SysUser
		if err := tx.Model(dao.SysUser.Table()).Where(dao.SysUser.Columns().Id, userID).LockUpdate().Scan(&user); err != nil {
			return err
		}
		if user.Id == 0 {
			return gerror.NewCode(consts.CodeTokenInvalid)
		}
		if user.LockedUntil != nil && user.LockedUntil.After(gtime.Now().UTC()) {
			locked = true
			return nil
		}
		recent, err := recentInvalidPasswordFailures(ctx, tx, userID)
		if err != nil {
			return err
		}
		next := min(user.FailedLoginCount, recent) + 1
		if user.LockedUntil != nil && user.FailedLoginCount >= loginMaxFailures {
			next = 1
		}
		lockedUntil := gtime.NewFromTime(time.Now().UTC().Add(-time.Minute))
		locked = next >= loginMaxFailures
		if locked {
			lockedUntil = gtime.NewFromTime(time.Now().UTC().Add(loginWindow))
		}
		if _, err = tx.Model(dao.SysUser.Table()).Where(dao.SysUser.Columns().Id, userID).Data(do.SysUser{
			FailedLoginCount: next,
			LockedUntil:      lockedUntil,
		}).Update(); err != nil {
			return err
		}
		if s.audit == nil {
			return gerror.NewCode(consts.CodeInternalError, "登录审计未初始化")
		}
		return s.audit.Record(ctx, audit.Event{
			ActorID: userID, ActorUsername: user.Username, Action: auditActionLogin, Result: auditResultFailure,
			Detail: map[string]string{"reason": reasonInvalidPassword},
		})
	})
	if err != nil {
		return false, gerror.WrapCode(consts.CodeDatabaseError, err, "记录登录失败窗口失败")
	}
	return locked, nil
}

// recentInvalidPasswordFailures counts invalid-password audit rows recorded
// after the user's last successful login and inside the failure window. The
// JSON detail is parsed in Go so the query stays portable across MySQL and
// PostgreSQL (ADR-0017).
func recentInvalidPasswordFailures(ctx context.Context, tx gdb.TX, userID int64) (int, error) {
	lastSuccessID, err := loginAudits(tx, userID).
		Where(dao.SysAuditLog.Columns().Result, auditResultSuccess).
		Fields(gdb.Raw("COALESCE(MAX(" + dao.SysAuditLog.Columns().Id + "), 0)")).
		Value()
	if err != nil {
		return 0, err
	}
	var rows []entity.SysAuditLog
	if err = loginAudits(tx, userID).
		Where(dao.SysAuditLog.Columns().Result, auditResultFailure).
		WhereGT(dao.SysAuditLog.Columns().Id, lastSuccessID.Int64()).
		WhereGT(dao.SysAuditLog.Columns().CreatedAt, gtime.NewFromTime(time.Now().UTC().Add(-loginWindow))).
		Fields(dao.SysAuditLog.Columns().Detail).
		Scan(&rows); err != nil {
		return 0, err
	}
	return countInvalidPasswordFailures(rows), nil
}

func loginAudits(tx gdb.TX, userID int64) *gdb.Model {
	return tx.Model(dao.SysAuditLog.Table()).
		Where(dao.SysAuditLog.Columns().ActorId, userID).
		Where(dao.SysAuditLog.Columns().Action, auditActionLogin)
}

func countInvalidPasswordFailures(rows []entity.SysAuditLog) int {
	count := 0
	for _, row := range rows {
		var detail struct {
			Reason string `json:"reason"`
		}
		if json.Unmarshal([]byte(row.Detail), &detail) == nil && detail.Reason == reasonInvalidPassword {
			count++
		}
	}
	return count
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
		return gerror.Wrap(err, "revoke access token on logout")
	}
	if err := s.tokens.RevokeFamily(ctx, user.FamilyID); err != nil {
		return gerror.Wrap(err, "revoke token family on logout")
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
		return nil, nil, nil, gerror.WrapCode(consts.CodeDatabaseError, err, "读取当前用户失败")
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
	permissions := slices.Sorted(maps.Keys(permissionSet))
	if permissions == nil {
		permissions = []string{}
	}
	return &user, roles, permissions, nil
}

func (s *Service) ChangePassword(ctx context.Context, user *reqctx.User, oldPassword, newPassword string) error {
	if len([]rune(newPassword)) < 12 {
		return gerror.NewCode(consts.CodeValidationFailed, "新密码至少 12 位")
	}
	var entityUser entity.SysUser
	if err := dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Id, user.ID).Scan(&entityUser); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return gerror.WrapCode(consts.CodeDatabaseError, err, "读取改密用户失败")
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
		return gerror.WrapCode(consts.CodeDatabaseError, err, "保存新密码失败")
	}
	if err = s.tokens.RevokeAllForUser(ctx, user.ID); err != nil {
		return gerror.Wrap(err, "revoke tokens after password change")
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
		Action:        auditActionLogin,
		Result:        auditResultFailure,
		Detail:        map[string]string{"reason": reason},
	})
}

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return "", gerror.WrapCode(consts.CodeInternalError, err, "密码哈希失败")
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

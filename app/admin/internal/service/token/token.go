package token

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/do"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/entity"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/reqctx"
)

const (
	AccessTTL  = 30 * time.Minute
	RefreshTTL = 7 * 24 * time.Hour
)

type Pair struct {
	AccessToken      string
	RefreshToken     string
	AccessExpiresAt  time.Time
	RefreshExpiresAt time.Time
}

type Service struct{}

func New() *Service {
	return &Service{}
}

func (s *Service) Issue(ctx context.Context, userID int64, deviceName, ip, userAgent string) (*Pair, error) {
	familyID, err := randomHex(16)
	if err != nil {
		return nil, err
	}
	return s.issuePair(ctx, userID, familyID, deviceName, ip, userAgent)
}

func (s *Service) Refresh(ctx context.Context, refreshToken, ip, userAgent string) (*Pair, *entity.SysUser, error) {
	tokenHash := Hash(refreshToken)
	var row entity.SysRefreshToken
	if err := dao.SysRefreshToken.Ctx(ctx).Where(dao.SysRefreshToken.Columns().TokenHash, tokenHash).Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, nil, gerror.NewCode(consts.CodeDatabaseError, "读取刷新令牌失败")
	}
	if row.Id == 0 {
		return nil, nil, gerror.NewCode(consts.CodeTokenInvalid, "刷新令牌无效")
	}
	if row.RevokedAt != nil {
		_ = s.RevokeFamily(ctx, row.FamilyId)
		return nil, nil, gerror.NewCode(consts.CodeRefreshReuse, "检测到刷新令牌重放")
	}
	if row.ExpiresAt == nil || row.ExpiresAt.Before(gtime.Now().UTC()) {
		return nil, nil, gerror.NewCode(consts.CodeTokenExpired, "刷新令牌已过期")
	}

	var user entity.SysUser
	if err := dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Id, row.UserId).Scan(&user); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, nil, gerror.NewCode(consts.CodeDatabaseError, "读取用户失败")
	}
	if user.Id == 0 {
		return nil, nil, gerror.NewCode(consts.CodeTokenInvalid, "用户不存在")
	}
	if user.Status != 1 {
		return nil, nil, gerror.NewCode(consts.CodeAccountDisabled)
	}

	now := time.Now().UTC()
	accessToken, err := randomHex(32)
	if err != nil {
		return nil, nil, err
	}
	newRefreshToken, err := randomHex(32)
	if err != nil {
		return nil, nil, err
	}
	accessExpiresAt := now.Add(AccessTTL)
	refreshExpiresAt := now.Add(RefreshTTL)
	pair := &Pair{
		AccessToken:      accessToken,
		RefreshToken:     newRefreshToken,
		AccessExpiresAt:  accessExpiresAt,
		RefreshExpiresAt: refreshExpiresAt,
	}
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		newID, err := tx.Model(dao.SysRefreshToken.Table()).Data(do.SysRefreshToken{
			UserId:     row.UserId,
			FamilyId:   row.FamilyId,
			TokenHash:  Hash(newRefreshToken),
			DeviceName: truncate(row.DeviceName, 128),
			ExpiresAt:  gtime.NewFromTime(refreshExpiresAt),
			Ip:         truncate(ip, 45),
			UserAgent:  truncate(userAgent, 512),
		}).InsertAndGetId()
		if err != nil {
			return err
		}
		if _, err = tx.Model(dao.SysRefreshToken.Table()).
			Where(dao.SysRefreshToken.Columns().Id, row.Id).
			Data(do.SysRefreshToken{
				RevokedAt:    gtime.Now().UTC(),
				ReplacedById: newID,
				LastUsedAt:   gtime.Now().UTC(),
			}).Update(); err != nil {
			return err
		}
		_, err = tx.Model(dao.SysAccessToken.Table()).Data(do.SysAccessToken{
			UserId:    row.UserId,
			FamilyId:  row.FamilyId,
			TokenHash: Hash(accessToken),
			ExpiresAt: gtime.NewFromTime(accessExpiresAt),
			Ip:        truncate(ip, 45),
			UserAgent: truncate(userAgent, 512),
		}).Insert()
		return err
	})
	if err != nil {
		return nil, nil, gerror.NewCode(consts.CodeDatabaseError, "刷新令牌失败")
	}
	return pair, &user, nil
}

func (s *Service) ValidateAccess(ctx context.Context, accessToken string) (*reqctx.User, error) {
	tokenHash := Hash(accessToken)
	var row entity.SysAccessToken
	if err := dao.SysAccessToken.Ctx(ctx).Where(dao.SysAccessToken.Columns().TokenHash, tokenHash).Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, gerror.NewCode(consts.CodeDatabaseError, "读取访问令牌失败")
	}
	if row.Id == 0 || row.RevokedAt != nil {
		return nil, gerror.NewCode(consts.CodeTokenInvalid, "访问令牌无效")
	}
	if row.ExpiresAt == nil || row.ExpiresAt.Before(gtime.Now().UTC()) {
		return nil, gerror.NewCode(consts.CodeTokenExpired, "访问令牌已过期")
	}
	var user entity.SysUser
	if err := dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Id, row.UserId).Scan(&user); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, gerror.NewCode(consts.CodeDatabaseError, "读取用户失败")
	}
	if user.Id == 0 {
		return nil, gerror.NewCode(consts.CodeTokenInvalid, "用户不存在")
	}
	if user.Status != 1 {
		return nil, gerror.NewCode(consts.CodeAccountDisabled)
	}
	return &reqctx.User{
		ID:                 user.Id,
		Username:           user.Username,
		FamilyID:           row.FamilyId,
		AccessTokenHash:    tokenHash,
		MustChangePassword: user.MustChangePassword == 1,
	}, nil
}

func (s *Service) RevokeAccess(ctx context.Context, tokenHash string) error {
	if tokenHash == "" {
		return nil
	}
	_, err := dao.SysAccessToken.Ctx(ctx).
		Where(dao.SysAccessToken.Columns().TokenHash, tokenHash).
		WhereNull(dao.SysAccessToken.Columns().RevokedAt).
		Data(do.SysAccessToken{RevokedAt: gtime.Now().UTC()}).
		Update()
	return err
}

func (s *Service) RevokeFamily(ctx context.Context, familyID string) error {
	if familyID == "" {
		return nil
	}
	if _, err := dao.SysAccessToken.Ctx(ctx).
		Where(dao.SysAccessToken.Columns().FamilyId, familyID).
		WhereNull(dao.SysAccessToken.Columns().RevokedAt).
		Data(do.SysAccessToken{RevokedAt: gtime.Now().UTC()}).
		Update(); err != nil {
		return err
	}
	_, err := dao.SysRefreshToken.Ctx(ctx).
		Where(dao.SysRefreshToken.Columns().FamilyId, familyID).
		WhereNull(dao.SysRefreshToken.Columns().RevokedAt).
		Data(do.SysRefreshToken{RevokedAt: gtime.Now().UTC()}).
		Update()
	return err
}

func (s *Service) RevokeAllForUser(ctx context.Context, userID int64) error {
	if _, err := dao.SysAccessToken.Ctx(ctx).
		Where(dao.SysAccessToken.Columns().UserId, userID).
		WhereNull(dao.SysAccessToken.Columns().RevokedAt).
		Data(do.SysAccessToken{RevokedAt: gtime.Now().UTC()}).
		Update(); err != nil {
		return err
	}
	_, err := dao.SysRefreshToken.Ctx(ctx).
		Where(dao.SysRefreshToken.Columns().UserId, userID).
		WhereNull(dao.SysRefreshToken.Columns().RevokedAt).
		Data(do.SysRefreshToken{RevokedAt: gtime.Now().UTC()}).
		Update()
	return err
}

func (s *Service) Cleanup(ctx context.Context) error {
	accessCutoff := gtime.Now().UTC().Add(-time.Hour)
	if _, err := dao.SysAccessToken.Ctx(ctx).WhereLT(dao.SysAccessToken.Columns().ExpiresAt, accessCutoff).Delete(); err != nil {
		return err
	}
	refreshCutoff := gtime.Now().UTC().Add(-24 * time.Hour)
	_, err := dao.SysRefreshToken.Ctx(ctx).WhereLT(dao.SysRefreshToken.Columns().ExpiresAt, refreshCutoff).Delete()
	return err
}

func (s *Service) issuePair(ctx context.Context, userID int64, familyID, deviceName, ip, userAgent string) (*Pair, error) {
	now := time.Now().UTC()
	accessToken, err := randomHex(32)
	if err != nil {
		return nil, err
	}
	refreshToken, err := randomHex(32)
	if err != nil {
		return nil, err
	}
	accessExpiresAt := now.Add(AccessTTL)
	refreshExpiresAt := now.Add(RefreshTTL)
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := tx.Model(dao.SysAccessToken.Table()).Data(do.SysAccessToken{
			UserId:    userID,
			FamilyId:  familyID,
			TokenHash: Hash(accessToken),
			ExpiresAt: gtime.NewFromTime(accessExpiresAt),
			Ip:        truncate(ip, 45),
			UserAgent: truncate(userAgent, 512),
		}).Insert(); err != nil {
			return err
		}
		_, err := tx.Model(dao.SysRefreshToken.Table()).Data(do.SysRefreshToken{
			UserId:     userID,
			FamilyId:   familyID,
			TokenHash:  Hash(refreshToken),
			DeviceName: truncate(deviceName, 128),
			ExpiresAt:  gtime.NewFromTime(refreshExpiresAt),
			Ip:         truncate(ip, 45),
			UserAgent:  truncate(userAgent, 512),
		}).Insert()
		return err
	})
	if err != nil {
		return nil, gerror.NewCode(consts.CodeDatabaseError, "签发令牌失败")
	}
	return &Pair{
		AccessToken:      accessToken,
		RefreshToken:     refreshToken,
		AccessExpiresAt:  accessExpiresAt,
		RefreshExpiresAt: refreshExpiresAt,
	}, nil
}

func Hash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func randomHex(bytes int) (string, error) {
	buf := make([]byte, bytes)
	if _, err := rand.Read(buf); err != nil {
		return "", gerror.NewCode(consts.CodeInternalError, "生成随机令牌失败")
	}
	return hex.EncodeToString(buf), nil
}

func truncate(value string, max int) string {
	if len(value) <= max {
		return value
	}
	return value[:max]
}

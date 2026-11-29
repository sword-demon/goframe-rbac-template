package auth

import (
	"context"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	v1 "github.com/sword-demon/goframe-rbac-template/app/admin/api/auth/v1"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/container"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/reqctx"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/token"
)

type ControllerV1 struct{}

func NewV1() *ControllerV1 {
	return &ControllerV1{}
}

func (c *ControllerV1) Login(ctx context.Context, req *v1.LoginReq) (*v1.LoginRes, error) {
	result, err := container.Auth.Login(ctx, req.Username, req.Password, req.DeviceName)
	if err != nil {
		return nil, err
	}
	setRefreshCookie(ctx, result.Pair.RefreshToken, result.Pair.RefreshExpiresAt)
	return &v1.LoginRes{
		AccessToken:        result.Pair.AccessToken,
		ExpiresIn:          int(token.AccessTTL.Seconds()),
		MustChangePassword: result.User.MustChangePassword == 1,
		User: v1.UserInfo{
			Id:                 result.User.Id,
			Username:           result.User.Username,
			Nickname:           result.User.Nickname,
			MustChangePassword: result.User.MustChangePassword == 1,
		},
	}, nil
}

func (c *ControllerV1) Refresh(ctx context.Context, req *v1.RefreshReq) (*v1.RefreshRes, error) {
	request := g.RequestFromCtx(ctx)
	if request == nil {
		return nil, gerror.NewCode(consts.CodeTokenInvalid)
	}
	refreshToken := request.Cookie.Get("refresh_token").String()
	if refreshToken == "" {
		return nil, gerror.NewCode(consts.CodeTokenInvalid)
	}
	pair, _, err := container.Auth.Refresh(ctx, refreshToken)
	if err != nil {
		return nil, err
	}
	setRefreshCookie(ctx, pair.RefreshToken, pair.RefreshExpiresAt)
	return &v1.RefreshRes{
		AccessToken: pair.AccessToken,
		ExpiresIn:   int(token.AccessTTL.Seconds()),
	}, nil
}

func (c *ControllerV1) Logout(ctx context.Context, req *v1.LogoutReq) (*v1.LogoutRes, error) {
	user, _ := reqctx.UserFrom(ctx)
	if err := container.Auth.Logout(ctx, user); err != nil {
		return nil, err
	}
	clearRefreshCookie(ctx)
	return &v1.LogoutRes{}, nil
}

func (c *ControllerV1) Me(ctx context.Context, req *v1.MeReq) (*v1.MeRes, error) {
	user, ok := reqctx.UserFrom(ctx)
	if !ok {
		return nil, gerror.NewCode(consts.CodeTokenInvalid)
	}
	entityUser, roles, permissions, err := container.Auth.Me(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	return &v1.MeRes{
		User: v1.UserInfo{
			Id:                 entityUser.Id,
			Username:           entityUser.Username,
			Nickname:           entityUser.Nickname,
			MustChangePassword: entityUser.MustChangePassword == 1,
		},
		Roles:       roles,
		Permissions: permissions,
	}, nil
}

func setRefreshCookie(ctx context.Context, value string, expiresAt time.Time) {
	request := g.RequestFromCtx(ctx)
	if request == nil {
		return
	}
	request.Cookie.SetHttpCookie(&http.Cookie{
		Name:     "refresh_token",
		Value:    value,
		Path:     "/api/v1/auth",
		HttpOnly: true,
		Secure:   cookieSecure(ctx),
		SameSite: http.SameSiteStrictMode,
		Expires:  expiresAt,
	})
}

func clearRefreshCookie(ctx context.Context) {
	request := g.RequestFromCtx(ctx)
	if request == nil {
		return
	}
	request.Cookie.SetHttpCookie(&http.Cookie{
		Name:     "refresh_token",
		Value:    "",
		Path:     "/api/v1/auth",
		HttpOnly: true,
		Secure:   cookieSecure(ctx),
		SameSite: http.SameSiteStrictMode,
		MaxAge:   -1,
	})
}

func cookieSecure(ctx context.Context) bool {
	if value := os.Getenv("SECURITY_COOKIE_SECURE"); value != "" {
		return strings.EqualFold(value, "true")
	}
	return g.Cfg().MustGet(ctx, "security.cookieSecure", false).Bool()
}

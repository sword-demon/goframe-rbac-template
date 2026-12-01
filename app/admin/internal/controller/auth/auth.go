package auth

import (
	"context"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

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
	if !validRefreshOrigin(request) {
		return nil, gerror.NewCode(consts.CodeOriginInvalid)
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

func validRefreshOrigin(request *ghttp.Request) bool {
	origin := strings.TrimSpace(request.Header.Get("Origin"))
	if origin == "" {
		return true
	}
	parsed, err := url.Parse(origin)
	if err != nil || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" || parsed.Path != "" {
		return false
	}
	scheme := "http"
	if request.TLS != nil || cookieSecure(request.Context()) {
		scheme = "https"
	}
	return parsed.Scheme == scheme && strings.EqualFold(parsed.Host, request.Host)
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

// cookieSecure decides whether the refresh cookie carries the Secure flag.
// An explicit setting wins: SECURITY_COOKIE_SECURE first, then
// security.cookieSecure in config. When neither is set the cookie is Secure
// unless the request targets the local machine, where HTTPS is normally not
// available during development (ADR-0006).
func cookieSecure(ctx context.Context) bool {
	if value, ok := explicitCookieSecure(ctx); ok {
		return value
	}
	if configured, err := g.Cfg().Get(ctx, "security.cookieSecure"); err == nil && configured != nil && !configured.IsNil() {
		return configured.Bool()
	}
	request := g.RequestFromCtx(ctx)
	if request == nil {
		return true
	}
	return !isLoopbackHost(request.Host)
}

func explicitCookieSecure(ctx context.Context) (bool, bool) {
	raw := strings.TrimSpace(os.Getenv("SECURITY_COOKIE_SECURE"))
	if raw == "" {
		return false, false
	}
	value, err := strconv.ParseBool(raw)
	if err != nil {
		g.Log().Warningf(ctx, "invalid SECURITY_COOKIE_SECURE=%q, falling back to host-based default", raw)
		return false, false
	}
	return value, true
}

// isLoopbackHost reports whether host, optionally carrying a port, names the
// local machine.
func isLoopbackHost(host string) bool {
	host = strings.TrimSpace(host)
	if host == "" {
		return false
	}
	if stripped, _, err := net.SplitHostPort(host); err == nil {
		host = stripped
	}
	host = strings.TrimSuffix(strings.TrimPrefix(host, "["), "]")
	host = strings.TrimSuffix(host, ".")
	if strings.EqualFold(host, "localhost") || strings.HasSuffix(strings.ToLower(host), ".localhost") {
		return true
	}
	if ip := net.ParseIP(host); ip != nil {
		return ip.IsLoopback()
	}
	return false
}

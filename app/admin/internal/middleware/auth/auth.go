package auth

import (
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/reqctx"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/token"
)

func Middleware(tokens *token.Service) ghttp.HandlerFunc {
	return func(r *ghttp.Request) {
		if isPublicPath(r.URL.Path) {
			r.Middleware.Next()
			return
		}
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			r.SetError(gerror.NewCode(consts.CodeTokenInvalid))
			return
		}
		accessToken := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		user, err := tokens.ValidateAccess(r.Context(), accessToken)
		if err != nil {
			r.SetError(err)
			return
		}
		if user.MustChangePassword && !isPasswordChangeAllowedPath(r.URL.Path) {
			r.SetError(gerror.NewCode(consts.CodePasswordChange))
			return
		}
		r.SetCtx(reqctx.WithUser(r.Context(), user))
		r.SetCtxVar("user_id", user.ID)
		r.SetCtxVar("username", user.Username)
		r.SetCtxVar("family_id", user.FamilyID)
		r.Middleware.Next()
	}
}

func isPublicPath(path string) bool {
	switch path {
	case "/healthz", "/readyz", "/api/v1/auth/login", "/api/v1/auth/refresh", "/api.json", "/swagger":
		return true
	}
	return strings.HasPrefix(path, "/swagger/") || strings.HasPrefix(path, "/api.json")
}

func isPasswordChangeAllowedPath(path string) bool {
	switch path {
	case "/api/v1/auth/me", "/api/v1/auth/logout", "/api/v1/profile/password":
		return true
	}
	return false
}

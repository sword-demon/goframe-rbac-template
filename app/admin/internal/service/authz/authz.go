package authz

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/audit"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/policy"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/reqctx"
)

var (
	policyService *policy.Service
	auditService  *audit.Service
)

func Init(p *policy.Service, a *audit.Service) {
	policyService = p
	auditService = a
}

func Can(ctx context.Context, permissionCode string) (bool, error) {
	user, ok := reqctx.UserFrom(ctx)
	if !ok {
		return false, gerror.NewCode(consts.CodeTokenInvalid)
	}
	if policyService == nil {
		return false, gerror.NewCode(consts.CodeInternalError, "权限服务未初始化")
	}
	return policyService.Enforce(ctx, user.ID, permissionCode)
}

func Require(ctx context.Context, permissionCode string) error {
	allowed, err := Can(ctx, permissionCode)
	if err != nil {
		return err
	}
	if allowed {
		return nil
	}
	if user, ok := reqctx.UserFrom(ctx); ok && auditService != nil {
		_ = auditService.Record(ctx, audit.Event{
			ActorID:       user.ID,
			ActorUsername: user.Username,
			Action:        "authz.deny",
			Resource:      permissionCode,
			Result:        "failure",
		})
	}
	g.Log().Warningf(ctx, "permission denied: user=%d code=%s", userID(ctx), permissionCode)
	return gerror.NewCode(consts.CodeForbidden)
}

func IsSuperAdmin(ctx context.Context) bool {
	user, ok := reqctx.UserFrom(ctx)
	if !ok || policyService == nil {
		return false
	}
	has, err := policyService.HasRole(ctx, user.ID, policy.SuperAdminRole)
	return err == nil && has
}

func RequireSuperAdmin(ctx context.Context) error {
	if IsSuperAdmin(ctx) {
		return nil
	}
	return gerror.NewCode(consts.CodeForbidden, "仅超级管理员可执行该操作")
}

func userID(ctx context.Context) int64 {
	if user, ok := reqctx.UserFrom(ctx); ok {
		return user.ID
	}
	return 0
}

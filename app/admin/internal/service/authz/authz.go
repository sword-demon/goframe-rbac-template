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
	recordDenial(ctx, permissionCode)
	g.Log().Warningf(ctx, "permission denied: user=%d code=%s", userID(ctx), permissionCode)
	return gerror.NewCode(consts.CodeForbidden)
}

func IsSuperAdmin(ctx context.Context) bool {
	has, err := checkSuperAdmin(ctx)
	return err == nil && has
}

func RequireSuperAdmin(ctx context.Context) error {
	has, err := checkSuperAdmin(ctx)
	if err != nil {
		return err
	}
	if has {
		return nil
	}
	recordDenial(ctx, policy.SuperAdminRole)
	g.Log().Warningf(ctx, "super admin required: user=%d", userID(ctx))
	return gerror.NewCode(consts.CodeForbidden, "仅超级管理员可执行该操作")
}

func checkSuperAdmin(ctx context.Context) (bool, error) {
	user, ok := reqctx.UserFrom(ctx)
	if !ok {
		return false, gerror.NewCode(consts.CodeTokenInvalid)
	}
	if policyService == nil {
		return false, gerror.NewCode(consts.CodeInternalError, "权限服务未初始化")
	}
	return policyService.HasRole(ctx, user.ID, policy.SuperAdminRole)
}

func recordDenial(ctx context.Context, resource string) {
	if user, ok := reqctx.UserFrom(ctx); ok && auditService != nil {
		detail := map[string]string{}
		if request := g.RequestFromCtx(ctx); request != nil {
			detail["method"] = request.Method
			detail["path"] = request.URL.Path
		}
		_ = auditService.Record(ctx, audit.Event{
			ActorID:       user.ID,
			ActorUsername: user.Username,
			Action:        "authz.deny",
			Resource:      resource,
			Result:        "failure",
			Detail:        detail,
		})
	}
}

func userID(ctx context.Context) int64 {
	if user, ok := reqctx.UserFrom(ctx); ok {
		return user.ID
	}
	return 0
}

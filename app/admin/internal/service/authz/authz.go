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
	policyService policyChecker
	auditService  auditRecorder
)

type policyChecker interface {
	Enforce(ctx context.Context, userID int64, permissionCode string) (bool, error)
	HasRole(ctx context.Context, userID int64, roleCode string) (bool, error)
}

type auditRecorder interface {
	Record(ctx context.Context, event audit.Event) error
}

func Init(p *policy.Service, a *audit.Service) {
	policyService = p
	auditService = a
}

func Can(ctx context.Context, permissionCode string) (bool, error) {
	user, err := currentUser(ctx)
	if err != nil {
		return false, err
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
	recordDenial(ctx, permissionCode, "permission")
	g.Log().Warningf(ctx, "permission denied: user=%d code=%s", userID(ctx), permissionCode)
	return gerror.NewCode(consts.CodeForbidden)
}

func IsSuperAdmin(ctx context.Context) (bool, error) {
	return checkSuperAdmin(ctx)
}

func RequireSuperAdmin(ctx context.Context) error {
	has, err := checkSuperAdmin(ctx)
	if err != nil {
		return err
	}
	if has {
		return nil
	}
	recordDenial(ctx, policy.SuperAdminRole, "role")
	g.Log().Warningf(ctx, "super admin required: user=%d", userID(ctx))
	return gerror.NewCode(consts.CodeForbidden, "仅超级管理员可执行该操作")
}

func checkSuperAdmin(ctx context.Context) (bool, error) {
	user, err := currentUser(ctx)
	if err != nil {
		return false, err
	}
	if policyService == nil {
		return false, gerror.NewCode(consts.CodeInternalError, "权限服务未初始化")
	}
	return policyService.HasRole(ctx, user.ID, policy.SuperAdminRole)
}

func currentUser(ctx context.Context) (*reqctx.User, error) {
	user, ok := reqctx.UserFrom(ctx)
	if !ok {
		return nil, gerror.NewCode(consts.CodeTokenInvalid)
	}
	return user, nil
}

func recordDenial(ctx context.Context, resource, resourceType string) {
	if user, ok := reqctx.UserFrom(ctx); ok && auditService != nil {
		detail := map[string]string{"resourceType": resourceType}
		if request := g.RequestFromCtx(ctx); request != nil {
			detail["method"] = request.Method
			detail["path"] = request.URL.Path
		}
		if err := auditService.Record(ctx, audit.Event{
			ActorID:       user.ID,
			ActorUsername: user.Username,
			Action:        "authz.deny",
			Resource:      resource,
			Result:        "failure",
			Detail:        detail,
		}); err != nil {
			g.Log().Errorf(ctx, "write authorization denial audit: %v", err)
		}
	}
}

func userID(ctx context.Context) int64 {
	if user, ok := reqctx.UserFrom(ctx); ok {
		return user.ID
	}
	return 0
}

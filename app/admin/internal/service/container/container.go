package container

import (
	"context"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/audit"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/auth"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/authz"
	deptService "github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/dept"
	permissionService "github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/permission"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/policy"
	roleService "github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/role"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/scope"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/token"
	userService "github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/user"
)

var (
	Policy     *policy.Service
	Token      *token.Service
	Audit      *audit.Service
	Scope      *scope.Service
	Auth       *auth.Service
	User       *userService.Service
	Dept       *deptService.Service
	Permission *permissionService.Service
	Role       *roleService.Service
)

func Init(ctx context.Context) error {
	policyService, err := policy.New(ctx)
	if err != nil {
		return err
	}
	scopeService := scope.New(policyService)
	auditService := audit.New(scopeService)
	tokenService := token.New()
	authService := auth.New(tokenService, policyService, auditService)
	userSvc := userService.New(policyService, scopeService, auditService, tokenService)
	deptSvc := deptService.New(auditService)
	permissionSvc := permissionService.New(policyService, auditService)
	roleSvc := roleService.New(policyService, auditService)
	authz.Init(policyService, auditService)

	Policy = policyService
	Token = tokenService
	Audit = auditService
	Scope = scopeService
	Auth = authService
	User = userSvc
	Dept = deptSvc
	Permission = permissionSvc
	Role = roleSvc
	return nil
}

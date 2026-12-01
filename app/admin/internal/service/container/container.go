package container

import (
	"context"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/audit"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/auth"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/authz"
	configService "github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/config"
	deptService "github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/dept"
	dictService "github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/dict"
	jobService "github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/job"
	permissionService "github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/permission"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/policy"
	postService "github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/post"
	rankService "github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/rank"
	regionService "github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/region"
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
	Dict       *dictService.Service
	Config     *configService.Service
	Rank       *rankService.Service
	Post       *postService.Service
	Region     *regionService.Service
	Job        *jobService.Service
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
	dictSvc := dictService.New(auditService)
	configSvc := configService.New(auditService)
	rankSvc := rankService.New(auditService)
	postSvc := postService.New(auditService)
	regionSvc := regionService.New()
	jobSvc := jobService.New(auditService)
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
	Dict = dictSvc
	Config = configSvc
	Rank = rankSvc
	Post = postSvc
	Region = regionSvc
	Job = jobSvc
	return nil
}

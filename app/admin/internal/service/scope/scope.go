package scope

import (
	"context"
	"database/sql"
	"errors"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/entity"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/policy"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/reqctx"
)

const (
	TypeAll             = "ALL"
	TypeSelf            = "SELF"
	TypeDept            = "DEPT"
	TypeDeptAndChildren = "DEPT_AND_CHILDREN"
	TypeCustomDepts     = "CUSTOM_DEPTS"
)

type Scope struct {
	// Type is the effective filter mode: ALL, SELF, or DEPT for every
	// department-based scope; DeptIDs carries the union.
	Type        string
	UserID      int64
	DeptIDs     []int64
	IncludeSelf bool
}

type Service struct {
	policy *policy.Service
}

func New(policyService *policy.Service) *Service {
	return &Service{policy: policyService}
}

func (s *Service) Resolve(ctx context.Context, userID int64) (*Scope, error) {
	roles, err := s.policy.RolesForUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	for _, role := range roles {
		if role == policy.SuperAdminRole {
			return &Scope{Type: TypeAll, UserID: userID}, nil
		}
	}

	userDeptIDs, err := s.userDeptIDs(ctx, userID)
	if err != nil {
		return nil, err
	}
	result := &Scope{Type: TypeSelf, UserID: userID}
	deptSet := make(map[int64]struct{})
	hasDeptScope := false
	addDepts := func(ids []int64) {
		for _, id := range ids {
			deptSet[id] = struct{}{}
		}
	}
	for _, roleCode := range roles {
		var role entity.SysRole
		if err = dao.SysRole.Ctx(ctx).Where(dao.SysRole.Columns().Code, roleCode).Scan(&role); err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		if role.Id == 0 || role.Status != 1 {
			continue
		}
		switch role.DataScopeType {
		case TypeAll:
			return &Scope{Type: TypeAll, UserID: userID}, nil
		case TypeSelf:
			result.IncludeSelf = true
		case TypeDept:
			hasDeptScope = true
			addDepts(userDeptIDs)
		case TypeDeptAndChildren:
			hasDeptScope = true
			ids, err := s.descendants(ctx, userDeptIDs)
			if err != nil {
				return nil, err
			}
			addDepts(ids)
		case TypeCustomDepts:
			hasDeptScope = true
			var rows []entity.SysRoleDept
			if err = dao.SysRoleDept.Ctx(ctx).Where(dao.SysRoleDept.Columns().RoleId, role.Id).Scan(&rows); err != nil {
				return nil, err
			}
			for _, row := range rows {
				addDepts([]int64{row.DeptId})
			}
		}
	}
	if len(deptSet) > 0 {
		result.Type = TypeDept
		for id := range deptSet {
			result.DeptIDs = append(result.DeptIDs, id)
		}
	} else if hasDeptScope {
		result.Type = TypeDept
	}
	return result, nil
}

func (s *Service) Apply(ctx context.Context, model *gdb.Model, resource string) (*gdb.Model, error) {
	scope, err := s.Resolve(ctx, mustUserID(ctx))
	if err != nil {
		return nil, err
	}
	if scope.Type == TypeAll {
		return model, nil
	}
	if scope.Type == TypeSelf {
		switch resource {
		case "user":
			return model.Where(dao.SysUser.Columns().Id, scope.UserID), nil
		case "audit":
			return model.Where(dao.SysAuditLog.Columns().ActorId, scope.UserID), nil
		default:
			return model.Where("created_by", scope.UserID), nil
		}
	}
	if len(scope.DeptIDs) == 0 && !scope.IncludeSelf {
		return model.Where("1=0"), nil
	}
	switch resource {
	case "user":
		if len(scope.DeptIDs) == 0 {
			return model.Where(dao.SysUser.Columns().Id, scope.UserID), nil
		}
		var rows []entity.SysUserDept
		if err = dao.SysUserDept.Ctx(ctx).
			WhereIn(dao.SysUserDept.Columns().DeptId, scope.DeptIDs).
			Fields(dao.SysUserDept.Columns().UserId).
			Scan(&rows); err != nil {
			return nil, err
		}
		userIDs := make([]int64, 0, len(rows))
		for _, row := range rows {
			userIDs = append(userIDs, row.UserId)
		}
		if scope.IncludeSelf {
			userIDs = append(userIDs, scope.UserID)
		}
		if len(userIDs) == 0 {
			return model.Where("1=0"), nil
		}
		return model.WhereIn(dao.SysUser.Columns().Id, userIDs), nil
	case "audit":
		if len(scope.DeptIDs) == 0 {
			return model.Where(dao.SysAuditLog.Columns().ActorId, scope.UserID), nil
		}
		var rows []entity.SysAuditLogDept
		if err = dao.SysAuditLogDept.Ctx(ctx).
			WhereIn(dao.SysAuditLogDept.Columns().DeptId, scope.DeptIDs).
			Fields(dao.SysAuditLogDept.Columns().AuditLogId).
			Scan(&rows); err != nil {
			return nil, err
		}
		logIDs := make([]int64, 0, len(rows))
		for _, row := range rows {
			logIDs = append(logIDs, row.AuditLogId)
		}
		if scope.IncludeSelf {
			var selfRows []entity.SysAuditLog
			if err = dao.SysAuditLog.Ctx(ctx).
				Where(dao.SysAuditLog.Columns().ActorId, scope.UserID).
				Fields(dao.SysAuditLog.Columns().Id).
				Scan(&selfRows); err != nil {
				return nil, gerror.WrapCode(consts.CodeDatabaseError, err, "读取本人审计日志失败")
			}
			for _, row := range selfRows {
				logIDs = append(logIDs, row.Id)
			}
		}
		if len(logIDs) == 0 {
			return model.Where("1=0"), nil
		}
		return model.WhereIn(dao.SysAuditLog.Columns().Id, logIDs), nil
	default:
		if len(scope.DeptIDs) == 0 {
			return model.Where("1=0"), nil
		}
		return model.WhereIn("dept_id", scope.DeptIDs), nil
	}
}

func (s *Service) userDeptIDs(ctx context.Context, userID int64) ([]int64, error) {
	var rows []entity.SysUserDept
	if err := dao.SysUserDept.Ctx(ctx).
		Where(dao.SysUserDept.Columns().UserId, userID).
		Scan(&rows); err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.DeptId)
	}
	return ids, nil
}

func (s *Service) descendants(ctx context.Context, ids []int64) ([]int64, error) {
	seen := make(map[int64]struct{}, len(ids))
	result := make([]int64, 0, len(ids))
	frontier := make([]int64, 0, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		result = append(result, id)
		frontier = append(frontier, id)
	}
	for len(frontier) > 0 {
		var rows []entity.SysDept
		if err := dao.SysDept.Ctx(ctx).
			WhereIn(dao.SysDept.Columns().ParentId, frontier).
			Fields(dao.SysDept.Columns().Id).
			Scan(&rows); err != nil {
			return nil, err
		}
		next := make([]int64, 0, len(rows))
		for _, row := range rows {
			id := row.Id
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			result = append(result, id)
			next = append(next, id)
		}
		frontier = next
	}
	return result, nil
}

func mustUserID(ctx context.Context) int64 {
	if user, ok := reqctx.UserFrom(ctx); ok {
		return user.ID
	}
	if request := g.RequestFromCtx(ctx); request != nil {
		value := request.GetCtxVar("user_id")
		if value != nil && !value.IsNil() {
			return value.Int64()
		}
	}
	return 0
}

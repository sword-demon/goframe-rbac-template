package scope

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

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

type Resource string

const (
	ResourceUser  Resource = "user"
	ResourceAudit Resource = "audit"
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
	} else if result.IncludeSelf {
		result.Type = TypeSelf
	} else {
		result.Type = TypeDept
	}
	return result, nil
}

func (s *Service) Apply(ctx context.Context, model *gdb.Model, resource Resource) (*gdb.Model, error) {
	scope, err := s.Resolve(ctx, mustUserID(ctx))
	if err != nil {
		return nil, err
	}
	if scope.Type == TypeAll {
		return model, nil
	}
	if scope.Type == TypeSelf {
		switch resource {
		case ResourceUser:
			return model.Where(dao.SysUser.Columns().Id, scope.UserID), nil
		case ResourceAudit:
			return model.Where(dao.SysAuditLog.Columns().ActorId, scope.UserID), nil
		default:
			return model.Where("created_by", scope.UserID), nil
		}
	}
	switch resource {
	case ResourceUser:
		return applyUserScope(model, scope), nil
	case ResourceAudit:
		return applyAuditScope(model, scope), nil
	default:
		return applyDefaultScope(model, scope), nil
	}
}

func applyUserScope(model *gdb.Model, scope *Scope) *gdb.Model {
	if len(scope.DeptIDs) == 0 {
		if scope.IncludeSelf {
			return model.Where(dao.SysUser.Columns().Id, scope.UserID)
		}
		return model.Where("1=0")
	}
	marks, args := placeholders(scope.DeptIDs)
	if scope.IncludeSelf {
		condition := "(sys_user.id = ? OR sys_user.id IN (SELECT user_id FROM sys_user_dept WHERE dept_id IN (" + marks + ")))"
		return model.Where(condition, append([]any{scope.UserID}, args...)...)
	}
	return model.Where("sys_user.id IN (SELECT user_id FROM sys_user_dept WHERE dept_id IN ("+marks+"))", args...)
}

func applyAuditScope(model *gdb.Model, scope *Scope) *gdb.Model {
	if len(scope.DeptIDs) == 0 {
		if scope.IncludeSelf {
			return model.Where(dao.SysAuditLog.Columns().ActorId, scope.UserID)
		}
		return model.Where("1=0")
	}
	marks, args := placeholders(scope.DeptIDs)
	if scope.IncludeSelf {
		condition := "(sys_audit_log.actor_id = ? OR sys_audit_log.id IN (SELECT audit_log_id FROM sys_audit_log_dept WHERE dept_id IN (" + marks + ")))"
		return model.Where(condition, append([]any{scope.UserID}, args...)...)
	}
	return model.Where("sys_audit_log.id IN (SELECT audit_log_id FROM sys_audit_log_dept WHERE dept_id IN ("+marks+"))", args...)
}

func applyDefaultScope(model *gdb.Model, scope *Scope) *gdb.Model {
	if len(scope.DeptIDs) == 0 {
		if scope.IncludeSelf {
			return model.Where("created_by", scope.UserID)
		}
		return model.Where("1=0")
	}
	marks, args := placeholders(scope.DeptIDs)
	if scope.IncludeSelf {
		condition := "(dept_id IN (" + marks + ") OR created_by = ?)"
		return model.Where(condition, append(args, scope.UserID)...)
	}
	return model.Where("dept_id IN ("+marks+")", args...)
}

func placeholders(ids []int64) (string, []any) {
	marks := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, id := range ids {
		marks[i] = "?"
		args[i] = id
	}
	return strings.Join(marks, ","), args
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

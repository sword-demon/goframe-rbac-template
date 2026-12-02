package scope

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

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

type resourceScope struct {
	table           string
	idColumn        string
	selfColumn      string
	deptOwnerTable  string
	deptOwnerColumn string
	deptColumn      string
	// directDeptColumn filters on a department column owned by the resource
	// table itself, which is the shape a generated single-table module has.
	directDeptColumn string
}

var resourceScopes = map[Resource]resourceScope{
	ResourceUser: {
		table:           dao.SysUser.Table(),
		idColumn:        dao.SysUser.Columns().Id,
		selfColumn:      dao.SysUser.Columns().Id,
		deptOwnerTable:  dao.SysUserDept.Table(),
		deptOwnerColumn: dao.SysUserDept.Columns().UserId,
		deptColumn:      dao.SysUserDept.Columns().DeptId,
	},
	ResourceAudit: {
		table:           dao.SysAuditLog.Table(),
		idColumn:        dao.SysAuditLog.Columns().Id,
		selfColumn:      dao.SysAuditLog.Columns().ActorId,
		deptOwnerTable:  dao.SysAuditLogDept.Table(),
		deptOwnerColumn: dao.SysAuditLogDept.Columns().AuditLogId,
		deptColumn:      dao.SysAuditLogDept.Columns().DeptId,
	},
}

func New(policyService *policy.Service) *Service {
	return &Service{policy: policyService}
}

// roleGrant is one role's data-scope contribution. ALL is short-circuited by
// Resolve, so the union only models self and department rows.
type roleGrant struct {
	Self    bool
	DeptIDs []int64
}

// unionRoleGrants folds every role grant into one Scope. There is no deny
// rule: Self unions with department rows, and a role set with no grant yields
// an empty department scope that filters out every row rather than degrading
// into Self.
func unionRoleGrants(userID int64, grants []roleGrant) *Scope {
	deptSet := make(map[int64]struct{})
	includeSelf := false

	for _, grant := range grants {
		if grant.Self {
			includeSelf = true
		}
		for _, id := range grant.DeptIDs {
			deptSet[id] = struct{}{}
		}
	}

	result := &Scope{Type: TypeDept, UserID: userID, IncludeSelf: includeSelf}
	if len(deptSet) > 0 {
		result.DeptIDs = slices.Sorted(maps.Keys(deptSet))
	} else if includeSelf {
		result.Type = TypeSelf
	}
	return result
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

	var (
		userDeptIDs   []int64
		deptIDsLoaded bool
	)
	loadDeptIDs := func() ([]int64, error) {
		if deptIDsLoaded {
			return userDeptIDs, nil
		}
		ids, err := s.userDeptIDs(ctx, userID)
		if err != nil {
			return nil, err
		}
		userDeptIDs, deptIDsLoaded = ids, true
		return userDeptIDs, nil
	}

	grants := make([]roleGrant, 0, len(roles))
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
			grants = append(grants, roleGrant{Self: true})
		case TypeDept:
			ids, err := loadDeptIDs()
			if err != nil {
				return nil, err
			}
			grants = append(grants, roleGrant{DeptIDs: ids})
		case TypeDeptAndChildren:
			explicitIDs, err := loadDeptIDs()
			if err != nil {
				return nil, err
			}
			ids, err := s.descendants(ctx, explicitIDs)
			if err != nil {
				return nil, err
			}
			grants = append(grants, roleGrant{DeptIDs: ids})
		case TypeCustomDepts:
			var rows []entity.SysRoleDept
			if err = dao.SysRoleDept.Ctx(ctx).Where(dao.SysRoleDept.Columns().RoleId, role.Id).Scan(&rows); err != nil {
				return nil, err
			}
			ids := make([]int64, 0, len(rows))
			for _, row := range rows {
				ids = append(ids, row.DeptId)
			}
			grants = append(grants, roleGrant{DeptIDs: ids})
		}
	}
	return unionRoleGrants(userID, grants), nil
}

// ScopeAllows reports whether a resolved scope covers deptID. ALL covers every
// department; SELF and department scopes only cover their explicit dept set.
func ScopeAllows(resolved *Scope, deptID int64) bool {
	if resolved == nil || deptID <= 0 {
		return false
	}
	if resolved.Type == TypeAll {
		return true
	}
	return slices.Contains(resolved.DeptIDs, deptID)
}

// AllowsDept resolves the current user's effective data scope and reports
// whether it covers deptID. Generated v2 modules call it before writing
// dept_id, so a create cannot place a row outside the actor's scope.
func (s *Service) AllowsDept(ctx context.Context, deptID int64) (bool, error) {
	userID := mustUserID(ctx)
	if userID == 0 {
		return false, gerror.NewCode(consts.CodeForbidden, "登录状态无效")
	}
	resolved, err := s.Resolve(ctx, userID)
	if err != nil {
		return false, err
	}
	return ScopeAllows(resolved, deptID), nil
}

func (s *Service) Apply(ctx context.Context, model *gdb.Model, resource Resource) (*gdb.Model, error) {
	descriptor, ok := lookupScope(resource)
	if !ok {
		return nil, gerror.NewCode(consts.CodeInternalError, "不支持的数据范围资源")
	}
	scope, err := s.Resolve(ctx, mustUserID(ctx))
	if err != nil {
		return nil, err
	}
	if scope.Type == TypeAll {
		return model, nil
	}
	if scope.Type == TypeSelf {
		if descriptor.selfColumn == "" {
			return model.Where("1=0"), nil
		}
		return model.Where(descriptor.selfColumn, scope.UserID), nil
	}
	return applyDeptScope(model, scope, descriptor), nil
}

func applyDeptScope(model *gdb.Model, scope *Scope, descriptor resourceScope) *gdb.Model {
	if len(scope.DeptIDs) == 0 {
		if scope.IncludeSelf {
			return model.Where(descriptor.selfColumn, scope.UserID)
		}
		return model.Where("1=0")
	}
	marks, args := placeholders(scope.DeptIDs)
	if descriptor.directDeptColumn != "" {
		condition, selfArgs := directDeptCondition(descriptor, scope, marks)
		return model.Where(condition, append(selfArgs, args...)...)
	}
	condition := fmt.Sprintf(
		"%s.%s IN (SELECT %s FROM %s WHERE %s IN (%s))",
		descriptor.table,
		descriptor.idColumn,
		descriptor.deptOwnerColumn,
		descriptor.deptOwnerTable,
		descriptor.deptColumn,
		marks,
	)
	if scope.IncludeSelf {
		condition = fmt.Sprintf("(%s.%s = ? OR %s)", descriptor.table, descriptor.selfColumn, condition)
		return model.Where(condition, append([]any{scope.UserID}, args...)...)
	}
	return model.Where(condition, args...)
}

// directDeptCondition builds the filter for a resource that owns its
// department column. A self grant can only widen it when the resource also
// records the creator.
func directDeptCondition(descriptor resourceScope, scope *Scope, marks string) (string, []any) {
	condition := fmt.Sprintf("%s.%s IN (%s)", descriptor.table, descriptor.directDeptColumn, marks)
	if scope.IncludeSelf && descriptor.selfColumn != "" {
		return fmt.Sprintf("(%s.%s = ? OR %s)", descriptor.table, descriptor.selfColumn, condition),
			[]any{scope.UserID}
	}
	return condition, nil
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

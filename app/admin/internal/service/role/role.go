package role

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/do"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/entity"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/audit"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/authz"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/dberr"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/policy"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/reqctx"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/scope"
)

type View struct {
	Id              int64    `json:"id"`
	Code            string   `json:"code"`
	Name            string   `json:"name"`
	Description     string   `json:"description"`
	Status          int      `json:"status"`
	DataScopeType   string   `json:"dataScopeType"`
	PermissionCodes []string `json:"permissionCodes"`
	DeptIDs         []int64  `json:"deptIds"`
}

type ListQuery struct {
	Keyword  string
	Status   *int
	Page     int
	PageSize int
}

type CreateInput struct {
	Code            string
	Name            string
	Description     string
	Status          int
	DataScopeType   string
	DeptIDs         []int64
	PermissionCodes []string
}

type UpdateInput struct {
	Name        string
	Description string
	Status      int
}

type Service struct {
	policy *policy.Service
	audit  *audit.Service
}

func New(policyService *policy.Service, auditService *audit.Service) *Service {
	return &Service{policy: policyService, audit: auditService}
}

func (s *Service) List(ctx context.Context, query ListQuery) (int, []View, error) {
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 20
	}
	if query.PageSize > 100 {
		query.PageSize = 100
	}
	model := dao.SysRole.Ctx(ctx)
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		model = model.Where("(code LIKE ? OR name LIKE ?)", like, like)
	}
	if query.Status != nil {
		model = model.Where(dao.SysRole.Columns().Status, *query.Status)
	}
	total, err := model.Count()
	if err != nil {
		return 0, nil, err
	}
	var rows []entity.SysRole
	if err = model.Page(query.Page, query.PageSize).OrderAsc(dao.SysRole.Columns().Id).Scan(&rows); err != nil {
		return 0, nil, err
	}
	views := make([]View, 0, len(rows))
	for _, row := range rows {
		views = append(views, View{
			Id: row.Id, Code: row.Code, Name: row.Name, Description: row.Description,
			Status: row.Status, DataScopeType: row.DataScopeType,
		})
	}
	return total, views, nil
}

func (s *Service) Get(ctx context.Context, id int64) (*View, error) {
	var row entity.SysRole
	if err := dao.SysRole.Ctx(ctx).Where(dao.SysRole.Columns().Id, id).Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if row.Id == 0 {
		return nil, gerror.NewCode(consts.CodeNotFound, "角色不存在")
	}
	permissions, err := s.policy.PermissionsForRole(ctx, row.Code)
	if err != nil {
		return nil, err
	}
	var deptRows []entity.SysRoleDept
	if err = dao.SysRoleDept.Ctx(ctx).Where(dao.SysRoleDept.Columns().RoleId, id).Scan(&deptRows); err != nil {
		return nil, err
	}
	deptIDs := make([]int64, 0, len(deptRows))
	for _, dept := range deptRows {
		deptIDs = append(deptIDs, dept.DeptId)
	}
	return &View{
		Id: row.Id, Code: row.Code, Name: row.Name, Description: row.Description,
		Status: row.Status, DataScopeType: row.DataScopeType,
		PermissionCodes: permissions, DeptIDs: deptIDs,
	}, nil
}

func (s *Service) Create(ctx context.Context, input CreateInput) (int64, error) {
	if err := authz.RequireSuperAdmin(ctx); err != nil {
		return 0, err
	}
	if input.Code == "" || input.Name == "" {
		return 0, gerror.NewCode(consts.CodeValidationFailed, "角色编码和名称不能为空")
	}
	if !validDataScope(input.DataScopeType) {
		return 0, gerror.NewCode(consts.CodeValidationFailed, "非法数据范围")
	}
	if err := s.ensurePermissions(ctx, input.PermissionCodes); err != nil {
		return 0, err
	}
	if err := s.ensureDepts(ctx, input.DeptIDs); err != nil {
		return 0, err
	}
	count, err := dao.SysRole.Ctx(ctx).Where(dao.SysRole.Columns().Code, input.Code).Count()
	if err != nil {
		return 0, err
	}
	if count > 0 {
		return 0, gerror.NewCode(consts.CodeConflict, "角色编码已存在")
	}
	var roleID int64
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		roleID, err = tx.Model(dao.SysRole.Table()).Data(do.SysRole{
			Code: input.Code, Name: input.Name, Description: input.Description,
			Status: input.Status, DataScopeType: input.DataScopeType,
		}).InsertAndGetId()
		if err != nil {
			return err
		}
		for _, deptID := range input.DeptIDs {
			if _, err = tx.Model(dao.SysRoleDept.Table()).Data(do.SysRoleDept{RoleId: roleID, DeptId: deptID}).Insert(); err != nil {
				return err
			}
		}
		return s.policy.ReplaceRolePermissions(ctx, tx, input.Code, input.PermissionCodes)
	})
	if err != nil {
		if dberr.IsDuplicateKey(err) {
			return 0, gerror.NewCode(consts.CodeConflict, "角色编码已存在")
		}
		return 0, err
	}
	if err = s.policy.ReloadAfter(ctx, "role create"); err != nil {
		return 0, err
	}
	s.record(ctx, "role.create", roleID, nil)
	return roleID, nil
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) error {
	if err := authz.RequireSuperAdmin(ctx); err != nil {
		return err
	}
	var row entity.SysRole
	if err := dao.SysRole.Ctx(ctx).Where(dao.SysRole.Columns().Id, id).Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if row.Id == 0 {
		return gerror.NewCode(consts.CodeNotFound, "角色不存在")
	}
	if _, err := dao.SysRole.Ctx(ctx).Where(dao.SysRole.Columns().Id, id).Data(do.SysRole{
		Name: input.Name, Description: input.Description, Status: input.Status,
	}).Update(); err != nil {
		return err
	}
	s.record(ctx, "role.update", id, nil)
	return nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if err := authz.RequireSuperAdmin(ctx); err != nil {
		return err
	}
	var row entity.SysRole
	if err := dao.SysRole.Ctx(ctx).Where(dao.SysRole.Columns().Id, id).Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if row.Id == 0 {
		return gerror.NewCode(consts.CodeNotFound, "角色不存在")
	}
	if row.Code == policy.SuperAdminRole {
		return gerror.NewCode(consts.CodeConflict, "不能删除超级管理员角色")
	}
	users, err := s.policy.UsersForRole(ctx, row.Code)
	if err != nil {
		return err
	}
	if len(users) > 0 {
		return gerror.NewCode(consts.CodeConflict, "角色仍被用户使用，不能删除")
	}
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := tx.Model(dao.SysRoleDept.Table()).Where(dao.SysRoleDept.Columns().RoleId, id).Delete(); err != nil {
			return err
		}
		if err := s.policy.ReplaceRolePermissions(ctx, tx, row.Code, nil); err != nil {
			return err
		}
		_, err := tx.Model(dao.SysRole.Table()).Where(dao.SysRole.Columns().Id, id).Delete()
		return err
	})
	if err != nil {
		return err
	}
	if err := s.policy.ReloadAfter(ctx, "role delete"); err != nil {
		return err
	}
	s.record(ctx, "role.delete", id, nil)
	return nil
}

func (s *Service) SetPermissions(ctx context.Context, id int64, codes []string) error {
	if err := authz.RequireSuperAdmin(ctx); err != nil {
		return err
	}
	var row entity.SysRole
	if err := dao.SysRole.Ctx(ctx).Where(dao.SysRole.Columns().Id, id).Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if row.Id == 0 {
		return gerror.NewCode(consts.CodeNotFound, "角色不存在")
	}
	if row.Code == policy.SuperAdminRole {
		return gerror.NewCode(consts.CodeConflict, "超级管理员角色权限不可修改")
	}
	if err := s.ensurePermissions(ctx, codes); err != nil {
		return err
	}
	err := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		return s.policy.ReplaceRolePermissions(ctx, tx, row.Code, codes)
	})
	if err != nil {
		return err
	}
	if err := s.policy.ReloadAfter(ctx, "role permission update"); err != nil {
		return err
	}
	s.record(ctx, "role.permissions", id, map[string]any{"count": len(codes)})
	return nil
}

func (s *Service) SetDataScope(ctx context.Context, id int64, dataScopeType string, deptIDs []int64) error {
	if err := authz.RequireSuperAdmin(ctx); err != nil {
		return err
	}
	var row entity.SysRole
	if err := dao.SysRole.Ctx(ctx).Where(dao.SysRole.Columns().Id, id).Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if row.Id == 0 {
		return gerror.NewCode(consts.CodeNotFound, "角色不存在")
	}
	if row.Code == policy.SuperAdminRole {
		return gerror.NewCode(consts.CodeConflict, "超级管理员数据范围不可修改")
	}
	if !validDataScope(dataScopeType) {
		return gerror.NewCode(consts.CodeValidationFailed, "非法数据范围")
	}
	if dataScopeType == scope.TypeCustomDepts {
		if err := s.ensureDepts(ctx, deptIDs); err != nil {
			return err
		}
	} else {
		deptIDs = nil
	}
	err := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := tx.Model(dao.SysRole.Table()).Where(dao.SysRole.Columns().Id, id).Data(do.SysRole{
			DataScopeType: dataScopeType,
		}).Update(); err != nil {
			return err
		}
		if _, err := tx.Model(dao.SysRoleDept.Table()).Where(dao.SysRoleDept.Columns().RoleId, id).Delete(); err != nil {
			return err
		}
		for _, deptID := range deptIDs {
			if _, err := tx.Model(dao.SysRoleDept.Table()).Data(do.SysRoleDept{RoleId: id, DeptId: deptID}).Insert(); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.record(ctx, "role.data_scope", id, map[string]any{"type": dataScopeType, "deptIds": deptIDs})
	return nil
}

func (s *Service) ensurePermissions(ctx context.Context, codes []string) error {
	if len(codes) == 0 {
		return nil
	}
	codes = uniqueStrings(codes)
	count, err := dao.SysPermission.Ctx(ctx).WhereIn(dao.SysPermission.Columns().Code, codes).Count()
	if err != nil {
		return err
	}
	if count != len(codes) {
		return gerror.NewCode(consts.CodeValidationFailed, "包含不存在的权限")
	}
	return nil
}

func (s *Service) ensureDepts(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	ids = uniqueInt64(ids)
	count, err := dao.SysDept.Ctx(ctx).WhereIn(dao.SysDept.Columns().Id, ids).Count()
	if err != nil {
		return err
	}
	if count != len(ids) {
		return gerror.NewCode(consts.CodeValidationFailed, "包含不存在的部门")
	}
	return nil
}

func (s *Service) record(ctx context.Context, action string, id int64, detail any) {
	actor, _ := reqctx.UserFrom(ctx)
	if actor == nil || s.audit == nil {
		return
	}
	_ = s.audit.Record(ctx, audit.Event{
		ActorID:       actor.ID,
		ActorUsername: actor.Username,
		Action:        action,
		Resource:      "role",
		ResourceID:    strconv.FormatInt(id, 10),
		Result:        "success",
		Detail:        detail,
	})
}

func validDataScope(value string) bool {
	switch value {
	case scope.TypeAll, scope.TypeSelf, scope.TypeDept, scope.TypeDeptAndChildren, scope.TypeCustomDepts:
		return true
	}
	return false
}

func uniqueStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

func uniqueInt64(values []int64) []int64 {
	seen := make(map[int64]struct{}, len(values))
	result := make([]int64, 0, len(values))
	for _, value := range values {
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

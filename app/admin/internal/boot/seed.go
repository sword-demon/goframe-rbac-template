package boot

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/do"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/entity"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/auth"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/container"
)

type permissionSeed struct {
	Code      string
	Type      string
	Name      string
	Path      string
	Component string
	Icon      string
	Sort      int
	Visible   int
	Parent    int64
}

// Seed creates the baseline departments, roles, permissions, admin user and
// Casbin policies. It is idempotent: existing rows are reused. The caller must
// configure the database and initialize container first.
func Seed(ctx context.Context, password string) error {
	rootDeptID, err := ensureDept(ctx, "ROOT", "总部", 0, 1)
	if err != nil {
		return err
	}
	if _, err = ensureDept(ctx, "HQ", "总部办公室", rootDeptID, 1); err != nil {
		return err
	}
	if _, err = ensureRole(ctx, "super_admin", "超级管理员", "拥有全部功能权限与数据权限", "ALL"); err != nil {
		return err
	}

	systemMenuID, err := ensurePermission(ctx, permissionSeed{
		Code: "menu:system", Type: "menu", Name: "系统管理", Path: "/system", Component: "Layout", Icon: "Setting", Sort: 1, Visible: 1,
	})
	if err != nil {
		return err
	}
	userMenuID, err := ensurePermission(ctx, permissionSeed{Code: "menu:system:user", Type: "menu", Name: "用户管理", Path: "/system/user", Component: "system/user/index", Icon: "User", Sort: 1, Visible: 1, Parent: systemMenuID})
	if err != nil {
		return err
	}
	roleMenuID, err := ensurePermission(ctx, permissionSeed{Code: "menu:system:role", Type: "menu", Name: "角色管理", Path: "/system/role", Component: "system/role/index", Icon: "UserFilled", Sort: 2, Visible: 1, Parent: systemMenuID})
	if err != nil {
		return err
	}
	menuMenuID, err := ensurePermission(ctx, permissionSeed{Code: "menu:system:menu", Type: "menu", Name: "菜单管理", Path: "/system/menu", Component: "system/menu/index", Icon: "Menu", Sort: 3, Visible: 1, Parent: systemMenuID})
	if err != nil {
		return err
	}
	deptMenuID, err := ensurePermission(ctx, permissionSeed{Code: "menu:system:dept", Type: "menu", Name: "部门管理", Path: "/system/dept", Component: "system/dept/index", Icon: "OfficeBuilding", Sort: 4, Visible: 1, Parent: systemMenuID})
	if err != nil {
		return err
	}
	auditMenuID, err := ensurePermission(ctx, permissionSeed{Code: "menu:system:audit", Type: "menu", Name: "审计日志", Path: "/system/audit", Component: "system/audit/index", Icon: "Document", Sort: 5, Visible: 1, Parent: systemMenuID})
	if err != nil {
		return err
	}

	actions := []struct {
		parent int64
		code   string
		typ    string
		name   string
	}{
		{userMenuID, "user:list", "button", "查询用户"},
		{userMenuID, "user:create", "button", "新增用户"},
		{userMenuID, "user:update", "button", "编辑用户"},
		{userMenuID, "user:delete", "button", "删除用户"},
		{userMenuID, "user:assign", "button", "分配角色与部门"},
		{roleMenuID, "role:list", "button", "查询角色"},
		{roleMenuID, "role:create", "button", "新增角色"},
		{roleMenuID, "role:update", "button", "编辑角色"},
		{roleMenuID, "role:delete", "button", "删除角色"},
		{roleMenuID, "role:assign", "button", "分配权限与数据范围"},
		{menuMenuID, "permission:list", "button", "查询权限"},
		{menuMenuID, "permission:create", "button", "新增权限"},
		{menuMenuID, "permission:update", "button", "编辑权限"},
		{menuMenuID, "permission:delete", "button", "删除权限"},
		{deptMenuID, "dept:list", "button", "查询部门"},
		{deptMenuID, "dept:create", "button", "新增部门"},
		{deptMenuID, "dept:update", "button", "编辑部门"},
		{deptMenuID, "dept:delete", "button", "删除部门"},
		{deptMenuID, "dept:move", "button", "移动部门"},
		{auditMenuID, "audit:list", "api", "查询审计日志"},
		{0, "sensitive:view", "api", "查看敏感字段明文"},
	}
	for i, action := range actions {
		if _, err = ensurePermission(ctx, permissionSeed{
			Code: action.code, Type: action.typ, Name: action.name, Sort: i + 1, Visible: 0, Parent: action.parent,
		}); err != nil {
			return err
		}
	}

	adminID, err := ensureAdmin(ctx, password)
	if err != nil {
		return err
	}
	if _, err = ensureUserDept(ctx, adminID, rootDeptID); err != nil {
		return err
	}
	if err = ensureCasbinPolicy(ctx, "g", []string{fmt.Sprintf("%d", adminID), "super_admin"}); err != nil {
		return err
	}
	if err = ensureCasbinPolicy(ctx, "p", []string{"super_admin", "*"}); err != nil {
		return err
	}
	return container.Policy.Reload(ctx)
}

func ensureDept(ctx context.Context, code, name string, parentID int64, sort int) (int64, error) {
	var row entity.SysDept
	if err := dao.SysDept.Ctx(ctx).Where(dao.SysDept.Columns().Code, code).Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	if row.Id > 0 {
		return row.Id, nil
	}
	return dao.SysDept.Ctx(ctx).Data(do.SysDept{
		ParentId: parentID,
		Name:     name,
		Code:     code,
		Sort:     sort,
		Status:   1,
	}).InsertAndGetId()
}

func ensureRole(ctx context.Context, code, name, description, dataScope string) (int64, error) {
	var row entity.SysRole
	if err := dao.SysRole.Ctx(ctx).Where(dao.SysRole.Columns().Code, code).Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	if row.Id > 0 {
		return row.Id, nil
	}
	return dao.SysRole.Ctx(ctx).Data(do.SysRole{
		Code:          code,
		Name:          name,
		Description:   description,
		Status:        1,
		DataScopeType: dataScope,
	}).InsertAndGetId()
}

func ensurePermission(ctx context.Context, seed permissionSeed) (int64, error) {
	var row entity.SysPermission
	if err := dao.SysPermission.Ctx(ctx).Where(dao.SysPermission.Columns().Code, seed.Code).Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	if row.Id > 0 {
		return row.Id, nil
	}
	return dao.SysPermission.Ctx(ctx).Data(do.SysPermission{
		ParentId:  seed.Parent,
		Type:      seed.Type,
		Code:      seed.Code,
		Name:      seed.Name,
		Path:      seed.Path,
		Component: seed.Component,
		Icon:      seed.Icon,
		Sort:      seed.Sort,
		Visible:   seed.Visible,
		Status:    1,
	}).InsertAndGetId()
}

func ensureAdmin(ctx context.Context, password string) (int64, error) {
	var row entity.SysUser
	if err := dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Username, "admin").Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	if row.Id > 0 {
		return row.Id, nil
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return 0, err
	}
	return dao.SysUser.Ctx(ctx).Data(do.SysUser{
		Username:           "admin",
		PasswordHash:       hash,
		Nickname:           "Administrator",
		Status:             1,
		MustChangePassword: 1,
		FailedLoginCount:   0,
	}).InsertAndGetId()
}

func ensureUserDept(ctx context.Context, userID, deptID int64) (int64, error) {
	var row entity.SysUserDept
	if err := dao.SysUserDept.Ctx(ctx).
		Where(dao.SysUserDept.Columns().UserId, userID).
		Where(dao.SysUserDept.Columns().DeptId, deptID).
		Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	if row.UserId > 0 {
		return 1, nil
	}
	_, err := dao.SysUserDept.Ctx(ctx).Data(do.SysUserDept{
		UserId: userID,
		DeptId: deptID,
	}).Insert()
	return 1, err
}

func ensureCasbinPolicy(ctx context.Context, ptype string, rule []string) error {
	query := dao.CasbinRule.Ctx(ctx).Where(dao.CasbinRule.Columns().Ptype, ptype)
	for i, value := range rule {
		query = query.Where(fmt.Sprintf("v%d", i), value)
	}
	count, err := query.Count()
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	data := do.CasbinRule{Ptype: ptype}
	values := []string{"", "", "", "", "", ""}
	copy(values, rule)
	data.V0 = values[0]
	data.V1 = values[1]
	data.V2 = values[2]
	data.V3 = values[3]
	data.V4 = values[4]
	data.V5 = values[5]
	_, err = dao.CasbinRule.Ctx(ctx).Data(data).Insert()
	return err
}

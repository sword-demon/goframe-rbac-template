package boot

import (
	"context"
	"database/sql"
	"errors"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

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
	if err := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		return seedBaseline(ctx, tx, password)
	}); err != nil {
		return gerror.Wrap(err, "seed baseline")
	}
	return container.Policy.Reload(ctx)
}

func seedBaseline(ctx context.Context, tx gdb.TX, password string) error {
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
	dictMenuID, err := ensurePermission(ctx, permissionSeed{Code: "menu:system:dict", Type: "menu", Name: "数据字典", Path: "/system/dict", Component: "system/dict/index", Icon: "Collection", Sort: 6, Visible: 1, Parent: systemMenuID})
	if err != nil {
		return err
	}
	configMenuID, err := ensurePermission(ctx, permissionSeed{Code: "menu:system:config", Type: "menu", Name: "系统参数", Path: "/system/config", Component: "system/config/index", Icon: "Tools", Sort: 7, Visible: 1, Parent: systemMenuID})
	if err != nil {
		return err
	}
	rankMenuID, err := ensurePermission(ctx, permissionSeed{Code: "menu:system:rank", Type: "menu", Name: "职级管理", Path: "/system/rank", Component: "system/rank/index", Icon: "Medal", Sort: 8, Visible: 1, Parent: systemMenuID})
	if err != nil {
		return err
	}
	postMenuID, err := ensurePermission(ctx, permissionSeed{Code: "menu:system:post", Type: "menu", Name: "岗位管理", Path: "/system/post", Component: "system/post/index", Icon: "Postcard", Sort: 9, Visible: 1, Parent: systemMenuID})
	if err != nil {
		return err
	}
	regionMenuID, err := ensurePermission(ctx, permissionSeed{Code: "menu:system:region", Type: "menu", Name: "行政区划", Path: "/system/region", Component: "system/region/index", Icon: "MapLocation", Sort: 10, Visible: 1, Parent: systemMenuID})
	if err != nil {
		return err
	}
	// Menu sorts are append-only: an existing installation keeps the values it
	// already has, so a new entry is added after the last one instead of
	// renumbering its neighbours.
	jobMenuID, err := ensurePermission(ctx, permissionSeed{Code: "menu:system:job", Type: "menu", Name: "任务调度", Path: "/system/job", Component: "system/job/index", Icon: "Timer", Sort: 11, Visible: 1, Parent: systemMenuID})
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
		{dictMenuID, "dict:list", "button", "查询数据字典"},
		{dictMenuID, "dict:create", "button", "新增数据字典"},
		{dictMenuID, "dict:update", "button", "编辑数据字典"},
		{dictMenuID, "dict:delete", "button", "删除数据字典"},
		{configMenuID, "config:list", "button", "查询系统参数"},
		{configMenuID, "config:create", "button", "新增系统参数"},
		{configMenuID, "config:update", "button", "编辑系统参数"},
		{configMenuID, "config:delete", "button", "删除系统参数"},
		{rankMenuID, "rank:list", "button", "查询职级"},
		{rankMenuID, "rank:create", "button", "新增职级"},
		{rankMenuID, "rank:update", "button", "编辑职级"},
		{rankMenuID, "rank:delete", "button", "删除职级"},
		{postMenuID, "post:list", "button", "查询岗位"},
		{postMenuID, "post:create", "button", "新增岗位"},
		{postMenuID, "post:update", "button", "编辑岗位"},
		{postMenuID, "post:delete", "button", "删除岗位"},
		{regionMenuID, "region:list", "button", "查询行政区划"},
		{0, "sensitive:view", "api", "查看敏感字段明文"},
		// Appended rather than inserted so the sort values of the rows above stay
		// what an existing database already holds. The 任务调度 actions are `api`
		// rows like `audit:list`: the menu model has no separate button node for
		// them, and v-permission reads whatever code /auth/me returns, so a second
		// row per action would only make the grant tree noisier.
		{jobMenuID, "job:list", "api", "查询任务调度"},
		// The editor's and the runner's codes, appended for the same reason. The
		// menu model needs no separate button row for either: a screen gates an
		// action on the code, and the kind of row carrying it does not change what
		// `v-permission` sees.
		{jobMenuID, "job:update", "api", "编辑任务调度"},
		{jobMenuID, "job:run", "api", "立即执行任务"},
	}
	for i, action := range actions {
		if _, err = ensurePermission(ctx, permissionSeed{
			Code: action.code, Type: action.typ, Name: action.name, Sort: i + 1, Visible: 0, Parent: action.parent,
		}); err != nil {
			return err
		}
	}

	if err = runGeneratedSeeders(ctx, tx); err != nil {
		return err
	}

	if err = seedReferenceData(ctx, tx); err != nil {
		return err
	}
	adminID, err := ensureAdmin(ctx, password)
	if err != nil {
		return err
	}
	if _, err = ensureUserDept(ctx, adminID, rootDeptID); err != nil {
		return err
	}
	if err = container.Policy.EnsureUserRole(ctx, tx, adminID, "super_admin"); err != nil {
		return err
	}
	return container.Policy.EnsureRolePermission(ctx, tx, "super_admin", "*")
}

func seedReferenceData(ctx context.Context, tx gdb.TX) error {
	if err := ensureConfig(ctx, "audit.retentionDays", "180", "int", "system", "审计日志保留天数", 1, 0); err != nil {
		return err
	}
	if err := ensureConfig(ctx, "system.name", "RBAC 管理后台", "string", "system", "系统名称", 1, 1); err != nil {
		return err
	}
	dictTypeID, err := ensureDictType(ctx, "notice_type", "通知类型", 1, "示例字典，供业务页面演示")
	if err != nil {
		return err
	}
	for _, item := range []struct {
		label string
		value string
		sort  int
	}{
		{label: "通知", value: "notice", sort: 1},
		{label: "公告", value: "announcement", sort: 2},
	} {
		if err = ensureDictItem(ctx, dictTypeID, item.label, item.value, item.sort); err != nil {
			return err
		}
	}
	for _, rank := range []struct {
		code string
		name string
		sort int
	}{
		{code: "P5", name: "初级", sort: 1},
		{code: "P6", name: "中级", sort: 2},
		{code: "M1", name: "主管", sort: 3},
	} {
		if _, err = ensureRank(ctx, rank.code, rank.name, rank.sort); err != nil {
			return err
		}
	}
	for _, post := range []struct {
		code string
		name string
		sort int
	}{
		{code: "MANAGER", name: "部门经理", sort: 1},
		{code: "STAFF", name: "职员", sort: 2},
	} {
		if _, err = ensurePost(ctx, post.code, post.name, post.sort); err != nil {
			return err
		}
	}
	return seedRegions(ctx, tx)
}

func ensureConfig(ctx context.Context, key, value, valueType, group, name string, builtin, public int) error {
	var row entity.SysConfig
	if err := dao.SysConfig.Ctx(ctx).Where(dao.SysConfig.Columns().ConfigKey, key).Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if row.Id > 0 {
		return nil
	}
	_, err := dao.SysConfig.Ctx(ctx).Data(do.SysConfig{
		ConfigKey:   key,
		ConfigValue: value,
		ValueType:   valueType,
		GroupName:   group,
		Name:        name,
		Builtin:     builtin,
		Public:      public,
	}).Insert()
	return err
}

func ensureDictType(ctx context.Context, code, name string, status int, remark string) (int64, error) {
	var row entity.SysDictType
	if err := dao.SysDictType.Ctx(ctx).Where(dao.SysDictType.Columns().Code, code).Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	if row.Id > 0 {
		return row.Id, nil
	}
	return dao.SysDictType.Ctx(ctx).Data(do.SysDictType{
		Code: code, Name: name, Status: status, Remark: remark,
	}).InsertAndGetId()
}

func ensureDictItem(ctx context.Context, typeID int64, label, value string, sort int) error {
	var row entity.SysDictItem
	if err := dao.SysDictItem.Ctx(ctx).
		Where(dao.SysDictItem.Columns().TypeId, typeID).
		Where(dao.SysDictItem.Columns().Value, value).
		Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if row.Id > 0 {
		return nil
	}
	_, err := dao.SysDictItem.Ctx(ctx).Data(do.SysDictItem{
		TypeId: typeID, Label: label, Value: value, Sort: sort, Status: 1,
	}).Insert()
	return err
}

func ensureRank(ctx context.Context, code, name string, sort int) (int64, error) {
	var row entity.SysRank
	if err := dao.SysRank.Ctx(ctx).Where(dao.SysRank.Columns().Code, code).Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	if row.Id > 0 {
		return row.Id, nil
	}
	return dao.SysRank.Ctx(ctx).Data(do.SysRank{
		Code: code, Name: name, Sort: sort, Status: 1,
	}).InsertAndGetId()
}

func ensurePost(ctx context.Context, code, name string, sort int) (int64, error) {
	var row entity.SysPost
	if err := dao.SysPost.Ctx(ctx).Where(dao.SysPost.Columns().Code, code).Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	if row.Id > 0 {
		return row.Id, nil
	}
	return dao.SysPost.Ctx(ctx).Data(do.SysPost{
		Code: code, Name: name, Sort: sort, Status: 1,
	}).InsertAndGetId()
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

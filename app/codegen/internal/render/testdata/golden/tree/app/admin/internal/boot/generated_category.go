package boot

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/entity"
)

func init() {
	RegisterSeeder(seedCategory)
}

func seedCategory(ctx context.Context, _ gdb.TX) error {
	var parent entity.SysPermission
	if err := dao.SysPermission.Ctx(ctx).
		Where(dao.SysPermission.Columns().Code, "menu:system").
		Scan(&parent); err != nil {
		return err
	}
	sort := 0
	if sort == 0 {
		var last entity.SysPermission
		if err := dao.SysPermission.Ctx(ctx).
			Where(dao.SysPermission.Columns().ParentId, parent.Id).
			OrderDesc(dao.SysPermission.Columns().Sort).
			Limit(1).
			Scan(&last); err != nil {
			return err
		}
		sort = last.Sort + 1
	}
	menuID, err := ensurePermission(ctx, permissionSeed{
		Code:      "menu:system:category",
		Type:      "menu",
		Name:      "分类",
		Path:      "/system/category",
		Component: "system/category/index",
		Icon:      "Grid",
		Sort:      sort,
		Visible:   1,
		Parent:    parent.Id,
	})
	if err != nil {
		return err
	}
	actions := []struct {
		code string
		name string
	}{
		{code: "category:list", name: "查询分类"},
		{code: "category:create", name: "新增分类"},
		{code: "category:update", name: "编辑分类"},
		{code: "category:delete", name: "删除分类"},
	}
	for i, action := range actions {
		if _, err = ensurePermission(ctx, permissionSeed{
			Code: action.code, Type: "button", Name: action.name, Sort: i + 1, Visible: 0, Parent: menuID,
		}); err != nil {
			return err
		}
	}
	return nil
}

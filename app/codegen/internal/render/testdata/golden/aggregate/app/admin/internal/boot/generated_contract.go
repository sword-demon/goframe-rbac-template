package boot

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/entity"
)

func init() {
	RegisterSeeder(seedContract)
}

func seedContract(ctx context.Context, _ gdb.TX) error {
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
		Code:      "menu:system:contract",
		Type:      "menu",
		Name:      "合同",
		Path:      "/system/contract",
		Component: "system/contract/index",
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
		{code: "contract:list", name: "查询合同"},
		{code: "contract:create", name: "新增合同"},
		{code: "contract:update", name: "编辑合同"},
		{code: "contract:delete", name: "删除合同"},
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

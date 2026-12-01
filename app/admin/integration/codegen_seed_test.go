//go:build integration

package integration_test

import (
	"context"
	"testing"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/boot"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/do"
)

// TestGeneratedSeederWritesMenuAndPermission makes the seed extension point
// real: a seeder registered from init runs inside the baseline transaction and
// inserts the menu row plus its permission row, the pair a generated module
// needs. The fixture is idempotent and stays inert for the rest of the run so
// other seed tests see only baseline rows.
func TestGeneratedSeederWritesMenuAndPermission(t *testing.T) {
	const (
		menuCode       = "codegen:fixture"
		permissionCode = "codegen:fixture:list"
	)
	enabled := true

	boot.RegisterSeeder(func(ctx context.Context, tx gdb.TX) error {
		if !enabled {
			return nil
		}
		count, err := tx.Model(dao.SysPermission.Table()).
			Where(dao.SysPermission.Columns().Code, menuCode).
			Count()
		if err != nil || count > 0 {
			return err
		}
		menuID, err := tx.Model(dao.SysPermission.Table()).Data(do.SysPermission{
			ParentId:  0,
			Type:      "menu",
			Code:      menuCode,
			Name:      "Codegen fixture",
			Path:      "/system/codegen-fixture",
			Component: "system/codegen-fixture/index",
			Sort:      999,
		}).InsertAndGetId()
		if err != nil {
			return err
		}
		_, err = tx.Model(dao.SysPermission.Table()).Data(do.SysPermission{
			ParentId: menuID,
			Type:     "button",
			Code:     permissionCode,
			Name:     "List",
			Sort:     1,
		}).Insert()
		return err
	})
	t.Cleanup(func() {
		enabled = false
		if _, err := execSQL("DELETE FROM sys_permission WHERE code IN (?, ?)", menuCode, permissionCode); err != nil {
			t.Errorf("delete fixture menu and permission: %v", err)
		}
	})

	for range 2 {
		if err := boot.Seed(context.Background(), seedAdminPassword); err != nil {
			t.Fatalf("seed: %v", err)
		}
		if got := dbCount(t, "SELECT COUNT(*) FROM sys_permission WHERE code = ?", menuCode); got != 1 {
			t.Fatalf("menu rows = %d, want 1", got)
		}
		if got := dbCount(t, "SELECT COUNT(*) FROM sys_permission WHERE code = ?", permissionCode); got != 1 {
			t.Fatalf("permission rows = %d, want 1", got)
		}
	}
}

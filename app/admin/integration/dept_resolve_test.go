//go:build integration

package integration_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/do"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/dept"
)

func TestDepartmentSpreadsheetResolution(t *testing.T) {
	var (
		ctx   = context.Background()
		admin = adminSession(t)
		id    = createDept(t, admin, 0, uniqueCode("resolve_dept"))
		name  = dbValue(t, "SELECT name FROM sys_dept WHERE id = ?", id).String()
	)
	for _, raw := range []string{fmt.Sprint(id), name, "  " + name + "  "} {
		got, err := dept.ResolveByNameOrID(ctx, raw)
		if err != nil || got != id {
			t.Fatalf("ResolveByNameOrID(%q) = %d, %v; want %d", raw, got, err, id)
		}
	}

	for _, tc := range []struct {
		name string
		raw  string
		code int
	}{
		{"empty", " \t ", consts.CodeValidationFailed.Code()},
		{"missing id", "9223372036854775807", consts.CodeNotFound.Code()},
		{"missing name", uniqueCode("missing_department"), consts.CodeNotFound.Code()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := dept.ResolveByNameOrID(ctx, tc.raw)
			if got != 0 || err == nil || gerror.Code(err).Code() != tc.code {
				t.Fatalf("ResolveByNameOrID(%q) = %d, %v; want code %d", tc.raw, got, err, tc.code)
			}
		})
	}

	// Names are not unique across the organization; a spreadsheet must never
	// silently choose one of two matching departments.
	otherID := createDept(t, admin, 0, uniqueCode("resolve_duplicate"))
	if _, err := dao.SysDept.Ctx(ctx).WherePri(otherID).Data(do.SysDept{Name: name}).Update(); err != nil {
		t.Fatal(err)
	}
	got, err := dept.ResolveByNameOrID(ctx, name)
	if got != 0 || err == nil || gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("ambiguous name = %d, %v; want RESOURCE_CONFLICT", got, err)
	}
	if _, err = dao.SysDept.Ctx(ctx).WherePri(otherID).Delete(); err != nil {
		t.Fatal(err)
	}
	if got, err = dept.ResolveByNameOrID(ctx, name); err != nil || got != id {
		t.Fatalf("name after soft delete = %d, %v; want %d", got, err, id)
	}
}

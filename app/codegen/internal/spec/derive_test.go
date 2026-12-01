package spec

import (
	"testing"

	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/schema"
)

func column(name, dbType string) schema.Column {
	return schema.Column{Name: name, DBType: dbType}
}

func demoTable() schema.Table {
	return schema.Table{
		Name:    "sys_demo",
		Comment: "示例",
		Columns: []schema.Column{
			{Name: "id", DBType: "bigint", Primary: true, AutoIncrement: true},
			{Name: "name", DBType: "varchar", Length: 64, Comment: "名称"},
			{Name: "status", DBType: "tinyint", Comment: "状态"},
			{Name: "sort", DBType: "int", Comment: "排序"},
			{Name: "remark", DBType: "varchar", Length: 255, Comment: "备注"},
			{Name: "created_at", DBType: "datetime"},
			{Name: "updated_at", DBType: "datetime"},
			{Name: "deleted_at", DBType: "bigint"},
		},
	}
}

func TestDeriveDemoSpec(t *testing.T) {
	got, problems := Derive(demoTable(), "demo")
	if len(problems) != 0 {
		t.Fatalf("problems = %+v, want none", problems)
	}
	if got.Version != 1 || got.Module != "demo" || got.Table != "sys_demo" {
		t.Fatalf("header = %+v", got)
	}
	if got.Route != "/demos" {
		t.Fatalf("route = %q, want /demos", got.Route)
	}
	if got.Menu.Name != "示例" || got.Menu.Parent != "menu:system" || got.Menu.Icon != "Grid" {
		t.Fatalf("menu = %+v", got.Menu)
	}
	if len(got.Permissions) != 4 || got.Permissions[0] != "demo:list" {
		t.Fatalf("permissions = %v", got.Permissions)
	}
	if len(got.Fields) != 4 {
		t.Fatalf("fields = %+v, want name/status/sort/remark", got.Fields)
	}

	name := got.Fields[0]
	if name.Column != "name" || name.Label != "名称" || name.Control != "input" ||
		!name.Required || name.MaxLength != 64 || !name.List || !name.Form || name.Query != "like" {
		t.Fatalf("name field = %+v", name)
	}
	status := got.Fields[1]
	if status.Column != "status" || status.Control != "switch" || status.Query != "eq" {
		t.Fatalf("status field = %+v", status)
	}
	sort := got.Fields[2]
	if sort.Column != "sort" || sort.Control != "number" {
		t.Fatalf("sort field = %+v", sort)
	}
	remark := got.Fields[3]
	if remark.Column != "remark" || remark.Control != "textarea" || remark.MaxLength != 255 {
		t.Fatalf("remark field = %+v", remark)
	}
}

func TestDeriveTreatsDefaultAsOptional(t *testing.T) {
	table := demoTable()
	table.Columns[1].HasDefault = true
	table.Columns[1].Default = "未命名"
	got, problems := Derive(table, "demo")
	if HasErrors(problems) {
		t.Fatalf("problems = %+v", problems)
	}
	name, ok := got.Field("name")
	if !ok || name.Required {
		t.Fatalf("name field = %+v, want a column default to make it optional", name)
	}
}

func TestDeriveRequiresIdPrimaryKey(t *testing.T) {
	table := demoTable()
	table.Columns = table.Columns[1:]
	_, problems := Derive(table, "demo")
	if !HasErrors(problems) {
		t.Fatalf("problems = %+v, want an id primary-key error", problems)
	}
}

func TestDeriveMapsJSONToTextarea(t *testing.T) {
	table := demoTable()
	table.Columns = append(table.Columns, schema.Column{Name: "payload", DBType: "json", Comment: "载荷"})
	got, problems := Derive(table, "demo")
	if HasErrors(problems) {
		t.Fatalf("problems = %+v", problems)
	}
	field, ok := got.Field("payload")
	if !ok || field.Control != "textarea" {
		t.Fatalf("payload field = %+v, %v; want textarea", field, ok)
	}
}

func TestDeriveWarnsUnknownType(t *testing.T) {
	table := demoTable()
	table.Columns = append(table.Columns, schema.Column{Name: "location", DBType: "geometry", Comment: "位置"})
	got, problems := Derive(table, "demo")
	if HasErrors(problems) {
		t.Fatalf("problems = %+v, want warnings only", problems)
	}
	if len(problems) != 1 || !problems[0].Warning {
		t.Fatalf("problems = %+v, want one warning", problems)
	}
	field, ok := got.Field("location")
	if !ok || field.Control != "input" {
		t.Fatalf("location field = %+v, %v", field, ok)
	}
}

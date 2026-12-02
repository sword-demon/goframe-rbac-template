package spec

import (
	"testing"

	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/schema"
)

func TestCompareReportsAddedAndDroppedColumns(t *testing.T) {
	table := demoTable()
	derived, _ := Derive(table, "demo")

	table.Columns = append(table.Columns, schema.Column{Name: "phone", DBType: "varchar", Length: 32})
	table.Columns = slicesWithout(table.Columns, "remark")

	changes := Compare(derived, table)
	if len(changes) != 2 {
		t.Fatalf("changes = %+v, want one added and one dropped", changes)
	}
	if changes[0].Column != "phone" || !changes[0].Added {
		t.Fatalf("first change = %+v, want phone added", changes[0])
	}
	if changes[1].Column != "remark" || changes[1].Added {
		t.Fatalf("second change = %+v, want remark dropped", changes[1])
	}
}

func TestCompareIgnoresInfrastructureColumns(t *testing.T) {
	table := demoTable()
	table.Columns = append(table.Columns,
		schema.Column{Name: "dept_id", DBType: "bigint"},
		schema.Column{Name: "created_by", DBType: "bigint"},
	)
	derived, _ := Derive(table, "demo")
	if changes := Compare(derived, table); len(changes) != 0 {
		t.Fatalf("changes = %+v, want none", changes)
	}
}

func TestMergeAppendsNewColumnsAndKeepsSettings(t *testing.T) {
	table := demoTable()
	current, _ := Derive(table, "demo")
	current.Route = "/custom"
	current.Audit = true
	current.Menu.Name = "自定义"
	for i := range current.Fields {
		if current.Fields[i].Column == "name" {
			current.Fields[i].Label = "标题"
			current.Fields[i].MaxLength = 10
		}
	}

	table.Columns = append(table.Columns, schema.Column{Name: "phone", DBType: "varchar", Length: 32, Comment: "电话"})
	merged, changes := Merge(current, table, false)

	if len(changes) != 1 || changes[0].Column != "phone" || !changes[0].Added {
		t.Fatalf("changes = %+v, want phone added", changes)
	}
	if merged.Route != "/custom" || !merged.Audit || merged.Menu.Name != "自定义" {
		t.Fatalf("header was not preserved: %+v", merged)
	}
	name, _ := merged.Field("name")
	if name.Label != "标题" || name.MaxLength != 10 {
		t.Fatalf("existing field was not preserved: %+v", name)
	}
	phone, ok := merged.Field("phone")
	if !ok || phone.Label != "电话" || phone.Control != "input" {
		t.Fatalf("phone field = %+v, %v", phone, ok)
	}
}

func TestMergeKeepsDroppedColumnsUnlessConfirmed(t *testing.T) {
	table := demoTable()
	current, _ := Derive(table, "demo")

	table.Columns = slicesWithout(table.Columns, "remark")
	merged, changes := Merge(current, table, false)
	if _, ok := merged.Field("remark"); !ok {
		t.Fatal("a dropped column must not disappear without --drop-columns")
	}
	if len(changes) != 1 || changes[0].Column != "remark" || changes[0].Added {
		t.Fatalf("changes = %+v, want remark reported as dropped", changes)
	}

	dropped, _ := Merge(current, table, true)
	if _, ok := dropped.Field("remark"); ok {
		t.Fatal("--drop-columns should remove the field")
	}
}

func TestMergeDoesNotDuplicateExistingFields(t *testing.T) {
	table := demoTable()
	current, _ := Derive(table, "demo")
	merged, changes := Merge(current, table, false)
	if len(changes) != 0 {
		t.Fatalf("changes = %+v, want none", changes)
	}
	if len(merged.Fields) != len(current.Fields) {
		t.Fatalf("fields = %d, want %d", len(merged.Fields), len(current.Fields))
	}
}

func slicesWithout(columns []schema.Column, name string) []schema.Column {
	out := make([]schema.Column, 0, len(columns))
	for _, column := range columns {
		if column.Name != name {
			out = append(out, column)
		}
	}
	return out
}

package spec

import (
	"strings"
	"testing"

	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/schema"
)

func treeTable() schema.Table {
	table := demoTable()
	table.Columns = append(table.Columns,
		schema.Column{Name: "parent_id", DBType: "bigint", HasDefault: true, Default: "0"},
	)
	return table
}

func childTable() schema.Table {
	return schema.Table{
		Name:    "sys_demo_item",
		Comment: "示例明细",
		Columns: []schema.Column{
			{Name: "id", DBType: "bigint", Primary: true, AutoIncrement: true},
			{Name: "demo_id", DBType: "bigint", HasDefault: true, Default: "0"},
			{Name: "title", DBType: "varchar", Length: 64, Comment: "标题"},
			{Name: "seq", DBType: "int", HasDefault: true, Default: "0", Comment: "序号"},
			{Name: "created_at", DBType: "datetime"},
			{Name: "updated_at", DBType: "datetime"},
			{Name: "deleted_at", DBType: "bigint"},
		},
	}
}

func detailSpec() Spec {
	derived, _ := Derive(demoTable(), "demo")
	derived.Version = 2
	derived.Details = []Detail{{
		Table:      "sys_demo_item",
		ForeignKey: "demo_id",
		Fields: []Field{
			{Column: "title", Label: "标题", Control: "input", MaxLength: 64, List: true, Form: true},
			{Column: "seq", Label: "序号", Control: "number", List: true, Form: true},
		},
	}}
	return derived
}

func TestValidateV1RejectsV2Keys(t *testing.T) {
	derived, _ := Derive(demoTable(), "demo")
	derived.Import = true
	problems := Validate(derived, demoTable())
	if !HasErrors(problems) {
		t.Fatalf("v1 spec with import must be rejected: %+v", problems)
	}
	if !hasMessage(problems, "需要 version: 2") {
		t.Fatalf("problems = %+v, want a version hint", problems)
	}
}

func TestValidateV2AcceptsFlags(t *testing.T) {
	derived, _ := Derive(demoTable(), "demo")
	derived.Version = 2
	derived.Import = true
	derived.Export = true
	derived.BatchField = "status"
	if problems := Validate(derived, demoTable()); HasErrors(problems) {
		t.Fatalf("v2 single-table flags should validate: %+v", problems)
	}
}

func TestValidateV2AcceptsTree(t *testing.T) {
	table := treeTable()
	derived, _ := Derive(table, "demo")
	derived.Version = 2
	derived.Tree = &Tree{ParentColumn: "parent_id"}
	derived.Export = true
	derived.BatchField = "status"
	if problems := Validate(derived, table); HasErrors(problems) {
		t.Fatalf("tree spec should validate: %+v", problems)
	}
}

func TestValidateV2AcceptsDetails(t *testing.T) {
	s := detailSpec()
	children := map[string]schema.Table{"sys_demo_item": childTable()}
	if problems := ValidateAll(s, demoTable(), children, nil); HasErrors(problems) {
		t.Fatalf("detail spec should validate: %+v", problems)
	}
}

func TestValidateV2RejectsIllegalCombinations(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*Spec)
	}{
		{"details with tree", func(s *Spec) { s.Tree = &Tree{ParentColumn: "parent_id"} }},
		{"details with import", func(s *Spec) { s.Import = true }},
		{"details with export", func(s *Spec) { s.Export = true }},
		{"details with batch", func(s *Spec) { s.BatchField = "status" }},
		{"tree with import", func(s *Spec) {
			s.Details = nil
			s.Tree = &Tree{ParentColumn: "parent_id"}
			s.Import = true
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := detailSpec()
			tc.mutate(&s)
			children := map[string]schema.Table{"sys_demo_item": childTable()}
			table := demoTable()
			if s.Tree != nil {
				table = treeTable()
			}
			if !HasErrors(ValidateAll(s, table, children, nil)) {
				t.Fatalf("combination should be rejected: %+v", s)
			}
		})
	}
}

func TestValidateV2RejectsBadDetails(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*Spec)
	}{
		{"missing foreign key", func(s *Spec) { s.Details[0].ForeignKey = "" }},
		{"unknown foreign key", func(s *Spec) { s.Details[0].ForeignKey = "missing_id" }},
		{"missing child table", func(s *Spec) { s.Details[0].Table = "sys_missing" }},
		{"main table as child", func(s *Spec) { s.Details[0].Table = s.Table }},
		{"duplicate child", func(s *Spec) { s.Details = append(s.Details, s.Details[0]) }},
		{"too many children", func(s *Spec) {
			for i := 0; i < 3; i++ {
				s.Details = append(s.Details, s.Details[0])
			}
		}},
		{"empty child fields", func(s *Spec) { s.Details[0].Fields = nil }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := detailSpec()
			tc.mutate(&s)
			children := map[string]schema.Table{"sys_demo_item": childTable()}
			if !HasErrors(ValidateAll(s, demoTable(), children, nil)) {
				t.Fatalf("detail should be rejected: %+v", s.Details)
			}
		})
	}
}

func TestValidateV2RejectsOwnedChildTable(t *testing.T) {
	other := detailSpec()
	other.Module = "other"
	other.Table = "sys_other"
	problems := ValidateAll(detailSpec(), demoTable(), map[string]schema.Table{"sys_demo_item": childTable()}, []Spec{other})
	if !HasErrors(problems) || !hasMessage(problems, "已被模块 other 占用") {
		t.Fatalf("problems = %+v, want an ownership error", problems)
	}
}

func TestValidateV2TreeParentRules(t *testing.T) {
	cases := []struct {
		name   string
		parent string
	}{
		{"missing", "missing_id"},
		{"empty", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			table := treeTable()
			s, _ := Derive(table, "demo")
			s.Version = 2
			s.Tree = &Tree{ParentColumn: tc.parent}
			if !HasErrors(Validate(s, table)) {
				t.Fatalf("parent column %q should be rejected", tc.parent)
			}
		})
	}
}

func TestValidateV2BatchFieldRules(t *testing.T) {
	cases := []struct {
		name  string
		field string
	}{
		{"unknown", "missing"},
		{"not selectable", "name"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, _ := Derive(demoTable(), "demo")
			s.Version = 2
			s.BatchField = tc.field
			if !HasErrors(Validate(s, demoTable())) {
				t.Fatalf("batchField %q should be rejected", tc.field)
			}
		})
	}
}

func TestValidateV2DeptScopeNeedsDeptControl(t *testing.T) {
	table := demoTable()
	table.Columns = append(table.Columns,
		schema.Column{Name: "dept_id", DBType: "bigint", HasDefault: true, Default: "0"},
	)
	base := func() Spec {
		s, _ := Derive(table, "demo")
		s.Version = 2
		s.DataScope = "dept"
		return s
	}
	if problems := Validate(base(), table); !HasErrors(problems) || !hasMessage(problems, "dept_id 声明为表单字段") {
		t.Fatalf("missing dept field problems = %+v", problems)
	}

	withField := func(control string) Spec {
		s := base()
		s.Fields = append(s.Fields, Field{Column: "dept_id", Label: "部门", Control: control, List: true, Form: true})
		return s
	}
	if problems := Validate(withField("select"), table); !HasErrors(problems) {
		t.Fatalf("select without dict must not stand in for a dept control: %+v", problems)
	}
	if problems := Validate(withField("dept"), table); HasErrors(problems) {
		t.Fatalf("dept control should validate: %+v", problems)
	}
}

func TestValidateV2RejectsDuplicateLabels(t *testing.T) {
	s, _ := Derive(demoTable(), "demo")
	s.Version = 2
	s.Fields[1].Label = s.Fields[0].Label
	if !HasErrors(Validate(s, demoTable())) {
		t.Fatal("duplicate labels should be rejected")
	}
}

func TestMergeAllAddsChildColumns(t *testing.T) {
	current := detailSpec()
	child := childTable()
	child.Columns = append(child.Columns, schema.Column{Name: "note", DBType: "varchar", Length: 32, Comment: "说明"})

	merged, changes := MergeAll(current, demoTable(), map[string]schema.Table{child.Name: child}, false)
	if len(changes) != 1 || changes[0].Column != "sys_demo_item.note" || !changes[0].Added {
		t.Fatalf("changes = %+v, want one added child column", changes)
	}
	if len(merged.Details[0].Fields) != 3 || merged.Details[0].Fields[2].Column != "note" {
		t.Fatalf("merged detail fields = %+v", merged.Details[0].Fields)
	}
	if merged.Details[0].Fields[0].Label != "标题" {
		t.Fatalf("existing child settings must be preserved: %+v", merged.Details[0].Fields[0])
	}
}

func TestMergeAllDoesNotAppendTreeParent(t *testing.T) {
	table := treeTable()
	current, _ := Derive(table, "demo")
	current.Version = 2
	current.Tree = &Tree{ParentColumn: "parent_id"}
	kept := make([]Field, 0, len(current.Fields))
	for _, field := range current.Fields {
		if field.Column != "parent_id" {
			kept = append(kept, field)
		}
	}
	current.Fields = kept

	merged, changes := MergeAll(current, table, nil, false)
	for _, change := range changes {
		if change.Column == "parent_id" {
			t.Fatalf("tree parent must stay auto-covered: %+v", changes)
		}
	}
	if _, ok := fieldByColumn(merged.Fields, "parent_id"); ok {
		t.Fatal("tree parent must not be appended as a field")
	}
}

func hasMessage(problems []Problem, substring string) bool {
	for _, problem := range problems {
		if strings.Contains(problem.Message, substring) {
			return true
		}
	}
	return false
}

func fieldByColumn(fields []Field, column string) (Field, bool) {
	for _, field := range fields {
		if field.Column == column {
			return field, true
		}
	}
	return Field{}, false
}

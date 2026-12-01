package spec

import (
	"testing"

	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/schema"
)

func TestValidateDerivedSpec(t *testing.T) {
	derived, problems := Derive(demoTable(), "demo")
	if HasErrors(problems) {
		t.Fatalf("derive problems = %+v", problems)
	}
	if got := Validate(derived, demoTable()); HasErrors(got) {
		t.Fatalf("validate problems = %+v, want none", got)
	}
}

func TestValidateRejectsBadSpecs(t *testing.T) {
	base := func() Spec {
		derived, _ := Derive(demoTable(), "demo")
		return derived
	}
	cases := []struct {
		name   string
		mutate func(*Spec)
	}{
		{"wrong version", func(s *Spec) { s.Version = 2 }},
		{"bad module", func(s *Spec) { s.Module = "Demo" }},
		{"bad route", func(s *Spec) { s.Route = "demos" }},
		{"trailing slash route", func(s *Spec) { s.Route = "/demos/" }},
		{"table mismatch", func(s *Spec) { s.Table = "sys_other" }},
		{"missing permission", func(s *Spec) { s.Permissions = s.Permissions[:3] }},
		{"duplicate field", func(s *Spec) { s.Fields = append(s.Fields, s.Fields[0]) }},
		{"unknown column", func(s *Spec) { s.Fields[0].Column = "missing" }},
		{"hidden column", func(s *Spec) { s.Fields[0].Column = "created_at" }},
		{"unknown control", func(s *Spec) { s.Fields[0].Control = "rich-text" }},
		{"field without list or form", func(s *Spec) {
			s.Fields[0].List = false
			s.Fields[0].Form = false
		}},
		{"required field outside form", func(s *Spec) {
			s.Fields[0].Required = true
			s.Fields[0].Form = false
		}},
		{"bad query operator", func(s *Spec) { s.Fields[0].Query = "contains" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			spec := base()
			tc.mutate(&spec)
			if !HasErrors(Validate(spec, demoTable())) {
				t.Fatalf("Validate(%+v) reported no error", spec)
			}
		})
	}
}

func TestValidateRejectsNullableBusinessField(t *testing.T) {
	table := demoTable()
	table.Columns[1].Nullable = true
	derived, _ := Derive(table, "demo")
	if !HasErrors(Validate(derived, table)) {
		t.Fatal("a nullable business column should be rejected")
	}
}

func TestValidateRichSpec(t *testing.T) {
	table := demoTable()
	table.Columns = append(table.Columns,
		schema.Column{Name: "dept_id", DBType: "bigint", HasDefault: true, Default: "0"},
		schema.Column{Name: "phone", DBType: "varchar", Length: 32, HasDefault: true},
		schema.Column{Name: "level", DBType: "varchar", Length: 16, HasDefault: true},
		schema.Column{Name: "published_at", DBType: "datetime", Nullable: true},
	)
	derived, problems := Derive(table, "demo")
	if HasErrors(problems) {
		t.Fatalf("derive problems = %+v", problems)
	}
	derived.Audit = true
	derived.DataScope = "dept"
	for i := range derived.Fields {
		field := &derived.Fields[i]
		switch field.Column {
		case "phone":
			field.Mask = "phone"
		case "level":
			field.Control = "select"
			field.Dict = "notice_level"
		case "published_at":
			field.Query = "between"
		}
	}
	if got := Validate(derived, table); HasErrors(got) {
		t.Fatalf("validate problems = %+v, want none", got)
	}
}

func TestValidateRichSpecRejectsBadDeclarations(t *testing.T) {
	base := func() (Spec, schema.Table) {
		table := demoTable()
		table.Columns = append(table.Columns,
			schema.Column{Name: "dept_id", DBType: "bigint", HasDefault: true, Default: "0"},
			schema.Column{Name: "phone", DBType: "varchar", Length: 32, HasDefault: true},
			schema.Column{Name: "level", DBType: "varchar", Length: 16, HasDefault: true},
			schema.Column{Name: "published_at", DBType: "datetime", Nullable: true},
		)
		derived, _ := Derive(table, "demo")
		return derived, table
	}
	cases := []struct {
		name   string
		mutate func(*Spec)
	}{
		{"bad data scope", func(s *Spec) { s.DataScope = "tenant" }},
		{"select without dict", func(s *Spec) { s.Fields[0].Control = "select" }},
		{"dict without select", func(s *Spec) { s.Fields[0].Dict = "gender" }},
		{"bad mask", func(s *Spec) { s.Fields[1].Mask = "passport" }},
		{"mask on int", func(s *Spec) { s.Fields[1].Mask = "phone" }},
		{"between on string", func(s *Spec) {
			s.Fields[0].Query = "between"
			s.Fields[0].Control = "input"
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			spec, table := base()
			tc.mutate(&spec)
			if !HasErrors(Validate(spec, table)) {
				t.Fatalf("Validate(%+v) reported no error", spec)
			}
		})
	}
}

func TestValidateDeptScopeRequiresDeptColumn(t *testing.T) {
	table := demoTable()
	derived, _ := Derive(table, "demo")
	derived.DataScope = "dept"
	if !HasErrors(Validate(derived, table)) {
		t.Fatal("dataScope: dept without a dept_id column should be rejected")
	}
}

func TestValidateReportsUnknownTypeAsWarning(t *testing.T) {
	table := demoTable()
	table.Columns = append(table.Columns, column("location", "geometry"))
	derived, _ := Derive(table, "demo")
	problems := Validate(derived, table)
	if HasErrors(problems) {
		t.Fatalf("problems = %+v, want warnings only", problems)
	}
	if len(problems) != 1 || !problems[0].Warning {
		t.Fatalf("problems = %+v, want one warning", problems)
	}
}

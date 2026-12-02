package spec

import (
	"strings"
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

func TestValidateReportsDrift(t *testing.T) {
	derived, _ := Derive(demoTable(), "demo")
	table := demoTable()
	table.Columns = append(table.Columns, schema.Column{Name: "phone", DBType: "varchar", Length: 32})
	table.Columns = slicesWithout(table.Columns, "remark")

	problems := Validate(derived, table)
	if !HasErrors(problems) {
		t.Fatal("drift should block an unforced generate")
	}
	if HasFatal(problems) {
		t.Fatal("drift alone must not be fatal, so --force can proceed")
	}
	drifted := make(map[string]string)
	for _, problem := range problems {
		if problem.Drift {
			drifted[problem.Field] = problem.Message
		}
	}
	if _, ok := drifted["phone"]; !ok {
		t.Fatalf("added column was not reported: %+v", problems)
	}
	if _, ok := drifted["remark"]; !ok {
		t.Fatalf("dropped column was not reported: %+v", problems)
	}
}

func TestValidateReportsMissingIDPrimaryKey(t *testing.T) {
	table := demoTable()
	for i := range table.Columns {
		if table.Columns[i].Name == "id" {
			table.Columns[i].Primary = false
		}
	}
	derived, _ := Derive(table, "demo")
	problems := Validate(derived, table)
	if !HasFatal(problems) {
		t.Fatalf("missing id primary key must be fatal: %+v", problems)
	}
	found := false
	for _, problem := range problems {
		if strings.Contains(problem.Message, "缺少名为 id 的主键") {
			found = true
		}
	}
	if !found {
		t.Fatalf("problems = %+v, want a readable missing-id message", problems)
	}
}

func TestValidateReportsBrokenSpecAsFatal(t *testing.T) {
	derived, _ := Derive(demoTable(), "demo")
	derived.Route = "demos"
	problems := Validate(derived, demoTable())
	if !HasFatal(problems) {
		t.Fatalf("a broken route must stay fatal: %+v", problems)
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
		{"wrong version", func(s *Spec) { s.Version = 3 }},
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

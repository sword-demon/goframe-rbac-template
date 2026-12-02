package cli

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "github.com/go-sql-driver/mysql"

	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/introspect"
	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/schema"
	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/spec"
)

// stubLoader serves a fixture table, so the command bodies run end to end
// without a live database.
type stubLoader struct {
	table  schema.Table
	tables map[string]schema.Table
	err    error
}

func (s stubLoader) Table(_ context.Context, name string) (schema.Table, error) {
	if s.err != nil {
		return schema.Table{}, s.err
	}
	if s.tables != nil {
		table, ok := s.tables[name]
		if !ok {
			return schema.Table{}, fmt.Errorf("unknown table %s", name)
		}
		return table, nil
	}
	return s.table, nil
}

// fixtureRoot creates a temporary repository root with go.mod, points the
// command bodies at it, and returns the root.
func fixtureRoot(t *testing.T, table schema.Table) string {
	t.Helper()
	return fixtureRootWith(t, stubLoader{table: table})
}

// fixtureRootWith installs a loader that can serve more than one table, for
// aggregate specs whose child tables must be loaded too.
func fixtureRootWith(t *testing.T, loader introspect.Loader) string {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/project\n\ngo 1.23\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// An open but unconnected handle: the commands only close it, and
	// database/sql defers the connection until the first query.
	db, err := sql.Open("mysql", "user:pass@tcp(127.0.0.1:1)/db")
	if err != nil {
		t.Fatal(err)
	}
	previous := openProjectFn
	openProjectFn = func(context.Context, string, string, io.Writer) (string, string, *sql.DB, introspect.Loader, int) {
		return root, "mysql:user:pass@tcp(127.0.0.1:1)/db", db, loader, 0
	}
	t.Cleanup(func() { openProjectFn = previous })
	return root
}

func demoTable() schema.Table {
	return schema.Table{
		Name:    "sys_demo",
		Comment: "示例",
		Columns: []schema.Column{
			{Name: "id", DBType: "bigint", Primary: true, AutoIncrement: true},
			{Name: "name", DBType: "varchar", Length: 64, Comment: "名称"},
			{Name: "status", DBType: "tinyint", Comment: "状态", HasDefault: true, Default: "1"},
			{Name: "created_at", DBType: "datetime"},
			{Name: "updated_at", DBType: "datetime"},
			{Name: "deleted_at", DBType: "bigint"},
		},
	}
}

func run(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := Run(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestInitRejectsTableWithoutIDPrimaryKey(t *testing.T) {
	table := demoTable()
	table.Columns[0].Primary = false
	root := fixtureRoot(t, table)

	code, stdout, stderr := run(t, "init", "--table", "sys_demo", "--module", "demo")
	if code != 1 {
		t.Fatalf("code = %d, want 1\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "缺少名为 id 的主键") {
		t.Fatalf("stdout = %q, want missing-primary-key message", stdout)
	}
	if _, err := os.Stat(spec.Path(root, "demo")); !os.IsNotExist(err) {
		t.Fatal("init must not write a spec that failed validation")
	}
}

func TestInitWarnsOnUnknownTypeButWritesSpec(t *testing.T) {
	table := demoTable()
	table.Columns = append(table.Columns, schema.Column{
		Name: "shape", DBType: "geometry", Comment: "形状", HasDefault: true,
	})
	root := fixtureRoot(t, table)

	code, stdout, stderr := run(t, "init", "--table", "sys_demo", "--module", "demo")
	if code != 0 {
		t.Fatalf("code = %d, want 0\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "warn  shape: 字段 shape 的类型 geometry 未知") {
		t.Fatalf("stdout = %q, want unknown-type warning", stdout)
	}
	written, err := spec.Load(spec.Path(root, "demo"))
	if err != nil {
		t.Fatalf("spec not written: %v", err)
	}
	field, ok := written.Field("shape")
	if !ok || field.Control != "input" {
		t.Fatalf("shape field = %+v, want input control", field)
	}
}

func TestValidateRejectsIllegalRoute(t *testing.T) {
	root := fixtureRoot(t, demoTable())
	derived, _ := spec.Derive(demoTable(), "demo")
	derived.Route = "notice types"
	if err := spec.Save(spec.Path(root, "demo"), derived); err != nil {
		t.Fatal(err)
	}

	code, stdout, _ := run(t, "validate", "--module", "demo")
	if code != 1 {
		t.Fatalf("code = %d, want 1\nstdout:\n%s", code, stdout)
	}
	if !strings.Contains(stdout, `路由 "notice types" 非法`) {
		t.Fatalf("stdout = %q, want illegal-route finding", stdout)
	}
}

func TestRefreshInfersDetailFields(t *testing.T) {
	parent := demoTable()
	child := schema.Table{
		Name:    "sys_demo_item",
		Comment: "示例明细",
		Columns: []schema.Column{
			{Name: "id", DBType: "bigint", Primary: true, AutoIncrement: true},
			{Name: "demo_id", DBType: "bigint", HasDefault: true, Default: "0"},
			{Name: "title", DBType: "varchar", Length: 64, Comment: "标题"},
			{Name: "created_at", DBType: "datetime"},
			{Name: "updated_at", DBType: "datetime"},
			{Name: "deleted_at", DBType: "bigint"},
		},
	}
	root := fixtureRootWith(t, stubLoader{tables: map[string]schema.Table{
		parent.Name: parent,
		child.Name:  child,
	}})
	derived, _ := spec.Derive(parent, "demo")
	derived.Version = 2
	derived.Details = []spec.Detail{{Table: child.Name, ForeignKey: "demo_id"}}
	if err := spec.Save(spec.Path(root, "demo"), derived); err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr := run(t, "init", "--refresh", "--module", "demo")
	if code != 0 {
		t.Fatalf("code = %d, want 0\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "add   sys_demo_item.title") {
		t.Fatalf("stdout = %q, want the inferred child column", stdout)
	}
	written, err := spec.Load(spec.Path(root, "demo"))
	if err != nil {
		t.Fatalf("spec not written: %v", err)
	}
	if len(written.Details) != 1 || len(written.Details[0].Fields) != 1 {
		t.Fatalf("details = %+v, want one inferred field", written.Details)
	}
	if field := written.Details[0].Fields[0]; field.Column != "title" || field.Label != "标题" {
		t.Fatalf("inferred field = %+v", field)
	}
}

func TestGenerateRefusesUnconfirmedDrift(t *testing.T) {
	table := demoTable()
	table.Columns = append(table.Columns, schema.Column{
		Name: "phone", DBType: "varchar", Length: 32, Comment: "电话", HasDefault: true,
	})
	root := fixtureRoot(t, table)
	derived, _ := spec.Derive(demoTable(), "demo")
	if err := spec.Save(spec.Path(root, "demo"), derived); err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr := run(t, "generate", "--module", "demo", "--dry-run")
	if code != 1 {
		t.Fatalf("code = %d, want 1\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stderr, "规格与活表漂移，未写入任何文件") {
		t.Fatalf("stderr = %q, want drift refusal", stderr)
	}
	if strings.Contains(stdout, "--- app/admin/") {
		t.Fatalf("refused run must not render files:\n%s", stdout)
	}

	code, stdout, stderr = run(t, "generate", "--module", "demo", "--dry-run", "--force")
	if code != 0 {
		t.Fatalf("forced code = %d, want 0\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "按 --force 继续生成") {
		t.Fatalf("stdout = %q, want force warning", stdout)
	}
	if !strings.Contains(stdout, "--- app/admin/api/demo/v1/demo.go") {
		t.Fatalf("forced run must render files:\n%s", stdout)
	}
}

// TestValidateRejectsCapabilityFailures covers the v2 rules the CLI must
// report itself: an illegal capability combination, a dept scope without a
// dept form field, an unusable batchField, and more child tables than the
// cap. --force cannot bypass any of them, and nothing is rendered.
func TestValidateRejectsCapabilityFailures(t *testing.T) {
	deptTable := demoTable()
	deptTable.Columns = append(deptTable.Columns, schema.Column{
		Name: "dept_id", DBType: "bigint", HasDefault: true, Default: "0",
	})
	children := map[string]schema.Table{"sys_demo_item": childTable()}

	cases := []struct {
		name    string
		table   schema.Table
		tables  map[string]schema.Table
		mutate  func(*spec.Spec)
		want    string
		command string
	}{
		{
			name:  "details with import",
			table: demoTable(), tables: children,
			mutate:  func(s *spec.Spec) { s.Details = oneDetail(); s.Import = true },
			want:    "主子表不能组合导入",
			command: "validate",
		},
		{
			name:  "dept scope without dept field",
			table: deptTable,
			mutate: func(s *spec.Spec) {
				s.DataScope = "dept"
				s.Permissions = append(s.Permissions, "demo:data-scope")
			},
			want:    "需要把 dept_id 声明为表单字段",
			command: "generate",
		},
		{
			name:    "batchField is not selectable",
			table:   demoTable(),
			mutate:  func(s *spec.Spec) { s.BatchField = "name" },
			want:    "batchField 必须是 switch 或字典字段",
			command: "validate",
		},
		{
			name:  "more than three child tables",
			table: demoTable(), tables: children,
			mutate: func(s *spec.Spec) {
				s.Details = []spec.Detail{
					oneDetail()[0], oneDetail()[0], oneDetail()[0], oneDetail()[0],
				}
			},
			want:    "主子表最多声明 3 张子表",
			command: "validate",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			loader := stubLoader{table: tc.table}
			if tc.tables != nil {
				loader = stubLoader{tables: mergeTables(tc.table, tc.tables)}
			}
			root := fixtureRootWith(t, loader)
			derived, _ := spec.Derive(tc.table, "demo")
			derived.Version = 2
			tc.mutate(&derived)
			if err := spec.Save(spec.Path(root, "demo"), derived); err != nil {
				t.Fatal(err)
			}

			args := []string{tc.command, "--module", "demo"}
			if tc.command == "generate" {
				args = append(args, "--dry-run", "--force")
			}
			code, stdout, stderr := run(t, args...)
			if code != 1 {
				t.Fatalf("code = %d, want 1\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
			}
			if !strings.Contains(stdout, tc.want) {
				t.Fatalf("stdout = %q, want %q", stdout, tc.want)
			}
			if strings.Contains(stdout, "--- app/admin/") {
				t.Fatalf("rejected run must not render files:\n%s", stdout)
			}
		})
	}
}

func mergeTables(parent schema.Table, children map[string]schema.Table) map[string]schema.Table {
	tables := map[string]schema.Table{parent.Name: parent}
	for name, table := range children {
		tables[name] = table
	}
	return tables
}

func oneDetail() []spec.Detail {
	return []spec.Detail{{
		Table:      "sys_demo_item",
		ForeignKey: "demo_id",
		Fields:     []spec.Field{{Column: "title", Label: "标题", Control: "input", MaxLength: 64, List: true, Form: true}},
	}}
}

func childTable() schema.Table {
	return schema.Table{
		Name:    "sys_demo_item",
		Comment: "示例明细",
		Columns: []schema.Column{
			{Name: "id", DBType: "bigint", Primary: true, AutoIncrement: true},
			{Name: "demo_id", DBType: "bigint", HasDefault: true, Default: "0"},
			{Name: "title", DBType: "varchar", Length: 64, Comment: "标题"},
			{Name: "created_at", DBType: "datetime"},
			{Name: "updated_at", DBType: "datetime"},
			{Name: "deleted_at", DBType: "bigint"},
		},
	}
}

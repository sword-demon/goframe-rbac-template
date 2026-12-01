package cli

import (
	"bytes"
	"context"
	"database/sql"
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
	table schema.Table
	err   error
}

func (s stubLoader) Table(context.Context, string) (schema.Table, error) {
	if s.err != nil {
		return schema.Table{}, s.err
	}
	return s.table, nil
}

// fixtureRoot creates a temporary repository root with go.mod, points the
// command bodies at it, and returns the root.
func fixtureRoot(t *testing.T, table schema.Table) string {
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
		return root, "mysql:user:pass@tcp(127.0.0.1:1)/db", db, stubLoader{table: table}, 0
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

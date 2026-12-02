package generate

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/schema"
	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/spec"
)

type fakeLoader struct {
	table schema.Table
}

func (f fakeLoader) Table(context.Context, string) (schema.Table, error) {
	return f.table, nil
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

func setup(t *testing.T, mutate func(*spec.Spec)) (string, fakeLoader) {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/project\n\ngo 1.23\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	table := demoTable()
	derived, problems := spec.Derive(table, "demo")
	if spec.HasErrors(problems) {
		t.Fatalf("derive: %+v", problems)
	}
	if mutate != nil {
		mutate(&derived)
	}
	if err := spec.Save(spec.Path(root, "demo"), derived); err != nil {
		t.Fatal(err)
	}
	return root, fakeLoader{table: table}
}

func TestGenerateWritesModule(t *testing.T) {
	root, loader := setup(t, nil)
	var out bytes.Buffer

	result, err := Generate(context.Background(), loader, root, "demo", false, false, &out)
	if err != nil {
		t.Fatalf("generate: %v\n%s", err, out.String())
	}
	if len(result.Written) != 6 {
		t.Fatalf("written = %v, want 6 files", result.Written)
	}
	for _, path := range result.Written {
		if _, statErr := os.Stat(filepath.Join(root, filepath.FromSlash(path))); statErr != nil {
			t.Fatalf("missing %s: %v", path, statErr)
		}
	}
}

func TestGenerateRespectsOwnership(t *testing.T) {
	root, loader := setup(t, nil)
	var out bytes.Buffer
	if _, err := Generate(context.Background(), loader, root, "demo", false, false, &out); err != nil {
		t.Fatal(err)
	}

	servicePath := filepath.Join(root, "app/admin/internal/service/demo/demo.go")
	seedPath := filepath.Join(root, "app/admin/internal/boot/generated_demo.go")
	serviceBefore, err := os.ReadFile(servicePath)
	if err != nil {
		t.Fatal(err)
	}
	handEdited := append([]byte("// hand edit\n"), serviceBefore...)
	if err = os.WriteFile(servicePath, handEdited, 0o644); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(seedPath, []byte("// stale generated file\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	result, err := Generate(context.Background(), loader, root, "demo", false, false, &out)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(result.Skipped, "app/admin/internal/service/demo/demo.go") {
		t.Fatalf("skipped = %v, want the service file", result.Skipped)
	}
	serviceAfter, err := os.ReadFile(servicePath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(serviceAfter, handEdited) {
		t.Fatal("service hand edit was overwritten")
	}
	seedAfter, err := os.ReadFile(seedPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(seedAfter), "RegisterSeeder(seedDemo)") {
		t.Fatalf("generator-owned seed was not refreshed:\n%s", seedAfter)
	}
}

func TestGenerateForceOverwritesScaffold(t *testing.T) {
	root, loader := setup(t, nil)
	var out bytes.Buffer
	if _, err := Generate(context.Background(), loader, root, "demo", false, false, &out); err != nil {
		t.Fatal(err)
	}
	servicePath := filepath.Join(root, "app/admin/internal/service/demo/demo.go")
	if err := os.WriteFile(servicePath, []byte("// hand edit\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := Generate(context.Background(), loader, root, "demo", true, false, &out); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(servicePath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(content), "func New() *Service") {
		t.Fatalf("service was not regenerated:\n%s", content)
	}
}

func TestGenerateDryRunWritesNothing(t *testing.T) {
	root, loader := setup(t, nil)
	var out bytes.Buffer

	result, err := Generate(context.Background(), loader, root, "demo", false, true, &out)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Written) != 6 {
		t.Fatalf("written = %v, want the six planned paths", result.Written)
	}
	servicePath := filepath.Join(root, "app/admin/internal/service/demo/demo.go")
	if _, err = os.Stat(servicePath); !os.IsNotExist(err) {
		t.Fatalf("dry run wrote %s", servicePath)
	}
}

func TestGenerateRejectsInvalidSpec(t *testing.T) {
	root, loader := setup(t, func(s *spec.Spec) { s.Route = "demos" })
	var out bytes.Buffer

	if _, err := Generate(context.Background(), loader, root, "demo", false, false, &out); err == nil {
		t.Fatal("invalid spec should fail")
	}
	servicePath := filepath.Join(root, "app/admin/internal/service/demo/demo.go")
	if _, err := os.Stat(servicePath); !os.IsNotExist(err) {
		t.Fatalf("invalid spec wrote %s", servicePath)
	}
}

func TestGenerateSecondRunIsNoOp(t *testing.T) {
	root, loader := setup(t, nil)
	var out bytes.Buffer
	if _, err := Generate(context.Background(), loader, root, "demo", false, false, &out); err != nil {
		t.Fatal(err)
	}

	result, err := Generate(context.Background(), loader, root, "demo", false, false, &out)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Written) != 0 {
		t.Fatalf("written = %v, want nothing on an unchanged second run", result.Written)
	}
	if len(result.Skipped) != 4 {
		t.Fatalf("skipped = %v, want the four scaffold files", result.Skipped)
	}
	if len(result.Unchanged) != 2 {
		t.Fatalf("unchanged = %v, want the two generator-owned files", result.Unchanged)
	}
}

func TestGenerateRejectsDriftUnlessForced(t *testing.T) {
	root, loader := setup(t, nil)
	loader.table.Columns = append(loader.table.Columns,
		schema.Column{Name: "phone", DBType: "varchar", Length: 32, Comment: "电话"},
	)
	var out bytes.Buffer

	if _, err := Generate(context.Background(), loader, root, "demo", false, false, &out); err == nil {
		t.Fatal("unmerged drift should block generation")
	}
	servicePath := filepath.Join(root, "app/admin/internal/service/demo/demo.go")
	if _, err := os.Stat(servicePath); !os.IsNotExist(err) {
		t.Fatalf("drift wrote %s", servicePath)
	}

	out.Reset()
	result, err := Generate(context.Background(), loader, root, "demo", true, false, &out)
	if err != nil {
		t.Fatalf("--force should proceed past drift: %v\n%s", err, out.String())
	}
	if len(result.Written) != 6 {
		t.Fatalf("written = %v, want six files", result.Written)
	}
	if !strings.Contains(out.String(), "存在未合并的漂移") {
		t.Fatalf("output = %s, want the drift warning", out.String())
	}
}

func TestGenerateUsesOverrideTemplate(t *testing.T) {
	root, loader := setup(t, nil)
	overrideDir := filepath.Join(root, "app", "codegen", "overrides")
	if err := os.MkdirAll(overrideDir, 0o755); err != nil {
		t.Fatal(err)
	}
	override := "// custom api template\npackage v1\n"
	if err := os.WriteFile(filepath.Join(overrideDir, "api.go.tmpl"), []byte(override), 0o644); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	if _, err := Generate(context.Background(), loader, root, "demo", false, false, &out); err != nil {
		t.Fatal(err)
	}
	apiPath := filepath.Join(root, "app/admin/api/demo/v1/demo.go")
	content, err := os.ReadFile(apiPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != override {
		t.Fatalf("api = %q, want the override template output", content)
	}
	controllerPath := filepath.Join(root, "app/admin/internal/controller/generated/demo.go")
	if _, err = os.Stat(controllerPath); err != nil {
		t.Fatalf("non-overridden template should still render: %v", err)
	}
}

type recordingRunner struct {
	calls []string
}

func (r *recordingRunner) Run(_ context.Context, dir, name string, args ...string) error {
	r.calls = append(r.calls, dir+" "+name+" "+strings.Join(args, " "))
	return nil
}

func TestEnsureDAOAndBuild(t *testing.T) {
	root := t.TempDir()
	runner := &recordingRunner{}

	if err := EnsureDAO(context.Background(), runner, root, "mysql:root", "sys_demo", "sys_demo_item"); err != nil {
		t.Fatal(err)
	}
	if len(runner.calls) != 1 || !strings.Contains(runner.calls[0], "gf gen dao") {
		t.Fatalf("calls = %v, want gf gen dao", runner.calls)
	}
	if !strings.Contains(runner.calls[0], "sys_demo,sys_demo_item") {
		t.Fatalf("calls = %v, want both missing tables in one run", runner.calls)
	}

	daoDir := filepath.Join(root, "app/admin/internal/dao")
	if err := os.MkdirAll(daoDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(daoDir, "sys_demo.go"), []byte("package dao\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runner.calls = nil
	if err := EnsureDAO(context.Background(), runner, root, "mysql:root", "sys_demo"); err != nil {
		t.Fatal(err)
	}
	if len(runner.calls) != 0 {
		t.Fatalf("calls = %v, want none when the DAO exists", runner.calls)
	}

	if err := Build(context.Background(), runner, root); err != nil {
		t.Fatal(err)
	}
	if len(runner.calls) != 1 || !strings.Contains(runner.calls[0], "go build ./app/admin/...") {
		t.Fatalf("calls = %v, want go build", runner.calls)
	}
}

package render

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/schema"
	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/spec"
)

// updateGolden regenerates testdata/golden from the current templates:
//
//	go test ./app/codegen/internal/render/ -run Golden -update
//
// Every artifact of both fixtures is committed, so any template edit that
// changes output fails here until the goldens are reviewed and refreshed.
var updateGolden = flag.Bool("update", false, "rewrite golden files")

// importPrefix is the real module path: the codegenci package compiles the
// committed goldens inside a copy of this repository, so the imports have to
// resolve there.
var importPrefix = "github.com/sword-demon/goframe-rbac-template"

func TestFilesForDemoGolden(t *testing.T) {
	s, table := demoSpec(t)
	checkGolden(t, "demo", s, table, nil)
}

func TestFilesForRichSpecGolden(t *testing.T) {
	s, table := richSpec(t)
	checkGolden(t, "rich", s, table, nil)
}

func TestFilesForAggregateGolden(t *testing.T) {
	s, table, children := aggregateSpec(t)
	checkGolden(t, "aggregate", s, table, children)
}

func TestFilesForTreeGolden(t *testing.T) {
	s, table := treeSpec(t)
	checkGolden(t, "tree", s, table, nil)
}

func TestFilesForSheetGolden(t *testing.T) {
	s, table := sheetSpec(t)
	checkGolden(t, "sheet", s, table, nil)
}

func checkGolden(t *testing.T, fixture string, s spec.Spec, table schema.Table, children map[string]schema.Table) {
	t.Helper()
	files, err := Files(s, table, children, importPrefix)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	dir := filepath.Join("testdata", "golden", fixture)

	if *updateGolden {
		if err = os.RemoveAll(dir); err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			target := filepath.Join(dir, filepath.FromSlash(file.Path))
			if err = os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				t.Fatal(err)
			}
			if err = os.WriteFile(target, file.Content, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if err = os.WriteFile(filepath.Join(dir, "manifest.txt"), []byte(manifest(files)), 0o644); err != nil {
			t.Fatal(err)
		}
		if err = writeFixtureSpec(t, fixture, s); err != nil {
			t.Fatal(err)
		}
		return
	}

	got, err := os.ReadFile(filepath.Join(dir, "manifest.txt"))
	if err != nil {
		t.Fatalf("读取 golden manifest: %v（首次运行请加 -update）", err)
	}
	if want := manifest(files); string(got) != want {
		t.Fatalf("产物清单变化（模板或归属策略被改动）：\n--- want\n%s\n--- got\n%s", got, want)
	}
	for _, file := range files {
		want, readErr := os.ReadFile(filepath.Join(dir, filepath.FromSlash(file.Path)))
		if readErr != nil {
			t.Fatalf("读取 golden %s: %v（首次运行请加 -update）", file.Path, readErr)
		}
		if string(want) != string(file.Content) {
			t.Fatalf("%s 与 golden 不一致；确认改动后运行 go test ./app/codegen/internal/render/ -run Golden -update\n--- want\n%s\n--- got\n%s", file.Path, want, file.Content)
		}
	}
}

// writeFixtureSpec commits the spec the fixture was rendered from, so the
// codegen smoke script can compare what `init` derives against what the goldens
// were built from.
func writeFixtureSpec(t *testing.T, fixture string, s spec.Spec) error {
	data, err := spec.Marshal(s)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join("testdata", "specs", fixture+".yaml"), data, 0o644)
}

// manifest records each artifact's path and overwrite policy, so a file
// moving between scaffold-once and generator-owned also fails the golden.
func manifest(files []File) string {
	var b strings.Builder
	for _, file := range files {
		kind := "generated-owned"
		if file.Kind == ScaffoldOnce {
			kind = "scaffold-once"
		}
		fmt.Fprintf(&b, "%s\t%s\n", file.Path, kind)
	}
	return b.String()
}

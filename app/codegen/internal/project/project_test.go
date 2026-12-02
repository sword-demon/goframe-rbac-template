package project

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestFindRootAndImportPrefix(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/project\n\ngo 1.23\n")
	nested := filepath.Join(root, "app", "codegen")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}

	gotRoot, err := FindRoot(nested)
	if err != nil {
		t.Fatal(err)
	}
	if gotRoot != root {
		t.Fatalf("root = %q, want %q", gotRoot, root)
	}
	prefix, err := ImportPrefix(root)
	if err != nil {
		t.Fatal(err)
	}
	if prefix != "example.com/project" {
		t.Fatalf("prefix = %q", prefix)
	}
}

func TestDSNPrecedence(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "app", "admin", "manifest", "config", "config.default.yaml"), `database:
  default:
    link: "mysql:from-default@tcp(127.0.0.1:3307)/default_db"
`)
	writeFile(t, filepath.Join(root, "app", "admin", "manifest", "config", "config.yaml"), `database:
  default:
    link: "mysql:from-local@tcp(127.0.0.1:3307)/local_db"
`)

	t.Setenv("DATABASE_DSN", "")
	got, err := DSN(root, "")
	if err != nil {
		t.Fatal(err)
	}
	if got != "mysql:from-local@tcp(127.0.0.1:3307)/local_db" {
		t.Fatalf("DSN = %q, want the local config link", got)
	}

	t.Setenv("DATABASE_DSN", "mysql:from-env@tcp(127.0.0.1:3307)/env_db")
	got, err = DSN(root, "")
	if err != nil {
		t.Fatal(err)
	}
	if got != "mysql:from-env@tcp(127.0.0.1:3307)/env_db" {
		t.Fatalf("DSN = %q, want DATABASE_DSN", got)
	}

	got, err = DSN(root, "mysql:from-flag@tcp(127.0.0.1:3307)/flag_db")
	if err != nil {
		t.Fatal(err)
	}
	if got != "mysql:from-flag@tcp(127.0.0.1:3307)/flag_db" {
		t.Fatalf("DSN = %q, want the flag", got)
	}
}

func TestDSNFallsBackToDefaultConfig(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "app", "admin", "manifest", "config", "config.default.yaml"), `database:
  default:
    link: "mysql:from-default@tcp(127.0.0.1:3307)/default_db"
`)
	t.Setenv("DATABASE_DSN", "")
	got, err := DSN(root, "")
	if err != nil {
		t.Fatal(err)
	}
	if got != "mysql:from-default@tcp(127.0.0.1:3307)/default_db" {
		t.Fatalf("DSN = %q", got)
	}
}

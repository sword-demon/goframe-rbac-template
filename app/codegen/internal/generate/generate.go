// Package generate orchestrates spec loading, validation, rendering and the
// overwrite policy. It is the library behind the `generate` command.
package generate

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/project"
	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/render"
	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/schema"
	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/spec"
)

// TableLoader is the introspection seam: the CLI passes a database-backed
// loader, tests pass a fixture table.
type TableLoader interface {
	Table(ctx context.Context, name string) (schema.Table, error)
}

// Result records what a generation run did.
type Result struct {
	Written   []string
	Skipped   []string
	Unchanged []string
}

// Generate renders one module and applies the scaffold-once / generator-owned
// policy. It never touches shared files: the extension points were wired once
// in ticket 01.
func Generate(ctx context.Context, loader TableLoader, root, module string, force, dryRun bool, out io.Writer) (Result, error) {
	path := spec.Path(root, module)
	loaded, err := spec.Load(path)
	if err != nil {
		return Result{}, fmt.Errorf("读取规格 %s: %w", path, err)
	}
	table, err := loader.Table(ctx, loaded.Table)
	if err != nil {
		return Result{}, err
	}
	children, err := loadChildren(ctx, loader, loaded)
	if err != nil {
		return Result{}, err
	}
	others, err := spec.LoadAll(root)
	if err != nil {
		return Result{}, err
	}
	problems := spec.ValidateAll(loaded, table, children, others)
	spec.PrintProblems(out, problems)
	if spec.HasFatal(problems) {
		return Result{}, fmt.Errorf("规格校验失败，未写入任何文件")
	}
	if spec.HasErrors(problems) {
		if !force {
			return Result{}, fmt.Errorf("规格与活表漂移，未写入任何文件；运行 init --refresh 合并，或用 --force 跳过")
		}
		fmt.Fprintln(out, "warn  存在未合并的漂移，按 --force 继续生成")
	}
	prefix, err := project.ImportPrefix(root)
	if err != nil {
		return Result{}, err
	}
	files, err := render.FilesWithOverrides(loaded, table, children, prefix, filepath.Join(root, "app", "codegen", "overrides"))
	if err != nil {
		return Result{}, err
	}
	return Write(root, files, force, dryRun, out)
}

// loadChildren loads the child tables a v2 aggregate spec declares, so
// validation can check keys, columns and ownership before rendering.
func loadChildren(ctx context.Context, loader TableLoader, s spec.Spec) (map[string]schema.Table, error) {
	if len(s.Details) == 0 {
		return nil, nil
	}
	children := make(map[string]schema.Table, len(s.Details))
	for _, detail := range s.Details {
		if detail.Table == "" {
			continue
		}
		table, err := loader.Table(ctx, detail.Table)
		if err != nil {
			return nil, fmt.Errorf("加载子表 %s: %w", detail.Table, err)
		}
		children[detail.Table] = table
	}
	return children, nil
}

// Write applies the overwrite policy: user-owned scaffold files are skipped
// unless forced; generator-owned files are always refreshed.
func Write(root string, files []render.File, force, dryRun bool, out io.Writer) (Result, error) {
	var result Result
	for _, file := range files {
		target := filepath.Join(root, filepath.FromSlash(file.Path))
		_, statErr := os.Stat(target)
		exists := statErr == nil
		if statErr != nil && !os.IsNotExist(statErr) {
			return result, statErr
		}
		if file.Kind == render.ScaffoldOnce && exists && !force {
			result.Skipped = append(result.Skipped, file.Path)
			fmt.Fprintf(out, "skip  %s（已存在，--force 才覆盖）\n", file.Path)
			continue
		}
		if dryRun {
			fmt.Fprintf(out, "--- %s\n%s\n", file.Path, file.Content)
			result.Written = append(result.Written, file.Path)
			continue
		}
		if exists {
			current, readErr := os.ReadFile(target)
			if readErr != nil {
				return result, readErr
			}
			if bytes.Equal(current, file.Content) {
				result.Unchanged = append(result.Unchanged, file.Path)
				continue
			}
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return result, err
		}
		if err := os.WriteFile(target, file.Content, 0o644); err != nil {
			return result, err
		}
		result.Written = append(result.Written, file.Path)
		fmt.Fprintf(out, "write %s\n", file.Path)
	}
	return result, nil
}

// Runner executes the external commands generation needs, so tests can observe
// them without running gf or go.
type Runner interface {
	Run(ctx context.Context, dir, name string, args ...string) error
}

// ExecRunner runs commands with their output forwarded to the caller.
type ExecRunner struct {
	Stdout io.Writer
	Stderr io.Writer
}

// Run implements Runner.
func (r ExecRunner) Run(ctx context.Context, dir, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Stdout = r.Stdout
	cmd.Stderr = r.Stderr
	return cmd.Run()
}

// EnsureDAO runs gf gen dao for tables whose DAO does not exist yet, including
// the child tables of an aggregate. The DAO is GoFrame-generated and never
// hand-written.
func EnsureDAO(ctx context.Context, runner Runner, root, dsn string, tables ...string) error {
	var missing []string
	for _, table := range tables {
		path := filepath.Join(root, "app", "admin", "internal", "dao", table+".go")
		if _, err := os.Stat(path); err == nil {
			continue
		} else if !os.IsNotExist(err) {
			return err
		}
		missing = append(missing, table)
	}
	if len(missing) == 0 {
		return nil
	}
	if err := runner.Run(ctx, filepath.Join(root, "app", "admin"), "gf", "gen", "dao", "-l", dsn, "-t", strings.Join(missing, ","), "-c"); err != nil {
		return fmt.Errorf("运行 gf gen dao 失败（请安装 gf CLI 或手工执行 `cd app/admin && gf gen dao -l %q -t %s -c`）: %w", dsn, strings.Join(missing, ","), err)
	}
	return nil
}

// Build compiles the admin app after writing.
func Build(ctx context.Context, runner Runner, root string) error {
	if err := runner.Run(ctx, root, "go", "build", "./app/admin/..."); err != nil {
		return fmt.Errorf("生成后编译失败: %w", err)
	}
	return nil
}

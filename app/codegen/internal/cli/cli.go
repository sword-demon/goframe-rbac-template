// Package cli implements the dev-time commands: init, generate and validate.
package cli

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/database"
	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/generate"
	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/introspect"
	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/project"
	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/schema"
	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/spec"
)

const commandTimeout = 5 * time.Minute

// openProjectFn is the seam tests replace: the command bodies then run against
// a fixture table instead of a live database. Production keeps openProject.
var openProjectFn = openProject

// Run dispatches a command and returns the process exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		usage(stderr)
		return 2
	}
	switch args[0] {
	case "init":
		return runInit(args[1:], stdout, stderr)
	case "generate":
		return runGenerate(args[1:], stdout, stderr)
	case "validate":
		return runValidate(args[1:], stdout, stderr)
	case "help", "-h", "--help":
		usage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "未知命令 %q\n", args[0])
		usage(stderr)
		return 2
	}
}

func runInit(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	fs.SetOutput(stderr)
	tableName := fs.String("table", "", "已存在的表名")
	module := fs.String("module", "", "模块码，默认从表名推导")
	rootFlag := fs.String("root", "", "仓库根目录，默认向上查找 go.mod")
	dsnFlag := fs.String("dsn", "", "数据库链接，默认 DATABASE_DSN 或 manifest/config")
	dryRun := fs.Bool("dry-run", false, "只打印规格，不写文件")
	refresh := fs.Bool("refresh", false, "合并活表的新列，保留已有设置")
	dropColumns := fs.Bool("drop-columns", false, "配合 --refresh：删除表中已不存在的字段")
	fs.Bool("yes", false, "接受推断结果（非交互）")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *refresh {
		if *module == "" {
			fmt.Fprintln(stderr, "init --refresh 需要 --module")
			return 2
		}
	} else {
		if *tableName == "" {
			fmt.Fprintln(stderr, "init 需要 --table")
			return 2
		}
		if *module == "" {
			*module = spec.ModuleFromTable(*tableName)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
	defer cancel()

	root, _, db, loader, code := openProjectFn(ctx, *rootFlag, *dsnFlag, stderr)
	if code != 0 {
		return code
	}
	defer db.Close()

	if *dropColumns && !*refresh {
		fmt.Fprintln(stderr, "--drop-columns 只能与 --refresh 一起使用")
		return 2
	}
	path := spec.Path(root, *module)
	if *refresh {
		loaded, err := spec.Load(path)
		if err != nil {
			fmt.Fprintf(stderr, "读取规格 %s: %v\n", path, err)
			return 1
		}
		if *tableName != "" && *tableName != loaded.Table {
			fmt.Fprintf(stderr, "规格 %s 描述的是 %s，与 --table %s 不一致\n", path, loaded.Table, *tableName)
			return 2
		}
		*tableName = loaded.Table
	}
	table, err := loader.Table(ctx, *tableName)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if *refresh {
		return refreshSpec(ctx, loader, root, path, table, *module, *dropColumns, *dryRun, stdout, stderr)
	}
	derived, _ := spec.Derive(table, *module)
	problems := spec.Validate(derived, table)
	spec.PrintProblems(stdout, problems)
	if spec.HasErrors(problems) {
		fmt.Fprintln(stderr, "推断结果未通过校验，未写入规格")
		return 1
	}

	if _, err = os.Stat(path); err == nil {
		fmt.Fprintf(stderr, "规格已存在：%s；直接编辑，或用 init --refresh 合并表变化\n", path)
		return 1
	} else if !os.IsNotExist(err) {
		fmt.Fprintln(stderr, err)
		return 1
	}
	data, err := spec.Marshal(derived)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprintf(stdout, "%s", data)
	if *dryRun {
		return 0
	}
	if err = spec.Save(path, derived); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprintf(stdout, "规格已写入 %s\n", path)
	return 0
}

// refreshSpec merges the live table into an existing spec. Header choices and
// existing field settings are kept; new columns are appended; dropped columns
// are reported and only removed with --drop-columns.
func refreshSpec(ctx context.Context, loader introspect.Loader, root, path string, table schema.Table, module string, dropColumns, dryRun bool, stdout, stderr io.Writer) int {
	current, err := spec.Load(path)
	if err != nil {
		fmt.Fprintf(stderr, "读取规格 %s: %v\n", path, err)
		return 1
	}
	if current.Module != module || current.Table != table.Name {
		fmt.Fprintf(stderr, "规格 %s 描述的是 %s/%s，与 %s 不一致\n", path, current.Module, current.Table, table.Name)
		return 1
	}
	children, err := loadChildTables(ctx, loader, current)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	merged, changes := spec.MergeAll(current, table, children, dropColumns)
	for _, change := range changes {
		switch {
		case change.Added:
			fmt.Fprintf(stdout, "add   %s\n", change.Column)
		case dropColumns:
			fmt.Fprintf(stdout, "drop  %s\n", change.Column)
		default:
			fmt.Fprintf(stdout, "keep  %s（表已删列；确认后加 --drop-columns）\n", change.Column)
		}
	}
	if len(changes) == 0 {
		fmt.Fprintln(stdout, "规格已是最新")
		return 0
	}
	others, err := spec.LoadAll(root)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	problems := spec.ValidateAll(merged, table, children, others)
	spec.PrintProblems(stdout, problems)
	if spec.HasFatal(problems) {
		fmt.Fprintln(stderr, "合并结果未通过校验，未写入规格")
		return 1
	}
	data, err := spec.Marshal(merged)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprintf(stdout, "%s", data)
	if dryRun {
		return 0
	}
	if err = spec.Save(path, merged); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprintf(stdout, "规格已更新 %s\n", path)
	return 0
}

// loadChildTables loads the tables an aggregate spec declares, so validation
// and refresh can check the child columns and foreign keys.
func loadChildTables(ctx context.Context, loader introspect.Loader, s spec.Spec) (map[string]schema.Table, error) {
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

func runGenerate(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("generate", flag.ContinueOnError)
	fs.SetOutput(stderr)
	module := fs.String("module", "", "模块码")
	rootFlag := fs.String("root", "", "仓库根目录，默认向上查找 go.mod")
	dsnFlag := fs.String("dsn", "", "数据库链接，默认 DATABASE_DSN 或 manifest/config")
	force := fs.Bool("force", false, "覆盖脚手架一次的产物，并跳过未合并的漂移")
	dryRun := fs.Bool("dry-run", false, "只打印产物，不写文件")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *module == "" {
		fmt.Fprintln(stderr, "generate 需要 --module")
		return 2
	}
	ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
	defer cancel()

	root, dsn, db, loader, code := openProjectFn(ctx, *rootFlag, *dsnFlag, stderr)
	if code != 0 {
		return code
	}
	defer db.Close()

	if _, err := generate.Generate(ctx, loader, root, *module, *force, *dryRun, stdout); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if *dryRun {
		return 0
	}
	loaded, err := spec.Load(spec.Path(root, *module))
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	runner := generate.ExecRunner{Stdout: stdout, Stderr: stderr}
	tables := make([]string, 0, 1+len(loaded.Details))
	tables = append(tables, loaded.Table)
	for _, detail := range loaded.Details {
		tables = append(tables, detail.Table)
	}
	if err = generate.EnsureDAO(ctx, runner, root, dsn, tables...); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if err = generate.Build(ctx, runner, root); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprintln(stdout, "生成完成")
	return 0
}

func runValidate(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("validate", flag.ContinueOnError)
	fs.SetOutput(stderr)
	module := fs.String("module", "", "模块码")
	rootFlag := fs.String("root", "", "仓库根目录，默认向上查找 go.mod")
	dsnFlag := fs.String("dsn", "", "数据库链接，默认 DATABASE_DSN 或 manifest/config")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *module == "" {
		fmt.Fprintln(stderr, "validate 需要 --module")
		return 2
	}
	ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
	defer cancel()

	root, _, db, loader, code := openProjectFn(ctx, *rootFlag, *dsnFlag, stderr)
	if code != 0 {
		return code
	}
	defer db.Close()

	loaded, err := spec.Load(spec.Path(root, *module))
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	table, err := loader.Table(ctx, loaded.Table)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	children, err := loadChildTables(ctx, loader, loaded)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	others, err := spec.LoadAll(root)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	problems := spec.ValidateAll(loaded, table, children, others)
	spec.PrintProblems(stdout, problems)
	if spec.HasErrors(problems) {
		return 1
	}
	fmt.Fprintln(stdout, "规格有效")
	return 0
}

func openProject(ctx context.Context, rootFlag, dsnFlag string, stderr io.Writer) (string, string, *sql.DB, introspect.Loader, int) {
	root := rootFlag
	if root == "" {
		found, err := project.FindRoot(".")
		if err != nil {
			fmt.Fprintln(stderr, err)
			return "", "", nil, nil, 1
		}
		root = found
	}
	dsn, err := project.DSN(root, dsnFlag)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return "", "", nil, nil, 1
	}
	db, dialect, err := database.Open(ctx, dsn)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return "", "", nil, nil, 1
	}
	loader, err := introspect.New(dialect, db)
	if err != nil {
		fmt.Fprintln(stderr, err)
		_ = db.Close()
		return "", "", nil, nil, 1
	}
	return root, dsn, db, loader, 0
}

func usage(out io.Writer) {
	fmt.Fprint(out, `用法: codegen <command> [options]

命令:
  init      从已存在的表推断规格，写入 app/admin/manifest/codegen/<module>.yaml
            --refresh 合并表的新列并保留已有设置；--drop-columns 显式删除已删列
  generate  按规格生成 Go/Vue/菜单种子；漂移未合并时拒绝，--force 跳过
  validate  校验规格与活表，报告漂移

示例:
  go run ./app/codegen init --table sys_demo --module demo
  go run ./app/codegen init --refresh --module demo
  go run ./app/codegen generate --module demo
  go run ./app/codegen validate --module demo
`)
}

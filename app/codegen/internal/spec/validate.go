package spec

import (
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/schema"
)

// Problem is one validation finding. Warnings are printed but do not block
// generation; errors do, unless they are drift and the caller forced the run.
type Problem struct {
	Field   string
	Message string
	Warning bool
	// Drift marks a difference between the spec and the live table. Drift is
	// resolved by init --refresh; generate --force may proceed past it.
	Drift bool
}

// HasErrors reports whether any finding blocks generation.
func HasErrors(problems []Problem) bool {
	for _, problem := range problems {
		if !problem.Warning {
			return true
		}
	}
	return false
}

// HasFatal reports whether any non-drift error blocks generation. A forced
// generate may continue past drift but never past a broken spec.
func HasFatal(problems []Problem) bool {
	for _, problem := range problems {
		if !problem.Warning && !problem.Drift {
			return true
		}
	}
	return false
}

// PrintProblems writes findings in the CLI's stable one-line-per-finding form.
func PrintProblems(out io.Writer, problems []Problem) {
	for _, problem := range problems {
		level := "error"
		switch {
		case problem.Warning:
			level = "warn "
		case problem.Drift:
			level = "drift"
		}
		if problem.Field != "" {
			fmt.Fprintf(out, "%s %s: %s\n", level, problem.Field, problem.Message)
		} else {
			fmt.Fprintf(out, "%s %s\n", level, problem.Message)
		}
	}
}

var (
	modulePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	routePattern  = regexp.MustCompile(`^/[a-z0-9][a-z0-9-]*(/[a-z0-9][a-z0-9-]*)*$`)
)

// ValidControls are the interface controls the v1.4 templates implement.
var ValidControls = []string{"input", "textarea", "number", "switch", "select", "datetime"}

// ValidMasks are the masking rules internal/service/mask implements.
var ValidMasks = []string{"phone", "email", "id_card", "bank_card", "address"}

// Validate checks a spec against the live table. It is the gate `generate`
// runs before writing anything.
func Validate(s Spec, table schema.Table) []Problem {
	var problems []Problem
	add := func(field, message string) {
		problems = append(problems, Problem{Field: field, Message: message})
	}
	drift := func(field, message string) {
		problems = append(problems, Problem{Field: field, Message: message, Drift: true})
	}
	warn := func(field, message string) {
		problems = append(problems, Problem{Field: field, Message: message, Warning: true})
	}

	if s.Version != 1 {
		add("", fmt.Sprintf("规格版本必须是 1，实际是 %d", s.Version))
	}
	if !modulePattern.MatchString(s.Module) {
		add("module", "模块码必须是小写字母开头的 [a-z0-9_]")
	}
	if s.Table != table.Name {
		add("table", fmt.Sprintf("规格表名 %s 与目标表 %s 不一致", s.Table, table.Name))
	}
	if !routePattern.MatchString(s.Route) {
		add("route", fmt.Sprintf("路由 %q 非法，必须以 / 开头且只含小写字母、数字和连字符", s.Route))
	}
	if s.Menu.Parent == "" {
		add("menu.parent", "菜单父节点不能为空")
	}
	switch s.DataScope {
	case "":
	case "dept":
		if _, ok := table.Column("dept_id"); !ok {
			add("dataScope", "dataScope: dept 需要表中存在 dept_id 列")
		}
	default:
		add("dataScope", fmt.Sprintf("dataScope %q 非法，可选 \"\" 或 dept", s.DataScope))
	}

	want := PermissionCodes(s.Module)
	if !sameSet(s.Permissions, want) {
		add("permissions", fmt.Sprintf("权限码必须恰好是 %v", want))
	}

	primary, ok := table.PrimaryKey()
	if !ok || primary.Name != "id" {
		add("", fmt.Sprintf("表 %s 缺少名为 id 的主键", table.Name))
	}

	seen := make(map[string]struct{}, len(s.Fields))
	for _, field := range s.Fields {
		if field.Column == "" {
			add("", "字段缺少 column")
			continue
		}
		if _, exists := seen[field.Column]; exists {
			add(field.Column, "字段重复")
		}
		seen[field.Column] = struct{}{}

		column, exists := table.Column(field.Column)
		if !exists {
			drift(field.Column, fmt.Sprintf("字段 %s 不在表 %s 中（表已删列；确认后删除该字段，或运行 init --refresh --drop-columns）", field.Column, table.Name))
			continue
		}
		if hiddenColumn(column) {
			add(field.Column, fmt.Sprintf("字段 %s 是由生成器自动处理的隐藏列", field.Column))
		}
		kind := schema.KindOf(column.DBType)
		if kind == schema.KindUnknown {
			warn(field.Column, fmt.Sprintf("字段 %s 的类型 %s 未知", field.Column, column.DBType))
		}
		if column.Nullable && kind != schema.KindTime {
			add(field.Column, fmt.Sprintf("字段 %s 可为空，生成的实体类型会变成指针；请改为 NOT NULL 并给出默认值", field.Column))
		}
		if !slices.Contains(ValidControls, field.Control) {
			add(field.Column, fmt.Sprintf("控件 %q 非法，可选 %v", field.Control, ValidControls))
		}
		if !field.List && !field.Form {
			add(field.Column, "字段必须至少出现在列表或表单中")
		}
		if field.Required && !field.Form {
			add(field.Column, "必填字段必须出现在表单中")
		}
		switch field.Query {
		case "", "eq", "like", "between":
		default:
			add(field.Column, fmt.Sprintf("查询算子 %q 非法", field.Query))
		}
		if field.Query == "between" && kind != schema.KindTime {
			add(field.Column, "between 只适用于时间字段")
		}
		switch {
		case field.Dict != "" && field.Control != "select":
			add(field.Column, "声明 dict 时必须使用 select 控件")
		case field.Dict == "" && field.Control == "select":
			add(field.Column, "select 控件必须声明 dict")
		case field.Dict != "" && strings.TrimSpace(field.Dict) != field.Dict:
			add(field.Column, "dict code 不能包含首尾空白")
		}
		if field.Mask != "" {
			if !slices.Contains(ValidMasks, field.Mask) {
				add(field.Column, fmt.Sprintf("脱敏规则 %q 非法，可选 %v", field.Mask, ValidMasks))
			}
			if kind != schema.KindString {
				add(field.Column, "脱敏只支持字符串字段")
			}
		}
		if field.MaxLength < 0 {
			add(field.Column, "maxLength 不能为负数")
		}
		if field.MaxLength > 0 && kind != schema.KindString && kind != schema.KindUnknown {
			add(field.Column, "maxLength 只适用于字符串字段")
		}
	}
	if len(s.Fields) == 0 {
		add("", "规格至少需要一个字段")
	}
	for _, column := range table.Columns {
		if hiddenColumn(column) || infrastructureColumn(column) {
			continue
		}
		if _, ok := seen[column.Name]; !ok {
			drift(column.Name, fmt.Sprintf("表新增列 %s 未被规格覆盖；运行 init --refresh 合并", column.Name))
		}
	}
	return problems
}

func sameSet(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	gotCopy := slices.Clone(got)
	wantCopy := slices.Clone(want)
	slices.Sort(gotCopy)
	slices.Sort(wantCopy)
	return slices.Equal(gotCopy, wantCopy)
}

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

// ValidControls are the interface controls the templates implement. "dept" is
// the v2 department picker used by data-scoped modules.
var ValidControls = []string{"input", "textarea", "number", "switch", "select", "datetime", "dept"}

// ValidMasks are the masking rules internal/service/mask implements.
var ValidMasks = []string{"phone", "email", "id_card", "bank_card", "address"}

type findings struct {
	problems []Problem
}

func (f *findings) add(field, message string) {
	f.problems = append(f.problems, Problem{Field: field, Message: message})
}

func (f *findings) drift(field, message string) {
	f.problems = append(f.problems, Problem{Field: field, Message: message, Drift: true})
}

func (f *findings) warn(field, message string) {
	f.problems = append(f.problems, Problem{Field: field, Message: message, Warning: true})
}

// Validate checks a single-table spec against the live table.
func Validate(s Spec, table schema.Table) []Problem {
	return ValidateAll(s, table, nil, nil)
}

// ValidateAll checks a spec against the live table and, for v2 specs, the
// child tables it declares. others carries the other committed specs so a
// detail table cannot be claimed by two modules.
func ValidateAll(s Spec, table schema.Table, children map[string]schema.Table, others []Spec) []Problem {
	f := &findings{}

	if s.Version != 1 && s.Version != 2 {
		f.add("", fmt.Sprintf("规格版本必须是 1 或 2，实际是 %d", s.Version))
	}
	if s.Version == 1 && s.HasNewKeys() {
		f.add("version", "details/tree/batchField/import/export 需要 version: 2")
	}
	if !modulePattern.MatchString(s.Module) {
		f.add("module", "模块码必须是小写字母开头的 [a-z0-9_]")
	}
	if s.Table != table.Name {
		f.add("table", fmt.Sprintf("规格表名 %s 与目标表 %s 不一致", s.Table, table.Name))
	}
	if !routePattern.MatchString(s.Route) {
		f.add("route", fmt.Sprintf("路由 %q 非法，必须以 / 开头且只含小写字母、数字和连字符", s.Route))
	}
	if s.Menu.Parent == "" {
		f.add("menu.parent", "菜单父节点不能为空")
	}
	switch s.DataScope {
	case "":
	case "dept":
		if _, ok := table.Column("dept_id"); !ok {
			f.add("dataScope", "dataScope: dept 需要表中存在 dept_id 列")
		}
		if s.Version == 2 {
			if field, ok := s.Field("dept_id"); !ok {
				f.add("dataScope", "version: 2 的 dataScope: dept 需要把 dept_id 声明为表单字段")
			} else if !field.Form {
				f.add("dept_id", "部门字段必须出现在表单中")
			} else if field.Control != "dept" {
				f.add("dept_id", "部门字段必须使用 dept 控件")
			}
		}
	default:
		f.add("dataScope", fmt.Sprintf("dataScope %q 非法，可选 \"\" 或 dept", s.DataScope))
	}

	want := PermissionCodes(s.Module)
	if !sameSet(s.Permissions, want) {
		f.add("permissions", fmt.Sprintf("权限码必须恰好是 %v", want))
	}

	primary, ok := table.PrimaryKey()
	if !ok || primary.Name != "id" {
		f.add("", fmt.Sprintf("表 %s 缺少名为 id 的主键", table.Name))
	}

	labels := make(map[string]string)
	autoCovered := make(map[string]struct{})
	if s.Tree != nil && s.Tree.ParentColumn != "" && s.Version == 2 {
		autoCovered[s.Tree.ParentColumn] = struct{}{}
	}
	f.validateFieldSet(s.Fields, table, "", labels, autoCovered)
	if len(s.Fields) == 0 {
		f.add("", "规格至少需要一个字段")
	}

	if s.Version == 2 {
		f.capabilities(s, table)
		f.details(s, children, others, labels)
	}

	return f.problems
}

// validateFieldSet checks one table's field list. prefix is empty for the
// module's own table and "<table>." for a child table, so findings name the
// table that owns the bad field.
func (f *findings) validateFieldSet(fields []Field, table schema.Table, prefix string, labels map[string]string, autoCovered map[string]struct{}) {
	seen := make(map[string]struct{}, len(fields))
	for _, field := range fields {
		if field.Column == "" {
			f.add(prefix, "字段缺少 column")
			continue
		}
		name := prefix + field.Column
		if _, exists := seen[field.Column]; exists {
			f.add(name, "字段重复")
		}
		seen[field.Column] = struct{}{}

		if label := strings.TrimSpace(field.Label); label != "" {
			if where, exists := labels[label]; exists {
				f.add(name, fmt.Sprintf("label %q 与 %s 重复", label, where))
			} else {
				labels[label] = name
			}
		}

		column, exists := table.Column(field.Column)
		if !exists {
			f.drift(name, fmt.Sprintf("字段 %s 不在表 %s 中（表已删列；确认后删除该字段，或运行 init --refresh --drop-columns）", field.Column, table.Name))
			continue
		}
		if hiddenColumn(column) {
			f.add(name, fmt.Sprintf("字段 %s 是由生成器自动处理的隐藏列", field.Column))
		}
		if field.Column == "created_by" && field.Form {
			f.add(name, "created_by 由生成器自动写入，不能出现在表单中")
		}
		kind := schema.KindOf(column.DBType)
		if kind == schema.KindUnknown {
			f.warn(name, fmt.Sprintf("字段 %s 的类型 %s 未知", field.Column, column.DBType))
		}
		if column.Nullable && kind != schema.KindTime {
			f.add(name, fmt.Sprintf("字段 %s 可为空，生成的实体类型会变成指针；请改为 NOT NULL 并给出默认值", field.Column))
		}
		if !slices.Contains(ValidControls, field.Control) {
			f.add(name, fmt.Sprintf("控件 %q 非法，可选 %v", field.Control, ValidControls))
		}
		if !field.List && !field.Form {
			f.add(name, "字段必须至少出现在列表或表单中")
		}
		if field.Required && !field.Form {
			f.add(name, "必填字段必须出现在表单中")
		}
		switch field.Query {
		case "", "eq", "like", "between":
		default:
			f.add(name, fmt.Sprintf("查询算子 %q 非法", field.Query))
		}
		if field.Query == "between" && kind != schema.KindTime {
			f.add(name, "between 只适用于时间字段")
		}
		switch {
		case field.Dict != "" && field.Control != "select":
			f.add(name, "声明 dict 时必须使用 select 控件")
		case field.Dict == "" && field.Control == "select":
			f.add(name, "select 控件必须声明 dict")
		case field.Dict != "" && strings.TrimSpace(field.Dict) != field.Dict:
			f.add(name, "dict code 不能包含首尾空白")
		}
		if field.Control == "dept" {
			if field.Column != "dept_id" {
				f.add(name, "dept 控件只用于 dept_id 列")
			}
			if kind != schema.KindInt && kind != schema.KindInt64 {
				f.add(name, "dept 控件只适用于整数列")
			}
			if !field.Form {
				f.add(name, "dept 控件必须出现在表单中")
			}
		}
		if field.Mask != "" {
			if !slices.Contains(ValidMasks, field.Mask) {
				f.add(name, fmt.Sprintf("脱敏规则 %q 非法，可选 %v", field.Mask, ValidMasks))
			}
			if kind != schema.KindString {
				f.add(name, "脱敏只支持字符串字段")
			}
		}
		if field.MaxLength < 0 {
			f.add(name, "maxLength 不能为负数")
		}
		if field.MaxLength > 0 && kind != schema.KindString && kind != schema.KindUnknown {
			f.add(name, "maxLength 只适用于字符串字段")
		}
	}
	for _, column := range table.Columns {
		if hiddenColumn(column) || infrastructureColumn(column) {
			continue
		}
		if _, ok := autoCovered[column.Name]; ok {
			continue
		}
		if _, ok := seen[column.Name]; !ok {
			f.drift(prefix+column.Name, fmt.Sprintf("表新增列 %s 未被规格覆盖；运行 init --refresh 合并", column.Name))
		}
	}
}

// capabilities enforces the v1.5 combination matrix and the keys that depend
// on it.
func (f *findings) capabilities(s Spec, table schema.Table) {
	if len(s.Details) > 3 {
		f.add("details", "主子表最多声明 3 张子表")
	}
	if len(s.Details) > 0 {
		if s.Tree != nil {
			f.add("tree", "主子表不能组合树表")
		}
		if s.Import {
			f.add("import", "主子表不能组合导入")
		}
		if s.Export {
			f.add("export", "主子表不能组合导出")
		}
		if s.BatchField != "" {
			f.add("batchField", "主子表不能组合批量操作")
		}
	}
	if s.Tree != nil {
		if s.Import {
			f.add("import", "树表不能组合导入")
		}
		switch {
		case s.Tree.ParentColumn == "":
			f.add("tree.parentColumn", "parentColumn 不能为空")
		case missingColumn(table, s.Tree.ParentColumn):
			f.add("tree.parentColumn", fmt.Sprintf("父节点列 %s 不在表 %s 中", s.Tree.ParentColumn, table.Name))
		default:
			column, _ := table.Column(s.Tree.ParentColumn)
			kind := schema.KindOf(column.DBType)
			if kind != schema.KindInt && kind != schema.KindInt64 {
				f.add("tree.parentColumn", "父节点列必须是整数列")
			}
		}
	}
	if s.BatchField != "" {
		if field, ok := s.Field(s.BatchField); !ok {
			f.add("batchField", fmt.Sprintf("batchField %q 不是规格字段", s.BatchField))
		} else if field.Control != "switch" && field.Dict == "" {
			f.add("batchField", "batchField 必须是 switch 或字典字段")
		}
	}
	if s.Import && !anyField(s.Fields, func(field Field) bool { return field.Form }) {
		f.add("import", "导入至少需要一个表单字段")
	}
	if s.Export && !anyField(s.Fields, func(field Field) bool { return field.List }) {
		f.add("export", "导出至少需要一个列表字段")
	}
}

// details validates each child table and the ownership of its table name.
func (f *findings) details(s Spec, children map[string]schema.Table, others []Spec, labels map[string]string) {
	seen := make(map[string]struct{}, len(s.Details))
	for _, detail := range s.Details {
		where := "details"
		if detail.Table != "" {
			where = "details." + detail.Table
		}
		if detail.Table == "" {
			f.add("details", "子表缺少 table")
			continue
		}
		if detail.Table == s.Table {
			f.add(where, "子表不能与主表相同")
			continue
		}
		if _, duplicate := seen[detail.Table]; duplicate {
			f.add(where, "子表重复")
			continue
		}
		seen[detail.Table] = struct{}{}

		child, ok := children[detail.Table]
		if !ok {
			f.add(where, fmt.Sprintf("子表 %s 未加载，无法校验", detail.Table))
			continue
		}
		if detail.ForeignKey == "" {
			f.add(where, "缺少 foreignKey")
		} else if column, exists := child.Column(detail.ForeignKey); !exists {
			f.add(where, fmt.Sprintf("外键列 %s 不在子表 %s 中", detail.ForeignKey, detail.Table))
		} else {
			kind := schema.KindOf(column.DBType)
			if kind != schema.KindInt && kind != schema.KindInt64 {
				f.add(where, "外键必须是整数列")
			}
		}
		if len(detail.Fields) == 0 {
			f.add(where, "子表至少需要一个字段")
		} else {
			for _, field := range detail.Fields {
				if field.Column != "" && field.Column == detail.ForeignKey {
					f.add(where+"."+field.Column, "外键列由主表自动填充，不能出现在子表字段中")
				}
			}
			autoCovered := map[string]struct{}{}
			if detail.ForeignKey != "" {
				autoCovered[detail.ForeignKey] = struct{}{}
			}
			f.validateFieldSet(detail.Fields, child, detail.Table+".", labels, autoCovered)
		}
	}
	for _, detail := range s.Details {
		if detail.Table == "" {
			continue
		}
		for _, other := range others {
			if other.Module == s.Module {
				continue
			}
			if other.Table == detail.Table || other.HasDetailTable(detail.Table) {
				f.add("details."+detail.Table, fmt.Sprintf("表 %s 已被模块 %s 占用", detail.Table, other.Module))
			}
		}
	}
}

func missingColumn(table schema.Table, name string) bool {
	_, ok := table.Column(name)
	return !ok
}

func anyField(fields []Field, match func(Field) bool) bool {
	for _, field := range fields {
		if match(field) {
			return true
		}
	}
	return false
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

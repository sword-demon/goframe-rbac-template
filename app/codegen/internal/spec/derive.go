package spec

import (
	"fmt"
	"strings"

	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/schema"
)

// Derive proposes a spec from an existing table. The result is a starting
// point for review, not a guess that bypasses it: dictionary codes and any
// richer interface choice still have to be edited by hand.
func Derive(table schema.Table, module string) (Spec, []Problem) {
	result := Spec{
		Version:     1,
		Module:      module,
		Table:       table.Name,
		Route:       Route(module),
		Menu:        Menu{Name: table.Comment, Parent: "menu:system", Icon: "Grid"},
		Permissions: PermissionCodes(module),
	}
	if result.Menu.Name == "" {
		result.Menu.Name = GoName(module)
	}

	var problems []Problem
	primary, ok := table.PrimaryKey()
	if !ok || primary.Name != "id" {
		problems = append(problems, Problem{
			Message: fmt.Sprintf("表 %s 缺少名为 id 的主键，生成器只支持单表自增 id", table.Name),
		})
	}

	for _, column := range table.Columns {
		if hiddenColumn(column) || infrastructureColumn(column) {
			continue
		}
		kind := schema.KindOf(column.DBType)
		if kind == schema.KindUnknown {
			problems = append(problems, Problem{
				Field:   column.Name,
				Message: fmt.Sprintf("字段 %s 的类型 %s 未知，按文本控件生成", column.Name, column.DBType),
				Warning: true,
			})
		}
		result.Fields = append(result.Fields, deriveField(column, kind))
	}
	return result, problems
}

func deriveField(column schema.Column, kind schema.Kind) Field {
	control := "input"
	switch {
	case column.Name == "status":
		control = "switch"
	case column.Name == "sort":
		control = "number"
	case kind == schema.KindBool:
		control = "switch"
	case kind == schema.KindInt, kind == schema.KindInt64, kind == schema.KindFloat:
		control = "number"
	case kind == schema.KindTime:
		control = "datetime"
	case kind == schema.KindString && (isLongText(column.DBType) || column.Length >= 255):
		control = "textarea"
	}

	query := ""
	switch {
	case column.Name == "status":
		query = "eq"
	case strings.Contains(column.Name, "name"), strings.Contains(column.Name, "code"):
		query = "like"
	}

	label := column.Comment
	if label == "" {
		label = column.Name
	}
	field := Field{
		Column:   column.Name,
		Label:    label,
		Control:  control,
		Required: !column.Nullable && !column.HasDefault && kind != schema.KindTime,
		List:     true,
		Form:     kind != schema.KindTime,
		Query:    query,
	}
	if kind == schema.KindString && column.Length > 0 {
		field.MaxLength = column.Length
	}
	return field
}

func hiddenColumn(column schema.Column) bool {
	switch column.Name {
	case "id", "created_at", "updated_at", "deleted_at":
		return true
	}
	return column.Primary && column.AutoIncrement
}

// infrastructureColumn reports columns the generator reads from the table
// itself for data scope and audit. They need no spec entry; a spec may still
// declare one when the screen should expose it.
func infrastructureColumn(column schema.Column) bool {
	switch column.Name {
	case "dept_id", "created_by":
		return true
	}
	return false
}

func isLongText(dbType string) bool {
	switch strings.ToLower(dbType) {
	case "text", "tinytext", "mediumtext", "longtext", "json", "jsonb":
		return true
	}
	return false
}

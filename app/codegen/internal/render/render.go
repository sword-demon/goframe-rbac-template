// Package render turns a module spec plus a live table into the files a
// generated module consists of. Rendering is pure: it touches neither the
// filesystem nor the database, which keeps the output golden-testable.
package render

import (
	"bytes"
	"embed"
	"fmt"
	"go/format"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"text/template"

	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/schema"
	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/spec"
)

//go:embed templates/*.tmpl
var templates embed.FS

// Kind is the overwrite policy of a generated file.
type Kind int

const (
	// ScaffoldOnce is user-owned after the first generation: regenerate only
	// with --force.
	ScaffoldOnce Kind = iota
	// GeneratedOwned is rewritten on every generation.
	GeneratedOwned
)

// File is one output file, relative to the repository root.
type File struct {
	Path    string
	Kind    Kind
	Content []byte
}

type outputFile struct {
	path     string
	template string
	kind     Kind
}

// Files renders every artifact for a module. importPrefix is the module path
// from go.mod, used in generated Go imports.
func Files(s spec.Spec, table schema.Table, importPrefix string) ([]File, error) {
	return FilesWithOverrides(s, table, importPrefix, "")
}

// FilesWithOverrides is Files plus a template override directory. A file in
// overrideDir whose base name matches a built-in template replaces it, so a
// team can pin its own style without editing the generator.
func FilesWithOverrides(s spec.Spec, table schema.Table, importPrefix, overrideDir string) ([]File, error) {
	if err := ensureCapabilitiesRendered(s); err != nil {
		return nil, err
	}
	model, err := buildModel(s, table, importPrefix)
	if err != nil {
		return nil, err
	}
	parsed, err := template.New("").ParseFS(templates, "templates/*.tmpl")
	if err != nil {
		return nil, err
	}
	if overrideDir != "" {
		if _, statErr := os.Stat(overrideDir); statErr == nil {
			parsed, err = parsed.ParseGlob(filepath.Join(overrideDir, "*.tmpl"))
			if err != nil {
				return nil, fmt.Errorf("解析模板覆盖目录 %s: %w", overrideDir, err)
			}
		} else if !os.IsNotExist(statErr) {
			return nil, statErr
		}
	}

	outputs := []outputFile{
		{path.Join("app/admin/api", model.GoPackage, "v1", model.GoPackage+".go"), "api.go.tmpl", ScaffoldOnce},
		{path.Join("app/admin/internal/controller/generated", model.GoPackage+".go"), "controller.go.tmpl", ScaffoldOnce},
		{path.Join("app/admin/internal/service", model.GoPackage, model.GoPackage+".go"), "service.go.tmpl", ScaffoldOnce},
		{path.Join("app/admin/internal/boot", "generated_"+model.Module+".go"), "seed.go.tmpl", GeneratedOwned},
		{path.Join("web/src/api/generated", model.GoPackage+".ts"), "client.ts.tmpl", GeneratedOwned},
		{path.Join("web/src/views/system", model.Kebab, "index.vue"), "view.vue.tmpl", ScaffoldOnce},
	}
	if model.DataScope == "dept" {
		outputs = append(outputs, outputFile{
			path:     path.Join("app/admin/internal/service/scope", "generated_"+model.Module+".go"),
			template: "scope.go.tmpl",
			kind:     GeneratedOwned,
		})
	}

	files := make([]File, 0, len(outputs))
	for _, output := range outputs {
		var buffer bytes.Buffer
		if err = parsed.ExecuteTemplate(&buffer, output.template, model); err != nil {
			return nil, fmt.Errorf("render %s: %w", output.template, err)
		}
		content := buffer.Bytes()
		if strings.HasSuffix(output.path, ".go") {
			formatted, formatErr := format.Source(content)
			if formatErr != nil {
				return nil, fmt.Errorf("format %s: %w\n%s", output.path, formatErr, content)
			}
			content = formatted
		}
		files = append(files, File{Path: output.path, Kind: output.kind, Content: content})
	}
	return files, nil
}

// ensureCapabilitiesRendered guards the incremental delivery of v1.5: a spec
// may declare a capability before the ticket that renders it has landed, but
// generation must fail loudly instead of writing a module that silently lacks
// it. Each ticket removes its own entry.
func ensureCapabilitiesRendered(s spec.Spec) error {
	var pending []string
	if len(s.Details) > 0 {
		pending = append(pending, "details")
	}
	if s.Tree != nil {
		pending = append(pending, "tree")
	}
	if s.BatchField != "" {
		pending = append(pending, "batchField")
	}
	if s.Import {
		pending = append(pending, "import")
	}
	if s.Export {
		pending = append(pending, "export")
	}
	if len(pending) > 0 {
		return fmt.Errorf("模块 %s 声明了尚未实现的能力 %v；对应 v1.5 票完成前不能生成", s.Module, pending)
	}
	return nil
}

// Model is the template input. Everything the templates branch on is decided
// here so the templates stay close to the target source.
type Model struct {
	ImportPrefix  string
	Version       int
	Module        string
	GoPackage     string
	GoName        string
	Kebab         string
	TableGoName   string
	IDNeedsCast   bool
	Route         string
	MenuPath      string
	MenuCode      string
	Component     string
	MenuName      string
	MenuParent    string
	MenuIcon      string
	MenuSort      int
	Permissions   []string
	Actions       []SeedAction
	ClientName    string
	DataScope     string
	Audit         bool
	Fields        []FieldModel
	ItemFields    []FieldModel
	ListFields    []FieldModel
	FormFields    []FieldModel
	QueryFields   []FieldModel
	BetweenFields []FieldModel
	DictFields    []FieldModel
	HasCreatedAt  bool
	SortColumn    bool
	StatusField   bool
	NeedsStrings  bool
	HasMasked     bool
	HasDict       bool
	HasBetween    bool
	HasCreatedBy  bool
	// ScopeFix renders the v2 data-scope create path: created_by/dept_id are
	// written explicitly and the department is checked against the actor's
	// effective scope. v1 specs keep their original output.
	ScopeFix     bool
	DeptGoName   string
	DeptJSONName string
	HasDept      bool
}

// SeedAction is one generated permission row's code and display name.
type SeedAction struct {
	Code string
	Name string
}

// FieldModel is one spec field joined with its physical column.
type FieldModel struct {
	Column         string
	GoName         string
	JSONName       string
	GoType         string
	TSType         string
	Control        string
	Label          string
	Required       bool
	MaxLength      int
	List           bool
	Form           bool
	Query          string
	QueryGoType    string
	ZeroValue      string
	FilterZero     string
	DefaultTag     string
	ValidationTag  string
	IsString       bool
	IsTime         bool
	IsStatus       bool
	IsDict         bool
	Dict           string
	DictNumeric    bool
	IsMasked       bool
	Mask           string
	MaskFunc       string
	IsDept         bool
	Between        bool
	StartName      string
	EndName        string
	StartJSON      string
	EndJSON        string
	RequiredString bool
}

func buildModel(s spec.Spec, table schema.Table, importPrefix string) (Model, error) {
	model := Model{
		ImportPrefix: importPrefix,
		Version:      s.Version,
		Module:       s.Module,
		GoPackage:    spec.GoPackage(s.Module),
		GoName:       spec.GoName(s.Module),
		Kebab:        spec.Kebab(s.Module),
		TableGoName:  spec.GoName(table.Name),
		Route:        s.Route,
		MenuPath:     spec.MenuPath(s.Module),
		MenuCode:     spec.MenuCode(s.Module),
		Component:    spec.Component(s.Module),
		MenuName:     s.Menu.Name,
		MenuParent:   s.Menu.Parent,
		MenuIcon:     s.Menu.Icon,
		MenuSort:     s.Menu.Sort,
		Permissions:  s.Permissions,
		ClientName:   spec.ClientName(s.Module),
		DataScope:    s.DataScope,
		Audit:        s.Audit,
		HasCreatedBy: hasColumn(table, "created_by"),
		ScopeFix:     s.Version >= 2 && s.DataScope == "dept",
	}

	primary, ok := table.PrimaryKey()
	if !ok {
		return Model{}, fmt.Errorf("table %s has no primary key", table.Name)
	}
	model.IDNeedsCast = schema.KindOf(primary.DBType) == schema.KindInt
	model.HasCreatedAt = hasColumn(table, "created_at")
	model.SortColumn = hasColumn(table, "sort")
	model.StatusField = hasColumn(table, "status")
	model.Actions = seedActions(s)

	for _, field := range s.Fields {
		column, exists := table.Column(field.Column)
		if !exists {
			return Model{}, fmt.Errorf("field %s is not in table %s", field.Column, table.Name)
		}
		kind := schema.KindOf(column.DBType)
		item, err := buildField(field, column, kind)
		if err != nil {
			return Model{}, err
		}
		model.Fields = append(model.Fields, item)
		if item.List {
			model.ListFields = append(model.ListFields, item)
		}
		if item.Form {
			model.FormFields = append(model.FormFields, item)
		}
		if item.Query != "" {
			model.QueryFields = append(model.QueryFields, item)
		}
		if item.Query == "like" || (item.Form && item.IsString) {
			model.NeedsStrings = true
		}
		if item.Between {
			model.HasBetween = true
			model.BetweenFields = append(model.BetweenFields, item)
		}
		if item.IsDict {
			model.HasDict = true
			model.DictFields = append(model.DictFields, item)
		}
		if item.IsMasked {
			model.HasMasked = true
		}
		if item.IsDept && item.Form {
			model.HasDept = true
			model.DeptGoName = item.GoName
			model.DeptJSONName = item.JSONName
		}
	}
	if model.ScopeFix && model.DeptGoName == "" {
		return Model{}, fmt.Errorf("dataScope: dept 的 version: 2 模块需要 dept 表单字段")
	}
	for _, item := range model.Fields {
		if item.List || item.Form {
			model.ItemFields = append(model.ItemFields, item)
		}
	}
	return model, nil
}

func seedActions(s spec.Spec) []SeedAction {
	actions := make([]SeedAction, 0, len(s.Permissions))
	for _, code := range s.Permissions {
		name := s.Menu.Name
		switch {
		case strings.HasSuffix(code, ":list"):
			name = "查询" + s.Menu.Name
		case strings.HasSuffix(code, ":create"):
			name = "新增" + s.Menu.Name
		case strings.HasSuffix(code, ":update"):
			name = "编辑" + s.Menu.Name
		case strings.HasSuffix(code, ":delete"):
			name = "删除" + s.Menu.Name
		}
		actions = append(actions, SeedAction{Code: code, Name: name})
	}
	return actions
}

func buildField(field spec.Field, column schema.Column, kind schema.Kind) (FieldModel, error) {
	goType, tsType, isString, isTime, zero := typeInfo(kind)
	defaultTag, zero := defaultInfo(column, kind, zero)
	item := FieldModel{
		Column:         field.Column,
		GoName:         spec.GoName(field.Column),
		JSONName:       spec.JSONName(field.Column),
		GoType:         goType,
		TSType:         tsType,
		Control:        field.Control,
		Label:          sanitizeLabel(field.Label),
		Required:       field.Required,
		MaxLength:      field.MaxLength,
		List:           field.List,
		Form:           field.Form,
		Query:          field.Query,
		ZeroValue:      zero,
		DefaultTag:     defaultTag,
		ValidationTag:  validationTag(field, isString),
		IsString:       isString,
		IsTime:         isTime,
		IsStatus:       field.Column == "status",
		RequiredString: field.Required && isString,
		IsDept:         field.Control == "dept",
	}
	if field.Dict != "" {
		item.IsDict = true
		item.Dict = field.Dict
		item.DictNumeric = !isString
	}
	if field.Mask != "" {
		item.IsMasked = true
		item.Mask = field.Mask
		item.MaskFunc = maskFunc(field.Mask)
	}
	if field.Query == "between" {
		item.Between = true
		item.StartName = item.GoName + "Start"
		item.EndName = item.GoName + "End"
		item.StartJSON = item.JSONName + "Start"
		item.EndJSON = item.JSONName + "End"
	}
	switch field.Query {
	case "eq":
		item.QueryGoType = "*" + goType
		if isString {
			item.FilterZero = "''"
		} else {
			item.FilterZero = "undefined"
		}
	case "like":
		item.QueryGoType = "string"
		item.FilterZero = "''"
	case "between":
		item.QueryGoType = "*time.Time"
	}
	return item, nil
}

func maskFunc(mask string) string {
	switch mask {
	case "phone":
		return "Phone"
	case "email":
		return "Email"
	case "id_card":
		return "IDCard"
	case "bank_card":
		return "BankCard"
	case "address":
		return "Address"
	default:
		return ""
	}
}

func typeInfo(kind schema.Kind) (goType, tsType string, isString, isTime bool, zero string) {
	switch kind {
	case schema.KindInt:
		return "int", "number", false, false, "0"
	case schema.KindInt64:
		return "int64", "number", false, false, "0"
	case schema.KindFloat:
		return "float64", "number", false, false, "0"
	case schema.KindBool:
		return "bool", "boolean", false, false, "false"
	case schema.KindTime:
		return "string", "string", false, true, "''"
	default:
		return "string", "string", true, false, "''"
	}
}

// defaultInfo mirrors a column default into the request tag and the Vue form,
// so a field omitted from a create request lands on the same value the table
// would choose. Expression defaults (CURRENT_TIMESTAMP and friends) are left
// alone; they only occur on hidden columns.
func defaultInfo(column schema.Column, kind schema.Kind, zero string) (tag, value string) {
	if !column.HasDefault || column.Default == "" {
		return "", zero
	}
	switch kind {
	case schema.KindInt, schema.KindInt64:
		number, err := strconv.ParseInt(column.Default, 10, 64)
		if err != nil {
			return "", zero
		}
		literal := strconv.FormatInt(number, 10)
		return fmt.Sprintf(` d:"%s"`, literal), literal
	case schema.KindFloat:
		number, err := strconv.ParseFloat(column.Default, 64)
		if err != nil {
			return "", zero
		}
		literal := strconv.FormatFloat(number, 'g', -1, 64)
		return fmt.Sprintf(` d:"%s"`, literal), literal
	case schema.KindString:
		if strings.ContainsAny(column.Default, `",`) {
			return "", zero
		}
		return fmt.Sprintf(` d:"%s"`, column.Default), "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(column.Default) + "'"
	default:
		return "", zero
	}
}

func validationTag(field spec.Field, isString bool) string {
	var rules, messages []string
	if field.Required {
		rules = append(rules, "required")
		messages = append(messages, field.Label+"不能为空")
	}
	if isString && field.MaxLength > 0 {
		rules = append(rules, fmt.Sprintf("max-length:%d", field.MaxLength))
		messages = append(messages, fmt.Sprintf("%s最多%d个字符", field.Label, field.MaxLength))
	}
	if len(rules) == 0 {
		return ""
	}
	return fmt.Sprintf(" v:\"%s#%s\"", strings.Join(rules, "|"), strings.Join(messages, "|"))
}

func sanitizeLabel(label string) string {
	replacer := strings.NewReplacer(`"`, "'", "`", "'", "<", "", ">", "")
	return replacer.Replace(label)
}

func hasColumn(table schema.Table, name string) bool {
	_, ok := table.Column(name)
	return ok
}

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
	// data overrides the module model for templates rendered per child table.
	data any
}

// DetailView is the template input of one child service file: the module model
// plus the child it belongs to.
type DetailView struct {
	Model  Model
	Detail DetailModel
}

// Files renders every artifact for a module. importPrefix is the module path
// from go.mod, used in generated Go imports. children holds the child tables an
// aggregate spec declares, keyed by table name.
func Files(s spec.Spec, table schema.Table, children map[string]schema.Table, importPrefix string) ([]File, error) {
	return FilesWithOverrides(s, table, children, importPrefix, "")
}

// FilesWithOverrides is Files plus a template override directory. A file in
// overrideDir whose base name matches a built-in template replaces it, so a
// team can pin its own style without editing the generator.
func FilesWithOverrides(s spec.Spec, table schema.Table, children map[string]schema.Table, importPrefix, overrideDir string) ([]File, error) {
	model, err := buildModel(s, table, children, importPrefix)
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
		{path: path.Join("app/admin/api", model.GoPackage, "v1", model.GoPackage+".go"), template: "api.go.tmpl", kind: ScaffoldOnce},
		{path: path.Join("app/admin/internal/controller/generated", model.GoPackage+".go"), template: "controller.go.tmpl", kind: ScaffoldOnce},
		{path: path.Join("app/admin/internal/service", model.GoPackage, model.GoPackage+".go"), template: "service.go.tmpl", kind: ScaffoldOnce},
		{path: path.Join("app/admin/internal/boot", "generated_"+model.Module+".go"), template: "seed.go.tmpl", kind: GeneratedOwned},
		{path: path.Join("web/src/api/generated", model.GoPackage+".ts"), template: "client.ts.tmpl", kind: GeneratedOwned},
		{path: path.Join("web/src/views/system", model.Kebab, "index.vue"), template: "view.vue.tmpl", kind: ScaffoldOnce},
	}
	if model.HasImport || model.HasExport {
		outputs = append(outputs, outputFile{
			path:     path.Join("app/admin/internal/service", model.GoPackage, "sheet.go"),
			template: "sheet.go.tmpl",
			kind:     ScaffoldOnce,
		})
	}
	if model.HasBatch {
		outputs = append(outputs, outputFile{
			path:     path.Join("app/admin/internal/service", model.GoPackage, "batch.go"),
			template: "batch.go.tmpl",
			kind:     ScaffoldOnce,
		})
	}
	if model.DataScope == "dept" {
		outputs = append(outputs, outputFile{
			path:     path.Join("app/admin/internal/service/scope", "generated_"+model.Module+".go"),
			template: "scope.go.tmpl",
			kind:     GeneratedOwned,
		})
	}
	for _, detail := range model.Details {
		outputs = append(outputs, outputFile{
			path:     path.Join("app/admin/internal/service", model.GoPackage, detail.FileName),
			template: "detail_service.go.tmpl",
			kind:     ScaffoldOnce,
			data:     DetailView{Model: model, Detail: detail},
		})
	}

	files := make([]File, 0, len(outputs))
	for _, output := range outputs {
		var buffer bytes.Buffer
		data := output.data
		if data == nil {
			data = model
		}
		if err = parsed.ExecuteTemplate(&buffer, output.template, data); err != nil {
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
	// MasterHasMasked reports a masked field on the master itself. The master
	// declares canUnmask only then; otherwise the first masked child does.
	MasterHasMasked bool
	HasDict         bool
	HasBetween      bool
	HasCreatedBy    bool
	// ScopeFix renders the v2 data-scope create path: created_by/dept_id are
	// written explicitly and the department is checked against the actor's
	// effective scope. v1 specs keep their original output.
	ScopeFix     bool
	DeptGoName   string
	DeptJSONName string
	HasDept      bool
	// Details renders the aggregate module: one child per declared detail, in
	// spec order, each with its own service file and view tab.
	Details    []DetailModel
	HasDetails bool
	// Tree renders the tree module: nested read, ancestor-cycle checks, delete
	// guard, and a tree-select parent field taken from tree.parentColumn.
	Tree *TreeModel
	// HasImport renders the import capability: a header-only template, a
	// multipart upload and a transactional insert.
	HasImport bool
	// HasExport renders the export capability: a filtered, scoped and masked
	// spreadsheet download.
	HasExport bool
	// ImportFields are the columns an import accepts: the writable ones,
	// without id, timestamps and soft-delete columns.
	ImportFields []FieldModel
	// ExportFields are the columns an export writes: the listed ones.
	ExportFields []FieldModel
	// HasTimeField reports a timestamp in the form, which the API carries as
	// text and the ORM column stores as a time value.
	HasTimeField bool
	// ImportHasDept reports a department column an import has to resolve.
	ImportHasDept bool
	// DeptScope reports a department data scope, which an import checks the
	// resolved department against.
	DeptScope bool
	// HasBatch renders the batch capability: batch delete and a batch update of
	// the one field BatchField names.
	HasBatch bool
	// BatchField is the field a batch update may change. It is a switch or a
	// dictionary field, so its options are already known to the view.
	BatchField *FieldModel
}

// TreeModel is the tree capability of a module. The parent column itself is
// added to the field list as a form-only tree select, so the templates read it
// like any other field.
type TreeModel struct {
	ParentColumn    string
	ParentGoName    string
	ParentJSONName  string
	ParentGoType    string
	ParentTSType    string
	ParentZeroValue string
	ParentLabel     string
	// ParentNullable reports a NULL root: inputs use a pointer and a root is
	// written as NULL rather than 0.
	ParentNullable bool
	// NameJSON is the display field the parent tree select labels nodes with.
	NameJSON string
}

// DetailModel is one child table of an aggregate module.
type DetailModel struct {
	Table       string
	GoPackage   string
	GoName      string
	TableGoName string
	ForeignKey  string
	FKGoName    string
	// JSONName keys the child array in the API payload.
	JSONName string
	// InputType and ViewType name the child's request row and read row.
	InputType string
	ViewType  string
	// ChildFunc assembles the child for aggregate.Save; LoadFunc reads the
	// rows of one page of masters.
	ChildFunc string
	LoadFunc  string
	// FileName is the child service file inside the master's package.
	FileName string
	// Label is the tab title: the child table's comment, or its Go name.
	Label       string
	IDNeedsCast bool
	// FKNeedsCast reports an int foreign key, which the id-keyed loader must
	// widen to int64.
	FKNeedsCast bool
	// Fields are the child's list and form fields; the foreign key is filled
	// from the master and never declared.
	Fields    []FieldModel
	List      []FieldModel
	Form      []FieldModel
	HasSort   bool
	SortField string
	HasMasked bool
	HasDict   bool
	HasStatus bool
	HasTime   bool
	// NeedsStrings trims the child's string form fields.
	NeedsStrings bool
	// NeedsValidation renders the required/status checks, which need gerror and
	// the business codes.
	NeedsValidation bool
	// DeclaresMaskHelper renders the package's canUnmask helper here because
	// the master file does not declare one.
	DeclaresMaskHelper bool
	// Imports is the ready-to-print import block. Building it here keeps the
	// conditional blank lines correct, which nested template trimming makes
	// fragile.
	Imports string
}

// SeedAction is one generated permission row's code and display name.
type SeedAction struct {
	Code string
	Name string
}

// FieldModel is one spec field joined with its physical column.
type FieldModel struct {
	Column        string
	GoName        string
	JSONName      string
	GoType        string
	TSType        string
	Control       string
	Label         string
	Required      bool
	MaxLength     int
	List          bool
	Form          bool
	Query         string
	QueryGoType   string
	ZeroValue     string
	FilterZero    string
	DefaultTag    string
	ValidationTag string
	IsString      bool
	IsTime        bool
	IsStatus      bool
	// IsSwitch reports the 0/1 switch control, whether or not the column is named status.
	IsSwitch       bool
	IsDict         bool
	Dict           string
	DictNumeric    bool
	IsMasked       bool
	Mask           string
	MaskFunc       string
	IsDept         bool
	IsTreeParent   bool
	Between        bool
	StartName      string
	EndName        string
	StartJSON      string
	EndJSON        string
	RequiredString bool
	// SheetKind is the spreadsheet kind of the column: text, int, int64,
	// float, switch, bool, date, dict or dept.
	SheetKind string
	// SheetKindGo is the Go name of the sheet kind, so the template can name
	// the runtime constant.
	SheetKindGo string
	// ImportValue reads the column out of a parsed sheet row.
	ImportValue string
}

func buildModel(s spec.Spec, table schema.Table, children map[string]schema.Table, importPrefix string) (Model, error) {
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
			model.MasterHasMasked = true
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
	if s.Tree != nil && s.Tree.ParentColumn != "" {
		treeModel, err := buildTreeModel(s, table)
		if err != nil {
			return Model{}, err
		}
		// The parent column is a form-only tree select: declared or not, it is
		// hidden from the list and edited through a tree picker.
		declared := false
		for i := range model.Fields {
			if model.Fields[i].Column != treeModel.ParentColumn {
				continue
			}
			model.Fields[i].List = false
			model.Fields[i].Form = true
			model.Fields[i].IsTreeParent = true
			declared = true
			break
		}
		if !declared {
			parentColumn, _ := table.Column(treeModel.ParentColumn)
			synthesized := FieldModel{
				Column:       treeModel.ParentColumn,
				GoName:       treeModel.ParentGoName,
				JSONName:     treeModel.ParentJSONName,
				GoType:       treeModel.ParentGoType,
				TSType:       treeModel.ParentTSType,
				Control:      "tree",
				Label:        treeModel.ParentLabel,
				Form:         true,
				ZeroValue:    treeModel.ParentZeroValue,
				IsTreeParent: true,
			}
			synthesized.SheetKind = sheetKind(spec.Field{Column: parentColumn.Name}, schema.KindOf(parentColumn.DBType))
			synthesized.SheetKindGo = sheetKindNames[synthesized.SheetKind]
			synthesized.ImportValue = importValue(synthesized)
			model.Fields = append(model.Fields, synthesized)
		}
		model.Tree = treeModel
	}
	for _, item := range model.Fields {
		if item.List {
			model.ListFields = append(model.ListFields, item)
		}
		if item.Form {
			model.FormFields = append(model.FormFields, item)
		}
		if item.List || item.Form {
			model.ItemFields = append(model.ItemFields, item)
		}
	}
	if model.Tree != nil {
		model.Tree.NameJSON = "id"
		if len(model.ListFields) > 0 {
			model.Tree.NameJSON = model.ListFields[0].JSONName
		}
	}
	model.HasImport = s.Import
	model.HasExport = s.Export
	if s.BatchField != "" {
		for i := range model.Fields {
			if model.Fields[i].Column != s.BatchField {
				continue
			}
			model.HasBatch = true
			model.BatchField = &model.Fields[i]
			break
		}
		if !model.HasBatch {
			return Model{}, fmt.Errorf("batchField %q 不是规格字段", s.BatchField)
		}
	}
	model.DeptScope = s.DataScope == "dept"
	// The import writes the writable columns; the export writes the listed
	// ones. Both exclude id, timestamps and soft-delete columns, because those
	// are never form fields.
	model.ImportFields = model.FormFields
	model.ExportFields = model.ListFields
	if model.Tree != nil {
		// A tree export carries the raw parent id, so the hierarchy can be
		// rebuilt from the file.
		for _, item := range model.Fields {
			if !item.IsTreeParent {
				continue
			}
			model.ExportFields = append(model.ExportFields, item)
			break
		}
	}
	for _, item := range model.FormFields {
		if item.IsTime {
			model.HasTimeField = true
		}
		if item.IsDept {
			model.ImportHasDept = true
		}
	}
	for _, detail := range s.Details {
		child, ok := children[detail.Table]
		if !ok {
			return Model{}, fmt.Errorf("子表 %s 未加载", detail.Table)
		}
		item, err := buildDetail(detail, child)
		if err != nil {
			return Model{}, err
		}
		model.Details = append(model.Details, item)
	}
	model.HasDetails = len(model.Details) > 0
	declareMask := !model.MasterHasMasked
	for i := range model.Details {
		if model.Details[i].HasDict {
			model.HasDict = true
		}
		if !model.Details[i].HasMasked {
			continue
		}
		model.HasMasked = true
		if declareMask {
			model.Details[i].DeclaresMaskHelper = true
			declareMask = false
		}
	}
	for i := range model.Details {
		model.Details[i].Imports = detailImports(importPrefix, model.Details[i])
	}
	return model, nil
}

// buildTreeModel resolves the parent column of a tree module. A nullable column
// makes NULL the root value; otherwise the root value is 0.
func buildTreeModel(s spec.Spec, table schema.Table) (*TreeModel, error) {
	column, ok := table.Column(s.Tree.ParentColumn)
	if !ok {
		return nil, fmt.Errorf("tree.parentColumn %s 不在表 %s 中", s.Tree.ParentColumn, table.Name)
	}
	result := &TreeModel{
		ParentColumn:   column.Name,
		ParentGoName:   spec.GoName(column.Name),
		ParentJSONName: spec.JSONName(column.Name),
		ParentLabel:    column.Comment,
	}
	if result.ParentLabel == "" {
		result.ParentLabel = "上级"
	}
	switch schema.KindOf(column.DBType) {
	case schema.KindInt:
		result.ParentGoType = "int"
	case schema.KindInt64:
		result.ParentGoType = "int64"
	default:
		return nil, fmt.Errorf("tree.parentColumn %s 必须是整数列", column.Name)
	}
	if column.Nullable {
		result.ParentNullable = true
		result.ParentGoType = "*" + result.ParentGoType
		result.ParentTSType = "number | null"
		result.ParentZeroValue = "null"
		return result, nil
	}
	result.ParentTSType = "number"
	result.ParentZeroValue = "0"
	return result, nil
}

// buildDetail joins a child table with its spec fields. The foreign key is
// deliberately not a field: the master fills it on every write.
func buildDetail(detail spec.Detail, table schema.Table) (DetailModel, error) {
	primary, ok := table.PrimaryKey()
	if !ok {
		return DetailModel{}, fmt.Errorf("子表 %s 没有主键", table.Name)
	}
	module := spec.ModuleFromTable(detail.Table)
	item := DetailModel{
		Table:       detail.Table,
		GoPackage:   spec.GoPackage(module),
		GoName:      spec.GoName(module),
		TableGoName: spec.GoName(table.Name),
		ForeignKey:  detail.ForeignKey,
		FKGoName:    spec.GoName(detail.ForeignKey),
		JSONName:    spec.JSONName(module),
		InputType:   spec.GoName(module) + "Input",
		ViewType:    spec.GoName(module) + "View",
		ChildFunc:   "child" + spec.GoName(module),
		LoadFunc:    "load" + spec.GoName(module),
		FileName:    spec.Kebab(module) + ".go",
		Label:       sanitizeLabel(table.Comment),
		IDNeedsCast: schema.KindOf(primary.DBType) == schema.KindInt,
	}
	if item.Label == "" {
		item.Label = item.GoName
	}
	if fk, ok := table.Column(detail.ForeignKey); ok {
		item.FKNeedsCast = schema.KindOf(fk.DBType) == schema.KindInt
	}
	for _, field := range detail.Fields {
		column, exists := table.Column(field.Column)
		if !exists {
			return DetailModel{}, fmt.Errorf("子表 %s 的字段 %s 不在表中", detail.Table, field.Column)
		}
		kind := schema.KindOf(column.DBType)
		built, err := buildField(field, column, kind)
		if err != nil {
			return DetailModel{}, err
		}
		if built.IsDept {
			return DetailModel{}, fmt.Errorf("子表 %s 的字段 %s 使用了暂不支持的 dept 控件", detail.Table, field.Column)
		}
		item.Fields = append(item.Fields, built)
		if built.List {
			item.List = append(item.List, built)
		}
		if built.Form {
			item.Form = append(item.Form, built)
			if built.IsString {
				item.NeedsStrings = true
			}
			if built.RequiredString || built.IsStatus {
				item.NeedsValidation = true
			}
		}
		if built.IsMasked {
			item.HasMasked = true
		}
		if built.IsDict {
			item.HasDict = true
		}
		if built.IsStatus {
			item.HasStatus = true
		}
		if built.IsTime {
			item.HasTime = true
		}
		if field.Column == "sort" {
			item.HasSort = true
			item.SortField = built.GoName
		}
	}
	return item, nil
}

// detailImports renders the child service's import block in three groups so
// the output already follows gofmt's grouping regardless of which optional
// imports are active.
func detailImports(prefix string, item DetailModel) string {
	external := []string{"context"}
	if item.NeedsStrings {
		external = append(external, "strings")
	}
	if item.NeedsValidation {
		external = append(external, "github.com/gogf/gf/v2/errors/gerror")
	}
	local := make([]string, 0, 9)
	if item.NeedsValidation {
		local = append(local, prefix+"/app/admin/internal/consts")
	}
	local = append(local,
		prefix+"/app/admin/internal/dao",
		prefix+"/app/admin/internal/model/do",
		prefix+"/app/admin/internal/model/entity",
	)
	if item.DeclaresMaskHelper {
		local = append(local, prefix+"/app/admin/internal/service/authz")
	}
	if item.HasMasked {
		local = append(local, prefix+"/app/admin/internal/service/mask")
	}
	local = append(local, prefix+"/app/admin/internal/service/aggregate")
	if item.HasTime {
		local = append(local, prefix+"/app/admin/internal/service/refdata")
	}
	var b strings.Builder
	b.WriteString("import (\n")
	for _, path := range external {
		fmt.Fprintf(&b, "\t%q\n", path)
	}
	b.WriteString("\n")
	for _, path := range local {
		fmt.Fprintf(&b, "\t%q\n", path)
	}
	b.WriteString(")")
	return b.String()
}

func seedActions(s spec.Spec) []SeedAction {
	actions := make([]SeedAction, 0, len(s.Permissions)+2)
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
	// The capability codes are not part of the committed permission list: the
	// generator appends them and the seed writes them idempotently.
	if s.Import {
		actions = append(actions, SeedAction{Code: s.Module + ":import", Name: "导入" + s.Menu.Name})
	}
	if s.Export {
		actions = append(actions, SeedAction{Code: s.Module + ":export", Name: "导出" + s.Menu.Name})
	}
	if s.BatchField != "" {
		actions = append(actions, SeedAction{Code: s.Module + ":batch", Name: "批量更新" + s.Menu.Name})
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
		IsSwitch:       field.Control == "switch",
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
	item.SheetKind = sheetKind(field, kind)
	item.SheetKindGo = sheetKindNames[item.SheetKind]
	item.ImportValue = importValue(item)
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

// sheetKindNames maps a sheet kind to the runtime constant that names it.
var sheetKindNames = map[string]string{
	"text":   "Text",
	"int":    "Int",
	"int64":  "Int64",
	"float":  "Float",
	"switch": "Switch",
	"bool":   "Bool",
	"date":   "Date",
	"dict":   "Dict",
	"dept":   "Dept",
}

// sheetKind is the spreadsheet kind of a column. The control decides first:
// a department column and a dictionary column carry their own semantics, and
// the status column is the 0/1 switch.
func sheetKind(field spec.Field, kind schema.Kind) string {
	switch {
	case field.Control == "dept":
		return "dept"
	case field.Dict != "":
		return "dict"
	case field.Column == "status":
		return "switch"
	}
	switch kind {
	case schema.KindInt:
		return "int"
	case schema.KindInt64:
		return "int64"
	case schema.KindFloat:
		return "float"
	case schema.KindBool:
		return "bool"
	case schema.KindTime:
		return "date"
	default:
		return "text"
	}
}

// importValue reads a column out of a parsed sheet row. The accessor follows
// the column kind, so a parsed cell lands in the type the ORM expects.
func importValue(item FieldModel) string {
	switch item.SheetKind {
	case "int", "switch":
		return fmt.Sprintf("row.Int(%q)", item.Column)
	case "int64", "dept":
		return fmt.Sprintf("row.Int64(%q)", item.Column)
	case "float":
		return fmt.Sprintf("row.Float(%q)", item.Column)
	case "bool":
		return fmt.Sprintf("row.Bool(%q)", item.Column)
	case "date":
		return fmt.Sprintf("row.Time(%q)", item.Column)
	case "dict":
		if item.DictNumeric {
			return fmt.Sprintf("row.Int64(%q)", item.Column)
		}
		return fmt.Sprintf("row.Text(%q)", item.Column)
	default:
		return fmt.Sprintf("row.Text(%q)", item.Column)
	}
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

package render

import (
	"strings"
	"testing"

	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/schema"
	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/spec"
)

func demoSpec(t *testing.T) (spec.Spec, schema.Table) {
	t.Helper()
	table := schema.Table{
		Name:    "sys_demo",
		Comment: "示例",
		Columns: []schema.Column{
			{Name: "id", DBType: "bigint", Primary: true, AutoIncrement: true},
			{Name: "name", DBType: "varchar", Length: 64, Comment: "名称"},
			{Name: "status", DBType: "tinyint", Comment: "状态", HasDefault: true, Default: "1"},
			{Name: "sort", DBType: "int", Comment: "排序", HasDefault: true, Default: "0"},
			{Name: "remark", DBType: "varchar", Length: 255, Comment: "备注", HasDefault: true},
			{Name: "created_at", DBType: "datetime"},
			{Name: "updated_at", DBType: "datetime"},
			{Name: "deleted_at", DBType: "bigint"},
		},
	}
	derived, problems := spec.Derive(table, "demo")
	if spec.HasErrors(problems) {
		t.Fatalf("derive: %+v", problems)
	}
	return derived, table
}

func TestFilesForDemo(t *testing.T) {
	s, table := demoSpec(t)
	files, err := Files(s, table, nil, "example.com/project")
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if len(files) != 6 {
		t.Fatalf("files = %d, want 6", len(files))
	}

	byPath := make(map[string]File, len(files))
	for _, file := range files {
		byPath[file.Path] = file
	}
	for _, path := range []string{
		"app/admin/api/demo/v1/demo.go",
		"app/admin/internal/controller/generated/demo.go",
		"app/admin/internal/service/demo/demo.go",
		"app/admin/internal/boot/generated_demo.go",
		"web/src/api/generated/demo.ts",
		"web/src/views/system/demo/index.vue",
	} {
		if _, ok := byPath[path]; !ok {
			t.Fatalf("missing %s in %v", path, byPath)
		}
	}

	assertContains(t, byPath["app/admin/api/demo/v1/demo.go"].Content, `path:"/demos" method:"get"`)
	assertContains(t, byPath["app/admin/api/demo/v1/demo.go"].Content, `v:"required|max-length:64#名称不能为空|名称最多64个字符"`)
	assertContains(t, byPath["app/admin/api/demo/v1/demo.go"].Content, `json:"status" d:"1"`)
	assertContains(t, byPath["web/src/views/system/demo/index.vue"].Content, "status: 1,")
	assertContains(t, byPath["app/admin/internal/controller/generated/demo.go"].Content, `Register(NewDemoV1())`)
	assertContains(t, byPath["app/admin/internal/controller/generated/demo.go"].Content, `authz.Require(ctx, "demo:list")`)
	assertContains(t, byPath["app/admin/internal/service/demo/demo.go"].Content, `dao.SysDemo.Ctx(ctx)`)
	assertContains(t, byPath["app/admin/internal/boot/generated_demo.go"].Content, `RegisterSeeder(seedDemo)`)
	assertContains(t, byPath["app/admin/internal/boot/generated_demo.go"].Content, `"menu:system:demo"`)
	assertContains(t, byPath["web/src/api/generated/demo.ts"].Content, `export const demoApi`)
	assertContains(t, byPath["web/src/views/system/demo/index.vue"].Content, `v-permission="'demo:create'"`)

	if got := byPath["app/admin/internal/boot/generated_demo.go"].Kind; got != GeneratedOwned {
		t.Fatalf("seed kind = %v, want GeneratedOwned", got)
	}
	if got := byPath["app/admin/internal/service/demo/demo.go"].Kind; got != ScaffoldOnce {
		t.Fatalf("service kind = %v, want ScaffoldOnce", got)
	}
	assertAbsent(t, byPath["app/admin/internal/service/demo/demo.go"].Content, "container.")
	assertAbsent(t, byPath["app/admin/internal/service/demo/demo.go"].Content, "scope.Resource")
	if _, ok := byPath["app/admin/internal/service/scope/generated_demo.go"]; ok {
		t.Fatal("a module without dataScope must not register a scope descriptor")
	}
}

func assertAbsent(t *testing.T, content []byte, want string) {
	t.Helper()
	if strings.Contains(string(content), want) {
		t.Fatalf("output unexpectedly contains %q:\n%s", want, content)
	}
}

func richSpec(t *testing.T) (spec.Spec, schema.Table) {
	t.Helper()
	table := schema.Table{
		Name:    "sys_notice_type",
		Comment: "通知类型",
		Columns: []schema.Column{
			{Name: "id", DBType: "bigint", Primary: true, AutoIncrement: true},
			{Name: "name", DBType: "varchar", Length: 64, Comment: "名称"},
			{Name: "code", DBType: "varchar", Length: 32, Comment: "编码"},
			{Name: "phone", DBType: "varchar", Length: 32, Comment: "联系电话", HasDefault: true},
			{Name: "level", DBType: "varchar", Length: 16, Comment: "级别", HasDefault: true},
			{Name: "status", DBType: "tinyint", Comment: "状态", HasDefault: true, Default: "1"},
			{Name: "dept_id", DBType: "bigint", Comment: "部门", HasDefault: true, Default: "0"},
			{Name: "created_by", DBType: "bigint", Comment: "创建人", HasDefault: true, Default: "0"},
			{Name: "published_at", DBType: "datetime", Nullable: true},
			{Name: "created_at", DBType: "datetime"},
			{Name: "updated_at", DBType: "datetime"},
			{Name: "deleted_at", DBType: "bigint"},
		},
	}
	derived, problems := spec.Derive(table, "notice_type")
	if spec.HasErrors(problems) {
		t.Fatalf("derive: %+v", problems)
	}
	derived.Route = "/notice-types"
	derived.Menu.Name = "通知类型"
	derived.Audit = true
	derived.DataScope = "dept"
	for i := range derived.Fields {
		field := &derived.Fields[i]
		switch field.Column {
		case "name":
			field.Required = false
			field.MaxLength = 32
		case "phone":
			field.Mask = "phone"
		case "level":
			field.Control = "select"
			field.Dict = "notice_level"
			field.Query = "eq"
		case "dept_id", "created_by":
			field.List = false
			field.Form = false
		case "published_at":
			field.Query = "between"
		}
	}
	return derived, table
}

// aggregateSpec builds a version-2 master-detail module: a contract with an
// item child (sort, timestamps, soft delete) and an attachment child (masked
// phone, no soft delete). Both children are derived from their tables and
// declared as details in spec order.
func aggregateSpec(t *testing.T) (spec.Spec, schema.Table, map[string]schema.Table) {
	t.Helper()
	master := schema.Table{
		Name:    "sys_contract",
		Comment: "合同",
		Columns: []schema.Column{
			{Name: "id", DBType: "bigint", Primary: true, AutoIncrement: true},
			{Name: "name", DBType: "varchar", Length: 64, Comment: "合同名称"},
			{Name: "counterparty", DBType: "varchar", Length: 64, Comment: "对方单位", HasDefault: true},
			{Name: "amount", DBType: "decimal", Comment: "金额", HasDefault: true, Default: "0"},
			{Name: "status", DBType: "tinyint", Comment: "状态", HasDefault: true, Default: "1"},
			{Name: "created_at", DBType: "datetime"},
			{Name: "updated_at", DBType: "datetime"},
			{Name: "deleted_at", DBType: "bigint"},
		},
	}
	item := schema.Table{
		Name:    "sys_contract_item",
		Comment: "合同明细",
		Columns: []schema.Column{
			{Name: "id", DBType: "bigint", Primary: true, AutoIncrement: true},
			{Name: "contract_id", DBType: "bigint", Comment: "合同"},
			{Name: "name", DBType: "varchar", Length: 64, Comment: "名称"},
			{Name: "qty", DBType: "int", Comment: "数量", HasDefault: true, Default: "1"},
			{Name: "price", DBType: "decimal", Comment: "单价", HasDefault: true, Default: "0"},
			{Name: "sort", DBType: "int", Comment: "排序", HasDefault: true, Default: "0"},
			{Name: "created_at", DBType: "datetime"},
			{Name: "updated_at", DBType: "datetime"},
			{Name: "deleted_at", DBType: "bigint"},
		},
	}
	attachment := schema.Table{
		Name:    "sys_contract_attachment",
		Comment: "合同附件",
		Columns: []schema.Column{
			{Name: "id", DBType: "bigint", Primary: true, AutoIncrement: true},
			{Name: "contract_id", DBType: "bigint", Comment: "合同"},
			{Name: "file_name", DBType: "varchar", Length: 128, Comment: "文件名"},
			{Name: "phone", DBType: "varchar", Length: 32, Comment: "联系电话", HasDefault: true},
			{Name: "created_at", DBType: "datetime"},
			{Name: "updated_at", DBType: "datetime"},
		},
	}
	derived, problems := spec.Derive(master, "contract")
	if spec.HasErrors(problems) {
		t.Fatalf("derive: %+v", problems)
	}
	derived.Version = 2
	derived.Audit = true
	for _, child := range []schema.Table{item, attachment} {
		fields, problems := spec.Derive(child, spec.ModuleFromTable(child.Name))
		if spec.HasErrors(problems) {
			t.Fatalf("derive %s: %+v", child.Name, problems)
		}
		kept := make([]spec.Field, 0, len(fields.Fields))
		for _, field := range fields.Fields {
			if field.Column == "contract_id" {
				continue
			}
			if child.Name == attachment.Name && field.Column == "phone" {
				field.Mask = "phone"
			}
			kept = append(kept, field)
		}
		derived.Details = append(derived.Details, spec.Detail{
			Table:      child.Name,
			ForeignKey: "contract_id",
			Fields:     kept,
		})
	}
	return derived, master, map[string]schema.Table{
		item.Name:       item,
		attachment.Name: attachment,
	}
}

// treeSpec builds a version-2 tree module from a category table with a
// parent_id column, sort and soft delete.
func treeSpec(t *testing.T) (spec.Spec, schema.Table) {
	t.Helper()
	table := schema.Table{
		Name:    "sys_category",
		Comment: "分类",
		Columns: []schema.Column{
			{Name: "id", DBType: "bigint", Primary: true, AutoIncrement: true},
			{Name: "name", DBType: "varchar", Length: 64, Comment: "名称"},
			{Name: "parent_id", DBType: "bigint", Comment: "上级", HasDefault: true, Default: "0"},
			{Name: "sort", DBType: "int", Comment: "排序", HasDefault: true, Default: "0"},
			{Name: "status", DBType: "tinyint", Comment: "状态", HasDefault: true, Default: "1"},
			{Name: "created_at", DBType: "datetime"},
			{Name: "updated_at", DBType: "datetime"},
			{Name: "deleted_at", DBType: "bigint"},
		},
	}
	derived, problems := spec.Derive(table, "category")
	if spec.HasErrors(problems) {
		t.Fatalf("derive: %+v", problems)
	}
	derived.Version = 2
	derived.Audit = true
	derived.Tree = &spec.Tree{ParentColumn: "parent_id"}
	return derived, table
}

func TestFilesForTree(t *testing.T) {
	s, table := treeSpec(t)
	files, err := Files(s, table, nil, "example.com/project")
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	byPath := make(map[string]File, len(files))
	for _, file := range files {
		byPath[file.Path] = file
	}

	service := byPath["app/admin/internal/service/category/category.go"].Content
	assertContains(t, service, `"example.com/project/app/admin/internal/service/tree"`)
	assertContains(t, service, `func (s *Service) Tree(ctx context.Context) ([]View, error)`)
	assertContains(t, service, `return tree.Build(views,`)
	assertContains(t, service, "[]View `json:\"children,omitempty\"`")
	assertContains(t, service, `tree.CheckParent(ctx, dao.SysCategory.Ctx(ctx),`)
	assertContains(t, service, `tree.HasChildren(ctx, dao.SysCategory.Ctx(ctx),`)
	assertContains(t, service, `consts.CodeTreeHasChildren`)
	// The parent is a form-only field: hidden from the list, trimmed never.
	assertAbsent(t, service, `strings.TrimSpace(input.ParentId)`)

	api := byPath["app/admin/api/category/v1/category.go"].Content
	assertContains(t, api, `path:"/categorys/tree" method:"get"`)
	assertContains(t, api, "[]Item `json:\"children,omitempty\"`")
	assertContains(t, api, `json:"parentId"`)

	controller := byPath["app/admin/internal/controller/generated/category.go"].Content
	assertContains(t, controller, `func (c *CategoryController) Tree(`)
	assertContains(t, controller, `result.Children = append(result.Children, toCategoryItem(child))`)

	view := byPath["web/src/views/system/category/index.vue"].Content
	assertContains(t, view, `<el-table v-loading="loading" :data="rows" stripe row-key="id" :tree-props="{ children: 'children' }" default-expand-all>`)
	assertContains(t, view, `<el-tree-select v-model="form.parentId"`)
	assertContains(t, view, `const data = await categoryApi.tree()`)
	assertContains(t, view, `value: 0, label: '顶级'`)
	assertContains(t, view, `item.id !== editingId.value`)
	assertAbsent(t, view, `<el-pagination`)

	client := byPath["web/src/api/generated/category.ts"].Content
	assertContains(t, client, `children?: CategoryItem[]`)
	assertContains(t, client, `tree() {`)
	assertContains(t, client, `'/categorys/tree'`)
}

func TestFilesForNullableTreeParent(t *testing.T) {
	s, table := treeSpec(t)
	for i := range table.Columns {
		if table.Columns[i].Name == "parent_id" {
			table.Columns[i].Nullable = true
			table.Columns[i].HasDefault = false
		}
	}
	// The parent is synthesized from the column; drop the derived field so the
	// pointer type is built from the nullable column.
	fields := make([]spec.Field, 0, len(s.Fields))
	for _, field := range s.Fields {
		if field.Column != "parent_id" {
			fields = append(fields, field)
		}
	}
	s.Fields = fields
	files, err := Files(s, table, nil, "example.com/project")
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	byPath := make(map[string]File, len(files))
	for _, file := range files {
		byPath[file.Path] = file
	}
	service := byPath["app/admin/internal/service/category/category.go"].Content
	assertContains(t, service, `ParentId *int64`)
	assertContains(t, service, `func parentValue(value *int64) any`)
	assertContains(t, service, `return gdb.Raw("NULL")`)
	assertContains(t, service, `if view.ParentId == nil {`)
	api := byPath["app/admin/api/category/v1/category.go"].Content
	assertContains(t, api, `ParentId *int64`)
	view := byPath["web/src/views/system/category/index.vue"].Content
	assertContains(t, view, `parentId: number | null`)
	assertContains(t, view, `value: null, label: '顶级'`)
}

func TestFilesForDataScopedTree(t *testing.T) {
	s, table := treeSpec(t)
	table.Columns = append(table.Columns, schema.Column{
		Name: "dept_id", DBType: "bigint", Comment: "部门", HasDefault: true, Default: "0",
	})
	s.Fields = append(s.Fields, spec.Field{Column: "dept_id", Label: "部门", Control: "dept", Form: true})
	s.DataScope = "dept"

	files, err := Files(s, table, nil, "example.com/project")
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	byPath := make(map[string]File, len(files))
	for _, file := range files {
		byPath[file.Path] = file
	}
	service := string(byPath["app/admin/internal/service/category/category.go"].Content)
	treeMethod := service[strings.Index(service, "func (s *Service) Tree"):strings.Index(service, "func (s *Service) Create")]
	assertContains(t, []byte(treeMethod), `container.Scope.Apply(ctx, model, scope.Resource("category"))`)
	assertContains(t, []byte(treeMethod), "return tree.Build(views,")
}

func TestFilesForAggregate(t *testing.T) {
	s, table, children := aggregateSpec(t)
	files, err := Files(s, table, children, "example.com/project")
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if len(files) != 8 {
		t.Fatalf("files = %d, want 8 (two child services)", len(files))
	}
	byPath := make(map[string]File, len(files))
	for _, file := range files {
		byPath[file.Path] = file
	}
	for _, path := range []string{
		"app/admin/internal/service/contract/contract-item.go",
		"app/admin/internal/service/contract/contract-attachment.go",
	} {
		if _, ok := byPath[path]; !ok {
			t.Fatalf("missing %s in %v", path, byPath)
		}
	}

	service := byPath["app/admin/internal/service/contract/contract.go"].Content
	assertContains(t, service, `aggregate.Save(ctx, id, []aggregate.Child{`)
	assertContains(t, service, `aggregate.DeleteChildren(ctx, id, []aggregate.Child{`)
	assertContains(t, service, `childContractItem(ctx, id, input.ContractItem)`)
	assertContains(t, service, `loadContractItem(ctx, ids)`)
	assertContains(t, service, `views[i].ContractItem = contractItemRows[views[i].Id]`)
	assertContains(t, service, `dao.SysContract.Transaction(ctx`)
	assertContains(t, service, `container.Audit.RecordFor(ctx, "contract", "contract.create", id, summary)`)

	item := byPath["app/admin/internal/service/contract/contract-item.go"].Content
	assertContains(t, item, `ForeignKey: dao.SysContractItem.Columns().ContractId`)
	assertContains(t, item, `OrderAsc(dao.SysContractItem.Columns().Sort)`)
	assertContains(t, item, `aggregate.Row{ID: row.Id, Data: data}`)
	assertAbsent(t, item, "if row.Id != 0 {")

	attachment := byPath["app/admin/internal/service/contract/contract-attachment.go"].Content
	assertContains(t, attachment, `mask.Phone(Phone)`)
	assertContains(t, attachment, `func canUnmask(ctx context.Context) bool`)
	assertContains(t, attachment, `if row.Phone == "" {`)
	assertContains(t, attachment, `data.Phone = nil`)
	assertContains(t, attachment, `if row.Id != 0 {`)

	api := byPath["app/admin/api/contract/v1/contract.go"].Content
	assertContains(t, api, `[]ContractItemReq`)
	assertContains(t, api, `[]ContractAttachmentReq`)
	assertAbsent(t, api, "contractId")

	view := byPath["web/src/views/system/contract/index.vue"].Content
	assertContains(t, view, `<el-tab-pane label="合同明细">`)
	assertContains(t, view, `<el-tab-pane label="合同附件">`)
	assertContains(t, view, `form.contractItem = (row.contractItem ?? [])`)
	assertContains(t, view, `function addContractItem()`)
	assertContains(t, view, `width="900px"`)
	assertAbsent(t, view, "contractId")

	client := byPath["web/src/api/generated/contract.ts"].Content
	assertContains(t, client, `export interface ContractItemItem`)
	assertContains(t, client, `contractItem: ContractItemItem[]`)

	if byPath["app/admin/api/contract/v1/contract.go"].Kind != ScaffoldOnce {
		t.Fatal("aggregate api must stay scaffold-once")
	}
}

func TestFilesForRichSpec(t *testing.T) {
	s, table := richSpec(t)
	files, err := Files(s, table, nil, "example.com/project")
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if len(files) != 7 {
		t.Fatalf("files = %d, want 7 (scope descriptor included)", len(files))
	}
	byPath := make(map[string]File, len(files))
	for _, file := range files {
		byPath[file.Path] = file
	}

	scopeFile, ok := byPath["app/admin/internal/service/scope/generated_notice_type.go"]
	if !ok {
		t.Fatalf("missing scope descriptor in %v", byPath)
	}
	assertContains(t, scopeFile.Content, `registerScope(Resource("notice_type")`)
	assertContains(t, scopeFile.Content, `directDeptColumn: dao.SysNoticeType.Columns().DeptId`)
	assertContains(t, scopeFile.Content, `selfColumn:       dao.SysNoticeType.Columns().CreatedBy`)
	if scopeFile.Kind != GeneratedOwned {
		t.Fatalf("scope kind = %v, want GeneratedOwned", scopeFile.Kind)
	}

	service := byPath["app/admin/internal/service/noticetype/noticetype.go"].Content
	assertContains(t, service, `container.Scope.Apply(ctx, model, scope.Resource("notice_type"))`)
	assertContains(t, service, `authz.Can(ctx, "sensitive:view")`)
	assertContains(t, service, `mask.Phone(Phone)`)
	assertContains(t, service, `container.Audit.RecordFor(ctx, "notice_type", "notice_type.create", id, nil)`)
	assertContains(t, service, `WhereGTE(dao.SysNoticeType.Columns().PublishedAt`)
	assertContains(t, service, `PublishedAtStart *time.Time`)
	assertContains(t, service, `"notice_type.sensitive.view"`)
	assertContains(t, service, `if input.Phone != ""`)
	assertContains(t, service, `Data(data).Update()`)

	api := byPath["app/admin/api/noticetype/v1/noticetype.go"].Content
	assertContains(t, api, `json:"publishedAtStart"`)
	assertContains(t, api, `json:"phone"`)
	assertContains(t, api, `v:"max-length:32#名称最多32个字符"`)

	view := byPath["web/src/views/system/notice-type/index.vue"].Content
	assertContains(t, view, `dictOptions['level']`)
	assertContains(t, view, `dictLabels['level']`)
	assertContains(t, view, `dictionary.items(code)`)
	assertContains(t, view, `type="datetime"`)
	assertContains(t, view, `filters.publishedAtStart`)
	assertContains(t, view, `留空保持不变`)
	assertAbsent(t, view, `form.phone = row.phone`)
}

func assertContains(t *testing.T, content []byte, want string) {
	t.Helper()
	if !strings.Contains(string(content), want) {
		t.Fatalf("output does not contain %q:\n%s", want, content)
	}
}

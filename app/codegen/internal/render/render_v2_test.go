package render

import (
	"strings"
	"testing"

	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/schema"
	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/spec"
)

func scopedV2Spec(t *testing.T) (spec.Spec, schema.Table) {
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
			{Name: "dept_id", DBType: "bigint", Comment: "部门", HasDefault: true, Default: "0"},
			{Name: "created_by", DBType: "bigint", Comment: "创建人", HasDefault: true, Default: "0"},
			{Name: "created_at", DBType: "datetime"},
			{Name: "updated_at", DBType: "datetime"},
			{Name: "deleted_at", DBType: "bigint"},
		},
	}
	derived, problems := spec.Derive(table, "demo")
	if spec.HasErrors(problems) {
		t.Fatalf("derive: %+v", problems)
	}
	derived.Version = 2
	derived.DataScope = "dept"
	derived.Fields = append(derived.Fields, spec.Field{
		Column: "dept_id", Label: "部门", Control: "dept", List: true, Form: true,
	})
	if problems := spec.ValidateAll(derived, table, nil, nil); spec.HasErrors(problems) {
		t.Fatalf("spec: %+v", problems)
	}
	return derived, table
}

func TestV2ScopeFixWritesCreatorAndDepartment(t *testing.T) {
	s, table := scopedV2Spec(t)
	files, err := Files(s, table, nil, "example.com/project")
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	byPath := make(map[string]File, len(files))
	for _, file := range files {
		byPath[file.Path] = file
	}

	service := byPath["app/admin/internal/service/demo/demo.go"].Content
	assertContains(t, service, "reqctx.UserFrom(ctx)")
	assertContains(t, service, "container.Scope.AllowsDept(ctx, input.DeptId)")
	assertContains(t, service, "CreatedBy: actor.ID,")
	assertContains(t, service, "DeptId:")
	assertContains(t, service, "input.DeptId,")
	assertAbsent(t, service, "data.DeptId")

	view := byPath["web/src/views/system/demo/index.vue"].Content
	assertContains(t, view, "deptApi.tree()")
	assertContains(t, view, "flattenDepts(depts.value)")
	assertContains(t, view, "import type { DeptNode } from '../../../api/types'")
	assertContains(t, view, "<el-select v-model=\"form.deptId\"")
	assertContains(t, view, "deptNames[row.deptId]")
	if !strings.Contains(string(view), "computed,") {
		t.Fatalf("department view must import computed:\n%s", view)
	}
}

func TestV1ScopeKeepsOriginalOutput(t *testing.T) {
	s, table := demoSpec(t)
	s.DataScope = "dept"
	// v1 keeps the historical output even though the table has no dept field;
	// the create-side fix only applies to version: 2 specs.
	table.Columns = append(table.Columns,
		schema.Column{Name: "dept_id", DBType: "bigint", HasDefault: true, Default: "0"},
		schema.Column{Name: "created_by", DBType: "bigint", HasDefault: true, Default: "0"},
	)
	files, err := Files(s, table, nil, "example.com/project")
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	var service []byte
	for _, file := range files {
		if strings.HasSuffix(file.Path, "service/demo/demo.go") {
			service = file.Content
		}
	}
	assertAbsent(t, service, "reqctx.UserFrom(ctx)")
	assertAbsent(t, service, "CreatedBy: actor.ID,")
}

func TestRenderBatchCapability(t *testing.T) {
	s, table := demoSpec(t)
	s.Version = 2
	s.Audit = true
	s.BatchField = "status"
	files, err := Files(s, table, nil, "example.com/project")
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	byPath := make(map[string]File, len(files))
	for _, file := range files {
		byPath[file.Path] = file
	}

	batchFile, ok := byPath["app/admin/internal/service/demo/batch.go"]
	if !ok {
		t.Fatal("batch.go was not rendered")
	}
	assertContains(t, batchFile.Content, "func (s *Service) BatchDelete(")
	assertContains(t, batchFile.Content, "func (s *Service) BatchUpdate(")
	assertContains(t, batchFile.Content, `Action:   "demo.batch_delete"`)
	assertContains(t, batchFile.Content, "refdata.ValidateStatus(value)")

	api := byPath["app/admin/api/demo/v1/demo.go"].Content
	assertContains(t, api, `path:"/demos/batch-delete"`)
	assertContains(t, api, `path:"/demos/batch-update"`)

	controller := byPath["app/admin/internal/controller/generated/demo.go"].Content
	assertContains(t, controller, `authz.Require(ctx, "demo:delete")`)
	assertContains(t, controller, `authz.Require(ctx, "demo:batch")`)

	seed := byPath["app/admin/internal/boot/generated_demo.go"].Content
	assertContains(t, seed, `"demo:batch"`)

	view := byPath["web/src/views/system/demo/index.vue"].Content
	assertContains(t, view, `type="selection"`)
	assertContains(t, view, `v-permission="'demo:batch'"`)
	assertContains(t, view, "批量更新")
}

func TestRenderBatchDictionaryField(t *testing.T) {
	s, table := richSpec(t)
	s.Version = 2
	s.DataScope = ""
	s.BatchField = "level"
	files, err := Files(s, table, nil, "example.com/project")
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	var batchFile []byte
	for _, file := range files {
		if strings.HasSuffix(file.Path, "service/noticetype/batch.go") {
			batchFile = file.Content
		}
	}
	if batchFile == nil {
		t.Fatal("batch.go was not rendered")
	}
	assertContains(t, batchFile, `container.Dict.Lookup(ctx, "notice_level")`)
	assertContains(t, batchFile, "func validateBatchValue(")
	assertAbsent(t, batchFile, "refdata.ValidateStatus")
	assertAbsent(t, batchFile, "strconv.")
}

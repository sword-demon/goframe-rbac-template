//go:build integration

package integration_test

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/xuri/excelize/v2"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/controller/generated"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/middleware/response"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/authz"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/container"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/dberr"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/dept"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/mask"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/reqctx"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/scope"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/sheet"
)

// The sheet fixture mirrors a generated module with import and export enabled
// without committing generated files: it binds itself from init like a
// generated controller and drives the shared sheet runtime against a real
// table.
const itSheetTable = "it_sheet"

type itSheetRow struct {
	Id          int64
	Name        string
	Code        string
	Phone       string
	Grade       string
	Status      int
	Sort        int
	DeptId      int64
	PublishedAt *gtime.Time
	CreatedBy   int64
}

type itSheetData struct {
	g.Meta      `orm:"table:it_sheet, do:true"`
	Name        any
	Code        any
	Phone       any
	Grade       any
	Status      any
	Sort        any
	DeptId      any
	PublishedAt *gtime.Time
	CreatedBy   any
}

type itSheetImportReq struct {
	g.Meta `path:"/it-sheets/import" method:"post" mime:"multipart/form-data"`
	File   *ghttp.UploadFile `json:"file" type:"file"`
}

type itSheetImportRes struct {
	Imported int `json:"imported"`
}

type itSheetTemplateReq struct {
	g.Meta `path:"/it-sheets/import-template" method:"get"`
}

type itSheetTemplateRes struct{}

type itSheetExportReq struct {
	g.Meta  `path:"/it-sheets/export" method:"get"`
	Keyword string `json:"keyword"`
}

type itSheetExportRes struct{}

type itSheetController struct{}

func init() {
	generated.Register(&itSheetController{})
}

// itSheetDict is the dictionary the fixture module uses for its grade column.
var itSheetDict = []sheet.DictItem{
	{Label: "重要", Value: "1"},
	{Label: "普通", Value: "2"},
}

// itSheetImportColumns mirrors the columns a generated module declares for an
// import: the header is matched by label, so the order does not matter.
func itSheetImportColumns() []sheet.Column {
	return []sheet.Column{
		{Field: "name", Label: "名称", Kind: sheet.KindText, Required: true, MaxLength: 64},
		{Field: "code", Label: "编码", Kind: sheet.KindText, Required: true, MaxLength: 32},
		{Field: "phone", Label: "联系电话", Kind: sheet.KindText, MaxLength: 32},
		{Field: "grade", Label: "级别", Kind: sheet.KindDict, Dict: itSheetDict},
		{Field: "status", Label: "状态", Kind: sheet.KindSwitch},
		{Field: "sort", Label: "排序", Kind: sheet.KindInt},
		{Field: "dept_id", Label: "部门", Kind: sheet.KindDept, Resolve: itSheetResolveDept},
		{Field: "published_at", Label: "发布时间", Kind: sheet.KindDate},
	}
}

// itSheetExportColumns mirrors the columns a generated module writes on an
// export.
func itSheetExportColumns() []sheet.Column {
	return []sheet.Column{
		{Field: "name", Label: "名称", Kind: sheet.KindText},
		{Field: "code", Label: "编码", Kind: sheet.KindText},
		{Field: "phone", Label: "联系电话", Kind: sheet.KindText},
		{Field: "grade", Label: "级别", Kind: sheet.KindDict, Dict: itSheetDict},
		{Field: "status", Label: "状态", Kind: sheet.KindSwitch},
		{Field: "sort", Label: "排序", Kind: sheet.KindInt},
		{Field: "dept_id", Label: "部门", Kind: sheet.KindDept},
		{Field: "published_at", Label: "发布时间", Kind: sheet.KindDate},
	}
}

// itSheetResolveDept accepts a department id or its unique name, and checks
// the result against the actor's data scope, so an import cannot place a row
// outside the departments the actor may write.
func itSheetResolveDept(ctx context.Context, raw string) (any, error) {
	deptID, err := dept.ResolveByNameOrID(ctx, raw)
	if err != nil {
		return nil, err
	}
	allowed, err := container.Scope.AllowsDept(ctx, deptID)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, gerror.NewCode(consts.CodeForbidden, "部门超出数据权限范围")
	}
	return deptID, nil
}

func (c *itSheetController) Import(ctx context.Context, req *itSheetImportReq) (*itSheetImportRes, error) {
	content, err := sheet.ReadUploadFile(req.File)
	if err != nil {
		return nil, err
	}
	result, err := sheet.Parse(ctx, content, itSheetImportColumns())
	if err != nil {
		return nil, err
	}
	if result.Failed() {
		return nil, result.Err()
	}
	actor, ok := reqctx.UserFrom(ctx)
	if !ok {
		return nil, gerror.NewCode(consts.CodeForbidden, "登录状态无效")
	}
	imported := 0
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		for _, row := range result.Rows {
			data := itSheetData{
				Name:        row.Text("name"),
				Code:        row.Text("code"),
				Phone:       row.Text("phone"),
				Grade:       row.Text("grade"),
				Status:      row.Int("status"),
				Sort:        row.Int("sort"),
				DeptId:      row.Int64("dept_id"),
				PublishedAt: row.Time("published_at"),
				CreatedBy:   actor.ID,
			}
			if _, err := tx.Model(itSheetTable).Data(data).Insert(); err != nil {
				if dberr.IsDuplicateKey(err) {
					return sheet.Failed(row.Number, "", "唯一键冲突：记录已存在")
				}
				return err
			}
			imported++
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	container.Audit.RecordFor(ctx, "it_sheet", "it_sheet.import", 0, map[string]any{"count": imported})
	return &itSheetImportRes{Imported: imported}, nil
}

func (c *itSheetController) ImportTemplate(ctx context.Context, _ *itSheetTemplateReq) (*itSheetTemplateRes, error) {
	content, err := sheet.Template(itSheetImportColumns())
	if err != nil {
		return nil, err
	}
	if err = response.WriteFile(ctx, "it_sheet_import_template.xlsx", content); err != nil {
		return nil, err
	}
	return nil, nil
}

func (c *itSheetController) Export(ctx context.Context, req *itSheetExportReq) (*itSheetExportRes, error) {
	model := g.DB().Model(itSheetTable).Ctx(ctx)
	if req.Keyword != "" {
		keyword := "%" + req.Keyword + "%"
		model = model.Where("name LIKE ? OR code LIKE ?", keyword, keyword)
	}
	model, err := itSheetScopedModel(ctx, model)
	if err != nil {
		return nil, err
	}
	count, err := model.Clone().Count()
	if err != nil {
		return nil, err
	}
	if count > sheet.MaxExportRows {
		return nil, gerror.NewCode(consts.CodeExportRows,
			fmt.Sprintf("导出数据不能超过 %d 行", sheet.MaxExportRows))
	}
	var rows []itSheetRow
	if err = model.Clone().OrderAsc("id").Scan(&rows); err != nil {
		return nil, err
	}
	unmask, err := itSheetCanUnmask(ctx)
	if err != nil {
		return nil, err
	}
	sheetRows := make([]sheet.Row, 0, len(rows))
	for _, row := range rows {
		phone := row.Phone
		if !unmask {
			phone = mask.Phone(phone)
		}
		sheetRows = append(sheetRows, sheet.Row{
			Number: int(row.Id),
			Values: map[string]any{
				"name":         row.Name,
				"code":         row.Code,
				"phone":        phone,
				"grade":        row.Grade,
				"status":       row.Status,
				"sort":         row.Sort,
				"dept_id":      row.DeptId,
				"published_at": row.PublishedAt,
			},
		})
	}
	content, err := sheet.Write(itSheetExportColumns(), sheetRows)
	if err != nil {
		return nil, err
	}
	if err = response.WriteFile(ctx, "it_sheet_export.xlsx", content); err != nil {
		return nil, err
	}
	container.Audit.RecordFor(ctx, "it_sheet", "it_sheet.export", 0, map[string]any{"count": len(sheetRows)})
	return nil, nil
}

// itSheetScopedModel applies the actor's data scope to the export, so a
// module row outside the scope never reaches the file.
func itSheetScopedModel(ctx context.Context, model *gdb.Model) (*gdb.Model, error) {
	actor, ok := reqctx.UserFrom(ctx)
	if !ok {
		return nil, gerror.NewCode(consts.CodeForbidden, "登录状态无效")
	}
	resolved, err := container.Scope.Resolve(ctx, actor.ID)
	if err != nil {
		return nil, err
	}
	switch resolved.Type {
	case scope.TypeAll:
		return model, nil
	case scope.TypeSelf:
		return model.Where("created_by = ?", resolved.UserID), nil
	default:
		if len(resolved.DeptIDs) == 0 {
			return model.Where("1 = 0"), nil
		}
		return model.WhereIn("dept_id", resolved.DeptIDs), nil
	}
}

// itSheetCanUnmask reports whether the actor may read the sensitive columns in
// plaintext.
func itSheetCanUnmask(ctx context.Context) (bool, error) {
	allowed, err := authz.Can(ctx, "sensitive:view")
	if err != nil {
		return false, err
	}
	return allowed, nil
}

func itSheetTableModel() *gdb.Model {
	return g.DB().Model(itSheetTable)
}

func TestSheetTemplateHoldsHeadersOnly(t *testing.T) {
	admin := adminSession(t)
	createSheetTable(t)

	res := admin.do(t, http.MethodGet, "/api/v1/it-sheets/import-template", nil)
	if res.status != http.StatusOK {
		t.Fatalf("template status=%d body=%s", res.status, res.raw)
	}
	if got := res.header.Get("Content-Type"); got != "application/octet-stream" {
		t.Fatalf("template content type = %q, want application/octet-stream", got)
	}
	if got := res.header.Get("Content-Disposition"); !strings.Contains(got, "it_sheet_import_template.xlsx") {
		t.Fatalf("template disposition = %q, want the template file name", got)
	}
	rows := itSheetReadXlsx(t, res.body)
	if len(rows) != 1 {
		t.Fatalf("template rows = %d, want the header row only", len(rows))
	}
	want := []string{"名称", "编码", "联系电话", "级别", "状态", "排序", "部门", "发布时间"}
	if len(rows[0]) != len(want) {
		t.Fatalf("template header = %v, want %v", rows[0], want)
	}
	for i, label := range want {
		if rows[0][i] != label {
			t.Fatalf("template header = %v, want %v", rows[0], want)
		}
	}
}

func TestSheetImportAcceptsLabelsValuesAndAnyColumnOrder(t *testing.T) {
	admin := adminSession(t)
	createSheetTable(t)

	// The header order differs from the column order and carries a column the
	// module does not know; both are ignored.
	auditsBefore := dbCount(t, "SELECT COUNT(*) FROM sys_audit_log WHERE action = 'it_sheet.import'")
	content := itSheetBuildXlsx(t,
		[]any{"编码", "未知列", "级别", "名称", "状态", "联系电话", "发布时间", "排序"},
		[][]any{
			{"it_sheet_1", "ignored", "重要", "第一行", "启用", "13812345678", "2026-01-02 03:04:05", "3"},
			{"it_sheet_2", "ignored", "2", "第二行", "0", "13900000000", "2026-02-03", "4"},
		},
	)
	res := itSheetUpload(t, admin, content)
	expect(t, res, http.StatusOK, "OK")
	if got := decodeData[itSheetImportRes](t, res).Imported; got != 2 {
		t.Fatalf("imported = %d, want 2", got)
	}

	first := dbValue(t, "SELECT grade FROM "+itSheetTable+" WHERE code = ?", "it_sheet_1").String()
	if first != "1" {
		t.Fatalf("grade by label = %q, want the dictionary value 1", first)
	}
	second := dbValue(t, "SELECT grade FROM "+itSheetTable+" WHERE code = ?", "it_sheet_2").String()
	if second != "2" {
		t.Fatalf("grade by value = %q, want 2", second)
	}
	if got := dbValue(t, "SELECT status FROM "+itSheetTable+" WHERE code = ?", "it_sheet_1").Int64(); got != 1 {
		t.Fatalf("status of 启用 = %d, want 1", got)
	}
	if got := dbValue(t, "SELECT status FROM "+itSheetTable+" WHERE code = ?", "it_sheet_2").Int64(); got != 0 {
		t.Fatalf("status of 0 = %d, want 0", got)
	}
	if got := dbValue(t, "SELECT sort FROM "+itSheetTable+" WHERE code = ?", "it_sheet_2").Int64(); got != 4 {
		t.Fatalf("sort = %d, want 4", got)
	}
	published := dbValue(t, "SELECT published_at FROM "+itSheetTable+" WHERE code = ?", "it_sheet_1").String()
	if !strings.Contains(published, "2026-01-02") {
		t.Fatalf("published_at = %q, want 2026-01-02", published)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM "+itSheetTable); got != 2 {
		t.Fatalf("rows = %d, want 2", got)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_audit_log WHERE action = 'it_sheet.import'") - auditsBefore; got != 1 {
		t.Fatalf("import audit rows = %d, want 1", got)
	}
}

func TestSheetImportReportsRowErrorsAndWritesNothing(t *testing.T) {
	admin := adminSession(t)
	createSheetTable(t)

	content := itSheetBuildXlsx(t,
		[]any{"名称", "编码", "状态"},
		[][]any{
			{"第一行", "it_sheet_ok", "1"},
			{"", "it_sheet_empty", "1"},
			{"第三行", "it_sheet_bad", "开"},
		},
	)
	res := itSheetUpload(t, admin, content)
	expect(t, res, http.StatusUnprocessableEntity, "REQUEST_VALIDATION_FAILED")

	payload := decodeData[sheet.ErrorPayload](t, res)
	if payload.TotalErrors != 2 {
		t.Fatalf("totalErrors = %d, want 2", payload.TotalErrors)
	}
	if len(payload.Errors) != 2 {
		t.Fatalf("errors = %+v, want two row errors", payload.Errors)
	}
	if payload.Errors[0].Row != 3 || payload.Errors[1].Row != 4 {
		t.Fatalf("error rows = %+v, want the rows of the sheet", payload.Errors)
	}
	if payload.Errors[0].Column != "名称" || payload.Errors[1].Column != "状态" {
		t.Fatalf("error columns = %+v, want the empty 名称 and the invalid 状态", payload.Errors)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM "+itSheetTable); got != 0 {
		t.Fatalf("rows after a failed import = %d, want 0", got)
	}
}

func TestSheetImportReportsMissingRequiredColumn(t *testing.T) {
	admin := adminSession(t)
	createSheetTable(t)

	content := itSheetBuildXlsx(t, []any{"名称", "状态"}, [][]any{{"第一行", "1"}})
	res := itSheetUpload(t, admin, content)
	expect(t, res, http.StatusUnprocessableEntity, "REQUEST_VALIDATION_FAILED")

	payload := decodeData[sheet.ErrorPayload](t, res)
	if payload.TotalErrors != 1 || payload.Errors[0].Column != "编码" {
		t.Fatalf("errors = %+v, want the missing 编码 column", payload.Errors)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM "+itSheetTable); got != 0 {
		t.Fatalf("rows after a failed import = %d, want 0", got)
	}
}

func TestSheetImportUniqueKeyConflictRollsBackTheBatch(t *testing.T) {
	admin := adminSession(t)
	createSheetTable(t)

	seed := itSheetBuildXlsx(t, []any{"名称", "编码"}, [][]any{{"已有", "it_sheet_dup"}})
	res := itSheetUpload(t, admin, seed)
	expect(t, res, http.StatusOK, "OK")

	content := itSheetBuildXlsx(t,
		[]any{"名称", "编码"},
		[][]any{
			{"新的一行", "it_sheet_new"},
			{"冲突的一行", "it_sheet_dup"},
		},
	)
	res = itSheetUpload(t, admin, content)
	expect(t, res, http.StatusUnprocessableEntity, "REQUEST_VALIDATION_FAILED")

	payload := decodeData[sheet.ErrorPayload](t, res)
	if payload.TotalErrors != 1 || payload.Errors[0].Row != 3 {
		t.Fatalf("errors = %+v, want the conflicting row", payload.Errors)
	}
	if !strings.Contains(payload.Errors[0].Message, "唯一键") {
		t.Fatalf("error message = %q, want it to report the unique key", payload.Errors[0].Message)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM "+itSheetTable); got != 1 {
		t.Fatalf("rows after a conflicting import = %d, want only the seeded row", got)
	}
}

func TestSheetImportRejectsTooManyRows(t *testing.T) {
	admin := adminSession(t)
	createSheetTable(t)

	rows := make([][]any, 0, sheet.MaxImportRows+1)
	for i := 0; i <= sheet.MaxImportRows; i++ {
		rows = append(rows, []any{fmt.Sprintf("第%d行", i), fmt.Sprintf("it_sheet_%d", i)})
	}
	content := itSheetBuildXlsx(t, []any{"名称", "编码"}, rows)
	res := itSheetUpload(t, admin, content)
	expect(t, res, http.StatusUnprocessableEntity, "VALIDATION_IMPORT_ROWS")
	if got := dbCount(t, "SELECT COUNT(*) FROM "+itSheetTable); got != 0 {
		t.Fatalf("rows after an oversized import = %d, want 0", got)
	}
}

func TestSheetImportResolvesDepartmentByNameAndID(t *testing.T) {
	admin := adminSession(t)
	createSheetTable(t)

	deptID := createDept(t, admin, 0, uniqueCode("sheet_dept"))
	name := dbValue(t, "SELECT name FROM sys_dept WHERE id = ?", deptID).String()

	content := itSheetBuildXlsx(t,
		[]any{"名称", "编码", "部门"},
		[][]any{
			{"按名称", "it_sheet_dept_name", name},
			{"按 ID", "it_sheet_dept_id", fmt.Sprint(deptID)},
		},
	)
	res := itSheetUpload(t, admin, content)
	expect(t, res, http.StatusOK, "OK")
	for _, code := range []string{"it_sheet_dept_name", "it_sheet_dept_id"} {
		if got := dbValue(t, "SELECT dept_id FROM "+itSheetTable+" WHERE code = ?", code).Int64(); got != deptID {
			t.Fatalf("dept_id of %s = %d, want %d", code, got, deptID)
		}
	}
}

func TestSheetImportRejectsDepartmentOutsideTheScope(t *testing.T) {
	admin := adminSession(t)
	createSheetTable(t)

	allowed := createDept(t, admin, 0, uniqueCode("sheet_allowed"))
	forbidden := createDept(t, admin, 0, uniqueCode("sheet_forbidden"))
	roleCode := uniqueCode("sheet_scope")
	createRoleWithScope(t, admin, roleCode, nil, "CUSTOM_DEPTS", []int64{allowed})
	username := uniqueUsername("sheet_scope")
	userID := createUserWithDepts(t, admin, username, testUserPassword, nil)
	assignRoles(t, admin, userID, []string{roleCode})
	limited := activateUser(t, username, testUserPassword, testUserNewPassword)

	name := dbValue(t, "SELECT name FROM sys_dept WHERE id = ?", forbidden).String()
	content := itSheetBuildXlsx(t,
		[]any{"名称", "编码", "部门"},
		[][]any{{"越权的一行", "it_sheet_out_of_scope", name}},
	)
	res := itSheetUpload(t, limited, content)
	expect(t, res, http.StatusUnprocessableEntity, "REQUEST_VALIDATION_FAILED")

	payload := decodeData[sheet.ErrorPayload](t, res)
	if payload.TotalErrors != 1 || !strings.Contains(payload.Errors[0].Message, "数据权限") {
		t.Fatalf("errors = %+v, want a data scope error", payload.Errors)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM "+itSheetTable); got != 0 {
		t.Fatalf("rows after a refused import = %d, want 0", got)
	}
}

func TestSheetExportWritesHeaderWithoutRows(t *testing.T) {
	admin := adminSession(t)
	createSheetTable(t)

	res := admin.do(t, http.MethodGet, "/api/v1/it-sheets/export", nil)
	if res.status != http.StatusOK {
		t.Fatalf("export status=%d body=%s", res.status, res.raw)
	}
	rows := itSheetReadXlsx(t, res.body)
	if len(rows) != 1 {
		t.Fatalf("export rows = %d, want the header row only", len(rows))
	}
	if rows[0][0] != "名称" {
		t.Fatalf("export header = %v, want the module labels", rows[0])
	}
}

func TestSheetExportAppliesFiltersScopeAndMasking(t *testing.T) {
	admin := adminSession(t)
	createSheetTable(t)

	deptID := createDept(t, admin, 0, uniqueCode("sheet_export"))
	otherDept := createDept(t, admin, 0, uniqueCode("sheet_export_other"))
	seedSheetRow(t, "导出的一行", "it_sheet_export", "13812345678", deptID)
	seedSheetRow(t, "别的一行", "it_sheet_other", "13900000000", otherDept)

	auditsBefore := dbCount(t, "SELECT COUNT(*) FROM sys_audit_log WHERE action = 'it_sheet.export'")
	res := admin.do(t, http.MethodGet, "/api/v1/it-sheets/export?keyword=导出", nil)
	if res.status != http.StatusOK {
		t.Fatalf("export status=%d body=%s", res.status, res.raw)
	}
	rows := itSheetReadXlsx(t, res.body)
	if len(rows) != 2 {
		t.Fatalf("export rows = %d, want the header and one row", len(rows))
	}
	if rows[1][0] != "导出的一行" {
		t.Fatalf("export row = %v, want the filtered row", rows[1])
	}
	if rows[1][2] != "13812345678" {
		t.Fatalf("export phone = %q, want the plaintext for a privileged actor", rows[1][2])
	}
	if rows[1][3] != "重要" {
		t.Fatalf("export grade = %q, want the dictionary label", rows[1][3])
	}
	if rows[1][4] != "启用" {
		t.Fatalf("export status = %q, want 启用", rows[1][4])
	}

	// An actor without the sensitive permission sees the masked column, and
	// only the rows its data scope covers.
	roleCode := uniqueCode("sheet_masked")
	createRoleWithScope(t, admin, roleCode, nil, "CUSTOM_DEPTS", []int64{deptID})
	username := uniqueUsername("sheet_masked")
	userID := createUserWithDepts(t, admin, username, testUserPassword, nil)
	assignRoles(t, admin, userID, []string{roleCode})
	limited := activateUser(t, username, testUserPassword, testUserNewPassword)

	res = limited.do(t, http.MethodGet, "/api/v1/it-sheets/export", nil)
	if res.status != http.StatusOK {
		t.Fatalf("export status=%d body=%s", res.status, res.raw)
	}
	rows = itSheetReadXlsx(t, res.body)
	if len(rows) != 2 {
		t.Fatalf("scoped export rows = %d, want the header and one row", len(rows))
	}
	if rows[1][0] != "导出的一行" {
		t.Fatalf("scoped export row = %v, want the row of the actor's department", rows[1])
	}
	if rows[1][2] != "138****5678" {
		t.Fatalf("scoped export phone = %q, want the masked value", rows[1][2])
	}
	auditsAfter := dbCount(t, "SELECT COUNT(*) FROM sys_audit_log WHERE action = 'it_sheet.export'")
	if auditsAfter-auditsBefore != 2 {
		t.Fatalf("export audit rows = %d, want one per export", auditsAfter-auditsBefore)
	}
}

func TestSheetExportRejectsTooManyRows(t *testing.T) {
	admin := adminSession(t)
	createSheetTable(t)

	insertSheetRows(t, sheet.MaxExportRows+1)

	res := admin.do(t, http.MethodGet, "/api/v1/it-sheets/export", nil)
	expect(t, res, http.StatusUnprocessableEntity, "VALIDATION_EXPORT_ROWS")
}

// seedSheetRow writes one row straight into the table, so a test can set up
// the data an export reads.
func seedSheetRow(t *testing.T, name, code, phone string, deptID int64) {
	t.Helper()
	_, err := itSheetTableModel().Data(itSheetData{
		Name:   name,
		Code:   code,
		Phone:  phone,
		Grade:  "1",
		Status: 1,
		Sort:   1,
		DeptId: deptID,
	}).Insert()
	if err != nil {
		t.Fatalf("seed sheet row %q: %v", code, err)
	}
}

// insertSheetRows writes count rows in batches, so the export limit can be
// reached without a slow test.
func insertSheetRows(t *testing.T, count int) {
	t.Helper()
	const batch = 500
	for start := 0; start < count; start += batch {
		size := batch
		if start+size > count {
			size = count - start
		}
		rows := make([]itSheetData, 0, size)
		for i := 0; i < size; i++ {
			index := start + i
			rows = append(rows, itSheetData{
				Name:   fmt.Sprintf("批量第%d行", index),
				Code:   fmt.Sprintf("it_sheet_bulk_%d", index),
				Phone:  "13800000000",
				Grade:  "1",
				Status: 1,
				Sort:   index,
				DeptId: 0,
			})
		}
		if _, err := itSheetTableModel().Data(rows).Insert(); err != nil {
			t.Fatalf("insert sheet rows: %v", err)
		}
	}
}

// itSheetUpload posts an xlsx to the import endpoint.
func itSheetUpload(t *testing.T, s *session, content []byte) *apiResponse {
	t.Helper()
	res, err := s.client.uploadFile(http.MethodPost, "/api/v1/it-sheets/import",
		"file", "import.xlsx", content, s.access, "")
	if err != nil {
		t.Fatalf("upload import: %v", err)
	}
	return res
}

// itSheetBuildXlsx writes a sheet with the given header and rows.
func itSheetBuildXlsx(t *testing.T, header []any, rows [][]any) []byte {
	t.Helper()
	file := excelize.NewFile()
	defer func() {
		_ = file.Close()
	}()
	name := file.GetSheetName(0)
	if err := file.SetSheetRow(name, "A1", &header); err != nil {
		t.Fatalf("write header: %v", err)
	}
	for index, row := range rows {
		axis := fmt.Sprintf("A%d", index+2)
		if err := file.SetSheetRow(name, axis, &row); err != nil {
			t.Fatalf("write row %d: %v", index+2, err)
		}
	}
	buffer, err := file.WriteToBuffer()
	if err != nil {
		t.Fatalf("build xlsx: %v", err)
	}
	return buffer.Bytes()
}

// itSheetReadXlsx reads the rows of an xlsx file.
func itSheetReadXlsx(t *testing.T, content []byte) [][]string {
	t.Helper()
	file, err := excelize.OpenReader(bytes.NewReader(content))
	if err != nil {
		t.Fatalf("open xlsx: %v", err)
	}
	defer func() {
		_ = file.Close()
	}()
	sheets := file.GetSheetList()
	if len(sheets) == 0 {
		t.Fatal("xlsx has no sheet")
	}
	rows, err := file.GetRows(sheets[0])
	if err != nil {
		t.Fatalf("read xlsx: %v", err)
	}
	return rows
}

func createSheetTable(t *testing.T) {
	t.Helper()
	statements := map[string][]string{
		dialectMySQL: {
			`CREATE TABLE it_sheet (
				id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
				name VARCHAR(64) NOT NULL,
				code VARCHAR(32) NOT NULL,
				phone VARCHAR(32) NOT NULL DEFAULT '',
				grade VARCHAR(16) NOT NULL DEFAULT '',
				status INT NOT NULL DEFAULT 1,
				sort INT NOT NULL DEFAULT 0,
				dept_id BIGINT NOT NULL DEFAULT 0,
				published_at DATETIME NULL DEFAULT NULL,
				created_by BIGINT NOT NULL DEFAULT 0,
				created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
				updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
				deleted_at BIGINT NOT NULL DEFAULT 0,
				UNIQUE KEY uk_it_sheet_code (code)
			)`,
		},
		dialectPostgres: {
			`CREATE TABLE it_sheet (
				id BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
				name VARCHAR(64) NOT NULL,
				code VARCHAR(32) NOT NULL,
				phone VARCHAR(32) NOT NULL DEFAULT '',
				grade VARCHAR(16) NOT NULL DEFAULT '',
				status INTEGER NOT NULL DEFAULT 1,
				sort INTEGER NOT NULL DEFAULT 0,
				dept_id BIGINT NOT NULL DEFAULT 0,
				published_at TIMESTAMPTZ NULL DEFAULT NULL,
				created_by BIGINT NOT NULL DEFAULT 0,
				created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
				updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
				deleted_at BIGINT NOT NULL DEFAULT 0,
				UNIQUE (code)
			)`,
		},
	}
	ctx := context.Background()
	if _, err := g.DB().Exec(ctx, "DROP TABLE IF EXISTS "+itSheetTable); err != nil {
		t.Fatalf("drop %s: %v", itSheetTable, err)
	}
	for _, statement := range statements[testDB.dialect] {
		if _, err := g.DB().Exec(ctx, statement); err != nil {
			t.Fatalf("create sheet fixture: %v", err)
		}
	}
}

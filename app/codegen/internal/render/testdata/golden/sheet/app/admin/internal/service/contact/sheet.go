package contact

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/do"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/entity"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/container"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/dberr"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/dept"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/reqctx"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/sheet"
)

// importColumns describes the columns an import accepts. The header of the
// uploaded sheet is matched by label, so the column order does not matter and
// unknown columns are ignored.
func importColumns(ctx context.Context) ([]sheet.Column, error) {
	columns := []sheet.Column{
		{Field: "name", Label: "名称", Kind: sheet.KindText, Required: true, MaxLength: 64},
		{Field: "code", Label: "编码", Kind: sheet.KindText, Required: true, MaxLength: 32},
		{Field: "phone", Label: "联系电话", Kind: sheet.KindText, Required: false, MaxLength: 32},
		{Field: "level", Label: "级别", Kind: sheet.KindDict, Required: false, MaxLength: 16},
		{Field: "status", Label: "状态", Kind: sheet.KindSwitch, Required: false, MaxLength: 0},
		{Field: "sort", Label: "排序", Kind: sheet.KindInt, Required: false, MaxLength: 0},
		{Field: "dept_id", Label: "部门", Kind: sheet.KindDept, Required: false, MaxLength: 0, Resolve: resolveDept},
		{Field: "published_at", Label: "published_at", Kind: sheet.KindDate, Required: false, MaxLength: 0},
	}
	items, err := dictItems(ctx, "contact_level")
	if err != nil {
		return nil, err
	}
	columns[3].Dict = items
	columns[3].Numeric = false
	return columns, nil
}

// ImportTemplate builds the import template: the header row only.
func (s *Service) ImportTemplate(ctx context.Context) ([]byte, error) {
	columns, err := importColumns(ctx)
	if err != nil {
		return nil, err
	}
	return sheet.Template(columns)
}

// Import inserts the rows of an uploaded sheet. The whole batch is written in
// one transaction: one invalid row leaves the table untouched, and the batch
// reports the rows it rejected.
func (s *Service) Import(ctx context.Context, content []byte) (int, error) {
	columns, err := importColumns(ctx)
	if err != nil {
		return 0, err
	}
	result, err := sheet.Parse(ctx, content, columns)
	if err != nil {
		return 0, err
	}
	if result.Failed() {
		return 0, result.Err()
	}
	actor, ok := reqctx.UserFrom(ctx)
	if !ok {
		return 0, gerror.NewCode(consts.CodeForbidden, "登录状态无效")
	}
	imported := 0
	err = dao.SysContact.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		for _, row := range result.Rows {
			data := do.SysContact{
				Name:        row.Text("name"),
				Code:        row.Text("code"),
				Phone:       row.Text("phone"),
				Level:       row.Text("level"),
				Status:      row.Int("status"),
				Sort:        row.Int("sort"),
				DeptId:      row.Int64("dept_id"),
				PublishedAt: row.Time("published_at"),
				CreatedBy:   actor.ID,
			}
			if _, err := dao.SysContact.Ctx(ctx).Data(data).Insert(); err != nil {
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
		return 0, err
	}
	if container.Audit != nil {
		container.Audit.RecordFor(ctx, "contact", "contact.import", 0, map[string]any{"count": imported})
	}
	return imported, nil
}

// exportColumns describes the columns an export writes. The header uses the
// same labels the import matches.
func exportColumns(ctx context.Context) ([]sheet.Column, error) {
	columns := []sheet.Column{
		{Field: "name", Label: "名称", Kind: sheet.KindText},
		{Field: "code", Label: "编码", Kind: sheet.KindText},
		{Field: "phone", Label: "联系电话", Kind: sheet.KindText},
		{Field: "level", Label: "级别", Kind: sheet.KindDict},
		{Field: "status", Label: "状态", Kind: sheet.KindSwitch},
		{Field: "sort", Label: "排序", Kind: sheet.KindInt},
		{Field: "dept_id", Label: "部门", Kind: sheet.KindDept},
		{Field: "published_at", Label: "published_at", Kind: sheet.KindDate},
	}
	items, err := dictItems(ctx, "contact_level")
	if err != nil {
		return nil, err
	}
	columns[3].Dict = items
	columns[3].Numeric = false
	return columns, nil
}

// Export writes the rows the actor may see as a spreadsheet. It applies the
// current filters and the data scope, and masks the sensitive columns unless
// the actor may read them. A module without rows still exports the header.
func (s *Service) Export(ctx context.Context, query ListQuery) ([]byte, error) {
	columns, err := exportColumns(ctx)
	if err != nil {
		return nil, err
	}
	model, err := s.scopedModel(ctx, query)
	if err != nil {
		return nil, err
	}
	count, err := model.Clone().Count()
	if err != nil {
		return nil, err
	}
	if count > sheet.MaxExportRows {
		return nil, gerror.NewCode(consts.CodeExportRows, fmt.Sprintf("导出数据不能超过 %d 行", sheet.MaxExportRows))
	}
	var rows []entity.SysContact
	if err = model.Clone().
		OrderAsc(dao.SysContact.Columns().Sort).
		OrderAsc(dao.SysContact.Columns().Id).
		Scan(&rows); err != nil {
		return nil, err
	}
	unmask := canUnmask(ctx)
	sheetRows := make([]sheet.Row, 0, len(rows))
	for _, row := range rows {
		view := toView(row, unmask)
		sheetRows = append(sheetRows, sheet.Row{
			Number: int(view.Id),
			Values: map[string]any{
				"name":         view.Name,
				"code":         view.Code,
				"phone":        view.Phone,
				"level":        view.Level,
				"status":       view.Status,
				"sort":         view.Sort,
				"dept_id":      view.DeptId,
				"published_at": view.PublishedAt,
			},
		})
	}
	if unmask && len(sheetRows) > 0 {
		s.recordSensitiveView(ctx, "export", len(sheetRows))
	}
	content, err := sheet.Write(columns, sheetRows)
	if err != nil {
		return nil, err
	}
	if container.Audit != nil {
		container.Audit.RecordFor(ctx, "contact", "contact.export", 0, map[string]any{"count": len(sheetRows)})
	}
	return content, nil
}

// dictItems resolves the options of a dictionary column, so an import accepts
// the label or the value and an export writes the label.
func dictItems(ctx context.Context, code string) ([]sheet.DictItem, error) {
	if container.Dict == nil {
		return nil, nil
	}
	lookup, err := container.Dict.Lookup(ctx, code)
	if err != nil {
		return nil, err
	}
	items := make([]sheet.DictItem, 0, len(lookup.Items))
	for _, item := range lookup.Items {
		items = append(items, sheet.DictItem{Label: item.Label, Value: item.Value})
	}
	return items, nil
}

// resolveDept accepts a department id or its unique name, and checks the
// result against the actor's data scope, so an import cannot place a row
// outside the departments the actor may write.
func resolveDept(ctx context.Context, raw string) (any, error) {
	deptID, err := dept.ResolveByNameOrID(ctx, raw)
	if err != nil {
		return nil, err
	}
	if container.Scope == nil {
		return nil, gerror.NewCode(consts.CodeInternalError, "数据权限未初始化")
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

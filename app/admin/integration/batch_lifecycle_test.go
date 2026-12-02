//go:build integration

package integration_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/controller/generated"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/batch"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/refdata"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/tree"
)

// The batch fixture mirrors a generated tree module with a batch field, without
// committing generated files. It binds itself from init like a generated
// controller and drives the shared batch runtime against a real table.
const itBatchTable = "it_batch_item"

type itBatchData struct {
	g.Meta   `orm:"table:it_batch_item, do:true"`
	ParentId any `json:"parent_id"`
	Name     any `json:"name"`
	Status   any `json:"status"`
}

type itBatchDeleteReq struct {
	g.Meta `path:"/it-batch-items/batch-delete" method:"post"`
	Ids    []int64 `json:"ids"`
}

type itBatchDeleteRes struct {
	Affected int `json:"affected"`
}

type itBatchUpdateReq struct {
	g.Meta `path:"/it-batch-items/batch-update" method:"post"`
	Ids    []int64 `json:"ids"`
	Status int     `json:"status"`
}

type itBatchUpdateRes struct {
	Affected int `json:"affected"`
}

type itBatchController struct{}

func init() {
	generated.Register(&itBatchController{})
}

func (c *itBatchController) BatchDelete(ctx context.Context, req *itBatchDeleteReq) (*itBatchDeleteRes, error) {
	affected, err := batch.Run(ctx, g.DB(), batch.Request{
		IDs:      req.Ids,
		Resource: "it_batch",
		Action:   "it_batch.batch_delete",
		Audit:    true,
		Apply: func(ctx context.Context, id int64) error {
			count, err := g.DB().Model(itBatchTable).Ctx(ctx).Where("id", id).Count()
			if err != nil {
				return err
			}
			if count == 0 {
				return gerror.NewCode(consts.CodeNotFound, "记录不存在")
			}
			hasChildren, err := tree.HasChildren(ctx, g.DB().Model(itBatchTable).Ctx(ctx), "parent_id", id)
			if err != nil {
				return err
			}
			if hasChildren {
				return gerror.NewCode(consts.CodeTreeHasChildren, "存在子节点，不能删除")
			}
			if _, err = g.DB().Model(itBatchTable).Ctx(ctx).Where("id", id).Delete(); err != nil {
				return err
			}
			return nil
		},
	})
	if err != nil {
		return nil, err
	}
	return &itBatchDeleteRes{Affected: affected}, nil
}

func (c *itBatchController) BatchUpdate(ctx context.Context, req *itBatchUpdateReq) (*itBatchUpdateRes, error) {
	if err := refdata.ValidateStatus(req.Status); err != nil {
		return nil, err
	}
	affected, err := batch.Run(ctx, g.DB(), batch.Request{
		IDs:      req.Ids,
		Resource: "it_batch",
		Action:   "it_batch.batch_update",
		Audit:    true,
		Apply: func(ctx context.Context, id int64) error {
			count, err := g.DB().Model(itBatchTable).Ctx(ctx).Where("id", id).Count()
			if err != nil {
				return err
			}
			if count == 0 {
				return gerror.NewCode(consts.CodeNotFound, "记录不存在")
			}
			if _, err = g.DB().Model(itBatchTable).Ctx(ctx).Where("id", id).Data(itBatchData{Status: req.Status}).Update(); err != nil {
				return err
			}
			return nil
		},
	})
	if err != nil {
		return nil, err
	}
	return &itBatchUpdateRes{Affected: affected}, nil
}

func TestBatchLifecycle(t *testing.T) {
	admin := adminSession(t)
	createBatchTable(t)

	insert := func(name string, parentID int64) int64 {
		t.Helper()
		id, err := g.DB().Model(itBatchTable).Data(itBatchData{ParentId: parentID, Name: name, Status: 1}).InsertAndGetId()
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	root := insert("root", 0)
	child := insert("child", root)
	leaf := insert("leaf", 0)

	// A value outside the field's options is rejected before any row changes.
	res := admin.do(t, http.MethodPost, "/api/v1/it-batch-items/batch-update", map[string]any{
		"ids": []int64{leaf}, "status": 2,
	})
	expect(t, res, http.StatusUnprocessableEntity, "REQUEST_VALIDATION_FAILED")
	if got := dbValue(t, "SELECT status FROM "+itBatchTable+" WHERE id = ?", leaf).Int(); got != 1 {
		t.Fatalf("status after rejected update = %d, want 1", got)
	}

	// A batch that names a missing row changes nothing, including the rows that
	// would otherwise have succeeded.
	res = admin.do(t, http.MethodPost, "/api/v1/it-batch-items/batch-update", map[string]any{
		"ids": []int64{leaf, 9223372036854775807}, "status": 0,
	})
	expect(t, res, http.StatusNotFound, "RESOURCE_NOT_FOUND")
	if got := dbValue(t, "SELECT status FROM "+itBatchTable+" WHERE id = ?", leaf).Int(); got != 1 {
		t.Fatalf("status after rolled back update = %d, want 1", got)
	}

	auditsBefore := dbCount(t, "SELECT COUNT(*) FROM sys_audit_log WHERE action = 'it_batch.batch_update'")
	res = admin.do(t, http.MethodPost, "/api/v1/it-batch-items/batch-update", map[string]any{
		"ids": []int64{child, leaf, child}, "status": 0,
	})
	expect(t, res, http.StatusOK, "OK")
	if got := decodeData[itBatchUpdateRes](t, res).Affected; got != 2 {
		t.Fatalf("affected = %d, want the deduplicated count 2", got)
	}
	for _, id := range []int64{child, leaf} {
		if got := dbValue(t, "SELECT status FROM "+itBatchTable+" WHERE id = ?", id).Int(); got != 0 {
			t.Fatalf("status of %d = %d, want 0", id, got)
		}
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_audit_log WHERE action = 'it_batch.batch_update'") - auditsBefore; got != 1 {
		t.Fatalf("batch update audits = %d, want 1", got)
	}
	assertBatchAudit(t, "it_batch.batch_update", 2, []int64{child, leaf})

	// A tree node that still has children fails the whole batch, so the leaf
	// named alongside it stays.
	res = admin.do(t, http.MethodPost, "/api/v1/it-batch-items/batch-delete", map[string]any{
		"ids": []int64{leaf, root},
	})
	expect(t, res, http.StatusConflict, "RBAC_TREE_HAS_CHILDREN")
	if got := dbCount(t, "SELECT COUNT(*) FROM "+itBatchTable+" WHERE id = ? AND deleted_at = 0", leaf); got != 1 {
		t.Fatalf("leaf rows after refused batch delete = %d, want 1", got)
	}

	// More ids than the cap is a validation error and writes nothing.
	oversized := make([]int64, batch.MaxRows+1)
	for i := range oversized {
		oversized[i] = int64(i + 1)
	}
	res = admin.do(t, http.MethodPost, "/api/v1/it-batch-items/batch-delete", map[string]any{"ids": oversized})
	expect(t, res, http.StatusUnprocessableEntity, "VALIDATION_BATCH_SIZE")

	deleteAuditsBefore := dbCount(t, "SELECT COUNT(*) FROM sys_audit_log WHERE action = 'it_batch.batch_delete'")
	res = admin.do(t, http.MethodPost, "/api/v1/it-batch-items/batch-delete", map[string]any{
		"ids": []int64{child, leaf},
	})
	expect(t, res, http.StatusOK, "OK")
	if got := decodeData[itBatchDeleteRes](t, res).Affected; got != 2 {
		t.Fatalf("deleted = %d, want 2", got)
	}
	for _, id := range []int64{child, leaf} {
		if got := dbCount(t, "SELECT COUNT(*) FROM "+itBatchTable+" WHERE id = ? AND deleted_at = 0", id); got != 0 {
			t.Fatalf("live rows of %d = %d, want 0", id, got)
		}
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM "+itBatchTable+" WHERE id = ? AND deleted_at = 0", root); got != 1 {
		t.Fatalf("root rows = %d, want the parent to survive", got)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_audit_log WHERE action = 'it_batch.batch_delete'") - deleteAuditsBefore; got != 1 {
		t.Fatalf("batch delete audits = %d, want 1", got)
	}
	assertBatchAudit(t, "it_batch.batch_delete", 2, []int64{child, leaf})

	// The summary audit keeps the count but records at most the first 100 ids.
	many := make([]int64, batch.MaxReportedIDs+5)
	for i := range many {
		many[i] = insert("extra", 0)
	}
	res = admin.do(t, http.MethodPost, "/api/v1/it-batch-items/batch-delete", map[string]any{"ids": many})
	expect(t, res, http.StatusOK, "OK")
	assertBatchAudit(t, "it_batch.batch_delete", len(many), many[:batch.MaxReportedIDs])

	// With its child gone, the root deletes too.
	res = admin.do(t, http.MethodPost, "/api/v1/it-batch-items/batch-delete", map[string]any{"ids": []int64{root}})
	expect(t, res, http.StatusOK, "OK")
	if got := dbCount(t, "SELECT COUNT(*) FROM "+itBatchTable+" WHERE deleted_at = 0"); got != 0 {
		t.Fatalf("live rows = %d, want 0", got)
	}
}

// assertBatchAudit checks the newest summary audit of an action: the count and
// the ids, which the runtime records in request order.
func assertBatchAudit(t *testing.T, action string, count int, ids []int64) {
	t.Helper()
	raw := dbValue(t, "SELECT detail FROM sys_audit_log WHERE action = ? ORDER BY id DESC LIMIT 1", action).String()
	var detail batch.Detail
	if err := json.Unmarshal([]byte(raw), &detail); err != nil {
		t.Fatalf("audit detail %q: %v", raw, err)
	}
	if detail.Count != count || len(detail.IDs) != len(ids) {
		t.Fatalf("audit detail = %+v, want count %d ids %v", detail, count, ids)
	}
	for i := range ids {
		if detail.IDs[i] != ids[i] {
			t.Fatalf("audit ids = %v, want %v", detail.IDs, ids)
		}
	}
}

func createBatchTable(t *testing.T) {
	t.Helper()
	statements := map[string]string{
		dialectMySQL: `CREATE TABLE it_batch_item (
			id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
			name VARCHAR(64) NOT NULL,
			parent_id BIGINT NOT NULL DEFAULT 0,
			status TINYINT NOT NULL DEFAULT 1,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			deleted_at BIGINT NOT NULL DEFAULT 0
		)`,
		dialectPostgres: `CREATE TABLE it_batch_item (
			id BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
			name VARCHAR(64) NOT NULL,
			parent_id BIGINT NOT NULL DEFAULT 0,
			status SMALLINT NOT NULL DEFAULT 1,
			created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
			deleted_at BIGINT NOT NULL DEFAULT 0
		)`,
	}
	ctx := context.Background()
	if _, err := g.DB().Exec(ctx, "DROP TABLE IF EXISTS "+itBatchTable); err != nil {
		t.Fatalf("drop %s: %v", itBatchTable, err)
	}
	if _, err := g.DB().Exec(ctx, statements[testDB.dialect]); err != nil {
		t.Fatalf("create batch fixture: %v", err)
	}
}

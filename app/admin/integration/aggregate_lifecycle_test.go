//go:build integration

package integration_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/controller/generated"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/middleware/response"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/aggregate"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/container"
)

// The aggregate fixture mirrors a generated master-detail module (contract with
// item and attachment children) without committing generated files: it binds
// itself from init exactly as generated controllers do, then drives the shared
// aggregate runtime against two real child tables.
const (
	itContractTable     = "it_contract"
	itItemTable         = "it_contract_item"
	itAttachmentTable   = "it_contract_attachment"
	itContractResource  = "it_contract"
	itContractCreateAct = "it_contract.create"
	itContractUpdateAct = "it_contract.update"
)

type itItemReq struct {
	Id    int64   `json:"id"`
	Name  string  `json:"name"`
	Qty   int     `json:"qty"`
	Price float64 `json:"price"`
	Sort  int     `json:"sort"`
}

type itAttachmentReq struct {
	Id       int64  `json:"id"`
	FileName string `json:"fileName"`
	Phone    string `json:"phone"`
}

type itCreateReq struct {
	g.Meta      `path:"/it-contracts" method:"post"`
	Name        string            `json:"name"`
	Items       []itItemReq       `json:"items"`
	Attachments []itAttachmentReq `json:"attachments"`
}

type itCreateRes struct {
	Id int64 `json:"id"`
}

type itUpdateReq struct {
	g.Meta      `path:"/it-contracts/{id}" method:"put"`
	Id          int64             `json:"id"`
	Name        string            `json:"name"`
	Items       []itItemReq       `json:"items"`
	Attachments []itAttachmentReq `json:"attachments"`
}

type itUpdateRes struct{}

type itDeleteReq struct {
	g.Meta `path:"/it-contracts/{id}" method:"delete"`
	Id     int64 `json:"id"`
}

type itDeleteRes struct{}

type itListItem struct {
	Id          int64             `json:"id"`
	Name        string            `json:"name"`
	Items       []itItemReq       `json:"items"`
	Attachments []itAttachmentReq `json:"attachments"`
}

type itListReq struct {
	g.Meta `path:"/it-contracts" method:"get"`
}

type itListRes struct {
	List []itListItem `json:"list"`
}

type itAggregateController struct{}

func init() {
	generated.Register(&itAggregateController{})
}

// itItemData and itAttachmentData stand in for the generated DO objects: any
// fields are nil when unset and ignored by the ORM, so an empty masked phone
// preserves the stored value.
type itItemData struct {
	g.Meta     `orm:"table:it_contract_item, do:true"`
	ContractId any `json:"contract_id"`
	Name       any `json:"name"`
	Qty        any `json:"qty"`
	Price      any `json:"price"`
	Sort       any `json:"sort"`
}

type itContractData struct {
	g.Meta `orm:"table:it_contract, do:true"`
	Name   any `json:"name"`
}

type itAttachmentData struct {
	g.Meta     `orm:"table:it_contract_attachment, do:true"`
	ContractId any `json:"contract_id"`
	FileName   any `json:"file_name"`
	Phone      any `json:"phone"`
}

func (c *itAggregateController) Create(ctx context.Context, req *itCreateReq) (*itCreateRes, error) {
	var id int64
	if err := g.DB().Transaction(ctx, func(ctx context.Context, _ gdb.TX) error {
		created, err := g.DB().Model(itContractTable).Ctx(ctx).
			Data(itContractData{Name: req.Name}).InsertAndGetId()
		if err != nil {
			return err
		}
		id = created
		summary, err := aggregate.Save(ctx, id, []aggregate.Child{
			itItemChild(ctx, id, req.Items),
			itAttachmentChild(ctx, id, req.Attachments),
		})
		if err != nil {
			return err
		}
		container.Audit.RecordFor(ctx, itContractResource, itContractCreateAct, id, summary)
		return nil
	}); err != nil {
		return nil, err
	}
	response.SetCreated(ctx)
	return &itCreateRes{Id: id}, nil
}

func (c *itAggregateController) Update(ctx context.Context, req *itUpdateReq) (*itUpdateRes, error) {
	if err := g.DB().Transaction(ctx, func(ctx context.Context, _ gdb.TX) error {
		if _, err := g.DB().Model(itContractTable).Ctx(ctx).
			Data(itContractData{Name: req.Name}).
			Where("id", req.Id).Update(); err != nil {
			return err
		}
		summary, err := aggregate.Save(ctx, req.Id, []aggregate.Child{
			itItemChild(ctx, req.Id, req.Items),
			itAttachmentChild(ctx, req.Id, req.Attachments),
		})
		if err != nil {
			return err
		}
		container.Audit.RecordFor(ctx, itContractResource, itContractUpdateAct, req.Id, summary)
		return nil
	}); err != nil {
		return nil, err
	}
	return &itUpdateRes{}, nil
}

func (c *itAggregateController) Delete(ctx context.Context, req *itDeleteReq) (*itDeleteRes, error) {
	if err := g.DB().Transaction(ctx, func(ctx context.Context, _ gdb.TX) error {
		if err := aggregate.DeleteChildren(ctx, req.Id, []aggregate.Child{
			itItemChild(ctx, req.Id, nil),
			itAttachmentChild(ctx, req.Id, nil),
		}); err != nil {
			return err
		}
		_, err := g.DB().Model(itContractTable).Ctx(ctx).Where("id", req.Id).Delete()
		return err
	}); err != nil {
		return nil, err
	}
	return &itDeleteRes{}, nil
}

func (c *itAggregateController) List(ctx context.Context, _ *itListReq) (*itListRes, error) {
	var masters []struct {
		Id   int64
		Name string
	}
	if err := g.DB().Model(itContractTable).Ctx(ctx).OrderAsc("id").Scan(&masters); err != nil {
		return nil, err
	}
	res := &itListRes{List: make([]itListItem, 0, len(masters))}
	for _, master := range masters {
		item := itListItem{Id: master.Id, Name: master.Name}
		if err := g.DB().Model(itItemTable).Ctx(ctx).
			Where("contract_id", master.Id).
			OrderAsc("sort").OrderAsc("id").
			Scan(&item.Items); err != nil {
			return nil, err
		}
		if err := g.DB().Model(itAttachmentTable).Ctx(ctx).
			Where("contract_id", master.Id).
			OrderAsc("id").
			Scan(&item.Attachments); err != nil {
			return nil, err
		}
		res.List = append(res.List, item)
	}
	return res, nil
}

func itItemChild(ctx context.Context, masterID int64, rows []itItemReq) aggregate.Child {
	return aggregate.Child{
		Detail: aggregate.Detail{Table: itItemTable, ForeignKey: "contract_id"},
		Model:  g.DB().Model(itItemTable).Ctx(ctx),
		Rows: func(int64) ([]aggregate.Row, error) {
			result := make([]aggregate.Row, 0, len(rows))
			for _, row := range rows {
				data := itItemData{
					ContractId: masterID,
					Name:       row.Name,
					Qty:        row.Qty,
					Price:      row.Price,
					Sort:       row.Sort,
				}
				result = append(result, aggregate.Row{ID: row.Id, Data: data})
			}
			return result, nil
		},
	}
}

func itAttachmentChild(ctx context.Context, masterID int64, rows []itAttachmentReq) aggregate.Child {
	return aggregate.Child{
		Detail: aggregate.Detail{Table: itAttachmentTable, ForeignKey: "contract_id"},
		Model:  g.DB().Model(itAttachmentTable).Ctx(ctx),
		Rows: func(int64) ([]aggregate.Row, error) {
			result := make([]aggregate.Row, 0, len(rows))
			for _, row := range rows {
				data := itAttachmentData{ContractId: masterID, FileName: row.FileName, Phone: row.Phone}
				// An empty masked value on an existing row keeps the stored
				// plaintext, exactly as single-table update does.
				if row.Id != 0 && row.Phone == "" {
					data.Phone = nil
				}
				result = append(result, aggregate.Row{ID: row.Id, Data: data})
			}
			return result, nil
		},
	}
}

func TestAggregateMasterDetailLifecycle(t *testing.T) {
	admin := adminSession(t)
	createAggregateTables(t)

	// Create: two items and one attachment in one save.
	res := admin.do(t, http.MethodPost, "/api/v1/it-contracts", map[string]any{
		"name": "first",
		"items": []map[string]any{
			{"name": "second", "qty": 1, "price": 5, "sort": 2},
			{"name": "first", "qty": 2, "price": 10, "sort": 1},
		},
		"attachments": []map[string]any{{"fileName": "a.pdf", "phone": "13800000000"}},
	})
	expectCreated(t, res)
	masterID := decodeData[itCreateRes](t, res).Id
	if masterID == 0 {
		t.Fatal("create returned no master id")
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM "+itItemTable+" WHERE contract_id = ? AND deleted_at = 0", masterID); got != 2 {
		t.Fatalf("created items = %d, want 2", got)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM "+itAttachmentTable+" WHERE contract_id = ?", masterID); got != 1 {
		t.Fatalf("created attachments = %d, want 1", got)
	}
	assertAggregateAudit(t, itContractCreateAct, masterID, 2, 0, 0, 1, 0, 0)

	// List: children are grouped under the master and ordered by sort then id.
	var list itListRes
	res = admin.do(t, http.MethodGet, "/api/v1/it-contracts", nil)
	expect(t, res, http.StatusOK, "OK")
	list = decodeData[itListRes](t, res)
	if len(list.List) != 1 || len(list.List[0].Items) != 2 {
		t.Fatalf("list = %+v, want one master with two items", list.List)
	}
	if list.List[0].Items[0].Name != "first" || list.List[0].Items[1].Name != "second" {
		t.Fatalf("item order = %q,%q, want sort order first,second",
			list.List[0].Items[0].Name, list.List[0].Items[1].Name)
	}
	firstItemID := list.List[0].Items[0].Id
	secondItemID := list.List[0].Items[1].Id
	attachmentID := list.List[0].Attachments[0].Id

	// Update: rename one item (id), add one item (no id), drop the other
	// (missing), and send the masked phone empty to keep it.
	res = admin.do(t, http.MethodPut, fmt.Sprintf("/api/v1/it-contracts/%d", masterID), map[string]any{
		"name": "renamed",
		"items": []map[string]any{
			{"id": firstItemID, "name": "first-renamed", "qty": 2, "price": 10, "sort": 1},
			{"name": "added", "qty": 3, "price": 15, "sort": 3},
		},
		"attachments": []map[string]any{{"id": attachmentID, "fileName": "a.pdf", "phone": ""}},
	})
	expect(t, res, http.StatusOK, "OK")
	if got := dbCount(t, "SELECT COUNT(*) FROM "+itContractTable+" WHERE id = ? AND name = 'renamed'", masterID); got != 1 {
		t.Fatalf("master rename rows = %d, want 1", got)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM "+itItemTable+" WHERE id = ? AND name = 'first-renamed' AND deleted_at = 0", firstItemID); got != 1 {
		t.Fatalf("updated item rows = %d, want 1", got)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM "+itItemTable+" WHERE id = ? AND deleted_at > 0", secondItemID); got != 1 {
		t.Fatalf("soft-deleted item rows = %d, want 1", got)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM "+itItemTable+" WHERE contract_id = ? AND name = 'added' AND deleted_at = 0", masterID); got != 1 {
		t.Fatalf("added item rows = %d, want 1", got)
	}
	if got := dbValue(t, "SELECT phone FROM "+itAttachmentTable+" WHERE id = ?", attachmentID).String(); got != "13800000000" {
		t.Fatalf("masked phone = %q, want it preserved", got)
	}
	assertAggregateAudit(t, itContractUpdateAct, masterID, 1, 1, 1, 0, 1, 0)

	// A child id that belongs to another master is rejected and the whole save
	// rolls back.
	res = admin.do(t, http.MethodPost, "/api/v1/it-contracts", map[string]any{
		"name":  "other",
		"items": []map[string]any{{"name": "foreign", "qty": 1, "price": 1, "sort": 1}},
	})
	expectCreated(t, res)
	otherID := decodeData[itCreateRes](t, res).Id
	foreignItemID := dbValue(t, "SELECT id FROM "+itItemTable+" WHERE contract_id = ? AND deleted_at = 0 LIMIT 1", otherID).Int64()

	res = admin.do(t, http.MethodPut, fmt.Sprintf("/api/v1/it-contracts/%d", masterID), map[string]any{
		"name":  "must-not-stick",
		"items": []map[string]any{{"id": foreignItemID, "name": "hijack", "qty": 1, "price": 1, "sort": 1}},
	})
	expect(t, res, http.StatusUnprocessableEntity, "REQUEST_VALIDATION_FAILED")
	if got := dbValue(t, "SELECT name FROM "+itContractTable+" WHERE id = ?", masterID).String(); got != "renamed" {
		t.Fatalf("master name = %q, want the rollback to keep %q", got, "renamed")
	}
	if got := dbValue(t, "SELECT contract_id FROM "+itItemTable+" WHERE id = ?", foreignItemID).Int64(); got != otherID {
		t.Fatalf("foreign item moved to master %d, want rollback to keep %d", got, otherID)
	}

	// Cascade delete: items are soft-deleted, attachments hard-deleted.
	res = admin.do(t, http.MethodDelete, fmt.Sprintf("/api/v1/it-contracts/%d", masterID), nil)
	expect(t, res, http.StatusOK, "OK")
	if got := dbCount(t, "SELECT COUNT(*) FROM "+itContractTable+" WHERE id = ? AND deleted_at > 0", masterID); got != 1 {
		t.Fatalf("soft-deleted master rows = %d, want 1", got)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM "+itItemTable+" WHERE contract_id = ? AND deleted_at = 0", masterID); got != 0 {
		t.Fatalf("active item rows after delete = %d, want 0", got)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM "+itItemTable+" WHERE contract_id = ? AND deleted_at > 0", masterID); got != 3 {
		t.Fatalf("soft-deleted item rows = %d, want 3", got)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM "+itAttachmentTable+" WHERE contract_id = ?", masterID); got != 0 {
		t.Fatalf("attachment rows after delete = %d, want a hard delete", got)
	}
}

type itAuditDetail struct {
	Details []struct {
		Table   string `json:"table"`
		Created int    `json:"created"`
		Updated int    `json:"updated"`
		Deleted int    `json:"deleted"`
	} `json:"details"`
}

func assertAggregateAudit(t *testing.T, action string, masterID int64, itemCreated, itemUpdated, itemDeleted, attachmentCreated, attachmentUpdated, attachmentDeleted int) {
	t.Helper()
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_audit_log WHERE action = ? AND resource_id = ?", action, fmt.Sprint(masterID)); got != 1 {
		t.Fatalf("audit rows for %s/%d = %d, want exactly 1", action, masterID, got)
	}
	raw := dbValue(t, "SELECT detail FROM sys_audit_log WHERE action = ? AND resource_id = ?", action, fmt.Sprint(masterID)).String()
	var detail itAuditDetail
	if err := json.Unmarshal([]byte(raw), &detail); err != nil {
		t.Fatalf("decode audit detail %q: %v", raw, err)
	}
	counts := make(map[string][3]int, len(detail.Details))
	for _, summary := range detail.Details {
		counts[summary.Table] = [3]int{summary.Created, summary.Updated, summary.Deleted}
	}
	if got := counts[itItemTable]; got != [3]int{itemCreated, itemUpdated, itemDeleted} {
		t.Fatalf("item audit counts = %v, want [%d %d %d]", got, itemCreated, itemUpdated, itemDeleted)
	}
	if got := counts[itAttachmentTable]; got != [3]int{attachmentCreated, attachmentUpdated, attachmentDeleted} {
		t.Fatalf("attachment audit counts = %v, want [%d %d %d]", got, attachmentCreated, attachmentUpdated, attachmentDeleted)
	}
}

func createAggregateTables(t *testing.T) {
	t.Helper()
	statements := map[string][]string{
		dialectMySQL: {
			`CREATE TABLE it_contract (
				id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
				name VARCHAR(64) NOT NULL,
				created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
				updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
				deleted_at BIGINT NOT NULL DEFAULT 0
			)`,
			`CREATE TABLE it_contract_item (
				id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
				contract_id BIGINT NOT NULL,
				name VARCHAR(64) NOT NULL,
				qty INT NOT NULL DEFAULT 1,
				price DECIMAL(12,2) NOT NULL DEFAULT 0,
				sort INT NOT NULL DEFAULT 0,
				created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
				updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
				deleted_at BIGINT NOT NULL DEFAULT 0
			)`,
			`CREATE TABLE it_contract_attachment (
				id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
				contract_id BIGINT NOT NULL,
				file_name VARCHAR(128) NOT NULL,
				phone VARCHAR(32) NOT NULL DEFAULT '',
				created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
				updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
			)`,
		},
		dialectPostgres: {
			`CREATE TABLE it_contract (
				id BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
				name VARCHAR(64) NOT NULL,
				created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
				updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
				deleted_at BIGINT NOT NULL DEFAULT 0
			)`,
			`CREATE TABLE it_contract_item (
				id BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
				contract_id BIGINT NOT NULL,
				name VARCHAR(64) NOT NULL,
				qty INTEGER NOT NULL DEFAULT 1,
				price NUMERIC(12,2) NOT NULL DEFAULT 0,
				sort INTEGER NOT NULL DEFAULT 0,
				created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
				updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
				deleted_at BIGINT NOT NULL DEFAULT 0
			)`,
			`CREATE TABLE it_contract_attachment (
				id BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
				contract_id BIGINT NOT NULL,
				file_name VARCHAR(128) NOT NULL,
				phone VARCHAR(32) NOT NULL DEFAULT '',
				created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
				updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
			)`,
		},
	}
	ctx := context.Background()
	for _, table := range []string{itItemTable, itAttachmentTable, itContractTable} {
		if _, err := g.DB().Exec(ctx, "DROP TABLE IF EXISTS "+table); err != nil {
			t.Fatalf("drop %s: %v", table, err)
		}
	}
	for _, statement := range statements[testDB.dialect] {
		if _, err := g.DB().Exec(ctx, statement); err != nil {
			t.Fatalf("create aggregate fixture: %v", err)
		}
	}
}

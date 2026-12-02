//go:build integration

package integration_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/controller/generated"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/middleware/response"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/tree"
)

// The tree fixture mirrors a generated tree module without committing generated
// files: it binds itself from init like a generated controller and drives the
// shared tree runtime against a real table.
const itCategoryTable = "it_category"

type itCategoryNode struct {
	Id       int64            `json:"id"`
	ParentId int64            `json:"parentId"`
	Name     string           `json:"name"`
	Sort     int              `json:"sort"`
	Children []itCategoryNode `json:"children,omitempty"`
}

type itCategoryData struct {
	g.Meta   `orm:"table:it_category, do:true"`
	ParentId any `json:"parent_id"`
	Name     any `json:"name"`
	Sort     any `json:"sort"`
}

type itCategoryCreateReq struct {
	g.Meta   `path:"/it-categories" method:"post"`
	Name     string `json:"name"`
	ParentId int64  `json:"parentId"`
	Sort     int    `json:"sort"`
}

type itCategoryCreateRes struct {
	Id int64 `json:"id"`
}

type itCategoryUpdateReq struct {
	g.Meta   `path:"/it-categories/{id}" method:"put"`
	Id       int64  `json:"id"`
	Name     string `json:"name"`
	ParentId int64  `json:"parentId"`
	Sort     int    `json:"sort"`
}

type itCategoryUpdateRes struct{}

type itCategoryDeleteReq struct {
	g.Meta `path:"/it-categories/{id}" method:"delete"`
	Id     int64 `json:"id"`
}

type itCategoryDeleteRes struct{}

type itCategoryTreeReq struct {
	g.Meta `path:"/it-categories/tree" method:"get"`
}

type itCategoryTreeRes struct {
	List []itCategoryNode `json:"list"`
}

type itCategoryListReq struct {
	g.Meta   `path:"/it-categories" method:"get"`
	Page     int `json:"page" d:"1"`
	PageSize int `json:"pageSize" d:"20"`
}

type itCategoryListRes struct {
	Total int              `json:"total"`
	List  []itCategoryNode `json:"list"`
}

type itTreeController struct{}

func init() {
	generated.Register(&itTreeController{})
}

func itCategoryTableModel() *gdb.Model {
	return g.DB().Model(itCategoryTable)
}

func (c *itTreeController) Create(ctx context.Context, req *itCategoryCreateReq) (*itCategoryCreateRes, error) {
	model := itCategoryTableModel().Ctx(ctx)
	if err := tree.CheckParent(ctx, model, "id", "parent_id", 0, req.ParentId); err != nil {
		return nil, err
	}
	id, err := model.Clone().Data(itCategoryData{
		ParentId: req.ParentId,
		Name:     req.Name,
		Sort:     req.Sort,
	}).InsertAndGetId()
	if err != nil {
		return nil, err
	}
	response.SetCreated(ctx)
	return &itCategoryCreateRes{Id: id}, nil
}

func (c *itTreeController) Update(ctx context.Context, req *itCategoryUpdateReq) (*itCategoryUpdateRes, error) {
	model := itCategoryTableModel().Ctx(ctx)
	if err := tree.CheckParent(ctx, model, "id", "parent_id", req.Id, req.ParentId); err != nil {
		return nil, err
	}
	if _, err := model.Clone().Where("id", req.Id).Data(itCategoryData{
		ParentId: req.ParentId,
		Name:     req.Name,
		Sort:     req.Sort,
	}).Update(); err != nil {
		return nil, err
	}
	return &itCategoryUpdateRes{}, nil
}

func (c *itTreeController) Delete(ctx context.Context, req *itCategoryDeleteReq) (*itCategoryDeleteRes, error) {
	model := itCategoryTableModel().Ctx(ctx)
	hasChildren, err := tree.HasChildren(ctx, model, "parent_id", req.Id)
	if err != nil {
		return nil, err
	}
	if hasChildren {
		return nil, gerror.NewCode(consts.CodeTreeHasChildren, "存在子节点，不能删除")
	}
	if _, err = model.Clone().Where("id", req.Id).Delete(); err != nil {
		return nil, err
	}
	return &itCategoryDeleteRes{}, nil
}

func (c *itTreeController) Tree(ctx context.Context, _ *itCategoryTreeReq) (*itCategoryTreeRes, error) {
	var rows []itCategoryNode
	if err := itCategoryTableModel().Ctx(ctx).
		OrderAsc("sort").OrderAsc("id").
		Scan(&rows); err != nil {
		return nil, err
	}
	return &itCategoryTreeRes{List: tree.Build(rows,
		func(node itCategoryNode) int64 { return node.Id },
		func(node itCategoryNode) int64 { return node.ParentId },
		func(node *itCategoryNode, children []itCategoryNode) { node.Children = children },
	)}, nil
}

func (c *itTreeController) List(ctx context.Context, req *itCategoryListReq) (*itCategoryListRes, error) {
	model := itCategoryTableModel().Ctx(ctx)
	total, err := model.Count()
	if err != nil {
		return nil, err
	}
	var rows []itCategoryNode
	if err = model.Clone().
		OrderAsc("sort").OrderAsc("id").
		Page(req.Page, req.PageSize).
		Scan(&rows); err != nil {
		return nil, err
	}
	return &itCategoryListRes{Total: total, List: rows}, nil
}

func TestTreeLifecycle(t *testing.T) {
	admin := adminSession(t)
	createTreeTables(t)

	create := func(name string, parentID int64, sort int) int64 {
		t.Helper()
		res := admin.do(t, http.MethodPost, "/api/v1/it-categories", map[string]any{
			"name": name, "parentId": parentID, "sort": sort,
		})
		expectCreated(t, res)
		return decodeData[itCategoryCreateRes](t, res).Id
	}

	// Two roots plus a two-level branch; the smaller sort comes first.
	rootB := create("root-b", 0, 1)
	root := create("root", 0, 2)
	child := create("child", root, 1)
	grand := create("grand", child, 1)

	res := admin.do(t, http.MethodGet, "/api/v1/it-categories/tree", nil)
	expect(t, res, http.StatusOK, "OK")
	got := decodeData[itCategoryTreeRes](t, res)
	if len(got.List) != 2 || got.List[0].Id != rootB || got.List[1].Id != root {
		t.Fatalf("roots = %+v, want root-b then root", got.List)
	}
	if len(got.List[1].Children) != 1 || got.List[1].Children[0].Id != child {
		t.Fatalf("children of root = %+v, want child", got.List[1].Children)
	}
	if len(got.List[1].Children[0].Children) != 1 || got.List[1].Children[0].Children[0].Id != grand {
		t.Fatalf("children of child = %+v, want grand", got.List[1].Children[0].Children)
	}

	// A move that would close a loop is rejected and changes nothing.
	res = admin.do(t, http.MethodPut, fmt.Sprintf("/api/v1/it-categories/%d", root), map[string]any{
		"name": "root", "parentId": grand, "sort": 2,
	})
	expect(t, res, http.StatusUnprocessableEntity, "VALIDATION_TREE_CYCLE")
	res = admin.do(t, http.MethodPut, fmt.Sprintf("/api/v1/it-categories/%d", root), map[string]any{
		"name": "root", "parentId": root, "sort": 2,
	})
	expect(t, res, http.StatusUnprocessableEntity, "VALIDATION_TREE_CYCLE")
	if got := dbValue(t, "SELECT parent_id FROM "+itCategoryTable+" WHERE id = ?", root).Int64(); got != 0 {
		t.Fatalf("root parent = %d, want the rejected moves to keep 0", got)
	}

	// A missing parent is a validation error, not a dangling row.
	res = admin.do(t, http.MethodPost, "/api/v1/it-categories", map[string]any{
		"name": "lost", "parentId": 999999, "sort": 0,
	})
	expect(t, res, http.StatusUnprocessableEntity, "REQUEST_VALIDATION_FAILED")

	// A node with children cannot be deleted; the guard does not cascade.
	res = admin.do(t, http.MethodDelete, fmt.Sprintf("/api/v1/it-categories/%d", root), nil)
	expect(t, res, http.StatusConflict, "RBAC_TREE_HAS_CHILDREN")
	if got := dbCount(t, "SELECT COUNT(*) FROM "+itCategoryTable+" WHERE id = ? AND deleted_at = 0", root); got != 1 {
		t.Fatalf("root rows after refused delete = %d, want 1", got)
	}

	// Deleting a leaf works, and moving a node to the root value works.
	res = admin.do(t, http.MethodDelete, fmt.Sprintf("/api/v1/it-categories/%d", grand), nil)
	expect(t, res, http.StatusOK, "OK")
	res = admin.do(t, http.MethodPut, fmt.Sprintf("/api/v1/it-categories/%d", child), map[string]any{
		"name": "child", "parentId": 0, "sort": 1,
	})
	expect(t, res, http.StatusOK, "OK")
	res = admin.do(t, http.MethodGet, "/api/v1/it-categories/tree", nil)
	expect(t, res, http.StatusOK, "OK")
	got = decodeData[itCategoryTreeRes](t, res)
	if len(got.List) != 3 {
		t.Fatalf("roots after moving child = %+v, want root-b, root, child", got.List)
	}

	// The paginated flat list is kept for modules that still need it.
	res = admin.do(t, http.MethodGet, "/api/v1/it-categories?page=1&pageSize=2", nil)
	expect(t, res, http.StatusOK, "OK")
	flat := decodeData[itCategoryListRes](t, res)
	if flat.Total != 3 || len(flat.List) != 2 {
		t.Fatalf("flat list = %+v, want total 3 and page size 2", flat)
	}
}

func createTreeTables(t *testing.T) {
	t.Helper()
	statements := map[string][]string{
		dialectMySQL: {
			`CREATE TABLE it_category (
				id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
				name VARCHAR(64) NOT NULL,
				parent_id BIGINT NOT NULL DEFAULT 0,
				sort INT NOT NULL DEFAULT 0,
				created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
				updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
				deleted_at BIGINT NOT NULL DEFAULT 0
			)`,
		},
		dialectPostgres: {
			`CREATE TABLE it_category (
				id BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
				name VARCHAR(64) NOT NULL,
				parent_id BIGINT NOT NULL DEFAULT 0,
				sort INTEGER NOT NULL DEFAULT 0,
				created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
				updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
				deleted_at BIGINT NOT NULL DEFAULT 0
			)`,
		},
	}
	ctx := context.Background()
	if _, err := g.DB().Exec(ctx, "DROP TABLE IF EXISTS "+itCategoryTable); err != nil {
		t.Fatalf("drop %s: %v", itCategoryTable, err)
	}
	for _, statement := range statements[testDB.dialect] {
		if _, err := g.DB().Exec(ctx, statement); err != nil {
			t.Fatalf("create tree fixture: %v", err)
		}
	}
}

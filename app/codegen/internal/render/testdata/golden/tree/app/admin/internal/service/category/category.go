package category

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/do"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/entity"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/container"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/dberr"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/refdata"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/tree"
)

type View struct {
	Id        int64  `json:"id"`
	Name      string `json:"name"`
	ParentId  int64  `json:"parentId"`
	Sort      int    `json:"sort"`
	Status    int    `json:"status"`
	Children  []View `json:"children,omitempty"`
	CreatedAt string `json:"createdAt"`
}

type ListQuery struct {
	Name     string
	Status   *int
	Page     int
	PageSize int
}

type CreateInput struct {
	Name     string
	ParentId int64
	Sort     int
	Status   int
}

type UpdateInput struct {
	Name     string
	ParentId int64
	Sort     int
	Status   int
}

type Service struct{}

func New() *Service {
	return &Service{}
}

func (s *Service) List(ctx context.Context, query ListQuery) (int, []View, error) {
	query.Page, query.PageSize = refdata.NormalizePage(query.Page, query.PageSize)
	model, err := s.scopedModel(ctx, query)
	if err != nil {
		return 0, nil, err
	}
	total, err := model.Count()
	if err != nil {
		return 0, nil, err
	}
	var rows []entity.SysCategory
	if err = model.Page(query.Page, query.PageSize).
		OrderAsc(dao.SysCategory.Columns().Sort).
		OrderAsc(dao.SysCategory.Columns().Id).
		Scan(&rows); err != nil {
		return 0, nil, err
	}
	views := make([]View, 0, len(rows))
	for _, row := range rows {
		views = append(views, toView(row))
	}
	return total, views, nil
}

// scopedModel builds the query of the module: the caller's filters plus the
// actor's data scope. The list and the export share it, so an export sees
// exactly the rows the list would show.
func (s *Service) scopedModel(ctx context.Context, query ListQuery) (*gdb.Model, error) {
	model := dao.SysCategory.Ctx(ctx)
	if keyword := strings.TrimSpace(query.Name); keyword != "" {
		model = model.Where("name LIKE ?", "%"+keyword+"%")
	}
	if query.Status != nil {
		model = model.Where(dao.SysCategory.Columns().Status, *query.Status)
	}
	return model, nil
}

// Tree reads every row the actor may see, filters it by data scope, then
// assembles the nested result. A node whose parent was filtered out becomes a
// root instead of disappearing.
func (s *Service) Tree(ctx context.Context) ([]View, error) {
	model, err := s.scopedModel(ctx, ListQuery{})
	if err != nil {
		return nil, err
	}
	var rows []entity.SysCategory
	if err := model.
		OrderAsc(dao.SysCategory.Columns().Sort).
		OrderAsc(dao.SysCategory.Columns().Id).
		Scan(&rows); err != nil {
		return nil, err
	}
	views := make([]View, 0, len(rows))
	for _, row := range rows {
		views = append(views, toView(row))
	}
	return tree.Build(views,
		func(view View) int64 { return view.Id },
		func(view View) int64 {
			return int64(view.ParentId)
		},
		func(view *View, children []View) { view.Children = children },
	), nil
}

func (s *Service) Create(ctx context.Context, input CreateInput) (int64, error) {
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" {
		return 0, gerror.NewCode(consts.CodeValidationFailed, "名称不能为空")
	}
	if err := refdata.ValidateStatus(input.Status); err != nil {
		return 0, err
	}
	parentID := int64(input.ParentId)
	if err := tree.CheckParent(ctx, dao.SysCategory.Ctx(ctx),
		dao.SysCategory.Columns().Id, dao.SysCategory.Columns().ParentId, 0, parentID); err != nil {
		return 0, err
	}
	id, err := dao.SysCategory.Ctx(ctx).Data(do.SysCategory{
		Name:     input.Name,
		ParentId: input.ParentId,
		Sort:     input.Sort,
		Status:   input.Status,
	}).InsertAndGetId()
	if err != nil {
		if dberr.IsDuplicateKey(err) {
			return 0, gerror.NewCode(consts.CodeConflict, "记录已存在")
		}
		return 0, err
	}
	if container.Audit != nil {
		container.Audit.RecordFor(ctx, "category", "category.create", id, nil)
	}
	return id, nil
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) error {
	if _, err := s.ensureExists(ctx, id); err != nil {
		return err
	}
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" {
		return gerror.NewCode(consts.CodeValidationFailed, "名称不能为空")
	}
	if err := refdata.ValidateStatus(input.Status); err != nil {
		return err
	}
	parentID := int64(input.ParentId)
	if err := tree.CheckParent(ctx, dao.SysCategory.Ctx(ctx),
		dao.SysCategory.Columns().Id, dao.SysCategory.Columns().ParentId, id, parentID); err != nil {
		return err
	}
	data := do.SysCategory{}
	data.Name = input.Name
	data.ParentId = input.ParentId
	data.Sort = input.Sort
	data.Status = input.Status
	if _, err := dao.SysCategory.Ctx(ctx).
		Where(dao.SysCategory.Columns().Id, id).
		Data(data).Update(); err != nil {
		if dberr.IsDuplicateKey(err) {
			return gerror.NewCode(consts.CodeConflict, "记录已存在")
		}
		return err
	}
	if container.Audit != nil {
		container.Audit.RecordFor(ctx, "category", "category.update", id, nil)
	}
	return nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if _, err := s.ensureExists(ctx, id); err != nil {
		return err
	}
	hasChildren, err := tree.HasChildren(ctx, dao.SysCategory.Ctx(ctx), dao.SysCategory.Columns().ParentId, id)
	if err != nil {
		return err
	}
	if hasChildren {
		return gerror.NewCode(consts.CodeTreeHasChildren, "存在子节点，不能删除")
	}
	_, err = dao.SysCategory.Ctx(ctx).
		Where(dao.SysCategory.Columns().Id, id).
		Delete()
	if err != nil {
		return err
	}
	if container.Audit != nil {
		container.Audit.RecordFor(ctx, "category", "category.delete", id, nil)
	}
	return nil
}

func (s *Service) ensureExists(ctx context.Context, id int64) (*entity.SysCategory, error) {
	var row entity.SysCategory
	if err := dao.SysCategory.Ctx(ctx).
		Where(dao.SysCategory.Columns().Id, id).
		Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if row.Id == 0 {
		return nil, gerror.NewCode(consts.CodeNotFound, "记录不存在")
	}
	return &row, nil
}

func toView(row entity.SysCategory) View {
	return View{
		Id:        row.Id,
		Name:      row.Name,
		ParentId:  row.ParentId,
		Sort:      row.Sort,
		Status:    row.Status,
		CreatedAt: refdata.CreatedAt(row.CreatedAt),
	}
}

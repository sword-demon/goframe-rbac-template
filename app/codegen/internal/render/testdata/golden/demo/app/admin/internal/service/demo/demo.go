package demo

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
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/dberr"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/refdata"
)

type View struct {
	Id        int64  `json:"id"`
	Name      string `json:"name"`
	Status    int    `json:"status"`
	Sort      int    `json:"sort"`
	Remark    string `json:"remark"`
	CreatedAt string `json:"createdAt"`
}

type ListQuery struct {
	Name     string
	Status   *int
	Page     int
	PageSize int
}

type CreateInput struct {
	Name   string
	Status int
	Sort   int
	Remark string
}

type UpdateInput struct {
	Name   string
	Status int
	Sort   int
	Remark string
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
	var rows []entity.SysDemo
	if err = model.Page(query.Page, query.PageSize).
		OrderAsc(dao.SysDemo.Columns().Sort).
		OrderAsc(dao.SysDemo.Columns().Id).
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
	model := dao.SysDemo.Ctx(ctx)
	if keyword := strings.TrimSpace(query.Name); keyword != "" {
		model = model.Where("name LIKE ?", "%"+keyword+"%")
	}
	if query.Status != nil {
		model = model.Where(dao.SysDemo.Columns().Status, *query.Status)
	}
	return model, nil
}

func (s *Service) Create(ctx context.Context, input CreateInput) (int64, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Remark = strings.TrimSpace(input.Remark)
	if input.Name == "" {
		return 0, gerror.NewCode(consts.CodeValidationFailed, "名称不能为空")
	}
	if err := refdata.ValidateStatus(input.Status); err != nil {
		return 0, err
	}
	id, err := dao.SysDemo.Ctx(ctx).Data(do.SysDemo{
		Name:   input.Name,
		Status: input.Status,
		Sort:   input.Sort,
		Remark: input.Remark,
	}).InsertAndGetId()
	if err != nil {
		if dberr.IsDuplicateKey(err) {
			return 0, gerror.NewCode(consts.CodeConflict, "记录已存在")
		}
		return 0, err
	}
	return id, nil
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) error {
	if _, err := s.ensureExists(ctx, id); err != nil {
		return err
	}
	input.Name = strings.TrimSpace(input.Name)
	input.Remark = strings.TrimSpace(input.Remark)
	if input.Name == "" {
		return gerror.NewCode(consts.CodeValidationFailed, "名称不能为空")
	}
	if err := refdata.ValidateStatus(input.Status); err != nil {
		return err
	}
	data := do.SysDemo{}
	data.Name = input.Name
	data.Status = input.Status
	data.Sort = input.Sort
	data.Remark = input.Remark
	if _, err := dao.SysDemo.Ctx(ctx).
		Where(dao.SysDemo.Columns().Id, id).
		Data(data).Update(); err != nil {
		if dberr.IsDuplicateKey(err) {
			return gerror.NewCode(consts.CodeConflict, "记录已存在")
		}
		return err
	}
	return nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if _, err := s.ensureExists(ctx, id); err != nil {
		return err
	}
	_, err := dao.SysDemo.Ctx(ctx).
		Where(dao.SysDemo.Columns().Id, id).
		Delete()
	if err != nil {
		return err
	}
	return nil
}

func (s *Service) ensureExists(ctx context.Context, id int64) (*entity.SysDemo, error) {
	var row entity.SysDemo
	if err := dao.SysDemo.Ctx(ctx).
		Where(dao.SysDemo.Columns().Id, id).
		Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if row.Id == 0 {
		return nil, gerror.NewCode(consts.CodeNotFound, "记录不存在")
	}
	return &row, nil
}

func toView(row entity.SysDemo) View {
	return View{
		Id:        row.Id,
		Name:      row.Name,
		Status:    row.Status,
		Sort:      row.Sort,
		Remark:    row.Remark,
		CreatedAt: refdata.CreatedAt(row.CreatedAt),
	}
}

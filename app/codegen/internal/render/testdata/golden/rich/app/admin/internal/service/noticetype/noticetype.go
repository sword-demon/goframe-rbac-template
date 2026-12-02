package noticetype

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/do"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/entity"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/authz"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/container"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/dberr"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/mask"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/refdata"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/scope"
)

type View struct {
	Id          int64  `json:"id"`
	Name        string `json:"name"`
	Code        string `json:"code"`
	Phone       string `json:"phone"`
	Level       string `json:"level"`
	Status      int    `json:"status"`
	PublishedAt string `json:"publishedAt"`
	CreatedAt   string `json:"createdAt"`
}

type ListQuery struct {
	Name             string
	Code             string
	Level            *string
	Status           *int
	PublishedAtStart *time.Time
	PublishedAtEnd   *time.Time
	Page             int
	PageSize         int
}

type CreateInput struct {
	Name   string
	Code   string
	Phone  string
	Level  string
	Status int
}

type UpdateInput struct {
	Name   string
	Code   string
	Phone  string
	Level  string
	Status int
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
	var rows []entity.SysNoticeType
	if err = model.Page(query.Page, query.PageSize).
		OrderAsc(dao.SysNoticeType.Columns().Id).
		Scan(&rows); err != nil {
		return 0, nil, err
	}
	unmask := canUnmask(ctx)
	views := make([]View, 0, len(rows))
	for _, row := range rows {
		views = append(views, toView(row, unmask))
	}
	if unmask && len(views) > 0 {
		s.recordSensitiveView(ctx, "list", len(views))
	}
	return total, views, nil
}

// scopedModel builds the query of the module: the caller's filters plus the
// actor's data scope. The list and the export share it, so an export sees
// exactly the rows the list would show.
func (s *Service) scopedModel(ctx context.Context, query ListQuery) (*gdb.Model, error) {
	model := dao.SysNoticeType.Ctx(ctx)
	if keyword := strings.TrimSpace(query.Name); keyword != "" {
		model = model.Where("name LIKE ?", "%"+keyword+"%")
	}
	if keyword := strings.TrimSpace(query.Code); keyword != "" {
		model = model.Where("code LIKE ?", "%"+keyword+"%")
	}
	if query.Level != nil {
		model = model.Where(dao.SysNoticeType.Columns().Level, *query.Level)
	}
	if query.Status != nil {
		model = model.Where(dao.SysNoticeType.Columns().Status, *query.Status)
	}
	if query.PublishedAtStart != nil {
		model = model.WhereGTE(dao.SysNoticeType.Columns().PublishedAt, *query.PublishedAtStart)
	}
	if query.PublishedAtEnd != nil {
		model = model.WhereLTE(dao.SysNoticeType.Columns().PublishedAt, *query.PublishedAtEnd)
	}
	if container.Scope != nil {
		scoped, err := container.Scope.Apply(ctx, model, scope.Resource("notice_type"))
		if err != nil {
			return nil, err
		}
		model = scoped
	}
	return model, nil
}

func (s *Service) Create(ctx context.Context, input CreateInput) (int64, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Code = strings.TrimSpace(input.Code)
	input.Phone = strings.TrimSpace(input.Phone)
	input.Level = strings.TrimSpace(input.Level)
	if input.Code == "" {
		return 0, gerror.NewCode(consts.CodeValidationFailed, "编码不能为空")
	}
	if err := refdata.ValidateStatus(input.Status); err != nil {
		return 0, err
	}
	id, err := dao.SysNoticeType.Ctx(ctx).Data(do.SysNoticeType{
		Name:   input.Name,
		Code:   input.Code,
		Phone:  input.Phone,
		Level:  input.Level,
		Status: input.Status,
	}).InsertAndGetId()
	if err != nil {
		if dberr.IsDuplicateKey(err) {
			return 0, gerror.NewCode(consts.CodeConflict, "记录已存在")
		}
		return 0, err
	}
	if container.Audit != nil {
		container.Audit.RecordFor(ctx, "notice_type", "notice_type.create", id, nil)
	}
	return id, nil
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) error {
	if _, err := s.ensureExists(ctx, id); err != nil {
		return err
	}
	input.Name = strings.TrimSpace(input.Name)
	input.Code = strings.TrimSpace(input.Code)
	input.Phone = strings.TrimSpace(input.Phone)
	input.Level = strings.TrimSpace(input.Level)
	if input.Code == "" {
		return gerror.NewCode(consts.CodeValidationFailed, "编码不能为空")
	}
	if err := refdata.ValidateStatus(input.Status); err != nil {
		return err
	}
	data := do.SysNoticeType{}
	data.Name = input.Name
	data.Code = input.Code
	// A masked field arrives empty when the caller cannot see the plaintext;
	// leaving it unset preserves the stored value.
	if input.Phone != "" {
		data.Phone = input.Phone
	}
	data.Level = input.Level
	data.Status = input.Status
	if _, err := dao.SysNoticeType.Ctx(ctx).
		Where(dao.SysNoticeType.Columns().Id, id).
		Data(data).Update(); err != nil {
		if dberr.IsDuplicateKey(err) {
			return gerror.NewCode(consts.CodeConflict, "记录已存在")
		}
		return err
	}
	if container.Audit != nil {
		container.Audit.RecordFor(ctx, "notice_type", "notice_type.update", id, nil)
	}
	return nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if _, err := s.ensureExists(ctx, id); err != nil {
		return err
	}
	_, err := dao.SysNoticeType.Ctx(ctx).
		Where(dao.SysNoticeType.Columns().Id, id).
		Delete()
	if err != nil {
		return err
	}
	if container.Audit != nil {
		container.Audit.RecordFor(ctx, "notice_type", "notice_type.delete", id, nil)
	}
	return nil
}

func (s *Service) ensureExists(ctx context.Context, id int64) (*entity.SysNoticeType, error) {
	var row entity.SysNoticeType
	if err := dao.SysNoticeType.Ctx(ctx).
		Where(dao.SysNoticeType.Columns().Id, id).
		Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if row.Id == 0 {
		return nil, gerror.NewCode(consts.CodeNotFound, "记录不存在")
	}
	return &row, nil
}

func canUnmask(ctx context.Context) bool {
	allowed, err := authz.Can(ctx, "sensitive:view")
	return err == nil && allowed
}

func (s *Service) recordSensitiveView(ctx context.Context, view string, count int) {
	if container.Audit == nil {
		return
	}
	container.Audit.RecordFor(ctx, "notice_type", "notice_type.sensitive.view", 0, map[string]any{
		"scope": view,
		"count": count,
	})
}

func toView(row entity.SysNoticeType, unmask bool) View {
	Phone := row.Phone
	if !unmask {
		Phone = mask.Phone(Phone)
	}
	return View{
		Id:          row.Id,
		Name:        row.Name,
		Code:        row.Code,
		Phone:       Phone,
		Level:       row.Level,
		Status:      row.Status,
		PublishedAt: refdata.CreatedAt(row.PublishedAt),
		CreatedAt:   refdata.CreatedAt(row.CreatedAt),
	}
}

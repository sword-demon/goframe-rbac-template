package contact

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/do"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/entity"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/authz"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/container"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/dberr"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/mask"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/refdata"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/reqctx"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/scope"
)

type View struct {
	Id          int64  `json:"id"`
	Name        string `json:"name"`
	Code        string `json:"code"`
	Phone       string `json:"phone"`
	Level       string `json:"level"`
	Status      int    `json:"status"`
	Sort        int    `json:"sort"`
	DeptId      int64  `json:"deptId"`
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
	Name        string
	Code        string
	Phone       string
	Level       string
	Status      int
	Sort        int
	DeptId      int64
	PublishedAt string
}

type UpdateInput struct {
	Name        string
	Code        string
	Phone       string
	Level       string
	Status      int
	Sort        int
	DeptId      int64
	PublishedAt string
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
	var rows []entity.SysContact
	if err = model.Page(query.Page, query.PageSize).
		OrderAsc(dao.SysContact.Columns().Sort).
		OrderAsc(dao.SysContact.Columns().Id).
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
	model := dao.SysContact.Ctx(ctx)
	if keyword := strings.TrimSpace(query.Name); keyword != "" {
		model = model.Where("name LIKE ?", "%"+keyword+"%")
	}
	if keyword := strings.TrimSpace(query.Code); keyword != "" {
		model = model.Where("code LIKE ?", "%"+keyword+"%")
	}
	if query.Level != nil {
		model = model.Where(dao.SysContact.Columns().Level, *query.Level)
	}
	if query.Status != nil {
		model = model.Where(dao.SysContact.Columns().Status, *query.Status)
	}
	if query.PublishedAtStart != nil {
		model = model.WhereGTE(dao.SysContact.Columns().PublishedAt, *query.PublishedAtStart)
	}
	if query.PublishedAtEnd != nil {
		model = model.WhereLTE(dao.SysContact.Columns().PublishedAt, *query.PublishedAtEnd)
	}
	if container.Scope != nil {
		scoped, err := container.Scope.Apply(ctx, model, scope.Resource("contact"))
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
	if input.Name == "" {
		return 0, gerror.NewCode(consts.CodeValidationFailed, "名称不能为空")
	}
	if input.Code == "" {
		return 0, gerror.NewCode(consts.CodeValidationFailed, "编码不能为空")
	}
	if err := refdata.ValidateStatus(input.Status); err != nil {
		return 0, err
	}
	// The API carries a timestamp as text; the ORM column is a time value.
	var PublishedAtValue *gtime.Time
	if input.PublishedAt != "" {
		parsed, err := gtime.StrToTime(input.PublishedAt)
		if err != nil {
			return 0, gerror.NewCode(consts.CodeValidationFailed, "published_at格式不正确")
		}
		PublishedAtValue = parsed
	}
	actor, ok := reqctx.UserFrom(ctx)
	if !ok {
		return 0, gerror.NewCode(consts.CodeForbidden, "登录状态无效")
	}
	if container.Scope == nil {
		return 0, gerror.NewCode(consts.CodeInternalError, "数据权限未初始化")
	}
	allowed, err := container.Scope.AllowsDept(ctx, input.DeptId)
	if err != nil {
		return 0, err
	}
	if !allowed {
		return 0, gerror.NewCode(consts.CodeForbidden, "部门超出数据权限范围")
	}
	id, err := dao.SysContact.Ctx(ctx).Data(do.SysContact{
		Name:        input.Name,
		Code:        input.Code,
		Phone:       input.Phone,
		Level:       input.Level,
		Status:      input.Status,
		Sort:        input.Sort,
		DeptId:      input.DeptId,
		PublishedAt: PublishedAtValue,
		CreatedBy:   actor.ID,
	}).InsertAndGetId()
	if err != nil {
		if dberr.IsDuplicateKey(err) {
			return 0, gerror.NewCode(consts.CodeConflict, "记录已存在")
		}
		return 0, err
	}
	if container.Audit != nil {
		container.Audit.RecordFor(ctx, "contact", "contact.create", id, nil)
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
	if input.Name == "" {
		return gerror.NewCode(consts.CodeValidationFailed, "名称不能为空")
	}
	if input.Code == "" {
		return gerror.NewCode(consts.CodeValidationFailed, "编码不能为空")
	}
	if err := refdata.ValidateStatus(input.Status); err != nil {
		return err
	}
	// The API carries a timestamp as text; the ORM column is a time value.
	// An empty value leaves the stored timestamp untouched.
	var PublishedAtValue *gtime.Time
	if input.PublishedAt != "" {
		parsed, err := gtime.StrToTime(input.PublishedAt)
		if err != nil {
			return gerror.NewCode(consts.CodeValidationFailed, "published_at格式不正确")
		}
		PublishedAtValue = parsed
	}
	data := do.SysContact{}
	data.Name = input.Name
	data.Code = input.Code
	// A masked field arrives empty when the caller cannot see the plaintext;
	// leaving it unset preserves the stored value.
	if input.Phone != "" {
		data.Phone = input.Phone
	}
	data.Level = input.Level
	data.Status = input.Status
	data.Sort = input.Sort
	data.PublishedAt = PublishedAtValue
	if _, err := dao.SysContact.Ctx(ctx).
		Where(dao.SysContact.Columns().Id, id).
		Data(data).Update(); err != nil {
		if dberr.IsDuplicateKey(err) {
			return gerror.NewCode(consts.CodeConflict, "记录已存在")
		}
		return err
	}
	if container.Audit != nil {
		container.Audit.RecordFor(ctx, "contact", "contact.update", id, nil)
	}
	return nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if _, err := s.ensureExists(ctx, id); err != nil {
		return err
	}
	_, err := dao.SysContact.Ctx(ctx).
		Where(dao.SysContact.Columns().Id, id).
		Delete()
	if err != nil {
		return err
	}
	if container.Audit != nil {
		container.Audit.RecordFor(ctx, "contact", "contact.delete", id, nil)
	}
	return nil
}

func (s *Service) ensureExists(ctx context.Context, id int64) (*entity.SysContact, error) {
	var row entity.SysContact
	if err := dao.SysContact.Ctx(ctx).
		Where(dao.SysContact.Columns().Id, id).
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
	container.Audit.RecordFor(ctx, "contact", "contact.sensitive.view", 0, map[string]any{
		"scope": view,
		"count": count,
	})
}

func toView(row entity.SysContact, unmask bool) View {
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
		Sort:        row.Sort,
		DeptId:      row.DeptId,
		PublishedAt: refdata.CreatedAt(row.PublishedAt),
		CreatedAt:   refdata.CreatedAt(row.CreatedAt),
	}
}

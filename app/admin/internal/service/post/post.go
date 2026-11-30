package post

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/do"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/entity"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/audit"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/dberr"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/reqctx"
)

type View struct {
	Id        int64  `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Sort      int    `json:"sort"`
	Status    int    `json:"status"`
	Remark    string `json:"remark"`
	CreatedAt string `json:"createdAt"`
}

type Option struct {
	Id   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type ListQuery struct {
	Keyword  string
	Status   *int
	Page     int
	PageSize int
}

type CreateInput struct {
	Code   string
	Name   string
	Sort   int
	Status int
	Remark string
}

type UpdateInput struct {
	Name   string
	Sort   int
	Status int
	Remark string
}

type Service struct {
	audit *audit.Service
}

func New(auditService *audit.Service) *Service {
	return &Service{audit: auditService}
}

func (s *Service) List(ctx context.Context, query ListQuery) (int, []View, error) {
	query.Page, query.PageSize = normalizePage(query.Page, query.PageSize)
	model := dao.SysPost.Ctx(ctx)
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		model = model.Where("(code LIKE ? OR name LIKE ?)", like, like)
	}
	if query.Status != nil {
		model = model.Where(dao.SysPost.Columns().Status, *query.Status)
	}
	total, err := model.Count()
	if err != nil {
		return 0, nil, err
	}
	var rows []entity.SysPost
	if err = model.Page(query.Page, query.PageSize).
		OrderAsc(dao.SysPost.Columns().Sort).
		OrderAsc(dao.SysPost.Columns().Id).
		Scan(&rows); err != nil {
		return 0, nil, err
	}
	views := make([]View, 0, len(rows))
	for _, row := range rows {
		views = append(views, toView(row))
	}
	return total, views, nil
}

func (s *Service) Create(ctx context.Context, input CreateInput) (int64, error) {
	input.Code = strings.TrimSpace(input.Code)
	input.Name = strings.TrimSpace(input.Name)
	if input.Code == "" || input.Name == "" {
		return 0, gerror.NewCode(consts.CodeValidationFailed, "岗位编码和名称不能为空")
	}
	if err := validateStatus(input.Status); err != nil {
		return 0, err
	}
	count, err := dao.SysPost.Ctx(ctx).Where(dao.SysPost.Columns().Code, input.Code).Count()
	if err != nil {
		return 0, err
	}
	if count > 0 {
		return 0, gerror.NewCode(consts.CodeConflict, "岗位编码已存在")
	}
	id, err := dao.SysPost.Ctx(ctx).Data(do.SysPost{
		Code: input.Code, Name: input.Name, Sort: input.Sort, Status: input.Status, Remark: input.Remark,
	}).InsertAndGetId()
	if err != nil {
		if dberr.IsDuplicateKey(err) {
			return 0, gerror.NewCode(consts.CodeConflict, "岗位编码已存在")
		}
		return 0, err
	}
	s.record(ctx, "post.create", id, map[string]any{"code": input.Code})
	return id, nil
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) error {
	if _, err := s.ensureExists(ctx, id); err != nil {
		return err
	}
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" {
		return gerror.NewCode(consts.CodeValidationFailed, "岗位名称不能为空")
	}
	if err := validateStatus(input.Status); err != nil {
		return err
	}
	if _, err := dao.SysPost.Ctx(ctx).Where(dao.SysPost.Columns().Id, id).Data(do.SysPost{
		Name: input.Name, Sort: input.Sort, Status: input.Status, Remark: input.Remark,
	}).Update(); err != nil {
		return err
	}
	s.record(ctx, "post.update", id, nil)
	return nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if _, err := s.ensureExists(ctx, id); err != nil {
		return err
	}
	var links []entity.SysUserPost
	if err := dao.SysUserPost.Ctx(ctx).Where(dao.SysUserPost.Columns().PostId, id).Scan(&links); err != nil {
		return err
	}
	if len(links) > 0 {
		userIDs := make([]int64, 0, len(links))
		for _, link := range links {
			userIDs = append(userIDs, link.UserId)
		}
		users, err := dao.SysUser.Ctx(ctx).WhereIn(dao.SysUser.Columns().Id, userIDs).Count()
		if err != nil {
			return err
		}
		if users > 0 {
			return gerror.NewCode(consts.CodePostInUse)
		}
	}
	if _, err := dao.SysPost.Ctx(ctx).Where(dao.SysPost.Columns().Id, id).Delete(); err != nil {
		return err
	}
	s.record(ctx, "post.delete", id, nil)
	return nil
}

func (s *Service) Options(ctx context.Context) ([]Option, error) {
	var rows []entity.SysPost
	if err := dao.SysPost.Ctx(ctx).
		Where(dao.SysPost.Columns().Status, 1).
		OrderAsc(dao.SysPost.Columns().Sort).
		OrderAsc(dao.SysPost.Columns().Id).
		Scan(&rows); err != nil {
		return nil, err
	}
	options := make([]Option, 0, len(rows))
	for _, row := range rows {
		options = append(options, Option{Id: row.Id, Code: row.Code, Name: row.Name})
	}
	return options, nil
}

func (s *Service) ensureExists(ctx context.Context, id int64) (*entity.SysPost, error) {
	var row entity.SysPost
	if err := dao.SysPost.Ctx(ctx).Where(dao.SysPost.Columns().Id, id).Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if row.Id == 0 {
		return nil, gerror.NewCode(consts.CodeNotFound, "岗位不存在")
	}
	return &row, nil
}

func (s *Service) record(ctx context.Context, action string, id int64, detail any) {
	actor, _ := reqctx.UserFrom(ctx)
	if actor == nil || s.audit == nil {
		return
	}
	_ = s.audit.Record(ctx, audit.Event{
		ActorID:       actor.ID,
		ActorUsername: actor.Username,
		Action:        action,
		Resource:      "post",
		ResourceID:    strconv.FormatInt(id, 10),
		Result:        "success",
		Detail:        detail,
	})
}

func toView(row entity.SysPost) View {
	createdAt := ""
	if row.CreatedAt != nil {
		createdAt = row.CreatedAt.String()
	}
	return View{
		Id: row.Id, Code: row.Code, Name: row.Name, Sort: row.Sort,
		Status: row.Status, Remark: row.Remark, CreatedAt: createdAt,
	}
}

func normalizePage(page, pageSize int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return page, pageSize
}

func validateStatus(status int) error {
	if status != 0 && status != 1 {
		return gerror.NewCode(consts.CodeValidationFailed, "非法状态")
	}
	return nil
}

package generated

import (
	"context"

	v1 "github.com/sword-demon/goframe-rbac-template/app/admin/api/noticetype/v1"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/middleware/response"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/query"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/authz"
	svc "github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/noticetype"
)

type NoticeTypeController struct {
	service *svc.Service
}

func NewNoticeTypeV1() *NoticeTypeController {
	return &NoticeTypeController{service: svc.New()}
}

func init() {
	Register(NewNoticeTypeV1())
}

func (c *NoticeTypeController) List(ctx context.Context, req *v1.ListReq) (*v1.ListRes, error) {
	if err := authz.Require(ctx, "notice_type:list"); err != nil {
		return nil, err
	}
	PublishedAtStart, err := query.Time(req.PublishedAtStart)
	if err != nil {
		return nil, err
	}
	PublishedAtEnd, err := query.Time(req.PublishedAtEnd)
	if err != nil {
		return nil, err
	}
	total, list, err := c.service.List(ctx, svc.ListQuery{
		Name:             req.Name,
		Code:             req.Code,
		Level:            req.Level,
		Status:           req.Status,
		PublishedAtStart: PublishedAtStart,
		PublishedAtEnd:   PublishedAtEnd,
		Page:             req.Page,
		PageSize:         req.PageSize,
	})
	if err != nil {
		return nil, err
	}
	items := make([]v1.Item, 0, len(list))
	for _, item := range list {
		items = append(items, toNoticeTypeItem(item))
	}
	return &v1.ListRes{Total: total, List: items}, nil
}

func (c *NoticeTypeController) Create(ctx context.Context, req *v1.CreateReq) (*v1.CreateRes, error) {
	if err := authz.Require(ctx, "notice_type:create"); err != nil {
		return nil, err
	}
	id, err := c.service.Create(ctx, svc.CreateInput{
		Name:   req.Name,
		Code:   req.Code,
		Phone:  req.Phone,
		Level:  req.Level,
		Status: req.Status,
	})
	if err != nil {
		return nil, err
	}
	response.SetCreated(ctx)
	return &v1.CreateRes{Id: id}, nil
}

func (c *NoticeTypeController) Update(ctx context.Context, req *v1.UpdateReq) (*v1.UpdateRes, error) {
	if err := authz.Require(ctx, "notice_type:update"); err != nil {
		return nil, err
	}
	if err := c.service.Update(ctx, req.Id, svc.UpdateInput{
		Name:   req.Name,
		Code:   req.Code,
		Phone:  req.Phone,
		Level:  req.Level,
		Status: req.Status,
	}); err != nil {
		return nil, err
	}
	return &v1.UpdateRes{}, nil
}

func (c *NoticeTypeController) Delete(ctx context.Context, req *v1.DeleteReq) (*v1.DeleteRes, error) {
	if err := authz.Require(ctx, "notice_type:delete"); err != nil {
		return nil, err
	}
	if err := c.service.Delete(ctx, req.Id); err != nil {
		return nil, err
	}
	return &v1.DeleteRes{}, nil
}

func toNoticeTypeItem(item svc.View) v1.Item {
	return v1.Item{
		Id:          item.Id,
		Name:        item.Name,
		Code:        item.Code,
		Phone:       item.Phone,
		Level:       item.Level,
		Status:      item.Status,
		PublishedAt: item.PublishedAt,
		CreatedAt:   item.CreatedAt,
	}
}

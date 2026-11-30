package rank

import (
	"context"

	v1 "github.com/sword-demon/goframe-rbac-template/app/admin/api/rank/v1"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/middleware/response"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/authz"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/container"
	rankService "github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/rank"
)

type ControllerV1 struct{}

func NewV1() *ControllerV1 {
	return &ControllerV1{}
}

func (c *ControllerV1) List(ctx context.Context, req *v1.ListReq) (*v1.ListRes, error) {
	if err := authz.Require(ctx, "rank:list"); err != nil {
		return nil, err
	}
	total, list, err := container.Rank.List(ctx, rankService.ListQuery{
		Keyword: req.Keyword, Status: req.Status, Page: req.Page, PageSize: req.PageSize,
	})
	if err != nil {
		return nil, err
	}
	items := make([]v1.Item, 0, len(list))
	for _, item := range list {
		items = append(items, toItem(item))
	}
	return &v1.ListRes{Total: total, List: items}, nil
}

func (c *ControllerV1) Create(ctx context.Context, req *v1.CreateReq) (*v1.CreateRes, error) {
	if err := authz.Require(ctx, "rank:create"); err != nil {
		return nil, err
	}
	id, err := container.Rank.Create(ctx, rankService.CreateInput{
		Code: req.Code, Name: req.Name, Sort: req.Sort, Status: req.Status, Remark: req.Remark,
	})
	if err != nil {
		return nil, err
	}
	response.SetCreated(ctx)
	return &v1.CreateRes{Id: id}, nil
}

func (c *ControllerV1) Update(ctx context.Context, req *v1.UpdateReq) (*v1.UpdateRes, error) {
	if err := authz.Require(ctx, "rank:update"); err != nil {
		return nil, err
	}
	if err := container.Rank.Update(ctx, req.Id, rankService.UpdateInput{
		Name: req.Name, Sort: req.Sort, Status: req.Status, Remark: req.Remark,
	}); err != nil {
		return nil, err
	}
	return &v1.UpdateRes{}, nil
}

func (c *ControllerV1) Delete(ctx context.Context, req *v1.DeleteReq) (*v1.DeleteRes, error) {
	if err := authz.Require(ctx, "rank:delete"); err != nil {
		return nil, err
	}
	if err := container.Rank.Delete(ctx, req.Id); err != nil {
		return nil, err
	}
	return &v1.DeleteRes{}, nil
}

func (c *ControllerV1) Options(ctx context.Context, req *v1.OptionsReq) (*v1.OptionsRes, error) {
	list, err := container.Rank.Options(ctx)
	if err != nil {
		return nil, err
	}
	options := make([]v1.Option, 0, len(list))
	for _, item := range list {
		options = append(options, v1.Option{Id: item.Id, Code: item.Code, Name: item.Name})
	}
	return &v1.OptionsRes{List: options}, nil
}

func toItem(item rankService.View) v1.Item {
	return v1.Item{
		Id: item.Id, Code: item.Code, Name: item.Name, Sort: item.Sort,
		Status: item.Status, Remark: item.Remark, CreatedAt: item.CreatedAt,
	}
}

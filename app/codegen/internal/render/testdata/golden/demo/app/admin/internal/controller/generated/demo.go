package generated

import (
	"context"

	v1 "github.com/sword-demon/goframe-rbac-template/app/admin/api/demo/v1"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/middleware/response"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/authz"
	svc "github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/demo"
)

type DemoController struct {
	service *svc.Service
}

func NewDemoV1() *DemoController {
	return &DemoController{service: svc.New()}
}

func init() {
	Register(NewDemoV1())
}

func (c *DemoController) List(ctx context.Context, req *v1.ListReq) (*v1.ListRes, error) {
	if err := authz.Require(ctx, "demo:list"); err != nil {
		return nil, err
	}
	total, list, err := c.service.List(ctx, svc.ListQuery{
		Name:     req.Name,
		Status:   req.Status,
		Page:     req.Page,
		PageSize: req.PageSize,
	})
	if err != nil {
		return nil, err
	}
	items := make([]v1.Item, 0, len(list))
	for _, item := range list {
		items = append(items, toDemoItem(item))
	}
	return &v1.ListRes{Total: total, List: items}, nil
}

func (c *DemoController) Create(ctx context.Context, req *v1.CreateReq) (*v1.CreateRes, error) {
	if err := authz.Require(ctx, "demo:create"); err != nil {
		return nil, err
	}
	id, err := c.service.Create(ctx, svc.CreateInput{
		Name:   req.Name,
		Status: req.Status,
		Sort:   req.Sort,
		Remark: req.Remark,
	})
	if err != nil {
		return nil, err
	}
	response.SetCreated(ctx)
	return &v1.CreateRes{Id: id}, nil
}

func (c *DemoController) Update(ctx context.Context, req *v1.UpdateReq) (*v1.UpdateRes, error) {
	if err := authz.Require(ctx, "demo:update"); err != nil {
		return nil, err
	}
	if err := c.service.Update(ctx, req.Id, svc.UpdateInput{
		Name:   req.Name,
		Status: req.Status,
		Sort:   req.Sort,
		Remark: req.Remark,
	}); err != nil {
		return nil, err
	}
	return &v1.UpdateRes{}, nil
}

func (c *DemoController) Delete(ctx context.Context, req *v1.DeleteReq) (*v1.DeleteRes, error) {
	if err := authz.Require(ctx, "demo:delete"); err != nil {
		return nil, err
	}
	if err := c.service.Delete(ctx, req.Id); err != nil {
		return nil, err
	}
	return &v1.DeleteRes{}, nil
}

func toDemoItem(item svc.View) v1.Item {
	return v1.Item{
		Id:        item.Id,
		Name:      item.Name,
		Status:    item.Status,
		Sort:      item.Sort,
		Remark:    item.Remark,
		CreatedAt: item.CreatedAt,
	}
}

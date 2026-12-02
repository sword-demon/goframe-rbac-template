package generated

import (
	"context"

	v1 "github.com/sword-demon/goframe-rbac-template/app/admin/api/category/v1"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/middleware/response"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/authz"
	svc "github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/category"
)

type CategoryController struct {
	service *svc.Service
}

func NewCategoryV1() *CategoryController {
	return &CategoryController{service: svc.New()}
}

func init() {
	Register(NewCategoryV1())
}

func (c *CategoryController) List(ctx context.Context, req *v1.ListReq) (*v1.ListRes, error) {
	if err := authz.Require(ctx, "category:list"); err != nil {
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
		items = append(items, toCategoryItem(item))
	}
	return &v1.ListRes{Total: total, List: items}, nil
}

func (c *CategoryController) Tree(ctx context.Context, _ *v1.TreeReq) (*v1.TreeRes, error) {
	if err := authz.Require(ctx, "category:list"); err != nil {
		return nil, err
	}
	list, err := c.service.Tree(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]v1.Item, 0, len(list))
	for _, item := range list {
		items = append(items, toCategoryItem(item))
	}
	return &v1.TreeRes{List: items}, nil
}

func (c *CategoryController) Create(ctx context.Context, req *v1.CreateReq) (*v1.CreateRes, error) {
	if err := authz.Require(ctx, "category:create"); err != nil {
		return nil, err
	}
	id, err := c.service.Create(ctx, svc.CreateInput{
		Name:     req.Name,
		ParentId: req.ParentId,
		Sort:     req.Sort,
		Status:   req.Status,
	})
	if err != nil {
		return nil, err
	}
	response.SetCreated(ctx)
	return &v1.CreateRes{Id: id}, nil
}

func (c *CategoryController) Update(ctx context.Context, req *v1.UpdateReq) (*v1.UpdateRes, error) {
	if err := authz.Require(ctx, "category:update"); err != nil {
		return nil, err
	}
	if err := c.service.Update(ctx, req.Id, svc.UpdateInput{
		Name:     req.Name,
		ParentId: req.ParentId,
		Sort:     req.Sort,
		Status:   req.Status,
	}); err != nil {
		return nil, err
	}
	return &v1.UpdateRes{}, nil
}

func (c *CategoryController) Delete(ctx context.Context, req *v1.DeleteReq) (*v1.DeleteRes, error) {
	if err := authz.Require(ctx, "category:delete"); err != nil {
		return nil, err
	}
	if err := c.service.Delete(ctx, req.Id); err != nil {
		return nil, err
	}
	return &v1.DeleteRes{}, nil
}

func toCategoryItem(item svc.View) v1.Item {
	result := v1.Item{
		Id:        item.Id,
		Name:      item.Name,
		ParentId:  item.ParentId,
		Sort:      item.Sort,
		Status:    item.Status,
		CreatedAt: item.CreatedAt,
	}
	if len(item.Children) > 0 {
		result.Children = make([]v1.Item, 0, len(item.Children))
		for _, child := range item.Children {
			result.Children = append(result.Children, toCategoryItem(child))
		}
	}
	return result
}

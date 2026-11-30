package dict

import (
	"context"

	v1 "github.com/sword-demon/goframe-rbac-template/app/admin/api/dict/v1"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/middleware/response"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/authz"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/container"
	dictService "github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/dict"
)

type ControllerV1 struct{}

func NewV1() *ControllerV1 {
	return &ControllerV1{}
}

func (c *ControllerV1) List(ctx context.Context, req *v1.ListReq) (*v1.ListRes, error) {
	if err := authz.Require(ctx, "dict:list"); err != nil {
		return nil, err
	}
	total, list, err := container.Dict.ListTypes(ctx, dictService.ListQuery{
		Keyword: req.Keyword, Status: req.Status, Page: req.Page, PageSize: req.PageSize,
	})
	if err != nil {
		return nil, err
	}
	items := make([]v1.TypeItem, 0, len(list))
	for _, item := range list {
		items = append(items, toTypeItem(item))
	}
	return &v1.ListRes{Total: total, List: items}, nil
}

func (c *ControllerV1) Create(ctx context.Context, req *v1.CreateReq) (*v1.CreateRes, error) {
	if err := authz.Require(ctx, "dict:create"); err != nil {
		return nil, err
	}
	id, err := container.Dict.CreateType(ctx, dictService.CreateTypeInput{
		Code: req.Code, Name: req.Name, Status: req.Status, Remark: req.Remark,
	})
	if err != nil {
		return nil, err
	}
	response.SetCreated(ctx)
	return &v1.CreateRes{Id: id}, nil
}

func (c *ControllerV1) Update(ctx context.Context, req *v1.UpdateReq) (*v1.UpdateRes, error) {
	if err := authz.Require(ctx, "dict:update"); err != nil {
		return nil, err
	}
	if err := container.Dict.UpdateType(ctx, req.Id, dictService.UpdateTypeInput{
		Name: req.Name, Status: req.Status, Remark: req.Remark,
	}); err != nil {
		return nil, err
	}
	return &v1.UpdateRes{}, nil
}

func (c *ControllerV1) Delete(ctx context.Context, req *v1.DeleteReq) (*v1.DeleteRes, error) {
	if err := authz.Require(ctx, "dict:delete"); err != nil {
		return nil, err
	}
	if err := container.Dict.DeleteType(ctx, req.Id); err != nil {
		return nil, err
	}
	return &v1.DeleteRes{}, nil
}

func (c *ControllerV1) Lookup(ctx context.Context, req *v1.LookupReq) (*v1.LookupRes, error) {
	lookup, err := container.Dict.Lookup(ctx, req.Code)
	if err != nil {
		return nil, err
	}
	items := make([]v1.Item, 0, len(lookup.Items))
	for _, item := range lookup.Items {
		items = append(items, toItem(item))
	}
	return &v1.LookupRes{Type: toTypeItem(lookup.Type), Items: items}, nil
}

func (c *ControllerV1) Items(ctx context.Context, req *v1.ItemsReq) (*v1.ItemsRes, error) {
	if err := authz.Require(ctx, "dict:list"); err != nil {
		return nil, err
	}
	list, err := container.Dict.ListItems(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	items := make([]v1.Item, 0, len(list))
	for _, item := range list {
		items = append(items, toItem(item))
	}
	return &v1.ItemsRes{List: items}, nil
}

func (c *ControllerV1) CreateItem(ctx context.Context, req *v1.CreateItemReq) (*v1.CreateItemRes, error) {
	if err := authz.Require(ctx, "dict:create"); err != nil {
		return nil, err
	}
	id, err := container.Dict.CreateItem(ctx, req.Id, dictService.CreateItemInput{
		Label: req.Label, Value: req.Value, Sort: req.Sort, TagColor: req.TagColor,
		IsDefault: req.IsDefault, Status: req.Status, Remark: req.Remark,
	})
	if err != nil {
		return nil, err
	}
	response.SetCreated(ctx)
	return &v1.CreateItemRes{Id: id}, nil
}

func (c *ControllerV1) UpdateItem(ctx context.Context, req *v1.UpdateItemReq) (*v1.UpdateItemRes, error) {
	if err := authz.Require(ctx, "dict:update"); err != nil {
		return nil, err
	}
	if err := container.Dict.UpdateItem(ctx, req.Id, dictService.UpdateItemInput{
		Label: req.Label, Sort: req.Sort, TagColor: req.TagColor,
		IsDefault: req.IsDefault, Status: req.Status, Remark: req.Remark,
	}); err != nil {
		return nil, err
	}
	return &v1.UpdateItemRes{}, nil
}

func (c *ControllerV1) DeleteItem(ctx context.Context, req *v1.DeleteItemReq) (*v1.DeleteItemRes, error) {
	if err := authz.Require(ctx, "dict:delete"); err != nil {
		return nil, err
	}
	if err := container.Dict.DeleteItem(ctx, req.Id); err != nil {
		return nil, err
	}
	return &v1.DeleteItemRes{}, nil
}

func toTypeItem(item dictService.TypeView) v1.TypeItem {
	return v1.TypeItem{
		Id: item.Id, Code: item.Code, Name: item.Name, Status: item.Status,
		Remark: item.Remark, CreatedAt: item.CreatedAt,
	}
}

func toItem(item dictService.ItemView) v1.Item {
	return v1.Item{
		Id: item.Id, TypeId: item.TypeId, Label: item.Label, Value: item.Value, Sort: item.Sort,
		TagColor: item.TagColor, IsDefault: item.IsDefault, Status: item.Status,
		Remark: item.Remark, CreatedAt: item.CreatedAt,
	}
}

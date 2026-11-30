package config

import (
	"context"

	v1 "github.com/sword-demon/goframe-rbac-template/app/admin/api/config/v1"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/middleware/response"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/authz"
	configService "github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/config"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/container"
)

type ControllerV1 struct{}

func NewV1() *ControllerV1 {
	return &ControllerV1{}
}

func (c *ControllerV1) List(ctx context.Context, req *v1.ListReq) (*v1.ListRes, error) {
	if err := authz.Require(ctx, "config:list"); err != nil {
		return nil, err
	}
	total, list, err := container.Config.List(ctx, configService.ListQuery{
		Keyword: req.Keyword, Group: req.Group, Builtin: req.Builtin, Page: req.Page, PageSize: req.PageSize,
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
	if err := authz.Require(ctx, "config:create"); err != nil {
		return nil, err
	}
	id, err := container.Config.Create(ctx, configService.CreateInput{
		Key: req.Key, Value: req.Value, ValueType: req.ValueType, Group: req.Group,
		Name: req.Name, Remark: req.Remark, Public: req.Public,
	})
	if err != nil {
		return nil, err
	}
	response.SetCreated(ctx)
	return &v1.CreateRes{Id: id}, nil
}

func (c *ControllerV1) Update(ctx context.Context, req *v1.UpdateReq) (*v1.UpdateRes, error) {
	if err := authz.Require(ctx, "config:update"); err != nil {
		return nil, err
	}
	if err := container.Config.Update(ctx, req.Id, configService.UpdateInput{
		Value: req.Value, Group: req.Group, Name: req.Name, Remark: req.Remark, Public: req.Public,
	}); err != nil {
		return nil, err
	}
	return &v1.UpdateRes{}, nil
}

func (c *ControllerV1) Delete(ctx context.Context, req *v1.DeleteReq) (*v1.DeleteRes, error) {
	if err := authz.Require(ctx, "config:delete"); err != nil {
		return nil, err
	}
	if err := container.Config.Delete(ctx, req.Id); err != nil {
		return nil, err
	}
	return &v1.DeleteRes{}, nil
}

func (c *ControllerV1) Public(ctx context.Context, req *v1.PublicReq) (*v1.PublicRes, error) {
	values, err := container.Config.PublicValues(ctx)
	if err != nil {
		return nil, err
	}
	list := make([]v1.PublicItem, 0, len(values))
	for _, value := range values {
		list = append(list, v1.PublicItem{Key: value.Key, ValueType: value.ValueType, Value: value.Value})
	}
	return &v1.PublicRes{List: list}, nil
}

func toItem(item configService.View) v1.Item {
	return v1.Item{
		Id: item.Id, Key: item.Key, Value: item.Value, ValueType: item.ValueType,
		Group: item.Group, Name: item.Name, Remark: item.Remark,
		Builtin: item.Builtin, Public: item.Public, CreatedAt: item.CreatedAt,
	}
}

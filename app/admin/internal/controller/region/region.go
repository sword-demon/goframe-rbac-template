package region

import (
	"context"

	v1 "github.com/sword-demon/goframe-rbac-template/app/admin/api/region/v1"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/authz"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/container"
	regionService "github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/region"
)

type ControllerV1 struct{}

func NewV1() *ControllerV1 {
	return &ControllerV1{}
}

func (c *ControllerV1) Children(ctx context.Context, req *v1.ChildrenReq) (*v1.ChildrenRes, error) {
	if err := authz.Require(ctx, "region:list"); err != nil {
		return nil, err
	}
	list, err := container.Region.Children(ctx, req.ParentCode)
	if err != nil {
		return nil, err
	}
	items := make([]v1.Item, 0, len(list))
	for _, item := range list {
		items = append(items, toItem(item))
	}
	return &v1.ChildrenRes{List: items}, nil
}

func (c *ControllerV1) Get(ctx context.Context, req *v1.GetReq) (*v1.GetRes, error) {
	if err := authz.Require(ctx, "region:list"); err != nil {
		return nil, err
	}
	region, err := container.Region.Get(ctx, req.Code)
	if err != nil {
		return nil, err
	}
	return &v1.GetRes{Region: toItem(*region)}, nil
}

func toItem(item regionService.View) v1.Item {
	return v1.Item{
		Code: item.Code, ParentCode: item.ParentCode, Name: item.Name, Level: item.Level, Sort: item.Sort,
	}
}

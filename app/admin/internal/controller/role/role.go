package role

import (
	"context"

	v1 "github.com/sword-demon/goframe-rbac-template/app/admin/api/role/v1"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/middleware/response"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/authz"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/container"
	roleService "github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/role"
)

type ControllerV1 struct{}

func NewV1() *ControllerV1 {
	return &ControllerV1{}
}

func (c *ControllerV1) List(ctx context.Context, req *v1.ListReq) (*v1.ListRes, error) {
	if err := authz.Require(ctx, "role:list"); err != nil {
		return nil, err
	}
	total, list, err := container.Role.List(ctx, roleService.ListQuery{
		Keyword: req.Keyword, Status: req.Status, Page: req.Page, PageSize: req.PageSize,
	})
	if err != nil {
		return nil, err
	}
	items := make([]v1.RoleItem, 0, len(list))
	for _, item := range list {
		items = append(items, toItem(item))
	}
	return &v1.ListRes{Total: total, List: items}, nil
}

func (c *ControllerV1) Create(ctx context.Context, req *v1.CreateReq) (*v1.CreateRes, error) {
	if err := authz.Require(ctx, "role:create"); err != nil {
		return nil, err
	}
	id, err := container.Role.Create(ctx, roleService.CreateInput{
		Code: req.Code, Name: req.Name, Description: req.Description, Status: req.Status,
		DataScopeType: req.DataScopeType, DeptIDs: req.DeptIDs, PermissionCodes: req.PermissionCodes,
	})
	if err != nil {
		return nil, err
	}
	response.SetCreated(ctx)
	return &v1.CreateRes{Id: id}, nil
}

func (c *ControllerV1) Get(ctx context.Context, req *v1.GetReq) (*v1.GetRes, error) {
	if err := authz.Require(ctx, "role:list"); err != nil {
		return nil, err
	}
	item, err := container.Role.Get(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &v1.GetRes{Role: toItem(*item)}, nil
}

func (c *ControllerV1) Update(ctx context.Context, req *v1.UpdateReq) (*v1.UpdateRes, error) {
	if err := authz.Require(ctx, "role:update"); err != nil {
		return nil, err
	}
	if err := container.Role.Update(ctx, req.Id, roleService.UpdateInput{
		Name: req.Name, Description: req.Description, Status: req.Status,
	}); err != nil {
		return nil, err
	}
	return &v1.UpdateRes{}, nil
}

func (c *ControllerV1) Delete(ctx context.Context, req *v1.DeleteReq) (*v1.DeleteRes, error) {
	if err := authz.Require(ctx, "role:delete"); err != nil {
		return nil, err
	}
	if err := container.Role.Delete(ctx, req.Id); err != nil {
		return nil, err
	}
	return &v1.DeleteRes{}, nil
}

func (c *ControllerV1) Permissions(ctx context.Context, req *v1.PermissionsReq) (*v1.PermissionsRes, error) {
	if err := authz.Require(ctx, "role:assign"); err != nil {
		return nil, err
	}
	if err := container.Role.SetPermissions(ctx, req.Id, req.PermissionCodes); err != nil {
		return nil, err
	}
	return &v1.PermissionsRes{}, nil
}

func (c *ControllerV1) DataScope(ctx context.Context, req *v1.DataScopeReq) (*v1.DataScopeRes, error) {
	if err := authz.Require(ctx, "role:assign"); err != nil {
		return nil, err
	}
	if err := container.Role.SetDataScope(ctx, req.Id, req.DataScopeType, req.DeptIDs); err != nil {
		return nil, err
	}
	return &v1.DataScopeRes{}, nil
}

func toItem(item roleService.View) v1.RoleItem {
	return v1.RoleItem{
		Id: item.Id, Code: item.Code, Name: item.Name, Description: item.Description,
		Status: item.Status, DataScopeType: item.DataScopeType,
		PermissionCodes: item.PermissionCodes, DeptIDs: item.DeptIDs,
	}
}

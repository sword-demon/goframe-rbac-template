package permission

import (
	"context"

	v1 "github.com/sword-demon/goframe-rbac-template/app/admin/api/permission/v1"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/middleware/response"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/authz"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/container"
	permissionService "github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/permission"
)

type ControllerV1 struct{}

func NewV1() *ControllerV1 {
	return &ControllerV1{}
}

func (c *ControllerV1) Tree(ctx context.Context, req *v1.TreeReq) (*v1.TreeRes, error) {
	if err := authz.Require(ctx, "permission:list"); err != nil {
		return nil, err
	}
	list, err := container.Permission.Tree(ctx)
	if err != nil {
		return nil, err
	}
	return &v1.TreeRes{List: toNodes(list)}, nil
}

func (c *ControllerV1) Create(ctx context.Context, req *v1.CreateReq) (*v1.CreateRes, error) {
	if err := authz.Require(ctx, "permission:create"); err != nil {
		return nil, err
	}
	id, err := container.Permission.Create(ctx, permissionService.CreateInput{
		ParentID: req.ParentID, Type: req.Type, Code: req.Code, Name: req.Name,
		Path: req.Path, Component: req.Component, Icon: req.Icon,
		Sort: req.Sort, Visible: req.Visible, Status: req.Status,
	})
	if err != nil {
		return nil, err
	}
	response.SetCreated(ctx)
	return &v1.CreateRes{Id: id}, nil
}

func (c *ControllerV1) Update(ctx context.Context, req *v1.UpdateReq) (*v1.UpdateRes, error) {
	if err := authz.Require(ctx, "permission:update"); err != nil {
		return nil, err
	}
	if err := container.Permission.Update(ctx, req.Id, permissionService.UpdateInput{
		ParentID: req.ParentID, Type: req.Type, Code: req.Code, Name: req.Name,
		Path: req.Path, Component: req.Component, Icon: req.Icon,
		Sort: req.Sort, Visible: req.Visible, Status: req.Status,
	}); err != nil {
		return nil, err
	}
	return &v1.UpdateRes{}, nil
}

func (c *ControllerV1) Delete(ctx context.Context, req *v1.DeleteReq) (*v1.DeleteRes, error) {
	if err := authz.Require(ctx, "permission:delete"); err != nil {
		return nil, err
	}
	if err := container.Permission.Delete(ctx, req.Id); err != nil {
		return nil, err
	}
	return &v1.DeleteRes{}, nil
}

func toNodes(list []*permissionService.Node) []*v1.Node {
	result := make([]*v1.Node, 0, len(list))
	for _, node := range list {
		result = append(result, &v1.Node{
			Id: node.Id, ParentId: node.ParentId, Type: node.Type, Code: node.Code, Name: node.Name,
			Path: node.Path, Component: node.Component, Icon: node.Icon,
			Sort: node.Sort, Visible: node.Visible, Status: node.Status, Children: toNodes(node.Children),
		})
	}
	return result
}

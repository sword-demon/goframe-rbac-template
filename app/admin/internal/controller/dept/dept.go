package dept

import (
	"context"

	v1 "github.com/sword-demon/goframe-rbac-template/app/admin/api/dept/v1"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/middleware/response"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/authz"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/container"
	deptService "github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/dept"
)

type ControllerV1 struct{}

func NewV1() *ControllerV1 {
	return &ControllerV1{}
}

func (c *ControllerV1) Tree(ctx context.Context, req *v1.TreeReq) (*v1.TreeRes, error) {
	if err := authz.Require(ctx, "dept:list"); err != nil {
		return nil, err
	}
	list, err := container.Dept.Tree(ctx)
	if err != nil {
		return nil, err
	}
	return &v1.TreeRes{List: toNodes(list)}, nil
}

func (c *ControllerV1) Create(ctx context.Context, req *v1.CreateReq) (*v1.CreateRes, error) {
	if err := authz.Require(ctx, "dept:create"); err != nil {
		return nil, err
	}
	id, err := container.Dept.Create(ctx, deptService.CreateInput{
		ParentID: req.ParentID,
		Name:     req.Name,
		Code:     req.Code,
		Sort:     req.Sort,
		Status:   req.Status,
	})
	if err != nil {
		return nil, err
	}
	response.SetCreated(ctx)
	return &v1.CreateRes{Id: id}, nil
}

func (c *ControllerV1) Update(ctx context.Context, req *v1.UpdateReq) (*v1.UpdateRes, error) {
	if err := authz.Require(ctx, "dept:update"); err != nil {
		return nil, err
	}
	if err := container.Dept.Update(ctx, req.Id, deptService.UpdateInput{
		Name: req.Name, Sort: req.Sort, Status: req.Status,
	}); err != nil {
		return nil, err
	}
	return &v1.UpdateRes{}, nil
}

func (c *ControllerV1) Delete(ctx context.Context, req *v1.DeleteReq) (*v1.DeleteRes, error) {
	if err := authz.Require(ctx, "dept:delete"); err != nil {
		return nil, err
	}
	if err := container.Dept.Delete(ctx, req.Id); err != nil {
		return nil, err
	}
	return &v1.DeleteRes{}, nil
}

func (c *ControllerV1) Move(ctx context.Context, req *v1.MoveReq) (*v1.MoveRes, error) {
	if err := authz.Require(ctx, "dept:move"); err != nil {
		return nil, err
	}
	if err := container.Dept.Move(ctx, req.Id, req.ParentID); err != nil {
		return nil, err
	}
	return &v1.MoveRes{}, nil
}

func toNodes(list []*deptService.Node) []*v1.Node {
	result := make([]*v1.Node, 0, len(list))
	for _, node := range list {
		result = append(result, &v1.Node{
			Id: node.Id, ParentId: node.ParentId, Name: node.Name, Code: node.Code,
			Sort: node.Sort, Status: node.Status, Children: toNodes(node.Children),
		})
	}
	return result
}

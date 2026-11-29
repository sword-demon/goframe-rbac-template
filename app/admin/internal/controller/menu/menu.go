package menu

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	v1 "github.com/sword-demon/goframe-rbac-template/app/admin/api/menu/v1"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/container"
	permissionService "github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/permission"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/reqctx"
)

type ControllerV1 struct{}

func NewV1() *ControllerV1 {
	return &ControllerV1{}
}

func (c *ControllerV1) Routes(ctx context.Context, req *v1.RoutesReq) (*v1.RoutesRes, error) {
	user, ok := reqctx.UserFrom(ctx)
	if !ok {
		return nil, gerror.NewCode(consts.CodeTokenInvalid)
	}
	list, err := container.Permission.MenusForUser(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	return &v1.RoutesRes{List: toNodes(list)}, nil
}

func toNodes(list []*permissionService.Node) []*v1.Node {
	result := make([]*v1.Node, 0, len(list))
	for _, node := range list {
		result = append(result, &v1.Node{
			Id: node.Id, ParentId: node.ParentId, Name: node.Name, Path: node.Path,
			Component: node.Component, Icon: node.Icon, Sort: node.Sort, Children: toNodes(node.Children),
		})
	}
	return result
}

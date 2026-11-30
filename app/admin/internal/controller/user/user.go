package user

import (
	"context"

	v1 "github.com/sword-demon/goframe-rbac-template/app/admin/api/user/v1"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/middleware/response"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/authz"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/container"
	userService "github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/user"
)

type ControllerV1 struct{}

func NewV1() *ControllerV1 {
	return &ControllerV1{}
}

func (c *ControllerV1) List(ctx context.Context, req *v1.ListReq) (*v1.ListRes, error) {
	if err := authz.Require(ctx, "user:list"); err != nil {
		return nil, err
	}
	total, list, err := container.User.List(ctx, userService.ListQuery{
		Keyword:  req.Keyword,
		Status:   req.Status,
		Page:     req.Page,
		PageSize: req.PageSize,
	})
	if err != nil {
		return nil, err
	}
	items := make([]v1.UserItem, 0, len(list))
	for _, item := range list {
		items = append(items, toItem(item))
	}
	return &v1.ListRes{Total: total, List: items}, nil
}

func (c *ControllerV1) Create(ctx context.Context, req *v1.CreateReq) (*v1.CreateRes, error) {
	if err := authz.Require(ctx, "user:create"); err != nil {
		return nil, err
	}
	id, err := container.User.Create(ctx, userService.CreateInput{
		Username: req.Username,
		Password: req.Password,
		Nickname: req.Nickname,
		Email:    req.Email,
		Phone:    req.Phone,
		IdCard:   req.IdCard,
		BankCard: req.BankCard,
		Address:  req.Address,
		Roles:    req.Roles,
		DeptIDs:  req.DeptIDs,
		RankID:   req.RankID,
		PostIDs:  req.PostIDs,
	})
	if err != nil {
		return nil, err
	}
	response.SetCreated(ctx)
	return &v1.CreateRes{Id: id}, nil
}

func (c *ControllerV1) Get(ctx context.Context, req *v1.GetReq) (*v1.GetRes, error) {
	if err := authz.Require(ctx, "user:list"); err != nil {
		return nil, err
	}
	item, err := container.User.Get(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &v1.GetRes{User: toItem(*item)}, nil
}

func (c *ControllerV1) Update(ctx context.Context, req *v1.UpdateReq) (*v1.UpdateRes, error) {
	if err := authz.Require(ctx, "user:update"); err != nil {
		return nil, err
	}
	if err := container.User.Update(ctx, req.Id, userService.UpdateInput{
		Nickname: req.Nickname,
		Email:    req.Email,
		Phone:    req.Phone,
		IdCard:   req.IdCard,
		BankCard: req.BankCard,
		Address:  req.Address,
		RankID:   req.RankID,
		PostIDs:  req.PostIDs,
	}); err != nil {
		return nil, err
	}
	return &v1.UpdateRes{}, nil
}

func (c *ControllerV1) Delete(ctx context.Context, req *v1.DeleteReq) (*v1.DeleteRes, error) {
	if err := authz.Require(ctx, "user:delete"); err != nil {
		return nil, err
	}
	if err := container.User.Delete(ctx, req.Id); err != nil {
		return nil, err
	}
	return &v1.DeleteRes{}, nil
}

func (c *ControllerV1) Status(ctx context.Context, req *v1.StatusReq) (*v1.StatusRes, error) {
	if err := authz.Require(ctx, "user:update"); err != nil {
		return nil, err
	}
	if err := container.User.SetStatus(ctx, req.Id, req.Status); err != nil {
		return nil, err
	}
	return &v1.StatusRes{}, nil
}

func (c *ControllerV1) Password(ctx context.Context, req *v1.PasswordReq) (*v1.PasswordRes, error) {
	if err := authz.Require(ctx, "user:update"); err != nil {
		return nil, err
	}
	if err := container.User.ResetPassword(ctx, req.Id, req.Password); err != nil {
		return nil, err
	}
	return &v1.PasswordRes{}, nil
}

func (c *ControllerV1) Roles(ctx context.Context, req *v1.RolesReq) (*v1.RolesRes, error) {
	if err := authz.Require(ctx, "user:assign"); err != nil {
		return nil, err
	}
	if err := container.User.SetRoles(ctx, req.Id, req.Roles); err != nil {
		return nil, err
	}
	return &v1.RolesRes{}, nil
}

func (c *ControllerV1) Depts(ctx context.Context, req *v1.DeptsReq) (*v1.DeptsRes, error) {
	if err := authz.Require(ctx, "user:assign"); err != nil {
		return nil, err
	}
	if err := container.User.SetDepts(ctx, req.Id, req.DeptIDs); err != nil {
		return nil, err
	}
	return &v1.DeptsRes{}, nil
}

func toItem(item userService.View) v1.UserItem {
	posts := make([]v1.PostItem, 0, len(item.Posts))
	for _, post := range item.Posts {
		posts = append(posts, v1.PostItem{Id: post.Id, Code: post.Code, Name: post.Name})
	}
	return v1.UserItem{
		Id:                 item.Id,
		Username:           item.Username,
		Nickname:           item.Nickname,
		Email:              item.Email,
		Phone:              item.Phone,
		IdCard:             item.IdCard,
		BankCard:           item.BankCard,
		Address:            item.Address,
		Status:             item.Status,
		MustChangePassword: item.MustChangePassword,
		Roles:              item.Roles,
		DeptIDs:            item.DeptIDs,
		RankID:             item.RankID,
		RankName:           item.RankName,
		PostIDs:            item.PostIDs,
		Posts:              posts,
		CreatedAt:          item.CreatedAt,
	}
}

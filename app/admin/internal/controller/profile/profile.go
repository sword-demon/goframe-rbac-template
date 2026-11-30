package profile

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	v1 "github.com/sword-demon/goframe-rbac-template/app/admin/api/profile/v1"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/container"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/reqctx"
	userService "github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/user"
)

type ControllerV1 struct{}

func NewV1() *ControllerV1 {
	return &ControllerV1{}
}

func (c *ControllerV1) Get(ctx context.Context, req *v1.GetReq) (*v1.GetRes, error) {
	user, err := currentUser(ctx)
	if err != nil {
		return nil, err
	}
	item, err := container.User.Get(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	return &v1.GetRes{User: v1.UserInfo{
		Id:                 item.Id,
		Username:           item.Username,
		Nickname:           item.Nickname,
		Email:              item.Email,
		Phone:              item.Phone,
		IdCard:             item.IdCard,
		BankCard:           item.BankCard,
		Address:            item.Address,
		MustChangePassword: item.MustChangePassword,
	}}, nil
}

func (c *ControllerV1) Update(ctx context.Context, req *v1.UpdateReq) (*v1.UpdateRes, error) {
	user, err := currentUser(ctx)
	if err != nil {
		return nil, err
	}
	if err = container.User.Update(ctx, user.ID, userService.UpdateInput{
		Nickname: req.Nickname,
		Email:    req.Email,
		Phone:    req.Phone,
		IdCard:   req.IdCard,
		BankCard: req.BankCard,
		Address:  req.Address,
	}); err != nil {
		return nil, err
	}
	return &v1.UpdateRes{}, nil
}

func (c *ControllerV1) Password(ctx context.Context, req *v1.PasswordReq) (*v1.PasswordRes, error) {
	user, err := currentUser(ctx)
	if err != nil {
		return nil, err
	}
	if err = container.Auth.ChangePassword(ctx, user, req.OldPassword, req.NewPassword); err != nil {
		return nil, err
	}
	return &v1.PasswordRes{}, nil
}

func currentUser(ctx context.Context) (*reqctx.User, error) {
	user, ok := reqctx.UserFrom(ctx)
	if !ok {
		return nil, gerror.NewCode(consts.CodeTokenInvalid)
	}
	return user, nil
}

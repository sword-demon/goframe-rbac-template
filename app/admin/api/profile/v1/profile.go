package v1

import "github.com/gogf/gf/v2/frame/g"

type GetReq struct {
	g.Meta `path:"/profile" method:"get" tags:"Profile" summary:"个人资料"`
}

type GetRes struct {
	User UserInfo `json:"user"`
}

type UserInfo struct {
	Id                 int64  `json:"id"`
	Username           string `json:"username"`
	Nickname           string `json:"nickname"`
	Email              string `json:"email"`
	Phone              string `json:"phone"`
	MustChangePassword bool   `json:"mustChangePassword"`
}

type UpdateReq struct {
	g.Meta   `path:"/profile" method:"put" tags:"Profile" summary:"更新个人资料"`
	Nickname string `json:"nickname"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
}

type UpdateRes struct{}

type PasswordReq struct {
	g.Meta      `path:"/profile/password" method:"put" tags:"Profile" summary:"修改密码"`
	OldPassword string `json:"oldPassword" v:"required#请输入原密码"`
	NewPassword string `json:"newPassword" v:"required#请输入新密码"`
}

type PasswordRes struct{}

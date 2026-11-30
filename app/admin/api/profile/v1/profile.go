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
	IdCard             string `json:"idCard"`
	BankCard           string `json:"bankCard"`
	Address            string `json:"address"`
	MustChangePassword bool   `json:"mustChangePassword"`
}

type UpdateReq struct {
	g.Meta   `path:"/profile" method:"put" tags:"Profile" summary:"更新个人资料"`
	Nickname *string `json:"nickname" v:"max-length:64#昵称最多64个字符"`
	Email    *string `json:"email" v:"max-length:128#邮箱最多128个字符"`
	Phone    *string `json:"phone" v:"max-length:32#手机号最多32个字符"`
	IdCard   *string `json:"idCard" v:"max-length:32#身份证号最多32个字符"`
	BankCard *string `json:"bankCard" v:"max-length:32#银行卡号最多32个字符"`
	Address  *string `json:"address" v:"max-length:255#地址最多255个字符"`
}

type UpdateRes struct{}

type PasswordReq struct {
	g.Meta      `path:"/profile/password" method:"put" tags:"Profile" summary:"修改密码"`
	OldPassword string `json:"oldPassword" v:"required#请输入原密码"`
	NewPassword string `json:"newPassword" v:"required#请输入新密码"`
}

type PasswordRes struct{}

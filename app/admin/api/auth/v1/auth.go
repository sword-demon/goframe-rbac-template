package v1

import "github.com/gogf/gf/v2/frame/g"

type LoginReq struct {
	g.Meta     `path:"/auth/login" method:"post" tags:"Auth" summary:"用户登录"`
	Username   string `json:"username" v:"required#请输入用户名" dc:"用户名"`
	Password   string `json:"password" v:"required#请输入密码" dc:"密码"`
	DeviceName string `json:"deviceName" dc:"设备名称"`
}

type UserInfo struct {
	Id                 int64  `json:"id"`
	Username           string `json:"username"`
	Nickname           string `json:"nickname"`
	MustChangePassword bool   `json:"mustChangePassword"`
}

type LoginRes struct {
	AccessToken        string   `json:"accessToken"`
	ExpiresIn          int      `json:"expiresIn"`
	MustChangePassword bool     `json:"mustChangePassword"`
	User               UserInfo `json:"user"`
}

type RefreshReq struct {
	g.Meta `path:"/auth/refresh" method:"post" tags:"Auth" summary:"刷新访问令牌"`
}

type RefreshRes struct {
	AccessToken string `json:"accessToken"`
	ExpiresIn   int    `json:"expiresIn"`
}

type LogoutReq struct {
	g.Meta `path:"/auth/logout" method:"post" tags:"Auth" summary:"退出登录"`
}

type LogoutRes struct{}

type MeReq struct {
	g.Meta `path:"/auth/me" method:"get" tags:"Auth" summary:"当前用户"`
}

type MeRes struct {
	User        UserInfo `json:"user"`
	Roles       []string `json:"roles"`
	Permissions []string `json:"permissions"`
}

package v1

import "github.com/gogf/gf/v2/frame/g"

type PostItem struct {
	Id   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type UserItem struct {
	Id                 int64      `json:"id"`
	Username           string     `json:"username"`
	Nickname           string     `json:"nickname"`
	Email              string     `json:"email"`
	Phone              string     `json:"phone"`
	IdCard             string     `json:"idCard"`
	BankCard           string     `json:"bankCard"`
	Address            string     `json:"address"`
	Status             int        `json:"status"`
	MustChangePassword bool       `json:"mustChangePassword"`
	Roles              []string   `json:"roles"`
	DeptIDs            []int64    `json:"deptIds"`
	RankID             int64      `json:"rankId"`
	RankName           string     `json:"rankName"`
	PostIDs            []int64    `json:"postIds"`
	Posts              []PostItem `json:"posts"`
	CreatedAt          string     `json:"createdAt"`
}

type ListReq struct {
	g.Meta   `path:"/users" method:"get" tags:"User" summary:"用户列表"`
	Keyword  string `json:"keyword" dc:"用户名/昵称；有 sensitive:view 时可搜索邮箱/手机号"`
	Status   *int   `json:"status" dc:"状态"`
	Page     int    `json:"page" d:"1"`
	PageSize int    `json:"pageSize" d:"20"`
}

type ListRes struct {
	Total int        `json:"total"`
	List  []UserItem `json:"list"`
}

type CreateReq struct {
	g.Meta   `path:"/users" method:"post" tags:"User" summary:"新增用户"`
	Username string   `json:"username" v:"required|max-length:64#请输入用户名|用户名最多64个字符"`
	Password string   `json:"password" v:"required#请输入初始密码"`
	Nickname string   `json:"nickname" v:"max-length:64#昵称最多64个字符"`
	Email    string   `json:"email" v:"max-length:128#邮箱最多128个字符"`
	Phone    string   `json:"phone" v:"max-length:32#手机号最多32个字符"`
	IdCard   string   `json:"idCard" v:"max-length:32#身份证号最多32个字符"`
	BankCard string   `json:"bankCard" v:"max-length:32#银行卡号最多32个字符"`
	Address  string   `json:"address" v:"max-length:255#地址最多255个字符"`
	Roles    []string `json:"roles"`
	DeptIDs  []int64  `json:"deptIds"`
	RankID   int64    `json:"rankId"`
	PostIDs  []int64  `json:"postIds"`
}

type CreateRes struct {
	Id int64 `json:"id"`
}

type GetReq struct {
	g.Meta `path:"/users/{id}" method:"get" tags:"User" summary:"用户详情"`
	Id     int64 `json:"id"`
}

type GetRes struct {
	User UserItem `json:"user"`
}

type UpdateReq struct {
	g.Meta   `path:"/users/{id}" method:"put" tags:"User" summary:"编辑用户"`
	Id       int64    `json:"id"`
	Nickname *string  `json:"nickname" v:"max-length:64#昵称最多64个字符"`
	Email    *string  `json:"email" v:"max-length:128#邮箱最多128个字符"`
	Phone    *string  `json:"phone" v:"max-length:32#手机号最多32个字符"`
	IdCard   *string  `json:"idCard" v:"max-length:32#身份证号最多32个字符"`
	BankCard *string  `json:"bankCard" v:"max-length:32#银行卡号最多32个字符"`
	Address  *string  `json:"address" v:"max-length:255#地址最多255个字符"`
	RankID   *int64   `json:"rankId"`
	PostIDs  *[]int64 `json:"postIds"`
}

type UpdateRes struct{}

type DeleteReq struct {
	g.Meta `path:"/users/{id}" method:"delete" tags:"User" summary:"删除用户"`
	Id     int64 `json:"id"`
}

type DeleteRes struct{}

type StatusReq struct {
	g.Meta `path:"/users/{id}/status" method:"put" tags:"User" summary:"启用/禁用用户"`
	Id     int64 `json:"id"`
	Status int   `json:"status" v:"in:0,1#非法状态"`
}

type StatusRes struct{}

type PasswordReq struct {
	g.Meta   `path:"/users/{id}/password" method:"put" tags:"User" summary:"重置用户密码"`
	Id       int64  `json:"id"`
	Password string `json:"password" v:"required#请输入新密码"`
}

type PasswordRes struct{}

type RolesReq struct {
	g.Meta `path:"/users/{id}/roles" method:"put" tags:"User" summary:"分配角色"`
	Id     int64    `json:"id"`
	Roles  []string `json:"roles"`
}

type RolesRes struct{}

type DeptsReq struct {
	g.Meta  `path:"/users/{id}/depts" method:"put" tags:"User" summary:"分配部门"`
	Id      int64   `json:"id"`
	DeptIDs []int64 `json:"deptIds"`
}

type DeptsRes struct{}

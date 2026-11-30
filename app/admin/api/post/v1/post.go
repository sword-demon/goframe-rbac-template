package v1

import "github.com/gogf/gf/v2/frame/g"

type Item struct {
	Id        int64  `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Sort      int    `json:"sort"`
	Status    int    `json:"status"`
	Remark    string `json:"remark"`
	CreatedAt string `json:"createdAt"`
}

type Option struct {
	Id   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type ListReq struct {
	g.Meta   `path:"/posts" method:"get" tags:"Post" summary:"岗位列表"`
	Keyword  string `json:"keyword"`
	Status   *int   `json:"status"`
	Page     int    `json:"page" d:"1"`
	PageSize int    `json:"pageSize" d:"20"`
}

type ListRes struct {
	Total int    `json:"total"`
	List  []Item `json:"list"`
}

type CreateReq struct {
	g.Meta `path:"/posts" method:"post" tags:"Post" summary:"新增岗位"`
	Code   string `json:"code" v:"required|max-length:64#请输入岗位编码|岗位编码最多64个字符"`
	Name   string `json:"name" v:"required|max-length:128#请输入岗位名称|岗位名称最多128个字符"`
	Sort   int    `json:"sort"`
	Status int    `json:"status" d:"1"`
	Remark string `json:"remark" v:"max-length:255#备注最多255个字符"`
}

type CreateRes struct {
	Id int64 `json:"id"`
}

type UpdateReq struct {
	g.Meta `path:"/posts/{id}" method:"put" tags:"Post" summary:"编辑岗位"`
	Id     int64  `json:"id"`
	Name   string `json:"name" v:"required|max-length:128#请输入岗位名称|岗位名称最多128个字符"`
	Sort   int    `json:"sort"`
	Status int    `json:"status" d:"1"`
	Remark string `json:"remark" v:"max-length:255#备注最多255个字符"`
}

type UpdateRes struct{}

type DeleteReq struct {
	g.Meta `path:"/posts/{id}" method:"delete" tags:"Post" summary:"删除岗位"`
	Id     int64 `json:"id"`
}

type DeleteRes struct{}

type OptionsReq struct {
	g.Meta `path:"/posts/options" method:"get" tags:"Post" summary:"启用岗位选项"`
}

type OptionsRes struct {
	List []Option `json:"list"`
}

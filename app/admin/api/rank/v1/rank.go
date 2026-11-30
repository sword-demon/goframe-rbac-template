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
	g.Meta   `path:"/ranks" method:"get" tags:"Rank" summary:"职级列表"`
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
	g.Meta `path:"/ranks" method:"post" tags:"Rank" summary:"新增职级"`
	Code   string `json:"code" v:"required|max-length:64#请输入职级编码|职级编码最多64个字符"`
	Name   string `json:"name" v:"required|max-length:128#请输入职级名称|职级名称最多128个字符"`
	Sort   int    `json:"sort"`
	Status int    `json:"status" d:"1"`
	Remark string `json:"remark" v:"max-length:255#备注最多255个字符"`
}

type CreateRes struct {
	Id int64 `json:"id"`
}

type UpdateReq struct {
	g.Meta `path:"/ranks/{id}" method:"put" tags:"Rank" summary:"编辑职级"`
	Id     int64  `json:"id"`
	Name   string `json:"name" v:"required|max-length:128#请输入职级名称|职级名称最多128个字符"`
	Sort   int    `json:"sort"`
	Status int    `json:"status" d:"1"`
	Remark string `json:"remark" v:"max-length:255#备注最多255个字符"`
}

type UpdateRes struct{}

type DeleteReq struct {
	g.Meta `path:"/ranks/{id}" method:"delete" tags:"Rank" summary:"删除职级"`
	Id     int64 `json:"id"`
}

type DeleteRes struct{}

type OptionsReq struct {
	g.Meta `path:"/ranks/options" method:"get" tags:"Rank" summary:"启用职级选项"`
}

type OptionsRes struct {
	List []Option `json:"list"`
}

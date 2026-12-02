package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type Item struct {
	Id        int64  `json:"id"`
	Name      string `json:"name"`
	Status    int    `json:"status"`
	Sort      int    `json:"sort"`
	Remark    string `json:"remark"`
	CreatedAt string `json:"createdAt"`
}

type ListReq struct {
	g.Meta   `path:"/demos" method:"get" tags:"Demo" summary:"示例列表"`
	Name     string `json:"name"`
	Status   *int   `json:"status"`
	Page     int    `json:"page" d:"1"`
	PageSize int    `json:"pageSize" d:"20"`
}

type ListRes struct {
	Total int    `json:"total"`
	List  []Item `json:"list"`
}

type CreateReq struct {
	g.Meta `path:"/demos" method:"post" tags:"Demo" summary:"新增示例"`
	Name   string `json:"name" v:"required|max-length:64#名称不能为空|名称最多64个字符"`
	Status int    `json:"status" d:"1"`
	Sort   int    `json:"sort" d:"0"`
	Remark string `json:"remark" v:"max-length:255#备注最多255个字符"`
}

type CreateRes struct {
	Id int64 `json:"id"`
}

type UpdateReq struct {
	g.Meta `path:"/demos/{id}" method:"put" tags:"Demo" summary:"编辑示例"`
	Id     int64  `json:"id"`
	Name   string `json:"name" v:"required|max-length:64#名称不能为空|名称最多64个字符"`
	Status int    `json:"status" d:"1"`
	Sort   int    `json:"sort" d:"0"`
	Remark string `json:"remark" v:"max-length:255#备注最多255个字符"`
}

type UpdateRes struct{}

type DeleteReq struct {
	g.Meta `path:"/demos/{id}" method:"delete" tags:"Demo" summary:"删除示例"`
	Id     int64 `json:"id"`
}

type DeleteRes struct{}

package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type Item struct {
	Id        int64  `json:"id"`
	Name      string `json:"name"`
	ParentId  int64  `json:"parentId"`
	Sort      int    `json:"sort"`
	Status    int    `json:"status"`
	Children  []Item `json:"children,omitempty"`
	CreatedAt string `json:"createdAt"`
}

type ListReq struct {
	g.Meta   `path:"/categorys" method:"get" tags:"Category" summary:"分类列表"`
	Name     string `json:"name"`
	Status   *int   `json:"status"`
	Page     int    `json:"page" d:"1"`
	PageSize int    `json:"pageSize" d:"20"`
}

type ListRes struct {
	Total int    `json:"total"`
	List  []Item `json:"list"`
}

type TreeReq struct {
	g.Meta `path:"/categorys/tree" method:"get" tags:"Category" summary:"分类树"`
}

type TreeRes struct {
	List []Item `json:"list"`
}

type CreateReq struct {
	g.Meta   `path:"/categorys" method:"post" tags:"Category" summary:"新增分类"`
	Name     string `json:"name" v:"required|max-length:64#名称不能为空|名称最多64个字符"`
	ParentId int64  `json:"parentId" d:"0"`
	Sort     int    `json:"sort" d:"0"`
	Status   int    `json:"status" d:"1"`
}

type CreateRes struct {
	Id int64 `json:"id"`
}

type UpdateReq struct {
	g.Meta   `path:"/categorys/{id}" method:"put" tags:"Category" summary:"编辑分类"`
	Id       int64  `json:"id"`
	Name     string `json:"name" v:"required|max-length:64#名称不能为空|名称最多64个字符"`
	ParentId int64  `json:"parentId" d:"0"`
	Sort     int    `json:"sort" d:"0"`
	Status   int    `json:"status" d:"1"`
}

type UpdateRes struct{}

type DeleteReq struct {
	g.Meta `path:"/categorys/{id}" method:"delete" tags:"Category" summary:"删除分类"`
	Id     int64 `json:"id"`
}

type DeleteRes struct{}

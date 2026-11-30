package v1

import "github.com/gogf/gf/v2/frame/g"

type TypeItem struct {
	Id        int64  `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Status    int    `json:"status"`
	Remark    string `json:"remark"`
	CreatedAt string `json:"createdAt"`
}

type Item struct {
	Id        int64  `json:"id"`
	TypeId    int64  `json:"typeId"`
	Label     string `json:"label"`
	Value     string `json:"value"`
	Sort      int    `json:"sort"`
	TagColor  string `json:"tagColor"`
	IsDefault bool   `json:"isDefault"`
	Status    int    `json:"status"`
	Remark    string `json:"remark"`
	CreatedAt string `json:"createdAt"`
}

type ListReq struct {
	g.Meta   `path:"/dicts" method:"get" tags:"Dictionary" summary:"字典类型列表"`
	Keyword  string `json:"keyword" dc:"编码或名称"`
	Status   *int   `json:"status"`
	Page     int    `json:"page" d:"1"`
	PageSize int    `json:"pageSize" d:"20"`
}

type ListRes struct {
	Total int        `json:"total"`
	List  []TypeItem `json:"list"`
}

type CreateReq struct {
	g.Meta `path:"/dicts" method:"post" tags:"Dictionary" summary:"新增字典类型"`
	Code   string `json:"code" v:"required|max-length:64#请输入字典编码|字典编码最多64个字符"`
	Name   string `json:"name" v:"required|max-length:128#请输入字典名称|字典名称最多128个字符"`
	Status int    `json:"status" d:"1"`
	Remark string `json:"remark" v:"max-length:255#备注最多255个字符"`
}

type CreateRes struct {
	Id int64 `json:"id"`
}

type UpdateReq struct {
	g.Meta `path:"/dicts/{id}" method:"put" tags:"Dictionary" summary:"编辑字典类型"`
	Id     int64  `json:"id"`
	Name   string `json:"name" v:"required|max-length:128#请输入字典名称|字典名称最多128个字符"`
	Status int    `json:"status" d:"1"`
	Remark string `json:"remark" v:"max-length:255#备注最多255个字符"`
}

type UpdateRes struct{}

type DeleteReq struct {
	g.Meta `path:"/dicts/{id}" method:"delete" tags:"Dictionary" summary:"删除字典类型"`
	Id     int64 `json:"id"`
}

type DeleteRes struct{}

type LookupReq struct {
	g.Meta `path:"/dicts/{code}" method:"get" tags:"Dictionary" summary:"按编码读取启用字典项"`
	Code   string `json:"code"`
}

type LookupRes struct {
	Type  TypeItem `json:"type"`
	Items []Item   `json:"items"`
}

type ItemsReq struct {
	g.Meta `path:"/dicts/{id}/items" method:"get" tags:"Dictionary" summary:"字典项列表"`
	Id     int64 `json:"id"`
}

type ItemsRes struct {
	List []Item `json:"list"`
}

type CreateItemReq struct {
	g.Meta    `path:"/dicts/{id}/items" method:"post" tags:"Dictionary" summary:"新增字典项"`
	Id        int64  `json:"id"`
	Label     string `json:"label" v:"required|max-length:128#请输入字典标签|字典标签最多128个字符"`
	Value     string `json:"value" v:"required|max-length:128#请输入字典值|字典值最多128个字符"`
	Sort      int    `json:"sort"`
	TagColor  string `json:"tagColor" v:"max-length:32#标签颜色最多32个字符"`
	IsDefault bool   `json:"isDefault"`
	Status    int    `json:"status" d:"1"`
	Remark    string `json:"remark" v:"max-length:255#备注最多255个字符"`
}

type CreateItemRes struct {
	Id int64 `json:"id"`
}

type UpdateItemReq struct {
	g.Meta    `path:"/dict-items/{id}" method:"put" tags:"Dictionary" summary:"编辑字典项"`
	Id        int64  `json:"id"`
	Label     string `json:"label" v:"required|max-length:128#请输入字典标签|字典标签最多128个字符"`
	Sort      int    `json:"sort"`
	TagColor  string `json:"tagColor" v:"max-length:32#标签颜色最多32个字符"`
	IsDefault bool   `json:"isDefault"`
	Status    int    `json:"status" d:"1"`
	Remark    string `json:"remark" v:"max-length:255#备注最多255个字符"`
}

type UpdateItemRes struct{}

type DeleteItemReq struct {
	g.Meta `path:"/dict-items/{id}" method:"delete" tags:"Dictionary" summary:"删除字典项"`
	Id     int64 `json:"id"`
}

type DeleteItemRes struct{}

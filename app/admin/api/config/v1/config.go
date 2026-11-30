package v1

import "github.com/gogf/gf/v2/frame/g"

type Item struct {
	Id        int64  `json:"id"`
	Key       string `json:"key"`
	Value     string `json:"value"`
	ValueType string `json:"valueType"`
	Group     string `json:"group"`
	Name      string `json:"name"`
	Remark    string `json:"remark"`
	Builtin   bool   `json:"builtin"`
	Public    bool   `json:"public"`
	CreatedAt string `json:"createdAt"`
}

type ListReq struct {
	g.Meta   `path:"/configs" method:"get" tags:"Config" summary:"系统参数列表"`
	Keyword  string `json:"keyword" dc:"键或名称"`
	Group    string `json:"group"`
	Builtin  *int   `json:"builtin"`
	Page     int    `json:"page" d:"1"`
	PageSize int    `json:"pageSize" d:"20"`
}

type ListRes struct {
	Total int    `json:"total"`
	List  []Item `json:"list"`
}

type CreateReq struct {
	g.Meta    `path:"/configs" method:"post" tags:"Config" summary:"新增系统参数"`
	Key       string `json:"key" v:"required|max-length:128#请输入参数键|参数键最多128个字符"`
	Value     string `json:"value"`
	ValueType string `json:"valueType" d:"string" v:"required|in:string,int,bool,json#请输入参数类型|非法参数类型"`
	Group     string `json:"group" v:"max-length:64#分组最多64个字符"`
	Name      string `json:"name" v:"required|max-length:128#请输入参数名称|参数名称最多128个字符"`
	Remark    string `json:"remark" v:"max-length:255#备注最多255个字符"`
	Public    bool   `json:"public"`
}

type CreateRes struct {
	Id int64 `json:"id"`
}

type UpdateReq struct {
	g.Meta `path:"/configs/{id}" method:"put" tags:"Config" summary:"编辑系统参数"`
	Id     int64  `json:"id"`
	Value  string `json:"value"`
	Group  string `json:"group" v:"max-length:64#分组最多64个字符"`
	Name   string `json:"name" v:"required|max-length:128#请输入参数名称|参数名称最多128个字符"`
	Remark string `json:"remark" v:"max-length:255#备注最多255个字符"`
	Public bool   `json:"public"`
}

type UpdateRes struct{}

type DeleteReq struct {
	g.Meta `path:"/configs/{id}" method:"delete" tags:"Config" summary:"删除系统参数"`
	Id     int64 `json:"id"`
}

type DeleteRes struct{}

type PublicReq struct {
	g.Meta `path:"/configs/public" method:"get" tags:"Config" summary:"公开系统参数"`
}

type PublicItem struct {
	Key       string `json:"key"`
	ValueType string `json:"valueType"`
	Value     any    `json:"value"`
}

type PublicRes struct {
	List []PublicItem `json:"list"`
}

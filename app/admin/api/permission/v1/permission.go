package v1

import "github.com/gogf/gf/v2/frame/g"

type Node struct {
	Id        int64   `json:"id"`
	ParentId  int64   `json:"parentId"`
	Type      string  `json:"type"`
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	Path      string  `json:"path"`
	Component string  `json:"component"`
	Icon      string  `json:"icon"`
	Sort      int     `json:"sort"`
	Visible   int     `json:"visible"`
	Status    int     `json:"status"`
	Children  []*Node `json:"children,omitempty"`
}

type TreeReq struct {
	g.Meta `path:"/permissions/tree" method:"get" tags:"Permission" summary:"权限树"`
}

type TreeRes struct {
	List []*Node `json:"list"`
}

type CreateReq struct {
	g.Meta    `path:"/permissions" method:"post" tags:"Permission" summary:"新增权限"`
	ParentID  int64  `json:"parentId"`
	Type      string `json:"type" v:"required|in:menu,button,api#请选择类型|非法类型"`
	Code      string `json:"code" v:"required#请输入权限码"`
	Name      string `json:"name" v:"required#请输入权限名称"`
	Path      string `json:"path"`
	Component string `json:"component"`
	Icon      string `json:"icon"`
	Sort      int    `json:"sort"`
	Visible   int    `json:"visible" d:"1"`
	Status    int    `json:"status" d:"1"`
}

type CreateRes struct {
	Id int64 `json:"id"`
}

type UpdateReq struct {
	g.Meta    `path:"/permissions/{id}" method:"put" tags:"Permission" summary:"编辑权限"`
	Id        int64  `json:"id"`
	ParentID  int64  `json:"parentId"`
	Type      string `json:"type" v:"required|in:menu,button,api#请选择类型|非法类型"`
	Code      string `json:"code"`
	Name      string `json:"name" v:"required#请输入权限名称"`
	Path      string `json:"path"`
	Component string `json:"component"`
	Icon      string `json:"icon"`
	Sort      int    `json:"sort"`
	Visible   int    `json:"visible"`
	Status    int    `json:"status"`
}

type UpdateRes struct{}

type DeleteReq struct {
	g.Meta `path:"/permissions/{id}" method:"delete" tags:"Permission" summary:"删除权限"`
	Id     int64 `json:"id"`
}

type DeleteRes struct{}

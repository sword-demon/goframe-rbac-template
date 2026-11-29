package v1

import "github.com/gogf/gf/v2/frame/g"

type Node struct {
	Id       int64   `json:"id"`
	ParentId int64   `json:"parentId"`
	Name     string  `json:"name"`
	Code     string  `json:"code"`
	Sort     int     `json:"sort"`
	Status   int     `json:"status"`
	Children []*Node `json:"children,omitempty"`
}

type TreeReq struct {
	g.Meta `path:"/departments/tree" method:"get" tags:"Department" summary:"部门树"`
}

type TreeRes struct {
	List []*Node `json:"list"`
}

type CreateReq struct {
	g.Meta   `path:"/departments" method:"post" tags:"Department" summary:"新增部门"`
	ParentID int64  `json:"parentId"`
	Name     string `json:"name" v:"required#请输入部门名称"`
	Code     string `json:"code" v:"required#请输入部门编码"`
	Sort     int    `json:"sort"`
	Status   int    `json:"status" d:"1"`
}

type CreateRes struct {
	Id int64 `json:"id"`
}

type UpdateReq struct {
	g.Meta `path:"/departments/{id}" method:"put" tags:"Department" summary:"编辑部门"`
	Id     int64  `json:"id"`
	Name   string `json:"name" v:"required#请输入部门名称"`
	Sort   int    `json:"sort"`
	Status int    `json:"status"`
}

type UpdateRes struct{}

type DeleteReq struct {
	g.Meta `path:"/departments/{id}" method:"delete" tags:"Department" summary:"删除部门"`
	Id     int64 `json:"id"`
}

type DeleteRes struct{}

type MoveReq struct {
	g.Meta   `path:"/departments/{id}/move" method:"put" tags:"Department" summary:"移动部门"`
	Id       int64 `json:"id"`
	ParentID int64 `json:"parentId"`
}

type MoveRes struct{}

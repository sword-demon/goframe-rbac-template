package v1

import "github.com/gogf/gf/v2/frame/g"

type RoleItem struct {
	Id              int64    `json:"id"`
	Code            string   `json:"code"`
	Name            string   `json:"name"`
	Description     string   `json:"description"`
	Status          int      `json:"status"`
	DataScopeType   string   `json:"dataScopeType"`
	PermissionCodes []string `json:"permissionCodes,omitempty"`
	DeptIDs         []int64  `json:"deptIds,omitempty"`
}

type ListReq struct {
	g.Meta   `path:"/roles" method:"get" tags:"Role" summary:"角色列表"`
	Keyword  string `json:"keyword"`
	Status   *int   `json:"status"`
	Page     int    `json:"page" d:"1"`
	PageSize int    `json:"pageSize" d:"20"`
}

type ListRes struct {
	Total int        `json:"total"`
	List  []RoleItem `json:"list"`
}

type CreateReq struct {
	g.Meta          `path:"/roles" method:"post" tags:"Role" summary:"新增角色"`
	Code            string   `json:"code" v:"required#请输入角色编码"`
	Name            string   `json:"name" v:"required#请输入角色名称"`
	Description     string   `json:"description"`
	Status          int      `json:"status" d:"1"`
	DataScopeType   string   `json:"dataScopeType" d:"SELF"`
	DeptIDs         []int64  `json:"deptIds"`
	PermissionCodes []string `json:"permissionCodes"`
}

type CreateRes struct {
	Id int64 `json:"id"`
}

type GetReq struct {
	g.Meta `path:"/roles/{id}" method:"get" tags:"Role" summary:"角色详情"`
	Id     int64 `json:"id"`
}

type GetRes struct {
	Role RoleItem `json:"role"`
}

type UpdateReq struct {
	g.Meta      `path:"/roles/{id}" method:"put" tags:"Role" summary:"编辑角色"`
	Id          int64  `json:"id"`
	Name        string `json:"name" v:"required#请输入角色名称"`
	Description string `json:"description"`
	Status      int    `json:"status"`
}

type UpdateRes struct{}

type DeleteReq struct {
	g.Meta `path:"/roles/{id}" method:"delete" tags:"Role" summary:"删除角色"`
	Id     int64 `json:"id"`
}

type DeleteRes struct{}

type PermissionsReq struct {
	g.Meta          `path:"/roles/{id}/permissions" method:"put" tags:"Role" summary:"分配权限"`
	Id              int64    `json:"id"`
	PermissionCodes []string `json:"permissionCodes"`
}

type PermissionsRes struct{}

type DataScopeReq struct {
	g.Meta        `path:"/roles/{id}/data-scope" method:"put" tags:"Role" summary:"设置数据范围"`
	Id            int64   `json:"id"`
	DataScopeType string  `json:"dataScopeType" v:"required#请选择数据范围"`
	DeptIDs       []int64 `json:"deptIds"`
}

type DataScopeRes struct{}

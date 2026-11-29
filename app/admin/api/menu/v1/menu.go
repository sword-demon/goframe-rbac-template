package v1

import "github.com/gogf/gf/v2/frame/g"

type Node struct {
	Id        int64   `json:"id"`
	ParentId  int64   `json:"parentId"`
	Name      string  `json:"name"`
	Path      string  `json:"path"`
	Component string  `json:"component"`
	Icon      string  `json:"icon"`
	Sort      int     `json:"sort"`
	Children  []*Node `json:"children,omitempty"`
}

type RoutesReq struct {
	g.Meta `path:"/menus/routes" method:"get" tags:"Menu" summary:"当前用户菜单路由"`
}

type RoutesRes struct {
	List []*Node `json:"list"`
}

package v1

import "github.com/gogf/gf/v2/frame/g"

type Item struct {
	Code       string `json:"code"`
	ParentCode string `json:"parentCode"`
	Name       string `json:"name"`
	Level      int    `json:"level"`
	Sort       int    `json:"sort"`
}

type ChildrenReq struct {
	g.Meta     `path:"/regions" method:"get" tags:"Region" summary:"行政区划子级"`
	ParentCode string `json:"parentCode" dc:"父级区划代码，省略时返回省级"`
}

type ChildrenRes struct {
	List []Item `json:"list"`
}

type GetReq struct {
	g.Meta `path:"/regions/{code}" method:"get" tags:"Region" summary:"行政区划详情"`
	Code   string `json:"code"`
}

type GetRes struct {
	Region Item `json:"region"`
}

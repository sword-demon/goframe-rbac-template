package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type Item struct {
	Id          int64  `json:"id"`
	Name        string `json:"name"`
	Code        string `json:"code"`
	Phone       string `json:"phone"`
	Level       string `json:"level"`
	Status      int    `json:"status"`
	PublishedAt string `json:"publishedAt"`
	CreatedAt   string `json:"createdAt"`
}

type ListReq struct {
	g.Meta           `path:"/notice-types" method:"get" tags:"NoticeType" summary:"通知类型列表"`
	Name             string  `json:"name"`
	Code             string  `json:"code"`
	Level            *string `json:"level"`
	Status           *int    `json:"status"`
	PublishedAtStart string  `json:"publishedAtStart"`
	PublishedAtEnd   string  `json:"publishedAtEnd"`
	Page             int     `json:"page" d:"1"`
	PageSize         int     `json:"pageSize" d:"20"`
}

type ListRes struct {
	Total int    `json:"total"`
	List  []Item `json:"list"`
}

type CreateReq struct {
	g.Meta `path:"/notice-types" method:"post" tags:"NoticeType" summary:"新增通知类型"`
	Name   string `json:"name" v:"max-length:32#名称最多32个字符"`
	Code   string `json:"code" v:"required|max-length:32#编码不能为空|编码最多32个字符"`
	Phone  string `json:"phone" v:"max-length:32#联系电话最多32个字符"`
	Level  string `json:"level" v:"max-length:16#级别最多16个字符"`
	Status int    `json:"status" d:"1"`
}

type CreateRes struct {
	Id int64 `json:"id"`
}

type UpdateReq struct {
	g.Meta `path:"/notice-types/{id}" method:"put" tags:"NoticeType" summary:"编辑通知类型"`
	Id     int64  `json:"id"`
	Name   string `json:"name" v:"max-length:32#名称最多32个字符"`
	Code   string `json:"code" v:"required|max-length:32#编码不能为空|编码最多32个字符"`
	Phone  string `json:"phone" v:"max-length:32#联系电话最多32个字符"`
	Level  string `json:"level" v:"max-length:16#级别最多16个字符"`
	Status int    `json:"status" d:"1"`
}

type UpdateRes struct{}

type DeleteReq struct {
	g.Meta `path:"/notice-types/{id}" method:"delete" tags:"NoticeType" summary:"删除通知类型"`
	Id     int64 `json:"id"`
}

type DeleteRes struct{}

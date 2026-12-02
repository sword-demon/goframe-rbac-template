package v1

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

type Item struct {
	Id          int64  `json:"id"`
	Name        string `json:"name"`
	Code        string `json:"code"`
	Phone       string `json:"phone"`
	Level       string `json:"level"`
	Status      int    `json:"status"`
	Sort        int    `json:"sort"`
	DeptId      int64  `json:"deptId"`
	PublishedAt string `json:"publishedAt"`
	CreatedAt   string `json:"createdAt"`
}

type ListReq struct {
	g.Meta           `path:"/contacts" method:"get" tags:"Contact" summary:"联系人列表"`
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
	g.Meta      `path:"/contacts" method:"post" tags:"Contact" summary:"新增联系人"`
	Name        string `json:"name" v:"required|max-length:64#名称不能为空|名称最多64个字符"`
	Code        string `json:"code" v:"required|max-length:32#编码不能为空|编码最多32个字符"`
	Phone       string `json:"phone" v:"max-length:32#联系电话最多32个字符"`
	Level       string `json:"level" v:"max-length:16#级别最多16个字符"`
	Status      int    `json:"status" d:"1"`
	Sort        int    `json:"sort" d:"0"`
	DeptId      int64  `json:"deptId" d:"0"`
	PublishedAt string `json:"publishedAt"`
}

type CreateRes struct {
	Id int64 `json:"id"`
}

type UpdateReq struct {
	g.Meta      `path:"/contacts/{id}" method:"put" tags:"Contact" summary:"编辑联系人"`
	Id          int64  `json:"id"`
	Name        string `json:"name" v:"required|max-length:64#名称不能为空|名称最多64个字符"`
	Code        string `json:"code" v:"required|max-length:32#编码不能为空|编码最多32个字符"`
	Phone       string `json:"phone" v:"max-length:32#联系电话最多32个字符"`
	Level       string `json:"level" v:"max-length:16#级别最多16个字符"`
	Status      int    `json:"status" d:"1"`
	Sort        int    `json:"sort" d:"0"`
	DeptId      int64  `json:"deptId" d:"0"`
	PublishedAt string `json:"publishedAt"`
}

type UpdateRes struct{}

type DeleteReq struct {
	g.Meta `path:"/contacts/{id}" method:"delete" tags:"Contact" summary:"删除联系人"`
	Id     int64 `json:"id"`
}

type DeleteRes struct{}

type ImportReq struct {
	g.Meta `path:"/contacts/import" method:"post" tags:"Contact" summary:"导入联系人" mime:"multipart/form-data"`
	File   *ghttp.UploadFile `json:"file" type:"file" description:"导入文件"`
}

type ImportRes struct {
	Imported int `json:"imported"`
}

type ImportTemplateReq struct {
	g.Meta `path:"/contacts/import-template" method:"get" tags:"Contact" summary:"联系人导入模板"`
}

type ImportTemplateRes struct{}

type ExportReq struct {
	g.Meta           `path:"/contacts/export" method:"get" tags:"Contact" summary:"导出联系人"`
	Name             string  `json:"name"`
	Code             string  `json:"code"`
	Level            *string `json:"level"`
	Status           *int    `json:"status"`
	PublishedAtStart string  `json:"publishedAtStart"`
	PublishedAtEnd   string  `json:"publishedAtEnd"`
}

type ExportRes struct{}

type BatchDeleteReq struct {
	g.Meta `path:"/contacts/batch-delete" method:"post" tags:"Contact" summary:"批量删除联系人"`
	Ids    []int64 `json:"ids" v:"required" dc:"要删除的记录"`
}

type BatchDeleteRes struct {
	Affected int `json:"affected"`
}

type BatchUpdateReq struct {
	g.Meta `path:"/contacts/batch-update" method:"post" tags:"Contact" summary:"批量更新联系人"`
	Ids    []int64 `json:"ids" v:"required" dc:"要更新的记录"`
	Status int     `json:"status" dc:"状态"`
}

type BatchUpdateRes struct {
	Affected int `json:"affected"`
}

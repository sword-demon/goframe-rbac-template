package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type Item struct {
	Id                 int64                    `json:"id"`
	Name               string                   `json:"name"`
	Counterparty       string                   `json:"counterparty"`
	Amount             float64                  `json:"amount"`
	Status             int                      `json:"status"`
	ContractItem       []ContractItemItem       `json:"contractItem"`
	ContractAttachment []ContractAttachmentItem `json:"contractAttachment"`
	CreatedAt          string                   `json:"createdAt"`
}

// ContractItemItem is one ContractItem row read back with its master.
type ContractItemItem struct {
	Id    int64   `json:"id"`
	Name  string  `json:"name"`
	Qty   int     `json:"qty"`
	Price float64 `json:"price"`
	Sort  int     `json:"sort"`
}

// ContractItemReq is one ContractItem row of a create or update request. The foreign
// key is filled from the master and not accepted from the caller.
type ContractItemReq struct {
	Id    int64   `json:"id"`
	Name  string  `json:"name" v:"required|max-length:64#名称不能为空|名称最多64个字符"`
	Qty   int     `json:"qty" d:"1"`
	Price float64 `json:"price" d:"0"`
	Sort  int     `json:"sort" d:"0"`
}

// ContractAttachmentItem is one ContractAttachment row read back with its master.
type ContractAttachmentItem struct {
	Id       int64  `json:"id"`
	FileName string `json:"fileName"`
	Phone    string `json:"phone"`
}

// ContractAttachmentReq is one ContractAttachment row of a create or update request. The foreign
// key is filled from the master and not accepted from the caller.
type ContractAttachmentReq struct {
	Id       int64  `json:"id"`
	FileName string `json:"fileName" v:"required|max-length:128#文件名不能为空|文件名最多128个字符"`
	Phone    string `json:"phone" v:"max-length:32#联系电话最多32个字符"`
}

type ListReq struct {
	g.Meta   `path:"/contracts" method:"get" tags:"Contract" summary:"合同列表"`
	Name     string `json:"name"`
	Status   *int   `json:"status"`
	Page     int    `json:"page" d:"1"`
	PageSize int    `json:"pageSize" d:"20"`
}

type ListRes struct {
	Total int    `json:"total"`
	List  []Item `json:"list"`
}

type CreateReq struct {
	g.Meta             `path:"/contracts" method:"post" tags:"Contract" summary:"新增合同"`
	Name               string                  `json:"name" v:"required|max-length:64#合同名称不能为空|合同名称最多64个字符"`
	Counterparty       string                  `json:"counterparty" v:"max-length:64#对方单位最多64个字符"`
	Amount             float64                 `json:"amount" d:"0"`
	Status             int                     `json:"status" d:"1"`
	ContractItem       []ContractItemReq       `json:"contractItem"`
	ContractAttachment []ContractAttachmentReq `json:"contractAttachment"`
}

type CreateRes struct {
	Id int64 `json:"id"`
}

type UpdateReq struct {
	g.Meta             `path:"/contracts/{id}" method:"put" tags:"Contract" summary:"编辑合同"`
	Id                 int64                   `json:"id"`
	Name               string                  `json:"name" v:"required|max-length:64#合同名称不能为空|合同名称最多64个字符"`
	Counterparty       string                  `json:"counterparty" v:"max-length:64#对方单位最多64个字符"`
	Amount             float64                 `json:"amount" d:"0"`
	Status             int                     `json:"status" d:"1"`
	ContractItem       []ContractItemReq       `json:"contractItem"`
	ContractAttachment []ContractAttachmentReq `json:"contractAttachment"`
}

type UpdateRes struct{}

type DeleteReq struct {
	g.Meta `path:"/contracts/{id}" method:"delete" tags:"Contract" summary:"删除合同"`
	Id     int64 `json:"id"`
}

type DeleteRes struct{}

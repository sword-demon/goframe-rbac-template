package generated

import (
	"context"

	v1 "github.com/sword-demon/goframe-rbac-template/app/admin/api/contract/v1"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/middleware/response"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/authz"
	svc "github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/contract"
)

type ContractController struct {
	service *svc.Service
}

func NewContractV1() *ContractController {
	return &ContractController{service: svc.New()}
}

func init() {
	Register(NewContractV1())
}

func (c *ContractController) List(ctx context.Context, req *v1.ListReq) (*v1.ListRes, error) {
	if err := authz.Require(ctx, "contract:list"); err != nil {
		return nil, err
	}
	total, list, err := c.service.List(ctx, svc.ListQuery{
		Name:     req.Name,
		Status:   req.Status,
		Page:     req.Page,
		PageSize: req.PageSize,
	})
	if err != nil {
		return nil, err
	}
	items := make([]v1.Item, 0, len(list))
	for _, item := range list {
		items = append(items, toContractItem(item))
	}
	return &v1.ListRes{Total: total, List: items}, nil
}

func (c *ContractController) Create(ctx context.Context, req *v1.CreateReq) (*v1.CreateRes, error) {
	if err := authz.Require(ctx, "contract:create"); err != nil {
		return nil, err
	}
	id, err := c.service.Create(ctx, svc.CreateInput{
		Name:               req.Name,
		Counterparty:       req.Counterparty,
		Amount:             req.Amount,
		Status:             req.Status,
		ContractItem:       ContractToContractItemInputs(req.ContractItem),
		ContractAttachment: ContractToContractAttachmentInputs(req.ContractAttachment),
	})
	if err != nil {
		return nil, err
	}
	response.SetCreated(ctx)
	return &v1.CreateRes{Id: id}, nil
}

func (c *ContractController) Update(ctx context.Context, req *v1.UpdateReq) (*v1.UpdateRes, error) {
	if err := authz.Require(ctx, "contract:update"); err != nil {
		return nil, err
	}
	if err := c.service.Update(ctx, req.Id, svc.UpdateInput{
		Name:               req.Name,
		Counterparty:       req.Counterparty,
		Amount:             req.Amount,
		Status:             req.Status,
		ContractItem:       ContractToContractItemInputs(req.ContractItem),
		ContractAttachment: ContractToContractAttachmentInputs(req.ContractAttachment),
	}); err != nil {
		return nil, err
	}
	return &v1.UpdateRes{}, nil
}

func (c *ContractController) Delete(ctx context.Context, req *v1.DeleteReq) (*v1.DeleteRes, error) {
	if err := authz.Require(ctx, "contract:delete"); err != nil {
		return nil, err
	}
	if err := c.service.Delete(ctx, req.Id); err != nil {
		return nil, err
	}
	return &v1.DeleteRes{}, nil
}

func toContractItem(item svc.View) v1.Item {
	return v1.Item{
		Id:                 item.Id,
		Name:               item.Name,
		Counterparty:       item.Counterparty,
		Amount:             item.Amount,
		Status:             item.Status,
		ContractItem:       toContractItemItems(item.ContractItem),
		ContractAttachment: toContractAttachmentItems(item.ContractAttachment),
		CreatedAt:          item.CreatedAt,
	}
}

func ContractToContractItemInputs(rows []v1.ContractItemReq) []svc.ContractItemInput {
	inputs := make([]svc.ContractItemInput, 0, len(rows))
	for _, row := range rows {
		inputs = append(inputs, svc.ContractItemInput{
			Id:    row.Id,
			Name:  row.Name,
			Qty:   row.Qty,
			Price: row.Price,
			Sort:  row.Sort,
		})
	}
	return inputs
}

func toContractItemItems(rows []svc.ContractItemView) []v1.ContractItemItem {
	items := make([]v1.ContractItemItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, v1.ContractItemItem{
			Id:    row.Id,
			Name:  row.Name,
			Qty:   row.Qty,
			Price: row.Price,
			Sort:  row.Sort,
		})
	}
	return items
}

func ContractToContractAttachmentInputs(rows []v1.ContractAttachmentReq) []svc.ContractAttachmentInput {
	inputs := make([]svc.ContractAttachmentInput, 0, len(rows))
	for _, row := range rows {
		inputs = append(inputs, svc.ContractAttachmentInput{
			Id:       row.Id,
			FileName: row.FileName,
			Phone:    row.Phone,
		})
	}
	return inputs
}

func toContractAttachmentItems(rows []svc.ContractAttachmentView) []v1.ContractAttachmentItem {
	items := make([]v1.ContractAttachmentItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, v1.ContractAttachmentItem{
			Id:       row.Id,
			FileName: row.FileName,
			Phone:    row.Phone,
		})
	}
	return items
}

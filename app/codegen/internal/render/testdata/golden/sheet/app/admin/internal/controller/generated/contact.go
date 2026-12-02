package generated

import (
	"context"
	"github.com/gogf/gf/v2/os/gtime"

	v1 "github.com/sword-demon/goframe-rbac-template/app/admin/api/contact/v1"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/middleware/response"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/query"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/authz"
	svc "github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/contact"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/sheet"
)

type ContactController struct {
	service *svc.Service
}

func NewContactV1() *ContactController {
	return &ContactController{service: svc.New()}
}

func init() {
	Register(NewContactV1())
}

func (c *ContactController) List(ctx context.Context, req *v1.ListReq) (*v1.ListRes, error) {
	if err := authz.Require(ctx, "contact:list"); err != nil {
		return nil, err
	}
	PublishedAtStart, err := query.Time(req.PublishedAtStart)
	if err != nil {
		return nil, err
	}
	PublishedAtEnd, err := query.Time(req.PublishedAtEnd)
	if err != nil {
		return nil, err
	}
	total, list, err := c.service.List(ctx, svc.ListQuery{
		Name:             req.Name,
		Code:             req.Code,
		Level:            req.Level,
		Status:           req.Status,
		PublishedAtStart: PublishedAtStart,
		PublishedAtEnd:   PublishedAtEnd,
		Page:             req.Page,
		PageSize:         req.PageSize,
	})
	if err != nil {
		return nil, err
	}
	items := make([]v1.Item, 0, len(list))
	for _, item := range list {
		items = append(items, toContactItem(item))
	}
	return &v1.ListRes{Total: total, List: items}, nil
}

func (c *ContactController) Create(ctx context.Context, req *v1.CreateReq) (*v1.CreateRes, error) {
	if err := authz.Require(ctx, "contact:create"); err != nil {
		return nil, err
	}
	id, err := c.service.Create(ctx, svc.CreateInput{
		Name:        req.Name,
		Code:        req.Code,
		Phone:       req.Phone,
		Level:       req.Level,
		Status:      req.Status,
		Sort:        req.Sort,
		DeptId:      req.DeptId,
		PublishedAt: req.PublishedAt,
	})
	if err != nil {
		return nil, err
	}
	response.SetCreated(ctx)
	return &v1.CreateRes{Id: id}, nil
}

func (c *ContactController) Update(ctx context.Context, req *v1.UpdateReq) (*v1.UpdateRes, error) {
	if err := authz.Require(ctx, "contact:update"); err != nil {
		return nil, err
	}
	if err := c.service.Update(ctx, req.Id, svc.UpdateInput{
		Name:        req.Name,
		Code:        req.Code,
		Phone:       req.Phone,
		Level:       req.Level,
		Status:      req.Status,
		Sort:        req.Sort,
		DeptId:      req.DeptId,
		PublishedAt: req.PublishedAt,
	}); err != nil {
		return nil, err
	}
	return &v1.UpdateRes{}, nil
}

func (c *ContactController) Delete(ctx context.Context, req *v1.DeleteReq) (*v1.DeleteRes, error) {
	if err := authz.Require(ctx, "contact:delete"); err != nil {
		return nil, err
	}
	if err := c.service.Delete(ctx, req.Id); err != nil {
		return nil, err
	}
	return &v1.DeleteRes{}, nil
}

func (c *ContactController) Import(ctx context.Context, req *v1.ImportReq) (*v1.ImportRes, error) {
	if err := authz.Require(ctx, "contact:import"); err != nil {
		return nil, err
	}
	content, err := sheet.ReadUploadFile(req.File)
	if err != nil {
		return nil, err
	}
	imported, err := c.service.Import(ctx, content)
	if err != nil {
		return nil, err
	}
	return &v1.ImportRes{Imported: imported}, nil
}

func (c *ContactController) ImportTemplate(ctx context.Context, _ *v1.ImportTemplateReq) (*v1.ImportTemplateRes, error) {
	if err := authz.Require(ctx, "contact:import"); err != nil {
		return nil, err
	}
	content, err := c.service.ImportTemplate(ctx)
	if err != nil {
		return nil, err
	}
	if err = response.WriteFile(ctx, "contact_import_template.xlsx", content); err != nil {
		return nil, err
	}
	return nil, nil
}

func (c *ContactController) Export(ctx context.Context, req *v1.ExportReq) (*v1.ExportRes, error) {
	if err := authz.Require(ctx, "contact:export"); err != nil {
		return nil, err
	}
	PublishedAtStart, err := query.Time(req.PublishedAtStart)
	if err != nil {
		return nil, err
	}
	PublishedAtEnd, err := query.Time(req.PublishedAtEnd)
	if err != nil {
		return nil, err
	}
	content, err := c.service.Export(ctx, svc.ListQuery{
		Name:             req.Name,
		Code:             req.Code,
		Level:            req.Level,
		Status:           req.Status,
		PublishedAtStart: PublishedAtStart,
		PublishedAtEnd:   PublishedAtEnd,
	})
	if err != nil {
		return nil, err
	}
	if err = response.WriteFile(ctx, "contact_"+gtime.Now().Format("20060102150405")+".xlsx", content); err != nil {
		return nil, err
	}
	return nil, nil
}

func (c *ContactController) BatchDelete(ctx context.Context, req *v1.BatchDeleteReq) (*v1.BatchDeleteRes, error) {
	if err := authz.Require(ctx, "contact:delete"); err != nil {
		return nil, err
	}
	affected, err := c.service.BatchDelete(ctx, req.Ids)
	if err != nil {
		return nil, err
	}
	return &v1.BatchDeleteRes{Affected: affected}, nil
}

func (c *ContactController) BatchUpdate(ctx context.Context, req *v1.BatchUpdateReq) (*v1.BatchUpdateRes, error) {
	if err := authz.Require(ctx, "contact:batch"); err != nil {
		return nil, err
	}
	affected, err := c.service.BatchUpdate(ctx, req.Ids, req.Status)
	if err != nil {
		return nil, err
	}
	return &v1.BatchUpdateRes{Affected: affected}, nil
}

func toContactItem(item svc.View) v1.Item {
	return v1.Item{
		Id:          item.Id,
		Name:        item.Name,
		Code:        item.Code,
		Phone:       item.Phone,
		Level:       item.Level,
		Status:      item.Status,
		Sort:        item.Sort,
		DeptId:      item.DeptId,
		PublishedAt: item.PublishedAt,
		CreatedAt:   item.CreatedAt,
	}
}

package audit

import (
	"context"

	v1 "github.com/sword-demon/goframe-rbac-template/app/admin/api/audit/v1"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/query"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/audit"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/authz"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/container"
)

type ControllerV1 struct{}

func NewV1() *ControllerV1 {
	return &ControllerV1{}
}

func (c *ControllerV1) List(ctx context.Context, req *v1.ListReq) (*v1.ListRes, error) {
	if err := authz.Require(ctx, "audit:list"); err != nil {
		return nil, err
	}
	start, err := query.Time(req.StartTime)
	if err != nil {
		return nil, err
	}
	end, err := query.Time(req.EndTime)
	if err != nil {
		return nil, err
	}
	total, rows, err := container.Audit.List(ctx, audit.Query{
		ActorID: req.ActorID, Action: req.Action, Result: req.Result,
		Start: start, End: end, Page: req.Page, PageSize: req.PageSize,
	})
	if err != nil {
		return nil, err
	}
	items := make([]v1.Item, 0, len(rows))
	for _, row := range rows {
		createdAt := ""
		if row.CreatedAt != nil {
			createdAt = row.CreatedAt.String()
		}
		items = append(items, v1.Item{
			Id: row.Id, ActorId: row.ActorId, ActorUsername: row.ActorUsername,
			Action: row.Action, Resource: row.Resource, ResourceId: row.ResourceId,
			Result: row.Result, Ip: row.Ip, UserAgent: row.UserAgent,
			RequestId: row.RequestId, Detail: row.Detail, CreatedAt: createdAt,
		})
	}
	return &v1.ListRes{Total: total, List: items}, nil
}

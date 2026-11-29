package audit

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"

	v1 "github.com/sword-demon/goframe-rbac-template/app/admin/api/audit/v1"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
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
	start, err := parseTime(req.StartTime)
	if err != nil {
		return nil, err
	}
	end, err := parseTime(req.EndTime)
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

func parseTime(value string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}
	layouts := []string{time.RFC3339, "2006-01-02 15:04:05", "2006-01-02"}
	for _, layout := range layouts {
		if parsed, err := time.ParseInLocation(layout, value, time.Local); err == nil {
			parsed = parsed.UTC()
			return &parsed, nil
		}
	}
	return nil, gerror.NewCode(consts.CodeValidationFailed, "时间格式错误")
}

package audit

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/do"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/entity"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/reqctx"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/scope"
)

type Event struct {
	ActorID       int64
	ActorUsername string
	Action        string
	Resource      string
	ResourceID    string
	Result        string
	Detail        any
}

type Query struct {
	ActorID  int64
	Action   string
	Result   string
	Start    *time.Time
	End      *time.Time
	Page     int
	PageSize int
}

type Service struct {
	scope *scope.Service
}

func New(scopeService *scope.Service) *Service {
	return &Service{scope: scopeService}
}

// RecordFor records a successful action by the request's authenticated actor.
// Requests without an actor, or a nil service, are ignored: management
// endpoints always run behind auth, so a missing actor means nothing to audit.
func (s *Service) RecordFor(ctx context.Context, resource, action string, id int64, detail any) {
	actor, _ := reqctx.UserFrom(ctx)
	if actor == nil || s == nil {
		return
	}
	_ = s.Record(ctx, Event{
		ActorID:       actor.ID,
		ActorUsername: actor.Username,
		Action:        action,
		Resource:      resource,
		ResourceID:    strconv.FormatInt(id, 10),
		Result:        "success",
		Detail:        detail,
	})
}

func (s *Service) Record(ctx context.Context, event Event) error {
	if event.Result == "" {
		event.Result = "success"
	}
	var detail any
	if event.Detail != nil {
		if data, err := json.Marshal(event.Detail); err == nil {
			detail = string(data)
		}
	}
	ip, userAgent := "", ""
	if request := g.RequestFromCtx(ctx); request != nil {
		ip = request.GetClientIp()
		userAgent = request.UserAgent()
	}
	requestID := reqctx.RequestID(ctx)
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		logID, err := tx.Model(dao.SysAuditLog.Table()).Data(do.SysAuditLog{
			ActorId:       event.ActorID,
			ActorUsername: event.ActorUsername,
			Action:        event.Action,
			Resource:      event.Resource,
			ResourceId:    event.ResourceID,
			Result:        event.Result,
			Ip:            truncate(ip, 45),
			UserAgent:     truncate(userAgent, 512),
			RequestId:     requestID,
			Detail:        detail,
		}).InsertAndGetId()
		if err != nil {
			return err
		}
		if event.ActorID == 0 {
			return nil
		}
		var depts []entity.SysUserDept
		if err = dao.SysUserDept.Ctx(ctx).
			Where(dao.SysUserDept.Columns().UserId, event.ActorID).
			Scan(&depts); err != nil {
			return err
		}
		for _, dept := range depts {
			if _, err = tx.Model(dao.SysAuditLogDept.Table()).Data(do.SysAuditLogDept{
				AuditLogId: logID,
				DeptId:     dept.DeptId,
			}).Insert(); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Service) List(ctx context.Context, query Query) (int, []entity.SysAuditLog, error) {
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 20
	}
	if query.PageSize > 100 {
		query.PageSize = 100
	}
	model := dao.SysAuditLog.Ctx(ctx)
	if query.ActorID > 0 {
		model = model.Where(dao.SysAuditLog.Columns().ActorId, query.ActorID)
	}
	if query.Action != "" {
		model = model.Where(dao.SysAuditLog.Columns().Action, query.Action)
	}
	if query.Result != "" {
		model = model.Where(dao.SysAuditLog.Columns().Result, query.Result)
	}
	if query.Start != nil {
		model = model.WhereGTE(dao.SysAuditLog.Columns().CreatedAt, gtime.NewFromTime(query.Start.UTC()))
	}
	if query.End != nil {
		model = model.WhereLTE(dao.SysAuditLog.Columns().CreatedAt, gtime.NewFromTime(query.End.UTC()))
	}
	scoped, err := s.scope.Apply(ctx, model, scope.ResourceAudit)
	if err != nil {
		return 0, nil, err
	}
	total, err := scoped.Count()
	if err != nil {
		return 0, nil, err
	}
	var list []entity.SysAuditLog
	if err = scoped.
		Page(query.Page, query.PageSize).
		OrderDesc(dao.SysAuditLog.Columns().CreatedAt).
		Scan(&list); err != nil {
		return 0, nil, err
	}
	return total, list, nil
}

func (s *Service) Cleanup(ctx context.Context, days int) error {
	if days <= 0 {
		days = 180
	}
	cutoff := gtime.Now().UTC().Add(-time.Duration(days) * 24 * time.Hour)
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		expired := tx.Model(dao.SysAuditLog.Table()).
			Fields(dao.SysAuditLog.Columns().Id).
			WhereLT(dao.SysAuditLog.Columns().CreatedAt, cutoff)
		if _, err := tx.Model(dao.SysAuditLogDept.Table()).
			WhereIn(dao.SysAuditLogDept.Columns().AuditLogId, expired).
			Delete(); err != nil {
			return err
		}
		_, err := tx.Model(dao.SysAuditLog.Table()).
			WhereLT(dao.SysAuditLog.Columns().CreatedAt, cutoff).
			Delete()
		return err
	})
}

func truncate(value string, max int) string {
	if len(value) <= max {
		return value
	}
	return value[:max]
}

// Package job is the admin's read-only view of the scheduler.
//
// The scheduler itself lives in `app/job` (ADR-0021): it owns the registry, the
// queue and the executions. Admin never runs a task; it describes what is
// configured in `sys_job`, what each run did in `sys_job_run`, and when the stored
// cron expression next fires, so an operator does not have to open the database or
// read container logs to answer those questions.
package job

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/entity"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/audit"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/refdata"
	"github.com/sword-demon/goframe-rbac-template/utility/cron"
)

const (
	// NextRunPreview is how many upcoming trigger times a job row carries. Three
	// is enough to see "every five minutes" versus "at minute 5 of every hour"
	// without turning the list into a schedule dump.
	NextRunPreview = 3
)

// runStatuses are the terminal and in-flight states a run may hold (spec decision
// 4). The column is a VARCHAR validated by the application, so the filter is where
// that validation happens on the read path.
var runStatuses = map[string]struct{}{
	"queued":  {},
	"running": {},
	"success": {},
	"failure": {},
	"skipped": {},
	"timeout": {},
}

// ListQuery selects a page of configured jobs.
type ListQuery struct {
	Page     int
	PageSize int
}

// View is one configured job plus the trigger times its expression yields.
type View struct {
	Job entity.SysJob
	// NextRuns are the upcoming trigger times in UTC, seconds fixed at 0. It is
	// empty when the job is disabled or orphaned, and when the stored expression
	// is one the scheduler would refuse to run.
	NextRuns []time.Time
}

// RunQuery selects a page of execution records.
type RunQuery struct {
	JobID    int64
	JobCode  string
	Status   string
	From     *time.Time
	To       *time.Time
	Page     int
	PageSize int
}

// Service reads the scheduler's tables and writes the configuration an operator may
// tune (see update.go).
type Service struct {
	audit *audit.Service
}

func New(auditService *audit.Service) *Service {
	return &Service{audit: auditService}
}

// List returns a page of registered jobs, ordered by registration.
func (s *Service) List(ctx context.Context, query ListQuery) (int, []View, error) {
	query.Page, query.PageSize = refdata.NormalizePage(query.Page, query.PageSize)
	columns := dao.SysJob.Columns()
	model := dao.SysJob.Ctx(ctx).Where(columns.DeletedAt, 0)
	total, err := model.Count()
	if err != nil {
		return 0, nil, err
	}
	var rows []entity.SysJob
	if err = model.
		Page(query.Page, query.PageSize).
		OrderAsc(columns.Id).
		Scan(&rows); err != nil {
		return 0, nil, err
	}
	now := time.Now().UTC()
	views := make([]View, 0, len(rows))
	for _, row := range rows {
		views = append(views, View{Job: row, NextRuns: nextRuns(ctx, row, now)})
	}
	return total, views, nil
}

// Runs returns a page of execution records, newest first.
func (s *Service) Runs(ctx context.Context, query RunQuery) (int, []entity.SysJobRun, error) {
	query.Page, query.PageSize = refdata.NormalizePage(query.Page, query.PageSize)
	if query.Status != "" {
		if _, ok := runStatuses[query.Status]; !ok {
			return 0, nil, gerror.NewCode(consts.CodeValidationFailed, "非法执行状态")
		}
	}
	columns := dao.SysJobRun.Columns()
	model := dao.SysJobRun.Ctx(ctx)
	if query.JobID > 0 {
		model = model.Where(columns.JobId, query.JobID)
	}
	if query.JobCode != "" {
		model = model.Where(columns.JobCode, query.JobCode)
	}
	if query.Status != "" {
		model = model.Where(columns.Status, query.Status)
	}
	if query.From != nil {
		model = model.WhereGTE(columns.QueuedAt, gtime.NewFromTime(query.From.UTC()))
	}
	if query.To != nil {
		model = model.WhereLTE(columns.QueuedAt, gtime.NewFromTime(query.To.UTC()))
	}
	total, err := model.Count()
	if err != nil {
		return 0, nil, err
	}
	var rows []entity.SysJobRun
	if err = model.
		Page(query.Page, query.PageSize).
		OrderDesc(columns.QueuedAt).
		OrderDesc(columns.Id).
		Scan(&rows); err != nil {
		return 0, nil, err
	}
	return total, rows, nil
}

// Run returns one execution record, including its failure reason and result
// summary.
func (s *Service) Run(ctx context.Context, id int64) (*entity.SysJobRun, error) {
	var row entity.SysJobRun
	if err := dao.SysJobRun.Ctx(ctx).
		Where(dao.SysJobRun.Columns().Id, id).
		Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if row.Id == 0 {
		return nil, gerror.NewCode(consts.CodeNotFound, "执行记录不存在")
	}
	return &row, nil
}

// nextRuns previews the upcoming trigger times of an active job.
//
// A disabled or orphaned job is not scheduled, and a stored expression the executor
// would refuse is skipped by the scheduler at startup, so both report no upcoming
// run. The preview must never promise a trigger the scheduler will not make.
func nextRuns(ctx context.Context, row entity.SysJob, now time.Time) []time.Time {
	if row.Enabled != 1 || row.Orphaned != 0 {
		return nil
	}
	runs, err := cron.Next(row.CronExpr, now, NextRunPreview)
	if err != nil {
		g.Log().Warningf(ctx, "job %s: cannot preview cron_expr %q: %v", row.Code, row.CronExpr, err)
		return nil
	}
	return runs
}

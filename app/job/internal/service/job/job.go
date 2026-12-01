// Package job is the scheduler's business logic: it aligns the code registry with
// sys_job, records executions, and claims and runs them.
//
// The database is both the schedule and the queue. `sys_job` holds one row per
// registered task with the configuration an operator may change; `sys_job_run`
// holds one row per trigger, moving from queued to a terminal status (ADR-0023).
package job

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/sword-demon/goframe-rbac-template/app/job/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/job/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/job/internal/model/do"
	"github.com/sword-demon/goframe-rbac-template/app/job/internal/model/entity"
	"github.com/sword-demon/goframe-rbac-template/app/job/internal/service/config"
	"github.com/sword-demon/goframe-rbac-template/app/job/internal/task"
)

// Schedule is one enabled, non-orphaned row the cron scheduler should watch.
type Schedule struct {
	JobID          int64
	Code           string
	CronExpr       string
	TimeoutSeconds int
}

// Service ties the registry to the database.
type Service struct {
	config *config.Service
}

// New creates the job service.
func New(cfg *config.Service) *Service {
	return &Service{config: cfg}
}

// Sync aligns the registry with sys_job and returns what should be scheduled.
//
// The rules are the whole point of the code-owned registry (ADR-0022): a task
// that has no row is inserted with its defaults, an existing row keeps the cron,
// timeout, overlap policy and enabled flag an operator chose, and a row whose code
// is no longer registered is marked orphaned and never scheduled again.
func (s *Service) Sync(ctx context.Context) ([]Schedule, error) {
	definitions := task.Definitions()
	if len(definitions) == 0 {
		return nil, gerror.New("job: the task registry is empty, there is nothing to schedule")
	}
	rows, err := s.rows(ctx)
	if err != nil {
		return nil, err
	}
	stored := make(map[string]entity.SysJob, len(rows))
	for _, row := range rows {
		stored[row.Code] = row
	}
	registered := make(map[string]struct{}, len(definitions))
	for _, definition := range definitions {
		registered[definition.Code] = struct{}{}
		row, ok := stored[definition.Code]
		if !ok {
			if row, err = s.insert(ctx, definition); err != nil {
				return nil, err
			}
			stored[definition.Code] = row
			g.Log().Infof(ctx, "job: registered new task %s with cron %q", definition.Code, definition.DefaultCron)
			continue
		}
		if err = s.adopt(ctx, row, definition); err != nil {
			return nil, err
		}
		row.Name, row.Orphaned = definition.Name, 0
		stored[definition.Code] = row
	}
	for _, row := range rows {
		if _, ok := registered[row.Code]; ok || row.Orphaned == 1 {
			continue
		}
		if err = s.orphan(ctx, row); err != nil {
			return nil, err
		}
	}

	schedules := make([]Schedule, 0, len(definitions))
	for _, definition := range definitions {
		row := stored[definition.Code]
		if row.Enabled != 1 || row.Orphaned != 0 {
			g.Log().Debugf(ctx, "job: task %s is disabled or orphaned, it stays out of the schedule", row.Code)
			continue
		}
		schedules = append(schedules, Schedule{
			JobID:          row.Id,
			Code:           row.Code,
			CronExpr:       row.CronExpr,
			TimeoutSeconds: task.ClampTimeout(row.TimeoutSeconds),
		})
	}
	return schedules, nil
}

// rows returns the live configuration rows, deleted ones excluded.
func (s *Service) rows(ctx context.Context) ([]entity.SysJob, error) {
	columns := dao.SysJob.Columns()
	var rows []entity.SysJob
	if err := dao.SysJob.Ctx(ctx).
		Where(columns.DeletedAt, 0).
		OrderAsc(columns.Id).
		Scan(&rows); err != nil {
		return nil, gerror.Wrap(err, "job: cannot read sys_job")
	}
	return rows, nil
}

// insert creates the row of a newly registered task with the definition's
// defaults, enabled so it starts running without a second deployment step.
func (s *Service) insert(ctx context.Context, definition task.Definition) (entity.SysJob, error) {
	data := do.SysJob{
		Code:           definition.Code,
		Name:           definition.Name,
		CronExpr:       definition.DefaultCron,
		Enabled:        1,
		TimeoutSeconds: definition.DefaultTimeout,
		OverlapPolicy:  definition.DefaultOverlap,
		Orphaned:       0,
	}
	id, err := dao.SysJob.Ctx(ctx).Data(data).InsertAndGetId()
	if err != nil {
		return entity.SysJob{}, gerror.Wrapf(err, "job: cannot insert sys_job for %s", definition.Code)
	}
	return entity.SysJob{
		Id:             id,
		Code:           definition.Code,
		Name:           definition.Name,
		CronExpr:       definition.DefaultCron,
		Enabled:        1,
		TimeoutSeconds: definition.DefaultTimeout,
		OverlapPolicy:  definition.DefaultOverlap,
	}, nil
}

// adopt keeps the operator's values of an existing row. Only the display name and
// the orphaned flag belong to the code: a renamed task should read correctly, and
// a task that comes back in a later build must be scheduled again.
func (s *Service) adopt(ctx context.Context, row entity.SysJob, definition task.Definition) error {
	data := do.SysJob{}
	changed := false
	if row.Name != definition.Name {
		data.Name = definition.Name
		changed = true
	}
	if row.Orphaned != 0 {
		data.Orphaned = 0
		changed = true
		g.Log().Infof(ctx, "job: task %s is registered again, clearing its orphaned flag", row.Code)
	}
	if !changed {
		return nil
	}
	if _, err := dao.SysJob.Ctx(ctx).Data(data).Where(dao.SysJob.Columns().Id, row.Id).Update(); err != nil {
		return gerror.Wrapf(err, "job: cannot update sys_job for %s", row.Code)
	}
	return nil
}

// orphan marks a row whose code no longer exists in the registry. It keeps its
// execution history and its configuration, but it is not scheduled again.
func (s *Service) orphan(ctx context.Context, row entity.SysJob) error {
	_, err := dao.SysJob.Ctx(ctx).
		Data(do.SysJob{Orphaned: 1}).
		Where(dao.SysJob.Columns().Id, row.Id).
		Update()
	if err != nil {
		return gerror.Wrapf(err, "job: cannot orphan sys_job %s", row.Code)
	}
	g.Log().Warningf(ctx, "job: task %s is no longer registered in code, marked orphaned and no longer scheduled", row.Code)
	return nil
}

// Enqueue records a trigger. It never runs anything: the claim loop picks the row
// up, so a cron tick and a manual trigger end up in exactly the same place.
func (s *Service) Enqueue(ctx context.Context, jobID int64, code, triggerType string, operatorID int64) (int64, error) {
	data := do.SysJobRun{
		JobId:       jobID,
		JobCode:     code,
		TriggerType: triggerType,
		Status:      consts.RunStatusQueued,
		QueuedAt:    gtime.Now(),
	}
	if operatorID > 0 {
		data.OperatorId = operatorID
	}
	id, err := dao.SysJobRun.Ctx(ctx).Data(data).InsertAndGetId()
	if err != nil {
		return 0, gerror.Wrapf(err, "job: cannot queue a %s run of %s", triggerType, code)
	}
	return id, nil
}

package job

import (
	"context"
	"database/sql"
	"errors"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/do"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/entity"
)

// The values this file writes into sys_job_run. They are the scheduler's
// vocabulary (spec decision 4), mirrored here because the admin does not import
// the job process: the queue is the only contract between the two (ADR-0021).
const (
	// TriggerManual marks a run an operator asked for.
	TriggerManual = "manual"
	// RunStatusQueued is a recorded trigger the scheduler has not claimed yet.
	RunStatusQueued = "queued"
)

// Triggered is the record a manual trigger queued, plus what the job was
// configured as: the controller needs the second half to say that a disabled job ran
// because an operator asked for it.
type Triggered struct {
	Run     entity.SysJobRun
	Enabled bool
}

// Trigger records one manual execution of a job and returns the queued record.
//
// It starts nothing. The admin is not allowed to execute a task (ADR-0021), and it
// does not have to: a manual trigger and a cron tick write the same kind of row, so
// the scheduler's claim loop picks this one up exactly like the other (ADR-0023).
// The caller polls the returned id for the outcome.
//
// A disabled job is deliberately runnable here. `enabled` stops the cron entry from
// firing; it does not override an operator who explicitly asks for one execution,
// which is the whole point of a manual run (verify a configuration change now
// instead of waiting for the next tick). An orphaned job is refused instead: its
// code is no longer in the scheduler's registry, so the claim loop could only fail
// it with "task is not registered", and an error record the operator cannot fix from
// the UI is worse than the refusal.
func (s *Service) Trigger(ctx context.Context, jobID, operatorID int64) (Triggered, error) {
	configured, err := s.configuredJob(ctx, jobID)
	if err != nil {
		return Triggered{}, err
	}
	if configured.Orphaned == 1 {
		return Triggered{}, gerror.NewCodef(
			consts.CodeValidationFailed,
			"任务 %s 已不在调度注册表中（orphaned），调度进程无法执行它",
			configured.Code,
		)
	}
	id, err := dao.SysJobRun.Ctx(ctx).Data(do.SysJobRun{
		JobId:       configured.Id,
		JobCode:     configured.Code,
		TriggerType: TriggerManual,
		Status:      RunStatusQueued,
		OperatorId:  operatorID,
		QueuedAt:    gtime.Now(),
		Attempt:     1,
	}).InsertAndGetId()
	if err != nil {
		return Triggered{}, gerror.Wrapf(err, "queue a manual run of job %s", configured.Code)
	}
	// Read the row back instead of assembling it from the values above: the
	// response has to describe the record the scheduler will claim, including the
	// columns the database filled in.
	queued, err := s.Run(ctx, id)
	if err != nil {
		return Triggered{}, err
	}
	return Triggered{Run: *queued, Enabled: configured.Enabled == 1}, nil
}

// configuredJob reads one sys_job row, or reports it as missing.
func (s *Service) configuredJob(ctx context.Context, id int64) (entity.SysJob, error) {
	var row entity.SysJob
	columns := dao.SysJob.Columns()
	if err := dao.SysJob.Ctx(ctx).
		Where(columns.Id, id).
		Where(columns.DeletedAt, 0).
		Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return row, err
	}
	if row.Id == 0 {
		return row, gerror.NewCode(consts.CodeNotFound, "任务不存在")
	}
	return row, nil
}

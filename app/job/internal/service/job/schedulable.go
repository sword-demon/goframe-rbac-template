package job

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	"github.com/sword-demon/goframe-rbac-template/app/job/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/job/internal/model/entity"
	"github.com/sword-demon/goframe-rbac-template/app/job/internal/task"
)

// Schedulable returns the jobs the scheduler should be watching right now: the
// rows of sys_job that are enabled and not orphaned.
//
// It is the read side of the reconcile round. Sync runs once at boot and can
// afford to compare the whole table against the registry; a round runs every
// couple of seconds, so it selects only the columns the scheduler needs and lets
// the database drop the states that are never scheduled. The timeout is clamped
// here for the same reason Sync clamps it: an operator edit may hold a value the
// claim loop has to read as a usable number.
func (s *Service) Schedulable(ctx context.Context) ([]Schedule, error) {
	columns := dao.SysJob.Columns()
	var rows []entity.SysJob
	if err := dao.SysJob.Ctx(ctx).
		Fields(columns.Id, columns.Code, columns.CronExpr, columns.TimeoutSeconds).
		Where(columns.DeletedAt, 0).
		Where(columns.Enabled, 1).
		Where(columns.Orphaned, 0).
		OrderAsc(columns.Id).
		Scan(&rows); err != nil {
		return nil, gerror.Wrap(err, "job: cannot read sys_job")
	}
	schedules := make([]Schedule, 0, len(rows))
	for _, row := range rows {
		schedules = append(schedules, Schedule{
			JobID:          row.Id,
			Code:           row.Code,
			CronExpr:       row.CronExpr,
			TimeoutSeconds: task.ClampTimeout(row.TimeoutSeconds),
		})
	}
	return schedules, nil
}

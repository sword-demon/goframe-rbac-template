package job

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/sword-demon/goframe-rbac-template/app/job/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/job/internal/dao"
)

// RetentionCutoff returns the oldest instant a run may keep. A window of zero or
// less is a missing or unusable parameter, which falls back to the documented
// default rather than deleting everything.
func RetentionCutoff(now time.Time, days int) time.Time {
	if days <= 0 {
		days = consts.DefaultRetentionDays
	}
	return now.UTC().Add(-time.Duration(days) * 24 * time.Hour)
}

// CleanupRuns deletes the terminal executions recorded before the retention
// window and returns how many rows went away. Queued and running rows are work in
// progress, not history, so they are never touched.
func (s *Service) CleanupRuns(ctx context.Context, days int) (int64, error) {
	columns := dao.SysJobRun.Columns()
	result, err := dao.SysJobRun.Ctx(ctx).
		WhereIn(columns.Status, consts.TerminalRunStatuses).
		WhereLT(columns.CreatedAt, RetentionCutoff(gtime.Now().Time, days)).
		Delete()
	if err != nil {
		return 0, gerror.Wrap(err, "job: cannot clean up sys_job_run")
	}
	deleted, err := result.RowsAffected()
	if err != nil {
		return 0, gerror.Wrap(err, "job: cannot read the number of cleaned up runs")
	}
	return deleted, nil
}

package job

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/frame/g"

	"github.com/sword-demon/goframe-rbac-template/app/job/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/job/internal/task"
)

// RegisterBuiltins registers the tasks the template ships with. Their handlers
// close over the service, so they can use the claim loop's dependencies without a
// global, and a duplicate registration panics at init instead of silently
// replacing a task.
func (s *Service) RegisterBuiltins() {
	task.MustRegister(task.Definition{
		Code:           "system.heartbeat",
		Name:           "调度心跳",
		DefaultCron:    "* * * * *",
		DefaultTimeout: 60,
		DefaultOverlap: consts.OverlapSkip,
		PermissionCode: "job:run",
		Handler:        heartbeat,
	})
	task.MustRegister(task.Definition{
		Code:           "system.job_runs.cleanup",
		Name:           "执行记录清理",
		DefaultCron:    "0 3 * * *",
		DefaultTimeout: 300,
		DefaultOverlap: consts.OverlapSkip,
		PermissionCode: "job:run",
		Handler:        s.cleanupRuns,
	})
}

// heartbeat proves the pipeline end to end: if a scheduled success is missing, the
// fault is in the scheduler, the queue or the claimer, not in a business task.
func heartbeat(ctx context.Context) (string, error) {
	g.Log().Debug(ctx, "system.heartbeat: the scheduler is alive")
	return "alive", nil
}

// cleanupRuns applies the retention window configured in sys_config.
func (s *Service) cleanupRuns(ctx context.Context) (string, error) {
	days := s.config.Int(ctx, consts.RetentionKey, consts.DefaultRetentionDays)
	deleted, err := s.CleanupRuns(ctx, days)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("deleted %d execution record(s) older than %d day(s)", deleted, days), nil
}

// Package schedule turns the cron expressions stored in sys_job into executor
// entries.
//
// The expressions themselves are validated and translated by `utility/cron`,
// which the admin shares to preview the next trigger times; this package only
// decides which jobs to watch and what a tick does.
package schedule

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcron"

	"github.com/sword-demon/goframe-rbac-template/app/job/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/utility/cron"
)

// Enqueuer records a due execution. The scheduler does nothing else: the entry
// writes a queued row and the claim loop picks it up, so a cron tick and a manual
// trigger share one execution path (ADR-0023).
type Enqueuer interface {
	Enqueue(ctx context.Context, jobID int64, code, triggerType string, operatorID int64) (int64, error)
}

// Job is one schedulable row of sys_job.
type Job struct {
	ID       int64
	Code     string
	CronExpr string
}

// Scheduler owns the executor entries of one process.
type Scheduler struct {
	cron     *gcron.Cron
	enqueuer Enqueuer
}

// New creates a scheduler that reports due jobs to enqueuer.
func New(enqueuer Enqueuer) *Scheduler {
	return &Scheduler{cron: gcron.New(), enqueuer: enqueuer}
}

// Start registers one entry per job and returns how many were registered. A job
// whose expression does not parse is logged and skipped: one bad row must not
// stop the other tasks, and an operator can still fix it from the admin.
func (s *Scheduler) Start(ctx context.Context, jobs []Job) int {
	scheduled := 0
	for _, job := range jobs {
		pattern, err := cron.Translate(job.CronExpr)
		if err != nil {
			g.Log().Warningf(ctx, "job %s: invalid cron_expr, skipping this job only: %v", job.Code, err)
			continue
		}
		if _, err = s.cron.Add(ctx, pattern, s.callback(job), job.Code); err != nil {
			g.Log().Warningf(ctx, "job %s: cannot schedule %q, skipping this job only: %v", job.Code, pattern, err)
			continue
		}
		g.Log().Debugf(ctx, "job %s: scheduled on %q (stored as %q)", job.Code, pattern, job.CronExpr)
		scheduled++
	}
	return scheduled
}

// Stop closes every entry so a shutdown leaves no timer goroutine behind.
func (s *Scheduler) Stop() {
	s.cron.Close()
}

// callback records the trigger and returns. Nothing is executed here, so a slow
// task can never delay the next cron tick.
func (s *Scheduler) callback(job Job) gcron.JobFunc {
	return func(ctx context.Context) {
		if _, err := s.enqueuer.Enqueue(ctx, job.ID, job.Code, consts.TriggerSchedule, 0); err != nil {
			g.Log().Errorf(ctx, "job %s: cannot queue a scheduled run: %v", job.Code, err)
			return
		}
		g.Log().Debugf(ctx, "job %s: queued a scheduled run", job.Code)
	}
}

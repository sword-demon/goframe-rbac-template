// Package schedule turns the cron expressions stored in sys_job into executor
// entries.
//
// The expressions themselves are validated and translated by `utility/cron`,
// which the admin shares to preview the next trigger times; this package only
// decides which jobs to watch and what a tick does.
//
// The entries are not built once at boot: the admin can change a row while the
// process runs, so Reconcile applies the difference between the rows the database
// holds and the entries this process owns, and the caller repeats it every couple
// of seconds (spec decision 7, ticket 04).
package schedule

import (
	"context"
	"sync"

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

// entry is what this process holds for one job code.
//
// The id is part of it because a callback closes over the row it enqueues against:
// a row that was recreated for the same code (a manual database fix, a restore)
// carries a different id, and keeping the old entry would write executions under an
// id nobody holds any more.
type entry struct {
	id       int64
	cronExpr string
}

// Result counts what one reconcile round changed. It is what the boot log, the
// reconcile log and the integration tests read: "nothing changed" and "the edit was
// picked up" have to be distinguishable without inspecting the timer internals.
type Result struct {
	// Live is how many entries the process holds after the round.
	Live int
	// Added counts entries registered for a code that had none.
	Added int
	// Updated counts entries re-registered because the row changed under them.
	Updated int
	// Removed counts entries dropped because the row was disabled, orphaned or
	// gone.
	Removed int
	// Skipped counts rows that could not be scheduled: an expression the executor
	// refuses, or a timer the cron package rejects. Only those rows are affected.
	Skipped int
}

// Changed reports whether the round moved anything, i.e. whether it is worth a log
// line at info level.
func (r Result) Changed() bool {
	return r.Added > 0 || r.Updated > 0 || r.Removed > 0 || r.Skipped > 0
}

// Scheduler owns the executor entries of one process.
type Scheduler struct {
	cron     *gcron.Cron
	enqueuer Enqueuer

	// mu guards live, and is held for the whole of a reconcile round so two rounds
	// cannot register the same code twice.
	mu sync.Mutex
	// live is what the cron currently holds, keyed by job code. It is the state a
	// round diffs the database against; without it every round would have to read
	// the timer's internal name index to answer "is this expression already
	// registered".
	live map[string]entry
}

// New creates a scheduler that reports due jobs to enqueuer.
func New(enqueuer Enqueuer) *Scheduler {
	return &Scheduler{cron: gcron.New(), enqueuer: enqueuer, live: make(map[string]entry)}
}

// Reconcile makes the executor entries match jobs: a code without an entry is
// registered, an entry whose row changed is re-registered, and an entry whose code
// is not in jobs is removed.
//
// A row whose expression cannot be parsed is logged and skipped on its own: one bad
// row must not stop the other tasks, and an operator can still fix it from the
// admin. An expression that was valid before and is invalid now loses its entry —
// the scheduler promises what the stored value says, including "nothing".
func (s *Scheduler) Reconcile(ctx context.Context, jobs []Job) Result {
	s.mu.Lock()
	defer s.mu.Unlock()

	result := Result{}
	current := make(map[string]struct{}, len(jobs))
	for _, job := range jobs {
		current[job.Code] = struct{}{}
		pattern, err := cron.Translate(job.CronExpr)
		if err != nil {
			g.Log().Warningf(ctx, "job %s: invalid cron_expr %q, skipping this job only: %v", job.Code, job.CronExpr, err)
			if _, held := s.live[job.Code]; held {
				s.remove(job.Code)
				result.Removed++
			}
			result.Skipped++
			continue
		}
		held, registered := s.live[job.Code]
		if registered && held == (entry{id: job.ID, cronExpr: job.CronExpr}) {
			continue
		}
		if registered {
			// Re-registering under the same name needs the old entry gone first:
			// the cron package refuses a duplicated name.
			s.remove(job.Code)
		}
		if err = s.register(ctx, job, pattern); err != nil {
			g.Log().Warningf(ctx, "job %s: cannot schedule cron_expr %q, skipping this job only: %v", job.Code, job.CronExpr, err)
			result.Skipped++
			continue
		}
		if registered {
			result.Updated++
			g.Log().Infof(ctx, "job %s: schedule changed to %q (stored as %q)", job.Code, pattern, job.CronExpr)
			continue
		}
		result.Added++
		g.Log().Debugf(ctx, "job %s: scheduled on %q (stored as %q)", job.Code, pattern, job.CronExpr)
	}
	for code := range s.live {
		if _, ok := current[code]; ok {
			continue
		}
		s.remove(code)
		result.Removed++
		g.Log().Infof(ctx, "job %s: no longer scheduled, its entry was removed", code)
	}
	result.Live = len(s.live)
	return result
}

// Live returns the stored expression of every entry this process holds, keyed by
// job code. It is a snapshot: it reports what the executor is running right now,
// which is what a probe or a test needs and what the timer's contents cannot say
// without leaking the cron package's internals.
func (s *Scheduler) Live() map[string]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	snapshot := make(map[string]string, len(s.live))
	for code, held := range s.live {
		snapshot[code] = held.cronExpr
	}
	return snapshot
}

// Stop closes every entry so a shutdown leaves no timer goroutine behind.
func (s *Scheduler) Stop() {
	s.cron.Close()
}

// register adds the cron entry of one job and records it as live.
func (s *Scheduler) register(ctx context.Context, job Job, pattern string) error {
	if _, err := s.cron.Add(ctx, pattern, s.callback(job), job.Code); err != nil {
		return err
	}
	s.live[job.Code] = entry{id: job.ID, cronExpr: job.CronExpr}
	return nil
}

// remove drops the entry of one code. The cron package ignores an unknown name, so
// every caller can remove unconditionally.
func (s *Scheduler) remove(code string) {
	s.cron.Remove(code)
	delete(s.live, code)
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

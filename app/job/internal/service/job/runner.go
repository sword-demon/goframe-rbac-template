package job

import (
	"context"
	"errors"
	"fmt"
	"os"
	"runtime"
	"sync"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/sword-demon/goframe-rbac-template/app/job/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/job/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/job/internal/model/do"
	"github.com/sword-demon/goframe-rbac-template/app/job/internal/model/entity"
	"github.com/sword-demon/goframe-rbac-template/app/job/internal/task"
)

const (
	// claimInterval is the delay between two claim rounds: a trade-off between
	// trigger latency and database load (spec decision 5).
	claimInterval = 2 * time.Second
	// claimBatchSize caps how many runs one round takes.
	claimBatchSize = 8
	// minLease is the shortest lease a claimed run may hold, so a task configured
	// with a very short timeout still has time to write its result back.
	minLease = 60 * time.Second
)

// Runner claims queued executions and runs them. It is the only place a task
// handler is invoked, so the scheduler stays a producer and every execution
// leaves a record.
type Runner struct {
	service   *Service
	lookup    func(code string) (task.Definition, bool)
	onTick    func()
	claimedBy string
	wait      sync.WaitGroup
}

// claim is one execution this process took ownership of.
type claim struct {
	ID             int64
	JobID          int64
	JobCode        string
	TimeoutSeconds int
}

// NewRunner creates the claimer. onTick is called at the start of every round; it
// may be nil, and exists so the readiness probe can tell the loop is alive.
func NewRunner(service *Service, onTick func()) *Runner {
	return &Runner{
		service:   service,
		lookup:    task.Lookup,
		onTick:    onTick,
		claimedBy: claimIdentity(),
	}
}

// claimIdentity names this process in claimed_by: host plus pid, so a stuck run
// can be traced to the instance that took it.
func claimIdentity() string {
	host, err := os.Hostname()
	if err != nil || host == "" {
		host = "unknown-host"
	}
	return fmt.Sprintf("%s/%d", host, os.Getpid())
}

// Loop claims until ctx is cancelled. Each round claims at most one batch, so a
// burst of triggers is drained at the pace executions finish rather than in one
// unbounded fan-out.
func (r *Runner) Loop(ctx context.Context) {
	r.tick(ctx)
	ticker := time.NewTicker(claimInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.tick(ctx)
		}
	}
}

// Wait blocks until the in-flight executions finish, up to the given grace period,
// and reports whether they all did.
func (r *Runner) Wait(grace time.Duration) bool {
	done := make(chan struct{})
	go func() {
		r.wait.Wait()
		close(done)
	}()
	select {
	case <-done:
		return true
	case <-time.After(grace):
		return false
	}
}

func (r *Runner) tick(ctx context.Context) {
	if r.onTick != nil {
		r.onTick()
	}
	claims, err := r.claim(ctx)
	if err != nil {
		if ctx.Err() == nil {
			g.Log().Warningf(ctx, "job: cannot claim queued runs: %v", err)
		}
		return
	}
	for _, taken := range claims {
		r.wait.Add(1)
		go func(taken claim) {
			defer r.wait.Done()
			r.execute(ctx, taken)
		}(taken)
	}
}

// claim takes ownership of up to claimBatchSize queued runs in one transaction.
// `FOR UPDATE SKIP LOCKED` is supported by MySQL 8 and PostgreSQL alike, so two
// schedulers running side by side can never take the same row (ADR-0023).
func (r *Runner) claim(ctx context.Context) ([]claim, error) {
	var claimed []claim
	now := gtime.Now()
	columns := dao.SysJobRun.Columns()
	err := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		claimed = claimed[:0]
		var queued []entity.SysJobRun
		if err := tx.Model(dao.SysJobRun.Table()).
			Where(columns.Status, consts.RunStatusQueued).
			OrderAsc(columns.QueuedAt).
			OrderAsc(columns.Id).
			Limit(claimBatchSize).
			LockUpdateSkipLocked().
			Scan(&queued); err != nil {
			return gerror.Wrap(err, "select queued runs")
		}
		if len(queued) == 0 {
			return nil
		}
		timeouts, err := r.timeouts(ctx, tx, queued)
		if err != nil {
			return err
		}
		for _, run := range queued {
			timeout := task.ClampTimeout(timeouts[run.JobId])
			lease := now.Add(max(time.Duration(timeout)*time.Second, minLease))
			if _, err = tx.Model(dao.SysJobRun.Table()).
				Where(columns.Id, run.Id).
				Data(do.SysJobRun{
					Status:         consts.RunStatusRunning,
					StartedAt:      now,
					ClaimedBy:      r.claimedBy,
					LeaseExpiresAt: lease,
				}).Update(); err != nil {
				return gerror.Wrapf(err, "mark run %d as running", run.Id)
			}
			claimed = append(claimed, claim{
				ID:             run.Id,
				JobID:          run.JobId,
				JobCode:        run.JobCode,
				TimeoutSeconds: timeout,
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return claimed, nil
}

// timeouts reads the timeout of each claimed job. It runs inside the claim
// transaction but locks no job row, so an operator editing a job cannot block a
// claim round.
func (r *Runner) timeouts(ctx context.Context, tx gdb.TX, queued []entity.SysJobRun) (map[int64]int, error) {
	columns := dao.SysJob.Columns()
	ids := make([]int64, 0, len(queued))
	seen := make(map[int64]struct{}, len(queued))
	for _, run := range queued {
		if _, ok := seen[run.JobId]; ok {
			continue
		}
		seen[run.JobId] = struct{}{}
		ids = append(ids, run.JobId)
	}
	var jobs []entity.SysJob
	if err := tx.Model(dao.SysJob.Table()).
		Fields(columns.Id, columns.TimeoutSeconds).
		WhereIn(columns.Id, ids).
		Scan(&jobs); err != nil {
		return nil, gerror.Wrap(err, "select job timeouts")
	}
	timeouts := make(map[int64]int, len(jobs))
	for _, job := range jobs {
		timeouts[job.Id] = job.TimeoutSeconds
	}
	return timeouts, nil
}

// terminalRunSQL writes the outcome of a run and releases its lease in one
// statement. The generated DO cannot express the lease release: claimed_by and
// lease_expires_at have to go back to NULL, and a DO object only carries the
// fields it sets.
var terminalRunSQL = "UPDATE " + dao.SysJobRun.Table() + " SET " +
	dao.SysJobRun.Columns().Status + " = ?, " +
	dao.SysJobRun.Columns().FinishedAt + " = ?, " +
	dao.SysJobRun.Columns().DurationMs + " = ?, " +
	dao.SysJobRun.Columns().ErrorMessage + " = ?, " +
	dao.SysJobRun.Columns().ResultSummary + " = ?, " +
	dao.SysJobRun.Columns().ClaimedBy + " = NULL, " +
	dao.SysJobRun.Columns().LeaseExpiresAt + " = NULL " +
	"WHERE " + dao.SysJobRun.Columns().Id + " = ?"

// execute runs one claimed execution and writes its terminal state back together
// with the job's last run summary.
func (r *Runner) execute(ctx context.Context, taken claim) {
	startedAt := gtime.Now()
	status, summary, message := r.run(ctx, taken)
	finishedAt := gtime.Now()
	durationMs := finishedAt.Sub(startedAt).Milliseconds()

	if _, err := g.DB().Exec(ctx, terminalRunSQL,
		status,
		finishedAt,
		durationMs,
		nullable(message),
		nullable(summary),
		taken.ID,
	); err != nil {
		g.Log().Errorf(ctx, "job %s: cannot record the result of run %d: %v", taken.JobCode, taken.ID, err)
		return
	}
	if _, err := dao.SysJob.Ctx(ctx).
		Data(do.SysJob{
			LastRunAt:      finishedAt,
			LastStatus:     status,
			LastDurationMs: durationMs,
		}).
		Where(dao.SysJob.Columns().Id, taken.JobID).
		Update(); err != nil {
		g.Log().Errorf(ctx, "job %s: cannot record its last run: %v", taken.JobCode, err)
	}
	if status == consts.RunStatusSuccess {
		g.Log().Debugf(ctx, "job %s: run %d succeeded in %dms", taken.JobCode, taken.ID, durationMs)
		return
	}
	g.Log().Warningf(ctx, "job %s: run %d ended as %s in %dms: %s", taken.JobCode, taken.ID, status, durationMs, message)
}

// run invokes the handler under its timeout and maps the outcome to a status.
func (r *Runner) run(ctx context.Context, taken claim) (status, summary, message string) {
	definition, ok := r.lookup(taken.JobCode)
	if !ok {
		return consts.RunStatusFailure, "", fmt.Sprintf("task %q is not registered in this build", taken.JobCode)
	}
	execCtx, cancel := context.WithTimeout(ctx, time.Duration(taken.TimeoutSeconds)*time.Second)
	defer cancel()
	summary, err := invoke(execCtx, definition.Handler)
	switch {
	case err == nil:
		return consts.RunStatusSuccess, summary, ""
	case errors.Is(execCtx.Err(), context.DeadlineExceeded):
		return consts.RunStatusTimeout, "", err.Error()
	default:
		return consts.RunStatusFailure, "", err.Error()
	}
}

// invoke runs a handler and converts a panic into an error. Only the panic value
// and the top stack frame are kept: a task's arguments may hold sensitive values
// and must never reach the execution record.
func invoke(ctx context.Context, handler task.Handler) (summary string, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = gerror.Newf("panic: %v (at %s)", recovered, topFrame())
		}
	}()
	return handler(ctx)
}

// topFrame names the function that panicked, skipping the three frames of this
// package's own recovery path.
func topFrame() string {
	pcs := make([]uintptr, 16)
	depth := runtime.Callers(3, pcs)
	if depth == 0 {
		return "unknown"
	}
	frame, _ := runtime.CallersFrames(pcs[:depth]).Next()
	if frame.Function == "" {
		return "unknown"
	}
	return frame.Function
}

// nullable keeps an empty value out of the update, so the column stays NULL
// instead of holding an empty string a reader has to special-case.
func nullable(value string) any {
	if value == "" {
		return nil
	}
	return value
}

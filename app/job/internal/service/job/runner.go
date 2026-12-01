package job

import (
	"context"
	"database/sql"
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
	// claimBatchSize caps how many runs one round takes, and how many lost leases
	// one round takes over. The next round picks up the rest.
	claimBatchSize = 8
	// minLease is the shortest lease a claimed run may hold, so a task configured
	// with a very short timeout still has time to write its result back.
	minLease = 60 * time.Second
	// recordTimeout bounds the detached write of a terminal state, so a database
	// that stops answering cannot hold shutdown open indefinitely.
	recordTimeout = 5 * time.Second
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

// jobSetting is what a claim decision reads from sys_job.
type jobSetting struct {
	TimeoutSeconds int
	OverlapPolicy  string
}

// allowsOverlap reports whether a second execution of the job may start while
// another one is still running. Only an explicit `skip` (and the `skip` default a
// missing row would have had) blocks it: a job row that disappeared must not turn
// into a stream of skipped triggers nobody can explain.
func (s jobSetting) allowsOverlap() bool {
	return s.OverlapPolicy != consts.OverlapSkip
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
	r.Round(ctx)
	ticker := time.NewTicker(claimInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.Round(ctx)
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

// Round runs one claim round: it takes over runs whose lease expired, then claims
// and starts what is queued.
//
// The order matters. A takeover frees its job for the claim that follows, so a
// crash costs one claim interval and a fresh trigger is not skipped behind a dead
// instance (spec acceptance 8). It is exported because it is the unit an
// integration test drives: waiting for Loop's ticker would make those tests slow
// and timing dependent, without testing anything extra.
func (r *Runner) Round(ctx context.Context) {
	if r.onTick != nil {
		r.onTick()
	}
	if err := r.reclaimExpired(ctx); err != nil && ctx.Err() == nil {
		// A failed takeover must not stop this round: the queue is still worth
		// claiming, and the next round retries the leases.
		g.Log().Warningf(ctx, "job: cannot take over expired leases: %v", err)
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
//
// A run of a job whose overlap policy is `skip` is dropped as `skipped` instead of
// claimed when the same job already has an execution in flight (spec decision 6).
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
		ids := jobIDs(queued)
		settings, err := r.settings(ctx, tx, ids)
		if err != nil {
			return err
		}
		running, err := r.runningJobs(ctx, tx, ids)
		if err != nil {
			return err
		}
		// started holds the jobs this transaction has already claimed. A batch can
		// carry two queued runs of the same job, and the first one is not visible as
		// `running` from inside this transaction until it commits, so it has to be
		// counted here or a single round would start both.
		started := make(map[int64]struct{}, len(ids))
		for _, run := range queued {
			setting := settings[run.JobId]
			if !setting.allowsOverlap() && (overlaps(running, run.JobId) || overlaps(started, run.JobId)) {
				if err = r.markOverlapped(tx, run.Id, now); err != nil {
					return err
				}
				g.Log().Debugf(ctx,
					"job %s: run %d skipped, the previous execution of this job is still running",
					run.JobCode, run.Id,
				)
				continue
			}
			timeout := task.ClampTimeout(setting.TimeoutSeconds)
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
			started[run.JobId] = struct{}{}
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

// settings reads the timeout and the overlap policy of every job in the batch in
// one query, and locks those rows for the rest of the transaction.
//
// The lock is what makes the overlap decision hold across instances. Two
// schedulers that each hold a queued run of the same job serialise on the job row,
// so the second one runs its decision after the first one committed and sees the
// `running` row it wrote. Rows are read in ascending id order to give every round
// the same lock order.
func (r *Runner) settings(ctx context.Context, tx gdb.TX, ids []int64) (map[int64]jobSetting, error) {
	columns := dao.SysJob.Columns()
	var jobs []entity.SysJob
	if err := tx.Model(dao.SysJob.Table()).
		Fields(columns.Id, columns.TimeoutSeconds, columns.OverlapPolicy).
		WhereIn(columns.Id, ids).
		OrderAsc(columns.Id).
		LockUpdate().
		Scan(&jobs); err != nil {
		return nil, gerror.Wrap(err, "select job settings")
	}
	settings := make(map[int64]jobSetting, len(jobs))
	for _, job := range jobs {
		settings[job.Id] = jobSetting{TimeoutSeconds: job.TimeoutSeconds, OverlapPolicy: job.OverlapPolicy}
	}
	return settings, nil
}

// runningJobs reports which of the batch's jobs have an execution in flight, in
// one query for the whole round. It runs after the job rows are locked, so it
// observes every claim that committed before this round: PostgreSQL takes a
// snapshot per statement, and MySQL takes its transaction snapshot at this first
// non-locking read, every earlier read of the transaction having been a locking
// one.
func (r *Runner) runningJobs(ctx context.Context, tx gdb.TX, ids []int64) (map[int64]struct{}, error) {
	columns := dao.SysJobRun.Columns()
	var rows []entity.SysJobRun
	if err := tx.Model(dao.SysJobRun.Table()).
		Fields(columns.JobId).
		Where(columns.Status, consts.RunStatusRunning).
		WhereIn(columns.JobId, ids).
		Group(columns.JobId).
		Scan(&rows); err != nil {
		return nil, gerror.Wrap(err, "select jobs that are running")
	}
	running := make(map[int64]struct{}, len(rows))
	for _, row := range rows {
		running[row.JobId] = struct{}{}
	}
	return running, nil
}

// markOverlapped closes a queued run that lost against its job's running
// execution. Nothing is released because nothing was taken, and the job's last-run
// summary keeps describing the execution that is actually in flight: a skipped
// trigger is not a result of the job.
func (r *Runner) markOverlapped(tx gdb.TX, runID int64, now *gtime.Time) error {
	if _, err := tx.Model(dao.SysJobRun.Table()).
		Where(dao.SysJobRun.Columns().Id, runID).
		Data(do.SysJobRun{
			Status:        consts.RunStatusSkipped,
			FinishedAt:    now,
			DurationMs:    0,
			ResultSummary: consts.OverlapSummary,
		}).Update(); err != nil {
		return gerror.Wrapf(err, "mark run %d as skipped", runID)
	}
	return nil
}

// reclaimExpired takes over runs whose lease died. An instance holds a lease while
// it executes a run, so a lease in the past means the instance is gone: the row
// would stay `running` forever and, with the default skip policy, block every
// later trigger of that job. Any instance may take those rows over, because the
// queue is the only shared state there is (ADR-0023).
func (r *Runner) reclaimExpired(ctx context.Context) error {
	columns := dao.SysJobRun.Columns()
	now := gtime.Now()
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var expired []entity.SysJobRun
		if err := tx.Model(dao.SysJobRun.Table()).
			Fields(columns.Id, columns.JobId, columns.JobCode, columns.StartedAt, columns.LeaseExpiresAt, columns.ClaimedBy).
			Where(columns.Status, consts.RunStatusRunning).
			WhereLT(columns.LeaseExpiresAt, now).
			OrderAsc(columns.LeaseExpiresAt).
			OrderAsc(columns.Id).
			Limit(claimBatchSize).
			LockUpdateSkipLocked().
			Scan(&expired); err != nil {
			return gerror.Wrap(err, "select runs whose lease expired")
		}
		// newest holds, per job, the taken-over run that best describes the job's
		// last execution, so a batch holding several expired runs of one job writes
		// its summary once and from the latest of them.
		newest := make(map[int64]entity.SysJobRun, len(expired))
		for _, run := range expired {
			durationMs := elapsedMs(run.StartedAt, now)
			taken, err := takeOverRun(tx, run.Id, now, durationMs)
			if err != nil {
				return err
			}
			if !taken {
				g.Log().Warningf(ctx,
					"job %s: run %d ended between selecting it as expired and taking it over; the instance reported first",
					run.JobCode, run.Id,
				)
				continue
			}
			g.Log().Warningf(ctx,
				"job %s: run %d lost its lease at %s (claimed by %q) and was taken over as failure after %dms",
				run.JobCode, run.Id, run.LeaseExpiresAt, run.ClaimedBy, durationMs,
			)
			if previous, ok := newest[run.JobId]; !ok || startedLater(run, previous) {
				newest[run.JobId] = run
			}
		}
		for jobID, run := range newest {
			if err := recordLastRun(tx.Model(dao.SysJob.Table()), jobID, now, consts.RunStatusFailure, elapsedMs(run.StartedAt, now)); err != nil {
				return err
			}
		}
		return nil
	})
}

// takeOverRun records a run whose instance disappeared as a failure, derives its
// duration from its start and releases the lease. It reports whether it took the
// row over: everything goes through the same compare-and-set as a normal
// completion, so a run that reported its own result in the meantime is left alone.
func takeOverRun(tx gdb.TX, runID int64, finishedAt *gtime.Time, durationMs int64) (bool, error) {
	result, err := tx.Exec(terminalRunSQL,
		consts.RunStatusFailure, finishedAt, durationMs, consts.LeaseExpiredMessage, nil, runID)
	if err != nil {
		return false, gerror.Wrapf(err, "take over run %d", runID)
	}
	return runChanged(result, runID)
}

// terminalRunSQL writes the outcome of a run and releases its lease in one
// statement. The generated DO cannot express the lease release: claimed_by and
// lease_expires_at have to go back to NULL, and a DO object only carries the
// fields it sets.
//
// The status predicate makes it a compare-and-set: only a run that is still
// `running` may be finalized, so an execution that finishes after another instance
// already took its run over cannot overwrite that record.
var terminalRunSQL = "UPDATE " + dao.SysJobRun.Table() + " SET " +
	dao.SysJobRun.Columns().Status + " = ?, " +
	dao.SysJobRun.Columns().FinishedAt + " = ?, " +
	dao.SysJobRun.Columns().DurationMs + " = ?, " +
	dao.SysJobRun.Columns().ErrorMessage + " = ?, " +
	dao.SysJobRun.Columns().ResultSummary + " = ?, " +
	dao.SysJobRun.Columns().ClaimedBy + " = NULL, " +
	dao.SysJobRun.Columns().LeaseExpiresAt + " = NULL " +
	"WHERE " + dao.SysJobRun.Columns().Id + " = ? " +
	"AND " + dao.SysJobRun.Columns().Status + " = '" + consts.RunStatusRunning + "'"

// execute runs one claimed execution and writes its terminal state back together
// with the job's last run summary.
func (r *Runner) execute(ctx context.Context, taken claim) {
	startedAt := gtime.Now()
	status, summary, message := r.run(ctx, taken)
	finishedAt := gtime.Now()
	durationMs := finishedAt.Sub(startedAt).Milliseconds()

	// The round's context dies with the process, and an execution that was
	// already running when shutdown began still owes a terminal record: writing
	// it under that context would trade a "running" row for an error line and
	// leave the run to the lease takeover. Detach the write, but keep a bound so
	// shutdown cannot hang on a stuck database.
	writeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), recordTimeout)
	defer cancel()

	result, err := g.DB().Exec(writeCtx, terminalRunSQL,
		status,
		finishedAt,
		durationMs,
		nullable(message),
		nullable(summary),
		taken.ID,
	)
	if err != nil {
		g.Log().Errorf(ctx, "job %s: cannot record the result of run %d: %v", taken.JobCode, taken.ID, err)
		return
	}
	written, err := runChanged(result, taken.ID)
	if err != nil {
		g.Log().Errorf(ctx, "job %s: %v", taken.JobCode, err)
		return
	}
	if !written {
		// The lease ran out while the handler was still working and another
		// instance took the run over as `lease expired`. That record stands; this
		// result only belongs in the log, so it is not silently lost.
		g.Log().Warningf(ctx,
			"job %s: run %d finished as %s in %dms after its lease had expired, so the takeover record stays: %s",
			taken.JobCode, taken.ID, status, durationMs, message,
		)
		return
	}
	if err = recordLastRun(dao.SysJob.Ctx(writeCtx), taken.JobID, finishedAt, status, durationMs); err != nil {
		g.Log().Errorf(ctx, "job %s: %v", taken.JobCode, err)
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

// recordLastRun writes what the job list shows for a job: when it last ran, how it
// ended and how long it took. It takes a model so a claim round can do it inside
// its transaction and an execution can do it on its own.
func recordLastRun(model *gdb.Model, jobID int64, finishedAt *gtime.Time, status string, durationMs int64) error {
	if _, err := model.
		Data(do.SysJob{
			LastRunAt:      finishedAt,
			LastStatus:     status,
			LastDurationMs: durationMs,
		}).
		Where(dao.SysJob.Columns().Id, jobID).
		Update(); err != nil {
		return gerror.Wrapf(err, "cannot record the last run of job %d", jobID)
	}
	return nil
}

// jobIDs returns the distinct job ids of a batch, so the round reads every job's
// settings and running state in one query each.
func jobIDs(runs []entity.SysJobRun) []int64 {
	ids := make([]int64, 0, len(runs))
	seen := make(map[int64]struct{}, len(runs))
	for _, run := range runs {
		if _, ok := seen[run.JobId]; ok {
			continue
		}
		seen[run.JobId] = struct{}{}
		ids = append(ids, run.JobId)
	}
	return ids
}

// overlaps reports whether id is in set.
func overlaps(set map[int64]struct{}, id int64) bool {
	_, ok := set[id]
	return ok
}

// startedLater reports whether a began after b, so one summary write per job uses
// the newest of several taken-over runs.
func startedLater(a, b entity.SysJobRun) bool {
	switch {
	case a.StartedAt == nil:
		return false
	case b.StartedAt == nil:
		return true
	default:
		return a.StartedAt.Time.After(b.StartedAt.Time)
	}
}

// elapsedMs derives how long a run has lasted from its start, so a taken-over
// record still reports the work it appears to have done. A missing or future start
// reports zero instead of a negative duration.
func elapsedMs(startedAt, now *gtime.Time) int64 {
	if startedAt == nil || startedAt.IsZero() {
		return 0
	}
	if elapsed := now.Time.Sub(startedAt.Time); elapsed > 0 {
		return elapsed.Milliseconds()
	}
	return 0
}

// runChanged reports whether a single-statement write touched the run. Everything
// written through terminalRunSQL is a compare-and-set, so "no row" is the answer to
// "someone else already finalized this run".
func runChanged(result sql.Result, runID int64) (bool, error) {
	affected, err := result.RowsAffected()
	if err != nil {
		return false, gerror.Wrapf(err, "cannot read whether run %d was written", runID)
	}
	return affected == 1, nil
}

// nullable keeps an empty value out of the update, so the column stays NULL
// instead of holding an empty string a reader has to special-case.
func nullable(value string) any {
	if value == "" {
		return nil
	}
	return value
}

//go:build integration

package integration_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/sword-demon/goframe-rbac-template/app/job/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/job/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/job/internal/model/do"
	"github.com/sword-demon/goframe-rbac-template/app/job/internal/model/entity"
	"github.com/sword-demon/goframe-rbac-template/app/job/internal/service/job"
)

const (
	// claimInterval is how often a driven scheduler runs a claim round. It matches
	// the production loop closely enough to keep the races realistic.
	claimInterval = 50 * time.Millisecond
	// pollInterval is how often a test samples the database.
	pollInterval = 20 * time.Millisecond
	// waitTimeout bounds every wait, so a broken implementation fails the test
	// instead of hanging it.
	waitTimeout = 90 * time.Second
	// drainQuiet is how long a finished scenario waits before its rounds are
	// cancelled: a round in flight commits instead of dying with the context.
	drainQuiet = 200 * time.Millisecond
)

// jobOf returns the sys_job row of a registered task.
func jobOf(t *testing.T, code string) entity.SysJob {
	t.Helper()
	var row entity.SysJob
	columns := dao.SysJob.Columns()
	if err := dao.SysJob.Ctx(context.Background()).Where(columns.Code, code).Scan(&row); err != nil {
		t.Fatalf("read sys_job %s: %v", code, err)
	}
	if row.Id == 0 {
		t.Fatalf("sys_job has no row for %s", code)
	}
	return row
}

// setOverlapPolicy changes the overlap policy the way an operator would, through
// sys_job: the runners read it at claim time, so no restart is involved.
func setOverlapPolicy(t *testing.T, code, policy string) {
	t.Helper()
	_, err := dao.SysJob.Ctx(context.Background()).
		Data(do.SysJob{OverlapPolicy: policy}).
		Where(dao.SysJob.Columns().Id, jobOf(t, code).Id).
		Update()
	if err != nil {
		t.Fatalf("set the overlap policy of %s to %s: %v", code, policy, err)
	}
}

// drainQueue closes out anything still queued or running when a scenario ends.
//
// The suite shares one database, and a leftover row would be claimed by the next
// scenario's runners: its handler would run again, its id would show up in counts
// that belong to another test, and an unfinished row of the job under test would
// turn the next overlap scenario into a skip. Each scenario therefore leaves an
// empty queue behind, whatever it asserted.
func drainQueue(t *testing.T) {
	t.Helper()
	if _, err := g.DB().Exec(context.Background(),
		"UPDATE "+dao.SysJobRun.Table()+" SET "+
			dao.SysJobRun.Columns().Status+" = ?, "+
			dao.SysJobRun.Columns().FinishedAt+" = ?, "+
			dao.SysJobRun.Columns().ErrorMessage+" = ?, "+
			dao.SysJobRun.Columns().ClaimedBy+" = NULL, "+
			dao.SysJobRun.Columns().LeaseExpiresAt+" = NULL "+
			"WHERE "+dao.SysJobRun.Columns().Status+" IN (?, ?)",
		consts.RunStatusFailure, gtime.Now(), "superseded by a later scenario",
		consts.RunStatusQueued, consts.RunStatusRunning,
	); err != nil {
		t.Errorf("drain the queue: %v", err)
	}
}

// enqueue records count triggers of a job, as the cron entry or a manual trigger
// does, and returns their ids.
func enqueue(t *testing.T, code string, count int) []int64 {
	t.Helper()
	t.Cleanup(func() { drainQueue(t) })
	jobRow := jobOf(t, code)
	ids := make([]int64, 0, count)
	for range count {
		id, err := service.Enqueue(context.Background(), jobRow.Id, code, consts.TriggerSchedule, 0)
		if err != nil {
			t.Fatalf("enqueue a run of %s: %v", code, err)
		}
		ids = append(ids, id)
	}
	return ids
}

// runOf returns one execution record.
func runOf(t *testing.T, id int64) entity.SysJobRun {
	t.Helper()
	var row entity.SysJobRun
	if err := dao.SysJobRun.Ctx(context.Background()).
		Where(dao.SysJobRun.Columns().Id, id).
		Scan(&row); err != nil {
		t.Fatalf("read sys_job_run %d: %v", id, err)
	}
	if row.Id == 0 {
		t.Fatalf("sys_job_run has no row %d", id)
	}
	return row
}

// runsOf returns the execution records of a job, oldest first.
func runsOf(t *testing.T, code string) []entity.SysJobRun {
	t.Helper()
	var rows []entity.SysJobRun
	columns := dao.SysJobRun.Columns()
	if err := dao.SysJobRun.Ctx(context.Background()).
		Where(columns.JobId, jobOf(t, code).Id).
		OrderAsc(columns.Id).
		Scan(&rows); err != nil {
		t.Fatalf("read the runs of %s: %v", code, err)
	}
	return rows
}

// lastRunID returns the highest execution record id of a job. A scenario takes it
// before injecting its triggers, so it can talk about "the records I created"
// instead of every record the job ever had.
func lastRunID(t *testing.T, code string) int64 {
	t.Helper()
	columns := dao.SysJobRun.Columns()
	value, err := dao.SysJobRun.Ctx(context.Background()).
		Where(columns.JobId, jobOf(t, code).Id).
		OrderDesc(columns.Id).
		Value(columns.Id)
	if err != nil {
		t.Fatalf("read the last run id of %s: %v", code, err)
	}
	return value.Int64()
}

// runsSince returns the execution records of a job created after mark, oldest first.
func runsSince(t *testing.T, code string, mark int64) []entity.SysJobRun {
	t.Helper()
	var rows []entity.SysJobRun
	columns := dao.SysJobRun.Columns()
	if err := dao.SysJobRun.Ctx(context.Background()).
		Where(columns.JobId, jobOf(t, code).Id).
		WhereGT(columns.Id, mark).
		OrderAsc(columns.Id).
		Scan(&rows); err != nil {
		t.Fatalf("read the new runs of %s: %v", code, err)
	}
	return rows
}

// countStatus returns how many records of a job are in status.
func countStatus(t *testing.T, code, status string) int {
	t.Helper()
	columns := dao.SysJobRun.Columns()
	count, err := dao.SysJobRun.Ctx(context.Background()).
		Where(columns.JobId, jobOf(t, code).Id).
		Where(columns.Status, status).
		Count()
	if err != nil {
		t.Fatalf("count %s runs of %s: %v", status, code, err)
	}
	return count
}

// runningCount returns how many records of a job are `running` right now.
func runningCount(t *testing.T, jobID int64) int {
	t.Helper()
	count, err := runningCountNow(jobID)
	if err != nil {
		t.Fatalf("count running runs of job %d: %v", jobID, err)
	}
	return count
}

// runningCountNow is runningCount without a *testing.T, so the sampler can poll
// from its own goroutine.
func runningCountNow(jobID int64) (int, error) {
	columns := dao.SysJobRun.Columns()
	return dao.SysJobRun.Ctx(context.Background()).
		Where(columns.JobId, jobID).
		Where(columns.Status, consts.RunStatusRunning).
		Count()
}

// waitFor polls condition until it holds and fails the test with what instead.
func waitFor(t *testing.T, what string, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(waitTimeout)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(pollInterval)
	}
	t.Fatalf("timed out waiting for %s", what)
}

// waitForStatuses waits until every given run reached a terminal status.
func waitForStatuses(t *testing.T, ids []int64) {
	t.Helper()
	waitFor(t, "every injected run to reach a terminal status", func() bool {
		for _, id := range ids {
			if !isTerminal(runOf(t, id).Status) {
				return false
			}
		}
		return true
	})
}

// isTerminal reports whether a status is one a record never leaves.
func isTerminal(status string) bool {
	for _, terminal := range consts.TerminalRunStatuses {
		if status == terminal {
			return true
		}
	}
	return false
}

// plantRunning writes the record another instance would hold while it executes: a
// `running` row with a claim of its own. startedAgo says when it began, leaseOffset
// when its lease expires — negative meaning the lease is already in the past, which
// is what a crashed instance leaves behind.
func plantRunning(t *testing.T, code string, startedAgo, leaseOffset time.Duration) int64 {
	t.Helper()
	t.Cleanup(func() { drainQueue(t) })
	jobRow := jobOf(t, code)
	now := gtime.Now()
	id, err := dao.SysJobRun.Ctx(context.Background()).Data(do.SysJobRun{
		JobId:          jobRow.Id,
		JobCode:        jobRow.Code,
		TriggerType:    consts.TriggerSchedule,
		Status:         consts.RunStatusRunning,
		QueuedAt:       now.Add(-(startedAgo + time.Second)),
		StartedAt:      now.Add(-startedAgo),
		ClaimedBy:      "gone-instance/4242",
		LeaseExpiresAt: now.Add(leaseOffset),
	}).InsertAndGetId()
	if err != nil {
		t.Fatalf("plant a running record for %s: %v", code, err)
	}
	return id
}

// expireLease moves a live claim's lease into the past, which is what a killed
// instance effectively does to its own records.
func expireLease(t *testing.T, id int64) {
	t.Helper()
	_, err := dao.SysJobRun.Ctx(context.Background()).
		Data(do.SysJobRun{LeaseExpiresAt: gtime.Now().Add(-time.Second)}).
		Where(dao.SysJobRun.Columns().Id, id).
		Update()
	if err != nil {
		t.Fatalf("expire the lease of run %d: %v", id, err)
	}
}

// driveContinuously runs one claim round per runner every interval until the
// returned function is called: two driven runners are two scheduler instances
// sharing one queue.
func driveContinuously(t *testing.T, runners ...*job.Runner) (stop func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	for _, runner := range runners {
		wg.Add(1)
		go func(runner *job.Runner) {
			defer wg.Done()
			for {
				runner.Round(ctx)
				select {
				case <-ctx.Done():
					return
				case <-time.After(claimInterval):
				}
			}
		}(runner)
	}
	return func() {
		// A round in flight must finish before its context dies: cancelling in the
		// middle of a claim would leave the record half written.
		time.Sleep(drainQuiet)
		cancel()
		wg.Wait()
		for _, runner := range runners {
			if !runner.Wait(waitTimeout) {
				t.Errorf("a driven runner still had executions in flight after the drain")
			}
		}
	}
}

// round runs exactly one claim round, which is the unit the real loop repeats.
func round(t *testing.T, runner *job.Runner) {
	t.Helper()
	runner.Round(context.Background())
}

// runningWatch samples how many records of a job are `running` and keeps the peak.
// It is what turns "the second trigger was skipped" into "two executions never ran
// at the same time".
type runningWatch struct {
	peak atomic.Int64
	stop chan struct{}
	done chan struct{}
	once sync.Once
}

// watchRunning starts sampling the running records of a job.
func watchRunning(t *testing.T, code string) *runningWatch {
	t.Helper()
	jobID := jobOf(t, code).Id
	watch := &runningWatch{stop: make(chan struct{}), done: make(chan struct{})}
	go func() {
		defer close(watch.done)
		for {
			if count, err := runningCountNow(jobID); err == nil && int64(count) > watch.peak.Load() {
				watch.peak.Store(int64(count))
			}
			select {
			case <-watch.stop:
				return
			case <-time.After(pollInterval):
			}
		}
	}()
	return watch
}

// Peak returns the highest number of concurrent `running` records observed.
func (w *runningWatch) Peak() int {
	return int(w.peak.Load())
}

// Stop ends the sampling and waits for the sampler to exit.
func (w *runningWatch) Stop() {
	w.once.Do(func() { close(w.stop) })
	<-w.done
}

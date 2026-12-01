//go:build integration

package integration_test

import (
	"testing"
	"time"

	"github.com/sword-demon/goframe-rbac-template/app/job/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/job/internal/model/entity"
	"github.com/sword-demon/goframe-rbac-template/app/job/internal/service/job"
)

// TestSkipPolicyDropsTheOverlappingTrigger is acceptance item 5 for the default
// policy: a trigger that arrives while the previous execution of the same job is
// still running is recorded as `skipped`, and the job never has two executions in
// flight.
//
// Two runners drive the queue, so the decision has to hold between instances and not
// only between two records of one batch.
func TestSkipPolicyDropsTheOverlappingTrigger(t *testing.T) {
	executions.reset()
	setOverlapPolicy(t, slowTask, consts.OverlapSkip)
	mark := lastRunID(t, slowTask)
	ids := enqueue(t, slowTask, 2)

	watch := watchRunning(t, slowTask)
	first, second := job.NewRunner(service, nil), job.NewRunner(service, nil)
	stop := driveContinuously(t, first, second)
	waitForStatuses(t, ids)
	stop()
	watch.Stop()

	created := runsSince(t, slowTask, mark)
	if got := tally(created)[consts.RunStatusSuccess]; got != 1 {
		t.Errorf("success records = %d, want 1", got)
	}
	if got := tally(created)[consts.RunStatusSkipped]; got != 1 {
		t.Errorf("skipped records = %d, want 1", got)
	}
	if len(created) != 2 {
		t.Errorf("records created = %d, want 2", len(created))
	}
	if got := executions.count(slowTask); got != 1 {
		t.Errorf("handler invocations = %d, want 1: the overlapping trigger must not execute", got)
	}
	if peak := watch.Peak(); peak > 1 {
		t.Errorf("concurrent `running` records for the job peaked at %d, want at most 1", peak)
	}

	// The skipped record is a finished record with a readable reason: an operator
	// has to be able to tell it from a failure.
	for _, run := range created {
		if run.Status != consts.RunStatusSkipped {
			continue
		}
		if run.ResultSummary != consts.OverlapSummary {
			t.Errorf("skipped record %d has result_summary %q, want %q", run.Id, run.ResultSummary, consts.OverlapSummary)
		}
		if run.FinishedAt == nil {
			t.Errorf("skipped record %d has no finished_at", run.Id)
		}
		if run.DurationMs != 0 {
			t.Errorf("skipped record %d has duration_ms %d, want 0: it never executed", run.Id, run.DurationMs)
		}
		if run.ClaimedBy != "" || run.LeaseExpiresAt != nil {
			t.Errorf("skipped record %d holds a claim (%q, %v), want none", run.Id, run.ClaimedBy, run.LeaseExpiresAt)
		}
		t.Logf("skipped record %d: status=%s result_summary=%q duration_ms=%d finished_at=%v",
			run.Id, run.Status, run.ResultSummary, run.DurationMs, run.FinishedAt)
	}

	// The job's summary keeps describing the execution that really ran.
	waitFor(t, "the job summary to report the execution that ran", func() bool {
		return jobOf(t, slowTask).LastStatus == consts.RunStatusSuccess
	})
}

// TestAllowPolicyRunsTwoExecutionsAtOnce is the other half of acceptance item 5:
// with overlap_policy=allow the same two triggers both execute, and the job holds
// two `running` records while they do.
func TestAllowPolicyRunsTwoExecutionsAtOnce(t *testing.T) {
	executions.reset()
	setOverlapPolicy(t, slowTask, consts.OverlapAllow)
	mark := lastRunID(t, slowTask)
	ids := enqueue(t, slowTask, 2)

	watch := watchRunning(t, slowTask)
	first, second := job.NewRunner(service, nil), job.NewRunner(service, nil)
	stop := driveContinuously(t, first, second)
	waitForStatuses(t, ids)
	stop()
	watch.Stop()

	created := runsSince(t, slowTask, mark)
	for _, run := range created {
		if run.Status != consts.RunStatusSuccess {
			t.Errorf("record %d ended as %s (%s), want success", run.Id, run.Status, run.ErrorMessage)
		}
	}
	if len(created) != 2 {
		t.Errorf("records created = %d, want 2", len(created))
	}
	if got := executions.count(slowTask); got != 2 {
		t.Errorf("handler invocations = %d, want 2", got)
	}
	if peak := watch.Peak(); peak != 2 {
		t.Errorf("concurrent `running` records for the job peaked at %d, want 2", peak)
	}
	if peak := executions.maxInFlight(slowTask); peak != 2 {
		t.Errorf("handler invocations in flight peaked at %d, want 2", peak)
	}
	t.Logf("allow policy: %d concurrent `running` records, %d handler invocations in flight",
		watch.Peak(), executions.maxInFlight(slowTask))
}

// TestSkipPolicySeesAnExecutionFromAnotherInstance proves the decision comes from
// the queue and not from local memory: a `running` record written by an instance
// this process knows nothing about is enough to drop the trigger, and that record is
// left alone because its lease is still valid.
func TestSkipPolicySeesAnExecutionFromAnotherInstance(t *testing.T) {
	executions.reset()
	setOverlapPolicy(t, fastTask, consts.OverlapSkip)

	running := plantRunning(t, fastTask, 2*time.Second, time.Minute)
	ids := enqueue(t, fastTask, 1)

	round(t, job.NewRunner(service, nil))

	run := runOf(t, ids[0])
	if run.Status != consts.RunStatusSkipped {
		t.Fatalf("record %d is %s, want skipped: the running execution of the other instance was not seen",
			run.Id, run.Status)
	}
	if run.ResultSummary != consts.OverlapSummary {
		t.Errorf("result_summary = %q, want %q", run.ResultSummary, consts.OverlapSummary)
	}
	if got := executions.count(fastTask); got != 0 {
		t.Errorf("handler invocations = %d, want 0", got)
	}
	if got := runOf(t, running).Status; got != consts.RunStatusRunning {
		t.Errorf("the live record of the other instance is %s, want running: it was not ours to touch", got)
	}
}

// tally counts records by status.
func tally(runs []entity.SysJobRun) map[string]int {
	counts := make(map[string]int, len(runs))
	for _, run := range runs {
		counts[run.Status]++
	}
	return counts
}

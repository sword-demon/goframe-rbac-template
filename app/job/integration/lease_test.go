//go:build integration

package integration_test

import (
	"testing"
	"time"

	"github.com/sword-demon/goframe-rbac-template/app/job/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/job/internal/service/job"
)

// TestExpiredLeaseIsTakenOver is acceptance item 8: a `running` record whose lease
// is in the past belongs to an instance that died, so the next claim round turns it
// into a `failure` with a readable reason, updates the job summary, and frees the job
// for its next trigger.
func TestExpiredLeaseIsTakenOver(t *testing.T) {
	executions.reset()
	setOverlapPolicy(t, fastTask, consts.OverlapSkip)
	const startedAgo = 30 * time.Second

	// Started half a minute ago, lease expired five seconds ago: the instance that
	// wrote it is gone.
	id := plantRunning(t, fastTask, startedAgo, -5*time.Second)
	before := runOf(t, id)
	t.Logf("planted record %d before the round: status=%s error_message=%q claimed_by=%q lease_expires_at=%v",
		id, before.Status, before.ErrorMessage, before.ClaimedBy, before.LeaseExpiresAt)

	runner := job.NewRunner(service, nil)
	round(t, runner)

	after := runOf(t, id)
	t.Logf("record %d after one round: status=%s error_message=%q duration_ms=%d finished_at=%v claimed_by=%q lease_expires_at=%v",
		id, after.Status, after.ErrorMessage, after.DurationMs, after.FinishedAt, after.ClaimedBy, after.LeaseExpiresAt)

	if after.Status != consts.RunStatusFailure {
		t.Fatalf("record %d is %s after one round, want failure", id, after.Status)
	}
	if after.ErrorMessage != consts.LeaseExpiredMessage {
		t.Errorf("error_message = %q, want %q", after.ErrorMessage, consts.LeaseExpiredMessage)
	}
	if after.FinishedAt == nil {
		t.Errorf("record %d has no finished_at", id)
	}
	if after.DurationMs < 25_000 || after.DurationMs > 40_000 {
		t.Errorf("duration_ms = %d, want it derived from started_at (~%s)", after.DurationMs, startedAgo)
	}
	if after.ClaimedBy != "" || after.LeaseExpiresAt != nil {
		t.Errorf("record %d still holds the dead lease (%q, %v)", id, after.ClaimedBy, after.LeaseExpiresAt)
	}

	// The takeover is a real execution outcome for the job, not just a row edit: the
	// last-run summary an operator sees has to say so.
	summary := jobOf(t, fastTask)
	if summary.LastStatus != consts.RunStatusFailure {
		t.Errorf("job last_status = %q, want failure", summary.LastStatus)
	}
	if summary.LastRunAt == nil {
		t.Errorf("job last_run_at is empty after the takeover")
	}
	if summary.LastDurationMs < 25_000 || summary.LastDurationMs > 40_000 {
		t.Errorf("job last_duration_ms = %d, want it derived from started_at (~%s)", summary.LastDurationMs, startedAgo)
	}

	// Nothing was executed on behalf of the dead record: a takeover reports, it does
	// not run the task again.
	if got := executions.count(fastTask); got != 0 {
		t.Errorf("handler invocations = %d, want 0: a takeover must not execute the task", got)
	}

	// And the job is schedulable again: the freed record does not block the trigger
	// that follows it.
	fresh := enqueue(t, fastTask, 1)
	round(t, runner)
	waitFor(t, "the trigger after the takeover to succeed", func() bool {
		return runOf(t, fresh[0]).Status == consts.RunStatusSuccess
	})
	if !runner.Wait(waitTimeout) {
		t.Error("the runner did not finish its execution")
	}
	if got := executions.count(fastTask); got != 1 {
		t.Errorf("handler invocations = %d, want 1 (the fresh trigger only)", got)
	}
}

// TestLateResultCannotOverwriteTheTakeover covers the other side of acceptance item
// 8: an execution that is still running when its lease is declared dead must not
// overwrite the record that was taken over. The terminal write is a compare-and-set
// on status='running', so the late result is logged instead of silently landing.
func TestLateResultCannotOverwriteTheTakeover(t *testing.T) {
	executions.reset()
	setOverlapPolicy(t, slowTask, consts.OverlapSkip)

	ids := enqueue(t, slowTask, 1)
	runner := job.NewRunner(service, nil)
	round(t, runner)
	if got := runOf(t, ids[0]).Status; got != consts.RunStatusRunning {
		t.Fatalf("the injected run is %s, want running", got)
	}

	// The instance loses its lease while its handler is still working — what a
	// network partition longer than the lease looks like.
	expireLease(t, ids[0])
	round(t, runner)

	takenOver := runOf(t, ids[0])
	if takenOver.Status != consts.RunStatusFailure || takenOver.ErrorMessage != consts.LeaseExpiredMessage {
		t.Fatalf("record %d is %s (%q) after the takeover, want failure with %q",
			ids[0], takenOver.Status, takenOver.ErrorMessage, consts.LeaseExpiredMessage)
	}
	t.Logf("record %d taken over while its handler was still running: status=%s error_message=%q",
		ids[0], takenOver.Status, takenOver.ErrorMessage)

	// The handler now finishes, five seconds in. Its result must be dropped.
	if !runner.Wait(waitTimeout) {
		t.Fatal("the handler never finished")
	}
	if got := executions.count(slowTask); got != 1 {
		t.Errorf("handler invocations = %d, want 1: the handler did run, its result was discarded", got)
	}
	late := runOf(t, ids[0])
	if late.Status != consts.RunStatusFailure || late.ErrorMessage != consts.LeaseExpiredMessage {
		t.Errorf("record %d is %s (%q) after the late result, want the takeover record to stand",
			ids[0], late.Status, late.ErrorMessage)
	}
	if summary := jobOf(t, slowTask); summary.LastStatus != consts.RunStatusFailure {
		t.Errorf("job last_status = %q, want failure: the late success leaked into the summary", summary.LastStatus)
	}
}

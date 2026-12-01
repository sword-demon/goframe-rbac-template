//go:build integration

package integration_test

import (
	"strings"
	"testing"
	"time"

	"github.com/sword-demon/goframe-rbac-template/app/job/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/job/internal/service/job"
)

// TestPanicIsRecordedAsFailureWithoutTaskArguments is acceptance item 7 for panics:
// the record ends `failure` with the panic summary, and it carries nothing the task
// was working with.
func TestPanicIsRecordedAsFailureWithoutTaskArguments(t *testing.T) {
	executions.reset()
	ids := enqueue(t, panicTask, 1)

	runner := job.NewRunner(service, nil)
	stop := driveContinuously(t, runner)
	waitForStatuses(t, ids)
	stop()

	run := runOf(t, ids[0])
	if run.Status != consts.RunStatusFailure {
		t.Fatalf("run %d ended as %s, want failure", run.Id, run.Status)
	}
	if !strings.Contains(run.ErrorMessage, "panic:") {
		t.Errorf("error_message = %q, want it to carry the panic summary", run.ErrorMessage)
	}
	if !strings.Contains(run.ErrorMessage, panicSentinel) {
		t.Errorf("error_message = %q, want it to carry the panic value %q", run.ErrorMessage, panicSentinel)
	}
	if strings.Contains(run.ErrorMessage, panicArgument) {
		t.Errorf("error_message leaked a task argument: %q", run.ErrorMessage)
	}
	if run.FinishedAt == nil {
		t.Errorf("run %d has no finished_at", run.Id)
	}
	if run.ClaimedBy != "" || run.LeaseExpiresAt != nil {
		t.Errorf("finished run %d still holds a claim (%q, %v)", run.Id, run.ClaimedBy, run.LeaseExpiresAt)
	}
	t.Logf("panic record: status=%s error_message=%q", run.Status, run.ErrorMessage)

	waitFor(t, "the job summary to report the failure", func() bool {
		return jobOf(t, panicTask).LastStatus == consts.RunStatusFailure
	})
}

// TestTimeoutIsRecordedNearTheDeadline is acceptance item 7 for timeouts: the record
// ends `timeout` around its configured deadline, and the job is still schedulable
// afterwards.
func TestTimeoutIsRecordedNearTheDeadline(t *testing.T) {
	executions.reset()
	// The scenario measures the timeout of the row, so it reads it rather than
	// assuming the registry default reached the database.
	row := jobOf(t, timeoutTask)
	limit := time.Duration(row.TimeoutSeconds) * time.Second
	if row.TimeoutSeconds != consts.MinTimeoutSeconds {
		t.Fatalf("timeout_seconds of %s = %d, want %d", timeoutTask, row.TimeoutSeconds, consts.MinTimeoutSeconds)
	}

	ids := enqueue(t, timeoutTask, 1)
	runner := job.NewRunner(service, nil)
	stop := driveContinuously(t, runner)
	waitForStatuses(t, ids)
	stop()

	run := runOf(t, ids[0])
	if run.Status != consts.RunStatusTimeout {
		t.Fatalf("run %d ended as %s, want timeout", run.Id, run.Status)
	}
	if run.StartedAt == nil || run.FinishedAt == nil {
		t.Fatalf("run %d has no start or end: %v / %v", run.Id, run.StartedAt, run.FinishedAt)
	}
	elapsed := run.FinishedAt.Time.Sub(run.StartedAt.Time)
	t.Logf("timeout record: started=%s finished=%s elapsed=%s duration_ms=%d",
		run.StartedAt.Layout("15:04:05.000"), run.FinishedAt.Layout("15:04:05.000"), elapsed, run.DurationMs)
	if elapsed < limit-2*time.Second {
		t.Errorf("run %d ended after %s, before its %s timeout", run.Id, elapsed, limit)
	}
	if elapsed > limit+8*time.Second {
		t.Errorf("run %d ended after %s, well past its %s timeout", run.Id, elapsed, limit)
	}
	if gap := elapsed - time.Duration(run.DurationMs)*time.Millisecond; gap > 2*time.Second || gap < -2*time.Second {
		t.Errorf("duration_ms %d disagrees with the %s the record spans", run.DurationMs, elapsed)
	}

	// A timed out run must not wedge the queue: the next trigger of the same job is
	// claimed by the very next round, which the default skip policy would refuse if
	// the timed out record still looked running.
	next := enqueue(t, timeoutTask, 1)
	recovery := job.NewRunner(service, nil)
	round(t, recovery)
	if got := runOf(t, next[0]).Status; got != consts.RunStatusRunning {
		t.Errorf("the trigger after a timeout is %s, want running: the queue did not recover", got)
	}
	waitFor(t, "the trigger after the timeout to finish", func() bool {
		return isTerminal(runOf(t, next[0]).Status)
	})
	if !recovery.Wait(waitTimeout) {
		t.Error("the runner did not finish the trigger that followed the timeout")
	}
	if got := runOf(t, next[0]).Status; got != consts.RunStatusTimeout {
		t.Errorf("the trigger after the timeout ended as %s, want timeout", got)
	}
}

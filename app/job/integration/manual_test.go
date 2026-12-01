//go:build integration

package integration_test

import (
	"context"
	"testing"
	"time"

	"github.com/sword-demon/goframe-rbac-template/app/job/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/job/internal/service/job"
)

// manualOperator is the admin account the manual triggers below are recorded for.
const manualOperator = int64(4242)

// TestManualTriggerIsClaimedAndKeepsItsOrigin is acceptance item 4 of the spec on
// the scheduler's side: a row the admin API wrote as `manual` is claimed by the
// ordinary claim loop — it selects by status, not by trigger type — and the finished
// record still says who asked for it.
//
// The record is written through the same Enqueue the cron entry uses, i.e. exactly
// what `POST /jobs/{id}/run` inserts, so the assertion is about the queue and not
// about the test's own INSERT.
func TestManualTriggerIsClaimedAndKeepsItsOrigin(t *testing.T) {
	executions.reset()
	setOverlapPolicy(t, fastTask, consts.OverlapSkip)
	mark := lastRunID(t, fastTask)

	id := enqueueManual(t, fastTask, manualOperator)
	queued := runOf(t, id)
	if queued.Status != consts.RunStatusQueued {
		t.Fatalf("the manual trigger landed as %s, want queued", queued.Status)
	}
	if queued.TriggerType != consts.TriggerManual || queued.OperatorId != manualOperator {
		t.Fatalf("the manual trigger was recorded as %s/%d, want manual/%d",
			queued.TriggerType, queued.OperatorId, manualOperator)
	}
	if queued.QueuedAt == nil {
		t.Fatal("the manual trigger has no queued_at")
	}

	// One round is all it takes: the claim loop reads queued rows and does not care
	// how they got there.
	round(t, job.NewRunner(service, nil))
	waitFor(t, "the manual run to reach a terminal status", func() bool {
		return isTerminal(runOf(t, id).Status)
	})

	finished := runOf(t, id)
	if finished.Status != consts.RunStatusSuccess {
		t.Fatalf("the manual run ended as %s (%s), want success", finished.Status, finished.ErrorMessage)
	}
	// The origin survives the claim and the terminal write: the run history is also
	// the answer to "who ran this", so losing either column would be a lie.
	if finished.TriggerType != consts.TriggerManual {
		t.Errorf("trigger_type = %q after the execution, want %q", finished.TriggerType, consts.TriggerManual)
	}
	if finished.OperatorId != manualOperator {
		t.Errorf("operator_id = %d after the execution, want %d", finished.OperatorId, manualOperator)
	}
	if finished.ClaimedBy != "" || finished.LeaseExpiresAt != nil {
		t.Errorf("finished run holds claimed_by=%q lease=%v, want the claim released", finished.ClaimedBy, finished.LeaseExpiresAt)
	}
	if finished.StartedAt == nil || finished.FinishedAt == nil {
		t.Errorf("finished run is missing started_at (%v) or finished_at (%v)", finished.StartedAt, finished.FinishedAt)
	}
	if finished.Attempt != 1 {
		t.Errorf("attempt = %d, want 1", finished.Attempt)
	}
	if created := runsSince(t, fastTask, mark); len(created) != 1 {
		t.Errorf("records created = %d, want exactly the one manual trigger", len(created))
	}
	if got := executions.count(fastTask); got != 1 {
		t.Errorf("handler invocations = %d, want 1", got)
	}

	// The job's last-run summary follows the manual run the way it follows a
	// scheduled one, which is what the list column shows to the operator.
	waitFor(t, "the job summary to report the manual run", func() bool {
		return jobOf(t, fastTask).LastStatus == consts.RunStatusSuccess
	})
	t.Logf("manual run %d of %d: queued %s -> started %s -> finished %s (%dms, operator %d)",
		finished.Id, finished.JobId, finished.QueuedAt, finished.StartedAt, finished.FinishedAt,
		finished.DurationMs, finished.OperatorId)
}

// TestManualTriggerHonoursTheOverlapPolicy covers the "click run twice" acceptance:
// the overlap decision is taken from the job's policy and the queue alone, so a
// manual trigger that arrives while the job is still executing is recorded as
// skipped with the overlap reason — it does not queue behind the running execution,
// and it does not start a second one.
func TestManualTriggerHonoursTheOverlapPolicy(t *testing.T) {
	executions.reset()
	setOverlapPolicy(t, slowTask, consts.OverlapSkip)

	running := plantRunning(t, slowTask, time.Second, time.Minute)
	id := enqueueManual(t, slowTask, manualOperator)
	round(t, job.NewRunner(service, nil))

	run := runOf(t, id)
	if run.Status != consts.RunStatusSkipped {
		t.Fatalf("the manual trigger is %s, want skipped: the job was already running", run.Status)
	}
	if run.ResultSummary != consts.OverlapSummary {
		t.Errorf("result_summary = %q, want %q", run.ResultSummary, consts.OverlapSummary)
	}
	if run.TriggerType != consts.TriggerManual || run.OperatorId != manualOperator {
		t.Errorf("skipped record is %s/%d, want manual/%d: the origin is kept even when nothing ran",
			run.TriggerType, run.OperatorId, manualOperator)
	}
	if run.FinishedAt == nil {
		t.Error("skipped record has no finished_at")
	}
	if got := executions.count(slowTask); got != 0 {
		t.Errorf("handler invocations = %d, want 0", got)
	}
	if got := runOf(t, running).Status; got != consts.RunStatusRunning {
		t.Errorf("the live record of the other instance is %s, want running", got)
	}
}

// enqueueManual records a trigger the way `POST /jobs/{id}/run` does: a queued row
// marked manual and attributed to the operator who asked for it.
func enqueueManual(t *testing.T, code string, operatorID int64) int64 {
	t.Helper()
	t.Cleanup(func() { drainQueue(t) })
	jobRow := jobOf(t, code)
	id, err := service.Enqueue(context.Background(), jobRow.Id, code, consts.TriggerManual, operatorID)
	if err != nil {
		t.Fatalf("enqueue a manual run of %s: %v", code, err)
	}
	if id == 0 {
		t.Fatalf("enqueue a manual run of %s returned no id", code)
	}
	return id
}

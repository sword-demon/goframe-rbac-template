//go:build integration

package integration_test

import (
	"testing"

	"github.com/sword-demon/goframe-rbac-template/app/job/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/job/internal/service/job"
)

// TestQueuedRunIsExecutedOnceAcrossReplicas is acceptance item 6: two scheduler
// instances running side by side claim the same queued record once and only once.
//
// The proof is threefold: every injected record ended `success`, the handler bodies
// ran exactly as often as there were records, and the job holds no record beyond the
// injected ones — so nothing ran twice and nothing was dropped.
func TestQueuedRunIsExecutedOnceAcrossReplicas(t *testing.T) {
	executions.reset()
	// Overlap is not what this scenario measures: allowing it keeps every record a
	// candidate for both instances instead of turning the extras into skips.
	setOverlapPolicy(t, fastTask, consts.OverlapAllow)
	mark := lastRunID(t, fastTask)

	const injected = 12
	ids := enqueue(t, fastTask, injected)

	first, second := job.NewRunner(service, nil), job.NewRunner(service, nil)
	stop := driveContinuously(t, first, second)
	waitForStatuses(t, ids)
	stop()

	created := runsSince(t, fastTask, mark)
	if len(created) != injected {
		t.Errorf("records created = %d, want exactly the %d injected ones", len(created), injected)
	}
	seen := make(map[int64]struct{}, len(created))
	for _, run := range created {
		if _, duplicate := seen[run.Id]; duplicate {
			t.Errorf("record %d was written twice", run.Id)
		}
		seen[run.Id] = struct{}{}
		if run.Status != consts.RunStatusSuccess {
			t.Errorf("record %d ended as %s (%s), want success", run.Id, run.Status, run.ErrorMessage)
		}
	}
	for _, id := range ids {
		if _, ok := seen[id]; !ok {
			t.Errorf("injected record %d never reached a terminal status", id)
		}
	}
	if got := executions.count(fastTask); got != injected {
		t.Errorf("handler invocations = %d, want %d: a record executed more than once", got, injected)
	}
	t.Logf("%d injected records, %d success records, %d handler invocations",
		injected, len(created), executions.count(fastTask))
}

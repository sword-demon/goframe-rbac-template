//go:build integration

package integration_test

import (
	"context"
	"testing"
	"time"

	"github.com/gogf/gf/v2/os/gtime"

	"github.com/sword-demon/goframe-rbac-template/app/job/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/job/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/job/internal/model/do"
	"github.com/sword-demon/goframe-rbac-template/app/job/internal/service/schedule"
	"github.com/sword-demon/goframe-rbac-template/app/job/internal/task"
)

// reconcilePoll is how often the firing scenario samples the queue. The wait is a
// whole minute boundary, so a fine-grained poll would only load the database.
const reconcilePoll = 250 * time.Millisecond

// TestReconcileFollowsSysJobEdits is the core of ticket 04 on the scheduler side: a
// round applies the difference between the rows and the entries, so an operator's edit
// reaches the executor without a restart. It covers the four cases that matter —
// insert, edit, disable and re-enable — plus the invalid expression that must drop
// its own entry and leave every other task alone.
func TestReconcileFollowsSysJobEdits(t *testing.T) {
	setJobSchedule(t, fastTask, "* * * * *", 1)
	setJobSchedule(t, slowTask, "* * * * *", 1)
	// Whatever this scenario does to the rows is undone, so a later one starts from
	// the state the registry alignment left behind.
	t.Cleanup(func() {
		setJobSchedule(t, fastTask, "* * * * *", 1)
		setJobSchedule(t, slowTask, "* * * * *", 1)
	})

	scheduler := schedule.New(service)
	defer scheduler.Stop()

	// Every row the suite aligned at boot registers on the first round, which is what
	// the process does before it starts its loop.
	first := reconcileOnce(t, scheduler)
	live := scheduler.Live()
	if len(live) != len(task.Definitions()) || first.Added != len(live) {
		t.Fatalf("first round = %+v with %d live entries, want one per registered task (%d)",
			first, len(live), len(task.Definitions()))
	}
	if got := live[fastTask]; got != "* * * * *" {
		t.Fatalf("the fast task is registered on %q, want its stored expression", got)
	}

	// A round with nothing to do changes nothing: re-registering an entry every two
	// seconds would reset its timer and lose a trigger.
	if idle := reconcileOnce(t, scheduler); idle.Changed() {
		t.Fatalf("an idle round = %+v, want no change", idle)
	}

	// An edit saved by the admin is picked up by the next round.
	setJobSchedule(t, fastTask, "*/5 * * * *", 1)
	edited := reconcileOnce(t, scheduler)
	if edited.Updated != 1 || edited.Added != 0 || edited.Removed != 0 {
		t.Fatalf("round after the edit = %+v, want exactly one re-registered entry", edited)
	}
	if got := scheduler.Live()[fastTask]; got != "*/5 * * * *" {
		t.Fatalf("the fast task is registered on %q, want the edited expression", got)
	}

	// Disabling the row takes it out of the schedule and leaves the other task in it.
	setJobSchedule(t, fastTask, "*/5 * * * *", 0)
	disabled := reconcileOnce(t, scheduler)
	if disabled.Removed != 1 {
		t.Fatalf("round after disabling = %+v, want the entry removed", disabled)
	}
	if _, held := scheduler.Live()[fastTask]; held {
		t.Fatal("a disabled job still holds an entry")
	}
	if got := scheduler.Live()[slowTask]; got != "* * * * *" {
		t.Fatalf("the slow task is registered on %q, want it untouched by another row's edit", got)
	}

	// Enabling it again puts it back, which is the "an operator turned it back on"
	// path of the same acceptance item.
	setJobSchedule(t, fastTask, "* * * * *", 1)
	enabled := reconcileOnce(t, scheduler)
	if enabled.Added != 1 {
		t.Fatalf("round after re-enabling = %+v, want one registered entry", enabled)
	}
	if got := scheduler.Live()[fastTask]; got != "* * * * *" {
		t.Fatalf("the fast task is registered on %q after being re-enabled", got)
	}

	// An expression the executor refuses drops only that entry: the row is skipped
	// with a warning naming the field, and the other tasks keep scheduling.
	setJobSchedule(t, fastTask, "61 * * * *", 1)
	invalid := reconcileOnce(t, scheduler)
	if invalid.Skipped != 1 || invalid.Removed != 1 {
		t.Fatalf("round with an invalid expression = %+v, want it skipped and its entry removed", invalid)
	}
	if _, held := scheduler.Live()[fastTask]; held {
		t.Fatal("an invalid expression kept an entry")
	}
	if got := scheduler.Live()[slowTask]; got != "* * * * *" {
		t.Fatalf("the slow task is registered on %q, want one bad row not to stop the others", got)
	}
}

// TestReconciledScheduleFiresWithoutRestart proves the round is enough for a trigger
// to happen: a job enabled after the process was already running produces a new
// schedule record on the next minute boundary, with nothing restarted in between.
func TestReconciledScheduleFiresWithoutRestart(t *testing.T) {
	setJobSchedule(t, fastTask, "* * * * *", 0)
	t.Cleanup(func() { setJobSchedule(t, fastTask, "* * * * *", 1) })

	scheduler := schedule.New(service)
	defer scheduler.Stop()

	// The row is disabled when the scheduler first reads it, so nothing fires.
	reconcileOnce(t, scheduler)
	if _, held := scheduler.Live()[fastTask]; held {
		t.Fatal("a disabled row was registered")
	}

	mark := lastRunID(t, fastTask)
	startedAt := gtime.Now()
	// The edit is the enable itself; one round is all it takes.
	setJobSchedule(t, fastTask, "* * * * *", 1)
	reconcileOnce(t, scheduler)
	if got := scheduler.Live()[fastTask]; got != "* * * * *" {
		t.Fatalf("the re-enabled task is registered on %q, want its stored expression", got)
	}

	// `* * * * *` fires on the next minute boundary, so the wait is bounded by one
	// minute plus slack: an entry that never fires fails the scenario.
	deadline := time.Now().Add(waitTimeout)
	for time.Now().Before(deadline) {
		for _, run := range runsSince(t, fastTask, mark) {
			if run.TriggerType != consts.TriggerSchedule {
				continue
			}
			if run.QueuedAt == nil || !run.QueuedAt.After(startedAt) {
				continue
			}
			t.Logf("run %d was queued at %s by the entry reconciled at %s",
				run.Id, run.QueuedAt, startedAt)
			return
		}
		time.Sleep(reconcilePoll)
	}
	t.Fatalf("no scheduled run of %s appeared within %s of re-enabling it; the reconciled entry never fired",
		fastTask, waitTimeout)
}

// reconcileOnce runs exactly one reconcile round: the unit the production loop
// repeats every two seconds.
func reconcileOnce(t *testing.T, scheduler *schedule.Scheduler) schedule.Result {
	t.Helper()
	t.Cleanup(func() { drainQueue(t) })
	ctx := context.Background()
	schedules, err := service.Schedulable(ctx)
	if err != nil {
		t.Fatalf("read the rows a round schedules: %v", err)
	}
	jobs := make([]schedule.Job, 0, len(schedules))
	for _, item := range schedules {
		jobs = append(jobs, schedule.Job{ID: item.JobID, Code: item.Code, CronExpr: item.CronExpr})
	}
	return scheduler.Reconcile(ctx, jobs)
}

// setJobSchedule writes the scheduling columns of a row the way the admin's update
// endpoint does.
func setJobSchedule(t *testing.T, code, cronExpr string, enabled int) {
	t.Helper()
	row := jobOf(t, code)
	if _, err := dao.SysJob.Ctx(context.Background()).
		Data(do.SysJob{CronExpr: cronExpr, Enabled: enabled}).
		Where(dao.SysJob.Columns().Id, row.Id).
		Update(); err != nil {
		t.Fatalf("set the schedule of %s to %q (enabled=%d): %v", code, cronExpr, enabled, err)
	}
}

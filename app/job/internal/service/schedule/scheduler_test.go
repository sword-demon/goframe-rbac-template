package schedule

import (
	"context"
	"testing"
)

// fakeEnqueuer records the triggers the cron entries produce, so a test can tell a
// registered entry from a silently dropped one.
type fakeEnqueuer struct {
	calls []string
}

func (f *fakeEnqueuer) Enqueue(_ context.Context, _ int64, code, _ string, _ int64) (int64, error) {
	f.calls = append(f.calls, code)
	return int64(len(f.calls)), nil
}

// job builds a schedulable row.
func job(id int64, code, cronExpr string) Job {
	return Job{ID: id, Code: code, CronExpr: cronExpr}
}

// TestReconcileAppliesTheDifference pins what a round does to the executor entries:
// a new row registers, an unchanged row is left alone, a changed expression is
// re-registered, a row that is no longer schedulable is removed, and an invalid
// expression drops only its own entry.
func TestReconcileAppliesTheDifference(t *testing.T) {
	ctx := context.Background()
	scheduler := New(&fakeEnqueuer{})
	defer scheduler.Stop()

	first := scheduler.Reconcile(ctx, []Job{
		job(1, "it.reconcile.alpha", "* * * * *"),
		job(2, "it.reconcile.beta", "0 3 * * *"),
	})
	if first.Added != 2 || first.Live != 2 {
		t.Fatalf("first round = %+v, want 2 added and 2 live", first)
	}
	if live := scheduler.Live(); live["it.reconcile.alpha"] != "* * * * *" || live["it.reconcile.beta"] != "0 3 * * *" {
		t.Fatalf("live = %v, want the stored expressions of both rows", live)
	}

	// The same rows again: a round that re-registered entries every time would reset
	// their timers and lose a trigger at the interval.
	if idle := scheduler.Reconcile(ctx, []Job{
		job(1, "it.reconcile.alpha", "* * * * *"),
		job(2, "it.reconcile.beta", "0 3 * * *"),
	}); idle.Changed() || idle.Live != 2 {
		t.Fatalf("idle round = %+v, want no change", idle)
	}

	// An edited expression is picked up by the next round, which is the whole point
	// of the reconcile step.
	changed := scheduler.Reconcile(ctx, []Job{
		job(1, "it.reconcile.alpha", "*/5 * * * *"),
		job(2, "it.reconcile.beta", "0 3 * * *"),
	})
	if changed.Updated != 1 || changed.Added != 0 || changed.Live != 2 {
		t.Fatalf("changed round = %+v, want 1 updated and 2 live", changed)
	}
	if got := scheduler.Live()["it.reconcile.alpha"]; got != "*/5 * * * *" {
		t.Fatalf("live expression = %q, want the edited one", got)
	}

	// A disabled row is simply absent from the round's rows, so it loses its entry
	// while the other job keeps scheduling.
	disabled := scheduler.Reconcile(ctx, []Job{job(2, "it.reconcile.beta", "0 3 * * *")})
	if disabled.Removed != 1 || disabled.Live != 1 {
		t.Fatalf("disabled round = %+v, want 1 removed and 1 live", disabled)
	}
	if _, held := scheduler.Live()["it.reconcile.alpha"]; held {
		t.Fatal("the disabled job still holds an entry")
	}

	// An expression the executor refuses is skipped on its own: the other rows keep
	// running, and the job that was valid before loses the entry it can no longer
	// honour.
	invalid := scheduler.Reconcile(ctx, []Job{
		job(2, "it.reconcile.beta", "0 3 * * *"),
		job(3, "it.reconcile.gamma", "61 * * * *"),
	})
	if invalid.Skipped != 1 || invalid.Added != 0 || invalid.Live != 1 {
		t.Fatalf("invalid round = %+v, want 1 skipped and the other job still live", invalid)
	}
	if _, held := scheduler.Live()["it.reconcile.gamma"]; held {
		t.Fatal("an invalid expression was registered")
	}

	// A row that was live and became invalid loses its entry instead of keeping the
	// old expression.
	broken := scheduler.Reconcile(ctx, []Job{job(2, "it.reconcile.beta", "61 * * * *")})
	if broken.Removed != 1 || broken.Skipped != 1 || broken.Live != 0 {
		t.Fatalf("broken round = %+v, want the entry removed and skipped", broken)
	}
}

// TestReconcileReregistersARecreatedRow pins why the entry remembers the row id: a
// code whose row was recreated keeps the same expression but a different id, and the
// callback must enqueue against the row that exists now.
func TestReconcileReregistersARecreatedRow(t *testing.T) {
	ctx := context.Background()
	scheduler := New(&fakeEnqueuer{})
	defer scheduler.Stop()

	scheduler.Reconcile(ctx, []Job{job(1, "it.reconcile.recreated", "* * * * *")})
	recreated := scheduler.Reconcile(ctx, []Job{job(2, "it.reconcile.recreated", "* * * * *")})
	if recreated.Updated != 1 || recreated.Live != 1 {
		t.Fatalf("round after the row was recreated = %+v, want 1 updated", recreated)
	}
	if live := scheduler.Live(); live["it.reconcile.recreated"] != "* * * * *" {
		t.Fatalf("live = %v, want the row's expression", live)
	}
}

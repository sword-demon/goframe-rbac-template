package job

import (
	"testing"
	"time"

	"github.com/gogf/gf/v2/os/gtime"

	"github.com/sword-demon/goframe-rbac-template/app/job/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/job/internal/model/entity"
)

// TestAllowsOverlap pins the overlap decision matrix: only an explicit `skip` drops
// a trigger, and a setting this build cannot read degrades to running the task once
// more instead of dropping work nobody explains.
func TestAllowsOverlap(t *testing.T) {
	cases := []struct {
		name   string
		policy string
		want   bool
	}{
		{name: "skip blocks a second execution", policy: consts.OverlapSkip, want: false},
		{name: "allow starts a second execution", policy: consts.OverlapAllow, want: true},
		{name: "an unreadable policy does not drop work", policy: "", want: true},
		{name: "an unknown policy does not drop work", policy: "sometimes", want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setting := jobSetting{TimeoutSeconds: 60, OverlapPolicy: tc.policy}
			if got := setting.allowsOverlap(); got != tc.want {
				t.Fatalf("allowsOverlap() with policy %q = %v, want %v", tc.policy, got, tc.want)
			}
		})
	}
}

// TestElapsedMs covers the duration a taken-over record reports: it is derived from
// started_at, and a missing or future start reports zero rather than a negative
// duration.
func TestElapsedMs(t *testing.T) {
	now := gtime.New(time.Date(2024, 6, 10, 3, 0, 0, 0, time.UTC))
	cases := []struct {
		name    string
		started *gtime.Time
		want    int64
	}{
		{name: "thirty seconds ago", started: now.Add(-30 * time.Second), want: 30_000},
		{name: "just started", started: now.Add(-1500 * time.Millisecond), want: 1_500},
		{name: "no start", started: nil, want: 0},
		{name: "a start in the future", started: now.Add(time.Minute), want: 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := elapsedMs(tc.started, now); got != tc.want {
				t.Fatalf("elapsedMs(%v) = %d, want %d", tc.started, got, tc.want)
			}
		})
	}
}

// TestStartedLater keeps one summary write per job pointing at the newest taken-over
// run when a batch carries several.
func TestStartedLater(t *testing.T) {
	base := gtime.New(time.Date(2024, 6, 10, 3, 0, 0, 0, time.UTC))
	cases := []struct {
		name string
		a    *gtime.Time
		b    *gtime.Time
		want bool
	}{
		{name: "later", a: base.Add(time.Second), b: base, want: true},
		{name: "earlier", a: base, b: base.Add(time.Second), want: false},
		{name: "unknown start of a", a: nil, b: base, want: false},
		{name: "unknown start of b", a: base, b: nil, want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := entity.SysJobRun{StartedAt: tc.a}
			b := entity.SysJobRun{StartedAt: tc.b}
			if got := startedLater(a, b); got != tc.want {
				t.Fatalf("startedLater(a=%v, b=%v) = %v, want %v", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

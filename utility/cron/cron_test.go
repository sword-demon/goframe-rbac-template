package cron

import (
	"strings"
	"testing"
	"time"
)

func TestTranslatePrependsZeroSeconds(t *testing.T) {
	cases := []struct {
		name string
		expr string
		want string
	}{
		{name: "every minute", expr: "* * * * *", want: "0 * * * * *"},
		{name: "daily at three", expr: "0 3 * * *", want: "0 0 3 * * *"},
		{name: "every five minutes", expr: "*/5 * * * *", want: "0 */5 * * * *"},
		{name: "weekdays at midnight", expr: "0 0 * * 1-5", want: "0 0 0 * * 1-5"},
		{name: "surrounding spaces", expr: "  15 2 * * *  ", want: "0 15 2 * * *"},
		{name: "lists and ranges", expr: "0,30 9-18 * * *", want: "0 0,30 9-18 * * *"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Translate(tc.expr)
			if err != nil {
				t.Fatalf("Translate(%q): %v", tc.expr, err)
			}
			if got != tc.want {
				t.Fatalf("Translate(%q) = %q, want %q", tc.expr, got, tc.want)
			}
		})
	}
}

func TestTranslateRejectsInvalidExpressions(t *testing.T) {
	cases := []struct {
		name string
		expr string
	}{
		{name: "empty", expr: ""},
		{name: "minute out of range", expr: "61 * * * *"},
		{name: "hour out of range", expr: "0 24 * * *"},
		{name: "day out of range", expr: "0 0 32 * *"},
		{name: "four fields", expr: "* * * *"},
		{name: "six fields", expr: "* * * * * *"},
		{name: "unknown name", expr: "* * * * funday"},
		{name: "garbage", expr: "not a cron expression"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Translate(tc.expr)
			if err == nil {
				t.Fatalf("Translate(%q) = %q, want an error", tc.expr, got)
			}
			if got != "" {
				t.Fatalf("Translate(%q) returned %q together with an error, want an empty expression", tc.expr, got)
			}
		})
	}
}

func TestTranslateRejectsKnownSchedulersOnly(t *testing.T) {
	// `@every 5s` is a gcron predefined pattern, not a 5-field cron, so the
	// database must not be able to smuggle a sub-minute schedule in.
	if _, err := Translate("@every 5s"); err == nil {
		t.Fatal("Translate accepted an @every pattern, want it rejected as a 5-field cron")
	}
	if _, err := Translate("* * * * *"); err != nil && !strings.Contains(err.Error(), "fields") {
		t.Fatalf("unexpected error for a valid expression: %v", err)
	}
}

func TestNextWalksTheStoredExpression(t *testing.T) {
	// from is 10:02:37 UTC: the preview starts at the next whole minute, so the
	// seconds of the reference time must not shift the boundary.
	from := time.Date(2026, time.December, 1, 10, 2, 37, 0, time.UTC)
	cases := []struct {
		name string
		expr string
		want []time.Time
	}{
		{
			name: "every five minutes",
			expr: "*/5 * * * *",
			want: []time.Time{
				time.Date(2026, time.December, 1, 10, 5, 0, 0, time.UTC),
				time.Date(2026, time.December, 1, 10, 10, 0, 0, time.UTC),
				time.Date(2026, time.December, 1, 10, 15, 0, 0, time.UTC),
			},
		},
		{
			name: "daily at three",
			expr: "0 3 * * *",
			want: []time.Time{
				time.Date(2026, time.December, 2, 3, 0, 0, 0, time.UTC),
				time.Date(2026, time.December, 3, 3, 0, 0, 0, time.UTC),
				time.Date(2026, time.December, 4, 3, 0, 0, 0, time.UTC),
			},
		},
		{
			name: "every minute",
			expr: "* * * * *",
			want: []time.Time{
				time.Date(2026, time.December, 1, 10, 3, 0, 0, time.UTC),
				time.Date(2026, time.December, 1, 10, 4, 0, 0, time.UTC),
				time.Date(2026, time.December, 1, 10, 5, 0, 0, time.UTC),
			},
		},
		{
			// 2026-12-01 is a Tuesday, so the first weekday hit is Wednesday.
			name: "weekdays at midnight",
			expr: "0 0 * * 1-5",
			want: []time.Time{
				time.Date(2026, time.December, 2, 0, 0, 0, 0, time.UTC),
				time.Date(2026, time.December, 3, 0, 0, 0, 0, time.UTC),
				time.Date(2026, time.December, 4, 0, 0, 0, 0, time.UTC),
			},
		},
		{
			// 09:00 and 09:30 have already passed at 10:02, so the list continues
			// with 10:30 and then the next morning.
			name: "lists and ranges",
			expr: "0,30 9-10 * * *",
			want: []time.Time{
				time.Date(2026, time.December, 1, 10, 30, 0, 0, time.UTC),
				time.Date(2026, time.December, 2, 9, 0, 0, 0, time.UTC),
				time.Date(2026, time.December, 2, 9, 30, 0, 0, time.UTC),
			},
		},
		{
			// The month field shortcuts whole days, not single minutes.
			name: "next month",
			expr: "15 4 1 1 *",
			want: []time.Time{
				time.Date(2027, time.January, 1, 4, 15, 0, 0, time.UTC),
				time.Date(2028, time.January, 1, 4, 15, 0, 0, time.UTC),
				time.Date(2029, time.January, 1, 4, 15, 0, 0, time.UTC),
			},
		},
		{
			// `?` means "no specific value", which the executor reads as `*`.
			name: "question marks on the day fields",
			expr: "30 2 ? * ?",
			want: []time.Time{
				time.Date(2026, time.December, 2, 2, 30, 0, 0, time.UTC),
				time.Date(2026, time.December, 3, 2, 30, 0, 0, time.UTC),
				time.Date(2026, time.December, 4, 2, 30, 0, 0, time.UTC),
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Next(tc.expr, from, len(tc.want))
			if err != nil {
				t.Fatalf("Next(%q): %v", tc.expr, err)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("Next(%q) = %v, want %v", tc.expr, got, tc.want)
			}
			for i := range tc.want {
				if !got[i].Equal(tc.want[i]) {
					t.Fatalf("Next(%q)[%d] = %s, want %s", tc.expr, i, got[i], tc.want[i])
				}
			}
		})
	}
}

func TestNextEvaluatesInUTCWithZeroSeconds(t *testing.T) {
	// 2026-12-01 10:02 UTC expressed in a +08:00 zone is the same instant, so the
	// result must be the UTC boundary, not a local one.
	zone := time.FixedZone("UTC+8", 8*60*60)
	from := time.Date(2026, time.December, 1, 18, 2, 0, 0, zone)
	runs, err := Next("*/5 * * * *", from, 1)
	if err != nil {
		t.Fatalf("Next: %v", err)
	}
	want := time.Date(2026, time.December, 1, 10, 5, 0, 0, time.UTC)
	if len(runs) != 1 || !runs[0].Equal(want) {
		t.Fatalf("Next = %v, want [%s]", runs, want)
	}
	if location := runs[0].Location(); location != time.UTC {
		t.Fatalf("Next returned a time in %s, want UTC", location)
	}
	if runs[0].Second() != 0 || runs[0].Nanosecond() != 0 {
		t.Fatalf("Next returned %s, want the seconds fixed at 0", runs[0])
	}
}

func TestNextIsStrictlyAfterTheReferenceTime(t *testing.T) {
	// A preview never reports the instant it was asked about, so a job that just
	// fired at 10:05 shows 10:10 next instead of repeating itself.
	from := time.Date(2026, time.December, 1, 10, 5, 0, 0, time.UTC)
	runs, err := Next("*/5 * * * *", from, 1)
	if err != nil {
		t.Fatalf("Next: %v", err)
	}
	want := time.Date(2026, time.December, 1, 10, 10, 0, 0, time.UTC)
	if len(runs) != 1 || !runs[0].Equal(want) {
		t.Fatalf("Next = %v, want [%s]", runs, want)
	}
}

func TestNextBoundsTheCount(t *testing.T) {
	from := time.Date(2026, time.December, 1, 10, 2, 0, 0, time.UTC)
	runs, err := Next("* * * * *", from, MaxCount+5)
	if err != nil {
		t.Fatalf("Next: %v", err)
	}
	if len(runs) != MaxCount {
		t.Fatalf("Next returned %d runs, want the cap of %d", len(runs), MaxCount)
	}
	if _, err = Next("* * * * *", from, 0); err == nil {
		t.Fatal("Next accepted a zero count, want an error")
	}
}

func TestNextRejectsInvalidExpressions(t *testing.T) {
	from := time.Date(2026, time.December, 1, 10, 2, 0, 0, time.UTC)
	for _, expr := range []string{"", "61 * * * *", "0 24 * * *", "* * * *", "@every 5s"} {
		runs, err := Next(expr, from, 3)
		if err == nil {
			t.Fatalf("Next(%q) = %v, want an error", expr, runs)
		}
		if len(runs) != 0 {
			t.Fatalf("Next(%q) returned %v together with an error, want none", expr, runs)
		}
	}
}

func TestNextReportsNoTriggerForADeadExpression(t *testing.T) {
	// February never has a 31st. The expression is well formed, so it is not an
	// error; it simply has no upcoming trigger and the preview stays empty.
	runs, err := Next("0 0 31 2 *", time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC), 3)
	if err != nil {
		t.Fatalf("Next: %v", err)
	}
	if len(runs) != 0 {
		t.Fatalf("Next = %v, want no upcoming run", runs)
	}
}

package schedule

import (
	"strings"
	"testing"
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

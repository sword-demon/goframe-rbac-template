package job

import (
	"testing"
	"time"
)

func TestRetentionCutoff(t *testing.T) {
	now := time.Date(2024, 6, 10, 3, 0, 0, 0, time.UTC)
	cases := []struct {
		name string
		now  time.Time
		days int
		want time.Time
	}{
		{
			name: "one day",
			now:  now,
			days: 1,
			want: time.Date(2024, 6, 9, 3, 0, 0, 0, time.UTC),
		},
		{
			name: "thirty days",
			now:  now,
			days: 30,
			want: time.Date(2024, 5, 11, 3, 0, 0, 0, time.UTC),
		},
		{
			name: "zero falls back to the default window",
			now:  now,
			days: 0,
			want: now.Add(-30 * 24 * time.Hour),
		},
		{
			name: "negative falls back to the default window",
			now:  now,
			days: -5,
			want: now.Add(-30 * 24 * time.Hour),
		},
		{
			name: "local time is normalised to UTC",
			now:  time.Date(2024, 6, 10, 11, 0, 0, 0, time.FixedZone("CST", 8*60*60)),
			days: 1,
			want: time.Date(2024, 6, 9, 3, 0, 0, 0, time.UTC),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := RetentionCutoff(tc.now, tc.days)
			if !got.Equal(tc.want) {
				t.Fatalf("RetentionCutoff(%s, %d) = %s, want %s", tc.now, tc.days, got, tc.want)
			}
			if got.Location() != time.UTC {
				t.Fatalf("RetentionCutoff(%s, %d) returned %s, want a UTC instant", tc.now, tc.days, got.Location())
			}
		})
	}
}

// Package cron owns the cron rules both processes have to agree on.
//
// The database keeps a 5-field cron (minute hour day month weekday) evaluated in
// UTC; the executor wants 6 fields with seconds first. Translation and validation
// happen in one place so the parser that accepts a stored expression is the parser
// that runs it (spec decision 7), and the admin's "next three runs" preview is
// computed from the same rules instead of a second implementation.
//
// It lives outside `app/` on purpose. `app/job` executes the schedule and
// `app/admin` previews it, and Go's internal package rule would otherwise force
// the admin to keep a copy that could drift from the scheduler's.
package cron

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gcron"
)

const (
	// secondsField is the executor's seconds field. One minute is the smallest
	// interval the scheduler supports, so it is always 0.
	secondsField = "0"

	// maxSearchYears bounds how far ahead a next-trigger search looks. It matches
	// the executor's own horizon: gcron gives up five years out, so an expression
	// that would not fire inside that window is equally dead for both, and the
	// preview reports no upcoming run instead of lying about one.
	maxSearchYears = 5

	// MaxCount is the largest number of trigger times Next returns. A preview
	// only needs a handful; the cap keeps a caller from booking minutes of work.
	MaxCount = 10
)

// field describes one position of the stored expression.
type field struct {
	name string
	min  int
	max  int
}

// cronFields are the stored expression's fields, in cron order.
//
// The bounds are the validation the executor does not do: gcron accepts "61" as a
// minute, stores it in an index that can never match, and the job then silently
// never fires. Such an expression has to be rejected here, where an operator still
// gets told about it.
var cronFields = []field{
	{name: "minute", min: 0, max: 59},
	{name: "hour", min: 0, max: 23},
	{name: "day of month", min: 1, max: 31},
	{name: "month", min: 1, max: 12},
	// The executor's weekday range is 0-6, so 7 is not accepted as a synonym for
	// Sunday: an expression the executor cannot run must not be stored.
	{name: "day of week", min: 0, max: 6},
}

// Translate converts a stored 5-field cron expression into the executor's 6-field
// form, fixing seconds at 0, and returns an error for anything the executor would
// refuse to run or would never fire.
func Translate(expr string) (string, error) {
	schedule, err := parse(expr)
	if err != nil {
		return "", err
	}
	return schedule.translated, nil
}

// Next returns up to count trigger times of expr strictly after from, in UTC with
// seconds at 0.
//
// The expression is validated exactly as Translate validates it, so a stored value
// the scheduler runs is a value the preview can compute. Times are returned in
// ascending order; a valid expression that does not fire within maxSearchYears
// (for example `0 0 31 2 *`) yields none, and count is clamped to [1, MaxCount].
// A non-positive count is a programming error rather than a bad expression, so it
// is reported as one.
func Next(expr string, from time.Time, count int) ([]time.Time, error) {
	if count <= 0 {
		return nil, gerror.Newf("cron %q: next runs needs a positive count, got %d", expr, count)
	}
	if count > MaxCount {
		count = MaxCount
	}
	schedule, err := parse(expr)
	if err != nil {
		return nil, err
	}
	return schedule.next(from.UTC(), count), nil
}

// schedule is a parsed stored expression: the translated pattern plus the value
// sets the preview walks.
type schedule struct {
	translated string
	minute     values
	hour       values
	day        values
	month      values
	weekday    values
}

// values is the ascending set of numbers one field matches.
type values []int

func (v values) has(value int) bool {
	for _, candidate := range v {
		if candidate == value {
			return true
		}
	}
	return false
}

// parse validates the expression, translates it and expands its fields. Validation
// and expansion share one pass so a value accepted for the executor is a value the
// preview understands.
func parse(expr string) (*schedule, error) {
	parts := strings.Fields(expr)
	if len(parts) != len(cronFields) {
		return nil, gerror.Newf("cron %q must have %d fields, got %d", expr, len(cronFields), len(parts))
	}
	sets := make([]values, len(parts))
	for i, part := range parts {
		if err := cronFields[i].validate(part); err != nil {
			return nil, gerror.Wrapf(err, "cron %q", expr)
		}
		expanded, err := cronFields[i].expand(part)
		if err != nil {
			return nil, gerror.Wrapf(err, "cron %q", expr)
		}
		sets[i] = expanded
	}
	translated := secondsField + " " + strings.Join(parts, " ")
	if err := accepts(translated); err != nil {
		return nil, gerror.Wrapf(err, "cron %q is not an expression the executor accepts", expr)
	}
	return &schedule{
		translated: translated,
		minute:     sets[0],
		hour:       sets[1],
		day:        sets[2],
		month:      sets[3],
		weekday:    sets[4],
	}, nil
}

// validate accepts `*`, `?`, a number, a range, and any of those with a step:
// the whole subset the admin hints at.
func (f field) validate(value string) error {
	for _, item := range strings.Split(value, ",") {
		if err := f.validateItem(strings.TrimSpace(item)); err != nil {
			return err
		}
	}
	return nil
}

func (f field) validateItem(item string) error {
	if item == "" {
		return gerror.Newf("%s field contains an empty item", f.name)
	}
	base, step, hasStep := strings.Cut(item, "/")
	if hasStep {
		value, err := strconv.Atoi(step)
		if err != nil || value <= 0 {
			return gerror.Newf("%s field has an invalid step %q", f.name, step)
		}
	}
	switch base {
	case "*":
		return nil
	case "?":
		// "No specific value" only makes sense for the two day fields, which is
		// also the only place the executor accepts it.
		if f.name == "day of month" || f.name == "day of week" {
			return nil
		}
		return gerror.Newf("%s field does not accept ?", f.name)
	}
	low, high, isRange := strings.Cut(base, "-")
	if err := f.checkValue(low); err != nil {
		return err
	}
	if !isRange {
		return nil
	}
	if err := f.checkValue(high); err != nil {
		return err
	}
	lowValue, err := strconv.Atoi(low)
	if err != nil {
		return gerror.Newf("%s field value %q is not a number", f.name, low)
	}
	highValue, err := strconv.Atoi(high)
	if err != nil {
		return gerror.Newf("%s field value %q is not a number", f.name, high)
	}
	if lowValue > highValue {
		return gerror.Newf("%s field range %q is reversed", f.name, base)
	}
	return nil
}

// expand turns a validated field into the ascending numbers it matches, using the
// executor's own reading of ranges and steps: `a-b/s` walks a to b, `a/s` walks a
// to the field's maximum, and `*`/`?` walk the whole range.
func (f field) expand(value string) (values, error) {
	var out values
	for _, item := range strings.Split(value, ",") {
		base, step, hasStep := strings.Cut(strings.TrimSpace(item), "/")
		interval := 1
		if hasStep {
			parsed, err := strconv.Atoi(step)
			if err != nil {
				return nil, gerror.Newf("%s field has an invalid step %q", f.name, step)
			}
			interval = parsed
		}
		low, high := f.min, f.max
		switch {
		case base == "*" || base == "?":
			// The whole range, which is also what the executor expands.
		case strings.Contains(base, "-"):
			bounds := strings.SplitN(base, "-", 2)
			lowValue, err := strconv.Atoi(bounds[0])
			if err != nil {
				return nil, gerror.Newf("%s field value %q is not a number", f.name, bounds[0])
			}
			highValue, err := strconv.Atoi(bounds[1])
			if err != nil {
				return nil, gerror.Newf("%s field value %q is not a number", f.name, bounds[1])
			}
			low, high = lowValue, highValue
		default:
			lowValue, err := strconv.Atoi(base)
			if err != nil {
				return nil, gerror.Newf("%s field value %q is not a number", f.name, base)
			}
			low = lowValue
			if !hasStep {
				high = lowValue
			}
		}
		for current := low; current <= high; current += interval {
			out = append(out, current)
		}
	}
	return out, nil
}

// checkValue rejects anything outside the field's range, including the symbolic
// month and weekday names the executor would otherwise expand.
func (f field) checkValue(token string) error {
	value, err := strconv.Atoi(token)
	if err != nil {
		return gerror.Newf("%s field value %q is not a number", f.name, token)
	}
	if value < f.min || value > f.max {
		return gerror.Newf("%s field value %d is outside [%d, %d]", f.name, value, f.min, f.max)
	}
	return nil
}

// next walks whole days, then the matching hours and minutes of each matching day.
// Day of month and day of week are combined with AND, which is what the executor
// does.
func (s *schedule) next(from time.Time, count int) []time.Time {
	// The search starts at the next whole minute: a trigger exactly at `from` has
	// already happened, and the preview lists what comes next.
	cursor := from.Truncate(time.Minute).Add(time.Minute)
	horizon := cursor.AddDate(maxSearchYears, 0, 0)
	runs := make([]time.Time, 0, count)
	for day := cursor.Truncate(24 * time.Hour); !day.After(horizon); day = day.AddDate(0, 0, 1) {
		if !s.month.has(int(day.Month())) || !s.day.has(day.Day()) || !s.weekday.has(int(day.Weekday())) {
			continue
		}
		for _, hour := range s.hour {
			for _, minute := range s.minute {
				candidate := day.Add(time.Duration(hour)*time.Hour + time.Duration(minute)*time.Minute)
				if candidate.Before(cursor) {
					continue
				}
				runs = append(runs, candidate)
				if len(runs) == count {
					return runs
				}
			}
		}
	}
	return runs
}

// accepts asks the executor's own parser, so an expression this package accepts is
// exactly an expression gcron accepts. The scratch cron is closed immediately; the
// entry never fires.
func accepts(pattern string) error {
	cron := gcron.New()
	defer cron.Close()
	_, err := cron.AddEntry(context.Background(), pattern, func(context.Context) {}, -1, false)
	return err
}

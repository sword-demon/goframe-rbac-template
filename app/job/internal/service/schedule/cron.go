// Package schedule turns the cron expressions stored in sys_job into executor
// entries.
//
// The database keeps a 5-field cron (minute hour day month weekday) evaluated in
// UTC; the executor wants 6 fields with seconds first. Translation happens in one
// place so the parser that accepts a stored expression is the parser that runs it
// (spec decision 7).
package schedule

import (
	"context"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gcron"
)

const (
	// secondsField is the executor's seconds field. One minute is the smallest
	// interval the scheduler supports, so it is always 0.
	secondsField = "0"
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
	parts := strings.Fields(expr)
	if len(parts) != len(cronFields) {
		return "", gerror.Newf("cron %q must have %d fields, got %d", expr, len(cronFields), len(parts))
	}
	for i, part := range parts {
		if err := cronFields[i].validate(part); err != nil {
			return "", gerror.Wrapf(err, "cron %q", expr)
		}
	}
	translated := secondsField + " " + strings.Join(parts, " ")
	if err := accepts(translated); err != nil {
		return "", gerror.Wrapf(err, "cron %q is not an expression the executor accepts", expr)
	}
	return translated, nil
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

// accepts asks the executor's own parser, so an expression this package accepts is
// exactly an expression gcron accepts. The scratch cron is closed immediately; the
// entry never fires.
func accepts(pattern string) error {
	cron := gcron.New()
	defer cron.Close()
	_, err := cron.AddEntry(context.Background(), pattern, func(context.Context) {}, -1, false)
	return err
}

// Package query turns the raw values an HTTP request carries into the shapes the
// service layer works with.
//
// Parsing lives here rather than in each controller so two endpoints that accept
// the same filter read it the same way: the formats the UI sends, the same
// UTC normalisation, and the same validation error when a value is neither.
package query

import (
	"time"

	"github.com/gogf/gf/v2/errors/gerror"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
)

// timeLayouts are the spellings a request may use for a timestamp, most precise
// first. The date-only form is last so "2026-12-01" is not matched by a longer
// layout that would silently drop the rest of the value.
var timeLayouts = []string{
	time.RFC3339Nano,
	time.RFC3339,
	"2006-01-02 15:04:05",
	"2006-01-02T15:04:05",
	"2006-01-02",
}

// Time parses an optional request timestamp and returns it in UTC.
//
// An empty value means "no bound" and yields nil. A value that is none of the
// accepted layouts is a validation error instead of a silently dropped filter: a
// typo in a time range must not turn into "everything".
func Time(value string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}
	for _, layout := range timeLayouts {
		if parsed, err := time.ParseInLocation(layout, value, time.Local); err == nil {
			parsed = parsed.UTC()
			return &parsed, nil
		}
	}
	return nil, gerror.NewCode(consts.CodeValidationFailed, "时间格式错误")
}

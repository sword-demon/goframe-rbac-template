// Package config reads the sys_config parameters the scheduler depends on.
//
// The admin process owns writing these rows (its seed and its API); the job
// process only reads them. Every read degrades to the documented default instead
// of failing, so a missing or mistyped parameter can never stop the schedule.
package config

import (
	"context"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/frame/g"

	"github.com/sword-demon/goframe-rbac-template/app/job/internal/dao"
)

// Service reads system parameters for the scheduler.
type Service struct{}

// New creates the parameter reader.
func New() *Service {
	return &Service{}
}

// Int returns the integer value of key, or fallback when the row is missing, soft
// deleted, empty or not a positive integer.
func (s *Service) Int(ctx context.Context, key string, fallback int) int {
	columns := dao.SysConfig.Columns()
	value, err := dao.SysConfig.Ctx(ctx).
		Where(columns.ConfigKey, key).
		Where(columns.DeletedAt, 0).
		Value(columns.ConfigValue)
	if err != nil {
		g.Log().Warningf(ctx, "job: cannot read system parameter %q, using %d: %v", key, fallback, err)
		return fallback
	}
	raw := strings.TrimSpace(value.String())
	if raw == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(raw)
	if err != nil || parsed <= 0 {
		g.Log().Warningf(ctx, "job: system parameter %q is %q, not a positive integer, using %d", key, raw, fallback)
		return fallback
	}
	return parsed
}

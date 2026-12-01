package job

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/do"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/entity"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/refdata"
	"github.com/sword-demon/goframe-rbac-template/utility/cron"
)

const (
	// Timeout bounds of sys_job.timeout_seconds (spec decision 8).
	//
	// They mirror app/job/internal/consts, which the admin cannot import because it
	// is internal to the scheduler. The duplication is contained on purpose: the
	// scheduler clamps an out-of-range row instead of refusing to run it, so a value
	// that slipped past this check still executes rather than disappearing.
	MinTimeoutSeconds = 10
	MaxTimeoutSeconds = 3600
)

// overlapPolicies are the values sys_job.overlap_policy may hold (spec decision 6).
// The column is a VARCHAR validated by the application, so this map is the
// write-path half of the same contract the claim loop reads.
var overlapPolicies = map[string]struct{}{
	"skip":  {},
	"allow": {},
}

// UpdateInput is the editable part of a job row: what an operator may tune without
// a deployment. The code, the name and the executable body belong to the registry.
type UpdateInput struct {
	CronExpr       string
	Enabled        bool
	TimeoutSeconds int
	OverlapPolicy  string
	Remark         string
}

// change is one field an update moved, before and after. The audit detail is what
// answers "who turned the task off" and "what was the expression before", so it
// carries both values and only the fields that actually changed.
type change struct {
	From any `json:"from"`
	To   any `json:"to"`
}

// Update stores the scheduling configuration of one job and writes its audit event.
//
// An orphaned row may be edited: only the code registry decides what executes, and
// refusing the edit would leave an operator unable to prepare a task for the build
// that registers it again. The returned view keeps `orphaned` set, so the caller
// can warn that the saved configuration will not run yet.
//
// A rejected update writes no audit event: the record is evidence of a change that
// happened, not of a request that failed validation.
func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*View, error) {
	row, err := s.one(ctx, id)
	if err != nil {
		return nil, err
	}
	cronExpr := strings.TrimSpace(input.CronExpr)
	if err = validateCron(cronExpr); err != nil {
		return nil, err
	}
	if input.TimeoutSeconds < MinTimeoutSeconds || input.TimeoutSeconds > MaxTimeoutSeconds {
		return nil, gerror.NewCode(consts.CodeValidationFailed, fmt.Sprintf(
			"timeoutSeconds 必须在 %d 到 %d 秒之间", MinTimeoutSeconds, MaxTimeoutSeconds,
		))
	}
	overlap := strings.TrimSpace(input.OverlapPolicy)
	if _, ok := overlapPolicies[overlap]; !ok {
		return nil, gerror.NewCode(consts.CodeValidationFailed, "overlapPolicy 只能是 skip 或 allow")
	}
	remark := strings.TrimSpace(input.Remark)
	if _, err = dao.SysJob.Ctx(ctx).
		Where(dao.SysJob.Columns().Id, id).
		Data(do.SysJob{
			CronExpr:       cronExpr,
			Enabled:        refdata.BoolInt(input.Enabled),
			TimeoutSeconds: input.TimeoutSeconds,
			OverlapPolicy:  overlap,
			Remark:         remark,
		}).
		Update(); err != nil {
		return nil, err
	}
	updated := *row
	updated.CronExpr = cronExpr
	updated.Enabled = refdata.BoolInt(input.Enabled)
	updated.TimeoutSeconds = input.TimeoutSeconds
	updated.OverlapPolicy = overlap
	updated.Remark = remark

	s.audit.RecordFor(ctx, "job", "job.update", id, changes(*row, updated))
	return &View{Job: updated, NextRuns: nextRuns(ctx, updated, time.Now().UTC())}, nil
}

// Preview returns the next trigger times of an arbitrary expression.
//
// It validates with the same parser Update stores with, so the times an editor
// shows are the times the scheduler will use: an expression the preview accepts is
// an expression the row can hold.
func (s *Service) Preview(ctx context.Context, expr string) ([]time.Time, error) {
	runs, err := cron.Next(strings.TrimSpace(expr), time.Now().UTC(), NextRunPreview)
	if err != nil {
		return nil, gerror.NewCode(consts.CodeValidationFailed, "cron 表达式非法："+err.Error())
	}
	return runs, nil
}

// one reads the live row of a job, so a write can be compared against what it
// replaces and an unknown id is a 404 instead of a silent no-op.
func (s *Service) one(ctx context.Context, id int64) (*entity.SysJob, error) {
	columns := dao.SysJob.Columns()
	var row entity.SysJob
	if err := dao.SysJob.Ctx(ctx).
		Where(columns.Id, id).
		Where(columns.DeletedAt, 0).
		Scan(&row); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if row.Id == 0 {
		return nil, gerror.NewCode(consts.CodeNotFound, "任务不存在")
	}
	return &row, nil
}

// validateCron rejects anything the scheduler would refuse or never fire. The
// parser names the offending field, which is the message an operator needs: "61 is
// not a minute" is actionable, "invalid cron" is not.
func validateCron(expr string) error {
	if _, err := cron.Translate(expr); err != nil {
		return gerror.NewCode(consts.CodeValidationFailed, "cron 表达式非法："+err.Error())
	}
	return nil
}

// changes lists the fields an update moved, keyed by the column name the API and
// the list use. An update that changed nothing still writes its event with an empty
// detail: "someone saved this row" is worth knowing even when the values matched.
func changes(before, after entity.SysJob) map[string]change {
	detail := make(map[string]change)
	if before.CronExpr != after.CronExpr {
		detail["cronExpr"] = change{From: before.CronExpr, To: after.CronExpr}
	}
	if before.Enabled != after.Enabled {
		detail["enabled"] = change{From: before.Enabled == 1, To: after.Enabled == 1}
	}
	if before.TimeoutSeconds != after.TimeoutSeconds {
		detail["timeoutSeconds"] = change{From: before.TimeoutSeconds, To: after.TimeoutSeconds}
	}
	if before.OverlapPolicy != after.OverlapPolicy {
		detail["overlapPolicy"] = change{From: before.OverlapPolicy, To: after.OverlapPolicy}
	}
	if before.Remark != after.Remark {
		detail["remark"] = change{From: before.Remark, To: after.Remark}
	}
	return detail
}

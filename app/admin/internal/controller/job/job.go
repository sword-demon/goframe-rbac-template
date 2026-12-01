package job

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/os/gtime"

	v1 "github.com/sword-demon/goframe-rbac-template/app/admin/api/job/v1"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/entity"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/query"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/authz"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/container"
	jobService "github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/job"
)

// permissionCode guards the read endpoints of this surface: tickets 04 and 05 add
// the write paths with their own codes (job:update, job:run).
const permissionCode = "job:list"

// updatePermissionCode guards the schedule editor and its cron preview. Both live
// under it because the preview exists only to fill the editor.
const updatePermissionCode = "job:update"

// timestampLayout is how a time reaches the UI. It is the layout every other list
// in this admin uses, and it is always UTC, which is also how cron is evaluated.
const timestampLayout = "2006-01-02 15:04:05"

type ControllerV1 struct{}

func NewV1() *ControllerV1 {
	return &ControllerV1{}
}

func (c *ControllerV1) List(ctx context.Context, req *v1.ListReq) (*v1.ListRes, error) {
	if err := authz.Require(ctx, permissionCode); err != nil {
		return nil, err
	}
	total, rows, err := container.Job.List(ctx, jobService.ListQuery{Page: req.Page, PageSize: req.PageSize})
	if err != nil {
		return nil, err
	}
	items := make([]v1.JobItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, toJobItem(row))
	}
	return &v1.ListRes{Total: total, List: items}, nil
}

// Update saves the scheduling configuration of one task and answers with the row
// as the list would describe it, refreshed preview included.
func (c *ControllerV1) Update(ctx context.Context, req *v1.UpdateReq) (*v1.UpdateRes, error) {
	if err := authz.Require(ctx, updatePermissionCode); err != nil {
		return nil, err
	}
	view, err := container.Job.Update(ctx, req.Id, jobService.UpdateInput{
		CronExpr:       req.CronExpr,
		Enabled:        req.Enabled,
		TimeoutSeconds: req.TimeoutSeconds,
		OverlapPolicy:  req.OverlapPolicy,
		Remark:         req.Remark,
	})
	if err != nil {
		return nil, err
	}
	return &v1.UpdateRes{Job: toJobItem(*view)}, nil
}

// Preview answers the next three triggers of an expression the operator has not
// saved yet.
func (c *ControllerV1) Preview(ctx context.Context, req *v1.PreviewReq) (*v1.PreviewRes, error) {
	if err := authz.Require(ctx, updatePermissionCode); err != nil {
		return nil, err
	}
	runs, err := container.Job.Preview(ctx, req.Cron)
	if err != nil {
		return nil, err
	}
	return &v1.PreviewRes{NextRuns: formatNextRuns(runs)}, nil
}

// toJobItem renders one service view as the list item both the list and the update
// response use, so the two payloads cannot drift apart.
func toJobItem(row jobService.View) v1.JobItem {
	return v1.JobItem{
		Id:             row.Job.Id,
		Code:           row.Job.Code,
		Name:           row.Job.Name,
		CronExpr:       row.Job.CronExpr,
		Enabled:        row.Job.Enabled == 1,
		TimeoutSeconds: row.Job.TimeoutSeconds,
		OverlapPolicy:  row.Job.OverlapPolicy,
		Orphaned:       row.Job.Orphaned == 1,
		LastRunAt:      formatTime(row.Job.LastRunAt),
		LastStatus:     row.Job.LastStatus,
		LastDurationMs: row.Job.LastDurationMs,
		NextRuns:       formatNextRuns(row.NextRuns),
		Remark:         row.Job.Remark,
	}
}

func (c *ControllerV1) RunList(ctx context.Context, req *v1.RunListReq) (*v1.RunListRes, error) {
	if err := authz.Require(ctx, permissionCode); err != nil {
		return nil, err
	}
	from, err := query.Time(req.From)
	if err != nil {
		return nil, err
	}
	to, err := query.Time(req.To)
	if err != nil {
		return nil, err
	}
	total, rows, err := container.Job.Runs(ctx, jobService.RunQuery{
		JobID: req.JobID, JobCode: req.JobCode, Status: req.Status,
		From: from, To: to, Page: req.Page, PageSize: req.PageSize,
	})
	if err != nil {
		return nil, err
	}
	items := make([]v1.RunItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, toRunItem(row))
	}
	return &v1.RunListRes{Total: total, List: items}, nil
}

func (c *ControllerV1) RunGet(ctx context.Context, req *v1.RunGetReq) (*v1.RunGetRes, error) {
	if err := authz.Require(ctx, permissionCode); err != nil {
		return nil, err
	}
	row, err := container.Job.Run(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &v1.RunGetRes{Run: toRunItem(*row)}, nil
}

func toRunItem(row entity.SysJobRun) v1.RunItem {
	return v1.RunItem{
		Id:            row.Id,
		JobId:         row.JobId,
		JobCode:       row.JobCode,
		TriggerType:   row.TriggerType,
		Status:        row.Status,
		OperatorId:    row.OperatorId,
		QueuedAt:      formatTime(row.QueuedAt),
		StartedAt:     formatTime(row.StartedAt),
		FinishedAt:    formatTime(row.FinishedAt),
		DurationMs:    row.DurationMs,
		ClaimedBy:     row.ClaimedBy,
		Attempt:       row.Attempt,
		ErrorMessage:  row.ErrorMessage,
		ResultSummary: row.ResultSummary,
	}
}

// formatTime renders a nullable timestamp in UTC, leaving it empty when the column
// has no value: a run that has not started yet has no started_at.
//
// Layout, not Format: gtime.Time.Format takes gtime's own Y-m-d H:i:s dialect, so a
// stdlib layout handed to it comes back verbatim ("2006-01-02 15:04:05") instead of
// as the time.
func formatTime(value *gtime.Time) string {
	if value == nil {
		return ""
	}
	return value.UTC().Layout(timestampLayout)
}

func formatNextRuns(runs []time.Time) []string {
	formatted := make([]string, 0, len(runs))
	for _, run := range runs {
		formatted = append(formatted, run.UTC().Format(timestampLayout))
	}
	return formatted
}

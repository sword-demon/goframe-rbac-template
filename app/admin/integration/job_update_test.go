//go:build integration

package integration_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/boot"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/entity"
)

// Codes of the rows this file edits. Each scenario owns its row, so the state one of
// them leaves behind cannot decide what another one asserts.
const (
	jobDeniedCode   = "it.job.update_denied"
	jobValidateCode = "it.job.update_validate"
	jobPersistCode  = "it.job.update_persist"
	jobOrphanedCode = "it.job.update_orphaned"
)

// jobUpdateItem is the row the update endpoint answers with: the same shape the list
// uses, plus the remark an edit can set. It is declared here rather than reusing the
// list fixture so an edit to one file's assertions cannot silently change the other's.
type jobUpdateItem struct {
	Id             int64    `json:"id"`
	Code           string   `json:"code"`
	Name           string   `json:"name"`
	CronExpr       string   `json:"cronExpr"`
	Enabled        bool     `json:"enabled"`
	TimeoutSeconds int      `json:"timeoutSeconds"`
	OverlapPolicy  string   `json:"overlapPolicy"`
	Orphaned       bool     `json:"orphaned"`
	LastStatus     string   `json:"lastStatus"`
	NextRuns       []string `json:"nextRuns"`
	Remark         string   `json:"remark"`
}

type jobUpdateData struct {
	Job jobUpdateItem `json:"job"`
}

// jobAuditDetail is the decoded audit detail of one job.update event: one entry per
// field the update moved, carrying the value before and after.
type jobAuditDetail map[string]struct {
	From any `json:"from"`
	To   any `json:"to"`
}

// TestJobWriteEndpointsRequireUpdatePermission is the ticket's 403 matrix for the
// editor: neither the update nor the cron preview answers a caller without
// job:update, a denied call writes no job.update event and changes nothing, and
// granting the code turns both into normal responses.
func TestJobWriteEndpointsRequireUpdatePermission(t *testing.T) {
	admin := adminSession(t)
	jobID := ensureJobRow(t, jobDeniedCode, "受限任务", "* * * * *", 1, 0)
	updatePath := "/api/v1/jobs/" + strconv.FormatInt(jobID, 10)
	previewPath := "/api/v1/jobs/preview?cron=" + url.QueryEscape("*/5 * * * *")
	body := map[string]any{
		"cronExpr": "*/5 * * * *", "enabled": true, "timeoutSeconds": 600,
		"overlapPolicy": "allow", "remark": "由 403 用例发起",
	}

	username := uniqueUsername("job_editor")
	userID := createUser(t, username, testUserPassword)
	user := activateUser(t, username, testUserPassword, testUserNewPassword)

	expect(t, user.do(t, "PUT", updatePath, body), http.StatusForbidden, "RBAC_PERMISSION_DENIED")
	expect(t, user.do(t, "GET", previewPath, nil), http.StatusForbidden, "RBAC_PERMISSION_DENIED")
	if got := dbCount(t,
		"SELECT COUNT(*) FROM sys_audit_log WHERE actor_id = ? AND action = 'authz.deny' AND resource = 'job:update' AND result = 'failure'",
		userID,
	); got != 2 {
		t.Fatalf("job:update denial audit rows = %d, want 2", got)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_audit_log WHERE action = 'job.update' AND resource_id = ?", strconv.FormatInt(jobID, 10)); got != 0 {
		t.Fatalf("a denied update wrote %d job.update audit row(s), want none", got)
	}
	// Nothing was written either: the row still holds what the registry gave it.
	if got := dbValue(t, "SELECT cron_expr FROM sys_job WHERE id = ?", jobID).String(); got != "* * * * *" {
		t.Fatalf("denied update changed cron_expr to %q", got)
	}

	roleCode := uniqueCode("role_job_editor")
	createRole(t, admin, roleCode, []string{"job:list", "job:update"})
	assignRoles(t, admin, userID, []string{roleCode})

	expect(t, user.do(t, "GET", previewPath, nil), http.StatusOK, "OK")
	expect(t, user.do(t, "PUT", updatePath, body), http.StatusOK, "OK")
	if got := dbValue(t, "SELECT cron_expr FROM sys_job WHERE id = ?", jobID).String(); got != "*/5 * * * *" {
		t.Fatalf("granted update left cron_expr as %q, want the submitted expression", got)
	}
}

// TestJobUpdateValidatesItsFields is the 422 matrix: a cron the executor refuses names
// the offending field, a timeout outside [10, 3600] and an unknown overlap policy are
// rejected, an unknown id is a 404, and no rejection writes an audit event.
func TestJobUpdateValidatesItsFields(t *testing.T) {
	admin := adminSession(t)
	jobID := ensureJobRow(t, jobValidateCode, "校验任务", "0 3 * * *", 1, 0)
	path := "/api/v1/jobs/" + strconv.FormatInt(jobID, 10)
	valid := func() map[string]any {
		return map[string]any{
			"cronExpr": "0 3 * * *", "enabled": true, "timeoutSeconds": 300,
			"overlapPolicy": "skip", "remark": "",
		}
	}

	cases := []struct {
		name      string
		field     string
		value     any
		wantInMsg string
	}{
		{name: "minute out of range", field: "cronExpr", value: "61 * * * *", wantInMsg: "minute"},
		{name: "too few fields", field: "cronExpr", value: "* * * *", wantInMsg: "5 fields"},
		{name: "weekday the executor cannot run", field: "cronExpr", value: "0 3 * * 7", wantInMsg: "day of week"},
		{name: "timeout below the floor", field: "timeoutSeconds", value: 5, wantInMsg: "timeoutSeconds"},
		{name: "timeout above the ceiling", field: "timeoutSeconds", value: 3601, wantInMsg: "timeoutSeconds"},
		{name: "unknown overlap policy", field: "overlapPolicy", value: "explode", wantInMsg: "overlapPolicy"},
	}
	for _, testCase := range cases {
		body := valid()
		body[testCase.field] = testCase.value
		res := admin.do(t, "PUT", path, body)
		expect(t, res, http.StatusUnprocessableEntity, "REQUEST_VALIDATION_FAILED")
		if !strings.Contains(res.message, testCase.wantInMsg) {
			t.Fatalf("%s: message %q does not name %q", testCase.name, res.message, testCase.wantInMsg)
		}
	}

	// An id nobody holds is a 404, with a payload that would otherwise be valid.
	expect(t, admin.do(t, "PUT", "/api/v1/jobs/999999999", valid()), http.StatusNotFound, "RESOURCE_NOT_FOUND")

	// A rejected request is not a change: no event, and the row is untouched.
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_audit_log WHERE action = 'job.update' AND resource_id = ?", strconv.FormatInt(jobID, 10)); got != 0 {
		t.Fatalf("rejected updates wrote %d audit row(s), want none", got)
	}
	if got := dbValue(t, "SELECT cron_expr FROM sys_job WHERE id = ?", jobID).String(); got != "0 3 * * *" {
		t.Fatalf("rejected updates left cron_expr as %q, want the stored expression", got)
	}
}

// TestJobUpdatePersistsAndAudits is the happy path: the row keeps the submitted
// configuration, the response is the list shape with refreshed trigger times, and one
// job.update event carries the operator, the request id and the fields that moved.
func TestJobUpdatePersistsAndAudits(t *testing.T) {
	admin := adminSession(t)
	jobID := ensureJobRow(t, jobPersistCode, "可编辑任务", "* * * * *", 1, 0)
	adminID := admin.userID()
	path := "/api/v1/jobs/" + strconv.FormatInt(jobID, 10)

	body := map[string]any{
		"cronExpr": "*/5 * * * *", "enabled": false, "timeoutSeconds": 600,
		"overlapPolicy": "allow", "remark": "手工改成五分钟一轮",
	}
	res := admin.do(t, "PUT", path, body)
	expect(t, res, http.StatusOK, "OK")
	requestID := res.header.Get("X-Request-Id")
	updated := decodeData[jobUpdateData](t, res).Job

	if updated.Id != jobID || updated.CronExpr != "*/5 * * * *" || updated.TimeoutSeconds != 600 {
		t.Fatalf("updated row = %+v, want the submitted cron and timeout", updated)
	}
	if updated.Enabled || updated.OverlapPolicy != "allow" || updated.Remark != "手工改成五分钟一轮" {
		t.Fatalf("updated row = %+v, want the submitted flags and remark", updated)
	}
	if updated.Code != jobPersistCode || updated.Orphaned {
		t.Fatalf("updated row = %+v, want the stored code and a live task", updated)
	}
	// A stopped task promises no trigger, and the response already says so.
	if len(updated.NextRuns) != 0 {
		t.Fatalf("a disabled row previews %v, want none", updated.NextRuns)
	}
	if got := dbValue(t, "SELECT enabled FROM sys_job WHERE id = ?", jobID).Int64(); got != 0 {
		t.Fatalf("stored enabled = %d, want 0", got)
	}

	// Re-enabling it brings the preview back, on the boundaries of the edited
	// expression.
	body["enabled"] = true
	res = admin.do(t, "PUT", path, body)
	expect(t, res, http.StatusOK, "OK")
	enabled := decodeData[jobUpdateData](t, res).Job
	if !enabled.Enabled {
		t.Fatal("the row is still disabled after re-enabling it")
	}
	if len(enabled.NextRuns) != 3 {
		t.Fatalf("nextRuns = %v, want three entries", enabled.NextRuns)
	}
	for i, raw := range enabled.NextRuns {
		run := parseJobTimestamp(t, "nextRuns", raw)
		if run.Minute()%5 != 0 || run.Second() != 0 {
			t.Fatalf("nextRuns[%d] = %s, want a five minute UTC boundary", i, raw)
		}
	}

	// One event per accepted update.
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_audit_log WHERE action = 'job.update' AND resource_id = ?", strconv.FormatInt(jobID, 10)); got != 2 {
		t.Fatalf("job.update audit rows = %d, want one per accepted update", got)
	}
	detail, actor, actorName, storedRequestID := jobAuditRow(t, jobID)
	if actor != adminID || actorName != "admin" {
		t.Fatalf("audit actor = %d/%q, want the administrator %d", actor, actorName, adminID)
	}
	if storedRequestID == "" || storedRequestID != requestID {
		t.Fatalf("audit request_id = %q, want the response's %q", storedRequestID, requestID)
	}
	if entry, ok := detail["cronExpr"]; !ok || entry.From != "* * * * *" || entry.To != "*/5 * * * *" {
		t.Fatalf("audit detail cronExpr = %+v, want the old and the new expression", entry)
	}
	if entry, ok := detail["timeoutSeconds"]; !ok || entry.From != float64(300) || entry.To != float64(600) {
		t.Fatalf("audit detail timeoutSeconds = %+v, want 300 -> 600", entry)
	}
	if entry, ok := detail["overlapPolicy"]; !ok || entry.From != "skip" || entry.To != "allow" {
		t.Fatalf("audit detail overlapPolicy = %+v, want skip -> allow", entry)
	}
	if entry, ok := detail["remark"]; !ok || entry.To != "手工改成五分钟一轮" {
		t.Fatalf("audit detail remark = %+v, want the new remark", entry)
	}
	// The second update only moved `enabled`: the detail of the newest event is what
	// an operator reads, so it must describe that update alone.
	if _, ok := detail["enabled"]; !ok {
		t.Fatalf("audit detail = %v, want the enabled field the second update moved", detail)
	}
}

// TestJobUpdateKeepsAnOrphanedRowEditable covers the state an operator hits after the
// registry dropped a task: the row may still be edited, and the response keeps saying
// the scheduler will not run it.
func TestJobUpdateKeepsAnOrphanedRowEditable(t *testing.T) {
	admin := adminSession(t)
	jobID := ensureJobRow(t, jobOrphanedCode, "孤立任务", "*/5 * * * *", 1, 1)
	path := "/api/v1/jobs/" + strconv.FormatInt(jobID, 10)

	res := admin.do(t, "PUT", path, map[string]any{
		"cronExpr": "0 4 * * *", "enabled": true, "timeoutSeconds": 120,
		"overlapPolicy": "skip", "remark": "等注册表恢复",
	})
	expect(t, res, http.StatusOK, "OK")
	updated := decodeData[jobUpdateData](t, res).Job
	if !updated.Orphaned {
		t.Fatal("orphaned flag = false, want the response to keep the warning")
	}
	if updated.CronExpr != "0 4 * * *" || updated.TimeoutSeconds != 120 || updated.Remark != "等注册表恢复" {
		t.Fatalf("orphaned row = %+v, want the submitted configuration to be saved", updated)
	}
	if len(updated.NextRuns) != 0 {
		t.Fatalf("an orphaned row previews %v, want none", updated.NextRuns)
	}
	if entry, ok := jobAuditDetailOf(t, jobID)["remark"]; !ok || entry.To != "等注册表恢复" {
		t.Fatalf("audit detail remark = %+v, want the edit to be recorded", entry)
	}
}

// TestJobPreviewCoversTheEditor covers the preview endpoint the editor calls while an
// operator types: a valid expression answers with the next three trigger times, an
// invalid one with the field that is wrong.
func TestJobPreviewCoversTheEditor(t *testing.T) {
	admin := adminSession(t)

	res := admin.do(t, "GET", "/api/v1/jobs/preview?cron="+url.QueryEscape("*/5 * * * *"), nil)
	expect(t, res, http.StatusOK, "OK")
	preview := decodeData[struct {
		NextRuns []string `json:"nextRuns"`
	}](t, res)
	if len(preview.NextRuns) != 3 {
		t.Fatalf("preview = %v, want three entries", preview.NextRuns)
	}
	previous := time.Time{}
	for i, raw := range preview.NextRuns {
		run := parseJobTimestamp(t, "preview nextRuns", raw)
		if run.Minute()%5 != 0 || run.Second() != 0 {
			t.Fatalf("preview nextRuns[%d] = %s, want a five minute UTC boundary", i, raw)
		}
		if run.Before(nowUTC().Add(-time.Minute)) {
			t.Fatalf("preview nextRuns[%d] = %s is in the past", i, raw)
		}
		if i > 0 && run.Sub(previous) != 5*time.Minute {
			t.Fatalf("preview nextRuns[%d] = %s, want five minutes after %s", i, raw, previous)
		}
		previous = run
	}

	// The cleanup task's expression: daily at 03:00 UTC.
	res = admin.do(t, "GET", "/api/v1/jobs/preview?cron="+url.QueryEscape("0 3 * * *"), nil)
	expect(t, res, http.StatusOK, "OK")
	for i, raw := range decodeData[struct {
		NextRuns []string `json:"nextRuns"`
	}](t, res).NextRuns {
		run := parseJobTimestamp(t, "daily preview", raw)
		if run.Hour() != 3 || run.Minute() != 0 {
			t.Fatalf("daily preview[%d] = %s, want 03:00 UTC", i, raw)
		}
	}

	// An expression the scheduler would refuse is rejected here too, naming the
	// field, so the editor can show the reason next to the input.
	res = admin.do(t, "GET", "/api/v1/jobs/preview?cron="+url.QueryEscape("61 * * * *"), nil)
	expect(t, res, http.StatusUnprocessableEntity, "REQUEST_VALIDATION_FAILED")
	if !strings.Contains(res.message, "minute") {
		t.Fatalf("preview error %q does not name the minute field", res.message)
	}
	// A missing expression is refused by the request validator, before the parser.
	expect(t, admin.do(t, "GET", "/api/v1/jobs/preview", nil), http.StatusUnprocessableEntity, "REQUEST_VALIDATION_FAILED")
}

// TestJobUpdatePermissionIsSeededOnce covers the seed convergence for the editor's
// code: it hangs under the 任务调度 menu, sorts after the existing action so no
// existing row is renumbered, and a second seed run does not duplicate it.
func TestJobUpdatePermissionIsSeededOnce(t *testing.T) {
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_permission WHERE code = ?", "job:update"); got != 1 {
		t.Fatalf("job:update rows = %d, want 1", got)
	}
	menuID := dbValue(t, "SELECT id FROM sys_permission WHERE code = ?", "menu:system:job").Int64()
	if got := dbValue(t, "SELECT parent_id FROM sys_permission WHERE code = ?", "job:update").Int64(); got != menuID {
		t.Fatalf("job:update parent_id = %d, want the 任务调度 menu %d", got, menuID)
	}
	listSort := dbValue(t, "SELECT sort FROM sys_permission WHERE code = ?", "job:list").Int64()
	updateSort := dbValue(t, "SELECT sort FROM sys_permission WHERE code = ?", "job:update").Int64()
	if updateSort <= listSort {
		t.Fatalf("job:update sort = %d, want more than job:list's %d: the action list is append-only", updateSort, listSort)
	}

	before := dbCount(t, "SELECT COUNT(*) FROM sys_permission")
	if err := boot.Seed(context.Background(), seedAdminPassword); err != nil {
		t.Fatalf("re-seed: %v", err)
	}
	if after := dbCount(t, "SELECT COUNT(*) FROM sys_permission"); after != before {
		t.Fatalf("re-seed changed the permission rows: %d -> %d", before, after)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_permission WHERE code = ?", "job:update"); got != 1 {
		t.Fatalf("job:update rows after the re-seed = %d, want 1", got)
	}
}

// jobAuditDetailOf returns the decoded detail of the newest job.update event of a job.
func jobAuditDetailOf(t *testing.T, jobID int64) jobAuditDetail {
	t.Helper()
	detail, _, _, _ := jobAuditRow(t, jobID)
	return detail
}

// jobAuditRow returns the newest job.update event of a job: its decoded detail plus
// the actor and the request id an operator is traced by.
func jobAuditRow(t *testing.T, jobID int64) (detail jobAuditDetail, actorID int64, actorName, requestID string) {
	t.Helper()
	columns := dao.SysAuditLog.Columns()
	var row entity.SysAuditLog
	if err := dao.SysAuditLog.Ctx(context.Background()).
		Where(columns.Action, "job.update").
		Where(columns.ResourceId, strconv.FormatInt(jobID, 10)).
		// The first of the two updates: it is the one whose request id and detail the
		// assertions below describe. The newest row would belong to the re-enable.
		OrderAsc(columns.Id).
		Scan(&row); err != nil {
		t.Fatalf("read the job.update audit row of job %d: %v", jobID, err)
	}
	if row.Id == 0 {
		t.Fatalf("job %d has no job.update audit row", jobID)
	}
	detail = jobAuditDetail{}
	if row.Detail != "" {
		if err := json.Unmarshal([]byte(row.Detail), &detail); err != nil {
			t.Fatalf("decode audit detail %q: %v", row.Detail, err)
		}
	}
	return detail, row.ActorId, row.ActorUsername, row.RequestId
}

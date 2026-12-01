//go:build integration

package integration_test

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/boot"
)

// triggeredRun is the payload of POST /jobs/{id}/run: the record the request
// queued, plus the note that explains an explicit run of a disabled job.
type triggeredRun struct {
	Run  jobRunItem `json:"run"`
	Note string     `json:"note"`
}

// TestJobManualRunRequiresRunPermission is the ticket's permission half: seeing the
// schedule is not running it, so a caller holding only job:list gets a 403, the
// refusal is audited as an authz denial, and nothing is queued. Granting job:run is
// enough to trigger the same job.
func TestJobManualRunRequiresRunPermission(t *testing.T) {
	admin := adminSession(t)
	code := uniqueCode("it.job.manual_denied")
	jobID := ensureJobRow(t, code, "手动触发权限任务", "*/5 * * * *", 1, 0)
	path := fmt.Sprintf("/api/v1/jobs/%d/run", jobID)

	username := uniqueUsername("job_operator")
	userID := createUser(t, username, testUserPassword)
	user := activateUser(t, username, testUserPassword, testUserNewPassword)

	// job:list only: the account may watch the schedule, not start anything.
	roleCode := uniqueCode("role_job_operator")
	roleID := createRole(t, admin, roleCode, []string{"job:list"})
	assignRoles(t, admin, userID, []string{roleCode})
	expect(t, user.do(t, "GET", "/api/v1/jobs", nil), http.StatusOK, "OK")

	expect(t, user.do(t, "POST", path, nil), http.StatusForbidden, "RBAC_PERMISSION_DENIED")
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_audit_log WHERE actor_id = ? AND action = 'authz.deny' AND resource = ? AND result = 'failure'", userID, "job:run"); got != 1 {
		t.Fatalf("job:run denial audit rows = %d, want 1", got)
	}
	// A refused trigger leaves no trace in the queue: the operator did not ask for
	// an execution, and the schedule should not be charged with one.
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_job_run WHERE job_id = ?", jobID); got != 0 {
		t.Fatalf("job %d has %d run record(s) after a denied trigger, want 0", jobID, got)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_audit_log WHERE action = ? AND actor_id = ?", "job.run.manual", userID); got != 0 {
		t.Fatalf("denied trigger wrote %d job.run.manual audit row(s), want 0", got)
	}

	// The same call with the code granted queues the run.
	setRolePermissions(t, admin, roleID, []string{"job:list", "job:run"})
	res := user.do(t, "POST", path, nil)
	expect(t, res, http.StatusCreated, "OK")
	run := decodeData[triggeredRun](t, res).Run
	if run.JobId != jobID || run.Status != "queued" || run.TriggerType != "manual" {
		t.Fatalf("triggered run = %+v, want a queued manual run of job %d", run, jobID)
	}
	if run.OperatorId != userID {
		t.Fatalf("operator_id = %d, want the caller %d", run.OperatorId, userID)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_job_run WHERE job_id = ?", jobID); got != 1 {
		t.Fatalf("job %d has %d run record(s) after one trigger, want 1", jobID, got)
	}
}

// TestJobManualRunQueuesOneRun covers the trigger itself: one queued row, attributed
// to the caller, with the job code copied onto it, plus the audit event carrying the
// request id and the code. Nothing executes inside the request — the record is still
// `queued` when the answer arrives; the scheduler claims it (ADR-0023).
//
// The second half runs a disabled job: an operator asking explicitly is not
// overridden by `enabled`, and the response says so instead of silently differing
// from the schedule.
func TestJobManualRunQueuesOneRun(t *testing.T) {
	admin := adminSession(t)
	code := uniqueCode("it.job.manual")
	jobID := ensureJobRow(t, code, "手动触发任务", "*/5 * * * *", 1, 0)

	requestedAt := time.Now().UTC().Add(-time.Second)
	res := admin.do(t, "POST", fmt.Sprintf("/api/v1/jobs/%d/run", jobID), nil)
	expect(t, res, http.StatusCreated, "OK")
	requestID := res.header.Get("X-Request-Id")
	data := decodeData[triggeredRun](t, res)
	run := data.Run

	if run.Id == 0 {
		t.Fatal("the trigger did not return a run id")
	}
	if run.JobId != jobID || run.JobCode != code {
		t.Fatalf("run describes job %d/%q, want %d/%q", run.JobId, run.JobCode, jobID, code)
	}
	if run.TriggerType != "manual" {
		t.Fatalf("trigger_type = %q, want manual", run.TriggerType)
	}
	if run.Status != "queued" {
		t.Fatalf("status = %q, want queued: the request must not execute anything", run.Status)
	}
	if run.OperatorId != admin.userID() {
		t.Fatalf("operator_id = %d, want the caller %d", run.OperatorId, admin.userID())
	}
	if run.Attempt != 1 {
		t.Fatalf("attempt = %d, want 1", run.Attempt)
	}
	if run.StartedAt != "" || run.FinishedAt != "" || run.ClaimedBy != "" {
		t.Fatalf("queued run already carries an execution (%+v), want none", run)
	}
	queuedAt := parseJobTimestamp(t, "queuedAt", run.QueuedAt)
	if queuedAt.Before(requestedAt.Add(-time.Minute)) || queuedAt.After(time.Now().UTC().Add(time.Minute)) {
		t.Fatalf("queued_at = %s, want around the request time %s", run.QueuedAt, requestedAt)
	}
	if data.Note != "" {
		t.Fatalf("note = %q, want none for an enabled job", data.Note)
	}

	// Exactly one record, and it is the stored one: the payload above is not the
	// only thing that has to be right, the queue is.
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_job_run WHERE job_id = ?", jobID); got != 1 {
		t.Fatalf("job %d has %d run record(s), want exactly 1", jobID, got)
	}
	if got := dbValue(t, "SELECT trigger_type FROM sys_job_run WHERE id = ?", run.Id).String(); got != "manual" {
		t.Fatalf("stored trigger_type = %q, want manual", got)
	}
	if got := dbValue(t, "SELECT status FROM sys_job_run WHERE id = ?", run.Id).String(); got != "queued" {
		t.Fatalf("stored status = %q, want queued", got)
	}
	if got := dbValue(t, "SELECT operator_id FROM sys_job_run WHERE id = ?", run.Id).Int64(); got != admin.userID() {
		t.Fatalf("stored operator_id = %d, want %d", got, admin.userID())
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_job_run WHERE id = ? AND queued_at IS NOT NULL", run.Id); got != 1 {
		t.Fatal("stored queued_at is empty: the trigger has to record when it was enqueued")
	}

	// The audit event names the request and the job: "who ran it" has to be
	// answerable from the audit trail alone (spec decision 11).
	auditWhere := "FROM sys_audit_log WHERE action = ? AND actor_id = ? AND resource = ? AND resource_id = ?"
	auditArgs := []any{"job.run.manual", admin.userID(), "job", strconv.FormatInt(jobID, 10)}
	if got := dbCount(t, "SELECT COUNT(*) "+auditWhere, auditArgs...); got != 1 {
		t.Fatalf("job.run.manual audit rows = %d, want 1", got)
	}
	if got := dbValue(t, "SELECT request_id "+auditWhere, auditArgs...).String(); got != requestID {
		t.Fatalf("audit request_id = %q, want the response's %q", got, requestID)
	}
	detail := dbValue(t, "SELECT detail "+auditWhere, auditArgs...).String()
	if !strings.Contains(detail, code) {
		t.Fatalf("audit detail = %s, want the job code %q", detail, code)
	}

	// A disabled job is runnable on explicit request: `enabled` gates the cron entry,
	// not an operator who asks for one execution now. The answer says so.
	disabledID := ensureJobRow(t, uniqueCode("it.job.manual_off"), "停用任务", "*/5 * * * *", 0, 0)
	res = admin.do(t, "POST", fmt.Sprintf("/api/v1/jobs/%d/run", disabledID), nil)
	expect(t, res, http.StatusCreated, "OK")
	disabled := decodeData[triggeredRun](t, res)
	if disabled.Run.Status != "queued" || disabled.Run.TriggerType != "manual" {
		t.Fatalf("disabled job trigger = %+v, want a queued manual run", disabled.Run)
	}
	if !strings.Contains(disabled.Note, "停用") {
		t.Fatalf("note = %q, want it to state that the disabled job was run on request", disabled.Note)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_job_run WHERE job_id = ? AND trigger_type = 'manual'", disabledID); got != 1 {
		t.Fatalf("disabled job has %d manual run record(s), want 1", got)
	}
}

// TestJobManualRunRejectsUnknownAndOrphaned covers the two refusals: an id nobody
// holds is a 404, and a row the registry dropped is a 422 — the scheduler could only
// fail it with "task is not registered", so the operator is told instead of being
// handed an execution record they cannot fix from the UI.
func TestJobManualRunRejectsUnknownAndOrphaned(t *testing.T) {
	admin := adminSession(t)

	expect(t, admin.do(t, "POST", "/api/v1/jobs/999999999/run", nil),
		http.StatusNotFound, "RESOURCE_NOT_FOUND")

	code := uniqueCode("it.job.manual_orphan")
	jobID := ensureJobRow(t, code, "孤立任务", "*/5 * * * *", 1, 1)
	res := admin.do(t, "POST", fmt.Sprintf("/api/v1/jobs/%d/run", jobID), nil)
	expect(t, res, http.StatusUnprocessableEntity, "REQUEST_VALIDATION_FAILED")
	// The message has to say which task and why: the operator's next step is to
	// remove it or redeploy the registry entry.
	if !strings.Contains(res.message, code) || !strings.Contains(res.message, "orphaned") {
		t.Fatalf("orphaned refusal message = %q, want the job code and the orphaned reason", res.message)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_job_run WHERE job_id = ?", jobID); got != 0 {
		t.Fatalf("orphaned job has %d run record(s), want 0", got)
	}
	// A refusal is not a manual run, so it is not audited as one either.
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_audit_log WHERE action = ? AND resource_id = ?", "job.run.manual", strconv.FormatInt(jobID, 10)); got != 0 {
		t.Fatalf("orphaned refusal wrote %d job.run.manual audit row(s), want 0", got)
	}
}

// TestJobRunPermissionIsSeededOnce proves the new code is part of the baseline: it
// hangs under the 任务调度 menu, sorts after job:list so it is appended to the action
// list, and a re-seed does not duplicate it.
func TestJobRunPermissionIsSeededOnce(t *testing.T) {
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_permission WHERE code = ?", "job:run"); got != 1 {
		t.Fatalf("job:run rows = %d, want 1", got)
	}
	menuID := dbValue(t, "SELECT id FROM sys_permission WHERE code = ?", "menu:system:job").Int64()
	if got := dbValue(t, "SELECT parent_id FROM sys_permission WHERE code = ?", "job:run").Int64(); got != menuID {
		t.Fatalf("job:run parent_id = %d, want the 任务调度 menu %d", got, menuID)
	}
	if got := dbValue(t, "SELECT type FROM sys_permission WHERE code = ?", "job:run").String(); got != "api" {
		t.Fatalf("job:run type = %q, want api", got)
	}
	if got := dbValue(t, "SELECT name FROM sys_permission WHERE code = ?", "job:run").String(); got != "立即执行任务" {
		t.Fatalf("job:run name = %q, want 立即执行任务", got)
	}
	listSort := dbValue(t, "SELECT sort FROM sys_permission WHERE code = ?", "job:list").Int64()
	runSort := dbValue(t, "SELECT sort FROM sys_permission WHERE code = ?", "job:run").Int64()
	if runSort <= listSort {
		t.Fatalf("job:run sort = %d, want more than job:list's %d (appended, never inserted)", runSort, listSort)
	}

	before := dbCount(t, "SELECT COUNT(*) FROM sys_permission")
	if err := boot.Seed(context.Background(), seedAdminPassword); err != nil {
		t.Fatalf("re-seed: %v", err)
	}
	if after := dbCount(t, "SELECT COUNT(*) FROM sys_permission"); after != before {
		t.Fatalf("re-seed changed the permission rows: %d -> %d", before, after)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_permission WHERE code = ?", "job:run"); got != 1 {
		t.Fatalf("job:run rows after the re-seed = %d, want 1", got)
	}
}

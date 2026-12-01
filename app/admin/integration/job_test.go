//go:build integration

package integration_test

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/os/gtime"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/boot"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/do"
)

// Built-in task codes (app/job/internal/service/job/builtins.go). The admin harness
// never starts the scheduler, so in a real deployment these rows appear when the job
// process registers them; the tests below write them the way that alignment would.
const (
	jobHeartbeatCode = "system.heartbeat"
	jobCleanupCode   = "system.job_runs.cleanup"
)

// jobTimestampLayout is the layout the job endpoints emit.
const jobTimestampLayout = "2006-01-02 15:04:05"

type jobListItem struct {
	Id             int64    `json:"id"`
	Code           string   `json:"code"`
	Name           string   `json:"name"`
	CronExpr       string   `json:"cronExpr"`
	Enabled        bool     `json:"enabled"`
	TimeoutSeconds int      `json:"timeoutSeconds"`
	OverlapPolicy  string   `json:"overlapPolicy"`
	Orphaned       bool     `json:"orphaned"`
	LastRunAt      string   `json:"lastRunAt"`
	LastStatus     string   `json:"lastStatus"`
	LastDurationMs int64    `json:"lastDurationMs"`
	NextRuns       []string `json:"nextRuns"`
}

type jobListData struct {
	Total int           `json:"total"`
	List  []jobListItem `json:"list"`
}

type jobRunItem struct {
	Id            int64  `json:"id"`
	JobId         int64  `json:"jobId"`
	JobCode       string `json:"jobCode"`
	TriggerType   string `json:"triggerType"`
	Status        string `json:"status"`
	OperatorId    int64  `json:"operatorId"`
	QueuedAt      string `json:"queuedAt"`
	StartedAt     string `json:"startedAt"`
	FinishedAt    string `json:"finishedAt"`
	DurationMs    int64  `json:"durationMs"`
	ClaimedBy     string `json:"claimedBy"`
	Attempt       int    `json:"attempt"`
	ErrorMessage  string `json:"errorMessage"`
	ResultSummary string `json:"resultSummary"`
}

type jobRunListData struct {
	Total int          `json:"total"`
	List  []jobRunItem `json:"list"`
}

// TestJobEndpointsRequirePermission is the ticket's 403 matrix: every read-only job
// endpoint answers RBAC_PERMISSION_DENIED to a caller without job:list, including the
// record detail, and answers normally once the code is granted.
func TestJobEndpointsRequirePermission(t *testing.T) {
	admin := adminSession(t)
	jobID := ensureJobRow(t, jobHeartbeatCode, "调度心跳", "* * * * *", 1, 0)
	runID := insertJobRun(t, jobID, jobHeartbeatCode, "success", time.Now().UTC().Add(-time.Minute))

	username := uniqueUsername("job_reader")
	userID := createUser(t, username, testUserPassword)
	user := activateUser(t, username, testUserPassword, testUserNewPassword)

	paths := []string{
		"/api/v1/jobs",
		"/api/v1/jobs/runs",
		"/api/v1/jobs/runs/" + strconv.FormatInt(runID, 10),
	}
	for _, path := range paths {
		expect(t, user.do(t, "GET", path, nil), http.StatusForbidden, "RBAC_PERMISSION_DENIED")
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_audit_log WHERE actor_id = ? AND action = 'authz.deny' AND resource = ? AND result = 'failure'", userID, "job:list"); got != int64(len(paths)) {
		t.Fatalf("job:list denial audit rows = %d, want %d", got, len(paths))
	}

	roleCode := uniqueCode("role_job_reader")
	createRole(t, admin, roleCode, []string{"job:list"})
	assignRoles(t, admin, userID, []string{roleCode})
	for _, path := range paths {
		expect(t, user.do(t, "GET", path, nil), http.StatusOK, "OK")
	}
}

// TestJobListDescribesTheRegistry covers the list contract: the configured columns,
// the last-run summary and, for an enabled job, three upcoming UTC trigger times
// computed from cron_expr.
func TestJobListDescribesTheRegistry(t *testing.T) {
	admin := adminSession(t)
	heartbeatID := ensureJobRow(t, jobHeartbeatCode, "调度心跳", "* * * * *", 1, 0)
	ensureJobRow(t, jobCleanupCode, "执行记录清理", "0 3 * * *", 1, 0)
	// A stopped job, a job the registry dropped and a job whose expression the
	// scheduler refuses: none of them may promise a trigger.
	ensureJobRow(t, "it.job.disabled", "停用任务", "*/5 * * * *", 0, 0)
	ensureJobRow(t, "it.job.orphaned", "孤立任务", "*/5 * * * *", 1, 1)
	ensureJobRow(t, "it.job.invalid_cron", "非法表达式任务", "61 * * * *", 1, 0)

	requestedAt := time.Now().UTC().Add(-time.Second)
	res := admin.do(t, "GET", "/api/v1/jobs?page=1&pageSize=100", nil)
	expect(t, res, http.StatusOK, "OK")
	data := decodeData[jobListData](t, res)
	for _, code := range []string{jobHeartbeatCode, jobCleanupCode, "it.job.disabled", "it.job.orphaned", "it.job.invalid_cron"} {
		rowByCode(t, data, code)
	}

	heartbeat := rowByCode(t, data, jobHeartbeatCode)
	if !heartbeat.Enabled || heartbeat.Orphaned {
		t.Fatalf("heartbeat flags = enabled:%v orphaned:%v, want true/false", heartbeat.Enabled, heartbeat.Orphaned)
	}
	if heartbeat.CronExpr != "* * * * *" || heartbeat.TimeoutSeconds != 300 || heartbeat.OverlapPolicy != "skip" {
		t.Fatalf("heartbeat configuration = %+v, want the stored cron, timeout and overlap policy", heartbeat)
	}
	// `* * * * *` fires every minute, so the preview is three consecutive minutes
	// after the request, in UTC with the seconds at 0.
	if len(heartbeat.NextRuns) != 3 {
		t.Fatalf("heartbeat nextRuns = %v, want 3 entries", heartbeat.NextRuns)
	}
	previous := time.Time{}
	for i, raw := range heartbeat.NextRuns {
		run := parseJobTimestamp(t, "heartbeat nextRuns", raw)
		if run.Before(requestedAt) {
			t.Fatalf("heartbeat nextRuns[%d] = %s is not in the future (%s was the request)", i, raw, requestedAt)
		}
		if i > 0 && run.Sub(previous) != time.Minute {
			t.Fatalf("heartbeat nextRuns[%d] = %s, want one minute after %s", i, raw, previous)
		}
		if run.Second() != 0 {
			t.Fatalf("heartbeat nextRuns[%d] = %q, want the seconds fixed at 0", i, raw)
		}
		previous = run
	}

	// `0 3 * * *`: every day at 03:00 UTC, one day apart.
	cleanup := rowByCode(t, data, jobCleanupCode)
	if len(cleanup.NextRuns) != 3 {
		t.Fatalf("cleanup nextRuns = %v, want 3 entries", cleanup.NextRuns)
	}
	for i, raw := range cleanup.NextRuns {
		run := parseJobTimestamp(t, "cleanup nextRuns", raw)
		if run.Hour() != 3 || run.Minute() != 0 {
			t.Fatalf("cleanup nextRuns[%d] = %s, want 03:00 UTC", i, raw)
		}
		if i > 0 {
			if gap := run.Sub(parseJobTimestamp(t, "cleanup nextRuns", cleanup.NextRuns[i-1])); gap != 24*time.Hour {
				t.Fatalf("cleanup nextRuns[%d] is %s after the previous one, want 24h", i, gap)
			}
		}
	}

	for _, code := range []string{"it.job.disabled", "it.job.orphaned", "it.job.invalid_cron"} {
		if runs := rowByCode(t, data, code).NextRuns; len(runs) != 0 {
			t.Fatalf("%s nextRuns = %v, want none", code, runs)
		}
	}

	// The last-run summary is what the scheduler last wrote for that job.
	if _, err := execSQL(
		"UPDATE sys_job SET last_run_at = ?, last_status = ?, last_duration_ms = ? WHERE id = ?",
		time.Now().UTC().Add(-30*time.Second), "failure", 1234, heartbeatID,
	); err != nil {
		t.Fatalf("write the last-run summary: %v", err)
	}
	res = admin.do(t, "GET", "/api/v1/jobs?page=1&pageSize=100", nil)
	expect(t, res, http.StatusOK, "OK")
	refreshed := rowByCode(t, decodeData[jobListData](t, res), jobHeartbeatCode)
	if refreshed.LastStatus != "failure" || refreshed.LastDurationMs != 1234 || refreshed.LastRunAt == "" {
		t.Fatalf("last-run summary = %+v, want failure/1234ms with a timestamp", refreshed)
	}
	parseJobTimestamp(t, "lastRunAt", refreshed.LastRunAt)

	// Pagination: one row per page, with the total still reporting everything.
	res = admin.do(t, "GET", "/api/v1/jobs?page=1&pageSize=1", nil)
	expect(t, res, http.StatusOK, "OK")
	paged := decodeData[jobListData](t, res)
	if len(paged.List) != 1 || paged.Total != data.Total {
		t.Fatalf("page of size 1 = %d row(s) with total %d, want 1 row and total %d", len(paged.List), paged.Total, data.Total)
	}
}

// TestJobRunsFiltersAndDetail covers the execution history: the filters, the
// newest-first order, the detail payload with the failure reason, and the 404 for an
// unknown id.
func TestJobRunsFiltersAndDetail(t *testing.T) {
	admin := adminSession(t)
	jobID := ensureJobRow(t, jobCleanupCode, "执行记录清理", "0 3 * * *", 1, 0)
	code := uniqueCode("it.job.runs")
	now := time.Now().UTC().Truncate(time.Second)

	successID := insertJobRun(t, jobID, code, "success", now.Add(-10*time.Minute))
	failureID := insertJobRun(t, jobID, code, "failure", now.Add(-5*time.Minute))
	skippedID := insertJobRun(t, jobID, code, "skipped", now.Add(-2*time.Minute))
	// A row of another job, queued more recently than all of the above: it must not
	// leak into a filtered result, while the job's own filters must catch it.
	insertJobRun(t, jobID, uniqueCode("it.job.other"), "failure", now.Add(-time.Minute))
	if _, err := execSQL(
		"UPDATE sys_job_run SET error_message = ?, result_summary = ? WHERE id = ?",
		"boom: the database went away", "deleted 0 execution record(s)", failureID,
	); err != nil {
		t.Fatalf("write the failure reason: %v", err)
	}

	list := getJobRuns(t, admin, "/api/v1/jobs/runs?jobCode="+code+"&page=1&pageSize=50")
	if list.Total != 3 || len(list.List) != 3 {
		t.Fatalf("runs for %s = %d (total %d), want 3", code, len(list.List), list.Total)
	}
	// Newest first.
	if list.List[0].Id != skippedID || list.List[1].Id != failureID || list.List[2].Id != successID {
		t.Fatalf("runs are not newest first: %+v", list.List)
	}
	if list.List[0].JobCode != code || list.List[0].JobId != jobID || list.List[0].TriggerType != "schedule" {
		t.Fatalf("run row = %+v, want job %d/%s triggered by the schedule", list.List[0], jobID, code)
	}

	failures := getJobRuns(t, admin, "/api/v1/jobs/runs?jobCode="+code+"&status=failure")
	if failures.Total != 1 || len(failures.List) != 1 || failures.List[0].Id != failureID {
		t.Fatalf("status filter = %+v, want exactly the failure row", failures)
	}
	if failures.List[0].ErrorMessage == "" {
		t.Fatal("failure row lost its error_message")
	}
	successes := getJobRuns(t, admin, "/api/v1/jobs/runs?jobCode="+code+"&status=success")
	if successes.Total != 1 || len(successes.List) != 1 || successes.List[0].Id != successID {
		t.Fatalf("success filter = %+v, want exactly the success row", successes)
	}

	// The window filters on queued_at: the last seven minutes keep the failure and
	// the skipped row, and drop the ten-minute-old success. The upper bound is sent
	// in the space separated layout to prove both spellings are accepted.
	from := url.QueryEscape(now.Add(-7 * time.Minute).Format(time.RFC3339))
	if windowed := getJobRuns(t, admin, "/api/v1/jobs/runs?jobCode="+code+"&from="+from); windowed.Total != 2 {
		t.Fatalf("from filter kept %d rows, want 2: %+v", windowed.Total, windowed.List)
	}
	// The space separated layout carries no zone, and the parser reads it as server
	// local time the way every other endpoint does, so the example has to be
	// rendered in local time to denote the same instant.
	to := url.QueryEscape(now.Add(-3 * time.Minute).Local().Format("2006-01-02 15:04:05"))
	if windowed := getJobRuns(t, admin, "/api/v1/jobs/runs?jobCode="+code+"&to="+to); windowed.Total != 2 {
		t.Fatalf("to filter kept %d rows, want 2: %+v", windowed.Total, windowed.List)
	}

	byJobID := getJobRuns(t, admin, "/api/v1/jobs/runs?jobId="+strconv.FormatInt(jobID, 10))
	if byJobID.Total != 4 {
		t.Fatalf("jobId filter kept %d rows, want the 4 records of job %d: %+v", byJobID.Total, jobID, byJobID.List)
	}

	// Detail: the same shape plus the failure reason and the result summary.
	res := admin.do(t, "GET", "/api/v1/jobs/runs/"+strconv.FormatInt(failureID, 10), nil)
	expect(t, res, http.StatusOK, "OK")
	detail := decodeData[struct {
		Run jobRunItem `json:"run"`
	}](t, res).Run
	if detail.Id != failureID || detail.Status != "failure" {
		t.Fatalf("detail = %+v, want the failure row", detail)
	}
	if detail.ErrorMessage != "boom: the database went away" {
		t.Fatalf("detail errorMessage = %q", detail.ErrorMessage)
	}
	if detail.ResultSummary != "deleted 0 execution record(s)" {
		t.Fatalf("detail resultSummary = %q", detail.ResultSummary)
	}
	if detail.QueuedAt == "" || detail.Attempt != 1 {
		t.Fatalf("detail is missing queued_at or attempt: %+v", detail)
	}

	// An id nobody holds is a 404, not an empty payload.
	expect(t, admin.do(t, "GET", "/api/v1/jobs/runs/999999999", nil), http.StatusNotFound, "RESOURCE_NOT_FOUND")

	// A status the schema does not define is rejected instead of silently matching
	// nothing, and so is a timestamp that is neither accepted layout.
	expect(t, admin.do(t, "GET", "/api/v1/jobs/runs?status=exploded", nil),
		http.StatusUnprocessableEntity, "REQUEST_VALIDATION_FAILED")
	expect(t, admin.do(t, "GET", "/api/v1/jobs/runs?from=not-a-time", nil),
		http.StatusUnprocessableEntity, "REQUEST_VALIDATION_FAILED")
}

// TestJobMenuIsSeededOnce proves the seed converges: the menu and its API permission
// exist exactly once, the menu hangs under 系统管理 pointing at the component the web
// app serves, and re-running the seed does not duplicate them.
func TestJobMenuIsSeededOnce(t *testing.T) {
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_permission WHERE code = ?", "menu:system:job"); got != 1 {
		t.Fatalf("menu:system:job rows = %d, want 1", got)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_permission WHERE code = ?", "job:list"); got != 1 {
		t.Fatalf("job:list rows = %d, want 1", got)
	}
	menuID := dbValue(t, "SELECT id FROM sys_permission WHERE code = ?", "menu:system:job").Int64()
	systemMenuID := dbValue(t, "SELECT id FROM sys_permission WHERE code = ?", "menu:system").Int64()
	if got := dbValue(t, "SELECT parent_id FROM sys_permission WHERE code = ?", "menu:system:job").Int64(); got != systemMenuID {
		t.Fatalf("menu:system:job parent_id = %d, want the 系统管理 menu %d", got, systemMenuID)
	}
	if got := dbValue(t, "SELECT component FROM sys_permission WHERE code = ?", "menu:system:job").String(); got != "system/job/index" {
		t.Fatalf("menu:system:job component = %q, want system/job/index", got)
	}
	if got := dbValue(t, "SELECT path FROM sys_permission WHERE code = ?", "menu:system:job").String(); got != "/system/job" {
		t.Fatalf("menu:system:job path = %q, want /system/job", got)
	}
	if got := dbValue(t, "SELECT name FROM sys_permission WHERE code = ?", "menu:system:job").String(); got != "任务调度" {
		t.Fatalf("menu:system:job name = %q, want 任务调度", got)
	}
	if got := dbValue(t, "SELECT parent_id FROM sys_permission WHERE code = ?", "job:list").Int64(); got != menuID {
		t.Fatalf("job:list is not bound to the 任务调度 menu (parent_id = %d, want %d)", got, menuID)
	}

	// The menu sorts after 审计日志, which is the position the ticket asks for.
	auditSort := dbValue(t, "SELECT sort FROM sys_permission WHERE code = ?", "menu:system:audit").Int64()
	jobSort := dbValue(t, "SELECT sort FROM sys_permission WHERE code = ?", "menu:system:job").Int64()
	if jobSort <= auditSort {
		t.Fatalf("menu:system:job sort = %d, want more than the 审计日志 menu's %d", jobSort, auditSort)
	}

	before := dbCount(t, "SELECT COUNT(*) FROM sys_permission")
	if err := boot.Seed(context.Background(), seedAdminPassword); err != nil {
		t.Fatalf("re-seed: %v", err)
	}
	if after := dbCount(t, "SELECT COUNT(*) FROM sys_permission"); after != before {
		t.Fatalf("re-seed changed the permission rows: %d -> %d", before, after)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_permission WHERE code IN (?, ?)", "menu:system:job", "job:list"); got != 2 {
		t.Fatalf("job menu and permission rows after the re-seed = %d, want 2", got)
	}
}

// getJobRuns calls the runs endpoint and decodes a successful page.
func getJobRuns(t *testing.T, admin *session, path string) jobRunListData {
	t.Helper()
	res := admin.do(t, "GET", path, nil)
	expect(t, res, http.StatusOK, "OK")
	return decodeData[jobRunListData](t, res)
}

// ensureJobRow creates the sys_job row of a task the way the registry alignment
// would, and returns its id.
func ensureJobRow(t *testing.T, code, name, cronExpr string, enabled, orphaned int) int64 {
	t.Helper()
	if id := dbValue(t, "SELECT id FROM sys_job WHERE code = ? AND deleted_at = 0", code).Int64(); id != 0 {
		return id
	}
	// InsertAndGetId rather than a raw INSERT: PostgreSQL has no LastInsertId, so
	// the generated id has to come from the ORM's dialect-aware path.
	id, err := dao.SysJob.Ctx(context.Background()).Data(do.SysJob{
		Code:           code,
		Name:           name,
		CronExpr:       cronExpr,
		Enabled:        enabled,
		TimeoutSeconds: 300,
		OverlapPolicy:  "skip",
		Orphaned:       orphaned,
		Remark:         "",
	}).InsertAndGetId()
	if err != nil || id == 0 {
		t.Fatalf("insert sys_job %s: id=%d err=%v", code, id, err)
	}
	return id
}

// insertJobRun records one execution of jobID, queued at queuedAt.
func insertJobRun(t *testing.T, jobID int64, code, status string, queuedAt time.Time) int64 {
	t.Helper()
	// Same reason as ensureJobRow: the id has to be read back the dialect-neutral
	// way, because PostgreSQL has no LastInsertId.
	id, err := dao.SysJobRun.Ctx(context.Background()).Data(do.SysJobRun{
		JobId:       jobID,
		JobCode:     code,
		TriggerType: "schedule",
		Status:      status,
		OperatorId:  0,
		QueuedAt:    gtime.NewFromTime(queuedAt),
		Attempt:     1,
	}).InsertAndGetId()
	if err != nil || id == 0 {
		t.Fatalf("insert sys_job_run %s/%s: id=%d err=%v", code, status, id, err)
	}
	return id
}

func parseJobTimestamp(t *testing.T, field, raw string) time.Time {
	t.Helper()
	parsed, err := time.ParseInLocation(jobTimestampLayout, raw, time.UTC)
	if err != nil {
		t.Fatalf("%s %q is not a %s timestamp: %v", field, raw, jobTimestampLayout, err)
	}
	return parsed
}

func rowByCode(t *testing.T, data jobListData, code string) jobListItem {
	t.Helper()
	for _, item := range data.List {
		if item.Code == code {
			return item
		}
	}
	codes := make([]string, 0, len(data.List))
	for _, item := range data.List {
		codes = append(codes, item.Code)
	}
	t.Fatalf("job list has no row for %s; saw [%s]", code, strings.Join(codes, ", "))
	return jobListItem{}
}

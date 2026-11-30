//go:build integration

package integration_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/gogf/gf/v2/frame/g"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/dao"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/do"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/container"
)

func TestAuditSnapshotSurvivesDepartmentDeletion(t *testing.T) {
	admin := adminSession(t)
	rootID := rootDeptID(t)
	deptID := createDept(t, admin, rootID, uniqueCode("snap_dept"))
	otherID := createDept(t, admin, rootID, uniqueCode("snap_other"))

	roleCode := uniqueCode("snap_role")
	createRoleWithScope(t, admin, roleCode, []string{"audit:list"}, "CUSTOM_DEPTS", []int64{deptID})
	actorName := uniqueUsername("snap_actor")
	actorID := createUserWithDepts(t, admin, actorName, testUserPassword, nil)
	assignRoles(t, admin, actorID, []string{roleCode})
	actor := activateUser(t, actorName, testUserPassword, testUserNewPassword)

	username := uniqueUsername("snap_user")
	userID := createUserWithDepts(t, admin, username, testUserPassword, []int64{deptID})
	activateUser(t, username, testUserPassword, testUserNewPassword)
	logID := dbValue(t,
		"SELECT id FROM sys_audit_log WHERE actor_id = ? AND action = 'auth.login' ORDER BY id DESC LIMIT 1",
		userID,
	).Int64()
	if logID == 0 {
		t.Fatal("user login audit log is missing")
	}
	if got := dbCount(t,
		"SELECT COUNT(*) FROM sys_audit_log_dept WHERE audit_log_id = ? AND dept_id = ?",
		logID, deptID,
	); got != 1 {
		t.Fatalf("audit snapshot rows before deletion = %d, want 1", got)
	}

	setUserDepts(t, admin, userID, []int64{otherID})
	res := admin.do(t, "DELETE", fmt.Sprintf("/api/v1/departments/%d", deptID), nil)
	expect(t, res, http.StatusOK, "OK")
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_dept WHERE id = ? AND deleted_at > 0", deptID); got != 1 {
		t.Fatalf("soft-deleted department rows = %d, want 1", got)
	}
	if got := dbCount(t,
		"SELECT COUNT(*) FROM sys_audit_log_dept WHERE audit_log_id = ? AND dept_id = ?",
		logID, deptID,
	); got != 1 {
		t.Fatalf("audit snapshot rows after deletion = %d, want 1", got)
	}
	if got := auditTotal(t, actor, userID); got == 0 {
		t.Fatal("custom department scope lost historical audit logs after department deletion")
	}
}

func TestAuditCleanupRemovesSnapshots(t *testing.T) {
	deptID := rootDeptID(t)
	oldID := insertAuditFixture(t, uniqueCode("audit_cleanup_old"), deptID, 200)
	recentID := insertAuditFixture(t, uniqueCode("audit_cleanup_recent"), deptID, 0)

	if err := container.Audit.Cleanup(context.Background(), 180); err != nil {
		t.Fatalf("audit cleanup: %v", err)
	}
	assertAuditFixtureRows(t, oldID, 0)
	assertAuditFixtureRows(t, recentID, 1)
}

func rootDeptID(t *testing.T) int64 {
	t.Helper()
	id := dbValue(t, "SELECT id FROM sys_dept WHERE code = 'ROOT' AND deleted_at = 0").Int64()
	if id == 0 {
		t.Fatal("seeded ROOT department is missing")
	}
	return id
}

func insertAuditFixture(t *testing.T, action string, deptID int64, ageDays int) int64 {
	t.Helper()
	ctx := context.Background()
	logID, err := g.DB().Model(dao.SysAuditLog.Table()).Data(do.SysAuditLog{
		ActorId:       1,
		ActorUsername: "audit-cleanup",
		Action:        action,
		Result:        "success",
	}).InsertAndGetId()
	if err != nil {
		t.Fatalf("insert audit log: %v", err)
	}
	if _, err = g.DB().Model(dao.SysAuditLogDept.Table()).Data(do.SysAuditLogDept{
		AuditLogId: logID,
		DeptId:     deptID,
	}).Insert(); err != nil {
		t.Fatalf("insert audit snapshot: %v", err)
	}
	if ageDays > 0 {
		if _, err = g.DB().Exec(ctx,
			"UPDATE sys_audit_log SET created_at = DATE_SUB(UTC_TIMESTAMP(), INTERVAL ? DAY) WHERE id = ?",
			ageDays, logID,
		); err != nil {
			t.Fatalf("age audit log: %v", err)
		}
	}
	return logID
}

func assertAuditFixtureRows(t *testing.T, logID int64, want int64) {
	t.Helper()
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_audit_log WHERE id = ?", logID); got != want {
		t.Fatalf("audit log %d rows = %d, want %d", logID, got, want)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_audit_log_dept WHERE audit_log_id = ?", logID); got != want {
		t.Fatalf("audit snapshot %d rows = %d, want %d", logID, got, want)
	}
}

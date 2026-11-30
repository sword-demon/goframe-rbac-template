//go:build integration

package integration_test

import (
	"fmt"
	"net/http"
	"strconv"
	"testing"
)

func TestSoftDeleteSchemaUsesIntegerSentinel(t *testing.T) {
	cases := []struct {
		table        string
		uniqueColumn string
	}{
		{"sys_user", "username"},
		{"sys_dept", "code"},
		{"sys_role", "code"},
		{"sys_permission", "code"},
	}
	for _, tc := range cases {
		t.Run(tc.table, func(t *testing.T) {
			columns := dbCount(t, `
				SELECT COUNT(*) FROM information_schema.COLUMNS
				WHERE TABLE_SCHEMA = DATABASE()
				  AND TABLE_NAME = ?
				  AND COLUMN_NAME = 'deleted_at'
				  AND DATA_TYPE = 'bigint'
				  AND IS_NULLABLE = 'NO'
				  AND COLUMN_DEFAULT = '0'`,
				tc.table,
			)
			if columns != 1 {
				t.Fatalf("%s.deleted_at must be BIGINT NOT NULL DEFAULT 0, matches = %d", tc.table, columns)
			}

			indexes := dbCount(t, `
				SELECT COUNT(*) FROM (
					SELECT INDEX_NAME
					FROM information_schema.STATISTICS
					WHERE TABLE_SCHEMA = DATABASE()
					  AND TABLE_NAME = ?
					  AND NON_UNIQUE = 0
					GROUP BY INDEX_NAME
					HAVING SUM(COLUMN_NAME = 'deleted_at') = 1
					   AND SUM(COLUMN_NAME = ?) = 1
				) AS uk`,
				tc.table, tc.uniqueColumn,
			)
			if indexes != 1 {
				t.Fatalf("%s must have one unique index on (%s, deleted_at), matches = %d", tc.table, tc.uniqueColumn, indexes)
			}
		})
	}
}

func TestSoftDeleteKeepsUniqueValuesReusable(t *testing.T) {
	admin := adminSession(t)

	username := uniqueUsername("soft_user")
	userID := createUserWithDepts(t, admin, username, testUserPassword, nil)
	expectConflict(t, admin.do(t, "POST", "/api/v1/users", map[string]any{
		"username": username, "password": testUserPassword, "nickname": username,
	}))
	deleteEntity(t, admin, "/api/v1/users", userID, "sys_user", "id")
	if got := dbCount(t,
		"SELECT COUNT(*) FROM sys_audit_log WHERE action = 'user.delete' AND resource_id = ?",
		strconv.FormatInt(userID, 10),
	); got != 1 {
		t.Fatalf("user.delete audit rows = %d, want 1", got)
	}
	newUserID := createUserWithDepts(t, admin, username, testUserPassword, nil)
	assertRecreated(t, "user", "sys_user", "username", username, userID, newUserID)

	roleCode := uniqueCode("soft_role")
	roleID := createRole(t, admin, roleCode, nil)
	expectConflict(t, admin.do(t, "POST", "/api/v1/roles", map[string]any{
		"code": roleCode, "name": "duplicate", "dataScopeType": "SELF",
	}))
	deleteEntity(t, admin, "/api/v1/roles", roleID, "sys_role", "id")
	newRoleID := createRole(t, admin, roleCode, nil)
	assertRecreated(t, "role", "sys_role", "code", roleCode, roleID, newRoleID)

	permissionCode := uniqueCode("soft_permission")
	permissionBody := map[string]any{"type": "api", "code": permissionCode, "name": "IT " + permissionCode}
	permissionID := createEntityID(t, admin, "/api/v1/permissions", "permission "+permissionCode, permissionBody)
	expectConflict(t, admin.do(t, "POST", "/api/v1/permissions", permissionBody))
	deleteEntity(t, admin, "/api/v1/permissions", permissionID, "sys_permission", "id")
	newPermissionID := createEntityID(t, admin, "/api/v1/permissions", "permission "+permissionCode, permissionBody)
	assertRecreated(t, "permission", "sys_permission", "code", permissionCode, permissionID, newPermissionID)

	rootID := dbValue(t, "SELECT id FROM sys_dept WHERE code = 'ROOT' AND deleted_at = 0").Int64()
	if rootID == 0 {
		t.Fatal("seeded ROOT department is missing")
	}
	deptCode := uniqueCode("soft_dept")
	deptID := createDept(t, admin, rootID, deptCode)
	expectConflict(t, admin.do(t, "POST", "/api/v1/departments", map[string]any{
		"parentId": rootID, "name": "IT " + deptCode, "code": deptCode, "sort": 1, "status": 1,
	}))
	deleteEntity(t, admin, "/api/v1/departments", deptID, "sys_dept", "id")
	newDeptID := createDept(t, admin, rootID, deptCode)
	assertRecreated(t, "department", "sys_dept", "code", deptCode, deptID, newDeptID)
}

func expectConflict(t *testing.T, res *apiResponse) {
	t.Helper()
	expect(t, res, http.StatusConflict, "RESOURCE_CONFLICT")
}

func deleteEntity(t *testing.T, admin *session, path string, id int64, table, idColumn string) {
	t.Helper()
	res := admin.do(t, "DELETE", fmt.Sprintf("%s/%d", path, id), nil)
	expect(t, res, http.StatusOK, "OK")
	if got := dbCount(t,
		fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE %s = ? AND deleted_at BETWEEN UNIX_TIMESTAMP() - 60 AND UNIX_TIMESTAMP() + 60", table, idColumn),
		id,
	); got != 1 {
		t.Fatalf("%s id %d deleted_at is not a current Unix timestamp", table, id)
	}
}

func assertRecreated(t *testing.T, label, table, uniqueColumn, value string, oldID, newID int64) {
	t.Helper()
	if newID == oldID {
		t.Fatalf("recreated %s reused the soft-deleted id", label)
	}
	active := dbCount(t,
		fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE %s = ? AND deleted_at = 0", table, uniqueColumn),
		value,
	)
	if active != 1 {
		t.Fatalf("active %s rows = %d, want 1", label, active)
	}
	historical := dbCount(t,
		fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE %s = ?", table, uniqueColumn),
		value,
	)
	if historical != 2 {
		t.Fatalf("historical %s rows = %d, want 2", label, historical)
	}
}

//go:build integration

package integration_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/policy"
)

func TestCasbinPermissionGrantAndRevoke(t *testing.T) {
	admin := adminSession(t)
	roleCode := uniqueCode("role_viewer")
	roleID := createRole(t, admin, roleCode, []string{"user:list"})
	username := uniqueUsername("casbin_user")
	userID := createUser(t, username, testUserPassword)
	assignRoles(t, admin, userID, []string{roleCode})
	user := activateUser(t, username, testUserPassword, testUserNewPassword)

	res := user.do(t, "GET", "/api/v1/users", nil)
	expect(t, res, http.StatusOK, "OK")

	res = user.do(t, "GET", "/api/v1/roles", nil)
	expect(t, res, http.StatusForbidden, "RBAC_PERMISSION_DENIED")
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_audit_log WHERE actor_id = ? AND action = 'authz.deny' AND resource = 'role:list' AND result = 'failure'", userID); got != 1 {
		t.Fatalf("role:list denial audit rows = %d, want 1", got)
	}

	setRolePermissions(t, admin, roleID, []string{"user:list", "role:list"})
	res = user.do(t, "GET", "/api/v1/roles", nil)
	expect(t, res, http.StatusOK, "OK")

	setRolePermissions(t, admin, roleID, []string{})
	res = user.do(t, "GET", "/api/v1/users", nil)
	expect(t, res, http.StatusForbidden, "RBAC_PERMISSION_DENIED")
	res = user.do(t, "GET", "/api/v1/roles", nil)
	expect(t, res, http.StatusForbidden, "RBAC_PERMISSION_DENIED")
	if got := dbCount(t, "SELECT COUNT(*) FROM casbin_rule WHERE ptype = 'p' AND v0 = ?", roleCode); got != 0 {
		t.Fatalf("role permission rows after revoke = %d, want 0", got)
	}
}

func TestSuperAdminAccessAndDefaultDeny(t *testing.T) {
	admin := adminSession(t)
	superAdminRoleID := dbValue(t, "SELECT id FROM sys_role WHERE code = ? AND deleted_at = 0", policy.SuperAdminRole).Int64()
	if superAdminRoleID == 0 {
		t.Fatal("seeded super_admin role is missing")
	}
	for _, path := range []string{
		"/api/v1/users",
		fmt.Sprintf("/api/v1/users/%d", admin.userID()),
		"/api/v1/roles",
		fmt.Sprintf("/api/v1/roles/%d", superAdminRoleID),
		"/api/v1/permissions/tree",
		"/api/v1/departments/tree",
		"/api/v1/audit-logs",
		"/api/v1/menus/routes",
		"/api/v1/profile",
		"/api/v1/auth/me",
	} {
		res := admin.do(t, "GET", path, nil)
		expect(t, res, http.StatusOK, "OK")
	}

	username := uniqueUsername("no_permissions")
	userID := createUser(t, username, testUserPassword)
	user := activateUser(t, username, testUserPassword, testUserNewPassword)
	for _, path := range []string{"/api/v1/users", "/api/v1/roles", "/api/v1/permissions/tree"} {
		res := user.do(t, "GET", path, nil)
		expect(t, res, http.StatusForbidden, "RBAC_PERMISSION_DENIED")
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_audit_log WHERE actor_id = ? AND action = 'authz.deny' AND result = 'failure'", userID); got < 3 {
		t.Fatalf("authorization denial audit rows = %d, want at least 3", got)
	}
}

func TestNonSuperAdminCannotManageAuthz(t *testing.T) {
	admin := adminSession(t)
	targetRoleCode := uniqueCode("target_role")
	targetRoleID := createRole(t, admin, targetRoleCode, []string{})
	seededPermissionID := dbValue(t, "SELECT id FROM sys_permission WHERE code = ? AND deleted_at = 0", "user:list").Int64()
	if seededPermissionID == 0 {
		t.Fatal("seeded user:list permission is missing")
	}
	seededPermissionName := dbValue(t, "SELECT name FROM sys_permission WHERE id = ?", seededPermissionID).String()

	roleCode := uniqueCode("role_manager")
	_ = createRole(t, admin, roleCode, []string{
		"role:create", "role:update", "role:delete", "role:assign",
		"permission:create", "permission:update", "permission:delete",
		"user:create", "user:assign",
	})
	username := uniqueUsername("non_super")
	userID := createUser(t, username, testUserPassword)
	assignRoles(t, admin, userID, []string{roleCode})
	user := activateUser(t, username, testUserPassword, testUserNewPassword)

	attempts := []struct {
		name   string
		method string
		path   string
		body   any
	}{
		{
			name: "create role", method: "POST", path: "/api/v1/roles",
			body: map[string]any{"code": uniqueCode("denied_role"), "name": "denied", "dataScopeType": "SELF", "permissionCodes": []string{}},
		},
		{
			name: "update role", method: "PUT", path: fmt.Sprintf("/api/v1/roles/%d", targetRoleID),
			body: map[string]any{"name": "denied", "description": "", "status": 1},
		},
		{
			name: "assign role permissions", method: "PUT", path: fmt.Sprintf("/api/v1/roles/%d/permissions", targetRoleID),
			body: map[string]any{"permissionCodes": []string{"user:list"}},
		},
		{
			name: "create permission", method: "POST", path: "/api/v1/permissions",
			body: map[string]any{"type": "api", "code": uniqueCode("denied_permission"), "name": "denied"},
		},
		{
			name: "update permission", method: "PUT", path: fmt.Sprintf("/api/v1/permissions/%d", seededPermissionID),
			body: map[string]any{"type": "api", "code": "user:list", "name": "denied"},
		},
		{
			name: "delete permission", method: "DELETE", path: fmt.Sprintf("/api/v1/permissions/%d", seededPermissionID),
		},
		{
			name: "delete role", method: "DELETE", path: fmt.Sprintf("/api/v1/roles/%d", targetRoleID),
		},
		{
			name: "set role data scope", method: "PUT", path: fmt.Sprintf("/api/v1/roles/%d/data-scope", targetRoleID),
			body: map[string]any{"dataScopeType": "ALL", "deptIds": []int64{}},
		},
		{
			name: "assign super admin", method: "PUT", path: fmt.Sprintf("/api/v1/users/%d/roles", userID),
			body: map[string]any{"roles": []string{policy.SuperAdminRole}},
		},
		{
			name: "create super admin user", method: "POST", path: "/api/v1/users",
			body: map[string]any{"username": uniqueUsername("denied_user"), "password": testUserPassword, "roles": []string{policy.SuperAdminRole}},
		},
	}
	for _, attempt := range attempts {
		t.Run(attempt.name, func(t *testing.T) {
			res := user.do(t, attempt.method, attempt.path, attempt.body)
			expect(t, res, http.StatusForbidden, "RBAC_PERMISSION_DENIED")
		})
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_audit_log WHERE actor_id = ? AND action = 'authz.deny' AND resource = ? AND result = 'failure'", userID, policy.SuperAdminRole); got != int64(len(attempts)) {
		t.Fatalf("super-admin denial audit rows = %d, want %d", got, len(attempts))
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_audit_log WHERE actor_id = ? AND action = 'authz.deny' AND resource = ? AND JSON_UNQUOTE(JSON_EXTRACT(detail, '$.path')) <> ''", userID, policy.SuperAdminRole); got != int64(len(attempts)) {
		t.Fatalf("super-admin denial audit rows with request path = %d, want %d", got, len(attempts))
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_audit_log WHERE actor_id = ? AND action = 'authz.deny' AND resource = ? AND JSON_UNQUOTE(JSON_EXTRACT(detail, '$.resourceType')) = 'role'", userID, policy.SuperAdminRole); got != int64(len(attempts)) {
		t.Fatalf("super-admin denial audit rows with role resource type = %d, want %d", got, len(attempts))
	}
	if roles := meRoles(t, user); slices.Contains(roles, policy.SuperAdminRole) {
		t.Fatalf("normal user unexpectedly has super_admin role: %v", roles)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM casbin_rule WHERE ptype = 'g' AND v0 = ? AND v1 = ?", fmt.Sprintf("%d", userID), policy.SuperAdminRole); got != 0 {
		t.Fatalf("super_admin role bindings = %d, want 0", got)
	}
	if got := dbValue(t, "SELECT name FROM sys_role WHERE id = ?", targetRoleID).String(); got != "IT "+targetRoleCode {
		t.Fatalf("target role was modified: name = %q", got)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM casbin_rule WHERE ptype = 'p' AND v0 = ?", targetRoleCode); got != 0 {
		t.Fatalf("target role permission rows = %d, want 0", got)
	}
	if got := dbValue(t, "SELECT name FROM sys_permission WHERE id = ?", seededPermissionID).String(); got != seededPermissionName {
		t.Fatalf("seeded permission was modified: name = %q, want %q", got, seededPermissionName)
	}
}

func createRole(t *testing.T, admin *session, code string, permissions []string) int64 {
	t.Helper()
	res := admin.do(t, "POST", "/api/v1/roles", map[string]any{
		"code": code, "name": "IT " + code, "description": "", "status": 1,
		"dataScopeType": "SELF", "deptIds": []int64{}, "permissionCodes": permissions,
	})
	expect(t, res, http.StatusOK, "OK")
	data := decodeData[struct {
		Id int64 `json:"id"`
	}](t, res)
	if data.Id == 0 {
		t.Fatalf("create role %q: empty id, body=%s", code, res.raw)
	}
	return data.Id
}

func setRolePermissions(t *testing.T, admin *session, roleID int64, permissions []string) {
	t.Helper()
	res := admin.do(t, "PUT", fmt.Sprintf("/api/v1/roles/%d/permissions", roleID), map[string]any{
		"permissionCodes": permissions,
	})
	expect(t, res, http.StatusOK, "OK")
}

func assignRoles(t *testing.T, admin *session, userID int64, roles []string) {
	t.Helper()
	res := admin.do(t, "PUT", fmt.Sprintf("/api/v1/users/%d/roles", userID), map[string]any{
		"roles": roles,
	})
	expect(t, res, http.StatusOK, "OK")
}

func activateUser(t *testing.T, username, initialPassword, newPassword string) *session {
	t.Helper()
	s := login(t, username, initialPassword)
	if !s.login.MustChangePassword {
		t.Fatalf("new user %q should require a password change", username)
	}
	res := s.do(t, "PUT", "/api/v1/profile/password", map[string]string{
		"oldPassword": initialPassword,
		"newPassword": newPassword,
	})
	expect(t, res, http.StatusOK, "OK")
	return login(t, username, newPassword)
}

func meRoles(t *testing.T, s *session) []string {
	t.Helper()
	res := s.do(t, "GET", "/api/v1/auth/me", nil)
	expect(t, res, http.StatusOK, "OK")
	return decodeData[struct {
		Roles []string `json:"roles"`
	}](t, res).Roles
}

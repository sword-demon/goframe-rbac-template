//go:build integration

package integration_test

import (
	"fmt"
	"net/http"
	"testing"
)

const nonExistentID int64 = 9223372036854775807

func TestRoleLifecycleAndGuards(t *testing.T) {
	admin := adminSession(t)
	code := uniqueCode("lifecycle_role")
	roleID := createRoleWithScope(t, admin, code, []string{"user:list"}, "SELF", nil)

	res := admin.do(t, "GET", fmt.Sprintf("/api/v1/roles/%d", roleID), nil)
	expect(t, res, http.StatusOK, "OK")
	if got := decodeData[struct {
		Role struct {
			Code string `json:"code"`
		} `json:"role"`
	}](t, res).Role.Code; got != code {
		t.Fatalf("role code = %q, want %q", got, code)
	}

	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/roles/%d", roleID), map[string]any{
		"name": "renamed", "description": "updated", "status": 1,
	})
	expect(t, res, http.StatusOK, "OK")

	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/roles/%d/permissions", roleID), map[string]any{
		"permissionCodes": []string{"missing:permission"},
	})
	expect(t, res, http.StatusUnprocessableEntity, "REQUEST_VALIDATION_FAILED")

	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/roles/%d/data-scope", roleID), map[string]any{
		"dataScopeType": "UNKNOWN",
	})
	expect(t, res, http.StatusUnprocessableEntity, "REQUEST_VALIDATION_FAILED")

	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/roles/%d/data-scope", roleID), map[string]any{
		"dataScopeType": "CUSTOM_DEPTS", "deptIds": []int64{nonExistentID},
	})
	expect(t, res, http.StatusUnprocessableEntity, "REQUEST_VALIDATION_FAILED")

	deptID := createDept(t, admin, 0, uniqueCode("lifecycle_dept"))
	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/roles/%d/data-scope", roleID), map[string]any{
		"dataScopeType": "CUSTOM_DEPTS", "deptIds": []int64{deptID},
	})
	expect(t, res, http.StatusOK, "OK")

	username := uniqueUsername("lifecycle_holder")
	userID := createUser(t, username, testUserPassword)
	assignRoles(t, admin, userID, []string{code})
	res = admin.do(t, "DELETE", fmt.Sprintf("/api/v1/roles/%d", roleID), nil)
	expect(t, res, http.StatusConflict, "RESOURCE_CONFLICT")

	assignRoles(t, admin, userID, nil)
	res = admin.do(t, "DELETE", fmt.Sprintf("/api/v1/roles/%d", roleID), nil)
	expect(t, res, http.StatusOK, "OK")
	res = admin.do(t, "GET", fmt.Sprintf("/api/v1/roles/%d", roleID), nil)
	expect(t, res, http.StatusNotFound, "RESOURCE_NOT_FOUND")
	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/roles/%d", roleID), map[string]any{"name": "x"})
	expect(t, res, http.StatusNotFound, "RESOURCE_NOT_FOUND")
	res = admin.do(t, "DELETE", fmt.Sprintf("/api/v1/roles/%d", roleID), nil)
	expect(t, res, http.StatusNotFound, "RESOURCE_NOT_FOUND")

	superAdminID := superAdminRoleID(t, admin)
	res = admin.do(t, "DELETE", fmt.Sprintf("/api/v1/roles/%d", superAdminID), nil)
	expect(t, res, http.StatusConflict, "RESOURCE_CONFLICT")
	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/roles/%d/permissions", superAdminID), map[string]any{
		"permissionCodes": []string{},
	})
	expect(t, res, http.StatusConflict, "RESOURCE_CONFLICT")
	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/roles/%d/data-scope", superAdminID), map[string]any{
		"dataScopeType": "SELF",
	})
	expect(t, res, http.StatusConflict, "RESOURCE_CONFLICT")

	res = admin.do(t, "POST", "/api/v1/roles", map[string]any{
		"code": uniqueCode("lifecycle_bad_scope"), "name": "bad", "dataScopeType": "NOPE",
	})
	expect(t, res, http.StatusUnprocessableEntity, "REQUEST_VALIDATION_FAILED")
}

func TestPermissionLifecycleAndGuards(t *testing.T) {
	admin := adminSession(t)
	code := uniqueCode("lifecycle_perm")
	parentID := createEntityID(t, admin, "/api/v1/permissions", "parent "+code, map[string]any{
		"type": "menu", "code": code + "_parent", "name": "parent",
	})
	childID := createEntityID(t, admin, "/api/v1/permissions", "child "+code, map[string]any{
		"type": "button", "code": code + "_child", "name": "child", "parentId": parentID,
	})

	res := admin.do(t, "PUT", fmt.Sprintf("/api/v1/permissions/%d", childID), map[string]any{
		"type": "button", "code": code + "_renamed", "name": "child",
	})
	expect(t, res, http.StatusConflict, "RESOURCE_CONFLICT")
	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/permissions/%d", childID), map[string]any{
		"type": "button", "code": code + "_child", "name": "child", "parentId": childID,
	})
	expect(t, res, http.StatusConflict, "RESOURCE_CONFLICT")
	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/permissions/%d", childID), map[string]any{
		"type": "invalid", "code": code + "_child", "name": "child",
	})
	expect(t, res, http.StatusUnprocessableEntity, "REQUEST_VALIDATION_FAILED")
	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/permissions/%d", childID), map[string]any{
		"type": "button", "code": code + "_child", "name": "child",
		"parentId": nonExistentID,
	})
	expect(t, res, http.StatusNotFound, "RESOURCE_NOT_FOUND")

	res = admin.do(t, "DELETE", fmt.Sprintf("/api/v1/permissions/%d", parentID), nil)
	expect(t, res, http.StatusConflict, "RESOURCE_CONFLICT")

	roleCode := uniqueCode("lifecycle_perm_role")
	roleID := createRoleWithScope(t, admin, roleCode, []string{code + "_child"}, "SELF", nil)
	res = admin.do(t, "DELETE", fmt.Sprintf("/api/v1/permissions/%d", childID), nil)
	expect(t, res, http.StatusConflict, "RESOURCE_CONFLICT")
	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/roles/%d/permissions", roleID), map[string]any{
		"permissionCodes": []string{},
	})
	expect(t, res, http.StatusOK, "OK")

	res = admin.do(t, "DELETE", fmt.Sprintf("/api/v1/permissions/%d", childID), nil)
	expect(t, res, http.StatusOK, "OK")
	res = admin.do(t, "DELETE", fmt.Sprintf("/api/v1/permissions/%d", parentID), nil)
	expect(t, res, http.StatusOK, "OK")
	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/permissions/%d", childID), map[string]any{
		"type": "button", "code": code + "_child", "name": "child",
	})
	expect(t, res, http.StatusNotFound, "RESOURCE_NOT_FOUND")
	res = admin.do(t, "POST", "/api/v1/permissions", map[string]any{
		"type": "button", "code": code + "_child", "name": "child", "parentId": nonExistentID,
	})
	expect(t, res, http.StatusNotFound, "RESOURCE_NOT_FOUND")
}

func TestDepartmentLifecycleAndGuards(t *testing.T) {
	admin := adminSession(t)
	rootCode := uniqueCode("lifecycle_root")
	rootID := createDept(t, admin, 0, rootCode)
	childID := createDept(t, admin, rootID, uniqueCode("lifecycle_child"))

	res := admin.do(t, "PUT", fmt.Sprintf("/api/v1/departments/%d", childID), map[string]any{
		"name": "renamed", "sort": 2, "status": 1,
	})
	expect(t, res, http.StatusOK, "OK")

	res = admin.do(t, "DELETE", fmt.Sprintf("/api/v1/departments/%d", rootID), nil)
	expect(t, res, http.StatusConflict, "RESOURCE_CONFLICT")
	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/departments/%d/move", rootID), map[string]any{
		"parentId": childID,
	})
	expect(t, res, http.StatusConflict, "RESOURCE_CONFLICT")
	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/departments/%d/move", rootID), map[string]any{
		"parentId": rootID,
	})
	expect(t, res, http.StatusConflict, "RESOURCE_CONFLICT")
	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/departments/%d/move", rootID), map[string]any{
		"parentId": nonExistentID,
	})
	expect(t, res, http.StatusNotFound, "RESOURCE_NOT_FOUND")

	userID := createUserWithDepts(t, admin, uniqueUsername("lifecycle_dept_user"), testUserPassword, []int64{childID})
	res = admin.do(t, "DELETE", fmt.Sprintf("/api/v1/departments/%d", childID), nil)
	expect(t, res, http.StatusConflict, "RESOURCE_CONFLICT")
	setUserDepts(t, admin, userID, nil)
	res = admin.do(t, "DELETE", fmt.Sprintf("/api/v1/departments/%d", childID), nil)
	expect(t, res, http.StatusOK, "OK")
	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/departments/%d", childID), map[string]any{"name": "gone"})
	expect(t, res, http.StatusNotFound, "RESOURCE_NOT_FOUND")
	res = admin.do(t, "DELETE", fmt.Sprintf("/api/v1/departments/%d", childID), nil)
	expect(t, res, http.StatusNotFound, "RESOURCE_NOT_FOUND")
	res = admin.do(t, "POST", "/api/v1/departments", map[string]any{
		"name": "orphan", "code": uniqueCode("lifecycle_orphan"), "parentId": nonExistentID,
	})
	expect(t, res, http.StatusNotFound, "RESOURCE_NOT_FOUND")
}

func TestUserLifecycleGuards(t *testing.T) {
	admin := adminSession(t)
	username := uniqueUsername("lifecycle_user")
	userID := createUser(t, username, testUserPassword)

	res := admin.do(t, "PUT", fmt.Sprintf("/api/v1/users/%d", userID), map[string]any{
		"nickname": "renamed", "email": "renamed@example.com",
	})
	expect(t, res, http.StatusOK, "OK")
	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/users/%d", userID), map[string]any{})
	expect(t, res, http.StatusUnprocessableEntity, "REQUEST_VALIDATION_FAILED")

	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/users/%d/password", userID), map[string]any{
		"password": "short",
	})
	expect(t, res, http.StatusUnprocessableEntity, "REQUEST_VALIDATION_FAILED")
	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/users/%d/password", userID), map[string]any{
		"password": testUserNewPassword,
	})
	expect(t, res, http.StatusOK, "OK")

	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/users/%d/status", userID), map[string]any{"status": 7})
	expect(t, res, http.StatusUnprocessableEntity, "REQUEST_VALIDATION_FAILED")
	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/users/%d/status", userID), map[string]any{"status": 0})
	expect(t, res, http.StatusOK, "OK")
	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/users/%d/status", userID), map[string]any{"status": 1})
	expect(t, res, http.StatusOK, "OK")

	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/users/%d/roles", userID), map[string]any{
		"roles": []string{"missing_role"},
	})
	expect(t, res, http.StatusUnprocessableEntity, "REQUEST_VALIDATION_FAILED")
	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/users/%d/depts", userID), map[string]any{
		"deptIds": []int64{nonExistentID},
	})
	expect(t, res, http.StatusUnprocessableEntity, "REQUEST_VALIDATION_FAILED")

	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/users/%d/status", admin.userID()), map[string]any{"status": 0})
	expect(t, res, http.StatusConflict, "RESOURCE_CONFLICT")
	res = admin.do(t, "DELETE", fmt.Sprintf("/api/v1/users/%d", admin.userID()), nil)
	expect(t, res, http.StatusConflict, "RESOURCE_CONFLICT")
	res = admin.do(t, "DELETE", fmt.Sprintf("/api/v1/users/%d", userID), nil)
	expect(t, res, http.StatusOK, "OK")
	res = admin.do(t, "GET", fmt.Sprintf("/api/v1/users/%d", userID), nil)
	expect(t, res, http.StatusNotFound, "RESOURCE_NOT_FOUND")
}

func superAdminRoleID(t *testing.T, admin *session) int64 {
	t.Helper()
	res := admin.do(t, "GET", "/api/v1/roles?keyword=super_admin&pageSize=100", nil)
	expect(t, res, http.StatusOK, "OK")
	for _, role := range decodeData[struct {
		List []struct {
			Id   int64  `json:"id"`
			Code string `json:"code"`
		} `json:"list"`
	}](t, res).List {
		if role.Code == "super_admin" {
			return role.Id
		}
	}
	t.Fatal("super_admin role not found via API")
	return 0
}

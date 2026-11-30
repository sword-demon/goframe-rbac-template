//go:build integration

package integration_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
)

const (
	sensitiveEmail    = "alice.sensitive@example.com"
	sensitivePhone    = "13812345678"
	sensitiveIDCard   = "110101199001011234"
	sensitiveBankCard = "6222021234567890"
	sensitiveAddress  = "北京市朝阳区建国路88号"
)

type userItem struct {
	Id       int64  `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	IdCard   string `json:"idCard"`
	BankCard string `json:"bankCard"`
	Address  string `json:"address"`
}

func TestSensitiveFieldsMaskAndAudit(t *testing.T) {
	admin := adminSession(t)
	username := uniqueUsername("sensitive")
	res := admin.do(t, "POST", "/api/v1/users", map[string]any{
		"username": username,
		"password": testUserPassword,
		"nickname": username,
		"email":    sensitiveEmail,
		"phone":    sensitivePhone,
		"idCard":   sensitiveIDCard,
		"bankCard": sensitiveBankCard,
		"address":  sensitiveAddress,
	})
	expectCreated(t, res)
	targetID := decodeData[struct {
		Id int64 `json:"id"`
	}](t, res).Id

	if got := dbValue(t, "SELECT id_card FROM sys_user WHERE id = ?", targetID).String(); got != sensitiveIDCard {
		t.Fatalf("stored id_card = %q, want plaintext", got)
	}

	plain := getUserItem(t, admin, targetID)
	assertPlain(t, plain)
	if got := dbCount(t,
		"SELECT COUNT(*) FROM sys_audit_log WHERE actor_id = ? AND action = 'user.sensitive.view' AND resource = 'user' AND resource_id = ?",
		admin.userID(), strconv.FormatInt(targetID, 10),
	); got != 1 {
		t.Fatalf("admin sensitive-view audit rows = %d, want 1", got)
	}

	roleCode := uniqueCode("sensitive_masked")
	roleID := createRoleWithScope(t, admin, roleCode, []string{"user:list"}, "ALL", nil)
	viewerName := uniqueUsername("masked_viewer")
	viewerID := createUser(t, viewerName, testUserPassword)
	assignRoles(t, admin, viewerID, []string{roleCode})
	viewer := activateUser(t, viewerName, testUserPassword, testUserNewPassword)

	masked := getUserItem(t, viewer, targetID)
	wantMasked := userItem{
		Id:       targetID,
		Username: username,
		Email:    "a***@example.com",
		Phone:    "138****5678",
		IdCard:   "110***********1234",
		BankCard: "**** **** **** 7890",
		Address:  "北京市朝阳区****",
	}
	if masked != wantMasked {
		t.Fatalf("masked user = %+v, want %+v", masked, wantMasked)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_audit_log WHERE actor_id = ? AND action = 'user.sensitive.view'", viewerID); got != 0 {
		t.Fatalf("masked viewer sensitive-view audit rows = %d, want 0", got)
	}

	searchPath := "/api/v1/users?keyword=" + url.QueryEscape(sensitiveEmail)
	search := viewer.do(t, "GET", searchPath, nil)
	expect(t, search, http.StatusOK, "OK")
	if total := decodeData[struct {
		Total int `json:"total"`
	}](t, search).Total; total != 0 {
		t.Fatalf("masked viewer email search total = %d, want 0", total)
	}
	search = admin.do(t, "GET", searchPath, nil)
	expect(t, search, http.StatusOK, "OK")
	if total := decodeData[struct {
		Total int `json:"total"`
	}](t, search).Total; total != 1 {
		t.Fatalf("sensitive viewer email search total = %d, want 1", total)
	}

	setRolePermissions(t, admin, roleID, []string{"user:list", "sensitive:view"})
	unmasked := getUserItem(t, viewer, targetID)
	assertPlain(t, unmasked)
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_audit_log WHERE actor_id = ? AND action = 'user.sensitive.view'", viewerID); got != 1 {
		t.Fatalf("unmasked viewer sensitive-view audit rows = %d, want 1", got)
	}
}

func TestSoftDeleteKeepsUniqueValuesReusable(t *testing.T) {
	admin := adminSession(t)
	username := uniqueUsername("soft_user")
	userID := createUser(t, username, testUserPassword)

	res := admin.do(t, "POST", "/api/v1/users", map[string]any{
		"username": username, "password": testUserPassword, "nickname": username,
	})
	expect(t, res, http.StatusConflict, "RESOURCE_CONFLICT")

	res = admin.do(t, "DELETE", fmt.Sprintf("/api/v1/users/%d", userID), nil)
	expect(t, res, http.StatusOK, "OK")
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_user WHERE id = ? AND deleted_at > 0", userID); got != 1 {
		t.Fatalf("soft-deleted user rows = %d, want 1", got)
	}
	if got := dbCount(t,
		"SELECT COUNT(*) FROM sys_audit_log WHERE action = 'user.delete' AND resource_id = ?",
		strconv.FormatInt(userID, 10),
	); got != 1 {
		t.Fatalf("user.delete audit rows = %d, want 1", got)
	}
	newUserID := createUser(t, username, testUserPassword)
	if newUserID == userID {
		t.Fatal("recreated user reused the soft-deleted id")
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_user WHERE username = ? AND deleted_at = 0", username); got != 1 {
		t.Fatalf("active user rows = %d, want 1", got)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_user WHERE username = ?", username); got != 2 {
		t.Fatalf("historical user rows = %d, want 2", got)
	}

	roleCode := uniqueCode("soft_role")
	roleID := createRole(t, admin, roleCode, nil)
	res = admin.do(t, "POST", "/api/v1/roles", map[string]any{
		"code": roleCode, "name": "duplicate", "dataScopeType": "SELF",
	})
	expect(t, res, http.StatusConflict, "RESOURCE_CONFLICT")
	res = admin.do(t, "DELETE", fmt.Sprintf("/api/v1/roles/%d", roleID), nil)
	expect(t, res, http.StatusOK, "OK")
	newRoleID := createRole(t, admin, roleCode, nil)
	if newRoleID == roleID {
		t.Fatal("recreated role reused the soft-deleted id")
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_role WHERE code = ?", roleCode); got != 2 {
		t.Fatalf("historical role rows = %d, want 2", got)
	}

	permissionCode := uniqueCode("soft_permission")
	permissionBody := map[string]any{"type": "api", "code": permissionCode, "name": "IT " + permissionCode}
	permissionID := createEntityID(t, admin, "/api/v1/permissions", "permission "+permissionCode, permissionBody)
	res = admin.do(t, "POST", "/api/v1/permissions", permissionBody)
	expect(t, res, http.StatusConflict, "RESOURCE_CONFLICT")
	res = admin.do(t, "DELETE", fmt.Sprintf("/api/v1/permissions/%d", permissionID), nil)
	expect(t, res, http.StatusOK, "OK")
	newPermissionID := createEntityID(t, admin, "/api/v1/permissions", "permission "+permissionCode, permissionBody)
	if newPermissionID == permissionID {
		t.Fatal("recreated permission reused the soft-deleted id")
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_permission WHERE code = ?", permissionCode); got != 2 {
		t.Fatalf("historical permission rows = %d, want 2", got)
	}
}

func TestErrorContractAndPagination(t *testing.T) {
	admin := adminSession(t)

	first := admin.do(t, "GET", "/api/v1/users?pageSize=1", nil)
	expect(t, first, http.StatusOK, "OK")
	second := admin.do(t, "GET", "/api/v1/users?pageSize=1", nil)
	expect(t, second, http.StatusOK, "OK")
	if first.header.Get("X-Request-Id") == second.header.Get("X-Request-Id") {
		t.Fatal("X-Request-Id must be unique per response")
	}

	res, err := admin.client.doRaw("POST", "/api/v1/users", `{"username":`, admin.access, "")
	if err != nil {
		t.Fatalf("malformed JSON request: %v", err)
	}
	expect(t, res, http.StatusBadRequest, "REQUEST_INVALID")

	res, err = admin.client.doRawNoType("POST", "/api/v1/users", `{"username":`, admin.access, "")
	if err != nil {
		t.Fatalf("malformed JSON without content type: %v", err)
	}
	expect(t, res, http.StatusBadRequest, "REQUEST_INVALID")

	res = mustDo(t, newAPIClient(), "GET", "/api/v1/users", nil, "", "")
	expect(t, res, http.StatusUnauthorized, "AUTH_TOKEN_INVALID")

	noRoleName := uniqueUsername("contract_no_role")
	createUser(t, noRoleName, testUserPassword)
	noRole := activateUser(t, noRoleName, testUserPassword, testUserNewPassword)
	res = noRole.do(t, "GET", "/api/v1/roles", nil)
	expect(t, res, http.StatusForbidden, "RBAC_PERMISSION_DENIED")

	res = admin.do(t, "GET", "/api/v1/users/9223372036854775807", nil)
	expect(t, res, http.StatusNotFound, "RESOURCE_NOT_FOUND")

	username := uniqueUsername("contract_conflict")
	createUser(t, username, testUserPassword)
	res = admin.do(t, "POST", "/api/v1/users", map[string]any{
		"username": username, "password": testUserPassword,
	})
	expect(t, res, http.StatusConflict, "RESOURCE_CONFLICT")

	res = admin.do(t, "POST", "/api/v1/users", map[string]any{"password": testUserPassword})
	expect(t, res, http.StatusUnprocessableEntity, "REQUEST_VALIDATION_FAILED")

	updateTarget := createUser(t, uniqueUsername("contract_validation"), testUserPassword)
	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/users/%d", updateTarget), map[string]any{
		"email": strings.Repeat("a", 200),
	})
	expect(t, res, http.StatusUnprocessableEntity, "REQUEST_VALIDATION_FAILED")

	loginClient := newAPIClient()
	missingName := uniqueUsername("rate_limited")
	for range 5 {
		res, err = loginClient.do("POST", "/api/v1/auth/login", map[string]string{
			"username": missingName,
			"password": testWrongPassword,
		}, "", "")
		if err != nil {
			t.Fatalf("rate-limit attempt: %v", err)
		}
		expect(t, res, http.StatusUnauthorized, "AUTH_INVALID_CREDENTIALS")
	}
	res, err = loginClient.do("POST", "/api/v1/auth/login", map[string]string{
		"username": missingName,
		"password": testWrongPassword,
	}, "", "")
	if err != nil {
		t.Fatalf("rate-limited request: %v", err)
	}
	expect(t, res, http.StatusTooManyRequests, "AUTH_RATE_LIMITED")

	emptyUsers := admin.do(t, "GET", "/api/v1/users?keyword="+url.QueryEscape("no_such_"+uniqueUsername("empty")), nil)
	expect(t, emptyUsers, http.StatusOK, "OK")
	assertEmptyList(t, emptyUsers)
	emptyAudit := admin.do(t, "GET", "/api/v1/audit-logs?action="+url.QueryEscape("no.such.action."+uniqueCode("empty")), nil)
	expect(t, emptyAudit, http.StatusOK, "OK")
	assertEmptyList(t, emptyAudit)

	if _, err = g.DB().Exec(context.Background(), "RENAME TABLE sys_role TO sys_role_unavailable"); err != nil {
		t.Fatalf("force internal error: %v", err)
	}
	defer func() {
		if _, err := g.DB().Exec(context.Background(), "RENAME TABLE sys_role_unavailable TO sys_role"); err != nil {
			t.Errorf("restore sys_role: %v", err)
		}
	}()
	res = admin.do(t, "GET", "/api/v1/roles", nil)
	expect(t, res, http.StatusInternalServerError, "SYSTEM_INTERNAL_ERROR")
}

func getUserItem(t *testing.T, s *session, id int64) userItem {
	t.Helper()
	res := s.do(t, "GET", fmt.Sprintf("/api/v1/users/%d", id), nil)
	expect(t, res, http.StatusOK, "OK")
	return decodeData[struct {
		User userItem `json:"user"`
	}](t, res).User
}

func assertPlain(t *testing.T, item userItem) {
	t.Helper()
	if item.Email != sensitiveEmail || item.Phone != sensitivePhone ||
		item.IdCard != sensitiveIDCard || item.BankCard != sensitiveBankCard || item.Address != sensitiveAddress {
		t.Fatalf("sensitive fields = %+v, want plaintext", item)
	}
}

func assertEmptyList(t *testing.T, res *apiResponse) {
	t.Helper()
	var data struct {
		Total int             `json:"total"`
		List  json.RawMessage `json:"list"`
	}
	if err := json.Unmarshal(res.data, &data); err != nil {
		t.Fatalf("%s %s: decode pagination: %v", res.method, res.path, err)
	}
	if data.Total != 0 {
		t.Fatalf("%s %s: total = %d, want 0", res.method, res.path, data.Total)
	}
	if string(data.List) != "[]" {
		t.Fatalf("%s %s: list = %s, want []", res.method, res.path, data.List)
	}
}

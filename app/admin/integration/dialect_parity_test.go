//go:build integration

package integration_test

// These assertions pin the behaviour both dialects must share. They are the
// cross-dialect half of the integration suite: identical test bodies, one run on
// MySQL 8 and one on PostgreSQL 17.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestCaseInsensitiveIdentifiers proves identifier uniqueness ignores case on
// both dialects: MySQL through its case-insensitive collation, PostgreSQL
// through citext.
func TestCaseInsensitiveIdentifiers(t *testing.T) {
	admin := adminSession(t)

	for _, username := range []string{"Admin", "ADMIN", "aDmIn"} {
		res := admin.do(t, "POST", "/api/v1/users", map[string]any{
			"username": username, "password": testUserPassword, "nickname": username,
		})
		expectConflict(t, res)
	}

	username := uniqueUsername("case_user")
	userID := createUser(t, username, testUserPassword)
	expectConflict(t, admin.do(t, "POST", "/api/v1/users", map[string]any{
		"username": strings.ToUpper(username), "password": testUserPassword, "nickname": "upper",
	}))

	roleCode := uniqueCode("case_role")
	createRole(t, admin, roleCode, nil)
	expectConflict(t, admin.do(t, "POST", "/api/v1/roles", map[string]any{
		"code": strings.ToUpper(roleCode), "name": "upper", "dataScopeType": "SELF",
	}))

	// Soft-deleting frees the identifier for reuse, case-insensitively too, while
	// the historical row stays behind.
	deleteEntity(t, admin, "/api/v1/users", userID, "sys_user", "id")
	recreated := createUser(t, strings.ToUpper(username), testUserPassword)
	if recreated == userID {
		t.Fatal("recreated user reused the soft-deleted id")
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_user WHERE username = ?", username); got != 2 {
		t.Fatalf("historical rows for %s = %d, want 2", username, got)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_user WHERE username = ? AND deleted_at = 0", username); got != 1 {
		t.Fatalf("active rows for %s = %d, want 1", username, got)
	}
}

// TestLoginAcceptsAnyCasing proves the login lookup ignores case, so operators
// can type their username however they like.
func TestLoginAcceptsAnyCasing(t *testing.T) {
	adminSession(t)

	for _, username := range []string{"ADMIN", "Admin", "aDmin"} {
		data, _, err := performLogin(newAPIClient(), username, adminNewPassword)
		if err != nil {
			t.Fatalf("login as %q: %v", username, err)
		}
		if data.User.Username != seedAdminUsername {
			t.Fatalf("login as %q returned username %q, want %q", username, data.User.Username, seedAdminUsername)
		}
	}
}

// TestAuditDetailRoundTrips proves the audit "detail" payload survives the write
// and both read paths on either dialect (JSON on MySQL, JSONB on PostgreSQL).
func TestAuditDetailRoundTrips(t *testing.T) {
	admin := adminSession(t)
	username := uniqueUsername("detail")
	res := admin.do(t, "POST", "/api/v1/users", map[string]any{
		"username": username, "password": testUserPassword, "nickname": username,
		"idCard": sensitiveIDCard,
	})
	expectCreated(t, res)
	userID := decodeData[struct {
		Id int64 `json:"id"`
	}](t, res).Id
	resourceID := strconv.FormatInt(userID, 10)

	created := dbValue(t,
		"SELECT detail FROM sys_audit_log WHERE actor_id = ? AND action = 'user.create' AND resource_id = ? ORDER BY id DESC LIMIT 1",
		admin.userID(), resourceID,
	).String()
	var createdDetail struct {
		RankID *int64 `json:"rankId"`
	}
	if err := json.Unmarshal([]byte(created), &createdDetail); err != nil {
		t.Fatalf("user.create detail %q is not valid JSON: %v", created, err)
	}
	if createdDetail.RankID == nil {
		t.Fatalf("user.create detail %q lost the rankId field", created)
	}

	// Reading the plaintext sensitive fields writes user.sensitive.view with the
	// target id in its detail.
	getUserItem(t, admin, userID)
	if got := dbCount(t,
		"SELECT COUNT(*) FROM sys_audit_log WHERE actor_id = ? AND action = 'user.sensitive.view' AND resource_id = ?",
		admin.userID(), resourceID,
	); got != 1 {
		t.Fatalf("sensitive view audit rows = %d, want 1", got)
	}
	raw := dbValue(t,
		"SELECT detail FROM sys_audit_log WHERE actor_id = ? AND action = 'user.sensitive.view' AND resource_id = ?",
		admin.userID(), resourceID,
	).String()
	var detail struct {
		UserID int64 `json:"userId"`
	}
	if err := json.Unmarshal([]byte(raw), &detail); err != nil {
		t.Fatalf("sensitive view detail %q is not valid JSON: %v", raw, err)
	}
	if detail.UserID != userID {
		t.Fatalf("sensitive view detail userId = %d, want %d", detail.UserID, userID)
	}

	// The same payload must come back through the audit API.
	list := admin.do(t, "GET", "/api/v1/audit-logs?action=user.sensitive.view&pageSize=100", nil)
	expect(t, list, http.StatusOK, "OK")
	found := false
	for _, item := range decodeData[struct {
		List []struct {
			ResourceID string `json:"resourceId"`
			Detail     string `json:"detail"`
		} `json:"list"`
	}](t, list).List {
		if item.ResourceID != resourceID {
			continue
		}
		found = true
		var served struct {
			UserID int64 `json:"userId"`
		}
		if err := json.Unmarshal([]byte(item.Detail), &served); err != nil {
			t.Fatalf("audit API detail %q is not valid JSON: %v", item.Detail, err)
		}
		if served.UserID != userID {
			t.Fatalf("audit API detail userId = %d, want %d", served.UserID, userID)
		}
	}
	if !found {
		t.Fatalf("audit API did not return the sensitive view event of user %d", userID)
	}
}

// TestTimestampsAreSetAndAdvance proves the ORM maintains created_at/updated_at
// on both dialects, without relying on a database side ON UPDATE clause.
func TestTimestampsAreSetAndAdvance(t *testing.T) {
	admin := adminSession(t)
	code := uniqueCode("stamp_role")
	roleID := createRole(t, admin, code, nil)

	created := dbValue(t, "SELECT created_at FROM sys_role WHERE id = ?", roleID).Time()
	updated := dbValue(t, "SELECT updated_at FROM sys_role WHERE id = ?", roleID).Time()
	if created.IsZero() || updated.IsZero() {
		t.Fatalf("role timestamps after insert: created_at=%s updated_at=%s", created, updated)
	}
	now := nowUTC()
	if created.Before(now.Add(-time.Hour)) || created.After(now.Add(time.Minute)) {
		t.Fatalf("created_at %s is not close to the insert time %s", created, now)
	}
	if updated.Before(created) {
		t.Fatalf("updated_at %s is before created_at %s", updated, created)
	}

	// MySQL DATETIME keeps whole seconds, so wait one out to observe the update.
	time.Sleep(1100 * time.Millisecond)
	res := admin.do(t, "PUT", fmt.Sprintf("/api/v1/roles/%d", roleID), map[string]any{
		"name": "IT " + code + " renamed", "description": "", "status": 1,
	})
	expect(t, res, http.StatusOK, "OK")

	if got := dbValue(t, "SELECT created_at FROM sys_role WHERE id = ?", roleID).Time(); !got.Equal(created) {
		t.Fatalf("created_at changed on update: %s -> %s", created, got)
	}
	if got := dbValue(t, "SELECT updated_at FROM sys_role WHERE id = ?", roleID).Time(); !got.After(updated) {
		t.Fatalf("updated_at did not advance on update: %s -> %s", updated, got)
	}
}

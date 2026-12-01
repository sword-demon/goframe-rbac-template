//go:build integration

package integration_test

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

func TestSeedIsIdempotent(t *testing.T) {
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_user WHERE username = ? AND deleted_at = 0", seedAdminUsername); got != 1 {
		t.Fatalf("admin rows after double seed = %d, want 1", got)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_role WHERE code = ? AND deleted_at = 0", "super_admin"); got != 1 {
		t.Fatalf("super_admin rows after double seed = %d, want 1", got)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM casbin_rule WHERE ptype = 'g' AND v1 = 'super_admin'"); got != 1 {
		t.Fatalf("admin role bindings after double seed = %d, want 1", got)
	}
}

func TestLoginSuccess(t *testing.T) {
	adminSession(t)

	s := login(t, seedAdminUsername, adminNewPassword)
	if s.login.ExpiresIn != 1800 {
		t.Fatalf("expiresIn = %d, want 1800", s.login.ExpiresIn)
	}
	if s.login.MustChangePassword || s.login.User.MustChangePassword {
		t.Fatalf("admin should not require a password change after bootstrap")
	}
	if s.login.User.Username != seedAdminUsername {
		t.Fatalf("username = %q, want %q", s.login.User.Username, seedAdminUsername)
	}
	if s.refresh == "" {
		t.Fatalf("login did not set a refresh_token cookie")
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_access_token WHERE token_hash = ? AND revoked_at IS NULL AND expires_at > ?", hashToken(s.access), nowUTC()); got != 1 {
		t.Fatalf("active access token rows = %d, want 1", got)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_refresh_token WHERE token_hash = ? AND revoked_at IS NULL AND expires_at > ?", hashToken(s.refresh), nowUTC()); got != 1 {
		t.Fatalf("active refresh token rows = %d, want 1", got)
	}

	res := s.do(t, "GET", "/api/v1/auth/me", nil)
	expect(t, res, http.StatusOK, "OK")
	me := decodeData[struct {
		User struct {
			Username string `json:"username"`
		} `json:"user"`
		Roles []string `json:"roles"`
	}](t, res)
	if me.User.Username != seedAdminUsername {
		t.Fatalf("me.username = %q, want %q", me.User.Username, seedAdminUsername)
	}
	if !slices.Contains(me.Roles, "super_admin") {
		t.Fatalf("me.roles = %v, want super_admin", me.Roles)
	}
}

func TestLoginFailure(t *testing.T) {
	username := uniqueUsername("login_failure")
	userID := createUser(t, username, testUserPassword)

	c := newAPIClient()
	_, res, err := performLogin(c, username, testWrongPassword)
	if err == nil {
		t.Fatalf("wrong password unexpectedly succeeded")
	}
	expect(t, res, http.StatusUnauthorized, "AUTH_INVALID_CREDENTIALS")
	if got := dbCount(t, "SELECT failed_login_count FROM sys_user WHERE id = ?", userID); got != 1 {
		t.Fatalf("failed_login_count = %d, want 1", got)
	}

	_, res, err = performLogin(newAPIClient(), uniqueUsername("missing"), testWrongPassword)
	if err == nil {
		t.Fatalf("unknown user unexpectedly succeeded")
	}
	expect(t, res, http.StatusUnauthorized, "AUTH_INVALID_CREDENTIALS")
}

func TestFirstPasswordChange(t *testing.T) {
	username := uniqueUsername("first_change")
	userID := createUser(t, username, testUserPassword)
	if got := dbCount(t, "SELECT must_change_password FROM sys_user WHERE id = ?", userID); got != 1 {
		t.Fatalf("created user must_change_password = %d, want 1", got)
	}

	s := login(t, username, testUserPassword)
	if !s.login.MustChangePassword || !s.login.User.MustChangePassword {
		t.Fatalf("login should report mustChangePassword for a new user")
	}
	res := s.do(t, "GET", "/api/v1/users", nil)
	expect(t, res, http.StatusForbidden, "AUTH_PASSWORD_CHANGE_REQUIRED")

	res = s.do(t, "PUT", "/api/v1/profile/password", map[string]string{
		"oldPassword": testUserPassword,
		"newPassword": testUserNewPassword,
	})
	expect(t, res, http.StatusOK, "OK")

	res = s.do(t, "GET", "/api/v1/auth/me", nil)
	expect(t, res, http.StatusUnauthorized, "AUTH_TOKEN_INVALID")
	if got := dbCount(t, "SELECT must_change_password FROM sys_user WHERE id = ?", userID); got != 0 {
		t.Fatalf("must_change_password after change = %d, want 0", got)
	}

	_, res, err := performLogin(newAPIClient(), username, testUserPassword)
	if err == nil {
		t.Fatalf("old password unexpectedly still works")
	}
	expect(t, res, http.StatusUnauthorized, "AUTH_INVALID_CREDENTIALS")

	s2 := login(t, username, testUserNewPassword)
	if s2.login.MustChangePassword {
		t.Fatalf("login with the new password should not require another change")
	}
	res = s2.do(t, "GET", "/api/v1/auth/me", nil)
	expect(t, res, http.StatusOK, "OK")
}

func TestRefreshRotation(t *testing.T) {
	adminSession(t)
	s := login(t, seedAdminUsername, adminNewPassword)
	oldAccess, oldRefresh := s.access, s.refresh
	if oldRefresh == "" {
		t.Fatalf("login did not set a refresh_token cookie")
	}

	res := s.refreshNow(t)
	expect(t, res, http.StatusOK, "OK")
	data := decodeData[struct {
		AccessToken string `json:"accessToken"`
		ExpiresIn   int    `json:"expiresIn"`
	}](t, res)
	if data.AccessToken == "" || data.AccessToken == oldAccess {
		t.Fatalf("refresh did not rotate the access token")
	}
	if data.ExpiresIn != 1800 {
		t.Fatalf("refresh expiresIn = %d, want 1800", data.ExpiresIn)
	}
	newRefresh := cookieValue(res, "refresh_token")
	if newRefresh == "" || newRefresh == oldRefresh {
		t.Fatalf("refresh did not rotate the refresh token")
	}

	if got := dbCount(t, "SELECT COUNT(*) FROM sys_refresh_token WHERE token_hash = ? AND revoked_at IS NOT NULL", hashToken(oldRefresh)); got != 1 {
		t.Fatalf("old refresh token revocation rows = %d, want 1", got)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_refresh_token WHERE token_hash = ? AND revoked_at IS NULL", hashToken(newRefresh)); got != 1 {
		t.Fatalf("new refresh token active rows = %d, want 1", got)
	}
	oldID := dbValue(t, "SELECT id FROM sys_refresh_token WHERE token_hash = ?", hashToken(oldRefresh)).Int64()
	newID := dbValue(t, "SELECT id FROM sys_refresh_token WHERE token_hash = ?", hashToken(newRefresh)).Int64()
	if got := dbValue(t, "SELECT replaced_by_id FROM sys_refresh_token WHERE id = ?", oldID).Int64(); got != newID {
		t.Fatalf("old refresh replaced_by_id = %d, want %d", got, newID)
	}

	s.access = data.AccessToken
	res = s.do(t, "GET", "/api/v1/auth/me", nil)
	expect(t, res, http.StatusOK, "OK")
}

func TestRefreshReplayRevokesFamily(t *testing.T) {
	adminSession(t)
	s := login(t, seedAdminUsername, adminNewPassword)
	firstRefresh := s.refresh

	res := s.refreshNow(t)
	expect(t, res, http.StatusOK, "OK")
	secondRefresh := cookieValue(res, "refresh_token")
	if secondRefresh == "" || secondRefresh == firstRefresh {
		t.Fatalf("refresh did not rotate the refresh token")
	}

	res = mustDo(t, newAPIClient(), "POST", "/api/v1/auth/refresh", nil, "", "refresh_token="+firstRefresh)
	expect(t, res, http.StatusUnauthorized, "AUTH_REFRESH_REUSE")

	familyID := dbValue(t, "SELECT family_id FROM sys_refresh_token WHERE token_hash = ?", hashToken(firstRefresh)).String()
	if familyID == "" {
		t.Fatalf("first refresh token row is missing")
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_refresh_token WHERE family_id = ? AND revoked_at IS NULL", familyID); got != 0 {
		t.Fatalf("active refresh tokens in replayed family = %d, want 0", got)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_access_token WHERE family_id = ? AND revoked_at IS NULL", familyID); got != 0 {
		t.Fatalf("active access tokens in replayed family = %d, want 0", got)
	}

	res = mustDo(t, newAPIClient(), "POST", "/api/v1/auth/refresh", nil, "", "refresh_token="+secondRefresh)
	expect(t, res, http.StatusUnauthorized, "AUTH_REFRESH_REUSE")
}

func TestRefreshRejectsCrossOrigin(t *testing.T) {
	adminSession(t)
	s := login(t, seedAdminUsername, adminNewPassword)

	for _, origin := range []string{"https://attacker.example", "null", baseURL + "/path", baseURL + "?query=1", "https://" + strings.TrimPrefix(baseURL, "http://")} {
		t.Run(origin, func(t *testing.T) {
			res := mustDo(t, newAPIClient(), "POST", "/api/v1/auth/refresh", nil, "", "refresh_token="+s.refresh, origin)
			expect(t, res, http.StatusForbidden, "AUTH_ORIGIN_INVALID")
		})
	}
	res := mustDo(t, newAPIClient(), "POST", "/api/v1/auth/refresh", nil, "", "refresh_token="+s.refresh, baseURL)
	expect(t, res, http.StatusOK, "OK")
}

func TestRefreshCookieAttributes(t *testing.T) {
	adminSession(t)
	t.Setenv("SECURITY_COOKIE_SECURE", "true")
	client := newAPIClient()
	data, res, err := performLogin(client, seedAdminUsername, adminNewPassword)
	if err != nil {
		t.Fatal(err)
	}
	for _, cookie := range res.cookies {
		if cookie.Name == "refresh_token" {
			if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteStrictMode || cookie.Path != "/api/v1/auth" {
				t.Fatal("refresh cookie must be HttpOnly, Secure, SameSite=Strict and scoped to /api/v1/auth")
			}
			if remaining := time.Until(cookie.Expires); remaining < 7*24*time.Hour-time.Minute || remaining > 7*24*time.Hour {
				t.Fatalf("refresh cookie lifetime = %s, want 7 days", remaining)
			}
			return
		}
	}
	t.Fatalf("login for user %d did not set refresh cookie", data.User.Id)
}

func TestLogoutRevokesTokens(t *testing.T) {
	adminSession(t)
	s := login(t, seedAdminUsername, adminNewPassword)
	access, refresh := s.access, s.refresh

	res := s.do(t, "POST", "/api/v1/auth/logout", nil)
	expect(t, res, http.StatusOK, "OK")

	res = s.do(t, "GET", "/api/v1/auth/me", nil)
	expect(t, res, http.StatusUnauthorized, "AUTH_TOKEN_INVALID")

	res = mustDo(t, newAPIClient(), "POST", "/api/v1/auth/refresh", nil, "", "refresh_token="+refresh)
	expect(t, res, http.StatusUnauthorized, "AUTH_REFRESH_REUSE")

	if got := dbCount(t, "SELECT COUNT(*) FROM sys_access_token WHERE token_hash = ? AND revoked_at IS NOT NULL", hashToken(access)); got != 1 {
		t.Fatalf("revoked access token rows = %d, want 1", got)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_refresh_token WHERE token_hash = ? AND revoked_at IS NOT NULL", hashToken(refresh)); got != 1 {
		t.Fatalf("revoked refresh token rows = %d, want 1", got)
	}
}

func TestAccountLockout(t *testing.T) {
	username := uniqueUsername("lockout")
	userID := createUser(t, username, testUserPassword)

	c := newAPIClient()
	for attempt := 1; attempt <= 5; attempt++ {
		_, res, err := performLogin(c, username, testWrongPassword)
		if err == nil {
			t.Fatalf("attempt %d unexpectedly succeeded", attempt)
		}
		if attempt < 5 {
			expect(t, res, http.StatusUnauthorized, "AUTH_INVALID_CREDENTIALS")
		} else {
			expect(t, res, http.StatusLocked, "AUTH_ACCOUNT_LOCKED")
		}
	}

	if got := dbCount(t, "SELECT failed_login_count FROM sys_user WHERE id = ?", userID); got != 5 {
		t.Fatalf("failed_login_count = %d, want 5", got)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_user WHERE id = ? AND locked_until IS NOT NULL AND locked_until > ?", userID, nowUTC()); got != 1 {
		t.Fatalf("locked_until was not persisted for user %d", userID)
	}

	_, res, err := performLogin(newAPIClient(), username, testUserPassword)
	if err == nil {
		t.Fatalf("correct password unexpectedly bypassed account lock")
	}
	expect(t, res, http.StatusLocked, "AUTH_ACCOUNT_LOCKED")

	windowUsername := uniqueUsername("lockout_window")
	windowUserID := createUser(t, windowUsername, testUserPassword)
	_, res, err = performLogin(newAPIClient(), windowUsername, testWrongPassword)
	if err == nil {
		t.Fatalf("initial wrong password unexpectedly succeeded")
	}
	expect(t, res, http.StatusUnauthorized, "AUTH_INVALID_CREDENTIALS")
	failureWindow := nowUTC().Add(-16 * time.Minute)
	if _, err = g.DB().Exec(context.Background(), "UPDATE sys_audit_log SET created_at = ? WHERE actor_id = ?", failureWindow, windowUserID); err != nil {
		t.Fatalf("expire login failure window: %v", err)
	}
	for attempt := 1; attempt <= 4; attempt++ {
		_, res, err = performLogin(newAPIClient(), windowUsername, testWrongPassword)
		if err == nil {
			t.Fatalf("expired-window attempt %d unexpectedly succeeded", attempt)
		}
		expect(t, res, http.StatusUnauthorized, "AUTH_INVALID_CREDENTIALS")
	}
	if got := dbCount(t, "SELECT failed_login_count FROM sys_user WHERE id = ?", windowUserID); got != 4 {
		t.Fatalf("failed_login_count after expired window = %d, want 4", got)
	}
	resetUsername := uniqueUsername("failure_reset")
	resetUserID := createUser(t, resetUsername, testUserPassword)
	_, res, _ = performLogin(newAPIClient(), resetUsername, testWrongPassword)
	expect(t, res, http.StatusUnauthorized, "AUTH_INVALID_CREDENTIALS")
	login(t, resetUsername, testUserPassword)
	_, res, _ = performLogin(newAPIClient(), resetUsername, testWrongPassword)
	expect(t, res, http.StatusUnauthorized, "AUTH_INVALID_CREDENTIALS")
	if got := dbCount(t, "SELECT failed_login_count FROM sys_user WHERE id = ?", resetUserID); got != 1 {
		t.Fatalf("failed_login_count after successful login = %d, want 1", got)
	}
}

func TestConcurrentLoginFailuresLockAccount(t *testing.T) {
	username := uniqueUsername("parallel_lock")
	userID := createUser(t, username, testUserPassword)
	responses := make(chan *apiResponse, 5)
	errors := make(chan error, 5)
	var workers sync.WaitGroup
	for range 5 {
		workers.Add(1)
		go func() {
			defer workers.Done()
			_, res, err := performLogin(newAPIClient(), username, testWrongPassword)
			if res == nil {
				errors <- err
				return
			}
			responses <- res
		}()
	}
	workers.Wait()
	close(responses)
	close(errors)
	for err := range errors {
		t.Fatalf("concurrent login request: %v", err)
	}
	locked := 0
	for res := range responses {
		if res.code == "AUTH_ACCOUNT_LOCKED" {
			locked++
		} else {
			expect(t, res, http.StatusUnauthorized, "AUTH_INVALID_CREDENTIALS")
		}
	}
	if locked != 1 || dbCount(t, "SELECT failed_login_count FROM sys_user WHERE id = ?", userID) != 5 {
		t.Fatalf("five concurrent failures must lock the account once; locked responses=%d", locked)
	}
}

func TestDisabledUserRevokesTokens(t *testing.T) {
	admin := adminSession(t)
	username := uniqueUsername("disabled")
	userID := createUser(t, username, testUserPassword)
	s := login(t, username, testUserPassword)

	res := s.do(t, "GET", "/api/v1/auth/me", nil)
	expect(t, res, http.StatusOK, "OK")

	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/users/%d/status", userID), map[string]int{"status": 0})
	expect(t, res, http.StatusOK, "OK")

	res = s.do(t, "GET", "/api/v1/auth/me", nil)
	expect(t, res, http.StatusUnauthorized, "AUTH_TOKEN_INVALID")
	if got := dbCount(t, "SELECT status FROM sys_user WHERE id = ?", userID); got != 0 {
		t.Fatalf("user status = %d, want 0", got)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_access_token WHERE user_id = ? AND revoked_at IS NULL", userID); got != 0 {
		t.Fatalf("active access tokens after disable = %d, want 0", got)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_refresh_token WHERE user_id = ? AND revoked_at IS NULL", userID); got != 0 {
		t.Fatalf("active refresh tokens after disable = %d, want 0", got)
	}

	_, res, err := performLogin(newAPIClient(), username, testUserPassword)
	if err == nil {
		t.Fatalf("disabled user unexpectedly logged in")
	}
	expect(t, res, http.StatusForbidden, "AUTH_ACCOUNT_DISABLED")
}

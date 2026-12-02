//go:build integration

package integration_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"sync"
	"testing"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

const (
	testUserPassword    = "it-" + "user-pass-123"
	testUserNewPassword = "it-" + "user-pass-456"
	testWrongPassword   = "it-" + "wrong-pass-000"
)

type apiResponse struct {
	method  string
	path    string
	status  int
	code    string
	message string
	data    json.RawMessage
	raw     string
	body    []byte
	header  http.Header
	cookies []*http.Cookie
}

type apiClient struct {
	http *http.Client
}

func newAPIClient() *apiClient {
	jar, _ := cookiejar.New(nil)
	return &apiClient{
		http: &http.Client{
			Jar:     jar,
			Timeout: 20 * time.Second,
		},
	}
}

func (c *apiClient) do(method, path string, body any, accessToken, cookie string, origin ...string) (*apiResponse, error) {
	var payload []byte
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		payload = encoded
	}
	return c.doPayload(method, path, payload, true, accessToken, cookie, origin...)
}

func (c *apiClient) doRaw(method, path, raw, accessToken, cookie string, origin ...string) (*apiResponse, error) {
	return c.doPayload(method, path, []byte(raw), true, accessToken, cookie, origin...)
}

func (c *apiClient) doRawNoType(method, path, raw, accessToken, cookie string, origin ...string) (*apiResponse, error) {
	return c.doPayload(method, path, []byte(raw), false, accessToken, cookie, origin...)
}

func (c *apiClient) doPayload(method, path string, payload []byte, jsonType bool, accessToken, cookie string, origin ...string) (*apiResponse, error) {
	var reader io.Reader
	if payload != nil {
		reader = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(context.Background(), method, baseURL+path, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	if payload != nil && jsonType {
		req.Header.Set("Content-Type", "application/json")
	}
	if accessToken != "" {
		req.Header.Set("Authorization", "Bearer "+accessToken)
	}
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	if len(origin) > 0 && origin[0] != "" {
		req.Header.Set("Origin", origin[0])
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	out := &apiResponse{
		method:  method,
		path:    path,
		status:  resp.StatusCode,
		raw:     string(raw),
		body:    raw,
		header:  resp.Header.Clone(),
		cookies: resp.Cookies(),
	}
	var envelope struct {
		Code    string          `json:"code"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
	}
	if err = json.Unmarshal(raw, &envelope); err == nil {
		out.code = envelope.Code
		out.message = envelope.Message
		out.data = envelope.Data
	}
	return out, nil
}

// uploadFile posts a multipart form with one file field, which is how an
// import reaches the API.
func (c *apiClient) uploadFile(method, path, field, filename string, content []byte, accessToken, cookie string) (*apiResponse, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile(field, filename)
	if err != nil {
		return nil, err
	}
	if _, err = part.Write(content); err != nil {
		return nil, err
	}
	if err = writer.Close(); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(context.Background(), method, baseURL+path, &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if accessToken != "" {
		req.Header.Set("Authorization", "Bearer "+accessToken)
	}
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	out := &apiResponse{
		method:  method,
		path:    path,
		status:  resp.StatusCode,
		raw:     string(raw),
		body:    raw,
		header:  resp.Header.Clone(),
		cookies: resp.Cookies(),
	}
	var envelope struct {
		Code    string          `json:"code"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
	}
	if err = json.Unmarshal(raw, &envelope); err == nil {
		out.code = envelope.Code
		out.message = envelope.Message
		out.data = envelope.Data
	}
	return out, nil
}

func mustDo(t *testing.T, c *apiClient, method, path string, body any, accessToken, cookie string, origin ...string) *apiResponse {
	t.Helper()
	res, err := c.do(method, path, body, accessToken, cookie, origin...)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	return res
}

func expect(t *testing.T, res *apiResponse, status int, code string) {
	t.Helper()
	if res == nil {
		t.Fatalf("expected %d %s, got no response", status, code)
	}
	if res.status != status || res.code != code {
		t.Fatalf(
			"%s %s: status=%d want=%d, code=%q want=%q, body=%s",
			res.method, res.path, res.status, status, res.code, code, res.raw,
		)
	}
	expectRequestID(t, res)
}

func expectRequestID(t *testing.T, res *apiResponse) {
	t.Helper()
	if res.header.Get("X-Request-Id") == "" {
		t.Fatalf("%s %s: missing X-Request-Id, headers=%v", res.method, res.path, res.header)
	}
}

func decodeData[T any](t *testing.T, res *apiResponse) T {
	t.Helper()
	var value T
	if res == nil || len(res.data) == 0 || string(res.data) == "null" {
		return value
	}
	if err := json.Unmarshal(res.data, &value); err != nil {
		t.Fatalf("%s %s: decode data: %v, body=%s", res.method, res.path, err, res.raw)
	}
	return value
}

func cookieValue(res *apiResponse, name string) string {
	if res == nil {
		return ""
	}
	for _, cookie := range res.cookies {
		if cookie.Name == name {
			return cookie.Value
		}
	}
	return ""
}

type loginData struct {
	AccessToken        string `json:"accessToken"`
	ExpiresIn          int    `json:"expiresIn"`
	MustChangePassword bool   `json:"mustChangePassword"`
	User               struct {
		Id                 int64  `json:"id"`
		Username           string `json:"username"`
		Nickname           string `json:"nickname"`
		MustChangePassword bool   `json:"mustChangePassword"`
	} `json:"user"`
}

type session struct {
	client  *apiClient
	access  string
	refresh string
	login   loginData
}

func performLogin(c *apiClient, username, password string) (*loginData, *apiResponse, error) {
	res, err := c.do("POST", "/api/v1/auth/login", map[string]string{
		"username": username,
		"password": password,
	}, "", "")
	if err != nil {
		return nil, nil, err
	}
	if res.status != http.StatusOK || res.code != "OK" {
		return nil, res, fmt.Errorf("login %q: status=%d code=%q body=%s", username, res.status, res.code, res.raw)
	}
	var data loginData
	if err = json.Unmarshal(res.data, &data); err != nil {
		return nil, res, fmt.Errorf("decode login %q: %w", username, err)
	}
	if data.AccessToken == "" {
		return nil, res, fmt.Errorf("login %q returned an empty access token", username)
	}
	return &data, res, nil
}

func login(t *testing.T, username, password string) *session {
	t.Helper()
	c := newAPIClient()
	data, res, err := performLogin(c, username, password)
	if err != nil {
		t.Fatalf("%v", err)
	}
	return &session{
		client:  c,
		access:  data.AccessToken,
		refresh: cookieValue(res, "refresh_token"),
		login:   *data,
	}
}

func (s *session) do(t *testing.T, method, path string, body any) *apiResponse {
	t.Helper()
	return mustDo(t, s.client, method, path, body, s.access, "")
}

func (s *session) refreshNow(t *testing.T) *apiResponse {
	t.Helper()
	return mustDo(t, s.client, "POST", "/api/v1/auth/refresh", nil, "", "")
}

var (
	adminOnce sync.Once
	adminBase *session
	adminErr  error
)

func adminSession(t *testing.T) *session {
	t.Helper()
	adminOnce.Do(func() {
		adminBase, adminErr = bootstrapAdmin()
	})
	if adminErr != nil {
		t.Fatalf("bootstrap seeded admin: %v", adminErr)
	}
	return adminBase
}

func bootstrapAdmin() (*session, error) {
	c := newAPIClient()
	data, _, err := performLogin(c, seedAdminUsername, seedAdminPassword)
	if err != nil {
		return nil, err
	}
	if !data.MustChangePassword {
		return nil, fmt.Errorf("seeded admin should require a password change")
	}
	r, err := c.do("GET", "/api/v1/users", nil, data.AccessToken, "")
	if err != nil {
		return nil, err
	}
	if r.status != http.StatusForbidden || r.code != "AUTH_PASSWORD_CHANGE_REQUIRED" {
		return nil, fmt.Errorf("seeded admin protected call: status=%d code=%q body=%s", r.status, r.code, r.raw)
	}
	r, err = c.do("PUT", "/api/v1/profile/password", map[string]string{
		"oldPassword": seedAdminPassword,
		"newPassword": adminNewPassword,
	}, data.AccessToken, "")
	if err != nil {
		return nil, err
	}
	if r.status != http.StatusOK || r.code != "OK" {
		return nil, fmt.Errorf("seeded admin change password: status=%d code=%q body=%s", r.status, r.code, r.raw)
	}
	r, err = c.do("GET", "/api/v1/auth/me", nil, data.AccessToken, "")
	if err != nil {
		return nil, err
	}
	if r.status != http.StatusUnauthorized || r.code != "AUTH_TOKEN_INVALID" {
		return nil, fmt.Errorf("old admin token after change: status=%d code=%q body=%s", r.status, r.code, r.raw)
	}

	c2 := newAPIClient()
	data2, res2, err := performLogin(c2, seedAdminUsername, adminNewPassword)
	if err != nil {
		return nil, err
	}
	if data2.MustChangePassword {
		return nil, fmt.Errorf("admin still requires a password change after changing it")
	}
	return &session{
		client:  c2,
		access:  data2.AccessToken,
		refresh: cookieValue(res2, "refresh_token"),
		login:   *data2,
	}, nil
}

func createUser(t *testing.T, username, password string) int64 {
	t.Helper()
	return createUserWithDepts(t, adminSession(t), username, password, nil)
}

func expectCreated(t *testing.T, res *apiResponse) {
	t.Helper()
	if res == nil {
		t.Fatal("create: no response")
	}
	if res.status != http.StatusCreated || res.code != "OK" {
		t.Fatalf("create: status=%d want 201, code=%q want OK, body=%s", res.status, res.code, res.raw)
	}
	expectRequestID(t, res)
}

func uniqueUsername(prefix string) string {
	return fmt.Sprintf("it_%s_%d", prefix, time.Now().UnixNano())
}

func uniqueCode(prefix string) string {
	return fmt.Sprintf("it_%s_%d", prefix, time.Now().UnixNano())
}

func (s *session) userID() int64 {
	return s.login.User.Id
}

func dbValue(t *testing.T, query string, args ...any) gdb.Value {
	t.Helper()
	value, err := g.DB().GetValue(context.Background(), query, args...)
	if err != nil {
		t.Fatalf("db query %q: %v", query, err)
	}
	return value
}

func dbCount(t *testing.T, query string, args ...any) int64 {
	t.Helper()
	return dbValue(t, query, args...).Int64()
}

// execSQL runs a statement outside the API, so a test can act as an operator
// would (for example editing a config value directly).
func execSQL(query string, args ...any) (sql.Result, error) {
	return g.DB().Exec(context.Background(), query, args...)
}

// nowUTC is the reference time tests compare against. Spelling it in Go keeps
// the assertions free of dialect specific functions such as UTC_TIMESTAMP().
func nowUTC() time.Time {
	return time.Now().UTC()
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

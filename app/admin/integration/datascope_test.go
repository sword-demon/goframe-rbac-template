//go:build integration

package integration_test

import (
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"testing"
)

type dataScopeTarget struct {
	id       int64
	username string
}

type dataScopeFixture struct {
	admin        *session
	targetPrefix string
	actorPrefix  string
	depts        map[string]int64
	targets      map[string]dataScopeTarget
	actors       map[string]*session
}

func TestDataScopeUserAndAuditMatrix(t *testing.T) {
	f := newDataScopeFixture(t)
	targetNames := func(keys ...string) []string {
		names := make([]string, 0, len(keys))
		for _, key := range keys {
			names = append(names, f.targets[key].username)
		}
		return names
	}
	targetIDs := func(keys ...string) []int64 {
		ids := make([]int64, 0, len(keys))
		for _, key := range keys {
			ids = append(ids, f.targets[key].id)
		}
		return ids
	}

	userCases := []struct {
		name  string
		actor string
		want  []string
	}{
		{"all", "all", targetNames("a", "a_child", "a_grandchild", "b", "b_child", "ab")},
		{"self", "self", nil},
		{"dept", "dept", targetNames("a", "ab")},
		{"dept_and_children", "children", targetNames("a", "a_child", "a_grandchild", "ab")},
		{"custom_depts", "custom", targetNames("b", "b_child", "ab")},
		{"self_plus_custom", "self_custom", targetNames("b", "b_child", "ab")},
		{"self_plus_dept", "self_dept", targetNames("a", "ab")},
		{"self_plus_children", "self_children", targetNames("a", "a_child", "a_grandchild", "ab")},
		{"dept_plus_custom", "dept_custom", targetNames("a", "b", "b_child", "ab")},
		{"all_plus_dept", "all_dept", targetNames("a", "a_child", "a_grandchild", "b", "b_child", "ab")},
		{"self_plus_dept_no_dept", "self_no_dept", nil},
		{"multi_dept", "multi_dept", targetNames("a", "b", "ab")},
		{"no_dept", "no_dept", nil},
		{"no_dept_custom", "no_dept_custom", nil},
		{"no_dept_children", "no_dept_children", nil},
		{"inactive_all", "inactive_all", nil},
	}
	for _, tc := range userCases {
		t.Run("users/"+tc.name, func(t *testing.T) {
			got := userListNames(t, f.actors[tc.actor], f.targetPrefix)
			assertSameSet(t, got, tc.want)
		})
	}

	for _, key := range []string{"self", "self_custom", "self_dept", "self_children", "self_no_dept"} {
		t.Run("users/self_visible_"+key, func(t *testing.T) {
			got := userListNames(t, f.actors[key], f.actorPrefix)
			if !slices.Contains(got, f.actors[key].login.User.Username) {
				t.Fatalf("actor %s user list = %v, want own username", key, got)
			}
		})
	}

	auditCases := []struct {
		name    string
		actor   string
		visible []int64
		hidden  []int64
	}{
		{"all", "all", targetIDs("a", "a_child", "a_grandchild", "b", "b_child", "ab"), nil},
		{"self", "self", nil, targetIDs("a", "a_child", "a_grandchild", "b", "b_child", "ab")},
		{"dept", "dept", targetIDs("a", "ab"), targetIDs("a_child", "b", "b_child")},
		{"dept_and_children", "children", targetIDs("a", "a_child", "a_grandchild", "ab"), targetIDs("b", "b_child")},
		{"custom_depts", "custom", targetIDs("b", "b_child", "ab"), targetIDs("a", "a_child")},
		{"self_plus_custom", "self_custom", targetIDs("b", "b_child", "ab"), targetIDs("a")},
		{"self_plus_dept", "self_dept", targetIDs("a", "ab"), targetIDs("a_child", "b", "b_child")},
		{"self_plus_children", "self_children", targetIDs("a", "a_child", "a_grandchild", "ab"), targetIDs("b", "b_child")},
		{"dept_plus_custom", "dept_custom", targetIDs("a", "b", "b_child", "ab"), targetIDs("a_child")},
		{"all_plus_dept", "all_dept", targetIDs("a", "a_child", "a_grandchild", "b", "b_child", "ab"), nil},
		{"self_plus_dept_no_dept", "self_no_dept", nil, targetIDs("a", "a_child", "b", "b_child", "ab")},
		{"multi_dept", "multi_dept", targetIDs("a", "b", "ab"), targetIDs("a_child", "b_child")},
		{"no_dept", "no_dept", nil, targetIDs("a", "a_child", "a_grandchild", "b", "b_child", "ab")},
		{"no_dept_custom", "no_dept_custom", nil, targetIDs("a", "a_child", "a_grandchild", "b", "b_child", "ab")},
		{"no_dept_children", "no_dept_children", nil, targetIDs("a", "a_child", "a_grandchild", "b", "b_child", "ab")},
		{"inactive_all", "inactive_all", nil, targetIDs("a", "a_child", "a_grandchild", "b", "b_child", "ab")},
	}
	for _, tc := range auditCases {
		t.Run("audit/"+tc.name, func(t *testing.T) {
			for _, id := range tc.visible {
				if got := auditTotal(t, f.actors[tc.actor], id); got == 0 {
					t.Fatalf("actor %s should see audit logs for user %d", tc.actor, id)
				}
			}
			for _, id := range tc.hidden {
				if got := auditTotal(t, f.actors[tc.actor], id); got != 0 {
					t.Fatalf("actor %s unexpectedly sees audit logs for user %d: total=%d", tc.actor, id, got)
				}
			}
		})
	}
	for _, key := range []string{"self", "self_custom", "self_dept", "self_children", "self_no_dept"} {
		t.Run("audit/self_visible_"+key, func(t *testing.T) {
			if got := auditTotal(t, f.actors[key], f.actors[key].userID()); got == 0 {
				t.Fatalf("actor %s should see own audit logs", key)
			}
		})
	}
}

func TestDataScopeMoveAndAuditSnapshot(t *testing.T) {
	f := newDataScopeFixture(t)
	targetAChild := f.targets["a_child"]
	targetAGrandchild := f.targets["a_grandchild"]
	targetA := f.targets["a"]
	assertSnapshot := func(targetID, deptID int64, want bool) {
		t.Helper()
		logID := dbValue(t, "SELECT id FROM sys_audit_log WHERE actor_id = ? AND action = 'auth.login' ORDER BY id LIMIT 1", targetID).Int64()
		if logID == 0 {
			t.Fatalf("target %d has no login audit log", targetID)
		}
		got := dbCount(t, "SELECT COUNT(*) FROM sys_audit_log_dept WHERE audit_log_id = ? AND dept_id = ?", logID, deptID)
		if want && got != 1 {
			t.Fatalf("audit log %d snapshot dept %d = %d, want 1", logID, deptID, got)
		}
		if !want && got != 0 {
			t.Fatalf("audit log %d unexpectedly has snapshot dept %d", logID, deptID)
		}
	}

	before := userListNames(t, f.actors["children"], f.targetPrefix)
	if !slices.Contains(before, targetAChild.username) {
		t.Fatalf("DEPT_AND_CHILDREN should see target before move: %v", before)
	}
	if !slices.Contains(before, targetAGrandchild.username) {
		t.Fatalf("DEPT_AND_CHILDREN should see grandchild before move: %v", before)
	}
	if got := auditTotal(t, f.actors["children"], targetAChild.id); got == 0 {
		t.Fatal("DEPT_AND_CHILDREN should see target audit before move")
	}
	if got := auditTotal(t, f.actors["children"], targetAGrandchild.id); got == 0 {
		t.Fatal("DEPT_AND_CHILDREN should see grandchild audit before move")
	}
	if got := auditTotal(t, f.actors["children_b"], targetAChild.id); got != 0 {
		t.Fatalf("B manager unexpectedly sees target audit before move: %d", got)
	}
	if got := auditTotal(t, f.actors["children_b"], targetAGrandchild.id); got != 0 {
		t.Fatalf("B manager unexpectedly sees grandchild audit before move: %d", got)
	}

	moveDept(t, f.admin, f.depts["a_child"], f.depts["b"])

	after := userListNames(t, f.actors["children"], f.targetPrefix)
	if slices.Contains(after, targetAChild.username) {
		t.Fatalf("DEPT_AND_CHILDREN should not see target after move: %v", after)
	}
	if slices.Contains(after, targetAGrandchild.username) {
		t.Fatalf("DEPT_AND_CHILDREN should not see grandchild after move: %v", after)
	}
	if !slices.Contains(after, targetA.username) {
		t.Fatalf("DEPT_AND_CHILDREN should still see its own department: %v", after)
	}
	if !slices.Contains(after, f.targets["ab"].username) {
		t.Fatalf("DEPT_AND_CHILDREN should still see shared target: %v", after)
	}
	afterB := userListNames(t, f.actors["children_b"], f.targetPrefix)
	if !slices.Contains(afterB, targetAChild.username) {
		t.Fatalf("B manager should see target after move: %v", afterB)
	}
	if !slices.Contains(afterB, targetAGrandchild.username) {
		t.Fatalf("B manager should see grandchild after move: %v", afterB)
	}
	if got := auditTotal(t, f.actors["children"], targetAChild.id); got != 0 {
		t.Fatalf("A manager still sees target audit after move: %d", got)
	}
	if got := auditTotal(t, f.actors["children"], targetAGrandchild.id); got != 0 {
		t.Fatalf("A manager still sees grandchild audit after move: %d", got)
	}
	if got := auditTotal(t, f.actors["children_b"], targetAChild.id); got == 0 {
		t.Fatal("B manager should see target audit after move")
	}
	if got := auditTotal(t, f.actors["children_b"], targetAGrandchild.id); got == 0 {
		t.Fatal("B manager should see grandchild audit after move")
	}
	assertSnapshot(targetAChild.id, f.depts["a_child"], true)
	assertSnapshot(targetAChild.id, f.depts["b"], false)
	assertSnapshot(targetAGrandchild.id, f.depts["a_grandchild"], true)
	assertSnapshot(targetAGrandchild.id, f.depts["b"], false)

	aBefore := auditTotal(t, f.actors["dept"], targetA.id)
	bBefore := auditTotal(t, f.actors["children_b"], targetA.id)
	if aBefore == 0 {
		t.Fatal("A manager should see historical target audit before transfer")
	}
	if bBefore != 0 {
		t.Fatalf("B manager unexpectedly sees A target audit before transfer: %d", bBefore)
	}

	setUserDepts(t, f.admin, targetA.id, []int64{f.depts["b"]})

	if got := auditTotal(t, f.actors["dept"], targetA.id); got == 0 {
		t.Fatal("A manager should still see historical audit after transfer")
	}
	if got := auditTotal(t, f.actors["children_b"], targetA.id); got != 0 {
		t.Fatalf("B manager unexpectedly sees historical A audit after transfer: %d", got)
	}
	login(t, targetA.username, testUserNewPassword)
	if aAfter := auditTotal(t, f.actors["dept"], targetA.id); aAfter != aBefore {
		t.Fatalf("A manager sees new B audit after transfer: before=%d after=%d", aBefore, aAfter)
	}
	if bAfter := auditTotal(t, f.actors["children_b"], targetA.id); bAfter <= bBefore {
		t.Fatalf("B manager should see new B audit after transfer: before=%d after=%d", bBefore, bAfter)
	}
	assertSnapshot(targetA.id, f.depts["a"], true)
	assertSnapshot(targetA.id, f.depts["b"], false)
	if got := userListNames(t, f.actors["dept"], f.targetPrefix); slices.Contains(got, targetA.username) {
		t.Fatalf("A manager should no longer see transferred user: %v", got)
	}
	if got := userListNames(t, f.actors["children_b"], f.targetPrefix); !slices.Contains(got, targetA.username) {
		t.Fatalf("B manager should see transferred user: %v", got)
	}
}

func newDataScopeFixture(t *testing.T) *dataScopeFixture {
	t.Helper()
	admin := adminSession(t)
	prefix := uniqueCode("ds")
	f := &dataScopeFixture{
		admin:        admin,
		targetPrefix: prefix + "_target",
		actorPrefix:  prefix + "_actor",
		depts:        map[string]int64{},
		targets:      map[string]dataScopeTarget{},
		actors:       map[string]*session{},
	}
	rootID := dbValue(t, "SELECT id FROM sys_dept WHERE code = 'ROOT' AND deleted_at = 0").Int64()
	if rootID == 0 {
		t.Fatal("seeded ROOT department is missing")
	}
	f.depts["a"] = createDept(t, admin, rootID, uniqueCode("dept_a"))
	f.depts["a_child"] = createDept(t, admin, f.depts["a"], uniqueCode("dept_a_child"))
	f.depts["a_grandchild"] = createDept(t, admin, f.depts["a_child"], uniqueCode("dept_a_grandchild"))
	f.depts["b"] = createDept(t, admin, rootID, uniqueCode("dept_b"))
	f.depts["b_child"] = createDept(t, admin, f.depts["b"], uniqueCode("dept_b_child"))

	permissions := []string{"user:list", "audit:list"}
	roles := map[string]int64{
		"all":            createRoleWithScope(t, admin, uniqueCode("role_all"), permissions, "ALL", nil),
		"self":           createRoleWithScope(t, admin, uniqueCode("role_self"), permissions, "SELF", nil),
		"dept":           createRoleWithScope(t, admin, uniqueCode("role_dept"), permissions, "DEPT", nil),
		"children":       createRoleWithScope(t, admin, uniqueCode("role_children"), permissions, "DEPT_AND_CHILDREN", nil),
		"custom":         createRoleWithScope(t, admin, uniqueCode("role_custom"), permissions, "CUSTOM_DEPTS", []int64{f.depts["b"], f.depts["b_child"]}),
		"custom_empty":   createRoleWithScope(t, admin, uniqueCode("role_custom_empty"), permissions, "CUSTOM_DEPTS", nil),
		"children_empty": createRoleWithScope(t, admin, uniqueCode("role_children_empty"), permissions, "DEPT_AND_CHILDREN", nil),
		"all_disabled":   createRoleWithScopeStatus(t, admin, uniqueCode("role_all_disabled"), permissions, "ALL", nil, 0),
	}
	roleCode := func(name string) string {
		return dbValue(t, "SELECT code FROM sys_role WHERE id = ?", roles[name]).String()
	}

	targets := []struct {
		key   string
		depts []int64
	}{
		{"a", []int64{f.depts["a"]}},
		{"a_child", []int64{f.depts["a_child"]}},
		{"a_grandchild", []int64{f.depts["a_grandchild"]}},
		{"b", []int64{f.depts["b"]}},
		{"b_child", []int64{f.depts["b_child"]}},
		{"ab", []int64{f.depts["a"], f.depts["b"]}},
	}
	for _, target := range targets {
		username := f.targetPrefix + "_" + target.key
		id := createUserWithDepts(t, admin, username, testUserPassword, target.depts)
		activateUser(t, username, testUserPassword, testUserNewPassword)
		f.targets[target.key] = dataScopeTarget{id: id, username: username}
	}

	actors := []struct {
		key   string
		depts []int64
		roles []string
	}{
		{"all", []int64{f.depts["a"]}, []string{roleCode("all")}},
		{"self", []int64{f.depts["a"]}, []string{roleCode("self")}},
		{"dept", []int64{f.depts["a"]}, []string{roleCode("dept")}},
		{"children", []int64{f.depts["a"]}, []string{roleCode("children")}},
		{"custom", []int64{f.depts["a"]}, []string{roleCode("custom")}},
		{"self_custom", []int64{f.depts["a"]}, []string{roleCode("self"), roleCode("custom")}},
		{"self_dept", []int64{f.depts["a"]}, []string{roleCode("self"), roleCode("dept")}},
		{"self_children", []int64{f.depts["a"]}, []string{roleCode("self"), roleCode("children")}},
		{"dept_custom", []int64{f.depts["a"]}, []string{roleCode("dept"), roleCode("custom")}},
		{"all_dept", []int64{f.depts["a"]}, []string{roleCode("all"), roleCode("dept")}},
		{"self_no_dept", nil, []string{roleCode("self"), roleCode("dept")}},
		{"multi_dept", []int64{f.depts["a"], f.depts["b"]}, []string{roleCode("dept")}},
		{"children_b", []int64{f.depts["b"]}, []string{roleCode("children")}},
		{"no_dept", nil, []string{roleCode("dept")}},
		{"no_dept_custom", nil, []string{roleCode("custom_empty")}},
		{"no_dept_children", nil, []string{roleCode("children_empty")}},
		{"inactive_all", []int64{f.depts["a"]}, []string{roleCode("all_disabled")}},
	}
	for _, actor := range actors {
		username := f.actorPrefix + "_" + actor.key
		id := createUserWithDepts(t, admin, username, testUserPassword, actor.depts)
		assignRoles(t, admin, id, actor.roles)
		f.actors[actor.key] = activateUser(t, username, testUserPassword, testUserNewPassword)
	}
	return f
}

func createDept(t *testing.T, admin *session, parentID int64, code string) int64 {
	t.Helper()
	return createEntityID(t, admin, "/api/v1/departments", "department "+code, map[string]any{
		"parentId": parentID, "name": "IT " + code, "code": code, "sort": 1, "status": 1,
	})
}

func createRoleWithScope(t *testing.T, admin *session, code string, permissions []string, dataScope string, deptIDs []int64) int64 {
	t.Helper()
	return createRoleWithScopeStatus(t, admin, code, permissions, dataScope, deptIDs, 1)
}

func createRoleWithScopeStatus(t *testing.T, admin *session, code string, permissions []string, dataScope string, deptIDs []int64, status int) int64 {
	t.Helper()
	return createEntityID(t, admin, "/api/v1/roles", "role "+code, map[string]any{
		"code": code, "name": "IT " + code, "description": "", "status": status,
		"dataScopeType": dataScope, "deptIds": deptIDs, "permissionCodes": permissions,
	})
}

func createUserWithDepts(t *testing.T, admin *session, username, password string, deptIDs []int64) int64 {
	t.Helper()
	return createEntityID(t, admin, "/api/v1/users", "user "+username, map[string]any{
		"username": username, "password": password, "nickname": username, "deptIds": deptIDs,
	})
}

func createEntityID(t *testing.T, admin *session, path, label string, body any) int64 {
	t.Helper()
	res := admin.do(t, "POST", path, body)
	expectCreated(t, res)
	data := decodeData[struct {
		Id int64 `json:"id"`
	}](t, res)
	if data.Id == 0 {
		t.Fatalf("create %s: empty id, body=%s", label, res.raw)
	}
	return data.Id
}

func setUserDepts(t *testing.T, admin *session, userID int64, deptIDs []int64) {
	t.Helper()
	res := admin.do(t, "PUT", fmt.Sprintf("/api/v1/users/%d/depts", userID), map[string]any{"deptIds": deptIDs})
	expect(t, res, http.StatusOK, "OK")
}

func moveDept(t *testing.T, admin *session, deptID, parentID int64) {
	t.Helper()
	res := admin.do(t, "PUT", fmt.Sprintf("/api/v1/departments/%d/move", deptID), map[string]any{"parentId": parentID})
	expect(t, res, http.StatusOK, "OK")
}

func userListNames(t *testing.T, s *session, keyword string) []string {
	t.Helper()
	path := fmt.Sprintf("/api/v1/users?keyword=%s&pageSize=100", url.QueryEscape(keyword))
	res := s.do(t, "GET", path, nil)
	expect(t, res, http.StatusOK, "OK")
	data := decodeData[struct {
		List []struct {
			Username string `json:"username"`
		} `json:"list"`
	}](t, res)
	names := make([]string, 0, len(data.List))
	for _, item := range data.List {
		names = append(names, item.Username)
	}
	return names
}

func auditTotal(t *testing.T, s *session, actorID int64) int {
	t.Helper()
	path := fmt.Sprintf("/api/v1/audit-logs?actorId=%d&action=auth.login&pageSize=100", actorID)
	res := s.do(t, "GET", path, nil)
	expect(t, res, http.StatusOK, "OK")
	data := decodeData[struct {
		Total int `json:"total"`
	}](t, res)
	return data.Total
}

func assertSameSet(t *testing.T, got, want []string) {
	t.Helper()
	got = slices.Clone(got)
	want = slices.Clone(want)
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

//go:build integration

package integration_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"
)

type dictLookup struct {
	Type struct {
		Id     int64  `json:"id"`
		Code   string `json:"code"`
		Status int    `json:"status"`
	} `json:"type"`
	Items []struct {
		Id        int64  `json:"id"`
		Label     string `json:"label"`
		Value     string `json:"value"`
		IsDefault bool   `json:"isDefault"`
		Status    int    `json:"status"`
	} `json:"items"`
}

func TestDictionaryLifecycleAndCache(t *testing.T) {
	admin := adminSession(t)
	code := uniqueCode("dict_type")

	res := admin.do(t, "POST", "/api/v1/dicts", map[string]any{
		"code": code, "name": "测试字典", "status": 1, "remark": "it",
	})
	expectCreated(t, res)
	typeID := decodeData[struct {
		Id int64 `json:"id"`
	}](t, res).Id

	res = admin.do(t, "GET", "/api/v1/dicts?keyword="+code, nil)
	expect(t, res, http.StatusOK, "OK")
	if total := decodeData[struct {
		Total int `json:"total"`
	}](t, res).Total; total != 1 {
		t.Fatalf("dict type total = %d, want 1", total)
	}

	res = admin.do(t, "POST", fmt.Sprintf("/api/v1/dicts/%d/items", typeID), map[string]any{
		"label": "启用", "value": "on", "sort": 1, "status": 1, "isDefault": true,
	})
	expectCreated(t, res)
	onID := decodeData[struct {
		Id int64 `json:"id"`
	}](t, res).Id
	res = admin.do(t, "POST", fmt.Sprintf("/api/v1/dicts/%d/items", typeID), map[string]any{
		"label": "停用", "value": "off", "sort": 2, "status": 1,
	})
	expectCreated(t, res)
	offID := decodeData[struct {
		Id int64 `json:"id"`
	}](t, res).Id

	res = admin.do(t, "GET", "/api/v1/dicts/"+code, nil)
	expect(t, res, http.StatusOK, "OK")
	lookup := decodeData[dictLookup](t, res)
	if len(lookup.Items) != 2 {
		t.Fatalf("lookup items = %d, want 2", len(lookup.Items))
	}
	defaults := 0
	for _, item := range lookup.Items {
		if item.IsDefault {
			defaults++
		}
	}
	if defaults != 1 {
		t.Fatalf("default items = %d, want 1", defaults)
	}

	// A second default must replace the first one, and the cached lookup must
	// reflect the change immediately after the write.
	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/dict-items/%d", offID), map[string]any{
		"label": "停用（改名）", "sort": 2, "status": 1, "isDefault": true,
	})
	expect(t, res, http.StatusOK, "OK")
	res = admin.do(t, "GET", "/api/v1/dicts/"+code, nil)
	expect(t, res, http.StatusOK, "OK")
	lookup = decodeData[dictLookup](t, res)
	if lookup.Items[1].Label != "停用（改名）" || !lookup.Items[1].IsDefault {
		t.Fatalf("cached lookup after update = %+v", lookup.Items)
	}
	if lookup.Items[0].IsDefault {
		t.Fatalf("old default item was not cleared: %+v", lookup.Items[0])
	}

	// Value is immutable: sending a new value must not change it.
	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/dict-items/%d", onID), map[string]any{
		"label": "启用", "value": "changed", "sort": 1, "status": 1,
	})
	expect(t, res, http.StatusOK, "OK")
	res = admin.do(t, "GET", "/api/v1/dicts/"+code, nil)
	lookup = decodeData[dictLookup](t, res)
	if lookup.Items[0].Value != "on" {
		t.Fatalf("dict item value = %q, want on", lookup.Items[0].Value)
	}

	res = admin.do(t, "DELETE", fmt.Sprintf("/api/v1/dicts/%d", typeID), nil)
	expect(t, res, http.StatusConflict, "RBAC_DICT_TYPE_IN_USE")

	for _, id := range []int64{onID, offID} {
		res = admin.do(t, "DELETE", fmt.Sprintf("/api/v1/dict-items/%d", id), nil)
		expect(t, res, http.StatusOK, "OK")
	}
	res = admin.do(t, "DELETE", fmt.Sprintf("/api/v1/dicts/%d", typeID), nil)
	expect(t, res, http.StatusOK, "OK")
	res = admin.do(t, "GET", "/api/v1/dicts/"+code, nil)
	expect(t, res, http.StatusNotFound, "RESOURCE_NOT_FOUND")

	if got := dbCount(t, "SELECT COUNT(*) FROM sys_audit_log WHERE action = ?", "dict.type.create"); got == 0 {
		t.Fatal("dict type create was not audited")
	}
}

func TestConfigLifecycleAndPublicValues(t *testing.T) {
	admin := adminSession(t)
	key := uniqueCode("config_key")

	res := admin.do(t, "POST", "/api/v1/configs", map[string]any{
		"key": key, "name": "测试整数", "value": "30", "valueType": "int", "group": "it",
	})
	expectCreated(t, res)
	configID := decodeData[struct {
		Id int64 `json:"id"`
	}](t, res).Id

	res = admin.do(t, "POST", "/api/v1/configs", map[string]any{
		"key": key + "_dup", "name": "重复", "value": "bad", "valueType": "int",
	})
	expect(t, res, http.StatusUnprocessableEntity, "VALIDATION_INVALID_CONFIG_VALUE")

	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/configs/%d", configID), map[string]any{
		"name": "测试整数", "value": "not-an-int", "group": "it",
	})
	expect(t, res, http.StatusUnprocessableEntity, "VALIDATION_INVALID_CONFIG_VALUE")

	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/configs/%d", configID), map[string]any{
		"name": "测试整数", "value": "45", "group": "it",
	})
	expect(t, res, http.StatusOK, "OK")

	publicKey := uniqueCode("config_public")
	res = admin.do(t, "POST", "/api/v1/configs", map[string]any{
		"key": publicKey, "name": "公开值", "value": "initial", "valueType": "string", "public": true,
	})
	expectCreated(t, res)
	publicID := decodeData[struct {
		Id int64 `json:"id"`
	}](t, res).Id

	readPublic := func() any {
		t.Helper()
		res := admin.do(t, "GET", "/api/v1/configs/public", nil)
		expect(t, res, http.StatusOK, "OK")
		public := decodeData[struct {
			List []struct {
				Key   string `json:"key"`
				Value any    `json:"value"`
			} `json:"list"`
		}](t, res)
		for _, item := range public.List {
			if item.Key == publicKey {
				return item.Value
			}
		}
		return nil
	}
	if got := readPublic(); got != "initial" {
		t.Fatalf("public config %s = %v, want initial", publicKey, got)
	}

	// Updating a public value must invalidate the cache used by public reads.
	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/configs/%d", publicID), map[string]any{
		"name": "公开值", "value": "updated", "public": true,
	})
	expect(t, res, http.StatusOK, "OK")
	if got := readPublic(); got != "updated" {
		t.Fatalf("cached public config %s = %v, want updated", publicKey, got)
	}

	// All four value types round-trip through the public read as typed values.
	for _, tc := range []struct {
		valueType string
		raw       string
	}{
		{valueType: "int", raw: "60"},
		{valueType: "bool", raw: "true"},
		{valueType: "json", raw: `{"enabled":true}`},
	} {
		key := uniqueCode("config_" + tc.valueType)
		res = admin.do(t, "POST", "/api/v1/configs", map[string]any{
			"key": key, "name": tc.valueType, "value": tc.raw, "valueType": tc.valueType, "public": true,
		})
		expectCreated(t, res)
	}
	res = admin.do(t, "GET", "/api/v1/configs/public", nil)
	expect(t, res, http.StatusOK, "OK")
	typed := decodeData[struct {
		List []struct {
			ValueType string `json:"valueType"`
			Value     any    `json:"value"`
		} `json:"list"`
	}](t, res).List
	seen := map[string]any{}
	for _, item := range typed {
		seen[item.ValueType] = item.Value
	}
	if number, ok := seen["int"].(float64); !ok || number != 60 {
		t.Fatalf("public int value = %#v, want 60", seen["int"])
	}
	if flag, ok := seen["bool"].(bool); !ok || !flag {
		t.Fatalf("public bool value = %#v, want true", seen["bool"])
	}
	object, ok := seen["json"].(map[string]any)
	if !ok || object["enabled"] != true {
		t.Fatalf("public json value = %#v", seen["json"])
	}

	var builtinID int64
	res = admin.do(t, "GET", "/api/v1/configs?keyword=audit.retentionDays", nil)
	expect(t, res, http.StatusOK, "OK")
	list := decodeData[struct {
		List []struct {
			Id      int64 `json:"id"`
			Builtin bool  `json:"builtin"`
		} `json:"list"`
	}](t, res)
	if len(list.List) != 1 || !list.List[0].Builtin {
		t.Fatalf("builtin retention config = %+v", list.List)
	}
	builtinID = list.List[0].Id

	res = admin.do(t, "DELETE", fmt.Sprintf("/api/v1/configs/%d", builtinID), nil)
	expect(t, res, http.StatusConflict, "RBAC_CONFIG_BUILTIN")
	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/configs/%d", builtinID), map[string]any{
		"name": "审计日志保留天数", "value": "90", "group": "system",
	})
	expect(t, res, http.StatusOK, "OK")
	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/configs/%d", builtinID), map[string]any{
		"name": "审计日志保留天数", "value": "180", "group": "system",
	})
	expect(t, res, http.StatusOK, "OK")

	if got := dbCount(t, "SELECT COUNT(*) FROM sys_audit_log WHERE action = ?", "config.update"); got == 0 {
		t.Fatal("config update was not audited")
	}
}

type rankView struct {
	Id     int64  `json:"id"`
	Code   string `json:"code"`
	Name   string `json:"name"`
	Status int    `json:"status"`
}

func TestRankPostAndUserAssignment(t *testing.T) {
	admin := adminSession(t)
	rankCode := uniqueCode("rank")
	res := admin.do(t, "POST", "/api/v1/ranks", map[string]any{
		"code": rankCode, "name": "测试职级", "sort": 1, "status": 1,
	})
	expectCreated(t, res)
	rankID := decodeData[struct {
		Id int64 `json:"id"`
	}](t, res).Id

	disabledRankCode := uniqueCode("rank_disabled")
	res = admin.do(t, "POST", "/api/v1/ranks", map[string]any{
		"code": disabledRankCode, "name": "停用职级", "sort": 2, "status": 0,
	})
	expectCreated(t, res)
	disabledRankID := decodeData[struct {
		Id int64 `json:"id"`
	}](t, res).Id

	postCode := uniqueCode("post")
	res = admin.do(t, "POST", "/api/v1/posts", map[string]any{
		"code": postCode, "name": "测试岗位", "sort": 1, "status": 1,
	})
	expectCreated(t, res)
	postID := decodeData[struct {
		Id int64 `json:"id"`
	}](t, res).Id

	res = admin.do(t, "POST", "/api/v1/posts", map[string]any{
		"code": postCode + "_2", "name": "测试岗位2", "sort": 2, "status": 1,
	})
	expectCreated(t, res)
	post2ID := decodeData[struct {
		Id int64 `json:"id"`
	}](t, res).Id

	username := uniqueUsername("rank_post")
	res = admin.do(t, "POST", "/api/v1/users", map[string]any{
		"username": username, "password": testUserPassword,
		"rankId": rankID, "postIds": []int64{postID, post2ID, postID},
	})
	expectCreated(t, res)
	userID := decodeData[struct {
		Id int64 `json:"id"`
	}](t, res).Id

	res = admin.do(t, "GET", fmt.Sprintf("/api/v1/users/%d", userID), nil)
	expect(t, res, http.StatusOK, "OK")
	user := decodeData[struct {
		User struct {
			RankID   int64   `json:"rankId"`
			RankName string  `json:"rankName"`
			PostIDs  []int64 `json:"postIds"`
			Posts    []struct {
				Id   int64  `json:"id"`
				Name string `json:"name"`
			} `json:"posts"`
		} `json:"user"`
	}](t, res).User
	if user.RankID != rankID || user.RankName != "测试职级" {
		t.Fatalf("user rank = %d/%q, want %d/测试职级", user.RankID, user.RankName, rankID)
	}
	if len(user.PostIDs) != 2 || len(user.Posts) != 2 {
		t.Fatalf("user posts = %v / %v, want two unique posts", user.PostIDs, user.Posts)
	}

	// Disabled ranks cannot be newly assigned.
	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/users/%d", userID), map[string]any{
		"rankId": disabledRankID,
	})
	expect(t, res, http.StatusUnprocessableEntity, "REQUEST_VALIDATION_FAILED")

	// Disable the current rank, then keep it on the user: allowed.
	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/ranks/%d", rankID), map[string]any{
		"name": "测试职级", "sort": 1, "status": 0,
	})
	expect(t, res, http.StatusOK, "OK")
	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/users/%d", userID), map[string]any{
		"rankId": rankID, "postIds": []int64{postID},
	})
	expect(t, res, http.StatusOK, "OK")

	// Re-sending the current assignments is a no-op: links are not rewritten and
	// no user.posts audit event is recorded.
	postsAudits := dbCount(t, "SELECT COUNT(*) FROM sys_audit_log WHERE action = 'user.posts'")
	res = admin.do(t, "PUT", fmt.Sprintf("/api/v1/users/%d", userID), map[string]any{
		"rankId": rankID, "postIds": []int64{postID},
	})
	expect(t, res, http.StatusOK, "OK")
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_audit_log WHERE action = 'user.posts'"); got != postsAudits {
		t.Fatalf("unchanged assignment recorded an audit event: %d -> %d", postsAudits, got)
	}

	res = admin.do(t, "GET", "/api/v1/ranks/options", nil)
	expect(t, res, http.StatusOK, "OK")
	options := decodeData[struct {
		List []rankView `json:"list"`
	}](t, res).List
	if slices.ContainsFunc(options, func(option rankView) bool { return option.Id == rankID }) {
		t.Fatal("disabled rank is still offered in options")
	}

	res = admin.do(t, "DELETE", fmt.Sprintf("/api/v1/ranks/%d", rankID), nil)
	expect(t, res, http.StatusConflict, "RBAC_RANK_IN_USE")
	res = admin.do(t, "DELETE", fmt.Sprintf("/api/v1/posts/%d", postID), nil)
	expect(t, res, http.StatusConflict, "RBAC_POST_IN_USE")

	// Soft-deleting the user must hard-delete its post assignments in the same
	// transaction, leaving the posts unreferenced and deletable.
	res = admin.do(t, "DELETE", fmt.Sprintf("/api/v1/users/%d", userID), nil)
	expect(t, res, http.StatusOK, "OK")
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_user_post WHERE user_id = ?", userID); got != 0 {
		t.Fatalf("user post rows after user delete = %d, want 0", got)
	}
	res = admin.do(t, "DELETE", fmt.Sprintf("/api/v1/ranks/%d", rankID), nil)
	expect(t, res, http.StatusOK, "OK")
	res = admin.do(t, "DELETE", fmt.Sprintf("/api/v1/posts/%d", postID), nil)
	expect(t, res, http.StatusOK, "OK")

	if got := dbCount(t, "SELECT COUNT(*) FROM sys_audit_log WHERE action IN ('user.rank', 'user.posts')"); got == 0 {
		t.Fatal("user rank/post assignment was not audited")
	}
}

func TestRegionsAreReadOnlyAndSeeded(t *testing.T) {
	admin := adminSession(t)

	if got := dbCount(t, "SELECT COUNT(*) FROM sys_region"); got != 3347 {
		t.Fatalf("seeded region rows = %d, want 3347", got)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_region WHERE code = '110000' AND level = 1"); got != 1 {
		t.Fatal("province 110000 is missing")
	}

	res := admin.do(t, "GET", "/api/v1/regions", nil)
	expect(t, res, http.StatusOK, "OK")
	provinces := decodeData[struct {
		List []struct {
			Code  string `json:"code"`
			Name  string `json:"name"`
			Level int    `json:"level"`
		} `json:"list"`
	}](t, res).List
	if len(provinces) != 31 {
		t.Fatalf("province count = %d, want 31", len(provinces))
	}
	if provinces[0].Code != "110000" || provinces[0].Name != "北京市" || provinces[0].Level != 1 {
		t.Fatalf("first province = %+v", provinces[0])
	}

	res = admin.do(t, "GET", "/api/v1/regions?parentCode=110000", nil)
	expect(t, res, http.StatusOK, "OK")
	cities := decodeData[struct {
		List []struct {
			Code  string `json:"code"`
			Level int    `json:"level"`
		} `json:"list"`
	}](t, res).List
	if len(cities) == 0 || cities[0].Code != "110100" || cities[0].Level != 2 {
		t.Fatalf("cities under 110000 = %+v", cities)
	}

	res = admin.do(t, "GET", "/api/v1/regions?parentCode=110100", nil)
	expect(t, res, http.StatusOK, "OK")
	districts := decodeData[struct {
		List []struct {
			Code  string `json:"code"`
			Name  string `json:"name"`
			Level int    `json:"level"`
		} `json:"list"`
	}](t, res).List
	if len(districts) == 0 || districts[0].Code != "110101" || districts[0].Name != "东城区" || districts[0].Level != 3 {
		t.Fatalf("districts under 110100 = %+v", districts)
	}

	res = admin.do(t, "GET", "/api/v1/regions/110101", nil)
	expect(t, res, http.StatusOK, "OK")
	region := decodeData[struct {
		Region struct {
			Code       string `json:"code"`
			ParentCode string `json:"parentCode"`
		} `json:"region"`
	}](t, res).Region
	if region.Code != "110101" || region.ParentCode != "110100" {
		t.Fatalf("region = %+v", region)
	}

	res = admin.do(t, "GET", "/api/v1/regions?parentCode=abc", nil)
	expect(t, res, http.StatusOK, "OK")
	empty := decodeData[struct {
		List []struct{} `json:"list"`
	}](t, res).List
	if empty == nil || len(empty) != 0 {
		t.Fatalf("invalid parentCode list = %#v, want empty array", empty)
	}

	res = admin.do(t, "GET", "/api/v1/regions/999999", nil)
	expect(t, res, http.StatusNotFound, "RESOURCE_NOT_FOUND")
	res = admin.do(t, "POST", "/api/v1/regions", map[string]any{"code": "999999"})
	expect(t, res, http.StatusNotFound, "RESOURCE_NOT_FOUND")
}

func TestReferenceDataDefaultDeny(t *testing.T) {
	admin := adminSession(t)
	roleCode := uniqueCode("no_ref")
	createRole(t, admin, roleCode, nil)
	username := uniqueUsername("no_ref")
	userID := createUser(t, username, testUserPassword)
	assignRoles(t, admin, userID, []string{roleCode})
	user := activateUser(t, username, testUserPassword, testUserNewPassword)

	for _, path := range []string{
		"/api/v1/dicts",
		"/api/v1/configs",
		"/api/v1/ranks",
		"/api/v1/posts",
		"/api/v1/regions",
	} {
		res := user.do(t, "GET", path, nil)
		expect(t, res, http.StatusForbidden, "RBAC_PERMISSION_DENIED")
	}
	for _, path := range []string{
		"/api/v1/dicts",
		"/api/v1/configs",
		"/api/v1/ranks",
		"/api/v1/posts",
	} {
		res := user.do(t, "POST", path, map[string]any{
			"code": uniqueCode("nope"), "key": uniqueCode("nope"), "name": "nope",
		})
		expect(t, res, http.StatusForbidden, "RBAC_PERMISSION_DENIED")
	}
	res := user.do(t, "PUT", "/api/v1/dicts/1", map[string]any{"name": "nope"})
	expect(t, res, http.StatusForbidden, "RBAC_PERMISSION_DENIED")
	res = user.do(t, "DELETE", "/api/v1/configs/1", nil)
	expect(t, res, http.StatusForbidden, "RBAC_PERMISSION_DENIED")

	for _, path := range []string{
		"/api/v1/dicts/notice_type",
		"/api/v1/configs/public",
		"/api/v1/ranks/options",
		"/api/v1/posts/options",
	} {
		res = user.do(t, "GET", path, nil)
		expect(t, res, http.StatusOK, "OK")
	}
}

package spec

import (
	"slices"
	"testing"
)

func TestNamingMapsNoticeType(t *testing.T) {
	cases := []struct {
		name string
		got  string
		want string
	}{
		{"module from table", ModuleFromTable("sys_notice_type"), "notice_type"},
		{"go package", GoPackage("notice_type"), "noticetype"},
		{"go name", GoName("notice_type"), "NoticeType"},
		{"kebab", Kebab("notice_type"), "notice-type"},
		{"route", Route("notice_type"), "/notice-types"},
		{"route without underscore", Route("demo"), "/demos"},
		{"menu path", MenuPath("notice_type"), "/system/notice-type"},
		{"menu code", MenuCode("notice_type"), "menu:system:notice_type"},
		{"component", Component("notice_type"), "system/notice-type/index"},
		{"json name", JSONName("created_at"), "createdAt"},
		{"json name single word", JSONName("name"), "name"},
		{"client name", ClientName("notice_type"), "noticeTypeApi"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.got != tc.want {
				t.Fatalf("got %q, want %q", tc.got, tc.want)
			}
		})
	}
}

func TestPermissionCodes(t *testing.T) {
	got := PermissionCodes("notice_type")
	want := []string{
		"notice_type:list",
		"notice_type:create",
		"notice_type:update",
		"notice_type:delete",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("codes = %v, want %v", got, want)
	}
}

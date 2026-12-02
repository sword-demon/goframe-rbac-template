//go:build integration

package integration_test

import (
	"context"
	"testing"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/container"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/reqctx"
)

// TestAllowsDeptMatchesResolvedScope checks the guard generated v2 modules run
// before writing dept_id: a create may only target a department the actor's
// resolved data scope covers.
func TestAllowsDeptMatchesResolvedScope(t *testing.T) {
	f := newDataScopeFixture(t)
	allows := func(actor string, deptID int64) bool {
		t.Helper()
		s := f.actors[actor]
		ctx := reqctx.WithUser(context.Background(), &reqctx.User{ID: s.userID(), Username: s.login.User.Username})
		allowed, err := container.Scope.AllowsDept(ctx, deptID)
		if err != nil {
			t.Fatalf("AllowsDept(%s, %d): %v", actor, deptID, err)
		}
		return allowed
	}

	cases := []struct {
		name   string
		actor  string
		dept   string
		expect bool
	}{
		{"all covers own department", "all", "a", true},
		{"all covers unrelated department", "all", "b_child", true},
		{"dept covers own department", "dept", "a", true},
		{"dept rejects sibling department", "dept", "b", false},
		{"dept rejects child department", "dept", "a_child", false},
		{"dept_and_children covers descendant", "children", "a_grandchild", true},
		{"dept_and_children rejects other branch", "children", "b_child", false},
		{"custom covers granted department", "custom", "b", true},
		{"custom rejects department outside grant", "custom", "a", false},
		{"self covers no department", "self", "a", false},
		{"actor without departments covers none", "no_dept", "a", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := allows(tc.actor, f.depts[tc.dept]); got != tc.expect {
				t.Fatalf("actor %s on department %s = %v, want %v", tc.actor, tc.dept, got, tc.expect)
			}
		})
	}

	t.Run("unknown department is rejected", func(t *testing.T) {
		if allows("all", 0) {
			t.Fatal("dept 0 must not be allowed")
		}
	})

	t.Run("missing identity is rejected", func(t *testing.T) {
		if _, err := container.Scope.AllowsDept(context.Background(), f.depts["a"]); err == nil {
			t.Fatal("AllowsDept without an authenticated user must fail")
		}
	})
}

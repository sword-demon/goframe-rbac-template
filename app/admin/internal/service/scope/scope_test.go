package scope

import (
	"slices"
	"testing"
)

func TestDirectDeptCondition(t *testing.T) {
	descriptor := resourceScope{
		table:            "sys_notice_type",
		selfColumn:       "created_by",
		directDeptColumn: "dept_id",
	}
	condition, args := directDeptCondition(descriptor, &Scope{UserID: 7, DeptIDs: []int64{1, 2}}, "?,?")
	if want := "sys_notice_type.dept_id IN (?,?)"; condition != want {
		t.Fatalf("condition = %q, want %q", condition, want)
	}
	if len(args) != 0 {
		t.Fatalf("args = %v, want none without a self grant", args)
	}

	condition, args = directDeptCondition(descriptor, &Scope{UserID: 7, DeptIDs: []int64{2}, IncludeSelf: true}, "?")
	if want := "(sys_notice_type.created_by = ? OR sys_notice_type.dept_id IN (?))"; condition != want {
		t.Fatalf("condition = %q, want %q", condition, want)
	}
	if len(args) != 1 || args[0] != int64(7) {
		t.Fatalf("args = %v, want [7]", args)
	}
}

func TestDirectDeptConditionWithoutSelfColumn(t *testing.T) {
	descriptor := resourceScope{table: "sys_notice_type", directDeptColumn: "dept_id"}
	condition, args := directDeptCondition(descriptor, &Scope{UserID: 7, DeptIDs: []int64{2}, IncludeSelf: true}, "?")
	if want := "sys_notice_type.dept_id IN (?)"; condition != want {
		t.Fatalf("condition = %q, want %q", condition, want)
	}
	if len(args) != 0 {
		t.Fatalf("args = %v, want none without a self column", args)
	}
}

func TestScopeAllows(t *testing.T) {
	cases := []struct {
		name     string
		resolved *Scope
		deptID   int64
		want     bool
	}{
		{"all covers any department", &Scope{Type: TypeAll}, 9, true},
		{"department in set", &Scope{Type: TypeDept, DeptIDs: []int64{1, 2}}, 2, true},
		{"department outside set", &Scope{Type: TypeDept, DeptIDs: []int64{1, 2}}, 3, false},
		{"self scope covers no department", &Scope{Type: TypeSelf, IncludeSelf: true}, 1, false},
		{"empty department scope denies", &Scope{Type: TypeDept}, 1, false},
		{"nil scope denies", nil, 1, false},
		{"non-positive department denies", &Scope{Type: TypeAll}, 0, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ScopeAllows(tc.resolved, tc.deptID); got != tc.want {
				t.Fatalf("ScopeAllows(%+v, %d) = %v, want %v", tc.resolved, tc.deptID, got, tc.want)
			}
		})
	}
}

func TestUnionRoleGrantsUnionsDepartments(t *testing.T) {
	got := unionRoleGrants(42,
		[]roleGrant{
			{DeptIDs: []int64{2, 1}},
			{DeptIDs: []int64{2, 3}},
		},
	)

	if got.Type != TypeDept {
		t.Fatalf("type = %q, want %q", got.Type, TypeDept)
	}
	if got.UserID != 42 {
		t.Fatalf("user id = %d, want 42", got.UserID)
	}
	if want := []int64{1, 2, 3}; !slices.Equal(got.DeptIDs, want) {
		t.Fatalf("dept ids = %v, want %v (sorted and deduplicated)", got.DeptIDs, want)
	}
}

func TestUnionRoleGrantsDeduplicatesDepartmentIDs(t *testing.T) {
	got := unionRoleGrants(1, []roleGrant{{DeptIDs: []int64{3, 1, 3}}})

	if want := []int64{1, 3}; !slices.Equal(got.DeptIDs, want) {
		t.Fatalf("dept ids = %v, want %v", got.DeptIDs, want)
	}
}

func TestUnionRoleGrantsSelfUnionKeepsDeptRows(t *testing.T) {
	got := unionRoleGrants(7,
		[]roleGrant{
			{Self: true},
			{DeptIDs: []int64{7}},
		},
	)

	if got.Type != TypeDept {
		t.Fatalf("type = %q, want %q", got.Type, TypeDept)
	}
	if !got.IncludeSelf {
		t.Fatal("self scope should be unioned with department scope")
	}
	if !slices.Equal(got.DeptIDs, []int64{7}) {
		t.Fatalf("dept ids = %v, want [7]", got.DeptIDs)
	}
}

func TestUnionRoleGrantsWithoutAnyGrantIsEmpty(t *testing.T) {
	got := unionRoleGrants(9, nil)

	if got.Type != TypeDept {
		t.Fatalf("type = %q, want %q (deny by default)", got.Type, TypeDept)
	}
	if len(got.DeptIDs) != 0 || got.IncludeSelf {
		t.Fatalf("empty scope = %+v, want no rows visible", got)
	}
}

func TestUnionRoleGrantsDepartmentGrantWithoutDeptsDeniesRows(t *testing.T) {
	got := unionRoleGrants(9, []roleGrant{{}})

	if got.Type != TypeDept {
		t.Fatalf("type = %q, want %q", got.Type, TypeDept)
	}
	if len(got.DeptIDs) != 0 || got.IncludeSelf {
		t.Fatalf("scope = %+v, want empty department scope", got)
	}
}

func TestUnionRoleGrantsSelfOnlyKeepsSelfMode(t *testing.T) {
	for name, grants := range map[string][]roleGrant{
		"self grant":        {{Self: true}},
		"self plus no dept": {{Self: true}, {}},
	} {
		t.Run(name, func(t *testing.T) {
			got := unionRoleGrants(11, grants)

			if got.Type != TypeSelf {
				t.Fatalf("type = %q, want %q", got.Type, TypeSelf)
			}
			if !got.IncludeSelf {
				t.Fatal("self scope should mark IncludeSelf")
			}
			if len(got.DeptIDs) != 0 {
				t.Fatalf("dept ids = %v, want empty", got.DeptIDs)
			}
		})
	}
}

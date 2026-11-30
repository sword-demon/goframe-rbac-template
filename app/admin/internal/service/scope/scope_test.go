package scope

import (
	"slices"
	"testing"
)

func TestMergeRoleScopesUnionsDepartments(t *testing.T) {
	got := mergeRoleScopes(
		[]roleScopeInput{
			{Type: TypeDept, DeptIDs: []int64{1, 2}},
			{Type: TypeCustomDepts, DeptIDs: []int64{2, 3}},
		},
	)

	if got.Type != TypeDept {
		t.Fatalf("type = %q, want %q", got.Type, TypeDept)
	}
	want := []int64{1, 2, 3}
	slices.Sort(got.DeptIDs)
	if !slices.Equal(got.DeptIDs, want) {
		t.Fatalf("dept ids = %v, want %v", got.DeptIDs, want)
	}
}

func TestMergeRoleScopesAllWinsOverEverything(t *testing.T) {
	got := mergeRoleScopes(
		[]roleScopeInput{
			{Type: TypeSelf},
			{Type: TypeAll},
			{Type: TypeDept, DeptIDs: []int64{1}},
		},
	)

	if got.Type != TypeAll {
		t.Fatalf("type = %q, want %q", got.Type, TypeAll)
	}
	if len(got.DeptIDs) != 0 {
		t.Fatalf("dept ids = %v, want empty for ALL", got.DeptIDs)
	}
}

func TestMergeRoleScopesSelfUnionKeepsDeptRows(t *testing.T) {
	got := mergeRoleScopes(
		[]roleScopeInput{
			{Type: TypeSelf},
			{Type: TypeDept, DeptIDs: []int64{7}},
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

func TestMergeRoleScopesWithoutAnyGrantIsEmpty(t *testing.T) {
	got := mergeRoleScopes(nil)

	if got.Type != TypeDept {
		t.Fatalf("type = %q, want %q (deny by default)", got.Type, TypeDept)
	}
	if len(got.DeptIDs) != 0 || got.IncludeSelf {
		t.Fatalf("empty scope = %+v, want no rows visible", got)
	}
}

func TestMergeRoleScopesDeptAndChildrenUsesGivenDepts(t *testing.T) {
	got := mergeRoleScopes(
		[]roleScopeInput{{Type: TypeDeptAndChildren, DeptIDs: []int64{1, 4, 9}}},
	)

	if got.Type != TypeDept {
		t.Fatalf("type = %q, want %q", got.Type, TypeDept)
	}
	want := []int64{1, 4, 9}
	slices.Sort(got.DeptIDs)
	if !slices.Equal(got.DeptIDs, want) {
		t.Fatalf("dept ids = %v, want %v", got.DeptIDs, want)
	}
}

package aggregate

import (
	"strings"
	"testing"
)

// TestPlanDiffsByID pins the change set a save produces: ids present in both
// sides update, ids absent from the request delete, and rows without an id
// insert. The database is not involved, so the shape of the diff is asserted
// directly.
func TestPlanDiffsByID(t *testing.T) {
	stored := map[int64]struct{}{11: {}, 12: {}, 13: {}}
	rows := []Row{
		{ID: 12, Data: "update 12"},
		{Data: "insert"},
		{ID: 11, Data: "update 11"},
	}

	changes, err := plan("sys_child", stored, rows)
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	if got, want := len(changes.inserts), 1; got != want {
		t.Fatalf("inserts = %d, want %d", got, want)
	}
	if got, want := len(changes.updates), 2; got != want {
		t.Fatalf("updates = %d, want %d", got, want)
	}
	if len(changes.deletes) != 1 || changes.deletes[0] != 13 {
		t.Fatalf("deletes = %v, want [13]", changes.deletes)
	}
}

func TestPlanEmptyRequestDeletesEveryStoredRow(t *testing.T) {
	changes, err := plan("sys_child", map[int64]struct{}{2: {}, 1: {}}, nil)
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	if len(changes.inserts) != 0 || len(changes.updates) != 0 {
		t.Fatalf("change set = %+v, want only deletes", changes)
	}
	if len(changes.deletes) != 2 || changes.deletes[0] != 1 || changes.deletes[1] != 2 {
		t.Fatalf("deletes = %v, want sorted [1 2]", changes.deletes)
	}
}

func TestPlanRejectsForeignRowID(t *testing.T) {
	_, err := plan("sys_child", map[int64]struct{}{1: {}}, []Row{{ID: 9}})
	if err == nil || !strings.Contains(err.Error(), "不属于当前主表") {
		t.Fatalf("err = %v, want a foreign-row rejection", err)
	}
}

func TestPlanRejectsDuplicateRowID(t *testing.T) {
	_, err := plan("sys_child", map[int64]struct{}{1: {}}, []Row{{ID: 1}, {ID: 1}})
	if err == nil || !strings.Contains(err.Error(), "重复") {
		t.Fatalf("err = %v, want a duplicate-row rejection", err)
	}
}

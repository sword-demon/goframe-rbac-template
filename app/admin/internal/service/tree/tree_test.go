package tree

import (
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
)

type testNode struct {
	ID       int64
	ParentID int64
	Children []testNode
}

func buildTestNodes(rows []testNode) []testNode {
	return Build(rows,
		func(node testNode) int64 { return node.ID },
		func(node testNode) int64 { return node.ParentID },
		func(node *testNode, children []testNode) { node.Children = children },
	)
}

func TestBuildNestsChildrenAndPromotesOrphans(t *testing.T) {
	rows := []testNode{
		{ID: 1, ParentID: 0},
		{ID: 2, ParentID: 1},
		{ID: 3, ParentID: 2},
		{ID: 4, ParentID: 99}, // parent filtered out by data scope
	}
	roots := buildTestNodes(rows)
	if len(roots) != 2 || roots[0].ID != 1 || roots[1].ID != 4 {
		t.Fatalf("roots = %+v, want 1 and promoted orphan 4", roots)
	}
	if len(roots[0].Children) != 1 || roots[0].Children[0].ID != 2 {
		t.Fatalf("children of 1 = %+v, want 2", roots[0].Children)
	}
	if len(roots[0].Children[0].Children) != 1 || roots[0].Children[0].Children[0].ID != 3 {
		t.Fatalf("children of 2 = %+v, want 3", roots[0].Children[0].Children)
	}
	if len(roots[1].Children) != 0 {
		t.Fatalf("orphan 4 children = %+v, want none", roots[1].Children)
	}
}

func TestBuildKeepsInputOrderAndDropsCycles(t *testing.T) {
	rows := []testNode{
		{ID: 10, ParentID: 0},
		{ID: 11, ParentID: 10},
		{ID: 12, ParentID: 0},
		{ID: 20, ParentID: 21}, // a cycle that has no root is unreachable
		{ID: 21, ParentID: 20},
		{ID: 22, ParentID: 22}, // a self-parent is not a root either
	}
	roots := buildTestNodes(rows)
	if len(roots) != 2 || roots[0].ID != 10 || roots[1].ID != 12 {
		t.Fatalf("roots = %+v, want roots 10 and 12 in input order", roots)
	}
	if len(roots[0].Children) != 1 || roots[0].Children[0].ID != 11 {
		t.Fatalf("children of 10 = %+v, want 11", roots[0].Children)
	}
}

func TestCheckChainAcceptsValidParents(t *testing.T) {
	parents := map[int64]int64{1: 0, 2: 1, 3: 2}
	lookup := func(id int64) (int64, bool, error) {
		parent, ok := parents[id]
		return parent, ok, nil
	}
	for _, tc := range []struct {
		name     string
		id       int64
		parentID int64
	}{
		{"create at root", 0, 0},
		{"create under a leaf", 0, 3},
		{"move under a former sibling branch", 3, 2},
	} {
		if err := CheckChain(tc.id, tc.parentID, lookup); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
	}
}

func TestCheckChainRejectsCyclesAndMissingParents(t *testing.T) {
	parents := map[int64]int64{2: 1, 3: 2}
	lookup := func(id int64) (int64, bool, error) {
		parent, ok := parents[id]
		return parent, ok, nil
	}
	for _, tc := range []struct {
		name     string
		id       int64
		parentID int64
		want     int
	}{
		{"self parent", 4, 4, consts.CodeTreeCycle.Code()},
		{"move under descendant", 1, 3, consts.CodeTreeCycle.Code()},
		{"missing parent", 5, 99, consts.CodeValidationFailed.Code()},
	} {
		err := CheckChain(tc.id, tc.parentID, lookup)
		if err == nil {
			t.Fatalf("%s: expected an error", tc.name)
		}
		if got := gerror.Code(err).Code(); got != tc.want {
			t.Fatalf("%s: code = %d, want %d (%v)", tc.name, got, tc.want, err)
		}
	}
}

func TestCheckChainDetectsStoredLoops(t *testing.T) {
	parents := map[int64]int64{7: 8, 8: 7}
	err := CheckChain(9, 7, func(id int64) (int64, bool, error) {
		parent, ok := parents[id]
		return parent, ok, nil
	})
	if err == nil || gerror.Code(err).Code() != consts.CodeTreeCycle.Code() {
		t.Fatalf("stored loop = %v, want a tree cycle", err)
	}
}

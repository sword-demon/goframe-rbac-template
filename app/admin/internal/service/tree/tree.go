// Package tree owns the runtime semantics of a tree module: ancestor-cycle
// checks on create/update, nested assembly of a filtered flat list with orphan
// promotion, and the has-children delete guard. Generated code only maps its
// own entity fields onto these helpers.
package tree

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
)

// Node is one row in a tree module.
type Node struct {
	ID       int64
	ParentID int64
}

// Lookup returns the parent id of nodeID. found is false when the row does not
// exist, so the caller can reject a dangling parent.
type Lookup func(nodeID int64) (parentID int64, found bool, err error)

// Build assembles a flat slice into roots, preserving the input order. Rows
// whose parent is not in the slice (a root value of 0, or a parent filtered out
// by data scope) become roots themselves. Cycles cannot be reached through the
// roots and are therefore dropped rather than recursed into.
func Build[V any](rows []V, id func(V) int64, parent func(V) int64, setChildren func(*V, []V)) []V {
	index := make(map[int64]int, len(rows))
	for i, row := range rows {
		index[id(row)] = i
	}
	children := make(map[int64][]int, len(rows))
	roots := make([]int, 0, len(rows))
	for i, row := range rows {
		parentID := parent(row)
		if _, ok := index[parentID]; parentID == 0 || !ok {
			roots = append(roots, i)
			continue
		}
		children[parentID] = append(children[parentID], i)
	}

	var assemble func(int) V
	assemble = func(i int) V {
		row := rows[i]
		if kids := children[id(row)]; len(kids) > 0 {
			nested := make([]V, 0, len(kids))
			for _, kid := range kids {
				nested = append(nested, assemble(kid))
			}
			setChildren(&row, nested)
		}
		return row
	}

	result := make([]V, 0, len(roots))
	for _, i := range roots {
		result = append(result, assemble(i))
	}
	return result
}

// CheckParent rejects a missing parent and a move that would form a cycle:
// walking up from parentID must never reach id. id is 0 for a create, where
// only the parent's existence matters.
func CheckParent(ctx context.Context, model *gdb.Model, idColumn, parentColumn string, id, parentID int64) error {
	return CheckChain(id, parentID, func(nodeID int64) (int64, bool, error) {
		value, err := model.Clone().Fields(parentColumn).Where(idColumn, nodeID).Value()
		if err != nil {
			return 0, false, err
		}
		if value.IsNil() {
			return 0, false, nil
		}
		return value.Int64(), true, nil
	})
}

// CheckChain is the pure form of CheckParent: lookup resolves one node's
// parent, and the chain walk rejects cycles without a database.
func CheckChain(id, parentID int64, lookup Lookup) error {
	seen := make(map[int64]struct{})
	for current := parentID; current != 0; {
		if current == id {
			return gerror.NewCode(consts.CodeTreeCycle, "不能把节点挂到自己的子树下")
		}
		if _, loop := seen[current]; loop {
			return gerror.NewCode(consts.CodeTreeCycle, "父节点链存在环")
		}
		seen[current] = struct{}{}
		parent, found, err := lookup(current)
		if err != nil {
			return err
		}
		if !found {
			return gerror.NewCode(consts.CodeValidationFailed, "父节点不存在")
		}
		current = parent
	}
	return nil
}

// HasChildren reports whether any row still points at id, so a delete can be
// refused instead of cascading.
func HasChildren(ctx context.Context, model *gdb.Model, parentColumn string, id int64) (bool, error) {
	count, err := model.Clone().Where(parentColumn, id).Count()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

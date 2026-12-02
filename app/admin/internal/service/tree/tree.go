// Package tree will own the runtime semantics of a tree module: ancestor-cycle
// checks on create/update, nested assembly of a filtered flat list, orphan
// promotion after data-scope filtering, and the has-children delete guard.
//
// Ticket 03 fills in the implementation; this skeleton fixes the package and
// the node shape it operates on.
package tree

// Node is one row in a tree module.
type Node struct {
	ID       int64
	ParentID int64
}

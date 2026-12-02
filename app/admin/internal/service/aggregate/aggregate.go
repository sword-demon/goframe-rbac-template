// Package aggregate will own the runtime semantics of a master-detail module:
// an id-based diff save inside one transaction, cascade delete, and the summary
// audit written once per save. Generated modules call it; the semantics live
// here so every generated aggregate behaves the same and is tested once.
//
// Ticket 02 fills in the implementation; this skeleton fixes the package and
// the shape it operates on.
package aggregate

// Detail is one child table attached to an aggregate module.
type Detail struct {
	Table      string
	ForeignKey string
}

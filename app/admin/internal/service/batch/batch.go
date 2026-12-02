// Package batch will own batch delete and batch update: one transaction per
// request, per-row reuse of the single-row rules, and one summary audit after
// commit.
//
// Ticket 05 fills in the implementation; this skeleton fixes the package and
// the request cap the API promises.
package batch

// MaxRows is the most ids one batch request may carry.
const MaxRows = 500

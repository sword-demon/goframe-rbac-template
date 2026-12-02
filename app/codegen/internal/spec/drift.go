package spec

import (
	"slices"

	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/schema"
)

// Change is one column-level difference between a committed spec and the live
// table. Added is true when the table has a column the spec does not describe;
// false when the spec still describes a column the table dropped. For a child
// table the Column is prefixed with "<table>.".
type Change struct {
	Column string
	Added  bool
}

// Compare reports the columns the spec and the table disagree on. Hidden and
// infrastructure columns are excluded: the generator handles them without a
// spec entry.
func Compare(s Spec, table schema.Table) []Change {
	return compareFields(s.Fields, table, "")
}

func compareFields(fields []Field, table schema.Table, prefix string) []Change {
	present := make(map[string]struct{}, len(table.Columns))
	for _, column := range table.Columns {
		present[column.Name] = struct{}{}
	}
	covered := make(map[string]struct{}, len(fields))
	for _, field := range fields {
		covered[field.Column] = struct{}{}
	}

	var changes []Change
	for _, column := range table.Columns {
		if hiddenColumn(column) || infrastructureColumn(column) {
			continue
		}
		if _, ok := covered[column.Name]; !ok {
			changes = append(changes, Change{Column: prefix + column.Name, Added: true})
		}
	}
	for _, field := range fields {
		if _, ok := present[field.Column]; !ok {
			changes = append(changes, Change{Column: prefix + field.Column})
		}
	}
	return changes
}

// Merge refreshes a single-table spec from the live table.
func Merge(current Spec, table schema.Table, dropRemoved bool) (Spec, []Change) {
	return MergeAll(current, table, nil, dropRemoved)
}

// MergeAll refreshes a spec from the live table, including the child tables of
// a v2 aggregate. Every existing field and every header choice (route, menu,
// permissions, data scope, audit, tree, import/export, batch field) is
// preserved; new columns get derived fields appended in table order. Columns
// the table no longer has stay in the spec unless dropRemoved is set, so
// removing a field is always an explicit decision.
func MergeAll(current Spec, table schema.Table, children map[string]schema.Table, dropRemoved bool) (Spec, []Change) {
	merged := current
	merged.Fields = slices.Clone(current.Fields)
	if len(current.Details) > 0 {
		merged.Details = slices.Clone(current.Details)
		for i := range merged.Details {
			merged.Details[i].Fields = slices.Clone(current.Details[i].Fields)
		}
	}

	autoCovered := map[string]struct{}{}
	if current.Tree != nil && current.Tree.ParentColumn != "" {
		autoCovered[current.Tree.ParentColumn] = struct{}{}
	}

	var changes []Change
	merged.Fields = mergeFields(merged.Fields, table, dropRemoved, autoCovered, &changes, "")
	for i := range merged.Details {
		child, ok := children[merged.Details[i].Table]
		if !ok {
			continue
		}
		skip := map[string]struct{}{}
		if merged.Details[i].ForeignKey != "" {
			skip[merged.Details[i].ForeignKey] = struct{}{}
		}
		merged.Details[i].Fields = mergeFields(merged.Details[i].Fields, child, dropRemoved, skip, &changes, merged.Details[i].Table+".")
	}
	return merged, changes
}

func mergeFields(current []Field, table schema.Table, dropRemoved bool, skip map[string]struct{}, changes *[]Change, prefix string) []Field {
	merged := slices.Clone(current)

	covered := make(map[string]struct{}, len(merged))
	for _, field := range merged {
		covered[field.Column] = struct{}{}
	}
	present := make(map[string]struct{}, len(table.Columns))
	for _, column := range table.Columns {
		present[column.Name] = struct{}{}
	}

	for _, column := range table.Columns {
		if hiddenColumn(column) || infrastructureColumn(column) {
			continue
		}
		if _, ok := skip[column.Name]; ok {
			continue
		}
		if _, ok := covered[column.Name]; ok {
			continue
		}
		merged = append(merged, deriveField(column, schema.KindOf(column.DBType)))
		*changes = append(*changes, Change{Column: prefix + column.Name, Added: true})
	}
	for _, field := range current {
		if _, ok := present[field.Column]; !ok {
			*changes = append(*changes, Change{Column: prefix + field.Column})
		}
	}

	if dropRemoved {
		kept := merged[:0]
		for _, field := range merged {
			if _, ok := present[field.Column]; ok {
				kept = append(kept, field)
			}
		}
		merged = kept
	}
	return merged
}

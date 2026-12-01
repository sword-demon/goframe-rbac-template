package spec

import (
	"slices"

	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/schema"
)

// Change is one column-level difference between a committed spec and the live
// table. Added is true when the table has a column the spec does not describe;
// false when the spec still describes a column the table dropped.
type Change struct {
	Column string
	Added  bool
}

// Compare reports the columns the spec and the table disagree on. Hidden and
// infrastructure columns are excluded: the generator handles them without a
// spec entry.
func Compare(s Spec, table schema.Table) []Change {
	present := make(map[string]struct{}, len(table.Columns))
	for _, column := range table.Columns {
		present[column.Name] = struct{}{}
	}
	covered := make(map[string]struct{}, len(s.Fields))
	for _, field := range s.Fields {
		covered[field.Column] = struct{}{}
	}

	var changes []Change
	for _, column := range table.Columns {
		if hiddenColumn(column) || infrastructureColumn(column) {
			continue
		}
		if _, ok := covered[column.Name]; !ok {
			changes = append(changes, Change{Column: column.Name, Added: true})
		}
	}
	for _, field := range s.Fields {
		if _, ok := present[field.Column]; !ok {
			changes = append(changes, Change{Column: field.Column})
		}
	}
	return changes
}

// Merge refreshes a spec from the live table. Every existing field and every
// header choice (route, menu, permissions, data scope, audit) is preserved;
// new columns get derived fields appended in table order. Columns the table no
// longer has stay in the spec unless dropRemoved is set, so removing a field is
// always an explicit decision.
func Merge(current Spec, table schema.Table, dropRemoved bool) (Spec, []Change) {
	merged := current
	merged.Fields = slices.Clone(current.Fields)

	covered := make(map[string]struct{}, len(merged.Fields))
	for _, field := range merged.Fields {
		covered[field.Column] = struct{}{}
	}
	present := make(map[string]struct{}, len(table.Columns))
	for _, column := range table.Columns {
		present[column.Name] = struct{}{}
	}

	var changes []Change
	for _, column := range table.Columns {
		if hiddenColumn(column) || infrastructureColumn(column) {
			continue
		}
		if _, ok := covered[column.Name]; ok {
			continue
		}
		merged.Fields = append(merged.Fields, deriveField(column, schema.KindOf(column.DBType)))
		changes = append(changes, Change{Column: column.Name, Added: true})
	}
	for _, field := range current.Fields {
		if _, ok := present[field.Column]; !ok {
			changes = append(changes, Change{Column: field.Column})
		}
	}

	if dropRemoved {
		kept := merged.Fields[:0]
		for _, field := range merged.Fields {
			if _, ok := present[field.Column]; ok {
				kept = append(kept, field)
			}
		}
		merged.Fields = kept
	}
	return merged, changes
}

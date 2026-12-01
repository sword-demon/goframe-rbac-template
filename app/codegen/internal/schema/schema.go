// Package schema is the database-independent shape the generator works from.
// Both the MySQL and PostgreSQL introspectors produce it, so templates and
// spec derivation stay dialect neutral.
package schema

import "strings"

// Kind is the portable type family of a column.
type Kind int

const (
	KindUnknown Kind = iota
	KindString
	KindInt
	KindInt64
	KindFloat
	KindBool
	KindTime
)

// KindOf maps a dialect's type spelling to a portable family. Unknown types
// are reported rather than guessed at.
func KindOf(dbType string) Kind {
	switch strings.ToLower(strings.TrimSpace(dbType)) {
	case "bigint", "bigserial", "int8":
		return KindInt64
	case "int", "integer", "smallint", "tinyint", "mediumint", "serial", "smallserial", "int2", "int4":
		return KindInt
	case "varchar", "character varying", "char", "character", "bpchar", "text", "mediumtext", "longtext", "tinytext", "citext", "uuid", "json", "jsonb":
		return KindString
	case "datetime", "timestamp", "timestamptz", "date", "time", "timestamp without time zone", "timestamp with time zone":
		return KindTime
	case "decimal", "numeric", "double", "double precision", "float", "real", "money":
		return KindFloat
	case "boolean", "bool":
		return KindBool
	default:
		return KindUnknown
	}
}

// Column is one physical column as the generator needs it.
type Column struct {
	Name          string
	DBType        string
	Nullable      bool
	Length        int
	Comment       string
	Primary       bool
	AutoIncrement bool
	HasDefault    bool
	Default       string
}

// Table is one existing table. The generator never creates or alters it.
type Table struct {
	Name    string
	Comment string
	Columns []Column
}

// Column returns the named column.
func (t Table) Column(name string) (Column, bool) {
	for _, column := range t.Columns {
		if column.Name == name {
			return column, true
		}
	}
	return Column{}, false
}

// PrimaryKey returns the single primary-key column. Table definitions with a
// composite key are outside the generator's single-table scope.
func (t Table) PrimaryKey() (Column, bool) {
	for _, column := range t.Columns {
		if column.Primary {
			return column, true
		}
	}
	return Column{}, false
}

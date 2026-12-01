package introspect

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/schema"
)

// Postgres reads PostgreSQL 17 metadata from pg_catalog. It produces the same
// dialect-neutral shape as MySQL, so spec derivation and templates are shared.
type Postgres struct {
	db *sql.DB
}

// NewPostgres wraps an open connection.
func NewPostgres(db *sql.DB) *Postgres {
	return &Postgres{db: db}
}

// Table reads one table and its columns in attribute order. current_schema()
// is the PostgreSQL equivalent of MySQL's DATABASE(): the search_path picks the
// isolated schema during tests and the application's schema at runtime.
func (p *Postgres) Table(ctx context.Context, name string) (schema.Table, error) {
	var comment sql.NullString
	err := p.db.QueryRowContext(ctx, `
		SELECT obj_description(c.oid, 'pg_class')
		FROM pg_class c
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = current_schema() AND c.relname = $1 AND c.relkind IN ('r', 'p')`, name).Scan(&comment)
	if errors.Is(err, sql.ErrNoRows) {
		return schema.Table{}, fmt.Errorf("表 %s 不存在", name)
	}
	if err != nil {
		return schema.Table{}, err
	}

	rows, err := p.db.QueryContext(ctx, `
		SELECT a.attname,
		       t.typname,
		       a.attnotnull,
		       a.atttypmod,
		       COALESCE(col_description(c.oid, a.attnum), ''),
		       EXISTS (
		           SELECT 1 FROM pg_index i
		           WHERE i.indrelid = c.oid AND i.indisprimary AND a.attnum = ANY (i.indkey)
		       ),
		       a.attidentity IN ('a', 'd')
		           OR COALESCE(pg_get_expr(d.adbin, d.adrelid), '') LIKE 'nextval(%',
		       pg_get_expr(d.adbin, d.adrelid)
		FROM pg_class c
		JOIN pg_namespace n ON n.oid = c.relnamespace
		JOIN pg_attribute a ON a.attrelid = c.oid AND a.attnum > 0 AND NOT a.attisdropped
		JOIN pg_type t ON t.oid = a.atttypid
		LEFT JOIN pg_attrdef d ON d.adrelid = c.oid AND d.adnum = a.attnum
		WHERE n.nspname = current_schema() AND c.relname = $1 AND c.relkind IN ('r', 'p')
		ORDER BY a.attnum`, name)
	if err != nil {
		return schema.Table{}, err
	}
	defer rows.Close()

	table := schema.Table{Name: name, Comment: strings.TrimSpace(comment.String)}
	for rows.Next() {
		var (
			columnName, typeName, columnComment string
			notNull, autoIncrement, primary     bool
			typmod                              int64
			defaultExpr                         sql.NullString
		)
		if err = rows.Scan(&columnName, &typeName, &notNull, &typmod, &columnComment, &primary, &autoIncrement, &defaultExpr); err != nil {
			return schema.Table{}, err
		}
		hasDefault, defaultValue := normalizeDefault(defaultExpr)
		table.Columns = append(table.Columns, canonicalDefault(schema.Column{
			Name:          columnName,
			DBType:        strings.ToLower(typeName),
			Nullable:      !notNull,
			Length:        typeLength(typeName, typmod),
			Comment:       strings.TrimSpace(columnComment),
			Primary:       primary,
			AutoIncrement: autoIncrement,
			HasDefault:    hasDefault,
			Default:       defaultValue,
		}))
	}
	if err = rows.Err(); err != nil {
		return schema.Table{}, err
	}
	if len(table.Columns) == 0 {
		return schema.Table{}, fmt.Errorf("表 %s 没有列", name)
	}
	return table, nil
}

// typeLength turns PostgreSQL's atttypmod into the declared character length.
// Only the character types carry one; everything else reports 0, matching
// MySQL's CHARACTER_MAXIMUM_LENGTH.
func typeLength(typeName string, typmod int64) int {
	switch strings.ToLower(typeName) {
	case "varchar", "bpchar", "char":
		if typmod > 4 {
			return int(typmod - 4)
		}
	}
	return 0
}

// normalizeDefault turns a PostgreSQL column default expression into the plain
// literal MySQL's information_schema reports. Sequence-backed defaults are
// auto-increment rather than a default, and the type cast is dropped.
func normalizeDefault(expr sql.NullString) (bool, string) {
	if !expr.Valid {
		return false, ""
	}
	value := strings.TrimSpace(expr.String)
	if value == "" || strings.HasPrefix(value, "nextval(") {
		return false, ""
	}
	value = stripCast(value)
	if unquoted, ok := unquoteLiteral(value); ok {
		return true, unquoted
	}
	return true, value
}

// stripCast removes a trailing `::type` from an expression, ignoring any `::`
// inside a quoted literal.
func stripCast(expr string) string {
	inQuote := false
	for i := 0; i < len(expr); i++ {
		switch expr[i] {
		case '\'':
			inQuote = !inQuote
		case ':':
			if !inQuote && i+1 < len(expr) && expr[i+1] == ':' {
				return strings.TrimSpace(expr[:i])
			}
		}
	}
	return expr
}

// unquoteLiteral unwraps a SQL string literal, undoing doubled quotes.
func unquoteLiteral(value string) (string, bool) {
	if len(value) < 2 || value[0] != '\'' || value[len(value)-1] != '\'' {
		return "", false
	}
	return strings.ReplaceAll(value[1:len(value)-1], "''", "'"), true
}

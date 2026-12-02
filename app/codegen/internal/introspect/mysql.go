// Package introspect reads an existing table into the dialect-neutral shape
// the generator uses. It never creates or alters schema.
package introspect

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/schema"
)

// Loader reads one table into the dialect-neutral shape.
type Loader interface {
	Table(ctx context.Context, name string) (schema.Table, error)
}

// New returns the introspector for the dialect the DSN selected.
func New(dialect string, db *sql.DB) (Loader, error) {
	switch dialect {
	case "mysql":
		return NewMySQL(db), nil
	case "pgsql":
		return NewPostgres(db), nil
	default:
		return nil, fmt.Errorf("未知方言 %q", dialect)
	}
}

// MySQL reads MySQL 8 metadata from information_schema.
type MySQL struct {
	db *sql.DB
}

// NewMySQL wraps an open connection.
func NewMySQL(db *sql.DB) *MySQL {
	return &MySQL{db: db}
}

// Table reads one table and its columns in ordinal order.
func (m *MySQL) Table(ctx context.Context, name string) (schema.Table, error) {
	var comment sql.NullString
	err := m.db.QueryRowContext(ctx, `
		SELECT TABLE_COMMENT
		FROM information_schema.TABLES
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ?`, name).Scan(&comment)
	if errors.Is(err, sql.ErrNoRows) {
		return schema.Table{}, fmt.Errorf("表 %s 不存在", name)
	}
	if err != nil {
		return schema.Table{}, err
	}

	rows, err := m.db.QueryContext(ctx, `
		SELECT COLUMN_NAME, DATA_TYPE, IS_NULLABLE,
		       COALESCE(CHARACTER_MAXIMUM_LENGTH, 0), COLUMN_COMMENT, COLUMN_KEY, EXTRA, COLUMN_DEFAULT
		FROM information_schema.COLUMNS
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ?
		ORDER BY ORDINAL_POSITION`, name)
	if err != nil {
		return schema.Table{}, err
	}
	defer rows.Close()

	table := schema.Table{Name: name, Comment: strings.TrimSpace(comment.String)}
	for rows.Next() {
		var (
			columnName, dataType, nullable, columnComment, columnKey, extra string
			length                                                          int64
			defaultValue                                                    sql.NullString
		)
		if err = rows.Scan(&columnName, &dataType, &nullable, &length, &columnComment, &columnKey, &extra, &defaultValue); err != nil {
			return schema.Table{}, err
		}
		table.Columns = append(table.Columns, canonicalDefault(schema.Column{
			Name:          columnName,
			DBType:        strings.ToLower(dataType),
			Nullable:      nullable == "YES",
			Length:        int(length),
			Comment:       strings.TrimSpace(columnComment),
			Primary:       columnKey == "PRI",
			AutoIncrement: strings.Contains(strings.ToLower(extra), "auto_increment"),
			HasDefault:    defaultValue.Valid,
			Default:       defaultValue.String,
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

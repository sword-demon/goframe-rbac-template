//go:build integration

package introspect

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/database"
	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/schema"
)

// TestMySQLTableReadsInformationSchema runs against a live MySQL. Ticket 05
// adds PostgreSQL behind the same assertions when the shared suite reaches it.
func TestMySQLTableReadsInformationSchema(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_DSN")
	switch {
	case dsn == "":
		t.Skip("TEST_DATABASE_DSN is not set")
	case strings.HasPrefix(dsn, "pgsql:"), strings.HasPrefix(dsn, "postgres:"):
		t.Skip("the PostgreSQL introspector lands in ticket 05")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := database.OpenMySQL(ctx, dsn)
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	name := fmt.Sprintf("codegen_introspect_%d", time.Now().UnixNano())
	ddl := fmt.Sprintf(`
		CREATE TABLE %s (
			id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY COMMENT '主键',
			name VARCHAR(64) NOT NULL COMMENT '名称',
			status TINYINT NOT NULL DEFAULT 1 COMMENT '状态',
			remark VARCHAR(255) NOT NULL DEFAULT '' COMMENT '备注',
			amount DECIMAL(10,2) NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			deleted_at BIGINT NOT NULL DEFAULT 0
		) COMMENT='反查夹具'`, name)
	if _, err = db.ExecContext(ctx, ddl); err != nil {
		t.Fatalf("create fixture: %v", err)
	}
	t.Cleanup(func() {
		_, _ = db.ExecContext(context.Background(), "DROP TABLE IF EXISTS "+name)
	})

	table, err := NewMySQL(db).Table(ctx, name)
	if err != nil {
		t.Fatalf("introspect: %v", err)
	}
	if table.Comment != "反查夹具" {
		t.Fatalf("comment = %q, want the utf8mb4 table comment", table.Comment)
	}
	if len(table.Columns) != 8 {
		t.Fatalf("columns = %d, want 8", len(table.Columns))
	}

	id, ok := table.Column("id")
	if !ok || !id.Primary || !id.AutoIncrement || id.DBType != "bigint" {
		t.Fatalf("id = %+v, %v", id, ok)
	}
	nameColumn, ok := table.Column("name")
	if !ok || nameColumn.Nullable || nameColumn.HasDefault || nameColumn.Length != 64 || nameColumn.Comment != "名称" {
		t.Fatalf("name = %+v, %v", nameColumn, ok)
	}
	status, ok := table.Column("status")
	if !ok || !status.HasDefault || status.Default != "1" {
		t.Fatalf("status = %+v, %v", status, ok)
	}
	remark, ok := table.Column("remark")
	if !ok || !remark.HasDefault || remark.Default != "" || remark.Comment != "备注" {
		t.Fatalf("remark = %+v, %v", remark, ok)
	}
	if kind := schema.KindOf(remark.DBType); kind != schema.KindString {
		t.Fatalf("remark kind = %v, want string", kind)
	}

	// A missing table is an error rather than an empty table.
	if _, err = NewMySQL(db).Table(ctx, name+"_missing"); err == nil {
		t.Fatal("introspecting a missing table should fail")
	}
}

package dberr

import (
	"fmt"
	"testing"

	"github.com/go-sql-driver/mysql"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/lib/pq"
)

func TestIsDuplicateKey(t *testing.T) {
	duplicate := gerror.Wrap(&mysql.MySQLError{Number: 1062}, "insert")
	if !IsDuplicateKey(duplicate) {
		t.Fatal("wrapped duplicate key error should be detected")
	}
	if IsDuplicateKey(&mysql.MySQLError{Number: 1452}) {
		t.Fatal("foreign-key error should not be treated as duplicate key")
	}
	if IsDuplicateKey(nil) {
		t.Fatal("nil should not be treated as duplicate key")
	}
}

func TestIsDuplicateKeyPostgres(t *testing.T) {
	duplicate := gerror.Wrap(fmt.Errorf("insert: %w", &pq.Error{Code: "23505"}), "create user")
	if !IsDuplicateKey(duplicate) {
		t.Fatal("wrapped PostgreSQL unique violation should be detected")
	}
	if IsDuplicateKey(&pq.Error{Code: "23503"}) {
		t.Fatal("PostgreSQL foreign-key violation should not be treated as duplicate key")
	}
	if IsDuplicateKey(&pq.Error{Code: "23502"}) {
		t.Fatal("PostgreSQL not-null violation should not be treated as duplicate key")
	}
}

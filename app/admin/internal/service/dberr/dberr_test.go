package dberr

import (
	"fmt"
	"testing"

	"github.com/go-sql-driver/mysql"
)

func TestIsDuplicateKey(t *testing.T) {
	duplicate := fmt.Errorf("insert: %w", &mysql.MySQLError{Number: 1062})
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

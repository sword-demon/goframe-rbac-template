package auth

import (
	"testing"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/model/entity"
)

func TestCountInvalidPasswordFailures(t *testing.T) {
	rows := []entity.SysAuditLog{
		{Detail: `{"reason":"invalid password"}`},
		{Detail: `{"reason":"account locked"}`},
		{Detail: `{"reason":"invalid password"}`},
		{Detail: ``},
		{Detail: `not-json`},
		{Detail: `{"reason":"user not found"}`},
	}
	if got := countInvalidPasswordFailures(rows); got != 2 {
		t.Fatalf("countInvalidPasswordFailures = %d, want 2", got)
	}
}

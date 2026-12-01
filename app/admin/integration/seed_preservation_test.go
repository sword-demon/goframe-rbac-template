//go:build integration

package integration_test

import (
	"context"
	"testing"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/boot"
)

// TestSeedDoesNotOverwriteOperatorEdits makes the documented seed promise real:
// re-running boot.Seed fills in missing rows but never rewrites a value an
// operator already edited. The edit is applied with plain SQL so the test
// exercises the seed path rather than the config API, and it is restored
// afterwards so the shared reference data stays untouched for the rest of the
// run. The body is dialect neutral: no dialect specific SQL, only `?`
// placeholders.
func TestSeedDoesNotOverwriteOperatorEdits(t *testing.T) {
	const (
		configKey = "system.name"
		edited    = "OPERATOR-EDITED"
	)
	ctx := context.Background()

	original := dbValue(t, "SELECT config_value FROM sys_config WHERE config_key = ? AND deleted_at = 0", configKey).String()
	if original == "" {
		t.Fatalf("seeded config %s is missing", configKey)
	}
	t.Cleanup(func() {
		if _, err := execSQL("UPDATE sys_config SET config_value = ? WHERE config_key = ?", original, configKey); err != nil {
			t.Errorf("restore %s: %v", configKey, err)
		}
	})

	if _, err := execSQL("UPDATE sys_config SET config_value = ? WHERE config_key = ?", edited, configKey); err != nil {
		t.Fatalf("edit %s: %v", configKey, err)
	}
	if got := dbValue(t, "SELECT config_value FROM sys_config WHERE config_key = ? AND deleted_at = 0", configKey).String(); got != edited {
		t.Fatalf("%s after the SQL edit = %q, want %q", configKey, got, edited)
	}

	// Count the reference tables before the re-seed: other tests legitimately add
	// ranks and posts, so the seed is judged on the delta it causes, not on an
	// absolute count.
	referenceTables := []string{"sys_config", "sys_dict_type", "sys_dict_item", "sys_rank", "sys_post", "sys_region"}
	before := make(map[string]int64, len(referenceTables))
	for _, table := range referenceTables {
		before[table] = dbCount(t, "SELECT COUNT(*) FROM "+table)
	}

	if err := boot.Seed(ctx, seedAdminPassword); err != nil {
		t.Fatalf("re-seed: %v", err)
	}

	if got := dbValue(t, "SELECT config_value FROM sys_config WHERE config_key = ? AND deleted_at = 0", configKey).String(); got != edited {
		t.Fatalf("re-seed overwrote the operator edit: %s = %q, want %q", configKey, got, edited)
	}
	if got := dbCount(t, "SELECT COUNT(*) FROM sys_config WHERE config_key = ?", configKey); got != 1 {
		t.Fatalf("re-seed duplicated %s: rows = %d, want 1", configKey, got)
	}
	// A re-seed must leave the rest of the reference data alone as well.
	for _, table := range referenceTables {
		if after := dbCount(t, "SELECT COUNT(*) FROM "+table); after != before[table] {
			t.Fatalf("re-seed changed %s: rows %d -> %d", table, before[table], after)
		}
	}
}

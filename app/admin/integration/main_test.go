//go:build integration

package integration_test

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	"github.com/gogf/gf/v2/frame/g"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/boot"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/cmd"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/container"
)

const (
	seedAdminUsername = "admin"
	seedAdminPassword = "it-" + "seed-admin-pass"
	adminNewPassword  = "it-" + "changed-admin-pass"
)

// baseURL is the HTTP address of the server bootstrapped for the whole run.
var baseURL string

// testDB is the disposable database or schema this run owns. Helpers that need
// dialect specific SQL read the dialect from it.
var testDB *testDatabase

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) (code int) {
	ctx := context.Background()
	mysql.SetLogger(log.New(io.Discard, "", 0))

	rawDSN := strings.TrimSpace(os.Getenv("TEST_DATABASE_DSN"))
	if rawDSN == "" {
		return fail("TEST_DATABASE_DSN is not set; run `make test-integration` for MySQL or `make test-integration-pg` for PostgreSQL from app/admin")
	}

	db, err := newTestDatabase(rawDSN)
	if err != nil {
		return fail("%v", err)
	}
	testDB = db
	defer db.close()
	if err = db.waitForReady(90 * time.Second); err != nil {
		return fail("%v", err)
	}
	if err = db.createIsolation(ctx); err != nil {
		return fail("%v", err)
	}
	fmt.Fprintf(os.Stderr, "[integration] %s isolation %s\n", db.dialect, db.schema)

	databaseConfigured := false
	defer func() {
		// The application pool must be gone before the isolation is dropped.
		if databaseConfigured {
			_ = g.DB().Close(ctx)
		}
		if err := db.dropIsolation(ctx); err != nil {
			fail("%v", err)
			if code == 0 {
				code = 1
			}
		}
	}()

	if err = db.applyMigrations(ctx); err != nil {
		return fail("migrations: %v", err)
	}

	os.Setenv("DATABASE_DSN", db.appLink())
	os.Setenv("SECURITY_COOKIE_SECURE", "false")
	os.Setenv("ENABLE_SWAGGER", "false")
	if err = boot.ConfigureDatabase(); err != nil {
		return fail("configure database: %v", err)
	}
	databaseConfigured = true
	if err = container.Init(ctx); err != nil {
		return fail("init services: %v", err)
	}
	if err = boot.Seed(ctx, strings.Repeat("x", 73)); err == nil {
		return fail("invalid seed password should fail")
	}
	for _, table := range []string{"sys_dept", "sys_role", "sys_permission", "sys_user", "casbin_rule"} {
		count, countErr := g.DB().Model(table).Count()
		if countErr != nil || count != 0 {
			return fail("seed rollback %s: count=%d err=%v", table, count, countErr)
		}
	}
	if err = boot.Seed(ctx, seedAdminPassword); err != nil {
		return fail("seed: %v", err)
	}
	if err = verifyReferenceSeedCounts(ctx); err != nil {
		return fail("%v", err)
	}
	if err = boot.Seed(ctx, seedAdminPassword); err != nil {
		return fail("seed (idempotency check): %v", err)
	}
	if err = verifyReferenceSeedCounts(ctx); err != nil {
		return fail("seed (idempotency check): %v", err)
	}

	server := cmd.NewServer()
	server.SetAddr("127.0.0.1:0")
	if err = server.Start(); err != nil {
		return fail("start server: %v", err)
	}
	defer func() {
		_ = server.Shutdown()
	}()
	port := server.GetListenedPort()
	if port <= 0 {
		return fail("server did not listen on a port")
	}
	baseURL = fmt.Sprintf("http://127.0.0.1:%d", port)
	fmt.Fprintf(os.Stderr, "[integration] http %s\n", baseURL)

	return m.Run()
}

// fail reports an integration setup error and returns the exit code that marks
// the run as failed.
func fail(format string, args ...any) int {
	fmt.Fprintln(os.Stderr, "[integration] "+fmt.Sprintf(format, args...))
	return 1
}

// verifyReferenceSeedCounts asserts the reference-data seed is idempotent: the
// second run must leave exactly the same row counts as the first.
func verifyReferenceSeedCounts(ctx context.Context) error {
	for table, want := range map[string]int64{
		"sys_dict_type": 1,
		"sys_dict_item": 2,
		"sys_rank":      3,
		"sys_post":      2,
		"sys_region":    3347,
	} {
		count, err := g.DB().Model(table).Count()
		if err != nil {
			return fmt.Errorf("count %s: %w", table, err)
		}
		if int64(count) != want {
			return fmt.Errorf("%s rows = %d, want %d after seed", table, count, want)
		}
	}
	return nil
}

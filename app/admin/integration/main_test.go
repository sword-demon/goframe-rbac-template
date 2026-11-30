//go:build integration

package integration_test

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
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

var baseURL string

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	rawDSN := strings.TrimSpace(os.Getenv("TEST_DATABASE_DSN"))
	if rawDSN == "" {
		fmt.Fprintln(os.Stderr, "[integration] TEST_DATABASE_DSN is not set; run `make test-integration` from app/admin")
		return 1
	}

	ctx := context.Background()
	mysql.SetLogger(log.New(io.Discard, "", 0))
	cfg, err := testDatabaseConfig(rawDSN)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[integration] %v\n", err)
		return 1
	}

	serverCfg := *cfg
	serverCfg.DBName = ""
	adminDB, err := sql.Open("mysql", serverCfg.FormatDSN())
	if err != nil {
		fmt.Fprintf(os.Stderr, "[integration] open mysql: %v\n", err)
		return 1
	}
	defer adminDB.Close()
	if err = waitForMySQL(adminDB, 90*time.Second); err != nil {
		fmt.Fprintf(os.Stderr, "[integration] %v\n", err)
		return 1
	}

	schema := fmt.Sprintf("goframe_rbac_it_%d", time.Now().UnixNano())
	if _, err = adminDB.ExecContext(ctx, "CREATE DATABASE `"+schema+"` CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci"); err != nil {
		fmt.Fprintf(os.Stderr, "[integration] create schema %s: %v\n", schema, err)
		return 1
	}
	defer dropSchema(adminDB, schema)
	fmt.Fprintf(os.Stderr, "[integration] schema %s\n", schema)

	migrationCfg := *cfg
	migrationCfg.DBName = schema
	migrationCfg.MultiStatements = true
	migrationDB, err := sql.Open("mysql", migrationCfg.FormatDSN())
	if err != nil {
		fmt.Fprintf(os.Stderr, "[integration] open migration connection: %v\n", err)
		return 1
	}
	err = applyMigrations(ctx, migrationDB)
	migrationDB.Close()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[integration] migrations: %v\n", err)
		return 1
	}

	appCfg := *cfg
	appCfg.DBName = schema
	os.Setenv("DATABASE_DSN", "mysql:"+appCfg.FormatDSN())
	os.Setenv("SECURITY_COOKIE_SECURE", "false")
	os.Setenv("ENABLE_SWAGGER", "false")
	if err = boot.ConfigureDatabase(); err != nil {
		fmt.Fprintf(os.Stderr, "[integration] configure database: %v\n", err)
		return 1
	}
	defer func() {
		_ = g.DB().Close(context.Background())
	}()
	if err = container.Init(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "[integration] init services: %v\n", err)
		return 1
	}
	if err = boot.Seed(ctx, strings.Repeat("x", 73)); err == nil {
		fmt.Fprintln(os.Stderr, "[integration] invalid seed password should fail")
		return 1
	}
	for _, table := range []string{"sys_dept", "sys_role", "sys_permission", "sys_user", "casbin_rule"} {
		count, countErr := g.DB().Model(table).Count()
		if countErr != nil || count != 0 {
			fmt.Fprintf(os.Stderr, "[integration] seed rollback %s: count=%d err=%v\n", table, count, countErr)
			return 1
		}
	}
	if err = boot.Seed(ctx, seedAdminPassword); err != nil {
		fmt.Fprintf(os.Stderr, "[integration] seed: %v\n", err)
		return 1
	}
	if err = verifyReferenceSeedCounts(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "[integration] %v\n", err)
		return 1
	}
	if err = boot.Seed(ctx, seedAdminPassword); err != nil {
		fmt.Fprintf(os.Stderr, "[integration] seed (idempotency check): %v\n", err)
		return 1
	}
	if err = verifyReferenceSeedCounts(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "[integration] seed (idempotency check): %v\n", err)
		return 1
	}

	server := cmd.NewServer()
	server.SetAddr("127.0.0.1:0")
	if err = server.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "[integration] start server: %v\n", err)
		return 1
	}
	defer func() {
		_ = server.Shutdown()
	}()
	port := server.GetListenedPort()
	if port <= 0 {
		fmt.Fprintf(os.Stderr, "[integration] server did not listen on a port\n")
		return 1
	}
	baseURL = fmt.Sprintf("http://127.0.0.1:%d", port)
	fmt.Fprintf(os.Stderr, "[integration] http %s\n", baseURL)

	return m.Run()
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

func testDatabaseConfig(raw string) (*mysql.Config, error) {
	parsed, err := mysql.ParseDSN(strings.TrimPrefix(raw, "mysql:"))
	if err != nil {
		return nil, fmt.Errorf("parse TEST_DATABASE_DSN: %w", err)
	}
	if parsed.Net == "" || parsed.Addr == "" {
		return nil, fmt.Errorf("TEST_DATABASE_DSN must use tcp(host:port)")
	}
	cfg := mysql.NewConfig()
	cfg.User = parsed.User
	cfg.Passwd = parsed.Passwd
	cfg.Net = parsed.Net
	cfg.Addr = parsed.Addr
	cfg.TLSConfig = parsed.TLSConfig
	cfg.ParseTime = true
	cfg.Loc = time.UTC
	cfg.Timeout = 5 * time.Second
	cfg.Params = map[string]string{"charset": "utf8mb4"}
	return cfg, nil
}

func waitForMySQL(db *sql.DB, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	var lastErr error
	for time.Now().Before(deadline) {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		lastErr = db.PingContext(ctx)
		cancel()
		if lastErr == nil {
			return nil
		}
		time.Sleep(2 * time.Second)
	}
	return fmt.Errorf("mysql not ready after %s: %w", timeout, lastErr)
}

func applyMigrations(ctx context.Context, db *sql.DB) error {
	dir, err := locateMigrations()
	if err != nil {
		return err
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.up.sql"))
	if err != nil {
		return err
	}
	slices.Sort(files)
	if len(files) == 0 {
		return fmt.Errorf("no *.up.sql files in %s", dir)
	}
	for _, file := range files {
		content, readErr := os.ReadFile(file)
		if readErr != nil {
			return readErr
		}
		if _, execErr := db.ExecContext(ctx, string(content)); execErr != nil {
			return fmt.Errorf("apply %s: %w", filepath.Base(file), execErr)
		}
	}
	return nil
}

func locateMigrations() (string, error) {
	var candidates []string
	if wd, err := os.Getwd(); err == nil {
		candidates = append(candidates, filepath.Join(wd, "..", "manifest", "sql", "mysql"))
	}
	if _, file, _, ok := runtime.Caller(0); ok {
		candidates = append(candidates, filepath.Join(filepath.Dir(file), "..", "manifest", "sql", "mysql"))
	}
	for _, dir := range candidates {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return dir, nil
		}
	}
	return "", fmt.Errorf("migrations directory not found (tried %v)", candidates)
}

func dropSchema(db *sql.DB, schema string) {
	if _, err := db.ExecContext(context.Background(), "DROP DATABASE IF EXISTS `"+schema+"`"); err != nil {
		fmt.Fprintf(os.Stderr, "[integration] drop schema %s: %v\n", schema, err)
	}
}

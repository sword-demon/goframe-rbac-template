//go:build integration

package integration_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/gogf/gf/v2/frame/g"
)

// Supported test dialects. The value is the DSN scheme the harness reacts to.
const (
	dialectMySQL    = "mysql"
	dialectPostgres = "pgsql"
)

const (
	// mysqlDatabasePrefix names the random database every MySQL run creates.
	mysqlDatabasePrefix = "goframe_rbac_it_"
	// postgresSchemaPrefix names the random schema every PostgreSQL run creates.
	postgresSchemaPrefix = "it_"
	// postgresPublicSchema is where the citext extension lives. It is part of
	// every search_path the harness sets, so the extension is shared by all
	// runs and never dropped with a throwaway schema.
	postgresPublicSchema = "public"
	// migrationsMySQL and migrationsPostgres are the migration directories
	// under app/admin/manifest/sql, one per dialect.
	migrationsMySQL    = "mysql"
	migrationsPostgres = "postgres"
)

// postgresSchemes is the single source of truth for the scheme spellings that
// select PostgreSQL. It mirrors the application's dialect detection
// (app/admin/internal/boot/dialectOf), so a DSN the application accepts is a
// DSN the harness accepts.
var postgresSchemes = []string{dialectPostgres, "postgres", "postgresql"}

// testDatabase is the disposable database (MySQL) or schema (PostgreSQL) a
// single integration run owns. Everything dialect specific about the harness —
// how isolation is created and dropped, where the migrations live, how the
// application and the assertions connect — is decided here from the
// TEST_DATABASE_DSN scheme, so the test bodies stay dialect neutral.
type testDatabase struct {
	dialect string
	// schema is the isolated database for MySQL and the isolated schema for
	// PostgreSQL; database holds that schema on PostgreSQL.
	schema   string
	database string
	// host, port, user, pass and params describe the PostgreSQL server named by
	// TEST_DATABASE_DSN; mysql carries the parsed MySQL configuration instead.
	host   string
	port   string
	user   string
	pass   string
	params []string
	mysql  *mysql.Config
	// admin is the maintenance connection, opened before the per-run isolation
	// exists.
	admin *sql.DB
	// citextSchema is the schema holding the citext extension; it is part of
	// this run's search_path.
	citextSchema string
}

// postgresLinkPattern mirrors the GoFrame database link that both the
// application and hack/test-integration.sh use:
// pgsql:user:pass@tcp(host:port)/database?sslmode=disable
var postgresLinkPattern = regexp.MustCompile(
	`(?i)^(?:` + strings.Join(postgresSchemes, "|") + `):(.*?):(.*?)@\w+\(([^)]+)\)/([^?]*)(?:\?(.*))?$`,
)

// newTestDatabase selects the dialect from the TEST_DATABASE_DSN scheme and
// opens the maintenance connection used to create and drop the isolation.
func newTestDatabase(raw string) (*testDatabase, error) {
	scheme, _, ok := strings.Cut(raw, ":")
	if !ok || scheme == "" {
		return nil, fmt.Errorf("TEST_DATABASE_DSN must carry a scheme, got %q", raw)
	}
	switch {
	case strings.EqualFold(scheme, dialectMySQL):
		return newMySQLTestDatabase(strings.TrimPrefix(raw, scheme+":"))
	case isPostgresScheme(scheme):
		return newPostgresTestDatabase(raw)
	default:
		return nil, fmt.Errorf("TEST_DATABASE_DSN scheme %q is not supported; use mysql: or pgsql:", scheme)
	}
}

func newMySQLTestDatabase(raw string) (*testDatabase, error) {
	parsed, err := mysql.ParseDSN(raw)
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

	server := *cfg
	server.DBName = ""
	db, err := sql.Open(dialectMySQL, server.FormatDSN())
	if err != nil {
		return nil, fmt.Errorf("open mysql maintenance connection: %w", err)
	}
	return &testDatabase{dialect: dialectMySQL, mysql: cfg, admin: db}, nil
}

func newPostgresTestDatabase(raw string) (*testDatabase, error) {
	db, err := parsePostgresLink(raw)
	if err != nil {
		return nil, err
	}
	db.dialect = dialectPostgres
	if db.admin, err = sql.Open("postgres", db.postgresSource()); err != nil {
		return nil, fmt.Errorf("open postgres maintenance connection: %w", err)
	}
	return db, nil
}

// parsePostgresLink accepts the GoFrame link spelling used by the application
// and by hack/test-integration.sh, plus the postgres:// URL that the migrate
// CLI examples use.
func parsePostgresLink(raw string) (*testDatabase, error) {
	if scheme, _, ok := strings.Cut(raw, "://"); ok && isPostgresScheme(scheme) {
		parsed, err := url.Parse(raw)
		if err != nil {
			return nil, fmt.Errorf("parse TEST_DATABASE_DSN: %w", err)
		}
		db := &testDatabase{
			user:     parsed.User.Username(),
			database: strings.TrimPrefix(parsed.Path, "/"),
		}
		db.pass, _ = parsed.User.Password()
		db.host, db.port = splitHostPort(parsed.Host)
		for key, values := range parsed.Query() {
			for _, value := range values {
				db.params = append(db.params, key+"="+value)
			}
		}
		slices.Sort(db.params)
		if db.database == "" {
			return nil, fmt.Errorf("TEST_DATABASE_DSN must name a database, got %q", raw)
		}
		return db, nil
	}
	match := postgresLinkPattern.FindStringSubmatch(raw)
	if match == nil {
		return nil, fmt.Errorf(
			"TEST_DATABASE_DSN must look like pgsql:user:pass@tcp(host:port)/database?sslmode=disable, got %q", raw,
		)
	}
	db := &testDatabase{
		user:     match[1],
		pass:     match[2],
		database: match[4],
	}
	db.host, db.port = splitHostPort(match[3])
	for _, param := range strings.Split(match[5], "&") {
		if param != "" {
			db.params = append(db.params, param)
		}
	}
	if db.database == "" {
		return nil, fmt.Errorf("TEST_DATABASE_DSN must name a database, got %q", raw)
	}
	if db.host == "" || db.port == "" {
		return nil, fmt.Errorf("TEST_DATABASE_DSN must use tcp(host:port), got %q", raw)
	}
	return db, nil
}

func splitHostPort(address string) (host, port string) {
	if index := strings.LastIndex(address, ":"); index >= 0 {
		return address[:index], address[index+1:]
	}
	return address, ""
}

// isPostgresScheme reports whether scheme selects the PostgreSQL driver. It is
// the only place the set of PostgreSQL spellings is listed.
func isPostgresScheme(scheme string) bool {
	return slices.ContainsFunc(postgresSchemes, func(candidate string) bool {
		return strings.EqualFold(candidate, scheme)
	})
}

// postgresSource renders the lib/pq keyword connection string the harness uses
// for its own connections. extra parameters are appended last so they win over
// the ones carried by TEST_DATABASE_DSN. Values are quoted with pq's own
// escaping rules, so a password holding a quote or a backslash round-trips.
func (db *testDatabase) postgresSource(extra ...string) string {
	params := append([]string{"sslmode=disable"}, db.params...)
	params = append(params, extra...)
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s %s",
		pqQuote(db.host), pqQuote(db.port), pqQuote(db.user), pqQuote(db.pass),
		pqQuote(db.database), strings.Join(params, " "),
	)
}

// pqQuote renders value as a lib/pq quoted string literal: surrounded by single
// quotes, with backslashes and single quotes escaped.
func pqQuote(value string) string {
	escaped := strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(value)
	return "'" + escaped + "'"
}

// searchPath is the PostgreSQL search_path every connection of this run uses.
// It names the throwaway schema first so the migration DDL and the application
// resolve their own tables there, then the schema that owns citext, then public.
// The extension is never dropped with the throwaway schema because it is created
// outside it (see ensureCitext).
func (db *testDatabase) searchPath() string {
	path := []string{db.schema}
	if db.citextSchema != "" {
		path = append(path, db.citextSchema)
	}
	path = append(path, postgresPublicSchema)
	return strings.Join(slices.Compact(slices.Clone(path)), ",")
}

// createIsolation creates the disposable database (MySQL) or schema
// (PostgreSQL) this run owns.
func (db *testDatabase) createIsolation(ctx context.Context) error {
	if db.dialect == dialectMySQL {
		db.schema = fmt.Sprintf("%s%d", mysqlDatabasePrefix, time.Now().UnixNano())
		statement := "CREATE DATABASE `" + db.schema + "` CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci"
		if _, err := db.admin.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("create database %s: %w", db.schema, err)
		}
		return nil
	}
	if err := db.ensureCitext(ctx); err != nil {
		return err
	}
	db.schema = fmt.Sprintf("%s%d", postgresSchemaPrefix, time.Now().UnixNano())
	if _, err := db.admin.ExecContext(ctx, `CREATE SCHEMA "`+db.schema+`"`); err != nil {
		return fmt.Errorf("create schema %s: %w", db.schema, err)
	}
	return nil
}

// ensureCitext makes the citext extension resolvable from this run's
// search_path, and records the schema it lives in.
//
// The extension is database wide, so `CREATE EXTENSION IF NOT EXISTS citext` in
// the first migration is a no-op once any schema of that database owns it — a
// reusable database such as the documented `goframe_rbac` one, where an earlier
// run already installed it in public. Creating it up front, outside the
// throwaway schema, keeps it available to every run and out of reach of
// `DROP SCHEMA … CASCADE`.
func (db *testDatabase) ensureCitext(ctx context.Context) error {
	schema, err := db.citextSchemaName(ctx)
	if err != nil {
		return err
	}
	if schema != "" {
		db.citextSchema = schema
		return nil
	}
	if _, err = db.admin.ExecContext(ctx, `CREATE EXTENSION IF NOT EXISTS citext SCHEMA `+quoteIdentifier(postgresPublicSchema)); err != nil {
		// A concurrent run can win the race between the lookup and the create.
		if schema, lookupErr := db.citextSchemaName(ctx); lookupErr == nil && schema != "" {
			db.citextSchema = schema
			return nil
		}
		return fmt.Errorf("create citext extension: %w", err)
	}
	db.citextSchema = postgresPublicSchema
	return nil
}

// citextSchemaName returns the schema holding citext, or "" when the database
// has not installed the extension yet.
func (db *testDatabase) citextSchemaName(ctx context.Context) (string, error) {
	var schema string
	err := db.admin.QueryRowContext(ctx,
		"SELECT n.nspname FROM pg_extension AS e JOIN pg_namespace AS n ON n.oid = e.extnamespace WHERE e.extname = 'citext'",
	).Scan(&schema)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return "", nil
	case err != nil:
		return "", fmt.Errorf("look up the citext extension: %w", err)
	default:
		return schema, nil
	}
}

// quoteIdentifier double-quotes a PostgreSQL identifier, so a schema name can
// be interpolated into DDL safely.
func quoteIdentifier(identifier string) string {
	return `"` + strings.ReplaceAll(identifier, `"`, `""`) + `"`
}

// appLink is the DATABASE_DSN the application under test boots with. The
// isolation is passed the way the driver accepts it: the database name for
// MySQL, a search_path runtime parameter for PostgreSQL.
func (db *testDatabase) appLink() string {
	if db.dialect == dialectMySQL {
		app := *db.mysql
		app.DBName = db.schema
		return "mysql:" + app.FormatDSN()
	}
	params := append(slices.Clone(db.params), "search_path="+db.searchPath())
	return fmt.Sprintf(
		"pgsql:%s:%s@tcp(%s:%s)/%s?%s",
		db.user, db.pass, db.host, db.port, db.database, strings.Join(params, "&"),
	)
}

// applyMigrations replays every *.up.sql of the dialect's migration directory,
// file by file, against the isolated schema.
func (db *testDatabase) applyMigrations(ctx context.Context) error {
	dir, err := db.migrationsDir()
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
	migrations, err := db.openMigrationConnection()
	if err != nil {
		return err
	}
	defer migrations.Close()
	for _, file := range files {
		content, readErr := os.ReadFile(file)
		if readErr != nil {
			return readErr
		}
		if _, execErr := migrations.ExecContext(ctx, string(content)); execErr != nil {
			return fmt.Errorf("apply %s: %w", filepath.Base(file), execErr)
		}
	}
	return nil
}

// openMigrationConnection runs the migration files whole, so MySQL needs
// MultiStatements and PostgreSQL needs the isolation to be on the connection.
func (db *testDatabase) openMigrationConnection() (*sql.DB, error) {
	if db.dialect == dialectMySQL {
		migration := *db.mysql
		migration.DBName = db.schema
		migration.MultiStatements = true
		connection, err := sql.Open(dialectMySQL, migration.FormatDSN())
		if err != nil {
			return nil, fmt.Errorf("open mysql migration connection: %w", err)
		}
		return connection, nil
	}
	connection, err := sql.Open("postgres", db.postgresSource("search_path="+db.searchPath()))
	if err != nil {
		return nil, fmt.Errorf("open postgres migration connection: %w", err)
	}
	return connection, nil
}

func (db *testDatabase) migrationsDir() (string, error) {
	dialectDir := migrationsMySQL
	if db.dialect == dialectPostgres {
		dialectDir = migrationsPostgres
	}
	var candidates []string
	if wd, err := os.Getwd(); err == nil {
		candidates = append(candidates, filepath.Join(wd, "..", "manifest", "sql", dialectDir))
	}
	if _, file, _, ok := runtime.Caller(0); ok {
		candidates = append(candidates, filepath.Join(filepath.Dir(file), "..", "manifest", "sql", dialectDir))
	}
	for _, dir := range candidates {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return dir, nil
		}
	}
	return "", fmt.Errorf("migrations directory not found (tried %v)", candidates)
}

// dropIsolation removes everything this run created. MySQL drops the throwaway
// database; PostgreSQL drops the throwaway schema and proves it is gone.
func (db *testDatabase) dropIsolation(ctx context.Context) error {
	if db.dialect == dialectMySQL {
		if _, err := db.admin.ExecContext(ctx, "DROP DATABASE IF EXISTS `"+db.schema+"`"); err != nil {
			return fmt.Errorf("drop database %s: %w", db.schema, err)
		}
		return nil
	}
	if _, err := db.admin.ExecContext(ctx, `DROP SCHEMA IF EXISTS `+quoteIdentifier(db.schema)+` CASCADE`); err != nil {
		return fmt.Errorf("drop schema %s: %w", db.schema, err)
	}
	return db.assertNoSchemaResidue(ctx)
}

// assertNoSchemaResidue fails when this run's own schema survived the drop. Only
// the schema this run created is asserted: any other it_* schema may belong to a
// suite running concurrently against the same server, so it is reported as a
// warning instead of failing this run.
func (db *testDatabase) assertNoSchemaResidue(ctx context.Context) error {
	remaining, err := db.postgresSchemas(ctx)
	if err != nil {
		return err
	}
	if slices.Contains(remaining, db.schema) {
		return fmt.Errorf("PostgreSQL still holds this run's schema %s after the drop", db.schema)
	}
	if len(remaining) > 0 {
		fmt.Fprintf(os.Stderr,
			"[integration] warning: other it_* schemas exist (a concurrent or aborted run owns them): %s\n",
			strings.Join(remaining, ", "),
		)
	}
	return nil
}

func (db *testDatabase) postgresSchemas(ctx context.Context) ([]string, error) {
	rows, err := db.admin.QueryContext(ctx,
		"SELECT nspname FROM pg_namespace WHERE starts_with(nspname, $1) ORDER BY nspname",
		postgresSchemaPrefix,
	)
	if err != nil {
		return nil, fmt.Errorf("list postgres schemas: %w", err)
	}
	defer rows.Close()
	var schemas []string
	for rows.Next() {
		var name string
		if err = rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("scan postgres schema: %w", err)
		}
		schemas = append(schemas, name)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("list postgres schemas: %w", err)
	}
	return schemas, nil
}

func (db *testDatabase) close() {
	if db.admin != nil {
		_ = db.admin.Close()
	}
}

// waitForReady waits until the maintenance connection answers, so a container
// still booting does not fail the run.
func (db *testDatabase) waitForReady(timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	var lastErr error
	for time.Now().Before(deadline) {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		lastErr = db.admin.PingContext(ctx)
		cancel()
		if lastErr == nil {
			return nil
		}
		time.Sleep(2 * time.Second)
	}
	return fmt.Errorf("%s not ready after %s: %w", db.dialect, timeout, lastErr)
}

// deletedAtSentinelColumns reports how many deleted_at columns of table satisfy
// the "BIGINT NOT NULL DEFAULT 0" sentinel contract (ADR-0008).
func (db *testDatabase) deletedAtSentinelColumns(t *testing.T, table string) int64 {
	t.Helper()
	if db.dialect == dialectMySQL {
		return dbCount(t, `
			SELECT COUNT(*) FROM information_schema.COLUMNS
			WHERE TABLE_SCHEMA = DATABASE()
			  AND TABLE_NAME = ?
			  AND COLUMN_NAME = 'deleted_at'
			  AND DATA_TYPE = 'bigint'
			  AND IS_NULLABLE = 'NO'
			  AND COLUMN_DEFAULT = '0'`,
			table,
		)
	}
	return dbCount(t, `
		SELECT COUNT(*) FROM information_schema.columns
		WHERE table_schema = current_schema()
		  AND table_name = ?
		  AND column_name = 'deleted_at'
		  AND data_type = 'bigint'
		  AND is_nullable = 'NO'
		  AND column_default = '0'`,
		table,
	)
}

// uniqueIndexOnColumns reports how many unique indexes cover exactly two
// columns, one of them deleted_at and the other column, which is what keeps
// soft-deleted values reusable. Both dialects count the same thing: a wider
// index such as (code, deleted_at, extra) is not counted, because it does not
// enforce uniqueness of (code, deleted_at) alone.
func (db *testDatabase) uniqueIndexOnColumns(t *testing.T, table, column string) int64 {
	t.Helper()
	if db.dialect == dialectMySQL {
		return dbCount(t, `
			SELECT COUNT(*) FROM (
				SELECT INDEX_NAME
				FROM information_schema.STATISTICS
				WHERE TABLE_SCHEMA = DATABASE()
				  AND TABLE_NAME = ?
				  AND NON_UNIQUE = 0
				GROUP BY INDEX_NAME
				HAVING COUNT(*) = 2
				   AND SUM(COLUMN_NAME = 'deleted_at') = 1
				   AND SUM(COLUMN_NAME = ?) = 1
			) AS uk`,
			table, column,
		)
	}
	return dbCount(t, `
		SELECT COUNT(*) FROM (
			SELECT idx.indexrelid
			FROM pg_index AS idx
			JOIN pg_class AS tbl ON tbl.oid = idx.indrelid
			JOIN pg_namespace AS ns ON ns.oid = tbl.relnamespace
			WHERE ns.nspname = current_schema()
			  AND tbl.relname = ?
			  AND idx.indisunique
			  AND idx.indnatts = 2
			  AND EXISTS (
				SELECT 1 FROM unnest(idx.indkey) AS cols(attnum)
				JOIN pg_attribute AS attr ON attr.attrelid = tbl.oid AND attr.attnum = cols.attnum
				WHERE attr.attname = 'deleted_at')
			  AND EXISTS (
				SELECT 1 FROM unnest(idx.indkey) AS cols(attnum)
				JOIN pg_attribute AS attr ON attr.attrelid = tbl.oid AND attr.attnum = cols.attnum
				WHERE attr.attname = ?)
		) AS matched`,
		table, column,
	)
}

// hideTable makes the next query against table fail, and returns a function
// that restores the original name. MySQL and PostgreSQL spell the rename
// differently; the test body only cares that the table disappears.
func (db *testDatabase) hideTable(t *testing.T, table string) func() {
	t.Helper()
	hidden := table + "_unavailable"
	rename := func(from, to string) {
		t.Helper()
		statement := fmt.Sprintf("RENAME TABLE %s TO %s", from, to)
		if db.dialect == dialectPostgres {
			statement = fmt.Sprintf("ALTER TABLE %s RENAME TO %s", from, to)
		}
		if _, err := g.DB().Exec(context.Background(), statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}
	rename(table, hidden)
	return func() { rename(hidden, table) }
}

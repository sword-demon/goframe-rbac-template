package database

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strings"
	"time"

	_ "github.com/lib/pq"
)

// Dialect names the two databases the generator introspects.
const (
	DialectMySQL    = "mysql"
	DialectPostgres = "pgsql"
)

// postgresSchemes mirrors the application's dialect detection
// (app/admin/internal/boot/dialectOf): a DSN the app accepts is a DSN the
// generator accepts.
var postgresSchemes = []string{DialectPostgres, "postgres", "postgresql"}

// DialectOf returns the dialect named by a link's scheme.
func DialectOf(link string) (string, error) {
	scheme, _, ok := strings.Cut(strings.TrimSpace(link), ":")
	if !ok || scheme == "" {
		return "", fmt.Errorf("数据库链接缺少 scheme（mysql: 或 pgsql:）: %s", link)
	}
	switch {
	case strings.EqualFold(scheme, DialectMySQL):
		return DialectMySQL, nil
	case isPostgresScheme(scheme):
		return DialectPostgres, nil
	default:
		return "", fmt.Errorf("不支持的数据库 scheme %q；只支持 mysql: 与 pgsql:", scheme)
	}
}

func isPostgresScheme(scheme string) bool {
	for _, candidate := range postgresSchemes {
		if strings.EqualFold(scheme, candidate) {
			return true
		}
	}
	return false
}

// postgresLinkPattern matches the GoFrame link spelling the application and
// hack/test-integration.sh use: pgsql:user:pass@tcp(host:port)/database?params
var postgresLinkPattern = regexp.MustCompile(
	`(?i)^(?:` + strings.Join(postgresSchemes, "|") + `):(.*?):(.*?)@\w+\(([^)]+)\)/([^?]*)(?:\?(.*))?$`,
)

// PostgresDSN converts a GoFrame link or a postgres:// URL into a lib/pq
// keyword DSN. Both spellings name the same server.
func PostgresDSN(link string) (string, error) {
	value := strings.TrimSpace(link)
	if scheme, _, ok := strings.Cut(value, "://"); ok && isPostgresScheme(scheme) {
		rest := value[len(scheme)+3:]
		at := strings.LastIndex(rest, "@")
		if at < 0 {
			return "", fmt.Errorf("PostgreSQL URL 缺少认证信息: %s", link)
		}
		credentials, address := rest[:at], rest[at+1:]
		hostPort, database, ok := strings.Cut(address, "/")
		if !ok || hostPort == "" || database == "" {
			return "", fmt.Errorf("PostgreSQL URL 缺少主机或库名: %s", link)
		}
		user, password, _ := strings.Cut(credentials, ":")
		host, port, _ := strings.Cut(hostPort, ":")
		return postgresKeywords(user, password, host, port, database, ""), nil
	}
	match := postgresLinkPattern.FindStringSubmatch(value)
	if match == nil {
		return "", fmt.Errorf("PostgreSQL 链接必须形如 pgsql:user:pass@tcp(host:port)/database?sslmode=disable，实际是 %s", link)
	}
	host, port, ok := strings.Cut(match[3], ":")
	if !ok || host == "" || port == "" {
		return "", fmt.Errorf("PostgreSQL 链接必须使用 tcp(host:port): %s", link)
	}
	if match[4] == "" {
		return "", fmt.Errorf("PostgreSQL 链接缺少库名: %s", link)
	}
	return postgresKeywords(match[1], match[2], host, port, match[4], match[5]), nil
}

func postgresKeywords(user, password, host, port, database, params string) string {
	fields := []string{
		"host=" + quoteKeyword(host),
		"port=" + quoteKeyword(port),
		"user=" + quoteKeyword(user),
		"dbname=" + quoteKeyword(database),
	}
	if password != "" {
		fields = append(fields, "password="+quoteKeyword(password))
	}
	for _, param := range strings.Split(params, "&") {
		if param != "" {
			fields = append(fields, param)
		}
	}
	if !strings.Contains(params, "sslmode=") {
		fields = append(fields, "sslmode=disable")
	}
	return strings.Join(fields, " ")
}

// quoteKeyword renders one lib/pq keyword value.
func quoteKeyword(value string) string {
	if value == "" {
		return "''"
	}
	if !strings.ContainsAny(value, " '\\") {
		return value
	}
	replacer := strings.NewReplacer(`\`, `\\`, `'`, `\'`)
	return "'" + replacer.Replace(value) + "'"
}

// Open verifies the link against the database and reports which dialect it
// selected, so the caller picks the matching introspector.
func Open(ctx context.Context, link string) (*sql.DB, string, error) {
	dialect, err := DialectOf(link)
	if err != nil {
		return nil, "", err
	}
	var (
		driver string
		dsn    string
	)
	switch dialect {
	case DialectMySQL:
		dsn, err = MySQLDSN(link)
		if err == nil {
			driver, dsn = DialectMySQL, withCharset(dsn)
		}
	default:
		dsn, err = PostgresDSN(link)
		if err == nil {
			driver = "postgres"
		}
	}
	if err != nil {
		return nil, "", err
	}
	db, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, "", err
	}
	db.SetMaxOpenConns(4)
	db.SetConnMaxLifetime(5 * time.Minute)
	if err = db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, "", fmt.Errorf("连接数据库: %w", err)
	}
	return db, dialect, nil
}

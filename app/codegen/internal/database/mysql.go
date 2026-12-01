// Package database opens the database the generator introspects. It is a
// development-time dependency only; no runtime process imports it.
package database

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

// MySQLDSN converts a GoFrame link (`mysql:user:pass@tcp(host:port)/db`) or a
// migrate-style URL (`mysql://user:pass@host:port/db`) into the driver DSN.
func MySQLDSN(link string) (string, error) {
	value := strings.TrimSpace(link)
	switch {
	case strings.HasPrefix(value, "mysql://"):
		rest := strings.TrimPrefix(value, "mysql://")
		at := strings.LastIndex(rest, "@")
		if at < 0 {
			return "", fmt.Errorf("MySQL URL 缺少认证信息: %s", link)
		}
		credentials, address := rest[:at], rest[at+1:]
		hostPort, database, ok := strings.Cut(address, "/")
		if !ok || hostPort == "" || database == "" {
			return "", fmt.Errorf("MySQL URL 缺少主机或库名: %s", link)
		}
		return credentials + "@tcp(" + hostPort + ")/" + database, nil
	case strings.HasPrefix(value, "mysql:"):
		return strings.TrimPrefix(value, "mysql:"), nil
	case strings.HasPrefix(value, "pgsql:"), strings.HasPrefix(value, "postgres:"), strings.HasPrefix(value, "postgresql:"):
		return "", fmt.Errorf("PostgreSQL 链接不能按 MySQL 解析，请使用 database.Open: %s", link)
	case strings.Contains(value, "@") && strings.Contains(value, "/"):
		return value, nil
	default:
		return "", fmt.Errorf("不支持的 MySQL DSN: %s", link)
	}
}

// withCharset makes comment and label text arrive as UTF-8. The driver's
// default has varied by version; the DSN is the stable place to pin it.
func withCharset(dsn string) string {
	if strings.Contains(dsn, "charset=") {
		return dsn
	}
	if strings.Contains(dsn, "?") {
		return dsn + "&charset=utf8mb4"
	}
	return dsn + "?charset=utf8mb4"
}

// OpenMySQL parses the link and verifies the connection before returning it.
func OpenMySQL(ctx context.Context, link string) (*sql.DB, error) {
	dsn, err := MySQLDSN(link)
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("mysql", withCharset(dsn))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	db.SetConnMaxLifetime(5 * time.Minute)
	if err = db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("连接数据库: %w", err)
	}
	return db, nil
}

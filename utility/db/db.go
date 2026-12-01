// Package db centralises the database decisions every process in this repository
// has to make for itself: which dialect a link points at, how `DATABASE_DSN`
// overrides the YAML configuration, and how PostgreSQL sessions are pinned to
// UTC.
//
// It lives outside `app/` on purpose. Both `app/admin` and `app/job` boot from the
// same rules, and Go's internal package rule would otherwise force the job
// process to keep a copy of the decision that could drift from the admin's.
package db

import (
	"os"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// Dialect identifies the SQL dialect of the configured database. The DSN scheme
// is its only source of truth, so the decision lives here and nowhere else.
type Dialect string

const (
	// MySQL is the default dialect: an empty or unknown scheme means MySQL.
	MySQL Dialect = "mysql"
	// Postgres covers every PostgreSQL spelling a DSN may use. The value is the
	// GoFrame driver name, which is what the migrate CLI's `postgres://` maps to.
	Postgres Dialect = "pgsql"
)

// DialectOf reports the dialect a DSN or link belongs to. Both `DATABASE_DSN`
// and config.yaml links start with the driver scheme; the migrate CLI spelling
// `postgres://` is accepted as well.
func DialectOf(dsn string) Dialect {
	scheme, _, _ := strings.Cut(dsn, ":")
	switch strings.ToLower(scheme) {
	case "pgsql", "postgres", "postgresql":
		return Postgres
	default:
		return MySQL
	}
}

// CurrentDialect reports the dialect of the default database group, so callers
// do not have to inspect configuration themselves.
func CurrentDialect() Dialect {
	config := g.DB().GetConfig()
	if config == nil {
		return MySQL
	}
	if config.Link != "" {
		return DialectOf(config.Link)
	}
	return DialectOf(config.Type)
}

// ConfigureDatabase allows container deployments to override the YAML DSN. An
// unset `DATABASE_DSN` leaves the configured group untouched.
func ConfigureDatabase() error {
	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		return nil
	}
	return gdb.SetConfigGroup("default", gdb.ConfigGroup{{Link: NormalizeDSN(dsn)}})
}

// NormalizeDSN pins PostgreSQL sessions to UTC so TIMESTAMPTZ values are
// rendered consistently regardless of the server default. Other dialects are
// returned unchanged: `mysql:` links carry their own `loc`/`parseTime` options.
func NormalizeDSN(dsn string) string {
	if DialectOf(dsn) != Postgres {
		return dsn
	}
	base, query, hasQuery := splitLinkQuery(dsn)
	if !hasQuery || query == "" {
		return base + "?timezone=UTC"
	}
	params := strings.Split(query, "&")
	found := false
	for i, param := range params {
		key, _, _ := strings.Cut(param, "=")
		if strings.EqualFold(key, "timezone") {
			params[i] = "timezone=UTC"
			found = true
		}
	}
	if !found {
		params = append(params, "timezone=UTC")
	}
	return base + "?" + strings.Join(params, "&")
}

// splitLinkQuery splits a link at the query separator that follows the address
// section, so a '?' inside the password is not mistaken for it.
func splitLinkQuery(link string) (base, query string, hasQuery bool) {
	rest, offset := link, 0
	if i := strings.LastIndexByte(link, ')'); i >= 0 {
		rest, offset = link[i+1:], i+1
	}
	base, query, hasQuery = strings.Cut(rest, "?")
	return link[:offset] + base, query, hasQuery
}

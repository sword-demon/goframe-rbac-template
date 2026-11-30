package boot

import (
	"os"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// dialect identifies the SQL dialect of the configured database. The DSN scheme
// is its only source of truth, so the decision lives here and nowhere else.
type dialect string

const (
	dialectMySQL    dialect = "mysql"
	dialectPostgres dialect = "pgsql"
)

// dialectOf reports the dialect a DSN or link belongs to. Both `DATABASE_DSN`
// and config.yaml links start with the driver scheme; the migrate CLI spelling
// `postgres://` is accepted as well.
func dialectOf(dsn string) dialect {
	scheme, _, _ := strings.Cut(dsn, ":")
	switch strings.ToLower(scheme) {
	case "pgsql", "postgres", "postgresql":
		return dialectPostgres
	default:
		return dialectMySQL
	}
}

// currentDialect reports the dialect of the default database group, so callers
// do not have to inspect configuration themselves.
func currentDialect() dialect {
	config := g.DB().GetConfig()
	if config == nil {
		return dialectMySQL
	}
	if config.Link != "" {
		return dialectOf(config.Link)
	}
	return dialectOf(config.Type)
}

// ConfigureDatabase allows container deployments to override the YAML DSN.
func ConfigureDatabase() error {
	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		return nil
	}
	return gdb.SetConfigGroup("default", gdb.ConfigGroup{{Link: normalizeDSN(dsn)}})
}

// normalizeDSN pins PostgreSQL sessions to UTC so TIMESTAMPTZ values are
// rendered consistently regardless of the server default.
func normalizeDSN(dsn string) string {
	if dialectOf(dsn) != dialectPostgres {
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

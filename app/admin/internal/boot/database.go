package boot

import (
	"github.com/sword-demon/goframe-rbac-template/utility/db"
)

// dialect is the repository-wide dialect decision. The alias keeps the seeding
// code (regions.go) and its DSN handling reading the same way as before the
// bootstrap moved into utility/db, where the job process can share it.
type dialect = db.Dialect

const (
	dialectMySQL    = db.MySQL
	dialectPostgres = db.Postgres
)

// dialectOf reports the dialect a DSN or link belongs to.
func dialectOf(link string) dialect {
	return db.DialectOf(link)
}

// currentDialect reports the dialect of the default database group, so callers
// do not have to inspect configuration themselves.
func currentDialect() dialect {
	return db.CurrentDialect()
}

// ConfigureDatabase allows container deployments to override the YAML DSN.
func ConfigureDatabase() error {
	return db.ConfigureDatabase()
}

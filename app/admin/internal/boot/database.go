package boot

import (
	"os"

	"github.com/gogf/gf/v2/database/gdb"
)

// ConfigureDatabase allows container deployments to override the YAML DSN.
func ConfigureDatabase() error {
	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		return nil
	}
	return gdb.SetConfigGroup("default", gdb.ConfigGroup{{Link: dsn}})
}

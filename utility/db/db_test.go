package db

import "testing"

func TestNormalizeDSNPinsPostgresToUTC(t *testing.T) {
	cases := []struct {
		name string
		dsn  string
		want string
	}{
		{
			name: "postgres without query",
			dsn:  "pgsql:root:root@tcp(127.0.0.1:5432)/goframe_rbac",
			want: "pgsql:root:root@tcp(127.0.0.1:5432)/goframe_rbac?timezone=UTC",
		},
		{
			name: "postgres with sslmode",
			dsn:  "pgsql:root:root@tcp(127.0.0.1:5432)/goframe_rbac?sslmode=disable",
			want: "pgsql:root:root@tcp(127.0.0.1:5432)/goframe_rbac?sslmode=disable&timezone=UTC",
		},
		{
			name: "postgres overrides existing timezone",
			dsn:  "pgsql:root:root@tcp(127.0.0.1:5432)/goframe_rbac?timezone=Asia/Shanghai&sslmode=require",
			want: "pgsql:root:root@tcp(127.0.0.1:5432)/goframe_rbac?timezone=UTC&sslmode=require",
		},
		{
			name: "postgres with trailing question mark",
			dsn:  "pgsql:root:root@tcp(127.0.0.1:5432)/goframe_rbac?",
			want: "pgsql:root:root@tcp(127.0.0.1:5432)/goframe_rbac?timezone=UTC",
		},
		{
			name: "postgres with question mark in password",
			dsn:  "pgsql:root:p?ss@tcp(127.0.0.1:5432)/goframe_rbac?sslmode=disable",
			want: "pgsql:root:p?ss@tcp(127.0.0.1:5432)/goframe_rbac?sslmode=disable&timezone=UTC",
		},
		{
			name: "postgres overrides differently cased timezone",
			dsn:  "pgsql:root:root@tcp(127.0.0.1:5432)/goframe_rbac?Timezone=Asia/Shanghai",
			want: "pgsql:root:root@tcp(127.0.0.1:5432)/goframe_rbac?timezone=UTC",
		},
		{
			name: "mysql unchanged",
			dsn:  "mysql:root:root@tcp(127.0.0.1:3306)/goframe_rbac?loc=UTC&parseTime=true",
			want: "mysql:root:root@tcp(127.0.0.1:3306)/goframe_rbac?loc=UTC&parseTime=true",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := NormalizeDSN(tc.dsn); got != tc.want {
				t.Fatalf("NormalizeDSN(%q) = %q, want %q", tc.dsn, got, tc.want)
			}
		})
	}
}

func TestDialectOf(t *testing.T) {
	cases := []struct {
		name string
		dsn  string
		want Dialect
	}{
		{name: "mysql link", dsn: "mysql:root:root@tcp(127.0.0.1:3306)/goframe_rbac", want: MySQL},
		{name: "pgsql link", dsn: "pgsql:root:root@tcp(127.0.0.1:5432)/goframe_rbac", want: Postgres},
		{name: "pgsql upper case", dsn: "PGSQL:root:root@tcp(127.0.0.1:5432)/goframe_rbac", want: Postgres},
		{name: "migrate cli url", dsn: "postgres://root:root@127.0.0.1:5432/goframe_rbac", want: Postgres},
		{name: "bare driver type", dsn: "pgsql", want: Postgres},
		{name: "unknown defaults to mysql", dsn: "", want: MySQL},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := DialectOf(tc.dsn); got != tc.want {
				t.Fatalf("DialectOf(%q) = %q, want %q", tc.dsn, got, tc.want)
			}
		})
	}
}

// TestConfigureDatabaseIgnoresUnsetDSN keeps the documented fallback: without
// `DATABASE_DSN` the YAML configuration is used as-is, so the call must be a
// no-op rather than an error.
func TestConfigureDatabaseIgnoresUnsetDSN(t *testing.T) {
	t.Setenv("DATABASE_DSN", "")
	if err := ConfigureDatabase(); err != nil {
		t.Fatalf("ConfigureDatabase() with no DATABASE_DSN: %v", err)
	}
}

package boot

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
			if got := normalizeDSN(tc.dsn); got != tc.want {
				t.Fatalf("normalizeDSN(%q) = %q, want %q", tc.dsn, got, tc.want)
			}
		})
	}
}

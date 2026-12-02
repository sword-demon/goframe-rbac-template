package database

import "testing"

func TestMySQLDSN(t *testing.T) {
	cases := []struct {
		name string
		link string
		want string
	}{
		{
			name: "goframe link",
			link: "mysql:root:root@tcp(127.0.0.1:3307)/goframe_rbac?loc=UTC&parseTime=true",
			want: "root:root@tcp(127.0.0.1:3307)/goframe_rbac?loc=UTC&parseTime=true",
		},
		{
			name: "migrate style url",
			link: "mysql://root:root@127.0.0.1:3307/goframe_rbac?parseTime=true",
			want: "root:root@tcp(127.0.0.1:3307)/goframe_rbac?parseTime=true",
		},
		{
			name: "raw driver dsn",
			link: "root:root@tcp(127.0.0.1:3306)/goframe_rbac",
			want: "root:root@tcp(127.0.0.1:3306)/goframe_rbac",
		},
		{
			name: "password containing at sign",
			link: "mysql://root:p@ss@127.0.0.1:3307/goframe_rbac",
			want: "root:p@ss@tcp(127.0.0.1:3307)/goframe_rbac",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := MySQLDSN(tc.link)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("MySQLDSN(%q) = %q, want %q", tc.link, got, tc.want)
			}
		})
	}
}

func TestMySQLDSNRejectsPostgres(t *testing.T) {
	if _, err := MySQLDSN("pgsql:root:root@tcp(127.0.0.1:5432)/db"); err == nil {
		t.Fatal("postgres link should not parse as mysql")
	}
}

func TestWithCharset(t *testing.T) {
	cases := []struct {
		name string
		dsn  string
		want string
	}{
		{"appends to bare dsn", "root:root@tcp(127.0.0.1:3306)/db", "root:root@tcp(127.0.0.1:3306)/db?charset=utf8mb4"},
		{"appends to query", "root:root@tcp(127.0.0.1:3306)/db?parseTime=true", "root:root@tcp(127.0.0.1:3306)/db?parseTime=true&charset=utf8mb4"},
		{"keeps explicit charset", "root:root@tcp(127.0.0.1:3306)/db?charset=utf8", "root:root@tcp(127.0.0.1:3306)/db?charset=utf8"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := withCharset(tc.dsn); got != tc.want {
				t.Fatalf("withCharset(%q) = %q, want %q", tc.dsn, got, tc.want)
			}
		})
	}
}

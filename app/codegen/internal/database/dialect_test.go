package database

import "testing"

func TestDialectOf(t *testing.T) {
	cases := []struct {
		link string
		want string
	}{
		{"mysql:root:root@tcp(127.0.0.1:3306)/db", DialectMySQL},
		{"pgsql:postgres:root@tcp(127.0.0.1:5432)/postgres?sslmode=disable", DialectPostgres},
		{"postgres://postgres:root@127.0.0.1:5432/postgres", DialectPostgres},
		{"postgresql:postgres:root@tcp(127.0.0.1:5432)/postgres", DialectPostgres},
	}
	for _, tc := range cases {
		got, err := DialectOf(tc.link)
		if err != nil {
			t.Fatalf("DialectOf(%q): %v", tc.link, err)
		}
		if got != tc.want {
			t.Fatalf("DialectOf(%q) = %q, want %q", tc.link, got, tc.want)
		}
	}
	if _, err := DialectOf("sqlite:file.db"); err == nil {
		t.Fatal("unknown scheme should fail")
	}
	if _, err := DialectOf("no-scheme"); err == nil {
		t.Fatal("a link without a scheme should fail")
	}
}

func TestPostgresDSN(t *testing.T) {
	cases := []struct {
		name string
		link string
		want string
	}{
		{
			name: "goframe link",
			link: "pgsql:postgres:root@tcp(127.0.0.1:5432)/postgres?sslmode=disable",
			want: "host=127.0.0.1 port=5432 user=postgres dbname=postgres password=root sslmode=disable",
		},
		{
			name: "postgres url",
			link: "postgres://postgres:root@127.0.0.1:5432/goframe_rbac",
			want: "host=127.0.0.1 port=5432 user=postgres dbname=goframe_rbac password=root sslmode=disable",
		},
		{
			name: "password with special characters",
			link: "pgsql:postgres:p'a\\ss@tcp(db:5432)/app?sslmode=require",
			want: `host=db port=5432 user=postgres dbname=app password='p\'a\\ss' sslmode=require`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := PostgresDSN(tc.link)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("PostgresDSN(%q) = %q, want %q", tc.link, got, tc.want)
			}
		})
	}
}

func TestPostgresDSNRejectsBadLinks(t *testing.T) {
	for _, link := range []string{
		"pgsql:postgres:root@127.0.0.1:5432/db",    // missing tcp(...)
		"pgsql:postgres:root@tcp(127.0.0.1)/db",    // missing port
		"pgsql:postgres:root@tcp(127.0.0.1:5432)/", // missing database
	} {
		if _, err := PostgresDSN(link); err == nil {
			t.Fatalf("PostgresDSN(%q) should fail", link)
		}
	}
}

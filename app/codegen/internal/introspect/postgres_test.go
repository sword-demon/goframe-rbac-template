package introspect

import (
	"database/sql"
	"testing"
)

func TestNormalizeDefault(t *testing.T) {
	cases := []struct {
		name  string
		expr  sql.NullString
		has   bool
		value string
	}{
		{"absent", sql.NullString{}, false, ""},
		{"empty", sql.NullString{String: "", Valid: true}, false, ""},
		{"sequence is auto increment", sql.NullString{String: "nextval('sys_demo_id_seq'::regclass)", Valid: true}, false, ""},
		{"integer with cast", sql.NullString{String: "1", Valid: true}, true, "1"},
		{"numeric with cast", sql.NullString{String: "0.00", Valid: true}, true, "0.00"},
		{"string literal", sql.NullString{String: "'abc'::character varying", Valid: true}, true, "abc"},
		{"string with escaped quote", sql.NullString{String: "'it''s'::text", Valid: true}, true, "it's"},
		{"empty string", sql.NullString{String: "''::character varying", Valid: true}, true, ""},
		{"timestamp expression", sql.NullString{String: "CURRENT_TIMESTAMP", Valid: true}, true, "CURRENT_TIMESTAMP"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			has, value := normalizeDefault(tc.expr)
			if has != tc.has || value != tc.value {
				t.Fatalf("normalizeDefault(%q) = (%v, %q), want (%v, %q)", tc.expr.String, has, value, tc.has, tc.value)
			}
		})
	}
}

func TestTypeLength(t *testing.T) {
	cases := []struct {
		typeName string
		typmod   int64
		want     int
	}{
		{"varchar", 68, 64},
		{"bpchar", 40, 36},
		{"int8", 0, 0},
		{"text", -1, 0},
	}
	for _, tc := range cases {
		if got := typeLength(tc.typeName, tc.typmod); got != tc.want {
			t.Fatalf("typeLength(%q, %d) = %d, want %d", tc.typeName, tc.typmod, got, tc.want)
		}
	}
}

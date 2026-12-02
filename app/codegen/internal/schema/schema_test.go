package schema

import "testing"

func TestKindOf(t *testing.T) {
	cases := []struct {
		dbType string
		want   Kind
	}{
		{"bigint", KindInt64},
		{"int", KindInt},
		{"integer", KindInt},
		{"smallint", KindInt},
		{"tinyint", KindInt},
		{"varchar", KindString},
		{"char", KindString},
		{"text", KindString},
		{"longtext", KindString},
		{"datetime", KindTime},
		{"timestamp", KindTime},
		{"decimal", KindFloat},
		{"double", KindFloat},
		{"boolean", KindBool},
		{"geometry", KindUnknown},
	}
	for _, tc := range cases {
		if got := KindOf(tc.dbType); got != tc.want {
			t.Fatalf("KindOf(%q) = %v, want %v", tc.dbType, got, tc.want)
		}
	}
}

func TestTableLookups(t *testing.T) {
	table := Table{
		Name: "sys_demo",
		Columns: []Column{
			{Name: "id", DBType: "bigint", Primary: true, AutoIncrement: true},
			{Name: "name", DBType: "varchar", Length: 64},
		},
	}
	column, ok := table.Column("name")
	if !ok || column.DBType != "varchar" {
		t.Fatalf("Column(name) = %+v, %v", column, ok)
	}
	if _, ok := table.Column("missing"); ok {
		t.Fatal("missing column should not resolve")
	}
	primary, ok := table.PrimaryKey()
	if !ok || primary.Name != "id" {
		t.Fatalf("PrimaryKey() = %+v, %v", primary, ok)
	}
}

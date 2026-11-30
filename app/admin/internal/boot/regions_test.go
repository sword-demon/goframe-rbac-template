package boot

import (
	"strings"
	"testing"
)

func TestParseRegionCSVSkipsMetadataAndHeader(t *testing.T) {
	content := strings.Join([]string{
		"# Bundled administrative divisions.",
		"# Dataset: example",
		"",
		"code,parent_code,name,level,sort",
		"110000,000000,北京市,1,0",
		"110100,110000,\"市辖区, 示例\",2,1",
		"",
	}, "\n")

	rows, err := parseRegionCSV(content)
	if err != nil {
		t.Fatalf("parseRegionCSV: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want 2", len(rows))
	}
	want := regionRow{Code: "110100", ParentCode: "110000", Name: "市辖区, 示例", Level: 2, Sort: 1}
	if rows[1] != want {
		t.Fatalf("rows[1] = %+v, want %+v", rows[1], want)
	}
}

func TestParseRegionCSVRejectsMalformedRecords(t *testing.T) {
	cases := []struct {
		name    string
		content string
	}{
		{
			name:    "missing column",
			content: "code,parent_code,name,level,sort\n110000,000000,北京市,1\n",
		},
		{
			name:    "non numeric level",
			content: "code,parent_code,name,level,sort\n110000,000000,北京市,省,0\n",
		},
		{
			name:    "level out of range",
			content: "code,parent_code,name,level,sort\n110000,000000,北京市,4,0\n",
		},
		{
			name:    "short code",
			content: "code,parent_code,name,level,sort\n1100,000000,北京市,1,0\n",
		},
		{
			name:    "non numeric code",
			content: "code,parent_code,name,level,sort\n11000X,000000,北京市,1,0\n",
		},
		{
			name:    "metadata only",
			content: "# nothing here\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := parseRegionCSV(tc.content); err == nil {
				t.Fatalf("parseRegionCSV(%q) = nil error, want error", tc.content)
			}
		})
	}
}

func TestRegionUpsertSQLUsesDialectConflictClause(t *testing.T) {
	cases := []struct {
		name    string
		dialect dialect
		suffix  string
	}{
		{name: "mysql", dialect: dialectMySQL, suffix: " ON DUPLICATE KEY UPDATE code = code"},
		{name: "postgres", dialect: dialectPostgres, suffix: " ON CONFLICT (code) DO NOTHING"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			statement := regionUpsertSQL(tc.dialect, 2)
			want := "INSERT INTO sys_region (code, parent_code, name, level, sort) VALUES " +
				"(?, ?, ?, ?, ?), (?, ?, ?, ?, ?)" + tc.suffix
			if statement != want {
				t.Fatalf("regionUpsertSQL = %q, want %q", statement, want)
			}
		})
	}
}

func TestRegionBatchesStayUnderParameterLimit(t *testing.T) {
	// MySQL and PostgreSQL both cap a statement at 65535 bind parameters.
	if parameters := regionBatchSize * len(regionColumns); parameters > 65535 {
		t.Fatalf("batch of %d rows binds %d parameters, over the 65535 limit", regionBatchSize, parameters)
	}
	rows, err := parseRegionCSV(regionSeedCSV)
	if err != nil {
		t.Fatalf("parse embedded regions csv: %v", err)
	}
	batches := (len(rows) + regionBatchSize - 1) / regionBatchSize
	if batches*regionBatchSize < len(rows) {
		t.Fatalf("batches of %d do not cover %d rows", regionBatchSize, len(rows))
	}
	if batches < 2 {
		t.Fatalf("batches = %d, want multiple batches for %d rows", batches, len(rows))
	}
}

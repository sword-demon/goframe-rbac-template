package boot

import (
	"context"
	_ "embed"
	"encoding/csv"
	"regexp"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
)

//go:embed seeddata/regions.csv
var regionSeedCSV string

// regionColumns is the column order shared by the embedded CSV and the insert.
var regionColumns = []string{"code", "parent_code", "name", "level", "sort"}

// regionBatchSize keeps a multi-row insert well under the 65535 bind-parameter
// limit that MySQL and PostgreSQL both impose.
const regionBatchSize = 500

// regionCodePattern mirrors the CHAR(6) columns, so a malformed CSV fails at
// parse time instead of being padded or truncated by the database.
var regionCodePattern = regexp.MustCompile(`^\d{6}$`)

type regionRow struct {
	Code       string
	ParentCode string
	Name       string
	Level      int
	Sort       int
}

// parseRegionCSV reads the embedded administrative division CSV, skipping the
// `#` metadata block that records dataset, version and retrieval date plus the
// column-name row.
func parseRegionCSV(content string) ([]regionRow, error) {
	reader := csv.NewReader(strings.NewReader(csvBody(content)))
	records, err := reader.ReadAll()
	if err != nil {
		return nil, gerror.Wrap(err, "read regions csv")
	}
	rows := make([]regionRow, 0, len(records))
	for index, record := range records {
		if index == 0 && len(record) > 0 && record[0] == regionColumns[0] {
			continue // column-name row
		}
		if len(record) != len(regionColumns) {
			return nil, gerror.Newf(
				"regions csv record %d: got %d columns, want %d",
				index+1, len(record), len(regionColumns),
			)
		}
		row := regionRow{
			Code:       strings.TrimSpace(record[0]),
			ParentCode: strings.TrimSpace(record[1]),
			Name:       strings.TrimSpace(record[2]),
		}
		if row.Level, err = strconv.Atoi(strings.TrimSpace(record[3])); err != nil {
			return nil, gerror.Wrapf(err, "regions csv record %d: parse level", index+1)
		}
		if row.Sort, err = strconv.Atoi(strings.TrimSpace(record[4])); err != nil {
			return nil, gerror.Wrapf(err, "regions csv record %d: parse sort", index+1)
		}
		if row.Level < 1 || row.Level > 3 {
			return nil, gerror.Newf("regions csv record %d: level %d out of range 1..3", index+1, row.Level)
		}
		if !regionCodePattern.MatchString(row.Code) || !regionCodePattern.MatchString(row.ParentCode) {
			return nil, gerror.Newf(
				"regions csv record %d: code %q or parent %q is not a 6-digit code",
				index+1, row.Code, row.ParentCode,
			)
		}
		rows = append(rows, row)
	}
	if len(rows) == 0 {
		return nil, gerror.New("regions csv has no data rows")
	}
	return rows, nil
}

// csvBody drops the leading `#` metadata block and blank lines in front of the
// first data record.
func csvBody(content string) string {
	lines := strings.Split(content, "\n")
	for index, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		return strings.Join(lines[index:], "\n")
	}
	return ""
}

// regionUpsertSQL renders the multi-row insert for the given dialect. Both
// clauses are no-ops on conflict, so re-seeding only fills gaps and never
// rewrites rows an operator edited by hand.
func regionUpsertSQL(d dialect, rowCount int) string {
	placeholder := "(" + strings.TrimSuffix(strings.Repeat("?, ", len(regionColumns)), ", ") + ")"
	values := strings.TrimSuffix(strings.Repeat(placeholder+", ", rowCount), ", ")
	suffix := " ON DUPLICATE KEY UPDATE code = code"
	if d == dialectPostgres {
		suffix = " ON CONFLICT (code) DO NOTHING"
	}
	return "INSERT INTO sys_region (" + strings.Join(regionColumns, ", ") + ") VALUES " + values + suffix
}

// seedRegions upserts the bundled administrative divisions in batches. The
// batches share the caller's transaction, so a failing batch rolls the whole
// seed back.
func seedRegions(ctx context.Context, tx gdb.TX) error {
	rows, err := parseRegionCSV(regionSeedCSV)
	if err != nil {
		return err
	}
	d := currentDialect()
	// A transaction caches the context it last saw, and the pgsql driver stamps
	// a primary-key hint into the context of every model insert (that is how it
	// appends `RETURNING "id"`). Rebinding the transaction to the caller context
	// keeps the raw statement below free of that hint, which PostgreSQL rejects
	// for sys_region because the table has no id column.
	tx = tx.Ctx(ctx)
	for start := 0; start < len(rows); start += regionBatchSize {
		end := min(start+regionBatchSize, len(rows))
		batch := rows[start:end]
		args := make([]any, 0, len(batch)*len(regionColumns))
		for _, row := range batch {
			args = append(args, row.Code, row.ParentCode, row.Name, row.Level, row.Sort)
		}
		if _, err = tx.Exec(regionUpsertSQL(d, len(batch)), args...); err != nil {
			return gerror.Wrapf(err, "seed regions rows %d-%d", start, end)
		}
	}
	return nil
}

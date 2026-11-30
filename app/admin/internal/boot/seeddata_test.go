package boot

import "testing"

func TestBundledRegionSeedIntegrity(t *testing.T) {
	rows, err := parseRegionCSV(regionSeedCSV)
	if err != nil {
		t.Fatalf("parse embedded regions csv: %v", err)
	}
	if len(rows) != 3347 {
		t.Fatalf("region rows = %d, want 3347", len(rows))
	}
	codes := make(map[string]int, len(rows))
	provinces := 0
	for _, row := range rows {
		if codes[row.Code] > 0 {
			t.Fatalf("duplicate region code %s", row.Code)
		}
		codes[row.Code] = row.Level
		if row.Level == 1 {
			provinces++
			if row.ParentCode != "000000" {
				t.Fatalf("province %s parent = %s, want 000000", row.Code, row.ParentCode)
			}
		}
	}
	if provinces != 31 {
		t.Fatalf("provinces = %d, want 31", provinces)
	}
	for _, row := range rows {
		if row.Level > 1 && codes[row.ParentCode] != row.Level-1 {
			t.Fatalf(
				"region %s references missing or mismatched parent %s",
				row.Code, row.ParentCode,
			)
		}
	}
}

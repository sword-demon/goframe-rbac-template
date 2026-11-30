package boot

import (
	"regexp"
	"strconv"
	"testing"
)

var regionRowPattern = regexp.MustCompile(`\('(\d{6})', '(\d{6})', '([^']*)', (\d), (\d+)\)`)

func TestBundledRegionSeedIntegrity(t *testing.T) {
	matches := regionRowPattern.FindAllStringSubmatch(regionSeedSQL, -1)
	if len(matches) != 3347 {
		t.Fatalf("region rows = %d, want 3347", len(matches))
	}
	codes := make(map[string]bool, len(matches))
	levels := make(map[string]int, len(matches))
	provinces := 0
	for _, match := range matches {
		code, parent := match[1], match[2]
		level, err := strconv.Atoi(match[4])
		if err != nil {
			t.Fatalf("parse level %q: %v", match[4], err)
		}
		if codes[code] {
			t.Fatalf("duplicate region code %s", code)
		}
		codes[code] = true
		levels[code] = level
		if level == 1 {
			provinces++
			if parent != "000000" {
				t.Fatalf("province %s parent = %s, want 000000", code, parent)
			}
		}
		if level < 1 || level > 3 {
			t.Fatalf("region %s level = %d, want 1..3", code, level)
		}
	}
	if provinces != 31 {
		t.Fatalf("provinces = %d, want 31", provinces)
	}
	for _, match := range matches {
		code, parent, level := match[1], match[2], levels[match[1]]
		if level > 1 && !codes[parent] {
			t.Fatalf("region %s references missing parent %s", code, parent)
		}
	}
}

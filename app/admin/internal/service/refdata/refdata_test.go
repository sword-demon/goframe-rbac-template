package refdata

import (
	"testing"

	"github.com/gogf/gf/v2/os/gtime"
)

func TestNormalizePage(t *testing.T) {
	tests := []struct {
		name               string
		page, pageSize     int
		wantPage, wantSize int
	}{
		{name: "defaults", page: 0, pageSize: 0, wantPage: 1, wantSize: 20},
		{name: "keeps valid input", page: 3, pageSize: 50, wantPage: 3, wantSize: 50},
		{name: "caps page size", page: 1, pageSize: 500, wantPage: 1, wantSize: 100},
		{name: "negative page", page: -2, pageSize: 10, wantPage: 1, wantSize: 10},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			page, size := NormalizePage(test.page, test.pageSize)
			if page != test.wantPage || size != test.wantSize {
				t.Fatalf("NormalizePage(%d, %d) = %d, %d; want %d, %d",
					test.page, test.pageSize, page, size, test.wantPage, test.wantSize)
			}
		})
	}
}

func TestValidateStatus(t *testing.T) {
	if err := ValidateStatus(0); err != nil {
		t.Fatalf("status 0 should be valid: %v", err)
	}
	if err := ValidateStatus(1); err != nil {
		t.Fatalf("status 1 should be valid: %v", err)
	}
	if err := ValidateStatus(2); err == nil {
		t.Fatal("status 2 should be rejected")
	}
}

func TestBoolInt(t *testing.T) {
	if BoolInt(true) != 1 || BoolInt(false) != 0 {
		t.Fatal("BoolInt should map true/false to 1/0")
	}
}

func TestCreatedAt(t *testing.T) {
	if got := CreatedAt(nil); got != "" {
		t.Fatalf("nil time = %q, want empty", got)
	}
	value := gtime.New("2026-11-30 12:00:00")
	if got := CreatedAt(value); got != value.String() {
		t.Fatalf("CreatedAt = %q, want %q", got, value.String())
	}
}

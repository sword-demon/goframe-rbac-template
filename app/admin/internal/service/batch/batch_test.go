package batch

import (
	"context"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
)

func TestNormalizeRejectsEmptyAndOversized(t *testing.T) {
	if _, err := normalize(nil); err == nil || gerror.Code(err).Code() != consts.CodeValidationFailed.Code() {
		t.Fatalf("empty = %v, want REQUEST_VALIDATION_FAILED", err)
	}
	if _, err := normalize([]int64{1, 0}); err == nil || gerror.Code(err).Code() != consts.CodeValidationFailed.Code() {
		t.Fatalf("non-positive = %v, want REQUEST_VALIDATION_FAILED", err)
	}

	oversized := make([]int64, MaxRows+1)
	for i := range oversized {
		oversized[i] = int64(i + 1)
	}
	_, err := normalize(oversized)
	if err == nil || gerror.Code(err).Code() != consts.CodeBatchSize.Code() {
		t.Fatalf("oversized = %v, want VALIDATION_BATCH_SIZE", err)
	}
}

func TestNormalizeDeduplicatesInOrder(t *testing.T) {
	got, err := normalize([]int64{3, 1, 3, 2, 1})
	if err != nil {
		t.Fatal(err)
	}
	want := []int64{3, 1, 2}
	if len(got) != len(want) {
		t.Fatalf("ids = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("ids = %v, want %v", got, want)
		}
	}
}

func TestRunRejectsMissingApply(t *testing.T) {
	_, err := Run(context.Background(), nil, Request{IDs: []int64{1}})
	if err == nil || gerror.Code(err).Code() != consts.CodeInternalError.Code() {
		t.Fatalf("missing apply = %v, want INTERNAL_ERROR", err)
	}
}

func TestNormalizeAcceptsTheCap(t *testing.T) {
	ids := make([]int64, MaxRows)
	for i := range ids {
		ids[i] = int64(i + 1)
	}
	got, err := normalize(ids)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != MaxRows {
		t.Fatalf("len = %d, want %d", len(got), MaxRows)
	}
}

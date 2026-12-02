// Package batch owns the runtime semantics of batch delete and batch update:
// the 500 row cap, one transaction per request, per-row reuse of the single-row
// rules, and one summary audit written after the transaction commits. Generated
// code only maps its own fields and rules onto these helpers.
package batch

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/container"
)

// MaxRows is the most ids one batch request may carry.
const MaxRows = 500

// MaxReportedIDs is the most ids one summary audit records. The count still
// reports the whole batch.
const MaxReportedIDs = 100

// Detail is the summary audit payload: the number of affected rows and the
// first MaxReportedIDs ids, in request order.
type Detail struct {
	Count int     `json:"count"`
	IDs   []int64 `json:"ids"`
}

// Request is one batch operation. Apply is the per-row rule, the same one the
// single-row endpoint uses, and it runs inside the transaction the package
// opens. Resource and Action name the summary audit written after commit.
type Request struct {
	IDs      []int64
	Apply    func(ctx context.Context, id int64) error
	Resource string
	Action   string
	Audit    bool
}

// Run executes a batch: it rejects an empty or oversized id list, deduplicates
// ids, runs Apply for every remaining id inside one transaction, and rolls the
// whole batch back when any row fails. The summary audit is written only after
// the transaction commits, so a rolled-back batch leaves no audit row.
func Run(ctx context.Context, db gdb.DB, request Request) (int, error) {
	ids, err := normalize(request.IDs)
	if err != nil {
		return 0, err
	}
	if request.Apply == nil {
		return 0, gerror.NewCode(consts.CodeInternalError, "批量操作未配置")
	}
	err = db.Transaction(ctx, func(ctx context.Context, _ gdb.TX) error {
		for _, id := range ids {
			if err := request.Apply(ctx, id); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	if request.Audit && container.Audit != nil {
		reported := ids
		if len(reported) > MaxReportedIDs {
			reported = reported[:MaxReportedIDs]
		}
		container.Audit.RecordFor(ctx, request.Resource, request.Action, 0, Detail{
			Count: len(ids),
			IDs:   reported,
		})
	}
	return len(ids), nil
}

// normalize drops duplicate ids while keeping the first occurrence, and rejects
// an empty list or one past the cap before any row is touched.
func normalize(ids []int64) ([]int64, error) {
	if len(ids) == 0 {
		return nil, gerror.NewCode(consts.CodeValidationFailed, "请选择要操作的记录")
	}
	if len(ids) > MaxRows {
		return nil, gerror.NewCode(consts.CodeBatchSize, fmt.Sprintf("单次批量操作不能超过 %d 条", MaxRows))
	}
	seen := make(map[int64]struct{}, len(ids))
	unique := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			return nil, gerror.NewCode(consts.CodeValidationFailed, "记录 id 无效")
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}
	return unique, nil
}

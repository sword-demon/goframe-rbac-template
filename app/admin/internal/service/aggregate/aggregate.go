// Package aggregate owns the runtime semantics of a master-detail module: an
// id-based diff save inside one transaction, cascade delete, and the summary
// audit written once per save. Generated modules call it; the semantics live
// here so every generated aggregate behaves the same and is tested once.
package aggregate

import (
	"context"
	"slices"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"

	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/dberr"
)

// idColumn is the primary key every generated table has; spec validation
// refuses a table without it.
const idColumn = "id"

// Detail is one child table attached to an aggregate module.
type Detail struct {
	Table      string
	ForeignKey string
}

// Row is one child row from a create or update request.
type Row struct {
	// ID is the stored row id; zero inserts a new row.
	ID int64
	// Data is a DO object carrying the writable columns with the foreign key
	// already set. Nil fields are left untouched by the ORM.
	Data any
}

// Child is one child table as generated code assembles it for a save. Model is
// the child's DAO bound to the transaction context, so every write joins the
// caller's transaction.
type Child struct {
	Detail
	Model *gdb.Model
	// Rows maps the request's child rows to DO objects for masterID. It is
	// called once per save and may validate the rows it returns.
	Rows func(masterID int64) ([]Row, error)
}

// Summary counts one child table's changes in one save.
type Summary struct {
	Table   string `json:"table"`
	Created int    `json:"created"`
	Updated int    `json:"updated"`
	Deleted int    `json:"deleted"`
}

// Result is the audit detail of one save: one summary per child table.
type Result struct {
	Details []Summary `json:"details"`
}

// Save diffs every child table against the rows the request carries, inside
// the transaction bound to ctx. Rows with an id are updated, rows without one
// are inserted, and stored rows the request no longer carries are deleted
// (soft deleted when the table has a deleted_at column).
func Save(ctx context.Context, masterID int64, children []Child) (Result, error) {
	result := Result{Details: make([]Summary, 0, len(children))}
	for _, child := range children {
		summary, err := saveChild(ctx, masterID, child)
		if err != nil {
			return Result{}, err
		}
		result.Details = append(result.Details, summary)
	}
	return result, nil
}

// DeleteChildren removes every child row of masterID inside the transaction
// bound to ctx, respecting each child table's soft delete.
func DeleteChildren(ctx context.Context, masterID int64, children []Child) error {
	for _, child := range children {
		if _, err := child.Model.Clone().Where(child.ForeignKey, masterID).Delete(); err != nil {
			return err
		}
	}
	return nil
}

func saveChild(ctx context.Context, masterID int64, child Child) (Summary, error) {
	rows, err := child.Rows(masterID)
	if err != nil {
		return Summary{}, err
	}
	stored, err := storedIDs(child, masterID)
	if err != nil {
		return Summary{}, err
	}
	changes, err := plan(child.Table, stored, rows)
	if err != nil {
		return Summary{}, err
	}

	// Every write starts from a clone: GoFrame models are unsafe by default,
	// so chaining fields or conditions would otherwise leak into the next
	// operation on the caller's model.
	for _, row := range changes.inserts {
		if _, err = child.Model.Clone().Data(row.Data).Insert(); err != nil {
			return Summary{}, writeError(err)
		}
	}
	for _, row := range changes.updates {
		if _, err = child.Model.Clone().
			Where(idColumn, row.ID).
			Where(child.ForeignKey, masterID).
			Data(row.Data).Update(); err != nil {
			return Summary{}, writeError(err)
		}
	}
	deleted, err := deleteMissing(child, masterID, changes.deletes)
	if err != nil {
		return Summary{}, err
	}
	return Summary{
		Table:   child.Table,
		Created: len(changes.inserts),
		Updated: len(changes.updates),
		Deleted: deleted,
	}, nil
}

// diff is the id-based change set of one child table.
type diff struct {
	inserts []Row
	updates []Row
	deletes []int64
}

// plan computes the change set without touching the database. An id that is
// not a row of this master, or that appears twice, is rejected: the caller
// cannot reach rows of another master through a child id.
func plan(table string, stored map[int64]struct{}, rows []Row) (diff, error) {
	var changes diff
	kept := make(map[int64]struct{}, len(rows))
	for _, row := range rows {
		if row.ID == 0 {
			changes.inserts = append(changes.inserts, row)
			continue
		}
		if _, ok := stored[row.ID]; !ok {
			return diff{}, gerror.NewCodef(consts.CodeValidationFailed,
				"子表 %s 的记录 %d 不属于当前主表", table, row.ID)
		}
		if _, duplicate := kept[row.ID]; duplicate {
			return diff{}, gerror.NewCodef(consts.CodeValidationFailed,
				"子表 %s 的记录 %d 重复", table, row.ID)
		}
		kept[row.ID] = struct{}{}
		changes.updates = append(changes.updates, row)
	}
	for id := range stored {
		if _, ok := kept[id]; !ok {
			changes.deletes = append(changes.deletes, id)
		}
	}
	slices.Sort(changes.deletes)
	return changes, nil
}

func storedIDs(child Child, masterID int64) (map[int64]struct{}, error) {
	values, err := child.Model.Clone().Fields(idColumn).
		Where(child.ForeignKey, masterID).
		Array()
	if err != nil {
		return nil, err
	}
	ids := make(map[int64]struct{}, len(values))
	for _, value := range values {
		ids[value.Int64()] = struct{}{}
	}
	return ids, nil
}

func deleteMissing(child Child, masterID int64, ids []int64) (int, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	result, err := child.Model.Clone().
		Where(child.ForeignKey, masterID).
		WhereIn(idColumn, ids).
		Delete()
	if err != nil {
		return 0, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}
	return int(affected), nil
}

func writeError(err error) error {
	if dberr.IsDuplicateKey(err) {
		return gerror.NewCode(consts.CodeConflict, "记录已存在")
	}
	return err
}

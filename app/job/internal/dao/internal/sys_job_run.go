// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysJobRunDao is the data access object for the table sys_job_run.
type SysJobRunDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  SysJobRunColumns   // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// SysJobRunColumns defines and stores column names for the table sys_job_run.
type SysJobRunColumns struct {
	Id             string //
	JobId          string //
	JobCode        string //
	TriggerType    string //
	Status         string //
	OperatorId     string //
	QueuedAt       string //
	StartedAt      string //
	FinishedAt     string //
	DurationMs     string //
	ClaimedBy      string //
	LeaseExpiresAt string //
	Attempt        string //
	ErrorMessage   string //
	ResultSummary  string //
	CreatedAt      string //
}

// sysJobRunColumns holds the columns for the table sys_job_run.
var sysJobRunColumns = SysJobRunColumns{
	Id:             "id",
	JobId:          "job_id",
	JobCode:        "job_code",
	TriggerType:    "trigger_type",
	Status:         "status",
	OperatorId:     "operator_id",
	QueuedAt:       "queued_at",
	StartedAt:      "started_at",
	FinishedAt:     "finished_at",
	DurationMs:     "duration_ms",
	ClaimedBy:      "claimed_by",
	LeaseExpiresAt: "lease_expires_at",
	Attempt:        "attempt",
	ErrorMessage:   "error_message",
	ResultSummary:  "result_summary",
	CreatedAt:      "created_at",
}

// NewSysJobRunDao creates and returns a new DAO object for table data access.
func NewSysJobRunDao(handlers ...gdb.ModelHandler) *SysJobRunDao {
	return &SysJobRunDao{
		group:    "default",
		table:    "sys_job_run",
		columns:  sysJobRunColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysJobRunDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysJobRunDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysJobRunDao) Columns() SysJobRunColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysJobRunDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysJobRunDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rolls back the transaction and returns the error if function f returns a non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note: Do not commit or roll back the transaction in function f,
// as it is automatically handled by this function.
func (dao *SysJobRunDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

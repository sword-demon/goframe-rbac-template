// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysAuditLogDeptDao is the data access object for the table sys_audit_log_dept.
type SysAuditLogDeptDao struct {
	table    string                 // table is the underlying table name of the DAO.
	group    string                 // group is the database configuration group name of the current DAO.
	columns  SysAuditLogDeptColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler     // handlers for customized model modification.
}

// SysAuditLogDeptColumns defines and stores column names for the table sys_audit_log_dept.
type SysAuditLogDeptColumns struct {
	AuditLogId string //
	DeptId     string //
}

// sysAuditLogDeptColumns holds the columns for the table sys_audit_log_dept.
var sysAuditLogDeptColumns = SysAuditLogDeptColumns{
	AuditLogId: "audit_log_id",
	DeptId:     "dept_id",
}

// NewSysAuditLogDeptDao creates and returns a new DAO object for table data access.
func NewSysAuditLogDeptDao(handlers ...gdb.ModelHandler) *SysAuditLogDeptDao {
	return &SysAuditLogDeptDao{
		group:    "default",
		table:    "sys_audit_log_dept",
		columns:  sysAuditLogDeptColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysAuditLogDeptDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysAuditLogDeptDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysAuditLogDeptDao) Columns() SysAuditLogDeptColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysAuditLogDeptDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysAuditLogDeptDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysAuditLogDeptDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysRegionDao is the data access object for the table sys_region.
type SysRegionDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  SysRegionColumns   // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// SysRegionColumns defines and stores column names for the table sys_region.
type SysRegionColumns struct {
	Code       string //
	ParentCode string //
	Name       string //
	Level      string //
	Sort       string //
	CreatedAt  string //
	UpdatedAt  string //
}

// sysRegionColumns holds the columns for the table sys_region.
var sysRegionColumns = SysRegionColumns{
	Code:       "code",
	ParentCode: "parent_code",
	Name:       "name",
	Level:      "level",
	Sort:       "sort",
	CreatedAt:  "created_at",
	UpdatedAt:  "updated_at",
}

// NewSysRegionDao creates and returns a new DAO object for table data access.
func NewSysRegionDao(handlers ...gdb.ModelHandler) *SysRegionDao {
	return &SysRegionDao{
		group:    "default",
		table:    "sys_region",
		columns:  sysRegionColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysRegionDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysRegionDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysRegionDao) Columns() SysRegionColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysRegionDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysRegionDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysRegionDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysPermissionDao is the data access object for the table sys_permission.
type SysPermissionDao struct {
	table    string               // table is the underlying table name of the DAO.
	group    string               // group is the database configuration group name of the current DAO.
	columns  SysPermissionColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler   // handlers for customized model modification.
}

// SysPermissionColumns defines and stores column names for the table sys_permission.
type SysPermissionColumns struct {
	Id        string //
	ParentId  string //
	Type      string //
	Code      string //
	Name      string //
	Path      string //
	Component string //
	Icon      string //
	Sort      string //
	Visible   string //
	Status    string //
	CreatedAt string //
	UpdatedAt string //
	DeletedAt string //
}

// sysPermissionColumns holds the columns for the table sys_permission.
var sysPermissionColumns = SysPermissionColumns{
	Id:        "id",
	ParentId:  "parent_id",
	Type:      "type",
	Code:      "code",
	Name:      "name",
	Path:      "path",
	Component: "component",
	Icon:      "icon",
	Sort:      "sort",
	Visible:   "visible",
	Status:    "status",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
	DeletedAt: "deleted_at",
}

// NewSysPermissionDao creates and returns a new DAO object for table data access.
func NewSysPermissionDao(handlers ...gdb.ModelHandler) *SysPermissionDao {
	return &SysPermissionDao{
		group:    "default",
		table:    "sys_permission",
		columns:  sysPermissionColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysPermissionDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysPermissionDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysPermissionDao) Columns() SysPermissionColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysPermissionDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysPermissionDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysPermissionDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

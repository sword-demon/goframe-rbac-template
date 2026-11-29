// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysAccessTokenDao is the data access object for the table sys_access_token.
type SysAccessTokenDao struct {
	table    string                // table is the underlying table name of the DAO.
	group    string                // group is the database configuration group name of the current DAO.
	columns  SysAccessTokenColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler    // handlers for customized model modification.
}

// SysAccessTokenColumns defines and stores column names for the table sys_access_token.
type SysAccessTokenColumns struct {
	Id        string //
	UserId    string //
	FamilyId  string //
	TokenHash string //
	ExpiresAt string //
	RevokedAt string //
	Ip        string //
	UserAgent string //
	CreatedAt string //
}

// sysAccessTokenColumns holds the columns for the table sys_access_token.
var sysAccessTokenColumns = SysAccessTokenColumns{
	Id:        "id",
	UserId:    "user_id",
	FamilyId:  "family_id",
	TokenHash: "token_hash",
	ExpiresAt: "expires_at",
	RevokedAt: "revoked_at",
	Ip:        "ip",
	UserAgent: "user_agent",
	CreatedAt: "created_at",
}

// NewSysAccessTokenDao creates and returns a new DAO object for table data access.
func NewSysAccessTokenDao(handlers ...gdb.ModelHandler) *SysAccessTokenDao {
	return &SysAccessTokenDao{
		group:    "default",
		table:    "sys_access_token",
		columns:  sysAccessTokenColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysAccessTokenDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysAccessTokenDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysAccessTokenDao) Columns() SysAccessTokenColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysAccessTokenDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysAccessTokenDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysAccessTokenDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

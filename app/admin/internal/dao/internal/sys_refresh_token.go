// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysRefreshTokenDao is the data access object for the table sys_refresh_token.
type SysRefreshTokenDao struct {
	table    string                 // table is the underlying table name of the DAO.
	group    string                 // group is the database configuration group name of the current DAO.
	columns  SysRefreshTokenColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler     // handlers for customized model modification.
}

// SysRefreshTokenColumns defines and stores column names for the table sys_refresh_token.
type SysRefreshTokenColumns struct {
	Id           string //
	UserId       string //
	FamilyId     string //
	TokenHash    string //
	DeviceName   string //
	ExpiresAt    string //
	RevokedAt    string //
	ReplacedById string //
	LastUsedAt   string //
	Ip           string //
	UserAgent    string //
	CreatedAt    string //
}

// sysRefreshTokenColumns holds the columns for the table sys_refresh_token.
var sysRefreshTokenColumns = SysRefreshTokenColumns{
	Id:           "id",
	UserId:       "user_id",
	FamilyId:     "family_id",
	TokenHash:    "token_hash",
	DeviceName:   "device_name",
	ExpiresAt:    "expires_at",
	RevokedAt:    "revoked_at",
	ReplacedById: "replaced_by_id",
	LastUsedAt:   "last_used_at",
	Ip:           "ip",
	UserAgent:    "user_agent",
	CreatedAt:    "created_at",
}

// NewSysRefreshTokenDao creates and returns a new DAO object for table data access.
func NewSysRefreshTokenDao(handlers ...gdb.ModelHandler) *SysRefreshTokenDao {
	return &SysRefreshTokenDao{
		group:    "default",
		table:    "sys_refresh_token",
		columns:  sysRefreshTokenColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysRefreshTokenDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysRefreshTokenDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysRefreshTokenDao) Columns() SysRefreshTokenColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysRefreshTokenDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysRefreshTokenDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysRefreshTokenDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

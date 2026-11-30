// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysUser is the golang structure of table sys_user for DAO operations like Where/Data.
type SysUser struct {
	g.Meta             `orm:"table:sys_user, do:true"`
	Id                 any         //
	Username           any         //
	PasswordHash       any         //
	Nickname           any         //
	Email              any         //
	Phone              any         //
	IdCard             any         //
	BankCard           any         //
	Address            any         //
	Status             any         //
	RankId             any         //
	MustChangePassword any         //
	FailedLoginCount   any         //
	LockedUntil        *gtime.Time //
	LastLoginAt        *gtime.Time //
	CreatedAt          *gtime.Time //
	UpdatedAt          *gtime.Time //
	DeletedAt          any         //
}

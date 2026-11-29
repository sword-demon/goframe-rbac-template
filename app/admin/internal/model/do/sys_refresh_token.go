// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysRefreshToken is the golang structure of table sys_refresh_token for DAO operations like Where/Data.
type SysRefreshToken struct {
	g.Meta       `orm:"table:sys_refresh_token, do:true"`
	Id           any         //
	UserId       any         //
	FamilyId     any         //
	TokenHash    any         //
	DeviceName   any         //
	ExpiresAt    *gtime.Time //
	RevokedAt    *gtime.Time //
	ReplacedById any         //
	LastUsedAt   *gtime.Time //
	Ip           any         //
	UserAgent    any         //
	CreatedAt    *gtime.Time //
}

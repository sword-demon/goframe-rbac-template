// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysAccessToken is the golang structure of table sys_access_token for DAO operations like Where/Data.
type SysAccessToken struct {
	g.Meta    `orm:"table:sys_access_token, do:true"`
	Id        any         //
	UserId    any         //
	FamilyId  any         //
	TokenHash any         //
	ExpiresAt *gtime.Time //
	RevokedAt *gtime.Time //
	Ip        any         //
	UserAgent any         //
	CreatedAt *gtime.Time //
}

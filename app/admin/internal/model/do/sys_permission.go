// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysPermission is the golang structure of table sys_permission for DAO operations like Where/Data.
type SysPermission struct {
	g.Meta    `orm:"table:sys_permission, do:true"`
	Id        any         //
	ParentId  any         //
	Type      any         //
	Code      any         //
	Name      any         //
	Path      any         //
	Component any         //
	Icon      any         //
	Sort      any         //
	Visible   any         //
	Status    any         //
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
	DeletedAt any         //
}

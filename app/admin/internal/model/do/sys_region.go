// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysRegion is the golang structure of table sys_region for DAO operations like Where/Data.
type SysRegion struct {
	g.Meta     `orm:"table:sys_region, do:true"`
	Code       any         //
	ParentCode any         //
	Name       any         //
	Level      any         //
	Sort       any         //
	CreatedAt  *gtime.Time //
	UpdatedAt  *gtime.Time //
}

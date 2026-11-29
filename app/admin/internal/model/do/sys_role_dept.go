// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysRoleDept is the golang structure of table sys_role_dept for DAO operations like Where/Data.
type SysRoleDept struct {
	g.Meta    `orm:"table:sys_role_dept, do:true"`
	RoleId    any         //
	DeptId    any         //
	CreatedAt *gtime.Time //
}

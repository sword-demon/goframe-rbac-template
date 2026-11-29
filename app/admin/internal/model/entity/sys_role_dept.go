// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysRoleDept is the golang structure for table sys_role_dept.
type SysRoleDept struct {
	RoleId    int64       `json:"roleId"    orm:"role_id"    description:""` //
	DeptId    int64       `json:"deptId"    orm:"dept_id"    description:""` //
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:""` //
}

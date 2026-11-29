// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysUserDept is the golang structure for table sys_user_dept.
type SysUserDept struct {
	UserId    int64       `json:"userId"    orm:"user_id"    description:""` //
	DeptId    int64       `json:"deptId"    orm:"dept_id"    description:""` //
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:""` //
}

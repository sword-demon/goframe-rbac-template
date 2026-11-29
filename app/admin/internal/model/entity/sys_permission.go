// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysPermission is the golang structure for table sys_permission.
type SysPermission struct {
	Id        int64       `json:"id"        orm:"id"         description:""` //
	ParentId  int64       `json:"parentId"  orm:"parent_id"  description:""` //
	Type      string      `json:"type"      orm:"type"       description:""` //
	Code      string      `json:"code"      orm:"code"       description:""` //
	Name      string      `json:"name"      orm:"name"       description:""` //
	Path      string      `json:"path"      orm:"path"       description:""` //
	Component string      `json:"component" orm:"component"  description:""` //
	Icon      string      `json:"icon"      orm:"icon"       description:""` //
	Sort      int         `json:"sort"      orm:"sort"       description:""` //
	Visible   int         `json:"visible"   orm:"visible"    description:""` //
	Status    int         `json:"status"    orm:"status"     description:""` //
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:""` //
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:""` //
	DeletedAt int64       `json:"deletedAt" orm:"deleted_at" description:""` //
}

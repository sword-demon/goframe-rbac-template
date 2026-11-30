// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysRegion is the golang structure for table sys_region.
type SysRegion struct {
	Code       string      `json:"code"       orm:"code"        description:""` //
	ParentCode string      `json:"parentCode" orm:"parent_code" description:""` //
	Name       string      `json:"name"       orm:"name"        description:""` //
	Level      int         `json:"level"      orm:"level"       description:""` //
	Sort       int         `json:"sort"       orm:"sort"        description:""` //
	CreatedAt  *gtime.Time `json:"createdAt"  orm:"created_at"  description:""` //
	UpdatedAt  *gtime.Time `json:"updatedAt"  orm:"updated_at"  description:""` //
}

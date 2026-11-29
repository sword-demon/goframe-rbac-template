// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysRole is the golang structure for table sys_role.
type SysRole struct {
	Id            int64       `json:"id"            orm:"id"              description:""` //
	Code          string      `json:"code"          orm:"code"            description:""` //
	Name          string      `json:"name"          orm:"name"            description:""` //
	Description   string      `json:"description"   orm:"description"     description:""` //
	Status        int         `json:"status"        orm:"status"          description:""` //
	DataScopeType string      `json:"dataScopeType" orm:"data_scope_type" description:""` //
	CreatedAt     *gtime.Time `json:"createdAt"     orm:"created_at"      description:""` //
	UpdatedAt     *gtime.Time `json:"updatedAt"     orm:"updated_at"      description:""` //
	DeletedAt     int64       `json:"deletedAt"     orm:"deleted_at"      description:""` //
}

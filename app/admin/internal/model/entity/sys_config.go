// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysConfig is the golang structure for table sys_config.
type SysConfig struct {
	Id          int64       `json:"id"          orm:"id"           description:""` //
	ConfigKey   string      `json:"configKey"   orm:"config_key"   description:""` //
	ConfigValue string      `json:"configValue" orm:"config_value" description:""` //
	ValueType   string      `json:"valueType"   orm:"value_type"   description:""` //
	GroupName   string      `json:"groupName"   orm:"group_name"   description:""` //
	Name        string      `json:"name"        orm:"name"         description:""` //
	Remark      string      `json:"remark"      orm:"remark"       description:""` //
	Builtin     int         `json:"builtin"     orm:"builtin"      description:""` //
	Public      int         `json:"public"      orm:"public"       description:""` //
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"   description:""` //
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"   description:""` //
	DeletedAt   int64       `json:"deletedAt"   orm:"deleted_at"   description:""` //
}

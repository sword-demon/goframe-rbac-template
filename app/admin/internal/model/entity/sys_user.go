// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysUser is the golang structure for table sys_user.
type SysUser struct {
	Id                 int64       `json:"id"                 orm:"id"                   description:""` //
	Username           string      `json:"username"           orm:"username"             description:""` //
	PasswordHash       string      `json:"passwordHash"       orm:"password_hash"        description:""` //
	Nickname           string      `json:"nickname"           orm:"nickname"             description:""` //
	Email              string      `json:"email"              orm:"email"                description:""` //
	Phone              string      `json:"phone"              orm:"phone"                description:""` //
	IdCard             string      `json:"idCard"             orm:"id_card"              description:""` //
	BankCard           string      `json:"bankCard"           orm:"bank_card"            description:""` //
	Address            string      `json:"address"            orm:"address"              description:""` //
	Status             int         `json:"status"             orm:"status"               description:""` //
	RankId             int64       `json:"rankId"             orm:"rank_id"              description:""` //
	MustChangePassword int         `json:"mustChangePassword" orm:"must_change_password" description:""` //
	FailedLoginCount   int         `json:"failedLoginCount"   orm:"failed_login_count"   description:""` //
	LockedUntil        *gtime.Time `json:"lockedUntil"        orm:"locked_until"         description:""` //
	LastLoginAt        *gtime.Time `json:"lastLoginAt"        orm:"last_login_at"        description:""` //
	CreatedAt          *gtime.Time `json:"createdAt"          orm:"created_at"           description:""` //
	UpdatedAt          *gtime.Time `json:"updatedAt"          orm:"updated_at"           description:""` //
	DeletedAt          int64       `json:"deletedAt"          orm:"deleted_at"           description:""` //
}

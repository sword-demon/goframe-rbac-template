// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysRefreshToken is the golang structure for table sys_refresh_token.
type SysRefreshToken struct {
	Id           int64       `json:"id"           orm:"id"             description:""` //
	UserId       int64       `json:"userId"       orm:"user_id"        description:""` //
	FamilyId     string      `json:"familyId"     orm:"family_id"      description:""` //
	TokenHash    string      `json:"tokenHash"    orm:"token_hash"     description:""` //
	DeviceName   string      `json:"deviceName"   orm:"device_name"    description:""` //
	ExpiresAt    *gtime.Time `json:"expiresAt"    orm:"expires_at"     description:""` //
	RevokedAt    *gtime.Time `json:"revokedAt"    orm:"revoked_at"     description:""` //
	ReplacedById int64       `json:"replacedById" orm:"replaced_by_id" description:""` //
	LastUsedAt   *gtime.Time `json:"lastUsedAt"   orm:"last_used_at"   description:""` //
	Ip           string      `json:"ip"           orm:"ip"             description:""` //
	UserAgent    string      `json:"userAgent"    orm:"user_agent"     description:""` //
	CreatedAt    *gtime.Time `json:"createdAt"    orm:"created_at"     description:""` //
}

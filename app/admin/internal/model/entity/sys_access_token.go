// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysAccessToken is the golang structure for table sys_access_token.
type SysAccessToken struct {
	Id        int64       `json:"id"        orm:"id"         description:""` //
	UserId    int64       `json:"userId"    orm:"user_id"    description:""` //
	FamilyId  string      `json:"familyId"  orm:"family_id"  description:""` //
	TokenHash string      `json:"tokenHash" orm:"token_hash" description:""` //
	ExpiresAt *gtime.Time `json:"expiresAt" orm:"expires_at" description:""` //
	RevokedAt *gtime.Time `json:"revokedAt" orm:"revoked_at" description:""` //
	Ip        string      `json:"ip"        orm:"ip"         description:""` //
	UserAgent string      `json:"userAgent" orm:"user_agent" description:""` //
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:""` //
}

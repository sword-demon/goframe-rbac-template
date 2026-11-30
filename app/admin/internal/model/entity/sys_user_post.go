// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysUserPost is the golang structure for table sys_user_post.
type SysUserPost struct {
	UserId    int64       `json:"userId"    orm:"user_id"    description:""` //
	PostId    int64       `json:"postId"    orm:"post_id"    description:""` //
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:""` //
}

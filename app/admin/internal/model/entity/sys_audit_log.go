// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysAuditLog is the golang structure for table sys_audit_log.
type SysAuditLog struct {
	Id            int64       `json:"id"            orm:"id"             description:""` //
	ActorId       int64       `json:"actorId"       orm:"actor_id"       description:""` //
	ActorUsername string      `json:"actorUsername" orm:"actor_username" description:""` //
	Action        string      `json:"action"        orm:"action"         description:""` //
	Resource      string      `json:"resource"      orm:"resource"       description:""` //
	ResourceId    string      `json:"resourceId"    orm:"resource_id"    description:""` //
	Result        string      `json:"result"        orm:"result"         description:""` //
	Ip            string      `json:"ip"            orm:"ip"             description:""` //
	UserAgent     string      `json:"userAgent"     orm:"user_agent"     description:""` //
	RequestId     string      `json:"requestId"     orm:"request_id"     description:""` //
	Detail        string      `json:"detail"        orm:"detail"         description:""` //
	CreatedAt     *gtime.Time `json:"createdAt"     orm:"created_at"     description:""` //
}

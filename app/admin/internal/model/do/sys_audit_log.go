// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysAuditLog is the golang structure of table sys_audit_log for DAO operations like Where/Data.
type SysAuditLog struct {
	g.Meta        `orm:"table:sys_audit_log, do:true"`
	Id            any         //
	ActorId       any         //
	ActorUsername any         //
	Action        any         //
	Resource      any         //
	ResourceId    any         //
	Result        any         //
	Ip            any         //
	UserAgent     any         //
	RequestId     any         //
	Detail        any         //
	CreatedAt     *gtime.Time //
}

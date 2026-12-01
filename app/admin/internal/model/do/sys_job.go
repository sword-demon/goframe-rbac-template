// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysJob is the golang structure of table sys_job for DAO operations like Where/Data.
type SysJob struct {
	g.Meta         `orm:"table:sys_job, do:true"`
	Id             any         //
	Code           any         //
	Name           any         //
	CronExpr       any         //
	Enabled        any         //
	TimeoutSeconds any         //
	OverlapPolicy  any         //
	Orphaned       any         //
	LastRunAt      *gtime.Time //
	LastStatus     any         //
	LastDurationMs any         //
	Remark         any         //
	CreatedAt      *gtime.Time //
	UpdatedAt      *gtime.Time //
	DeletedAt      any         //
}

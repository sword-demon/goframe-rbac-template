// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysJobRun is the golang structure of table sys_job_run for DAO operations like Where/Data.
type SysJobRun struct {
	g.Meta         `orm:"table:sys_job_run, do:true"`
	Id             any         //
	JobId          any         //
	JobCode        any         //
	TriggerType    any         //
	Status         any         //
	OperatorId     any         //
	QueuedAt       *gtime.Time //
	StartedAt      *gtime.Time //
	FinishedAt     *gtime.Time //
	DurationMs     any         //
	ClaimedBy      any         //
	LeaseExpiresAt *gtime.Time //
	Attempt        any         //
	ErrorMessage   any         //
	ResultSummary  any         //
	CreatedAt      *gtime.Time //
}

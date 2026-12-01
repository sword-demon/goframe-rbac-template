// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysJob is the golang structure for table sys_job.
type SysJob struct {
	Id             int64       `json:"id"             orm:"id"               description:""` //
	Code           string      `json:"code"           orm:"code"             description:""` //
	Name           string      `json:"name"           orm:"name"             description:""` //
	CronExpr       string      `json:"cronExpr"       orm:"cron_expr"        description:""` //
	Enabled        int         `json:"enabled"        orm:"enabled"          description:""` //
	TimeoutSeconds int         `json:"timeoutSeconds" orm:"timeout_seconds"  description:""` //
	OverlapPolicy  string      `json:"overlapPolicy"  orm:"overlap_policy"   description:""` //
	Orphaned       int         `json:"orphaned"       orm:"orphaned"         description:""` //
	LastRunAt      *gtime.Time `json:"lastRunAt"      orm:"last_run_at"      description:""` //
	LastStatus     string      `json:"lastStatus"     orm:"last_status"      description:""` //
	LastDurationMs int64       `json:"lastDurationMs" orm:"last_duration_ms" description:""` //
	Remark         string      `json:"remark"         orm:"remark"           description:""` //
	CreatedAt      *gtime.Time `json:"createdAt"      orm:"created_at"       description:""` //
	UpdatedAt      *gtime.Time `json:"updatedAt"      orm:"updated_at"       description:""` //
	DeletedAt      int64       `json:"deletedAt"      orm:"deleted_at"       description:""` //
}

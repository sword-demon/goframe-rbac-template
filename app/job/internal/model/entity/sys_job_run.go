// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysJobRun is the golang structure for table sys_job_run.
type SysJobRun struct {
	Id             int64       `json:"id"             orm:"id"               description:""` //
	JobId          int64       `json:"jobId"          orm:"job_id"           description:""` //
	JobCode        string      `json:"jobCode"        orm:"job_code"         description:""` //
	TriggerType    string      `json:"triggerType"    orm:"trigger_type"     description:""` //
	Status         string      `json:"status"         orm:"status"           description:""` //
	OperatorId     int64       `json:"operatorId"     orm:"operator_id"      description:""` //
	QueuedAt       *gtime.Time `json:"queuedAt"       orm:"queued_at"        description:""` //
	StartedAt      *gtime.Time `json:"startedAt"      orm:"started_at"       description:""` //
	FinishedAt     *gtime.Time `json:"finishedAt"     orm:"finished_at"      description:""` //
	DurationMs     int64       `json:"durationMs"     orm:"duration_ms"      description:""` //
	ClaimedBy      string      `json:"claimedBy"      orm:"claimed_by"       description:""` //
	LeaseExpiresAt *gtime.Time `json:"leaseExpiresAt" orm:"lease_expires_at" description:""` //
	Attempt        int         `json:"attempt"        orm:"attempt"          description:""` //
	ErrorMessage   string      `json:"errorMessage"   orm:"error_message"    description:""` //
	ResultSummary  string      `json:"resultSummary"  orm:"result_summary"   description:""` //
	CreatedAt      *gtime.Time `json:"createdAt"      orm:"created_at"       description:""` //
}

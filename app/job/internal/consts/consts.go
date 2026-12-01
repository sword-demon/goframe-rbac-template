// Package consts holds the vocabulary the scheduler writes into the database.
//
// The tables store these values in VARCHAR columns rather than database enums
// (spec decision 15), so this file is the contract: an execution is only ever in
// one of the statuses below, and the cleanup task only ever deletes the terminal
// ones.
package consts

const (
	// RunStatusQueued is a trigger that has been recorded but not claimed yet.
	RunStatusQueued = "queued"
	// RunStatusRunning is a claimed execution holding a lease.
	RunStatusRunning = "running"
	// RunStatusSuccess is a finished execution whose handler returned no error.
	RunStatusSuccess = "success"
	// RunStatusFailure is a finished execution whose handler returned an error or
	// panicked.
	RunStatusFailure = "failure"
	// RunStatusSkipped is a trigger dropped because the previous execution of the
	// same job had not finished (default overlap policy).
	RunStatusSkipped = "skipped"
	// RunStatusTimeout is an execution stopped by its timeout.
	RunStatusTimeout = "timeout"

	// TriggerSchedule marks a run recorded by the cron entry.
	TriggerSchedule = "schedule"
	// TriggerManual marks a run recorded by an operator.
	TriggerManual = "manual"

	// OverlapSkip records a new trigger as skipped while one is running.
	OverlapSkip = "skip"
	// OverlapAllow lets executions of the same job run concurrently.
	OverlapAllow = "allow"

	// OverlapSummary is the result_summary of a run skipped because its job was
	// still running. It is how an operator tells a dropped trigger from a failed
	// one without reading logs.
	OverlapSummary = "overlap"
	// LeaseExpiredMessage is the error_message of a run taken over because its
	// instance stopped renewing the lease, i.e. the instance died.
	LeaseExpiredMessage = "lease expired"

	// RetentionKey is the sys_config parameter holding the run retention window.
	RetentionKey = "job.retentionDays"
	// DefaultRetentionDays applies when that parameter is missing.
	DefaultRetentionDays = 30

	// Timeout bounds of sys_job.timeout_seconds (spec decision 8).
	MinTimeoutSeconds     = 10
	MaxTimeoutSeconds     = 3600
	DefaultTimeoutSeconds = 300
)

// TerminalRunStatuses are the statuses of a finished execution. Retention may
// delete these and must never touch a queued or running row.
var TerminalRunStatuses = []string{
	RunStatusSuccess,
	RunStatusFailure,
	RunStatusSkipped,
	RunStatusTimeout,
}

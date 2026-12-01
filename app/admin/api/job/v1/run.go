package v1

import "github.com/gogf/gf/v2/frame/g"

// TriggerReq asks for one execution of a configured task right now.
//
// The endpoint only records the trigger: the request returns as soon as the queued
// row exists, and the scheduler's claim loop executes it (ADR-0023). That is why the
// answer carries the run, not its result — the caller polls the run id.
type TriggerReq struct {
	g.Meta `path:"/jobs/{id}/run" method:"post" tags:"Job" summary:"立即执行任务"`
	Id     int64 `json:"id" v:"required|min:1#任务 ID 不能为空|任务 ID 非法"`
}

// TriggerRes is the record the trigger queued, so the UI can follow this exact
// execution instead of guessing from the job's last-run summary.
type TriggerRes struct {
	Run RunItem `json:"run" dc:"刚入队的执行记录，轮询其 id 可得结果"`
	// Note explains a trigger the schedule itself would never make — today that is
	// a manual run of a disabled job. It is empty when the job is enabled.
	Note string `json:"note" dc:"对停用任务的显式手动触发说明；任务启用时为空"`
}

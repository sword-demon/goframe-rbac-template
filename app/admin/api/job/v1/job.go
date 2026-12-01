package v1

import "github.com/gogf/gf/v2/frame/g"

// JobItem is one configured task: what the registry declares, what an operator
// configured, how the last run went and when the expression fires next.
type JobItem struct {
	Id             int64    `json:"id"`
	Code           string   `json:"code" dc:"注册表标识，如 system.job_runs.cleanup"`
	Name           string   `json:"name"`
	CronExpr       string   `json:"cronExpr" dc:"5 段 cron，按 UTC 求值"`
	Enabled        bool     `json:"enabled"`
	TimeoutSeconds int      `json:"timeoutSeconds"`
	OverlapPolicy  string   `json:"overlapPolicy" dc:"skip 或 allow"`
	Orphaned       bool     `json:"orphaned" dc:"注册表中已不存在，不再调度"`
	LastRunAt      string   `json:"lastRunAt" dc:"最近一次执行时间（UTC），从未执行为空"`
	LastStatus     string   `json:"lastStatus" dc:"最近一次终态，从未执行为空"`
	LastDurationMs int64    `json:"lastDurationMs" dc:"最近一次执行耗时（毫秒），从未执行为 0"`
	NextRuns       []string `json:"nextRuns" dc:"接下来三次触发时间（UTC）；停用、孤立或表达式非法时为空"`
	Remark         string   `json:"remark"`
}

// RunItem is one execution record. Both the list and the detail use it so the two
// endpoints cannot drift apart.
type RunItem struct {
	Id            int64  `json:"id"`
	JobId         int64  `json:"jobId"`
	JobCode       string `json:"jobCode"`
	TriggerType   string `json:"triggerType" dc:"schedule 或 manual"`
	Status        string `json:"status" dc:"queued/running/success/failure/skipped/timeout"`
	OperatorId    int64  `json:"operatorId" dc:"手动触发的操作者，定时触发为 0"`
	QueuedAt      string `json:"queuedAt"`
	StartedAt     string `json:"startedAt"`
	FinishedAt    string `json:"finishedAt"`
	DurationMs    int64  `json:"durationMs"`
	ClaimedBy     string `json:"claimedBy" dc:"执行该记录的实例"`
	Attempt       int    `json:"attempt"`
	ErrorMessage  string `json:"errorMessage"`
	ResultSummary string `json:"resultSummary"`
}

type ListReq struct {
	g.Meta   `path:"/jobs" method:"get" tags:"Job" summary:"任务列表"`
	Page     int `json:"page" d:"1"`
	PageSize int `json:"pageSize" d:"20"`
}

type ListRes struct {
	Total int       `json:"total"`
	List  []JobItem `json:"list"`
}

type RunListReq struct {
	g.Meta   `path:"/jobs/runs" method:"get" tags:"Job" summary:"任务执行记录"`
	JobID    int64  `json:"jobId"`
	JobCode  string `json:"jobCode"`
	Status   string `json:"status"`
	From     string `json:"from" dc:"入队时间下界，RFC3339 或 2006-01-02 15:04:05"`
	To       string `json:"to" dc:"入队时间上界"`
	Page     int    `json:"page" d:"1"`
	PageSize int    `json:"pageSize" d:"20"`
}

type RunListRes struct {
	Total int       `json:"total"`
	List  []RunItem `json:"list"`
}

type RunGetReq struct {
	g.Meta `path:"/jobs/runs/{id}" method:"get" tags:"Job" summary:"执行记录详情"`
	Id     int64 `json:"id" v:"required|min:1#执行记录 ID 不能为空|执行记录 ID 非法"`
}

type RunGetRes struct {
	Run RunItem `json:"run"`
}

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

// UpdateReq edits the scheduling configuration of one registered task. The
// registry still owns the executable body and the permission code of a task; only
// the columns an operator may tune travel through this request.
type UpdateReq struct {
	g.Meta         `path:"/jobs/{id}" method:"put" tags:"Job" summary:"编辑任务调度配置"`
	Id             int64  `json:"id" v:"required|min:1#任务 ID 不能为空|任务 ID 非法"`
	CronExpr       string `json:"cronExpr" dc:"5 段 cron（分 时 日 月 周），按 UTC 求值"`
	Enabled        bool   `json:"enabled" dc:"false 表示停用，调度进程随后不再产生新记录"`
	TimeoutSeconds int    `json:"timeoutSeconds" dc:"执行超时（秒），10–3600"`
	OverlapPolicy  string `json:"overlapPolicy" dc:"skip（上次未结束则跳过本次）或 allow"`
	Remark         string `json:"remark" v:"max-length:255#备注最多255个字符"`
}

// UpdateRes returns the row in the shape the list uses, so the caller can refresh
// its table without a second request. An orphaned row keeps `orphaned=true`: the
// configuration is saved but the scheduler will not execute it until the code
// registers the task again.
type UpdateRes struct {
	Job JobItem `json:"job"`
}

// PreviewReq asks when an expression would fire, before it is saved. The editor
// has to show the answer without duplicating the cron rules in JavaScript, so the
// same parser that validates and runs the stored value answers here too.
type PreviewReq struct {
	g.Meta `path:"/jobs/preview" method:"get" tags:"Job" summary:"预览 cron 触发时间"`
	Cron   string `json:"cron" dc:"5 段 cron 表达式" v:"required#请输入 cron 表达式"`
}

type PreviewRes struct {
	NextRuns []string `json:"nextRuns" dc:"接下来三次触发时间（UTC）；表达式合法但五年内不再触发时为空"`
}

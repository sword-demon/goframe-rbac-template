package job

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	v1 "github.com/sword-demon/goframe-rbac-template/app/admin/api/job/v1"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/consts"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/middleware/response"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/authz"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/container"
	"github.com/sword-demon/goframe-rbac-template/app/admin/internal/service/reqctx"
)

// runPermissionCode guards the manual trigger. Running a task on demand is a
// capability of its own, separate from reading the schedule (spec decision 11), so
// an account may see the list without being able to start anything.
const runPermissionCode = "job:run"

// auditRunManual is the audit action of a manual trigger. It records that an
// operator asked for an execution, not how the execution turned out: results belong
// in sys_job_run, otherwise a waiting trigger alone would fill the audit table
// (spec decision 11).
const auditRunManual = "job.run.manual"

// Trigger queues one execution of a job and answers with the record it wrote.
//
// The admin does not run anything here: the scheduler claims the queued row the way
// it claims a cron tick (ADR-0023), so this request stays fast and the execution is
// observable in sys_job_run from the first moment.
func (c *ControllerV1) Trigger(ctx context.Context, req *v1.TriggerReq) (*v1.TriggerRes, error) {
	if err := authz.Require(ctx, runPermissionCode); err != nil {
		return nil, err
	}
	operator, ok := reqctx.UserFrom(ctx)
	if !ok {
		return nil, gerror.NewCode(consts.CodeTokenInvalid)
	}
	triggered, err := container.Job.Trigger(ctx, req.Id, operator.ID)
	if err != nil {
		return nil, err
	}
	run := triggered.Run
	// The audit row carries the request id on its own (the audit service reads it
	// from the context); the code and the run id are here because they are what
	// makes the entry readable without joining sys_job and sys_job_run.
	container.Audit.RecordFor(ctx, "job", auditRunManual, run.JobId, map[string]any{
		"jobCode":   run.JobCode,
		"runId":     run.Id,
		"requestId": reqctx.RequestID(ctx),
	})
	// A run record was created and its id is the answer, like every other create in
	// this API: 201 says the caller now owns a new resource to poll.
	response.SetCreated(ctx)
	return &v1.TriggerRes{
		Run:  toRunItem(run),
		Note: triggerNote(triggered.Enabled),
	}, nil
}

// triggerNote explains the one case where the answer differs from what the schedule
// would have done: an explicit manual run of a disabled job. It is worded as an
// acknowledgement, because the run really is queued.
func triggerNote(enabled bool) string {
	if enabled {
		return ""
	}
	return "任务已停用，本次为显式手动触发"
}

# app/job — scheduler process

Runs the tasks registered in `internal/task` and records every execution. It is a
separate process from `app/admin` so scaling the API never duplicates a task run
(ADR-0021).

## How a trigger becomes a record

1. `sys_job` holds one row per registered task (cron, enabled, timeout, overlap
   policy). A row is inserted with the registry's defaults when its code first
   appears; an existing row keeps the values an operator edited, and a row whose
   code no longer exists is marked `orphaned` and stops being scheduled (ADR-0022).
2. A cron tick only writes a `queued` row into `sys_job_run`. The claim loop then
   takes it with `SELECT … FOR UPDATE SKIP LOCKED`, marks it `running` with a lease,
   and executes the handler in its own goroutine under `context.WithTimeout`
   (ADR-0023).
3. The result is written back as `success`, `failure` or `timeout`, together with
   `started_at`/`finished_at`/`duration_ms`, and the job row gets its last-run
   summary. A panic becomes a `failure` carrying the panic value and the top stack
   frame only — never the task's arguments.

## Adding a task

Register a definition and ship a migration for its permission code:

```go
task.MustRegister(task.Definition{
	Code:           "system.heartbeat",
	Name:           "调度心跳",
	DefaultCron:    "* * * * *", // 5 fields, UTC
	DefaultTimeout: 60,          // seconds, clamped into [10, 3600]
	DefaultOverlap: consts.OverlapSkip,
	PermissionCode: "job:run",
	Handler:        func(ctx context.Context) (string, error) { return "alive", nil },
})
```

Only code can register a task: the database stores configuration, never a command,
a script or a URL.

## Running it

```bash
cd app/job
DATABASE_DSN='mysql:root:root@tcp(127.0.0.1:3307)/goframe_rbac?loc=UTC&parseTime=true' go run .
```

`make dao` regenerates `internal/dao`, `internal/model/do` and
`internal/model/entity` from the MySQL schema named in `hack/config.yaml`; never
edit those files by hand.

Probes listen on `:8100` (`scheduler.address`, overridden by `JOB_HTTP_ADDRESS`):

- `/healthz` — 200 while the process is alive.
- `/readyz` — 200 when the database answers and the scheduling loop has run within
  the last 30 seconds; 503 with the reason otherwise.

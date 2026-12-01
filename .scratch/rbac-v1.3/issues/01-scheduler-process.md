# 01: 调度进程与一条真实任务

**What to build:** 一个能独立运行的调度进程：代码注册的任务被数据库里的 cron 驱动执行，每次执行都留下可查的记录，进程本身可被判活。这是 v1.3 的 tracer bullet——从迁移到执行记录一次打通，后续票都在它上面生长。

**Blocked by:** None (can start immediately).

**Status:** resolved
**Category:** enhancement

- [x] 原 `job-template` 脚手架升级为 `app/job`（含构建入口、AGENTS.md 与 README 的指向），`go build ./...` 通过。
- [x] `000007_job` 在 MySQL 与 PostgreSQL 两个目录都有 up/down，建出任务配置表与执行记录表；`python3 hack/check-migration-parity.py` 通过。
- [x] 进程启动时按 `code` 把注册表补齐到配置表：缺失行按默认值插入，已有行保留运营改过的 cron 与启停状态；注册表里已不存在的库行标记为孤立且不再触发。
- [x] 每分钟触发的任务在两分钟内产生至少一条 `success` 执行记录，`trigger_type=schedule`，`started_at`/`finished_at`/`duration_ms` 非空。
- [x] 内置清理任务按 `job.retentionDays`（默认 30）删除过期的终态执行记录，`queued`/`running` 记录不受影响。
- [x] 进程暴露 `/healthz`（存活）与 `/readyz`（数据库可 ping 且调度循环 30 秒内有心跳）：正常时均 200，数据库不可用时 `/readyz` 返回 503 且日志说明原因。
- [x] 库中 cron 非法时进程告警并跳过该任务，不影响其它任务调度。
- [x] 单元测试覆盖 5 段 cron 翻译为执行器表达式、非法表达式拒绝、注册表重复 `code` 拒绝。

## Answer

- 脚手架 `app/job-template` 改名为 `app/job`（`main.go`、Makefile、kustomize、README 同步），硬编码的示例 cron 删除；`app/svc-template` 保持不动。`AGENTS.md` 的进程清单更新为 admin / job / seed 三入口。
- 预重构：`DATABASE_DSN` 的方言识别与 gdb 配置从 `app/admin/internal/boot` 抽到 `utility/db`（admin 改为转发，行为不变），因为 `app/job` 无法 import 另一个 app 的 `internal`。
- 迁移 `000007_job`（MySQL + PostgreSQL）：`sys_job`（`code` + `deleted_at` 唯一键、cron、enabled、timeout、overlap、orphaned、last_* 摘要）与 `sys_job_run`（触发类型、状态机、`operator_id`、`claimed_by`、`lease_expires_at`、`duration_ms`、错误与结果摘要），索引 `(job_id, queued_at)`、`(status, lease_expires_at)`。DAO/DO/entity 由 `gf gen dao` 从迁移后的库生成，未手改。
- 调度实现：`internal/task` 注册表（重复/空 code、nil handler 在 init 阶段拒绝）→ 启动时与 `sys_job` 对齐 → `internal/service/schedule` 把库里的 5 段 cron 校验并翻译成执行器 6 段（执行器会把 `61` 当分钟但永不触发，所以在翻译层就拒绝）→ 到点只写队列 → `internal/service/job` 每 2 秒用 `FOR UPDATE SKIP LOCKED` 认领、独立 goroutine + 超时执行、写终态并回写任务摘要。
- 内置任务：`system.heartbeat`（每分钟，证明链路）与 `system.job_runs.cleanup`（每天 03:00，按 `job.retentionDays` 清理，只删终态）。
- 健康端点：`:8100` 的 `/healthz` 与 `/readyz`（DB ping + 30 秒内调度心跳，否则 503 并说明原因）。

### 验证

- `gofmt -l app utility` 无输出；`go build ./...`、`go vet ./...`、`go test ./...` 通过；新增 `utility/db`、`app/job/internal/{task,schedule,service/job}` 单测通过。
- MySQL 8（全新容器、7 个迁移全应用）：`sys_job` 行数 2 = 注册任务数；`/healthz` 200、`/readyz` 200；130 秒内 3 条 `success`，`trigger_type=schedule`，三个时间字段非空，结束后 `claimed_by`/`lease_expires_at` 清空。
- 对齐规则：把 heartbeat 改成 `*/2 * * * *`/超时 45/`allow`、停用 cleanup、插入 `legacy.removed.task` → 重启后运营值保留，孤立行 `orphaned=1` 且不再调度；把 cron 改成 `61 * * * *` → 告警指名出错字段，另一个任务照常调度。
- 保留期：`job.retentionDays=1` 且造 2 天前的终态记录 → 清理删除 5 条终态，`running`/`queued` 未受影响。
- PostgreSQL 17（全新容器、7 个迁移全应用，`citext`/identity/smallint 已核对）：注册 2 个任务，`/healthz` 200、`/readyz` 200，心跳任务产生 `success` 记录（`trigger_type=schedule`，时间字段非空）。
- `python3 hack/check-migration-parity.py` 通过。

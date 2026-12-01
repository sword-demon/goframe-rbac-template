# 05: 立即执行

**What to build:** 管理员不必等到下一个周期，点一下就能让任务立刻跑一次，并能看到这次执行的进度、结果和发起者是谁。

**Blocked by:** 02, 03.

**Status:** resolved
**Category:** enhancement

- [x] 立即执行接口为指定任务写一条 `trigger_type=manual` 的 `queued` 记录并返回其标识。
- [x] 记录在 2 秒内被调度进程认领并走完 `queued → running → success`，`operator_id` 为当前管理员。
- [x] 任务正在运行时再次点执行，按重叠策略记 `skipped`（默认）或在允许并发时正常排队执行。
- [x] 权限码 `job:run` 落地：无权限的账号调用返回 403，且不留下记录。
- [x] 每次成功发起写一条 `job.run.manual` 审计，含操作者与请求 ID。
- [x] 前端任务列表提供「立即执行」按钮与结果回流（至少能看到本次记录进入 running 并最终成功或失败），无权限账号看不到按钮。

## Answer

- `POST /jobs/{id}/run`（`job:run`）只写一条 `sys_job_run`：`trigger_type=manual`、`status=queued`、`operator_id` 为当前管理员、`job_code` 取自配置行，返回该记录供前端轮询。请求内不执行任何任务，执行仍由调度进程按队列认领（ADR-0023）。
- 边界：未知/已删任务 404；注册表已不认识的孤立行 422（调度进程只会把它判失败）；**停用的任务仍可手动执行**（操作者显式要求），响应里带 `note` 说明。
- 权限与审计：无 `job:run` 返回 403 且不产生记录、不写审计；成功发起写 `job.run.manual`，detail 含 `jobCode` 与 `runId`，带请求 ID；返回 201。
- 调度侧确认并加测：认领按 `status` 而非触发类型，终态写入不碰 `trigger_type`/`operator_id`；`TestManualTriggerIsClaimedAndKeepsItsOrigin` 证明手动行被认领后仍保留来源，`TestManualTriggerHonoursTheOverlapPolicy` 证明运行中再次手动触发记为 `skipped` 且保留发起人。
- 种子追加 `job:run`（列表末尾，幂等）。
- 前端 `JobRunAction`：每行一个按钮，无权限不渲染；点击后轮询该记录（30 次 × 1 秒），显示排队中/执行中，终态展示 success/failure/timeout 或 `skipped` 及重叠原因，并刷新该行的上次执行摘要。

### 验证

- 集成套件：admin MySQL `ok 87.1s`、PostgreSQL `ok 77.2s`（403 + 拒绝审计、404、422 孤立行、停用可执行、记录字段、审计、种子幂等）；job MySQL/PostgreSQL 各 12 个场景全过。
- 前端：`vue-tsc --noEmit` 通过、58 个用例通过、`vite build` 通过。
- 端到端（MySQL + admin + job 同一库）：`POST /jobs/1/run` → run 1 → `success | operator 1 | manual`，数秒内完成；同一时间窗口的定时任务也在 11:30 正常产生 `schedule` 记录。

### 过程中修掉的问题

- **ticket 03 的一个真实缺陷**：job 端点用 `gtime.Format(GoLayout)` 格式化时间，`gtime` 用的是自己的 `Y-m-d H:i:s` 方言，结果所有 `queuedAt`/`startedAt`/`finishedAt`/`nextRuns` 都输出成字面量 `"2006-01-02 15:04:05"`。改为 `gtime.Layout(...)` 后修复，ticket 03 的列表预览也随之恢复正常。
- 手动执行用例把「认领已释放」判成了失败（`claimed_by == ""` 才报错），条件写反了；同时用例预置的 `running` 行会污染后续场景，已由队列清理修复。

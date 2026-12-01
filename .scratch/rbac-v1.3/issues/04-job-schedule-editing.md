# 04: 调度配置可运维

**What to build:** 管理员可以在界面上改一个任务的 cron、启停、超时与重叠策略，改完立刻生效且留下审计痕迹，不用为改一行表达式发版。

**Blocked by:** 03.

**Status:** resolved
**Category:** enhancement

- [x] 更新接口可修改 cron、启停、超时、重叠策略与备注；返回更新后的配置。
- [x] cron 按 5 段标准表达式校验，非法值返回 422 并说明哪一位不合法；超时限制在 10–3600 秒。
- [x] 保存后调度进程在 2 秒内按新 cron 重排：改为每分钟触发的任务在两分钟内出现新的 schedule 记录；停用的任务不再产生新记录。
- [x] 每次成功更新写一条 `job.update` 审计，含操作者与请求 ID；失败的校验不写审计。
- [x] 前端编辑抽屉可改上述字段，cron 输入旁给出下次 3 次触发时间预览；无 `job:update` 的账号看不到编辑入口。

## Answer

- **调度进程改为持续对齐**：原来只在启动时建一次 cron 条目，保存后不生效。现在 `app/job` 每 2 秒做一次 `Reconcile`——新增行注册、表达式变更重注册、停用或孤立行移除、非法表达式只告警并摘掉自己那一条，其余任务不受影响；对齐跑在独立 goroutine 上，不阻塞认领循环。
- **管理接口**：`PUT /jobs/{id}`（`job:update`）可改 `cronExpr`/`enabled`/`timeoutSeconds`/`overlapPolicy`/`remark`，响应直接返回刷新后的行（含 `nextRuns`），省掉二次请求；未知 id 返回 404；孤立行仍可编辑但在响应里标注，便于界面提示。校验失败 422 并指名出错字段（`minute`/`day of week`/`timeoutSeconds`/`overlapPolicy`）。
- 新增 `GET /jobs/preview?cron=`（`job:update`）返回任意表达式的未来三次触发时间，编辑器不再用 JavaScript 重写一套 cron 解析。
- 审计：每次成功更新写 `job.update`，detail 记录每个变更字段的 `from`/`to`；校验失败不写。
- 种子追加 `job:update`（追加在动作列表末尾，已有库的排序值不变）。
- 前端新增 `JobEditDialog`：五个字段、cron 输入防抖 300ms 调预览接口、过期响应丢弃、非法表达式就地提示、孤立行给出警告；无权限不显示编辑入口。

### 验证

- `gofmt`、`go build ./...`、`go vet ./...`、`go vet -tags integration ./app/...`、`go test ./...` 通过。
- 集成套件：admin MySQL `ok 87.1s`、PostgreSQL `ok 77.2s`；job MySQL `ok 44.2s`、PostgreSQL `ok 86.9s`（含 `TestReconcileFollowsSysJobEdits` 与 `TestReconciledScheduleFiresWithoutRestart`——后者在不重启的前提下，启用后一分钟边界内确实产生 schedule 记录）。
- 覆盖率：聚合 73.3%，`internal/service/job` 91.5%，23 条逐包底线全过。
- 前端：`vue-tsc --noEmit` 通过、58 个 Vitest 用例通过、`vite build` 通过。
- 端到端（MySQL + admin + job 同一库）：改前 `nextRuns=[11:30:00]`；`PUT` 成 `*/2 * * * *` 后响应 `next=[11:30, 11:32, 11:34]`；随后 11:30 出现 `schedule` 记录且状态 `success`。

### 过程中修掉的问题

- `job_update_test` 断言用第一次更新的响应 request id 去比对「最新一条」审计行，而用例本身有两次更新；改为读取最早那条（它正是断言描述的那次变更）。
- 调度集成套件之间共享一个库，前一场景遗留的 `queued`/`running` 行会被下一场景的 runner 认领：记录数与调用次数漂移、预置的 `running` 行让下一个重叠用例直接变 `skipped`。现在注入型 helper（`enqueue`/`enqueueManual`/`plantRunning`/`reconcileOnce`）在场景结束时清空队列。

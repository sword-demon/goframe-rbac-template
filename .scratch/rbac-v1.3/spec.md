# RBAC Admin v1.3 规格：定时任务调度

Status: resolved
Category: enhancement

## Problem Statement

模板卖点里的「任务调度」目前没有落地实现：

- `app/job-template` 只是 `gf init` 生成的骨架，跑一个硬编码的 `* * * * * *` 示例任务，没有任务模型、没有执行记录、没有管理入口。
- admin 现有的周期性工作（过期令牌清理、审计清理）是进程内 `time.NewTicker`：admin 一旦多副本部署，同一件事会被每个副本各做一遍，且失败只进日志。
- 业务方想在模板上挂自己的任务，只能改 admin 的 `cmd.go`，没有权限点、没有审计、没有可见的执行历史。

结果：模板能演示「有定时任务」，但不能交付「可运维的定时任务」。

## Solution

- 新增 **`app/job`** 进程（由 `app/job-template` 升级而来，原脚手架删除），独占调度与执行；admin 只做管理面。
- 任务由 **代码注册表** 声明（`code`、名称、默认 cron、超时、重叠策略、权限码、Handler），调度配置与执行记录落库：`sys_job`、`sys_job_run`。
- **执行记录即队列**：cron 到点与「立即执行」都写 `queued` 记录，job 进程用 `SELECT … FOR UPDATE SKIP LOCKED` 认领，持租约执行；同一任务未结束时新触发默认记 `skipped`。
- 权限码 `job:list` / `job:update` / `job:run`；配置变更与手动触发写审计，执行结果只进执行记录。
- 前端新增「系统监控 → 任务调度」（列表、编辑、立即执行）与执行记录页。
- Compose 增加 `job` 服务与健康检查；CI 双库矩阵覆盖调度集成测试。

## User Stories

1. As a 运维, I want 任务在独立进程里跑, so that 扩容 admin 不会让同一任务重复执行。
2. As a 运维, I want job 进程有健康检查, so that Compose 能判断它是否真的活着并报出就绪状态。
3. As a 运维, I want 执行记录能按任务、状态、时间筛选, so that 出问题时不用翻容器日志。
4. As a 运维, I want 崩溃或超时的执行被标成失败并保留原因, so that 失败不会被下一次成功覆盖掉。
5. As a 管理员, I want 在界面上改 cron、启停任务、调超时, so that 不用为了改一行表达式发版。
6. As a 管理员, I want 立即执行一次任务, so that 不用等到下一个周期验证配置。
7. As a 管理员, I want 看到每个任务上次结果和耗时, so that 一眼看出哪个任务在拖后腿。
8. As a 管理员, I want 没有 `job:update`/`job:run` 的人改不了也跑不了, so that 调度能力不被随手滥用。
9. As a 安全负责人, I want 任务只能来自代码注册表, so that 管理后台不存在远程执行命令或脚本的入口。
10. As a 安全负责人, I want 配置变更与手动执行进审计, so that 「谁把任务关了」可追溯。
11. As a 二次开发者, I want 加一个任务只需要注册一个函数并写一条迁移, so that 不用碰调度内核。
12. As a 二次开发者, I want 调度内核在 MySQL 与 PostgreSQL 上行为一致, so that 换库不影响任务。
13. As a 审计员, I want 执行记录按保留期自动清理, so that 表不会无限增长。

## Implementation Decisions

1. **执行位置**：`app/job`（独立进程）；admin 不执行任务（ADR-0021）。`app/job-template` 升级为该进程并删除，`app/svc-template` 保留。
2. **任务来源**：仅代码注册表（ADR-0022）。注册表项含 `Code`（稳定标识，如 `system.job_runs.cleanup`）、`Name`、`DefaultCron`、`DefaultTimeout`、`DefaultOverlap`、`PermissionCode`、`Handler`。
3. **注册表与库对齐**：job 进程启动时按 `code` 补齐 `sys_job` 缺失行（写默认 cron/超时/策略，`enabled=true`），已有行只保留运营值；注册表中不存在的库行置 `orphaned=1`，不再调度，界面上单独标识。
4. **表结构**：
   - `sys_job`：`id`、`code`（唯一，含 `deleted_at` 的唯一键，沿用 ADR-0008 哨兵）、`name`、`cron_expr`、`enabled`、`timeout_seconds`、`overlap_policy`、`orphaned`、`last_run_at`、`last_status`、`last_duration_ms`、`remark`、时间戳。
   - `sys_job_run`：`id`、`job_id`、`job_code`、`trigger_type`（`schedule`/`manual`）、`status`（`queued`/`running`/`success`/`failure`/`skipped`/`timeout`）、`operator_id`（手动触发时非空）、`queued_at`、`started_at`、`finished_at`、`duration_ms`、`claimed_by`、`lease_expires_at`、`attempt`、`error_message`、`result_summary`、`created_at`；索引 `(job_id, queued_at)`、`(status, lease_expires_at)`。
5. **认领语义**（ADR-0023）：job 进程每 2 秒轮询 `status='queued'` 且未被租约占用的记录，在事务内 `SELECT … FOR UPDATE SKIP LOCKED LIMIT n`，置 `running` + `claimed_by=<hostname/pid>` + `lease_expires_at=now+max(timeout,60s)`；执行结束写终态并清租约。租约过期的 `running` 记录由任一实例改记为 `failure`（`error_message="lease expired"`）后再按新记录重试。
6. **重叠策略**：认领前检查同 `job_id` 是否存在 `running` 记录；存在时本次写 `skipped`（`result_summary="overlap"`，不计入失败），`overlap_policy=allow` 时照常执行。默认 `skip`。
7. **cron 语义**：库中存 **5 段标准 cron**（分 时 日 月 周），按 **UTC** 求值，最小粒度 1 分钟；job 进程翻译为 gcron 的 6 段表达式（秒位固定 `0`）。保存时由 admin 用同一份解析器校验，非法表达式返回 422；job 进程启动时对库中非法表达式告警并跳过该任务。
8. **执行与隔离**：每次执行独立 goroutine + `context.WithTimeout`；`panic` 由 recover 转 `failure`，只记录 panic 值与栈顶函数，不记录参数与敏感值。`timeout_seconds` 取值 `[10, 3600]`，默认 300。
9. **内置任务**：`system.job_runs.cleanup`（按 `job.retentionDays`，默认 30 天，每天 03:00 UTC 清理终态记录）。其余业务任务由使用方注册；admin 既有的令牌/审计 ticker 不在本期迁移范围（跨 app 共享包另行评估）。
10. **管理 API**（`/api/v1`）：
    - `GET /jobs`：注册表元信息 + 调度配置 + 最近一次执行摘要，分页。
    - `PUT /jobs/{id}`：改 `cron_expr`、`enabled`、`timeout_seconds`、`overlap_policy`、`remark`。
    - `POST /jobs/{id}/run`：写一条 `trigger_type=manual` 的 `queued` 记录并返回其 id。
    - `GET /jobs/runs`：按 `jobId`、`status`、`from`、`to` 过滤，分页，倒序。
    - `GET /jobs/runs/{id}`：单条详情（含 `error_message`）。
11. **权限与审计**：`job:list`（列表与执行记录）、`job:update`（改配置/启停）、`job:run`（立即执行）。配置变更写 `job.update`、手动触发写 `job.run.manual`，均带 `request_id`；执行结果不写审计，避免一次调度刷满审计表。
12. **前端**：`web/src/views/monitor/job/`（列表 + 编辑抽屉 + 立即执行）与 `.../runs/`（执行记录，支持筛选与详情）；菜单挂在「系统监控」下，按钮用 `v-permission` 控制；cron 输入提供常用表达式提示与「下次 3 次触发时间」预览。
13. **健康检查**：job 进程暴露 `:8100` 的 `/healthz`（进程存活）与 `/readyz`（DB 可 ping 且调度循环 30 秒内有心跳），Compose 健康检查用 `/readyz`。
14. **部署**：`app/admin/Dockerfile` 增加 `job` 二进制产物（或新增同源 Dockerfile），`docker-compose.yml` 与 `docker-compose.postgres.yml` 增加 `job` 服务（依赖 `migrate`/`seed` 完成），kustomize base 增加 job deployment。
15. **方言**：迁移按 `manifest/sql/mysql` 与 `manifest/sql/postgres` 双写，版本 `000007_job`；认领 SQL 只用两库都支持的 `FOR UPDATE SKIP LOCKED`；时间列统一 UTC；`cron_expr`、`status` 等枚举列用 `VARCHAR` + 应用侧校验，不用数据库 ENUM。

## Testing Decisions

- **单元**（`app/job/internal/service/schedule`）：cron 5→6 段翻译与校验、注册表重复 `code` 拒绝、重叠决策矩阵、超时边界与 panic 转换、`orphaned` 过滤。
- **集成**（新增 `app/job/integration`，沿用 `TEST_DATABASE_DSN` scheme 选择方言与迁移目录）：两个调度实例并发认领同一 `queued` 记录只执行一次；`running` 期间新触发记 `skipped`；`allow` 策略下并发执行；panic 与超时分别记 `failure`/`timeout`；租约过期被接管并原记录记 `failure`；手动触发从 `queued` 走到 `success` 且 `operator_id` 正确。
- **admin 侧**：API 权限（三个权限码的 403 矩阵）、422 非法 cron、审计写入，走现有 `app/admin/integration` 套件。
- **前端**：列表渲染、编辑提交、按钮权限的 vitest 用例；`npm run build` 不受影响。
- **覆盖率**：`app/job/internal/service/` 纳入现有门禁，`hack/coverage-baseline.txt` 增加对应底线；`internal/service` 聚合线不变。

## 验收口径

1. **进程**：`go run ./app/job` 启动后输出注册任务数；`/healthz` 200、`/readyz` 200；停库后 `/readyz` 503 且日志说明原因。
2. **注册表对齐**：首次启动后 `sys_job` 行数 = 注册任务数；改过 `cron_expr` 重启不被覆盖；注册表删掉任务后该行 `orphaned=1` 且不再触发。
3. **定时触发**：`* * * * *` 的任务在两分钟内产生至少一条 `success` 记录，`trigger_type=schedule`，`started_at`/`finished_at`/`duration_ms` 均非空。
4. **手动触发**：`POST /jobs/{id}/run` 返回 id，2 秒轮询内记录从 `queued` 变 `running` 再到 `success`，`operator_id` 为当前管理员。
5. **重叠**：任务执行 5 秒期间连续触发两次，第二次记 `skipped` 且 `sys_job_run` 中同 `job_id` 同时 `running` 的记录始终 ≤1；`overlap_policy=allow` 时为 2。
6. **多副本**：两个 job 进程同时运行，同一 `queued` 记录只被一方认领，重复执行 0 次。
7. **失败与超时**：panic 的任务记 `failure` 且 `error_message` 含 panic 摘要；超时任务记 `timeout` 并在 `timeout_seconds` 附近结束；两者都不影响后续调度。
8. **租约恢复**：手动把一条 `running` 记录的 `lease_expires_at` 改到过去，60 秒内该记录变 `failure` 且任务重新可调度。
9. **权限与审计**：无 `job:run` 的账号调用立即执行返回 403；`job:update` 与 `job.run.manual` 各产生一条审计记录，含 `request_id`。
10. **cron 校验**：`PUT /jobs/{id}` 传 `61 * * * *` 返回 422；传 `*/5 * * * *` 成功且下次触发时间为 5 分钟边界（UTC）。
11. **保留清理**：把 `job.retentionDays` 设为 1，造 2 天前的终态记录，执行清理任务后被删除，`running`/`queued` 记录不受影响。
12. **双库**：`make test-integration` 与新的 job 集成测试在 MySQL 8 与 PostgreSQL 17 上均通过；`python3 hack/check-migration-parity.py` 通过。
13. **前端**：任务列表、编辑、立即执行、执行记录筛选在浏览器可用；无权限账号看不到按钮；`npm run build` 与 `npm run test` 通过。

## Out of Scope

- 失败告警（webhook/邮件）与自动重试、退避策略（v1.4 候选）
- 任务依赖编排（DAG）、任务分片、时间窗限流
- HTTP 回调、shell 命令、动态脚本类型任务（ADR-0022 明确排除）
- 秒级/亚秒级调度、分布式调度平台化（etcd/raft）
- 把 admin 现有的令牌/审计 ticker 迁入调度器
- 任务执行器独立水平拆分的多队列/多优先级

## Further Notes

- 为什么不用 gcron 直接执行：gcron 是进程内定时器，多副本会重复触发；本设计让 gcron 只负责「到点写队列」，执行交给认领循环，于是定时触发与手动触发共用一条路径。
- 轮询间隔 2 秒是延迟与数据库压力的折中；记录量按「任务数 × 触发频率」增长，靠保留期清理，不需要额外的分区或归档。
- `sys_job_run` 同时承担队列与审计的双重角色：终态记录是排障证据，`queued`/`running` 是进行中的工作项。保留期只清终态。
- 迁移版本号 `000007_job`，MySQL 与 PostgreSQL 两个目录同版本；DDL 需避开 `ENGINE`/`COLLATE`/`ON UPDATE`，标识列在 PostgreSQL 用 `CITEXT` + `CHAR_LENGTH` CHECK（沿用 ADR-0016、ADR-0019）。
- 路由前缀建议 `/api/v1/jobs`，与既有 `resource:action` 权限码风格一致；前端菜单归入「系统监控」，与审计日志同级。

## Comments

> *This was generated by AI during triage.*

### Triage Note — 2026-12-01

**Category:** enhancement

**State:** approved. `Status:` moved from `draft（待评审）` to `resolved`; the spec is the accepted contract for v1.3 and its text is unchanged.

**What we've established so far:**

- Tickets 01–05 (scheduler process, multi-replica and failure semantics, admin read-only API, schedule editing, manual run) are delivered and `resolved`.
- The implementation decisions are already recorded as ADR-0021 (dedicated job process), ADR-0022 (code registry) and ADR-0023 (runs queue in `sys_job_run`). The spec references them; nothing needs rewriting.
- Tickets 06 (deployment and CI) and 07 (docs and acceptance) are the remaining work. Both are `ready-for-agent` and now carry agent briefs.
- A codebase check for those two found no existing implementation that would make them `wontfix`: the Compose stack has no job service, the job app still carries the scaffold container recipe and the scaffold kustomize manifests, the coverage gate measures only the admin app, the smoke script never observes the scheduler, and the roadmap, testing guide, deployment guide and README do not mention the job process.

**Still open:**

- Ticket 06 has to land before 07: the roadmap only moves v1.3 to delivered once the deployment path is real.

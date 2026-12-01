# 01: 调度进程与一条真实任务

**What to build:** 一个能独立运行的调度进程：代码注册的任务被数据库里的 cron 驱动执行，每次执行都留下可查的记录，进程本身可被判活。这是 v1.3 的 tracer bullet——从迁移到执行记录一次打通，后续票都在它上面生长。

**Blocked by:** None (can start immediately).

**Status:** ready-for-agent

- [ ] 原 `job-template` 脚手架升级为 `app/job`（含构建入口、AGENTS.md 与 README 的指向），`go build ./...` 通过。
- [ ] `000007_job` 在 MySQL 与 PostgreSQL 两个目录都有 up/down，建出任务配置表与执行记录表；`python3 hack/check-migration-parity.py` 通过。
- [ ] 进程启动时按 `code` 把注册表补齐到配置表：缺失行按默认值插入，已有行保留运营改过的 cron 与启停状态；注册表里已不存在的库行标记为孤立且不再触发。
- [ ] 每分钟触发的任务在两分钟内产生至少一条 `success` 执行记录，`trigger_type=schedule`，`started_at`/`finished_at`/`duration_ms` 非空。
- [ ] 内置清理任务按 `job.retentionDays`（默认 30）删除过期的终态执行记录，`queued`/`running` 记录不受影响。
- [ ] 进程暴露 `/healthz`（存活）与 `/readyz`（数据库可 ping 且调度循环 30 秒内有心跳）：正常时均 200，数据库不可用时 `/readyz` 返回 503 且日志说明原因。
- [ ] 库中 cron 非法时进程告警并跳过该任务，不影响其它任务调度。
- [ ] 单元测试覆盖 5 段 cron 翻译为执行器表达式、非法表达式拒绝、注册表重复 `code` 拒绝。

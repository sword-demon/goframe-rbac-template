# 02: 多副本安全与失败语义

**What to build:** 调度进程可以横向扩容：同一次触发只会被一个实例认领执行；任务还在跑时再次触发被记为跳过而不是堆叠；崩溃、超时、panic 都会落成明确的终态记录，且不会让任务永久卡死。

**Blocked by:** 01.

**Status:** ready-for-agent

- [ ] 两个调度实例同时运行，同一 `queued` 记录只被一方认领，重复执行次数为 0。
- [ ] 执行期为 5 秒的任务在运行期间再次触发时，新记录为 `skipped`，且同一任务同时 `running` 的记录始终不超过 1 条。
- [ ] `overlap_policy=allow` 的任务允许并发执行，同时 `running` 记录为 2 条。
- [ ] 任务 panic 记为 `failure`，`error_message` 含 panic 摘要与栈顶函数，不含任务参数或敏感值。
- [ ] 超过 `timeout_seconds` 的执行记为 `timeout`，结束时间落在超时阈值附近，且不影响后续调度。
- [ ] 把一条 `running` 记录的租约改到过去后，60 秒内该记录变 `failure`（原因可读），任务重新可被调度。
- [ ] 新增 job 侧集成测试（同一 DSN 约定选择方言与迁移目录），上述场景在 MySQL 8 与 PostgreSQL 17 上均通过。

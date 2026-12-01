# 02: 多副本安全与失败语义

**What to build:** 调度进程可以横向扩容：同一次触发只会被一个实例认领执行；任务还在跑时再次触发被记为跳过而不是堆叠；崩溃、超时、panic 都会落成明确的终态记录，且不会让任务永久卡死。

**Blocked by:** 01.

**Status:** resolved
**Category:** enhancement

- [x] 两个调度实例同时运行，同一 `queued` 记录只被一方认领，重复执行次数为 0。
- [x] 执行期为 5 秒的任务在运行期间再次触发时，新记录为 `skipped`，且同一任务同时 `running` 的记录始终不超过 1 条。
- [x] `overlap_policy=allow` 的任务允许并发执行，同时 `running` 记录为 2 条。
- [x] 任务 panic 记为 `failure`，`error_message` 含 panic 摘要与栈顶函数，不含任务参数或敏感值。
- [x] 超过 `timeout_seconds` 的执行记为 `timeout`，结束时间落在超时阈值附近，且不影响后续调度。
- [x] 把一条 `running` 记录的租约改到过去后，60 秒内该记录变 `failure`（原因可读），任务重新可被调度。
- [x] 新增 job 侧集成测试（同一 DSN 约定选择方言与迁移目录），上述场景在 MySQL 8 与 PostgreSQL 17 上均通过。

## Answer

- 重叠判定放在认领阶段：同一轮里先把本事务已认领的 `running` 计入，再按 `overlap_policy` 决定——`skip`（默认）把该条写成 `skipped`、`result_summary="overlap"`、`duration_ms=0`；`allow` 照常执行。跳过的记录不覆盖 `sys_job.last_*`，摘要继续反映真正在跑的那次执行。设置查询合并为每轮一次（`timeout_seconds` + `overlap_policy`），不再是每个任务一次。
- 租约接管：每轮认领先执行 `reclaimExpired()`，把 `lease_expires_at` 已过期的 `running` 记录改为 `failure`/`lease expired`，`duration_ms` 由 `started_at` 推算，并回写任务摘要；释放后的任务在同一轮即可被认领。
- 终态写入改为 compare-and-set（`WHERE id = ? AND status = 'running'`）：租约被判死之后才跑完的执行不会覆盖接管记录，而是记一条 warning 说明结果作废。
- 终态写入改用脱离取消的限时上下文（5 秒）：进程关闭时已经在跑的任务仍能落库，不再留一条 `running` 等租约过期。
- 新增 `app/job/integration`（构建标签 `integration`）：按 DSN scheme 选方言，MySQL 建一次性 database，PostgreSQL 建 `it_*` schema + `search_path`（`citext` 处理与 admin 侧一致），按目录应用迁移，结束删除并断言无残留。用例覆盖跨实例独占、两种重叠策略、panic、超时、租约接管、迟到结果竞争。
- `hack/test-integration.sh` 增加可选的第二个位置参数（套件路径，默认仍是 admin 套件），`app/job/Makefile` 增加 `test-integration` / `test-integration-pg`；`hack/test-coverage.sh` 与 admin 的调用方式不受影响。

### 验证

- `gofmt -l app utility` 无输出；`go build ./...`、`go vet ./...`、`go vet -tags integration ./app/job/...`、`go test ./...` 通过。
- `make test-integration`（MySQL 8）8/8 通过（46.0s）；`make test-integration-pg`（PostgreSQL 17）8/8 通过（38.9s）。场景：12 条队列记录跨两个 runner 恰好各执行一次；5 秒任务重复触发得 1 success + 1 skipped 且并发 `running` 峰值 1；`allow` 策略峰值 2；panic 记 `failure`（`error_message` 含 `panic:` 与栈顶函数，无任务参数）；超时 10.007s 对 10s 限制并记 `timeout`；预置过期租约记录在一次轮询内变 `failure`/`lease expired`（`duration_ms` 由 `started_at` 推算），随后同任务的新队列记录正常执行；迟到结果不覆盖接管记录。
- admin 集成套件经同一脚本重跑通过（80.2s），脚本改动无回归。
- `python3 hack/check-migration-parity.py`、`python3 hack/check-ci-contract.py` 通过；脚本启动的容器为 `--rm` 一次性容器，无残留。

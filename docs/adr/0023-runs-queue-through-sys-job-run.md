# 执行记录即队列，默认禁止重叠

每次触发（cron 到点或管理员立即执行）先写一条 `sys_job_run` 的 `queued` 记录，由 job 进程用 `SELECT … FOR UPDATE SKIP LOCKED` 认领为 `running` 并持租约执行，结束写 `success`/`failure`/`timeout`。同一任务已有未结束记录时，新触发记 `skipped`（默认策略，可配 `allow`）。代价是 cron 到点与真正执行之间有一个轮询间隔，执行中崩溃要靠租约过期才发现；收益是手动触发与定时触发走同一条路径、多副本只有一个实例认领、重叠与超时都能在数据里查证而不是只出现在日志里。

# 种子数据与查询保持方言无关

种子数据继续使用 Go 命令与 DAO「查后插」；唯一的大批量数据（行政区划 3347 行）从 MySQL 专用 `regions.sql` 改为内嵌 CSV，由方言助手写入：PostgreSQL 用 `INSERT ... ON CONFLICT (code) DO NOTHING`，MySQL 用 `ON DUPLICATE KEY UPDATE code = code`（不用 `INSERT IGNORE`，避免把截断等错误降级为警告）。种子仍是 `go run ./cmd/seed` 一次性命令，不改为编号迁移。

应用代码不出现方言专属函数：登录失败窗口保留可移植的外层 SQL，`sys_audit_log.detail` 中的 `reason` 过滤移到 Go 侧解析；集成测试同样在 Go 侧断言。`detail` 在 MySQL 为 `JSON`、PostgreSQL 为 `JSONB`，应用以字符串读写；若驱动拒绝 string→jsonb 参数，只在审计写入点使用 `CAST(? AS JSONB)` 兜底。未采用维护两份 `regions.sql`（3347 行重复、易漂移），也未给 `detail` 拆出独立列（改 schema、收益低）。

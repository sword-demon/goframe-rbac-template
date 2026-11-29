# 软删除使用整数哨兵值

业务表使用 `deleted_at BIGINT NOT NULL DEFAULT 0`，0 表示未删除，删除时写入 Unix 时间戳；唯一索引包含 `deleted_at`，例如 `(username, deleted_at)`。MySQL 唯一索引把 `NULL` 视为互不相等，使用 `NULL` 软删除会让重复用户名在未删除状态下也能插入；整数哨兵避免该问题。代价是删除时间精度为秒、同一秒重复删除同一唯一值可能冲突；收益是唯一约束在软删除后仍然可靠。

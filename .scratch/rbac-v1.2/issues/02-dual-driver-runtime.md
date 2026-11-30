# 02: 双驱动运行时与方言无关查询

**What to build:** 同一个 `admin` 与 `seed` 二进制同时包含 MySQL 与 PostgreSQL 驱动，`DATABASE_DSN` 的 scheme 决定方言；业务代码不出现方言专属函数，两库的行为差异只在驱动/DSN 层处理。

**Blocked by:** 01.

**Status:** ready-for-agent

- [ ] `admin` 与 `seed` 都导入 mysql、pgsql 两个 contrib 驱动；`mysql:` DSN 与 `pgsql:` DSN 均可启动，未设置时沿用 `config.yaml` 的 MySQL。
- [ ] PostgreSQL 会话时区固定 UTC（以驱动接受的 DSN 参数为准），MySQL 继续 `loc=UTC&parseTime=true`。
- [ ] `dberr.IsDuplicateKey` 同时识别 MySQL 1062 与 PostgreSQL `23505`，所有唯一冲突路径返回 `409`。
- [ ] 登录失败窗口的 `reason` 过滤从 SQL 移到 Go 侧：仍按「最近一次成功之后的失败记录 + 15 分钟窗口」计数，`JSON_EXTRACT`/`JSON_UNQUOTE` 从应用与测试中消失。
- [ ] `sys_audit_log.detail` 以字符串写入并读回；若 PG 驱动拒绝 string→jsonb，只在审计写入点使用 `CAST(? AS JSONB)`。
- [ ] `go test ./...` 与 MySQL 集成测试保持通过；新增 `dberr` 对 PG 错误码的单元测试。

## Answer

（实现后补充）

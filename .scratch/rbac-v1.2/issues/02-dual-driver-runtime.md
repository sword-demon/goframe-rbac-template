# 02: 双驱动运行时与方言无关查询

**What to build:** 同一个 `admin` 与 `seed` 二进制同时包含 MySQL 与 PostgreSQL 驱动，`DATABASE_DSN` 的 scheme 决定方言；业务代码不出现方言专属函数，两库的行为差异只在驱动/DSN 层处理。

**Blocked by:** 01.

**Status:** resolved
**Category:** enhancement

- [x] `admin` 与 `seed` 都导入 mysql、pgsql 两个 contrib 驱动；`mysql:` DSN 与 `pgsql:` DSN 均可启动，未设置时沿用 `config.yaml` 的 MySQL。
- [x] PostgreSQL 会话时区固定 UTC（以驱动接受的 DSN 参数为准），MySQL 继续 `loc=UTC&parseTime=true`。
- [x] `dberr.IsDuplicateKey` 同时识别 MySQL 1062 与 PostgreSQL `23505`，所有唯一冲突路径返回 `409`。
- [x] 登录失败窗口的 `reason` 过滤从 SQL 移到 Go 侧：仍按「最近一次成功之后的失败记录 + 15 分钟窗口」计数，`JSON_EXTRACT`/`JSON_UNQUOTE` 从应用与测试中消失。
- [x] `sys_audit_log.detail` 以字符串写入并读回；若 PG 驱动拒绝 string→jsonb，只在审计写入点使用 `CAST(? AS JSONB)`。
- [x] `go test ./...` 与 MySQL 集成测试保持通过；新增 `dberr` 对 PG 错误码的单元测试。

## Answer

- `admin` 与 `cmd/seed` 同时 `_` 导入 `mysql` 与 `pgsql` contrib 驱动；方言由 `DATABASE_DSN` 的 scheme 决定，未设置时仍走 `config.yaml` 的 MySQL 组。
- `boot.ConfigureDatabase` 新增 `normalizeDSN`：只对 `pgsql:` 链接追加/覆盖 `timezone=UTC`；切分 `?` 时先跳过 `(host:port)` 地址段，避免密码里的 `?` 被误判，已有 `timezone` 参数则覆写而非重复追加。MySQL 链接原样透传（继续 `loc=UTC&parseTime=true`）。
- `dberr.IsDuplicateKey` 同时识别 MySQL `1062` 与 PostgreSQL `23505`（`errors.As` 到 `*pq.Error`），唯一冲突仍统一返回 `409`。
- 登录失败窗口的 `reason` 过滤从 SQL 移到 Go：`recentInvalidPasswordFailures` 先取「最近一次成功」的最大 `id`，再取 15 分钟窗口内该 id 之后的 failure 行，`countInvalidPasswordFailures` 用 `json.Unmarshal` 解析 `detail.reason` 计数；语义与原来的子查询一致。`JSON_EXTRACT`/`JSON_UNQUOTE` 在 `app/` 与测试中已清零。
- 审计 `detail` 仍由 `audit.Record` 以 JSON 字符串写入、读回走 Go 侧解析；本票未引入 `CAST(? AS JSONB)`——PG 侧 string→jsonb 是否被拒由票 04 的「`detail` 写入并读回」用例判定，若被拒只在审计写入点加 CAST。
- 证据：`go build ./...`、`go vet ./...`、`go test ./...` 通过（11 个测试包全绿，含新增 `boot` 的 DSN 归一化用例与 `dberr` 的 PG 错误码用例）；PG 实库行为随票 04 的跨库集成用例验证。

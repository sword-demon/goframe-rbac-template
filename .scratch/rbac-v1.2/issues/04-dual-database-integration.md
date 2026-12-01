# 04: 双库集成测试与本地命令

**What to build:** 同一套 `integration` 包按 `TEST_DATABASE_DSN` 的 scheme 在 MySQL 8 与 PostgreSQL 17 上运行；PostgreSQL 使用独立 schema 隔离，运行结束不残留；开发者用一条 make 命令即可本地跑 PG。

**Blocked by:** 02, 03.

**Status:** resolved
**Category:** enhancement

- [x] `TestMain` 按 scheme 选择驱动、迁移目录和隔离方式：MySQL 建随机 database，PostgreSQL 建随机 `it_*` schema 并通过 `search_path` 隔离，结束后 `DROP SCHEMA ... CASCADE`。
- [x] PostgreSQL DSN 追加的隔离参数以驱动实际接受的写法为准；缺少 `TEST_DATABASE_DSN` 时明确失败并给出命令提示。
- [x] `hack/test-integration.sh` 接受方言参数（默认 mysql）；`app/admin/Makefile` 新增 `make test-integration-pg`。
- [x] 既有认证、授权、数据权限、脱敏、软删除、基础数据集成用例在 PostgreSQL 上全部通过，不复制用例。
- [x] 新增跨库断言：`Admin`/`admin` 第二个用户创建返回 409；不同大小写登录成功；`detail` 写入并读回；插入/更新后时间戳非空且前进；软删除后同名可建、历史保留。
- [x] PostgreSQL 结束后无 `it_*` schema 残留。

## Answer

- 新增 `app/admin/integration/harness_test.go`：`testDatabase` 按 `TEST_DATABASE_DSN` 的 scheme 分派驱动、隔离方式与迁移目录；MySQL 建 `goframe_rbac_it_<纳秒>` database，PostgreSQL 建 `it_<纳秒>` schema，连接时用 `search_path` 隔离；`hack/test-integration.sh` 增加方言参数（默认 `mysql`，postgres 起 `postgres:17-alpine`），`app/admin/Makefile` 增加 `test-integration-pg`。
- 方言差异收进 `newTestDatabase` / `createIsolation` / `applyMigrations` / `appLink` / `dropIsolation` 五个接缝；测试体只经 HTTP 与 `dbCount`/`dbValue` 断言，未复制用例。测试内的方言专属 SQL（`UTC_TIMESTAMP()`、`information_schema`、`RENAME TABLE` 等）改为 Go 侧计算或 harness 辅助方法。
- 新增 `dialect_parity_test.go`：`TestCaseInsensitiveIdentifiers`（第二个 `Admin`/`ADMIN`/`aDmIn` 返回 409，role code 同样）、`TestLoginAcceptsAnyCasing`、`TestAuditDetailRoundTrips`（数据库与 `/api/v1/audit-logs` 两条读路径）、`TestTimestampsAreSetAndAdvance`。
- 验证：`make test-integration` 36/36 通过（81.2s）；`make test-integration-pg` 36/36 通过（70.4s）；缺 DSN 时输出 `run \`make test-integration\` for MySQL or \`make test-integration-pg\` for PostgreSQL`。PostgreSQL 收尾后 `select count(*) from pg_namespace where nspname like 'it\_%'` 为 0。

### Review follow-up

- 隔离的 `search_path` 原为 `<it_schema>`，在已装 `citext` 的复用库上会让 `000001` 的 `CREATE EXTENSION IF NOT EXISTS` 变成 no-op 并报 `type "citext" does not exist`。现在 harness 在一次性 schema 之外确保 `citext`（已存在则复用），`search_path` 为 `<it_schema>,<citext schema>,public`，`DROP SCHEMA ... CASCADE` 不会带走扩展。验证：`CREATE DATABASE reuse; CREATE EXTENSION citext;` 后整套 PG 用例 36/36 通过（71.6s），运行后无 `it_*` 残留。
- 残留断言原先只要出现新的 `it_*` 就失败，会误伤同库上的并发运行；现在只断言本次 schema 已消失，其他 `it_*` 仅打 warning。
- `uniqueIndexOnColumns` 两个方言统一为「恰好两列且含 `deleted_at`」；`postgresSource` 按 lib/pq 规则转义值；scheme 集合收敛为 `postgresSchemes` 单一来源，三个方言辅助函数改为 `*testDatabase` 方法。
- 新增 `seed_preservation_test.go`：手工改 `sys_config` 值后重跑 `boot.Seed`，断言编辑值保留、不产生重复行、其余基础数据行数不变（两库同一套断言）。

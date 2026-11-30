# 04: 双库集成测试与本地命令

**What to build:** 同一套 `integration` 包按 `TEST_DATABASE_DSN` 的 scheme 在 MySQL 8 与 PostgreSQL 17 上运行；PostgreSQL 使用独立 schema 隔离，运行结束不残留；开发者用一条 make 命令即可本地跑 PG。

**Blocked by:** 02, 03.

**Status:** ready-for-agent

- [ ] `TestMain` 按 scheme 选择驱动、迁移目录和隔离方式：MySQL 建随机 database，PostgreSQL 建随机 `it_*` schema 并通过 `search_path` 隔离，结束后 `DROP SCHEMA ... CASCADE`。
- [ ] PostgreSQL DSN 追加的隔离参数以驱动实际接受的写法为准；缺少 `TEST_DATABASE_DSN` 时明确失败并给出命令提示。
- [ ] `hack/test-integration.sh` 接受方言参数（默认 mysql）；`app/admin/Makefile` 新增 `make test-integration-pg`。
- [ ] 既有认证、授权、数据权限、脱敏、软删除、基础数据集成用例在 PostgreSQL 上全部通过，不复制用例。
- [ ] 新增跨库断言：`Admin`/`admin` 第二个用户创建返回 409；不同大小写登录成功；`detail` 写入并读回；插入/更新后时间戳非空且前进；软删除后同名可建、历史保留。
- [ ] PostgreSQL 结束后无 `it_*` schema 残留。

## Answer

（实现后补充）

# 05: PostgreSQL 反查与双库生成

**What to build:** 同一个生成器在 PostgreSQL 17 上完成反查与生成，类型映射与 MySQL 一致；测试体按 `TEST_DATABASE_DSN` 选方言，不为某一方言 fork。

**Blocked by:** 02.

**Status:** resolved
**Category:** enhancement

- [x] 在 PostgreSQL 17 上对两个 fixture 执行 `init` / `generate`，产物与 MySQL 一致（除方言无关的元数据）。
- [x] 同一套测试体在 MySQL 与 PostgreSQL 各跑一次均通过。
- [x] 未知类型在两个方言上给出同样的警告，不因方言不同而静默映射。

## Answer

- `database/dialect.go`：`DialectOf` 按 scheme 选方言（`mysql` / `pgsql|postgres|postgresql`），`PostgresDSN` 把 GoFrame 链接与 `postgres://` URL 转成 lib/pq 关键字 DSN（默认补 `sslmode=disable`，密码按 lib/pq 规则转义），`Open` 一次完成驱动选择与 Ping。
- `introspect/postgres.go`：`pg_catalog` 反查，`current_schema()` 选 schema；主键、identity/序列自增、`atttypmod` 长度、`obj_description`/`col_description` 注释、`pg_get_expr` 默认值都映射到与 MySQL 相同的 `schema.Column`。
- `introspect/default.go`：`canonicalDefault` 把数值默认值归一成最短字面量，消除 MySQL `0.00` 与 PostgreSQL `0` 的差异。
- `introspect.New(dialect, db)` 返回对应反查器；CLI 的 `openProject` 改用 `database.Open` 并按方言构造 loader，`init`/`generate`/`validate` 三条命令无需其它改动即可跑 PostgreSQL。
- `schema.KindOf` 增加 `bpchar`（PostgreSQL `CHAR(n)` 的 typname）。
- 单元测试：`database/dialect_test.go`（方言选择、两种链接拼写、非法链接）、`introspect/postgres_test.go`（默认值归一化、长度换算）。
- 集成测试：`introspect/mysql_integration_test.go` 改为同一套测试体，`TEST_DATABASE_DSN` 选方言、DDL 与反查器；断言 8 列的注释/长度/默认值/类型族一致，并新增 `TestUnknownTypeWarnsIdentically`（MySQL `GEOMETRY`、PostgreSQL `POINT` 都落到 `KindUnknown`）。

实测（PostgreSQL 17 容器 `rbac-v14-pg`，库 `goframe_rbac`；MySQL 8 容器 `rbac-v11-gen`）：

1. `TEST_DATABASE_DSN="pgsql:..." go test -tags integration ./app/codegen/internal/introspect/ -count=1` 与 MySQL 同命令均 ok。
2. 同一张 `sys_pg_demo`（`BIGINT IDENTITY`、`SMALLINT`、`NUMERIC(10,2)`、`TIMESTAMPTZ`，注释齐全）分别 `init`：MySQL 与 PostgreSQL 生成的规格在归一化 module/route/permissions 后逐字节相同。
3. PostgreSQL 上 `init` → `validate`（`规格有效`）→ `generate`（含 `dataScope: dept`、`audit`、`dict`、`mask`、`between` 的富表 `sys_pg_notice`）→ `gf gen dao` 生成 PG 方言实体 → `go build ./app/admin/...` 通过。
4. 清理：两个容器里的临时表、生成的 demo/notice 模块文件与规格均已删除。

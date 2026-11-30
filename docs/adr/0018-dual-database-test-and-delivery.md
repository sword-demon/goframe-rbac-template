# 双库测试与交付路径

v1.2 的双库验证沿用单个集成测试包（`integration` build tag），`TestMain` 按 `TEST_DATABASE_DSN` 的 scheme 选择驱动与迁移目录。隔离方式不同：MySQL 每次建随机 database；PostgreSQL 在目标库中建随机 schema（`it_<纳秒>`），DSN 追加 `search_path`，结束后 `DROP SCHEMA ... CASCADE`，避免重连与超级用户依赖。测试内保留「按目录 glob `*.up.sql` 逐个 Exec」的方式，真实 migrate 运行器由 Compose 冒烟覆盖。`hack/test-integration.sh` 接受方言参数（默认 `mysql`），新增 `make test-integration-pg`；本地默认只跑 MySQL。

Compose 以 `docker-compose.yml`（MySQL）为基线，PostgreSQL 由 `docker-compose.postgres.yml` overlay 提供：`postgres:17-alpine`、`pg_isready` 健康检查、`pg-data` 卷、`migrate` 指向 `/migrations/postgres` 与 `postgres://...?sslmode=disable`；`hack/smoke-compose.sh` 用 `SMOKE_DB=mysql|postgres` 选择，PG 分支用 `psql` 做行数与 `information_schema` 断言，并保留 `migrate down -all` 再 `up`。CI 的 integration 与 compose-smoke 都改为两库 matrix，覆盖率门禁（`internal/service`、`internal/service/authz` ≥70%）两边都执行。`gf gen dao` 仍以 MySQL 为源，靠 ADR-0016 的类型映射保证 PG schema 对齐，不引入双库生成对比。

未采用：两个集成测试包（用例重复、易漂移）、单文件 Compose profiles（依赖未激活 profile 的 `depends_on` 不可靠）、PG 仅 nightly（方言分支不受每次提交的门禁约束）、以 PG 作为 codegen 源（改动面大且无收益）。

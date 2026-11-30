# 05: Compose PostgreSQL overlay 与双库冒烟

**What to build:** 一份 base Compose 仍是 MySQL，PostgreSQL 用 overlay 复用同一套 api/nginx 定义；同一条冒烟脚本可选择数据库，并覆盖 PG 的迁移回滚、种子幂等与行数断言。

**Blocked by:** 01, 02, 03.

**Status:** ready-for-agent

- [ ] `docker-compose.postgres.yml` 提供 `postgres:17-alpine`、`pg_isready` 健康检查、`pg-data` 卷；`migrate` 指向 `/migrations/postgres` 与 `postgres://...?sslmode=disable`；服务顺序仍为 `migrate -> seed -> api`。
- [ ] `hack/smoke-compose.sh` 用 `SMOKE_DB=mysql|postgres` 选择目标；postgres 分支通过 overlay 起栈。
- [ ] PG 冒烟断言健康、就绪、Swagger/OpenAPI 关闭、管理员登录、`migrate`/`seed` 幂等、`down -all` 后重新 `up`、管理员/`super_admin`/Casbin 行数。
- [ ] 失败日志脱敏覆盖 `pgsql` DSN 与访问令牌。
- [ ] 两种数据库 profile 都能完整起来；mysql 分支行为不回归。

## Answer

（实现后补充）

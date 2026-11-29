# 迁移与种子

## 结构迁移

- 使用 `golang-migrate`，文件位于 `app/admin/manifest/sql/`。
- 命名采用 `000001_init_schema.up.sql` / `.down.sql`，后续按 `000002_...` 递增；每个迁移必须提供可执行的反向迁移。
- 本地或部署执行：`golang-migrate -path app/admin/manifest/sql -database "$DATABASE_DSN" up`。
- Compose 使用一次性 `migrate` 服务；API 启动时不得自动迁移。

## 种子数据

- 种子使用幂等 Go 命令 `cd app/admin && go run ./cmd/seed`，不使用编号迁移。
- 读取 `ADMIN_INITIAL_PASSWORD`，缺失时直接失败；创建管理员、`super_admin` 角色、基础权限、根部门与 Casbin 策略。
- 已存在的数据不覆盖；管理员已存在时不重置密码。
- Compose 使用一次性 `seed` 服务，顺序为 `migrate -> seed -> api`。

## 变更规则

- 破坏性变更必须先备份，并提供回滚说明。
- 迁移提交前同时验证 `up` 与 `down`。

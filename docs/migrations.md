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
- v1.1 起种子同时写入基础数据：菜单与动作权限、`audit.retentionDays` 与 `system.name` 参数、`notice_type` 字典、示例职级/岗位，以及内嵌的省市区三级行政区划（`internal/boot/seeddata/regions.sql`，3347 行，仅插入不更新）。
- 区划数据由 `hack/gen-regions.py` 从上游 `pca-code.json` 生成；跳过 9 位街道/乡镇码，只保留 6 位省市区。更新区划时重新生成并复查 `seeddata_test.go` 的行数、省份数与父子完整性断言。
- Compose 使用一次性 `seed` 服务，顺序为 `migrate -> seed -> api`。

## v1.1 迁移

- `000003_dictionary`：`sys_dict_type`、`sys_dict_item`。
- `000004_config`：`sys_config`。
- `000005_rank_post`：`sys_rank`、`sys_post`、`sys_user_post`，并为 `sys_user` 增加 `rank_id`。
- `000006_region`：`sys_region`（区划代码为主键）。
- `000005_rank_post.down.sql` 会删除职级/岗位关联与 `sys_user.rank_id`，属破坏性回滚；回滚前必须备份，且回滚后用户职级与岗位任职不可恢复。
- 已按序验证 `up` → `down -all` → `up`（Compose 冒烟脚本覆盖）。

## 变更规则

- 破坏性变更必须先备份，并提供回滚说明。
- 迁移提交前同时验证 `up` 与 `down`。

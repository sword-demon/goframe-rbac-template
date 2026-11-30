# 标识列在两库保持大小写不敏感

MySQL 的 `utf8mb4_0900_ai_ci` 让唯一键与精确查找大小写不敏感：`Admin` 与 `admin` 视为重复，登录也不区分大小写。PostgreSQL 默认大小写敏感，会让两库行为分叉。为保持同等的唯一性与登录语义，PostgreSQL 把标识列改为 `CITEXT`：`sys_user.username`、`sys_dept.code`、`sys_role.code`、`sys_permission.code`、`sys_dict_type.code`、`sys_dict_item.value`、`sys_config.config_key`、`sys_rank.code`、`sys_post.code`，以及 `casbin_rule` 的 `ptype`/`v0`–`v5`；并用 `CHAR_LENGTH` CHECK 约束保留原 `VARCHAR(n)` 的长度语义。`000001` 迁移执行 `CREATE EXTENSION IF NOT EXISTS citext`，应用代码与 MySQL schema 均不变。

未采用：接受两库差异（与同级支持目标冲突）、应用层统一转小写（要改所有写入与查找，种子里的 `ROOT`/`HQ` 也需改造）、把 MySQL 改为 `utf8mb4_0900_as_cs`（现有部署行为变化且需重建全部索引）。`CITEXT` 是 PostgreSQL 13+ 的可信扩展，官方镜像自带；备份恢复不涉及额外步骤。

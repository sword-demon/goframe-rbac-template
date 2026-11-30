# 数据模型

## 通用约定

- MySQL 8.0、InnoDB、`utf8mb4`。
- 主键使用 `BIGINT AUTO_INCREMENT`；时间字段使用 `DATETIME`。
- 软删除使用 `deleted_at BIGINT NOT NULL DEFAULT 0`，`0` 表示未删除，唯一索引包含 `deleted_at`。
- Casbin 主体使用用户 ID 字符串，角色使用角色编码。
- 不建数据库外键；引用完整性由服务层校验与集成测试保证。

## 核心表

**`sys_user`**: `id`、`username`、`password_hash`、`nickname`、`email`、`phone`、`id_card`、`bank_card`、`address`、`status`、`must_change_password`、`failed_login_count`、`locked_until`、`last_login_at`、`created_at`、`updated_at`、`deleted_at`。唯一键 `(username, deleted_at)`。`id_card`、`bank_card`、`address` 与 `email`、`phone` 一样默认脱敏。

**`sys_dept`**: `id`、`parent_id`、`name`、`code`、`sort`、`status`、`created_at`、`updated_at`、`deleted_at`。唯一键 `(code, deleted_at)`，索引 `parent_id`。

**`sys_user_dept`**: `user_id`、`dept_id`、`created_at`。主键 `(user_id, dept_id)`，索引 `dept_id`。

**`sys_role`**: `id`、`code`、`name`、`description`、`status`、`data_scope_type`、`created_at`、`updated_at`、`deleted_at`。唯一键 `(code, deleted_at)`。

**`sys_role_dept`**: `role_id`、`dept_id`、`created_at`。主键 `(role_id, dept_id)`，索引 `dept_id`。

**`sys_permission`**: `id`、`parent_id`、`type`、`code`、`name`、`path`、`component`、`icon`、`sort`、`visible`、`status`、`created_at`、`updated_at`、`deleted_at`。唯一键 `(code, deleted_at)`，索引 `parent_id`、`type`。

## 令牌表

**`sys_access_token`**: `id`、`user_id`、`family_id`、`token_hash`、`expires_at`、`revoked_at`、`ip`、`user_agent`、`created_at`。唯一键 `token_hash`，索引 `(user_id, expires_at)`、`family_id`。

**`sys_refresh_token`**: `id`、`user_id`、`family_id`、`token_hash`、`device_name`、`expires_at`、`revoked_at`、`replaced_by_id`、`last_used_at`、`ip`、`user_agent`、`created_at`。唯一键 `token_hash`，索引 `(user_id, family_id)`、`expires_at`。

## 审计表

**`sys_audit_log`**: `id`、`actor_id`、`actor_username`、`action`、`resource`、`resource_id`、`result`、`ip`、`user_agent`、`request_id`、`detail`、`created_at`。索引 `created_at`、`actor_id`、`action`、`request_id`。

**`sys_audit_log_dept`**: `audit_log_id`、`dept_id`。主键 `(audit_log_id, dept_id)`，索引 `dept_id`。

## 授权策略

**`casbin_rule`**: 使用 Casbin 标准结构。`p` 策略为 `v0=角色编码`、`v1=权限码`；`g` 策略为 `v0=用户 ID`、`v1=角色编码`。

## 关系

- 用户与部门多对多，通过 `sys_user_dept`。
- 角色的数据范围由 `sys_role.data_scope_type` 表达，自定义部门通过 `sys_role_dept`。
- 用户-角色、角色-权限只存 Casbin，不建重复关系表。
- 审计日志的部门归属通过 `sys_audit_log_dept` 保存事件时快照。

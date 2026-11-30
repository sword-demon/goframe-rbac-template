# 数据模型

## 通用约定

- MySQL 8.0、InnoDB、`utf8mb4`。
- 主键使用 `BIGINT AUTO_INCREMENT`；时间字段使用 `DATETIME`。
- 软删除使用 `deleted_at BIGINT NOT NULL DEFAULT 0`，`0` 表示未删除，唯一索引包含 `deleted_at`。
- Casbin 主体使用用户 ID 字符串，角色使用角色编码。
- 不建数据库外键；引用完整性由服务层校验与集成测试保证。

## 核心表

**`sys_user`**: `id`、`username`、`password_hash`、`nickname`、`email`、`phone`、`id_card`、`bank_card`、`address`、`status`、`rank_id`、`must_change_password`、`failed_login_count`、`locked_until`、`last_login_at`、`created_at`、`updated_at`、`deleted_at`。唯一键 `(username, deleted_at)`。`id_card`、`bank_card`、`address` 与 `email`、`phone` 一样默认脱敏。`rank_id=0` 表示未设置职级，不建外键。

**`sys_dept`**: `id`、`parent_id`、`name`、`code`、`sort`、`status`、`created_at`、`updated_at`、`deleted_at`。唯一键 `(code, deleted_at)`，索引 `parent_id`。

**`sys_user_dept`**: `user_id`、`dept_id`、`created_at`。主键 `(user_id, dept_id)`，索引 `dept_id`。

**`sys_role`**: `id`、`code`、`name`、`description`、`status`、`data_scope_type`、`created_at`、`updated_at`、`deleted_at`。唯一键 `(code, deleted_at)`。

**`sys_role_dept`**: `role_id`、`dept_id`、`created_at`。主键 `(role_id, dept_id)`，索引 `dept_id`。

**`sys_permission`**: `id`、`parent_id`、`type`、`code`、`name`、`path`、`component`、`icon`、`sort`、`visible`、`status`、`created_at`、`updated_at`、`deleted_at`。唯一键 `(code, deleted_at)`，索引 `parent_id`、`type`。

## 基础数据表

**`sys_dict_type`**: `id`、`code`、`name`、`status`、`remark`、时间戳、`deleted_at`。唯一键 `(code, deleted_at)`。字典类型是业务可选值的分组，不承载系统枚举。

**`sys_dict_item`**: `id`、`type_id`、`label`、`value`、`sort`、`tag_color`、`is_default`、`status`、`remark`、时间戳、`deleted_at`。唯一键 `(type_id, value, deleted_at)`。同一类型最多一个默认项，由服务层在事务中保证；`value` 创建后不可变。

**`sys_config`**: `id`、`config_key`、`config_value`、`value_type`、`group_name`、`name`、`remark`、`builtin`、`public`、时间戳、`deleted_at`。唯一键 `(config_key, deleted_at)`。`value_type` 为 `string`、`int`、`bool` 或 `json`；内置参数不可删除。

**`sys_rank`**: `id`、`code`、`name`、`sort`、`status`、`remark`、时间戳、`deleted_at`。唯一键 `(code, deleted_at)`。一个用户至多一个职级。

**`sys_post`**: 字段与 `sys_rank` 一致，唯一键 `(code, deleted_at)`。一个用户可任多个岗位。

**`sys_user_post`**: `user_id`、`post_id`、`created_at`。主键 `(user_id, post_id)`，索引 `post_id`；硬删除。

**`sys_region`**: `code CHAR(6)` 主键、`parent_code`、`name`、`level`、`sort`、时间戳。索引 `parent_code`、`level`。省、市、区县三级由种子维护，不软删除，不提供写接口。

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
- 用户与岗位多对多，通过 `sys_user_post`；用户与职级多对一，通过 `sys_user.rank_id`。
- 职级与岗位是组织元数据，不参与 Casbin 授权或数据权限（ADR-0012）。
- 角色的数据范围由 `sys_role.data_scope_type` 表达，自定义部门通过 `sys_role_dept`。
- 用户-角色、角色-权限只存 Casbin，不建重复关系表。
- 审计日志的部门归属通过 `sys_audit_log_dept` 保存事件时快照。
- 行政区划通过 `parent_code` 表达父子关系，区划代码为主键，不使用软删除。

# 超级管理员使用 Casbin 通配符策略

内置 `super_admin` 角色，Casbin 策略为 `p, super_admin, *`，matcher 使用 `keyMatch`；该角色数据范围为 `ALL`；不做代码级绕过。代价是通配符策略必须严格限制授予权限；收益是新增权限自动覆盖、授权路径统一、审计可解释。

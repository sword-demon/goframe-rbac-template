# 05: 前端访问控制与会话行为

**What to build:** 用菜单路由生成动态 `addRoute`，支持刷新后恢复、登出清理；实现 Axios 单飞刷新队列和 `v-permission` 按钮控制。目标是让用户只看到并使用被授予的菜单与按钮，且会话在页面刷新后安全恢复。

**Blocked by:** None (can start immediately).

**Status:** ready-for-agent

- [ ] 登录后根据 `/menus/routes` 安装动态路由；直接访问允许路由在刷新后可恢复。
- [ ] 未授权路由进入 403；登出后动态路由被清理。
- [ ] 并发 401 只触发一次刷新请求，其余请求排队后重试。
- [ ] 访问令牌不进入 localStorage；刷新令牌仍由 HttpOnly Cookie 承载。
- [ ] Vitest 覆盖路由守卫、刷新队列和权限指令关键路径。

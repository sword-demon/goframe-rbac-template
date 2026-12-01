# 05: 前端访问控制与会话行为

**What to build:** 用菜单路由生成动态 `addRoute`，支持刷新后恢复、登出清理；实现 Axios 单飞刷新队列和 `v-permission` 按钮控制。目标是让用户只看到并使用被授予的菜单与按钮，且会话在页面刷新后安全恢复。

**Blocked by:** None (can start immediately).

**Status:** resolved
**Category:** enhancement

- [x] 登录后根据 `/menus/routes` 安装动态路由；直接访问允许路由在刷新后可恢复。
- [x] 未授权路由进入 403；登出后动态路由被清理。
- [x] 并发 401 只触发一次刷新请求，其余请求排队后重试。
- [x] 访问令牌不进入 localStorage；刷新令牌仍由 HttpOnly Cookie 承载。
- [x] Vitest 覆盖路由守卫、刷新队列和权限指令关键路径。

## Answer

- 新增 `router/catalog.ts`、`router/dynamic.ts`、`router/guard.ts`：菜单 `component` 映射到视图组件，路径由后端菜单提供；父级 `Layout` 节点跳过；重复安装按签名幂等，菜单变化时先移除旧路由再安装。
- 刷新直接访问受保护 URL 时，守卫先恢复会话与菜单，再安装路由并重新解析当前 URL；已登记但未获授权的菜单返回 `/403`，未知路径保留 404。
- 登出统一走 `router/logout.ts`，导航栏和改密后重新登录都会清理动态路由；`auth.logout` 即使接口失败也清理本地会话。
- Axios 刷新改为 `createTokenRefresher` 单飞队列，`createUnauthorizedRetryHandler` 负责 401 重试；并发 401 共享同一个刷新 Promise，失败后允许下一次重试。
- 访问令牌仅保存在模块内存；新增测试确认不会写入 `localStorage`/`sessionStorage`。
- 新增 Vitest：动态路由构建/安装/清理、菜单 component 映射、保留路径过滤、路由守卫、刷新队列并发/失败重试、401 重发、登录上下文失败回滚、首登刷新恢复、权限指令 allow/deny/超管路径。
- 验证：`npm test` 9 个文件 33 个测试通过；`npm run build` 通过（含 typecheck 与依赖边界检查）。

## Review follow-up

- `auth.login` 在 `loadContext` 失败时回滚令牌、`authenticated` 与用户状态；`bootstrap` 对首登用户跳过 `/menus/routes`，刷新后仍可进入改密页。
- 路由签名纳入组件身份，菜单组件变更会移除旧路由再安装；保留静态路径（`/login`、`/profile`、`/welcome`、`/403`、`/404`）不会被菜单覆盖。
- 401 重试仅对精确的 `/auth/login`、`/auth/refresh` 跳过刷新；刷新成功但重试失败时不再清理会话。
- 菜单 component 无法映射时输出告警，避免侧边栏静默丢页；`RouteMeta` 增加类型声明。
- `spec.md` 标注 issue 05 与原验收约定的冲突，按 issue 05 执行。
- 未授权路由 403 仍受 `/menus/routes` 只返回已授权菜单的限制；该接口能力冲突需在后续 ticket 中裁决。

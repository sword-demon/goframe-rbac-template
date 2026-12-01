# RBAC Admin v1 Specification

Status: resolved
Category: enhancement

## Problem Statement

企业及政府客户的私有化项目需要一个可二开的管理后台基座，但当前仓库只有 GoFrame 模板，缺少可用的认证、授权、组织、审计和前端管理界面。每个项目从零搭建都会重复处理登录安全、按钮/接口权限、行级数据范围、敏感字段脱敏和审计留痕，既慢又容易留下安全缺口。

同时，`docs/idea.md` 描述的是长期数据中台愿景，包含代码生成器、调度器、多数据库和多租户等能力。如果把它直接当作 v1 验收合同，会导致范围失控，无法在合理周期内交付一个真正可部署、可演示、可二开的 **RBAC 基线**。

## Solution

交付一个 **fork-once 的企业级 RBAC 管理后台模板**，面向 **单租户私有化部署**。v1 由 Go API、Vue SPA、MySQL 和 nginx 组成，提供：

- API Token 登录、刷新、撤销和首次改密。
- 基于 Casbin 的 **功能权限**，覆盖菜单、按钮和接口。
- 基于角色的 **数据权限**，支持全部、本人、本部门、本部门及下级、自定义部门。
- 用户、角色、权限、菜单、部门和审计日志管理。
- 敏感字段默认 **数据脱敏**，授权用户可查看明文并留痕。
- Docker Compose 一键部署，Dokploy 作为可选部署目标。

使用者 fork 后按自己的业务扩展，上游只提供版本化模板和升级说明，不承诺自动合并。

## User Stories

1. As a 超级管理员, I want to initialize the system with an environment-provided administrator password, so that no default password is committed to the repository.
2. As a 超级管理员, I want to be forced to change the initial password on first login, so that a known setup credential cannot be reused.
3. As a 用户, I want to log in with username and password and receive a short-lived 访问令牌, so that I can use the admin console securely.
4. As a 用户, I want my 刷新令牌 to be stored in an HttpOnly cookie, so that JavaScript cannot read the long-lived credential.
5. As a 用户, I want my session to survive a page reload by exchanging the 刷新令牌 for a new 访问令牌, so that I do not have to log in again immediately.
6. As a 用户, I want the 访问令牌 to live only in memory, so that it is not persisted in localStorage.
7. As a 安全负责人, I want each refresh to rotate the 刷新令牌, so that a stolen token has a short useful life.
8. As a 安全负责人, I want reuse of an old 刷新令牌 to revoke the entire token family, so that token replay is contained.
9. As a 用户, I want logout to revoke my current 访问令牌 and 刷新令牌 family, so that the session cannot be reused.
10. As a 安全负责人, I want five failed logins within fifteen minutes to lock the account for fifteen minutes, so that password guessing is slowed down.
11. As a 用户 with a temporary password, I want to be blocked from management APIs until I change it, so that the temporary credential cannot be used indefinitely.
12. As a 超级管理员, I want to create a 用户 with multiple 角色 and multiple 部门, so that one person can cover several organizational responsibilities.
13. As a 部门管理员, I want to create a 用户 only within my 数据权限 部门范围, so that I cannot create users outside my responsibility.
14. As a 超级管理员, I want to edit a 用户 profile, so that contact details and display names stay current.
15. As a 超级管理员, I want to disable a 用户 and immediately revoke all tokens, so that access stops without deleting history.
16. As a 超级管理员, I want to reset a 用户 password to a temporary value, so that the user can regain access and must change it.
17. As a 超级管理员, I want to soft-delete a 用户 while retaining 审计日志, so that identity history remains auditable.
18. As a 超级管理员, I want to assign multiple 角色 to a 用户, so that permissions are the union of those roles.
19. As a 超级管理员, I want to assign multiple 部门 to a 用户, so that department-based data scopes reflect real organizational membership.
20. As a 超级管理员, I want to create a 角色 with a stable code, name, description and 数据权限 type, so that authorization can be managed without editing code.
21. As a 超级管理员, I want to assign a set of 权限码 to a 角色, so that menus, buttons and APIs are granted consistently.
22. As a 超级管理员, I want to change a 角色 数据权限 to all, self, department, department-and-children or custom departments, so that visibility matches responsibility.
23. As a 超级管理员, I want to delete an unused 角色, so that stale roles do not accumulate.
24. As a 超级管理员, I want deletion of a 角色 to be blocked while users still hold it, so that access is not silently removed.
25. As a 超级管理员, I want to create menu, button and API 权限 with stable 权限码, so that the same grant drives UI and backend enforcement.
26. As a 超级管理员, I want to edit permission labels, routes, components, icons, sort and visibility, so that the admin navigation can evolve without changing codes.
27. As a 超级管理员, I want to delete only ungranted and childless 权限, so that authorization references cannot dangle.
28. As a 超级管理员, I want to organize 权限 into a tree, so that menus and buttons follow the application structure.
29. As a 用户, I want to see only the menus granted by my 角色, so that the sidebar reflects my actual access.
30. As a 用户, I want buttons I cannot use to be hidden by the frontend, so that the interface does not invite forbidden actions.
31. As a 部门管理员, I want to see the 部门 tree, so that I can understand the organization I manage.
32. As a 超级管理员, I want to create, edit and move 部门, so that reorganizations do not require database changes.
33. As a 超级管理员, I want deletion of a 部门 to be blocked while it has children or users, so that organization data stays consistent.
34. As a 用户 with `DEPT` 数据权限, I want to see 用户 in all my 部门, so that I can manage my immediate teams.
35. As a 用户 with `DEPT_AND_CHILDREN` 数据权限, I want to see 用户 in my 部门 and all descendants, so that I can manage a whole branch.
36. As a 用户 with `CUSTOM_DEPTS` 数据权限, I want to see only explicitly selected 部门, so that cross-team responsibilities are possible.
37. As a 用户 with multiple 角色, I want my 数据权限 to be the union of each role's scope, so that extra responsibility is not lost.
38. As a 用户 with multiple 部门, I want department-based visibility to include all my departments, so that membership is represented faithfully.
39. As an 审计员, I want to query 审计日志 by actor, action, result, time and department, so that I can investigate incidents.
40. As an 审计员, I want historical 审计日志 to remain attached to the departments present at event time, so that later transfers do not rewrite history.
41. As a 安全负责人, I want phone, email, ID card, bank card and address fields masked by default, so that routine screens do not expose sensitive data.
42. As a 用户 with `sensitive:view`, I want to see plaintext sensitive fields and have that action audited, so that unmasking is accountable.
43. As a 用户, I want login success, login failure, logout, authorization denial and sensitive-data access recorded, so that security events are traceable.
44. As a 交付工程师, I want to deploy with Docker Compose, so that a private environment can be started without Kubernetes.
45. As a 交付工程师, I want migrations and seed data to be idempotent, so that repeated deployments do not corrupt existing data.
46. As a 交付工程师, I want optional Dokploy deployment without coupling application code to Dokploy, so that the same Compose stack remains portable.
47. As an 运维, I want liveness and readiness endpoints, so that the API and database can be monitored.
48. As a 安全负责人, I want Swagger disabled in production by configuration, so that internal API documentation is not exposed publicly.
49. As a 二次开发者, I want stable API envelopes, business codes and request IDs, so that frontend and integrations can handle failures predictably.
50. As a 二次开发者, I want generated DAO/DO/entity code to remain untouched, so that schema changes are reproducible through migrations and code generation.

## Implementation Decisions

### Product and Architecture

- v1 是 **fork-once 模板**，不是持续合并上游的产品；遵循 ADR-0001。
- v1 是 **单租户私有化部署**，领域模型不包含 `tenant_id`；多租户作为未来独立架构演进；遵循 ADR-0002。
- 后端保持 **模块化单体**，不拆微服务；遵循 ADR-0003。
- 运行时由一个 Go API、一个 Vue SPA、MySQL 8 和 nginx 组成；`job-template` 不进入 v1 运行时。
- 前端与后端同源部署：nginx 托管 SPA 并反向代理 `/api`；开发环境使用 Vite proxy。
- Dokploy 是可选部署目标，Compose 始终是唯一事实来源；应用代码不得依赖 Dokploy。

### Authentication and Tokens

- 认证使用 **API Token**，不使用服务端会话 Cookie；遵循 ADR-0004。
- 访问令牌是不透明随机值，服务端只保存 SHA-256 哈希，通过 `Authorization: Bearer` 传递。
- 访问令牌有效期 30 分钟；刷新令牌有效期 7 天。
- 刷新令牌使用 HttpOnly、Secure、SameSite=Strict Cookie 承载；它是刷新凭据，不是会话。
- 每次刷新轮换刷新令牌；旧令牌被复用会撤销整个 token family；遵循 ADR-0006。
- 一个用户可拥有多个命名 token family，每个 family 可单独撤销。
- 密码使用 bcrypt cost 12；密码至少 12 位。
- 登录失败 5 次/15 分钟触发 15 分钟锁定；按账号和 IP 记录尝试。
- v1 不做 MFA，但认证流程保留多步骤扩展点。
- 首次登录或管理员重置密码后必须改密；改密后撤销全部 token。

### Authorization and Data Scope

- Casbin 是用户-角色、角色-权限授予的唯一事实来源；权限元数据与数据权限规则保存在关系表；遵循 ADR-0005。
- Casbin 模型使用 `p, role, permission_code` 与 `g, user, role`，不使用 domain。
- 权限码格式为 `resource:action`；菜单、按钮、接口的差异由权限元数据的 `type` 表达。
- 后端默认拒绝；每个受保护操作必须显式检查功能权限。
- 用户可以拥有多个角色，权限取并集；v1 不支持角色继承。
- 内置 `super_admin` 角色使用通配符策略 `p, super_admin, *`；只有超级管理员可授予该角色；遵循 ADR-0010。
- 数据权限挂在角色上，支持 `ALL`、`SELF`、`DEPT`、`DEPT_AND_CHILDREN`、`CUSTOM_DEPTS`。
- 多角色、多部门的数据权限取并集，不做拒绝优先。
- 查询层通过显式 `DataScope` 过滤接入；不挂全局 ORM 钩子；v1 覆盖用户列表和审计日志。
- 用户创建、部门分配、用户状态、密码重置和删除受当前操作者的数据权限约束。
- 只有超级管理员可以创建、修改、删除角色与权限，以及给用户分配角色，避免权限提升。

### Data Model

- 业务表使用 `BIGINT AUTO_INCREMENT` 主键；认证令牌使用不透明随机值。
- 业务表使用 `deleted_at BIGINT NOT NULL DEFAULT 0` 作为软删除哨兵；唯一索引包含 `deleted_at`；遵循 ADR-0008。
- 不建数据库外键；引用完整性由服务层和集成测试保证。
- 核心表包括 `sys_user`、`sys_dept`、`sys_user_dept`、`sys_role`、`sys_role_dept`、`sys_permission`、`sys_access_token`、`sys_refresh_token`、`sys_audit_log`、`sys_audit_log_dept` 和 `casbin_rule`。
- 不建 `sys_user_role` 或 `sys_role_permission`；授权关系只存 Casbin。
- `sys_user_dept` 与 `sys_role_dept` 是硬删除关联表；令牌表和审计表不做软删除。
- 审计日志在事件发生时把操作者全部部门 ID 快照到 `sys_audit_log_dept`；遵循 ADR-0009。

### API Contracts

- 所有业务接口使用 `/api/v1` 前缀。
- 响应体为 `{code, message, data}`；成功 `code` 为 `"OK"`。
- HTTP 状态码表达传输语义：`400` 请求格式错误、`401` 未认证、`403` 无权限、`404` 不存在、`409` 冲突、`422` 业务校验失败、`429` 限流、`500` 内部错误。
- 业务码使用稳定字符串，例如 `AUTH_TOKEN_EXPIRED`、`RBAC_PERMISSION_DENIED`、`RESOURCE_NOT_FOUND`。
- 响应头返回 `X-Request-Id`；日志和审计使用同一请求 ID。
- 分页参数为 `page` 和 `pageSize`，响应返回 `total` 与 `list`；空结果为 `[]`，不是 `null`。
- 认证接口：登录、刷新、登出、当前用户。
- 菜单接口：当前用户可见菜单路由。
- 用户接口：列表、详情、创建、更新、删除、状态、密码重置、角色分配、部门分配。
- 角色接口：列表、详情、创建、更新、删除、权限分配、数据权限设置。
- 权限接口：权限树、创建、更新、删除。
- 部门接口：部门树、创建、更新、删除、移动。
- 审计接口：按 actor、action、result、时间和部门过滤的日志列表。
- 个人中心：资料读取/更新、密码修改。
- 运维接口：`/healthz`、`/readyz`。

### Audit and Sensitive Data

- 审计日志记录登录成功/失败、登出、鉴权拒绝、用户/角色/权限/部门变更、敏感字段明文查看。
- 审计日志追加写入，不提供更新/删除接口；默认保留 180 天，可配置。
- v1 与业务库同库；清理由 API 进程内低频后台任务执行，后续迁移到 job 服务。
- 敏感字段包括手机号、邮箱、身份证号、银行卡号和详细地址。
- 默认脱敏规则：手机号 `138****1234`、邮箱 `a***@example.com`、身份证保留前三后四、银行卡保留后四位、地址保留前六字。
- 拥有 `sensitive:view` 权限才可查看明文；查看行为写审计日志。
- 密码哈希、令牌、密钥永不返回；日志不得记录明文令牌或敏感字段。
- v1 不做应用层整包响应加密；HTTPS 负责传输安全，脱敏负责展示安全。

### Frontend

- 使用 Vue 3、TypeScript、Vite、Element Plus、Vue Router、Pinia 和 Axios。
- 访问令牌只存 Pinia 内存；刷新令牌由 HttpOnly Cookie 承载；不使用 localStorage。
- Axios 在 401 时只发起一次刷新并排队并发请求；刷新失败则回到登录页。
- 侧边栏由当前用户菜单路由生成；按钮使用 `v-permission` 指令隐藏。
- 登录后根据 `/menus/routes` 安装动态 `addRoute`；登录、布局、欢迎页、个人中心和错误页使用静态路由。
  - 该条由 issue 05 更新；固定点原约定为“v1 使用静态路由表 + 菜单权限守卫，`addRoute` 列入 Next”，两者存在冲突，按 issue 05 的验收要求执行动态路由。
- 页面包括登录、主布局、欢迎页、用户、角色、菜单、部门、审计、个人中心、403、404。
- 首次登录必须改密；改密后重新登录。
- v1 前端仅中文；API 使用稳定业务码，文案可后续国际化。

### Migrations, Seed and Deployment

- 结构迁移使用 `golang-migrate`，文件按 `000001_...` 递增，必须提供 `up` 和 `down`。
- 种子使用幂等 Go 命令，读取 `ADMIN_INITIAL_PASSWORD`；创建管理员、超级管理员角色、基础权限、根部门和 Casbin 策略。
- 部署顺序为 `migrate -> seed -> api -> nginx`。
- Compose 包含 MySQL 8、一次性迁移、一次性种子、API 和 nginx。
- 配置通过环境变量覆盖；关键变量为 `DATABASE_DSN`、`ADMIN_INITIAL_PASSWORD`、`SECURITY_COOKIE_SECURE`、`ENABLE_SWAGGER`。
- 生产环境关闭 Swagger、开启 Secure Cookie；开发环境可关闭 Secure Cookie。
- MySQL 使用持久卷；备份与恢复流程必须在交付文档中说明。

## Testing Decisions

### Seams

1. **主 seam：通过 Compose 暴露的 HTTP API**  
   使用真实 MySQL 8 和真实 HTTP 请求验证认证、授权、数据权限、脱敏、审计和 CRUD。断言状态码、业务码、响应数据和数据库可观察结果，不直接调用内部 service。
2. **前端 seam：Vitest 纯逻辑与指令测试**  
   覆盖树构建、权限指令、令牌哈希等不依赖浏览器的逻辑；浏览器 E2E 作为后续增强，不纳入本 spec。

### What Makes a Good Test

- 只测试外部可观察行为：HTTP 契约、权限结果、可见数据、审计记录和部署状态。
- 不 mock Casbin 或数据权限过滤；它们本身就是需要验证的安全边界。
- 每个安全测试必须包含允许与拒绝两侧，避免“只测成功路径”。
- 种子数据必须幂等、可重复；测试不得依赖执行顺序或残留数据。
- 错误断言同时检查 HTTP 状态码、稳定业务码和请求 ID 是否存在。

### Modules to Test

- 认证：登录成功/失败、锁定、首次改密、刷新轮换、重放检测、登出撤销、禁用用户撤销。
- 授权：角色授予/撤销、超级管理员通配符、权限删除后立即拒绝、非超级管理员不能管理角色/权限。
- 数据权限：五种范围、多角色并集、多部门并集、部门移动后的下级范围、审计日志部门快照。
- 脱敏：五类敏感字段规则、`sensitive:view` 明文查看、查看审计。
- 用户/角色/权限/部门 CRUD：唯一约束、软删除、关联阻止删除、编码不可变。
- API 契约：错误码映射、分页空数组、请求 ID、统一响应包。
- 迁移与种子：`up`/`down`、重复执行幂等。
- 前端：树工具、权限指令、路由守卫、动态路由安装/清理、令牌刷新队列。

### Prior Art

- 现有 `mask` 单元测试验证脱敏规则。
- 现有 token hash 单元测试验证令牌哈希稳定性。
- 现有前端 tree helper 与 `v-permission` 指令测试。
- 验收清单已记录在 `docs/testing.md`；后续集成测试应复用其中的场景。

## Out of Scope

- 多租户与跨租户管理。
- 代码生成器与可自定义模板引擎。
- 分布式任务调度器；`job-template` 仅保留为脚手架。
- Oracle、SQL Server、SQLite 适配；v1 仅 MySQL。
- 数据中台分析、数据大屏和报表。
- 工作流引擎。
- 微服务拆分、服务注册、RPC 和分布式事务。
- 应用层整包响应加密。
- MFA、邮件/短信找回密码。
- 数据字典、系统参数、职级岗位、行政区划。
- 浏览器 E2E 测试。
- Dokploy 自动化配置本身；仅提供部署文档。
- 开源许可证选择；当前仍为待定项。

## Further Notes

- 当前实现已完成核心后端纵切、前端管理页面、Compose 构建与基础单元测试；集成测试和 70% 覆盖率目标仍待补。
- 前端已使用菜单数据安装动态路由，刷新时先恢复会话和菜单，再重新解析直接访问的 URL。
- 当前仓库没有提交历史和远程仓库；本 spec 是本地 tracker 的第一份正式工件。
- 设计背景与决策见 `GLOSSARY.md`、`docs/adr/`、`docs/data-model.md`、`docs/api-conventions.md`、`docs/deployment.md`、`docs/migrations.md` 和 `docs/testing.md`。

# API 约定

## 响应与状态码

- 统一前缀 `/api/v1`，响应体为 `{code, message, data}`，成功时 `code` 为 `"OK"`。
- HTTP 状态码表达传输语义：`400` 请求格式错误、`401` 未认证、`403` 无权限或刷新请求来源无效、`404` 资源不存在、`409` 状态冲突、`422` 业务校验失败、`423` 用户锁定、`429` 限流、`500` 内部错误。
- 创建成功返回 `201`；读取、更新、删除成功返回 `200`。响应头返回 `X-Request-Id`。

## 业务错误码

- 使用 GoFrame `gerror` 与 `gcode`，错误码定义集中在 `internal/consts`。
- 业务码是稳定字符串，格式为 `DOMAIN_REASON`，例如 `AUTH_TOKEN_EXPIRED`、`RBAC_ROLE_IN_USE`、`VALIDATION_INVALID_PHONE`。
- v1 首次发布后，已发布业务码视为冻结；当前统一为 `DOMAIN_REASON`，发布后不得仅因文案或命名偏好改名。
- 文案可国际化，业务码不可随文案变化；禁止把数据库错误、堆栈或内部路径返回给客户端。

## 错误处理

- 使用统一错误中间件捕获错误、记录带堆栈的日志，并映射为 HTTP 状态码与业务码。
- 包装错误时补充操作上下文，例如 `gerror.Wrap(err, "create user")`；判定错误类型使用 `errors.Is`/`errors.As`。
- 请求绑定失败返回 `400`；字段校验失败返回 `422`；鉴权失败返回 `401`；权限不足返回 `403`。

## 分页

- 请求参数为 `page`（默认 1）与 `pageSize`（默认 20，最大 100）。
- 响应数据包含 `total` 与 `list`；空结果返回空数组，不返回 `null`。

## 安全边界

- 传输统一使用 HTTPS；v1 不做应用层整包响应加密。浏览器端解密无法防 XSS 或 DevTools，HTTPS 已覆盖传输泄露。
- 敏感字段默认脱敏；拥有 `sensitive:view` 权限才可查看明文，查看动作写入审计日志。
- 密码哈希、令牌、密钥永不返回；日志不得记录明文令牌或敏感字段。

## v1 端点

- 认证：`POST /auth/login`、`POST /auth/refresh`、`POST /auth/logout`、`GET /auth/me`。
- 当前用户菜单：`GET /menus/routes`。
- 用户：`GET/POST /users`、`GET/PUT/DELETE /users/{id}`、`PUT /users/{id}/status|password|roles|depts`。
- 角色：`GET/POST /roles`、`GET/PUT/DELETE /roles/{id}`、`PUT /roles/{id}/permissions|data-scope`。
- 权限：`GET /permissions/tree`、`POST /permissions`、`PUT/DELETE /permissions/{id}`。
- 部门：`GET /departments/tree`、`POST /departments`、`PUT/DELETE /departments/{id}`、`PUT /departments/{id}/move`。
- 审计：`GET /audit-logs`，支持时间、操作者、动作、结果、部门过滤与分页。
- 个人中心：`GET/PUT /profile`、`PUT /profile/password`。
- 运维：`GET /healthz`、`GET /readyz`；Swagger 仅开发环境默认开启。

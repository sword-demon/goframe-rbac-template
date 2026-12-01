# 04: 敏感字段、软删除与 API 契约验收

**What to build:** 验证敏感字段默认脱敏、`sensitive:view` 明文查看与审计、软删除唯一约束，以及统一错误码、HTTP 状态、分页和请求 ID 契约。

**Blocked by:** 01: Integration Harness 与认证验收.

**Status:** resolved
**Category:** enhancement

- [x] 手机号、邮箱、身份证号、银行卡号、详细地址按规则脱敏。
- [x] 拥有 `sensitive:view` 的用户可查看明文，且产生审计事件；无权限用户不能。
- [x] 活跃用户名/角色编码/权限码唯一；软删除后可按约定重新创建且历史保留。
- [x] `400`、`401`、`403`、`404`、`409`、`422`、`429`、`500` 映射到正确业务码与响应包。
- [x] 分页空列表返回 `[]`；响应头包含 `X-Request-Id`。

## Answer

- `sys_user` 增加 `id_card`、`bank_card`、`address` 三列，迁移 `000002` 提供 `up/down`；DAO/DO/entity 由 `make -C app/admin dao` 生成。用户列表、详情和个人资料返回这五类敏感字段，创建和更新接口接受这些字段。
- 默认脱敏规则统一由 `internal/service/mask` 提供；拥有 `sensitive:view` 时返回明文，并写入 `user.sensitive.view` 审计事件（详情带 `resource_id`，列表带数量）。
- 用户更新改为指针字段，未提交的敏感字段不会被空值覆盖；内部存在性检查与用户可见读取分离，更新/删除等操作不再伪造敏感查看审计。
- 请求体声明为 JSON 或以 `{`/`[` 开头但语法非法时，由 `requestfmt` 中间件在任何绑定前返回 `400 REQUEST_INVALID`；通用错误码统一为 `DOMAIN_REASON` 格式（`REQUEST_*`、`AUTH_*`、`RESOURCE_*`、`SYSTEM_*`）。
- 用户关键字搜索仅在拥有 `sensitive:view` 时匹配邮箱/手机号；短值或非法格式的敏感字段也返回掩码，不再原样回显。
- 响应中间件把 `request_id` 注册为日志上下文字段，错误日志与审计使用同一请求 ID；通用未认证错误映射为 `401 AUTH_TOKEN_INVALID`。
- 新增 `app/admin/integration/sensitive_contract_test.go`：覆盖五类字段脱敏/明文/审计、活跃唯一与软删除后复用、`400/401/403/404/409/422/429/500`、请求 ID 唯一性、分页空数组。
- 验证：目标集成测试 3 个场景通过；完整集成测试通过（约 69 秒）；`gofmt`、`go vet ./...`、`go build ./...`、`go test ./...` 通过；`000002` 迁移 `up/down/up` 在 MySQL 8 验证通过。

## Review follow-up

- 数据范围 SQL 改为资源描述符，使用 DAO 表名/列常量；删除未定义列的兜底分支，未知资源显式报错。
- MySQL 1062 统一映射为 `409 RESOURCE_CONFLICT`，覆盖用户、角色、权限和部门的并发唯一键冲突。
- 脱敏对短手机号、短身份证/银行卡、短地址和无 `@` 邮箱返回掩码；未授权用户的关键字搜索不再匹配邮箱/手机号。
- `request_id` 注册为日志上下文字段；通用 `CodeNotAuthorized` 映射为 `401 AUTH_TOKEN_INVALID`。
- 业务码稳定性约束写入 `docs/api-conventions.md`：v1 发布后不得改名。

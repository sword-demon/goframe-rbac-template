# 04: 敏感字段、软删除与 API 契约验收

**What to build:** 验证敏感字段默认脱敏、`sensitive:view` 明文查看与审计、软删除唯一约束，以及统一错误码、HTTP 状态、分页和请求 ID 契约。

**Blocked by:** 01: Integration Harness 与认证验收.

**Status:** resolved

- [x] 手机号、邮箱、身份证号、银行卡号、详细地址按规则脱敏。
- [x] 拥有 `sensitive:view` 的用户可查看明文，且产生审计事件；无权限用户不能。
- [x] 活跃用户名/角色编码/权限码唯一；软删除后可按约定重新创建且历史保留。
- [x] `400`、`401`、`403`、`404`、`409`、`422`、`429`、`500` 映射到正确业务码与响应包。
- [x] 分页空列表返回 `[]`；响应头包含 `X-Request-Id`。

## Answer

- `sys_user` 增加 `id_card`、`bank_card`、`address` 三列，迁移 `000002` 提供 `up/down`；用户列表、详情、创建、更新和个人资料均返回这五类敏感字段。
- 默认脱敏规则统一由 `internal/service/mask` 提供；拥有 `sensitive:view` 时返回明文，并写入 `user.sensitive.view` 审计事件（详情带 `resource_id`，列表带数量）。
- 用户更新改为指针字段，未提交的敏感字段不会被空值覆盖；内部存在性检查与用户可见读取分离，更新/删除等操作不再伪造敏感查看审计。
- 请求体声明为 JSON 或以 `{`/`[` 开头但语法非法时，由 `requestfmt` 中间件在任何绑定前返回 `400 REQUEST_INVALID`；通用错误码统一为 `DOMAIN_REASON` 格式（`REQUEST_*`、`AUTH_*`、`RESOURCE_*`、`SYSTEM_*`）。
- 新增 `app/admin/integration/sensitive_contract_test.go`：覆盖五类字段脱敏/明文/审计、活跃唯一与软删除后复用、`400/401/403/404/409/422/429/500`、请求 ID 唯一性、分页空数组。
- 验证：目标集成测试 3 个场景通过；完整集成测试通过（约 69 秒）；`gofmt`、`go vet ./...`、`go build ./...`、`go test ./...` 通过；`000002` 迁移 `up/down/up` 在 MySQL 8 验证通过。

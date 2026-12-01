# 01: Integration Harness 与认证验收

**What to build:** 提供一个可重复运行的 MySQL 8 + 真实 HTTP 集成测试入口，让认证链路可以被端到端验证：登录、首次改密、访问令牌刷新轮换、刷新令牌重放、登出、账号锁定、禁用用户后的令牌撤销。测试使用真实数据库、真实 Casbin 策略和真实 HTTP 边界，不 mock 安全组件。

**Blocked by:** None (can start immediately).

**Status:** resolved
**Category:** enhancement

- [x] 集成测试入口可以启动或连接隔离的 MySQL 8，执行迁移与幂等 seed，并在结束后清理测试数据。
- [x] 登录成功、登录失败、首次改密、刷新轮换、旧刷新令牌重放、登出撤销、锁定、禁用用户撤销均有测试。
- [x] 断言只依赖 HTTP 状态码、稳定业务码、响应数据和数据库可观察结果，不直接调用内部 service。
- [x] 测试命令可重复执行，失败信息能定位到具体认证场景。

## Answer

- 新增 `app/admin/integration`：TestMain 创建独立 schema、执行 `manifest/sql/*.up.sql`、连续两次执行 `boot.Seed` 验证幂等，启动真实 HTTP 服务并注册真实中间件、Casbin 策略与 MySQL；结束后关闭服务、连接并删除 schema。
- 新增 `hack/test-integration.sh` 与 `app/admin` 的 `make test-integration`：默认启动隔离的 MySQL 8 容器，也支持通过 `TEST_DATABASE_DSN` 复用已有实例。
- 认证场景全部经 HTTP 断言，必要的撤销/锁定状态直接查询数据库；未直接调用内部 service 做断言。
- 集成测试暴露并修复了锁定计数缺陷：`locked_until` 用过去时间表示未锁定，原逻辑每次失败都会清零计数，导致 5 次失败永不锁定；现在仅在计数达到阈值时视为过期锁并重置。
- 验证：`make -C app/admin test-integration` 通过 9 个场景；`go test ./...`、`go vet ./...`、`go build ./...` 通过。CI 新增 MySQL 8 service 的 integration job。

## Review follow-up

- 增加锁定后正确密码拒绝、过期失败窗口与并发失败计数回归；数据库审计提供 15 分钟窗口，用户行锁保证计数和失败审计原子提交。
- 刷新请求校验 Origin，拒绝跨源、null、路径和协议不匹配；验证同源刷新和 Cookie 的 HttpOnly、Secure、SameSite、Path、有效期。
- seed 整批事务提交，策略写入归属 policy service；初始化验证失败 seed 不留下部分数据，成功 seed 连续运行两次。
- 集成包使用 integration 构建标签，显式运行缺少 DSN 时失败；CI 和脚本同步更新。HTTP 423 已补入 API 约定。
- 保留 CI 接入和锁定修复，它们用于保证认证验收可持续运行；seed 的资源专用 helper、认证入口维持清晰职责，无需为形式重复新增通用框架。

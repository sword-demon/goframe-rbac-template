# 06: CI Compose 冒烟与覆盖率门禁

**What to build:** 在 CI 中启动 Compose 全栈，执行迁移和 seed，等待健康检查，经 nginx 登录，验证生产配置关闭 Swagger，并清理栈；同时执行后端/前端测试和 service/authz 覆盖率门禁。

**Blocked by:** 02: Casbin 功能权限验收、03: 行级数据权限与审计归属验收、04: 敏感字段、软删除与 API 契约验收、05: 前端访问控制与会话行为.

**Status:** ready-for-agent

- [ ] CI 可启动 MySQL、migrate、seed、API、nginx，并在失败时输出可诊断日志。
- [ ] 冒烟覆盖管理员登录、健康检查、迁移/seed 幂等和 Swagger 关闭。
- [ ] service/authz 覆盖率低于 70% 时 CI 失败。
- [ ] 前端 typecheck、build、test 在 CI 中执行。
- [ ] 本地提供等价的冒烟命令，便于交付前复验。

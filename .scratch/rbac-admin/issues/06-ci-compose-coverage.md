# 06: CI Compose 冒烟与覆盖率门禁

**What to build:** 在 CI 中启动 Compose 全栈，执行迁移和 seed，等待健康检查，经 nginx 登录，验证生产配置关闭 Swagger，并清理栈；同时执行后端/前端测试和 service/authz 覆盖率门禁。

**Blocked by:** 02: Casbin 功能权限验收、03: 行级数据权限与审计归属验收、04: 敏感字段、软删除与 API 契约验收、05: 前端访问控制与会话行为.

**Status:** resolved
**Category:** enhancement

- [x] CI 可启动 MySQL、migrate、seed、API、nginx，并在失败时输出可诊断日志。
- [x] 冒烟覆盖管理员登录、健康检查、迁移/seed 幂等和 Swagger 关闭。
- [x] service/authz 覆盖率低于 70% 时 CI 失败。
- [x] 前端 typecheck、build、test 在 CI 中执行。
- [x] 本地提供等价的冒烟命令，便于交付前复验。

## Answer

- 新增 `hack/smoke-compose.sh`：构建并启动完整 Compose 栈，等待 nginx 与 API 健康检查，直连 API 验证 `/healthz`、`/readyz` 与 Swagger 关闭，经 nginx 使用管理员登录并调用 `/auth/me`，重复执行 migrate/seed 后校验 admin 与 `super_admin` 仍各一条；失败时输出容器状态与日志，结束时 `down -v`。
- 新增 `hack/test-coverage.sh` 与 `hack/check-coverage.py`：合并单元与集成 coverage profile，`internal/service` 与 `internal/service/authz` 均要求 ≥70%，低于阈值返回非零。
- 新增 `app/admin/integration/crud_lifecycle_test.go`：覆盖角色、权限、部门、用户的更新/删除/冲突/非法输入路径，把合并覆盖率从 58.6% 提升到 73.3%（authz 91.1%）。
- CI 增加 `compose-smoke` job；integration job 改为执行覆盖率门禁；前端 job 已包含 typecheck、build 与 test。冒烟失败时上传日志 artifact。
- `docker-compose.yml` 的 nginx 与 API 端口支持 `SMOKE_HTTP_PORT`、`SMOKE_API_PORT` 覆盖，默认值保持 8080/8000。
- 验证：`hack/test-coverage.sh` 输出 `internal/service/ 73.3%`、`internal/service/authz/ 91.1%`；`hack/smoke-compose.sh` 本地完整通过。

## Review follow-up

- CI 的冒烟密码改为 `${{ secrets.SMOKE_ADMIN_PASSWORD }}`，仓库内不再出现字面量；未配置时冒烟脚本自行生成一次性密码。
- 冒烟脚本与控制台日志统一脱敏 DSN 密码与 `accessToken`；登录失败只报“响应体已隐藏”，不再打印响应。
- 冒烟补充 `/api.json` 关闭断言、Casbin 策略计数、`migrate down -all` 后重新 `up` 的回滚验证；nginx 增加 Compose healthcheck。
- 冒烟任务改为 `if: always()` 上传脱敏日志，`up -d` 失败时明确提示 migrate/seed 可能失败。
- 新增 `hack/check-ci-contract.py` 并在 CI 执行，防止明文密码、日志泄露与缺失 down 验证回归。
- `check-coverage.sh` 的 service/authz 阈值改为独立参数；`check-coverage.py` 对非法阈值返回用法错误。
- `crud_lifecycle_test.go` 改用 `nonExistentID` 常量与 API 获取 `super_admin` id，不再直连数据库。
- 前端抽出 `router/paths.ts` 共享保留路径；`auth.logout` 失败时记录告警而非静默吞错。

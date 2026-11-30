# 06: CI 双库 matrix 与契约检查

**What to build:** 每次提交都在 MySQL 8 与 PostgreSQL 17 上跑集成测试与 Compose 冒烟，两库都执行覆盖率门槛；迁移版本缺失或 PG 冒烟退化会让 CI 直接失败。

**Blocked by:** 04, 05.

**Status:** ready-for-agent

- [ ] integration job 使用 MySQL/PostgreSQL 两库 matrix，按方言注入 `TEST_DATABASE_DSN` 并运行 `hack/test-coverage.sh`。
- [ ] compose-smoke job 使用两库 matrix，按方言设置 `SMOKE_DB` 并上传脱敏日志。
- [ ] 两库都执行 `internal/service` 与 `internal/service/authz` ≥70% 覆盖率门禁。
- [ ] backend job 运行迁移版本一致性检查。
- [ ] `hack/check-ci-contract.py` 的断言覆盖 PG 冒烟分支（overlay、`SMOKE_DB=postgres`、PG 行数/回滚检查、脱敏）。
- [ ] `python3 hack/check-ci-contract.py` 本地通过。

## Answer

（实现后补充）

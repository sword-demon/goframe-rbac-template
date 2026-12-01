# 06: CI 双库 matrix 与契约检查

**What to build:** 每次提交都在 MySQL 8 与 PostgreSQL 17 上跑集成测试与 Compose 冒烟，两库都执行覆盖率门槛；迁移版本缺失或 PG 冒烟退化会让 CI 直接失败。

**Blocked by:** 04, 05.

**Status:** resolved
**Category:** enhancement

- [x] integration job 使用 MySQL/PostgreSQL 两库 matrix，按方言注入 `TEST_DATABASE_DSN` 并运行 `hack/test-coverage.sh`。
- [x] compose-smoke job 使用两库 matrix，按方言设置 `SMOKE_DB` 并上传脱敏日志。
- [x] 两库都执行 `internal/service` 与 `internal/service/authz` ≥70% 覆盖率门禁。
- [x] backend job 运行迁移版本一致性检查。
- [x] `hack/check-ci-contract.py` 的断言覆盖 PG 冒烟分支（overlay、`SMOKE_DB=postgres`、PG 行数/回滚检查、脱敏）。
- [x] `python3 hack/check-ci-contract.py` 本地通过。

## Answer

- `integration` job 改为 matrix（`mysql`/`postgres`），每腿同时声明 `mysql:8.0` 与 `postgres:17-alpine` 服务（GitHub Actions 的 `services` 不支持条件声明），DSN 由 `matrix` 注入：MySQL 沿用空库名由 harness 建库，PostgreSQL 指向 `postgres` 维护库（harness 只建 schema，需要能建 schema 与 `citext` 的角色）。`fail-fast: false`，避免 PG 回归掩盖 MySQL 结果。
- `compose-smoke` job 改为 `db: [mysql, postgres]` matrix，`SMOKE_DB: ${{ matrix.db }}`，按方言分目录上传脱敏日志（artifact 名带方言）。
- 覆盖率门禁在每腿执行 `bash hack/test-coverage.sh`，两库各自合并 unit + integration profile 后跑 `internal/service` ≥70%、`internal/service/authz` ≥70%。
- `hack/check-ci-contract.py` 重写：按 job 块缩进作用域断言（防止 `frontend` 里的同名文本满足 `integration` 的断言）、断言前剔除整行注释（曾因脚本头部注释里出现 overlay 文件名而通过一个删掉 `-f` 参数的变异）、新增 PG 相关断言：overlay 文件与 `postgres:17-alpine`、`-f` 叠加、`SMOKE_DB` 默认值与两值、`psql` 行数、`table_schema = 'public'` 回滚计数、`postgres://` 迁移 URL、`down -all`、脱敏覆盖四种 scheme 拼写与 libpq `password=`、`compose-ps.txt` 必须脱敏、登录响应体不得出现在 `fail`/`echo` 中。

### 验证

- YAML 用真实解析器校验（环境无 PyYAML，用 Ruby：`YAML OK, jobs=backend,frontend,integration,compose-smoke`），另加 30 条结构断言（腿数、镜像、健康探针、matrix 插值、`if: always()`）。
- `python3 hack/check-ci-contract.py` → `ci contract ok`；`python3 hack/check-migration-parity.py` → `migration parity ok`。
- 变异测试证明断言会咬人：删 PG 腿、删 overlay `-f`、删 `SMOKE_DB` 插值、把 PG DSN 的库名清空、把回滚计数改成 `1=1`、删 `pgsql:` 脱敏规则、删 backend 的 parity 步骤——七处各自触发对应失败，恢复后重新通过。
- 本地按 workflow 的 DSN 各跑一遍 `hack/test-coverage.sh`：两库均 36 用例通过，`internal/service` 71.8%（1414/1970）、`internal/service/authz` 91.1%（41/45），门禁通过。

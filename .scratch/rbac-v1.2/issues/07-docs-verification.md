# 07: v1.2 文档收口与全量验收

**What to build:** 双库行为、命令与边界在文档中一致可查，roadmap 反映交付状态；全量构建、测试、覆盖率、双库集成与两种 Compose 冒烟通过，12 组验收口径逐条有证据。

**Blocked by:** 01, 02, 03, 04, 05, 06.

**Status:** resolved
**Category:** enhancement

- [x] `docs/roadmap.md` 将 PostgreSQL 移入已交付，引用 ADR-0015～0020。
- [x] `docs/testing.md` 移除「规划」措辞并记录实际验收证据；`docs/deployment.md` 改为 CSV 路径与双库备份/升级说明。
- [x] `docs/migrations.md`、`README.MD`、`AGENTS.md` 中与双库命令相关的内容准确。
- [x] `gofmt -l app`、`go build ./...`、`go vet ./...`、`go test ./...` 通过。
- [x] `hack/test-coverage.sh` 两库各自 ≥70%；`make test-integration` 与 `make test-integration-pg` 通过。
- [x] `SMOKE_DB=mysql` 与 `SMOKE_DB=postgres` 的 Compose 冒烟通过（Docker 可用时）。
- [x] 前端 `npm run build` 不受影响。
- [x] 规格的 12 组验收口径逐条记录证据。

## Answer

- `docs/roadmap.md` 新增「v1.2 已交付」并引用 ADR-0015～0020；`docs/testing.md` 改写为真实命令（两条 make、DSN scheme 选择、PG schema 隔离、双库覆盖率门禁、`SMOKE_DB` 冒烟）并加入 12 组验收口径证据表与两库覆盖率数字；`docs/deployment.md` 补 CSV 区划、overlay 用法、双库备份恢复、MySQL 原地升级、以及镜像配置回退与「本地 config.yaml 会被打进镜像」的风险；`docs/migrations.md` 修正迁移 CLI 与应用的 DSN 拼写差异、把类型映射限定为「新增 PG DDL」；`README.MD` 给 PG 起步路径与修正后的本地迁移配方；`AGENTS.md` 记录双库迁移/DSN 规则与「一套测试跑两方言」。
- 验收证据表逐条落在 `docs/testing.md`，每条都是实际执行过的命令与观察结果；覆盖率：MySQL 8 与 PostgreSQL 17 均为 `internal/service` 71.8%、`internal/service/authz` 91.1%。前端 `npm ci` + `npm run build` + 41 个 Vitest 用例通过。

### 文档纠错（本轮发现并修正，未照抄旧文案）

- 旧 `docs/migrations.md` 读起来像 `ON UPDATE CURRENT_TIMESTAMP` 已全局移除；实际 MySQL DDL 仍有 10 处，改为「新增 PostgreSQL DDL 的约束」并说明 MySQL 不变。
- 「权限删除后立即拒绝」从未被真正测试过：`permission.Delete` 在仍有 Casbin `p` 引用时返回 409，可删除的权限必然没有持有者；立即失效体现在**撤销**路径（`TestCasbinPermissionGrantAndRevoke`），按实际情况改写。
- README 的本地起步配方原先只应用 `000001`，随后 seed 报 `Table 'sys_config' doesn't exist`（已实跑复现），改为 `migrate ... up` 全量应用。
- 「本地 `config.yaml` 会被打进镜像」不是理论风险：构建时放入本地配置后，`address: ":9999"` 与带密钥的 link 确实进了镜像（`.gitignore` 覆盖该文件，`.dockerignore` 没有）。
- `mysql:` 前缀传给 migrate CLI 会被误解析（`Access denied for user 'mysql'@…`），据此在 `migrations.md`/`AGENTS.md` 写明两套拼写不能混用。

### Review follow-up

- `docs/testing.md` 的 PG 隔离说明更新为实际实现：`citext` 由 harness 确保在 `public`（已有则复用），`search_path` 为 `<it_schema>,<citext schema>,public`，复用库与全新库都可用，`DROP SCHEMA ... CASCADE` 不会带走扩展。
- README 的本地迁移配方改用 `--add-host=host.docker.internal:host-gateway` 与 `host.docker.internal:3307`（Docker Desktop 不支持 `--network host`）；在全新 MySQL 8 上实跑通过，6 个迁移全部应用，`schema_migrations` 为 `6,0`。

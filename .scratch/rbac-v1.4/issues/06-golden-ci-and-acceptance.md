# 06: golden、CI 与端到端验收

**What to build:** 生成器的输出与行为被测试锁住：两个 fixture 的全产物 golden、CLI 失败路径、重复生成幂等、覆盖优先级；生成输出在 CI 中完成编译与前端类型检查；一次人工端到端验收记录进测试文档。

**Blocked by:** 03、04、05.

**Status:** resolved
**Category:** enhancement

- [x] 最小表与富表两个 fixture 的全部产物 golden 覆盖，模板改动会显式失败。
- [x] CLI 失败路径（缺主键、未知类型、非法路由、漂移未确认）都有测试。
- [x] CI 在 MySQL/PostgreSQL 双库 matrix 上跑反查与 golden，并验证生成输出可编译、前端可类型检查。
- [x] 端到端验收（生成 → 迁移 → seed → 登录 → CRUD → 脱敏/审计/数据权限）在 `docs/testing.md` 有可复现记录。
- [x] `docs/codegen.md` 与实现一致，不再标注「设计待落地」。

## Answer

### Golden（`app/codegen/internal/render`）

- `golden_test.go` 把 `demoSpec`（`sys_demo`，最小）与 `richSpec`（`sys_notice_type`，含数据权限、审计、脱敏、字典、between）的全部产物写入 `testdata/golden/{demo,rich}/`，同目录的 `manifest.txt` 记录每个产物的路径与归属策略（`scaffold-once` / `generated-owned`），所以模板改动、产物增删、文件在两种归属间移动都会逐字节失败。
- 每个 fixture 由 `render_test.go` 的同一张合成表渲染；golden 的 import 前缀使用真实模块路径，产物可在仓库副本中直接编译。
- 生成规格同时写入 `testdata/specs/{demo,rich}.yaml`，集成套件用它与反查结果对比。
- 更新方式：`go test ./app/codegen/internal/render/ -run Golden -update`（只在确认模板改动后执行）。

### CLI 失败路径（`app/codegen/internal/cli/cli_test.go`）

`cli.go` 增加 `openProjectFn` 测试缝，命令体通过它取 root/DSN/loader；测试注入 `stubLoader` 与临时 `go.mod`，无需数据库：

- `TestInitRejectsTableWithoutIDPrimaryKey`：缺 `id` 主键 → exit 1，打印「缺少名为 id 的主键」，不写规格。
- `TestInitWarnsOnUnknownTypeButWritesSpec`：`geometry` → `warn shape: … 类型 geometry 未知`，仍写出规格且控件为 `input`。
- `TestValidateRejectsIllegalRoute`：路由 `notice types` → exit 1，`路由 "notice types" 非法`。
- `TestGenerateRefusesUnconfirmedDrift`：新增列未合并 → `规格与活表漂移，未写入任何文件` 且不渲染；`--force --dry-run` → `按 --force 继续生成` 并渲染产物。

### 双库反查 + 生成（`app/codegen/integration`）

- `pipeline_test.go`（`integration` 构建标签）在 `TEST_DATABASE_DSN` 指向的服务器里创建并复用 `codegen_it` 库，同一套测试体在两个方言上跑：
  - `TestPipelineMatchesGoldens`：按方言建 `sys_demo` / `sys_notice_type`，真实反查；`sys_demo` 的 `init` 推导规格必须与 `testdata/specs/demo.yaml` `DeepEqual` 相等（证明两端反查归一化一致）；富表用提交规格校验后生成，生成树与 golden 逐字节一致，写入清单与 `manifest.txt` 相同。
  - `TestDriftAndRefreshOnLiveTable`：加列 + 删列后 `validate` 恰好两条 drift、`generate` 拒绝；`Merge(keep)` 后删列仍阻塞；`Merge(drop)` 后 `validate` 干净、生成成功、再次生成零写入。
- 两个方言本地各跑一次均 `PASS`：MySQL 8（`rbac-v11-gen`，3307）与 PostgreSQL 17（`postgres:17-alpine`）。

### 编译与类型检查（`hack/test-codegen.sh`）

- `bash hack/test-codegen.sh <mysql|postgres> [--verify]`：先跑 `app/codegen/integration`，再用 `codegen_it` DSN 跑 `app/codegen/internal/...` 的集成测试（反查器）。
- `--verify`：要求干净检出（所有目标路径都不存在），缺 `gf` 时按 `go list -m` 的版本安装；真实 CLI 跑 `init --table sys_demo` → `generate`，富表复制提交的 `rich.yaml` 后 `generate`；随后 `go build ./...` 与 `npm run typecheck`；退出时删除生成的 11 个文件及空目录，失败路径也不会留下半成品。
- 本地两库均退出 0（含 `gf gen dao` 生成 DAO、`go build ./...`、`vue-tsc --noEmit`）。

### CI

- `.github/workflows/ci.yml` 新增 `codegen` job，`mysql` / `postgres` 双 matrix 腿复用与 integration 相同的 service 容器，注入 `TEST_DATABASE_DSN`，安装 Go、Node 与 `npm ci` 后执行 `bash hack/test-codegen.sh <dialect> --verify`；两条腿都不带条件跳过。
- `hack/check-ci-contract.py` 增加断言：codegen job 必须存在双方言 matrix、从 matrix 注入 DSN、执行带 `--verify` 的脚本、安装前端依赖；脚本必须包含集成套件、真实 CLI 的 `init`/`generate`、`go build ./...` 与 `npm run typecheck`。`python3 hack/check-ci-contract.py` → `ci contract ok`。

### 端到端验收（记录于 `docs/testing.md`）

MySQL 8 的一次性库 `codegen_e2e` 上执行：迁移 → 生成 `notice_type`（富规格）→ seed → 登录 → CRUD → 脱敏 → 审计 → 数据权限。实测要点：

- 生成写出 7 个模板产物 + 4 个 DAO 产物，`go build ./app/admin/...` 通过；seed 新增 `menu:system:notice_type` 与四个权限码。
- CRUD：201 / 200 / 200 / 重复删除 404，缺 `code` 422；管理员列表明文手机号，仅 `notice_type:list` 的用户得到 `139****0002`。
- 审计：`notice_type.create|update|delete` 与管理员查看列表的 `notice_type.sensitive.view`（`{"count":3,"scope":"list"}`）、受限用户被拒的 `authz.deny`。
- 数据权限：`DEPT` 角色 + 部门 2 的用户列表 `total:1`，只含部门 2 的行；创建 403 `RBAC_PERMISSION_DENIED`。

验收中发现并记录在文档里的两个限制：生成载荷只含 `form: true` 的字段（因此 `dept_id` 需由 SQL 或后续功能赋值，数据权限仍按表中列过滤）；唯一键冲突只在数据库有唯一索引时映射为 `CodeConflict`，fixture 无索引则重复值被接受。

### 文档

- `docs/codegen.md`：头部改为「v1.4 已落地」；修正「生成后自动 gofmt / 前端只打印提示」的错误描述（实际只 `go build ./app/admin/...`）；「测试」一节改为 golden / 双库管线 / CLI 失败路径 / `hack/test-codegen.sh --verify` / CI 的真实命令。
- `docs/testing.md`：命令、CI 说明，以及「v1.4 代码生成验收证据」的 5 项自动化表格与 MySQL 人工端到端 7 项表格（含可复现命令与限制）。

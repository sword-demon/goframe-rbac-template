# 测试与验收

## 命令

- 后端：`gofmt -l app`、`go build ./...`、`go vet ./...`、`go test ./...`（仓库根目录）。
- 集成测试：在 `app/admin` 执行 `make test-integration`（MySQL 8）或 `make test-integration-pg`（PostgreSQL 17）跑 HTTP 套件；在 `app/job` 执行同样的两个目标跑调度套件。默认用 Docker 启动对应数据库的隔离容器（随机端口、临时容器，退出即删除）；需要 Docker。
- `TEST_DATABASE_DSN` 的 scheme（`mysql:` / `pgsql:`）选择方言、驱动与迁移目录，两个 `make` 目标只是把方言传给 `hack/test-integration.sh`。环境里已有 `TEST_DATABASE_DSN` 时脚本直接复用它，不再起容器。
  复用示例：`TEST_DATABASE_DSN="mysql:root:root@tcp(127.0.0.1:3306)/?charset=utf8mb4&parseTime=true&loc=UTC" make test-integration`；PostgreSQL 用 `TEST_DATABASE_DSN="pgsql:postgres:postgres@tcp(127.0.0.1:5432)/goframe_rbac?sslmode=disable" make test-integration-pg`。
- 隔离方式按方言不同：MySQL 每次创建独立 database（`goframe_rbac_it_<纳秒>`），PostgreSQL 在 `TEST_DATABASE_DSN` 指定的库里创建独立 schema（`it_<纳秒>`）并通过 `search_path` 隔离，结束后 `DROP SCHEMA ... CASCADE`。因为 PG 只建 schema，DSN 必须指向一个**已存在**的库并允许该角色建 schema（CI 用 `postgres` 库）。`citext` 由 harness 统一安装在 `public`：库中已有该扩展时直接复用，没有时才创建（首次在空库上运行需要建扩展的权限）。运行期 `search_path` 为 `<it_schema>,<citext 所在 schema>,public`，所以复用库（例如已跑过迁移的 `goframe_rbac`）与全新库都可用，`DROP SCHEMA ... CASCADE` 也只删本次的 `it_*` schema，不会带走扩展。
- 集成包使用 `integration` 构建标签；普通 `go test ./...` 只运行单元测试。直接执行 `go test -tags integration ./app/admin/integration -count=1` 必须提供 `TEST_DATABASE_DSN`，缺少时立即失败并提示两条 make 命令。
- 代码生成器：`go test ./app/codegen/...` 跑单元测试与 golden（`app/codegen/internal/render`）；`bash hack/test-codegen.sh mysql|postgres` 跑反查 + golden 集成套件（`app/codegen/integration`，`integration` 构建标签）。加 `--verify` 时还会在干净检出里用真实 CLI 生成 `demo` 与 `notice_type`，执行 `go build ./...` 与 `npm run typecheck`，结束后删除生成文件。套件在 `TEST_DATABASE_DSN` 指向的服务器里创建并复用一个 `codegen_it` 库；未设置 DSN 时脚本自起对应容器，因此两库要各跑一次。
- 调度集成套件在 `app/job/integration`，与 admin 套件共用 `hack/test-integration.sh` 的方言选择：同一套测试体按 `TEST_DATABASE_DSN` 的 scheme 选驱动与迁移目录，**不为某一方言 fork 测试体**。覆盖：两个调度实例并发认领同一 `queued` 记录只执行一次、`running` 期间新触发记 `skipped`、`allow` 策略并发执行、panic 记 `failure`（不含任务参数）、超时记 `timeout` 并在截止附近结束、租约过期被接管且原记录记 `failure`、迟到结果不能覆盖接管、手动触发从 `queued` 走到终态且 `operator_id` 正确、库中编辑 cron/启停后被 reconcile 立即采纳。
- 认证回归覆盖锁定后正确密码拒绝、过期失败窗口重置、并发失败计数、跨 Origin 刷新拒绝、同源刷新允许及刷新 Cookie 安全属性。失败窗口从数据库审计记录计算，用户行锁保护计数更新与失败审计的事务提交。无 Origin 的非浏览器请求允许刷新；带 Origin 的请求须与 Host 和 HTTP/HTTPS 模式一致。代理必须保留原始 Host（包括端口）；刷新 Cookie 默认按 Host 判定 `Secure`（非 `localhost`/回环地址即启用），集成测试用 `SECURITY_COOKIE_SECURE` 显式覆盖该默认并断言 Cookie 属性。
- 前端：在 `web` 执行 `npm ci`、`vue-tsc --noEmit`、`npm run build`、`npm run test`（Vitest）。
- 覆盖率门禁分两层，都由 `bash hack/check-coverage.sh` 执行（`hack/test-coverage.sh` 负责合并 unit + integration profile 后调用它）：
  - 聚合线：两个 app 的 `internal/service` 各 ≥70%、`internal/service/authz` ≥70%（文档化承诺）。脚本分别测量 `app/admin` 与 `app/job` 的服务层（各自单测 + 集成），四个 profile 合并后交给门禁。
  - 逐包底线：`hack/coverage-baseline.txt` 为每个 app 的 `internal/service` 下每个包记录一个下限（当前值 = 实测减 1 个点），防止某个包塌陷却被另一个包的增长掩盖。底线前缀按 app 限定（`app/admin/...`、`app/job/...`），否则同名包会把两个 app 的代码合并进同一条底线。调度侧三条：`app/job/internal/service/config`、`app/job/internal/service/job`、`app/job/internal/service/schedule`。包变好时在同一次提交里把下限抬到新值减 1；下调需要写理由；新增包必须补一行，否则 `python3 hack/check-ci-contract.py` 失败。
  - 该脚本按当前 `TEST_DATABASE_DSN`（未设置时自起 MySQL 容器）跑一遍集成，因此两库要**各跑一次**，各自合并、各自执行门禁。CI 的 integration matrix 直接执行。
- Compose 冒烟：`SMOKE_DB=mysql bash hack/smoke-compose.sh`（默认）与 `SMOKE_DB=postgres bash hack/smoke-compose.sh`。脚本构建镜像、起栈、验证健康与就绪、断言 Swagger 与 OpenAPI 均关闭、经 nginx 管理员登录、重复执行 `migrate`/`seed` 后管理员/`super_admin`/Casbin 策略不重复、执行一次 `migrate down -all` 再 `up`，最后 `down -v`。失败时控制台与 `SMOKE_LOG_DIR` 日志均经过密码与令牌脱敏。可用 `SMOKE_HTTP_PORT`、`SMOKE_API_PORT`、`SMOKE_PROJECT` 覆盖端口与项目名。
- 静态契约：`python3 hack/check-migration-parity.py`（两方言目录版本集合、up/down 成对、PG DDL 类型映射与禁用写法）与 `python3 hack/check-ci-contract.py`（CI 与冒烟脚本的密钥、脱敏、回滚与双库 matrix 契约）。
- CI：GitHub Actions 执行后端、前端、集成测试与覆盖率门禁、代码生成验收，以及 Compose 冒烟；integration、codegen 与 compose-smoke 都按 MySQL/PostgreSQL 两库 matrix 执行。codegen job 安装 `gf` 与前端依赖后执行 `bash hack/test-codegen.sh <dialect> --verify`。冒烟任务无论成败都按方言上传 `compose-smoke-logs-<dialect>` 日志。`python3 hack/check-ci-contract.py` 在 backend job 中守卫 CI 与冒烟脚本的密钥/日志契约，并覆盖 PG 分支。

## 覆盖要求

- 两个 app 的 `internal/service` 与 `internal/service/authz` 要求 70% 覆盖率，两库分别执行。
- 逐包底线见 `hack/coverage-baseline.txt`；调度侧三包当前底线：`config` 6%、`job` 67%、`schedule` 88%。`job` 包保留低于「测量减一」的底线以吸收集成测试波动。
- 不设全局覆盖率门槛；关键安全路径必须有独立测试。

## v1.3 调度验收证据

以下结果均在本仓库实际执行得到；13 组口径逐条的命令与观察结果见 [`.scratch/rbac-v1.3/spec.md`](../.scratch/rbac-v1.3/spec.md) 的「验收口径」与票 07 的 `## Answer`。调度侧单元测试包：

- `app/job/internal/task`：注册表（重复/空 code、nil handler 拒绝，默认值夹取，按 code 排序）。
- `app/job/internal/service/schedule`：5 段 cron 校验与 6 段翻译、reconcile 增删改、重建行重新登记。
- `app/job/internal/service/job`：重叠决策矩阵、耗时计算、保留期截断。
- 集成（两库同跑）：`app/job/integration` 的 replica / overlap / lease / failure / manual / reconcile 场景。
- admin 侧（走 `app/admin/integration`）：三个权限码的 403 矩阵、422 非法 cron、`job.update`/`job.run.manual` 审计、菜单与权限种子幂等。

## v1.2 双库验收证据

以下结果均在本仓库实际执行得到，命令与观测结果一一对应。两库的集成用例是同一套测试体，不复制。

| # | 验收口径 | 证据命令 | 结果 |
| --- | --- | --- | --- |
| 1 | 方言选择 | `go tool nm` 查两个二进制；无 `DATABASE_DSN` 时跑 `seed` 依赖 `config.yaml` 的 MySQL link；`make test-integration` / `-pg` | `admin` 与 `seed` 各含 mysql 195 / pgsql 201 个驱动符号；未设 `DATABASE_DSN` 时 seed 经 `config.yaml` 建出 `admin`=1；两库集成各自通过 |
| 2 | 迁移 | `python3 hack/check-migration-parity.py`；`SMOKE_DB=mysql\|postgres bash hack/smoke-compose.sh`（内含 `down -all` → `up`）；`grep "CREATE EXTENSION" app/admin/manifest/sql/postgres/*.sql`；旧路径应用后改用新路径再 `migrate up` | parity ok；两库冒烟均含 `down -all` 后重新 `up`；`postgres/000001` 含 `CREATE EXTENSION IF NOT EXISTS citext`；已应用库改用新路径输出 `no change`，`schema_migrations` 仍为 `6,0` |
| 3 | Schema | `python3 hack/check-migration-parity.py`；在 `app/admin/manifest/sql/postgres/` 下 grep 反引号与 `ENGINE=`/`COLLATE`/`ON UPDATE CURRENT_TIMESTAMP`/`AUTO_INCREMENT`；`TestSoftDeleteSchemaUsesIntegerSentinel`、`TestSoftDeleteKeepsUniqueValuesReusable` | parity 断言 IDENTITY/SMALLINT/TIMESTAMPTZ/JSONB/CITEXT/CHAR_LENGTH 齐全；禁用写法零命中；两库软删除唯一键行为一致（活跃重复拒绝、删除后同名可建、历史保留） |
| 4 | 时间戳 | 集成 `TestTimestampsAreSetAndAdvance`；`grep -rn "ON UPDATE" app/admin/manifest/sql/` | 两库插入后 `created_at`/`updated_at` 非空，更新后 `updated_at` 前进、`created_at` 不变；PostgreSQL DDL 无 `ON UPDATE`（由 ORM 维护），MySQL 仍保留该列属性 |
| 5 | 种子 | `TestMain` 的失败回滚断言 + `verifyReferenceSeedCounts`（两次 `boot.Seed` 后比对）+ `TestSeedIsIdempotent`；手工改 `system.name` 后再跑一次 `go run ./cmd/seed` | 两次 seed 后 `sys_dict_type`=1、`sys_dict_item`=2、`sys_rank`=3、`sys_post`=2、`sys_region`=3347、管理员=1、`super_admin`=1、Casbin 策略=1；非法密码（73 字符）seed 失败后五张表计数均为 0（整批回滚）；手工值 `OPERATOR-EDITED` 重跑 seed 后保留，两库一致 |
| 6 | 区划 | `git ls-files \| grep -i region`；`go test ./app/admin/internal/boot/ -run TestBundledRegionSeedIntegrity`；集成 `TestRegionsAreReadOnlyAndSeeded` | 仅 `seeddata/regions.csv` 一份数据源，无 `regions.sql`；行数 3347、省份 31、父子完整性通过；两库读接口返回 3347 行且写接口 404 |
| 7 | 大小写 | 集成 `TestCaseInsensitiveIdentifiers`、`TestLoginAcceptsAnyCasing`；`grep -c CHAR_LENGTH app/admin/manifest/sql/postgres/*.sql` | 两库均拒绝第二个 `Admin`/`admin`（409）、不同大小写登录成功；PG 迁移共 16 处 `CHAR_LENGTH` CHECK |
| 8 | JSON | 集成 `TestAuditDetailRoundTrips` 与既有认证回归；`grep -rn "JSON_EXTRACT\|JSON_UNQUOTE" app/` | 两库 `detail` 写入并可经数据库与审计 API 两条路径读回；5 次失败锁定、成功重置等认证回归两库通过；方言专属 JSON 函数零命中 |
| 9 | 集成测试 | `make test-integration`、`make test-integration-pg`；无 DSN 跑 `go test -tags integration ./app/admin/integration` | 两库各自 ok（约 80s）；缺 DSN 时明确失败并提示 make 命令；PG 运行结束 `dropIsolation` 断言无 `it_*` schema 残留 |
| 10 | Compose | `SMOKE_DB=mysql bash hack/smoke-compose.sh`、`SMOKE_DB=postgres bash hack/smoke-compose.sh` | 两库均输出 `smoke ok`：nginx、健康、就绪、Swagger/OpenAPI 关闭、管理员登录、migrate 幂等与 `down -all`→`up`、seed 幂等、行数 `1 1 1`；base 文件仍起 MySQL，PG 经 overlay 且顺序为 `migrate -> seed -> api` |
| 11 | CI | `python3 hack/check-ci-contract.py`；`.github/workflows/ci.yml` 的 integration/compose-smoke matrix | `ci contract ok`；integration 与 compose-smoke 均为 mysql/postgres 双矩阵，两腿都跑 `hack/test-coverage.sh`；backend job 跑 `check-migration-parity.py`；契约同时守卫 `.dockerignore` 的本地配置排除规则与逐包覆盖率底线是否齐全 |
| 12 | 代码与文档 | `cat app/admin/hack/config.yaml`；`grep -rln "citext\|JSONB\|pgsql\|postgres" app/admin/internal/dao app/admin/internal/model`；本组文档 | `gf gen dao` 仍以 MySQL link 为源；生成代码无方言引用；`migrations.md`/`testing.md`/`deployment.md`/`roadmap.md` 已反映双库命令与边界 |

覆盖率（`bash hack/test-coverage.sh`，两库各一次）：

| 方言 | `internal/service`（含 authz） | `internal/service/authz` | 逐包底线 | 门禁 |
| --- | --- | --- | --- | --- |
| MySQL 8 | 72.2%（1455/2015） | 91.1%（41/45） | 22 条全部 ok | ok |
| PostgreSQL 17 | 72.2%（1455/2015） | 91.1%（41/45） | 22 条全部 ok | ok |

其余全量校验：`gofmt -l app` 无输出；`go build ./...`、`go vet ./...`、`go test ./...` 通过；前端 `npm ci` + `npm run build` + `npm run test` 通过（11 个文件、41 个用例）。

## v1.4 代码生成验收证据

自动化部分（本地 MySQL 8 容器与 PostgreSQL 17 容器各执行一次；命令与结果一一对应）：

| # | 验收口径 | 证据命令 | 结果 |
| --- | --- | --- | --- |
| 1 | 全产物 golden | `go test ./app/codegen/internal/render/ -run Golden -count=1` | 两个 fixture（`sys_demo`、`sys_notice_type`）的全部产物与 `manifest.txt` 逐字节一致；模板或归属策略改动会直接失败 |
| 2 | CLI 失败路径 | `go test ./app/codegen/internal/cli/ -count=1` | 缺 `id` 主键拒绝且不写规格；未知类型打印 `warn` 但写出规格；非法路由 `validate` 返回 1；未确认漂移 `generate` 拒绝，`--force` 打印 `按 --force 继续生成` 后渲染 |
| 3 | 双库反查 + 生成 | `TEST_DATABASE_DSN=... go test -tags integration ./app/codegen/integration -count=1 -v` | MySQL 8 与 PostgreSQL 17 均 `PASS`：`sys_demo` 的推导规格与提交规格完全相等，两个 fixture 的生成树与 golden 一致；漂移用例覆盖新增列拒绝、`--refresh` 合并、`--drop-columns` 确认、重复生成零写入 |
| 4 | 编译与类型检查 | `TEST_DATABASE_DSN=... bash hack/test-codegen.sh mysql --verify`（postgres 同理） | 两库均退出 0：真实 CLI 生成 `demo`（`init` → `generate`）与 `notice_type`（提交的富规格），`go build ./...` 与 `npm run typecheck` 通过，脚本退出时删除生成文件 |
| 5 | CI | `.github/workflows/ci.yml` 的 `codegen` job；`python3 hack/check-ci-contract.py` | 双库 matrix 各跑 `hack/test-codegen.sh <dialect> --verify`；契约脚本断言 matrix、DSN scheme、`npm ci` 与脚本内的反查/生成/编译/类型检查命令都存在 |

### 人工端到端验收（MySQL 8，富表 `notice_type`）

在一次性库 `codegen_e2e` 上执行，富表用 `app/codegen/integration/pipeline_test.go` 的 MySQL fixture DDL 建表，规格直接用提交的 `app/codegen/internal/render/testdata/specs/rich.yaml`：

```bash
migrate -path app/admin/manifest/sql/mysql -database "mysql://root:root@tcp(127.0.0.1:3307)/codegen_e2e" up
cp app/codegen/internal/render/testdata/specs/rich.yaml app/admin/manifest/codegen/notice_type.yaml
DSN='mysql:root:root@tcp(127.0.0.1:3307)/codegen_e2e?charset=utf8mb4&parseTime=true&loc=UTC'
go run ./app/codegen generate --module notice_type --root "$PWD" --dsn "$DSN"
cd app/admin && DATABASE_DSN="$DSN" ADMIN_INITIAL_PASSWORD=... go run ./cmd/seed
DATABASE_DSN="$DSN" go run .   # :8000
```

| 口径 | 操作 | 观察结果 |
| --- | --- | --- |
| 生成 | `generate` | 写出 7 个模板产物 + 4 个 `gf gen dao` 产物，`go build ./app/admin/...` 通过，exit 0，`生成完成` |
| 迁移 + 种子 | `migrate up`、`seed` | 7 个迁移全部应用；`[INFO] seed completed`；新增权限 id 54-58：`menu:system:notice_type` 与 `notice_type:list/create/update/delete` |
| 登录 | `POST /api/v1/auth/login` | 200，`roles:["super_admin"]`、`mustChangePassword:true`；改密前管理接口返回 `403 AUTH_PASSWORD_CHANGE_REQUIRED`，`PUT /api/v1/profile/password` 后恢复 |
| CRUD | `POST/PUT/DELETE /api/v1/notice-types` | 创建 201；更新 200；删除 200；重复删除 404 `RESOURCE_NOT_FOUND`；缺少 `code` 返回 422 `REQUEST_VALIDATION_FAILED 编码不能为空` |
| 脱敏 | 管理员与受限用户分别 `GET /api/v1/notice-types` | 管理员（`sensitive:view`）返回明文 `"phone":"13800000001"`；仅 `notice_type:list` 的用户返回 `"phone":"139****0002"` |
| 审计 | 查询 `sys_audit_log` | `notice_type.create` ×4、`notice_type.update`、`notice_type.delete` ×2，以及管理员查看列表触发的 `notice_type.sensitive.view`（`{"count":3,"scope":"list"}`）；受限用户被拒时写 `authz.deny` |
| 数据权限 | 角色 `notice_dept2`（`dataScopeType=DEPT`，仅 `notice_type:list`）+ 部门 2 的用户 | 列表 `total:1`，只含部门 2 的行；创建返回 403 `RBAC_PERMISSION_DENIED`，且不产生 `sensitive.view` 审计 |

已知限制（验收中实际遇到，不是生成器回归）：

- 生成的 `CreateReq` 只包含规格里 `form: true` 的业务字段；`dept_id` / `created_by` 不出现在载荷里，因此通过 API 建的行 `dept_id` 为 0，验收中用 SQL 赋了部门再验证 `DEPT` 过滤。数据权限仍按表中的 `dept_id` 正确过滤。
- 生成器只把数据库的唯一键冲突映射为 `CodeConflict`；fixture DDL 没有唯一索引，所以重复 `code` 被接受。需要唯一约束时应在迁移里声明。

## v1.5 代码生成验收证据

自动化部分（命令与结果一一对应）：

| # | 验收口径 | 证据命令 | 结果 |
| --- | --- | --- | --- |
| 1 | 全产物 golden | `go test ./app/codegen/internal/render/ -run Golden -count=1` | 五个 fixture（`demo`、`rich`、主子表 `aggregate`、树表 `tree`、导入导出与批量 `sheet`）的全部产物与 `manifest.txt` 逐字节一致；模板或归属策略改动会直接失败 |
| 2 | CLI 失败路径 | `go test ./app/codegen/internal/cli/ -count=1` | 在 v1.4 的缺主键、未知类型、非法路由、未确认漂移之外，`TestValidateRejectsCapabilityFailures` 覆盖主子表组合导入、缺部门表单字段、非法 `batchField`、子表超过 3 张；四处均返回 1 且不渲染任何文件，其中缺部门字段在 `--force` 下同样拒绝 |
| 3 | 双库反查 + 生成 | `TEST_DATABASE_DSN=... go test -tags integration ./app/codegen/integration -count=1 -v` | MySQL 8 与 PostgreSQL 17 同一套测试体，五个 fixture 的推导与生成树都与 golden 一致 |
| 4 | 编译与类型检查 | `bash hack/test-codegen.sh <dialect> --verify` | 真实 CLI 生成 `demo`、`notice_type`、`contract`、`category`、`contact` 五个模块，`go build ./...` 与 `npm run typecheck` 通过，脚本退出时删除生成文件 |
| 5 | CI | `.github/workflows/ci.yml` 的 `codegen` job | 双库 matrix 各跑 `hack/test-codegen.sh <dialect> --verify`；`python3 hack/check-ci-contract.py` 守卫该命令与前端类型检查 |

### 人工端到端验收（MySQL 8 与 PostgreSQL 17）

MySQL 8.0.41 与 PostgreSQL 17 各在一次性库 `codegen_e2e` 上执行同一套走查：用 `app/codegen/integration/pipeline_test.go` 的 fixture DDL 建 `sys_contract`（含 2 张子表）、`sys_category`、`sys_contact`，规格直接用提交的 `aggregate.yaml`、`tree.yaml`、`sheet.yaml`，再 `generate` 三个模块、`migrate up`、`seed`，服务监听 `:8015`。下表的观察结果在两库上一致。

| 口径 | 操作 | 观察结果 |
| --- | --- | --- |
| 主子表 | `POST /api/v1/contracts` 带 1 条条款与 1 个附件，再 `PUT` 换成另一条条款并清空附件 | 201，返回 `id`；更新后旧条款 `deleted_at` 非 0、新条款存活 1 行、附件表 0 行，审计 `contract.update` 的 detail 记 `created:1, deleted:1` |
| 主子表删除 | `DELETE /api/v1/contracts/{id}` | 200；主表与子表行一并软删除 |
| 树 | 建根与子节点，把根的 `parentId` 改为子节点 | 422 `VALIDATION_TREE_CYCLE` |
| 树删除保护 | 删除仍有子节点的根 | 409 `RBAC_TREE_HAS_CHILDREN`；`GET /api/v1/categorys/tree` 返回根包含子的嵌套 |
| 导入失败回滚 | 导入一行级别不在字典 `contact_level` 内的数据 | 422 `REQUEST_VALIDATION_FAILED`，`data.errors` 指出第 2 行「级别」；`sys_contact` 中没有该行 |
| 导入成功 | 导入张三、李四两行 | `data.imported` 为 2 |
| 导出 | 管理员与仅 `contact:list`、`contact:export` 的用户分别导出 | 管理员（`sensitive:view`）电话为明文 `13800000001`；只读用户为 `138****0001` |
| 批量 | `POST /api/v1/contacts/batch-update` 把两行 `status` 置 0，再 `batch-delete` | 两次 `affected` 均为 2；两行 `status=0` 且 `deleted_at` 非 0，存活行 0，`contact.batch_update` 审计恰好 1 条 |

MySQL 8.0.41 走查（2026-12-06）：`mysql:8.0` 容器就绪后建库建 fixture 表，7 个迁移全部应用，`seed` 完成；三个模块生成后真实服务启动成功，即同时验证了生成代码可编译。走查前用 SQL 建 `contact_level` 字典（重要=`high`、普通=`normal`），其余步骤与表内一致。失败导入返回 422 `REQUEST_VALIDATION_FAILED`，`data.errors` 指出第 2 行「级别」，`code=bad-1` 未落库；成功导入 `data.imported=2`；管理员导出电话为明文，仅 `contact:list` + `contact:export` 的用户导出为掩码；批量更新与删除 `affected` 均为 2，两行 `status=0` 且 `deleted_at` 非 0，存活行 0，`contact.batch_update` 审计恰好 1 条。此前 PostgreSQL 17 的同一走查也全部通过。

## 验收清单

- 认证：登录成功/失败、5 次失败锁定、刷新轮换、旧刷新令牌重放触发令牌族撤销、登出撤销、禁用用户令牌立即失效。
- 授权：角色授予/撤销、超级管理员通配符、撤销后立即拒绝、被角色引用的权限删除返回 409。
- 数据权限：五种范围、多角色并集、多部门并集、审计日志部门快照（调岗与部门删除后保持稳定）、审计清理不留孤儿快照。
- 脱敏：手机号/邮箱/身份证/银行卡/地址规则、`sensitive:view` 明文查看与审计。
- 软删除：`deleted_at BIGINT NOT NULL DEFAULT 0` 哨兵、活跃记录唯一约束、删除写入 Unix 时间戳、删除记录不阻塞同名新建。
- API：`400/401/403/404/409/422/429/500` 映射、请求 ID、分页空数组。
- 前端：权限指令、动态路由、令牌刷新队列、403/404 页面。
- 部署：Compose 启动、健康检查、管理员登录、迁移与种子幂等（两库）。
- v1.1 基础数据：字典类型/项 CRUD、同类型默认项唯一、`value` 不可变、类型被引用时删除冲突、缓存写入后失效；参数类型校验、公开参数、内置参数不可删除；职级/岗位 CRUD、选项接口、被用户引用时删除冲突、用户任职与职级解绑；区划 3347 行/31 省、`110000→110100→110101` 父子链、非法 `parentCode` 返回空数组、写接口 404；无权限用户管理端点 403、查询与选项接口 200。
- v1.2 双库：见 v1.2 小节的 12 组证据表。
- v1.3 调度：见「v1.3 调度验收证据」小节的单元/集成包清单与票 07 的逐条命令。
- v1.4 代码生成：见「v1.4 代码生成验收证据」小节的自动化 5 项与 MySQL 人工端到端 7 项（生成、迁移、种子、登录、CRUD、脱敏、审计、数据权限）。
- v1.5 代码生成增强：见「v1.5 代码生成验收证据」小节的自动化 5 项，以及 MySQL 8 与 PostgreSQL 17 各自完成的人工端到端（主子表 diff 与级联、树防环与删除保护、导入回滚与成功、导出脱敏、批量更新删除与汇总审计）。

## 当前状态

- 单元测试：`mask`、令牌哈希、前端树工具、权限指令、路由守卫、动态路由安装/清理、令牌刷新队列、authz 决策与拒绝审计；`boot` 的方言判定、PG DSN UTC 归一化、区划 CSV 完整性；调度的 `task` 注册表、`schedule` cron 翻译与 reconcile、`job` 重叠与保留期。
- 集成测试（两库同跑）：认证、授权、数据权限、敏感字段与 API 契约、软删除、v1.1 基础数据、v1.2 的跨库断言（大小写、`detail` 往返、时间戳前进），v1.3 调度的认领/重叠/租约/失败/手动触发/reconcile，以及 v1.4 代码生成器的反查 + golden + 漂移/刷新管线，v1.5 的主子表、树表、导入导出与批量则由五个 fixture 的 golden、CLI 失败路径与双库端到端验收覆盖。
- 已无「待补」项。原先挂起的「权限删除后立即拒绝」实际由两条既有断言共同保证：撤销角色的权限后同一会话立即 403（`TestCasbinPermissionGrantAndRevoke`）；删除仍被角色引用的权限返回 409（`TestPermissionLifecycleAndGuards`），因此可被删除的权限必然已无角色持有。

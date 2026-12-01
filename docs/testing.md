# 测试与验收

## 命令

- 沙箱前提：在 agent 沙箱内执行 `go build`/`go vet`/`go test` 与依赖 Docker 的 `hack/test-*.sh` 会因无法访问 `~/go/pkg/mod`、`~/Library/Caches/go-build` 和 Docker daemon 而失败；这些命令需在沙箱外运行（`dangerouslyDisableSandbox` 或等价方式）。
- 后端：`gofmt -l app`、`go vet ./...`、`go test ./...`。
- 集成测试：在 `app/admin` 执行 `make test-integration`（MySQL 8）或 `make test-integration-pg`（PostgreSQL 17）。默认用 Docker 启动对应数据库的隔离容器（随机端口、临时容器）；`TEST_DATABASE_DSN` 的 scheme（`mysql:` / `pgsql:`）选择方言与迁移目录。MySQL 每次创建独立 database；PostgreSQL 每次创建独立 schema 并通过 `search_path` 隔离，结束后删除。
  复用示例：`TEST_DATABASE_DSN="mysql:root:root@tcp(127.0.0.1:3306)/?charset=utf8mb4&parseTime=true&loc=UTC" make test-integration`；PostgreSQL 用 `TEST_DATABASE_DSN="pgsql:postgres:postgres@tcp(127.0.0.1:5432)/goframe_rbac?sslmode=disable" make test-integration-pg`。
- 集成包使用 `integration` 构建标签；普通 `go test ./...` 只运行单元测试。直接执行 `go test -tags integration ./app/admin/integration -count=1 -v` 必须提供 `TEST_DATABASE_DSN`，缺少配置会失败；方言由 DSN scheme 决定。初始化还验证 seed 失败后整批数据回滚。
- 认证回归覆盖锁定后正确密码拒绝、过期失败窗口重置、并发失败计数、跨 Origin 刷新拒绝、同源刷新允许及刷新 Cookie 安全属性。失败窗口从数据库审计记录计算，用户行锁保护计数更新与失败审计的事务提交。无 Origin 的非浏览器请求允许刷新；带 Origin 的请求须与 Host 和 HTTP/HTTPS 模式一致。代理必须保留原始 Host（包括端口）；刷新 Cookie 默认按 Host 判定 `Secure`（非 `localhost`/回环地址即启用），集成测试用 `SECURITY_COOKIE_SECURE` 显式覆盖该默认并断言 Cookie 属性。
- 前端：`vue-tsc --noEmit`、`npm run build`、`npm run test`（Vitest）。
- 覆盖率门禁：`bash hack/test-coverage.sh` 合并单元与集成覆盖，要求 `internal/service` ≥70%、`internal/service/authz` ≥70%；MySQL 与 PostgreSQL 各自合并、各自执行门禁。CI 的 integration matrix 直接执行该命令。
- Compose 冒烟：`bash hack/smoke-compose.sh` 构建并启动 MySQL、migrate、seed、API、nginx，验证健康检查、Swagger 与 OpenAPI 均关闭、经 nginx 管理员登录、重复执行 migrate/seed 后管理员/`super_admin`/Casbin 策略不重复，并执行一次 `migrate down -all` 再 `up` 验证回滚。失败时控制台与 `SMOKE_LOG_DIR` 日志均经过密码与令牌脱敏。可用 `SMOKE_HTTP_PORT`、`SMOKE_API_PORT` 覆盖端口。
- CI：GitHub Actions 执行后端、前端、集成测试与覆盖率门禁，以及 Compose 冒烟；integration 与 compose-smoke 都按 MySQL/PostgreSQL 两库 matrix 执行。冒烟任务无论成败都上传 `compose-smoke-logs`。`python3 hack/check-ci-contract.py` 在 backend job 中守卫 CI 与冒烟脚本的密钥/日志契约，并覆盖 PG 分支。

## 覆盖要求

- `internal/service` 与授权相关包要求 70% 覆盖率。
- 不设全局覆盖率门槛；关键安全路径必须有独立测试。

## 验收清单

- 认证：登录成功/失败、5 次失败锁定、刷新轮换、旧刷新令牌重放触发令牌族撤销、登出撤销、禁用用户令牌立即失效。
- 授权：角色授予/撤销、超级管理员通配符、权限删除后立即拒绝。
- 数据权限：五种范围、多角色并集、多部门并集、审计日志部门快照（调岗与部门删除后保持稳定）、审计清理不留孤儿快照。
- 脱敏：手机号/邮箱/身份证/银行卡/地址规则、`sensitive:view` 明文查看与审计。
- 软删除：`deleted_at BIGINT NOT NULL DEFAULT 0` 哨兵、活跃记录唯一约束、删除写入 Unix 时间戳、删除记录不阻塞同名新建。
- API：`400/401/403/404/409/422/429/500` 映射、请求 ID、分页空数组。
- 前端：权限指令、动态路由、令牌刷新队列、403/404 页面。
- 部署：Compose 启动、健康检查、管理员登录、迁移与种子幂等。
- v1.1 基础数据：字典类型/项 CRUD、同类型默认项唯一、`value` 不可变、类型被引用时删除冲突、缓存写入后失效；参数类型校验、公开参数、内置参数不可删除；职级/岗位 CRUD、选项接口、被用户引用时删除冲突、用户任职与职级解绑；区划 3347 行/31 省、`110000→110100→110101` 父子链、非法 `parentCode` 返回空数组、写接口 404；无权限用户管理端点 403、查询与选项接口 200。
- v1.2 双库（规划）：同一套集成测试在 MySQL 8 与 PostgreSQL 17 上通过；PG 使用 `citext` 的标识列在 `Admin`/`admin` 上触发唯一冲突且登录大小写不敏感；`detail` 可写可读；两库 seed 计数一致；迁移目录版本集合一致；两库 `up → down -all → up` 通过；`SMOKE_DB=postgres` 的 Compose 冒烟通过。

## v1.2 PostgreSQL（规划）

- 目标态命令与验收口径见 `.scratch/rbac-v1.2/spec.md` 与 ADR-0015 至 ADR-0020；实现前本节不代表已交付。

## 当前状态

- 已实现单元测试：`mask`、令牌哈希、前端树工具、权限指令、路由守卫、动态路由安装/清理、令牌刷新队列、authz 决策与拒绝审计（82.2%）。
- 已实现认证集成测试：登录成功/失败、首次改密、刷新轮换、旧刷新令牌重放触发令牌族撤销、登出撤销、5 次失败锁定、禁用用户令牌撤销、迁移与幂等 seed。
- 已实现授权集成测试：角色权限授予/撤销即时生效、超级管理员通配符、普通用户默认拒绝、非超级管理员 10 条越权路径 403、拒绝审计。
- 已实现数据权限集成测试：五种范围、多角色/多部门并集、部门移动、部门删除后审计快照保留、审计清理同步删除快照、越权空结果。
- 已实现敏感字段与 API 契约集成测试：五类字段默认脱敏、`sensitive:view` 明文查看与审计、软删除后唯一值复用且历史保留、`400/401/403/404/409/422/429/500` 映射、响应 `X-Request-Id`、分页空数组。
- 已实现软删除集成测试：四张唯一业务表（用户/部门/角色/权限）使用整数哨兵，schema 与唯一索引契约、Unix 时间戳写入、同名/同编码重新创建及历史保留均有断言。
- 已实现 v1.1 基础数据集成测试（`app/admin/integration/reference_data_test.go`）：字典生命周期与缓存失效、参数四种值类型的公开读取与缓存失效、内置参数保护、职级岗位与用户任职（含软删除清理任职）、区划只读与种子完整性、无权限默认拒绝（列表与写接口两侧）。
- 种子幂等由 `main_test.go` 的 `verifyReferenceSeedCounts` 在两次 `boot.Seed` 后断言字典/参数/职级/岗位/区划行数不变。
- 已实现 v1.1 单元测试：`refcache` TTL 与删除、`refdata` 分页边界/状态校验/布尔列/时间格式化、参数值校验与类型转换（含 1024 字符边界）、区划种子正则完整性（行数、唯一码、省份数、父子层级）、前端字典客户端缓存/并发去重/失败不缓存/标签回退、停用职级岗位保留展示、区划节点叶子判定。
- 待补：权限删除后立即拒绝。

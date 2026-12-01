# 部署

## Compose 基线

- 服务：`mysql:8.0`（默认）、一次性 `migrate`、一次性 `seed`、`api`、`job`、`nginx`；PostgreSQL 17 通过 `docker-compose.postgres.yml` overlay 提供，复用同一套 `api`/`job`/`nginx` 定义。
- nginx 托管 SPA 并反向代理 `/api`；数据库使用持久卷（MySQL `mysql-data`、PostgreSQL `pg-data`）；API、nginx 与数据库均配置健康检查。
- 配置通过环境变量覆盖 `config.yaml` 默认值；密钥只走环境变量，不写入镜像或仓库。
- 关键环境变量：`DATABASE_DSN`、`ADMIN_INITIAL_PASSWORD`、`SECURITY_COOKIE_SECURE`、`ENABLE_SWAGGER`。
- 刷新 Cookie 的 `Secure` 默认按 Host 判定：请求目标是 `localhost`/回环地址时为 `false`（本地 HTTP 开发），其余地址为 `true`；`SECURITY_COOKIE_SECURE`（环境变量，优先）或 `security.cookieSecure`（配置）一旦显式设置即覆盖该默认，非法取值回退到 Host 判定。因此经域名或内网 IP 走纯 HTTP 的部署必须显式设置 `SECURITY_COOKIE_SECURE=false`，否则浏览器不会保存刷新 Cookie。
- 启动顺序：`migrate -> seed -> (api 与 job 并行)`。`api` 与 `job` 互不依赖，都只依赖一个已迁移、已种子的库；`job` 服务与 `api` 一样带健康检查（见下节）。

## 镜像内的配置回退

- `manifest/config/config.yaml` 被 `.gitignore` 忽略（含本地 DSN 与密钥），干净检出没有该文件。此时 GoFrame 会回退到 `server.address: ":0"`，API 监听随机端口，镜像对外发布的 `8000` 与健康检查都匹配不上。
- 因此 `app/admin/Dockerfile` 在构建末尾执行：构建上下文里没有 `manifest/config/config.yaml` 时，把提交在仓库里的 `config.default.yaml` 复制成它。镜像自带一份可用默认配置，`8000` 端口与健康检查成立；部署再用环境变量覆盖真正需要变的项。
- `.dockerignore` 排除了 `manifest/config/config.yaml`，因此本地那份被 git 忽略的配置不会进入构建上下文，镜像只会用 `config.default.yaml`——本地 DSN 或密钥不会被固化进交付物。构建上下文里若仍有该文件（例如改了 ignore 规则），Dockerfile 的 `[ ! -f ]` 判断会跳过复制，风险重新出现，`hack/check-ci-contract.py` 会断言这条 ignore 规则存在。

## PostgreSQL（v1.2）

- PostgreSQL 17 与 MySQL 8 同级为受支持数据库，默认仍为 MySQL。PG 使用 overlay：`docker compose -f docker-compose.yml -f docker-compose.postgres.yml up -d`，服务顺序仍为 `migrate -> seed -> api`。
- overlay 只改数据库接线：`postgres` 服务替换 `mysql`（base 里的 `mysql` 被放入非激活 profile），`migrate` 指向 `/migrations/postgres` 与 `postgres://...?sslmode=disable`，`seed`/`api` 改用 `DATABASE_DSN=pgsql:...`。数据在 `pg-data` 卷。
- 切换数据库只改 `DATABASE_DSN` 的 scheme：同一个镜像既服务 MySQL 客户也服务 PostgreSQL 客户，不需要第二套镜像或 Compose 文件。
- TLS：本地与 Compose 用 `sslmode=disable`；生产按托管 PG 要求设置 `require` 或 `verify-full`。会话时区由应用在 DSN 上固定为 UTC（`timezone=UTC`）。
- 冒烟：`SMOKE_DB=postgres bash hack/smoke-compose.sh`（默认 `SMOKE_DB=mysql`）。

## 调度进程（v1.3）

- **部署形态**：`app/job` 是与 `api` 平级的独立进程（ADR-0021），可以单副本也可以多副本。多副本安全：同一条 `queued` 记录只会被一个实例用 `FOR UPDATE SKIP LOCKED` 认领（ADR-0023），因此扩副本只会提高吞吐，不会重复执行。
- **产物**：`app/job/Dockerfile` 从仓库根构建静态二进制（与 admin 镜像同构），运行阶段携带 `app/job/manifest`；构建上下文没有 `manifest/config/config.yaml` 时回退到提交在仓库里的 `config.default.yaml`。Compose 的 `job` 服务用它构建；kustomize base 提供 `goframe-rbac-job` Deployment 与 Service。也可以直接 `cd app/job && go build -o job .` 得到二进制。
- **所需配置**：只有数据库连接和探针地址两项是部署相关的。
  - `DATABASE_DSN`（环境变量，优先于 `config.default.yaml` 的本地 link）：与 `api`/`seed` 用同一个 DSN，`mysql:`/`pgsql:` scheme 选择方言。
  - `JOB_HTTP_ADDRESS`（环境变量，优先）或 `scheduler.address`（配置，默认 `:8100`）：探针监听地址。
  - 进程以 UTC 运行（`main.go` 固定 `time.Local = time.UTC`），库中 5 段 cron 按 UTC 求值，时间列统一 UTC。
- **暴露端口**：`8100`。Compose 映射为 `SMOKE_JOB_PORT`（默认 `18100`），kustomize 的 Service 暴露 `8100`。该端口只服务探针，不承载业务 API，不需要对外网开放，只需让编排器的健康检查能访问。
- **健康检查语义**：
  - `/healthz`（存活）：进程活着并能响应就返回 200。数据库不可用不会让它失败——一个连不上库的调度进程仍然是活着的，重启它并不能修好数据库。
  - `/readyz`（就绪）：数据库可 ping **且** 调度循环在 30 秒内跑过一轮才返回 200，否则 503 并在响应体与日志里写明原因（`database is unreachable` / `scheduler loop has not run recently`）。
  - **健康检查该用 `/readyz`**：Compose 的 `healthcheck` 与 kustomize 的 `readinessProbe` 都调用它，`livenessProbe` 用 `/healthz`。这样编排器会把「连不上库」或「调度循环卡住」的实例摘出，而不是让它保持绿色。
- **日志**：`logger.stdout: true`，进程日志写 stdout，由容器运行时收集（`docker logs` / Compose 日志 / k8s 日志），与 `api` 一致。执行结果不靠翻日志——每次执行都落在 `sys_job_run`，管理后台「系统监控 → 任务调度 → 执行记录」可按任务、状态、时间筛选，`error_message` 与 `result_summary` 保留失败原因。`/readyz` 失败时也会在日志里说明原因。
- **执行记录保留期**：内置任务 `system.job_runs.cleanup` 每天 03:00 UTC 清理**终态**记录（`success`/`failure`/`skipped`/`timeout`），`queued`/`running` 属于进行中的工作项，永不清理。保留窗口取自系统参数 `job.retentionDays`，默认 30 天（`app/job/internal/consts` 的 `DefaultRetentionDays`）。该参数**默认不写入种子**，缺失、为空或非正整数时调度进程回退到 30 天而不是清空。修改方法：在管理后台「系统参数」新建或修改 `job.retentionDays`（参数类型 `int`，值即天数），下一轮清理任务即读取新值，无需重启；job 进程只读该参数，写入由 admin 负责。

## 备份与恢复

- MySQL：Dokploy 卷备份或外部 cron 导出，定期验证恢复流程。
- PostgreSQL：`pg_dump` / `pg_restore`，写入同一备份通道并同样定期演练恢复。备份恢复不涉及额外步骤（`citext` 是 PostgreSQL 13+ 自带的可信扩展，`000001` 迁移里的 `CREATE EXTENSION IF NOT EXISTS` 在恢复后的空库上会重新建好）。
- 两库的备份产物分开保存；两者都必须在恢复演练里跑通 `migrate up` 后 API 可登录。

## 从 v1.1 原地升级（MySQL）

- 升级到 v1.2 只需替换镜像，不需要改 schema，也不需要重跑迁移：`000001`–`000006` 从 `manifest/sql/` 移到 `manifest/sql/mysql/` 时文件名与版本号不变，golang-migrate 只按版本号记账，已部署库的 `schema_migrations` 继续有效（实测：旧布局应用后 `schema_migrations` 为 `6,0`，改用新路径再 `migrate up` 输出 `no change`）。
- 升级顺序仍是 `migrate -> seed -> api`；`seed` 幂等，不会覆盖管理员手工改过的值。
- 从 MySQL 迁到 PostgreSQL 不在支持范围内：不提供数据迁移或同步工具，PG 面向新建或空库部署（ADR-0020）。

## Dokploy（可选）

- Dokploy 部署同一套 Compose，不替代 Compose；`docker-compose.yml` 始终是唯一事实来源。
- 每个客户/项目使用自己的 fork，Dokploy 从该 fork 构建并部署，符合 fork-once 模式。
- Dokploy/Traefik 负责域名与 TLS，nginx 只在内部提供 HTTP；环境变量在 Dokploy 中管理。
- 生产环境设置 `ENABLE_SWAGGER=false`；经域名访问时刷新 Cookie 已默认 `Secure`，无需额外配置，仅在反向代理未透传原始 Host 或走纯 HTTP 时才需要显式设置 `SECURITY_COOKIE_SECURE`。
- 迁移保留一次性 `migrate` 服务；Dokploy 支持 pre-deploy hook 时挂在那里，否则在切换流量前通过终端执行；禁止每个 API 副本启动时自动迁移。
- 迁移后执行一次性 `seed` 服务；顺序为 `migrate -> seed -> api`。

## 基础数据种子

- 字典、参数、职级、岗位与行政区划全部由一次性 `seed` 服务写入，无需额外导入步骤；区划数据随二进制内嵌，离线部署无需外网。
- 区划单一数据源是 `app/admin/internal/boot/seeddata/regions.csv`（`//go:embed` 进二进制），由 Go 读取后按方言 upsert：PostgreSQL `ON CONFLICT (code) DO NOTHING`，MySQL `ON DUPLICATE KEY UPDATE code = code`。两库共用同一份 CSV，不存在两份 SQL 漂移的问题。
- 种子幂等：已存在的记录不覆盖，重复执行只补齐缺失项。管理员手工修改过的参数值不会被重跑种子覆盖（两库实测：手工改为 `OPERATOR-EDITED` 后重跑 seed 仍保留）。
- 区划数据版本记录在 CSV 文件头（`Version: 2026.11`，取自 modood/Administrative-divisions-of-China 的 `pca-code.json`，抓取日期 2026-11-30，3347 行、31 个省级）。更新时运行 `python3 hack/gen-regions.py <pca-code.json> <output.csv>` 重新生成 CSV（文件头自动写入抓取日期），执行 `go test ./app/admin/internal/boot/` 校验行数、省份数与父子完整性，再随镜像发布。区划为只读数据，无管理后台写入路径。

## 可移植性

- 应用代码不依赖 Dokploy；只增加部署文档和必要的 Compose 覆盖文件。
- 裸 Compose 保持为本地开发与私有化部署的参考路径；TLS 可由 nginx 或客户上游入口终止。

## 交付前冒烟

- 本地执行 `ADMIN_INITIAL_PASSWORD=<密码> bash hack/smoke-compose.sh`（MySQL）或 `SMOKE_DB=postgres ADMIN_INITIAL_PASSWORD=<密码> bash hack/smoke-compose.sh`（PostgreSQL）。脚本构建镜像、启动完整栈、验证健康与就绪、断言 Swagger/OpenAPI 关闭、经 nginx 管理员登录、重复执行 `migrate`/`seed` 检查幂等、执行 `migrate down -all` 后重新 `up`，结束后 `down -v`。不传密码时脚本会随机生成一次性密码。
- 默认端口为 nginx `18080`、API `18000`；可通过 `SMOKE_HTTP_PORT`、`SMOKE_API_PORT` 覆盖，`SMOKE_PROJECT` 指定 Compose 项目名，`SMOKE_LOG_DIR` 指定失败日志目录。

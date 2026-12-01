# 部署

## Compose 基线

- 服务：`mysql:8.0`（默认）、一次性 `migrate`、一次性 `seed`、`api`、`nginx`；PostgreSQL 17 通过 `docker-compose.postgres.yml` overlay 提供。
- nginx 托管 SPA 并反向代理 `/api`；MySQL 使用持久卷；API、nginx、MySQL 配置健康检查。
- 配置通过环境变量覆盖 `config.yaml` 默认值；密钥只走环境变量，不写入镜像或仓库。
- 关键环境变量：`DATABASE_DSN`、`ADMIN_INITIAL_PASSWORD`、`SECURITY_COOKIE_SECURE`、`ENABLE_SWAGGER`。
- 刷新 Cookie 的 `Secure` 默认按 Host 判定：请求目标是 `localhost`/回环地址时为 `false`（本地 HTTP 开发），其余地址为 `true`；`SECURITY_COOKIE_SECURE`（环境变量，优先）或 `security.cookieSecure`（配置）一旦显式设置即覆盖该默认，非法取值回退到 Host 判定。因此经域名或内网 IP 走纯 HTTP 的部署必须显式设置 `SECURITY_COOKIE_SECURE=false`，否则浏览器不会保存刷新 Cookie。

## PostgreSQL（v1.2）

- PostgreSQL 17 与 MySQL 8 同级，默认仍为 MySQL。PG 使用 overlay：`docker compose -f docker-compose.yml -f docker-compose.postgres.yml up -d`，服务顺序仍为 `migrate -> seed -> api`。
- `migrate` 使用 `/migrations/postgres` 与 `postgres://...?sslmode=disable`；`seed`/`api` 使用 `DATABASE_DSN=pgsql:...`。本地与 Compose 用 `sslmode=disable`，生产按托管 PG 要求设置 `require` 或 `verify-full`。
- PG 数据在 `pg-data` 卷；备份与恢复使用 `pg_dump`/`pg_restore`，并定期验证恢复流程。
- 冒烟：`SMOKE_DB=postgres bash hack/smoke-compose.sh`。

## Dokploy（可选）

- Dokploy 部署同一套 Compose，不替代 Compose；`docker-compose.yml` 始终是唯一事实来源。
- 每个客户/项目使用自己的 fork，Dokploy 从该 fork 构建并部署，符合 fork-once 模式。
- Dokploy/Traefik 负责域名与 TLS，nginx 只在内部提供 HTTP；环境变量在 Dokploy 中管理。
- 生产环境设置 `ENABLE_SWAGGER=false`；经域名访问时刷新 Cookie 已默认 `Secure`，无需额外配置，仅在反向代理未透传原始 Host 或走纯 HTTP 时才需要显式设置 `SECURITY_COOKIE_SECURE`。
- 迁移保留一次性 `migrate` 服务；Dokploy 支持 pre-deploy hook 时挂在那里，否则在切换流量前通过终端执行；禁止每个 API 副本启动时自动迁移。
- 迁移后执行一次性 `seed` 服务；顺序为 `migrate -> seed -> api`。
- MySQL 备份通过 Dokploy 卷备份或外部 cron 完成，并定期验证恢复流程；PostgreSQL 用 `pg_dump` 写入同一备份通道。

## 基础数据种子

- v1.1 的字典、参数、职级、岗位与行政区划全部由一次性 `seed` 服务写入，无需额外导入步骤；区划数据随二进制内嵌（`internal/boot/seeddata/regions.sql`），离线部署无需外网。
- 种子幂等：已存在的记录不覆盖，重复执行只补齐缺失项。管理员手工修改过的参数值不会被重跑种子覆盖。
- 升级到 v1.1 时按 `migrate -> seed -> api` 顺序执行；`000003`–`000006` 迁移与种子必须在 API 启动前完成。
- 区划数据版本记录在 `regions.sql` 文件头（`Version: 2026.11`，取自 modood/Administrative-divisions-of-China 的 `pca-code.json`，抓取日期 2026-11-30，3347 行、31 个省级）。更新时重新运行 `python3 hack/gen-regions.py` 生成 SQL（文件头自动写入抓取日期）、执行 `go test ./app/admin/internal/boot/`，再随镜像发布。区划为只读数据，无管理后台写入路径。

## 可移植性

- 应用代码不依赖 Dokploy；只增加部署文档和必要的 Compose 覆盖文件。
- 裸 Compose 保持为本地开发与私有化部署的参考路径；TLS 可由 nginx 或客户上游入口终止。

## 交付前冒烟

- 本地执行 `ADMIN_INITIAL_PASSWORD=<密码> bash hack/smoke-compose.sh`，脚本会构建镜像、启动完整栈、验证健康检查与登录、重复执行 migrate/seed 检查幂等、执行 `migrate down -all` 后重新 `up`，并在结束后 `down -v`。不传密码时脚本会随机生成一次性密码。
- 默认端口为 nginx `18080`、API `18000`；可通过 `SMOKE_HTTP_PORT`、`SMOKE_API_PORT` 覆盖，`SMOKE_LOG_DIR` 指定失败日志目录。

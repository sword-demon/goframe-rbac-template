# 部署

## Compose 基线

- 服务：`mysql:8.0`、一次性 `migrate`、一次性 `seed`、`api`、`nginx`。
- nginx 托管 SPA 并反向代理 `/api`；MySQL 使用持久卷；API、nginx、MySQL 配置健康检查。
- 配置通过环境变量覆盖 `config.yaml` 默认值；密钥只走环境变量，不写入镜像或仓库。
- 关键环境变量：`DATABASE_DSN`、`ADMIN_INITIAL_PASSWORD`、`SECURITY_COOKIE_SECURE`、`ENABLE_SWAGGER`。

## Dokploy（可选）

- Dokploy 部署同一套 Compose，不替代 Compose；`docker-compose.yml` 始终是唯一事实来源。
- 每个客户/项目使用自己的 fork，Dokploy 从该 fork 构建并部署，符合 fork-once 模式。
- Dokploy/Traefik 负责域名与 TLS，nginx 只在内部提供 HTTP；环境变量在 Dokploy 中管理。
- 生产环境设置 `ENABLE_SWAGGER=false`、`SECURITY_COOKIE_SECURE=true`。
- 迁移保留一次性 `migrate` 服务；Dokploy 支持 pre-deploy hook 时挂在那里，否则在切换流量前通过终端执行；禁止每个 API 副本启动时自动迁移。
- 迁移后执行一次性 `seed` 服务；顺序为 `migrate -> seed -> api`。
- MySQL 备份通过 Dokploy 卷备份或外部 cron 完成，并定期验证恢复流程。

## 可移植性

- 应用代码不依赖 Dokploy；只增加部署文档和必要的 Compose 覆盖文件。
- 裸 Compose 保持为本地开发与私有化部署的参考路径；TLS 可由 nginx 或客户上游入口终止。

## 交付前冒烟

- 本地执行 `ADMIN_INITIAL_PASSWORD=<密码> bash hack/smoke-compose.sh`，脚本会构建镜像、启动完整栈、验证健康检查与登录、重复执行 migrate/seed 检查幂等、执行 `migrate down -all` 后重新 `up`，并在结束后 `down -v`。不传密码时脚本会随机生成一次性密码。
- 默认端口为 nginx `18080`、API `18000`；可通过 `SMOKE_HTTP_PORT`、`SMOKE_API_PORT` 覆盖，`SMOKE_LOG_DIR` 指定失败日志目录。

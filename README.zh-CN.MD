# GoFrame 单体仓库模板

快速开始：

- https://goframe.org/quick
- https://goframe.org/docs/design/project-mono-repo

英文版见 [README.MD](README.MD)。

## 包含什么

能力交付到 v1.5。默认数据库是 MySQL 8；PostgreSQL 17 是对等选项，由 `DATABASE_DSN` 的协议前缀选择。

- API 令牌认证，以及用户、角色、菜单、部门、按钮权限和接口权限
- 行级数据权限、敏感字段脱敏、审计日志
- 字典、系统参数、职级、岗位，以及内置的地区数据
- 独立进程的调度器（`app/job`），管理界面在后台控制台
- 开发期代码生成器（`app/codegen`）：单表 CRUD、主从、树表、导入导出、批量操作
- Docker Compose 交付，可选 Dokploy 路径

各版本落地内容见 `docs/roadmap.md`；设计文档和 ADR 见 `docs/README.md`。

## 设计

- `docs/README.md` — 设计文档、ADR、部署与测试计划
- `AGENTS.md` — 贡献者与编码约定

## 快速开始

```bash
cp .env.example .env
# 修改 MYSQL_ROOT_PASSWORD 和 ADMIN_INITIAL_PASSWORD
docker compose up -d
```

打开 `http://localhost:8080`，用 `admin` 和 `ADMIN_INITIAL_PASSWORD` 登录。首次登录必须修改密码。

用 `docker compose down` 停止整栈（加 `-v` 会删除 MySQL 数据卷）。

### 改用 PostgreSQL

MySQL 8 与 PostgreSQL 17 都支持，默认是 MySQL。PostgreSQL 栈是基础文件加一层覆盖，因此 `api` / `nginx` 只定义一次：

```bash
POSTGRES_PASSWORD=... ADMIN_INITIAL_PASSWORD=... \
  docker compose -f docker-compose.yml -f docker-compose.postgres.yml up -d
```

唯一的切换点是 `DATABASE_DSN` 的协议前缀（`mysql:` / `pgsql:`），同一镜像服务两种数据库。没有 MySQL 到 PostgreSQL 的数据迁移：PostgreSQL 面向新建或空库（ADR-0020）。详见 `docs/deployment.md`。

## 本地开发

```bash
# MySQL 监听 127.0.0.1:3307
docker run -d --name goframe-rbac-mysql \
  -e MYSQL_ROOT_PASSWORD=root -e MYSQL_DATABASE=goframe_rbac \
  -p 3307:3306 mysql:8.0
# 执行全部迁移，不要只跑 000001 —— 种子数据依赖 sys_config、
# sys_region 以及其他 v1.1 表
# 用 host.docker.internal，不要用 127.0.0.1：在 migrate 容器里，回环地址
# 指向容器自身；macOS / Windows 的 Docker Desktop 也不支持 --network host
docker run --rm --add-host=host.docker.internal:host-gateway \
  -v "$PWD/app/admin/manifest/sql/mysql:/migrations:ro" \
  migrate/migrate:v4.17.0 -path=/migrations \
  -database "mysql://root:root@tcp(host.docker.internal:3307)/goframe_rbac?loc=UTC&parseTime=true" up

# 三个入口：种子（只跑一次）、管理 API、调度器
cd app/admin
ADMIN_INITIAL_PASSWORD='change-me' go run ./cmd/seed
go run .            # 管理 API 监听 :8000
```

调度器是独立进程（ADR-0021）。在第二个终端：

```bash
cd app/job
DATABASE_DSN='mysql:root:root@tcp(127.0.0.1:3307)/goframe_rbac?loc=UTC&parseTime=true' go run .
```

它在 `:8100` 提供 `/healthz` 和 `/readyz`，并触发 `app/job/internal/task` 里注册的任务。一次触发如何变成一条执行记录，见 `app/job/README.MD`；部署形态见 `docs/deployment.md`。

再开一个终端：

```bash
cd web
npm install
npm run dev
```

Vite 开发服务器把 `/api` 代理到 `http://127.0.0.1:8000`。

本地改用 PostgreSQL 时，改为启动 `postgres:17-alpine`，用 `postgres://` 形式的 migrate URL 执行 `app/admin/manifest/sql/postgres/`，并导出 `DATABASE_DSN="pgsql:postgres:<pass>@tcp(127.0.0.1:5432)/goframe_rbac?sslmode=disable"`。集成测试覆盖两种方言：`cd app/admin && make test-integration`（MySQL）或 `make test-integration-pg`（PostgreSQL）；调度器套件在 `app/job` 下以同样方式运行。

## 代码生成器

`app/codegen` 是开发期命令行工具。它不打进任何镜像，也不建表 —— 先写迁移，再指向已经存在的表：

```bash
go run ./app/codegen init --table sys_notice_type
go run ./app/codegen generate --module notice_type
```

模块规格放在 `app/admin/manifest/codegen/`。`version: 1` 生成单表 CRUD；`version: 2` 增加主从、树表、导入导出和批量操作。命令、规格字段，以及生成器负责什么、哪些由你手改，见 `docs/codegen.md`。

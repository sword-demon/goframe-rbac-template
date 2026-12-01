# 05: Compose PostgreSQL overlay 与双库冒烟

**What to build:** 一份 base Compose 仍是 MySQL，PostgreSQL 用 overlay 复用同一套 api/nginx 定义；同一条冒烟脚本可选择数据库，并覆盖 PG 的迁移回滚、种子幂等与行数断言。

**Blocked by:** 01, 02, 03.

**Status:** resolved
**Category:** enhancement

- [x] `docker-compose.postgres.yml` 提供 `postgres:17-alpine`、`pg_isready` 健康检查、`pg-data` 卷；`migrate` 指向 `/migrations/postgres` 与 `postgres://...?sslmode=disable`；服务顺序仍为 `migrate -> seed -> api`。
- [x] `hack/smoke-compose.sh` 用 `SMOKE_DB=mysql|postgres` 选择目标；postgres 分支通过 overlay 起栈。
- [x] PG 冒烟断言健康、就绪、Swagger/OpenAPI 关闭、管理员登录、`migrate`/`seed` 幂等、`down -all` 后重新 `up`、管理员/`super_admin`/Casbin 行数。
- [x] 失败日志脱敏覆盖 `pgsql` DSN 与访问令牌。
- [x] 两种数据库 profile 都能完整起来；mysql 分支行为不回归。

## Answer

- 新增 `docker-compose.postgres.yml`：`postgres:17-alpine` + `pg_isready -h 127.0.0.1` 健康检查（初始化阶段镜像起的是 socket-only 临时实例，只探 socket 会过早判定就绪）、`pg-data` 卷；`migrate` 指向 `/migrations/postgres` 与 `postgres://…?sslmode=disable`，用 `depends_on: !override` 换掉 base 的 mysql 依赖（`depends_on` 按 key 合并，直接覆盖会留下悬空引用）；`seed`/`api` 改为 `pgsql:` DSN；`api`/`nginx` 复用 base 定义；base 的 `mysql` 放在 `profiles: ["mysql"]` 下，overlay 起栈不会拉起它。顺序仍为 `migrate -> seed -> api`。
- `hack/smoke-compose.sh` 增加 `SMOKE_DB=mysql|postgres`（默认 mysql，未知值 exit 2），postgres 分支叠加 overlay 并使用独立项目名；行数与表数断言按方言走 `mysql -N` / `psql -tA` 并归一化输出，两种数据库共用同一段断言。
- 冒烟断言：nginx 提供 SPA、`/healthz`、`/readyz`、Swagger 与 `/api.json` 均 404、经 nginx 管理员登录 + `/auth/me`、`migrate`/`seed` 重复执行幂等、行数 `1 1 1`（admin / `super_admin` / Casbin）、`migrate down -all` 后仅剩 1 张表、再 `up` + `seed`。
- 验证：`SMOKE_DB=mysql` 通过（38s，合并后 33s）；`SMOKE_DB=postgres` 通过（28s，合并后 63s）；结束后无残留容器/卷/网络；`docker compose config` 与 base+overlay 合并配置均可渲染。

### Discovered blocker（已随本票修复）

- 仓库从未提交过 `app/admin/manifest/config/*`（`.gitignore` 排除了 `**/manifest/config/config.yaml`），而 Dockerfile 整目录 `COPY app/admin/manifest`。全新 checkout 构建出的镜像没有配置文件，GoFrame 回退到 `server.address: ":0"` 随机端口，`:8000` 健康检查永远不过——MySQL 冒烟在 CI 上一直是红的，与本票无关。本次修复：提交无密钥的 `app/admin/manifest/config/config.default.yaml`，Dockerfile 在构建上下文没有 `config.yaml` 时回退复制；本地（被 gitignore 的）`config.yaml` 仍优先。已用镜像内 `/app/manifest/config/config.yaml` 存在、api 监听 `:8000`、健康检查通过验证。

### Review follow-up

- `compose ps` 的 COMMAND 列会带完整数据库 URL，原先未脱敏就写进上传的 `compose-ps.txt`；现在与 `compose.log` 一样过 `redact()`。
- 脱敏补齐 `postgres:` / `postgresql:` 的 GoFrame link 拼写（应用方言识别接受这四种前缀）；九种拼写已逐条验证均替换为 `<REDACTED>`。

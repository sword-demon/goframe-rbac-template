# GoFrame Template For MonoRepo

中文版见 [README.zh-CN.MD](README.zh-CN.MD)。

Quick Start: 
- https://goframe.org/quick
- https://goframe.org/docs/design/project-mono-repo

## What it includes

Delivered through v1.5. MySQL 8 is the default database; PostgreSQL 17 is a peer,
selected by the `DATABASE_DSN` scheme.

- API token auth, users, roles, menus, departments, button and API permissions
- Row-level data scope, sensitive-field masking, and audit logs
- Dictionaries, system parameters, ranks, posts, and a bundled region dataset
- A scheduler in its own process (`app/job`), with a management UI in the admin console
- A dev-time code generator (`app/codegen`) for single-table CRUD, master-detail,
  tree tables, import/export, and batch operations
- Docker Compose delivery, with an optional Dokploy path

See `docs/roadmap.md` for what landed in each version, and `docs/README.md` for the
design docs and ADRs.

## Design

- `docs/README.md` — design docs, ADRs, deployment, and testing plan
- `AGENTS.md` — contributor and coding guidelines

## Quick Start

```bash
cp .env.example .env
# edit MYSQL_ROOT_PASSWORD and ADMIN_INITIAL_PASSWORD
docker compose up -d
```

Open `http://localhost:8080` and sign in as `admin` with `ADMIN_INITIAL_PASSWORD`.
The first login requires a password change.

Stop the stack with `docker compose down` (add `-v` to remove the MySQL volume).

### PostgreSQL instead of MySQL

MySQL 8 and PostgreSQL 17 are both supported; MySQL is the default. The
PostgreSQL stack is the same base file plus an overlay, so `api`/`nginx` are
defined once:

```bash
POSTGRES_PASSWORD=... ADMIN_INITIAL_PASSWORD=... \
  docker compose -f docker-compose.yml -f docker-compose.postgres.yml up -d
```

The only switch is the `DATABASE_DSN` scheme (`mysql:` / `pgsql:`), so the same
image serves both. There is no MySQL→PostgreSQL data migration: PostgreSQL is
for new or empty databases (ADR-0020). See `docs/deployment.md`.

## Local Development

```bash
# MySQL on 127.0.0.1:3307
docker run -d --name goframe-rbac-mysql \
  -e MYSQL_ROOT_PASSWORD=root -e MYSQL_DATABASE=goframe_rbac \
  -p 3307:3306 mysql:8.0
# apply every migration, not just 000001 — the seed needs sys_config,
# sys_region and the other v1.1 tables
# host.docker.internal, not 127.0.0.1: inside the migrate container the loopback
# interface is the container itself, and --network host is not available on
# Docker Desktop for macOS/Windows
docker run --rm --add-host=host.docker.internal:host-gateway \
  -v "$PWD/app/admin/manifest/sql/mysql:/migrations:ro" \
  migrate/migrate:v4.17.0 -path=/migrations \
  -database "mysql://root:root@tcp(host.docker.internal:3307)/goframe_rbac?loc=UTC&parseTime=true" up

# three entrypoints: seed (once), the admin API, and the scheduler
cd app/admin
ADMIN_INITIAL_PASSWORD='replace-with-strong-password' go run ./cmd/seed
go run .            # admin API on :8000
```

The scheduler is its own process (ADR-0021). In a second terminal:

```bash
cd app/job
DATABASE_DSN='mysql:root:root@tcp(127.0.0.1:3307)/goframe_rbac?loc=UTC&parseTime=true' go run .
```

It serves `/healthz` and `/readyz` on `:8100` and fires the tasks registered in
`app/job/internal/task`. See `app/job/README.MD` for how a trigger becomes a record,
and `docs/deployment.md` for its deployment shape.

In another terminal:

```bash
cd web
npm install
npm run dev
```

The Vite dev server proxies `/api` to `http://127.0.0.1:8000`.

To run against PostgreSQL locally, start `postgres:17-alpine` instead, apply
`app/admin/manifest/sql/postgres/` with a `postgres://` migrate URL, and export
`DATABASE_DSN="pgsql:postgres:<pass>@tcp(127.0.0.1:5432)/goframe_rbac?sslmode=disable"`.
The integration suite covers both dialects: `cd app/admin && make test-integration`
(MySQL) or `make test-integration-pg` (PostgreSQL); the scheduler suite runs the
same way from `app/job`.

## Code generator

`app/codegen` is a dev-time CLI. It does not ship in any image and it does not
create tables — write a migration first, then point it at the live table:

```bash
go run ./app/codegen init --table sys_notice_type
go run ./app/codegen generate --module notice_type
```

Module specs live in `app/admin/manifest/codegen/`. `version: 1` generates
single-table CRUD; `version: 2` adds master-detail, tree tables, import/export,
and batch operations. See `docs/codegen.md` for the commands, the spec fields,
and what the generator owns versus what you edit.

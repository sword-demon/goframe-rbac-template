# GoFrame Template For MonoRepo

Quick Start: 
- https://goframe.org/quick
- https://goframe.org/docs/design/project-mono-repo

## Design

- `docs/README.md` — agreed v1 design, ADRs, and testing plan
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

## Local Development

```bash
# MySQL on 127.0.0.1:3307
docker run -d --name goframe-rbac-mysql \
  -e MYSQL_ROOT_PASSWORD=root -e MYSQL_DATABASE=goframe_rbac \
  -p 3307:3306 mysql:8.0
docker exec -i goframe-rbac-mysql mysql -uroot -proot goframe_rbac \
  < app/admin/manifest/sql/mysql/000001_init_schema.up.sql

cd app/admin
ADMIN_INITIAL_PASSWORD='replace-with-strong-password' go run ./cmd/seed
go run .
```

In another terminal:

```bash
cd web
npm install
npm run dev
```

The Vite dev server proxies `/api` to `http://127.0.0.1:8000`.

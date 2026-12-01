# Repository Guidelines

GoFrame v2 mono-repo template; three apps share module `github.com/sword-demon/goframe-rbac-template`. Scope: `docs/roadmap.md` + `docs/adr/`; `docs/idea.md` is vision.

## Project Structure & Module Organization

- `app/admin/` — primary RBAC API, `:8000`; `app/svc-template/` and `app/job-template/` are scaffolds.
- Each app: `api/<module>/v1/` for payloads, `internal/cmd/` for entrypoints, `internal/controller/` for handlers, `internal/service/` for business logic, and generated `dao`/`model` code.
- `hack/` holds shared Make includes; `docs/` holds ADRs, roadmap, deployment, migration, and testing docs.
- API/error conventions: `docs/api-conventions.md`.

## Build, Test, and Development Commands

Run commands from the app directory, e.g. `cd app/admin`:

- `make build` — build with `gf build`; installs `gf` if missing.
- `go run .` — start locally.
- `make ctrl` / `make dao` / `make service` / `make enums` — regenerate code.
- `golang-migrate -path app/admin/manifest/sql/mysql -database "$DSN" up` — apply schema migrations (PostgreSQL: `manifest/sql/postgres` with a `postgres://` URL).
- `go build ./...`, `go test ./...`, `go vet ./...` — build, test, and vet from the root.

## Coding Style & Naming Conventions

- Target Go 1.23; format with `gofmt`/`goimports` and tabs.
- Use current idioms: `any`, `slices`, `maps`, range-over-int, `strings.Cut`, `errors.Is`; avoid post-1.23 features.
- Exported identifiers use `PascalCase`; internal ones use `camelCase`; API payloads use `Req`/`Res`.
- GoFrame rules: business logic lives in `internal/service/`, not `logic/`; return `gerror` errors; write with DO objects, never `g.Map`; do not manually set time or soft-delete fields.
- Never edit generated DAO/DO/entity or `DO NOT EDIT` files; regenerate them with `make dao`.

## Testing Guidelines

CI runs `gofmt -l app`, `go vet ./...`, `go test ./...`, and frontend `npm run build`. Use `testing`/`gtest` beside packages; target 70% coverage for services/authz; integration tests use MySQL 8. Cover authz, data scope, masking, and token rotation.

Run `go build`/`go vet`/`go test` and the Docker-based `hack/test-*.sh` scripts outside the agent sandbox — it blocks `~/go/pkg/mod`, the Go build cache, and the Docker daemon. See `docs/testing.md`.

## Commit & Pull Request Guidelines

Use Conventional Commits with an app scope, e.g. `feat(admin): add user module`. PRs list affected apps, migrations, commands run, linked issues, and Swagger/`curl` evidence.

## Configuration & Security

Use `manifest/config` for addresses and MySQL DSN. Use local overrides, never commit secrets, and keep `output/` and `temp/` ignored. API tokens must be stored hashed. The refresh cookie's `Secure` flag defaults to on for every non-loopback host; `SECURITY_COOKIE_SECURE` overrides it.

## Agent-Specific Instructions

Skills under `.agents/skills/` and `.claude/skills/` are tooling; leave them untouched unless the task concerns skills. Use the `goframe-v2` and `modern-go` skills for framework and language work.

The frontend's TypeScript packages are deep modules: see [web/src/packages/README.md](./web/src/packages/README.md) before adding or importing one.

## Agent skills

### Issue tracker

Local Markdown in `.scratch/`; see `docs/agents/issue-tracker.md`.

### Triage labels

Category `bug`/`enhancement`; state `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`. Every triaged issue carries one of each; see `docs/agents/triage-labels.md`.

### Domain docs

Single-context: `GLOSSARY.md` + `docs/adr/`; see `docs/agents/domain.md`.

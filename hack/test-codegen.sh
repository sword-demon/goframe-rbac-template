#!/usr/bin/env bash
# Run the code generator's acceptance suite on one dialect.
#
#   bash hack/test-codegen.sh [mysql|postgres] [--verify]
#
# Without --verify it runs the introspection + golden suites: the generator
# reads a live sys_demo / sys_notice_type / sys_contract / sys_category, derives the committed
# specs and compares every rendered artifact byte for byte with testdata/golden.
#
# With --verify it then drives the real CLI in this checkout (init -> generate),
# compiles the generated Go with `go build ./...`, and typechecks the generated
# Vue with `npm run typecheck` (skipped when web/node_modules is absent). The
# generated files are removed again on exit; the run refuses to start when a
# file it would write already exists.
#
# The container is started unless TEST_DATABASE_DSN already points at a server,
# in which case the DSN is used as-is and its scheme selects the dialect. The
# suite creates (and reuses) a `codegen_it` database inside that server.
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repo_root"

dialect="mysql"
if [[ $# -gt 0 && "${1}" != -* ]]; then
  dialect="${1}"
  shift
fi
verify=false
for arg in "$@"; do
  case "$arg" in
    --verify) verify=true ;;
    *) echo "unknown argument ${arg}" >&2; exit 2 ;;
  esac
done
case "$dialect" in
  mysql) ;;
  pg|pgsql|postgres|postgresql) dialect="postgres" ;;
  *)
    echo "unknown dialect ${dialect}; usage: $0 [mysql|postgres] [--verify]" >&2
    exit 1
    ;;
esac

# Swap the database segment of a GoFrame link, matching the Go helper in
# app/codegen/integration. Used to point the compile leg at codegen_it, which
# the integration suite creates.
with_database() {
  local link="$1" name="$2" base="$1" query=""
  case "$link" in
    *\?*) base="${link%%\?*}"; query="?${link#*\?}" ;;
  esac
  printf '%s/%s%s' "${base%/*}" "$name" "$query"
}

generated=(
  app/admin/manifest/codegen/demo.yaml
  app/admin/manifest/codegen/notice_type.yaml
  app/admin/manifest/codegen/contract.yaml
  app/admin/manifest/codegen/category.yaml
  app/admin/manifest/codegen/contact.yaml
  app/admin/api/demo
  app/admin/api/noticetype
  app/admin/api/contract
  app/admin/api/category
  app/admin/api/contact
  app/admin/internal/controller/generated/demo.go
  app/admin/internal/controller/generated/noticetype.go
  app/admin/internal/controller/generated/contract.go
  app/admin/internal/controller/generated/category.go
  app/admin/internal/controller/generated/contact.go
  app/admin/internal/service/demo
  app/admin/internal/service/noticetype
  app/admin/internal/service/contract
  app/admin/internal/service/category
  app/admin/internal/service/contact
  app/admin/internal/service/scope/generated_notice_type.go
  app/admin/internal/service/scope/generated_contact.go
  app/admin/internal/boot/generated_demo.go
  app/admin/internal/boot/generated_notice_type.go
  app/admin/internal/boot/generated_contract.go
  app/admin/internal/boot/generated_category.go
  app/admin/internal/boot/generated_contact.go
  app/admin/internal/dao/sys_demo.go
  app/admin/internal/dao/sys_notice_type.go
  app/admin/internal/dao/sys_contract.go
  app/admin/internal/dao/sys_contract_item.go
  app/admin/internal/dao/sys_contract_attachment.go
  app/admin/internal/dao/sys_category.go
  app/admin/internal/dao/sys_contact.go
  app/admin/internal/dao/internal/sys_demo.go
  app/admin/internal/dao/internal/sys_notice_type.go
  app/admin/internal/dao/internal/sys_contract.go
  app/admin/internal/dao/internal/sys_contract_item.go
  app/admin/internal/dao/internal/sys_contract_attachment.go
  app/admin/internal/dao/internal/sys_category.go
  app/admin/internal/dao/internal/sys_contact.go
  app/admin/internal/model/do/sys_demo.go
  app/admin/internal/model/do/sys_notice_type.go
  app/admin/internal/model/do/sys_contract.go
  app/admin/internal/model/do/sys_contract_item.go
  app/admin/internal/model/do/sys_contract_attachment.go
  app/admin/internal/model/do/sys_category.go
  app/admin/internal/model/do/sys_contact.go
  app/admin/internal/model/entity/sys_demo.go
  app/admin/internal/model/entity/sys_notice_type.go
  app/admin/internal/model/entity/sys_contract.go
  app/admin/internal/model/entity/sys_contract_item.go
  app/admin/internal/model/entity/sys_contract_attachment.go
  app/admin/internal/model/entity/sys_category.go
  app/admin/internal/model/entity/sys_contact.go
  web/src/api/generated/demo.ts
  web/src/api/generated/noticetype.ts
  web/src/api/generated/contract.ts
  web/src/api/generated/category.ts
  web/src/api/generated/contact.ts
  web/src/views/system/demo
  web/src/views/system/notice-type
  web/src/views/system/contract
  web/src/views/system/category
  web/src/views/system/contact
)

container=""
cleanup() {
  if [[ -n "$container" ]]; then
    docker rm -f "$container" >/dev/null 2>&1 || true
  fi
  if [[ "$verify" == true ]]; then
    local path
    for path in "${generated[@]}"; do
      rm -rf "$path"
    done
    rmdir app/admin/manifest/codegen web/src/api/generated 2>/dev/null || true
  fi
}
trap cleanup EXIT

if [[ "$verify" == true ]]; then
  for path in "${generated[@]}"; do
    if [[ -e "$path" ]]; then
      echo "$path already exists; --verify only runs in a clean checkout" >&2
      verify=false
      exit 1
    fi
  done
fi

if [[ -n "${TEST_DATABASE_DSN:-}" ]]; then
  echo "using the TEST_DATABASE_DSN from the environment (${TEST_DATABASE_DSN%%:*}:)" >&2
else
  if ! command -v docker >/dev/null 2>&1; then
    echo "docker is required to start an isolated ${dialect} server, or set TEST_DATABASE_DSN" >&2
    exit 1
  fi
  container="goframe-rbac-codegen-$$"
  case "$dialect" in
    mysql)
      container_port=3306
      docker run -d --rm --name "$container" \
        -e MYSQL_ROOT_PASSWORD=root \
        -e MYSQL_ROOT_HOST=% \
        -p 127.0.0.1::3306 \
        mysql:8.0 >/dev/null
      ;;
    postgres)
      container_port=5432
      docker run -d --rm --name "$container" \
        -e POSTGRES_PASSWORD=root \
        -e POSTGRES_USER=postgres \
        -e POSTGRES_DB=postgres \
        -p 127.0.0.1::5432 \
        postgres:17-alpine >/dev/null
      ;;
  esac
  port=""
  for _ in $(seq 1 60); do
    mapping="$(docker port "$container" "${container_port}/tcp" 2>/dev/null || true)"
    if [[ -n "$mapping" ]]; then
      port="${mapping##*:}"
      break
    fi
    sleep 1
  done
  if [[ -z "$port" ]]; then
    echo "failed to discover the ${dialect} port for $container" >&2
    exit 1
  fi
  case "$dialect" in
    mysql)
      for _ in $(seq 1 60); do
        docker exec "$container" mysqladmin ping -h 127.0.0.1 -uroot -proot --silent >/dev/null 2>&1 && break
        sleep 1
      done
      export TEST_DATABASE_DSN="mysql:root:root@tcp(127.0.0.1:${port})/?charset=utf8mb4&parseTime=true&loc=UTC"
      ;;
    postgres)
      for _ in $(seq 1 60); do
        docker exec "$container" pg_isready -U postgres -d postgres >/dev/null 2>&1 && break
        sleep 1
      done
      export TEST_DATABASE_DSN="pgsql:postgres:root@tcp(127.0.0.1:${port})/postgres?sslmode=disable"
      ;;
  esac
fi

# The pipeline suite creates codegen_it and recreates its fixture tables.
go test -tags integration ./app/codegen/integration -count=1 -v

# The rest of the codegen packages now get a DSN that names a database, so the
# introspector tests can create their own throwaway tables too.
export TEST_DATABASE_DSN="$(with_database "$TEST_DATABASE_DSN" codegen_it)"
go test -tags integration ./app/codegen/internal/... -count=1

if [[ "$verify" != true ]]; then
  exit 0
fi

if ! command -v gf >/dev/null 2>&1; then
  gf_version="$(go list -m -f '{{.Version}}' github.com/gogf/gf/v2)"
  echo "installing gf ${gf_version}" >&2
  go install "github.com/gogf/gf/cmd/gf/v2@${gf_version}"
  export PATH="$(go env GOPATH)/bin:$PATH"
fi

go run ./app/codegen init --table sys_demo --module demo --yes --root "$repo_root" --dsn "$TEST_DATABASE_DSN"
go run ./app/codegen generate --module demo --root "$repo_root" --dsn "$TEST_DATABASE_DSN"

# The rich fixture is hand-decorated (data scope, audit, masking, dictionary), so
# the committed spec is used verbatim rather than re-derived.
mkdir -p app/admin/manifest/codegen
cp app/codegen/internal/render/testdata/specs/rich.yaml app/admin/manifest/codegen/notice_type.yaml
go run ./app/codegen generate --module notice_type --root "$repo_root" --dsn "$TEST_DATABASE_DSN"

# The aggregate fixture (master + two children) is likewise hand-shaped; its
# tables are the ones the pipeline suite created in codegen_it.
cp app/codegen/internal/render/testdata/specs/aggregate.yaml app/admin/manifest/codegen/contract.yaml
go run ./app/codegen generate --module contract --root "$repo_root" --dsn "$TEST_DATABASE_DSN"

# The tree fixture is hand-shaped too; sys_category is created by the pipeline suite.
cp app/codegen/internal/render/testdata/specs/tree.yaml app/admin/manifest/codegen/category.yaml
go run ./app/codegen generate --module category --root "$repo_root" --dsn "$TEST_DATABASE_DSN"

# The sheet fixture turns import and export on; sys_contact is created by the
# pipeline suite.
cp app/codegen/internal/render/testdata/specs/sheet.yaml app/admin/manifest/codegen/contact.yaml
go run ./app/codegen generate --module contact --root "$repo_root" --dsn "$TEST_DATABASE_DSN"

go build ./...

if [[ -d web/node_modules ]]; then
  (cd web && npm run typecheck)
else
  echo "web/node_modules is absent; skipping the frontend typecheck" >&2
fi

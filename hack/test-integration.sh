#!/usr/bin/env bash
# Run an integration suite against a throwaway database.
#
#   bash hack/test-integration.sh [mysql|postgres] [package] [go test flags]
#
# The dialect defaults to mysql and the package to the admin HTTP suite, so one
# container bootstrap serves every suite in the repository (today the admin API and
# the job scheduler). The container is started unless TEST_DATABASE_DSN already
# points at a server, in which case the DSN is used as-is and its scheme selects
# the dialect.
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repo_root"

dialect="mysql"
if [[ $# -gt 0 && "${1}" != -* ]]; then
  dialect="${1}"
  shift
fi
package="./app/admin/integration"
# A second positional argument names the suite; anything starting with a dash is a
# `go test` flag and belongs to the command below.
if [[ $# -gt 0 && "${1}" != -* ]]; then
  package="${1}"
  shift
fi
case "$dialect" in
  mysql) ;;
  pg|pgsql|postgres|postgresql) dialect="postgres" ;;
  *)
    echo "unknown dialect ${dialect}; usage: $0 [mysql|postgres] [package] [go test flags]" >&2
    exit 1
    ;;
esac

if [[ -n "${TEST_DATABASE_DSN:-}" ]]; then
  echo "using the TEST_DATABASE_DSN from the environment (${TEST_DATABASE_DSN%%:*}:)" >&2
  go test -tags integration "$package" -count=1 -v "$@"
  exit 0
fi

if ! command -v docker >/dev/null 2>&1; then
  echo "docker is required to start an isolated ${dialect} server, or set TEST_DATABASE_DSN" >&2
  exit 1
fi

name="goframe-rbac-it-$$"
cleanup() { docker rm -f "$name" >/dev/null 2>&1 || true; }
trap cleanup EXIT

case "$dialect" in
  mysql)
    container_port=3306
    docker run -d --rm --name "$name" \
      -e MYSQL_ROOT_PASSWORD=root \
      -e MYSQL_ROOT_HOST=% \
      -p 127.0.0.1::3306 \
      mysql:8.0 >/dev/null
    ;;
  postgres)
    container_port=5432
    docker run -d --rm --name "$name" \
      -e POSTGRES_PASSWORD=root \
      -e POSTGRES_USER=postgres \
      -e POSTGRES_DB=postgres \
      -p 127.0.0.1::5432 \
      postgres:17-alpine >/dev/null
    ;;
esac

port=""
for _ in $(seq 1 30); do
  mapping="$(docker port "$name" "${container_port}/tcp" 2>/dev/null || true)"
  if [[ -n "$mapping" ]]; then
    port="${mapping##*:}"
    break
  fi
  sleep 1
done
if [[ -z "$port" ]]; then
  echo "failed to discover the ${dialect} port for $name" >&2
  exit 1
fi

case "$dialect" in
  mysql)
    export TEST_DATABASE_DSN="mysql:root:root@tcp(127.0.0.1:${port})/?charset=utf8mb4&parseTime=true&loc=UTC"
    echo "MySQL 8 container $name on 127.0.0.1:${port}" >&2
    ;;
  postgres)
    export TEST_DATABASE_DSN="pgsql:postgres:root@tcp(127.0.0.1:${port})/postgres?sslmode=disable"
    echo "PostgreSQL 17 container $name on 127.0.0.1:${port}" >&2
    ;;
esac

go test -tags integration "$package" -count=1 -v "$@"

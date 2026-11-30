#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repo_root"

if [[ -n "${TEST_DATABASE_DSN:-}" ]]; then
  go test -tags integration ./app/admin/integration -count=1 -v "$@"
  exit $?
fi

if ! command -v docker >/dev/null 2>&1; then
  echo "docker is required to start an isolated MySQL 8, or set TEST_DATABASE_DSN" >&2
  exit 1
fi

name="goframe-rbac-it-$$"
cleanup() { docker rm -f "$name" >/dev/null 2>&1 || true; }
trap cleanup EXIT

docker run -d --rm --name "$name" \
  -e MYSQL_ROOT_PASSWORD=root \
  -e MYSQL_ROOT_HOST=% \
  -p 127.0.0.1::3306 \
  mysql:8.0 >/dev/null

port=""
for _ in $(seq 1 30); do
  mapping="$(docker port "$name" 3306/tcp 2>/dev/null || true)"
  if [[ -n "$mapping" ]]; then
    port="${mapping##*:}"
    break
  fi
  sleep 1
done
if [[ -z "$port" ]]; then
  echo "failed to discover the MySQL port for $name" >&2
  exit 1
fi

export TEST_DATABASE_DSN="mysql:root:root@tcp(127.0.0.1:${port})/?charset=utf8mb4&parseTime=true&loc=UTC"
echo "MySQL 8 container $name on 127.0.0.1:${port}" >&2
go test -tags integration ./app/admin/integration -count=1 -v "$@"


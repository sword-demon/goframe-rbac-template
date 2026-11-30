#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repo_root"

project="${SMOKE_PROJECT:-goframe-rbac-smoke}"
password="${ADMIN_INITIAL_PASSWORD:-}"
if [[ -z "$password" ]]; then
  password="smoke-$(date +%s)-$$"
fi
port="${SMOKE_HTTP_PORT:-18080}"
api_port="${SMOKE_API_PORT:-18000}"
compose=(docker compose -p "$project" -f docker-compose.yml)
log_dir="${SMOKE_LOG_DIR:-}"

redact() {
  sed -E \
    -e 's#(mysql://[^:]+:)[^@]+@#\1<REDACTED>@#g' \
    -e 's#(DATABASE_DSN=mysql:[^:]+:)[^@]+@#\1<REDACTED>@#g' \
    -e 's#("accessToken"[[:space:]]*:[[:space:]]*")[^"]*"#\1<REDACTED>"#g'
}

dump_logs() {
  "${compose[@]}" ps >&2 || true
  echo "--- compose logs (tail, redacted) ---" >&2
  "${compose[@]}" logs --no-color --tail=200 2>&1 | redact >&2 || true
}

cleanup() {
  if [[ -n "$log_dir" ]]; then
    mkdir -p "$log_dir"
    "${compose[@]}" ps >"$log_dir/compose-ps.txt" 2>&1 || true
    "${compose[@]}" logs --no-color 2>&1 | redact >"$log_dir/compose.log" || true
  fi
  "${compose[@]}" down -v >/dev/null 2>&1 || true
}
trap cleanup EXIT

if ! command -v docker >/dev/null 2>&1; then
  echo "docker is required for the Compose smoke test" >&2
  exit 1
fi
if ! command -v python3 >/dev/null 2>&1; then
  echo "python3 is required to parse the login response" >&2
  exit 1
fi

export ADMIN_INITIAL_PASSWORD="$password"
export MYSQL_ROOT_PASSWORD="${MYSQL_ROOT_PASSWORD:-smoke-root}"
export SMOKE_HTTP_PORT="$port"
export SMOKE_API_PORT="$api_port"

api() {
  curl -sS --max-time 10 "http://127.0.0.1:${port}${1}"
}

direct() {
  curl -sS --max-time 10 "http://127.0.0.1:${api_port}${1}"
}

fail() {
  echo "smoke failure: $1" >&2
  dump_logs
  exit 1
}

echo "building images" >&2
"${compose[@]}" build >&2

echo "starting stack" >&2
if ! "${compose[@]}" up -d >&2; then
  fail "compose up failed (migrate/seed may have failed; see logs below)"
fi

echo "waiting for nginx" >&2
nginx_ok=false
for _ in $(seq 1 90); do
  if api "/" >/dev/null 2>&1; then
    nginx_ok=true
    break
  fi
  sleep 2
done
[[ "$nginx_ok" == true ]] || fail "nginx did not serve the SPA"

echo "waiting for api health" >&2
health=""
for _ in $(seq 1 90); do
  health="$(direct "/healthz" 2>/dev/null || true)"
  if [[ "$health" == *'"ok"'* ]]; then
    break
  fi
  sleep 2
done
[[ "$health" == *'"ok"'* ]] || fail "api liveness returned ${health:-<empty>}"

ready="$(direct "/readyz" || true)"
[[ "$ready" == *'"ready"'* ]] || fail "api readiness returned ${ready:-<empty>}"

swagger_status="$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 "http://127.0.0.1:${api_port}/swagger/")"
[[ "$swagger_status" == "404" ]] || fail "swagger UI should be disabled, got HTTP $swagger_status"

openapi_status="$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 "http://127.0.0.1:${api_port}/api.json")"
[[ "$openapi_status" == "404" ]] || fail "OpenAPI document should be disabled, got HTTP $openapi_status"

echo "logging in as admin" >&2
login_body="$(curl -sS --max-time 10 -H 'Content-Type: application/json' \
  -d "{\"username\":\"admin\",\"password\":\"${password}\",\"deviceName\":\"smoke\"}" \
  "http://127.0.0.1:${port}/api/v1/auth/login")"

token="$(printf '%s' "$login_body" | python3 -c '
import json, sys
payload = json.load(sys.stdin)
if payload.get("code") != "OK":
    raise SystemExit(1)
print(payload["data"]["accessToken"])
' 2>/dev/null || true)"
[[ -n "$token" ]] || fail "admin login failed (response body withheld)"

me_status="$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 \
  -H "Authorization: Bearer ${token}" \
  "http://127.0.0.1:${port}/api/v1/auth/me")"
[[ "$me_status" == "200" ]] || fail "authenticated /auth/me returned HTTP $me_status"

echo "re-running migrate and seed for idempotency" >&2
"${compose[@]}" run --rm migrate >/dev/null || fail "migrate re-run failed"
"${compose[@]}" run --rm seed >/dev/null || fail "seed re-run failed"

counts="$("${compose[@]}" exec -T mysql sh -c \
  'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" goframe_rbac -N -e "SELECT (SELECT COUNT(*) FROM sys_user WHERE username=\"admin\" AND deleted_at=0), (SELECT COUNT(*) FROM sys_role WHERE code=\"super_admin\" AND deleted_at=0), (SELECT COUNT(*) FROM casbin_rule WHERE ptype=\"g\" AND v1=\"super_admin\");"' \
  2>/dev/null | tr -d '\r')"
[[ "$counts" == "1	1	1" ]] || fail "unexpected row counts after re-seed: $counts"

echo "verifying migration rollback and re-apply" >&2
"${compose[@]}" run --rm migrate -path=/migrations \
  -database "mysql://root:${MYSQL_ROOT_PASSWORD}@tcp(mysql:3306)/goframe_rbac?loc=UTC&parseTime=true" \
  down -all >/dev/null || fail "migrate down failed"
table_count="$("${compose[@]}" exec -T mysql sh -c \
  'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" goframe_rbac -N -e "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema=\"goframe_rbac\";"' \
  2>/dev/null | tr -d '\r')"
[[ "$table_count" == "1" ]] || fail "migrate down left $table_count tables (expected only schema_migrations)"
"${compose[@]}" run --rm migrate >/dev/null || fail "migrate up after down failed"
"${compose[@]}" run --rm seed >/dev/null || fail "seed after rollback failed"

echo "smoke ok: nginx, health, readiness, swagger/openapi disabled, admin login, migrate up/down, seed idempotent" >&2

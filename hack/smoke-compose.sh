#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repo_root"

project="${SMOKE_PROJECT:-goframe-rbac-smoke}"
password="${ADMIN_INITIAL_PASSWORD:-smoke-admin-$(date +%s)}"
port="${SMOKE_HTTP_PORT:-18080}"
api_port="${SMOKE_API_PORT:-18000}"
compose=(docker compose -p "$project" -f docker-compose.yml)
log_dir="${SMOKE_LOG_DIR:-}"

cleanup() {
  if [[ -n "$log_dir" ]]; then
    mkdir -p "$log_dir"
    "${compose[@]}" ps >"$log_dir/compose-ps.txt" 2>&1 || true
    "${compose[@]}" logs --no-color >"$log_dir/compose.log" 2>&1 || true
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
  if [[ -z "$log_dir" ]]; then
    "${compose[@]}" ps >&2 || true
    echo "--- compose logs (tail) ---" >&2
    "${compose[@]}" logs --no-color --tail=200 >&2 || true
  fi
  exit 1
}

echo "building images" >&2
"${compose[@]}" build >&2

echo "starting stack" >&2
"${compose[@]}" up -d >&2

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
[[ "$swagger_status" == "404" ]] || fail "swagger should be disabled, got HTTP $swagger_status"

echo "logging in as admin" >&2
login_body="$(curl -sS --max-time 10 -H 'Content-Type: application/json' \
  -d "{\"username\":\"admin\",\"password\":\"${password}\",\"deviceName\":\"smoke\"}" \
  "http://127.0.0.1:${port}/api/v1/auth/login")"

token="$(printf '%s' "$login_body" | python3 -c '
import json, sys
payload = json.load(sys.stdin)
if payload.get("code") != "OK":
    raise SystemExit(f"login failed: {payload}")
print(payload["data"]["accessToken"])
' 2>/dev/null || true)"
[[ -n "$token" ]] || fail "admin login returned no access token: $login_body"

me_status="$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 \
  -H "Authorization: Bearer ${token}" \
  "http://127.0.0.1:${port}/api/v1/auth/me")"
[[ "$me_status" == "200" ]] || fail "authenticated /auth/me returned HTTP $me_status"

echo "re-running migrate and seed for idempotency" >&2
"${compose[@]}" run --rm migrate >/dev/null || fail "migrate re-run failed"
"${compose[@]}" run --rm seed >/dev/null || fail "seed re-run failed"

counts="$("${compose[@]}" exec -T mysql sh -c \
  'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" goframe_rbac -N -e "SELECT COUNT(*) FROM sys_user WHERE username=(char(97,100,109,105,110)) AND deleted_at=0; SELECT COUNT(*) FROM sys_role WHERE code=(char(115,117,112,101,114,95,97,100,109,105,110)) AND deleted_at=0;"' 2>/dev/null | tr -d '\r')"
[[ "$(printf '%s\n' "$counts" | sed -n 1p)" == "1" ]] || fail "admin row count changed after re-seed: $counts"
[[ "$(printf '%s\n' "$counts" | sed -n 2p)" == "1" ]] || fail "super_admin row count changed after re-seed: $counts"

echo "smoke ok: nginx, health, readiness, swagger disabled, admin login, migrate/seed idempotent" >&2

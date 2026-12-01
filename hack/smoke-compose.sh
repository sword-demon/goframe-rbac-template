#!/usr/bin/env bash
set -euo pipefail

# Compose delivery smoke test. `SMOKE_DB` selects the database the stack runs
# on: `mysql` (default, plain docker-compose.yml) or `postgres` (the same base
# plus the docker-compose.postgres.yml overlay). Every assertion below runs on
# both dialects.
repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repo_root"

db="${SMOKE_DB:-mysql}"
case "$db" in
  mysql | postgres) ;;
  *)
    echo "SMOKE_DB must be 'mysql' or 'postgres' (got '$db')" >&2
    exit 2
    ;;
esac

project="${SMOKE_PROJECT:-goframe-rbac-smoke}"
if [[ "$db" == "postgres" && -z "${SMOKE_PROJECT:-}" ]]; then
  project="goframe-rbac-smoke-pg"
fi
password="${ADMIN_INITIAL_PASSWORD:-}"
if [[ -z "$password" ]]; then
  password="smoke-$(date +%s)-$$"
fi
port="${SMOKE_HTTP_PORT:-18080}"
api_port="${SMOKE_API_PORT:-18000}"
job_port="${SMOKE_JOB_PORT:-18100}"
compose=(docker compose -p "$project" -f docker-compose.yml)
if [[ "$db" == "postgres" ]]; then
  compose+=(-f docker-compose.postgres.yml)
fi
log_dir="${SMOKE_LOG_DIR:-}"

redact() {
  # Covers every spelling the stack can print: migrate CLI URLs
  # (`postgres://user:pass@`, `postgresql://user:pass@`, `mysql://user:pass@`),
  # GoFrame links in all four scheme spellings the application's dialect
  # detection accepts (`DATABASE_DSN=pgsql:user:pass@`, `postgres:`,
  # `postgresql:` and their JSON-quoted form), the libpq source string the
  # pgsql driver echoes on connection errors (`password='...'`), and access
  # tokens.
  sed -E \
    -e 's#((postgresql|postgres|mysql)://[^:/@]+:)[^@]+@#\1<REDACTED>@#g' \
    -e 's#((mysql|pgsql|postgres|postgresql):[^:@[:space:]"]+:)[^@[:space:]"]+@#\1<REDACTED>@#g' \
    -e "s#(password=)('[^']*'|[^[:space:]]+)#\\1<REDACTED>#gI" \
    -e 's#("accessToken"[[:space:]]*:[[:space:]]*")[^"]*"#\1<REDACTED>"#g'
}

dump_logs() {
  # `ps` prints the migrate COMMAND column, which carries the full database URL.
  "${compose[@]}" ps 2>&1 | redact >&2 || true
  echo "--- compose logs (tail, redacted) ---" >&2
  "${compose[@]}" logs --no-color --tail=200 2>&1 | redact >&2 || true
}

cleanup() {
  if [[ -n "$log_dir" ]]; then
    mkdir -p "$log_dir"
    "${compose[@]}" ps 2>&1 | redact >"$log_dir/compose-ps.txt" || true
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
export SMOKE_HTTP_PORT="$port"
export SMOKE_API_PORT="$api_port"
export SMOKE_JOB_PORT="$job_port"

# Per-dialect wiring: the migrate URL used by the explicit rollback run, plus
# the password variable the database service reads.
case "$db" in
  mysql)
    export MYSQL_ROOT_PASSWORD="${MYSQL_ROOT_PASSWORD:-smoke-root}"
    migrate_url="mysql://root:${MYSQL_ROOT_PASSWORD}@tcp(mysql:3306)/goframe_rbac?loc=UTC&parseTime=true"
    ;;
  postgres)
    export POSTGRES_PASSWORD="${POSTGRES_PASSWORD:-smoke-root}"
    migrate_url="postgres://postgres:${POSTGRES_PASSWORD}@postgres:5432/goframe_rbac?sslmode=disable"
    ;;
esac

# row_counts prints "admin super_admin casbin_policy" counts separated by single
# spaces, so one assertion covers both dialects.
row_counts() {
  local out
  case "$db" in
    mysql)
      out="$("${compose[@]}" exec -T mysql sh -c \
        'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" goframe_rbac -N -e "SELECT (SELECT COUNT(*) FROM sys_user WHERE username=\"admin\" AND deleted_at=0), (SELECT COUNT(*) FROM sys_role WHERE code=\"super_admin\" AND deleted_at=0), (SELECT COUNT(*) FROM casbin_rule WHERE ptype=\"g\" AND v1=\"super_admin\");"' \
        2>/dev/null | tr -d '\r' | tr '\t' ' ')"
      ;;
    postgres)
      out="$("${compose[@]}" exec -T postgres \
        psql -U postgres -d goframe_rbac -tA -F ' ' -c \
        "SELECT (SELECT COUNT(*) FROM sys_user WHERE username = 'admin' AND deleted_at = 0), (SELECT COUNT(*) FROM sys_role WHERE code = 'super_admin' AND deleted_at = 0), (SELECT COUNT(*) FROM casbin_rule WHERE ptype = 'g' AND v1 = 'super_admin');" \
        2>/dev/null | tr -d '\r')"
      ;;
  esac
  printf '%s' "$out" | tr -s '[:space:]' ' ' | sed -e 's/^ //' -e 's/ $//'
}

# table_count prints the number of application tables left behind after
# `migrate down -all`; only the migration bookkeeping table may survive.
table_count() {
  local out
  case "$db" in
    mysql)
      out="$("${compose[@]}" exec -T mysql sh -c \
        'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" goframe_rbac -N -e "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema=\"goframe_rbac\";"' \
        2>/dev/null | tr -d '\r')"
      ;;
    postgres)
      out="$("${compose[@]}" exec -T postgres \
        psql -U postgres -d goframe_rbac -tA -c \
        "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = 'public';" \
        2>/dev/null | tr -d '\r')"
      ;;
  esac
  printf '%s' "$out" | tr -d '[:space:]'
}

api() {
  curl -sS --max-time 10 "http://127.0.0.1:${port}${1}"
}

direct() {
  curl -sS --max-time 10 "http://127.0.0.1:${api_port}${1}"
}

fail() {
  echo "smoke failure [$db]: $1" >&2
  dump_logs
  exit 1
}

echo "smoke target: ${db} (project ${project})" >&2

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

# The seeded admin carries the forced first-login flag, so every endpoint except
# /auth/me, /auth/logout and the password change answers 403 until it is cleared. Clear it the
# way a real operator would; the change revokes the access token, so the calls
# below need a fresh login with the new password.
echo "completing the forced password change" >&2
new_password="smoke-$(date +%s)-$$-changed"
change_body="$(curl -sS --max-time 10 -X PUT -H 'Content-Type: application/json' \
  -H "Authorization: Bearer ${token}" \
  -d "{\"oldPassword\":\"$password\",\"newPassword\":\"${new_password}\"}" \
  "http://127.0.0.1:${port}/api/v1/profile/password")"
printf '%s' "$change_body" | python3 -c '
import json, sys
payload = json.load(sys.stdin)
if payload.get("code") != "OK":
    raise SystemExit(1)
' 2>/dev/null || fail "forced password change failed (response body withheld)"

login_body="$(curl -sS --max-time 10 -H 'Content-Type: application/json' \
  -d "{\"username\":\"admin\",\"password\":\"${new_password}\",\"deviceName\":\"smoke\"}" \
  "http://127.0.0.1:${port}/api/v1/auth/login")"
token="$(printf '%s' "$login_body" | python3 -c '
import json, sys
payload = json.load(sys.stdin)
if payload.get("code") != "OK":
    raise SystemExit(1)
print(payload["data"]["accessToken"])
' 2>/dev/null || true)"
[[ -n "$token" ]] || fail "admin login after password change failed (response body withheld)"

echo "re-running migrate and seed for idempotency" >&2
"${compose[@]}" run --rm migrate >/dev/null || fail "migrate re-run failed"
"${compose[@]}" run --rm seed >/dev/null || fail "seed re-run failed"

counts="$(row_counts)"
[[ "$counts" == "1 1 1" ]] || fail "unexpected row counts after re-seed: ${counts:-<empty>}"

# The scheduler is a separate process: it has to become ready on its own port,
# and one execution has to travel queued -> terminal, or the stack is only half
# delivered. A manual trigger is used because the built-in task is scheduled
# daily; the scheduled path is covered by the scheduler integration suite.
echo "waiting for scheduler readiness" >&2
job_ready=""
for _ in $(seq 1 90); do
  job_ready="$(curl -sS --max-time 10 "http://127.0.0.1:${job_port}/readyz" 2>/dev/null || true)"
  [[ "$job_ready" == *'"ready"'* ]] && break
  sleep 2
done
[[ "$job_ready" == *'"ready"'* ]] || fail "scheduler readiness returned ${job_ready:-<empty>}"

echo "triggering a scheduler run" >&2
jobs_body="$(curl -sS --max-time 10 -H "Authorization: Bearer ${token}" \
  "http://127.0.0.1:${port}/api/v1/jobs?page=1&pageSize=50")"
job_id="$(printf '%s' "$jobs_body" | python3 -c '
import json, sys
payload = json.load(sys.stdin)
if payload.get("code") != "OK":
    raise SystemExit(1)
for item in payload["data"]["list"]:
    if not item.get("orphaned"):
        print(item["id"])
        break
else:
    raise SystemExit(1)
' 2>/dev/null || true)"
[[ -n "$job_id" ]] || fail "no schedulable job was registered"

# The first job in the list is the heartbeat, which is also scheduled every
# minute. A manual trigger can land while the scheduled execution is still
# running, in which case the overlap policy records `skipped` — a legitimate
# outcome, not a smoke failure. Retry until a trigger gets a clear window.
run_id=""
run_status=""
for _ in $(seq 1 3); do
  trigger_body="$(curl -sS --max-time 10 -X POST -H "Authorization: Bearer ${token}" \
    "http://127.0.0.1:${port}/api/v1/jobs/${job_id}/run")"
  run_id="$(printf '%s' "$trigger_body" | python3 -c '
import json, sys
payload = json.load(sys.stdin)
if payload.get("code") != "OK":
    raise SystemExit(1)
print(payload["data"]["run"]["id"])
' 2>/dev/null || true)"
  [[ -n "$run_id" ]] || fail "manual run trigger failed (response body withheld)"

  run_status=""
  for _ in $(seq 1 30); do
    run_body="$(curl -sS --max-time 10 -H "Authorization: Bearer ${token}" \
      "http://127.0.0.1:${port}/api/v1/jobs/runs/${run_id}" 2>/dev/null || true)"
    run_status="$(printf '%s' "$run_body" | python3 -c '
import json, sys
payload = json.load(sys.stdin)
if payload.get("code") != "OK":
    raise SystemExit(1)
print(payload["data"]["run"]["status"])
' 2>/dev/null || true)"
    case "$run_status" in
      success | failure | timeout | skipped) break ;;
    esac
    sleep 1
  done
  [[ "$run_status" == "skipped" ]] || break
done
[[ "$run_status" == "success" ]] || fail "run ${run_id} ended as ${run_status:-<empty>} (expected success)"

echo "verifying migration rollback and re-apply" >&2
"${compose[@]}" run --rm migrate -path=/migrations \
  -database "$migrate_url" \
  down -all >/dev/null || fail "migrate down failed"
tables="$(table_count)"
[[ "$tables" == "1" ]] || fail "migrate down left $tables tables (expected only schema_migrations)"
"${compose[@]}" run --rm migrate >/dev/null || fail "migrate up after down failed"
"${compose[@]}" run --rm seed >/dev/null || fail "seed after rollback failed"

echo "smoke ok [${db}]: nginx, health, readiness, swagger/openapi disabled, admin login, scheduler ready, one execution succeeded, migrate up/down, seed idempotent" >&2

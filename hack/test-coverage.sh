#!/usr/bin/env bash
set -euo pipefail

# Coverage gate for the service layers of both apps. Each app is measured
# separately: unit tests cover its packages, the integration suite covers the
# orchestration those packages cannot exercise in memory, and the profiles are
# merged before hack/check-coverage.sh applies the aggregate gate and the
# per-package floors from hack/coverage-baseline.txt.
repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repo_root"

profile="$(mktemp -t rbac-cover.XXXXXX)"
admin_unit="$(mktemp -t rbac-cover-admin-unit.XXXXXX)"
admin_integration="$(mktemp -t rbac-cover-admin-int.XXXXXX)"
job_unit="$(mktemp -t rbac-cover-job-unit.XXXXXX)"
job_integration="$(mktemp -t rbac-cover-job-int.XXXXXX)"
trap 'rm -f "$profile" "$admin_unit" "$admin_integration" "$job_unit" "$job_integration"' EXIT

if ! command -v python3 >/dev/null 2>&1; then
  echo "python3 is required to aggregate coverage profiles" >&2
  exit 1
fi

go test ./app/admin/... \
  -coverpkg=./app/admin/internal/service/... \
  -coverprofile="$admin_unit" -covermode=set

go test ./app/job/... \
  -coverpkg=./app/job/internal/service/... \
  -coverprofile="$job_unit" -covermode=set

# The dialect argument only matters when hack/test-integration.sh has to start a
# container. In CI TEST_DATABASE_DSN is set by the matrix leg and its scheme
# selects the driver, so the same command runs on MySQL and PostgreSQL.
TEST_DATABASE_DSN="${TEST_DATABASE_DSN:-}" hack/test-integration.sh mysql ./app/admin/integration \
  -coverpkg=./app/admin/internal/service/... \
  -coverprofile="$admin_integration" -covermode=set

TEST_DATABASE_DSN="${TEST_DATABASE_DSN:-}" hack/test-integration.sh mysql ./app/job/integration \
  -coverpkg=./app/job/internal/service/... \
  -coverprofile="$job_integration" -covermode=set

python3 - "$admin_unit" "$admin_integration" "$job_unit" "$job_integration" "$profile" <<'PY'
import sys

inputs, out = sys.argv[1:-1], sys.argv[-1]
merged: dict[str, tuple[int, bool]] = {}
for path in inputs:
    with open(path, encoding="utf-8") as handle:
        for line in handle:
            if line.startswith("mode:"):
                continue
            location, statements, count = line.split()
            covered = int(count) > 0
            previous = merged.get(location)
            if previous:
                statements = max(int(statements), previous[0])
                covered = covered or previous[1]
            merged[location] = (int(statements), covered)

with open(out, "w", encoding="utf-8") as handle:
    handle.write("mode: set\n")
    for location, (statements, covered) in sorted(merged.items()):
        handle.write(f"{location} {statements} {1 if covered else 0}\n")
PY

hack/check-coverage.sh "$profile"

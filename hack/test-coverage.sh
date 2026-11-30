#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repo_root"

profile="$(mktemp -t rbac-cover.XXXXXX)"
unit_profile="$(mktemp -t rbac-cover-unit.XXXXXX)"
integration_profile="$(mktemp -t rbac-cover-int.XXXXXX)"
trap 'rm -f "$profile" "$unit_profile" "$integration_profile"' EXIT

if ! command -v python3 >/dev/null 2>&1; then
  echo "python3 is required to aggregate coverage profiles" >&2
  exit 1
fi

go test ./app/admin/... \
  -coverpkg=./app/admin/internal/service/... \
  -coverprofile="$unit_profile" -covermode=set

TEST_DATABASE_DSN="${TEST_DATABASE_DSN:-}" hack/test-integration.sh \
  -coverpkg=./app/admin/internal/service/... \
  -coverprofile="$integration_profile" -covermode=set

python3 - "$unit_profile" "$integration_profile" "$profile" <<'PY'
import sys

unit, integration, out = sys.argv[1:4]
merged: dict[str, tuple[int, bool]] = {}
for path in (unit, integration):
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

#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repo_root"

profile="${1:-/tmp/rbac-cover.out}"
service_minimum="${2:-70}"
authz_minimum="${3:-70}"

if [[ ! -s "$profile" ]]; then
  echo "coverage profile $profile is missing; run the tests with -coverprofile first" >&2
  exit 1
fi

python3 hack/check-coverage.py "$profile" \
  "internal/service/=${service_minimum}" \
  "internal/service/authz/=${authz_minimum}"

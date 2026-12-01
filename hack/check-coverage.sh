#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repo_root"

profile="${1:-/tmp/rbac-cover.out}"
service_minimum="${2:-70}"
authz_minimum="${3:-70}"
baseline="hack/coverage-baseline.txt"

if [[ ! -s "$profile" ]]; then
  echo "coverage profile $profile is missing; run the tests with -coverprofile first" >&2
  exit 1
fi

thresholds=(
  "internal/service/=${service_minimum}"
  "internal/service/authz/=${authz_minimum}"
)

# The aggregate gate above answers "is the service layer covered at all"; the
# baseline answers "did one package collapse while another grew". Both run.
if [[ -f "$baseline" ]]; then
  while IFS= read -r line; do
    [[ -z "$line" || "$line" == \#* ]] && continue
    thresholds+=("$line")
  done <"$baseline"
fi

python3 hack/check-coverage.py "$profile" "${thresholds[@]}"

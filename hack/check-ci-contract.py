#!/usr/bin/env python3
"""Static contract checks for CI and the Compose smoke script.

These assertions cover properties that cannot be observed from a unit test:
secrets must come from the GitHub secret store, failure output must not dump
tokens, and the smoke run must exercise the migration rollback path.
"""

from __future__ import annotations

import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
WORKFLOW = ROOT / ".github/workflows/ci.yml"
SMOKE = ROOT / "hack/smoke-compose.sh"
COMPOSE = ROOT / "docker-compose.yml"

failures: list[str] = []


def fail(message: str) -> None:
    failures.append(message)


def read(path: Path) -> str:
    if not path.exists():
        fail(f"{path.relative_to(ROOT)} is missing")
        return ""
    return path.read_text(encoding="utf-8")


def main() -> int:
    workflow = read(WORKFLOW)
    smoke = read(SMOKE)
    compose = read(COMPOSE)

    for match in re.finditer(
        r"ADMIN_INITIAL_PASSWORD:\s*\"?([^\"\n]*)", workflow
    ):
        value = match.group(1).strip()
        if "${{ secrets." not in value:
            fail("ci.yml must read ADMIN_INITIAL_PASSWORD from secrets")
        break

    if "login_body}" in smoke and "fail \"admin login returned no access token" in smoke:
        fail("smoke must not print the login response body on failure")

    if "compose logs --no-color >" in smoke and "compose.log" in smoke:
        if "redact" not in smoke and "sed -E" not in smoke:
            fail("compose log artifact must be redacted before upload")

    if "migrate" in compose and "down" not in smoke:
        fail("smoke must exercise the migration down path")

    if "/api.json" not in smoke:
        fail("smoke must assert the OpenAPI document is disabled")

    if "healthcheck" not in compose.split("nginx:", 1)[-1]:
        fail("nginx service needs a healthcheck")

    if "char(97,100,109,105,110)" in smoke:
        fail("smoke should use readable identifiers instead of char() literals")

    if failures:
        for message in failures:
            print(f"FAIL {message}", file=sys.stderr)
        return 1
    print("ci contract ok")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

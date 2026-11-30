#!/usr/bin/env python3
"""Static contract checks for the dual-dialect migration directories.

Both `manifest/sql/mysql` and `manifest/sql/postgres` must contain the same
version set, each version must have an up and a down file, and the PostgreSQL
DDL must use the type mapping recorded in docs/migrations.md.
"""

from __future__ import annotations

import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
SQL_ROOT = ROOT / "app/admin/manifest/sql"
DIALECTS = {"mysql": SQL_ROOT / "mysql", "postgres": SQL_ROOT / "postgres"}

VERSION_PATTERN = re.compile(r"^(\d{6})_([a-z0-9_]+)\.(up|down)\.sql$")

POSTGRES_FORBIDDEN = [
    (re.compile(r"`"), "backtick identifier"),
    (re.compile(r"\bENGINE\s*=", re.IGNORECASE), "ENGINE="),
    (re.compile(r"\bCHARSET\s*=", re.IGNORECASE), "CHARSET="),
    (re.compile(r"\bCOLLATE\b", re.IGNORECASE), "COLLATE"),
    (re.compile(r"ON\s+UPDATE\s+CURRENT_TIMESTAMP", re.IGNORECASE), "ON UPDATE CURRENT_TIMESTAMP"),
    (re.compile(r"\bAUTO_INCREMENT\b", re.IGNORECASE), "AUTO_INCREMENT"),
    (re.compile(r"\bTINYINT\b", re.IGNORECASE), "TINYINT"),
    (re.compile(r"\bDATETIME\b", re.IGNORECASE), "DATETIME"),
    (re.compile(r"\bTIMESTAMP\b", re.IGNORECASE), "TIMESTAMP (use TIMESTAMPTZ)"),
    (re.compile(r"\bJSON\b", re.IGNORECASE), "JSON (use JSONB)"),
]

POSTGRES_REQUIRED = [
    (re.compile(r"GENERATED\s+BY\s+DEFAULT\s+AS\s+IDENTITY", re.IGNORECASE), "IDENTITY columns"),
    (re.compile(r"\bSMALLINT\b", re.IGNORECASE), "SMALLINT flags"),
    (re.compile(r"\bTIMESTAMPTZ\b", re.IGNORECASE), "TIMESTAMPTZ timestamps"),
    (re.compile(r"\bJSONB\b", re.IGNORECASE), "JSONB details"),
    (re.compile(r"\bCITEXT\b", re.IGNORECASE), "CITEXT identifiers"),
    (re.compile(r"CHAR_LENGTH\s*\(", re.IGNORECASE), "CHAR_LENGTH checks"),
]

failures: list[str] = []


def fail(message: str) -> None:
    failures.append(message)


def version_map(dialect: str) -> dict[str, set[str]]:
    directory = DIALECTS[dialect]
    versions: dict[str, set[str]] = {}
    if not directory.is_dir():
        fail(f"{directory.relative_to(ROOT)} is missing")
        return versions
    for path in sorted(directory.glob("*.sql")):
        match = VERSION_PATTERN.match(path.name)
        if not match:
            fail(f"{path.relative_to(ROOT)} does not match NNNNNN_name.up|down.sql")
            continue
        version, _, direction = match.groups()
        versions.setdefault(version, set()).add(direction)
    return versions


def main() -> int:
    maps = {dialect: version_map(dialect) for dialect in DIALECTS}
    mysql_versions = set(maps["mysql"])
    postgres_versions = set(maps["postgres"])

    for version in sorted(mysql_versions | postgres_versions):
        if version not in postgres_versions:
            fail(f"postgres is missing migration version {version}")
        if version not in mysql_versions:
            fail(f"mysql is missing migration version {version}")

    for dialect, versions in maps.items():
        for version, directions in sorted(versions.items()):
            if directions != {"up", "down"}:
                fail(f"{dialect} {version} must have exactly one up and one down file, got {sorted(directions)}")

    postgres_000001 = DIALECTS["postgres"] / "000001_init_schema.up.sql"
    if postgres_000001.is_file():
        if not re.search(
            r"CREATE\s+EXTENSION\s+IF\s+NOT\s+EXISTS\s+citext",
            postgres_000001.read_text(encoding="utf-8"),
            re.IGNORECASE,
        ):
            fail("postgres 000001 must create the citext extension")
    elif "000001" in postgres_versions:
        fail("postgres 000001 up file is missing")

    postgres_text = "\n".join(
        path.read_text(encoding="utf-8") for path in sorted(DIALECTS["postgres"].glob("*.sql"))
    )
    for path in sorted(DIALECTS["postgres"].glob("*.sql")):
        text = path.read_text(encoding="utf-8")
        for pattern, description in POSTGRES_FORBIDDEN:
            if pattern.search(text):
                fail(f"{path.relative_to(ROOT)} contains MySQL-only construct: {description}")
    for pattern, description in POSTGRES_REQUIRED:
        if not pattern.search(postgres_text):
            fail(f"postgres migrations never use the required mapping: {description}")

    if failures:
        for message in failures:
            print(f"FAIL {message}", file=sys.stderr)
        return 1
    print("migration parity ok")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

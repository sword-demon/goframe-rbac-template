#!/usr/bin/env python3
"""Static contract checks for CI and the Compose smoke script.

These assertions cover properties that cannot be observed from a unit test:
secrets must come from the GitHub secret store, failure output must not dump
tokens, the smoke run must exercise the migration rollback path, and both
supported dialects must be covered by the CI matrix on every push.

The workflow is read as text rather than through a YAML parser on purpose: the
script has to run on a bare `python3` (no PyYAML) both locally and in the
`backend` job, which is the only job that guarantees nothing else is installed.
Assertions are scoped to a single job block by indentation so a match in an
unrelated job cannot satisfy them.
"""

from __future__ import annotations

import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
WORKFLOW = ROOT / ".github/workflows/ci.yml"
SMOKE = ROOT / "hack/smoke-compose.sh"
COVERAGE = ROOT / "hack/test-coverage.sh"
COVERAGE_GATE = ROOT / "hack/check-coverage.sh"
COMPOSE = ROOT / "docker-compose.yml"
COMPOSE_POSTGRES = ROOT / "docker-compose.postgres.yml"
DOCKERIGNORE = ROOT / ".dockerignore"
DOCKERFILE = ROOT / "app/admin/Dockerfile"
JOB_DOCKERFILE = ROOT / "app/job/Dockerfile"
DEFAULT_CONFIG = "manifest/config/config.default.yaml"

DIALECTS = ("mysql", "postgres")

# APP_SCHEMES mirrors the DSN schemes the application's dialect detection
# accepts (app/admin/internal/boot/database.go, dialectOf). The smoke redaction
# has to cover every one of them, so the list is asserted rather than assumed.
APP_SCHEMES = ("mysql", "pgsql", "postgres", "postgresql")

failures: list[str] = []


def fail(message: str) -> None:
    failures.append(message)


def read(path: Path) -> str:
    if not path.exists():
        fail(f"{path.relative_to(ROOT)} is missing")
        return ""
    return path.read_text(encoding="utf-8")


def strip_comments(text: str) -> str:
    """Drop full-line `#` comments so prose cannot satisfy an assertion.

    Every check below runs against code only: a comment that happens to mention
    `SMOKE_DB=postgres` or the overlay file must not keep the contract green
    when the executable line is gone.
    """
    return "\n".join(
        line for line in text.splitlines() if not re.match(r"^\s*#", line)
    )


def job_block(workflow: str, job: str) -> str:
    """Return the text of one top-level job, up to the next top-level key."""
    lines = workflow.splitlines()
    start = None
    for index, line in enumerate(lines):
        if re.fullmatch(rf"  {re.escape(job)}:\s*", line):
            start = index
            break
    if start is None:
        fail(f"ci.yml has no `{job}` job")
        return ""
    block = [lines[start]]
    for line in lines[start + 1 :]:
        if re.match(r"^  [A-Za-z0-9_.-]+:\s*$", line):
            break
        block.append(line)
    return "\n".join(block)


def compose_service(text: str, service: str) -> str:
    """Return the text of one Compose service, up to the next top-level key.

    Assertions are scoped to the service block so a health check or dependency
    declared by the api service cannot satisfy a check aimed at the scheduler.
    """
    lines = text.splitlines()
    start = None
    for index, line in enumerate(lines):
        if re.fullmatch(rf"  {re.escape(service)}:\s*", line):
            start = index
            break
    if start is None:
        return ""
    block = [lines[start]]
    for line in lines[start + 1 :]:
        if line and not line[0].isspace():
            break
        if re.fullmatch(r"  [A-Za-z0-9_.-]+:\s*", line):
            break
        block.append(line)
    return "\n".join(block)


def matrix_values(block: str) -> list[str]:
    """Collect the `db:`/`dialect:` matrix values of a job block."""
    values: list[str] = []
    for match in re.finditer(r"^\s+-\s+(?:db|dialect):\s*([A-Za-z0-9_-]+)\s*$", block, re.MULTILINE):
        values.append(match.group(1))
    for match in re.finditer(r"^\s+(?:db|dialect):\s*\[([^\]]*)\]\s*$", block, re.MULTILINE):
        values.extend(item.strip() for item in match.group(1).split(",") if item.strip())
    return values


def dsn_for(block: str, dialect: str) -> str:
    """Return the `database_dsn` a matrix leg injects, or "" when absent."""
    lines = block.splitlines()
    for index, line in enumerate(lines):
        if not re.match(rf"^\s+-\s+dialect:\s*{re.escape(dialect)}\s*$", line):
            continue
        indent = len(line) - len(line.lstrip())
        for entry in lines[index + 1 :]:
            stripped = entry.strip()
            if stripped and len(entry) - len(entry.lstrip()) <= indent:
                break
            found = re.match(r"^\s*database_dsn:\s*\"?([^\"\n]*)\"?\s*$", entry)
            if found:
                return found.group(1).strip()
        break
    return ""


def main() -> int:
    workflow = strip_comments(read(WORKFLOW))
    smoke = strip_comments(read(SMOKE))
    coverage = strip_comments(read(COVERAGE))
    coverage_gate = strip_comments(read(COVERAGE_GATE))
    compose = strip_comments(read(COMPOSE))
    compose_postgres = strip_comments(read(COMPOSE_POSTGRES))

    # --- secrets -----------------------------------------------------------
    for match in re.finditer(r"ADMIN_INITIAL_PASSWORD:\s*\"?([^\"\n]*)", workflow):
        value = match.group(1).strip()
        if "${{ secrets." not in value:
            fail("ci.yml must read ADMIN_INITIAL_PASSWORD from secrets")
        break
    else:
        fail("ci.yml never sets ADMIN_INITIAL_PASSWORD; the smoke stack cannot seed an admin")

    # --- backend job -------------------------------------------------------
    backend = job_block(workflow, "backend")
    if "python3 hack/check-migration-parity.py" not in backend:
        fail("ci.yml backend job must run python3 hack/check-migration-parity.py")

    # --- integration matrix ------------------------------------------------
    integration = job_block(workflow, "integration")
    legs = matrix_values(integration)
    for dialect in DIALECTS:
        if dialect not in legs:
            fail(f"ci.yml integration job must have a {dialect} matrix leg, saw {legs or 'none'}")
    if "matrix." not in integration:
        fail("ci.yml integration job must read its settings from the matrix")
    if "TEST_DATABASE_DSN: ${{ matrix.database_dsn }}" not in integration:
        fail("ci.yml integration job must inject TEST_DATABASE_DSN from the matrix leg")
    if "bash hack/test-coverage.sh" not in integration:
        fail("ci.yml integration job must run bash hack/test-coverage.sh (coverage gate)")

    mysql_dsn = dsn_for(integration, "mysql")
    if not mysql_dsn.startswith("mysql:"):
        fail(f"ci.yml mysql integration leg must inject a mysql: DSN, got {mysql_dsn!r}")
    elif not re.search(r"@tcp\([^)]+:\d+\)", mysql_dsn):
        fail(f"ci.yml mysql integration leg must use tcp(host:port) in its DSN, got {mysql_dsn!r}")

    postgres_dsn = dsn_for(integration, "postgres")
    if not postgres_dsn.startswith("pgsql:"):
        fail(f"ci.yml postgres integration leg must inject a pgsql: DSN, got {postgres_dsn!r}")
    else:
        link = re.search(r"@tcp\([^)]+:\d+\)/([^?]*)(?:\?(\S*))?", postgres_dsn)
        if not link:
            fail(f"ci.yml postgres DSN must look like pgsql:user:pass@tcp(host:port)/db, got {postgres_dsn!r}")
        else:
            # The harness only creates an it_* schema, so the DSN has to point at
            # a database that already exists and that the role can create
            # schemas (and the citext extension) in.
            if not link.group(1):
                fail(
                    "ci.yml postgres integration DSN must name an existing database "
                    f"(the harness only creates a schema), got {postgres_dsn!r}"
                )
            if "sslmode=disable" not in (link.group(2) or ""):
                fail(f"ci.yml postgres integration DSN must set sslmode=disable, got {postgres_dsn!r}")

    for dialect in DIALECTS:
        if dialect not in integration:
            fail(f"ci.yml integration job never mentions {dialect}")

    # Both legs must take the DSN from their matrix entry; a literal would mean
    # one dialect silently reuses the other's server.
    for match in re.finditer(r"TEST_DATABASE_DSN:\s*(\"?[^\"\n]*)", integration):
        value = match.group(1).strip()
        if "matrix." not in value:
            fail(f"ci.yml integration job must take TEST_DATABASE_DSN from the matrix, got {value!r}")
    if re.search(r"^\s+if:\s", integration, re.MULTILINE):
        fail("ci.yml integration legs must not be conditionally skipped; both dialects always run")

    # The 70 % gate has to be the same script both legs run.
    if "hack/test-integration.sh" not in coverage:
        fail("hack/test-coverage.sh must run the integration suite (hack/test-integration.sh)")
    if "hack/check-coverage.sh" not in coverage:
        fail("hack/test-coverage.sh must finish with hack/check-coverage.sh")
    # Both apps' service layers are measured: the scheduler is a delivery target
    # of its own, so its kernel cannot sit outside the ratchet while the admin
    # packages are gated.
    for needle, description in (
        ("./app/job/...", "run the scheduler unit tests"),
        ("./app/job/integration", "run the scheduler integration suite"),
        ("./app/job/internal/service/...", "instrument the scheduler service packages"),
    ):
        if needle not in coverage:
            fail(f"hack/test-coverage.sh must {description} ({needle})")
    for prefix in ("internal/service/", "internal/service/authz/"):
        if prefix not in coverage_gate:
            fail(f"hack/check-coverage.sh must gate {prefix} at 70 %")
    if not re.search(r'service_minimum="\$\{2:-70\}"', coverage_gate):
        fail("hack/check-coverage.sh must default the internal/service minimum to 70")
    if not re.search(r'authz_minimum="\$\{3:-70\}"', coverage_gate):
        fail("hack/check-coverage.sh must default the internal/service/authz minimum to 70")

    # --- codegen acceptance matrix -----------------------------------------
    # The generator reads a live schema and renders code, so its suite has to
    # run on both dialects and prove the output still builds. A job that only
    # ran the golden test in memory would miss a template that emits
    # uncompilable Go or a Vue file the frontend rejects.
    codegen = job_block(workflow, "codegen")
    codegen_legs = matrix_values(codegen)
    for dialect in DIALECTS:
        if dialect not in codegen_legs:
            fail(f"ci.yml codegen job must have a {dialect} matrix leg, saw {codegen_legs or 'none'}")
    if "TEST_DATABASE_DSN: ${{ matrix.database_dsn }}" not in codegen:
        fail("ci.yml codegen job must inject TEST_DATABASE_DSN from the matrix leg")
    if "bash hack/test-codegen.sh ${{ matrix.dialect }} --verify" not in codegen:
        fail("ci.yml codegen job must run hack/test-codegen.sh with --verify on every leg")
    if "npm ci" not in codegen:
        fail("ci.yml codegen job must install web/node_modules so the generated Vue can be typechecked")
    if re.search(r"^\s+if:\s", codegen, re.MULTILINE):
        fail("ci.yml codegen legs must not be conditionally skipped; both dialects always run")

    schemes = {"mysql": "mysql:", "postgres": "pgsql:"}
    for dialect, scheme in schemes.items():
        dsn = dsn_for(codegen, dialect)
        if not dsn:
            fail(f"ci.yml codegen {dialect} leg must inject a database_dsn")
        elif not dsn.startswith(scheme):
            fail(f"ci.yml codegen {dialect} leg must inject a {scheme} DSN, got {dsn!r}")

    codegen_script = strip_comments(read(ROOT / "hack/test-codegen.sh"))
    for needle, description in (
        ("go test -tags integration ./app/codegen/integration", "run the introspection + golden suite"),
        ("go run ./app/codegen init", "drive init through the real CLI"),
        ("go run ./app/codegen generate", "drive generate through the real CLI"),
        ("go build ./...", "compile the generated Go"),
        ("npm run typecheck", "typecheck the generated Vue"),
    ):
        if needle not in codegen_script:
            fail(f"hack/test-codegen.sh must {description} ({needle})")

    # --- compose-smoke matrix ----------------------------------------------
    smoke_job = job_block(workflow, "compose-smoke")
    smoke_legs = matrix_values(smoke_job)
    for dialect in DIALECTS:
        if dialect not in smoke_legs:
            fail(f"ci.yml compose-smoke job must have a {dialect} matrix leg, saw {smoke_legs or 'none'}")
    if "SMOKE_DB: ${{ matrix.db }}" not in smoke_job:
        fail("ci.yml compose-smoke job must set SMOKE_DB from the matrix leg")
    if "bash hack/smoke-compose.sh" not in smoke_job:
        fail("ci.yml compose-smoke job must run bash hack/smoke-compose.sh")
    if "if: always()" not in smoke_job or "actions/upload-artifact" not in smoke_job:
        fail("ci.yml compose-smoke job must upload logs even when the smoke run fails")
    artifact = re.search(r"name:\s*compose-smoke-logs-\$\{\{\s*matrix\.db\s*\}\}", smoke_job)
    if not artifact:
        fail("ci.yml compose-smoke artifacts must be named per dialect (compose-smoke-logs-${{ matrix.db }})")
    if "SMOKE_LOG_DIR: ${{ runner.temp }}/compose-smoke-logs-${{ matrix.db }}" not in smoke_job:
        fail("ci.yml compose-smoke legs must write into a per-dialect log directory")
    log_path = re.search(
        r"path:\s*\$\{\{\s*runner\.temp\s*\}\}/compose-smoke-logs-\$\{\{\s*matrix\.db\s*\}\}", smoke_job
    )
    if not log_path:
        fail("ci.yml compose-smoke upload path must match the per-dialect log directory")

    # --- scheduler service: Compose ------------------------------------------
    # One stack has to bring the scheduler up next to the api, and it has to
    # gate on readiness: a scheduler that is merely alive but cannot reach the
    # database would make the stack look healthy while nothing fires.
    job_service = compose_service(compose, "job")
    if not job_service:
        fail("docker-compose.yml must define a `job` scheduler service")
    else:
        for needle, description in (
            ("app/job/Dockerfile", "build its image from app/job/Dockerfile"),
            ("/readyz", "health-check through the readiness endpoint"),
            ("service_completed_successfully", "start only after the seed has completed"),
            ("8100", "publish the scheduler probe port"),
        ):
            if needle not in job_service:
                fail(f"docker-compose.yml job service must {description}")

    job_overlay = compose_service(compose_postgres, "job")
    if not job_overlay:
        fail("docker-compose.postgres.yml must override the `job` service so the scheduler runs on PostgreSQL")
    elif "DATABASE_DSN" not in job_overlay or "pgsql:" not in job_overlay:
        fail("docker-compose.postgres.yml job service must inject a pgsql: DATABASE_DSN")

    # --- smoke script: shared -------------------------------------------------
    # The login response carries the access token, so it must never reach a
    # failure message or a console line. Checking for the leak itself (rather
    # than for one exact sentence) keeps the assertion alive when the wording
    # changes: assigning or piping `login_body` is fine, printing it is not.
    leaked = [
        line.strip()
        for line in smoke.splitlines()
        if re.search(r"(?:^|[\s;&|(])(?:fail|echo)\s[^\n]*\blogin_body\b", line)
    ]
    if leaked:
        fail(f"smoke must not print the login response body on failure, found: {leaked[0]}")
    if "login_body" not in smoke:
        fail("smoke must parse the login response from login_body")

    if "compose logs --no-color >" in smoke and "compose.log" in smoke:
        if "redact" not in smoke and "sed -E" not in smoke:
            fail("compose log artifact must be redacted before upload")

    # `docker compose ps` prints the migrate COMMAND column, which holds the full
    # database URL, so that artifact needs the same redaction as the logs.
    ps_artifact = [line for line in smoke.splitlines() if "compose-ps.txt" in line]
    if not ps_artifact:
        fail("smoke must write `compose ps` to compose-ps.txt for the uploaded artifact")
    for line in ps_artifact:
        if "redact" not in line:
            fail(f"smoke must redact the compose ps artifact, found: {line.strip()}")

    if "migrate" in compose and "down" not in smoke:
        fail("smoke must exercise the migration down path")

    if "/api.json" not in smoke:
        fail("smoke must assert the OpenAPI document is disabled")

    if "healthcheck" not in compose.split("nginx:", 1)[-1]:
        fail("nginx service needs a healthcheck")

    if "char(97,100,109,105,110)" in smoke:
        fail("smoke should use readable identifiers instead of char() literals")

    # --- smoke script: dialect switch ----------------------------------------
    if not re.search(r'db="\$\{SMOKE_DB:-mysql\}"', smoke):
        fail("smoke must default SMOKE_DB to mysql")
    if not re.search(r"mysql\s*\|\s*postgres\)", smoke):
        fail("smoke must accept both mysql and postgres as SMOKE_DB values")

    # --- smoke script: PostgreSQL branch -------------------------------------
    if not re.search(r"compose\+?=\([^)]*-f\s+docker-compose\.postgres\.yml", smoke):
        fail("smoke must layer the docker-compose.postgres.yml overlay for postgres (-f docker-compose.postgres.yml)")
    if not COMPOSE_POSTGRES.is_file():
        fail("docker-compose.postgres.yml overlay is missing")
    elif "postgres:17-alpine" not in COMPOSE_POSTGRES.read_text(encoding="utf-8"):
        fail("docker-compose.postgres.yml must run postgres:17-alpine")

    postgres_branches = [
        line
        for line in smoke.splitlines()
        if re.match(r"^\s*postgres\)\s*$", line)
    ]
    if len(postgres_branches) < 2:
        fail(
            "smoke needs a `postgres)` branch for both row counts and table counts, "
            f"found {len(postgres_branches)}"
        )

    if "psql" not in smoke:
        fail("smoke must query PostgreSQL through psql")
    for table in ("sys_user", "sys_role", "casbin_rule"):
        if table not in smoke:
            fail(f"smoke row-count assertion never checks {table}")
    if not re.search(r"table_schema\s*=\s*'public'", smoke):
        fail("smoke must count PostgreSQL tables in the public schema after `migrate down -all`")
    if "postgres://" not in smoke:
        fail("smoke must build a postgres:// URL for the explicit migrate down/up run")
    if "down -all" not in smoke:
        fail("smoke must run `migrate down -all` for both dialects")

    # --- smoke script: scheduler ---------------------------------------------
    # Logging in and reading the database proves the admin side; only a run
    # record proves the scheduler process actually claimed and executed work.
    if "SMOKE_JOB_PORT" not in smoke:
        fail("smoke must publish the scheduler's probe port (SMOKE_JOB_PORT)")
    if "job_ready" not in smoke:
        fail("smoke must wait for the scheduler's /readyz before asserting execution")
    if "/api/v1/jobs" not in smoke:
        fail("smoke must list the registered jobs through the admin API")
    if '/run"' not in smoke:
        fail("smoke must trigger a scheduler run through the admin API")
    if "jobs/runs/" not in smoke:
        fail("smoke must poll the execution record until it reaches a terminal state")

    # --- smoke script: redaction ---------------------------------------------
    redaction = re.search(r"^redact\(\)\s*\{\n(.*?)^\}", smoke, re.MULTILINE | re.DOTALL)
    if not redaction:
        fail("smoke must define a redact() helper")
    else:
        body = redaction.group(1)
        for pattern, description in (
            (r"\(postgresql\|postgres\|mysql\)://", "postgres:// URLs"),
            (r"password=", "libpq password= source strings"),
            (r"accessToken", "access tokens"),
        ):
            if not re.search(pattern, body):
                fail(f"smoke redaction must cover {description}")
        # Every scheme the application's dialect detection accepts has to be
        # redacted in its `scheme:user:pass@` link spelling. Reading the schemes
        # out of the alternation keeps the check honest when one is added or
        # dropped: the set is compared against the application's own list.
        link_group = re.search(r"\(\(([a-z|]+)\):\[\^:", body)
        if not link_group:
            fail("smoke redaction must cover GoFrame scheme:user:pass@ links")
        else:
            covered = set(link_group.group(1).split("|"))
            for scheme in sorted(APP_SCHEMES):
                if scheme not in covered:
                    fail(f"smoke redaction must cover the GoFrame {scheme}: link spelling")
        if "REDACTED" not in body:
            fail("smoke redaction must replace secrets with a marker")

    # --- build context: the local config must never reach the image ----------
    # `manifest/config/config.yaml` is gitignored because it holds the
    # developer's DSN and secrets. Once the image falls back to a committed
    # default, the only thing keeping that file out of a release build is this
    # ignore rule, so it is part of the contract rather than a convention.
    dockerignore = strip_comments(read(DOCKERIGNORE))
    if "**/manifest/config/config.yaml" not in dockerignore:
        fail(
            ".dockerignore must exclude **/manifest/config/config.yaml so a local DSN or secret cannot be baked into the image"
        )
    dockerfile = strip_comments(read(DOCKERFILE))
    if DEFAULT_CONFIG not in dockerfile:
        fail(
            f"app/admin/Dockerfile must fall back to {DEFAULT_CONFIG} when the build context carries no config.yaml"
        )
    if not (ROOT / "app/admin" / DEFAULT_CONFIG).exists():
        fail(f"app/admin/{DEFAULT_CONFIG} is missing; images would ship without a config")

    # --- scheduler image ------------------------------------------------------
    # The scheduler is a separate process with its own manifest and probe port,
    # so it gets its own image built the same way as the admin one.
    job_dockerfile = strip_comments(read(JOB_DOCKERFILE))
    if "./app/job" not in job_dockerfile:
        fail("app/job/Dockerfile must build the scheduler from ./app/job")
    if "app/job/manifest" not in job_dockerfile:
        fail("app/job/Dockerfile must copy app/job/manifest so the image carries a config")
    if DEFAULT_CONFIG not in job_dockerfile:
        fail(f"app/job/Dockerfile must fall back to {DEFAULT_CONFIG} when the build context carries no config.yaml")
    if "8100" not in job_dockerfile:
        fail("app/job/Dockerfile must expose the scheduler probe port (8100)")
    if not (ROOT / "app/job" / DEFAULT_CONFIG).exists():
        fail(f"app/job/{DEFAULT_CONFIG} is missing; the scheduler image would ship without a config")

    # Both binaries import utility/ (dialect detection, cron parsing), and utility
    # lives outside app/, so a Dockerfile that copies only app/ cannot compile.
    for label, text in (("app/admin/Dockerfile", dockerfile), ("app/job/Dockerfile", job_dockerfile)):
        if "COPY utility" not in text:
            fail(f"{label} must copy utility/ into the build context, the app imports it")

    # --- coverage ratchet -----------------------------------------------------
    # Every service package needs a floor, otherwise a new package can be added
    # with no tests and still sit inside the aggregate 70% by dilution. Floors
    # are app-qualified because the matcher works on source prefixes: an
    # unqualified `internal/service/config/` would merge the admin and scheduler
    # packages of that name into a single number.
    baseline_path = ROOT / "hack/coverage-baseline.txt"
    baseline = read(baseline_path)
    if baseline:
        if "internal/service/=" not in coverage_gate:
            fail("hack/check-coverage.sh must enforce the aggregate internal/service/ gate")
        if "coverage-baseline.txt" not in coverage_gate:
            fail("hack/check-coverage.sh must load hack/coverage-baseline.txt")
        for line in baseline.splitlines():
            if not line.strip() or line.startswith("#"):
                continue
            prefix = line.split("=", 1)[0]
            if prefix.startswith("internal/service/"):
                fail(
                    "hack/coverage-baseline.txt floors must be app-qualified so two apps' "
                    f"packages cannot merge, found {prefix}=…"
                )
        for app in ("app/admin", "app/job"):
            service_root = ROOT / app / "internal/service"
            if not service_root.is_dir():
                continue
            for package_dir in sorted(service_root.iterdir()):
                if not package_dir.is_dir():
                    continue
                sources = list(package_dir.glob("*.go"))
                if not any(not path.name.endswith("_test.go") for path in sources):
                    continue
                prefix = f"{app}/internal/service/{package_dir.name}/="
                if prefix not in baseline:
                    fail(f"hack/coverage-baseline.txt must set a floor for {app} package {package_dir.name} ({prefix}…)")

    if failures:
        for message in failures:
            print(f"FAIL {message}", file=sys.stderr)
        return 1
    print("ci contract ok")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

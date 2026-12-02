#!/usr/bin/env python3
"""Fail when a coverage profile drops below the configured threshold.

Usage: check-coverage.py <profile> <prefix>=<percent> [<prefix>=<percent>...]

Each block counts towards every threshold whose prefix it matches, so
`internal/service/` (the aggregate) and `internal/service/authz/` (a package
floor) are both meaningful: a narrower prefix adds a stricter floor without
removing code from the aggregate.
"""

from __future__ import annotations

import sys
from collections import defaultdict


def read_blocks(path: str) -> dict[str, tuple[int, bool]]:
    blocks: dict[str, tuple[int, bool]] = {}
    with open(path, encoding="utf-8") as handle:
        for line in handle:
            if line.startswith("mode:"):
                continue
            location, statements, count = line.split()
            covered = int(count) > 0
            previous = blocks.get(location)
            if previous:
                covered = covered or previous[1]
            blocks[location] = (int(statements), covered)
    return blocks


def main(argv: list[str]) -> int:
    if len(argv) < 3:
        print(
            "usage: check-coverage.py <profile> <prefix>=<percent> [...]",
            file=sys.stderr,
        )
        return 2

    blocks = read_blocks(argv[1])
    # A prefix may arrive twice (the documented aggregate gate plus a baseline
    # floor); keep the strictest one so each prefix is counted once.
    floors: dict[str, float] = {}
    for spec in argv[2:]:
        prefix, _, percent = spec.partition("=")
        if not prefix or not percent:
            print(f"invalid threshold {spec!r}", file=sys.stderr)
            return 2
        try:
            minimum = float(percent)
        except ValueError:
            print(f"invalid percent in threshold {spec!r}", file=sys.stderr)
            return 2
        floors[prefix] = max(minimum, floors.get(prefix, 0.0))
    thresholds = sorted(floors.items(), key=lambda item: len(item[0]), reverse=True)

    totals: dict[str, list[int]] = defaultdict(lambda: [0, 0])
    for location, (statements, covered) in blocks.items():
        source = location.split(":", 1)[0]
        for prefix, _ in thresholds:
            if prefix in source:
                totals[prefix][0] += statements
                totals[prefix][1] += statements if covered else 0

    failed = False
    for prefix, minimum in sorted(thresholds, key=lambda item: item[0]):
        total, covered = totals[prefix]
        if total == 0:
            if minimum == 0:
                # Constant/type-only skeletons have no executable statements.
                # A positive floor still fails closed on a missing package.
                print(f"coverage {prefix}: no statements, explicit zero floor [ok]")
            else:
                print(f"coverage {prefix}: no statements found", file=sys.stderr)
                failed = True
            continue
        actual = covered * 100 / total
        status = "ok" if actual >= minimum else "FAIL"
        print(
            f"coverage {prefix}: {actual:.1f}% ({covered}/{total}), "
            f"minimum {minimum:.0f}% [{status}]"
        )
        failed = failed or actual < minimum
    return 1 if failed else 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv))

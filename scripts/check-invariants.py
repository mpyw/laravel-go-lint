#!/usr/bin/env python3
"""Recount proof/INVARIANTS.md and check its Counts table.

An invariant row is a row of a table whose header has a "status" column,
so the families come from the file itself, and a new area's letter needs
no change here. The violations table has no status column, and is skipped.
It fails when a row's status isn't in the Status key, when an id repeats,
when a row sits under another family's heading, or when the Counts table
doesn't match the rows.

Run: python3 -I scripts/check-invariants.py [path]
"""

from __future__ import annotations

import re
import sys
from collections import Counter
from pathlib import Path

DEFAULT = Path(__file__).resolve().parents[1] / "proof" / "INVARIANTS.md"
ID_RE = re.compile(r"([A-Z]+)[0-9]+[a-z]?")
FAMILY_RE = re.compile(r"## ([A-Z]+)\. ")


def cells(line: str) -> list[str]:
    return [c.strip() for c in line.strip().strip("|").split("|")]


def tables(text: str):
    """Each table as (heading above it, header cells, [(line number, cells)])."""
    heading, rows, start = "", [], 0
    lines = text.splitlines()
    for i, line in enumerate(lines + [""], start=1):
        if line.startswith("|"):
            if not rows:
                start = i
            rows.append(cells(line))
            continue
        if rows:
            body = [(start + 2 + k, r) for k, r in enumerate(rows[2:])]
            yield heading, [h.lower() for h in rows[0]], body
            rows = []
        if line.startswith("## "):
            heading = line


def check(text: str) -> tuple[Counter, list[str]]:
    errors: list[str] = []
    found = list(tables(text))
    key = next((body for h, _hd, body in found if h == "## Status key"), [])
    statuses = [r[0] for _n, r in key]
    if not statuses:
        errors.append("no Status key table")
    counts: Counter = Counter()
    seen: dict[str, int] = {}
    for heading, header, body in found:
        if "status" not in header or header[0] != "id":
            continue
        col = header.index("status")
        family = FAMILY_RE.match(heading)
        for n, row in body:
            m = ID_RE.fullmatch(row[0])
            if not m:
                errors.append(f"line {n}: {row[0]!r} is not an invariant id")
                continue
            if row[0] in seen:
                errors.append(f"line {n}: {row[0]} repeats line {seen[row[0]]}")
            seen[row[0]] = n
            if family and m.group(1) != family.group(1):
                errors.append(f"line {n}: {row[0]} is under the heading of family {family.group(1)}")
            if row[col] not in statuses:
                errors.append(f"line {n}: {row[0]} has the status {row[col]!r}, which the Status key doesn't list")
            counts[row[col]] += 1

    stated = {r[0]: r[1] for h, _hd, body in found if h == "## Counts" for _n, r in body}
    if not stated:
        errors.append("no Counts table")
    for status in statuses:
        if stated.get(status) != str(counts[status]):
            errors.append(f"Counts says {stated.get(status)} {status} rows, but there are {counts[status]}")
    total = sum(counts.values())
    if stated and stated.get("Total") != str(total):
        errors.append(f"Counts says {stated.get('Total')} rows in total, but there are {total}")
    return counts, errors


def main() -> int:
    path = Path(sys.argv[1]) if len(sys.argv) > 1 else DEFAULT
    counts, errors = check(path.read_text(encoding="utf-8"))
    for e in errors:
        print(f"{path}: {e}", file=sys.stderr)
    if errors:
        return 1
    print(f"{path.name}: " + ", ".join(f"{n} {s}" for s, n in counts.items()) + f", {sum(counts.values())} in total")
    return 0


if __name__ == "__main__":
    sys.exit(main())

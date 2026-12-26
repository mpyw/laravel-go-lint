#!/usr/bin/env python3
"""Recount proof/INVARIANTS.md, and look up the controls that it names.

An invariant row is a row of a table whose header has a "status" column,
so the families come from the file itself, and a new area's letter needs
no change here. The violations table has no status column, and is skipped.
It fails when a row's status isn't in the Status key, when an id repeats
in any table, such as that of the missed reports, when a row sits under a heading that doesn't start with its family's
letter, such as "## A. ", or when the Counts table doesn't match the rows.

Each control, a patch in mutants, needs a name of its own on its first line. A
control that a row names must be one of them. This runs no control.

Run: python3 -I scripts/check-invariants.py
Its tests are in scripts/test-check-invariants.py.
"""

from __future__ import annotations

import re
import sys
from collections import Counter
from pathlib import Path

REPO = Path(__file__).resolve().parents[1]
INVARIANTS = REPO / "proof" / "INVARIANTS.md"
CONTROLS = REPO / "mutants"
ID_RE = re.compile(r"([A-Z]+)[0-9]+[a-z]?")
# Control "a name", controls "one", "two", and "three", and controls from "one" to "three".
CITED_RE = re.compile(r'\b[Cc]ontrols? (?:from )?("[^"|]+"(?:(?:,| and|, and| to) "[^"|]+")*)')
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
        if header[0] != "id":
            continue
        for n, row in body:
            if row[0] in seen:
                errors.append(f"line {n}: {row[0]} repeats line {seen[row[0]]}")
            seen[row[0]] = n
        if "status" not in header:
            continue
        col = header.index("status")
        family = FAMILY_RE.match(heading)
        for n, row in body:
            m = ID_RE.fullmatch(row[0])
            if not m:
                errors.append(f"line {n}: {row[0]!r} is not an invariant id")
                continue
            if not family or m.group(1) != family.group(1):
                errors.append(f"line {n}: {row[0]} is under {heading!r}, which doesn't start with '## {m.group(1)}. '")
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


def controls(folder: Path) -> tuple[list[str], list[str]]:
    """The name of each control in a folder, and what is wrong with them."""
    names: dict[str, Path] = {}
    errors: list[str] = []
    for patch in sorted(folder.rglob("*.patch")):
        with patch.open(encoding="utf-8") as lines:
            name = lines.readline().strip()
        if name in names:
            errors.append(f"{patch.relative_to(folder)}: {names[name].relative_to(folder)} is named {name!r} too")
        names.setdefault(name, patch)
    if not names:
        errors.append("no controls")
    return list(names), errors


def check_cited(text: str, names: list[str]) -> list[str]:
    """What is wrong with the controls that the text names."""
    known = set(names)
    return [
        f"line {n}: no control is named {name!r}"
        for n, line in enumerate(text.splitlines(), start=1)
        for cited in CITED_RE.findall(line)
        for name in re.findall(r'"([^"]+)"', cited)
        if name not in known
    ]


def main() -> int:
    text = INVARIANTS.read_text(encoding="utf-8")
    counts, errors = check(text)
    names, control_errors = controls(CONTROLS)
    errors = [f"{INVARIANTS}: {e}" for e in errors + check_cited(text, names)]
    errors += [f"{CONTROLS}: {e}" for e in control_errors]
    for e in errors:
        print(e, file=sys.stderr)
    if errors:
        return 1
    print(f"{INVARIANTS.name}: " + ", ".join(f"{n} {s}" for s, n in counts.items()) + f", {sum(counts.values())} in total")
    print(f"{CONTROLS.name}: {len(names)} controls")
    return 0


if __name__ == "__main__":
    sys.exit(main())

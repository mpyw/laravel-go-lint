#!/usr/bin/env python3
"""Recount proof/INVARIANTS.md, and hold its Controls table to controls.sh.

An invariant row is a row of a table whose header has a "status" column,
so the families come from the file itself, and a new area's letter needs
no change here. The violations table has no status column, and is skipped.
It fails when a row's status isn't in the Status key, when an id repeats,
when a row sits under a heading that doesn't start with its family's
letter, such as "## A. ", or when the Counts table doesn't match the rows.

Each control of scripts/controls.sh needs a name of its own, a file, a
substitution, and a command, and the Controls table must list the names and
state their number. This runs no control.

Run: python3 -I scripts/check-invariants.py
Its tests are in scripts/test-check-invariants.py.
"""

from __future__ import annotations

import re
import shlex
import sys
from collections import Counter
from pathlib import Path

REPO = Path(__file__).resolve().parents[1]
INVARIANTS = REPO / "proof" / "INVARIANTS.md"
CONTROLS = REPO / "scripts" / "controls.sh"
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


def controls(script: str) -> tuple[list[str], list[str]]:
    """The name of each control in the script's controls function, and what is wrong with them."""
    names: list[str] = []
    errors: list[str] = []
    m = re.search(r"^controls\(\) \{\n(.*?)^\}$", script, re.MULTILINE | re.DOTALL)
    if not m:
        return names, ["no controls function"]
    n = script.count("\n", 0, m.start(1)) + 1
    for command in re.split(r"(?<!\\)\n", m.group(1)):
        at = f"line {n}"
        n += command.count("\n") + 1
        try:
            word, *args = shlex.split(command.replace("\\\n", " "), comments=True) or [""]
        except ValueError as e:
            errors.append(f"{at}: {e}")
            continue
        if not word:
            continue
        if args and args[0] in ("--lean", "--in-place"):
            args = args[1:]
        # A control that lost its command takes the next one as its command.
        if word != "control" or len(args) < 4 or "control" in args:
            errors.append(f"{at}: not a control with a name, a file, a substitution, and a command")
            continue
        name, file, substitution = args[:3]
        if name in names:
            errors.append(f"{at}: another control is named {name!r}, and a run tells controls apart by name")
        if not (REPO / file).is_file():
            errors.append(f"{at}: {name!r} names no file: {file}")
        if not substitution.startswith("s/"):
            errors.append(f"{at}: {name!r} has no substitution: {substitution}")
        names.append(name)
    return names, errors


def check_controls_table(text: str, names: list[str]) -> list[str]:
    rows = Counter(r[0] for h, _hd, body in tables(text) if h == "## Controls" for _n, r in body)
    errors = [f"the Controls table lacks {name!r}" for name in Counter(names) - rows]
    errors += [f"the Controls table lists {name!r} more often than controls.sh has it" for name in rows - Counter(names)]
    stated = re.search(r"^CI runs all (\d+) controls ", text, re.MULTILINE)
    if not stated or int(stated.group(1)) != len(names):
        errors.append(f"the Controls section doesn't say 'CI runs all {len(names)} controls'")
    return errors


def main() -> int:
    text = INVARIANTS.read_text(encoding="utf-8")
    counts, errors = check(text)
    names, control_errors = controls(CONTROLS.read_text(encoding="utf-8"))
    errors = [f"{INVARIANTS}: {e}" for e in errors + check_controls_table(text, names)]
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

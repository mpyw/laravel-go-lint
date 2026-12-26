#!/usr/bin/env python3
"""Reads the reports of gomutants for .github/workflows/gomutants.yml:

    check <report>     counts what became of the changes, and fails for an INFRA ERROR
    base <file>        gets the survivors of the last complete run on main, if there is one
    compare <area>...  names each survivor that the base doesn't have, and fails when there is one

A survivor is a change that no test noticed: LIVED, or NOT COVERED when no test runs its
line. Two runs are compared by file, function, type, old text, and new text. The number in
an id and the line both move when code above changes, so they only tell where to look.

compare writes the survivors to --out for the next run, whether or not it fails, but only
when each area has a report. So a new survivor is named once, and an incomplete run is
never the base.

Its tests are in scripts/test-gomutants-survivors.py."""

from __future__ import annotations

import argparse
import json
import os
import subprocess
import sys
from collections import Counter, defaultdict
from pathlib import Path

UNNOTICED = ("LIVED", "NOT COVERED")
STATUSES = ("KILLED", "TIMED OUT", *UNNOTICED, "NOT VIABLE", "INFRA ERROR")
ARTIFACT = "gomutants-survivors"


def mutations(report: Path) -> list[dict]:
    return [m for file in json.loads(report.read_text())["files"] or [] for m in file["mutations"]]


def check(report: Path) -> int:
    counts = Counter(m["status"] for m in mutations(report))
    print(f"| {' | '.join(s.capitalize() for s in STATUSES)} |\n|{' --- |' * len(STATUSES)}")
    print(f"| {' | '.join(str(counts[s]) for s in STATUSES)} |")
    if unknown := counts.keys() - set(STATUSES):
        return fail(f"gomutants gave a status that {Path(__file__).name} doesn't know: {', '.join(sorted(unknown))}")
    if failed := counts["INFRA ERROR"]:
        return fail(f"{failed} change(s) have no result, since the machine failed (INFRA ERROR). Run this job again.")
    return 0


def fail(message: str) -> int:
    print(f"::error::{message}", file=sys.stderr)
    return 1


def survivors(reports: list[list[dict]]) -> list[dict]:
    """The changes that no report of one run noticed. An analyzer of two areas is in two."""
    noticed = {m["id"] for report in reports for m in report if m["status"] not in UNNOTICED}
    found: dict[str, dict] = {}
    for report in reports:
        for m in report:
            # One area may run a line that another doesn't.
            if m["id"] not in noticed and (m["id"] not in found or m["status"] == "LIVED"):
                found[m["id"]] = m
    return [found[i] for i in sorted(found)]


def key(m: dict) -> tuple[str, ...]:
    # An id is <file>:<function>:<type>#<number>. file_name of a report lacks the folder
    # when gomutants was given one package.
    file, function, _ = m["id"].rsplit(":", 2)
    return file, function, m["type"], m.get("original", ""), m.get("replacement", "")


def added(base: list[dict], now: list[dict]) -> list[tuple[int, list[dict]]]:
    """How many survivors of each kind are new, with all of that kind: which of two equal
    changes in one function is the new one can't be told."""
    before = Counter(map(key, base))
    kinds = defaultdict(list)
    for m in now:
        kinds[key(m)].append(m)
    return [(len(ms) - before[k], ms) for k, ms in sorted(kinds.items()) if len(ms) > before[k]]


def code(text: str) -> str:
    """The text as code in a cell of a table."""
    line = " ".join(text.split())
    line = line if len(line) <= 80 else line[:79] + "…"
    return f"<code>{line.translate({ord(c): f'&#{ord(c)};' for c in '&<>|`*_[]~\\'})}</code>" if line else ""


def compare(base: Path, reports: Path, out: Path, areas: list[str]) -> int:
    paths = {area: reports / f"gomutants-{area}" / "report.json" for area in areas}
    if missing := [area for area, path in paths.items() if not path.exists()]:
        return fail(f"No report of {', '.join(missing)}. This run is not complete, so nothing is compared with it.")
    now = survivors([mutations(path) for path in paths.values()])
    out.write_text(json.dumps(now, indent=1) + "\n")
    counts = Counter(m["status"] for m in now)
    print(f"Survivors in all: {counts['LIVED']} LIVED, {counts['NOT COVERED']} NOT COVERED.\n")
    if not base.exists():
        print("No survivors of an earlier complete run on `main` are kept, so there is nothing to compare with.")
        return 0
    new = added(json.loads(base.read_text()), now)
    if not new:
        print("None of them is new since the last complete run on `main`.")
        return 0
    print("| New | Place | Function | Type | Old text | New text | Status |\n|" + " --- |" * 7)
    for count, ms in new:
        file, function, kind, original, replacement = key(ms[0])
        places = sorted((m["line"], m["column"]) for m in ms)
        where = f"{file}:{', '.join(f'{line}:{column}' for line, column in places)}"
        status = ", ".join(sorted({m["status"] for m in ms}))
        cells = [f"{count} of {len(ms)}", code(where), code(function), kind, code(original), code(replacement), status]
        print(f"| {' | '.join(cells)} |")
    total = sum(count for count, _ in new)
    return fail(f"{total} new survivor(s) since the last complete run on main. The job's summary names them.")


def base_run(artifacts: list[dict], run: int) -> int | None:
    """The last run on main before run that kept its survivors. A fork may have a main too."""
    return max(
        (
            of["id"]
            for a in artifacts
            for of in [a["workflow_run"]]
            if not a["expired"] and of["head_branch"] == "main" and of["head_repository_id"] == of["repository_id"]
            # A job that is run again must not find what it left the first time.
            and of["id"] < run
        ),
        default=None,
    )  # fmt: skip


def get_base(to: Path) -> int:
    def gh(*args: str) -> str:
        return subprocess.run(["gh", *args], check=True, stdout=subprocess.PIPE, text=True).stdout

    found = json.loads(gh("api", f"repos/{{owner}}/{{repo}}/actions/artifacts?name={ARTIFACT}&per_page=100"))
    if found["total_count"] > len(found["artifacts"]):
        return fail(f"There are {found['total_count']} artifacts named {ARTIFACT}, and only the newest 100 were read.")
    run = base_run(found["artifacts"], int(os.environ["GITHUB_RUN_ID"]))
    if run is not None:
        gh("run", "download", str(run), "--name", ARTIFACT, "--dir", str(to.parent))
        (to.parent / "survivors.json").rename(to)
        print(f"Compared with run {run}.\n")
    return 0


def main() -> int:
    parser = argparse.ArgumentParser(description="Reads the reports of gomutants.", allow_abbrev=False)
    commands = parser.add_subparsers(dest="command", required=True)
    commands.add_parser("check").add_argument("report", type=Path)
    commands.add_parser("base").add_argument("file", type=Path)
    comparing = commands.add_parser("compare", allow_abbrev=False)
    comparing.add_argument("--base", type=Path, required=True, help="the file that the command base wrote, if it did")
    comparing.add_argument("--reports", type=Path, required=True, help="the folder with gomutants-<area>/report.json")
    comparing.add_argument("--out", type=Path, required=True)
    comparing.add_argument("areas", nargs="+")
    args = parser.parse_args()
    if args.command == "check":
        return check(args.report)
    if args.command == "base":
        return get_base(args.file)
    return compare(args.base, args.reports, args.out, args.areas)


if __name__ == "__main__":
    sys.exit(main())

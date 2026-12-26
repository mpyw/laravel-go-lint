#!/usr/bin/env python3
"""Prints the runs of gomutants as JSON, one for each area of the framework:

    python3 -I scripts/gomutants-areas.py                    # every area
    python3 -I scripts/gomutants-areas.py --base origin/main # those that the branch changes

An area is internal/<area>, with the analyzers that import it. A run changes the code of
these packages, and their tests alone must notice. --integration of gomutants would run
the tests of every importer too. analyzers, internal/readme, internal/correct, and
internal/oddcode import nearly everything, and take minutes and gigabytes.

A run of all code splits a large area, since a job of CI ends after 6 hours. Each part
runs the tests of the whole area, and exclude names the files that the others change."""

import json
import re
import subprocess
import sys
from pathlib import Path

# Code that no user runs, or that only the packages above test.
LEFT_OUT = {
    "analyzers", "cmd/laravelgolint", "plugin",
    "internal/correct", "internal/framework", "internal/generated", "internal/leanmodel",
    "internal/oddcode", "internal/random", "internal/readme", "internal/sites", "internal/want",
}  # fmt: skip

# These are of no area and have no test of their own, but for one behind a build tag. The
# tests of these analyzers cover them.
TESTED_BY = {
    "printed": {"routeurl"},
    "suggest": {"modelrelation", "searchmodel"},
    "variable": {"backgroundctx", "schedule"},
}  # fmt: skip

# gomutants makes about 7 changes in 10 lines.
LINES_OF_A_PART = 1200


def run(*args):
    return subprocess.run(args, check=True, capture_output=True, text=True).stdout


def areas():
    module = run("go", "list", "-m").strip() + "/"
    imports = {}
    for line in run("go", "list", "-f", '{{.ImportPath}} {{join .Imports " "}}', "./...").splitlines():
        package, *imported = (p.removeprefix(module) for p in line.split(" ") if p.startswith(module))
        if not any(f"{package}/".startswith(f"{out}/") for out in LEFT_OUT):
            imports[package] = imported
    found = {}
    for package in imports:
        if package.startswith("internal/"):
            found.setdefault(package.split("/")[1], set()).add(package)
    for package, imported in imports.items():
        if not package.startswith("internal/"):
            # hint is of no area. An analyzer that imports nothing else is one of its own.
            of = {p.split("/")[1] for p in imported if p.startswith("internal/")} - {"hint"}
            for area in of or {package}:
                found.setdefault(area, set()).add(package)
    for area, analyzers in TESTED_BY.items():
        found[area] |= analyzers
    return found


def lines(package):
    return sum(len(f.read_text().splitlines()) for f in Path(package).glob("*.go") if not f.name.endswith("_test.go"))


def parts(packages):
    """The packages, dealt out from the largest on, each to the part with the fewest lines."""
    sizes = {p: lines(p) for p in packages}
    found = [[] for _ in range(max(1, round(sum(sizes.values()) / LINES_OF_A_PART)))]
    for package in sorted(packages, key=lambda p: (-sizes[p], p)):
        min(found, key=lambda part: sum(sizes[p] for p in part)).append(package)
    return found


def job(name, packages, part):
    paths = [f"./{p}" for p in sorted(packages)]
    others = "|".join(re.escape(p) for p in sorted(packages - set(part)))
    return {
        "area": name, "packages": " ".join(paths), "coverpkg": ",".join(paths),
        # No path of a file is empty, so ^$ leaves out none.
        "exclude": f"^({others})/[^/]+$" if others else "^$",
    }  # fmt: skip


def main():
    found = sorted(areas().items())
    if sys.argv[1:2] == ["--base"]:
        # The three dots compare with where the branch began, as gomutants does.
        changed = run("git", "diff", "--name-only", f"{sys.argv[2]}...HEAD", "--", "*.go", ":!*_test.go").splitlines()
        folders = {path.rpartition("/")[0] for path in changed}
        jobs = [job(area, packages, packages) for area, packages in found if packages & folders]
    else:
        jobs = [
            job(area if len(split) == 1 else f"{area}-{i}", packages, part)
            for area, packages in found
            for split in [parts(packages)]
            for i, part in enumerate(split, start=1)
        ]
    print(json.dumps(jobs))


if __name__ == "__main__":
    main()

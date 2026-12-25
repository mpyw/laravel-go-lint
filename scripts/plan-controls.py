#!/usr/bin/env python3
"""Choose the controls that a change can affect, and split them into shards.

    python3 -I scripts/plan-controls.py plan [--base REV]
    python3 -I scripts/plan-controls.py prove [PACKAGE...]

plan prints which controls of controls.sh run, and why. With --base, those that
the change since REV can affect, and without it, all. In CI it also takes the
seconds of each control from the logs of main's last green run, and writes the
matrix of the shards and the job's summary.

A control is left out only when the change touches neither its entry nor its
file, and no file that its command reads. Those files are found in the code at
hand, not in a list: see Repo.reads. A control whose command Repo.reads doesn't
know always runs.

prove checks that Repo.reads misses no file. It runs each command of
controls.sh, without a bug, in a copy of the repository that holds only the
files that it is said to read. A command that needs another file fails there.
It runs the framework's code, as controls.sh does.

Its tests are in scripts/test-plan-controls.py.
"""

from __future__ import annotations

import argparse
import heapq
import json
import os
import re
import shlex
import shutil
import subprocess
import sys
import tempfile
import time
from collections import Counter, defaultdict
from dataclasses import dataclass
from functools import cache
from pathlib import Path
from posixpath import dirname, normpath, relpath
from statistics import median

ROOT = Path(__file__).resolve().parents[1]
CONTROLS = "scripts/controls.sh"

# A change of one of these runs every control. The go.mod files pin the
# framework and the version of Go.
EVERYTHING = {
    "go.mod", "go.sum", "testdata/go.mod", "testdata/go.sum",
    ".github/workflows/ci.yml", "scripts/plan-controls.py",
}

# A shard aims at TARGET seconds of controls. Each needs about a minute more,
# to build the Lean model.
TARGET, MAX_SHARDS, SLOTS = 600, 8, 4


@dataclass(frozen=True)
class Control:
    kind: str  # light, heavy, or alone, as controls.sh runs it
    lean: bool
    name: str
    file: str
    substitution: str
    command: tuple[str, ...]


def machinery(script: str) -> str:
    """controls.sh without its entries."""
    head, _, rest = script.partition("\ncontrols() {\n")
    return head + rest.partition("\n}\n")[2]


def controls(script: Path) -> list[Control]:
    """The controls of a controls.sh, in its order, as it reads them itself."""
    env = {**os.environ, "LGL_CONTROLS_LIST": "1"}
    out = subprocess.run(["bash", script], env=env, check=True, stdout=subprocess.PIPE, text=True).stdout
    found = []
    for record in out.split("\x1e")[:-1]:
        kind, *args = record.split("\x1f")[:-1]
        flag = args.pop(0) if args[0].startswith("--") else ""
        found.append(Control(kind, flag == "--lean", *args[:3], tuple(args[3:])))
    return found


# --- What a command reads ---

TOKEN_RE = re.compile(r"""//[^\n]*|/\*.*?\*/|'(?:\\.|[^'\\\n])+'|(`[^`]*`|"(?:\\.|[^"\\\n])*")(\s*,\s*)?|.""", re.DOTALL)
LISTS_RE = re.compile(r"\b(Glob|Walk|WalkDir|ReadDir|DirFS|CopyFS)\(")
FIXTURES = "example.com/app"
# What is in a file that writes a module of its own, itself or with internal/generated.
WRITES_MODULE = ("TempDir()", '/internal/generated"')


@cache
def strings(source: str) -> set[str]:
    """The strings of a Go file. Those with only commas between them are joined
    with slashes too, as filepath.Join("..", "..", "testdata", name) joins them."""
    found, run = set(), []
    for literal, comma in TOKEN_RE.findall(source):
        if literal:
            run.append(literal[1:-1])
        if not comma:
            # A bare name or .. that is only a part of a path says nothing.
            found |= {s for s in run if len(run) == 1 or "/" in s} | {"/".join(run)}
            run = []
    return found


def go_test(command: tuple[str, ...]) -> tuple[str, str, str] | None:
    """The folder of the module, the tags, and the folder of the package that a
    command tests, or None when it isn't a go test of one package."""
    module = "."
    if command[:2] == ("sh", "-c") and command[2].startswith("cd testdata && "):
        module, command = "testdata", tuple(shlex.split(command[2])[3:])
    if command[:2] != ("go", "test"):
        return None
    parser = argparse.ArgumentParser(exit_on_error=False, add_help=False, allow_abbrev=False)
    for flag in ("-tags", "-run", "-count", "-timeout"):
        parser.add_argument(flag, default="")
    parser.add_argument("package")
    try:
        args, unknown = parser.parse_known_args(command[2:])
    except argparse.ArgumentError:
        return None
    return None if unknown else (module, args.tags, normpath(f"{module}/{args.package}"))


class Repo:
    """The files of a checkout, and what each command of controls.sh reads."""

    def __init__(self, root: Path, files: set[str]):
        self.root, self.files = root, files
        for name in ("under", "graph", "reads", "at"):
            setattr(self, name, cache(getattr(self, name)))
        self.source = cache(lambda f: (root / f).read_text(encoding="utf-8") if (root / f).is_file() else "")

    def under(self, folder: str) -> set[str]:
        return self.files if folder == "." else {f for f in self.files if f.startswith(folder + "/")}

    def beside(self, folders: set[str]) -> set[str]:
        """The files right in one of the folders."""
        return {f for f in self.files if (dirname(f) or ".") in folders}

    def graph(self, module: str, tags: str) -> dict[str, set[str]]:
        """For each package folder of a module, those that it and its tests are built from."""
        out = subprocess.run(
            ["go", "list", "-deps", "-test", "-tags", tags, "-json=ImportPath,Dir,Deps", "./..."],
            cwd=self.root / module, check=True, stdout=subprocess.PIPE, text=True,
        ).stdout
        packages = json.loads("[" + out.replace("\n}\n{", "\n},{") + "]")
        # A package built for a test is named "p [q.test]", and the test binary q.test.
        plain = lambda path: re.sub(r"( \[.*\]|_test \[.*\]|\.test)$", "", path)
        folders, root = {}, self.root.resolve()
        for p in packages:
            if Path(p.get("Dir", "/")).resolve().is_relative_to(root):
                folders[plain(p["ImportPath"])] = Path(p["Dir"]).resolve().relative_to(root).as_posix()
        graph = defaultdict(set)
        for p in packages:
            if folder := folders.get(plain(p["ImportPath"])):
                graph[folder] |= {folder} | {folders[d] for d in map(plain, p.get("Deps", [])) if d in folders}
        return dict(graph)

    def lean(self) -> set[str]:
        """The files that the Lean model is built from, and a few more."""
        return {f for f in self.under("proof") if not f.endswith(".md")}

    def reads(self, command: tuple[str, ...]) -> set[str] | None:
        """The files that a command reads, or None when this doesn't know the command."""
        if test := go_test(command):
            module, tags, package = test
            return self.test_reads(module, tags, package) if package in self.graph(module, tags) else None
        if command == ("./proof/verify.sh",):
            return self.under("proof")
        if command == ("python3", "-I", "scripts/check-invariants.py"):
            # It looks for the file of each control.
            files = {c.file for c in controls(self.root / CONTROLS)}
            return files | self.under("scripts") | {"proof/INVARIANTS.md"}
        if command == ("./coverage.sh",):
            return {"coverage.sh"}.union(*(self.test_reads(".", "", p) for p in self.graph(".", "")))
        return None

    def test_reads(self, module: str, tags: str, package: str) -> set[str]:
        """The files that the tests of a package read: its own, those of each
        package that they are built from, and what a string in that code names."""
        folders = self.graph(module, tags)[package]
        files = self.beside(folders) | self.under(f"{package}/testdata")
        sources = {
            f: self.source(f) for f in self.beside(folders)
            if f.endswith(".go") and (dirname(f) == package or not f.endswith("_test.go"))
        }
        named = {f: strings(source) for f, source in sources.items()}
        # Code that only names a folder reads the files right in it, such as go.mod.
        # Code that lists folders, or loads each package below one, reads all of it.
        lists = any(map(LISTS_RE.search, sources.values())) or any("./..." in found for found in named.values())
        for f, found in named.items():
            for s in found:
                if s == "LGL_LEAN_MODEL":
                    files |= self.lean()
                elif f"{s}/".startswith(FIXTURES + "/"):
                    files |= self.fixtures(s.removeprefix(FIXTURES), any(sign in sources[f] for sign in WRITES_MODULE))
                elif re.fullmatch(r"[./]+", s):
                    # A . or a .. alone is a path in the tests, and data in other code.
                    if lists and not s.startswith("/") and ("../" in s or dirname(f) == package):
                        folder = normpath(f"{package}/{s}")
                        files |= self.files if folder.startswith("..") else self.under(folder)
                elif "/" in s:
                    files |= self.at(package, s, lists)
        return files

    def fixtures(self, path: str, writes_module: bool) -> set[str]:
        """The files of a fixture package and of those that it imports."""
        graph, folder = self.graph("testdata", ""), normpath(f"testdata/{path}")
        if folder in graph:
            return self.beside(graph[folder])
        if path.endswith("/..."):
            folder = dirname(folder)
            return self.under(folder).union(*(self.beside(graph[p]) for p in graph if f"{p}/".startswith(f"{folder}/")))
        # The rest of the path isn't in the string. In a file that writes a module
        # of its own, the package is of that module.
        while folder and not self.under(folder):
            folder = dirname(folder)
        return set() if writes_module else self.under(folder)

    def at(self, package: str, path: str, lists: bool) -> set[str]:
        """The files that a path in the tests of a package names. It starts at the
        package, at the root, or at testdata, whose packages a test may load."""
        # The rest of the path isn't in the string, so it may be any file below.
        if rest := re.search(r"/([^/]*[*%].*|\.\.\.)?$", path):
            path, lists = path[:rest.start()], True
        files = set()
        for base in [package] if path.startswith("../") else [package, ".", "testdata"]:
            full = normpath(f"{base}/{path}")
            if path.startswith("/") or not path or full == ".":
                continue
            if full in self.files:
                files.add(full)
            elif lists:
                files |= self.under(full)
            else:
                files |= self.beside(self.graph("testdata", "").get(full, {full}))
        return files


# --- Which controls run ---

def affected(repo: Repo, found: list[Control], old: set[Control], changed: set[str]) -> dict[int, str]:
    """Why each control that a change can affect runs, by its place, from 1."""
    if hit := sorted(EVERYTHING & changed):
        return dict.fromkeys(range(1, len(found) + 1), f"{hit[0]} changed, so all run")
    why = {}
    for place, c in enumerate(found, start=1):
        reads = repo.reads(c.command)
        if c not in old:
            why[place] = "its entry is new, or changed"
        elif c.file in changed:
            why[place] = "its file changed"
        elif reads is None:
            why[place] = "what its command reads isn't known"
        elif reads & changed or c.lean and repo.lean() & changed:
            why[place] = "its command reads a file that changed"
    return why


# --- Shards ---

def seconds(found: list[Control], times: dict[str, int]) -> list[float]:
    """How long each control takes: as it did, or as others of its command did."""
    by_command = defaultdict(list)
    for c in found:
        if c.name in times:
            by_command[c.command].append(times[c.name])
    other = median(times.values()) if times else 10
    return [times.get(c.name, median(by_command.get(c.command, [other]))) for c in found]


Job = tuple[str, float]  # the kind and the seconds of a control


def length(jobs: list[Job]) -> float:
    """How long controls.sh takes for these, started in this order."""
    heavy = [s for kind, s in jobs if kind == "heavy"][::-1]
    light = [s for kind, s in jobs if kind == "light"][::-1]
    now, heavy_ends, slots = 0.0, 0.0, []
    while heavy or light:
        if len(slots) < SLOTS and heavy and heavy_ends <= now:
            heavy_ends = now + heavy.pop()
            heapq.heappush(slots, heavy_ends)
        elif len(slots) < SLOTS and light:
            heapq.heappush(slots, now + light.pop())
        else:
            now = heapq.heappop(slots)
    return max([now, *slots]) + sum(s for kind, s in jobs if kind == "alone")


def pack(jobs: dict[int, Job]) -> list[list[int]]:
    """Split the places into the fewest shards that take TARGET at most, or into
    MAX_SHARDS. The longest go first, each to the shard that is then the shortest."""
    # What a control adds to a shard: all of its time, or its part of the slots.
    # Those that nothing can fill up after go first.
    order = sorted(jobs, key=lambda p: (["alone", "heavy", "light"].index(jobs[p][0]), -jobs[p][1]))
    shards: list[list[int]] = []
    for n in range(1, min(MAX_SHARDS, len(jobs)) + 1):
        shards = [[] for _ in range(n)]
        sums = [Counter() for _ in range(n)]

        def after(i: int, kind: str, s: float) -> float:
            alone, heavy, light = (sums[i][k] + (s if k == kind else 0) for k in ("alone", "heavy", "light"))
            return alone + max(heavy, (heavy + light) / SLOTS)

        for p in order:
            i = min(range(n), key=lambda i: (after(i, *jobs[p]), sum(sums[i].values())))
            shards[i].append(p)
            sums[i][jobs[p][0]] += jobs[p][1]
        if max(length([jobs[p] for p in shard]) for shard in shards) <= TARGET:
            break
    return shards


# --- CI ---

LOG_RE = re.compile(r" \d+/\d+ +\d+:\d\d +caught +(.*?)  (\d+)s\s*$", re.MULTILINE)


def times_in(log: str) -> dict[str, int]:
    """The seconds of each control that a log of controls.sh says is caught."""
    # gh may write the escape of a color as ^[.
    return {name: int(s) for name, s in LOG_RE.findall(re.sub(r"(\x1b|\^\[)\[[0-9;]*m", "", log))}


def times_of_main() -> dict[str, int]:
    """The seconds that each control took in main's last green run."""
    def gh(*args: str) -> str:
        return subprocess.run(["gh", *args], cwd=ROOT, check=True, stdout=subprocess.PIPE, text=True).stdout

    times = {}
    try:
        api = "repos/{owner}/{repo}/actions"
        green = json.loads(gh("api", f"{api}/workflows/ci.yml/runs?branch=main&event=push&status=success&per_page=1"))
        for run in green["workflow_runs"]:
            for job in json.loads(gh("api", f"{api}/runs/{run['id']}/jobs?per_page=100"))["jobs"]:
                if job["name"].startswith("Controls"):
                    # gh api refuses to print a log that has colors.
                    times |= times_in(gh("run", "view", "--job", str(job["id"]), "--log"))
    except (OSError, ValueError, subprocess.CalledProcessError) as e:
        # The times only make the shards even.
        print(f"no times from main: {e}", file=sys.stderr)
    return times


def git(*args: str) -> str:
    return subprocess.run(["git", "-C", ROOT, *args], check=True, stdout=subprocess.PIPE, text=True).stdout


def plan(base: str | None) -> None:
    script = (ROOT / CONTROLS).read_text(encoding="utf-8")
    found = controls(ROOT / CONTROLS)
    if base is None:
        why = dict.fromkeys(range(1, len(found) + 1), "all run, since this isn't a pull request")
    elif machinery(old_script := git("show", f"{base}:{CONTROLS}")) != machinery(script):
        why = dict.fromkeys(range(1, len(found) + 1), f"{CONTROLS} changed outside its entries, so all run")
    else:
        with tempfile.TemporaryDirectory() as tmp:
            old_path = Path(tmp) / CONTROLS
            old_path.parent.mkdir()
            old_path.write_text(old_script, encoding="utf-8")
            old = set(controls(old_path))
        changed = set(git("diff", "--name-only", "--no-renames", "-z", base).split("\0")) - {""}
        files = set(git("ls-files", "-z").split("\0")) - {""} | changed
        why = affected(Repo(ROOT, files), found, old, changed)

    in_ci = "GITHUB_OUTPUT" in os.environ
    times = times_of_main() if in_ci else {}
    secs = seconds(found, times)
    jobs = {p: (found[p - 1].kind, secs[p - 1]) for p in why}
    shards = pack(jobs)

    lines = [f"{len(why)} of the {len(found)} controls run, in {len(shards)} shards.", "", "| Controls | Why |", "| ---: | --- |"]
    lines += [f"| {n} | {reason} |" for reason, n in Counter(why.values()).most_common()]
    lines += [f"| {len(found) - len(why)} | left out: the change reaches nothing that their commands read |"] if len(why) < len(found) else []
    lines += ["", "| Shard | Controls | Minutes, about |", "| --- | ---: | ---: |"] if shards else []
    matrix = []
    for k, shard in enumerate(shards, start=1):
        lines.append(f"| {k}/{len(shards)} | {len(shard)} | {length([jobs[p] for p in shard]) / 60:.0f} |")
        matrix.append({
            "name": f"Controls {k}/{len(shards)}",
            "run": "./scripts/controls.sh",
            "shard": f"{k}/{len(shards)} of the {len(why)} selected",
            "places": " ".join(map(str, shard)),
        })
    if len(why) == len(found):
        matrix.append({"name": "What the controls read", "run": "python3 -I scripts/plan-controls.py prove"})
    lines += ["", f"The minutes are from the seconds that {len(times)} controls took in main's last green run."]
    print("\n".join(lines))
    if in_ci:
        with open(os.environ["GITHUB_OUTPUT"], "a", encoding="utf-8") as f:
            f.write(f"matrix={json.dumps({'include': matrix})}\ncount={len(matrix)}\n")
        with open(os.environ["GITHUB_STEP_SUMMARY"], "a", encoding="utf-8") as f:
            f.write("\n".join(lines) + "\n")


def prove(packages: list[str]) -> int:
    repo = Repo(ROOT, set(git("ls-files", "-z").split("\0")) - {""})
    # The tests of a package share what they read, so it runs once, with all of them.
    commands = {go_test(c.command) or c.command: c.command for c in controls(ROOT / CONTROLS)}
    if packages:
        commands = {key: command for key, command in commands.items() if key[-1] in packages}
    env = {**os.environ, "LGL_LEAN_MODEL": str(ROOT / "proof/.lake/build/bin/lglmodel"), "LGL_ORACLE_SEEDS": "3"}
    failed = 0
    with tempfile.TemporaryDirectory() as tmp:
        for command in commands.values():
            files, folder = repo.reads(command), "."
            if files is None:
                continue  # Its controls always run.
            if test := go_test(command):
                folder, tags, package = test
                command = ("go", "test", "-tags", tags, "-count=1", "-timeout", "25m", "./" + relpath(package, folder))
            copy, start = Path(tmp).resolve() / "repo", time.monotonic()
            for f in files | {"go.mod", "go.sum", "testdata/go.mod", "testdata/go.sum"}:
                (copy / f).parent.mkdir(parents=True, exist_ok=True)
                shutil.copy2(ROOT / f, copy / f)
            done = subprocess.run(command, cwd=copy / folder, env=env, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
            failed += done.returncode != 0
            print(f"{'ok    ' if done.returncode == 0 else 'FAILED'} {time.monotonic() - start:4.0f}s  {len(files):4d} files  {shlex.join(command)}", flush=True)
            if done.returncode != 0:
                print(done.stdout[-5000:], flush=True)
            shutil.rmtree(copy)
    if failed:
        print(f"{failed} of {len(commands)} commands read a file that plan-controls.py doesn't know of, so a pull request could leave out their controls wrongly")
        return 1
    print(f"all {len(commands)} commands pass with only the files that they are said to read")
    return 0


def main() -> int:
    parser = argparse.ArgumentParser()
    modes = parser.add_subparsers(dest="mode", required=True)
    modes.add_parser("plan").add_argument("--base")
    modes.add_parser("prove").add_argument("packages", nargs="*")
    args = parser.parse_args()
    if args.mode == "prove":
        return prove(args.packages)
    plan(args.base)
    return 0


if __name__ == "__main__":
    sys.exit(main())

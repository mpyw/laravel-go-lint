#!/usr/bin/env python3
"""Moves the rows of proof/SITES.md to the lines of a new framework version.

    python3 -I scripts/move-sites.py v0.4.0 v0.5.0

Both versions must be in the module cache (go mod download). It reads their
source, and runs none of it.

The rows must be those of the old version. When the words of any row aren't
in the old source at its line, as after a first run, it stops and writes
nothing.

A row moves only when its file, its function, and the source of its site
match exactly one place in each version. The source holds the site's kind
and format, so these match too. Every other row whose place isn't the same
in both versions is printed for a person to read, and the command fails.
TestEverySiteHasARow in internal/sites then gives the row of each new site.
"""

import pathlib
import re
import subprocess
import sys

ROW = re.compile(r"^\| `([\w/]+\.go):(\d+)` \| \w+ \| `+ ?\"(.*?)\" ?`+ \| (?:Reported|Missed|Out of scope|Internal) \|")
VERB = re.compile(r"%(?:\[\d+\])?[-+# 0]*\d*(?:\.\d+)?[a-zA-Z]")
# The words that the standard library writes, and the call that they come from.
CALLS = {"regexp: Compile(%v): %v": "regexp.MustCompile(", "reflect: call of reflect.Value.Elem on %v Value": ".Elem()"}
DECLARATION = re.compile(r"^(?:func (?:\(\w* ?\*?(\w+)[^)]*\) )?(\w+)|(?:var|const|type) (\w+|\())")
PAIRS = {"(": 1, "{": 1, "[": 1, ")": -1, "}": -1, "]": -1}


def places(source):
    """Maps each place of a file, its declaration and its source, to its lines.

    A place's source is its line, with those after it until its brackets
    close, since a call may give its message on a later line."""
    lines = source.split("\n")
    found, name = {}, ""
    for i, line in enumerate(lines):
        if m := DECLARATION.match(line):
            name = ".".join(g for g in m.groups() if g)
        depth, end = 0, i
        while True:
            depth += sum(PAIRS.get(c, 0) for c in lines[end])
            end += 1
            if depth <= 0 or end == len(lines):
                break
        # A block's body isn't part of the statement that opens it.
        text = [line] if line.endswith("{") else lines[i:end]
        found.setdefault((name, "\n".join(t.strip() for t in text)), []).append(i + 1)
    return found


def holds(words, line, before):
    """Reports whether an old line writes a row's words, a quoted Go string."""
    source = next((text for (_, text), lines in before.items() if line in lines), "")
    if words in CALLS:
        return CALLS[words] in source
    # A long message is several literals joined by +, and a raw one has no escapes.
    source = re.sub(r"""["`]\s*\+\s*["`]""", "", source).replace("\\", "")
    return all(part in source for part in VERB.split(words.replace("\\|", "|").replace("\\", "")))


def moved(line, before, after):
    """Gives the new line of an old one, or None when a person must read it."""
    for place, lines in before.items():
        if line in lines:
            now = after.get(place, [])
            if now == lines:
                return line
            return now[0] if len(lines) == len(now) == 1 else None
    return None


def move(text, read):
    """Moves the rows of SITES.md. read gives a file's source before and after."""
    files, out, left, stale = {}, [], [], []
    for n, row in enumerate(text.split("\n"), 1):
        if m := ROW.match(row):
            path, line = m[1], int(m[2])
            if path not in files:
                files[path] = [places(source) for source in read(path)]
            if not holds(m[3], line, files[path][0]):
                stale.append(f"SITES.md:{n}: {path}:{line} doesn't write its row's words in the old version")
            to = moved(line, *files[path])
            if to is None:
                left.append(f"SITES.md:{n}: {path}:{line} is gone, reworded, or one of several alike")
            else:
                row = row.replace(f"`{path}:{line}`", f"`{path}:{to}`", 1)
        out.append(row)
    if stale:
        raise ValueError("\n".join([*stale, "These aren't the rows of the old version, so nothing is written."]))
    return "\n".join(out), left


def main(versions):
    cache = pathlib.Path(subprocess.check_output(["go", "env", "GOMODCACHE"], text=True).strip())
    roots = [cache / f"go.laravel.com@{version}" for version in versions]
    for root in roots:
        if not root.is_dir():
            sys.exit(f"{root} isn't in the module cache")

    def read(path):
        files = [root / path.removeprefix("laravel/") for root in roots]
        return [f.read_text() if f.exists() else "" for f in files]

    sites = pathlib.Path(__file__).parent.parent / "proof" / "SITES.md"
    try:
        text, left = move(sites.read_text(), read)
    except ValueError as e:
        sys.exit(str(e))
    sites.write_text(text)
    print("\n".join(left))
    sys.exit(bool(left))


if __name__ == "__main__":
    if len(sys.argv) != 3:
        sys.exit(__doc__)
    main(sys.argv[1:])

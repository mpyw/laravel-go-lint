#!/usr/bin/env python3
"""Runs go test -v -race with the given arguments, and tries a package again when it
failed with the data race of go/types that golang/go#81122 is about.

Two packages that are type-checked at once race there, in code of Go alone. It failed
6 of 21 runs of CI. Any other race fails at once, and so does a package that
failed without a race, or that didn't run to its end. A package gets three tries,
each of all its tests. A test that hit the race may have failed for its own reason
too. When that failure doesn't come each time, a later try can hide it."""

import re
import subprocess
import sys

TRIES = 3
KNOWN = {"go/types.(*Checker).isComplete()", "go/types.(*Named).unpack()"}
# go test prints this line after all output of a package.
END_RE = re.compile(r"(ok  |FAIL|\?   )\t(\S+)(?:\s|$)")
RACE_RE = re.compile(r"^WARNING: DATA RACE\n(.*?)^={18}$", re.M | re.S)
ACCESS_RE = re.compile(r"^(?:Previous )?(?:atomic )?(?:read|write) at .*\n  (\S.*)$", re.M | re.I)
# The testing package logs this once for each test that a race failed.
RACED_RE = re.compile(r"^ +testing\.go:\d+: race detected during execution of test$", re.M)
CRASH_RE = re.compile(r"^(?:panic|fatal error): ", re.M)


def failed(output):
    """The output of each package that failed, by its path. It is empty when go test
    didn't get to its last line, a bare FAIL, since a package may be missing then."""
    found, lines = {}, []
    for line in output.splitlines():
        lines.append(line)
        if m := END_RE.match(line):
            if m[1] == "FAIL":
                found[m[2]] = "\n".join(lines) + "\n"
            lines = []
    return found if lines == ["FAIL"] else {}


def only_known_race(output):
    """Whether the package ran to its end, and only the race of go/types failed its tests."""
    races = RACE_RE.findall(output)
    return (
        # A test binary prints a bare FAIL last, but not when it panics or exits early.
        re.search(r"^FAIL\nFAIL\t.*\n\Z", output, re.M)
        and not CRASH_RE.search(output)
        # A parent fails with its subtest and logs no race, so such a race isn't tried again.
        and 0 < len(RACED_RE.findall(output)) == output.count("--- FAIL: ")
        and races
        and len(races) == output.count("WARNING: DATA RACE")
        and all(sorted(ACCESS_RE.findall(race)) == sorted(KNOWN) for race in races)
    )


def go_test(args):
    """Runs go test, prints its output as it comes, and returns the status and the output."""
    lines = []
    with subprocess.Popen(
        ["go", "test", "-v", "-race", *args], stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, errors="replace"
    ) as p:
        for line in p.stdout:
            print(line, end="", flush=True)
            lines.append(line)
    return p.returncode, "".join(lines)


def main(args, run=go_test):
    # A later try doesn't get the flags. Only -p may be lost, since it doesn't change what is tested.
    if flags := [a for a in args if a.startswith("-") and not re.fullmatch(r"-p(=.*)?", a)]:
        print(f"go-test-race.py takes no flag but -p, since a later try would lose it: {' '.join(flags)}")
        return 2
    status, output = run(args)
    if status == 0:
        return 0
    again = failed(output)
    if not again:
        return status
    for package, output in again.items():
        for n in range(2, TRIES + 1):
            if not only_known_race(output):
                print(f"{package} failed, and not only with the race of golang/go#81122")
                return 1
            print(f"::warning::{package} hit the race of golang/go#81122. This is try {n} of {TRIES}", flush=True)
            # -count=1, since only a new run says anything.
            status, output = run(["-count=1", package])
            if status == 0:
                break
            output = failed(output).get(package, "")
        else:
            print(f"{package} failed {TRIES} times")
            return 1
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))

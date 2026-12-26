#!/usr/bin/env python3
"""Tests go-test-race.py on output of go test that CI had."""

import contextlib
import importlib.util
import io
import unittest
from pathlib import Path

spec = importlib.util.spec_from_file_location("race", Path(__file__).with_name("go-test-race.py"))
race = importlib.util.module_from_spec(spec)
spec.loader.exec_module(race)


def report(first="go/types.(*Checker).isComplete()", second="go/types.(*Named).unpack()"):
    return f"""==================
WARNING: DATA RACE
Read at 0x00c0302656b0 by goroutine 3835:
  {first}
      /go/src/go/types/cycles.go:122 +0x98

Previous write at 0x00c0302656b0 by goroutine 3832:
  {second}
      /go/src/go/types/named.go:244 +0x370

Goroutine 3835 (running) created at:
  golang.org/x/sync/errgroup.(*Group).Go()
      /go/errgroup.go:78 +0x11c
==================
"""


def fail(package, output=""):
    return f"=== RUN   TestAnalyzer\n{output}--- FAIL: TestAnalyzer (9.54s)\nFAIL\nFAIL\t{package}\t9.663s\n"


OK = "=== RUN   TestAnalyzer\n--- PASS: TestAnalyzer (1.00s)\nPASS\nok  \tm/ok\t1.1s\n?   \tm/none\t[no test files]\n\tm/bare\t\tcoverage: 0.0% of statements\n"


class Tests(unittest.TestCase):
    def main(self, *runs):
        """Runs main on these results of go test, and returns its status and what it ran."""
        left, ran = list(runs), []

        def run(args):
            ran.append(args)
            return left.pop(0)

        with contextlib.redirect_stdout(io.StringIO()):
            status = race.main(["-p", "2", "m/ok", "m/a"], run)
        self.assertEqual(left, [], "a run was left out")
        return status, ran[1:]

    def test_a_pass_runs_once(self):
        self.assertEqual(self.main((0, OK)), (0, []))

    def test_the_known_race_runs_its_package_again(self):
        for r in (report(), report("go/types.(*Named).unpack()", "go/types.(*Checker).isComplete()"), report() * 2):
            got = self.main((1, OK + fail("m/a", r) + OK + "FAIL\n"), (0, OK))
            self.assertEqual(got, (0, [["-count=1", "m/a"]]))

    def test_each_package_with_the_race_runs_again(self):
        got = self.main((1, fail("m/a", report()) + fail("m/b", report())), (0, OK), (0, OK))
        self.assertEqual(got, (0, [["-count=1", "m/a"], ["-count=1", "m/b"]]))

    def test_it_gives_up_after_three_tries(self):
        bad = (1, fail("m/a", report()))
        self.assertEqual(self.main(bad, bad, bad), (1, [["-count=1", "m/a"]] * 2))

    def test_a_failure_of_its_own_fails(self):
        self.assertEqual(self.main((1, fail("m/a"))), (1, []))
        # Also beside a package with the race, and when only the next try shows it.
        self.assertEqual(self.main((1, fail("m/b") + fail("m/a", report()))), (1, []))
        self.assertEqual(self.main((1, fail("m/a", report())), (1, fail("m/a"))), (1, [["-count=1", "m/a"]]))

    def test_another_race_fails(self):
        ours = "github.com/mpyw/laravel-go-lint/internal/sites.Lines()"
        for r in (report(ours), report(second=ours), report() + report(ours, ours), report("go/types.(*Named).unpack()")):
            self.assertEqual(self.main((1, fail("m/a", r))), (1, []), r)

    def test_a_race_that_is_cut_off_fails(self):
        self.assertEqual(self.main((1, fail("m/a", report() + "WARNING: DATA RACE\nRead at"))), (1, []))

    def test_a_failure_without_a_package_keeps_its_status(self):
        self.assertEqual(self.main((2, "no such flag\n")), (2, []))
        self.assertEqual(self.main((1, "FAIL\tm/a [build failed]\nFAIL\n")), (1, []))


if __name__ == "__main__":
    unittest.main()

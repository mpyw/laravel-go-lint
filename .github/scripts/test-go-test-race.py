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


RACED = "    testing.go:1865: race detected during execution of test\n"
END = "--- FAIL: TestAnalyzer (9.54s)\nFAIL\n"


def fail(package, output="", end=END):
    raced = RACED if "DATA RACE" in output else ""
    return f"=== RUN   TestAnalyzer\n{output}{raced}{end}FAIL\t{package}\t9.663s\n"


def bad(*packages):
    """The result of go test when it got to its end and a package failed."""
    return 1, "".join(packages) + "FAIL\n"


OK = "=== RUN   TestAnalyzer\n--- PASS: TestAnalyzer (1.00s)\nPASS\nok  \tm/ok\t1.1s\n?   \tm/none\t[no test files]\n"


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

    def fails_at_once(self, *packages):
        self.assertEqual(self.main(bad(*packages)), (1, []), packages)

    def test_a_pass_runs_once(self):
        self.assertEqual(self.main((0, OK)), (0, []))

    def test_the_known_race_runs_its_package_again(self):
        for r in (report(), report("go/types.(*Named).unpack()", "go/types.(*Checker).isComplete()"), report() * 2):
            got = self.main(bad(OK, fail("m/a", r), OK), (0, OK))
            self.assertEqual(got, (0, [["-count=1", "m/a"]]))

    def test_each_package_with_the_race_runs_again(self):
        got = self.main(bad(fail("m/a", report()), fail("m/b", report())), (0, OK), (0, OK))
        self.assertEqual(got, (0, [["-count=1", "m/a"], ["-count=1", "m/b"]]))

    def test_it_gives_up_after_three_tries(self):
        a = bad(fail("m/a", report()))
        self.assertEqual(self.main(a, a, a), (1, [["-count=1", "m/a"]] * 2))

    def test_a_failure_of_its_own_fails(self):
        self.fails_at_once(fail("m/a"))
        # Also beside a package with the race, and when only the next try shows it.
        self.fails_at_once(fail("m/b"), fail("m/a", report()))
        got = self.main(bad(fail("m/a", report())), bad(fail("m/a")))
        self.assertEqual(got, (1, [["-count=1", "m/a"]]))

    def test_a_run_that_did_not_end_fails(self):
        a = fail("m/a", report())
        # go was killed while m/b ran, and between the two lines that end m/b.
        for cut in (a, a + "=== RUN   TestB\n", a + "=== RUN   TestB\n--- FAIL: TestB (0.00s)\nFAIL\n"):
            self.assertEqual(self.main((-9, cut)), (-9, []), cut)
            self.assertEqual(self.main(bad(a), (-9, cut)), (1, [["-count=1", "m/a"]]), cut)

    def test_another_race_fails(self):
        ours = "github.com/mpyw/laravel-go-lint/internal/sites.Lines()"
        for r in (report(ours), report(second=ours), report() + report(ours, ours), report("go/types.(*Named).unpack()")):
            self.fails_at_once(fail("m/a", r))

    def test_a_race_before_a_line_with_a_tab_fails(self):
        for line in ("\thave (int)\n", "---\tdiff\n", "ok\tdone\n"):
            self.fails_at_once(fail("m/a", report("m/a.f()", "m/a.g()") + line + report()))

    def test_a_race_that_is_cut_off_fails(self):
        self.fails_at_once(fail("m/a", report() + "WARNING: DATA RACE\nRead at\n"))

    def test_a_package_that_crashed_after_the_race_fails(self):
        ran = "--- FAIL: TestAnalyzer (9.54s)\n=== RUN   TestB\n"
        for crash in (
            "panic: own bug\n\ngoroutine 9 [running]:\n",
            "fatal error: concurrent map writes\n\ngoroutine 9 [running]:\n",
            # The test printed text without a newline before the panic, or left with os.Exit.
            "textpanic: own bug\n\ngoroutine 9 [running]:\n",
            "",
        ):
            self.fails_at_once(fail("m/a", report(), ran + crash))
            # The program that crashed may also be one that a test started.
            if crash.startswith(("panic", "fatal")):
                self.fails_at_once(fail("m/a", report() + crash))

    def test_a_package_without_a_failed_test_fails(self):
        self.fails_at_once(fail("m/a", report(), "FAIL\n"))
        self.fails_at_once("=== RUN   TestA\n" + report() + "FAIL\nFAIL\tm/a\t0.1s\n")

    def test_a_failed_test_without_the_race_fails(self):
        own = "=== RUN   TestB\n    b_test.go:9: own bug\n--- FAIL: TestB (0.00s)\n"
        self.fails_at_once(fail("m/a", own + report()))
        self.fails_at_once(fail("m/a", report(), "--- FAIL: TestAnalyzer (9.54s)\n" + own + "FAIL\n"))
        # Text without a newline can come before the result.
        self.fails_at_once(fail("m/a", "=== RUN   TestB\ntext--- FAIL: TestB (0.00s)\n" + report()))
        # The parent may have failed for its own reason.
        parent = "--- FAIL: TestAnalyzer (9.54s)\n    --- FAIL: TestAnalyzer/sub (9.54s)\nFAIL\n"
        self.fails_at_once(fail("m/a", report(), parent))

    def test_a_failure_without_a_package_keeps_its_status(self):
        self.assertEqual(self.main((2, "no such flag\n")), (2, []))
        self.assertEqual(self.main((1, "FAIL\tm/a [build failed]\nFAIL\n")), (1, []))

    def test_it_takes_no_flag_but_p(self):
        def run(args):
            ran.append(args)
            return 0, OK

        for flags, want in ((["-p", "2"], 0), (["-p=2"], 0), (["-tags=x"], 2), (["-run", "TestA"], 2), (["-parallel=2"], 2)):
            ran, out = [], io.StringIO()
            with contextlib.redirect_stdout(out):
                self.assertEqual(race.main([*flags, "m/a"], run), want, flags)
            self.assertEqual(ran, [] if want else [[*flags, "m/a"]])
            self.assertEqual(flags[0] in out.getvalue(), bool(want))


if __name__ == "__main__":
    unittest.main()

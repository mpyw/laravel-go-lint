#!/usr/bin/env python3
"""Tests of gomutants-survivors.py: which survivors are new, and which run they are new since.

Run: python3 -I scripts/test-gomutants-survivors.py
"""

import contextlib
import importlib.util
import io
import json
import tempfile
import unittest
from pathlib import Path

_spec = importlib.util.spec_from_file_location("gomutants_survivors", Path(__file__).with_name("gomutants-survivors.py"))
g = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(g)


def change(number=1, status="LIVED", *, file="a/a.go", function="(*T).run", line=10, old="<", new="<="):
    kind = "CONDITIONALS_BOUNDARY"
    return {"id": f"{file}:{function}:{kind}#{number}", "type": kind, "status": status, "line": line, "column": 2,
            "original": old, "replacement": new}  # fmt: skip


class Folder(unittest.TestCase):
    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.folder = Path(folder.name)
        self.base, self.out = self.folder / "base.json", self.folder / "survivors.json"

    def report(self, area, *changes):
        path = self.folder / f"gomutants-{area}" / "report.json"
        path.parent.mkdir(exist_ok=True)
        # The file_name of a run of one package lacks the folder.
        path.write_text(json.dumps({"files": [{"file_name": "a.go", "mutations": changes}] if changes else None}))
        return path

    def run_it(self, command, *args):
        out, err = io.StringIO(), io.StringIO()
        with contextlib.redirect_stdout(out), contextlib.redirect_stderr(err):
            code = command(*args)
        return code, out.getvalue(), err.getvalue()

    def compare(self, *areas):
        return self.run_it(g.compare, self.base, self.folder, self.out, list(areas or ["a"]))

    def after(self, *changes):
        """Makes a run with these changes the base."""
        self.report("a", *changes)
        self.compare()
        self.out.rename(self.base)


class CompareTests(Folder):
    def test_the_first_run_says_that_it_has_no_base(self):
        self.report("a", change())
        code, out, _ = self.compare()
        self.assertEqual(code, 0)
        self.assertIn("nothing to compare with", out)
        self.assertEqual(len(json.loads(self.out.read_text())), 1)

    def test_code_that_moves_is_not_new(self):
        self.after(change(1, line=10), change(2, "KILLED", line=20))
        self.report("a", change(1, "KILLED", line=5), change(2, line=40), change(3, "KILLED", line=50))
        self.assertEqual(self.compare()[0], 0)

    def test_each_part_of_the_key_counts(self):
        self.after(change())
        for other in ({"file": "b/a.go"}, {"function": "(*T).stop"}, {"function": ""}, {"old": ">"}, {"new": ">"}):
            self.report("a", change(), change(2, line=77, **other))
            code, out, err = self.compare()
            self.assertEqual(code, 1, other)
            self.assertIn("| 1 of 1 |", out)
            self.assertIn(":77:2</code>", out)
            self.assertIn("1 new survivor(s)", err)

    def test_one_more_of_the_same_change_is_new(self):
        self.after(change(1), change(2, "KILLED", line=20))
        self.report("a", change(1), change(2, line=20))
        code, out, _ = self.compare()
        self.assertEqual(code, 1)
        self.assertIn("| 1 of 2 | <code>a/a.go:10:2, 20:2</code>", out)

    def test_a_line_that_no_test_runs_any_more_is_new(self):
        self.after(change(1, "KILLED"))
        self.report("a", change(1, "NOT COVERED"))
        code, out, _ = self.compare()
        self.assertEqual(code, 1)
        self.assertIn("NOT COVERED", out)

    def test_a_change_that_a_test_notices_now_is_gone(self):
        self.after(change())
        self.report("a", change(1, "KILLED"))
        self.assertEqual(self.compare()[0], 0)
        self.assertEqual(json.loads(self.out.read_text()), [])

    def test_a_new_survivor_is_named_once(self):
        self.after()
        self.report("a", change())
        self.assertEqual(self.compare()[0], 1)
        self.out.rename(self.base)
        self.assertEqual(self.compare()[0], 0)

    def test_the_tests_of_one_area_are_enough(self):
        self.after()
        self.report("a", change(1), change(2, "NOT COVERED", line=20))
        self.report("b", change(1, "KILLED"), change(2, line=20))
        code, out, _ = self.compare("a", "b")
        self.assertEqual(code, 1)
        self.assertIn("a/a.go:20", out)
        self.assertNotIn("a/a.go:10", out)
        self.assertIn("1 LIVED, 0 NOT COVERED", out)

    def test_a_run_without_a_report_leaves_no_survivors(self):
        self.report("a", change())
        code, _, err = self.compare("a", "b-1")
        self.assertEqual(code, 1)
        self.assertIn("No report of b-1.", err)
        self.assertFalse(self.out.exists())

    def test_a_row_holds_code_of_several_lines(self):
        self.after()
        self.report("a", change(old="{\n\ta || b\n}", new="{ _ = 0 }"))
        self.assertIn("<code>{ a &#124;&#124; b }</code> | <code>{ &#95; = 0 }</code>", self.compare()[1])

    def test_a_row_keeps_a_backslash(self):
        self.after()
        self.report("a", change(old=r"`\.`"))
        self.assertIn("<code>&#96;&#92;.&#96;</code>", self.compare()[1])


class CheckTests(Folder):
    def test_it_counts(self):
        code, out, _ = self.run_it(g.check, self.report("a", change(1), change(2, "NOT COVERED"), change(3, "NOT COVERED")))
        self.assertEqual(code, 0)
        self.assertIn("| Killed | Timed out | Lived | Not covered |", out)
        self.assertIn("| 0 | 0 | 1 | 2 | 0 | 0 |", out)

    def test_a_report_without_a_change_passes(self):
        self.assertEqual(self.run_it(g.check, self.report("a"))[0], 0)

    def test_an_infra_error_and_an_unknown_status_fail(self):
        for status in ("INFRA ERROR", "PENDING"):
            code, _, err = self.run_it(g.check, self.report("a", change(1), change(2, status)))
            self.assertEqual(code, 1)
            self.assertIn(status, err)


class BaseTests(unittest.TestCase):
    def artifact(self, run, branch="main", fork=False, expired=False):
        return {"expired": expired, "workflow_run": {
            "id": run, "head_branch": branch, "repository_id": 1, "head_repository_id": 2 if fork else 1}}  # fmt: skip

    def test_the_last_run_on_main_before_this_one(self):
        self.assertEqual(g.base_run([self.artifact(5), self.artifact(7), self.artifact(6)], 9), 7)

    def test_what_is_no_base(self):
        for no in (self.artifact(9), self.artifact(10), self.artifact(7, "topic"), self.artifact(7, fork=True),
                   self.artifact(7, expired=True)):  # fmt: skip
            self.assertIsNone(g.base_run([no], 9))
            self.assertEqual(g.base_run([no, self.artifact(3)], 9), 3)


if __name__ == "__main__":
    unittest.main()

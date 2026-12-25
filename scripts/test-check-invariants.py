#!/usr/bin/env python3
"""Tests of check-invariants.py: each mistake it is for must make it fail.

Each test makes one mistake in the repo's own INVARIANTS.md or controls.sh.

Run: python3 -I scripts/test-check-invariants.py
"""

from __future__ import annotations

import importlib.util
import unittest
from pathlib import Path

_spec = importlib.util.spec_from_file_location("check_invariants", Path(__file__).with_name("check-invariants.py"))
c = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(c)

INVARIANTS = c.INVARIANTS.read_text(encoding="utf-8")
CONTROLS = c.CONTROLS.read_text(encoding="utf-8")

SCRIPT = """\
controls() {
# A comment.
control "one" go.mod \\
    's/a/b/' \\
    go test ./one
control --lean "two" go.mod \\
    's/a/b/; s/c/d/' \\
    sh -c 'go test ./two'
}
"""


class FamilyTests(unittest.TestCase):
    def errors(self, old: str, new: str) -> list[str]:
        self.assertEqual(INVARIANTS.count(old), 1, old)
        return c.check(INVARIANTS.replace(old, new))[1]

    def test_the_repository_passes(self):
        self.assertEqual(c.check(INVARIANTS)[1], [])

    def test_a_heading_without_a_family_letter_fails(self):
        for heading in ("## B Embeds", "## Embeds", "## b. Embeds"):
            errors = self.errors("## B. Embeds", heading)
            self.assertIn(f"B1 is under '{heading}", errors[0])

    def test_a_row_of_another_family_fails(self):
        errors = self.errors("\n| B1 |", "\n| A77 |")
        self.assertEqual(len(errors), 1)
        self.assertIn("A77 is under '## B. Embeds", errors[0])

    def test_a_repeated_id_fails(self):
        self.assertIn("B1 repeats line", self.errors("\n| B2 |", "\n| B1 |")[0])

    def test_a_repeated_id_of_a_missed_report_fails(self):
        errors = self.errors("\n| MR541 |", "\n| MR540 |")
        self.assertEqual(len(errors), 1)
        self.assertIn("MR540 repeats line", errors[0])


class ControlTests(unittest.TestCase):
    def errors(self, old: str, new: str) -> list[str]:
        self.assertEqual(SCRIPT.count(old), 1, old)
        return c.controls(SCRIPT.replace(old, new))[1]

    def test_the_repository_passes(self):
        names, errors = c.controls(CONTROLS)
        self.assertEqual(errors, [])
        self.assertEqual(c.check_controls_table(INVARIANTS, names), [])

    def test_whole_controls_pass(self):
        self.assertEqual(c.controls(SCRIPT), (["one", "two"], []))

    def test_a_control_without_a_part_fails(self):
        for part in (
            'control "one" go.mod \\\n',
            '"one" ',
            "go.mod \\\n    's/a/b/' \\\n    go",
            "    's/a/b/' \\\n",
            "    go test ./one\n",
            " \\\n    go test ./one",
            "    sh -c 'go test ./two'\n",
        ):
            self.assertTrue(self.errors(part, ""), part)

    def test_a_file_that_is_not_there_fails(self):
        self.assertEqual(self.errors('"one" go.mod', '"one" nope.go'), ["line 3: 'one' names no file: nope.go"])

    def test_a_repeated_name_fails(self):
        self.assertIn("line 6: another control is named 'one'", self.errors('"two"', '"one"')[0])

    def test_a_script_without_the_function_fails(self):
        self.assertEqual(self.errors("controls() {", "all() {"), ["no controls function"])


class ControlsTableTests(unittest.TestCase):
    TEXT = "## Controls\n\n| control |\n| --- |\n| one |\n| two |\n"

    def test_the_table_lists_exactly_the_controls(self):
        self.assertEqual(c.check_controls_table(self.TEXT, ["one", "two"]), [])
        self.assertIn("lacks 'three'", c.check_controls_table(self.TEXT, ["one", "two", "three"])[0])
        self.assertIn("lists 'two'", c.check_controls_table(self.TEXT, ["one"])[0])
        self.assertIn("lists 'two'", c.check_controls_table(self.TEXT + "| two |\n", ["one", "two"])[0])


if __name__ == "__main__":
    unittest.main()

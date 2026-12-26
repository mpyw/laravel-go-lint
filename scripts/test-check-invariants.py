#!/usr/bin/env python3
"""Tests of check-invariants.py: each mistake it is for must make it fail.

Each test makes one mistake in the repo's own INVARIANTS.md, or in a small one.

Run: python3 -I scripts/test-check-invariants.py
"""

from __future__ import annotations

import importlib.util
import tempfile
import unittest
from pathlib import Path

_spec = importlib.util.spec_from_file_location("check_invariants", Path(__file__).with_name("check-invariants.py"))
c = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(c)

INVARIANTS = c.INVARIANTS.read_text(encoding="utf-8")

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
    def controls(self, **patches: str) -> tuple[list[str], list[str]]:
        with tempfile.TemporaryDirectory() as folder:
            for file, text in patches.items():
                Path(folder, f"{file}.patch").write_text(text, encoding="utf-8")
            return c.controls(Path(folder))

    def test_the_repository_passes(self):
        names, errors = c.controls(c.CONTROLS)
        self.assertEqual(errors + c.check_cited(INVARIANTS, names), [])

    def test_the_first_line_is_the_name(self):
        self.assertEqual(self.controls(a="one\n\nCheck: x\n", b="two\n"), (["one", "two"], []))

    def test_a_repeated_name_fails(self):
        self.assertEqual(self.controls(a="one\n", b="one\n")[1], ["b.patch: a.patch is named 'one' too"])

    def test_a_folder_without_controls_fails(self):
        self.assertEqual(self.controls()[1], ["no controls"])

    def test_a_cited_control_that_is_not_there_fails(self):
        for text in ('Control "two".', 'Controls "one" and "two".', 'The controls "one", "two", and "one".',
                     'The controls from "one" to "two".', 'The controls from "two" to "one".'):
            self.assertEqual(c.check_cited(f"\n{text}", ["one"]), ["line 2: no control is named 'two'"], text)
            self.assertEqual(c.check_cited(text, ["one", "two"]), [], text)


if __name__ == "__main__":
    unittest.main()

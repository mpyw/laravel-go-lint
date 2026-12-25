#!/usr/bin/env python3
"""Tests of check-full-run.py: which commits it lets a release have.

Run: python3 -I .github/scripts/test-check-full-run.py
"""

from __future__ import annotations

import importlib.util
import unittest
from pathlib import Path

_spec = importlib.util.spec_from_file_location("check_full_run", Path(__file__).with_name("check-full-run.py"))
c = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(c)


def run(event: str, conclusion: str | None) -> dict:
    status = "completed" if conclusion else "in_progress"
    return {"id": 7, "event": event, "status": status, "conclusion": conclusion, "html_url": "https://example.com/7"}


class FullRunTests(unittest.TestCase):
    def test_a_green_full_run_passes(self):
        for event in ("push", "workflow_dispatch"):
            self.assertIsNone(c.problem("abc", [run(event, "success")]))
        self.assertIsNone(c.problem("abc", [run("push", "cancelled"), run("push", "success")]))

    def test_a_pull_request_is_no_full_run(self):
        self.assertIn("gh workflow run ci.yml", c.problem("abc", [run("pull_request", "success")]))
        self.assertIn("gh workflow run ci.yml", c.problem("abc", []))

    def test_a_run_that_is_not_green_fails(self):
        for conclusion in ("cancelled", "failure"):
            error = c.problem("abc", [run("push", conclusion), run("pull_request", "success")])
            self.assertIn(f"ended as {conclusion}", error)
            self.assertIn("gh run rerun 7", error)

    def test_a_run_that_is_not_over_fails(self):
        self.assertIn("still running", c.problem("abc", [run("push", None)]))


if __name__ == "__main__":
    unittest.main()

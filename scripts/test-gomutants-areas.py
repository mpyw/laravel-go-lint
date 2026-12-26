#!/usr/bin/env python3
"""Tests of gomutants-areas.py: which packages a run has, and which code it refuses to miss.

Run: python3 -I scripts/test-gomutants-areas.py
"""

import contextlib
import importlib.util
import io
import unittest
from pathlib import Path
from unittest import mock

_spec = importlib.util.spec_from_file_location("gomutants_areas", Path(__file__).with_name("gomutants-areas.py"))
g = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(g)


def areas(packages, tested_by=None):
    """The areas of a module. Each package has its imports, and those of its tests or None."""

    def run(*args):
        if args[:3] == ("go", "list", "-m"):
            return "m\n"
        return "".join(
            f"m/{p}|fmt {' '.join('m/' + i for i in imports)}|{'' if tests is None else ' '.join(['testing', *('m/' + t for t in tests)])} \n"
            for p, (imports, tests) in packages.items()
        )

    with mock.patch.object(g, "run", run), mock.patch.object(g, "TESTED_BY", tested_by or {}):
        return g.areas()


WEB = {"webform": (["internal/web/input"], []), "internal/web/input": (["internal/shared"], None)}


class AreasTests(unittest.TestCase):
    def test_the_test_of_an_analyzer_covers_what_it_imports(self):
        self.assertEqual(areas({"webform": (["internal/web/input"], []), "internal/web/input": ([], None)}),
                         {"web": {"webform", "internal/web/input"}})  # fmt: skip

    def test_a_package_without_a_test_is_named(self):
        with self.assertRaisesRegex(SystemExit, "area shared reaches internal/shared"):
            areas({**WEB, "internal/shared": ([], None)})

    def test_tested_by_names_the_analyzers_that_cover_it(self):
        found = areas({**WEB, "internal/shared": ([], None)}, {"shared": {"webform"}})
        self.assertEqual(found["shared"], {"internal/shared", "webform"})

    def test_an_analyzer_that_does_not_reach_it_covers_nothing(self):
        packages = {**WEB, "other": ([], []), "internal/shared": ([], None)}
        with self.assertRaisesRegex(SystemExit, "area shared reaches internal/shared"):
            areas(packages, {"shared": {"other"}})

    def test_one_package_that_no_test_of_its_area_reaches_is_named(self):
        with self.assertRaisesRegex(SystemExit, "area web reaches internal/web/new"):
            areas({**WEB, "internal/shared": ([], []), "internal/web/new": ([], None)})

    def test_a_test_of_another_package_of_the_area_covers_it(self):
        packages = {"internal/web/a": ([], ["internal/web/b"]), "internal/web/b": ([], None)}
        self.assertEqual(areas(packages), {"web": set(packages)})

    def test_test_helpers_are_left_out(self):
        self.assertEqual(areas({"internal/program": ([], []), "internal/program/vetted": ([], None)}),
                         {"program": {"internal/program"}})  # fmt: skip


class FlagTests(unittest.TestCase):
    def test_a_mistyped_flag_plans_nothing(self):
        for arguments in (["--bas", "x"], ["--bse", "x"], ["--base"], ["origin/main"]):
            with mock.patch("sys.argv", ["gomutants-areas.py", *arguments]), mock.patch.object(g, "areas") as planned:
                with self.assertRaises(SystemExit), contextlib.redirect_stderr(io.StringIO()):
                    g.main()
                planned.assert_not_called()


if __name__ == "__main__":
    unittest.main()

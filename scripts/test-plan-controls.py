#!/usr/bin/env python3
"""Tests of plan-controls.py: what a command reads, which controls a change
selects, and how they are split.

The first two are tested on a small repository, and on this one. No control runs.

Run: python3 -I scripts/test-plan-controls.py
"""

from __future__ import annotations

import importlib.util
import sys
import tempfile
import unittest
from pathlib import Path

_spec = importlib.util.spec_from_file_location("plan_controls", Path(__file__).with_name("plan-controls.py"))
p = importlib.util.module_from_spec(_spec)
sys.modules["plan_controls"] = p
_spec.loader.exec_module(p)

FILES = {
    "go.mod": "module example.org/lint\n\ngo 1.27.0\n",
    "README.md": "",
    "docs/a.md": "",
    "proof/Main.lean": "",
    "proof/SITES.md": "",
    "rule/rule.go": "package rule\n\nimport _ \"example.org/lint/shared\"\n",
    "rule/rule_test.go": "package rule_test\n\nimport _ \"example.org/lint/rule\"\n\n"
    "var dir, fixture = \"../testdata\", \"example.com/app/orders\"\n",
    "shared/shared.go": "package shared\n",
    "shared/shared_test.go": "package shared\n\n// The path \"docs/a.md\" is in a comment.\n",
    "pages/pages_test.go": "package pages\n\nimport \"path/filepath\"\n\nvar docs, _ = filepath.Glob(\"../docs/*.md\")\n",
    "lists/lists_test.go": "package lists\n\nimport \"os\"\n\nvar entries, _ = os.ReadDir(\"../testdata/orders\")\n",
    "joined/joined_test.go": "package joined\n\nimport \"path/filepath\"\n\nfunc mod(name string) string { return filepath.Join(\"..\", \"testdata\", name) }\n",
    "started/started_test.go": "package started\n\nvar name, file = \"example.com/app/\" + \"orders\", \"../testdata/orders/\" + \"orders.go\"\n",
    "internal/generated/generated.go": "package generated\n",
    "written/written_test.go": "package written\n\nimport _ \"example.org/lint/internal/generated\"\n\n"
    "var path, fixture = \"example.com/app/w0\", \"example.com/app/users\"\n",
    "model/model_test.go": "package model\n\nvar bin = \"LGL_LEAN_MODEL\"\n",
    "tagged/tagged_test.go": "//go:build deep\n\npackage tagged\n\nimport _ \"example.org/lint/shared\"\n",
    "tagged/tagged.go": "package tagged\n",
    "walks/up/up_test.go": "package up\n\nimport \"path/filepath\"\n\nvar _ = filepath.WalkDir(\"..\", nil)\n",
    "walks/top/top_test.go": "package top\n\nimport \"path/filepath\"\n\nvar _ = filepath.WalkDir(\"../..\", nil)\n",
    "walks/above/above_test.go": "package above\n\nimport \"path/filepath\"\n\nvar _ = filepath.WalkDir(\"../../../\", nil)\n",
    "walks/named/named_test.go": "package named\n\nimport \"path/filepath\"\n\nvar _ = filepath.Clean(\"../..\")\n",
    "testdata/go.mod": "module example.com/app\n\ngo 1.27.0\n",
    "testdata/orders/orders.go": "package orders\n\nimport _ \"example.com/app/users\"\n",
    "testdata/orders/orders.go.golden": "",
    "testdata/users/users.go": "package users\n",
    "testdata/oracle/oracle_test.go": "package oracle\n\nimport _ \"example.com/app/users\"\n",
}


def go_test(package: str, *flags: str) -> tuple[str, ...]:
    return ("go", "test", *flags, "-count=1", package)


class ReadsTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        tmp = tempfile.TemporaryDirectory()
        cls.addClassCleanup(tmp.cleanup)
        for name, text in FILES.items():
            file = Path(tmp.name) / name
            file.parent.mkdir(parents=True, exist_ok=True)
            file.write_text(text, encoding="utf-8")
        cls.repo = p.Repo(Path(tmp.name), set(FILES))

    def reads(self, package: str, *flags: str) -> set[str]:
        return self.repo.reads(go_test(package, *flags))

    def test_a_test_reads_what_it_is_built_from_and_the_fixtures_that_it_names(self):
        self.assertEqual(self.reads("./rule"), {
            "rule/rule.go", "rule/rule_test.go", "shared/shared.go", "shared/shared_test.go", "testdata/go.mod",
            "testdata/orders/orders.go", "testdata/orders/orders.go.golden", "testdata/users/users.go",
        })

    def test_a_comment_names_nothing(self):
        self.assertEqual(self.reads("./shared"), {"shared/shared.go", "shared/shared_test.go"})

    def test_code_that_lists_a_folder_reads_all_of_it(self):
        self.assertEqual(self.reads("./pages"), {"pages/pages_test.go", "docs/a.md"})
        self.assertIn("testdata/orders/orders.go.golden", self.reads("./lists"))
        self.assertNotIn("testdata/users/users.go", self.reads("./lists"))

    def test_a_path_of_only_dots_is_the_folder_that_it_leads_to(self):
        self.assertEqual(self.reads("./walks/up"), self.repo.under("walks"))
        self.assertEqual(self.reads("./walks/top"), set(FILES))
        self.assertEqual(self.reads("./walks/above"), set(FILES))
        self.assertEqual(self.reads("./walks/named"), {"walks/named/named_test.go"})

    def test_the_parts_of_a_path_are_joined(self):
        self.assertEqual(self.reads("./joined"), {"joined/joined_test.go", "testdata/go.mod"})

    def test_a_path_that_ends_in_other_code_may_be_any_file_below(self):
        self.assertIn("testdata/orders/orders.go", self.reads("./started"))
        self.assertIn("testdata/users/users.go", self.reads("./started"))

    def test_a_package_of_a_module_that_the_test_writes_is_no_fixture(self):
        self.assertEqual(self.reads("./written"), {"written/written_test.go", "internal/generated/generated.go", "testdata/users/users.go"})

    def test_a_test_of_the_lean_model_reads_the_proofs(self):
        self.assertEqual(self.reads("./model"), {"model/model_test.go", "proof/Main.lean"})

    def test_tags_choose_the_imports(self):
        self.assertNotIn("shared/shared.go", self.reads("./tagged"))
        self.assertIn("shared/shared.go", self.reads("./tagged", "-tags", "deep"))

    def test_a_test_of_testdata_reads_its_own_packages(self):
        command = ("sh", "-c", "cd testdata && go test -count=1 -run TestAll ./oracle")
        self.assertEqual(self.repo.reads(command), {"testdata/oracle/oracle_test.go", "testdata/users/users.go"})

    def test_what_another_command_reads_isnt_known(self):
        for command in (
            ("make", "check"),
            ("go", "vet", "./rule"),
            ("go", "test", "-race", "./rule"),
            ("go", "test", "./rule", "./shared"),
            ("go", "test", "./..."),
            ("go", "test", "./gone"),
            ("sh", "-c", "go test ./rule && make check"),
            ("sh", "-c", "cd testdata && go test ./oracle && make check"),
            ("sh", "-c", "cd testdata && make check"),
        ):
            self.assertIsNone(self.repo.reads(command), command)

    def why(self, control: p.Control, changed: set[str], old: set[p.Control] | None = None) -> str | None:
        return p.affected(self.repo, [control], {control} if old is None else old, changed).get(1)

    def test_a_control_runs_when_the_change_can_affect_it(self):
        c = p.Control("light", False, "a name", "rule/rule.go", "s/a/b/", go_test("./rule"))
        self.assertEqual(self.why(c, {"rule/rule.go"}), "its file changed")
        self.assertEqual(self.why(c, {"testdata/users/users.go"}), "its command reads a file that changed")
        self.assertEqual(self.why(c, set(), old=set()), "its entry is new, or changed")
        self.assertIsNone(self.why(c, {"docs/a.md", "pages/pages_test.go"}))
        for file in p.EVERYTHING:
            self.assertIn("so all run", self.why(c, {file}))
        unknown = p.Control("light", False, "a name", "rule/rule.go", "s/a/b/", ("make", "check"))
        self.assertEqual(self.why(unknown, {"docs/a.md"}), "what its command reads isn't known")
        lean = p.Control("alone", True, "a name", "proof/Gone.lean", "s/a/b/", go_test("./shared"))
        self.assertEqual(self.why(lean, {"proof/Main.lean"}), "its command reads a file that changed")
        self.assertIsNone(self.why(lean, {"proof/SITES.md"}))


class ControlsTests(unittest.TestCase):
    def test_every_command_here_is_known(self):
        """An unknown one runs in every pull request, so teach reads about it."""
        repo = p.Repo(p.ROOT, set(p.git("ls-files", "-z").split("\0")) - {""})
        found = p.controls(p.ROOT / p.CONTROLS)
        self.assertGreater(len(found), 2500)
        for c in found:
            self.assertIn(c.kind, ("alone", "heavy", "light"))
            self.assertIn(c.file, repo.files)
            self.assertIsNotNone(repo.reads(c.command), c.command)

    def test_only_the_entries_are_no_machinery(self):
        script = "a\n\ncontrols() {\ncontrol x\n}\n\ncontrols\n"
        self.assertEqual(p.machinery(script), p.machinery(script.replace("control x", "control y")))
        self.assertNotEqual(p.machinery(script), p.machinery(script.replace("a\n", "b\n")))
        self.assertNotEqual(p.machinery(script), p.machinery(script + "b\n"))


class ShardTests(unittest.TestCase):
    def test_a_control_without_a_time_gets_the_median_of_its_command(self):
        def control(name: str, *command: str) -> p.Control:
            return p.Control("light", False, name, "a.go", "s/a/b/", command)

        found = [control("a", "x"), control("b", "x"), control("c", "x"), control("d", "x"), control("e", "y")]
        self.assertEqual(p.seconds(found, {"a": 1, "b": 3, "c": 50}), [1, 3, 50, 3, 3])
        self.assertEqual(p.seconds(found, {}), [10] * 5)

    def test_the_length_of_a_shard(self):
        self.assertEqual(p.length([]), 0)
        self.assertEqual(p.length([("light", 10)] * 5), 20)
        self.assertEqual(p.length([("alone", 10)] * 5), 50)
        # Heavy ones wait for each other, and light ones run beside them.
        self.assertEqual(p.length([("heavy", 10)] * 3 + [("light", 10)] * 9), 30)
        self.assertEqual(p.length([("alone", 5), ("heavy", 10), ("light", 10)]), 15)

    def test_each_control_is_in_one_shard(self):
        jobs = {n: (["alone", "heavy", "light"][n % 3], n % 40 + 1) for n in range(1, 500)}
        shards = p.pack(jobs)
        self.assertEqual(sorted(n for s in shards for n in s), sorted(jobs))
        lengths = [p.length([jobs[n] for n in s]) for s in shards]
        self.assertLess(max(lengths) - min(lengths), 60)

    def test_there_are_as_few_shards_as_the_target_needs(self):
        light = ("light", 60)
        fits = p.TARGET // 60 * p.SLOTS
        self.assertEqual(p.pack({}), [])
        self.assertEqual(len(p.pack({1: light})), 1)
        self.assertEqual(len(p.pack(dict.fromkeys(range(fits), light))), 1)
        self.assertEqual(len(p.pack(dict.fromkeys(range(fits + 1), light))), 2)
        self.assertEqual(len(p.pack(dict.fromkeys(range(fits * 20), light))), p.MAX_SHARDS)

    def test_the_times_are_read_from_a_log(self):
        log = (
            "2026-12-24T20:47:30.1Z \x1b[2m 1/40  0:16\x1b[0m  \x1b[32mcaught      \x1b[0m  a bug: it's here  \x1b[2m14s\x1b[0m\r\n"
            "2026-12-24T20:47:31.1Z \x1b[2m 2/40  0:20\x1b[0m  \x1b[31mMISSED      \x1b[0m  another: the check passed  \x1b[2m3s\x1b[0m\n"
            "2026-12-24T20:48:31.1Z \x1b[32mcaught      \x1b[0m  a bug: it's here\n"
        )
        self.assertEqual(p.times_in(log), {"a bug: it's here": 14})
        self.assertEqual(p.times_in(log.replace("\x1b", "^[")), {"a bug: it's here": 14})


if __name__ == "__main__":
    unittest.main()

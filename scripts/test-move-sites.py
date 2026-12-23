#!/usr/bin/env python3
"""Tests of move-sites.py: which rows it moves, and which it leaves to a person.

Run: python3 -I scripts/test-move-sites.py
"""

import importlib.util
import unittest
from pathlib import Path

_spec = importlib.util.spec_from_file_location("move_sites", Path(__file__).with_name("move-sites.py"))
m = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(m)

BEFORE = """package db

func open(x int) {
	panic("a")
}

func (q *Query) read() error {
	return fmt.Errorf(
		"b %s",
		q,
	)
}
"""


class MoveTests(unittest.TestCase):
    def move(self, after, *lines, before=BEFORE):
        rows = [f"| `db/a.go:{line}` | panic | `\"{'b %s' if line == 8 else 'a'}\"` | Internal | See `db/a.go:{line}`. |" for line in lines]
        text, left = m.move("\n".join(["# Sites", *rows]), lambda path: [before, after])
        return [int(row.split(":")[1].split("`")[0]) for row in text.split("\n")[1:]], [e.split(": ")[1].split(" ")[0] for e in left]

    def test_a_row_follows_its_site(self):
        self.assertEqual(self.move("// New.\n" + BEFORE, 4, 8), ([5, 9], []))

    def test_only_the_row_s_own_cell_changes(self):
        text, _ = m.move("| `db/a.go:4` | panic | `\"a\"` | Internal | See `db/a.go:4`. |", lambda path: [BEFORE, "\n" + BEFORE])
        self.assertEqual(text, "| `db/a.go:5` | panic | `\"a\"` | Internal | See `db/a.go:4`. |")

    def test_a_changed_signature_keeps_the_function(self):
        self.assertEqual(self.move("\n" + BEFORE.replace("x int", "ctx, x int"), 4), ([5], []))

    def test_reworded_words_are_left(self):
        self.assertEqual(self.move(BEFORE.replace('"a"', '"c"'), 4), ([4], ["db/a.go:4"]))

    def test_words_on_a_later_line_count(self):
        self.assertEqual(self.move(BEFORE.replace('"b %s"', '"c %s"'), 8), ([8], ["db/a.go:8"]))

    def test_another_function_is_left(self):
        self.assertEqual(self.move("\n" + BEFORE.replace("open", "connect"), 4), ([4], ["db/a.go:4"]))
        self.assertEqual(self.move("\n" + BEFORE.replace("*Query", "*DB"), 8), ([8], ["db/a.go:8"]))

    def test_a_second_run_is_refused(self):
        after = "// New.\n" + BEFORE
        text, _ = m.move("| `db/a.go:4` | panic | `\"a\"` | Internal | x |", lambda path: [BEFORE, after])
        with self.assertRaisesRegex(ValueError, "db/a.go:5 doesn't write"):
            m.move(text, lambda path: [BEFORE, after])

    def test_the_words_may_be_joined_escaped_or_the_library_s(self):
        source = 'package db\n\nfunc f() {\n\tpanic("a " +\n\t\t"b|" + x)\n\tpanic(`say "c"`)\n\tregexp.MustCompile(p)\n}\n'
        rows = [(4, r"a b\|%v"), (6, r"say \"c\""), (7, "regexp: Compile(%v): %v")]
        text = "\n".join(f'| `db/a.go:{line}` | panic | `"{words}"` | Internal | x |' for line, words in rows)
        self.assertEqual(m.move(text, lambda path: [source, source]), (text, []))

    def test_a_file_that_is_gone_is_left(self):
        self.assertEqual(self.move("", 4), ([4], ["db/a.go:4"]))

    def test_sites_alike_are_left_unless_none_moved(self):
        twice = BEFORE.replace('\tpanic("a")\n', '\tpanic("a")\n\tpanic("a")\n')
        self.assertEqual(self.move("\n" + twice, 4, 5, before=twice), ([4, 5], ["db/a.go:4", "db/a.go:5"]))
        self.assertEqual(self.move(twice + "// End.\n", 4, 5, before=twice), ([4, 5], []))
        self.assertEqual(self.move(twice, 4), ([4], ["db/a.go:4"]))


if __name__ == "__main__":
    unittest.main()

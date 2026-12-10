#!/usr/bin/env python3
"""Check the links and the shape of docs/*.md, without building the site.

Each docs page becomes a site page beside the README's pages, so a relative
link may name only another docs page (x.md) or a README section
(../README.md#anchor). A link to any other file, such as a fixture, must be a
full GitHub URL. MkDocs' strict build fails on such a link too, but only in the
Pages workflow. This runs in well under a second, with the standard library.

A page of an area that isn't implemented has the coming-soon shape: a title, a
note that links the area's issue, and a short "What it will check" list.

Run: `python3 -I .github/scripts/check-docs-links.py` (test_all.sh, the Pages
workflow and `mise docs-build` run it).
"""

from __future__ import annotations

import importlib.util
import re
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
REPO = HERE.parents[1]
DOCS = REPO / "docs"
REPO_BLOB = "https://github.com/mpyw/laravel-go-lint/blob/main/"


def _load_build():
    """The site builder, for its fence and inline-code handling."""
    spec = importlib.util.spec_from_file_location("build_docs_site", HERE / "build-docs-site.py")
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


_b = _load_build()

# A Markdown link or image target, a reference definition, or an HTML src/href.
LINK_RE = re.compile(r'\]\(\s*<?([^)\s>]+)|^\s{0,3}\[[^\]]+\]:\s*<?(\S+?)>?(?:\s|$)|\b(?:src|href)\s*=\s*"([^"]+)"', re.IGNORECASE)
SCHEME_RE = re.compile(r"[a-z][a-z0-9+.-]*:", re.IGNORECASE)

COMING_SOON_RE = re.compile(
    r"# [^\n]+\n"
    r"\n"
    r"> \[!NOTE\]\n"
    r"> Coming soon\. The plan is in \[mpyw/laravel-go-lint#(\d+)\]\(https://github\.com/mpyw/laravel-go-lint/issues/(\d+)\)\.\n"
    r"\n"
    r"## What it will check\n"
    r"\n"
    r"(?:- [^\n]+\n)+"
    r"\n"
    r"The issue lists every planned check, in order of value\.\n"
)


def link_error(target: str, pages: set[str]) -> str | None:
    """Why a docs page may not link to target, or None when it may."""
    if SCHEME_RE.match(target) or target.startswith("#"):
        return None
    path = target.split("#", 1)[0]
    if path.startswith("./"):
        path = path[2:]
    if path == "../README.md":
        return None
    if "/" not in path and path.endswith(".md"):
        return None if path in pages else f"there is no docs/{path}"
    repo_path = Path("docs", path)
    resolved = (REPO / repo_path).resolve()
    if REPO in resolved.parents:
        hint = f"use {REPO_BLOB}{resolved.relative_to(REPO).as_posix()}"
    else:
        hint = "use a full URL"
    return f"the site serves only docs pages and README sections: {hint}"


def page_errors(name: str, text: str, pages: set[str]) -> list[str]:
    """Every problem with the docs page called name, whose text is text."""
    errors: list[str] = []
    fences = _b.Fences()
    for lineno, line in enumerate(text.splitlines(), start=1):
        if fences.is_code(line, lineno):
            continue

        def scan(part: str) -> str:
            for m in LINK_RE.finditer(part):
                target = next(g for g in m.groups() if g is not None)
                why = link_error(target, pages)
                if why:
                    errors.append(f"docs/{name}:{lineno}: {target}: {why}")
            return part

        _b.apply_outside_code(line, scan)
    if "Coming soon" in text:
        m = COMING_SOON_RE.fullmatch(text)
        if not m:
            errors.append(
                f"docs/{name}: a coming-soon page holds only its title, the note that links its issue, "
                '"## What it will check" with a list, and "The issue lists every planned check, in order of value."'
            )
        elif m.group(1) != m.group(2):
            errors.append(f"docs/{name}: the note names #{m.group(1)} but links issue {m.group(2)}")
    return errors


def main() -> int:
    files = sorted(DOCS.glob("*.md"))
    pages = {f.name for f in files}
    errors = [e for f in files for e in page_errors(f.name, f.read_text(encoding="utf-8"), pages)]
    for e in errors:
        print(e, file=sys.stderr)
    if errors:
        return 1
    print(f"checked the links and shape of {len(files)} docs pages")
    return 0


if __name__ == "__main__":
    sys.exit(main())

#!/usr/bin/env python3
"""Check the links and the shape of docs/*.md, without building the site.

Each docs page becomes a site page beside the README's pages, so none can be in
a subfolder, and a relative link may name only another docs page (x.md) or a
README section (../README.md#anchor). A link to any other file, such as a
fixture, must be a full GitHub URL. MkDocs' strict build fails on such a link
too, but only in the Pages workflow. This runs in well under a second, with the
standard library.

A page of an area that isn't implemented has the coming-soon shape: a title, a
note that links the area's issue, and a short "What it will check" list.

A page of an area with checks has the shape of docs/models.md: a table that
links each analyzer, and under "## What it reports" a heading of each
analyzer's name, with its topics one level down. An analyzer's URL is the
heading of its name.

A page that was split only names the page of each analyzer that it had.

The README's tables of analyzers have a row for each, with one short phrase.

No Markdown file that git tracks has the marker of a merge conflict.

Run: `python3 -I .github/scripts/check-docs-links.py` (test_all.sh, the Pages
workflow and `mise docs-build` run it).
"""

from __future__ import annotations

import importlib.util
import re
import subprocess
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
# A definition's target may be on the line after its label.
LINK_RE = re.compile(
    r"""\]\(\s*<?([^)\s>]+)
    |^[ ]{0,3}\[[^\]]+\]:[ \t]*\n?[ \t]*<?(\S+?)>?(?:\s|$)
    |\b(?:src|href)\s*=\s*(?:"([^"]+)"|'([^']+)'|([^\s"'=<>`]+))""",
    re.IGNORECASE | re.MULTILINE | re.VERBOSE,
)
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

# A page that was split keeps the anchors of its analyzers, which released versions link to.
MOVED_RE = re.compile(
    r"# [^\n]+\n"
    + _b.MOVED_NOTE
    + r"\n\| Analyzer \| Page \|\n\| --- \| --- \|\n"
    r'(?:\| <a id="(\w+)"></a>`\1` \| \[[^\]]+\]\([\w-]+\.md#\1\) \|\n)+'
)

# How the reports are checked is for contributors, and goes in proof/CHECKS.md.
SECTIONS = ["What it reports", "When it stays silent", "What is still planned"]
HEADING_RE = re.compile(r"^(#+) (.+?)[ \t]*$", re.MULTILINE)
ANALYZER_RE = re.compile(r"^\t(\w+)\.Analyzer,$", re.MULTILINE)
URL_RE = re.compile(r'^\tURL:\s+"https://mpyw\.github\.io/laravel-go-lint/latest/([\w-]+)/#([^"]*)"', re.MULTILINE)


def analyzer_names() -> list[str]:
    """The analyzers that analyzers.All lists."""
    return ANALYZER_RE.findall((REPO / "analyzers" / "analyzers.go").read_text(encoding="utf-8"))


def reported(text: str) -> list[str]:
    """The third-level headings under "## What it reports" of a page."""
    names, section = [], ""
    for m in HEADING_RE.finditer(without_fences(text)):
        if len(m.group(1)) == 2:
            section = m.group(2)
        elif len(m.group(1)) == 3 and section == SECTIONS[0]:
            names.append(m.group(2))
    return names


def shape_errors(name: str, text: str, analyzers: list[str]) -> list[str]:
    """Why the page of an area with checks doesn't have the shape of docs/models.md."""
    errors: list[str] = []
    headings = [(len(m.group(1)), m.group(2)) for m in HEADING_RE.finditer(without_fences(text))]
    seconds = [h for level, h in headings if level == 2]
    if seconds != [s for s in SECTIONS if s in seconds] or SECTIONS[0] not in seconds:
        errors.append(f'docs/{name}: its "## " headings are {seconds}, but they may only be, in this order, {SECTIONS}')
    names = reported(text)
    if not names:
        errors.append(f'docs/{name}: "## What it reports" has no heading of an analyzer')
    for n in names:
        if n not in analyzers:
            errors.append(f'docs/{name}: "### {n}" isn\'t an analyzer: put a topic at "#### ", under its analyzer')
        elif f"\n| [`{n}`](#{n}) | " not in text:
            errors.append(f"docs/{name}: the table of analyzers has no row that starts with | [`{n}`](#{n}) |")
    if len(set(names)) != len(names):
        errors.append(f"docs/{name}: an analyzer has two headings: {names}")
    silent = []
    section = above = ""
    for level, h in headings:
        if level == 2:
            section, above = h, ""
        elif level == 3:
            above = h
            if section == SECTIONS[1]:
                silent.append(h)
            elif section != SECTIONS[0]:
                errors.append(f'docs/{name}: "### {h}" is under "## {section}", which has no parts')
        elif level == 4 and not above:
            errors.append(f'docs/{name}: "#### {h}" has no analyzer above it')
    if silent and silent != [f"Silent cases of `{n}`" for n in names]:
        errors.append(
            f'docs/{name}: the headings under "## {SECTIONS[1]}" are {silent}, but there must be none, '
            "or `### Silent cases of ...` for each analyzer, in the order of the reports"
        )
    return errors


def url_errors(docs: Path, analyzers: list[str]) -> list[str]:
    """Each analyzer whose URL isn't the heading of its name on a docs page."""
    errors: list[str] = []
    for n in analyzers:
        m = URL_RE.search((REPO / n / f"{n}.go").read_text(encoding="utf-8"))
        page = docs / f"{m.group(1)}.md" if m else None
        if not m or m.group(2) != n or not page.is_file() or n not in reported(page.read_text(encoding="utf-8")):
            errors.append(f'{n}/{n}.go: the URL must be that of "### {n}" on a docs page, such as …/laravel-go-lint/latest/models/#{n}')
    return errors


# The longest phrase of the README's table of analyzers, in characters as shown.
PHRASE_MAX = 90
README_HEAD = ("| Page | Analyzer | What it finds |", "| --- | --- | --- |")
# The rows of the table that says what the labels mean, whose text internal/readme checks.
README_LEGEND_RE = re.compile(r"\| (?:Label|---|❌|⚠️) \| [^|]+ \|")
README_ROW_RE = re.compile(r"\|[^|]*\| \[`(\w+)`\]\(docs/([\w-]+)\.md#\1\) \| (.+) \|")


def documented(docs: Path) -> list[tuple[str, str]]:
    """Each page of a checked area, with each analyzer that it reports for."""
    return [
        (page.stem, name)
        for page in sorted(docs.glob("*.md"))
        if not COMING_SOON_RE.fullmatch(text := page.read_text(encoding="utf-8")) and not MOVED_RE.fullmatch(text)
        for name in reported(text)
    ]


def readme_errors(text: str, wanted: list[tuple[str, str]]) -> list[str]:
    """What is wrong with the README's tables of analyzers, one for each group of pages.

    They have a row for each analyzer of each page, with one short phrase. The
    details are on the page, so that the tables stay readable. A row of another
    form is an error too, since its length can't be checked.
    """
    m = _b.CHECKS_RE.search(text)
    lines = [line.rstrip() for line in (m[1] if m else "").splitlines() if line.startswith("|")]
    table = [line for line in lines if line not in README_HEAD and not README_LEGEND_RE.fullmatch(line)]
    errors, found = [], []
    for line in table:
        row = README_ROW_RE.fullmatch(line)
        if not row:
            errors.append(f"README.md: a row isn't | area | [`name`](docs/page.md#name) | phrase |: {line}")
            continue
        name, page, phrase = row.groups()
        found.append((page, name))
        shown = re.sub(r"\[([^\]]*)\]\([^)]*\)", r"\1", phrase).replace("`", "")
        if len(shown) > PHRASE_MAX:
            errors.append(
                f"README.md: the phrase of {name} has {len(shown)} characters, over {PHRASE_MAX}: "
                f"put the details in docs/{page}.md"
            )
    return errors + [
        f"README.md: What it checks has no row for {name} of docs/{page}.md"
        for page, name in wanted
        if (page, name) not in found
    ]


def link_error(target: str, pages: set[str]) -> str | None:
    """Why a docs page may not link to target, or None when it may."""
    if SCHEME_RE.match(target) or target.startswith("#"):
        return None
    path = target.split("#", 1)[0]
    # The site builder rewrites this spelling only, not ./../README.md.
    if path == "../README.md":
        return None
    path = path.removeprefix("./")
    if "/" not in path and path.endswith(".md"):
        return None if path in pages else f"there is no docs/{path}"
    repo_path = Path("docs", path)
    resolved = (REPO / repo_path).resolve()
    if resolved == REPO / "README.md":
        return "write it as ../README.md"
    if REPO in resolved.parents:
        hint = f"use {REPO_BLOB}{resolved.relative_to(REPO).as_posix()}"
    else:
        hint = "use a full URL"
    return f"the site serves only docs pages and README sections: {hint}"


def without_code(text: str) -> str:
    """text with its fenced and inline code blanked, each line kept in place."""
    fences = _b.Fences()
    lines = ("" if fences.is_code(line) else _b.CODE_SPAN_RE.sub(" ", line) for line in text.splitlines())
    return "\n".join(lines)


def without_fences(text: str) -> str:
    """text with its fenced code blanked, each line kept in place."""
    fences = _b.Fences()
    return "\n".join("" if fences.is_code(line) else line for line in text.splitlines())


# The longest line of code in a table, with a tab as 4 columns. Code doesn't wrap,
# so a longer line leaves no room for the report beside it.
CODE_MAX = 76


def width_errors(name: str, text: str) -> list[str]:
    """The lines of fenced code in a cell of an HTML table that are too long."""
    errors, cell, fences = [], False, _b.Fences()
    for n, line in enumerate(text.splitlines(), 1):
        if not fences.is_code(line):
            cell = "</td>" not in line and (cell or "<td" in line)
        elif cell and (width := len(line.expandtabs(4))) > CODE_MAX:
            errors.append(f"docs/{name}:{n}: a line of code in a table has {width} columns, over {CODE_MAX}: break it")
    return errors


def page_errors(name: str, text: str, pages: set[str]) -> list[str]:
    """Every problem with the docs page called name, whose text is text."""
    errors: list[str] = []
    prose = without_code(text)
    for m in LINK_RE.finditer(prose):
        target = m.group(m.lastindex)
        why = link_error(target, pages)
        # The groups from the third on are of an HTML src or href.
        if not why and m.lastindex >= 3 and not SCHEME_RE.match(target) and target.split("#", 1)[0].endswith(".md"):
            why = "the site build rewrites only Markdown links: write this one in Markdown, outside HTML"
        if why:
            lineno = prose.count("\n", 0, m.start(m.lastindex)) + 1
            errors.append(f"docs/{name}:{lineno}: {target}: {why}")
    errors += width_errors(name, text)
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


def docs_errors(docs: Path) -> tuple[int, list[str]]:
    """The number of pages under docs, and every problem with them."""
    files = sorted(docs.rglob("*.md"))
    pages = {f.name for f in files if f.parent == docs}
    analyzers = analyzer_names()
    errors: list[str] = []
    for f in files:
        name = f.relative_to(docs).as_posix()
        if "/" in name:
            errors.append(f"docs/{name}: the site serves no page in a subfolder: move it to docs/")
        text = f.read_text(encoding="utf-8")
        errors += page_errors(name, text, pages)
        if "Coming soon" not in text and not MOVED_RE.fullmatch(text):
            errors += shape_errors(name, text, analyzers)
    return len(files), errors


def marker_errors(name: str, text: str) -> list[str]:
    """Every marker of a merge conflict in a file."""
    return [
        f"{name}:{number}: a merge conflict isn't resolved"
        for number, line in enumerate(text.splitlines(), 1)
        if re.match(r"(<{7}|>{7}|\|{7}) ", line)
    ]


def tracked_markdown() -> list[str]:
    out = subprocess.run(["git", "ls-files", "*.md"], cwd=REPO, check=True, capture_output=True, text=True)
    return out.stdout.splitlines()


def main() -> int:
    count, errors = docs_errors(DOCS)
    errors += url_errors(DOCS, analyzer_names())
    errors += readme_errors((REPO / "README.md").read_text(encoding="utf-8"), documented(DOCS))
    for name in tracked_markdown():
        errors += marker_errors(name, (REPO / name).read_text(encoding="utf-8"))
    for e in errors:
        print(e, file=sys.stderr)
    if errors:
        return 1
    print(f"checked the links and shape of {count} docs pages")
    return 0


if __name__ == "__main__":
    sys.exit(main())

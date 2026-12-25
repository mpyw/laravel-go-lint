#!/usr/bin/env python3
"""Refuse to release a commit that CI hasn't tested with every control.

A pull request runs only the controls that it can affect, so its green run isn't
enough. A push to main and a run by hand of ci.yml run every control. This
passes when one of those is green on the checked-out commit, and else says what
to do.

Run: python3 -I .github/scripts/check-full-run.py, with GH_TOKEN set
Its tests are in .github/scripts/test-check-full-run.py.
"""

from __future__ import annotations

import json
import subprocess
import sys


def problem(sha: str, runs: list[dict]) -> str | None:
    """Why a commit can't be released, given its runs of ci.yml, newest first."""
    full = [r for r in runs if r["event"] in ("push", "workflow_dispatch")]
    if any(r["conclusion"] == "success" for r in full):
        return None
    refusal = f"CI has no green run with every control on {sha}, so this commit can't be released."
    if not full:
        start = "If it is the newest commit of main, start one: gh workflow run ci.yml --ref main"
        return f"{refusal} {start}. If not, release the newest one."
    run = full[0]
    if run["status"] != "completed":
        return f"{refusal} One is still running: {run['html_url']}. Wait for it, then release again."
    again = f"To run it again: gh run rerun {run['id']}"
    return f"{refusal} The last one ended as {run['conclusion']}: {run['html_url']}. {again}"


def main() -> int:
    def out(*command: str) -> str:
        return subprocess.run(command, check=True, stdout=subprocess.PIPE, text=True).stdout.strip()

    sha = out("git", "rev-parse", "HEAD")
    runs = json.loads(out("gh", "api", f"repos/{{owner}}/{{repo}}/actions/workflows/ci.yml/runs?head_sha={sha}&per_page=100"))
    if error := problem(sha, runs["workflow_runs"]):
        print(f"::error::{error}")
        return 1
    print(f"CI is green with every control on {sha}")
    return 0


if __name__ == "__main__":
    sys.exit(main())

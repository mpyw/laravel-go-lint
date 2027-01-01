---
name: follow-upstream
description: "Bring laravel-go-lint's main up to a newer commit or release of laravel/go-framework, or find out what changed there and what it breaks here. Read before changing the go.laravel.com version in go.mod, and when asked to track or check upstream."
---

# Following upstream

`main` follows the framework's `0.x` before it is released. [The branches](../../../AGENTS.md#the-branches) in AGENTS.md says which branch takes what. This skill covers how to find what a newer commit breaks, and how to take it.

## Find what changed

Reading the diff alone misses things. Do all four:

1. **Read.** Clone `laravel/go-framework`, and read the whole `git log` and `git diff` from the commit that `go.mod` names to the new one. Tests can be skimmed.
2. **Build.** In a copy of this repository outside the worktree, point `go.laravel.com` at the clone with a `replace` in both modules, then run `go mod tidy` and `go vet ./...` in `testdata`. It lists the fixtures that no longer build. It stops at ten errors a package.
3. **Compare.** In the same copy, run the tests of the packages that import `internal/framework`, in the sandbox, in two or three groups at once. They hold our tables to the framework's source. A table that loses an entry is a lost report.
4. **Look at what is open.** Read the state of our own issues there, the pull requests that are open, and the "To watch" list of our tracking issue. An issue that is closed as completed isn't proof of a fix: look for the commit.

## Sort it

Put each finding in the tracking issue, with the upstream pull request in backticks:

| Group | What it holds | When |
| --- | --- | --- |
| Reports that would be wrong | The framework now does the right thing, or the compiler refuses the code | With the version |
| Code that no longer builds | Fixtures, oracle cases, and the examples in `docs/` | With the version |
| Tables to make again | What the comparison found | With the version |
| New checks to look at | New panics, and calls that used to work | Later, one at a time |
| To watch | Open pull requests that touch a check | Not now |

- When the framework takes over a check, ask which other calls still need it. `queue.Dispatch` takes a `queue.Job` now, and `queue.Bulk` still takes `any`.
- A rule that one analyzer drops may be a premise of another. `model.Update` changed `modelwrite`, and the check of loops over `Chunk` too. Search for the function's name in every analyzer.

## Take it

One pull request for the batch.

1. Require the new version in `go.mod` and `testdata/go.mod`, with no `replace`, and run `go mod tidy` in both. Change `mirrored` in `internal/release`, and the version in the README's Overview.
2. Change the checks, then their fixtures and docs, as [mirror-framework-rule](../mirror-framework-rule/SKILL.md) says.
3. Run `python3 -I scripts/move-sites.py <old> <new>` once, on the rows of the old version. It moves the rows of `proof/SITES.md` whose site only moved, and prints those that a person must read. Then run `TestEverySiteHasARow` in the sandbox, which gives the row of each new site. Read each site before you classify it.
4. Update the other places that cite the framework by file and line in what you touch, such as `proof/INVARIANTS.md`, the Lean files, and comments. No command does this.
5. Check that every patch in `mutants` applies, also after the last edit of the README or a docs page.
6. Build the site when the README or the docs changed: `mise docs-build`.

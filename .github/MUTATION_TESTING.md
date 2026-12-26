# Mutation testing

Two tools put bugs into the code and see whether a test notices.

| | [mutpatch](https://github.com/mpyw/mutpatch) | [gomutants](https://github.com/gomutants/gomutants) |
| --- | --- | --- |
| Bugs | Written by hand, one patch each in `mutants/` | Made by the tool, such as `<` for `<=` |
| Says | The checks still catch the bugs that matter | Where a test may be missing |
| In a pull request | Every bug. **One that is not caught fails** | The changed lines. Survivors are notes on the diff |
| All code | On each push | Each week, or when somebody starts the workflow |

## Which bugs get a patch

**No patch makes a change that gomutants makes too.** There are thousands of patches. Each one must be made again when its code changes, so a patch must be worth that. Our other repositories have few patches, and keep them all.

| The bug | Its place |
| --- | --- |
| gomutants makes it, or one with the same effect | No patch. Delete one that exists |
| Its test is one that gomutants does not run, as below | A patch |
| gomutants can't make it: another function, value, or text, or a change in several places | A patch, when the rule behind it matters |
| It is in a fixture, a test, a docs page, or the Lean proofs | A patch |

> [!WARNING]
> This has a price. In a pull request, gomutants looks at the changed lines only, and it never fails. So a pull request that makes a test or a fixture weaker can pass. The next run of all code shows the survivor.

## A bug that gomutants shows

1. Read the change. If nothing can see it, leave it.
2. If a test should notice, add that test.

## What gomutants runs

Each area of the framework is a run of its own: `internal/<area>`, with the analyzers that import it. Only the tests of these packages run. A large area has several runs when all code is tested. `scripts/gomutants-areas.py` prints them.

| Not run | Why |
| --- | --- |
| `analyzers`, `internal/readme`, `internal/correct`, `internal/oddcode`, `internal/sites` | They test everything at once, and take minutes and gigabytes. `--integration` would run them for each survivor |
| The tests of another area | The same. So a survivor in a shared package, such as `internal/queue/jobtype`, may be caught there |
| The tests behind a build tag, and the oracle in `testdata` | gomutants runs neither |

No result is kept between runs. gomutants doesn't see that a file in `testdata` changed, so a kept result could be wrong.

## Run gomutants

It runs the framework's code, so block the network. Download the tool and the modules first.

```sh
go install github.com/gomutants/gomutants@v0.8.0
sandbox-exec -f scripts/nonet.sb env GOPROXY=off gomutants --cache=off --timeout-min 20s \
  --changed-since origin/main --coverpkg ./internal/schedule/...,./schedule \
  ./internal/schedule/... ./schedule
```

`python3 -I scripts/gomutants-areas.py` prints the packages of each area. Without `--timeout-min`, a busy machine stops tests that are only slow.

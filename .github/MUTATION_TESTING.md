# Mutation testing

Two tools put bugs into the code and see whether a test notices.

| | [mutpatch](https://github.com/mpyw/mutpatch) | [gomutants](https://github.com/gomutants/gomutants) |
| --- | --- | --- |
| Bugs | Written by hand, one patch each in `mutants/` | Made by the tool, such as `<` for `<=` |
| Says | The checks still catch the bugs that matter | Where a test may be missing |
| Runs | In each pull request, those that the change can affect, and on `main` all | On `main` on Sundays at 03:00 in Japan, or when somebody starts the workflow |
| Fails | For a bug that is not caught | For a new survivor |

## Which bugs get a patch

**The rule for new patches: no patch makes a change that gomutants makes too.** There are thousands of patches. Each one must be made again when its code changes, so a patch must be worth that. Our other repositories have few patches, and keep them all.

| The bug | Its place |
| --- | --- |
| gomutants makes it, or one with the same effect | No patch |
| Its test is one that gomutants does not run, as below | A patch |
| gomutants can't make it: another function, value, or text, or a change in several places | A patch, when the rule behind it matters |
| It is in a fixture, a test, a docs page, or the Lean proofs | A patch |

> [!WARNING]
> This has a price. gomutants doesn't run in a pull request, where it took longer than all of CI. So code without a test, or a test that got weaker, may not be seen until the weekly run. To see it before, run gomutants on your changed lines, as below.

## A bug that gomutants shows

1. Read the change. If nothing can see it, leave it.
2. If a test should notice, add that test.

## The weekly run compares

A run of all code compares its survivors with those of the last complete run on `main`. Its last job names the new ones in its summary, and fails when there is one. A survivor is a change that `LIVED`, or that is `NOT COVERED`, since no test runs its line.

| Question | Answer |
| --- | --- |
| How do I accept a new survivor? | Do nothing. The next run compares with this one, even when this one is red. **So each new survivor is named once.** Look at it then |
| Which run is complete? | One in which every area has a report without an `INFRA ERROR`. Another is never compared with. Run its failed jobs again |
| Which survivors are the same? | Those with the same file, function, type, old text, and new text. How many there are counts, and the line doesn't |
| What else is named as new? | The survivors of new code, of a function or a file with a new name, and of a new version of gomutants |
| What does it miss? | One more survivor, when an equal one in the same function is gone |
| Can I compare a branch before its merge? | Yes: `gh workflow run gomutants.yml --ref <branch>`. It runs all code. No later run is compared with it |

## What gomutants runs

Each area of the framework is a run of its own: `internal/<area>`, with the analyzers that import it. Only the tests of these packages run. A large area has several runs when all code is tested. `scripts/gomutants-areas.py` prints them. It fails for a package that no test of its area reaches, and says what to do.

| Not run | Why |
| --- | --- |
| `analyzers`, `internal/readme`, `internal/correct`, `internal/oddcode`, `internal/sites` | They test everything at once, and take minutes and gigabytes. `--integration` would run them for each survivor |
| The tests of another area | The same. So a survivor in a shared package, such as `internal/queue/jobtype`, may be caught there |
| No change is made in `plugin`, `cmd`, and the packages that only tests use, such as `internal/want` and `internal/framework` | No user gets them, but for the first two, which hold no check. A bug there needs a patch |
| The tests behind a build tag, and the oracle in `testdata` | gomutants runs neither |

No result is kept between runs. gomutants doesn't see that a file in `testdata` changed, so a kept result could be wrong.

## Run gomutants

It runs the framework's code, so block the network. Download the tool and the modules first.

```sh
go install github.com/gomutants/gomutants@v0.8.0
sandbox-exec -f scripts/nonet.sb env GOPROXY=off gomutants -w 3 --cache=off --timeout-min 20s \
  --changed-since origin/main --coverpkg ./internal/schedule/...,./schedule \
  ./internal/schedule/... ./schedule
```

`python3 -I scripts/gomutants-areas.py` prints the packages of each area. Without `--timeout-min`, a busy machine stops tests that are only slow.

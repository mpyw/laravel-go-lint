# Repository instructions

laravel-go-lint holds Go analyzers that report, before a program runs, the mistakes that Laravel for Go (`go.laravel.com`) panics on. Today they cover `go.laravel.com/model`: the names and tags it checks with reflection. A report must be a panic the framework raises, in the framework's words. When the analyzers can't be sure, they stay silent: a false report costs more than a missed one.

The code is grouped by area of the framework. Each area has its own folder at each level, next to the folders that every area shares.

| Path | Holds |
| --- | --- |
| `modelrelation`, `modelcolumn`, `modeltag` | The model area's analyzers. Users import these paths, so they stay at the top level |
| `analyzers` | `All`, the list of every analyzer, which `cmd/laravelgolint` and `plugin` use |
| `internal/model/schema` | A model's schema read from its Go type, mirroring the framework's reflection |
| `internal/model/calls` | Which argument of each `model` function and `Builder` method is a name, and what it names |
| `internal/model/check` | The checks of calls, shared by `modelrelation` and `modelcolumn` |
| `internal/model/tables` | An analyzer that finds, across packages, the tables that models' `TableName` methods return and the columns their `RouteKeyName` methods return |
| `internal/suggest` | The "did you mean" suggestion of a near name, for any area |
| `internal/framework` | Loads the framework's source, without running it, for the tests that compare the tables in `internal/model/calls`, `internal/model/schema`, and `internal/model/check` with the framework |
| `internal/leanmodel` | Runs the Lean model for the differential tests |
| `internal/readme` | Checks that each report the README shows is the analyzers' output |
| `testdata/model` | The model area's fixtures, in the `example.com/app` module |
| `testdata/oracle` | Runs every test case of every area against the framework |
| `proof/LaravelGoLint/Core` | Lean: what a report means and the name suggestion, for every area |
| `proof/LaravelGoLint/Model` | Lean: proofs that the model area's checks are sound and complete, over a model of them |
| `proof/INVARIANTS.md` | Every invariant the analyzers rely on, by area and family, with how each is checked |

When the framework changes a rule, change the mirror in `internal/model/schema` or `internal/model/calls`, then add a case with a `// want` comment. The want holds the framework's whole message, quoted for regexp. The oracle fails when a want matches only a part of it.

The oracle and the analyzer tests run the framework's code. Run them only where running it is allowed.

Run `go test ./...` for Go changes and `./test_all.sh` before claiming the full gate passes. Keep the README and the analyzers' behavior in sync: each report the README shows is the output of `laravelgolint`.

## Adding an area

An area is one part of the framework, such as `go.laravel.com/route`. The tracking issue is #1. For an area named `route`, add these:

| What | Where |
| --- | --- |
| Analyzers | A top-level package for each, named for the area, such as `routename` |
| The list | Append the analyzers to `All` in `analyzers/analyzers.go`, after the last area's. Then update the names in `analyzers/analyzers_test.go` |
| Internals | `internal/route/...`. Put code that a second area could use in a shared package at `internal/`, as `internal/suggest` is |
| Fixtures | `testdata/route/...`, imported as `example.com/app/route/...` |
| Oracle | `testdata/oracle/route_test.go`, which declares a `routeArea` of the area's cases. Add it to `areas` in `testdata/oracle/oracle_test.go` |
| Lean | `proof/LaravelGoLint/Route/`, imported from `proof/LaravelGoLint.lean`. It may import `Core/`, and `Core/` must not import it. Then rerun `./theorems.sh` into `proof/Axioms.lean`, below its header |
| Invariants | A family in `proof/INVARIANTS.md` after the model area's, with a letter of its own. `scripts/check-invariants.py` finds the family by its heading and checks the Counts table |

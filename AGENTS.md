# Repository instructions

laravel-go-lint holds Go analyzers that report, before a program runs, the mistakes that Laravel for Go (`go.laravel.com`) panics on. Today they cover `go.laravel.com/model`: the names and tags it checks with reflection. A report must be a panic the framework raises, in the framework's words. When the analyzers can't be sure, they stay silent: a false report costs more than a missed one.

| Path | Holds |
| --- | --- |
| `internal/schema` | A model's schema read from its Go type, mirroring the framework's reflection |
| `internal/calls` | Which argument of each `model` function and `Builder` method is a name, and what it names |
| `internal/check` | The checks of calls, shared by `modelrelation` and `modelcolumn` |
| `internal/framework` | Loads the framework's source, without running it, for the tests that compare the tables in `internal/calls`, `internal/schema`, and `internal/check` with the framework |
| `modeltag` | The checks of struct tags |
| `testdata/oracle` | Runs every test case against the framework |
| `proof` | Lean proofs that the checks are sound and complete, over a model of them |

When the framework changes a rule, change the mirror in `internal/schema` or `internal/calls`, then add a case with a `// want` comment. The want holds the framework's whole message, quoted for regexp. The oracle fails when a want matches only a part of it.

The oracle and the analyzer tests run the framework's code. Run them only where running it is allowed.

Run `go test ./...` for Go changes and `./test_all.sh` before claiming the full gate passes. Keep the README and the analyzers' behavior in sync: each report the README shows is the output of `laravelgolint`.

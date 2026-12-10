# Models

The `go.laravel.com/model` package is checked today, by three analyzers.

| Analyzer | Reports |
| --- | --- |
| [`modelrelation`](../README.md#modelrelation) | Relationship names and paths, and the kinds and model types that calls pass |
| [`modelcolumn`](../README.md#modelcolumn) | Column names that calls pass, and types passed as models that aren't models |
| [`modeltag`](../README.md#modeltag) | `model` and `db` struct tags the framework can't read |

- [Overview](../README.md#overview) shows a program and the reports on it.
- [Analyzers](../README.md#analyzers) gives each report with the code that causes it.
- [When it stays silent](../README.md#when-it-stays-silent) lists the code the analyzers don't check.
- [How it is checked](../README.md#how-it-is-checked) says what keeps the reports correct.

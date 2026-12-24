<div align="center">
  <img src=".github/assets/icon.png" alt="" width="128" height="128">
  <h1>laravel-go-lint</h1>

  [![CI](https://github.com/mpyw/laravel-go-lint/actions/workflows/ci.yml/badge.svg)](https://github.com/mpyw/laravel-go-lint/actions/workflows/ci.yml)
  [![Codecov](https://codecov.io/gh/mpyw/laravel-go-lint/graph/badge.svg)](https://codecov.io/gh/mpyw/laravel-go-lint)
  [![Go Reference](https://pkg.go.dev/badge/github.com/mpyw/laravel-go-lint.svg)](https://pkg.go.dev/github.com/mpyw/laravel-go-lint)
  [![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

  <!-- site:skip -->
  <p><a href="https://mpyw.github.io/laravel-go-lint/">Documentation</a>, with a page for each area of Laravel Go</p>
  <!-- /site:skip -->
</div>

Go analyzers for [Laravel Go](https://go.laravel.com) that find, before the program runs, the mistakes the framework would panic on at run time, return an error for, or silently ignore. They check the framework area by area: models, factories, scheduling, database queries, and part of routing, web requests, queues, background work, authentication, validation and the application context today, with the other areas planned. [What it checks](#what-it-checks) lists every area, with a page for each.

## Overview

> [!IMPORTANT]
> The analyzers mirror `go.laravel.com` `v0.5.0`: its rules, and its panic messages word for word. Another version may check other things, or say them in other words. [Versions](#versions) says which release to use.

For example, `model` takes relationship and column names as strings, and reads `model` and `db` struct tags with reflection. A wrong name compiles. The framework panics the first time the code runs.

```go
package app

import "go.laravel.com/model"

type Post struct {
	ID       int64
	UserID   int64
	Title    string
	User     *User     `model:"belongs_to"`
	Comments []Comment `model:"has_many"`
}

type Comment struct {
	ID     int64
	PostID int64
	Body   string
	User   *User `model:"belongs_to"`
}

type User struct {
	ID   int64
	Name string
}

func Feed() *model.Builder[Post] {
	return model.Query[Post]().
		With("coments.user").
		Where("titel", "=", "Hello")
}
```

```console
$ laravelgolint ./...
app/app.go:27:8: Post has no relationship "coments": its relationships are user, comments (did you mean "comments"?)
app/app.go:28:9: Post has no column "titel": its columns are id, user_id, title (did you mean "title"?)
app/app.go:17:15: the user relationship reads Comment's user_id column, but Comment has no field for it
```

Each message is the framework's own panic message, without its `model: ` prefix, so it reads the same as the panic would. A close name is suggested, and `-fix` puts it in.

## What it checks

Each area of Laravel Go has a page. The page of a checked area gives every report the analyzers make, and the code they leave alone. These areas are checked today:

| Area | Analyzers | Reports |
| --- | --- | --- |
| [Models](docs/models.md) | [`modelrelation`](docs/models.md#modelrelation), [`modelcolumn`](docs/models.md#modelcolumn), [`modeltag`](docs/models.md#modeltag) | The relationship and column names that `go.laravel.com/model` checks only at run time, and the struct tags that declare them |
| [Factories](docs/factories.md) | [`modelrelation`](docs/factories.md#modelrelation), [`modelcolumn`](docs/factories.md#modelcolumn) | The relationship methods of `go.laravel.com/factory`, and the parents that `For` and `Recycle` are given |
| [Scheduling](docs/scheduling.md) | [`schedule`](docs/scheduling.md#schedule) | The `go.laravel.com/schedule` tasks that `Schedule.Check` rejects: cron expressions, times of day, and numeric frequencies the scheduler can't parse, command lines it can't split, and options the task's kind doesn't take. Also the [`laravel.Tick` literals](docs/scheduling.md#ticks) that `laravel.New` rejects, and the [`go.laravel.com/task` calls](docs/scheduling.md#concurrent-tasks) that panic for a limit below 1 or no functions |
| [Validation](docs/validation.md) | [`validationform`](docs/validation.md#validationform), [`validationrule`](docs/validation.md#validationrule) | From `validationform`, a `validation.Sometimes` in a form that isn't a struct field's type, such as `[]validation.Sometimes[string]`, a form's `Rules` method that validation can't call, such as `Rules() []validation.Rule`, and a JSON name in a form that two fields have, or that has a dot, such as `address.city`. From `validationrule`, the patterns of `go.laravel.com/validation/rule`'s `Regex` and `NotRegex` that don't compile, or that no text matches, such as `/^[a-z]+$/`, a value that `rule.After` and the like refuse, such as `"2026-01-01"`, a layout of `rule.DateFormat` without a date or a time, such as `Y-m-d`, a field pointer given to `rule.Field`, or to a rule such as `rule.Same`, that isn't of a field that input can name, a `rule.Each` on a field that isn't a slice, an array, or a map with string keys, a database rule, such as `rule.Exists` or `model.Unique`, on a list, a map, or a struct, which it fails without a query, a `rule.Distinct` outside `rule.Each`, which never fails, an upload rule, such as `rule.Image`, on a list, which it always fails, a date rule on a field that it can't read or compare, such as `rule.Date` on a `time.Time`, which it always fails too, and a size rule, such as `rule.Max` or `rule.GT`, on a field without a size, such as a `bool`, or on a number and a text, which it also always fails |
| [Routes](docs/routes.md) | [`routetable`](docs/routes.md#routetable), [`builderresult`](docs/routes.md#builderresult), [`routeurl`](docs/routes.md#routeurl) | The paths of `go.laravel.com/routing` routes that the router can't read, which stop the application from booting, such as `/users/user-{id}`, and [two routes that can't stand together](docs/routes.md#two-routes-that-cant-stand-together), such as `/users/{user}` and `/users/{id}`, and [constraints](docs/routes.md#constraints-that-stop-the-boot) that stop the boot too: a `Where` on a parameter that the route is certain to lack, such as `{user}`, and a pattern of `routing.Matches` that doesn't compile. Also, from [`builderresult`](docs/routes.md#builderresult), the calls that do nothing because the changed copy they return is dropped, such as `route.Middleware(auth.Authenticate{})` as a statement of its own. From [`routeurl`](docs/routes.md#routeurl), the parameters of `urls.Route`, `web.RedirectRoute`, and signed URLs that aren't names and values in pairs, such as `urls.Route(r, "posts.show", "post", 1, "tab")`, and calls that leave out [a parameter that the route needs](docs/routes.md#parameters-that-a-route-needs) |
| [Web requests and responses](docs/web.md) | [`webform`](docs/web.md#webform), [`inertiapage`](docs/web.md#inertiapage) | From `webform`, the forms that a `web.Request` panics on: a field that input can't bind to, such as a `func()`, or whose `transform` tag is wrong, an `Authorize` method that it would ignore, such as `Authorize() error`, one of a struct inside the form, one of an embedded type that it can't run, or one of an embedded pointer that is nil, and a destination that isn't a pointer to a form, such as `r.BindInto(form)`. From [`inertiapage`](docs/web.md#inertiapage), the Inertia pages that fail each time they render: for a prop function that Laravel doesn't call, such as a `func(*web.Request) (Stats, error)`, for a prop called `head`, or for a title template without exactly one `%s`. The page lists the checks still planned |
| [Queues and workflows](docs/queues.md) | [`queuejob`](docs/queues.md#queuejob), [`workflow`](docs/queues.md#workflow) | From `queuejob`, the jobs that `go.laravel.com/queue` is given and can't run, such as `queue.Dispatch(r, jobs.SendMail{})` when `Handle` has a pointer receiver, which fail each time they are dispatched, and [optional methods](docs/queues.md#a-method-that-the-queue-never-calls), such as `JobOptions`, that the queue never calls on a value for the same reason. From `workflow`, the workflows that `go.laravel.com/workflow` can't run, such as `workflows.Checkout{}` in `laravel.Options.Workflows` when `Handle` has a pointer receiver, which stops the boot, and the optional methods, such as `WorkflowOptions`, that it never calls. The page lists the checks still planned |
| [Application, config and console](docs/app.md) | [`backgroundctx`](docs/app.md#backgroundctx) | Background work, such as that of `r.Background`, that runs a query or an HTTP request with `r` instead of the `ctx` that it is given, which fails once the response is sent. The page lists the checks still planned |
| [Authentication and authorization](docs/auth.md) | [`modelcolumn`](docs/auth.md#modelcolumn), [`authuser`](docs/auth.md#authuser) | The `Username` of a `go.laravel.com/auth` `ModelUsers`, when it names a column that the user model lacks. From [`authuser`](docs/auth.md#authuser), a read of the logged-in user as a type that no guard can log in, such as `r.User[models.User]()` when the auth methods of `User` have pointer receivers, or `auth.Authorize` with an ability of a team, which panics each time. The page lists the checks still planned |
| [Database](docs/database.md) | [`dbquery`](docs/database.md#dbquery), [`dbmigrate`](docs/database.md#dbmigrate), [`dbtransaction`](docs/database.md#dbtransaction) | From `dbquery`, what the query builder of `go.laravel.com/db` refuses, also in a `go.laravel.com/model` query: operators such as `in` and `==`, values that can't be a list, such as an `int64` given to `WhereIn` or `db.In`, and values that can't be an embedding, such as a `[]float64` given to `OrderByVectorDistance`. Also destinations that rows can't be scanned into, such as a slice given to `GetInto` without its `&`, and updates and deletes of a `db.Table` query that can't take them, such as one with an order or a limit. From `dbmigrate`, the column defaults that a migration's `Default` refuses, such as a `time.Duration`, the [calls of a blueprint](docs/database.md#calls-that-a-blueprint-refuses) that fail on every database, such as an `Enum` without values, a file of `database/migrations` that isn't in `All`, which [`migrate` skips](docs/database.md#migration-files-that-arent-in-all), and an entry of `All` without a name or a function, or with another's name. From `dbtransaction`, which is [txbypass](https://github.com/mpyw/txbypass), the queries that run outside the transaction around them, such as one given the request inside the callback of `db.Transaction` |
| [Application context](docs/app-context.md) | [`appcontext`](docs/app-context.md#appcontext) | A context without the application, `context.Background()`, `context.TODO()`, or a test's `t.Context()`, given to a function of any package of Laravel Go that panics on one, such as `cache.Get[string](context.Background(), "k")`. The page lists the checks still planned |

These areas are planned. Each page lists what it will check:

- [Events, broadcasting and notifications](docs/events.md)
- [Search](docs/search.md)
- [Storage, cache and HTTP client](docs/infra.md)
- [JSON values](docs/json.md), which cross every area

The plan for every area is in [mpyw/laravel-go-lint#1](https://github.com/mpyw/laravel-go-lint/issues/1).

## How it is checked

A report has to be a panic the framework would raise, or a fixed error it would return. The exceptions are a call or a method that the framework ignores without a message, which `builderresult`, `queuejob`, and `workflow` report in words of their own, a job or a start of a workflow that fails with one message or another by what the application lists, which `queuejob` and `workflow` report in their own words too, a page that fails on a function among its props, whose message varies and which `inertiapage` reports in its own words, a read of the logged-in user that panics with one message or another by the route's guard, which `authuser` reports in its own words, background work that fails once the response is sent, which `backgroundctx` reports in its own, and a query outside its transaction, which `dbtransaction` reports in txbypass's. Where the analyzers can't be sure of that, they say nothing. There is one exception: `routeurl` and `schedule` can't always see that a function is given to Laravel, so they take its shape as the sign. Each area's page lists the code it leaves alone. These checks keep the reports correct:

| Check | What it shows |
| --- | --- |
| [`analysistest`](https://pkg.go.dev/golang.org/x/tools/go/analysis/analysistest) over [`testdata`](testdata) | Each analyzer reports exactly the `// want` comments, against the real `go.laravel.com` module, not a stub |
| The oracle, [`testdata/oracle`](testdata/oracle) | Every case of those tests runs against the framework itself, on SQLite. A case with a `// want` comment must make the framework panic with one of its messages, whole, or return it as an error, and a case without one must do neither. A call with several mistakes panics at the first, so each other want must be the panic of a case of its own. A case of a call that the framework ignores must change nothing that the framework does. A job that `queuejob` reports, or a start that `workflow` does, must fail whether the application lists the type or not, and a method that they report must never be called. A page with a function that `inertiapage` reports must fail on a value of that type. A read that `authuser` reports must panic without a guard, for a guest, and for a logged-in user. Background work that `backgroundctx` reports must fail when it runs after the response, and one without a report must pass. A query that `dbtransaction` reports must run outside its transaction, or be refused, and one without a report must run inside, unless it is outside on purpose |
| Lean proofs, [`proof`](proof) | A model of the checks is sound: a report is a check that fails, and stays one when the call's other mistakes are fixed. With every model readable, every panic of the checks it models is reported. [`INVARIANTS.md`](proof/INVARIANTS.md) lists what each invariant is checked by |
| The site list, [`SITES.md`](proof/SITES.md) | Every panic and fixed error in the source of each checked package, of each framework package it imports, and of the root package `go.laravel.com`, has a row, which says whether an analyzer reports it, and if not, why not. A fixed error includes the words that an error type's `Error` method gives. [`internal/sites`](internal/sites) finds them in the source. It fails on one without a row, and on a pattern of a `// want` comment that isn't the words of a row its analyzer reports, but for those in other words than the framework's, such as `builderresult`'s, `queuejob`'s, `inertiapage`'s on functions, part of `workflow`'s, `authuser`'s, and `backgroundctx`'s. `SITES.md` says what the list leaves out |
| Differential tests, `-tags leanmodel` | Where Lean has a copy of a Go algorithm, such as the name suggestion, the key search, and the tag options, the copy and the Go code give the same answer on generated inputs |
| [`internal/readme`](internal/readme) | Each example in this README and in the area pages reports what it shows |

> [!NOTE]
> The Lean proofs are about a model of the checks. The differential tests tie Lean's copies of the analyzers' algorithms to the Go code, and the oracle ties the Go code to the framework, case by case. Lean's model of the framework is tied to it only by reading its code.

## Install

| Method | Command | Needs |
| --- | --- | --- |
| **[mise](https://mise.jdx.dev/)** *(recommended)* | `mise use "github:mpyw/laravel-go-lint@0.5.6"` | Nothing. Installs the prebuilt binary |
| `go tool` | `go get -tool github.com/mpyw/laravel-go-lint/cmd/laravelgolint@latest` | Go 1.27+ |
| `go install` | `go install github.com/mpyw/laravel-go-lint/cmd/laravelgolint@latest` | Go 1.27+ |
| Release archive | See below | Nothing |

```bash
laravelgolint ./...
```

Run one analyzer with its flag, as in `laravelgolint -modelcolumn ./...`. Turn one off with `=false`, as in `laravelgolint -builderresult=false ./...`.

<details>
<summary>Pin a version, run through <code>go vet</code> or golangci-lint, or install from an archive</summary>

`mise use` pins the version in the project's `mise.toml`, so every checkout and CI run the same one. Add `-g` to install it for every project on your machine instead.

```toml
[tools]
"github:mpyw/laravel-go-lint" = "0.5.6"
```

As a tool dependency in `go.mod`:

```bash
go get -tool github.com/mpyw/laravel-go-lint/cmd/laravelgolint@latest
go tool laravelgolint ./...
```

Through `go vet`, which runs it with the same package loading as the rest of your vet checks:

```bash
go vet -vettool=$(which laravelgolint) ./...
```

Without installing anything:

```bash
go run github.com/mpyw/laravel-go-lint/cmd/laravelgolint@latest ./...
```

From a release archive, verified against the published checksums:

```bash
VERSION=0.5.6
REPO=https://github.com/mpyw/laravel-go-lint
BASE="${REPO}/releases/download/v${VERSION}"
curl -LO "${BASE}/laravelgolint_${VERSION}_darwin_arm64.tar.gz"
curl -LO "${BASE}/checksums.txt"
shasum -a 256 -c checksums.txt --ignore-missing
tar xzf "laravelgolint_${VERSION}_darwin_arm64.tar.gz"
```

Inside golangci-lint, as a [module plugin](https://golangci-lint.run/plugins/module-plugins/). laravelgolint is not bundled with golangci-lint, so build a binary that holds it. Write `.custom-gcl.yml`:

```yaml
version: v2.13.1  # the golangci-lint release to build
plugins:
  - module: github.com/mpyw/laravel-go-lint
    import: github.com/mpyw/laravel-go-lint/plugin
    version: v0.5.6
```

Turn it on in `.golangci.yml`:

```yaml
version: "2"
linters:
  enable:
    - laravelgolint
  settings:
    custom:
      laravelgolint:
        type: module
        settings:
          builderresult: false  # turns one analyzer off
```

Without `settings`, every analyzer runs.

Then build and run it:

```bash
golangci-lint custom  # writes ./custom-gcl
./custom-gcl run ./...
```

</details>

## Versions

Use the release whose minor version is that of your `go.laravel.com`:

| laravel-go-lint | `go.laravel.com` |
| --- | --- |
| `v0.5.x` | `v0.5` |
| `v0.4.x` | `v0.4` |
| `v0.3.x` | `v0.3` |

A patch release can add checks and analyzers, so it may report code that the one before it did not. Pin a version if your CI must not change on its own. `@latest` is for the newest framework version that laravel-go-lint supports.

> [!NOTE]
> This is how releases are numbered today, not a promise. Both projects are before v1.0, and the scheme may change, for example when a change here needs a minor version of its own. The release notes will say so.

## Development

```bash
./test_all.sh
```

It runs the tests, the coverage gate, golangci-lint, declscope, the oracles, the Lean proofs, the differential tests, and the controls that seed a bug into each check. The oracle runs the framework's code. The Lean proofs need [elan](https://github.com/leanprover/elan).

`mise docs-build` builds the [documentation site](https://mpyw.github.io/laravel-go-lint/) into `.site/out` and checks its links. `mise docs-serve` serves it at `http://127.0.0.1:8000`. Both need Python 3, and install the site's tools into `.site/venv`.

## License

MIT

laravel-go-lint is not affiliated with or endorsed by Laravel. Laravel is a trademark of Laravel Holdings Inc. The Go gopher was designed by Renée French, under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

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

Go analyzers for [Laravel Go](https://go.laravel.com). They find mistakes before the program runs. The framework would panic on them, return an error, or silently ignore them. [What it checks](#what-it-checks) lists the areas of the framework, with a page for each.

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
app/app.go:17:15: the user relationship reads Comment's user_id column, but Comment has no field for it (add the field UserID to Comment, or name its column with foreign_key)
```

Each message is the framework's own panic message, without its `model: ` prefix, so it reads the same as the panic would. A close name is suggested, and `-fix` puts it in.

## What it checks

Each area of Laravel Go has a page. The page of a checked area shows every report of its analyzers, and the code that they leave alone.

| Area | Analyzer | What it finds |
| --- | --- | --- |
| [Models](docs/models.md) | [`modelrelation`](docs/models.md#modelrelation) | Relationship names that the model doesn't have |
| | [`modelcolumn`](docs/models.md#modelcolumn) | Column names that the model doesn't have |
| | [`modeltag`](docs/models.md#modeltag) | Wrong `model` and `db` struct tags |
| [Factories](docs/factories.md) | [`modelrelation`](docs/factories.md#modelrelation) | Relationships and parents that a factory can't use |
| | [`modelcolumn`](docs/factories.md#modelcolumn) | Factories of a type that the framework can't use as a model |
| [Database](docs/database.md) | [`dbquery`](docs/database.md#dbquery) | Queries that the query builder, the database, or the driver refuses |
| | [`dbmigrate`](docs/database.md#dbmigrate) | Migrations that fail, or that never run |
| | [`dbtransaction`](docs/database.md#dbtransaction) | Queries that run outside the transaction around them, found by [txbypass](https://github.com/mpyw/txbypass) |
| [Routes](docs/routes.md) | [`routetable`](docs/routes.md#routetable) | Routes that stop the boot, and handlers that read a parameter their route lacks |
| | [`routeurl`](docs/routes.md#routeurl) | URLs of named routes with wrong or missing parameters |
| | [`builderresult`](docs/routes.md#builderresult) | Calls that do nothing, since their result is dropped |
| [Web requests and responses](docs/web.md) | [`webform`](docs/web.md#webform) | Forms that a request can't bind or authorize |
| | [`inertiapage`](docs/web.md#inertiapage) | Inertia pages that fail each time they render |
| [Validation](docs/validation.md) | [`validationform`](docs/validation.md#validationform) | Mistakes in a form's fields, or in its `Rules` method |
| | [`validationrule`](docs/validation.md#validationrule) | Rules that validation refuses, or that always or never fail |
| [Authentication and authorization](docs/auth.md) | [`authuser`](docs/auth.md#authuser) | Reads of the user as a type that can't log in |
| | [`modelcolumn`](docs/auth.md#modelcolumn) | A login column that the user model doesn't have |
| [Queues and workflows](docs/queues.md) | [`queuejob`](docs/queues.md#queuejob) | Jobs that can't run or retry, or stop the boot, and options and callbacks that are ignored |
| | [`workflow`](docs/queues.md#workflow) | Workflows that can't run, steps and sleeps that fail the run, and options that are ignored |
| [Scheduling](docs/scheduling.md) | [`schedule`](docs/scheduling.md#schedule) | Scheduled tasks, ticks, and concurrent tasks that the framework rejects |
| [Application, config and console](docs/app.md) | [`backgroundctx`](docs/app.md#backgroundctx) | Work that runs later with a request, a transaction, or a context that is over |
| | [`servicetype`](docs/app.md#servicetype) | Services that `laravel.ServicesOf` can't find by their type |
| | [`consoleprompt`](docs/app.md#consoleprompt) | Command prompts that fail before they ask |
| | [`consolecommand`](docs/app.md#consolecommand) | Command methods, such as `Flags`, that are ignored, and options that are lost |
| | [`keyvalue`](docs/app.md#keyvalue) | Log and trace values without a key, and keys without a value |
| [Events, broadcasting and notifications](docs/events.md) | [`notification`](docs/events.md#notification) | Notifications that can't be delivered |
| | [`event`](docs/events.md#event) | Event methods, such as `BroadcastWith`, that are ignored, and listeners that never run |
| | [`broadcastchannel`](docs/events.md#broadcastchannel) | Broadcast channels that stop the boot, refuse everyone, or let another callback decide |
| | [`queuedmessage`](docs/events.md#queuedmessage) | Emails, texts, and notifications with a delay or a queue that `Send` ignores |
| | [`slackaction`](docs/events.md#slackaction) | Slack buttons and menus that do nothing, since their action isn't listed |
| [Search](docs/search.md) | [`searchmodel`](docs/search.md#searchmodel) | Searchable models that stop the application from booting |
| | [`searchquery`](docs/search.md#searchquery) | Searches by a column that the model's `search` tags don't allow |
| [Application context](docs/app-context.md) | [`appcontext`](docs/app-context.md#appcontext) | Calls that panic, since their context has no application, such as `context.Background()` |
| [JSON values](docs/json.md) | [`jsontype`](docs/json.md#jsontype) | Jobs and workflows that JSON can't store or read back, or that lose a field |
| [Storage, cache and HTTP client](docs/infra.md) | [`storagepath`](docs/infra.md#storagepath) | Storage paths that every disk refuses |
| | [`numeric`](docs/infra.md#numeric) | Constant texts that aren't a decimal number |
| | [`cachelock`](docs/infra.md#cachelock) | Cache locks that keep nobody out, or that are never released |

The plan for every area is in [mpyw/laravel-go-lint#1](https://github.com/mpyw/laravel-go-lint/issues/1).

## How it is checked

A report is a panic that the framework would raise, or a fixed error that it would return. It is in the framework's own words. For a migration file that isn't in `All`, it is the warning of `migrate:status`. Where an analyzer can't be sure, it says nothing.

An analyzer may add to the framework's words, which stay whole before it:

| What it adds | When | Example |
| --- | --- | --- |
| A hint, in parentheses at the end | The framework's words don't show what to change | `no channel sends *sms.Text: … (remove the &: a channel sends sms.Text)` |
| A near name, in parentheses at the end | A name is close to one that exists | `(did you mean "title"?)` |
| The place of the call | `routeurl` reports a call in another package at the route | `, in the call at app/handlers/comments/comments.go:3` |

Some analyzers use other words:

| Analyzer | Why |
| --- | --- |
| `builderresult` | The framework ignores the call, without a message |
| `keyvalue` | The framework names the value `!BADKEY`, without a message |
| `queuejob` on dispatches, methods, releases, and callbacks of a chain, and `workflow` on starts and methods | The framework ignores the method, the release, or the callback without a message there, or its message depends on what the application lists |
| `event` | The framework ignores the method or the listener, without a message |
| `queuedmessage` | The framework ignores the delay and the queue, without a message |
| `slackaction` | The framework logs a warning, and only when someone clicks |
| `cachelock` | The framework takes a lifetime of a few nanoseconds, and a release by another owner, without a message |
| `routetable`, on a parameter that a handler reads | The handler gets an empty text or a 404, without a message |
| `consolecommand` | The framework ignores the method, or fills a copy of the command, without a message |
| `broadcastchannel`, on parameters, encrypted channels, and channels that come too late | The log doesn't say what is wrong with the pattern or the callback, and another callback may let the user in |
| `validationrule`, on rules that always or never fail | The framework doesn't say what is wrong with the rule |
| `authuser` | The message depends on the route's guard |
| `inertiapage`, on functions, and `jsontype` | The message varies |
| `backgroundctx`, on a request or a canceled context | The error, `context canceled`, doesn't tell what is wrong |
| `dbquery`, on a slice for `in (?)` | The message is each driver's, and the query may run |
| `servicetype` | The message doesn't say that services of nearly the type are registered |
| `searchmodel`, on a parameter that is no struct | The framework panics, and doesn't name the method |
| `dbtransaction` | The framework says nothing. The words are txbypass's |

> [!NOTE]
> `routeurl` and `schedule` can't always see that a function is given to Laravel. They take its shape as the sign.

These checks keep the reports correct:

| Check | What it shows |
| --- | --- |
| [`analysistest`](https://pkg.go.dev/golang.org/x/tools/go/analysis/analysistest) over [`testdata`](testdata) | Each analyzer reports exactly the `// want` comments, against the real `go.laravel.com` module |
| The [oracle](#the-oracle), [`testdata/oracle`](testdata/oracle) | The framework itself does what each report says, and doesn't fail in the words of a report on a case without one |
| Lean proofs, [`proof`](proof) | <ul><li>A report is a check that fails. It stays one when the call's other mistakes are fixed.</li><li>With every model readable, every panic of the modeled checks is reported.</li><li>[`INVARIANTS.md`](proof/INVARIANTS.md) lists what each invariant is checked by.</li></ul> |
| The site list, [`SITES.md`](proof/SITES.md) | <ul><li>Every panic and fixed error of the checked packages has a row. It says whether an analyzer reports it, and if not, why not.</li><li>[`internal/sites`](internal/sites) finds them in the source, and fails on one without a row.</li><li>It also fails on a report in the framework's words that no row has, but for those that `SITES.md` names.</li></ul> |
| Differential tests, `-tags leanmodel` | Lean's copy of a Go algorithm and the Go code give the same answer on generated inputs |
| [`internal/readme`](internal/readme) | Each example in this README and in the area pages reports what it shows, and the fix that a diff shows has no report |

> [!NOTE]
> The Lean proofs are about a model of the checks. The differential tests tie Lean's copies of the analyzers' algorithms to the Go code, and the oracle ties the Go code to the framework, case by case. Lean's model of the framework is tied to it only by reading its code.

### The oracle

The oracle runs the cases of the tests against the framework, on SQLite. It leaves out those that it can't run, or where the analyzers are unsure:

| Case | What the framework must do |
| --- | --- |
| With a report in the framework's words | Panic with the whole message, or return it as an error. The oracle takes off the hint, which the `// want` marks, and compares the rest whole |
| Without a report | Not fail with a message that the analyzers report |
| A call that `builderresult` reports | Change nothing |
| A value that `keyvalue` reports | Give it the key `!BADKEY`, where a later value may replace it |
| A dispatch or a start that `queuejob` or `workflow` reports | Fail, whether the application lists the type or not, or with the words of the report |
| A release that `queuejob` reports | Fail the job before it runs again |
| A method that `queuejob`, `workflow`, or `event` says is never called | Never call it |
| A callback that `queuejob` says a chain never runs | Never run it, though the chain's job fails |
| A listener that `event` reports | Never run it |
| A channel that `broadcastchannel` reports in its own words | Refuse the signed-in user of the case, who may subscribe but for the mistake, or ask the callback that the report names |
| A function that `inertiapage` reports | Fail the page on a value of that type |
| A value that `jsontype` reports | Fail to encode or decode it, at the type that the report names, or run without the field |
| A read that `authuser` reports | Panic without a guard, for a guest, and for a logged-in user |
| A lock that `cachelock` reports | Leave the lock free for another, never release it, fail to wait, or let the work run beside the owner |
| A message that `queuedmessage` reports | Send it, and queue none |
| An action that `slackaction` reports | Not run it on a click, and run it once it is listed |
| Work that `backgroundctx` reports | Fail when it runs after the response, the commit, or the handler |
| A parameter that `searchmodel` reports in its own words | Panic at the boot |
| Services that `servicetype` reports | Panic when they are asked for as the type in the report |
| A slice for `in (?)` that `dbquery` reports | Bind it as one value, which SQLite's driver refuses |
| A query that `dbtransaction` reports | Run it outside its transaction, or refuse it |
| A rule that `validationrule` reports in its own words | Fail every value that the case gives, or pass every one, as the report says |
| A migration file that `dbmigrate` reports | Warn of it in `migrate:status`, in the same words |

A call with several mistakes panics at the first. So each other mistake also has a case of its own.

## Install

| Method | Command | Needs |
| --- | --- | --- |
| **[mise](https://mise.jdx.dev/)** *(recommended)* | `mise use "github:mpyw/laravel-go-lint@0.5.9"` | Nothing. Installs the prebuilt binary |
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
"github:mpyw/laravel-go-lint" = "0.5.9"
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
VERSION=0.5.9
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
    version: v0.5.9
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

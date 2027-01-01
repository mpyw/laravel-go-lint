<div align="center">
  <img src=".github/assets/icon.png" alt="" width="128" height="128">
  <h1>laravel-go-lint</h1>

  [![CI](https://github.com/mpyw/laravel-go-lint/actions/workflows/ci.yml/badge.svg)](https://github.com/mpyw/laravel-go-lint/actions/workflows/ci.yml)
  [![Codecov](https://codecov.io/gh/mpyw/laravel-go-lint/graph/badge.svg)](https://codecov.io/gh/mpyw/laravel-go-lint)
  [![Go Reference](https://pkg.go.dev/badge/github.com/mpyw/laravel-go-lint.svg)](https://pkg.go.dev/github.com/mpyw/laravel-go-lint)
  [![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

  <!-- site:skip -->
  <p><a href="https://mpyw.github.io/laravel-go-lint/">Documentation</a>, with a page for each topic of Laravel Go</p>
  <!-- /site:skip -->
</div>

Go analyzers for [Laravel Go](https://go.laravel.com). They find mistakes before the program runs. The framework would panic on them, return an error, or silently ignore them. [What it checks](#what-it-checks) lists the topics, with a page for each.

## Overview

> [!IMPORTANT]
> This page is for the `main` branch, which follows an unreleased version of Laravel Go. With `go.laravel.com` v0.7, use a `v0.7.x` release, and read [its docs](https://mpyw.github.io/laravel-go-lint/).
>
> The analyzers here mirror `go.laravel.com` `v0.7.1-0.20261230220945-37b0a07c2afe`, which is [this commit](https://github.com/laravel/go-framework/commit/37b0a07c2afef8e0d8df32844b1aa526be50011e): its rules, and its panic messages word for word. Another version may check other things, or say them in other words. [Versions](#versions) says which one to use.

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

## Install

| Method | Command | Needs |
| --- | --- | --- |
| **[mise](https://mise.jdx.dev/)** *(recommended)* | `mise use "github:mpyw/laravel-go-lint@0.7.3"` | Nothing. Installs the prebuilt binary |
| `go tool` | `go get -tool github.com/mpyw/laravel-go-lint/cmd/laravelgolint@latest` | Go 1.27+ |
| `go install` | `go install github.com/mpyw/laravel-go-lint/cmd/laravelgolint@latest` | Go 1.27+ |
| Release archive | See below | Nothing |

```bash
laravelgolint ./...
```

Run one analyzer with its flag, as in `laravelgolint -modelcolumn ./...`. Turn one off with `=false`, as in `laravelgolint -droppedresult=false ./...`.

<details>
<summary>Pin a version, run through <code>go vet</code> or golangci-lint, or install from an archive</summary>

`mise use` pins the version in the project's `mise.toml`, so every checkout and CI run the same one. Add `-g` to install it for every project on your machine instead.

```toml
[tools]
"github:mpyw/laravel-go-lint" = "0.7.3"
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
VERSION=0.7.3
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
    version: v0.7.3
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
          droppedresult: false  # turns one analyzer off
```

Without `settings`, every analyzer runs.

Then build and run it:

```bash
golangci-lint custom  # writes ./custom-gcl
./custom-gcl run ./...
```

</details>

## Versions

Use the release whose minor version is that of your `go.laravel.com`, or `main` for a version that isn't released yet:

| laravel-go-lint | `go.laravel.com` |
| --- | --- |
| `main` | The commit in the [Overview](#overview) |
| `v0.7.x` | `v0.7` |
| `v0.6.x` | `v0.6` |
| `v0.5.x` | `v0.5` |
| `v0.4.x` | `v0.4` |
| `v0.3.x` | `v0.3` |

With another release of Laravel Go, `laravelgolint` says so on its first line, and names the release to use. To install the one for `main`, write `@main` in place of `@latest` in the `go` commands above. It has no prebuilt binary. `go get -tool` also moves your project to that commit of Laravel Go.

A patch release can add checks and analyzers, so it may report code that the one before it did not. Pin a version if your CI must not change on its own. `@latest` is the newest release.

New checks go to `main`, and are released with the next minor version. The newest released one gets fixes. An older one gets a fix only when somebody asks for it in an [issue](https://github.com/mpyw/laravel-go-lint/issues).

> [!NOTE]
> This is how releases are numbered today, not a promise. Both projects are before v1.0, and the scheme may change, for example when a change here needs a minor version of its own. The release notes will say so.

## What it checks

Each topic of Laravel Go has a page. It shows every report of its analyzers, and the code that they leave alone. A label says how a mistake shows:

| Label | What happens |
| --- | --- |
| ❌ | The code fails when it runs: a panic, an error, an error response, or a boot that stops |
| ⚠️ | Nothing fails, but the result is wrong |

### Across the framework

| Page | Analyzer | What it finds |
| --- | --- | --- |
| [Dropped results](docs/dropped-results.md) | [`droppedresult`](docs/dropped-results.md#droppedresult) | Calls that do nothing, since their result is dropped |
| [JSON values](docs/json.md) | [`jsontype`](docs/json.md#jsontype) | Values that JSON can't store, send, or read back, or that lose a field on the way |

### Application

| Page | Analyzer | What it finds |
| --- | --- | --- |
| [Application context](docs/app-context.md) | [`appcontext`](docs/app-context.md#appcontext) | Calls that panic, since their context has no application, such as `context.Background()` |
| [Services](docs/services.md) | [`servicetype`](docs/services.md#servicetype) | Services that `laravel.ServicesOf` can't find by their type |
| [Config and feature flags](docs/config.md) | [`sharedwrite`](docs/config.md#sharedwrite) | Writes of a request to the config or a flag that every request shares |

### Requests and authentication

| Page | Analyzer | What it finds |
| --- | --- | --- |
| [Routes](docs/routes.md) | [`routetable`](docs/routes.md#routetable) | Routes that stop the boot, and handlers that read a parameter their route lacks |
| | [`routeurl`](docs/routes.md#routeurl) | URLs of named routes with wrong or missing parameters |
| [Middleware and CORS](docs/middleware.md) | [`middlewarestack`](docs/middleware.md#middlewarestack) | Middleware that loosens nothing beside the default one |
| | [`corsorigin`](docs/middleware.md#corsorigin) | CORS settings that let other sites read the responses |
| | [`middlewareexclusion`](docs/middleware.md#middlewareexclusion) | Calls that leave out or replace no middleware |
| [Web requests and responses](docs/web.md) | [`webform`](docs/web.md#webform) | Forms that a request can't bind or authorize |
| | [`inertiapage`](docs/web.md#inertiapage) | Inertia pages that fail each time they render |
| | [`webresponse`](docs/web.md#webresponse) | `web.Fail` of a nil error, and statuses that answer with a 500 |
| | [`rawinput`](docs/web.md#rawinput) | A request's text inside raw SQL, a shell line, HTML, Slack markup, or a file's path |
| | [`sessionvalue`](docs/web.md#sessionvalue) | Session values read as a type that the session never gives back |
| [Validation](docs/validation.md) | [`validationform`](docs/validation.md#validationform) | Mistakes in a form's fields, or in its `Rules` method |
| | [`validationrule`](docs/validation.md#validationrule) | Rules that validation refuses, or that always or never fail |
| [Authentication and authorization](docs/auth.md) | [`authuser`](docs/auth.md#authuser) | Reads of the user as a type that can't log in |
| | [`authresult`](docs/auth.md#authresult) | Checks that refuse nobody, since their result is dropped |
| | [`authconfig`](docs/auth.md#authconfig) | Guards and providers set up twice or wrongly, and social logins that nothing registers |
| | [`userpassword`](docs/auth.md#userpassword) | Passwords stored unhashed, and hashes and tokens sent in responses |
| | [`cryptconfig`](docs/auth.md#cryptconfig) | Constant hash rounds, cipher names, and keys that fail on each run |
| | [`modelcolumn`](docs/auth.md#modelcolumn) | A column of logins and resets that the user model doesn't have |

### Data

| Page | Analyzer | What it finds |
| --- | --- | --- |
| [Models](docs/models.md) | [`modelrelation`](docs/models.md#modelrelation) | Relationship names that the model doesn't have |
| | [`modelcolumn`](docs/models.md#modelcolumn) | Column names that the model doesn't have |
| | [`modeltag`](docs/models.md#modeltag) | Wrong `model` and `db` struct tags |
| | [`modelwrite`](docs/models.md#modelwrite) | IDs that a client chooses, deletes that aren't soft, and hooks whose change is lost |
| [Database](docs/database.md) | [`dbquery`](docs/database.md#dbquery) | Queries that the builder, database, or driver refuses, and values that SQLite drops |
| | [`dbmigrate`](docs/database.md#dbmigrate) | Migrations that fail, also only in production, or never run, and seeders that never run |
| | [`dbtransaction`](docs/database.md#dbtransaction) | Queries that run outside the transaction around them, found by [txbypass](https://github.com/mpyw/txbypass) |
| | [`dbnotfound`](docs/database.md#dbnotfound) | Comparisons with `sql.ErrNoRows` that a missing row never matches |
| [Factories](docs/factories.md) | [`modelrelation`](docs/factories.md#modelrelation) | Relationships and parents that a factory can't use |
| | [`modelcolumn`](docs/factories.md#modelcolumn) | Factories of a type that the framework can't use as a model |
| | [`faker`](docs/factories.md#faker) | Faker calls that panic for their constant arguments, such as `Number(10, 1)` |
| [Search](docs/search.md) | [`searchmodel`](docs/search.md#searchmodel) | Searchable models that stop the boot, or whose hidden rows a search finds |
| | [`searchquery`](docs/search.md#searchquery) | Searches that fail for a column, their options, or missing terms, or ignore their limit |

### Values and text

| Page | Analyzer | What it finds |
| --- | --- | --- |
| [Dates and durations](docs/dates.md) | [`dateformat`](docs/dates.md#dateformat) | Dates formatted by a layout of PHP, such as `Y-m-d`, which writes itself |
| | [`durationunit`](docs/dates.md#durationunit) | Durations without a unit, such as the 60 nanoseconds of `cache.Put(…, 60)` |
| [Numbers](docs/numbers.md) | [`numeric`](docs/numbers.md#numeric) | Constant texts that aren't a decimal number |
| [Localization](docs/localization.md) | [`translation`](docs/localization.md#translation) | Translated texts that show a placeholder such as `:name` |

### Logging and tracing

| Page | Analyzer | What it finds |
| --- | --- | --- |
| [Logging and tracing](docs/logging.md) | [`logattr`](docs/logging.md#logattr) | Log and trace values without a key, and keys without a value |

### Console

| Page | Analyzer | What it finds |
| --- | --- | --- |
| [Console](docs/console.md) | [`consolecommand`](docs/console.md#consolecommand) | Command methods that stop the boot, lost options, and `Many` before the last argument |
| | [`consoleprompt`](docs/console.md#consoleprompt) | Command prompts that fail before they ask |
| | [`consolemarkup`](docs/console.md#consolemarkup) | Tags that `Markup` prints as text, such as `<info>` |

### Files and cache

| Page | Analyzer | What it finds |
| --- | --- | --- |
| [File storage](docs/storage.md) | [`storagepath`](docs/storage.md#storagepath) | Storage paths that every disk refuses |
| [Cache and Redis](docs/cache.md) | [`cachelock`](docs/cache.md#cachelock) | Cache locks that don't guard their work, or that are never released |
| | [`redisclient`](docs/cache.md#redisclient) | A `Close` of a Redis client that the application shares |

### External APIs

| Page | Analyzer | What it finds |
| --- | --- | --- |
| [HTTP client](docs/http-client.md) | [`httpresult`](docs/http-client.md#httpresult) | HTTP writes whose failure goes unnoticed, since the response is dropped |
| [AI](docs/ai.md) | [`aiagent`](docs/ai.md#aiagent) | Agent settings that are never stored or are undone |
| | [`aischema`](docs/ai.md#aischema) | Enums and types in an `ai` schema that refuse every answer |

### Events and messages

| Page | Analyzer | What it finds |
| --- | --- | --- |
| [Events and broadcasting](docs/events.md) | [`event`](docs/events.md#event) | Methods, such as `BroadcastWith`, that are refused or ignored, and listeners that never run |
| | [`broadcastchannel`](docs/events.md#broadcastchannel) | Broadcast channels that stop the boot, refuse everyone, or let another callback decide |
| [Mail and notifications](docs/mail.md) | [`notification`](docs/mail.md#notification) | Notifications that can't be delivered |
| | [`queuemessage`](docs/mail.md#queuemessage) | Emails, texts, and notifications with a delay, a queue, or tries that `Send` ignores |
| | [`slackaction`](docs/mail.md#slackaction) | Slack buttons and menus that run nothing when clicked |
| | [`mailbody`](docs/mail.md#mailbody) | Email bodies that another body replaces, and are never sent |

### Work in the background

| Page | Analyzer | What it finds |
| --- | --- | --- |
| [Scheduling, ticks, tasks and processes](docs/scheduling.md) | [`schedule`](docs/scheduling.md#schedule) | Tasks and ticks that are rejected or never run, and concurrent tasks that panic |
| [Queues](docs/queues.md) | [`queuejob`](docs/queues.md#queuejob) | Jobs that can't run or retry, or stop the boot, and options and callbacks that are ignored |
| [Workflows](docs/workflows.md) | [`workflow`](docs/workflows.md#workflow) | Workflows that can't run, steps and sleeps that fail the run, and mail that is sent twice |
| [Background work](docs/background-work.md) | [`backgroundctx`](docs/background-work.md#backgroundctx) | Work that runs later with a request, a transaction, or a context that is over |

## How it is checked

- **A report is what the framework does.** It is a panic or an error, in the framework's own words, or a mistake that the framework passes over in silence. In parentheses after its words, a hint of ours can say what to change.
- **The framework confirms it.** Each case of the tests that can run also runs against Laravel Go itself, which has to do what the report says.
- **In doubt, there is no report.** Where an analyzer can't be sure, it says nothing.

[How the reports are checked](https://github.com/mpyw/laravel-go-lint/blob/main/proof/CHECKS.md) has the details, for contributors.

## Development

```bash
./test_all.sh
```

It runs the tests, the coverage gate, golangci-lint, declscope, the oracles, the Lean proofs, the differential tests, and the controls that seed a bug into each check. The oracle runs the framework's code. The Lean proofs need [elan](https://github.com/leanprover/elan).

`mise docs-build` builds the [documentation site](https://mpyw.github.io/laravel-go-lint/) into `.site/out` and checks its links. `mise docs-serve` serves it at `http://127.0.0.1:8000`. Both need Python 3, and install the site's tools into `.site/venv`.

## License

MIT

laravel-go-lint is not affiliated with or endorsed by Laravel. Laravel is a trademark of Laravel Holdings Inc. The Go gopher was designed by Renée French, under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

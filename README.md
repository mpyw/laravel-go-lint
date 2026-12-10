<div align="center">
  <img src=".github/assets/icon.png" alt="" width="128" height="128">
  <h1>laravel-go-lint</h1>

  [![CI](https://github.com/mpyw/laravel-go-lint/actions/workflows/ci.yml/badge.svg)](https://github.com/mpyw/laravel-go-lint/actions/workflows/ci.yml)
  [![Codecov](https://codecov.io/gh/mpyw/laravel-go-lint/graph/badge.svg)](https://codecov.io/gh/mpyw/laravel-go-lint)
  [![Go Reference](https://pkg.go.dev/badge/github.com/mpyw/laravel-go-lint.svg)](https://pkg.go.dev/github.com/mpyw/laravel-go-lint)
  [![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

  <!-- site:skip -->
  <p><a href="https://mpyw.github.io/laravel-go-lint/">Documentation</a>, with a page for each area of Laravel for Go</p>
  <!-- /site:skip -->
</div>

Go analyzers for [Laravel for Go](https://go.laravel.com) that find, before the program runs, the mistakes the framework would panic on at run time. Today they cover the `model` package: the relationship and column names it checks only at run time, and the struct tags that declare them.

## Overview

> [!IMPORTANT]
> The analyzers mirror `go.laravel.com` `v0.3.0`: its rules, and its panic messages word for word. Another version may check other things, or say them in other words.

`model` takes relationship and column names as strings, and reads `model` and `db` struct tags with reflection. A wrong name compiles. The framework panics the first time the code runs.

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

## Analyzers

| Analyzer | Reports |
| --- | --- |
| [`modelrelation`](#modelrelation) | Relationship names and paths that calls pass, factory methods included, the kinds of relationship a call can't take, model types that aren't the relationship's, and aggregates without their field |
| [`modelcolumn`](#modelcolumn) | Column names that calls pass, and types passed as models that aren't models |
| [`modeltag`](#modeltag) | `model` and `db` struct tags the framework can't read, and tags that name a column or relationship the models don't have |

The examples below call into a package `models` that holds these models, from [`testdata/model/models`](testdata/model/models/models.go). Each report is the output of `laravelgolint` on the example:

```go
type User struct {
	ID          int64
	Name        string
	Email       string
	CountryID   int64
	Address     Address    `db:",embed"`
	Country     *Country   `model:"belongs_to"`
	Posts       []Post     `model:"has_many"`
	PostsCount  *int       `model:"count"`
	PostsVotes  *int64     `model:"sum=posts.votes"`
	Roles       []UserRole `model:"belongs_to_many"`
	Image       *Image     `model:"morph_one,name=imageable"`
	Comments    []Comment  `model:"has_many_through,through=posts.comments"`
	RolesExists bool       `model:"exists=roles"`
}
```

### modelrelation

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
model.Query[User]().
	With("posts.coments")
```

</td>
<td><code>Post has no relationship "coments": its relationships are user, comments (did you mean "comments"?)</code></td>
</tr>
<tr>
<td>

```go
model.Query[Image]().
	With("imageable.posts")
```

</td>
<td><code>Image's imageable is a morph_to relationship, so "imageable.posts" can't load past it: load each model's relationships with WithQuery("imageable", func(q *model.Builder[M]) *model.Builder[M] { return q.With(...) })</code></td>
</tr>
<tr>
<td>

```go
model.Query[User]().
	WhereHas("posts", comments)
```

</td>
<td><code>User's posts are models.Post models, but WhereHas was given a function of a *model.Builder[models.Comment]</code></td>
</tr>
<tr>
<td>

```go
model.Related[Comment](&u, "posts")
```

</td>
<td><code>User's posts are models.Post models, but Related was given a function of a *model.Builder[models.Comment]</code></td>
</tr>
<tr>
<td>

```go
model.Attach(ctx, &u, "posts", 1)
```

</td>
<td><code>Attach writes a join table, but User's posts is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many</code></td>
</tr>
<tr>
<td>

```go
model.Query[User]().
	WithSum("posts", "title")
```

</td>
<td><code>User has no field for the sum of its posts: add a field tagged model:"sum=posts.title"</code></td>
</tr>
<tr>
<td>

```go
model.Query[Post]().
	WhereBelongsTo("user", &c)
```

</td>
<td><code>Post's user refers to a models.User, not a models.Comment</code></td>
</tr>
<tr>
<td>

```go
model.Query[User]().
	HasCount("posts", "like", 2)
```

</td>
<td><code>a count compares with =, &lt;&gt;, &lt;, &lt;=, &gt;, or &gt;=, not "like"</code></td>
</tr>
<tr>
<td>

```go
posts.For("comments", u)
```

</td>
<td><code>Associated reads a foreign key of the Post, but Post's comments is a has_many relationship, not belongs_to or morph_to</code></td>
</tr>
<tr>
<td>

```go
users.HasWith("posts", 1, posts, nil)
```

</td>
<td><code>AttachWith writes a join table, but User's posts is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many</code></td>
</tr>
</tbody>
</table>

The last two are factories of `go.laravel.com/factory`, whose `users` and `posts` are a `*factory.Factory[User]` and a `*factory.Factory[Post]`. A factory method that takes a relationship name calls a model function with it, so it gets that function's checks, in its words. `For` calls `Associated`, `Has` and `HasOne` call `Relate`, and `HasWith` calls `Relate`, then `AttachWith`. `Attach` and `AttachWith` call the model functions of their names when `Create` runs, and are reported where they are called. See [Factories](docs/factories.md).

### modelcolumn

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
model.Query[User]().
	Where("nmae", "=", "x")
```

</td>
<td><code>User has no column "nmae": its columns are id, name, email, country_id, address_street, address_city (did you mean "name"?)</code></td>
</tr>
<tr>
<td>

```go
model.Query[User]().
	Where("users.whatever", "=", 1)
```

</td>
<td><code>User has no column "whatever": its columns are id, name, email, country_id, address_street, address_city</code>. A column of the model's own table is checked. Another table's is left alone, as the framework leaves it</td>
</tr>
<tr>
<td>

```go
model.Query[User]().
	WhereRelationEq("posts", "titel", "x")
```

</td>
<td><code>Post has no column "titel": its columns are id, user_id, title, votes, options (did you mean "title"?)</code>. The column is the related model's</td>
</tr>
<tr>
<td>

```go
model.Query[User]().
	Where("address", "!=", a)
```

</td>
<td><code>User's address spans several columns, so a condition on it compares with =, not !=: compare one of its columns, such as address_street</code></td>
</tr>
<tr>
<td>

```go
model.Update(ctx, &u, db.Values{
	"emal": "a@example.com",
})
```

</td>
<td><code>User has no column "emal": its columns are id, name, email, country_id, address_street, address_city (did you mean "email"?)</code>. The keys of a <code>db.Values</code> literal are checked</td>
</tr>
<tr>
<td>

```go
model.Unique[User]("emali")
```

</td>
<td><code>User has no column "emali": its columns are id, name, email, country_id, address_street, address_city (did you mean "email"?)</code></td>
</tr>
<tr>
<td>

```go
model.Query[*User]()
```

</td>
<td><code>a model is a struct value with an ID field, not a pointer: use models.User instead of *models.User</code></td>
</tr>
</tbody>
</table>

### modeltag

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
type Owner struct {
	ID    int64
	Posts []Post `model:"hasmany"`
}
```

</td>
<td><code>Owner.Posts's tag is model:"hasmany", but a model tag is belongs_to, has_one, has_many, belongs_to_many, morph_to, morph_one, morph_many, morph_to_many, morphed_by_many, has_one_through, has_many_through, count, or an aggregate such as sum=posts.votes</code></td>
</tr>
<tr>
<td>

```go
type Owner struct {
	ID    int64
	Posts *Post `model:"has_many"`
}
```

</td>
<td><code>Owner.Posts is a has_many relationship, so it's a slice of models, but it's a *models.Post</code></td>
</tr>
<tr>
<td>

```go
type Owner struct {
	ID    int64
	Posts []Post `model:"has_many"`
	Total *int   `model:"count"`
}
```

</td>
<td><code>Owner.Total is a count, so its name is a relationship's followed by Count, such as CommentsCount for Comments</code></td>
</tr>
<tr>
<td>

```go
type Owner struct {
	ID       int64
	Posts    []Post    `model:"has_many"`
	Comments []Comment `model:"has_many_through,` +
		`through=posts.coments"`
}
```

</td>
<td><code>Post has no relationship "coments": its relationships are user, comments</code></td>
</tr>
<tr>
<td>

```go
type Owner struct {
	ID    int64
	Posts []Post `model:"has_many,` +
		`scope=Featured"`
}
```

</td>
<td><code>Owner.Posts's tag has the option scope=Featured, so Post has the method func (Post) Featured(q *model.Builder[Post]) *model.Builder[Post]</code></td>
</tr>
</tbody>
</table>

The tags above are split across lines to fit here. In Go, a tag is one literal.

## When it stays silent

A report has to be a panic the framework would raise. Where the analyzers can't be sure of that, they say nothing:

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
model.Query[User]().With(name)
```

</td>
<td>The name isn't a constant</td>
</tr>
<tr>
<td>

```go
func Load[T any]() {
	model.Query[T]().With("posts")
}
```

</td>
<td><code>T</code> is a type parameter, so the model depends on the caller</td>
</tr>
<tr>
<td>

```go
model.Query[Box[int]]().
	Where("boxes.nme", "=", 1)
```

</td>
<td>The model is an instance of a generic type, which the analyzers don't read</td>
</tr>
<tr>
<td>

```go
model.Query[User]().
	Where("posts.whatever", "=", 1)
```

</td>
<td>The column is another table's. The framework leaves those to the database</td>
</tr>
<tr>
<td>

```go
func (Land) TableName() string {
	return tableFromConfig()
}
```

</td>
<td>The table isn't a constant, so a column qualified with a table can't be told from another table's. A <code>TableName</code> that returns a constant is read, from any package</td>
</tr>
<tr>
<td>

```go
model.Query[Broken]().With("posts")
```

</td>
<td><code>Broken</code>'s tags are wrong, so the framework panics on the tags first. <code>modeltag</code> reports them where they are declared</td>
</tr>
<tr>
<td>

```go
shops.For("owner", nil)
```

</td>
<td><code>Shop</code>'s owner is a <code>Nokey</code>, which has no ID. The framework panics on <code>Nokey</code> past the checks the analyzers make, as <code>Relate</code> does for <code>Has</code> on a relationship to it</td>
</tr>
<tr>
<td>

```go
userRoles.Attach("posts", 1)
```

</td>
<td><code>UserRole</code> holds a join row, so <code>Create</code> panics on it before it makes the <code>Attach</code></td>
</tr>
</tbody>
</table>

## How it is checked

The analyzers read schemas the way the framework's reflection reads them. Names are made with the framework's own `str.Snake` and `str.Plural`, so they match by construction. These keep the rest honest:

| Check | What it shows |
| --- | --- |
| [`analysistest`](https://pkg.go.dev/golang.org/x/tools/go/analysis/analysistest) over [`testdata`](testdata) | Each analyzer reports exactly the `// want` comments, against the real `go.laravel.com` module, not a stub |
| The oracle, [`testdata/oracle`](testdata/oracle) | Every case of those tests runs against the framework itself, on SQLite. A case with a `// want` comment must make the framework panic with one of its messages, whole, and a case without one must not make it panic. A call with several mistakes panics at the first, so each other want must be the panic of a case of its own |
| The schema oracle, [`internal/model/schema/oracle_test.go`](internal/model/schema/oracle_test.go) | Random struct types, read by the framework and by the analyzers, give the same panic or the same columns |
| Lean proofs, [`proof`](proof) | A model of the checks is sound: a report is a check that fails, and stays one when the call's other mistakes are fixed. With every model readable, every panic is reported. [`INVARIANTS.md`](proof/INVARIANTS.md) lists what each invariant is checked by |
| Differential tests, `-tags leanmodel` | Where Lean has a copy of a Go algorithm, such as the name suggestion, the key search, and the tag options, the copy and the Go code give the same answer on generated inputs |
| [`internal/readme`](internal/readme) | Each example in this README reports what it shows |

> [!NOTE]
> The Lean proofs are about a model of the checks. The differential tests tie Lean's copies of the analyzers' algorithms to the Go code, and the oracle ties the Go code to the framework, case by case. Lean's model of the framework is tied to it only by reading its code.

The analyzers also ran over the framework's own repository at `v0.3.0`. Its 795 calls into `model` outside the `model` package give no report. Its own tests give 63, each one inside a test that expects that panic.

## Install

| Method | Command | Needs |
| --- | --- | --- |
| **[mise](https://mise.jdx.dev/)** *(recommended)* | `mise use "github:mpyw/laravel-go-lint@0.2.0"` | Nothing. Installs the prebuilt binary |
| `go tool` | `go get -tool github.com/mpyw/laravel-go-lint/cmd/laravelgolint@latest` | Go 1.27+ |
| `go install` | `go install github.com/mpyw/laravel-go-lint/cmd/laravelgolint@latest` | Go 1.27+ |
| Release archive | See below | Nothing |

```bash
laravelgolint ./...
```

Run one analyzer with its flag, as in `laravelgolint -modelcolumn ./...`.

<details>
<summary>Pin a version, run through <code>go vet</code> or golangci-lint, or install from an archive</summary>

`mise use` pins the version in the project's `mise.toml`, so every checkout and CI run the same one. Add `-g` to install it for every project on your machine instead.

```toml
[tools]
"github:mpyw/laravel-go-lint" = "0.2.0"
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
VERSION=0.2.0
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
    version: v0.2.0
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
```

Then build and run it:

```bash
golangci-lint custom  # writes ./custom-gcl
./custom-gcl run ./...
```

</details>

## Development

```bash
./test_all.sh
```

It runs the tests, the coverage gate, golangci-lint, declscope, the oracles, the Lean proofs, the differential tests, and the controls that seed a bug into each check. The oracle runs the framework's code. The Lean proofs need [elan](https://github.com/leanprover/elan).

`mise docs-build` builds the [documentation site](https://mpyw.github.io/laravel-go-lint/) into `.site/out` and checks its links. `mise docs-serve` serves it at `http://127.0.0.1:8000`. Both need Python 3, and install the site's tools into `.site/venv`.

## License

MIT

laravel-go-lint is not affiliated with or endorsed by Laravel. Laravel is a trademark of Laravel Holdings Inc. The Go gopher was designed by Renée French, under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

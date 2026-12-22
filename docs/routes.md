# Routes

Two analyzers check the routes that a `*routing.Router` of `go.laravel.com/routing` is given:

- `routetable` checks their paths. `laravel.New` compiles every route when the application boots, and one path that the framework can't read stops the boot. The analyzer reports that error before the program runs, in the framework's words.
- `builderresult` finds the [dropped results](#dropped-results) of functions that return a changed copy, such as `route.Middleware(auth.Authenticate{})` as a statement of its own. The framework gives no message for these.

## What it reports

In the examples, `route` is a `*routing.Router`, and `show` is a handler.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
route.Get("/users/user-{id}", show)
```

</td>
<td><code>"user-{id}" mixes text and a parameter: a parameter fills a whole segment, as in /users/{user}</code></td>
</tr>
<tr>
<td>

```go
route.Get("/users/{user-id}", show)
```

</td>
<td><code>"{user-id}" isn't a parameter: write {name}, {name?}, {name...}, or {name:field}, where name and field have letters, digits, and underscores</code></td>
</tr>
<tr>
<td>

```go
route.Get("/posts/{post?}/comments", show)
```

</td>
<td><code>only the last parameters of a path may be optional, and "comments" follows one</code></td>
</tr>
<tr>
<td>

```go
route.Redirect("/{path...}/edit", "/")
```

</td>
<td><code>"{path...}" matches the rest of the path, so it must come last</code></td>
</tr>
<tr>
<td>

```go
route.Prefix("/teams/{team}").Get("/{team}", show)
```

</td>
<td><code>the parameter "team" appears twice</code>. The prefixes written in the same expression are read with the path</td>
</tr>
<tr>
<td>

```go
route.Post("/users//new", show)
```

</td>
<td><code>a path can't have an empty segment</code></td>
</tr>
<tr>
<td>

```go
route.View("/about us", "about", nil)
```

</td>
<td><code>a route's path can't contain spaces</code></td>
</tr>
<tr>
<td>

```go
route.Handle("GET /metrics/{}", metrics)
```

</td>
<td><code>"{}" isn't a parameter: write {name}, {name?}, {name...}, or {name:field}, where name and field have letters, digits, and underscores</code>. The path is the text after the method</td>
</tr>
<tr>
<td>

```go
route.Prefix("/{team}/{team}").Fallback(show)
```

</td>
<td><code>the parameter "team" appears twice</code>. A fallback has its router's prefix as its path</td>
</tr>
</tbody>
</table>

It reads the path given to `Get`, `Post`, `Put`, `Patch`, `Delete`, `Options`, `Any`, `Match`, `Handle`, `View`, `Inertia`, `Redirect`, and `PermanentRedirect`, and the prefix of a `Fallback`.

A report is at the argument that holds the mistake, the path or a prefix. It leaves out the start of the framework's line, such as `routes/web.go:12: GET /admin/users/user-{id}:`. That line holds the whole path, and a routes function can't see the prefix of the router it is given, such as `/api`.

> [!NOTE]
> A path with a mistake has one under any prefix, so the analyzer reports it without knowing the prefix. It also reports it inside an `if`, or in a helper that is given the router: no application that registers the route boots.

> [!NOTE]
> The framework gives only the first mistake of a path, and so does the analyzer. When the prefix that it can't see has a mistake, or can't come before this path, such as one that holds a parameter of the same name, the framework may give that one first.

## When it stays silent

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
route.Get(path, show)
```

</td>
<td>The path isn't a constant.</td>
</tr>
<tr>
<td>

```go
team := route.Prefix("/{team}")
team.Get("/{team}", show)
```

</td>
<td>The prefix is in another expression. The path alone is fine.</td>
</tr>
<tr>
<td>

```go
route.Prefix("/{team}").Group(func(route *routing.Router) {
	route.Get("/{team}", show)
})
```

</td>
<td>The same, with a group.</td>
</tr>
<tr>
<td>

```go
route.Resource("user-{id}", routing.Resource{Index: show})
```

</td>
<td><code>Resource</code> and <code>Singleton</code> register several routes, one for each handler they are given. They aren't read yet.</td>
</tr>
<tr>
<td>

```go
route.Get("/users/user-{id}", nil)
```

</td>
<td>The framework rejects a route without a handler before it reads the path. That mistake isn't reported yet.</td>
</tr>
<tr>
<td>

```go
route.Get("/a/../b", show)
```

</td>
<td>The framework can read the path, and <code>http.ServeMux</code> then refuses it in words of its own.</td>
</tr>
</tbody>
</table>

The cases are in [`path.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/route/path/path.go) and [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/route/path/unsure.go).

## Dropped results

A router's `Middleware` doesn't change the router. It returns a new router with the middleware, and the old one stays as it was. When the program drops the new router, the routes registered after the call don't have the middleware, and nothing says so. `builderresult` reports each such call.

In the examples, `throttle` is a `middleware.Throttle`, and `r` is a `*web.Request`.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
route.Middleware(auth.Authenticate{})
route.Get("/admin", show)
```

</td>
<td><code>Middleware returns a new router and leaves the old one as it was, so this call has no effect: use the router it returns</code>. Anyone can open <code>/admin</code></td>
</tr>
<tr>
<td>

```go
_ = route.Prefix("/admin").Name("admin.")
```

</td>
<td><code>Name returns a new router and leaves the old one as it was, so this call has no effect: use the router it returns</code>. The report names the last call, whose result is dropped</td>
</tr>
<tr>
<td>

```go
throttle.WithKey("team:9")
```

</td>
<td><code>WithKey returns a new throttle and leaves the old one as it was, so this call has no effect: use the throttle it returns</code></td>
</tr>
<tr>
<td>

```go
view.Share(r, "team", team)
```

</td>
<td><code>Share returns a new request and leaves the old one as it was, so this call has no effect: use the request it returns</code></td>
</tr>
</tbody>
</table>

To fix a report, use the value that the call returns:

```go
admin := route.Middleware(auth.Authenticate{})
admin.Get("/admin", show)
```

A result is dropped when the call is a statement of its own, is assigned to `_`, or comes after `go` or `defer`. These are all the functions and methods of `routing`, `middleware`, `web`, and `view` that return a changed copy and do nothing else:

| Of | Functions and methods |
| --- | --- |
| `*routing.Router` | `Domain`, `JSON`, `Limits`, `Middleware`, `Name`, `Precognitive`, `Prefix`, `Timeout`, `Where`, `WithHead`, `Without` |
| `middleware.Throttle` | `Globally`, `WithBucket`, `WithKey`, `WithLimits` |
| `middleware.FeatureRequirement` | `For`, `Otherwise` |
| `web.Handler` | `Through`, `Within` |
| `*web.Request` | `WithHTTP` |
| `web` | `Capture`, `LogHandler` |
| `view` | `Share` |

The analyzer leaves this code alone:

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
route.Get("/admin", show).Middleware(auth.Authenticate{})
```

</td>
<td>This is the <code>Middleware</code> of a <code>*routing.Route</code>, which changes the route in place. So do the other methods of a route, and those of a <code>*web.Response</code>.</td>
</tr>
<tr>
<td>

```go
admin := route.Prefix("/admin")
_ = admin
```

</td>
<td>The result is kept in a variable. The analyzer doesn't look for a use of it.</td>
</tr>
<tr>
<td>

```go
prefix := route.Prefix
prefix("/admin")
```

</td>
<td>The call is through a variable, which may hold any function.</td>
</tr>
<tr>
<td>

```go
r.WithContext(ctx)
```

</td>
<td>It returns a copy too, but it panics for a nil context, so the call isn't without effect every time.</td>
</tr>
</tbody>
</table>

The functions of other packages that return a changed copy aren't checked yet, such as `Optional` and `OrSession` of `auth`'s `RequestGuard`.

The cases are in [`builder.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/route/builder/builder.go) and [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/route/builder/unsure.go).

## How it is checked

| Check | What it shows |
| --- | --- |
| [Fixtures](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/route) | The oracle compiles each route of [`path.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/route/path/path.go) with the framework, twice: as written, and under a prefix. Each report must be the framework's error both times, word for word, and a case without a report must not have one of these errors. |
| [The parser](https://github.com/mpyw/laravel-go-lint/blob/main/internal/route/uri/uri_test.go) | The analyzer reads a path with a copy of the framework's functions. A test compares the copy with the framework's source. |
| [Proofs](https://github.com/mpyw/laravel-go-lint/blob/main/proof/LaravelGoLint/Route/Path.lean) | A Lean model of the parser proves that a reported path is rejected under every prefix, and in the same words under a prefix that is fine and shares no parameter with it. A differential test holds the model to the Go code. |
| [Dropped results](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/oracle/builder_test.go) | The framework runs each case of [`builder.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/route/builder/builder.go). After a reported call it must answer requests as it does without the call. With the value that the call returns it must answer in another way. |
| [The list of functions](https://github.com/mpyw/laravel-go-lint/blob/main/internal/route/builder/builder_test.go) | A test compares the functions that `builderresult` reads, and their source, with the framework's. |
| [Controls](https://github.com/mpyw/laravel-go-lint/blob/main/scripts/controls.sh) | Each check above fails when a known bug is put in. |

The invariants are in [`INVARIANTS.md`](https://github.com/mpyw/laravel-go-lint/blob/main/proof/INVARIANTS.md), family R.

## What is still planned

- Route parameters not given as name/value pairs
- The paths of `Resource` and `Singleton`
- Two routes that conflict in `http.ServeMux`
- A route name used twice
- A route name or parameter that the route table lacks

The plan is in [mpyw/laravel-go-lint#7](https://github.com/mpyw/laravel-go-lint/issues/7), which lists every planned check, in order of value.

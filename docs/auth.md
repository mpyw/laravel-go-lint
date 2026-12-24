# Authentication and authorization

Two mistakes with `go.laravel.com/auth` are checked today: a login that is looked up by a column that isn't there, by one of the [model analyzers](models.md), and a logged-in user that is read as a type that can't be one.

| Analyzer | Reports |
| --- | --- |
| [`modelcolumn`](#modelcolumn) | A `Username` of `auth.ModelUsers` that names a column the user model lacks |
| [`authuser`](#authuser) | A read of the logged-in user, such as `r.User[models.Team]()`, as a type that no guard can log in |

An `auth.ModelUsers` finds the user of a login by the column that its `Username` names, or by `email`. When the user model has no such column, the first login panics.

In the examples, `r` is a `*web.Request`, and `channel` is the `*routing.Channels` that `Routes.Channels` gets. They use `Member`, a user type, and `Accounts`, a provider that embeds `auth.ModelUsers`, from [`testdata/auth/column`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/auth/column/column.go). Each report is the output of `laravelgolint` on the example:

```go
type Member struct {
	ID      int64
	Handle  string
	Email   string
	Options string
	Address models.Address `db:",embed"`
}

type Accounts struct {
	Note string
	auth.ModelUsers[Member]
}
```

## What it reports

### modelcolumn

The analyzer reads a value that is written where the framework gets it: given to `laravel.Users`, or with `FindForLogin` called on it. The report is the panic of `FindForLogin`, in the framework's words. The rules for the column are those of [`Where`](models.md#modelcolumn), which `FindForLogin` calls.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
_ = laravel.Users[Member](
	auth.ModelUsers[Member]{Username: "login"},
)
```

</td>
<td><code>Member has no column "login": its columns are id, handle, email, options, address_street, address_city</code></td>
</tr>
<tr>
<td>

```go
_ = laravel.Users[Member](
	Accounts{Username: "handel"},
)
```

</td>
<td><code>Member has no column "handel": its columns are id, handle, email, options, address_street, address_city (did you mean "handle"?)</code>. A type that embeds <code>auth.ModelUsers</code> is read too, unless it has a <code>FindForLogin</code> of its own</td>
</tr>
<tr>
<td>

```go
_, _ = auth.ModelUsers[Member]{
	Username: "settings->login",
}.FindForLogin(ctx, login)
```

</td>
<td><code>Member has no column "settings": its columns are id, handle, email, options, address_street, address_city</code>. A JSON path is checked by its column</td>
</tr>
<tr>
<td>

```go
_ = laravel.Users[Member](
	auth.ModelUsers[Member]{Username: "address"},
)
```

</td>
<td><code>Member's address is a models.Address, which spans the columns address_*, but it was given a string</code>. A login is a string, so it can't match an embedded struct</td>
</tr>
</tbody>
</table>

### authuser

`auth.User`, `r.User`, and the functions that check an ability for the logged-in user take any type. A guard, which is what `auth.Session`, `auth.Via`, and `auth.WithUser` give a request, logs in only an `auth.Authenticatable`. The compiler holds those three to it, but not the code that reads the user. So the usual mistake is a user model whose auth methods have pointer receivers, or an ability of something other than a user.

Such a read panics each time, for a guest too. The framework says one thing on a route without a guard, such as `web: GET /teams has no authentication for models.Team`, and another on one with a guard, such as `web: GET /teams logs in models.User, not models.Team`. Neither says that no guard can help, so the report is in the linter's own words.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
type Customer struct{ ID int64 }

func (c *Customer) AuthIdentifier() string {
	return strconv.FormatInt(c.ID, 10)
}
func (c *Customer) AuthPassword() string      { return "" }
func (c *Customer) AuthRememberToken() string { return "" }

customer := r.User[Customer]()
_ = customer
```

</td>
<td><code>Request.User[requests.Customer] panics on every call, since no guard can log in a user of that type: only *requests.Customer implements auth.Authenticatable, so give its auth methods value receivers</code></td>
</tr>
<tr>
<td>

```go
type Team struct{ ID int64 }

func ManageTeam(owner int64) auth.Ability[Team] {
	return func(_ context.Context, team *Team) error {
		return auth.Allow(team.ID == owner)
	}
}

if err := auth.Authorize(r, ManageTeam(1)); err != nil {
	return
}
```

</td>
<td><code>auth.Authorize[requests.Team] panics on every call, since no guard can log in a user of that type: it doesn't implement auth.Authenticatable (missing method AuthIdentifier); for a subject that isn't the logged-in user, call auth.AuthorizeFor</code>. <code>auth.Can</code> and the <code>Allowed</code> method of an ability are read too</td>
</tr>
<tr>
<td>

```go
user := auth.User[any](ctx)
_ = user
```

</td>
<td><code>auth.User[interface {}] panics on every call, since no guard can log in a user of that type: it doesn't implement auth.Authenticatable (missing method AuthIdentifier)</code>. The framework compares the types, so an interface isn't the type of any user</td>
</tr>
<tr>
<td>

```go
type Clerk struct{ Member }

func (c Clerk) AuthIdentifier() int64 { return c.ID }

clerk := auth.User[Clerk](ctx)
_ = clerk
```

</td>
<td><code>auth.User[requests.Clerk] panics on every call, since no guard can log in a user of that type: it doesn't implement auth.Authenticatable (wrong type for method AuthIdentifier)</code></td>
</tr>
<tr>
<td>

```go
type Team struct{ ID int64 }

channel.Private("teams.{team}",
	func(r *web.Request, team *Team) (bool, error) {
		return true, nil
	})
```

</td>
<td><code>Channels.Private[requests.Team] panics on every subscription, since no guard can log in a user of that type: it doesn't implement auth.Authenticatable (missing method AuthIdentifier)</code>. So does <code>Channels.Presence</code></td>
</tr>
</tbody>
</table>

A use of such a function that isn't a call, as in `read := auth.User[Team]`, is reported too.

## When it stays silent

### Silent cases of `modelcolumn`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
_ = auth.Session[Member]{Username: "login"}
```

</td>
<td>The framework uses it as a column only when <code>Options.Users</code> has no provider for <code>Member</code>. With one, it is only the form field that a failed login is reported on. The options are most often in another function or package, so the analyzer can't tell</td>
</tr>
<tr>
<td>

```go
type Active struct {
	auth.ModelUsers[Member]
}

func (Active) FindForLogin(context.Context, string) (*Member, error) {
	return nil, nil
}

_ = laravel.Users[Member](
	Active{auth.ModelUsers[Member]{Username: "login"}},
)
```

</td>
<td>The type finds the user of a login itself, so <code>Username</code> means what the type makes of it</td>
</tr>
<tr>
<td>

```go
users := auth.ModelUsers[Member]{Username: "login"}
_ = laravel.Users[Member](users)
```

</td>
<td>The value is in a variable, which other code may change. The result of a function isn't read either</td>
</tr>
<tr>
<td>

```go
_, _ = auth.ModelUsers[Member]{
	Username: "login",
}.Find(ctx, "1")
```

</td>
<td>Only <code>FindForLogin</code> reads <code>Username</code></td>
</tr>
<tr>
<td>

```go
_ = laravel.Users[Member](
	auth.ModelUsers[Member]{Username: column},
)
```

</td>
<td>The name isn't a constant</td>
</tr>
<tr>
<td>

```go
_ = laravel.Users[Member](
	auth.ModelUsers[Member]{Username: "profiles.login"},
)
```

</td>
<td>The column is another table's. The framework leaves those to the database</td>
</tr>
<tr>
<td>

```go
func Login[U auth.Authenticatable](ctx context.Context) {
	auth.ModelUsers[U]{Username: "login"}.
		FindForLogin(ctx, "a")
}
```

</td>
<td><code>U</code> is a type parameter, so the model depends on the caller</td>
</tr>
</tbody>
</table>

A provider that wraps an `auth.Users` rather than an `auth.ModelUsers` isn't read, and neither is a user type that is a generic instance or a join row.

An empty `Username` means `email`. A user model without an `email` column isn't reported yet.

### Silent cases of `authuser`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
user := r.User[*Member]()
_ = user
```

</td>
<td>This is most often a mistake: a route with <code>auth.Session[Member]</code> panics. But <code>auth.Via</code> can log in a <code>*Member</code> too, so the analyzer needs the whole program to tell</td>
</tr>
<tr>
<td>

```go
type Admin struct{ Member }

admin := auth.User[Admin](ctx)
_ = admin
```

</td>
<td><code>Admin</code> can be logged in. It panics on a route that logs in a <code>Member</code>, which is most often in another package</td>
</tr>
<tr>
<td>

```go
func Current[U any](ctx context.Context) *U {
	return auth.User[U](ctx)
}
```

</td>
<td><code>U</code> is a type parameter, so the type depends on the caller</td>
</tr>
<tr>
<td>

```go
type Team struct{ ID int64 }

func ManageTeam(owner int64) auth.Ability[Team] {
	return func(_ context.Context, team *Team) error {
		return auth.Allow(team.ID == owner)
	}
}

err := auth.AuthorizeFor(ctx, &Team{ID: 1}, ManageTeam(1))
_ = err
```

</td>
<td><code>auth.AuthorizeFor</code> and <code>auth.Allows</code> are given their subject, and read no guard</td>
</tr>
</tbody>
</table>

An ability that a template checks with `can`, or that is in another interface, isn't read either. Nor is a type whose text in the framework's messages isn't known, such as `Box[struct{ ID int64 }]`, or one declared in a generic function. `middleware.RequireFeature` reads the logged-in user as the scope of its flag, unless `For` gives another, and isn't checked yet. The cases are in [`user.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/auth/user/user.go) and [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/auth/user/unsure.go).

## How it is checked

The cases of `modelcolumn` are in [`column.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/auth/column/column.go), which the oracle runs against the framework, and [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/auth/column/unsure.go). For each provider, the oracle builds an application and checks a login in a request.

The oracle runs each case of `authuser` in three requests: without a guard, as a guest, and as a logged-in user. One with a report must panic in all three, on the type that the report names. One without a report must not panic when there is a guard. [A test](https://github.com/mpyw/laravel-go-lint/blob/main/internal/auth/usertype/usertype_test.go) holds the list of functions that read the user to the framework's source.

The checks every area has are in [How it is checked](../README.md#how-it-is-checked).

## What is still planned

- `auth.Session[U]` where there is no session
- `Authenticate`, `RedirectIfAuthenticated`, or `RequireVerifiedEmail` before any guard
- `RequireVerifiedEmail` when no guarded user type implements `auth.MustVerifyEmail`
- Auth read with a user type that no guard of the program logs in
- The `Username` of `auth.Session`, when `Options.Users` is visible

The plan is in [mpyw/laravel-go-lint#6](https://github.com/mpyw/laravel-go-lint/issues/6), which lists every planned check, in order of value.

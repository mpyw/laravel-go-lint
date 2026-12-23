# Authentication and authorization

One mistake of `go.laravel.com/auth` is checked today, by one of the [model analyzers](models.md).

| Analyzer | Reports |
| --- | --- |
| [`modelcolumn`](#modelcolumn) | A `Username` of `auth.ModelUsers` that names a column the user model lacks |

An `auth.ModelUsers` finds the user of a login by the column that its `Username` names, or by `email`. When the user model has no such column, the first login panics.

The examples below use `Member`, a user type, and `Accounts`, a provider that embeds `auth.ModelUsers`, from [`testdata/auth/column`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/auth/column/column.go). Each report is the output of `laravelgolint` on the example:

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

## When it stays silent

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

The cases are in [`column.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/auth/column/column.go), which the oracle runs against the framework, and [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/auth/column/unsure.go). For each provider, the oracle builds an application and checks a login in a request. The checks every area has are in [How it is checked](../README.md#how-it-is-checked).

## What is still planned

- An auth user type that isn't `auth.Authenticatable`
- `auth.Session[U]` where there is no session
- `Authenticate`, `RedirectIfAuthenticated`, or `RequireVerifiedEmail` before any guard
- `RequireVerifiedEmail` when no guarded user type implements `auth.MustVerifyEmail`
- Auth read with a user type that no guard logs in
- The `Username` of `auth.Session`, when `Options.Users` is visible

The plan is in [mpyw/laravel-go-lint#6](https://github.com/mpyw/laravel-go-lint/issues/6), which lists every planned check, in order of value.

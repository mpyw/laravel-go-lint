# Services

The types of an application's services are checked today. The other checks are [planned](#what-is-still-planned).

| Analyzer | Reports |
| --- | --- |
| [`servicetype`](#servicetype) | [Services](#services-of-another-type) that `laravel.BuildServices` keeps as a pointer to the pointer that `laravel.ServicesOf` asks for |

## What it reports

| Label | What happens |
| --- | --- |
| ❌ | The code fails when it runs: a panic, an error, an error response, or a boot that stops |
| ⚠️ | Nothing fails, but the result is wrong |

Each example is a diff. The code with the `-` lines has the report, and the code with the `+` lines has none.

### servicetype

#### Services of another type

`laravel.ServicesOf[T]` finds only services whose type is exactly `T`, so a `Services` and a `*Services` are two types. `laravel.BuildServices` keeps a pointer to what its function returns. A `New` that returns a `*Services` therefore gives the application a `**Services`, and `laravel.ServicesOf[*Services]` panics. The fix is a `New` that returns a `Services`. `From` stays as it is.

The framework says that the application has no services of the type, and to build them, though the application does build them. So the report is in the analyzer's own words.

> [!NOTE]
> Fixed in the framework by [7efd02d](https://github.com/laravel/go-framework/commit/7efd02d63b3a1ea2e82b9f3b5d88d04fb82fce27), and not released yet. v0.5.0 still has the bug.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Services struct{}

-func New(*config.Env, *laravel.App) *Services {
-	return &Services{}
+func New(*config.Env, *laravel.App) Services {
+	return Services{}
 }

 func From(ctx context.Context) *Services {
 	return laravel.ServicesOf[*Services](ctx)
 }

 laravel.New(laravel.Options{
 	Services: laravel.BuildServices(New),
 })
```

</td>
<td>❌ <code>laravel.ServicesOf[*requests.Services] panics, since laravel.BuildServices makes a pointer of what New returns, which is one already: declare New to return requests.Services</code></td>
</tr>
</tbody>
</table>

The report is at `laravel.BuildServices`. The code that asks is often in another package, such as the `From` function of a `services` package. The analyzer finds it in the package that builds the services and in those that the package imports itself.

It assumes that the code that asks runs in the application that builds these services. It doesn't see a registration in a package that is imported only indirectly.

## When it stays silent

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
type Services struct{}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
```

</td>
<td>No registration is in sight. Another package may register the services, and nothing tells which application runs this code.</td>
</tr>
<tr>
<td>

```go
type Services interface{ Charge(cents int) error }

func New(*config.Env, *laravel.App) Services {
	return nil
}

func From(ctx context.Context) Services {
	return laravel.ServicesOf[Services](ctx)
}

laravel.New(laravel.Options{
	Services: laravel.BuildServices(New),
})
```

</td>
<td>The application holds a <code>*Services</code>, which isn't a <code>Services</code>, so this most often panics too. But any other service with the interface's methods would be found.</td>
</tr>
<tr>
<td>

```go
type Quotes struct{}

func (q Quotes) Register(app *laravel.Registrar) error {
	app.Services(q)

	return nil
}

func From(ctx context.Context) *Quotes {
	return laravel.ServicesOf[*Quotes](ctx)
}
```

</td>
<td>The application holds a <code>Quotes</code>, so this panics too. The analyzer reports only <code>laravel.BuildServices</code>.</td>
</tr>
<tr>
<td>

```go
type Services struct{}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

laravel.New(laravel.Options{
	Services: func(*config.Env, *laravel.App) any {
		return Services{}
	},
})
```

</td>
<td>This panics too. The analyzer doesn't read what a function of your own returns.</td>
</tr>
</tbody>
</table>

It is silent too when it sees another registration, in the package or in one that it imports, that is of the type asked for or that may be, such as `app.Services(v)` with an `any`. The code that asks may then run in another application. The same holds when something asks for the pointer to the pointer.

Two common ways to write `laravel.Options.Services` silence it for the package and for those that import it directly: a plain function, and a `laravel.BuildServices(New)` that is kept in a variable first.

The cases are in [`registered.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/app/registered/registered.go), [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/app/registered/unsure/unsure.go), and [`loose`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/app/registered/loose).

## What is still planned

- `ServicesOf[T]` for a type that nothing in the program registers, such as that of a package that isn't installed

The plan is in [mpyw/laravel-go-lint#11](https://github.com/mpyw/laravel-go-lint/issues/11), which lists every planned check, in order of value.

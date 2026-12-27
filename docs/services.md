# Services

The types of an application's services are checked.

| Analyzer | Reports |
| --- | --- |
| [`servicetype`](#servicetype) | [Services](#services-of-another-type) that an application keeps as another type than `laravel.ServicesOf` asks for |

## What it reports

| Label | What happens |
| --- | --- |
| ❌ | The code fails when it runs: a panic, an error, an error response, or a boot that stops |
| ⚠️ | Nothing fails, but the result is wrong |

Each example is a diff. The code with the `-` lines has the report, and the code with the `+` lines has none.

### servicetype

#### Services of another type

`laravel.ServicesOf[T]` finds only services whose type is exactly `T`, so a `Services` and a `*Services` are two types. `laravel.BuildServices(New)` keeps a struct as a pointer: a `*Services`, whether `New` returns a `Services` or a `*Services`. So `laravel.ServicesOf[Services]` panics. When `New` returns an interface, `BuildServices` keeps that interface, and `laravel.ServicesOf` takes it without a `*`.

Without `laravel.BuildServices`, the application keeps exactly what your function returns, so a function that returns a `Services` needs `laravel.ServicesOf[Services]`.

The framework's message for a struct has two fixes. Its second, to register a `Services`, doesn't help with `laravel.BuildServices`, so a hint in parentheses names the one that does.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Services struct{}

 func New(*config.Env, *laravel.App) *Services {
 	return &Services{}
 }

-func From(ctx context.Context) Services {
-	return laravel.ServicesOf[Services](ctx)
+func From(ctx context.Context) *Services {
+	return laravel.ServicesOf[*Services](ctx)
 }

 laravel.New(laravel.Options{
 	Services: laravel.BuildServices(New),
 })
```

</td>
<td>❌ <code>the application has services of type *requests.Services, not requests.Services: pass *requests.Services to laravel.ServicesOf, or register requests.Services instead (change laravel.ServicesOf: laravel.BuildServices always keeps a pointer)</code></td>
</tr>
<tr>
<td>

```diff
 type Services interface{ Charge(cents int) error }

 func New(*config.Env, *laravel.App) Services {
 	return nil
 }

-func From(ctx context.Context) *Services {
-	return laravel.ServicesOf[*Services](ctx)
+func From(ctx context.Context) Services {
+	return laravel.ServicesOf[Services](ctx)
 }

 laravel.New(laravel.Options{
 	Services: laravel.BuildServices(New),
 })
```

</td>
<td>❌ <code>the application has no services of type *requests.Services: build them in laravel.Options.Services, or install the package that registers them in laravel.Options.Packages (pass requests.Services to laravel.ServicesOf, not a pointer to it)</code></td>
</tr>
</tbody>
</table>

A function without `laravel.BuildServices` is reported only in a program, package `main`:

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Services struct{ Currency string }

 func From(ctx context.Context) *Services {
 	return laravel.ServicesOf[*Services](ctx)
 }

 func currency(r *web.Request) *web.Response {
 	return web.Text(From(r).Currency)
 }

 laravel.New(laravel.Options{
 	Services: func(*config.Env, *laravel.App) any {
-		return Services{Currency: "EUR"}
+		return &Services{Currency: "EUR"}
 	},
 })
```

</td>
<td>❌ <code>the application has services of type main.Services, not *main.Services: pass main.Services to laravel.ServicesOf, or register *main.Services instead</code></td>
</tr>
</tbody>
</table>

`laravel.BuildServices(New)` is the usual way to write this, and it can't make this mistake.

When the function is in another package, the report is at the `main` function, and ends with the place, such as `(returned at example.com/app/bootstrap/app.go:36)`. There the analyzer sees every package of the program.

The report on `laravel.BuildServices` is at its call. The code that asks is often in another package, such as the `From` function of a `services` package. The analyzer finds it in the package that builds the services and in those that the package imports itself.

For `laravel.BuildServices`, it assumes that the code that asks runs in the application that builds these services. It doesn't see a registration in a package that is imported only indirectly.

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

func From(ctx context.Context) Services {
	return laravel.ServicesOf[Services](ctx)
}
```

</td>
<td>No registration is in sight. Another package may register the services, and nothing tells which application runs this code.</td>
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
<td>The application holds a <code>Quotes</code>, so this panics too. The analyzer reports only <code>laravel.Options.Services</code>.</td>
</tr>
<tr>
<td>

```go
type Services struct{}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

laravel.New(laravel.Options{
	Services: func(_ *config.Env, app *laravel.App) any {
		if app.Config().App.Debug {
			return nil
		}

		return Services{}
	},
})
```

</td>
<td>This panics too. The analyzer reads a function of your own only when each <code>return</code> has the same type. It is also silent on one that returns an <code>any</code> or another interface, that names its result, or that is kept in a variable.</td>
</tr>
</tbody>
</table>

It is silent too when it sees another registration, in the package or in one that it imports, that is of the type asked for or that may be, such as `app.Services(v)` with an `any`. The code that asks may then run in another application. The same holds when something asks for the pointer to the pointer.

In a program, it is silent on a plain function in these cases too:

- The program sets `laravel.Options.Services` in more than one place, as for a second application.
- Nothing in the program calls the function that asks, or only a test does.
- The function that asks calls `recover`, as one that checks whether a package is installed.
- `main` names nothing that holds the options.

Two common ways to write `laravel.Options.Services` silence the report on `laravel.BuildServices` for the package and for those that import it directly: a plain function, and a `laravel.BuildServices(New)` that is kept in a variable first.

The cases are in [`registered.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/app/registered/registered.go), [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/app/registered/unsure/unsure.go), [`loose`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/app/registered/loose), and [`plainly`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/app/plainly).

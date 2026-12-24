# Application, config and console

Work that runs later, the types of services, and the prompts of a command are checked today. The other checks are [planned](#what-is-still-planned).

| Analyzer | Reports |
| --- | --- |
| [`backgroundctx`](#backgroundctx) | [Background work](#work-that-uses-the-request) that runs a query or an HTTP request with the request that started it, which fails once the response is sent, [work after a commit](#work-that-uses-a-transaction-that-has-ended) that uses the transaction, and [cleanup](#cleanup-that-uses-the-request) that uses the request |
| [`servicetype`](#servicetype) | [Services](#services-of-another-type) that `laravel.BuildServices` keeps as a pointer to the pointer that `laravel.ServicesOf` asks for |
| [`consoleprompt`](#consoleprompt) | [Defaults and checks](#a-default-or-a-check-of-another-type) of another type than a prompt's answer, and [a default of a search](#a-default-of-a-search) |

## What it reports

In the examples, `r` is the `*web.Request` of a handler, `order` is a model, `url` is a string, and `c` is the `*console.Console` of a command.

Each example is a diff. The code with the `-` lines has the report, and the code with the `+` lines has none.

### backgroundctx

#### Work that uses the request

Laravel cancels a request's context when it has sent the response. Background work gets a `ctx` of its own, with the same values and without that end. Work that uses `r` instead passes when it is faster than the response, and fails with `context canceled` when it isn't. The visitor has the response by then, so only the log shows it.

`r.Background`, `laravel.Background`, and `cache.Flexible` run work after the response. `cache.Flexible` does so only when it refreshes an old value. With `r`, that refresh may fail, and the old value stays.

The framework says nothing about the mistake, so the report is in the analyzer's own words.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 r.Background(func(ctx context.Context) error {
-	return model.Create(r, &order)
+	return model.Create(ctx, &order)
 })
```

</td>
<td><code>r is canceled once the response is sent, and this work may still run then, so model.Create fails: use ctx instead</code></td>
</tr>
<tr>
<td>

```diff
-laravel.Background(r, func(context.Context) error {
-	_, err := httpclient.Post(r.Context(), url)
+laravel.Background(r, func(ctx context.Context) error {
+	_, err := httpclient.Post(ctx, url)

 	return err
 })
```

</td>
<td><code>r.Context() is canceled once the response is sent, and this work may still run then, so httpclient.Post fails: use the context that the function is given instead</code></td>
</tr>
<tr>
<td>

```diff
 func orderShipped(ctx context.Context, url string) error {
 	_, err := httpclient.Post(ctx, url)

 	return err
 }

 r.Background(func(ctx context.Context) error {
-	return orderShipped(r, url)
+	return orderShipped(ctx, url)
 })
```

</td>
<td><code>r is canceled once the response is sent, and this work may still run then, so httpclient.Post in requests.orderShipped fails: use ctx instead</code></td>
</tr>
<tr>
<td>

```diff
 cache.Flexible(r, "orders", time.Minute, time.Hour,
 	func(ctx context.Context) (int, error) {
-		return model.Query[Order]().Count(r)
+		return model.Query[Order]().Count(ctx)
 	})
```

</td>
<td><code>r is canceled once the response is sent, and this work may still run then, so model.Builder.Count fails: use ctx instead</code></td>
</tr>
<tr>
<td>

```diff
 r.Background(func(ctx context.Context) error {
 	return db.Transaction(ctx, func(tx context.Context) error {
-		return model.Create(r, &order)
+		return model.Create(tx, &order)
 	})
 })
```

</td>
<td><code>r is canceled once the response is sent, and this work may still run then, so model.Create fails: use tx instead</code></td>
</tr>
</tbody>
</table>

The analyzer reports `r`, `r.Context()`, and a variable that starts as one of them, given to a function of `db`, `model`, or `httpclient` that takes a context and returns an error. It follows them into the functions of your own packages.

It assumes two things. The function that starts the work doesn't wait for it. And the `r` that a function is given has the context that Laravel cancels, not one that the caller made with `context.WithoutCancel`.

#### Work that uses a transaction that has ended

`db.AfterCommit` and `laravel.Background` run their function after the commit when their context is a transaction's. A query with that context then fails each time. The function's own `ctx` is outside the transaction, and works. A rollback drops the work.

The report is in the framework's words. The work already runs after the commit, so the fix is to use its own `ctx`. `db.Outside(tx)`, which the words offer too, is still canceled with the `r` that opened the transaction, so it can fail once the response is sent.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 db.Transaction(r, func(tx context.Context) error {
 	laravel.Background(tx, func(ctx context.Context) error {
-		return model.Create(tx, &order)
+		return model.Create(ctx, &order)
 	})

 	return nil
 })
```

</td>
<td><code>the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db.Outside(ctx), or run it after the commit with db.AfterCommit</code></td>
</tr>
<tr>
<td>

```diff
 db.Transaction(r, func(tx context.Context) error {
 	return db.AfterCommit(tx, func(ctx context.Context) error {
-		_, err := db.Table("orders").Count(tx)
+		_, err := db.Table("orders").Count(ctx)

 		return err
 	})
 })
```

</td>
<td><code>the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db.Outside(ctx), or run it after the commit with db.AfterCommit</code></td>
</tr>
</tbody>
</table>

In a nested transaction, the work waits for the outermost commit, so the context of each transaction around it is over.

#### Cleanup that uses the request

`r.AfterResponse` runs its function after Laravel has canceled the request's context. A query or an HTTP request with `r` fails there each time, with `context canceled`. The function is given no context and returns no error, so nothing shows the failure unless the function does. `context.WithoutCancel(r)` works there. So does `r.Background` in place of `r.AfterResponse`: it gives its function a `ctx` that works, and logs the error that the function returns.

The report is in the analyzer's own words.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 r.AfterResponse(func() {
-	_ = model.Create(r, &order)
+	_ = model.Create(context.WithoutCancel(r), &order)
 })
```

</td>
<td><code>r is canceled before this function runs, so model.Create fails: use context.WithoutCancel(r) instead</code></td>
</tr>
</tbody>
</table>

### servicetype

#### Services of another type

`laravel.ServicesOf[T]` finds only services whose type is exactly `T`, so a `Services` and a `*Services` are two types. `laravel.BuildServices` keeps a pointer to what its function returns. A `New` that returns a `*Services` therefore gives the application a `**Services`, and `laravel.ServicesOf[*Services]` panics. The fix is a `New` that returns a `Services`. `From` stays as it is.

The framework says that the application has no services of the type, and to build them, though the application does build them. So the report is in the analyzer's own words.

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
<td><code>laravel.ServicesOf[*requests.Services] panics, since New returns a pointer and laravel.BuildServices adds another, which makes a **requests.Services: declare New to return requests.Services, not *requests.Services</code></td>
</tr>
</tbody>
</table>

The report is at `laravel.BuildServices`. The code that asks is often in another package, such as the `From` function of a `services` package. The analyzer finds it in the package that builds the services and in those that the package imports itself.

It assumes that the code that asks runs in the application that builds these services. It doesn't see a registration in a package that is imported only indirectly.

### consoleprompt

#### A default or a check of another type

A prompt of a command returns an error each time, before it asks, when a default isn't of the type of its answers, or when `console.Validate` has a function of another type. The answers of `Ask`, `Secret`, `Choice`, and `MultiChoice` are strings. Those of the others have the type of the values of their items.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-c.Ask(ctx, "Which port?", console.Default(8080))
+c.Ask(ctx, "Which port?", console.Default("8080"))
```

</td>
<td><code>the default 8080 of the prompt "Which port?" is a int, but its answers are string</code></td>
</tr>
<tr>
<td>

```diff
 type Env string

 c.Select(ctx, "Where?", []console.Item[Env]{
 	{Value: "production"},
 	{Value: "staging"},
-}, console.Default("staging"))
+}, console.Default(Env("staging")))
```

</td>
<td><code>the default staging of the prompt "Where?" is a string, but its answers are requests.Env</code></td>
</tr>
<tr>
<td>

```diff
 c.MultiChoice(ctx, "Which?", []string{"1", "2"},
-	console.Defaults(1, "2"))
+	console.Defaults("1", "2"))
```

</td>
<td><code>the default 1 of the prompt "Which?" is a int, but its answers are string</code></td>
</tr>
<tr>
<td>

```diff
 c.Ask(ctx, "Which port?",
-	console.Validate(func(port int) error {
+	console.Validate(func(port string) error {
 		return nil
 	}))
```

</td>
<td><code>the prompt "Which port?" validates its answers as int, but they're string</code></td>
</tr>
</tbody>
</table>

#### A default of a search

The results of a `Search` come from its function, so it takes no default. A prompt that needs one can be a `Select`.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func find(context.Context, string) ([]console.Item[int], error) {
 	return nil, nil
 }

-c.Search(ctx, "Which user?", find, console.Default(1))
+c.Search(ctx, "Which user?", find)
```

</td>
<td><code>the search prompt "Which user?" doesn't accept a default</code></td>
</tr>
</tbody>
</table>

## When it stays silent

### Silent cases of `backgroundctx`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
r.Background(func(ctx context.Context) error {
	r := r.WithContext(ctx)

	return model.Create(r, &order)
})
```

</td>
<td>This is right. The new <code>r</code> has the context of the work.</td>
</tr>
<tr>
<td>

```go
r.Background(func(ctx context.Context) error {
	order.Path = r.URL.Path + r.PathValue("id")

	return model.Create(ctx, &order)
})
```

</td>
<td>What the request holds is still there after the response. Its body and its uploads aren't, and a read of those isn't reported.</td>
</tr>
<tr>
<td>

```go
func announce(ctx context.Context, url string) {
	laravel.Background(ctx, func(context.Context) error {
		_, err := httpclient.Post(ctx, url)

		return err
	})
}
```

</td>
<td>A handler may call this function, which is a mistake, or a command, which waits for its background work before it ends <code>ctx</code>. The analyzer can't tell.</td>
</tr>
<tr>
<td>

```go
r.Background(func(ctx context.Context) error {
	return cache.Put(r, "shipped", true, time.Hour)
})
```

</td>
<td>The store decides. The memory store works with a canceled context, and the database store doesn't. A queue and a mailer depend on the configuration in the same way.</td>
</tr>
<tr>
<td>

```go
db.AfterCommit(r, func(ctx context.Context) error {
	return model.Create(r, &order)
})
```

</td>
<td>This runs before the response, as the function of <code>laravel.OnFinish</code> does.</td>
</tr>
<tr>
<td>

```go
db.Transaction(r, func(tx context.Context) error {
	r.Background(func(ctx context.Context) error {
		return model.Create(tx, &order)
	})

	return nil
})
```

</td>
<td><code>r</code> has no transaction, so this work starts at once. It passes when it is faster than the commit. The function of a <code>cache.Flexible</code> in a transaction doesn't wait for the commit either.</td>
</tr>
<tr>
<td>

```go
work := func(ctx context.Context) error {
	return model.Create(r, &order)
}
r.Background(work)
```

</td>
<td>Only a function literal in the call is read.</td>
</tr>
</tbody>
</table>

It is silent too on a method called through an interface, on an `r` that the function assigns, and on a context derived from the request's, such as one of `log.With(r, ...)`. In a transaction that `r` opens, [`dbtransaction`](database.md#dbtransaction) reports most uses of that `r` in the function of a `cache.Flexible` or an `r.AfterResponse`, and this analyzer reports only the others. A query with a transaction's context has a report only when it is written in the call, from `db.Table` or `model.Query`, since `On` may give it another connection.

The cases are in [`background`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/app/background) and [`outlived`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/app/outlived).

### Silent cases of `servicetype`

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

### Silent cases of `consoleprompt`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
port := 8080
c.Ask(ctx, "Which port?", console.Default(port))
```

</td>
<td>This fails too. The message holds the default and the question, so the analyzer reads only constants.</td>
</tr>
<tr>
<td>

```go
validate := console.Validate(func(port int) error {
	return nil
})
c.Ask(ctx, "Which port?", validate)
```

</td>
<td>This fails too. Only the options written in the call are read.</td>
</tr>
<tr>
<td>

```go
func ask(ctx context.Context, c *console.Console, last console.Option) {
	c.Ask(ctx, "Which port?", console.Default(8080), last)
}
```

</td>
<td>The last default counts, and <code>last</code> may be one.</td>
</tr>
<tr>
<td>

```go
c.Choice(ctx, "Where?", []string{"production", "staging"},
	console.Default("stage"))
```

</td>
<td>This fails too, since the default isn't one of the choices. The check is planned.</td>
</tr>
</tbody>
</table>

The cases are in [`prompted.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/app/prompted/prompted.go) and [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/app/prompted/unsure.go).

## How it is checked

| Check | What it shows |
| --- | --- |
| [Background work](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/app/background) | The oracle sends a request to each case, and holds its work until the response is sent. Each work with a report must then fail with `context canceled`, and each without one must pass. |
| [Work after a commit](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/app/outlived) | The oracle commits the transaction of each case. Each work with a report must then fail with the framework's words, and each without one must pass. |
| [Services](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/app/registered) | The oracle builds an application with each case, and asks it for the services. Each with a report must panic, and hold services of the type that the report names. Each without one must not panic. |
| [Prompts](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/app/prompted) | The oracle runs each prompt. One with a report must return the error in the report's words, and one without must not return such an error. |
| [Controls](https://github.com/mpyw/laravel-go-lint/blob/main/scripts/controls.sh) | Each check above fails when a known bug is put in. |

The invariants are in [`INVARIANTS.md`](https://github.com/mpyw/laravel-go-lint/blob/main/proof/INVARIANTS.md), families O and M.

## What is still planned

- `ServicesOf[T]` for a type that nothing in the program registers, such as that of a package that isn't installed
- A checked feature flag that is not registered
- A menu whose default isn't one of its choices
- An optional command method with the wrong signature, which Laravel ignores

The plan is in [mpyw/laravel-go-lint#11](https://github.com/mpyw/laravel-go-lint/issues/11), which lists every planned check, in order of value.

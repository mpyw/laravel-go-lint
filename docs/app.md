# Application, config and console

Work that runs later, the types of services, the prompts, the methods, and the markup of a command, memoized functions, writes to what every request shares, the keys and values of a log, and the middleware added beside a default one are checked today. The other checks are [planned](#what-is-still-planned).

| Analyzer | Reports |
| --- | --- |
| [`backgroundctx`](#backgroundctx) | [Background work](#work-that-uses-the-request) that runs a query or an HTTP request with the request that started it, which fails once the response is sent, [work after a commit or after the handler](#work-that-uses-a-transaction-that-has-ended) that uses the transaction, [cleanup](#cleanup-that-uses-the-request) that uses the request, and [work](#work-that-uses-a-canceled-context), or a stream of an agent, that uses a context after its `defer cancel()` |
| [`servicetype`](#servicetype) | [Services](#services-of-another-type) that `laravel.BuildServices` keeps as a pointer to the pointer that `laravel.ServicesOf` asks for |
| [`consoleprompt`](#consoleprompt) | [Defaults and checks](#a-default-or-a-check-of-another-type) of another type than a prompt's answer, and [a default of a search](#a-default-of-a-search) |
| [`consolecommand`](#consolecommand) | [Methods of a command](#a-method-that-is-never-called), such as `Flags`, that Laravel ignores, [options](#an-option-that-is-lost) that `Run` never sees, and [`Many`](#many-before-the-last-argument) on an argument that isn't the last |
| [`keyvalue`](#keyvalue) | Values without a key, and keys without a value, that [`log.With` and `tracing.Start`](#a-key-without-a-value) are given |
| [`oncevalue`](#oncevalue) | [A memoized function](#a-value-that-nothing-shares) that is called where it is made |
| [`sharedwrite`](#sharedwrite) | [Writes of a request](#a-write-that-other-requests-see) to the configuration or a feature flag, and [one user's value in the cache](#one-users-value-under-a-key-for-everyone) |
| [`consolemarkup`](#consolemarkup) | [Tags that `Markup` prints as text](#a-tag-that-is-printed), such as `<info>` |
| [`middlewarestack`](#middlewarestack) | [A second middleware](#a-middleware-beside-the-default-one) that only loosens a default one, such as a `ValidateCSRFToken` with an `Except`, which changes nothing, and [CORS settings](#cors-that-lets-other-sites-in) that let other sites in |

[`builderresult`](routes.md#a-dropped-context) reports a `log.With`, a `db.Connection`, and the like whose result is dropped.

## What it reports

In the examples, `r` is the `*web.Request` of a handler, `order` is a model, `url` is a string, and `c` is the `*console.Console` of a command. `Base` is a struct with the `Name`, `Description`, and `Run` methods that make a type a command.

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
-	_, err := httpclient.EnsureSuccessful().Post(r.Context(), url)
+laravel.Background(r, func(ctx context.Context) error {
+	_, err := httpclient.EnsureSuccessful().Post(ctx, url)

 	return err
 })
```

</td>
<td><code>r.Context() is canceled once the response is sent, and this work may still run then, so httpclient.Client.Post fails: name the context of this function literal, such as ctx, and use it instead</code></td>
</tr>
<tr>
<td>

```diff
 func orderShipped(ctx context.Context, url string) error {
 	_, err := httpclient.EnsureSuccessful().Post(ctx, url)

 	return err
 }

 r.Background(func(ctx context.Context) error {
-	return orderShipped(r, url)
+	return orderShipped(ctx, url)
 })
```

</td>
<td><code>r is canceled once the response is sent, and this work may still run then, so httpclient.Client.Post in requests.orderShipped fails: use ctx instead</code></td>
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

The analyzer reports `r`, `r.Context()`, and a variable that starts as one of them, given to a function of `db`, `model`, or `httpclient` that takes a context and returns an error, or to `http.NewRequestWithContext` when `Do` of an `*http.Client` then gets the request. It follows them into the functions of your own packages. It reads a function literal in the call, or in a variable that only the call uses.

It assumes two things. The function that starts the work doesn't wait for it. And the `r` that a function is given has the context that Laravel cancels, not one that the caller made with `context.WithoutCancel`.

#### Work that uses a transaction that has ended

`db.AfterCommit` and `laravel.Background` run their function after the commit when their context is a transaction's. A query with that context then fails each time. The function's own `ctx` is outside the transaction, and works. A rollback drops the work.

Some functions run later than that, when the handler has returned, so the transaction around the call has ended there too:

| Given to | Runs |
| --- | --- |
| `laravel.OnFinish`, `laravel.OnFinishFor` | When the request, the command, or the job finishes |
| `inertia.Lazy`, `inertia.Optional`, `inertia.Defer`, `Then` of a `*web.Response` | When the response is made |
| `web.Stream`, `web.StreamDownload`, `web.StreamEvents`, `web.StreamJSON`, `web.Events` | While the response is sent. A failed query cuts it off |
| `r.AfterResponse` | After the response, when `r` is canceled too |

The report is in the framework's words. The work already runs after the commit, so the fix is to use its own `ctx`, or `r` where it has none, in a response that is made or sent. When the transaction has another connection, as with `db.Transaction(db.Connection(r, "reports"), ...)`, neither has it, and the report names no context: use `db.Connection` in the function too. `db.Outside(tx)`, which the words offer too, is still canceled with the `r` that opened the transaction, so it can fail once the response is sent.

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
<td><code>the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db.Outside(ctx), or run it after the commit with db.AfterCommit (use ctx instead of tx, whose transaction has ended)</code></td>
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
<td><code>the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db.Outside(ctx), or run it after the commit with db.AfterCommit (use ctx instead of tx, whose transaction has ended)</code></td>
</tr>
<tr>
<td>

```diff
 db.TransactionValue(r,
 	func(tx context.Context) (*web.Response, error) {
 		return web.Stream(func(w io.Writer) error {
-			n, err := model.Query[Order]().Count(tx)
+			n, err := model.Query[Order]().Count(r)
 			fmt.Fprintln(w, n)

 			return err
 		}), nil
 	})
```

</td>
<td><code>the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db.Outside(ctx), or run it after the commit with db.AfterCommit (use r instead of tx, whose transaction has ended)</code></td>
</tr>
<tr>
<td>

```diff
 db.Transaction(r, func(tx context.Context) error {
 	laravel.OnFinish(tx, func(ctx context.Context) error {
-		return model.Create(tx, &order)
+		return model.Create(ctx, &order)
 	})

 	return nil
 })
```

</td>
<td><code>the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db.Outside(ctx), or run it after the commit with db.AfterCommit (use ctx instead of tx, whose transaction has ended)</code></td>
</tr>
</tbody>
</table>

In a nested transaction, the work waits for the outermost commit, so the context of each transaction around it is over. A context with a deadline that is made of a transaction's, as with `context.WithTimeout(tx, time.Minute)`, has the transaction too.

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

#### Work that uses a canceled context

A `ctx` with a `defer cancel()` is canceled as soon as the function around it returns. Work that runs later fails with `context canceled` then. Background work still passes when it is the faster one, so a quick test may not show it.

The work's own `ctx` has no deadline. When the work needs one, make it in the work, and defer its `cancel` there. The report is in the analyzer's own words.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 ctx, cancel := context.WithTimeout(r, time.Minute)
 defer cancel()
-laravel.Background(ctx, func(context.Context) error {
+laravel.Background(ctx, func(ctx context.Context) error {
 	_, err := httpclient.EnsureSuccessful().Post(ctx, url)

 	return err
 })
```

</td>
<td><code>ctx is canceled by defer cancel() once the function around this work returns, and this work may still run then, so httpclient.Client.Post fails: name the context of this function literal, such as ctx, and use it instead</code></td>
</tr>
<tr>
<td>

```diff
 ctx, cancel := context.WithTimeout(r, time.Minute)
 defer cancel()
 r.AfterResponse(func() {
-	_ = model.Create(ctx, &order)
+	_ = model.Create(context.WithoutCancel(ctx), &order)
 })
```

</td>
<td><code>ctx is canceled by defer cancel() before this function runs, so model.Create fails: use context.WithoutCancel(ctx) instead</code></td>
</tr>
</tbody>
</table>

The analyzer reads the functions of `context` that give a `cancel`, such as `context.WithTimeout`, with the `defer` right after. It assumes that the function doesn't wait for the work that it starts. In background work it reports only a context with a deadline, since a function may cancel one of `context.WithCancel` to stop the work.

A stream of `go.laravel.com/ai` starts when its response is sent, which is after the handler has returned. So a stream that a function returns as a response, with `Response`, `Vercel`, or `AGUI`, and that was given a context which the function cancels, asks nothing. The visitor gets an answer without text. Give `Stream` the request. In a function that `db.TransactionValue` runs, don't give it the transaction's context either: the transaction has ended when the tools of the stream run. A stream that the function reads itself, as with `Events`, `Text`, `Finish`, or `Broadcast`, is fine.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 _ = func(r *web.Request) *web.Response {
-	ctx, cancel := context.WithTimeout(r, time.Minute)
-	defer cancel()
-	return ai.Prompt("Summarize the order").Stream(ctx).Response()
+	return ai.Prompt("Summarize the order").Stream(r).Response()
 }
```

</td>
<td><code>ctx is canceled by defer cancel() as this function returns, and the stream runs after that, so the visitor gets no answer: give Stream r instead</code></td>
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
-		return nil
+		_, err := strconv.Atoi(port)
+
+		return err
 	}))
```

</td>
<td><code>the prompt "Which port?" validates its answers as int, but they're string (give Validate a func(string) error, and parse the number in it)</code></td>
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

### consolecommand

#### A method that is never called

A command may have a `Flags`, `Arguments`, `Isolation`, `Signals`, `Aliases`, `LongRunning`, or `WithTicks` method. Laravel looks for each by its exact signature, in the value that is listed. It ignores a method with another signature, or one with a pointer receiver when the command is listed as a value. It runs the command as if the method weren't there.

`WithTicks` counts only for a command whose `LongRunning` returns `true`.

The framework says nothing about the mistake, so the report is in the analyzer's own words.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Prune struct{ Base }

-func (p *Prune) Arguments() []string {
-	return []string{"team"}
+func (p *Prune) Arguments() []laravel.Argument {
+	return []laravel.Argument{{Name: "TEAM"}}
 }
```

</td>
<td><code>the framework never calls the Arguments method of requests.Prune, since it has another signature, so the command accepts no arguments: declare it as Arguments() []laravel.Argument</code></td>
</tr>
<tr>
<td>

```diff
 type Prune struct{ Base }

-func (p *Prune) Isolation() console.Isolation {
+func (p *Prune) Isolation(args []string) console.Isolation {
 	return console.Isolation{Always: true}
 }
```

</td>
<td><code>the framework never calls the Isolation method of requests.Prune, since it has another signature, so the command has no --isolated option, and two runs of it may overlap: declare it as Isolation(args []string) console.Isolation</code></td>
</tr>
<tr>
<td>

```diff
 type Work struct{ Base }

+func (w *Work) LongRunning() bool { return true }
+
 func (w *Work) WithTicks() bool { return true }
```

</td>
<td><code>the framework never calls the WithTicks method of requests.Work, since the command has no LongRunning method, so no tick runs while the command does: declare LongRunning() bool on requests.Work, and return true</code></td>
</tr>
<tr>
<td>

```diff
 type Prune struct{ Base }

 func (p *Prune) Signals() []os.Signal {
 	return []os.Signal{os.Interrupt}
 }

 laravel.New(laravel.Options{
-	Commands: []laravel.Command{Prune{}},
+	Commands: []laravel.Command{&Prune{}},
 })
```

</td>
<td><code>the framework never calls the Signals method of requests.Prune, since it has a pointer receiver and the command is a value, so the command traps no signal: list a *requests.Prune instead</code></td>
</tr>
</tbody>
</table>

A user who gives an ignored option or argument gets an error, such as ``unexpected argument `--days` ``, which doesn't name the cause. The other methods are ignored without a trace. In the second example, two runs overlap though the command asks to run alone.

#### An option that is lost

A `Flags` method with a value receiver gets a copy of the command. An option that it binds to a field of that copy is parsed, checked, and shown in the help. `Run` never sees it, nor its default. It finds the field as it was when the command was listed, which is most often the zero value. This holds for a command that is listed as a pointer too.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Prune struct {
 	Base
 	days int
 }

-func (p Prune) Flags(flags *flag.FlagSet) {
+func (p *Prune) Flags(flags *flag.FlagSet) {
 	flags.IntVar(&p.days, "days", 30, "The age in `days`")
 }

 func (p *Prune) Run(ctx context.Context, c *console.Console) error {
 	c.Linef("Deleting drafts older than %d days", p.days)

 	return nil
 }

 laravel.New(laravel.Options{
 	Commands: []laravel.Command{&Prune{}},
 })
```

</td>
<td><code>Run never sees the option in p.days, since the Flags method of requests.Prune has a value receiver and fills a copy: change the receiver of Flags to *requests.Prune, and list a pointer to the command</code></td>
</tr>
</tbody>
</table>

A method that binds several options has one report, at the first.

#### Many before the last argument

Laravel reads `Many` on the last argument of `Arguments` alone. On another one it does nothing, and a run with more values than arguments fails. The report is in our words, and reads a method that starts by returning a literal.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Prune struct{ Base }

 func (p *Prune) Arguments() []laravel.Argument {
 	return []laravel.Argument{
-		{Name: "IDS", Many: true},
 		{Name: "MODE"},
+		{Name: "IDS", Many: true},
 	}
 }
```

</td>
<td><code>IDS takes one value, not many, since the framework reads Many on the last argument alone: list it last, or remove Many</code></td>
</tr>
</tbody>
</table>

### keyvalue

#### A key without a value

`log.With` and `tracing.Start` take keys and values in turns, as `slog.Info` does. When one is missing, `slog` gives the value the key `!BADKEY`, and nothing fails. Each log line then has `"!BADKEY":"tenant"`, and a search of the logs for the tenant finds none. `go vet` reports this for the functions of `log/slog`, and doesn't know these two.

`log.With` keeps one value for each key, so a second `!BADKEY` replaces the first. An empty `[]slog.Attr` leaves nothing at all.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-ctx = log.With(ctx, "order")
+ctx = log.With(ctx, "order", order.ID)
```

</td>
<td><code>log.With gives "order" the key "!BADKEY", since no value follows it</code></td>
</tr>
<tr>
<td>

```diff
-ctx = log.With(ctx, order.ID)
+ctx = log.With(ctx, "order", order.ID)
```

</td>
<td><code>log.With gives order.ID the key "!BADKEY", since a key is a string, and this is int64</code></td>
</tr>
<tr>
<td>

```diff
-ctx, span := tracing.Start(ctx, "Ship", semconv.UserIDKey, id)
+ctx, span := tracing.Start(ctx, "Ship", string(semconv.UserIDKey), id)
 defer span.End()
```

</td>
<td><code>tracing.Start gives semconv.UserIDKey the key "!BADKEY", since a key is a string, and this is attribute.Key: write string(semconv.UserIDKey)</code>. <code>semconv.UserIDKey.String(id)</code> works too</td>
</tr>
<tr>
<td>

```diff
 pairs := []any{"order", order.ID}
-ctx = log.With(ctx, pairs)
+ctx = log.With(ctx, pairs...)
```

</td>
<td><code>log.With gives pairs the key "!BADKEY", since a key is a string, and this is []any: write pairs... to give what it holds</code></td>
</tr>
<tr>
<td>

```diff
-ctx = log.With(ctx, map[string]any{"order": order.ID})
+ctx = log.With(ctx, "order", order.ID)
```

</td>
<td><code>log.With gives map[string]any{…} the key "!BADKEY", since a key is a string, and this is map[string]any</code></td>
</tr>
</tbody>
</table>

Only the first argument of a call without a key has a report. The attributes of `tracing.Start` matter only when the application exports traces.

### oncevalue

#### A value that nothing shares

`laravel.Once` and `laravel.OnceFor` give a function that computes its value once in each request, job, or command. Each call of `Once` makes a memo of its own. A function that is called where it is made computes the value every time. The framework says nothing, so the report is in the analyzer's own words.

Keep the function in a package variable when its value is the same for the whole request, job, or command, as below. The report doesn't say so, since that isn't always right. Every later call gets the value of the first, whatever its context holds, such as another user of `auth.WithUser`. When the value depends on a user, or on a variable of the function around it, keep a `laravel.OnceFor` in the package variable, and give it that value, such as the user's ID, as the key.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func countOrders(context.Context) (int64, error) { return 1, nil }

+var orderCount = laravel.Once(countOrders)
+
-n, err := laravel.Once(countOrders)(r)
+n, err := orderCount(r)
 _, _ = n, err
```

</td>
<td><code>nothing shares this value, since each call of laravel.Once makes a memo of its own</code></td>
</tr>
</tbody>
</table>

### sharedwrite

#### A write that other requests see

An application has one `config.Config`, and a feature flag in a package variable is one too. A handler that writes to either changes what every request reads, and may race with those that read it. The framework says nothing, so the reports are in the analyzer's own words.

A write is reported in a function with a `*web.Request` parameter. To change a value for one request, change a copy. To change it for every request, set it before the application starts, but look at the conditions around the write first: one such as `if user.Admin` doesn't hold there, so the change would be for everyone. The report can't tell which you mean, so it names no fix.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-config.From(r).App.Name = "Acme"
+app := config.From(r).App
+app.Name = "Acme"
+_ = app
```

</td>
<td><code>this changes the configuration of every request, since they all share one Config</code></td>
</tr>
<tr>
<td>

```diff
 func decide(context.Context, feature.Global) (bool, error) { return false, nil }

-var search = feature.Define("search", decide)
+var search = feature.Define("search", decide).ForGuests()

-search.ForGuests()
 _ = search.Name()
```

</td>
<td><code>this changes search for every request, since they all share the flag</code></td>
</tr>
</tbody>
</table>

#### One user's value under a key for everyone

`cache.Remember` and `cache.Flexible` run their function only when the key has no value. So the first visitor's value is what every visitor gets until it expires. The report is of a constant key whose function returns what it reads of `auth.ID`, `auth.User`, `r.User`, or `r.Session()`. The framework says nothing, so it is in the analyzer's own words.

`auth.ID` is an ID alone. When two types of users log in, such as customers and administrators, two of them may have the same ID, so add the type to the key too, as in `"orders:customer:"+auth.ID(r)`.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-orders, err := cache.Remember(r, "orders", time.Hour, func(ctx context.Context) (int, error) {
+orders, err := cache.Remember(r, "orders:"+auth.ID(r), time.Hour, func(ctx context.Context) (int, error) {
 	return countOrdersOf(ctx, auth.ID(ctx))
 })
 _, _ = orders, err
```

</td>
<td><code>every user gets what the first one cached under "orders", since the function reads auth.ID: add the user's ID to the key, as in "orders:"+auth.ID(r)</code></td>
</tr>
</tbody>
</table>

### consolemarkup

#### A tag that is printed

`Markup` styles its text with tags of `fg`, `bg`, and `options`, such as `<fg=red;options=bold>`. It prints a tag that it doesn't know as it is. The tags of Laravel's console, such as `<info>`, are among those. The report is in the analyzer's own words.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-c.Markup("<info>Done</info>")
+c.Markup("<fg=green>Done</>")
```

</td>
<td><code>Markup prints &lt;info&gt; as text, since it has no style of that name: write &lt;fg=green&gt; before the text and &lt;/&gt; after it</code></td>
</tr>
<tr>
<td>

```diff
-c.Markup("<fg=grey>3 drafts kept</>")
+c.Markup("<fg=gray>3 drafts kept</>")
```

</td>
<td><code>Markup prints &lt;fg=grey&gt; as text, since it doesn't know fg=grey</code></td>
</tr>
</tbody>
</table>

### middlewarestack

Laravel puts `TrimStrings` and `ConvertEmptyStrings` in every request's stack, and `EncryptCookies` and `ValidateCSRFToken` in the web group. Their settings, such as `Except`, only loosen them. A second one that `Append` or `Prepend` adds runs beside the default one, which still refuses, trims, or encrypts what the second one was to leave alone. `Replace` puts yours in its place.

The framework says nothing about the mistake, so the report is in the analyzer's own words.

#### A middleware beside the default one

A webhook that the second `ValidateCSRFToken` excepts still gets a 403 from the first. Another package may take the default one out, so the report is in package `main`, which imports all the others: at the middleware when it is there, and else at the `main` function, with the file and the line of the middleware.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func bootstrap() laravel.Options {
 	return laravel.Options{Middleware: func(m *laravel.Middleware, _ *config.Config) {
-		m.Web.Append(middleware.ValidateCSRFToken{Except: []string{"webhooks/*"}})
+		m.Replace(middleware.ValidateCSRFToken{Except: []string{"webhooks/*"}})
 	}}
 }
```

</td>
<td><code>the Except of this middleware.ValidateCSRFToken has no effect, since the default one still runs without it: give it to m.Replace instead</code></td>
</tr>
<tr>
<td>

```diff
 func bootstrap() laravel.Options {
 	return laravel.Options{Middleware: func(m *laravel.Middleware, _ *config.Config) {
-		m.Web.Append(middleware.ValidateCSRFToken{Except: []string{"webhooks/*"}})
-		m.Web.Append(middleware.ValidateCSRFToken{AllowSameSite: true})
+		m.Replace(middleware.ValidateCSRFToken{Except: []string{"webhooks/*"}, AllowSameSite: true})
 	}}
 }
```

</td>
<td><code>the Except of this middleware.ValidateCSRFToken has no effect, since the default one still runs without it: join its settings with those of the other one after it in a single middleware.ValidateCSRFToken, and give that to m.Replace instead</code></td>
</tr>
</tbody>
</table>

#### CORS that lets other sites in

Browsers refuse a credentialed response that is open to `*`. `middleware.HandleCORS` names each origin instead, so with `AllowCredentials` every site may read the responses with the visitor's cookies. A pattern of `AllowedOriginPatterns` matches any part of an origin, so it needs `^` and `$`. No request fails for either. The reports are in our words.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func bootstrap() laravel.Options {
 	return laravel.Options{Middleware: func(m *laravel.Middleware, _ *config.Config) {
-		m.Replace(middleware.HandleCORS{AllowCredentials: true})
+		m.Replace(middleware.HandleCORS{AllowCredentials: true, AllowedOrigins: []string{"https://app.example.com"}})
 	}}
 }
```

</td>
<td><code>any site may call these paths with the visitor's cookies and read the answers, since AllowCredentials is set and no origin is listed: list the origins in AllowedOrigins, or remove AllowCredentials</code></td>
</tr>
<tr>
<td>

```diff
 func bootstrap() laravel.Options {
 	return laravel.Options{Middleware: func(m *laravel.Middleware, _ *config.Config) {
 		m.Replace(middleware.HandleCORS{AllowedOriginPatterns: []*regexp.Regexp{
-			regexp.MustCompile(`^https://.*\.example\.com`),
+			regexp.MustCompile(`^https://.*\.example\.com$`),
 		}})
 	}}
 }
```

</td>
<td><code>this pattern also matches the origin of another site, such as https://a.example.com.evil.test, since no $ ends its match: end it with $, or with (:\d+)?$ to allow any port</code></td>
</tr>
<tr>
<td>

```diff
 func bootstrap() laravel.Options {
 	return laravel.Options{Middleware: func(m *laravel.Middleware, _ *config.Config) {
 		m.Replace(middleware.HandleCORS{AllowedOriginPatterns: []*regexp.Regexp{
-			regexp.MustCompile(`^https://app.example.com$`),
+			regexp.MustCompile(`^https://app\.example\.com$`),
 		}})
 	}}
 }
```

</td>
<td><code>this pattern also matches the origin of another site, such as https://appxexample.com, since a . in it matches any character: escape it with a \, as in ^https://app\.example\.com$</code></td>
</tr>
<tr>
<td>

```diff
 func bootstrap() laravel.Options {
 	return laravel.Options{Middleware: func(m *laravel.Middleware, _ *config.Config) {
 		m.Replace(middleware.HandleCORS{AllowedOriginPatterns: []*regexp.Regexp{
-			regexp.MustCompile(`^https://.*example\.com$`),
+			regexp.MustCompile(`^https://([^/]+\.)?example\.com$`),
 		}})
 	}}
 }
```

</td>
<td><code>this pattern also matches the origin of another site, such as https://evil-example.com, since it doesn't require a \. before example.com: write ^https://([^/]+\.)?example\.com$</code></td>
</tr>
</tbody>
</table>

A missing `^` is reported for a pattern of a domain without a subdomain, such as `example\.com$`, which `https://evil-example.com` matches. The report tells you to write `^https?://([^/]+\.)?example\.com$`, which lets in the domain and its subdomains. A pattern that already says which ports it takes, such as with `(:3000)?`, keeps them. A pattern of a longer host that lets a name go on before it, such as `app\.example\.com`, gets no advice when it is reported: the site may be the whole host, as `example.me.uk` is, and then `evilexample.me.uk` would still match. Neither does one where a name before the host is written out in part, such as `^https://.*?example\.me\.uk` or `^https://pr-\d+\.example\.com`: with a `$` at its end it still lets in each name that fits, and someone else may own one.

The report says what to write only when the pattern is one host that is written out, such as `example\.com`, with a scheme, a `.*` or subdomains, and a port around it. What it says to write only takes origins away. For any other pattern, such as `(example\.com|example\.org)$`, `^https://.*-example\.com$`, or `^https://.*example\.co\.uk$`, it says what is wrong and no more. A pattern that writes out no site, such as `^https?://.*$`, `\.local$`, or `^https://shop\d\.com`, has no report.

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
		_, err := httpclient.EnsureSuccessful().Post(ctx, url)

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
<td>This runs before the handler returns, when <code>r</code> is live. In the function of <code>laravel.OnFinish</code>, use its own <code>ctx</code>: a route with a timeout, as each has by default, cancels <code>r</code> before that runs, unless the response is a stream. The timeout is set elsewhere, so the analyzer doesn't report it.</td>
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
work(r)
```

</td>
<td>The function runs now too, with a request that is live. A function in a variable is read only when the call is its one use. One that is declared by name isn't read.</td>
</tr>
<tr>
<td>

```go
r.Background(func(ctx context.Context) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		r.AfterResponse(func() {
			_ = model.Create(tx, &order)
		})

		return nil
	})
})
```

</td>
<td>The response may be sent already. Then <code>r.AfterResponse</code> runs its function at once, in the transaction.</td>
</tr>
<tr>
<td>

```go
func serve(ctx context.Context, routes *routing.Router) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	routes.Get("/ticks", func(r *web.Request) *web.Response {
		return web.Stream(func(w io.Writer) error {
			_, err := httpclient.EnsureSuccessful().Post(ctx, url)

			return err
		})
	})
	<-ctx.Done()
}
```

</td>
<td>The route answers while <code>serve</code> still runs, so <code>ctx</code> is live. The same goes for a transaction around such a function, and for a listener. Only what is made in the function itself counts.</td>
</tr>
<tr>
<td>

```go
ctx, cancel := context.WithTimeout(r, time.Minute)
r.Background(func(context.Context) error {
	defer cancel()

	return model.Create(ctx, &order)
})
```

</td>
<td>The work cancels this <code>ctx</code>, not the handler. It ends with <code>r</code> all the same, so this can fail, but a context that is made of the request's isn't followed.</td>
</tr>
</tbody>
</table>

It is silent too on a method called through an interface, on an `r` that the function assigns, and on a context derived from the request's, such as one of `log.With(r, ...)`. In a transaction that `r` opens, [`dbtransaction`](database.md#dbtransaction) reports most uses of that `r` in the function of a `cache.Flexible`, and this analyzer reports only the others. A query with a transaction's context has a report only when it is written in the call, from `db.Table` or `model.Query`, since `On` may give it another connection.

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

### Silent cases of `consolecommand`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
type Report struct{ ID int64 }

func (r Report) Arguments() []string { return nil }
```

</td>
<td>The type has no <code>Run</code> method of a command, so the method is its own.</td>
</tr>
<tr>
<td>

```go
type Prune struct{ Base }

func (p *Prune) Arguments() []string {
	return []string{"team"}
}

func (p *Prune) Usage() string {
	return strings.Join(p.Arguments(), " ")
}
```

</td>
<td>The package calls the method itself, or the same method of an interface. A call in a test doesn't count, and one in another package isn't seen. A method that the command has from a type of another package isn't reported, since that package may call it.</td>
</tr>
<tr>
<td>

```go
type Prune struct{ Base }

func (p *Prune) LongRunning() time.Duration { return time.Hour }
```

</td>
<td>The method has a purpose of its own. Each method is reported only when it gives or takes what the framework's does, such as a <code>bool</code> here, or when it takes and returns nothing.</td>
</tr>
<tr>
<td>

```go
type Limits struct{ days int }

type Prune struct {
	Base
	limits *Limits
}

func (p Prune) Flags(flags *flag.FlagSet) {
	flags.IntVar(&p.limits.days, "days", 30, "")
}
```

</td>
<td>This is right. The copy has the same pointer, so <code>Run</code> sees the option. An option in a variable of the package works too.</td>
</tr>
<tr>
<td>

```go
type Prune struct {
	Base
	days int
}

func bind(days *int, flags *flag.FlagSet) {
	flags.IntVar(days, "days", 30, "")
}

func (p Prune) Flags(flags *flag.FlagSet) { bind(&p.days, flags) }
```

</td>
<td>This option is lost too. But another function may keep the pointer, so the analyzer reports only a binding in the <code>Flags</code> method itself.</td>
</tr>
<tr>
<td>

```go
type Prune struct{ Base }

func (p *Prune) Aliases() []string { return []string{"prune"} }

func add(list []laravel.Command) []laravel.Command {
	return append(list, Prune{})
}
```

</td>
<td>This alias is ignored too. Only a command in a <code>[]laravel.Command{...}</code>, or given to a registrar's <code>Commands</code>, is read as a value.</td>
</tr>
<tr>
<td>

```go
type Push struct{ Base }

func (p *Push) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "REMOTE"},
		{Name: "BRANCH", Required: true},
	}
}

func (p *Push) Run(ctx context.Context, c *console.Console) error {
	return push(ctx, c.Args[len(c.Args)-1])
}
```

</td>
<td>This is right. Laravel only counts the required arguments, and <code>c.Args</code> has the values as the user wrote them. So <code>Run</code> says which value is which argument. A <code>Run</code> that reads the branch from <code>c.Args[1]</code> panics when the remote is left out, and isn't reported.</td>
</tr>
</tbody>
</table>

It is silent too on an option bound with `flags.Var` or `flags.TextVar`, whose value may keep the pointer, and on a `Flags` method that keeps the copy, a field's address, or the flag set in any other way.

The cases are in [`ignored`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/app/ignored), [`copied`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/app/copied), and [`arguments`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/app/arguments).

### Silent cases of `keyvalue`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
ctx = log.With(ctx, slog.Int64("order", order.ID), "path", order.Path)
```

</td>
<td>This is right. A <code>slog.Attr</code> holds its own key, and for <code>tracing.Start</code> an <code>attribute.KeyValue</code> does too.</td>
</tr>
<tr>
<td>

```go
func tag(ctx context.Context, key any) context.Context {
	return log.With(ctx, key, "order")
}
```

</td>
<td><code>key</code> may hold a string, or a <code>slog.Attr</code>. After it, the analyzer can't tell the keys from the values.</td>
</tr>
<tr>
<td>

```go
pairs := []any{"order"}
ctx = log.With(ctx, pairs...)
```

</td>
<td>The analyzer doesn't read what a slice holds.</td>
</tr>
</tbody>
</table>

The cases are in [`paired`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/app/paired).

### Silent cases of `oncevalue`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
func countOrders(context.Context) (int64, error) { return 1, nil }

count := laravel.Once(countOrders)
_, _ = count(r)
_, _ = count(r)
```

</td>
<td>The function is kept, so it may be called again. A call in a test file isn't reported either.</td>
</tr>
</tbody>
</table>

The cases are in [`memo`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/app/memo).

### Silent cases of `sharedwrite`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
func boot(ctx context.Context) {
	config.From(ctx).App.Name = "Acme"
}
```

</td>
<td>Without a <code>*web.Request</code>, the function may run before the application serves a request.</td>
</tr>
<tr>
<td>

```go
cfg := config.From(r)
cfg.App.Name = "Acme"
```

</td>
<td>Only a write that starts at <code>config.From</code> or <code>App.Config</code> is read.</td>
</tr>
<tr>
<td>

```go
app, err := laravel.New(laravel.Options{})
if err == nil {
	app.Config().App.Name = "Acme"
}
```

</td>
<td>The handler makes this application, so no other request has its configuration. Only an application that a parameter, a field, or a package variable holds is read, and only the context of the request.</td>
</tr>
<tr>
<td>

```go
cache.Remember(r, "stats", time.Hour, func(ctx context.Context) (int, error) {
	if auth.ID(ctx) == "" {
		return 0, auth.ErrUnauthenticated
	}
	return countOrdersOf(ctx, "")
})
```

</td>
<td>The user is only asked for, and no part of what is stored.</td>
</tr>
<tr>
<td>

```go
cache.Remember(r, "report", time.Hour, func(ctx context.Context) (map[string]any, error) {
	total, err := countOrdersOf(ctx, "")
	return map[string]any{"total": total, "by": auth.ID(ctx)}, err
})
```

</td>
<td>The value may be for everyone, and only name who made it. A struct or a map has no report when a field or an element of it holds the user, a part of it, or a text of it, and another holds nothing of the user.</td>
</tr>
<tr>
<td>

```go
mine := cache.New(cache.NewMemoryStore(), auth.ID(r))
mine.Remember(r, "orders", time.Hour, func(ctx context.Context) (int, error) {
	return countOrdersOf(ctx, auth.ID(ctx))
})
```

</td>
<td>A cache that the application makes may have a prefix for each user. Only the functions of <code>cache</code> and the stores of <code>cache.Use</code>, <code>cache.Memo</code>, and <code>cache.From</code> are read.</td>
</tr>
<tr>
<td>

```go
if auth.ID(r) == "1" {
	cache.Remember(r, "owner", time.Hour, func(ctx context.Context) (int, error) {
		return countOrdersOf(ctx, auth.ID(ctx))
	})
}
```

</td>
<td>The call may be for one visitor alone. A call in a branch of an <code>if</code>, a <code>switch</code>, or a <code>select</code> isn't read, nor one after an <code>if</code> or a <code>switch</code> that returns, unless it asks whether anyone is signed in or whether an error is <code>nil</code>.</td>
</tr>
</tbody>
</table>

A test file isn't read. The cases are in [`writing`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/app/writing) and [`keyed`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/app/keyed).

### Silent cases of `consolemarkup`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
c.Markup("usage: app greet <name>")
```

</td>
<td>Nothing closes the tag, so it may be meant as text.</td>
</tr>
<tr>
<td>

```go
c.Markup("Use <comment>...</comment> tags")
```

</td>
<td>No letter or digit stands between the tags, so they may be meant as text.</td>
</tr>
<tr>
<td>

```go
c.Markup("usage: build <error> <fg=red>required</>")
```

</td>
<td>The <code>&lt;/&gt;</code> closes the last tag that is open, which is another one. A tag with a value for the reader to choose, such as <code>&lt;fg=COLOR&gt;</code>, isn't reported either.</td>
</tr>
<tr>
<td>

```go
c.Markup("<info>" + url + "</info>")
```

</td>
<td>Only a constant text is read.</td>
</tr>
</tbody>
</table>

The cases are in [`marked`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/app/marked).

### Silent cases of `middlewarestack`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
func bootstrap() laravel.Options {
	return laravel.Options{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Remove(middleware.TrimStrings{})
		m.Web.Append(middleware.TrimStrings{Except: []string{"bio"}})
	}}
}
```

</td>
<td>The default one is taken out, so the one that is added runs alone.</td>
</tr>
<tr>
<td>

```go
func bootstrap() laravel.Options {
	return laravel.Options{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(middleware.ValidateCSRFToken{OriginOnly: true})
	}}
}
```

</td>
<td>`OriginOnly` makes the check stricter, which a second middleware does.</td>
</tr>
<tr>
<td>

```go
func bootstrap(paths []string) laravel.Options {
	return laravel.Options{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		for _, path := range paths {
			m.Web.Append(middleware.ValidateCSRFToken{Except: []string{path}})
		}
	}}
}
```

</td>
<td>Of one `Replace` for each path, only the last would stay.</td>
</tr>
<tr>
<td>

```go
func bootstrap() laravel.Options {
	return laravel.Options{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		configure(m)
		m.Web.Append(middleware.TrimStrings{Except: []string{"bio"}})
	}}
}
```

</td>
<td>A function that gets `m` may take the default one out.</td>
</tr>
<tr>
<td>

```go
func bootstrap() laravel.Options {
	options := laravel.Options{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(middleware.ValidateCSRFToken{Except: []string{"webhooks/*"}})
	}}
	base := options.Middleware
	options.Middleware = func(m *laravel.Middleware, c *config.Config) {
		m.Remove(middleware.ValidateCSRFToken{})
		base(m, c)
	}

	return options
}
```

</td>
<td>The program reads the option, so another function may run the first one after it changes the stacks.</td>
</tr>
<tr>
<td>

```go
func bootstrap() laravel.Options {
	return laravel.Options{Middleware: func(m *laravel.Middleware, c *config.Config) {
		if c.App.Debug {
			m.Web.Append(middleware.ValidateCSRFToken{Except: []string{"*"}})
		} else {
			m.Web.Append(middleware.ValidateCSRFToken{Except: []string{"webhooks/*"}})
		}
	}}
}
```

</td>
<td>Neither has an effect, but no single one can take the place of both.</td>
</tr>
<tr>
<td>

```go
func bootstrap(origins []string) laravel.Options {
	return laravel.Options{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Replace(middleware.HandleCORS{AllowCredentials: true, AllowedOrigins: origins})
	}}
}
```

</td>
<td>The origins aren't written here.</td>
</tr>
<tr>
<td>

```go
func bootstrap() laravel.Options {
	return laravel.Options{Middleware: func(m *laravel.Middleware, c *config.Config) {
		if c.App.Debug {
			m.Replace(middleware.HandleCORS{AllowCredentials: true})
		}
	}}
}
```

</td>
<td>The middleware is added only sometimes, as on a developer's machine.</td>
</tr>
<tr>
<td>

```go
func open(m *laravel.Middleware) {
	m.Replace(middleware.HandleCORS{AllowCredentials: true})
}
```

</td>
<td>The function may be called only sometimes. A function that the package itself gives to <code>laravel.Options.Middleware</code> is read.</td>
</tr>
<tr>
<td>

```go
func bootstrap() laravel.Options {
	return laravel.Options{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Replace(middleware.HandleCORS{AllowedOriginPatterns: []*regexp.Regexp{
			regexp.MustCompile(`\w+\.com$`),
		}})
	}}
}
```

</td>
<td>The pattern lets in domains that nobody lists.</td>
</tr>
<tr>
<td>

```go
func bootstrap() laravel.Options {
	return laravel.Options{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Replace(middleware.HandleCORS{AllowedOriginPatterns: []*regexp.Regexp{
			regexp.MustCompile(`app\.example\.com$`),
		}})
	}}
}
```

</td>
<td>It matches <code>https://evil-app.example.com</code> too, which only the owner of <code>example.com</code> can have.</td>
</tr>
<tr>
<td>

```go
func bootstrap() laravel.Options {
	return laravel.Options{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Replace(middleware.HandleCORS{AllowedOriginPatterns: []*regexp.Regexp{
			regexp.MustCompile(`^http://localhost:\d+`),
		}})
	}}
}
```

</td>
<td>No host can follow the port.</td>
</tr>
</tbody>
</table>

Only a middleware that is written out in a function that `laravel.Options.Middleware` names is read. A program that anywhere reads that option, sets a whole stack, or takes out what the analyzer can't tell has no report. Nor has a middleware whose type the program takes out, or adds in other code. A function that a package gives by another name, such as one that another package declares, isn't followed. The cases are in [`loosened`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/app/loosened).

## What is still planned

- `ServicesOf[T]` for a type that nothing in the program registers, such as that of a package that isn't installed
- A menu whose default isn't one of its choices
- A command's name, alias, or option that stops the boot, such as one that Laravel has

The plan is in [mpyw/laravel-go-lint#11](https://github.com/mpyw/laravel-go-lint/issues/11), which lists every planned check, in order of value.

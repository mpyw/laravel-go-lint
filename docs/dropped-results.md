# Dropped results

Many functions of Laravel Go change nothing: they return a changed copy, a response, or an error. A call whose result is dropped does nothing, and is checked today in every package of the framework.

| Analyzer | Reports |
| --- | --- |
| [`droppedresult`](#droppedresult) | Calls of functions that return a changed copy, when the copy is dropped, such as [`route.Middleware(auth.Authenticate{})`](#a-dropped-router) or [`q.Where("status", "=", "live")`](#a-dropped-query) as a statement of its own, and [answers](#an-answer-that-isnt-returned) that a handler or a job makes and doesn't return, such as `queue.Release(time.Minute)`, and [memoized functions](#a-value-that-nothing-shares) that are called where they are made |

## What it reports

| Label | What happens |
| --- | --- |
| ❌ | The code fails when it runs: a panic, an error, an error response, or a boot that stops |
| ⚠️ | Nothing fails, but the result is wrong |

In the examples, `route` is a `*routing.Router`.

Each example is a diff. The code with the `-` lines has the report, and the code with the `+` lines has none.

### droppedresult

#### A dropped router

A router's `Middleware` doesn't change the router. It returns a new router with the middleware, and the old one stays as it was. When the program drops the new router, the routes registered after the call don't have the middleware, and nothing says so. `droppedresult` reports each such call.

To fix a report, use the value that the call returns. In the examples, `throttle` is a `middleware.Throttle`.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-route.Middleware(auth.Authenticate{})
-route.Get("/admin", show)
+admin := route.Middleware(auth.Authenticate{})
+admin.Get("/admin", show)
```

</td>
<td>⚠️ <code>this Middleware changes nothing, since it returns a new router, which is dropped: write route = route.Middleware(…)</code>. Anyone can open <code>/admin</code></td>
</tr>
<tr>
<td>

```diff
-_ = route.Prefix("/admin").Name("admin.")
+admin := route.Prefix("/admin").Name("admin.")
+admin.Get("/", show).Name("home")
```

</td>
<td>⚠️ <code>this Name changes nothing, since it returns a new router, which is dropped: use the router it returns</code>. The report names the last call, whose result is dropped</td>
</tr>
<tr>
<td>

```diff
-throttle.WithKey("team:9")
-route.Middleware(throttle).Get("/search", show)
+team := throttle.WithKey("team:9")
+route.Middleware(team).Get("/search", show)
```

</td>
<td>⚠️ <code>this WithKey changes nothing, since it returns a new throttle, which is dropped: use the throttle it returns</code></td>
</tr>
<tr>
<td>

```diff
 func share(r *web.Request, next web.Next) *web.Response {
-	view.Share(r, "team", team)
-
-	return next(r)
+	return next(view.Share(r, "team", team))
 }
```

</td>
<td>⚠️ <code>this Share changes nothing, since it returns a new request, which is dropped: write r = view.Share(r, …)</code></td>
</tr>
</tbody>
</table>

A result is dropped when the call is a statement of its own, is assigned to `_`, or comes after `go` or `defer`.

#### A dropped query

A query never changes either, nor does a page of a paginator, a mailer, an HTTP client, a date, or a decimal. Each method returns a changed copy. In Laravel for PHP, `$query->where(...)` changes the query, so the same line in Go looks right. It does nothing: the query reads, updates, or deletes the rows that the condition should have left out.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func list(ctx context.Context, slug string) ([]Post, error) {
 	q := model.Query[Post]()
 	if slug != "" {
-		q.Where("slug", "=", slug)
+		q = q.Where("slug", "=", slug)
 	}

 	return q.Get(ctx)
 }
```

</td>
<td>⚠️ <code>this Where changes nothing, since it returns a new builder, which is dropped: write q = q.Where(…)</code></td>
</tr>
<tr>
<td>

```diff
 func popular(q *db.Query) *db.Query {
 	return q.WhereGroup(func(q *db.Query) *db.Query {
-		q.Where("votes", ">", 100)
+		q = q.Where("votes", ">", 100)

 		return q
 	})
 }
```

</td>
<td>⚠️ <code>this Where changes nothing, since it returns a new query, which is dropped: write q = q.Where(…)</code>. A group without a condition is left out</td>
</tr>
<tr>
<td>

```diff
-func onlyLive(q *db.Query) {
-	q = q.Where("status", "=", "live")
+func onlyLive(q *db.Query) *db.Query {
+	return q.Where("status", "=", "live")
 }
```

</td>
<td>⚠️ <code>this Where changes nothing, since nothing uses the new q</code>. The query of the caller stays as it was</td>
</tr>
</tbody>
</table>

The last report is on a variable that the function only assigns: nothing reads it, returns it, or takes its address.

The methods that change their receiver have no report, such as those of a `*schedule.Task`, a `*routing.Route`, a `*web.Response`, an `*inertia.Prop`, and the columns of a migration. The analyzer has a list of the others, [made from the framework's source](https://github.com/mpyw/laravel-go-lint/blob/main/internal/route/builder/table.go):

| Of | Which |
| --- | --- |
| Queries of `db`, `model`, and `search` | Every method that returns a query |
| `pagination`, `mail`, `notification`, `sms`, `broadcast` | Every method that returns a page, a mailer, a notifier, a texter, or a broadcaster, and the functions that make one, such as `mail.To` |
| `queue`, `workflow` | Those of a chain, a batch, a dispatch, and a start, and the functions that make one, such as `queue.OnQueue` |
| `httpclient`, `process` | Every method that returns a client or a runner, and the functions that make one |
| `factory`, `date`, `numeric`, `str` | Every method and function that returns a changed factory, date, decimal, or text, but for `(*factory.Faker).With` |
| `validation/rule`, and the rules of `model` | Every method that returns a changed rule, and most functions that make one |
| `routing`, `middleware`, `web`, `view` | The methods of a router, a throttle, a feature requirement, and a handler, and `view.Share`, `web.Capture`, `(*web.Request).WithContext`, and `WithHTTP` |
| `laraveltest`, `webtest` | The methods of a test's client that return one, such as `ActingAs` |

#### An answer that isn't returned

In Laravel for PHP, `$this->release(60)` puts a job back on the queue. In Go, `queue.Release` only makes an error, and `web.JSON` only a response. Neither does anything until the function returns it, and the code after the call runs.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func (j Sync) Handle(ctx context.Context) error {
 	if debug {
-		queue.Release(time.Minute)
+		return queue.Release(time.Minute)
 	}

 	return nil
 }
```

</td>
<td>⚠️ <code>this Release does nothing, since its error isn't returned: return it</code>. The job counts as done</td>
</tr>
<tr>
<td>

```diff
 func status(r *web.Request) *web.Response {
 	if debug {
-		web.JSON(db.Values{"debug": true})
+		return web.JSON(db.Values{"debug": true})
 	}

 	return web.Text("up")
 }
```

</td>
<td>⚠️ <code>this JSON sends nothing, since its response isn't returned: return it</code></td>
</tr>
</tbody>
</table>

It reads every function that only makes a `*web.Response`, such as `web.JSON`, `web.View`, `web.File`, and `inertia.Render`, and those that only make an error, with a fix where the function around the call can return it: `queue.Release`, `queue.Delete`, `queue.Fail`, `workflow.Fatal`, `workflow.RetryAfter`, `workflow.RetryAt`, `console.Exit`, and `console.Usagef`. [`authresult`](auth.md#authresult) reports the refusals, such as `web.Abort`, `web.Redirect`, and `auth.Deny`.

#### A dropped context

A context never changes. `log.With` returns a new one with the value, and only what is given that context sees it. In Laravel for PHP, `Context::add` changes the context of the whole request, so a call of `log.With` on a line of its own looks right. It does nothing, and no log line has the value.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func identify(r *web.Request, next web.Next) *web.Response {
-	log.With(r, "tenant", team)
-
-	return next(r)
+	return next(r.WithContext(log.With(r, "tenant", team)))
 }
```

</td>
<td>⚠️ <code>this With changes nothing, since it returns a new context, which is dropped: use the context it returns</code></td>
</tr>
<tr>
<td>

```diff
 func identify(r *web.Request, next web.Next) *web.Response {
-	r.WithContext(log.With(r, "tenant", team))
-
-	return next(r)
+	return next(r.WithContext(log.With(r, "tenant", team)))
 }
```

</td>
<td>⚠️ <code>this WithContext changes nothing, since it returns a new request, which is dropped: write r = r.WithContext(…)</code></td>
</tr>
<tr>
<td>

```diff
 func sales(ctx context.Context) (int, error) {
-	db.Connection(ctx, "reporting")
-
-	return db.Table("sales").Count(ctx)
+	return db.Table("sales").Count(db.Connection(ctx, "reporting"))
 }
```

</td>
<td>⚠️ <code>this Connection changes nothing, since it returns a new context, which is dropped: write ctx = db.Connection(ctx, …)</code>. The query runs on the default connection</td>
</tr>
<tr>
<td>

```diff
 func signUp(ctx context.Context, e SignedUp) error {
-	broadcast.ToOthers(ctx)
-
-	return event.Dispatch(ctx, e)
+	return event.Dispatch(broadcast.ToOthers(ctx), e)
 }
```

</td>
<td>⚠️ <code>this ToOthers changes nothing, since it returns a new context, which is dropped: write ctx = broadcast.ToOthers(ctx, …)</code></td>
</tr>
<tr>
<td>

```diff
 func dashboard(ctx context.Context) string {
-	lang.WithLocale(ctx, "es")
-
-	return lang.Get(ctx, "Dashboard")
+	return lang.Get(lang.WithLocale(ctx, "es"), "Dashboard")
 }
```

</td>
<td>⚠️ <code>this WithLocale changes nothing, since it returns a new context, which is dropped: write ctx = lang.WithLocale(ctx, …)</code>. The text stays in the language of the request</td>
</tr>
</tbody>
</table>

These are all the functions and methods of the framework that are given a context first and return a changed one, but for `db.ReadFromWriter`:

| Of | Functions and methods |
| --- | --- |
| `log` | `With`, `WithHidden`, `Without`, `WithoutHidden` |
| `auth`, `auth/social` | `WithUser`, `Fake`, `FakeDenied` |
| `db` | `Concurrent`, `Connection`, `Outside`, `TrackWrites`, `Writer` |
| `broadcast` | `ExceptSocket`, `ToOthers`, `WithRequestSocket` |
| `event`, `search` | `Muted` |
| `lang` | `WithLocale` |
| `factory`, `head`, `vite` | `WithFaker`, `NewContext`, `WithCSPNonce` |
| `*laravel.App`, `*db.DB` | `Context` |

#### A dropped agent

The agents, prompts, classifications, and other builders of `go.laravel.com/ai` return a changed copy too, and so does `ai.Decisions`. A dropped `Tools` leaves the agent without the tool, a dropped `Timeout` leaves a provider that hangs without a limit, and a dropped `Approve` leaves the run waiting for an answer.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 agent := ai.Agent("support")
-agent.Tools(search)
+agent = agent.Tools(search)
 _, _ = agent.Prompt("Where is my order?").Run(ctx)
```

</td>
<td>⚠️ <code>this Tools changes nothing, since it returns a new definition, which is dropped: write agent = agent.Tools(…)</code></td>
</tr>
<tr>
<td>

```diff
 decisions := ai.NewDecisions()
 for _, id := range ids {
-	decisions.Approve(id)
+	decisions = decisions.Approve(id)
 }
 _ = decisions
```

</td>
<td>⚠️ <code>this Approve changes nothing, since it returns a new decision list, which is dropped: write decisions = decisions.Approve(…)</code></td>
</tr>
</tbody>
</table>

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
<td>⚠️ <code>this function runs each time, since every call of laravel.Once makes a new memo</code></td>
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
db.ReadFromWriter(r)
```

</td>
<td>This marks the request itself, so its later queries read from the writer without the result.</td>
</tr>
<tr>
<td>

```go
_ = db.Connection(r, "reporting")
```

</td>
<td>The call panics when the connection isn't configured, so it may be a check. <code>db.Writer</code> is left alone in the same way.</td>
</tr>
<tr>
<td>

```go
q := db.Table("posts")
q.Scope(published)
```

</td>
<td>The call gives the query to <code>published</code>, which may do anything. A function that is written in the call has a report when it only builds what it returns.</td>
</tr>
<tr>
<td>

```go
_ = model.Query[Post]().Where("slug", "=", "first")
```

</td>
<td>A wrong column panics, so this may be a check that the column is there. <code>_ =</code> has no report when a call in the expression may refuse its value with a panic. In a test, no such call has one, since a test may want the panic, and nor has any <code>_ =</code>.</td>
</tr>
<tr>
<td>

```go
func hasSlug() (ok bool) {
	defer func() { ok = recover() == nil }()
	model.Query[Post]().Where("slug", "=", "first")
	return
}
```

</td>
<td>A wrong name panics, and the function recovers from it, so the call is a check of the name.</td>
</tr>
<tr>
<td>

```go
web.JSON("closed").WithStatus(422)
```

</td>
<td>A method of a <code>*web.Response</code> changes the response in place, so the last call has an effect. The response is lost all the same.</td>
</tr>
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

The cases are in [`builder.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/route/builder/builder.go), [`contexts.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/route/builder/contexts.go), [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/route/builder/unsure.go), and [`memo`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/app/memo).

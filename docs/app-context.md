# Application context

Most functions of Laravel Go find the application in the `ctx` that they are given. `context.Background()`, `context.TODO()`, and a test's `t.Context()` have none, so a call with one of them compiles, and panics each time it runs. One analyzer checks this for every package of the framework.

| Analyzer | Reports |
| --- | --- |
| [`appcontext`](#appcontext) | A context that is certain to have no application, given to a function or a method that panics without one, such as `queue.Dispatch(context.Background(), job)` or `model.Query[User]().First(t.Context())`, also [while Laravel starts](#a-context-that-laravel-gives-while-it-starts) |

## What it reports

| Label | What happens |
| --- | --- |
| ❌ | The code fails when it runs: a panic, an error, an error response, or a boot that stops |
| ⚠️ | Nothing fails, but the result is wrong |

In the examples, `r` is the `*web.Request` of a handler, `app` is what `laravel.New` returned, `t` is a `*testing.T`, and `client` is what `laraveltest.New` returned.

Each example of a report is a diff. The code with the `-` lines has the report, and the code with the `+` lines has none. What follows the framework's words in parentheses is a hint of the analyzer's own.

### appcontext

Pass the context that Laravel gave you: the request, or the `ctx` of a job, a listener, or a command. In a test, pass `client.Context()`. Code that starts the application itself, such as a `main` function, gets one from `app.Context(ctx)`.

#### A context without the application

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-queue.Dispatch(context.Background(), SendMail{})
+queue.Dispatch(r, SendMail{})
```

</td>
<td>❌ <code>queue.Dispatch needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client.Context() in a test, not context.Background() or t.Context()</code></td>
</tr>
<tr>
<td>

```diff
+client := laraveltest.New(t, options)
-_ = cache.Put(t.Context(), "k", "v", time.Hour)
+_ = cache.Put(client.Context(), "k", "v", time.Hour)
```

</td>
<td>❌ <code>cache.Put needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client.Context() in a test, not context.Background() or t.Context() (client is what laraveltest.New returns)</code><br><code>options</code> is the application's <code>laravel.Options</code>. A client leaves <code>t.Context()</code> as it is.</td>
</tr>
<tr>
<td>

```diff
-ctx, cancel := context.WithTimeout(
-	context.Background(), time.Minute)
+ctx, cancel := context.WithTimeout(r, time.Minute)
 defer cancel()

 _ = db.Transaction(ctx, transfer)
```

</td>
<td>❌ <code>db.Transaction needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client.Context() in a test, not context.Background() or t.Context() (ctx starts from context.Background())</code></td>
</tr>
<tr>
<td>

```diff
-ctx := context.Background()
+ctx := app.Context(context.Background())
 _ = config.From(ctx)
```

</td>
<td>❌ <code>config.From needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client.Context() in a test, not context.Background() or t.Context() (ctx starts from context.Background())</code><br>This is code that starts the application itself.</td>
</tr>
<tr>
<td>

```diff
 func (Install) Run(ctx context.Context, c *console.Console) error {
-	return laravel.Call(context.Background(), c, "migrate", "--force")
+	return laravel.Call(ctx, c, "migrate", "--force")
 }
```

</td>
<td>❌ <code>laravel.Call needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client.Context() in a test, not context.Background() or t.Context()</code><br><code>App.Call</code> has the application itself, so its <code>ctx</code> needs none.</td>
</tr>
</tbody>
</table>

The report is at the call, and the change is often where the context starts, which the hint names. In the `main` function of a command, the hint is `(in main, pass app.Context(ctx), with the app of laravel.New)`.

The analyzer follows a variable that is given one value and never assigned again, and the functions of the standard library that add to a context: `WithValue`, `WithCancel`, `WithTimeout`, and the others of `context`, and `signal.NotifyContext`. None of them can add an application.

The call can have another report too, such as [`queuejob`](queues.md#queuejob)'s on a job that can't run, or [`routeurl`](routes.md#routeurl)'s on the parameters of a URL. Each is a mistake of its own. Most often the framework finds the context first. A few functions panic for another mistake before that, such as `model.FirstOrCreate` for a wrong column, and `laravel.OnFinish` for a nil callback. The report is what they say once that is fixed.

#### A name that isn't in the code

The panic names the function that looked for the application, which isn't always the one that you called. The report has the same name, and a hint with the one in your code. Pass another context there.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-ctx := context.Background()
-_ = date.Today(ctx)
+_ = date.Today(r)
```

</td>
<td>❌ <code>date.Now needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client.Context() in a test, not context.Background() or t.Context() (the call here is date.Today) (ctx starts from context.Background())</code></td>
</tr>
<tr>
<td>

```diff
-_, _ = schema.HasTable(context.TODO(), "users")
+_, _ = schema.HasTable(r, "users")
```

</td>
<td>❌ <code>db.From needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client.Context() in a test, not context.Background() or t.Context() (the call here is schema.HasTable)</code></td>
</tr>
</tbody>
</table>

> [!NOTE]
> `model.Save`, `model.FirstOrCreate`, `workflow.StartOnce`, and `workflow.Resume` find another mistake first, and return an error for it: a model without an ID, no attributes, an empty key, and a value that JSON can't encode. The report is what they say once that is fixed.

#### A query or a mail without an application

A query, a mail, a chain of jobs, and the like take the application of the `ctx` that they are run with. The analyzer follows one back to the function that made it, through the methods between, and through a variable that is given one value and never assigned again.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 _, _ = model.Query[User]().
 	OrderByDesc("id").
-	First(context.Background())
+	First(r)
```

</td>
<td>❌ <code>a db.Table query needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client.Context() in a test, not context.Background() or t.Context() (model.Query makes a db.Table query)</code></td>
</tr>
<tr>
<td>

```diff
 users := db.Table("users")
 _, _ = users.Where("id", ">", 100).
-	Get[User](t.Context())
+	Get[User](client.Context())
```

</td>
<td>❌ <code>a db.Table query needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client.Context() in a test, not context.Background() or t.Context() (client is what laraveltest.New returns)</code></td>
</tr>
<tr>
<td>

```diff
-_ = mail.To(customer).Send(context.TODO(), shipped)
+_ = mail.To(customer).Send(r, shipped)
```

</td>
<td>❌ <code>mail.Mailer.Send needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client.Context() in a test, not context.Background() or t.Context()</code></td>
</tr>
<tr>
<td>

```diff
 _, _, _ = cache.Use("redis").
-	Get[string](context.Background(), "k")
+	Get[string](r, "k")
```

</td>
<td>❌ <code>cache.Use needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client.Context() in a test, not context.Background() or t.Context()</code></td>
</tr>
<tr>
<td>

```diff
 _ = db.Transaction(r, func(ctx context.Context) error {
 	_, err := db.Table("users").
-		Count(context.Background())
+		Count(ctx)
 	return err
 })
```

</td>
<td>❌ <code>a db.Table query needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client.Context() in a test, not context.Background() or t.Context() (pass ctx, the context of the transaction)</code></td>
</tr>
</tbody>
</table>

These start such a value. The methods that take a `ctx` are checked on it.

| Package | Functions |
| --- | --- |
| `db` and `model` | `db.Table`, `db.TableSub`, `model.Query` |
| `mail`, `notification`, `sms`, and `broadcast` | Those that take no `ctx`, such as `mail.To`, `notification.OnQueue`, `sms.To`, and `broadcast.Via` |
| `queue` | `queue.NewChain`, `queue.NewBatch`, and `Chain` and `Batch` of `queue.OnQueue` and the like |
| `process` and `httpclient` | Those that take no `ctx`, such as `process.Dir` and `httpclient.BaseURL` |
| `cache` and `storage` | `cache.Use` with a constant, `cache.Memo`, `cache.Lock`, and `Lock` of the first two, `storage.Use` |

> [!NOTE]
> In a transaction, pass the callback's `ctx`, not the request. [`dbtransaction`](database.md#dbtransaction) reports the context that opened the transaction when a query inside is given it. When that one has no application, the query has both reports, and the callback's `ctx` settles both.

#### A function that runs once

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 countUsers := laravel.Once(
 	func(ctx context.Context) (int, error) {
 		return model.Query[User]().Count(ctx)
 	})
-_, _ = countUsers(context.Background())
+_, _ = countUsers(r)
```

</td>
<td>❌ <code>laravel.Once needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client.Context() in a test, not context.Background() or t.Context() (laravel.Once made countUsers)</code><br>The functions of <code>laravel.OnceFor</code> and <code>social.UserInfo</code> are checked too.</td>
</tr>
</tbody>
</table>

A test that expects this panic on purpose is reported too. To silence it, give the context through a parameter, as `theme` below does. With golangci-lint, a `//nolint:laravelgolint` on the line works too.

#### A context that Laravel gives while it starts

`laravel.New` parses the views, and calls every `ViewFuncs` with `context.Background()` to learn the names of the functions. So a call in one that takes its `ctx` panics at the start, or at the first render when the views are read from disk. A later render calls `ViewFuncs` again with its own context, so call it in a function that `ViewFuncs` returns. The same goes for `ViewFuncs` of a `laravel.Registrar`.

`laravel.CallSeeder` needs more than the application: the context of a seeding run, which the `Run` of a seeder receives.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 _ = laravel.Options{ViewFuncs: func(ctx context.Context) template.FuncMap {
-	name := config.From(ctx).App.Name
-
-	return template.FuncMap{"app_name": func() string { return name }}
+	return template.FuncMap{"app_name": func() string {
+		return config.From(ctx).App.Name
+	}}
 }}
```

</td>
<td>❌ <code>config.From needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client.Context() in a test, not context.Background() or t.Context() (ViewFuncs runs at startup without the app: call it in a returned function)</code></td>
</tr>
<tr>
<td>

```diff
 _ = laravel.Seeder{Name: "comments", Run: func(ctx context.Context) error {
-	return laravel.CallSeeder(context.Background(), "posts")
+	return laravel.CallSeeder(ctx, "posts")
 }}
```

</td>
<td>❌ <code>laravel.CallSeeder needs a seeding run's context: call it from a seeder, with the ctx that its Run received</code></td>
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
func theme(ctx context.Context) string {
	name, _, _ := cache.Get[string](ctx, "theme")
	return name
}

theme(context.Background())
```

</td>
<td>A parameter may be any context. The analyzer doesn't look at what the callers give.</td>
</tr>
<tr>
<td>

```go
func setUp(t testing.TB) {
	_ = config.From(t.Context())
}
```

</td>
<td>A <code>testing.TB</code> may be a test type of your own, whose <code>Context</code> gives that of a client. The context of a <code>*testing.T</code>, <code>*testing.B</code>, or <code>*testing.F</code> is checked.</td>
</tr>
<tr>
<td>

```go
ctx := context.Background()
ctx = app.Context(ctx)
_ = config.From(ctx)
```

</td>
<td>The variable is assigned again, here with the application. A variable that is assigned again isn't read, whatever it is given.</td>
</tr>
<tr>
<td>

```go
_, _ = db.Exec(conn.Context(context.Background()), "select 1")
```

</td>
<td>The context comes from the framework, or from a function of yours, which may have added what the call needs. The functions of <code>db</code> need no application when the context has a connection.</td>
</tr>
<tr>
<td>

```go
ctx := auth.WithUser(context.Background(), &User{ID: 1})
_ = config.From(ctx)
```

</td>
<td>The same, though this context has no application, and the call panics.</td>
</tr>
<tr>
<td>

```go
if !db.InTransaction(context.Background()) {
	_, _ = validation.Validate(context.Background(), &form)
}
```

</td>
<td>These functions work without an application.</td>
</tr>
<tr>
<td>

```go
_, _ = db.From(r).ExecContext(context.Background(), "select 1")
_, _ = db.Table("users").On(conn).Count(context.Background())
```

</td>
<td>Each has a connection of its own, and needs no application.</td>
</tr>
<tr>
<td>

```go
func total(users *db.Query) (int, error) {
	return users.Count(context.Background())
}
```

</td>
<td>A parameter, a field, and the result of a function of yours may be a query on a connection. So may one that <code>When</code> or <code>Scope</code> gave, which run a function of yours.</td>
</tr>
<tr>
<td>

```go
_, _ = model.Query[User]().LockForUpdate().First(context.Background())
_, _ = model.Query[User]().Has("posts").First(context.Background())
_, _ = model.Related[User](post, "user").First(context.Background())
```

</td>
<td>The analyzer doesn't follow a query through every method: these, <code>Union</code>, and <code>WithCount</code> are some that end it. All three calls panic.</td>
</tr>
<tr>
<td>

```go
_, _ = CountUsers(context.Background())
```

</td>
<td><code>CountUsers</code> is a variable of the package, given <code>laravel.Once(count)</code>. Another package may assign it, since its name is exported. The call panics.</td>
</tr>
<tr>
<td>

```go
users := db.Table("users")
for _, err := range users.Chunk[User](context.Background(), 100) {
	println(err)
}
```

</td>
<td>The call of <code>Chunk</code> gives an iterator, and the panic comes when the loop starts.</td>
</tr>
<tr>
<td>

```go
_ = model.Create(context.Background(), &User{})
_, _ = model.Query[User]().Update(context.Background(), values)
```

</td>
<td>The panic has one name or another, by the hooks and the fields of the model. Both calls panic, and so does <code>Update</code> without values.</td>
</tr>
<tr>
<td>

```go
_ = laravel.Options{ViewFuncs: func(ctx context.Context) template.FuncMap {
	if ctx != context.Background() {
		_ = config.From(ctx)
	}

	return nil
}}
```

</td>
<td>A call in a <code>ViewFuncs</code> that not every run of it gets to may be kept from the startup.</td>
</tr>
</tbody>
</table>

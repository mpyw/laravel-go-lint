# Application context

Most functions of Laravel Go find the application in the `ctx` that they are given. `context.Background()`, `context.TODO()`, and a test's `t.Context()` have none, so a call with one of them compiles, and panics each time it runs. One analyzer checks this for every package of the framework.

| Analyzer | Reports |
| --- | --- |
| [`appcontext`](#appcontext) | A context that is certain to have no application, given to a function or a method that panics without one, such as `queue.Dispatch(context.Background(), job)` or `model.Query[User]().First(t.Context())` |

## What it reports

In the examples, `t` is a `*testing.T`.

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

```go
queue.Dispatch(context.Background(), SendMail{})
```

</td>
<td><code>queue.Dispatch needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client.Context() in a test, not context.Background() or t.Context()</code></td>
</tr>
<tr>
<td>

```go
_ = cache.Put(t.Context(), "k", "v", time.Hour)
```

</td>
<td><code>cache.Put needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client.Context() in a test, not context.Background() or t.Context()</code><br>A client of <code>laraveltest</code> leaves <code>t.Context()</code> as it is.</td>
</tr>
<tr>
<td>

```go
ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
defer cancel()

_ = db.Transaction(ctx, transfer)
```

</td>
<td><code>db.Transaction needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client.Context() in a test, not context.Background() or t.Context()</code></td>
</tr>
</tbody>
</table>

The analyzer follows a variable that is given one value and never assigned again, and the functions of the standard library that add to a context: `WithValue`, `WithCancel`, `WithTimeout`, and the others of `context`, and `signal.NotifyContext`. None of them can add an application.

The call can have another report too, such as [`queuejob`](queues.md#queuejob)'s on a job that can't run, or [`routeurl`](routes.md#routeurl)'s on the parameters of a URL. Each is a mistake of its own. Most often the framework finds the context first. A few functions panic for another mistake before that, such as `model.FirstOrCreate` for a wrong column, and `laravel.OnFinish` for a nil callback. The report is what they say once that is fixed.

#### A name that isn't in the code

The panic names the function that looked for the application, which isn't always the one that you called. The report has the same name.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
ctx := context.Background()
_ = date.Today(ctx)
```

</td>
<td><code>date.Now needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client.Context() in a test, not context.Background() or t.Context()</code></td>
</tr>
<tr>
<td>

```go
_, _ = schema.HasTable(context.TODO(), "users")
```

</td>
<td><code>db.From needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client.Context() in a test, not context.Background() or t.Context()</code></td>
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

```go
_, _ = model.Query[User]().OrderByDesc("id").First(context.Background())
```

</td>
<td><code>a db.Table query needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client.Context() in a test, not context.Background() or t.Context() (model.Query makes a db.Table query)</code></td>
</tr>
<tr>
<td>

```go
users := db.Table("users")
_, _ = users.Where("id", ">", 100).Get[User](t.Context())
```

</td>
<td><code>a db.Table query needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client.Context() in a test, not context.Background() or t.Context()</code></td>
</tr>
<tr>
<td>

```go
_ = mail.To(customer).Send(context.TODO(), shipped)
```

</td>
<td><code>mail.Mailer.Send needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client.Context() in a test, not context.Background() or t.Context()</code></td>
</tr>
<tr>
<td>

```go
_, _, _ = cache.Use("redis").Get[string](context.Background(), "k")
```

</td>
<td><code>cache.Use needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client.Context() in a test, not context.Background() or t.Context()</code></td>
</tr>
<tr>
<td>

```go
_ = db.Transaction(r, func(ctx context.Context) error {
	_, err := db.Table("users").Count(context.Background())
	return err
})
```

</td>
<td><code>a db.Table query needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client.Context() in a test, not context.Background() or t.Context() (pass ctx, the context of the transaction)</code></td>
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

```go
countUsers := laravel.Once(func(ctx context.Context) (int, error) {
	return model.Query[User]().Count(ctx)
})
_, _ = countUsers(context.Background())
```

</td>
<td><code>laravel.Once needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client.Context() in a test, not context.Background() or t.Context() (laravel.Once made countUsers)</code><br>The function of <code>laravel.OnceFor</code> is checked too.</td>
</tr>
</tbody>
</table>

A test that expects this panic on purpose is reported too. To silence it, give the context through a parameter, as `theme` below does. With golangci-lint, a `//nolint:laravelgolint` on the line works too.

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
for range db.Table("users").Chunk[User](context.Background(), 100) {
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
<td>The panic has one name or another, by the hooks and the fields of the model. <code>Update</code> does nothing when there are no values. The first call panics.</td>
</tr>
</tbody>
</table>

## How it is checked

| Check | What it shows |
| --- | --- |
| [The table of functions](https://github.com/mpyw/laravel-go-lint/blob/main/internal/appcontext/table/table.go) | A test makes the table from the framework's source. It follows each function that takes a context through the code, and keeps those that reach the panic in every case. A framework upgrade that changes one fails the test. |
| [Each function of the table](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/oracle/appcontext_table_test.go) | The oracle calls all of them with `t.Context()`. Each must panic, with the name that the table has. |
| [Each receiver](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/oracle/appcontext_unbound_test.go) | [Their table](https://github.com/mpyw/laravel-go-lint/blob/main/internal/appcontext/table/unbound.go) comes from the source too. The oracle calls each function that makes one, each method that gives another, and each method that needs the application, and each must panic with the table's name. |
| [Where contexts come from](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/appcontext) | The oracle runs each case, in a test that has a client of `laraveltest`. Each case with a report must panic with its words, and each case without one must run. |
| [Controls](https://github.com/mpyw/laravel-go-lint/blob/main/scripts/controls.sh) | Each check above fails when a known bug is put in. |

The invariants are in [`INVARIANTS.md`](https://github.com/mpyw/laravel-go-lint/blob/main/proof/INVARIANTS.md), family X.

## What is still planned

- The contexts that Laravel gives while the application starts, such as that of `laravel.Options.ViewFuncs`, which have no application

The plan is in [mpyw/laravel-go-lint#14](https://github.com/mpyw/laravel-go-lint/issues/14), which lists every planned check, in order of value.

# Application context

Most functions of Laravel Go find the application in the `ctx` that they are given. `context.Background()`, `context.TODO()`, and a test's `t.Context()` have none, so a call with one of them compiles, and panics each time it runs. One analyzer checks this for every package of the framework.

| Analyzer | Reports |
| --- | --- |
| [`appcontext`](#appcontext) | A context that is certain to have no application, given to a function or a method that panics without one, such as `queue.Dispatch(context.Background(), job)` |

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
_, _, _ = cache.Use("redis").Get[string](context.Background(), "k")
```

</td>
<td>A method that needs the application only when its receiver has none, as this one and that of <code>mail.To</code> do, isn't checked yet. The call panics.</td>
</tr>
<tr>
<td>

```go
_, _ = model.Query[User]().First(context.Background())
_ = model.Create(context.Background(), &User{})
```

</td>
<td>Nor are the methods of a query, and the functions of <code>model</code> whose panic has one name or another, by the hooks and the fields of the model. Both calls panic.</td>
</tr>
</tbody>
</table>

## How it is checked

| Check | What it shows |
| --- | --- |
| [The table of functions](https://github.com/mpyw/laravel-go-lint/blob/main/internal/appcontext/table/table.go) | A test makes the table from the framework's source. It follows each function that takes a context through the code, and keeps those that reach the panic in every case. A framework upgrade that changes one fails the test. |
| [Each function of the table](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/oracle/appcontext_table_test.go) | The oracle calls all of them with `t.Context()`. Each must panic, with the name that the table has. |
| [Where contexts come from](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/appcontext/bare) | The oracle runs each case, in a test that has a client of `laraveltest`. Each case with a report must panic with its words, and each case without one must run. |
| [Controls](https://github.com/mpyw/laravel-go-lint/blob/main/scripts/controls.sh) | Each check above fails when a known bug is put in. |

The invariants are in [`INVARIANTS.md`](https://github.com/mpyw/laravel-go-lint/blob/main/proof/INVARIANTS.md), family X.

## What is still planned

- A method on a receiver without an application of its own, such as `queue.NewChain(a, b).Dispatch(context.Background())`, given such a context
- The function from `laravel.Once` or `OnceFor` called with such a context

The plan is in [mpyw/laravel-go-lint#14](https://github.com/mpyw/laravel-go-lint/issues/14), which lists every planned check, in order of value.

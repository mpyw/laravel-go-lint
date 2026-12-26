# Background work

Work that runs after a response, a commit, or a function is checked today: it may use a request, a transaction, or a context that is over by then.

| Analyzer | Reports |
| --- | --- |
| [`backgroundctx`](#backgroundctx) | [Background work](#work-that-uses-the-request) that runs a query or an HTTP request with the request that started it, which fails once the response is sent, [work after a commit or after the handler](#work-that-uses-a-transaction-that-has-ended) that uses the transaction, [cleanup](#cleanup-that-uses-the-request) that uses the request, and [work](#work-that-uses-a-canceled-context), or a stream of an agent, that uses a context after its `defer cancel()` |

## What it reports

| Label | What happens |
| --- | --- |
| ❌ | The code fails when it runs: a panic, an error, an error response, or a boot that stops |
| ⚠️ | Nothing fails, but the result is wrong |

In the examples, `r` is the `*web.Request` of a handler, `order` is a model, and `url` is a string.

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
<td>❌ <code>model.Create fails when it runs after the response, since r is canceled then: use ctx</code></td>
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
<td>❌ <code>httpclient.Client.Post fails when it runs after the response, since r.Context() is canceled then: name the context of this function literal, such as ctx, and use it</code></td>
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
<td>❌ <code>httpclient.Client.Post in requests.orderShipped fails when it runs after the response, since r is canceled then: use ctx</code></td>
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
<td>❌ <code>model.Builder.Count fails when it runs after the response, since r is canceled then: use ctx</code></td>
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
<td>❌ <code>model.Create fails when it runs after the response, since r is canceled then: use tx</code></td>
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
<td>❌ <code>the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db.Outside(ctx), or run it after the commit with db.AfterCommit (use ctx: the transaction of tx has ended)</code></td>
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
<td>❌ <code>the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db.Outside(ctx), or run it after the commit with db.AfterCommit (use ctx: the transaction of tx has ended)</code></td>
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
<td>❌ <code>the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db.Outside(ctx), or run it after the commit with db.AfterCommit (use r: the transaction of tx has ended)</code></td>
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
<td>❌ <code>the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db.Outside(ctx), or run it after the commit with db.AfterCommit (use ctx: the transaction of tx has ended)</code></td>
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
<td>❌ <code>model.Create fails here, since r is canceled before this function runs: use context.WithoutCancel(r)</code></td>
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
<td>❌ <code>httpclient.Client.Post fails when it runs after the function around it returns, since defer cancel() cancels ctx then: name the context of this function literal, such as ctx, and use it</code></td>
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
<td>❌ <code>model.Create fails here, since defer cancel() cancels ctx before this function runs: use context.WithoutCancel(ctx)</code></td>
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
<td>❌ <code>the visitor gets no answer, since defer cancel() cancels ctx before the stream runs: pass r to Stream</code></td>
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

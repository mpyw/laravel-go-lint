# Application, config and console

Work that runs later is checked today, by one analyzer. The other checks are [planned](#what-is-still-planned).

| Analyzer | Reports |
| --- | --- |
| [`backgroundctx`](#backgroundctx) | [Background work](#work-that-uses-the-request) that runs a query or an HTTP request with the request that started it, which fails once the response is sent, [work after a commit](#work-that-uses-a-transaction-that-has-ended) that uses the transaction, and [cleanup](#cleanup-that-uses-the-request) that uses the request |

## What it reports

In the examples, `r` is the `*web.Request` of a handler, `order` is a model, and `url` is a string.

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

```go
r.Background(func(ctx context.Context) error {
	return model.Create(r, &order)
})
```

</td>
<td><code>r is canceled once the response is sent, and this work may still run then, so model.Create fails: use ctx instead</code></td>
</tr>
<tr>
<td>

```go
laravel.Background(r, func(context.Context) error {
	_, err := httpclient.Post(r.Context(), url)

	return err
})
```

</td>
<td><code>r.Context() is canceled once the response is sent, and this work may still run then, so httpclient.Post fails: use the context that the function is given instead</code></td>
</tr>
<tr>
<td>

```go
func orderShipped(ctx context.Context, url string) error {
	_, err := httpclient.Post(ctx, url)

	return err
}

r.Background(func(ctx context.Context) error {
	return orderShipped(r, url)
})
```

</td>
<td><code>r is canceled once the response is sent, and this work may still run then, so httpclient.Post in requests.orderShipped fails: use ctx instead</code></td>
</tr>
<tr>
<td>

```go
cache.Flexible(r, "orders", time.Minute, time.Hour, func(ctx context.Context) (int, error) {
	return model.Query[Order]().Count(r)
})
```

</td>
<td><code>r is canceled once the response is sent, and this work may still run then, so model.Builder.Count fails: use ctx instead</code></td>
</tr>
<tr>
<td>

```go
r.Background(func(ctx context.Context) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		return model.Create(r, &order)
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

```go
db.Transaction(r, func(tx context.Context) error {
	laravel.Background(tx, func(ctx context.Context) error {
		return model.Create(tx, &order)
	})

	return nil
})
```

</td>
<td><code>the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db.Outside(ctx), or run it after the commit with db.AfterCommit</code></td>
</tr>
<tr>
<td>

```go
db.Transaction(r, func(tx context.Context) error {
	return db.AfterCommit(tx, func(ctx context.Context) error {
		_, err := db.Table("orders").Count(tx)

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

`r.AfterResponse` runs its function after Laravel has canceled the request's context. A query or an HTTP request with `r` fails there each time, with `context canceled`. The function is given no context and returns no error, so nothing shows the failure unless the function does. `context.WithoutCancel(r)` works there.

The report is in the analyzer's own words.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
r.AfterResponse(func() {
	_ = model.Create(r, &order)
})
```

</td>
<td><code>r is canceled before this function runs, so model.Create fails: use context.WithoutCancel(r) instead</code></td>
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

## How it is checked

| Check | What it shows |
| --- | --- |
| [Background work](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/app/background) | The oracle sends a request to each case, and holds its work until the response is sent. Each work with a report must then fail with `context canceled`, and each without one must pass. |
| [Work after a commit](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/app/outlived) | The oracle commits the transaction of each case. Each work with a report must then fail with the framework's words, and each without one must pass. |
| [Controls](https://github.com/mpyw/laravel-go-lint/blob/main/scripts/controls.sh) | Each check above fails when a known bug is put in. |

The invariants are in [`INVARIANTS.md`](https://github.com/mpyw/laravel-go-lint/blob/main/proof/INVARIANTS.md), family O.

## What is still planned

- `ServicesOf[T]` for a type that nothing registers
- A checked feature flag that is not registered
- A prompt whose `Default`, `Defaults`, or `Validate` type differs from its answer type
- An optional command method with the wrong signature, which Laravel ignores

The plan is in [mpyw/laravel-go-lint#11](https://github.com/mpyw/laravel-go-lint/issues/11), which lists every planned check, in order of value.

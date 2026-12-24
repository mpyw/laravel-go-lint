# Application, config and console

Background work is checked today, by one analyzer. The other checks are [planned](#what-is-still-planned).

| Analyzer | Reports |
| --- | --- |
| [`backgroundctx`](#backgroundctx) | [Background work](#work-that-uses-the-request) that runs a query or an HTTP request with the request that started it, which fails once the response is sent |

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

It is silent too on a method called through an interface, on an `r` that the function assigns, and on a context derived from the request's, such as one of `log.With(r, ...)`. In a transaction that `r` opens, [`dbtransaction`](database.md#dbtransaction) reports the `r` in the function of a `cache.Flexible`, so this analyzer doesn't.

The cases are in [`background.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/app/background/background.go) and [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/app/background/unsure.go).

## How it is checked

| Check | What it shows |
| --- | --- |
| [Background work](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/app/background) | The oracle sends a request to each case, and holds its work until the response is sent. Each work with a report must then fail with `context canceled`, and each without one must pass. |
| [Controls](https://github.com/mpyw/laravel-go-lint/blob/main/scripts/controls.sh) | Each check above fails when a known bug is put in. |

The invariants are in [`INVARIANTS.md`](https://github.com/mpyw/laravel-go-lint/blob/main/proof/INVARIANTS.md), family O.

## What is still planned

- `ServicesOf[T]` for a type that nothing registers
- A checked feature flag that is not registered
- A prompt whose `Default`, `Defaults`, or `Validate` type differs from its answer type
- An optional command method with the wrong signature, which Laravel ignores

The plan is in [mpyw/laravel-go-lint#11](https://github.com/mpyw/laravel-go-lint/issues/11), which lists every planned check, in order of value.

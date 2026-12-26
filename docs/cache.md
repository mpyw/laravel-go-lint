# Cache and Redis

Cache locks, and closes of a Redis client, are checked today. The other checks are [planned](#what-is-still-planned).

| Analyzer | Reports |
| --- | --- |
| [`cachelock`](#cachelock) | [Work that runs without its cache lock](#work-without-the-lock), since the result of `Acquire` is dropped, and a [`Release`](#a-lock-that-is-never-released) that never frees the lock |
| [`redisclient`](#redisclient) | A [`Close` of a shared Redis client](#closing-a-shared-client), such as `defer redis.From(r).Close()`, which fails every later command on it |

## What it reports

| Label | What happens |
| --- | --- |
| ❌ | The code fails when it runs: a panic, an error, an error response, or a boot that stops |
| ⚠️ | Nothing fails, but the result is wrong |

In the examples, `r` is the `*web.Request` of a handler, and `generate` is a function that needs a lock.

Each example is a diff. The code with the `-` lines has the report, and the code with the `+` lines has none.

### cachelock

A lock of `cache` that is taken or released wrongly gives no error. One with a lifetime without a unit is [`durationunit`](dates.md#durationunit)'s. The work runs, and only two processes at the same moment show that nothing kept the second out. These reports are in our words, since the framework says nothing.

#### A lock that is never released

Each call of `cache.Lock` makes a lock with an owner of its own, also for the same name. Only the owner that took a lock can release it, so `Release` on a new one returns false, and the lock stays until its lifetime ends.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-if err := cache.Lock("reports", time.Minute).
-	Block(r, time.Second); err != nil {
+lock := cache.Lock("reports", time.Minute)
+if err := lock.Block(r, time.Second); err != nil {
 	return
 }
-defer cache.Lock("reports", time.Minute).Release(r)
+defer lock.Release(r)
 _ = generate(r)
```

</td>
<td>⚠️ <code>this Release never frees the lock, since this is another cache.Lock than the one that acquired it: call Release on that one, or, in another process, on cache.RestoreLock with its Owner</code></td>
</tr>
</tbody>
</table>

To release a lock in another process, such as a job, give it `lock.Owner()`, and call `cache.RestoreLock(name, owner).Release(ctx)` there.

#### Work without the lock

`Acquire` returns false when another holds the lock, without an error. When the program drops that result, it goes on in both cases. The report is given only when the function releases the same lock later, which says that the code between the two needs it.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 lock := cache.Lock("reports", time.Minute)
-if _, err := lock.Acquire(r); err != nil {
+if ok, err := lock.Acquire(r); err != nil || !ok {
 	return
 }
 defer lock.Release(r)
 _ = generate(r)
```

</td>
<td>⚠️ <code>two processes can run this work at once, since the first result of Acquire is dropped: go on only when it is true</code></td>
</tr>
<tr>
<td>

```diff
 lock := cache.Lock("reports", time.Minute)
-lock.Block(r, 5*time.Second)
+if err := lock.Block(r, 5*time.Second); err != nil {
+	return
+}
 defer lock.Release(r)
 _ = generate(r)
```

</td>
<td>⚠️ <code>two processes can run this work at once, since the error of Block is dropped: go on only when it is nil</code></td>
</tr>
</tbody>
</table>

`Run` and `BlockRun` do all of it, and are the shorter way when the work fits in a function.

### redisclient

The framework keeps one client for each Redis connection, and gives it to each caller: to `redis.From`, to `redis.Connection`, to the cache, and to the sessions. The application closes them when it closes. These reports are in our words, since the framework says nothing when the client is closed.

#### Closing a shared client

After a `Close`, every command on the connection fails with `redis: client is closed`, in this request and in all the others, until the application restarts. The error doesn't say who closed the client.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 reports := redis.Connection(r, "reports")
-defer reports.Close()
 _ = reports.Incr(r, "reports:count").Err()
```

</td>
<td>❌ <code>every later command on this Redis connection fails, since this Close closes the client that the application shares: remove the Close</code></td>
</tr>
</tbody>
</table>

The analyzer reads the client of `redis.From`, of `redis.Connection`, and of `Client` of `redis.Manager(ctx)`, also through a local variable that holds nothing else.

A `defer client.Close()` in a helper that `main` calls has a report too. The application closes the client when it closes, so removing the line is harmless there as well.

## When it stays silent

### Silent cases of `cachelock`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
_, _ = cache.Lock("seen:"+name, time.Hour).Acquire(r)
```

</td>
<td>This is right when the lock is a mark that ends by itself. The function never releases it.</td>
</tr>
<tr>
<td>

```go
lock := cache.Lock("reports", time.Minute)
_ = lock.Block(r, time.Second)
defer lock.Release(r)
_ = generate(r)
```

</td>
<td>The code drops the error in so many words, so it may mean to go on. <code>_, _ = lock.Acquire(r)</code> has no report for the same reason. The work runs without the lock after a second.</td>
</tr>
<tr>
<td>

```go
_ = db.Transaction(r, func(tx context.Context) error {
	return cache.Lock("reports", time.Minute).
		BlockRun(tx, time.Second, generate)
})
```

</td>
<td>The lock is free before the transaction commits, so another process may read the rows as they were. On SQLite, the lock joins the transaction, and this is right. The analyzer can't tell which database runs. Take the lock around the transaction.</td>
</tr>
</tbody>
</table>

A file of a test has no report: it may take a lock wrongly to see what happens. Nor has a lock in a field, or one that another function is given too.

The cases are in [`locked.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/infra/locked/locked.go) and [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/infra/locked/unsure.go).

### Silent cases of `redisclient`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
news := redis.From(r).Subscribe(r, "news")
defer news.Close()
```

</td>
<td>This is right. A subscription has a connection of its own.</td>
</tr>
<tr>
<td>

```go
closing := func(client redis.Client) error { return client.Close() }
_ = closing(redis.From(r))
```

</td>
<td>This closes the shared client. The analyzer doesn't follow a client into a function, nor out of one.</td>
</tr>
</tbody>
</table>

A package that calls `Add` or `Remove` of `redis.Manager(ctx)` anywhere has no report, and neither has one that imports such a package, itself or through others: `Add` leaves a replaced client open, so closing it is right. A file of a test has no report: it may close a client to make its commands fail. Nor has the `main` function of a program, which ends right after. A client in a field or a package variable has none, and neither has one of a registry that `redis.New` makes.

One right `Close` still has a report: that of a replaced client in a package that doesn't import the one that calls `Add`. It is rare, since the client must be taken before the `Add` and closed after it, and the two packages can keep that order only through `main`, or through a function or an interface that one of them is given. Close the client in the package that replaces it, or silence the line. With golangci-lint, a `//nolint:laravelgolint` on it works.

The cases are in [`closed.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/infra/closed/closed.go) and [`freed.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/infra/swapped/freed/freed.go).

## What is still planned

- A cache lock with a constant lifetime that isn't positive
- Acquiring a lock from `RestoreLock`

The plan is in [mpyw/laravel-go-lint#3](https://github.com/mpyw/laravel-go-lint/issues/3), which lists every planned check, in order of value.

# Config and feature flags

Writes of one request to what every request shares are checked today: the configuration, a feature flag, and the cache.

| Analyzer | Reports |
| --- | --- |
| [`sharedwrite`](#sharedwrite) | [Writes of a request](#a-write-that-other-requests-see) to the configuration or a feature flag, and [one user's value in the cache](#one-users-value-under-a-key-for-everyone) |

## What it reports

| Label | What happens |
| --- | --- |
| ❌ | The code fails when it runs: a panic, an error, an error response, or a boot that stops |
| ⚠️ | Nothing fails, but the result is wrong |

In the examples, `r` is the `*web.Request` of a handler.

Each example is a diff. The code with the `-` lines has the report, and the code with the `+` lines has none.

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
<td>⚠️ <code>this changes the configuration of every request, since they all share one Config</code></td>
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
<td>⚠️ <code>this changes search for every request, since they all share the flag</code></td>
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
<td>⚠️ <code>every user sees the value of the first user, since the function reads auth.ID and the key is "orders" for all: write "orders:"+auth.ID(r)</code></td>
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

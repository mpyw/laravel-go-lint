# Dates and durations

The layouts of dates, and durations without a unit, are checked today.

| Analyzer | Reports |
| --- | --- |
| [`dateformat`](#dateformat) | A `date.Date` that is [formatted by a layout of PHP](#a-layout-without-a-date), such as `Y-m-d`, which writes the layout itself |
| [`durationunit`](#durationunit) | A number without a unit that any part of the framework takes as a duration, such as `cache.Put(ctx, key, value, 60)`, which is 60 nanoseconds |

## What it reports

| Label | What happens |
| --- | --- |
| ❌ | The code fails when it runs: a panic, an error, an error response, or a boot that stops |
| ⚠️ | Nothing fails, but the result is wrong |

In the examples, `r` is the `*web.Request` of a handler, `due` is a `date.Date`, `team` is a string, `id` is a number, and `generate` is a function that needs a lock.

Each example is a diff. The code with the `-` lines has the report, and the code with the `+` lines has none.

### dateformat

#### A layout without a date

`date.Date.Format` takes a layout of Go, which writes a date as January 2, 2006. Go finds no date in `Y-m-d`, so the page shows `Y-m-d` for every date.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 name =
-	due.Format("Y-m-d")
+	due.Format("2006-01-02")
```

</td>
<td>⚠️ <code>Format writes the text `Y-m-d` for every date, since Go finds no date or time in it: write it with January 2, 2006, as in `2006-01-02`</code></td>
</tr>
</tbody>
</table>

### durationunit

A `time.Duration` counts nanoseconds, and Go takes a plain number for one. Laravel for PHP takes a plain number in many of the same places, and each place has its unit: `Cache::put('report', $team, 60)` counts seconds, `cookie('seen', '1', 60)` and the lifetime of a session count minutes, and the sleep of `Http::retry(3, 100)` counts milliseconds. The same 60 in Go compiles, and is over at once. The framework takes it as it is, and in most places nothing says so.

The analyzer reads every function, method, and field of the framework that takes a `time.Duration`, or a list of them: lifetimes, waits, timeouts, delays, backoffs, and the ages of cookies and headers. The report is in our words. It names the function or the field, and not what happens then.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-_ = cache.Put(r, "report", team, 60)
+_ = cache.Put(r, "report", team, 60*time.Second)
```

</td>
<td>⚠️ <code>cache.Put gets 60 nanoseconds, since the number has no unit: write its unit, as in 60*time.Second</code><br>The value is gone at once, and each reader makes it again.</td>
</tr>
<tr>
<td>

```diff
-lock := cache.Lock("reports", 10)
+lock := cache.Lock("reports", 10*time.Second)
 _, _ = lock.Run(r, generate)
```

</td>
<td>⚠️ <code>cache.Lock gets 10 nanoseconds, since the number has no unit: write its unit, as in 10*time.Second</code><br>The lock is free before the work starts, so two processes do it at once.</td>
</tr>
<tr>
<td>

```diff
 link, err := urls.TemporarySignedRoute(r, "invoice",
-	3600, "id", id)
+	3600*time.Second, "id", id)
 fmt.Println(link, err)
```

</td>
<td>❌ <code>urls.TemporarySignedRoute gets 3600 nanoseconds, since the number has no unit: write its unit, as in 3600*time.Second</code><br>Each visitor finds the link expired.</td>
</tr>
<tr>
<td>

```diff
 options := queue.Options{
-	Timeout: 120,
+	Timeout: 120 * time.Second,
 }
 fmt.Println(options)
```

</td>
<td>❌ <code>Timeout gets 120 nanoseconds, since the number has no unit: write its unit, as in 120*time.Second</code><br>The context of the job is over before it runs.</td>
</tr>
</tbody>
</table>

A number has a report when it is a constant that names no `time.Duration`, and when it can't be meant in nanoseconds: it is below a million, which is a millisecond, or a whole number of days in seconds, such as the 2592000 of 30 days, up to three years. The number may be in a constant of the package, also in one declared as `const ttl time.Duration = 60`, or in a conversion, such as `time.Duration(60)`.

> [!NOTE]
> Three places round a short time up: the `redis` store to a millisecond, the `database` store to the precision of its connection, a microsecond unless `TimePrecision` says more, and `cookie.New` to a second.

## When it stays silent

### Silent cases of `dateformat`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
name = due.Format("Y-m-d 15:04")
```

</td>
<td>Go finds a time in <code>15:04</code>, so the layout is not the same for every date.</td>
</tr>
<tr>
<td>

```go
name = due.Format(input)
```

</td>
<td>The layout isn't a constant.</td>
</tr>
<tr>
<td>

```go
name = time.Now().Format("Y-m-d")
```

</td>
<td><code>time.Time</code> is the standard library's, and such a time may have nothing to do with the framework.</td>
</tr>
</tbody>
</table>

The cases are in [`dates`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/infra/dates).

### Silent cases of `durationunit`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
_ = cache.Put(r, "report", team, 5_000_000)
```

</td>
<td>This is 5 milliseconds, and may be meant.</td>
</tr>
<tr>
<td>

```go
_ = cache.Lock("reports", 1).ForceRelease(r)
```

</td>
<td>This is right. <code>ForceRelease</code> doesn't use the lifetime.</td>
</tr>
<tr>
<td>

```go
ttl := time.Duration(id)
_ = cache.Put(r, "report", team, ttl)
```

</td>
<td>Only a constant is read. The value may be gone at once.</td>
</tr>
<tr>
<td>

```go
time.Sleep(60)
```

</td>
<td>Only the framework's own functions and fields are read.</td>
</tr>
<tr>
<td>

```go
options := queue.Options{Backoff: []time.Duration{time.Second}}
options.Backoff[0] = 10
```

</td>
<td>An element that is assigned isn't read. The job runs again at once.</td>
</tr>
<tr>
<td>

```go
release := queue.Release
_ = release(60)
```

</td>
<td>A function in a variable isn't followed. The job runs again at once.</td>
</tr>
<tr>
<td>

```go
options := queue.Options{Timeout: time.Minute}
options.Timeout *= 2
```

</td>
<td>This is right: the 2 is a number of times.</td>
</tr>
</tbody>
</table>

A constant with a type that another package declares has no report, since its declaration isn't read, and nor has a literal of a struct without the names of its fields.

A zero or a negative number has no report, since it often stands for no limit. Nor has a file of a test, which may want no wait to speak of. A `TimePrecision` is left alone, since a wrong one stops the boot. The cases are in [`unitless`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/infra/unitless).

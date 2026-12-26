# Logging and tracing

The keys and values of a log and a trace are checked today.

[`droppedresult`](dropped-results.md#a-dropped-context) reports a `log.With` whose result is dropped.

| Analyzer | Reports |
| --- | --- |
| [`logattr`](#logattr) | Values without a key, and keys without a value, that [`log.With` and `tracing.Start`](#a-key-without-a-value) are given |

## What it reports

| Label | What happens |
| --- | --- |
| ❌ | The code fails when it runs: a panic, an error, an error response, or a boot that stops |
| ⚠️ | Nothing fails, but the result is wrong |

In the examples, `order` is a model, and `id` is a string.

Each example is a diff. The code with the `-` lines has the report, and the code with the `+` lines has none.

### logattr

#### A key without a value

`log.With` and `tracing.Start` take keys and values in turns, as `slog.Info` does. When one is missing, `slog` gives the value the key `!BADKEY`, and nothing fails. Each log line then has `"!BADKEY":"tenant"`, and a search of the logs for the tenant finds none. `go vet` reports this for the functions of `log/slog`, and doesn't know these two.

`log.With` keeps one value for each key, so a second `!BADKEY` replaces the first. An empty `[]slog.Attr` leaves nothing at all.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-ctx = log.With(ctx, "order")
+ctx = log.With(ctx, "order", order.ID)
```

</td>
<td>⚠️ <code>log.With puts "order" under the key "!BADKEY", since no value follows it</code></td>
</tr>
<tr>
<td>

```diff
-ctx = log.With(ctx, order.ID)
+ctx = log.With(ctx, "order", order.ID)
```

</td>
<td>⚠️ <code>log.With puts order.ID under the key "!BADKEY", since a key must be a string, not an int64</code></td>
</tr>
<tr>
<td>

```diff
-ctx, span := tracing.Start(ctx, "Ship", semconv.UserIDKey, id)
+ctx, span := tracing.Start(ctx, "Ship", string(semconv.UserIDKey), id)
 defer span.End()
```

</td>
<td>⚠️ <code>tracing.Start puts semconv.UserIDKey under the key "!BADKEY", since a key must be a string, not an attribute.Key: write string(semconv.UserIDKey)</code>. <code>semconv.UserIDKey.String(id)</code> works too</td>
</tr>
<tr>
<td>

```diff
 pairs := []any{"order", order.ID}
-ctx = log.With(ctx, pairs)
+ctx = log.With(ctx, pairs...)
```

</td>
<td>⚠️ <code>log.With puts pairs under the key "!BADKEY", since a key must be a string, not a []any: write pairs...</code></td>
</tr>
<tr>
<td>

```diff
-ctx = log.With(ctx, map[string]any{"order": order.ID})
+ctx = log.With(ctx, "order", order.ID)
```

</td>
<td>⚠️ <code>log.With puts map[string]any{…} under the key "!BADKEY", since a key must be a string, not a map[string]any</code></td>
</tr>
</tbody>
</table>

Only the first argument of a call without a key has a report. The attributes of `tracing.Start` matter only when the application exports traces.

## When it stays silent

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
ctx = log.With(ctx, slog.Int64("order", order.ID), "path", order.Path)
```

</td>
<td>This is right. A <code>slog.Attr</code> holds its own key, and for <code>tracing.Start</code> an <code>attribute.KeyValue</code> does too.</td>
</tr>
<tr>
<td>

```go
func tag(ctx context.Context, key any) context.Context {
	return log.With(ctx, key, "order")
}
```

</td>
<td><code>key</code> may hold a string, or a <code>slog.Attr</code>. After it, the analyzer can't tell the keys from the values.</td>
</tr>
<tr>
<td>

```go
pairs := []any{"order"}
ctx = log.With(ctx, pairs...)
```

</td>
<td>The analyzer doesn't read what a slice holds.</td>
</tr>
</tbody>
</table>

The cases are in [`paired`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/app/paired).

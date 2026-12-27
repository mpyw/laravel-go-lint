# Numbers

Texts that are read as a decimal number are checked.

| Analyzer | Reports |
| --- | --- |
| [`numeric`](#numeric) | A [constant text](#a-text-that-is-no-decimal) that isn't a decimal number, such as `1,000.00` |

## What it reports

| Label | What happens |
| --- | --- |
| ❌ | The code fails when it runs: a panic, an error, an error response, or a boot that stops |
| ⚠️ | Nothing fails, but the result is wrong |

Each example is a diff. The code with the `-` lines has the report, and the code with the `+` lines has none.

### numeric

#### A text that is no decimal

`numeric.MustParse` panics on a text that isn't a decimal number, and `numeric.Parse` returns the same words as an error. A decimal has no thousands separator, no currency, and no space. In a package-level variable, the panic ends the program as it starts, before `main` runs.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-_ = numeric.MustParse("1,000.00")
+_ = numeric.MustParse("1000.00")
```

</td>
<td>❌ <code>"1,000.00" isn't a decimal number, such as 19.99</code></td>
</tr>
<tr>
<td>

```diff
-_, _ = numeric.Parse("$19.99")
+_, _ = numeric.Parse("19.99")
```

</td>
<td>❌ <code>"$19.99" isn't a decimal number, such as 19.99</code></td>
</tr>
<tr>
<td>

```diff
-var vat = numeric.MustParse("0,19")
+var vat = numeric.MustParse("0.19")
```

</td>
<td>❌ <code>"0,19" isn't a decimal number, such as 19.99</code></td>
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
_, _ = numeric.Parse(input)
```

</td>
<td>The text is known only when the program runs.</td>
</tr>
<tr>
<td>

```go
_ = numeric.MustParse(strings.TrimPrefix("$19.99", "$"))
```

</td>
<td>Only a constant is read.</td>
</tr>
</tbody>
</table>

The cases are in [`decimal.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/infra/decimal/decimal.go).

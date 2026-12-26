# Numbers

Texts that are read as a decimal number, and comparisons of decimals, are checked today. The other checks are [planned](#what-is-still-planned).

| Analyzer | Reports |
| --- | --- |
| [`numeric`](#numeric) | A [constant text](#a-text-that-is-no-decimal) that isn't a decimal number, such as `1,000.00`, and [decimals compared with `==`](#decimals-compared-with-), which is false for equal amounts |

## What it reports

| Label | What happens |
| --- | --- |
| ❌ | The code fails when it runs: a panic, an error, an error response, or a boot that stops |
| ⚠️ | Nothing fails, but the result is wrong |

In the examples, `order.Total` and `invoice.Total` are each a `numeric.Decimal`, and `prices` is a list of them.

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

#### Decimals compared with `==`

In PHP, `$order->total == $invoice->total` compares two amounts. In Go, `==` compares the fields of a `numeric.Decimal`, and one of them is a pointer to the number. So 12.50 from one row isn't equal to 12.50 from another, nor to `numeric.MustParse("12.50")`. A copy of a value is equal to it. Nothing fails, and the branch isn't taken. `Equal` and `Cmp` compare the numbers, and take 1.5 and 1.50 for equal.

A map, a `switch`, and the functions of `slices` that take no function compare in the same way.

> [!NOTE]
> Reported upstream as [#936](https://github.com/laravel/go-framework/issues/936).

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-if order.Total == invoice.Total {
+if order.Total.Equal(invoice.Total) {
 	fmt.Println("paid")
 }
```

</td>
<td>⚠️ <code>== can be false for two equal amounts, since it compares pointers, not amounts: write order.Total.Equal(invoice.Total)</code></td>
</tr>
<tr>
<td>

```diff
-if order.Total != invoice.Total {
+if !order.Total.Equal(invoice.Total) {
 	fmt.Println("still open")
 }
```

</td>
<td>⚠️ <code>!= can be true for two equal amounts, since it compares pointers, not amounts: write !order.Total.Equal(invoice.Total)</code></td>
</tr>
<tr>
<td>

```diff
-switch order.Total {
+switch {
-case numeric.FromInt(0):
+case order.Total.Equal(numeric.FromInt(0)):
 	fmt.Println("free")
 }
```

</td>
<td>⚠️ <code>this case can miss an equal amount, since it compares pointers, not amounts: write order.Total.Equal(numeric.FromInt(0)) as a case of a switch without a value</code><br><code>IsZero</code> says the same here.</td>
</tr>
<tr>
<td>

```diff
-_ = slices.Contains(prices, invoice.Total)
+_ = slices.ContainsFunc(prices,
+	invoice.Total.Equal)
```

</td>
<td>⚠️ <code>slices.Contains can miss an equal amount, since it compares pointers, not amounts: write slices.ContainsFunc(prices, invoice.Total.Equal)</code><br><code>slices.Index</code>, <code>slices.Equal</code>, and <code>slices.Compact</code> are read too.</td>
</tr>
<tr>
<td>

```diff
-counts := map[numeric.Decimal]int{}
+counts := map[string]int{}
 for _, price := range prices {
-	counts[price]++
+	counts[price.Round(2).String()]++
 }
```

</td>
<td>⚠️ <code>this map can hold two entries for equal amounts, since it compares pointers, not amounts</code><br>Each price gets an entry of its own. The text of 1.5 isn't that of 1.50, so round to the digits that your amounts have. <code>Round</code> drops what is after them.</td>
</tr>
<tr>
<td>

```diff
 type Line struct {
 	Name  string
 	Price numeric.Decimal
 }

 func same(a, b Line) bool {
-	return a == b
+	return a.Name == b.Name &&
+		a.Price.Equal(b.Price)
 }
```

</td>
<td>⚠️ <code>== can be false for two equal values of requests.Line, since it compares the pointer in Price, not its amount</code></td>
</tr>
</tbody>
</table>

A `date.Date` holds no pointer, so `==` is right for it.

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
<tr>
<td>

```go
if order.Total == (numeric.Decimal{}) {
	fmt.Println("no total yet")
}
```

</td>
<td>This can ask whether the total was ever set, and <code>==</code> answers that: a total that was set to zero isn't equal to it. If you ask whether the total is zero, write <code>order.Total.IsZero()</code>, which is true for both. If zero and unset differ, a <code>*numeric.Decimal</code> says so more clearly. A variable that is declared without a value, and never assigned one, is read in the same way.</td>
</tr>
<tr>
<td>

```go
type Item struct {
	Name  string
	Price numeric.Decimal
}

func changed(item Item, edit func(*Item)) bool {
	before := item
	edit(&item)

	return item != before
}
```

</td>
<td><code>before</code> is a copy of <code>item</code>, from its start or by an assignment, so the two are equal until something is assigned. But an equal price that is assigned counts as a change. In one function, the copy has to come before the comparison: <code>if item == last { continue }</code> with <code>last = item</code> after it compares each item of a list with the one before, and is reported.</td>
</tr>
<tr>
<td>

```go
type Line struct {
	Name  string
	Price numeric.Decimal
}

func empty(line Line) bool { return line == Line{} }
```

</td>
<td>This asks whether the line was ever set, and <code>==</code> answers it. A price that was set to zero counts as set.</td>
</tr>
<tr>
<td>

```go
type Discount struct{ Amount *numeric.Decimal }

func same(a, b Discount) bool { return a == b }
```

</td>
<td>This is wrong too, as it is for any pointer in Go. The analyzer reads only a <code>numeric.Decimal</code> that is in the value itself.</td>
</tr>
<tr>
<td>

```go
func has[T comparable](list []T, value T) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}

	return false
}

_ = has(prices, order.Total)
```

</td>
<td>This is wrong for a <code>numeric.Decimal</code>, but the analyzer doesn't follow a value into a generic function.</td>
</tr>
</tbody>
</table>

The cases are in [`decimal.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/infra/decimal/decimal.go) and [`equality.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/infra/equality/equality.go).

## What is still planned

- A decimal divided by a constant zero

The plan is in [mpyw/laravel-go-lint#3](https://github.com/mpyw/laravel-go-lint/issues/3), which lists every planned check, in order of value.

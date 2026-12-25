# Storage, cache and HTTP client

Storage paths and decimal numbers are checked today, by an analyzer each. The other checks are [planned](#what-is-still-planned).

| Analyzer | Reports |
| --- | --- |
| [`storagepath`](#storagepath) | A [path](#a-path-that-every-disk-refuses) that every disk refuses, such as `/avatars/1.png`, also when [only its start is known](#a-path-that-is-partly-known), and the [directory of an upload](#an-upload) |
| [`numeric`](#numeric) | A [constant text](#a-text-that-is-no-decimal) that isn't a decimal number, such as `1,000.00`, and [decimals compared with `==`](#decimals-compared-with-), which is false for equal amounts |

## What it reports

In the examples, `r` is the `*web.Request` of a handler, `client` is a test's `*laraveltest.Client`, `form.Avatar` is an upload, `order.Total` and `invoice.Total` are each a `numeric.Decimal`, `prices` is a list of them, and `team`, `name`, and `id` are variables.

Each example of a report is a diff. The code with the `-` lines has the report, and the code with the `+` lines has none.

### storagepath

A path is relative to the root of its disk. The framework checks it before it looks at the disk, so a wrong one fails each time, on every disk. Most calls return an error. `web.DiskFile` and `web.DiskDownload` answer with a 404, and nothing says why.

The report is the framework's error without its start, such as `write /avatars/1.png: `.

#### A path that every disk refuses

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-_ = storage.Put(r, "/avatars/1.png", image)
+_ = storage.Put(r, "avatars/1.png", image)
```

</td>
<td><code>invalid argument: storage paths are relative, with no backslashes or control characters</code></td>
</tr>
<tr>
<td>

```diff
 disk := storage.Use("public")
-for file, err := range disk.Files(r, "/") {
+for file, err := range disk.Files(r, "") {
 	fmt.Println(file, err)
 }
```

</td>
<td><code>invalid argument: storage paths are relative, with no backslashes or control characters (write "" for the root of the disk)</code></td>
</tr>
<tr>
<td>

```diff
 disk := storage.Use("public")
-_, _ = disk.URL(r, "../public/logo.png")
+_, _ = disk.URL(r, "logo.png")
```

</td>
<td><code>invalid argument: storage paths can't climb with ..</code><br>A path starts at the root of the disk. That of the <code>public</code> disk is <code>storage/app/public</code>. The default disk has no public URLs.</td>
</tr>
<tr>
<td>

```diff
-_ = storage.DeleteDirectory(r, "")
+_ = storage.DeleteDirectory(r, "avatars")
```

</td>
<td><code>invalid argument: the path names no file (name a directory below the root of the disk)</code><br>Only the functions that list a directory, and <code>storage.Path</code>, take the root.</td>
</tr>
<tr>
<td>

```diff
-_ = storage.Put(r, ".laravel-storage-logo", image)
+_ = storage.Put(r, "logo.png", image)
```

</td>
<td><code>invalid argument: the .laravel-storage- prefix is kept for files that are still being written</code></td>
</tr>
<tr>
<td>

```diff
 _ = web.DiskFile(storage.From(r),
-	"/reports/monthly.pdf")
+	"reports/monthly.pdf")
```

</td>
<td><code>invalid argument: storage paths are relative, with no backslashes or control characters</code><br>The visitor gets a 404.</td>
</tr>
<tr>
<td>

```diff
 client.Disk("public").
-	AssertMissing("/avatars/1.png")
+	AssertMissing("avatars/1.png")
```

</td>
<td><code>invalid argument: storage paths are relative, with no backslashes or control characters</code><br>The assertion fails, whether the file is there or not.</td>
</tr>
</tbody>
</table>

A test that expects the error on purpose is reported too. To silence it, give the path through a variable. With golangci-lint, a `//nolint:laravelgolint` on the line works too.

#### A path that is partly known

A path of constants and other values has a report when it is wrong whatever the values are. The analyzer reads `+`, and the format of `fmt.Sprintf`.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-_ = storage.Put(r, "/avatars/"+name, image)
+_ = storage.Put(r, "avatars/"+name, image)
```

</td>
<td><code>invalid argument: storage paths are relative, with no backslashes or control characters</code></td>
</tr>
<tr>
<td>

```diff
 _, _ = storage.Get(r,
-	fmt.Sprintf("/invoices/%d.pdf", id))
+	fmt.Sprintf("invoices/%d.pdf", id))
```

</td>
<td><code>invalid argument: storage paths are relative, with no backslashes or control characters</code></td>
</tr>
<tr>
<td>

```diff
-_, _ = storage.Get(r, "../"+name)
+_, _ = storage.Use("shared").Get(r, name)
```

</td>
<td><code>invalid argument: storage paths can't climb with ..</code><br>A disk reaches no file outside its root. Add a disk with that root to the configuration, here <code>shared</code>.</td>
</tr>
</tbody>
</table>

#### An upload

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 _, _ = form.Avatar.Store(r, storage.From(r),
-	"/avatars")
+	"avatars")
```

</td>
<td><code>invalid argument: storage paths are relative, with no backslashes or control characters</code></td>
</tr>
<tr>
<td>

```diff
 _, _ = form.Avatar.StoreAs(r, storage.From(r),
-	"avatars", "../"+name)
+	"avatars", name)
```

</td>
<td><code>invalid argument: storage paths can't climb with ..</code></td>
</tr>
</tbody>
</table>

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
<td><code>"1,000.00" isn't a decimal number, such as 19.99</code></td>
</tr>
<tr>
<td>

```diff
-_, _ = numeric.Parse("$19.99")
+_, _ = numeric.Parse("19.99")
```

</td>
<td><code>"$19.99" isn't a decimal number, such as 19.99</code></td>
</tr>
<tr>
<td>

```diff
-var vat = numeric.MustParse("0,19")
+var vat = numeric.MustParse("0.19")
```

</td>
<td><code>"0,19" isn't a decimal number, such as 19.99</code></td>
</tr>
</tbody>
</table>

#### Decimals compared with `==`

In PHP, `$order->total == $invoice->total` compares two amounts. In Go, `==` compares the fields of a `numeric.Decimal`, and one of them is a pointer to the number. So 12.50 from one row isn't equal to 12.50 from another, nor to `numeric.MustParse("12.50")`. Nothing fails, and the branch isn't taken. `Equal` and `Cmp` compare the numbers, and take 1.5 and 1.50 for equal.

A map, a `switch`, and the functions of `slices` that take no function compare in the same way.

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
<td><code>== takes two equal amounts for different ones, unless one is a copy of the other, since it compares the pointer that a numeric.Decimal holds: write order.Total.Equal(invoice.Total)</code></td>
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
<td><code>!= takes two equal amounts for different ones, unless one is a copy of the other, since it compares the pointer that a numeric.Decimal holds: write !order.Total.Equal(invoice.Total)</code></td>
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
<td><code>this case takes two equal amounts for different ones, unless one is a copy of the other, since it compares the pointer that a numeric.Decimal holds: write order.Total.Equal(numeric.FromInt(0)) as a case of a switch without a value</code><br><code>IsZero</code> says the same here.</td>
</tr>
<tr>
<td>

```diff
-_ = slices.Contains(prices, invoice.Total)
+_ = slices.ContainsFunc(prices,
+	invoice.Total.Equal)
```

</td>
<td><code>slices.Contains takes two equal amounts for different ones, unless one is a copy of the other, since it compares the pointer that a numeric.Decimal holds: write slices.ContainsFunc(prices, invoice.Total.Equal)</code><br><code>slices.Index</code>, <code>slices.Equal</code>, and <code>slices.Compact</code> are read too.</td>
</tr>
<tr>
<td>

```diff
-if order.Total == (numeric.Decimal{}) {
+if order.Total.IsZero() {
 	fmt.Println("free")
 }
```

</td>
<td><code>== takes an amount of zero that was parsed, read, or computed for another one than numeric.Decimal{}, since it compares the pointer that a numeric.Decimal holds: write order.Total.IsZero()</code><br><code>IsZero</code> is also true for an amount that was never set. To tell the two apart, use a <code>*numeric.Decimal</code>. A variable that is declared without a value, and never assigned one, has the same report.</td>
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
<td><code>this map takes two equal amounts for different ones, unless one is a copy of the other, since it compares the pointer that a numeric.Decimal holds</code><br>Each price gets an entry of its own. The text of 1.5 isn't that of 1.50, so round to the digits that your amounts have. <code>Round</code> drops what is after them.</td>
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
<td><code>== takes two equal values of requests.Line for different ones, unless one is a copy of the other, since it compares the pointer that the numeric.Decimal in Price holds</code></td>
</tr>
</tbody>
</table>

A `date.Date` holds no pointer, so `==` is right for it.

## When it stays silent

### Silent cases of `storagepath`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
_ = storage.Put(r, "./avatars//1.png", image)
```

</td>
<td>This is right. The framework drops a <code>.</code>, and a slash after another.</td>
</tr>
<tr>
<td>

```go
_ = storage.Put(r, team+"/"+name, image)
```

</td>
<td>This fails when <code>team</code> is empty. The analyzer can't tell.</td>
</tr>
<tr>
<td>

```go
_, _ = form.Avatar.Store(r, storage.From(r), "/"+team)
```

</td>
<td>This is right when <code>team</code> is empty, since the framework drops a slash at the end of the directory.</td>
</tr>
<tr>
<td>

```go
file := "/avatars/" + name
_ = storage.Put(r, file, image)
```

</td>
<td>Only the path in the call is read, not a variable. The call fails.</td>
</tr>
<tr>
<td>

```go
_ = storage.Put(r, path.Join("/avatars", name), image)
```

</td>
<td>Nor is the value of another function than <code>fmt.Sprintf</code> read. The call fails.</td>
</tr>
<tr>
<td>

```go
_, _ = storage.From(r).Open("/logo.png")
```

</td>
<td><code>Open</code> has rules of its own, those of <code>fs.ValidPath</code>, and so have <code>fs.ReadFile</code> and <code>mail.AttachDisk</code>. The call fails.</td>
</tr>
</tbody>
</table>

### Silent cases of `numeric`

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

The cases are in [`disk.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/infra/disk/disk.go), [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/infra/disk/unsure.go), [`decimal.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/infra/decimal/decimal.go), and [`equality.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/infra/equality/equality.go).

## What is still planned

- A cache lock with a constant lifetime that isn't positive
- Acquiring a lock from `RestoreLock`
- An `httpclient` chain that breaks a client rule
- A decimal divided by a constant zero
- A disk from `storage.Use` where the disk must be known, and a local disk with a bad mount or no root
- Closing a Redis client of the framework

The plan is in [mpyw/laravel-go-lint#3](https://github.com/mpyw/laravel-go-lint/issues/3), which lists every planned check, in order of value.

# Storage, cache and HTTP client

Storage paths, decimal numbers, cache locks, Redis clients, durations, dropped HTTP responses, and layouts of dates are checked today, by an analyzer each. The other checks are [planned](#what-is-still-planned).

| Analyzer | Reports |
| --- | --- |
| [`storagepath`](#storagepath) | A [path](#a-path-that-every-disk-refuses) that every disk refuses, such as `/avatars/1.png`, also when [only its start is known](#a-path-that-is-partly-known), the [directory of an upload](#an-upload), and an [upload under the visitor's name](#an-upload-under-the-visitors-name) |
| [`numeric`](#numeric) | A [constant text](#a-text-that-is-no-decimal) that isn't a decimal number, such as `1,000.00`, and [decimals compared with `==`](#decimals-compared-with-), which is false for equal amounts |
| [`cachelock`](#cachelock) | [Work that runs without its cache lock](#work-without-the-lock), since the result of `Acquire` is dropped, and a [`Release`](#a-lock-that-is-never-released) that never frees the lock |
| [`redisclient`](#redisclient) | A [`Close` of a shared Redis client](#closing-a-shared-client), such as `defer redis.From(r).Close()`, which fails every later command on it |
| [`durationunit`](#durationunit) | A number without a unit that any part of the framework takes as a duration, such as `cache.Put(ctx, key, value, 60)`, which is 60 nanoseconds |
| [`httpresult`](#httpresult) | A `Post`, `Put`, or `Patch` whose [response is dropped](#a-dropped-response), so that a status such as 500 goes unnoticed |
| [`dateformat`](#dateformat) | A `date.Date` that is [formatted by a layout of PHP](#a-layout-without-a-date), such as `Y-m-d`, which writes the layout itself |

## What it reports

In the examples, `r` is the `*web.Request` of a handler, `profile` is a row with the path of an avatar, `client` is a test's `*laraveltest.Client`, `form.Avatar` is an upload, `order.Total` and `invoice.Total` are each a `numeric.Decimal`, `prices` is a list of them, `due` is a `date.Date`, `generate` is a function that needs a lock, and `team`, `name`, and `id` are variables.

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

#### An upload under the visitor's name

A visitor chooses the name of an uploaded file. `StoreAs` overwrites what is at the path, so two uploads called `me.jpg` share one file, and anyone replaces another's by sending its name. On a public disk, a file called `me.html` is served from your origin. `Store` makes a random name and returns the path, so keep that path where the code kept the name. No call fails, and the report is in our words.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 form, _ := r.Bind[Form]()
 disk := storage.Use("public")
-_, _ = form.Avatar.StoreAs(r, disk, "avatars", form.Avatar.Name)
-profile.Avatar = "avatars/" + form.Avatar.Name
+profile.Avatar, _ = form.Avatar.Store(r, disk, "avatars")
```

</td>
<td><code>another upload with the same name overwrites this file, since the visitor chooses the name: call Upload.Store, which makes a random name, and keep the path that it returns</code></td>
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

### cachelock

A lock of `cache` that is taken or released wrongly gives no error. One with a lifetime without a unit is [`durationunit`](#durationunit)'s. The work runs, and only two processes at the same moment show that nothing kept the second out. These reports are in our words, since the framework says nothing.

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
<td><code>this Release never frees the lock, since each cache.Lock has an owner of its own, and only the owner that took a lock frees it: call Release on the lock that was acquired, or on one that cache.RestoreLock makes with its Owner</code></td>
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
<td><code>the code after this Acquire runs while another holds the lock too, since the first result is dropped: read it, and go on only when it is true</code></td>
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
<td><code>the code after this Block runs while another holds the lock too, since the error is dropped: read it, and go on only when it is nil</code></td>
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
<td><code>every later command on this Redis connection fails, since this Close closes the client that the application shares: remove the Close</code></td>
</tr>
</tbody>
</table>

The analyzer reads the client of `redis.From`, of `redis.Connection`, and of `Client` of `redis.Manager(ctx)`, also through a local variable that holds nothing else.

A `defer client.Close()` in a helper that `main` calls has a report too. The application closes the client when it closes, so removing the line is harmless there as well.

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
<td><code>cache.Put gets a duration of 60ns, since a number without a unit is in nanoseconds: multiply it by its unit, such as time.Second</code><br>The value is gone at once, and each reader makes it again.</td>
</tr>
<tr>
<td>

```diff
-lock := cache.Lock("reports", 10)
+lock := cache.Lock("reports", 10*time.Second)
 _, _ = lock.Run(r, generate)
```

</td>
<td><code>cache.Lock gets a duration of 10ns, since a number without a unit is in nanoseconds: multiply it by its unit, such as time.Second</code><br>The lock is free before the work starts, so two processes do it at once.</td>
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
<td><code>urls.TemporarySignedRoute gets a duration of 3.6µs, since a number without a unit is in nanoseconds: multiply it by its unit, such as time.Second</code><br>Each visitor finds the link expired.</td>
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
<td><code>Timeout gets a duration of 120ns, since a number without a unit is in nanoseconds: multiply it by its unit, such as time.Second</code><br>The context of the job is over before it runs.</td>
</tr>
</tbody>
</table>

A number has a report when it is a constant that names no `time.Duration`, and when it can't be meant in nanoseconds: it is below a million, which is a millisecond, or a whole number of days in seconds, such as the 2592000 of 30 days, up to three years. The number may be in a constant of the package, also in one declared as `const ttl time.Duration = 60`, or in a conversion, such as `time.Duration(60)`.

> [!NOTE]
> Three places round a short time up: the `redis` store to a millisecond, the `database` store to the precision of its connection, a microsecond unless `TimePrecision` says more, and `cookie.New` to a second.

### httpresult

A status such as 500 is no error for `httpclient`: `Post`, `Put`, and `Patch` return a response, and a nil error. Code that reads the response can check its status. Code that drops it, and reads only the error, takes a refused write for a successful one.

The framework says nothing about the mistake, so the report is in the analyzer's own words.

#### A dropped response

`EnsureSuccessful` gives an error for each status outside 200 to 299.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-_, err := httpclient.JSON(order).Post(r, url)
+_, err := httpclient.JSON(order).EnsureSuccessful().Post(r, url)
 fmt.Println(err)
```

</td>
<td><code>a status such as 500 from this Post goes unnoticed, since the response is dropped and the error is nil for any status: call EnsureSuccessful() before Post</code></td>
</tr>
</tbody>
</table>

When one status is fine, such as a 409 for an order that is already there, `EnsureSuccessful` would make an error of it. Read the response there instead, and check its status:

```go
response, err := httpclient.JSON(order).Put(r, url)
if err != nil {
	return err
}
if response.Status != http.StatusConflict {
	return response.EnsureSuccessful()
}
```

`laravel.Options.HTTP` sets up the client that every function of `httpclient` starts from, and may add `EnsureSuccessful` to it. So the report is in package `main`, which imports all the others, and only when no package of the program names that option: at the call when it is there, and else at the `main` function, with the file and the line of the call. A program that makes no `laravel.Options` has no report. A client that `httpclient.New` makes has none of the application's options, so its call is reported where it is, in any package.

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
<td><code>Format writes the text `Y-m-d` for every date, since Go finds no date or time in this layout: write it as Go does, with January 2, 2006, such as `2006-01-02`</code></td>
</tr>
</tbody>
</table>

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
<tr>
<td>

```go
form, _ := r.Bind[Form]()
_, _ = form.Avatar.StoreAs(r, storage.Use("public"), "avatars/"+team, form.Avatar.Name)
```

</td>
<td>Only the uploads of one <code>team</code> can meet.</td>
</tr>
<tr>
<td>

```go
form, _ := r.Bind[Form]()
if form.Avatar.Name == "logo.png" {
	_, _ = form.Avatar.StoreAs(r, storage.Use("public"), "", form.Avatar.Name)
}
```

</td>
<td>The code asks something of the name, so it may let in only the names that it means to replace. A name that reaches other code, a query, a model, a disk, or a record before the call counts as asked about.</td>
</tr>
<tr>
<td>

```go
var form struct{ Avatar *web.Upload }
err := r.ValidateInto(&form, rule.Field(&form.Avatar, rule.Required, rule.Func(freeName)))
if err == nil {
	_, _ = form.Avatar.StoreAs(r, storage.Use("public"), "avatars", form.Avatar.Name)
}
```

</td>
<td>The rules run first, and <code>freeName</code> may refuse a name that is taken. So may any rule that isn't of <code>go.laravel.com/validation/rule</code>, also in a <code>Rules</code> method, and rules that the code doesn't show. A form with only rules such as <code>rule.Image</code> and <code>rule.Max</code> has a report.</td>
</tr>
<tr>
<td>

```go
form, _ := r.Bind[Form]()
_ = storage.Put(r, "avatars/"+form.Avatar.Name, image)
```

</td>
<td>The code may write a smaller image that it made, and <code>Store</code> writes the upload as it came. Two uploads of one name share this file too, so put <code>str.Random(40)</code> in the path instead.</td>
</tr>
<tr>
<td>

```go
func store(ctx context.Context, disk *storage.Disk, avatar *web.Upload) {
	_, _ = avatar.StoreAs(ctx, disk, "avatars", avatar.Name)
}
```

</td>
<td>The disk may be the visitor's own.</td>
</tr>
<tr>
<td>

```go
func SaveAvatar(ctx context.Context, avatar *web.Upload) {
	_, _ = avatar.StoreAs(ctx, storage.Use("public"), "avatars", avatar.Name)
}
```

</td>
<td>Another package may call it after a check of the name. A function that is given the upload is reported only when it isn't exported, each of its calls is in the package, and none may have checked the name. A method, a function that is used as a value, and a function literal that is kept in a variable have no report.</td>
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

The cases are in [`disk.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/infra/disk/disk.go), [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/infra/disk/unsure.go), [`decimal.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/infra/decimal/decimal.go), and [`equality.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/infra/equality/equality.go).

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

### Silent cases of `httpresult`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
_, _ = httpclient.Post(r, url)
```

</td>
<td>The code drops the error too, so it doesn't ask whether the request worked.</td>
</tr>
<tr>
<td>

```go
response, err := httpclient.Post(r, url)
fmt.Println(response.Status, err)
```

</td>
<td>The code has the response, and may read its status.</td>
</tr>
<tr>
<td>

```go
_, err := httpclient.Retry(3, time.Second).Post(r, url)
fmt.Println(err)
```

</td>
<td>`Retry` makes a status that fails an error.</td>
</tr>
<tr>
<td>

```go
_, err := api.Post(r, url)
fmt.Println(err)
```

</td>
<td>The client isn't written out whole, so it may fail a refused request.</td>
</tr>
<tr>
<td>

```go
_, err := httpclient.Get(r, url)
fmt.Println(err)
```

</td>
<td>A `Get` changes nothing, and may only ask whether the server answers.</td>
</tr>
<tr>
<td>

```go
_ = laravel.Options{HTTP: func(c *httpclient.Client) *httpclient.Client {
	return c.EnsureSuccessful()
}}
_, err := httpclient.Post(r, url)
fmt.Println(err)
```

</td>
<td>The application sets its client up, which may fail a refused request.</td>
</tr>
</tbody>
</table>

A chain with `AfterResponse`, `Transport`, or `CheckRedirect` has no report, since each may fail a request. Nor has a file of a test. The cases are in [`response`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/infra/response).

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

## What is still planned

- A cache lock with a constant lifetime that isn't positive
- Acquiring a lock from `RestoreLock`
- An `httpclient` chain that breaks a client rule
- A decimal divided by a constant zero
- A disk from `storage.Use` where the disk must be known, and a local disk with a bad mount or no root

The plan is in [mpyw/laravel-go-lint#3](https://github.com/mpyw/laravel-go-lint/issues/3), which lists every planned check, in order of value.

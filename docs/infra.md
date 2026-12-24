# Storage, cache and HTTP client

Storage paths and decimal numbers are checked today, by an analyzer each. The other checks are [planned](#what-is-still-planned).

| Analyzer | Reports |
| --- | --- |
| [`storagepath`](#storagepath) | A [path](#a-path-that-every-disk-refuses) that every disk refuses, such as `/avatars/1.png`, also when [only its start is known](#a-path-that-is-partly-known), and the [directory of an upload](#an-upload) |
| [`numeric`](#numeric) | A [constant text](#a-text-that-is-no-decimal) that isn't a decimal number, such as `1,000.00` |

## What it reports

In the examples, `r` is the `*web.Request` of a handler, `client` is a test's `*laraveltest.Client`, `form.Avatar` is an upload, and `team`, `name`, and `id` are variables.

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
</tbody>
</table>

The cases are in [`disk.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/infra/disk/disk.go), [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/infra/disk/unsure.go), and [`decimal.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/infra/decimal/decimal.go).

## How it is checked

| Check | What it shows |
| --- | --- |
| [Paths](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/infra/disk) | The oracle runs each case on an application with local disks. Each one with a report must fail with its words, and each one without must pass. |
| [The framework's check of a path](https://github.com/mpyw/laravel-go-lint/blob/main/internal/infra/path/path_test.go) | The analyzer has a copy of it. A test compares the copy, and the list of the functions that take a path, with the framework's source. |
| [Decimals](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/infra/decimal) | The analyzer asks `numeric.Parse` itself. The oracle runs each case. |
| [Controls](https://github.com/mpyw/laravel-go-lint/blob/main/scripts/controls.sh) | Each check above fails when a known bug is put in. |

The invariants are in [`INVARIANTS.md`](https://github.com/mpyw/laravel-go-lint/blob/main/proof/INVARIANTS.md), family SD.

## What is still planned

- A cache lock with a constant lifetime that isn't positive
- Acquiring a lock from `RestoreLock`
- An `httpclient` chain that breaks a client rule
- A decimal divided by a constant zero
- A disk from `storage.Use` where the disk must be known, and a local disk with a bad mount or no root
- Closing a Redis client of the framework

The plan is in [mpyw/laravel-go-lint#3](https://github.com/mpyw/laravel-go-lint/issues/3), which lists every planned check, in order of value.

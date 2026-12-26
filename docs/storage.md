# File storage

The paths that a storage disk is given, and the names of uploads, are checked.

| Analyzer | Reports |
| --- | --- |
| [`storagepath`](#storagepath) | A [path](#a-path-that-every-disk-refuses) that every disk refuses, such as `/avatars/1.png`, also when [only its start is known](#a-path-that-is-partly-known), the [directory of an upload](#an-upload), and an [upload under the visitor's name](#an-upload-under-the-visitors-name) |

## What it reports

| Label | What happens |
| --- | --- |
| ❌ | The code fails when it runs: a panic, an error, an error response, or a boot that stops |
| ⚠️ | Nothing fails, but the result is wrong |

In the examples, `r` is the `*web.Request` of a handler, `profile` is a row with the path of an avatar, `client` is a test's `*laraveltest.Client`, `form.Avatar` is an upload, and `team`, `name`, and `id` are variables.

Each example is a diff. The code with the `-` lines has the report, and the code with the `+` lines has none.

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
<td>❌ <code>invalid argument: storage paths are relative, with no backslashes or control characters</code></td>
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
<td>❌ <code>invalid argument: storage paths are relative, with no backslashes or control characters (write "" for the root of the disk)</code></td>
</tr>
<tr>
<td>

```diff
 disk := storage.Use("public")
-_, _ = disk.URL(r, "../public/logo.png")
+_, _ = disk.URL(r, "logo.png")
```

</td>
<td>❌ <code>invalid argument: storage paths can't climb with ..</code><br>A path starts at the root of the disk. That of the <code>public</code> disk is <code>storage/app/public</code>. The default disk has no public URLs.</td>
</tr>
<tr>
<td>

```diff
-_ = storage.DeleteDirectory(r, "")
+_ = storage.DeleteDirectory(r, "avatars")
```

</td>
<td>❌ <code>invalid argument: the path names no file (name a directory below the root of the disk)</code><br>Only the functions that list a directory, and <code>storage.Path</code>, take the root.</td>
</tr>
<tr>
<td>

```diff
 _ = storage.DeleteMany(r, []string{
 	"avatars/1.png",
-	"/avatars/2.png",
+	"avatars/2.png",
 })
```

</td>
<td>❌ <code>invalid argument: storage paths are relative, with no backslashes or control characters</code><br>One wrong path stops the call before it deletes any file.</td>
</tr>
<tr>
<td>

```diff
-_ = storage.Put(r, ".laravel-storage-logo", image)
+_ = storage.Put(r, "logo.png", image)
```

</td>
<td>❌ <code>invalid argument: the .laravel-storage- prefix is kept for files that are still being written</code></td>
</tr>
<tr>
<td>

```diff
 _ = web.DiskFile(storage.From(r),
-	"/reports/monthly.pdf")
+	"reports/monthly.pdf")
```

</td>
<td>❌ <code>invalid argument: storage paths are relative, with no backslashes or control characters</code><br>The visitor gets a 404.</td>
</tr>
<tr>
<td>

```diff
 client.Disk("public").
-	AssertMissing("/avatars/1.png")
+	AssertMissing("avatars/1.png")
```

</td>
<td>❌ <code>invalid argument: storage paths are relative, with no backslashes or control characters</code><br>The assertion fails, whether the file is there or not.</td>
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
<td>❌ <code>invalid argument: storage paths are relative, with no backslashes or control characters</code></td>
</tr>
<tr>
<td>

```diff
 _, _ = storage.Get(r,
-	fmt.Sprintf("/invoices/%d.pdf", id))
+	fmt.Sprintf("invoices/%d.pdf", id))
```

</td>
<td>❌ <code>invalid argument: storage paths are relative, with no backslashes or control characters</code></td>
</tr>
<tr>
<td>

```diff
-_, _ = storage.Get(r, "../"+name)
+_, _ = storage.Use("shared").Get(r, name)
```

</td>
<td>❌ <code>invalid argument: storage paths can't climb with ..</code><br>A disk reaches no file outside its root. Add a disk with that root to the configuration, here <code>shared</code>.</td>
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
<td>❌ <code>invalid argument: storage paths are relative, with no backslashes or control characters</code></td>
</tr>
<tr>
<td>

```diff
 _, _ = form.Avatar.StoreAs(r, storage.From(r),
-	"avatars", "../"+name)
+	"avatars", name)
```

</td>
<td>❌ <code>invalid argument: storage paths can't climb with ..</code></td>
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
<td>⚠️ <code>a visitor can overwrite this file, since the name comes from the upload: call Upload.Store, which makes a random name, and keep the path that it returns</code></td>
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
_, _ = form.Avatar.StoreAs(
	r, storage.Use("public"), "avatars/"+team, form.Avatar.Name,
)
```

</td>
<td>Only the uploads of one <code>team</code> can meet.</td>
</tr>
<tr>
<td>

```go
form, _ := r.Bind[Form]()
if form.Avatar.Name == "logo.png" {
	_, _ = form.Avatar.StoreAs(
		r, storage.Use("public"), "", form.Avatar.Name,
	)
}
```

</td>
<td>The code asks something of the name, so it may let in only the names that it means to replace. A name that reaches other code, a query, a model, a disk, or a record before the call counts as asked about. So does one whose upload, or whose request, is given to another function of yours, such as <code>checkAvatar(r)</code>.</td>
</tr>
<tr>
<td>

```go
var form struct{ Avatar *web.Upload }
err := r.ValidateInto(&form, rule.Field(
	&form.Avatar, rule.Required, rule.Func(freeName),
))
if err == nil {
	_, _ = form.Avatar.StoreAs(
		r, storage.Use("public"), "avatars", form.Avatar.Name,
	)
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
form, _ := r.Bind[Form]()
_, _ = form.Avatar.StoreAs(
	r, storage.Use(team), "avatars", form.Avatar.Name,
)
```

</td>
<td>The disk may be the visitor's own.</td>
</tr>
<tr>
<td>

```go
func SaveAvatar(ctx context.Context, avatar *web.Upload) {
	_, _ = avatar.StoreAs(
		ctx, storage.Use("public"), "avatars", avatar.Name,
	)
}
```

</td>
<td>The caller may have checked the name, so an upload has a report only in a function that reads it from the request itself, and that has no parameter or receiver that may hold an upload.</td>
</tr>
</tbody>
</table>

The cases are in [`disk.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/infra/disk/disk.go), [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/infra/disk/unsure.go), [`uploadname`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/infra/uploadname), and [`uploadform`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/infra/uploadform).

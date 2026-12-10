# Factories

The `go.laravel.com/factory` package's relationship methods are checked today, by the model analyzers.

| Method | Calls | Checked by |
| --- | --- | --- |
| `For` | `model.Associated` | [`modelrelation`](../README.md#modelrelation), [`modelcolumn`](../README.md#modelcolumn) |
| `Has`, `HasOne` | `model.Relate` | [`modelrelation`](../README.md#modelrelation), [`modelcolumn`](../README.md#modelcolumn) |
| `HasWith` | `model.Relate`, then `model.AttachWith` | [`modelrelation`](../README.md#modelrelation), [`modelcolumn`](../README.md#modelcolumn) |
| `Attach`, `AttachWith` | `model.Attach`, `model.AttachWith`, when `Create` runs | [`modelrelation`](../README.md#modelrelation), [`modelcolumn`](../README.md#modelcolumn) |

Each method passes its relationship name to the model function, so it gets that function's checks, and the report is the framework's panic, in its words. A factory of a model the framework can't read, or of a join row in a write, gets the [`modelcolumn`](../README.md#modelcolumn) report of the model function.

## What it reports

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
posts.For("comments", u)
```

</td>
<td><code>Associated reads a foreign key of the Post, but Post's comments is a has_many relationship, not belongs_to or morph_to</code></td>
</tr>
<tr>
<td>

```go
users.Has("posts", 2, comments)
```

</td>
<td><code>User's posts are models.Post models, but Relate was given a models.Comment</code></td>
</tr>
<tr>
<td>

```go
posts.Has("user", 1, users)
```

</td>
<td><code>Relate sets a foreign key that refers to the Post, but Post's user is the Post's own foreign key: use Associate</code></td>
</tr>
<tr>
<td>

```go
users.HasWith("posts", 1, posts, nil)
```

</td>
<td><code>AttachWith writes a join table, but User's posts is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many</code></td>
</tr>
<tr>
<td>

```go
type Rack struct {
	ID    int64
	Code  *string
	Books []Book `model:"has_many,local_key=code"`
}

// Book has no RackID field.
racks.HasWith("books", 1, books, nil)
```

</td>
<td><code>AttachWith writes a join table, but Rack's books is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many</code></td>
</tr>
<tr>
<td>

```go
authors.Attach("books", 1).
	Create(ctx)
```

</td>
<td><code>Attach writes a join table, but Author's books is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many</code></td>
</tr>
</tbody>
</table>

The cases are in [`testdata/factory`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/factory), where `authors` makes the `Author` of [`relation.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/factory/relation/relation.go), whose books are has_many. The oracle runs each case against the framework.

> [!NOTE]
> The framework makes `Attach` and `AttachWith` only when `Create` runs, after it inserts the model. They are reported where they are called.

> [!NOTE]
> `Relate` returns an error, which `HasWith` drops, when the local key of a new model is null. A new `Rack`'s `Code` is nil, so `Relate` never reads `rack_id`, and `AttachWith` runs.

> [!NOTE]
> Each method of a chain is checked on its own. A report means that the method panics when the program gets to it. A method before it can panic first. In `posts.For("user", nil).Has("zzz", 1, comments)`, `Has` is reported, but `For` panics on the nil parent before `Has` runs. In `users.Has("zzz", 1, posts).Has("yyy", 1, posts)`, both are reported, and the program panics on the first. The cases are in [`chain.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/factory/relation/chain.go).

## When it stays silent

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
func Seed[M any](f *factory.Factory[M]) {
	f.For("user", u)
}
```

</td>
<td><code>M</code> is a type parameter, so the model depends on the caller</td>
</tr>
<tr>
<td>

```go
func Seed[M any](f *factory.Factory[M]) {
	users.HasWith("posts", 1, f, nil)
}
```

</td>
<td><code>Relate</code> checks the children's model before <code>AttachWith</code> runs</td>
</tr>
<tr>
<td>

```go
type Shelf struct {
	ID    int64
	Books []Book `model:"has_many"`
}

// Book has no ShelfID field.
shelves.HasWith("books", 1, books, nil)
```

</td>
<td><code>Relate</code> panics on the <code>shelf_id</code> key before <code>AttachWith</code> runs, and <code>modeltag</code> doesn't report a default foreign key</td>
</tr>
<tr>
<td>

```go
type Code struct{ S string }

// Value returns nil for an empty S.
func (c Code) Value() (driver.Value, error)

type Rack struct {
	ID    int64
	Code  Code
	Books []Book `model:"has_many,local_key=code"`
}

racks.HasWith("books", 1, books, nil)
```

</td>
<td>The local key is a <code>driver.Valuer</code>, so whether it is null depends on its <code>Value</code>, which the analyzers don't run. A <code>uuid.UUID</code> key is checked: its <code>Value</code> returns its string, so it is never null</td>
</tr>
<tr>
<td>

```go
type Shop struct {
	ID      int64
	OwnerID int64
	Owner   *Nokey `model:"belongs_to"`
}

// Nokey has no ID field.
shops.For("owner", nil)
```

</td>
<td>The framework panics on <code>Nokey</code>'s missing ID past the checks the analyzers make. <code>Has</code> and <code>HasWith</code> on a relationship to such a model are silent too</td>
</tr>
<tr>
<td>

```go
type Shop struct {
	ID   int64
	Tags []Nokey `model:"belongs_to_many"`
}

shops.Attach("tags", 1).
	Create(ctx)
```

</td>
<td><code>Create</code> inserts the <code>Shop</code>, then <code>Attach</code> panics on <code>Nokey</code>'s missing ID past the checks the analyzers make. <code>AttachWith</code> is silent too</td>
</tr>
<tr>
<td>

```go
userRoles.Attach("posts", 1).
	Create(ctx)
```

</td>
<td><code>UserRole</code> holds a join row, so <code>Create</code> panics on it before it makes the <code>Attach</code></td>
</tr>
</tbody>
</table>

The cases are in [`testdata/factory/relation/cover_keys.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/factory/relation/cover_keys.go), where `valuerKey` is the `driver.Valuer` case, and `Generic` in [`relation.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/factory/relation/relation.go).

## What is still planned

- `For` or `Recycle` given a value that isn't a stored model, or a parent factory of the wrong model
- `InsertMany` on a factory with `Has`, `Attach`, or a `For` that would create a parent
- Faker calls with constant arguments that always panic

The plan is in [mpyw/laravel-go-lint#9](https://github.com/mpyw/laravel-go-lint/issues/9), which lists every planned check, in order of value.

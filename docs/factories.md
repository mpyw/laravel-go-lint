# Factories

The `go.laravel.com/factory` package's relationship methods are checked today, by two of the [model analyzers](models.md). So are the parents that `For` and `Recycle` are given. The calls of a factory's faker have an analyzer of their own.

| Analyzer | Reports |
| --- | --- |
| [`modelrelation`](#modelrelation) | Relationships that a method can't take, and parents and children that aren't the relationship's |
| [`modelcolumn`](#modelcolumn) | Factories of a model that the framework can't read, or of a join row in a write |
| [`faker`](#faker) | Calls of a factory's faker with constant arguments that it panics on |

Each method gets the checks of the functions it calls:

| Method | Calls | Checked by |
| --- | --- | --- |
| `For` | Checks that the parent is a factory or a model with an ID, finds the relationship and checks the parent's model, then `model.Associated` | [`modelrelation`](models.md#modelrelation), [`modelcolumn`](models.md#modelcolumn) |
| `Has`, `HasOne` | Finds the relationship, then `model.Relate` | [`modelrelation`](models.md#modelrelation), [`modelcolumn`](models.md#modelcolumn) |
| `HasWith` | Finds the relationship, then `model.Relate`, then `model.AttachWith` | [`modelrelation`](models.md#modelrelation), [`modelcolumn`](models.md#modelcolumn) |
| `AttachTo` | `model.AttachTo`, when `Create` runs | [`modelrelation`](models.md#modelrelation), [`modelcolumn`](models.md#modelcolumn) |
| `AttachWith` | Finds the relationship, then `model.AttachWith` when `Create` runs | [`modelrelation`](models.md#modelrelation), [`modelcolumn`](models.md#modelcolumn) |
| `Recycle` | Checks that each value is a model with an ID | [`modelrelation`](models.md#modelrelation) |
| `Attach` | Infers the relationship, then `model.AttachTo` when `Create` runs | [`modelrelation`](models.md#modelrelation) |

The relationship name is the last argument, as in `users.Has(2, posts, "posts")`, except for `AttachTo`, which takes it first. Each method finds the relationship by that name, then passes it to the model functions, so it gets their checks, and the report is the framework's panic, in its words.

Without a name, the framework picks the one relationship that fits the models, and panics when none or several do. The analyzers don't check that choice yet. Beside a parent that `For` refuses, they report only `Attach` and `AttachWith` given values that aren't models, from which the framework can't infer a relationship.

## What it reports

| Label | What happens |
| --- | --- |
| ❌ | The code fails when it runs: a panic, an error, an error response, or a boot that stops |
| ⚠️ | Nothing fails, but the result is wrong |

Each example is a diff. The code with the `-` lines has the report, and the code with the `+` lines has none. `users`, `posts`, `comments`, `authors`, and `books` are factories, and `u` is a `User` that exists.

A report is in the framework's words. `Relate`, `Associate`, `AttachTo`, and `AttachWith` in it are functions of `model` that the factory's method calls. A factory has no `Associate`: `For` gives a model its parent, and `Has` its children. Where the words don't show what to change, a hint follows them in parentheses.

### modelrelation

`HasWith` fills the columns of a join table, which a `has_many` relationship doesn't have. When a book can be on many racks, the tag is what to change, and `belongs_to_many` gives it a join table.

`AttachTo` links models that exist through a join table. To give an author new books, call `Has(1, books, "books")` instead of the update below.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-posts.For(u, "comments")
+posts.For(u, "user")
```

</td>
<td>❌ <code>factory.For reads a foreign key of the Post, but Post's comments is a has_many relationship, not belongs_to or morph_to (name "user" instead, which refers to a models.User)</code></td>
</tr>
<tr>
<td>

```diff
-posts.For(comments, "user")
+posts.For(users, "user")
```

</td>
<td>❌ <code>Post's user refers to a models.User, but factory.For was given a models.Comment</code></td>
</tr>
<tr>
<td>

```diff
-users.Has(2, comments, "posts")
+users.Has(2, posts, "posts")
```

</td>
<td>❌ <code>User's posts are models.Post models, but Relate was given a models.Comment (give Has a factory of models.Post, or name another relationship)</code></td>
</tr>
<tr>
<td>

```diff
-posts.Has(1, users, "user")
+posts.For(users, "user")
```

</td>
<td>❌ <code>Relate sets a foreign key that refers to the Post, but Post's user is the Post's own foreign key: use Associate (call For instead, with the parent)</code></td>
</tr>
<tr>
<td>

```diff
-users.HasWith(1, posts, nil, "posts")
+users.Has(1, posts, "posts")
```

</td>
<td>❌ <code>AttachWith writes a join table, but User's posts is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many (call Has instead: posts has no join table for the values of HasWith)</code></td>
</tr>
<tr>
<td>

```diff
 type Rack struct {
 	ID    int64
 	Code  *string
-	Books []Book `model:"has_many,local_key=code"`
+	Books []Book `model:"belongs_to_many"`
 }

 // Book has no RackID field.
 racks.HasWith(1, books, nil, "books")
```

</td>
<td>❌ <code>AttachWith writes a join table, but Rack's books is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many</code></td>
</tr>
<tr>
<td>

```diff
-authors.AttachTo("books", 1).
-	Create(ctx)
+authors.AfterCreating(func(
+	ctx context.Context, a *Author,
+) error {
+	_, err := model.Query[Book]().
+		WhereEq("id", 1).
+		Update(ctx, db.Values{"author_id": a.ID})
+
+	return err
+}).Create(ctx)
```

</td>
<td>❌ <code>AttachTo writes a join table, but Author's books is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many (update Book's author_id in AfterCreating instead)</code></td>
</tr>
<tr>
<td>

```diff
-authors.Attach(1)
+authors.AttachTo("tags", 1)
```

</td>
<td>❌ <code>pass a relationship name to factory.AttachTo when using keys of type int (call AttachTo: the relationship's name first, then the IDs)</code></td>
</tr>
<tr>
<td>

```diff
-users.Has(2, posts, "posts", "posts")
+users.Has(2, posts, "posts")
```

</td>
<td>❌ <code>pass at most one relationship name to factory.Has</code></td>
</tr>
<tr>
<td>

```diff
-posts.For(u.ID)
+posts.For(u)
```

</td>
<td>❌ <code>For takes a model or a factory, but was given a int64</code></td>
</tr>
<tr>
<td>

```diff
-posts.For(User{Name: "x"}, "user")
+posts.For(users.State(func(
+	_ *factory.Faker, u *User,
+) {
+	u.Name = "x"
+}), "user")
```

</td>
<td>❌ <code>For takes a models.User that exists, but its ID is zero: create it first</code></td>
</tr>
<tr>
<td>

```diff
-posts.Recycle(42)
+posts.Recycle(u)
```

</td>
<td>❌ <code>Recycle takes a model or a factory, but was given a int</code></td>
</tr>
</tbody>
</table>

The cases are in [`testdata/factory`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/factory), where `authors` makes the `Author` of [`relation.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/factory/relation/relation.go), whose books are has_many. The oracle runs each case against the framework.

> [!NOTE]
> The framework calls `model.AttachTo` and `model.AttachWith` only when `Create` runs, after it inserts the model. They are reported where the factory method is called.

> [!NOTE]
> `For` reads a model's ID before it finds the relationship, and panics when the ID is zero. So `posts.For(User{}, "usr")` gets the report of the ID, and the one of the name once the ID is set. The analyzers know an ID that the call writes out: one that is left out, a constant zero, or in an embedded struct. They take any other model to have an ID, as they take a pointer in a variable to be non-nil.

> [!NOTE]
> `Relate` returns an error, which `HasWith` drops, when the local key of a new model is null. A new `Rack`'s `Code` is nil, so `Relate` never reads `rack_id`, and `AttachWith` runs.

> [!NOTE]
> Each method of a chain is checked on its own. A report means that the method panics when the program gets to it. A method before it can panic first. In `posts.For(nil, "user").Has(1, comments, "zzz")`, both are reported, but `For` panics on the nil parent before `Has` runs. In `users.Has(1, posts, "zzz").Has(1, posts, "yyy")`, both are reported, and the program panics on the first. The cases are in [`chain.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/factory/relation/chain.go).

### modelcolumn

A factory of a model the framework can't read, or of a join row in a write, gets the report that [`modelcolumn`](models.md#modelcolumn) gives for the model function.

### faker

A method of a `*factory.Faker`, or of `Unique()`, checks its arguments and panics when it can't give a value for them. When the arguments are constants, the call panics each time it runs. `fake` is a `*factory.Faker`.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-fake.Number(10, 1)
+fake.Number(1, 10)
```

</td>
<td>❌ <code>Number requires low to be less than or equal to high</code></td>
</tr>
<tr>
<td>

```diff
-fake.Decimal(1, 100, 17)
+fake.Decimal(1, 100, 2)
```

</td>
<td>❌ <code>Decimal range overflows when scaled</code></td>
</tr>
<tr>
<td>

```diff
-fake.Past(-24 * time.Hour)
+fake.Past(24 * time.Hour)
```

</td>
<td>❌ <code>Past requires a non-negative duration</code></td>
</tr>
<tr>
<td>

```diff
-fake.Pick[string]()
+fake.Pick("draft", "published")
```

</td>
<td>❌ <code>Pick needs at least one item</code></td>
</tr>
</tbody>
</table>

The report is the framework's panic message, without its `factory: ` prefix.

| Method | Refused |
| --- | --- |
| `Words`, `Paragraphs` | A negative count |
| `Alphanumeric`, `Unique().Alphanumeric` | A negative length |
| `Past`, `Future`, `PastDate`, `FutureDate` | A negative duration |
| `Number`, `Unique().Number`, `Float` | A low bound above the high one |
| `Decimal` | A scale outside 0 to 18, a low bound above the high one, or a bound that overflows `int64` when it is scaled |
| `Pick` | No items |

A test that expects this panic on purpose is reported too. To silence it, give the arguments through variables, as in `fake.Number(low, 1)` or `fake.Pick(items...)`. With golangci-lint, a `//nolint:laravelgolint` on the line works too.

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
	f.For(u, "user")
}
```

</td>
<td><code>M</code> is a type parameter, so the model depends on the caller</td>
</tr>
<tr>
<td>

```go
func Seed[M any](f *factory.Factory[M]) {
	users.HasWith(1, f, nil, "posts")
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
shelves.HasWith(1, books, nil, "books")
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

racks.HasWith(1, books, nil, "books")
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
shops.For(Nokey{}, "owner")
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

shops.AttachTo("tags", 1).
	Create(ctx)
```

</td>
<td><code>Create</code> inserts the <code>Shop</code>, then <code>AttachTo</code> panics on <code>Nokey</code>'s missing ID past the checks the analyzers make. <code>AttachWith</code> is silent too</td>
</tr>
<tr>
<td>

```go
userRoles.AttachTo("posts", 1).
	Create(ctx)
```

</td>
<td><code>UserRole</code> holds a join row, so <code>Create</code> panics on it before it makes the <code>AttachTo</code></td>
</tr>
<tr>
<td>

```go
users.Has(2, posts)
```

</td>
<td>Without a name, the framework picks the relationship that holds the children, which the analyzers don't mirror yet</td>
</tr>
<tr>
<td>

```go
draft := User{Name: "x"}
posts.For(draft)
```

</td>
<td>The model is in a variable, and code between the two lines could have created it</td>
</tr>
<tr>
<td>

```go
posts.Recycle([]User{{Name: "x"}})
```

</td>
<td><code>Recycle</code> takes a slice and checks each element, which the analyzers don't read</td>
</tr>
<tr>
<td>

```go
posts.Recycle(users)
```

</td>
<td><code>Recycle</code> doesn't panic on a factory, though its message names one. It never uses it</td>
</tr>
<tr>
<td>

```go
count := -1
fake.Words(count)
```

</td>
<td>The argument is not a constant, so code between the two lines could have changed it</td>
</tr>
<tr>
<td>

```go
var items []string
fake.Pick(items...)
```

</td>
<td>The call doesn't show how many items the list has</td>
</tr>
<tr>
<td>

```go
words := fake.Words
words(-1)
```

</td>
<td>The method is called through a variable</td>
</tr>
</tbody>
</table>

The cases are in [`testdata/factory/relation/cover_keys.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/factory/relation/cover_keys.go), where `valuerKey` is the `driver.Valuer` case, `Generic` in [`relation.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/factory/relation/relation.go), and `Stored` and `StoredUnsure` in [`stored.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/factory/relation/stored.go). The faker's are in [`faker.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/factory/faker/faker.go).

## What is still planned

- `Recycle` given a parent of the wrong model
- The relationship that a call without a name infers: none or several that fit
- `InsertMany` on a factory with `Has`, `Attach`, or a `For` that would create a parent

The plan is in [mpyw/laravel-go-lint#9](https://github.com/mpyw/laravel-go-lint/issues/9), which lists every planned check, in order of value.

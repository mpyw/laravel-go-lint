# Models

The `go.laravel.com/model` package is checked today, by three analyzers.

| Analyzer | Reports |
| --- | --- |
| [`modelrelation`](#modelrelation) | Relationship names and paths that calls pass, factory methods included, the kinds of relationship a call can't take, model types that aren't the relationship's, and aggregates without their field. Also the [parents](factories.md#what-it-reports) that a factory's `For` and `Recycle` can't take |
| [`modelcolumn`](#modelcolumn) | Column names that calls pass, and types passed as models that aren't models. Also the [`Username` of `auth.ModelUsers`](auth.md#what-it-reports) |
| [`modeltag`](#modeltag) | `model` and `db` struct tags the framework can't read, and tags that name a column or relationship the models don't have |

[Overview](../README.md#overview) shows a program and the reports on it.

The examples below call into a package `models` that holds these models, from [`testdata/model/models`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/model/models/models.go). Each report is the output of `laravelgolint` on the example:

```go
type User struct {
	ID          int64
	Name        string
	Email       string
	CountryID   int64
	Address     Address    `db:",embed"`
	Country     *Country   `model:"belongs_to"`
	Posts       []Post     `model:"has_many"`
	PostsCount  *int       `model:"count"`
	PostsVotes  *int64     `model:"sum=posts.votes"`
	Roles       []UserRole `model:"belongs_to_many"`
	Image       *Image     `model:"morph_one,name=imageable"`
	Comments    []Comment  `model:"has_many_through,through=posts.comments"`
	RolesExists bool       `model:"exists=roles"`
}
```

## What it reports

### modelrelation

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
model.Query[User]().
	With("posts.coments")
```

</td>
<td><code>Post has no relationship "coments": its relationships are user, comments (did you mean "comments"?)</code></td>
</tr>
<tr>
<td>

```go
model.Query[Image]().
	With("imageable.posts")
```

</td>
<td><code>Image's imageable is a morph_to relationship, so "imageable.posts" can't load past it: load each model's relationships with WithWhere("imageable", func(q *model.Builder[M]) *model.Builder[M] { return q.With(...) })</code></td>
</tr>
<tr>
<td>

```go
model.Query[User]().
	HasWhere("posts", comments)
```

</td>
<td><code>User's posts are models.Post models, but HasWhere was given a function of a *model.Builder[models.Comment]</code></td>
</tr>
<tr>
<td>

```go
model.Related[Comment](&u, "posts")
```

</td>
<td><code>User's posts are models.Post models, but Related was given a function of a *model.Builder[models.Comment]</code></td>
</tr>
<tr>
<td>

```go
model.AttachTo(ctx, &u, "posts", 1)
```

</td>
<td><code>AttachTo writes a join table, but User's posts is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many</code></td>
</tr>
<tr>
<td>

```go
model.Attach(ctx, &u, "roles", "admin")
```

</td>
<td><code>pass a relationship name to model.AttachTo when using keys of type string</code>. <code>Attach</code> takes no name, so both strings are keys</td>
</tr>
<tr>
<td>

```go
model.Query[User]().
	WithSum("posts", "title")
```

</td>
<td><code>User has no field for the sum of its posts: add a field tagged model:"sum=posts.title"</code></td>
</tr>
<tr>
<td>

```go
model.Query[Post]().
	WhereBelongsTo(&c, "user")
```

</td>
<td><code>Post's user refers to a models.User, not a models.Comment</code></td>
</tr>
<tr>
<td>

```go
model.Query[User]().
	HasCount("posts", "like", 2)
```

</td>
<td><code>a count compares with =, &lt;&gt;, &lt;, &lt;=, &gt;, or &gt;=, not "like"</code></td>
</tr>
<tr>
<td>

```go
posts.For(u, "comments")
```

</td>
<td><code>factory.For reads a foreign key of the Post, but Post's comments is a has_many relationship, not belongs_to or morph_to</code></td>
</tr>
<tr>
<td>

```go
users.HasWith(1, posts, nil, "posts")
```

</td>
<td><code>AttachWith writes a join table, but User's posts is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many</code></td>
</tr>
</tbody>
</table>

The last two are factories of `go.laravel.com/factory`, whose `users` and `posts` are a `*factory.Factory[User]` and a `*factory.Factory[Post]`. A factory method that takes a relationship name finds the relationship by it, then calls model functions with it, so it gets their checks, in their words. `For` also checks that the relationship accepts the parent, then calls `Associated`. `Has` and `HasOne` call `Relate`, and `HasWith` calls `Relate`, then `AttachWith`. `AttachTo` and `AttachWith` call the model functions of their names when `Create` runs, and are reported where they are called. See [Factories](factories.md).

A relationship name is the last argument of most calls, as in `model.Relate(&u, &p, "posts")`. Without it, the framework picks the one relationship that fits the models' types, and panics when none or several do. The analyzers don't check that choice yet, and check only how many names a call passes: more than one panics.

### modelcolumn

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
model.Query[User]().
	Where("nmae", "=", "x")
```

</td>
<td><code>User has no column "nmae": its columns are id, name, email, country_id, address_street, address_city (did you mean "name"?)</code></td>
</tr>
<tr>
<td>

```go
model.Query[User]().
	Where("users.whatever", "=", 1)
```

</td>
<td><code>User has no column "whatever": its columns are id, name, email, country_id, address_street, address_city</code>. A column of the model's own table is checked. Another table's is left alone, as the framework leaves it</td>
</tr>
<tr>
<td>

```go
model.Query[User]().
	WhereRelationEq("posts", "titel", "x")
```

</td>
<td><code>Post has no column "titel": its columns are id, user_id, title, votes, options (did you mean "title"?)</code>. The column is the related model's</td>
</tr>
<tr>
<td>

```go
model.Query[User]().
	Where("address", "!=", a)
```

</td>
<td><code>User's address spans several columns, so a condition on it compares with =, not !=: compare one of its columns, such as address_street</code></td>
</tr>
<tr>
<td>

```go
model.Update(ctx, &u, db.Values{
	"emal": "a@example.com",
})
```

</td>
<td><code>User has no column "emal": its columns are id, name, email, country_id, address_street, address_city (did you mean "email"?)</code>. The keys of a <code>db.Values</code> literal are checked</td>
</tr>
<tr>
<td>

```go
model.Query[User]().Latest()
```

</td>
<td><code>User has no column "created_at": its columns are id, name, email, country_id, address_street, address_city</code>. <code>Latest</code> and <code>Oldest</code> order by <code>created_at</code> when they are given no column</td>
</tr>
<tr>
<td>

```go
model.Unique[User]("emali")
```

</td>
<td><code>User has no column "emali": its columns are id, name, email, country_id, address_street, address_city (did you mean "email"?)</code></td>
</tr>
<tr>
<td>

```go
model.Query[*User]()
```

</td>
<td><code>a model is a struct value with an ID field, not a pointer: use models.User instead of *models.User</code></td>
</tr>
</tbody>
</table>

### modeltag

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
type Owner struct {
	ID    int64
	Posts []Post `model:"hasmany"`
}
```

</td>
<td><code>Owner.Posts's tag is model:"hasmany", but a model tag is belongs_to, has_one, has_many, belongs_to_many, morph_to, morph_one, morph_many, morph_to_many, morphed_by_many, has_one_through, has_many_through, count, or an aggregate such as sum=posts.votes</code></td>
</tr>
<tr>
<td>

```go
type Owner struct {
	ID    int64
	Posts *Post `model:"has_many"`
}
```

</td>
<td><code>Owner.Posts is a has_many relationship, so it's a slice of models, but it's a *models.Post</code></td>
</tr>
<tr>
<td>

```go
type Owner struct {
	ID    int64
	Posts []Post `model:"has_many"`
	Total *int   `model:"count"`
}
```

</td>
<td><code>Owner.Total is a count, so its name is a relationship's followed by Count, such as CommentsCount for Comments</code></td>
</tr>
<tr>
<td>

```go
type Owner struct {
	ID       int64
	Posts    []Post    `model:"has_many"`
	Comments []Comment `model:"has_many_through,` +
		`through=posts.coments"`
}
```

</td>
<td><code>Post has no relationship "coments": its relationships are user, comments</code></td>
</tr>
<tr>
<td>

```go
type Owner struct {
	ID    int64
	Posts []Post `model:"has_many,` +
		`scope=Featured"`
}
```

</td>
<td><code>Owner.Posts's tag has the option scope=Featured, so Post has the method func (Post) Featured(q *model.Builder[Post]) *model.Builder[Post]</code></td>
</tr>
</tbody>
</table>

The tags above are split across lines to fit here. In Go, a tag is one literal.

modeltag checks a struct type that declares a field tagged `model:` or `db:`, since it reports only on those fields. The framework's base struct, `model.Model`, has only unexported fields. Embedding it, by value or by pointer, adds no column and no relationship, so the analyzers read the model as they would without it.

## When it stays silent

A report has to be a panic the framework would raise. Where the analyzers can't be sure of that, they say nothing:

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
model.Query[User]().With(name)
```

</td>
<td>The name isn't a constant</td>
</tr>
<tr>
<td>

```go
func Load[T any]() {
	model.Query[T]().With("posts")
}
```

</td>
<td><code>T</code> is a type parameter, so the model depends on the caller</td>
</tr>
<tr>
<td>

```go
model.Query[Box[int]]().
	Where("boxes.nme", "=", 1)
```

</td>
<td>The model is an instance of a generic type, which the analyzers don't read</td>
</tr>
<tr>
<td>

```go
func Search[F any](filter F) {
	type row struct{ ID int64 }
	model.Query[row]().
		Where("nmae", "=", filter)
}
```

</td>
<td>The model is declared in a generic function, so its name in the framework's message holds the type arguments, as in <code>row[int]</code>. One declared in any other function is checked</td>
</tr>
<tr>
<td>

```go
model.Query[User]().
	Where("posts.whatever", "=", 1)
```

</td>
<td>The column is another table's. The framework leaves those to the database</td>
</tr>
<tr>
<td>

```go
func (Land) TableName() string {
	return tableFromConfig()
}
```

</td>
<td>The table isn't a constant, so a column qualified with a table can't be told from another table's. A <code>TableName</code> that returns a constant is read, from any package</td>
</tr>
<tr>
<td>

```go
model.Query[Broken]().With("posts")
```

</td>
<td><code>Broken</code>'s tags are wrong, so the framework panics on the tags first. <code>modeltag</code> reports them where they are declared</td>
</tr>
<tr>
<td>

```go
shops.For(Nokey{}, "owner")
```

</td>
<td><code>Shop</code>'s owner is a <code>Nokey</code>, which has no ID. The framework panics on <code>Nokey</code> past the checks the analyzers make, as <code>Relate</code> does for <code>Has</code> on a relationship to it</td>
</tr>
<tr>
<td>

```go
userRoles.AttachTo("posts", 1)
```

</td>
<td><code>UserRole</code> holds a join row, so <code>Create</code> panics on it before it makes the <code>AttachTo</code></td>
</tr>
<tr>
<td>

```go
model.Related[Post](&u)
```

</td>
<td>Without a name, the framework picks the relationship that holds <code>Post</code>, which the analyzers don't mirror yet</td>
</tr>
<tr>
<td>

```go
model.Query[User]().
	WhereEqIf(false, "nmae", 1)
```

</td>
<td>The <code>If</code> methods check the column only when the condition, known at run time, is true</td>
</tr>
</tbody>
</table>

## How it is checked

The analyzers read schemas the way the framework's reflection reads them. Names are made with the framework's own `str.Snake` and `str.Plural`, so they match by construction.

The checks every area has are in [How it is checked](../README.md#how-it-is-checked). One more keeps the schemas honest:

| Check | What it shows |
| --- | --- |
| The schema oracle, [`internal/model/schema/oracle_test.go`](https://github.com/mpyw/laravel-go-lint/blob/main/internal/model/schema/oracle_test.go) | Random struct types, read by the framework and by the analyzers, give the same panic or the same columns |

The analyzers also ran over the framework's own repository at `v0.5.0`. Its other packages, tests included, call the functions and methods of `model` in 238 places, and none gives a report. The `model` package's own tests give 65, each one inside a test that expects that panic.

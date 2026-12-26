# Models

The `go.laravel.com/model` package is checked today, by four analyzers.

| Analyzer | Reports |
| --- | --- |
| [`modelrelation`](#modelrelation) | Relationship names and paths that calls pass, factory methods included, the kinds of relationship a call can't take, model types that aren't the relationship's, and aggregates without their field. Also the [parents](factories.md#modelrelation) that a factory's `For` and `Recycle` can't take |
| [`modelcolumn`](#modelcolumn) | Column names that calls pass, and types passed as models that aren't models. Also the [`Username` of `auth.ModelUsers`](auth.md#modelcolumn) |
| [`modeltag`](#modeltag) | `model` and `db` struct tags the framework can't read, and tags that name a column or relationship the models don't have |
| [`modelwrite`](#modelwrite) | An [update](#an-update-that-writes-nothing) of a value that the model already holds, a [request](#a-model-that-a-request-is-read-into) that is read into a model and so chooses its ID, a [delete](#a-delete-that-isnt-soft) of a model with a `DeletedAt`, which removes the row, a [field that an `Updating` hook sets](#a-field-that-updating-sets) and no write takes, and an update of [the `Value` of a `Sometimes`](#a-value-that-a-request-omitted), and a `Create` that [writes over a default](#a-default-that-create-writes-over) |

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

Each example is a diff. The code with the `-` lines has the report, and the code with the `+` lines has none. `u`, `p`, `c`, and `a` are a `User`, a `Post`, a `Comment`, and an `Address`, `admin` is a `Role`, and `comments` is a function of a `*model.Builder[Comment]`.

A report is in the framework's words, but for those of [`modelwrite`](#modelwrite). Where these don't show what to change, a hint follows them in parentheses.

### modelrelation

A name and a type that don't fit have two fixes: another type, or another name. The examples show one of them. `HasWhere("posts", comments)` may be meant for the comments of the posts, as below, or for the posts.

A `has_many` relationship has no join table. The key is a column of the related row, so an `AttachTo` becomes an update of that column.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 model.Query[User]().
-	With("posts.coments")
+	With("posts.comments")
```

</td>
<td><code>Post has no relationship "coments": its relationships are user, comments (did you mean "comments"?)</code></td>
</tr>
<tr>
<td>

```diff
 model.Query[Image]().
-	With("imageable.posts")
+	WithWhere("imageable", func(
+		q *model.Builder[User],
+	) *model.Builder[User] {
+		return q.With("posts")
+	})
```

</td>
<td><code>Image's imageable is a morph_to relationship, so "imageable.posts" can't load past it: load each model's relationships with WithWhere("imageable", func(q *model.Builder[M]) *model.Builder[M] { return q.With(...) }) (M is a model that imageable holds: add a WithWhere for each)</code></td>
</tr>
<tr>
<td>

```diff
 model.Query[User]().
-	HasWhere("posts", comments)
+	HasWhere("posts.comments", comments)
```

</td>
<td><code>User's posts are models.Post models, but HasWhere was given a function of a *model.Builder[models.Comment]</code></td>
</tr>
<tr>
<td>

```diff
-model.Related[Comment](&u, "posts")
+model.Related[Post](&u, "posts")
```

</td>
<td><code>User's posts are models.Post models, but Related was given a function of a *model.Builder[models.Comment] (make the type argument of Related models.Post, or name another relationship)</code></td>
</tr>
<tr>
<td>

```diff
-model.AttachTo(ctx, &u, "posts", 1)
+model.Query[Post]().
+	WhereEq("id", 1).
+	Update(ctx, db.Values{"user_id": u.ID})
```

</td>
<td><code>AttachTo writes a join table, but User's posts is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many (update Post's user_id instead)</code></td>
</tr>
<tr>
<td>

```diff
-model.Attach(ctx, &u, "roles", "admin")
+model.AttachTo(ctx, &u, "roles", admin.ID)
```

</td>
<td><code>pass a relationship name to model.AttachTo when using keys of type string (call AttachTo: the relationship's name first, then the IDs)</code>. <code>Attach</code> takes no name, so both strings are keys</td>
</tr>
<tr>
<td>

```diff
-model.Associate(&p, &c, "comments")
+model.Relate(&p, &c, "comments")
```

</td>
<td><code>Associate reads a foreign key of the Post, but Post's comments is a has_many relationship, not belongs_to or morph_to (call Relate instead, which sets Comment's post_id)</code></td>
</tr>
<tr>
<td>

```diff
 type Writer struct {
 	ID         int64
 	Posts      []Post `model:"has_many,` +
 		`foreign_key=user_id"`
+	PostsVotes *int64 `model:"sum=posts.votes"`
 }

 model.Query[Writer]().
 	WithSum("posts", "votes")
```

</td>
<td><code>Writer has no field for the sum of its posts: add a field tagged model:"sum=posts.votes"</code>. The result needs a field of the model to go to. Its name is free</td>
</tr>
<tr>
<td>

```diff
 model.Query[Post]().
-	WhereBelongsTo(&c, "user")
+	WhereBelongsTo(&u, "user")
```

</td>
<td><code>Post's user refers to a models.User, not a models.Comment</code></td>
</tr>
<tr>
<td>

```diff
 model.Query[User]().
-	HasCount("posts", "like", 2)
+	HasCount("posts", ">=", 2)
```

</td>
<td><code>a count compares with =, &lt;&gt;, &lt;, &lt;=, &gt;, or &gt;=, not "like"</code></td>
</tr>
<tr>
<td>

```diff
-posts.For(u, "comments")
+posts.For(u, "user")
```

</td>
<td><code>factory.For reads a foreign key of the Post, but Post's comments is a has_many relationship, not belongs_to or morph_to (name "user" instead, which refers to a models.User)</code></td>
</tr>
<tr>
<td>

```diff
-users.HasWith(1, posts, nil, "posts")
+users.Has(1, posts, "posts")
```

</td>
<td><code>AttachWith writes a join table, but User's posts is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many (call Has instead: posts has no join table for the values of HasWith)</code></td>
</tr>
</tbody>
</table>

The last two are factories of `go.laravel.com/factory`, whose `users` and `posts` are a `*factory.Factory[User]` and a `*factory.Factory[Post]`. A factory method that takes a relationship name finds the relationship by it, then calls model functions with it, so it gets their checks, in their words, which may name a function that a factory doesn't have. `For` also checks that the relationship accepts the parent, then calls `Associated`. `Has` and `HasOne` call `Relate`, and `HasWith` calls `Relate`, then `AttachWith`. `AttachTo` and `AttachWith` call the model functions of their names when `Create` runs, and are reported where they are called. See [Factories](factories.md).

A relationship name is the last argument of most calls, as in `model.Relate(&u, &p, "posts")`. Without it, the framework picks the one relationship that fits the models' types, and panics when none or several do. The analyzers don't check that choice yet, and check only how many names a call passes: more than one panics.

### modelcolumn

`Latest` and `Oldest` have a second fix. When the table has a `created_at` column, add a field for it, such as `CreatedAt time.Time`.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 model.Query[User]().
-	Where("nmae", "=", "x")
+	Where("name", "=", "x")
```

</td>
<td><code>User has no column "nmae": its columns are id, name, email, country_id, address_street, address_city (did you mean "name"?)</code></td>
</tr>
<tr>
<td>

```diff
 model.Query[User]().
-	Where("users.whatever", "=", 1)
+	Where("users.country_id", "=", 1)
```

</td>
<td><code>User has no column "whatever": its columns are id, name, email, country_id, address_street, address_city</code>. A column of the model's own table is checked. Another table's is left alone, as the framework leaves it</td>
</tr>
<tr>
<td>

```diff
 model.Query[User]().
-	WhereRelationEq("posts", "titel", "x")
+	WhereRelationEq("posts", "title", "x")
```

</td>
<td><code>Post has no column "titel": its columns are id, user_id, title, votes, options (did you mean "title"?)</code>. The column is the related model's</td>
</tr>
<tr>
<td>

```diff
 model.Query[User]().
-	Where("address", "!=", a)
+	Where("address_street", "!=", a.Street).
+	OrWhere("address_city", "!=", a.City)
```

</td>
<td><code>User's address spans several columns, so a condition on it compares with =, not !=: compare one of its columns, such as address_street</code></td>
</tr>
<tr>
<td>

```diff
 model.Update(ctx, &u, db.Values{
-	"emal": "a@example.com",
+	"email": "a@example.com",
 })
```

</td>
<td><code>User has no column "emal": its columns are id, name, email, country_id, address_street, address_city (did you mean "email"?)</code>. The keys of a <code>db.Values</code> literal are checked</td>
</tr>
<tr>
<td>

```diff
-model.Query[User]().Latest()
+model.Query[User]().Latest("id")
```

</td>
<td><code>User has no column "created_at": its columns are id, name, email, country_id, address_street, address_city (Latest() orders by created_at: name another column, such as "id")</code>. <code>Latest</code> and <code>Oldest</code> order by <code>created_at</code> when they are given no column</td>
</tr>
<tr>
<td>

```diff
-model.Unique[User]("emali")
+model.Unique[User]("email")
```

</td>
<td><code>User has no column "emali": its columns are id, name, email, country_id, address_street, address_city (did you mean "email"?)</code></td>
</tr>
<tr>
<td>

```diff
-model.Query[*User]()
+model.Query[User]()
```

</td>
<td><code>a model is a struct value with an ID field, not a pointer: use models.User instead of *models.User</code></td>
</tr>
<tr>
<td>

```diff
-model.Unique[UserRole]("name")
+model.Unique[Role]("name")
```

</td>
<td><code>Unique[models.UserRole] requires a model type, not a join-row wrapper (use models.Role, which has no join row)</code>. A <code>UserRole</code> is a <code>Role</code> with its row of the join table</td>
</tr>
<tr>
<td>

```diff
 type Invoice struct {
 	ID     int64
 	Status string
 }

-func (i *Invoice) Creating() {
+func (i *Invoice) Creating(
+	ctx context.Context,
+) error {
 	i.Status = "draft"
+
+	return nil
 }

 model.Create(ctx, &Invoice{})
```

</td>
<td><code>requests.Invoice's Creating method is func(*requests.Invoice), but a hook is func(context.Context) error, so it would never run (declare it as Creating(ctx context.Context) error)</code></td>
</tr>
</tbody>
</table>

#### A condition on an encrypted column

Each encryption of a value gives another text, and a `crypt.Encrypted` column holds that text. So no row is equal to a value, and every row differs from it. Nothing fails: a lookup finds no row, `model.Unique` lets a duplicate through, and `FirstOrCreate` makes a row on each call. The report is in the analyzer's own words.

To find a row by such a value, keep a keyed hash (HMAC) of it in a column of its own, and compare that. Laravel Go has no function for one, and Go has `crypto/hmac`. The examples use this function:

```go
func keyedHash(value string) string {
	mac := hmac.New(sha256.New, hashKey)
	mac.Write([]byte(value))

	return hex.EncodeToString(mac.Sum(nil))
}
```

`hashKey` is a long random secret of its own, read from the environment. Don't use `APP_KEY`: when you rotate it, no stored hash matches any more.

> [!WARNING]
> With an empty `hashKey`, `keyedHash` works and says nothing, and anyone can compute the same hashes. So the program must refuse to start without the key. `env.Require` in your `configure` function does that, when the variable is missing or empty:

```go
hashKey = []byte(env.Require("HASH_KEY"))
```

| Other hash | Why not |
| --- | --- |
| `hash.Make` | It gives another text each time, as the encryption does, so nothing equals it |
| A plain SHA-256 | Someone who reads the table can hash every phone number or email address and compare. It is safe only for long random tokens |

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-model.Query[Account]().WhereEq("github_token", token).First(ctx)
+model.Query[Account]().WhereEq("token_hash", keyedHash(token)).First(ctx)
```

</td>
<td><code>no row matches this, since github_token is a crypt.Encrypted, which is stored as another text each time it is encrypted: compare a keyed hash (HMAC) of the value, kept in a column of its own</code></td>
</tr>
<tr>
<td>

```diff
 func (f *Link) Rules() validation.Rules {
 	return validation.For(f,
-		rule.Field(&f.Token,
-			model.Unique[Account]("github_token"),
-		),
+		rule.Field(&f.Token, rule.Func(unused)),
 	)
 }
+
+func unused(
+	ctx context.Context,
+	field validation.Field,
+) error {
+	taken, err := model.Query[Account]().
+		WhereEq("token_hash", keyedHash(field.String())).
+		Exists(ctx)
+	if err != nil || !taken {
+		return err
+	}
+
+	return field.Fail("The :attribute has already been taken.")
+}
```

</td>
<td><code>model.Unique lets through a value that a row already holds, since github_token is a crypt.Encrypted, which is stored as another text each time it is encrypted: in place of this rule, query for a keyed hash (HMAC) of the value, kept in a column of its own</code></td>
</tr>
</tbody>
</table>

`model.Unique` and `model.Exists` compare the field's own value with the column. So they don't work with the name of the hash's column either, and a query of your own has to take their place.

The column is checked in `WhereEq`, `WhereIn`, `Where` with a comparison, and their like, in the lookup of `FirstOrCreate` and `UpdateOrCreate`, in the columns of `Upsert` that conflict, and in `model.Unique` and `model.Exists`. `WhereNull` and `WhereNotNull` work, and have no report. Neither has a condition on `nil` or `""`, one whose value may be `nil`, `db.Raw`, or a subquery, or one of `db.Table`, whose model isn't known.

The report on an order, such as that of `WhereLt`, names no fix, since a hash doesn't keep the order of the values. A value of type `crypt.Encrypted` that was read from the column has a report too: it is encrypted again, to another text.

> [!WARNING]
> One report is wrong: that on the stored text itself, as `db.Table("accounts").Pluck[string](ctx, "github_token")` reads it. As a `string`, it isn't encrypted again, so `WhereEq("github_token", stored)` finds its row. Find the row by its ID instead, or silence the line. With golangci-lint, a `//nolint:laravelgolint` on it works.

### modeltag

A report on a scope says that the related model has the method, and means that it needs it.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Owner struct {
 	ID    int64
-	Posts []Post `model:"hasmany"`
+	Posts []Post `model:"has_many"`
 }
```

</td>
<td><code>Owner.Posts's tag is model:"hasmany", but a model tag is belongs_to, has_one, has_many, belongs_to_many, morph_to, morph_one, morph_many, morph_to_many, morphed_by_many, has_one_through, has_many_through, count, or an aggregate such as sum=posts.votes</code></td>
</tr>
<tr>
<td>

```diff
 type Owner struct {
 	ID    int64
-	Posts *Post `model:"has_many"`
+	Posts []Post `model:"has_many"`
 }
```

</td>
<td><code>Owner.Posts is a has_many relationship, so it's a slice of models, but it's a *models.Post</code></td>
</tr>
<tr>
<td>

```diff
 type Owner struct {
 	ID         int64
 	Posts      []Post `model:"has_many"`
-	Total      *int   `model:"count"`
+	PostsCount *int   `model:"count"`
 }
```

</td>
<td><code>Owner.Total is a count, so its name is a relationship's followed by Count, such as CommentsCount for Comments</code></td>
</tr>
<tr>
<td>

```diff
 type Owner struct {
 	ID       int64
 	Posts    []Post    `model:"has_many"`
 	Comments []Comment `model:"has_many_through,` +
-		`through=posts.coments"`
+		`through=posts.comments"`
 }
```

</td>
<td><code>Post has no relationship "coments": its relationships are user, comments</code></td>
</tr>
<tr>
<td>

```diff
 type Owner struct {
 	ID    int64
 	Posts []Post `model:"has_many,` +
 		`scope=Featured"`
 }

 type Post struct {
 	ID    int64
 	Votes int64
 }
+
+func (Post) Featured(
+	q *model.Builder[Post],
+) *model.Builder[Post] {
+	return q.Where("votes", ">=", 100)
+}
```

</td>
<td><code>Owner.Posts's tag has the option scope=Featured, so Post has the method func (Post) Featured(q *model.Builder[Post]) *model.Builder[Post] (Post has no method with this signature: declare it)</code></td>
</tr>
<tr>
<td>

```diff
 type Reply struct {
 	ID     int64
 	Body   string
+	UserID int64
 	User   *User `model:"belongs_to"`
 }
```

</td>
<td><code>the user relationship reads Reply's user_id column, but Reply has no field for it (add the field UserID to Reply, or name its column with foreign_key)</code></td>
</tr>
</tbody>
</table>

The tags above are split across lines to fit here. In Go, a tag is one literal.

modeltag checks a struct type that declares a field tagged `model:` or `db:`, since it reports only on those fields. The framework's base struct, `model.Model`, has only unexported fields. Embedding it, by value or by pointer, adds no column and no relationship, so the analyzers read the model as they would without it.

### modelwrite

These writes compile, and return no error. The framework says nothing about them, so the reports are in the analyzer's own words.

#### An update that writes nothing

`model.Update` compares each value with the model's field, and leaves out one that is equal. So a field that is set before the call hides its own change: the model in memory looks right, and the row keeps the old value. In Laravel for PHP, `$post->title = $title; $post->update([...])` saves both.

Give `model.Update` the new value, and leave the field alone. It fills the field from the row afterwards. To set fields first, call `model.Save(ctx, &p)`, which writes every column.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-p.Title = name
 if err := model.Update(ctx, &p, db.Values{
-	"title": p.Title,
+	"title": name,
 }); err != nil {
 	return
 }
```

</td>
<td><code>model.Update leaves title as it is in the database, since it compares p.Title with itself: assign the new value to a variable instead of p.Title, and give model.Update the variable</code></td>
</tr>
<tr>
<td>

```diff
-p.Title = name
 if err := model.Update(ctx, &p, db.Values{
 	"title": name,
 }); err != nil {
 	return
 }
```

</td>
<td><code>model.Update leaves title as it is in the database, since p.Title already holds this value: remove the assignment to p.Title</code></td>
</tr>
</tbody>
</table>

The report has no fix when something between the assignment and the call reads the field, or when the function doesn't assign it.

A `*time.Time` is reported only where it is certain not to be nil. The framework finds two nil ones different, so `p.PublishedAt = nil` and then `"published_at": p.PublishedAt` does write `NULL`. An untyped `nil` as the value writes nothing.

#### A model that a request is read into

A request sets each field that JSON shows. That includes the ID: `model.Create` stores the one that it is given, and `model.Save`, `model.Update`, and `model.Delete` write the row that has it. So a client can take an ID that the database gives to a later row, or change a row that the handler never loaded or authorized.

The client can also set the other columns, such as `is_admin` or `user_id`. Laravel's documentation says never to validate a request into a model. The analyzer reports only the ID, since a form may be meant to have the others.

Read the request into a struct that has only the fields that it may set. When the model has a `Rules` or an `Authorize` method that `r.Validate` runs, the struct needs it too. There is no fix in the report of a filled or loaded model with such a method: on a new struct, an `Authorize` that refuses a locked post would find no post locked. Call it on the model before you copy the fields. `r.ValidateInto` and `r.BindInto` empty each field that the request leaves out, the ID too, in a model as in a struct. `r.JSONInto` keeps them, so fill its struct from the model first.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
+type StorePost struct {
+	Title string `json:"title"`
+}
+
 func Store(r *web.Request) *web.Response {
-	post, err := r.Validate[Post]()
+	form, err := r.Validate[StorePost]()
 	if err != nil {
 		return web.Fail(err)
 	}
+	post := Post{Title: form.Title}
 	err = model.Create(r, &post)
 	if err != nil {
 		return web.Fail(err)
 	}

 	return web.NoContent()
 }
```

</td>
<td><code>the request can choose the ID of the row that model.Create stores, since Validate reads "id" into the requests.Post: read the request into a struct that has only the fields it may set, and copy them into a requests.Post</code></td>
</tr>
<tr>
<td>

```diff
+type EditPost struct {
+	Title string `json:"title"`
+}
+
 func Edit(r *web.Request) *web.Response {
 	post, err := model.FromRoute[Post](r)
 	if err != nil {
 		return web.Fail(err)
 	}
-	err = r.ValidateInto(&post)
+	form, err := r.Validate[EditPost]()
 	if err != nil {
 		return web.Fail(err)
 	}
+	post.Title = form.Title
 	err = model.Save(r, &post)
 	if err != nil {
 		return web.Fail(err)
 	}

 	return web.NoContent()
 }
```

</td>
<td><code>the request can choose the row that model.Save writes, since ValidateInto reads "id" into the requests.Post that was loaded: read the request into a struct that has only the fields it may set, and copy them into the requests.Post</code></td>
</tr>
</tbody>
</table>

#### A field that `Updating` sets

`model.Update` and `model.Save` run the `Updating` hook, and then write `values`. A field that the hook sets on the model is in no value, so the row keeps what it had, while the model in memory holds the new one. `Creating` does write its fields, and so does `updating` in Laravel for PHP.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Article struct {
 	ID    int64
 	Title string
 	Slug  string
 }

 func (a *Article) Updating(
 	ctx context.Context,
 	values db.Values,
 ) error {
-	a.Slug = slug(a.Title)
+	if title, ok := values["title"].(string); ok {
+		values["slug"] = slug(title)
+	}
 	return nil
 }
```

</td>
<td><code>model.Update and model.Save don't write this to slug, since they write values, not what Updating sets on the model: set values["slug"] instead</code></td>
</tr>
</tbody>
</table>

Read the new title from `values["title"]`, as above. In `model.Update`, the model holds the fields from before the update, so `slug(a.Title)` gives the slug of the old title.

There is no report when the field may be written, or is set for other code: when the hook names the column as a key of `values`, or reads the field, or gives the model or `values` to anything, or has a key of `values` that isn't a constant, or when the package calls the method itself. Neither has a field that is no column, the `ID`, or `UpdatedAt`, to which the framework writes its own time.

#### A delete that isn't soft

Laravel Go has no soft deletes. `table.SoftDeletes()` makes a `deleted_at` column, and nothing in the framework uses it. `model.Delete`, `model.Destroy`, and the `Delete` of a query remove the rows, also of a model with a `DeletedAt` field.

The analyzer reports such a delete when no package of the program sets `deleted_at`. An application that sets it has soft deletes of its own, and may remove rows on purpose.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func Destroy(r *web.Request) *web.Response {
 	post, err := Live().FromRoute(r)
 	if err != nil {
 		return web.Fail(err)
 	}
-	err = model.Delete(r, &post)
+	err = model.Update(r, &post, db.Values{
+		"deleted_at": date.Now(r),
+	})
 	if err != nil {
 		return web.Fail(err)
 	}

 	return web.NoContent()
 }

 func Live() *model.Builder[Post] {
 	return model.Query[Post]().
 		WhereNull("deleted_at")
 }
```

</td>
<td><code>model.Delete removes the rows of main.Post for good, since Laravel Go has no soft deletes, and nothing in the application sets deleted_at</code></td>
</tr>
</tbody>
</table>

> [!WARNING]
> The report names no fix, since an update alone isn't one. Each query of the model then has to leave the deleted rows out, as `Live` does here. A query that doesn't still finds them: a deleted user can log in, and a deleted post is on the page.

When the rows are to go, drop the `deleted_at` column, or give the function a name that says so, such as `ForceDelete` or `PurgePosts`.

The delete is mostly in another package than `main`. Then the report is at the `main` function, since only the program has every package, and names each place, as in `model.Delete at app/handlers/posts/posts.go:42 removes the rows of models.Post for good`.

#### A value that a request omitted

`model.Update`, and the `Update` of a query, leave out a `validation.Sometimes` that the request didn't send. Its `Value` is an ordinary value, which is zero then, and which is written. So a request that changes one field empties the others. Give the update the `Sometimes` itself.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Changes struct {
 	Title validation.Sometimes[string] `json:"title"`
 }

 func rename(r *web.Request, post *Post) error {
 	form, err := r.Validate[Changes]()
 	if err != nil {
 		return err
 	}

-	return model.Update(r, post, db.Values{"title": form.Title.Value})
+	return model.Update(r, post, db.Values{"title": form.Title})
 }
```

</td>
<td><code>form.Title.Value writes a zero value for a request that omits it, since model.Update leaves out a Sometimes, not its Value: give form.Title</code></td>
</tr>
</tbody>
</table>

#### A default that `Create` writes over

`model.Create` writes every column, zero values included. It leaves out a zero field only for the tag `db:",default"`. So a field that a literal leaves out replaces the default that the migration gives the column: the row has `false`, `0`, or `""`. In Laravel for PHP, a column that isn't set keeps its default.

Tag the field. `Create` then can't write the zero value at all, so make the field a pointer, such as `*bool`, when some rows need it.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func createSubscribers(ctx context.Context) error {
 	return schema.Create(ctx, "subscribers", func(table *schema.Blueprint) {
 		table.ID()
 		table.String("email")
 		table.Boolean("active").Default(true)
 	})
 }

 type Subscriber struct {
 	ID     int64
 	Email  string
-	Active bool
+	Active bool `db:",default"`
 }

 func signUp(ctx context.Context, email string) error {
 	return model.Create(ctx, &Subscriber{Email: email})
 }
```

</td>
<td><code>model.Create writes false to subscribers.active, not the column's default true, since its literal leaves out Subscriber.Active: tag Subscriber.Active `db:",default"`, and make it a pointer if Create must still write false</code></td>
</tr>
</tbody>
</table>

The migration, the model, and the call may each be in a package of their own. The report is then at the function `main`, and names the file and the line of the call, so the program has to import all three.

Only a default that `schema.Create` gives counts. One that `schema.Alter` adds may be there for the rows that the table already has, while new rows are meant to hold the zero value.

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

`modelwrite` leaves these cases alone too, though some of them go wrong:

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
type Edits struct {
	Title validation.Sometimes[string] `json:"title"`
}

func retitle(r *web.Request, post *Post) error {
	form, err := r.Validate[Edits]()
	if err != nil || !form.Title.Present {
		return err
	}

	return model.Update(r, post, db.Values{"title": form.Title.Value})
}
```

</td>
<td>The function asks whether the request had the field. So may a method of the form, or of a struct in it, in any package: one that uses the field or gives the form to a function. A <code>Rules</code> method that only gives the field to <code>rule.Field</code> doesn't count, since an omitted <code>Sometimes</code> runs no rule. It stays silent too for a <code>Sometimes</code> of a <code>bool</code> or a slice, or of a pointer to one, since a browser sends nothing for a checkbox that isn't checked, when the field or the form is read in any other way, or given to a function, when the update is in a branch or a loop, and when the form isn't read into a new variable by <code>Validate</code> or a method like it</td>
</tr>
<tr>
<td>

```go
p.Title = name
values := db.Values{"title": p.Title}
model.Update(ctx, &p, values)
```

</td>
<td>The values are in a variable. The update writes nothing all the same</td>
</tr>
<tr>
<td>

```go
p.Title = name
model.Update(ctx, &p, db.Values{"votes": 1})
```

</td>
<td>The title isn't saved, but a program may set a field only to show it</td>
</tr>
<tr>
<td>

```go
func Import(r *web.Request) *web.Response {
	post, err := r.Validate[Post]()
	if err != nil {
		return web.Fail(err)
	}
	post.ID = 0
	if err := model.Create(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
```

</td>
<td>The function sets or reads the ID itself. The request can still set every other field</td>
</tr>
<tr>
<td>

```go
db.Table("posts").WhereEq("id", 1).Delete(ctx)
```

</td>
<td>A query without a model removes rows in Laravel for PHP too</td>
</tr>
<tr>
<td>

```go
func createReaders(ctx context.Context) error {
	return schema.Create(ctx, "readers", func(table *schema.Blueprint) {
		table.ID()
		table.Boolean("active").Default(true)
	})
}

type Reader struct {
	ID     int64
	Active bool
}

func signUp(ctx context.Context, reader *Reader) error {
	return model.Create(ctx, reader)
}
```

</td>
<td>Only a literal with keys is read: the one that <code>model.Create</code> is given, or that of a variable which nothing uses before the call. Here another function fills the model.</td>
</tr>
</tbody>
</table>

Nor does it report anything when one of these is true:

- The model has an `Updating` hook, which may add the column to the update, or a `Creating` or `Deleting` hook, which may set the ID or keep a copy of the row.
- The ID that `model.Create` stores isn't a number. A client may make a UUID on purpose.
- A rule of the model names its ID, as `rule.Field(&p.ID, rule.Prohibited)` does, and `r.Validate` runs it, or the model has an `UnmarshalJSON` of its own.
- The function compares the models with `model.Is` before the write.
- The function that deletes names `deleted_at` or `DeletedAt` itself, or its name says that the rows go, such as `Purge` or `Prune`.
- The code is in a test.
- For a default that `Create` writes over: anything may change the column later, such as `Change`, `DropColumn`, a `Rename` or a `Drop` of its table, or SQL with `alter table`; a function outside `schema.Create` adds a column of the same name, as a helper does; two calls of `schema.Create` make the table; the default isn't a constant; the field's type has a `Value` method, or a constant for its zero value, such as `const Member Role = 0`; or the function assigns the field, or names the column, after the call.

> [!WARNING]
> These reports are wrong, and need a `//nolint:modelwrite` in golangci-lint:
>
> - An import whose clients are meant to choose the number of an ID, or a request whose ID a middleware refuses.
> - A `model.Create` that leaves out a field on purpose, to write the zero value over the default: set the field in the literal, such as `Active: false`.
> - A delete, when something else than the Go code of this program sets `deleted_at`: a trigger in a `.sql` file, or another program on the same database, such as a second command of the module. Also when the column is left over, or when a listener for `model.Deleted` keeps a copy.

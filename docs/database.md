# Database

The code that uses `go.laravel.com/db` is checked today, by four analyzers. A mistake in any of the things they check compiles.

| Analyzer | Reports |
| --- | --- |
| [`dbquery`](#dbquery) | [Operators](#operators) that the query builder refuses, values that can't be a [list](#values-that-cant-be-a-list) or an [embedding](#values-that-cant-be-an-embedding), [destinations](#destinations-that-arent-the-pointer-a-scan-needs) that rows can't be scanned into, [updates and deletes](#updates-and-deletes-that-the-query-cant-take) that the query can't take, [rows](#rows-that-dbrows-cant-write) that `db.Rows` can't write, a [slice for `in (?)`](#a-slice-bound-to-in-) without `db.In`, [more values than placeholders](#more-values-than-placeholders), [queries in the loop of a cursor](#queries-in-the-loop-of-a-cursor), and an [`or` beside the key of a relationship](#an-or-beside-the-key-of-a-relationship) |
| [`dbmigrate`](#dbmigrate) | [Defaults of columns](#column-defaults) that a migration can't take, [calls of a blueprint](#calls-that-a-blueprint-refuses) that make it fail, such as an `Enum` without values, wrong [entries of `All`](#the-list-of-migrations), and the [files that `All` leaves out](#migration-files-that-arent-in-all) |
| [`dbtransaction`](#dbtransaction) | Queries that run outside the transaction around them, such as one given the request inside the callback of `db.Transaction` |
| [`dbnotfound`](#dbnotfound) | [Comparisons with `sql.ErrNoRows`](#a-comparison-with-sqlerrnorows) that a missing row never matches |

## What it reports

Each example of a report is a diff. The code with the `-` lines has the report, and the code with the `+` lines has none. Most reports are in the framework's words. What follows them in parentheses is a hint of the analyzer's own.

### dbquery

| What it checks | Where | What a mistake does |
| --- | --- | --- |
| The operator of a comparison | The query builders of `db.Table` and `model.Query` | The method that runs the query, such as `Get`, returns an error |
| The list of `WhereIn` | The same, and `db.In` | The same |
| The embedding of `WhereVectorSimilarTo` and `OrderByVectorDistance` | The query builders of `db.Table` and `model.Query` | The same |
| The destination of rows, as in `GetInto(ctx, &users)` | The query builder of `db.Table`, `db`'s functions, and `*db.DB` | The method panics |
| An update or delete on a query with joins, groups, an order, or a limit, or on one that reads a subquery | The query builder of `db.Table` and `db.TableSub` | The method returns an error, and writes nothing |
| The rows and the columns of `db.Rows` | Any call of it | The method that runs the query returns an error |
| A slice for `in (?)` | Raw SQL that is a constant | The query fails, or doesn't look for the slice's items |
| More values than placeholders | Raw SQL that is a constant | SQLite runs the query with other values than the code says, and the others refuse it |
| A query in the loop of a cursor | A function that runs in a transaction | The query returns an error once the cursor finds a row |
| A condition joined with `or` | A query that `model.Related` starts | The query reads, updates, or deletes the rows of other parents |

#### Operators

The operators are `=`, `<>`, `!=`, `<`, `<=`, `>`, `>=`, `like`, and `not like`. The builder ignores case and the spaces around one, so `"LIKE"` and `" = "` pass.

`ids` is a slice of IDs, and `posts` is a `*db.Query`.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 db.Table("users").
-	Where("id", "in", ids)
+	WhereIn("id", ids)
```

</td>
<td><code>&quot;in&quot; isn't an operator: use one of =, &lt;&gt;, !=, &lt;, &lt;=, &gt;, &gt;=, like, not like (use WhereIn, which takes no operator)</code></td>
</tr>
<tr>
<td>

```diff
 db.Table("users").
-	Where("id", "==", 1)
+	Where("id", "=", 1)
```

</td>
<td><code>&quot;==&quot; isn't an operator: use one of =, &lt;&gt;, !=, &lt;, &lt;=, &gt;, &gt;=, like, not like</code></td>
</tr>
<tr>
<td>

```diff
 db.Table("users").
-	Where("name", "ILIKE", "a%")
+	WhereLike("name", "a%", false)
```

</td>
<td><code>&quot;ILIKE&quot; isn't an operator: use one of =, &lt;&gt;, !=, &lt;, &lt;=, &gt;, &gt;=, like, not like (use WhereLike, with false to ignore case)</code></td>
</tr>
<tr>
<td>

```diff
 db.Table("users").
-	Join("posts", "posts.user_id", "==",
+	Join("posts", "posts.user_id", "=",
 		"users.id")
```

</td>
<td><code>&quot;==&quot; isn't an operator: use one of =, &lt;&gt;, !=, &lt;, &lt;=, &gt;, &gt;=, like, not like</code></td>
</tr>
<tr>
<td>

```diff
 db.Table("users").
-	JoinSub(posts, "p", "p.user_id", "==",
+	JoinSub(posts, "p", "p.user_id", "=",
 		"users.id")
```

</td>
<td><code>&quot;==&quot; isn't an operator: use one of =, &lt;&gt;, !=, &lt;, &lt;=, &gt;, &gt;=, like, not like</code></td>
</tr>
<tr>
<td>

```diff
 model.Query[Post]().
-	Where("votes", "=>", 100)
+	Where("votes", ">=", 100)
```

</td>
<td><code>&quot;=&gt;&quot; isn't an operator: use one of =, &lt;&gt;, !=, &lt;, &lt;=, &gt;, &gt;=, like, not like</code></td>
</tr>
<tr>
<td>

```diff
 model.Query[User]().
-	WhereRelation("posts", "votes", "=>",
+	WhereRelation("posts", "votes", ">=",
 		100)
```

</td>
<td><code>&quot;=&gt;&quot; isn't an operator: use one of =, &lt;&gt;, !=, &lt;, &lt;=, &gt;, &gt;=, like, not like</code></td>
</tr>
</tbody>
</table>

The report is the framework's error, without its `db: ` prefix. It is at the operator. A `Where` with `in` and a list, or with `ilike` and a string, has a hint with the method that does the same.

> [!TIP]
> For a list, use `WhereIn` or `WhereNotIn`. To ignore case, use `WhereLike` or `WhereNotLike` with `false`. For a NULL, use `WhereNull` or `WhereNotNull`.

These methods take an operator:

| Builder | Methods |
| --- | --- |
| `db.Query` and `model.Builder` | `Where`, `OrWhere`, `WhereColumn`, `WhereSub`, `WhereDate`, `WhereTime`, `WhereYear`, `WhereMonth`, `WhereDay`, `WhereJSONLength`, `Having`, `OrHaving`, `Join`, `LeftJoin`, `RightJoin` |
| `db.Query` only | `JoinSub`, `LeftJoinSub` |
| `model.Builder` only | `WhereRelation`, `OrWhereRelation`, `WhereDoesntHaveRelation`, `OrWhereDoesntHaveRelation` |

`HasCount` and `HasCountWhere` take other operators. [`modelrelation`](models.md#modelrelation) checks those.

> [!NOTE]
> Each call of a chain is checked on its own, and a query returns only its first error. So when an earlier call of the chain fails too, the framework gives that mistake first, and this one once you fix it.

#### Values that can't be a list

`WhereIn` and `WhereNotIn` take a slice, an array, or a subquery, which is a `*db.Query`. `FindMany` hands its keys to `WhereIn`, and `db.In` takes a slice or an array. The analyzer reports a value of any other type.

`id` is an `int64`, `ids` is a slice of IDs, and `ctx` is a context.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 db.Table("users").
-	WhereIn("id", id)
+	WhereEq("id", id)
```

</td>
<td><code>WhereIn needs a slice or a subquery, but it was given int64</code></td>
</tr>
<tr>
<td>

```diff
 model.Query[Post]().
-	WhereNotIn("user_id", id)
+	WhereNe("user_id", id)
```

</td>
<td><code>WhereIn needs a slice or a subquery, but it was given int64 (WhereNotIn takes what WhereIn takes: for one value, use WhereNe)</code></td>
</tr>
<tr>
<td>

```diff
-model.FindMany[Post](ctx, id)
+model.Find[Post](ctx, id)
```

</td>
<td><code>WhereIn needs a slice or a subquery, but it was given int64 (FindMany gives its keys to WhereIn: for one key, use Find)</code></td>
</tr>
<tr>
<td>

```diff
 db.Table("users").
-	WhereIn("id", db.In(ids))
+	WhereIn("id", ids)
```

</td>
<td><code>WhereIn needs a slice or a subquery, but it was given db.Expr (remove db.In: WhereIn takes the list itself)</code></td>
</tr>
<tr>
<td>

```diff
 db.Table("posts").
 	WhereIn("user_id",
-		model.Query[User]())
+		model.Query[User]().Select("id"))
```

</td>
<td><code>WhereIn needs a slice or a subquery, but it was given *model.Builder[example.com/app/model/models.User] (end it with Select and one column, which makes a subquery)</code></td>
</tr>
<tr>
<td>

```diff
 db.Table("users").
-	WhereRaw("id in (?)", db.In(id))
+	WhereRaw("id = ?", id)
```

</td>
<td><code>In needs a slice, but it was given int64</code></td>
</tr>
</tbody>
</table>

The report is at the value, and the framework's words end with the value's type. They say `WhereIn` for `WhereNotIn` and `FindMany` too.

> [!TIP]
> For one value, use `WhereEq` or `WhereNe`. For a slice, give it to `WhereIn` without `db.In`, which is for raw SQL. For a model's query, choose its column with `Select`, which returns a `*db.Query`.

> [!NOTE]
> `db.In` keeps its error in the value it returns, and a query that binds the value returns the error. The analyzer reports the call without looking for that query. As with operators, a mistake in an earlier call of the chain comes first.

#### Values that can't be an embedding

`WhereVectorSimilarTo` and `OrderByVectorDistance` take a `string`, a `db.Vector` or a pointer to one, a `[]float32`, or what `db.Embed` returns. The analyzer reports a value of any other type, including one defined from these, such as `type Text string`.

`floats` is a `[]float64`.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
+embedding := make([]float32, len(floats))
+for i, f := range floats {
+	embedding[i] = float32(f)
+}
 db.Table("documents").
 	WhereVectorSimilarTo("embedding",
-		floats, 0.4)
+		embedding, 0.4)
```

</td>
<td><code>WhereVectorSimilarTo expects a string, db.Vector, or []float32, got []float64 (make a new []float32, and convert each number to float32)</code></td>
</tr>
<tr>
<td>

```diff
+embedding := make([]float32, len(floats))
+for i, f := range floats {
+	embedding[i] = float32(f)
+}
 db.Table("documents").
 	OrderByVectorDistance("embedding",
-		&floats)
+		embedding)
```

</td>
<td><code>OrderByVectorDistance expects a string, db.Vector, or []float32, got *[]float64 (make a new []float32, and convert each number to float32)</code></td>
</tr>
<tr>
<td>

```diff
 type Document struct {
 	ID        int64
 	Embedding db.Vector
 }

 model.Query[Document]().
-	OrderByVectorDistance("embedding", nil)
+	OrderByVectorDistance("embedding",
+		"wineries near Paris")
```

</td>
<td><code>OrderByVectorDistance expects a string, db.Vector, or []float32, got &lt;nil&gt;</code></td>
</tr>
</tbody>
</table>

The report is at the value, and the framework's words end with the value's type. Go can't convert a `[]float64` to a `[]float32` at once, so each number needs a conversion. For a text, the framework asks the connection's embedder. As with operators, a mistake in an earlier call of the chain comes first.

> [!NOTE]
> The analyzer doesn't check that the database has vectors, or that the connection has an embedder for a text.

#### Destinations that aren't the pointer a scan needs

A method that scans rows into a value needs the value's pointer. `GetInto`, `SelectInto`, and each destination of `SelectSets` need a pointer to a slice. The others need a pointer to anything. Without it, the framework panics.

`users` and `comments` are slices of models, `user` is a `User`, and `id` is an `int64`.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 db.Table("users").
-	GetInto(ctx, users)
+	GetInto(ctx, &users)
```

</td>
<td><code>scanning rows needs a pointer to a slice, but it was given []models.User</code></td>
</tr>
<tr>
<td>

```diff
 db.Table("users").
-	GetInto(ctx, &user)
+	FirstInto(ctx, &user)
```

</td>
<td><code>scanning rows needs a pointer to a slice, but it was given *models.User (for one row, use FirstInto)</code></td>
</tr>
<tr>
<td>

```diff
-db.SelectInto(ctx, users,
+db.SelectInto(ctx, &users,
 	"select * from users")
```

</td>
<td><code>scanning rows needs a pointer to a slice, but it was given []models.User</code></td>
</tr>
<tr>
<td>

```diff
 db.SelectSets(ctx,
-	[]any{&users, comments},
+	[]any{&users, &comments},
 	"call summary(?)", id)
```

</td>
<td><code>scanning rows needs a pointer to a slice, but it was given []models.Comment</code></td>
</tr>
<tr>
<td>

```diff
 db.Table("users").
 	WhereEq("id", id).
-	SoleInto(ctx, user)
+	SoleInto(ctx, &user)
```

</td>
<td><code>Sole needs a pointer, but it was given models.User</code></td>
</tr>
<tr>
<td>

```diff
 db.Table("users").
-	FirstInto(ctx, user)
+	FirstInto(ctx, &user)
```

</td>
<td><code>reflect: call of reflect.Value.Elem on struct Value (FirstInto needs a pointer as its destination)</code></td>
</tr>
<tr>
<td>

```diff
 db.Table("users").
 	WhereEq("id", id).
-	DeleteReturningInto(ctx, users)
+	DeleteReturningInto(ctx, &users)
```

</td>
<td><code>reflect: call of reflect.Value.Elem on slice Value (DeleteReturningInto needs a pointer as its destination)</code></td>
</tr>
</tbody>
</table>

The report is at the destination. It is the framework's panic without its `db: ` prefix, or, for the methods that don't check their destination, that of Go's `reflect` package. Its words name nothing of the call, so the hint does.

| Functions and methods | They need | They panic |
| --- | --- | --- |
| `GetInto`, `SelectInto`, `SelectSets` | A pointer to a slice | After the query |
| `FirstInto`, `FindInto`, `SelectOneInto` | A pointer | After the query |
| `InsertReturningInto`, `UpdateReturningInto`, `DeleteReturningInto` | A pointer, to a slice for every row | After the write |
| `SoleInto` | A pointer | Before the query |

`SelectInto`, `SelectOneInto`, and `SelectSets` are checked as functions of `db` and as methods of `*db.DB`.

> [!TIP]
> Give the address of the variable that you want to fill, as in `GetInto(ctx, &users)`. In a loop or a function that gets a copy, that is the original, not the copy. Or use the method that returns the rows, as in `Get[User](ctx)`.

> [!NOTE]
> Where the panic comes after the query, it needs a query that succeeds. It doesn't need a row. When the query fails, as a returning clause does on MySQL, the method returns the query's error, and the framework panics once you fix that. `SelectSets` reaches a later destination only when the query returns that many result sets.

#### Updates and deletes that the query can't take

An update or delete can't have joins, groups, a `Having`, an order, a limit, or an offset. With one, the method that writes returns an error, and nothing changes in the database. A query that `db.TableSub` starts can't write at all.

`posts` is a `*db.Query`, and `id` is an `int64`.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 db.Table("jobs").
-	OrderBy("id").
-	Limit(10).
+	WhereIn("id", db.Table("jobs").
+		Select("id").
+		OrderBy("id").
+		Limit(10)).
 	Delete(ctx)
```

</td>
<td><code>an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn(&quot;id&quot;, subquery)</code></td>
</tr>
<tr>
<td>

```diff
 db.Table("posts").
-	Join("users",
-		"users.id", "=", "posts.user_id").
-	WhereEq("users.active", false).
+	WhereIn("user_id", db.Table("users").
+		Select("id").
+		WhereEq("active", false)).
 	Update(ctx, db.Values{"hidden": true})
```

</td>
<td><code>an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn(&quot;id&quot;, subquery)</code></td>
</tr>
<tr>
<td>

```diff
 db.Table("posts").
-	Latest().
 	WhereEq("user_id", id).
 	Increment(ctx, "votes", 1)
```

</td>
<td><code>an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn(&quot;id&quot;, subquery)</code></td>
</tr>
<tr>
<td>

```diff
-db.TableSub(posts, "p").
+db.Table("posts").
+	WhereIn("id", posts.Reselect("id")).
 	WhereEq("user_id", id).
 	Delete(ctx)
```

</td>
<td><code>the query reads the subquery p, so it can't insert, update, or delete rows (write to a table with db.Table, and filter it by a subquery)</code></td>
</tr>
</tbody>
</table>

The report is at the method that writes. It is the framework's error without its `db: ` prefix.

| | Methods |
| --- | --- |
| Checked | `Update`, `UpdateReturning`, `UpdateReturningInto`, `Increment`, `Decrement`, `Delete`, `DeleteReturning`, `DeleteReturningInto` |
| Add a clause | The joins, `GroupBy`, `Having`, `OrHaving`, `HavingRaw`, each `OrderBy…`, `WhereVectorSimilarTo`, `Latest`, `Oldest`, `InRandomOrder`, `InOrderOf`, `Limit`, `ForPage`, and `Offset` of a positive number |
| Take one away | `Reorder` the orders, `WithoutLimit` the limit, and `Offset(0)` the offset |

> [!TIP]
> Without a limit, an order changes nothing, so take it away. Else choose the rows in a subquery. MySQL and MariaDB refuse some subqueries of this kind, such as one with a limit, and MySQL one that reads the table that the query writes to. There, read the IDs first, with `Pluck`, and give them to `WhereIn`.

#### Rows that `db.Rows` can't write

`db.Rows` writes a slice of structs or of `db.Values` as the rows of an insert. The query returns an error, and runs no SQL, when a struct has no field for a column, when the items are of another type, or when no column is named. A field's column is its `db` tag, or its name in snake case.

`users` is a slice of `User`, and `user` is one.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 db.Exec(ctx,
 	"insert into users (name, email) values ?",
-	db.Rows(users, "name", "emial"))
+	db.Rows(users, "name", "email"))
```

</td>
<td><code>Rows was given models.User, which has no field for the column emial (did you mean &quot;email&quot;?)</code></td>
</tr>
<tr>
<td>

```diff
-tags := []string{"go", "sql"}
+tags := []db.Values{{"name": "go"}, {"name": "sql"}}
 db.Exec(ctx,
 	"insert into tags (name) values ?",
 	db.Rows(tags, "name"))
```

</td>
<td><code>Rows needs rows that are structs or db.Values, but it was given string</code></td>
</tr>
<tr>
<td>

```diff
 db.Exec(ctx,
 	"insert into users (name, email) values ?",
-	db.Rows(user, "name", "email"))
+	db.Rows([]User{user}, "name", "email"))
```

</td>
<td><code>Rows needs a slice, but it was given models.User</code></td>
</tr>
<tr>
<td>

```diff
 db.Exec(ctx,
 	"insert into users (name, email) values ?",
-	db.Rows(users))
+	db.Rows(users, "name", "email"))
```

</td>
<td><code>Rows needs at least one row and one column</code></td>
</tr>
</tbody>
</table>

The report is the framework's error, without its `db: ` prefix, and with the near name added. It is at the first name that has no field, or at the rows.

> [!NOTE]
> A slice without rows, and a nil one among pointers, fail too, in words of their own. The framework gives those first.

#### A slice bound to `in (?)`

In raw SQL, each `?` binds one value. `db.In` is what writes a slice as a list, with one `?` for each item. Without it, the query gets the whole slice as one value. `db.In` refuses an empty slice, so check for one first when the slice can be empty.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 db.Select[User](ctx,
 	"select * from users where id in (?)",
-	ids)
+	db.In(ids))
```

</td>
<td><code>in (?) doesn't get the items of ids, since db binds a []int64 as one value: write db.In(ids) instead of ids</code></td>
</tr>
<tr>
<td>

```diff
 db.Table("users").
-	WhereRaw("id in (?)", ids)
+	WhereRaw("id in (?)", db.In(ids))
```

</td>
<td><code>in (?) doesn't get the items of ids, since db binds a []int64 as one value: write db.In(ids) instead of ids</code></td>
</tr>
</tbody>
</table>

The report is in the analyzer's own words, at the slice, since what happens next depends on the database:

| Database | What a slice for `in (?)` does |
| --- | --- |
| SQLite, MySQL, MariaDB | The driver refuses it, and the query returns an error |
| PostgreSQL, a nil slice | It binds as NULL, and the query finds nothing |
| PostgreSQL, any other | The driver or the database refuses it, or the query finds nothing. For a column that holds an array or JSON, the query compares the column with the whole slice |

> [!NOTE]
> To compare an array column of PostgreSQL with a slice on purpose, write `tags = ?`. `tags in (?)` does the same there, and is reported.

These take raw SQL: `db.Select`, `SelectOne`, `SelectInto`, `SelectOneInto`, `SelectSets`, `Exec`, `Cursor`, and `Raw`, the methods of `*db.DB` with those names, and the builders' `WhereRaw`, `OrWhereRaw`, `HavingRaw`, `OrderByRaw`, and `SelectRaw`.

#### More values than placeholders

SQLite's driver doesn't count the values. It drops those that no `?` takes, or gives them to a later `?` of the query, without an error. So the mistake passes on SQLite, and MySQL and PostgreSQL refuse the query.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 db.Select[User](ctx,
 	"select * from users where name = ?",
-	name, id)
+	name)
```

</td>
<td><code>SQLite drops id, or gives it to a later ? of the query, and other databases refuse the query, since this SQL has 1 ? outside quotes for 2 values: remove id, or write a ? for it</code></td>
</tr>
<tr>
<td>

```diff
 db.Table("users").
-	WhereRaw("name like '%?%'", name)
+	WhereRaw("name like ?", "%"+name+"%")
```

</td>
<td><code>SQLite drops name, or gives it to a later ? of the query, and other databases refuse the query, since this SQL has 0 ? outside quotes for 1 values: remove name, or write a ? for it</code></td>
</tr>
</tbody>
</table>

The same functions and methods take raw SQL as for [a slice for `in (?)`](#a-slice-bound-to-in-). The report is at the first value that no `?` takes, and it is in the analyzer's own words.

#### Queries in the loop of a cursor

A transaction has one connection, and a cursor holds it until its loop ends. Another query with the same context fails in the loop, on every database. It fails only once the cursor finds a row. So a migration like the second one passes on an empty database, and fails on the one in production.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 db.Transaction(ctx, func(ctx context.Context) error {
-	for user, err := range db.Cursor[User](ctx,
-		"select * from users") {
-		if err != nil {
-			return err
-		}
+	users, err := db.Select[User](ctx,
+		"select * from users")
+	if err != nil {
+		return err
+	}
+	for _, user := range users {
 		user.Name = "none"
 		if err := model.Save(ctx, &user); err != nil {
 			return err
 		}
 	}
 	return nil
 })
```

</td>
<td><code>a cursor holds the transaction's connection until its loop ends: read the rows with Select or Get first when the loop needs to run queries</code></td>
</tr>
<tr>
<td>

```diff
 func fillTitles(ctx context.Context) error {
-	for post, err := range model.Query[Post]().Cursor(ctx) {
+	for post, err := range model.Query[Post]().
+		LazyByID(ctx, 100) {
 		if err != nil {
 			return err
 		}
 		if err := retitle(ctx, post); err != nil {
 			return err
 		}
 	}
 	return nil
 }

 var All = []db.Migration{
 	{
 		Name: "2026_11_11_080000_fill_titles",
 		Run:  fillTitles,
 	},
 }
```

</td>
<td><code>a cursor holds the transaction's connection until its loop ends: read the rows with Select or Get first when the loop needs to run queries</code>. A migration runs in a transaction, unless it has <code>NoTransaction</code>. <code>retitle</code> updates the post with the context that it is given</td>
</tr>
</tbody>
</table>

The report is the framework's error, without its `db: ` prefix. It is at the query in the loop.

| | What is read |
| --- | --- |
| Transactions | The function given to `db.Transaction`, `TransactionValue`, `TransactionWithAttempts`, or `TransactionValueWithAttempts`, the `Run` of a `laravel.Seeder`, since `db:seed` runs the seeders in one transaction, and the `Run` of a `db.Migration` |
| Cursors | A `for` loop over `db.Cursor`, or over the `Cursor` of a query from `db.Table` or `model.Query` |
| Queries | The functions of `db` and `model`, and those of your own that give them their context, in any package |

> [!TIP]
> Read the rows first, with `db.Select` or `Get`. For many rows, use `LazyByID` or `ChunkByID`, which read a page at a time and hold nothing between two pages.

#### An `or` beside the key of a relationship

`model.Related` adds the key of the relationship as a plain condition. A condition that `OrWhereEq` or another `Or` method adds is beside it, so the query is "this user's posts with more than 100 votes, or any post called Hello". `Update` and `Delete` change those rows too. In Laravel for PHP, `$user->posts()->where(...)->orWhere(...)` does the same.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 model.Related[Post](&user).
-	WhereGt("votes", 100).
-	OrWhereEq("title", "Hello").
+	WhereGroup(func(q *model.Builder[Post]) *model.Builder[Post] {
+		return q.WhereGt("votes", 100).
+			OrWhereEq("title", "Hello")
+	}).
 	Get(ctx)
```

</td>
<td><code>OrWhereEq can match rows of other parents, since it joins with or beside the key that model.Related adds: put only the alternatives, with every Or method, in a WhereGroup, and leave the conditions that every row must meet outside it</code></td>
</tr>
<tr>
<td>

```diff
 model.Related[Post](&user).
-	WhereLike("title", "%go%", false).
-	OrWhereLike("options", "%go%", false).
+	WhereGroup(func(q *model.Builder[Post]) *model.Builder[Post] {
+		return q.WhereLike("title", "%go%", false).
+			OrWhereLike("options", "%go%", false)
+	}).
 	Get(ctx)
```

</td>
<td><code>OrWhereLike can match rows of other parents, since it joins with or beside the key that model.Related adds: put only the alternatives, with every Or method, in a WhereGroup, and leave the conditions that every row must meet outside it</code></td>
</tr>
<tr>
<td>

```diff
 model.Related[Post](&user).
 	WhereGt("votes", 100).
-	WhereEq("title", "Hello").
-	OrWhereEq("options", "Hello").
+	WhereGroup(func(q *model.Builder[Post]) *model.Builder[Post] {
+		return q.WhereEq("title", "Hello").
+			OrWhereEq("options", "Hello")
+	}).
 	Get(ctx)
```

</td>
<td><code>OrWhereEq can match rows of other parents, since it joins with or beside the key that model.Related adds: put only the alternatives, with every Or method, in a WhereGroup, and leave the conditions that every row must meet outside it</code></td>
</tr>
</tbody>
</table>

> [!WARNING]
> Put only the alternatives in the group. In the last example, `WhereGt("votes", 100)` is a filter that each post must pass, so it stays outside. With the filter in the group, the query gives the user's posts called Hello with few votes too, and the analyzer says nothing. The same goes for a filter by a tenant, or for published posts.

A query that is meant to reach the rows of other parents starts at `model.Query`, and names the key itself, as in `model.Query[Post]().WhereEq("user_id", user.ID).OrWhereEq("title", "Hello")`.

#### Loops that drop a query's error

`Chunk`, `ChunkByID`, `LazyByID`, `Cursor`, and their like give a value and an error. When a query fails, they give the error once, and end. A loop with one variable, or with `_` for the second, runs its body once more, and then ends as if it were done. Nothing fails. The value is then the zero value, which is no row. When a relationship of `With` fails to load, `Chunk`, `ChunkByID`, and `ChunkByIDDesc` give the real page, whose models lack that relationship.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-for user := range db.Cursor[User](ctx, "select * from users") {
+for user, err := range db.Cursor[User](ctx, "select * from users") {
+	if err != nil {
+		return
+	}
 	println(user.Name)
 }
```

</td>
<td><code>a query that fails runs this loop's body once more and then ends the loop as if it were done, since the loop drops the error that Cursor gives: take the error as the second variable, and return it</code></td>
</tr>
<tr>
<td>

```diff
-for range db.Table("users").OrderBy("id").Chunk[User](ctx, 100) {
+for _, err := range db.Table("users").OrderBy("id").Chunk[User](ctx, 100) {
+	if err != nil {
+		return
+	}
 	println("a page")
 }
```

</td>
<td><code>a query that fails runs this loop's body once more and then ends the loop as if it were done, since the loop drops the error that Chunk gives: take the error as the second variable, and return it</code></td>
</tr>
</tbody>
</table>

The check reads a loop over the call itself. An iterator that a variable holds, and one that a function of your own returns, have no report.

#### A `Chunk` whose loop changes what the query matches

`Chunk` reads each page with an offset. When the loop takes the rows that it read out of what the query matches, as by deleting them, the next page skips as many rows as were taken out. Nothing fails, and a table with fewer rows than a page passes. `ChunkByID` pages past the last ID instead.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-for posts, err := range model.Query[Post]().WhereEq("title", "draft").Chunk(ctx, 100) {
+for posts, err := range model.Query[Post]().WhereEq("title", "draft").ChunkByID(ctx, 100) {
 	if err != nil {
 		return
 	}
 	for i := range posts {
 		if err := model.Update(ctx, &posts[i], db.Values{"title": "published"}); err != nil {
 			return
 		}
 	}
 }
```

</td>
<td><code>the next page of Chunk skips rows, since this write takes a row out of what the query matches, and Chunk pages with an offset: range over ChunkByID instead</code></td>
</tr>
<tr>
<td>

```diff
-for posts, err := range model.Query[Post]().Chunk(ctx, 100) {
+for posts, err := range model.Query[Post]().ChunkByID(ctx, 100) {
 	if err != nil {
 		return
 	}
 	for i := range posts {
 		if err := model.Delete(ctx, &posts[i]); err != nil {
 			return
 		}
 	}
 }
```

</td>
<td><code>the next page of Chunk skips rows, since this write takes a row out of what the query matches, and Chunk pages with an offset: range over ChunkByID instead</code></td>
</tr>
</tbody>
</table>

A write has this report when it is certain to take its row out: a `Delete` of a row of the page, or an update that gives a column that a `WhereEq`, a `Where` with `=`, a `WhereNull`, or a `WhereNotNull` of the query tests a value that the condition refuses. `ChunkByID` orders the rows by their ID, so the report names it only for a query that has no other order.

A variable that is only a row of the page, as `p := &posts[i]` makes one, is read as that row.

The write must have the same context as `Chunk`: one variable, which the loop doesn't change. With `db.Connection(ctx, "archive")` for one of them, the rows may be in another database, and with the context of a transaction in the loop, the write may be rolled back.

There is no report when:

- the loop may stop early, with `break` or a `return` that isn't for an error
- a loop around it may read the rows again
- the query or the page isn't written in the function, or the query has a `Select`
- the values aren't constants
- the loop first sets a field of the row, calls a method of it with a pointer receiver, or gives its address or the page to a function. `model.Update` writes nothing when the row holds the new values already, and a function other than those of `model` may make the row another one
- a later write in the loop may put the row back. After a delete, that is one that may create a row of the same table, or a call of a function of another package or of an interface, which may do so. A function of the standard library that reaches no database, such as `os.Remove`, doesn't. After an update, so may a later call that isn't certain to leave the row alone:

| Later call | Is there still a report on the update? |
| --- | --- |
| A log, `append`, a query that only reads, a write of another model or another column | Yes |
| A function or a method of the same package | Yes, when its body, and those of the functions of the package that it calls, do only such things |
| `db.Exec` and other raw SQL, `queue.Dispatch`, `mail.Send`, and the like | No |
| A function of another package | No, unless it returns a value and no error, and is given nothing that may hold a context or a connection |
| A method of an interface, or a function in a variable | No |

### dbmigrate

| What it checks | Where | What a mistake does |
| --- | --- | --- |
| The default of a column, as in `table.Integer("seats").Default(180)` | The blueprint of `schema.Create` and `schema.Alter`, and of `db`'s `SchemaBuilder` | `Create` or `Alter` returns an error, and runs no SQL, so the migration fails |
| A call that the blueprint refuses on every database, such as `table.Enum("status")` | The same | The same |
| An entry of a migration list, as in `var All = []db.Migration{{Name: "…"}}` | A package's variable `All` | `migrate` and `migrate:status` return an error, and no migration runs |
| A column's place in a new table, as in `table.String("slug").After("id")` | The blueprint of `schema.Create` | MySQL and MariaDB refuse the table. On SQLite and PostgreSQL, the place does nothing |
| An index built with `Online` | A migration that runs in a transaction | PostgreSQL refuses the index. On the other databases, `Online` does nothing |
| A seeder with the name of an earlier one | A list of `laravel.Seeder` | It never runs, with no message |
| A migration file that isn't in `All` | `database/migrations` | `migrate` skips it, with no message. Only `migrate:status` warns of it |

#### Column defaults

`Default` takes a string, a bool, an integer, a float, nil, or a `db.Raw`. The analyzer reports a value of any other type, including one defined from these, such as `time.Duration` or `type Status string`. It also reports a `db.Raw` with arguments, since a default can't bind them.

`table` is a `*schema.Blueprint`, and `score` is a `Score`, which is defined as `type Score int`.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 table.Integer("score").
-	Default(score)
+	Default(int(score))
```

</td>
<td><code>the default of `score` is a models.Score: use a string, a number, a bool, or db.Raw</code></td>
</tr>
<tr>
<td>

```diff
 table.BigInteger("timeout").
-	Default(30 * time.Second)
+	Default(int64(30 * time.Second))
```

</td>
<td><code>the default of `timeout` is a time.Duration: use a string, a number, a bool, or db.Raw</code></td>
</tr>
<tr>
<td>

```diff
 table.JSON("tags").
-	Default([]string{})
+	Default("[]")
```

</td>
<td><code>the default of `tags` is a []string: use a string, a number, a bool, or db.Raw</code></td>
</tr>
<tr>
<td>

```diff
 table.Integer("seats").
-	Default(db.Raw("(? * 2)", 90))
+	Default(db.Raw("(90 * 2)"))
```

</td>
<td><code>the default of `seats` can't have ? placeholders: write its values into the SQL</code></td>
</tr>
</tbody>
</table>

The report is at the value. It is the framework's error without its `db: ` prefix, and it is the same on every database.

> [!TIP]
> Convert a value of your own type, as in `Default(string(StatusDraft))` or `Default(int(score))`. For JSON, write the text, as in `Default("[]")`. For an expression, write its values into the SQL, as in `db.Raw("(90 * 2)")`.

> [!NOTE]
> Each default is checked on its own, and `Create` or `Alter` returns only its blueprint's first error. So a mistake in an earlier call, such as an `Enum` without values, comes first, and this one once you fix it.

#### Calls that a blueprint refuses

Some calls of a blueprint can't work on any database. The blueprint keeps the error, and `Create` or `Alter` returns it.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-table.Enum("status")
+table.Enum("status", "draft", "published")
```

</td>
<td><code>the enum column `status` needs at least one value</code></td>
</tr>
<tr>
<td>

```diff
-table.String("token").Fixed()
+table.Char("token").Length(64)
```

</td>
<td><code>Fixed is for Binary columns, but `token` isn't one (for text of a fixed length, use Char without Fixed)</code></td>
</tr>
<tr>
<td>

```diff
-schema.Create(ctx, "posts",
+schema.Alter(ctx, "posts",
 	func(table *schema.Blueprint) {
 		table.String("title").Change()
 	})
```

</td>
<td><code>the column `title` can't change in Create, which makes a new table: use Alter</code></td>
</tr>
<tr>
<td>

```diff
 schema.Create(ctx, "posts",
 	func(table *schema.Blueprint) {
 		table.ID()
 		table.String("title")
-		table.Index()
+		table.Index("title")
 	})
```

</td>
<td><code>an index on `posts` needs at least one column</code></td>
</tr>
<tr>
<td>

```diff
 schema.Alter(ctx, "posts",
 	func(table *schema.Blueprint) {
 		table.Foreign("user_id").
+			References("users").
 			CascadeOnDelete()
 	})
```

</td>
<td><code>the foreign key `posts_user_id_foreign` references no table: call References or Constrained</code></td>
</tr>
</tbody>
</table>

`Unique` and `Primary` need a column too. The report is at the method. It is the framework's error without its `db: ` prefix, and it is the same on every database.

An `Enum` and a `Fixed` are checked wherever the blueprint comes from. The other three need to know the table, or whether it is new. So they are checked only in a function written in the call of `Create` or `Alter`, and in one that `After` is given there.

> [!TIP]
> Point a foreign key at its table with `References`, as in `table.Foreign("user_id").References("users")`, or add it with its column, as in `table.ForeignID("user_id").Constrained()`.

> [!NOTE]
> Each call is checked on its own, and `Create` or `Alter` returns only its blueprint's first error. A foreign key without a table is found last.

#### A column's place in a new table

`After` and `First` place a column that `schema.Alter` adds, on MySQL and MariaDB. The framework writes the place into the `create table` of `schema.Create` too, where MySQL and MariaDB have no such words, and refuse the statement. SQLite and PostgreSQL get no place, so a test on SQLite passes.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 schema.Create(ctx, "posts",
 	func(table *schema.Blueprint) {
 		table.ID()
+		table.String("slug")
 		table.String("title")
-		table.String("slug").After("id")
 	})
```

</td>
<td><code>After makes Create fail on MySQL and MariaDB, since a new table has its columns in the order of their calls: remove After, and add the column where it belongs among the others</code></td>
</tr>
<tr>
<td>

```diff
 schema.Create(ctx, "users",
 	func(table *schema.Blueprint) {
 		table.ID()
-		table.After("id",
-			func(table *schema.Blueprint) {
-				table.String("name")
-			})
+		table.String("name")
 		table.String("email")
 	})
```

</td>
<td><code>After makes Create fail on MySQL and MariaDB, since a new table has its columns in the order of their calls: move the columns out of After, to where they belong among the others</code></td>
</tr>
</tbody>
</table>

The report is at the method, and in our words. MySQL's own error is of a syntax near ``after `id` ``. The analyzer doesn't know your database, so an application that never runs on MySQL or MariaDB gets the report too. There, `After` and `First` do nothing in any table, and you can remove them.

#### An index built online in a transaction

`Online` builds an index on PostgreSQL without blocking writes, which PostgreSQL refuses to do in a transaction. `migrate` runs each migration in one, unless its entry has `NoTransaction`. The other databases ignore `Online`, so a test on SQLite passes.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 var All = []db.Migration{
 	{
 		Name: "2026_11_10_160000_index_posts_slug",
 		Run:  indexPostsSlug,
+
+		NoTransaction: true,
 	},
 }
 
 func indexPostsSlug(ctx context.Context) error {
 	return schema.Alter(ctx, "posts",
 		func(table *schema.Blueprint) {
 			table.Index("slug").Online()
 		})
 }
```

</td>
<td><code>Online makes this migration fail on PostgreSQL, since PostgreSQL can't build an index online in a transaction: add NoTransaction: true to the db.Migration that runs indexPostsSlug</code></td>
</tr>
<tr>
<td>

```diff
 var All = []db.Migration{
 	{
 		Name: "2026_11_10_170000_create_tags_table",
 		Run:  createTags,
 	},
 }
 
 func createTags(ctx context.Context) error {
 	return schema.Create(ctx, "tags",
 		func(table *schema.Blueprint) {
 			table.ID()
 			table.String("name")
-			table.Index("name").Online()
+			table.Index("name")
 		})
 }
```

</td>
<td><code>Online makes this migration fail on PostgreSQL, since PostgreSQL can't build an index online in a transaction: remove Online, which the index of a new table doesn't need</code></td>
</tr>
</tbody>
</table>

The report is at `Online`, and in our words. When the migration does more than to build this index, the report says to move the index to a migration of its own, since the rest of it would lose its transaction. So it does for several indexes: when the second build fails, the first index stays, and the migration can't run again.

The analyzer doesn't know your database. An application that never runs on PostgreSQL gets the report too, and `Online` does nothing there: remove it instead.

> [!WARNING]
> Move an index only out of a migration that hasn't run yet. Where the old migration has run, as on MySQL or SQLite, the index is there already, and the new migration fails since it builds it a second time.

> [!WARNING]
> A migration without a transaction that fails halfway starts from the top the next time. A failed build leaves an invalid index behind, so drop it before you run `migrate` again. `drop index concurrently if exists posts_slug_index` does that. Run it by hand, not in the migration, since only PostgreSQL has this statement.

#### Seeders with one name

`db:seed` runs each name once, and `laravel.CallSeeder` finds the first seeder of a name. So a seeder with the name of an earlier one never runs, and nothing says so.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 var All = []laravel.Seeder{
 	{Name: "users", Run: seedUsers},
-	{Name: "users", Run: seedTeams},
+	{Name: "teams", Run: seedTeams},
 }
```

</td>
<td><code>this seeder never runs, since an earlier one in the list has the name `users` too: give it a name of its own</code></td>
</tr>
</tbody>
</table>

The report is at the later seeder, and in our words. When both run the same function, it says to remove the later one. The list is the value of a package's variable, the `Seeders` of a `laravel.Options`, or what a package gives one call of its `laravel.Registrar`, as in `app.Seeders(users, teams)`, where each is written out.

#### The list of migrations

A package lists its migrations in `var All = []db.Migration{…}`. The framework refuses the whole list when an entry has no name or no `Run` function, or when two entries have one name.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 var All = []db.Migration{
 	{
+		Name: "2026_11_10_120000_create_posts_table",
 		Run:  createPostsTable,
 	},
 }
```

</td>
<td><code>a migration has no name</code></td>
</tr>
<tr>
<td>

```diff
 var All = []db.Migration{
 	{
 		Name: "2026_11_10_120000_create_posts_table",
+		Run:  createPostsTable,
 	},
 }
```

</td>
<td><code>the migration `2026_11_10_120000_create_posts_table` has no Run function</code></td>
</tr>
<tr>
<td>

```diff
 var All = []db.Migration{
 	{
 		Name: "2026_11_10_120000_create_posts_table",
 		Run:  createPostsTable,
 	},
 	{
-		Name: "2026_11_10_120000_create_posts_table",
+		Name: "2026_11_10_130000_create_tags_table",
 		Run:  createTagsTable,
 	},
 }
```

</td>
<td><code>two migrations are named `2026_11_10_120000_create_posts_table`</code></td>
</tr>
</tbody>
</table>

The report is at the entry, and for a name that is taken, at the later one. It is the framework's error without its `db: ` prefix. The framework gives only the first error of the list, and the next one once you fix it.

#### Migration files that aren't in `All`

Go can't find the functions of a directory while a program runs, so `migrate` runs only what `All` lists. A file that you add by hand, or that a merge drops from the list, is skipped. The analyzer reports such a file at its `package` clause, in the words of `migrate:status`:

```text
The migration in `database/migrations/2026_11_11_080000_create_tags_table.go` isn't in `All`, so `migrate` doesn't run it. (to run it, add {Name: "2026_11_11_080000_create_tags_table", Run: createTagsTable} to All)
```

The file is right, and the change is in the one that has `All`, which is most often `database/migrations/migrations.go`:

```diff
 var All = []db.Migration{
 	{
 		Name: "2026_11_10_120000_create_posts_table",
 		Run:  createPostsTable,
 	},
+	{
+		Name: "2026_11_11_080000_create_tags_table",
+		Run:  createTagsTable,
+	},
 }
```

`migrate` sorts the entries by name, so the place in the list doesn't matter. A file with more than one function that an entry could run has no hint.

It reports a file only when all of these are true:

- The file is in a directory `database/migrations`, and its name is a migration's, such as `2026_11_11_080000_create_tags_table.go`.
- No entry of `All` has the file's name.
- The file declares a function that an entry could run, a `func(context.Context) error`.
- Nothing in the file is exported, methods included, and the rest of the package uses nothing in it. Tests don't count.

### dbtransaction

`db.Transaction` gives its callback a context that carries the transaction. A query with another context, such as the request of the handler, runs outside it. The framework says nothing: the write stays when the transaction rolls back, and it may wait for a lock that the transaction holds.

This analyzer is [txbypass](https://github.com/mpyw/txbypass), which laravel-go-lint runs under this name. Its reports are in txbypass's words, and end with the name of its rule.

`r` is a `*web.Request`, `user` is a `User`, and `conn` is a `*db.DB`.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 db.Transaction(r, func(ctx context.Context) error {
-	return model.Create(r, &user)
+	return model.Create(ctx, &user)
 })
```

</td>
<td><code>r bypasses the transaction opened with db.Transaction; use ctx instead [outer-context]</code></td>
</tr>
<tr>
<td>

```diff
-db.Transaction(r, func(context.Context) error {
-	return model.Create(r, &user)
+db.Transaction(r, func(ctx context.Context) error {
+	return model.Create(ctx, &user)
 })
```

</td>
<td><code>r bypasses the transaction opened with db.Transaction; name the callback's context parameter and use it instead [outer-context]</code></td>
</tr>
<tr>
<td>

```diff
 db.Transaction(r, func(outer context.Context) error {
 	return db.Transaction(outer,
 		func(ctx context.Context) error {
-			return model.Create(outer, &user)
+			return model.Create(ctx, &user)
 		})
 })
```

</td>
<td><code>outer bypasses the transaction opened with db.Transaction; use ctx instead [outer-context]</code>. A nested transaction holds the connection until it ends, so the framework refuses this query with <code>db.ErrSavepointOpen</code></td>
</tr>
<tr>
<td>

```diff
 tx, err := conn.Begin(ctx)
 if err != nil {
 	return
 }
 defer tx.Rollback(ctx)
-conn.Exec(ctx, "delete from users")
+tx.Exec(ctx, "delete from users")
 tx.Commit(ctx)
```

</td>
<td><code>conn bypasses the transaction opened with Begin; use tx instead [outer-handle]</code></td>
</tr>
</tbody>
</table>

It reads the callbacks of `db.Transaction`, `db.TransactionValue`, and the two `WithAttempts` functions, and what comes between the `Begin` of a `*db.DB` and its `Commit` or `Rollback`. A report is on any use of the outer context as a context, also one that runs no query, such as a log line: the callback's context has the same values, so the fix is the same.

> [!TIP]
> Name the callback's context as the outer one, as in `db.Transaction(ctx, func(ctx context.Context) error {…})`. Then the outer one can't be reached.

> [!NOTE]
> txbypass reads other libraries too, such as `database/sql` and pgx, which an application may use beside the framework. Its [README](https://github.com/mpyw/txbypass#supported-libraries) lists them. If you run txbypass on its own as well, turn this one off with `laravelgolint -dbtransaction=false ./...`, or each report comes twice. The settings of txbypass, such as `-invokes`, don't reach this analyzer.

### dbnotfound

#### A comparison with `sql.ErrNoRows`

A query of `go.laravel.com/db` or `go.laravel.com/model` that finds no row returns a `*db.NotFoundError`. It matches `sql.ErrNoRows` for `errors.Is`, and isn't equal to it. So `err == sql.ErrNoRows` is never true for a missing row, and `err != sql.ErrNoRows` always is. The code that was meant for a missing row doesn't run. The report is in our words. `db.IsNotFound(err)` is right too.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func nameOf(ctx context.Context, id int64) (string, error) {
 	user, err := model.Find[User](ctx, id)
-	if err == sql.ErrNoRows {
+	if errors.Is(err, sql.ErrNoRows) {
 		return "guest", nil
 	}

 	return user.Name, err
 }
```

</td>
<td><code>this never matches a missing row, since model.Find returns a *db.NotFoundError, not sql.ErrNoRows itself: use errors.Is(err, sql.ErrNoRows)</code></td>
</tr>
</tbody>
</table>

## When it stays silent

### Silent cases of `dbquery`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
db.Table("users").
	Where("id", op, 1)
```

</td>
<td>The operator isn't a constant.</td>
</tr>
<tr>
<td>

```go
where := db.Table("users").Where
where("id", "in", ids)
```

</td>
<td>The call is through a variable, which may hold any function.</td>
</tr>
<tr>
<td>

```go
model.Query[Post]().
	Where(column, "in", ids)
```

</td>
<td>The column isn't a constant. A model's builder checks the column first, and panics on a wrong one. On <code>db.Table</code>, the operator comes first, so the call is reported.</td>
</tr>
<tr>
<td>

```go
func Find[T any]() *model.Builder[T] {
	return model.Query[T]().
		Where("id", "in", ids)
}
```

</td>
<td><code>T</code> is a type parameter, so its columns depend on the caller.</td>
</tr>
<tr>
<td>

```go
var value any = id
db.Table("users").
	WhereIn("id", value)
```

</td>
<td>The value's type is an interface, which may hold a slice.</td>
</tr>
<tr>
<td>

```go
var value any = floats
db.Table("documents").
	OrderByVectorDistance("embedding", value)
```

</td>
<td>The value's type is an interface, which may hold a <code>db.Vector</code>.</td>
</tr>
<tr>
<td>

```go
func Find[T any](value T) *db.Query {
	return db.Table("users").
		WhereIn("id", value)
}
```

</td>
<td><code>T</code> may be a slice.</td>
</tr>
<tr>
<td>

```go
var dst any = users
db.Table("users").
	GetInto(ctx, dst)
```

</td>
<td>The destination's type is an interface, which may hold a pointer.</td>
</tr>
<tr>
<td>

```go
var dst *[]User
db.Table("users").
	GetInto(ctx, dst)
```

</td>
<td>The pointer is nil, which its type doesn't say. The framework panics on it.</td>
</tr>
<tr>
<td>

```go
dsts := []any{users}
db.SelectSets(ctx, dsts,
	"call summary()")
```

</td>
<td>The destinations are in a variable. Only those of a literal in the call are checked.</td>
</tr>
<tr>
<td>

```go
db.Table("users").
	FirstInto(ctx, &users)
```

</td>
<td>A pointer to a slice is a pointer. The framework doesn't panic. The method returns an error: of <code>database/sql</code>, or that no row was found.</td>
</tr>
<tr>
<td>

```go
q := db.Table("jobs").OrderBy("id")
q.Delete(ctx)
```

</td>
<td>The query is in a variable. Only one built in the same expression, from <code>db.Table</code> or <code>db.TableSub</code>, is checked.</td>
</tr>
<tr>
<td>

```go
db.Table("jobs").
	OrderBy("id").
	When(id > 0, narrow).
	Delete(ctx)
```

</td>
<td>The function given to <code>When</code>, or to <code>Scope</code>, may clear the order.</td>
</tr>
<tr>
<td>

```go
db.Table("jobs").
	Offset(offset).
	Delete(ctx)
```

</td>
<td>The offset may be 0. <code>Limit</code> is reported for any number.</td>
</tr>
<tr>
<td>

```go
db.Table("posts").
	Latest().
	Update(ctx, values)
```

</td>
<td>The values may be empty, and such an update does nothing. A <code>validation.Sometimes</code> among them may be absent, so it doesn't count as a value either.</td>
</tr>
<tr>
<td>

```go
model.Query[Post]().
	OrderBy("votes").
	Delete(ctx)
```

</td>
<td>The updates and deletes of a model's builder aren't checked. The framework refuses them in the same way.</td>
</tr>
<tr>
<td>

```go
db.TableSub(posts, "p").
	Truncate(ctx)
```

</td>
<td>Of the writes to a subquery, only updates and deletes are checked.</td>
</tr>
<tr>
<td>

```go
db.Rows(users, column)
```

</td>
<td>The name of the column isn't a constant.</td>
</tr>
<tr>
<td>

```go
db.Rows([]any{user}, "emial")
```

</td>
<td>The rows are of an interface type. Those of a <code>db.Values</code> aren't read either, nor is an array.</td>
</tr>
<tr>
<td>

```go
db.Table("users").
	WhereRaw("id = any(?)", ids)
```

</td>
<td>PostgreSQL takes a slice there. Only <code>in (?)</code> with one placeholder is checked, so not <code>in (?, ?)</code>.</td>
</tr>
<tr>
<td>

```go
var value any = ids
db.Table("users").
	WhereRaw("id in (?)", value)
```

</td>
<td>The value's type is an interface, which may hold a <code>db.Expr</code>.</td>
</tr>
<tr>
<td>

```go
for user, err := range db.Cursor[User](ctx, "select * from users") {
	if err != nil {
		return
	}
	model.Save(ctx, &user)
}
```

</td>
<td>Nothing here says that the context has a transaction. Without one, each query has a connection of its own, and the loop works. A transaction that calls the function around the loop isn't seen.</td>
</tr>
<tr>
<td>

```go
db.Transaction(ctx, func(ctx context.Context) error {
	for user, err := range model.Query[User]().LazyByID(ctx, 100) {
		if err != nil {
			return err
		}
		if err := model.Save(ctx, &user); err != nil {
			return err
		}
	}
	return nil
})
```

</td>
<td><code>LazyByID</code> reads a page of rows, and holds nothing while the loop runs. <code>Chunk</code>, <code>ChunkByID</code>, and their like don't either.</td>
</tr>
<tr>
<td>

```go
db.Transaction(ctx, func(ctx context.Context) error {
	for user, err := range db.Cursor[User](ctx, "select * from users") {
		if err != nil {
			model.Create(ctx, &Post{Title: "failed"})
			return err
		}
		println(user.Name)
	}
	return nil
})
```

</td>
<td>The query runs only when the cursor fails, and one whose query failed holds nothing.</td>
</tr>
</tbody>
</table>

For an `or` beside a relationship's key, these have no report:

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
model.Related[Post](&user).OrWhereEq("title", "Hello").Get(ctx)
```

</td>
<td>Nothing but the key comes before, so this asks for the user's posts, or those called Hello.</td>
</tr>
<tr>
<td>

```go
model.Related[Post](&user).
	WhereGt("votes", 100).
	OrWhereEq("user_id", id).
	Get(ctx)
```

</td>
<td>It names a key, so it widens on purpose.</td>
</tr>
<tr>
<td>

```go
model.Related[Post](&user).
	WhereEq("title", "Hello").
	OrWhereEq("options", "Hello").
	WhereEq("user_id", user.ID).
	Get(ctx)
```

</td>
<td>The key is there again after the <code>or</code>, so each row is the user's.</td>
</tr>
<tr>
<td>

```go
query := model.Related[Post](&user).WhereGt("votes", 100)
query.OrWhereEq("title", "Hello").Get(ctx)
```

</td>
<td>The chain doesn't start at <code>model.Related</code>.</td>
</tr>
</tbody>
</table>

An `Or` method has a report only when each thing that it, and every later condition of the chain, is given is a constant, or a function literal that only returns its query with such conditions. So these have none:

| What the condition has | Such as |
| --- | --- |
| A column that may be a key | `id`, or one that ends in `_id` or `_uuid` |
| A column that may hold a user or a group | `owner`, `author`, `team`, or one that ends in `_by` or `_to`, such as `created_by` and `assigned_to` |
| A constant whose name says that it is an ID | `leadID` |
| Any value that isn't a constant, such as a variable, a parameter, a field, or what a function gives | `user.Name`, `title`, `"%"+term+"%"`, `auth.ID(ctx)` |
| A column, a relationship, or a callback that isn't written in the call | `Scope(published)`, `WhereBelongsTo(&user)` |

"Or any post called as the user is" is right, and a value may come from the parent in more ways than the analyzer can follow. A function can't see either what its callers give a parameter. So check an `Or` with a search term yourself: `OrWhereLike("title", "%"+term+"%", false)` beside the key finds the posts of every user.

Neither has one after `WhereEqIf`, `WhereContainsIf`, or `WhereGroup` alone, which may add nothing, or in a chain with a `JoinOn`, whose join may leave only the parent's rows. A chain that gives a query, such as one kept in a variable or given to a function, has none, since other code may add the key.

On a model's builder, a call with a wrong column or relationship gets only the [`modelcolumn`](models.md#modelcolumn) or [`modelrelation`](models.md#modelrelation) report. The framework panics on that name before it reads the operator, the list, or the embedding. A comparison of an [embedded struct](models.md#modelcolumn) gets only `modelcolumn`'s report too, since it takes no operator but `=`.

A call through an interface isn't read, and neither is one whose arguments are one call of several results, as in `Where(condition())`. On a `model.Builder`, a call that names a column isn't read when the model is an instance of a generic type, such as `Box[int]`, or when the column has a table's name before it and the model's `TableName` doesn't return a constant. `model.FindMany` isn't read either when its model is an instance or a type parameter.

A value whose type is declared in a generic function isn't reported, since Go adds the function's type arguments to the type's name, as in `app.row[int]`. Neither is one with a struct type written out in a type argument, such as `Box[struct{ X int }]`, or a type declared in a function there, such as `Box[row]`. Where the report is `reflect`'s, it names only the kind, so both are reported.

A nil given to `InsertReturningInto`, `UpdateReturningInto`, or `DeleteReturningInto` isn't reported. The framework crashes on it with a nil pointer dereference, which says nothing of the mistake.

For an update or delete, `GroupBy` and `InOrderOf` count only with values written in the call, so not in `GroupBy(columns...)`, and the alias of a `db.TableSub` must be a constant.

A mistake in an earlier call of the chain comes first, such as an operator that the builder refuses. The framework returns that error, and the one about the update or delete once you fix it.

Raw SQL isn't read when it isn't a constant, or when its values are a slice given with `...`. A slice for `in (?)` isn't reported either when the SQL has another number of placeholders than of values. Nor are more values than placeholders reported when the SQL has a comment, `??`, `?1`, `:`, `@`, `$`, `[`, or a backslash, or when a value is a `db.Expr`, a slice, a pointer, or of an interface type. Neither check reads a call with a value that PostgreSQL's driver takes as an option of the query, a `pgx.QueryExecMode` or a value with a `RewriteQuery` method. A slice in a pointer, one of bytes, and one whose type has a method, such as a `driver.Valuer`, have no report. Neither has one of structs, maps, or slices that no driver can bind, since `db.In` binds each item as it is.

In a transaction, a cursor or a query in a variable isn't read, and neither is a query with a context made from the transaction's, such as `db.Concurrent(ctx)`, which waits for the cursor forever. A query in a function literal, in a goroutine, or in a `defer` isn't read, since it may run after the loop. A goroutine in a function that the loop calls is taken for a query of that function, and is reported. When a test in the same package gives a function with such a loop to `db.Transaction`, `go vet` reports the loop in its file, as it reads the package with its tests. Queries of `schema`, of factories, and of `CallSeeder` aren't known, nor is a second loop over `LazyByID` in the first. When the loop uses its error in any way but `if err != nil`, it has no report, since the code after that may run for an error only. A pool with one connection, such as that of `sqlite::memory:`, hangs in such a loop outside a transaction too. That isn't reported, since the configuration decides it.

The cases are in [`operator`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/database/operator), [`list`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/database/list), [`embedding`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/database/embedding), [`destination`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/database/destination), [`write`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/database/write), [`rows`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/database/rows), [`bound`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/database/bound), [`cursor`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/database/cursor), and [`widened`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/database/widened).

### Silent cases of `dbmigrate`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
var value any = score
table.Integer("score").
	Default(value)
```

</td>
<td>The default's type is an interface, which may hold an <code>int</code>.</td>
</tr>
<tr>
<td>

```go
c := table.Integer("score")
c.Default(score)
```

</td>
<td>The column is in a variable. Only a default in the same expression as its column is checked, since the report names the column.</td>
</tr>
<tr>
<td>

```go
table.Integer(column).
	Default(score)
```

</td>
<td>The column's name isn't a constant.</td>
</tr>
<tr>
<td>

```go
table.Vector("embedding", 3).
	Default(floats)
```

</td>
<td>Some databases have no such column, and there the framework refuses the column first. <code>Set</code> is left alone for the same reason.</td>
</tr>
<tr>
<td>

```go
table.Integer("seats").
	Default(db.Raw("(?)", args...))
```

</td>
<td>The slice may be empty.</td>
</tr>
<tr>
<td>

```go
table.Integer("seats").
	Default(db.Raw("(? * ?)", db.Raw("2"), 90))
```

</td>
<td>One argument is a <code>db.Expr</code>, which <code>db.Raw</code> writes into the SQL. When that one holds an error, <code>db.Raw</code> drops the other arguments too, and the framework reports nothing. A value whose type is an interface may be a <code>db.Expr</code>.</td>
</tr>
<tr>
<td>

```go
table.Enum("status", statuses...)
```

</td>
<td>The slice may hold values. The same goes for the columns of an index.</td>
</tr>
<tr>
<td>

```go
table.Set("flags")
```

</td>
<td>PostgreSQL and SQLite have no such column, and there the framework refuses it in other words. A <code>Vector</code> without dimensions, and a <code>FullText</code> or a <code>SpatialIndex</code> without columns, are left alone for the same reason.</td>
</tr>
<tr>
<td>

```go
define := func(table *schema.Blueprint) {
	table.String("title").Change()
}
schema.Create(ctx, "posts", define)
```

</td>
<td>The function isn't written in the call, so it may be given to <code>Alter</code> too.</td>
</tr>
<tr>
<td>

```go
schema.Create(ctx, "posts",
	func(table *schema.Blueprint) {
		key := table.Foreign("user_id")
		key.References("users")
	})
```

</td>
<td>The foreign key is in a variable, and a later statement may point it at a table, as here. Only one whose statement drops it is checked.</td>
</tr>
<tr>
<td>

```go
var All = append(shared, []db.Migration{
	{Run: createPostsTable},
}...)
```

</td>
<td>The list isn't one literal, so the analyzer reads neither its entries nor the files that it leaves out.</td>
</tr>
<tr>
<td>

```go
var All = []db.Migration{
	{Name: "create_posts_table"},
}

func init() {
	All[0].Run = createPostsTable
}
```

</td>
<td>The package uses <code>All</code> elsewhere, so it may complete the list. A function that only reads it silences the check too. A test doesn't.</td>
</tr>
<tr>
<td>

```go
var All = []db.Migration{
	{Name: name, Run: createPostsTable},
	{Name: name, Run: createTagsTable},
}
```

</td>
<td>The names aren't constants. The other entries are still checked, but not the files, since one of these names may be a file's.</td>
</tr>
<tr>
<td>

```go
schema.Create(ctx, "posts",
	func(table *schema.Blueprint) {
		slug := table.String("slug")
		slug.After("id")
	})
```

</td>
<td>The column is in a variable. A place is read only in the same expression as its column, when it is a constant.</td>
</tr>
<tr>
<td>

```go
schema.Create(ctx, "posts",
	func(table *schema.Blueprint) {
		table.ID()
		table.After("id",
			func(table *schema.Blueprint) {
				table.Timestamps()
			})
	})
```

</td>
<td>The function adds no column with a statement that gives one, such as <code>table.String("title")</code>. MySQL refuses this too.</td>
</tr>
<tr>
<td>

```go
var All = []db.Migration{
	{
		Name: "2026_11_10_160000_index_posts_slug",
		Run:  indexPostsSlug,
	},
}

func indexPostsSlug(ctx context.Context) error {
	if db.From(ctx).Dialect() == db.Postgres {
		return nil
	}
	return schema.Alter(ctx, "posts",
		func(table *schema.Blueprint) {
			table.Index("slug").Online()
		})
}
```

</td>
<td>The function asks for the database, or whether it is in a transaction, itself or with a function of yours, such as <code>isPostgres(ctx)</code>. So it may build the index only where it can.</td>
</tr>
<tr>
<td>

```go
var All = []laravel.Seeder{
	{Name: name, Run: seedUsers},
	{Name: name, Run: seedTeams},
}
```

</td>
<td>The names aren't constants.</td>
</tr>
</tbody>
</table>

A default given to `table.ID()` isn't reported. Neither is a `db.Expr` that isn't written as a `db.Raw` in the call, such as `db.In(ids)` or one in a variable.

A default whose type is declared in a generic function isn't reported either, nor is one with a struct type written out in a type argument, such as `Box[struct{ X int }]`. A column whose arguments are one call of several results, as in `table.Decimal(price())`, isn't read.

A call that a blueprint refuses isn't reported when the name in its words isn't a constant: the column's, or for an index and a foreign key, the table's. A foreign key needs constant columns too. Like a default, a `Fixed` or a `Change` is checked only in the same expression as its column. In the function of a `Create` or an `Alter`, a closure other than `After`'s is left alone, except for an `Enum` and a `Fixed` in it. So is the blueprint under another name, and every index, foreign key, and `Change` of a function that assigns its blueprint.

`migrate:status` also warns of files that the analyzer leaves alone. A file may hold only helpers, or its migration may run under another name than the file's. The analyzer can't tell whether another package uses an exported name or method, or whether another build uses the function when a build constraint leaves a file out of the package. In a list, it leaves alone an entry in a variable, a `Run` in a variable that may be nil, and every entry when one has an index. It assumes that no other package changes the list, as `migrations.All[0].Run = f` would. It doesn't compare the names of an application's list with those of a Laravel package's.

An index built online isn't reported in a helper that the migration calls, on another connection, on `db.SchemaBuilder`, in a variable, or in the function of a `db.Transaction`. Nor is it in a package that sets `NoTransaction` with an assignment. A list of seeders isn't read when its package uses its variable, and nor are seeders whose fields have no keys. A name that a list shares with a Laravel package's isn't reported, since the application's seeder replaces the package's.

The cases are in [`defaults`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/database/defaults), [`blueprint`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/database/blueprint), [`placed`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/database/placed), [`online`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/database/online), [`seeded`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/database/seeded), and [`migration`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/database/migration).

### Silent cases of `dbtransaction`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
db.Transaction(r, func(ctx context.Context) error {
	return model.Create(db.Outside(ctx), &user)
})
```

</td>
<td><code>db.Outside</code> says that the query runs outside the transaction on purpose. <code>db.Outside(r)</code> does too.</td>
</tr>
<tr>
<td>

```go
db.Transaction(r, func(ctx context.Context) error {
	return db.AfterCommit(ctx, func(context.Context) error {
		return model.Create(r, &user)
	})
})
```

</td>
<td>The function runs after the commit, when the transaction has ended. The same goes for <code>laravel.Background</code>, <code>laravel.OnFinish</code>, <code>web.Stream</code>, and the others of <a href="https://github.com/mpyw/txbypass/blob/main/design/rules.md#laravel-gos-functions-that-run-outside-the-transaction">txbypass's list</a>.</td>
</tr>
<tr>
<td>

```go
db.Transaction(r, func(ctx context.Context) error {
	r.AfterResponse(func() {
		_ = model.Create(r, &user)
	})
	return nil
})
```

</td>
<td>The transaction has ended here too, so <code>ctx</code> isn't the fix. <code>backgroundctx</code> reports <code>r</code>, which is canceled by then.</td>
</tr>
<tr>
<td>

```go
db.Transaction(r, func(ctx context.Context) error {
	//txbypass:ignore outer-context // must survive a rollback
	return model.Create(r, &user)
})
```

</td>
<td>An ignore of txbypass, with a reason, silences the rule on the line below.</td>
</tr>
<tr>
<td>

```go
db.Transaction(r, func(ctx context.Context) error {
	r := r.WithContext(ctx)
	return model.Create(r, &user)
})
```

</td>
<td>The new <code>r</code> has the callback's context, so the query runs inside the transaction. The outer <code>r</code> is still reported beside one with another name, such as <code>tr := r.WithContext(ctx)</code>.</td>
</tr>
<tr>
<td>

```go
made := r.WithContext(
	context.WithValue(r.Context(), key, id))
db.Transaction(r, func(ctx context.Context) error {
	return model.Create(made, &user)
})
```

</td>
<td><code>made</code> has a context of its own, and the analyzer doesn't know that it comes from <code>r</code>'s. The query runs outside the transaction. So does one with <code>r</code> in a transaction that <code>made</code> opens, which isn't reported either. Assign the request to <code>r</code> instead, as in <code>r = r.WithContext(…)</code>, and a query with <code>r</code> is reported.</td>
</tr>
<tr>
<td>

```go
db.Transaction(r, func(ctx context.Context) error {
	return register(r, &user)
})
```

</td>
<td><code>register</code> takes a <code>*web.Request</code>, which the callback's context isn't, and the analyzer doesn't read the function. A query in it with <code>r</code> runs outside the transaction. Let it take a <code>context.Context</code>, or give it <code>r.WithContext(ctx)</code>.</td>
</tr>
<tr>
<td>

```go
conn := db.From(r)
db.Transaction(r, func(ctx context.Context) error {
	_, err := conn.Exec(ctx, "delete from users")
	return err
})
```

</td>
<td>The connection is taken before the callback. The analyzer follows the context, not a connection made from it.</td>
</tr>
<tr>
<td>

```go
tx, err := conn.Begin(ctx)
if err != nil {
	return
}
defer tx.Rollback(ctx)
model.Create(ctx, &user)
tx.Commit(ctx)
```

</td>
<td>The analyzer follows <code>conn</code> here, not the context. The query needs <code>tx.Context(ctx)</code> to join the transaction.</td>
</tr>
</tbody>
</table>

A callback that isn't a function literal isn't read, and neither is a function that the callback calls. A helper of your own that gives its callback to `db.Transaction` needs a `//txbypass:invokes` comment. [txbypass's README](https://github.com/mpyw/txbypass#limits) lists the other limits.

[`backgroundctx`](app.md#cleanup-that-uses-the-request) reports a query with `r` in the function of `r.AfterResponse`, in a transaction or not. It reports [a query with `ctx`](app.md#work-that-uses-a-transaction-that-has-ended) in the functions that run after the transaction.

One report can be wrong: `conn.Within(ctx)` after `conn.Begin`, with the context of the transaction, gives the transaction. Use `tx` there.

The cases are in [`transaction`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/database/transaction), and the rest in txbypass's own repository.

### Silent cases of `dbnotfound`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
func count(ctx context.Context, conn *sql.DB) bool {
	var total int
	err := conn.QueryRowContext(ctx, "select count(*) from users").Scan(&total)

	return err == sql.ErrNoRows
}
```

</td>
<td><code>database/sql</code> returns <code>sql.ErrNoRows</code> itself.</td>
</tr>
<tr>
<td>

```go
func missing(err error) bool { return err == sql.ErrNoRows }
```

</td>
<td>Where the error comes from isn't known.</td>
</tr>
</tbody>
</table>

It is silent too on an error that a function of yours returns, on a variable that a function literal shares, on a comparison in a test, and on the error of a function that can't find a row missing, or that runs your code, such as `model.Delete` with its hooks. The cases are in [`missing`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/database/missing).

## What is still planned

- JSON paths in the names of columns that the query builder can't read

The plan is in [mpyw/laravel-go-lint#10](https://github.com/mpyw/laravel-go-lint/issues/10), which lists every planned check, in order of value.

# Database

The `dbquery` analyzer checks the queries of `go.laravel.com/db`. Today it checks two things, in the query builder of `db.Table` and in that of `model.Query`: the operator of a comparison, and the list of `WhereIn`. A mistake in either compiles. The builder keeps the error, and the method that runs the query, such as `Get`, returns it.

## What it reports

### Operators

The operators are `=`, `<>`, `!=`, `<`, `<=`, `>`, `>=`, `like`, and `not like`. The builder ignores case and the spaces around one, so `"LIKE"` and `" = "` pass.

`ids` is a slice of IDs, and `posts` is a `*db.Query`.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
db.Table("users").
	Where("id", "in", ids)
```

</td>
<td><code>&quot;in&quot; isn't an operator: use one of =, &lt;&gt;, !=, &lt;, &lt;=, &gt;, &gt;=, like, not like</code></td>
</tr>
<tr>
<td>

```go
db.Table("users").
	Where("id", "==", 1)
```

</td>
<td><code>&quot;==&quot; isn't an operator: use one of =, &lt;&gt;, !=, &lt;, &lt;=, &gt;, &gt;=, like, not like</code></td>
</tr>
<tr>
<td>

```go
db.Table("users").
	Where("name", "ILIKE", "a%")
```

</td>
<td><code>&quot;ILIKE&quot; isn't an operator: use one of =, &lt;&gt;, !=, &lt;, &lt;=, &gt;, &gt;=, like, not like</code></td>
</tr>
<tr>
<td>

```go
db.Table("users").
	Join("posts", "posts.user_id", "==", "users.id")
```

</td>
<td><code>&quot;==&quot; isn't an operator: use one of =, &lt;&gt;, !=, &lt;, &lt;=, &gt;, &gt;=, like, not like</code></td>
</tr>
<tr>
<td>

```go
db.Table("users").
	JoinSub(posts, "p", "p.user_id", "==", "users.id")
```

</td>
<td><code>&quot;==&quot; isn't an operator: use one of =, &lt;&gt;, !=, &lt;, &lt;=, &gt;, &gt;=, like, not like</code></td>
</tr>
<tr>
<td>

```go
model.Query[Post]().
	Where("votes", "=>", 100)
```

</td>
<td><code>&quot;=&gt;&quot; isn't an operator: use one of =, &lt;&gt;, !=, &lt;, &lt;=, &gt;, &gt;=, like, not like</code></td>
</tr>
<tr>
<td>

```go
model.Query[User]().
	WhereRelation("posts", "votes", "=>", 100)
```

</td>
<td><code>&quot;=&gt;&quot; isn't an operator: use one of =, &lt;&gt;, !=, &lt;, &lt;=, &gt;, &gt;=, like, not like</code></td>
</tr>
</tbody>
</table>

The report is the framework's error, without its `db: ` prefix. It is at the operator.

> [!TIP]
> For a list, use `WhereIn` or `WhereNotIn`. For a NULL, use `WhereNull` or `WhereNotNull`.

These methods take an operator:

| Builder | Methods |
| --- | --- |
| `db.Query` and `model.Builder` | `Where`, `OrWhere`, `WhereColumn`, `WhereSub`, `WhereDate`, `WhereTime`, `WhereYear`, `WhereMonth`, `WhereDay`, `WhereJSONLength`, `Having`, `OrHaving`, `Join`, `LeftJoin`, `RightJoin` |
| `db.Query` only | `JoinSub`, `LeftJoinSub` |
| `model.Builder` only | `WhereRelation`, `OrWhereRelation`, `WhereDoesntHaveRelation`, `OrWhereDoesntHaveRelation` |

`HasCount` and `HasCountWhere` take other operators. [`modelrelation`](models.md#modelrelation) checks those.

> [!NOTE]
> Each call of a chain is checked on its own, and a query returns only its first error. So when an earlier call of the chain fails too, the framework gives that mistake first, and this one once you fix it.

### Values that can't be a list

`WhereIn` and `WhereNotIn` take a slice, an array, or a subquery, which is a `*db.Query`. `FindMany` hands its keys to `WhereIn`, and `db.In` takes a slice or an array. The analyzer reports a value of any other type.

`id` is an `int64`, `ids` is a slice of IDs, and `ctx` is a context.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
db.Table("users").
	WhereIn("id", id)
```

</td>
<td><code>WhereIn needs a slice or a subquery, but it was given int64</code></td>
</tr>
<tr>
<td>

```go
model.Query[Post]().
	WhereNotIn("user_id", id)
```

</td>
<td><code>WhereIn needs a slice or a subquery, but it was given int64</code></td>
</tr>
<tr>
<td>

```go
model.FindMany[Post](ctx, id)
```

</td>
<td><code>WhereIn needs a slice or a subquery, but it was given int64</code></td>
</tr>
<tr>
<td>

```go
db.Table("users").
	WhereIn("id", db.In(ids))
```

</td>
<td><code>WhereIn needs a slice or a subquery, but it was given db.Expr</code></td>
</tr>
<tr>
<td>

```go
db.Table("posts").
	WhereIn("user_id", model.Query[User]())
```

</td>
<td><code>WhereIn needs a slice or a subquery, but it was given *model.Builder[example.com/app/model/models.User]</code></td>
</tr>
<tr>
<td>

```go
db.Table("users").
	WhereRaw("id in (?)", db.In(id))
```

</td>
<td><code>In needs a slice, but it was given int64</code></td>
</tr>
</tbody>
</table>

The report is at the value, and it ends with the value's type. The framework says `WhereIn` for `WhereNotIn` and `FindMany` too.

> [!TIP]
> For one value, use `WhereEq` or `WhereNe`. For a slice, give it to `WhereIn` without `db.In`, which is for raw SQL. For a model's query, choose its column with `Select`, which returns a `*db.Query`.

> [!NOTE]
> `db.In` keeps its error in the value it returns, and a query that binds the value returns the error. The analyzer reports the call without looking for that query. As with operators, a mistake in an earlier call of the chain comes first.

## When it stays silent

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
func Find[T any](value T) *db.Query {
	return db.Table("users").
		WhereIn("id", value)
}
```

</td>
<td><code>T</code> may be a slice.</td>
</tr>
</tbody>
</table>

On a model's builder, a call with a wrong column or relationship gets only the [`modelcolumn`](models.md#modelcolumn) or [`modelrelation`](models.md#modelrelation) report. The framework panics on that name before it reads the operator or the list. A comparison of an [embedded struct](models.md#modelcolumn) gets only `modelcolumn`'s report too, since it takes no operator but `=`.

A call through an interface isn't read, and neither is one whose arguments are one call of several results, as in `Where(condition())`. On a `model.Builder`, a call that names a column isn't read when the model is an instance of a generic type, such as `Box[int]`, or when the column has a table's name before it and the model's `TableName` doesn't return a constant. `model.FindMany` isn't read either when its model is an instance or a type parameter.

A value whose type is declared in a function isn't reported, since Go prints such a type in another way when the function is generic. Neither is one with a struct type written out in a type argument, such as `Box[struct{ X int }]`.

The cases are in [`operator`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/database/operator) and [`list`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/database/list).

## How it is checked

| Check | What it shows |
| --- | --- |
| [Fixtures](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/database) | The oracle builds each query of [`operator.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/database/operator/operator.go) and [`list.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/database/list/list.go), and asks the framework for its SQL. Each report must be the error it returns, word for word. |
| Source tests | The operators, what counts as a list, the words, and the functions that take an operator or a list are read from the framework's source. |

## What is still planned

- Scan destinations that aren't pointers
- An update or delete on a query with joins, groups, an order, or a limit
- Problems in the migration list

The plan is in [mpyw/laravel-go-lint#10](https://github.com/mpyw/laravel-go-lint/issues/10), which lists every planned check, in order of value.

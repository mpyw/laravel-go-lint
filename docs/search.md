# Search

Two mistakes with `go.laravel.com/search` are checked today: a searchable model that stops the application from booting, and a search that fails each time it runs, since it uses a column that the model's tags don't allow.

| Analyzer | Reports |
| --- | --- |
| [`searchmodel`](#searchmodel) | What `laravel.New` refuses in `laravel.Options.Searchable`: a model with a wrong [`search` tag](#search-tags), or with a [method](#methods-of-a-searchable-model), such as `SearchDocument`, of a wrong signature, and a [value that isn't a model](#values-that-arent-models), such as a pointer to one |
| [`searchquery`](#searchquery) | A search that [filters or sorts](#columns-without-a-tag) by a column that isn't tagged for it, or that the model doesn't have |

Each report is the output of `laravelgolint` on the example. In the examples, `r` is a `*web.Request`, and `terms` and `column` are strings. The searches use these models, from [`testdata/search/models`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/search/models/models.go):

```go
type Post struct {
	ID       int64
	UserID   int64  `search:"filterable"`
	Title    string `search:"text,weight=3"`
	Slug     string `search:"prefix,filterable,sortable"`
	Views    int64
	// ...
}

type Ticket struct {
	ID    string `db:"code"`
	Title string `search:"text"`
}

type Article struct {
	ID     int64
	UserID int64
	Title  string
}

func (a Article) SearchDocument(context.Context) (ArticleDocument, error) {
	return ArticleDocument{Title: a.Title}, nil
}

type ArticleDocument struct {
	Title  string `search:"text"`
	Author string `search:"filterable"`
	Words  int    `search:"sortable"`
	Notes  string
}

type Comment struct {
	ID   int64
	Body string
}
```

## What it reports

### searchmodel

`laravel.New` reads each model of `laravel.Options.Searchable`, and returns an error for one that it refuses, so the application doesn't start. The report is at the value in the list, since only a listed model is read, and since the list and the models are often in two packages. A model that several lists of a package have is reported at the first.

#### Search tags

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
type Post struct {
	ID    int64
	Title string `search:"txt"`
}

laravel.New(laravel.Options{
	Searchable: []any{Post{}},
})
```

</td>
<td><code>requests.Post.Title has the search tag option "txt", which isn't one of text, prefix, fulltext, weight=N with N at least 1, filterable, and sortable (did you mean "text"?)</code></td>
</tr>
<tr>
<td>

```go
type Post struct {
	ID    int64
	Title string `search:"text,weight=0"`
}

laravel.New(laravel.Options{
	Searchable: []any{Post{}},
})
```

</td>
<td><code>requests.Post.Title has the search tag option "weight=0", which isn't one of text, prefix, fulltext, weight=N with N at least 1, filterable, and sortable</code></td>
</tr>
<tr>
<td>

```go
type Post struct {
	ID   int64
	Body string `search:"text,fulltext"`
}

laravel.New(laravel.Options{
	Searchable: []any{Post{}},
})
```

</td>
<td><code>requests.Post.Body's search tag has more than one of text, prefix, and fulltext: keep the one that says how the field matches</code></td>
</tr>
<tr>
<td>

```go
type Post struct {
	ID    int64  `search:"text"`
	Title string `search:"text"`
}

laravel.New(laravel.Options{
	Searchable: []any{Post{}},
})
```

</td>
<td><code>requests.Post.ID is the model's key, which a search doesn't match as text: remove its text, prefix, or fulltext tag, and look a row up by its key in your handler when a query is an ID</code></td>
</tr>
<tr>
<td>

```go
type Post struct {
	ID    int64
	Title string `search:"text"`
	Slug  string `search:"filterable,weight=2"`
}

laravel.New(laravel.Options{
	Searchable: []any{Post{}},
})
```

</td>
<td><code>requests.Post.Slug's search tag has a weight but no text, prefix, or fulltext: a weight ranks text matches, such as search:"text,weight=3"</code></td>
</tr>
<tr>
<td>

```go
type Post struct {
	ID    int64
	Votes int64 `search:"text"`
}

laravel.New(laravel.Options{
	Searchable: []any{Post{}},
})
```

</td>
<td><code>requests.Post.Votes is tagged to match text, but it's a int64: tag a string field</code></td>
</tr>
<tr>
<td>

```go
type Post struct {
	ID    int64
	Title string   `search:"text"`
	Tags  []string `search:"filterable"`
}

laravel.New(laravel.Options{
	Searchable: []any{Post{}},
})
```

</td>
<td><code>requests.Post.Tags is a []string, which an index can't hold: tag a string, number, bool, or time.Time field (remove the search tag of Tags)</code></td>
</tr>
<tr>
<td>

```go
type Post struct {
	ID    int64
	Title string
}

laravel.New(laravel.Options{
	Searchable: []any{Post{}},
})
```

</td>
<td><code>requests.Post has no field that a search matches: tag the fields to search with search:"text", search:"prefix", or search:"fulltext", such as a Title string field</code></td>
</tr>
</tbody>
</table>

The tags of a model with a `SearchDocument` method are those of the struct that the method returns, and so are the reports.

#### Methods of a searchable model

The framework finds these methods by their names, so a wrong signature compiles.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
type Post struct {
	ID    int64
	Title string
}

type PostDocument struct {
	Title string `search:"text"`
}

func (p Post) SearchDocument() PostDocument {
	return PostDocument{Title: p.Title}
}

laravel.New(laravel.Options{
	Searchable: []any{Post{}},
})
```

</td>
<td><code>requests.Post's SearchDocument has the wrong signature: it's func (Post) SearchDocument(ctx context.Context) (PostDocument, error), returning a struct with search tags (declare SearchDocument with this signature, not the one it has now)</code></td>
</tr>
<tr>
<td>

```go
type Post struct {
	ID    int64
	Title string `search:"text"`
}

func (Post) SearchIndexed(q *db.Query) *db.Query {
	return q.WhereNotNull("title")
}

laravel.New(laravel.Options{
	Searchable: []any{Post{}},
})
```

</td>
<td><code>requests.Post's SearchIndexed has the wrong signature: it's func (Post) SearchIndexed(q *model.Builder[Post]) *model.Builder[Post] (declare SearchIndexed with this signature, not the one it has now)</code></td>
</tr>
<tr>
<td>

```go
type Post struct {
	ID    int64
	Title string `search:"text"`
}

func (Post) SearchEmbeddingDimensions() int64 {
	return 1536
}

laravel.New(laravel.Options{
	Searchable: []any{Post{}},
})
```

</td>
<td><code>requests.Post's SearchEmbeddingDimensions has the wrong signature: it's func (Post) SearchEmbeddingDimensions() int (declare SearchEmbeddingDimensions with this signature, not the one it has now)</code></td>
</tr>
<tr>
<td>

```go
type Post struct {
	ID    int64
	Title string `search:"text"`
}

func (Post) SearchEmbeddingDimensions() int {
	return 1536
}

func (p Post) SearchEmbeddingInput() []byte {
	return []byte(p.Title)
}

laravel.New(laravel.Options{
	Searchable: []any{Post{}},
})
```

</td>
<td><code>requests.Post's SearchEmbeddingInput has the wrong signature: it's func (Post) SearchEmbeddingInput() string (declare SearchEmbeddingInput with this signature, not the one it has now)</code></td>
</tr>
<tr>
<td>

```go
type Post struct {
	ID    int64
	Title string `search:"text"`
}

func (Post) SearchNeedsReindex(e model.Created[Post]) bool {
	return true
}

laravel.New(laravel.Options{
	Searchable: []any{Post{}},
})
```

</td>
<td><code>requests.Post's SearchNeedsReindex has the wrong signature: it's func (Post) SearchNeedsReindex(e model.Updated[Post]) bool (declare SearchNeedsReindex with this signature, not the one it has now)</code></td>
</tr>
</tbody>
</table>

`laravel.New` looks for the fields of the event that `SearchNeedsReindex` takes, and panics when the parameter is no struct. The panic, `reflect: FieldByName of non-struct type`, names neither the method nor what is wrong with it, so the report is in other words.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
type Post struct {
	ID    int64
	Title string `search:"text"`
}

func (Post) SearchNeedsReindex(e *model.Updated[Post]) bool {
	_, ok := e.Changed("title")
	return ok
}

laravel.New(laravel.Options{
	Searchable: []any{Post{}},
})
```

</td>
<td><code>laravel.New panics on requests.Post's SearchNeedsReindex, since its parameter isn't a struct: declare it as func (Post) SearchNeedsReindex(e model.Updated[Post]) bool</code></td>
</tr>
</tbody>
</table>

#### Values that aren't models

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
laravel.New(laravel.Options{
	Searchable: []any{&models.Post{}},
})
```

</td>
<td><code>laravel.Options.Searchable lists *models.Post, which isn't a model: list a zero value of each model type, such as models.Post{}</code></td>
</tr>
<tr>
<td>

```go
laravel.New(laravel.Options{
	Searchable: []any{"posts"},
})
```

</td>
<td><code>laravel.Options.Searchable lists string, which isn't a model: list a zero value of each model type, such as models.Post{}</code></td>
</tr>
</tbody>
</table>

### searchquery

#### Columns without a tag

A search may filter only by the columns tagged `filterable`, and sort only by those tagged `sortable`. With any other, each method that runs the search, such as `Get`, returns an error. `Latest` and `Oldest` sort by `created_at` when they are given no column. For a model with a `SearchDocument`, the columns are those of the struct that it returns.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
search.Query[models.Post](terms).
	WhereEq("views", 3).
	Get(r)
```

</td>
<td><code>a search of `models.Post` can't filter on `views`, which isn't tagged `search:"filterable"`; add `filterable` to the search tag of `models.Post`'s `Views` field</code></td>
</tr>
<tr>
<td>

```go
search.Query[models.Post](terms).
	OrderByDesc("user_id").
	Get(r)
```

</td>
<td><code>a search of `models.Post` can't sort on `user_id`, which isn't tagged `search:"sortable"`; add `sortable` to the search tag of `models.Post`'s `UserID` field</code></td>
</tr>
<tr>
<td>

```go
search.Query[models.Post](terms).
	WhereIn("slgu", []string{"go"}).
	Get(r)
```

</td>
<td><code>`models.Post` has no column `slgu` (did you mean "slug"?)</code></td>
</tr>
<tr>
<td>

```go
search.Query[models.Ticket](terms).
	Latest().
	Get(r)
```

</td>
<td><code>`models.Ticket` has no column `created_at` (give Latest a column, such as "code": without one, it sorts by created_at)</code></td>
</tr>
<tr>
<td>

```go
search.Query[models.Article](terms).
	WhereEq("user_id", 1).
	Get(r)
```

</td>
<td><code>`models.ArticleDocument` has no field for `user_id`; `models.Article`'s SearchDocument returns a `models.ArticleDocument`, whose fields replace the model's in the index, so add the field to `models.ArticleDocument`, tagged `search:"filterable"`</code></td>
</tr>
</tbody>
</table>

## When it stays silent

### Silent cases of `searchmodel`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
type Post struct {
	ID    int64
	Title string `search:"txt"`
}
```

</td>
<td>No list in the package has the model, and `search` is a common name for a tag of another library. The package with the list has the report.</td>
</tr>
<tr>
<td>

```go
type Post struct {
	ID    int64
	Title string `search:"txt"`
}

listed := []any{Post{}}
laravel.New(laravel.Options{
	Searchable: listed,
})
```

</td>
<td>The list isn't written in the options.</td>
</tr>
<tr>
<td>

```go
type Post struct {
	ID     int64
	Title  string `search:"text"`
	secret string `search:"filterable"`
}

laravel.New(laravel.Options{
	Searchable: []any{Post{}},
})
```

</td>
<td>The boot fails here, since the field is no column, and so does one on a tag of a model with a `SearchDocument`. No analyzer reports the two yet.</td>
</tr>
<tr>
<td>

```go
type Post struct {
	ID    int64
	Title string `search:"text"`
}

func (Post) SearchIndex() int {
	return 1
}

laravel.New(laravel.Options{
	Searchable: []any{Post{}},
})
```

</td>
<td>The framework ignores a `SearchIndex` with another signature.</td>
</tr>
</tbody>
</table>

A model that `go.laravel.com/model` can't read, such as one without an `ID`, has no report here. [`modelcolumn`](models.md#modelcolumn) reports one without an `ID` only where a call of `go.laravel.com/model` uses it, and [`modeltag`](models.md#modeltag) reports wrong `model` and `db` tags.

### Silent cases of `searchquery`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
search.Query[models.Post](terms).
	WhereEq(column, 3).
	Get(r)
```

</td>
<td>The column isn't a constant.</td>
</tr>
<tr>
<td>

```go
search.Query[models.Post](terms).
	WhereEqIf(terms != "", "views", 3).
	Get(r)
```

</td>
<td>The search fails only when the condition is true.</td>
</tr>
<tr>
<td>

```go
search.Query[models.Post](terms).
	WhereEq("id", 3).
	OrderBy("id").
	Get(r)
```

</td>
<td>A search may use the model's key without a tag.</td>
</tr>
<tr>
<td>

```go
search.Query[models.Comment](terms).
	WhereEq("views", 3).
	Get(r)
```

</td>
<td>No field of the model has a tag, so it can't be listed, and the search fails on that first. A model whose tags stop the boot has no report here either.</td>
</tr>
</tbody>
</table>

A search of a model that `laravel.Options.Searchable` doesn't list fails too, with another error. `searchquery` doesn't see the list, which is in a package that imports the one with the search, so it reports the column of such a search as well. The search fails on it once the model is listed.

## What is still planned

[mpyw/laravel-go-lint#2](https://github.com/mpyw/laravel-go-lint/issues/2) lists the rest, such as a tag on a field that isn't a column, a model that is listed twice or not at all, and options of a semantic search that conflict.

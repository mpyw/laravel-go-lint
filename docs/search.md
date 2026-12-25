# Search

These mistakes with `go.laravel.com/search` are checked today: a searchable model that stops the application from booting, or whose hidden rows a search finds, and a search that fails, or that ignores its limit or its conditions.

| Analyzer | Reports |
| --- | --- |
| [`searchmodel`](#searchmodel) | What `laravel.New` refuses in `laravel.Options.Searchable`: a model with a wrong [`search` tag](#search-tags), or with a [method](#methods-of-a-searchable-model), such as `SearchDocument`, of a wrong signature, and a [value that isn't a model](#values-that-arent-models), such as a pointer to one. Also a [`SearchIndexed` that a search doesn't call](#a-searchindexed-that-a-search-doesnt-call) |
| [`searchquery`](#searchquery) | A search that [filters or sorts](#columns-without-a-tag) by a column that isn't tagged for it, or that the model doesn't have, one whose [options contradict each other](#options-that-contradict-each-other), one that ranks by meaning and [may have no terms](#terms-that-may-be-missing), a [limit that a paginator ignores](#a-limit-that-a-paginator-ignores), and an [option that replaces the conditions](#a-filter-option-that-replaces-the-conditions) |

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

Each example of a report is a diff. The code with the `-` lines has the report, and the code with the `+` lines has none.

### searchmodel

`laravel.New` reads each model of `laravel.Options.Searchable`, and returns an error for one that it refuses, so the application doesn't start. The report is at the value in the list, since only a listed model is read, and since the list and the models are often in two packages. The change is mostly on the type that the report names. A model that several lists of a package have is reported at the first.

#### Search tags

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Post struct {
 	ID    int64
-	Title string `search:"txt"`
+	Title string `search:"text"`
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

```diff
 type Post struct {
 	ID    int64
-	Title string `search:"text,weight=0"`
+	Title string `search:"text,weight=1"`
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

```diff
 type Post struct {
 	ID   int64
-	Body string `search:"text,fulltext"`
+	Body string `search:"fulltext"`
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

```diff
 type Post struct {
-	ID    int64  `search:"text"`
+	ID    int64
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

```diff
 type Post struct {
 	ID    int64
 	Title string `search:"text"`
-	Slug  string `search:"filterable,weight=2"`
+	Slug  string `search:"filterable"`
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

```diff
 type Post struct {
 	ID    int64
-	Votes int64 `search:"text"`
+	Title string `search:"text"`
+	Votes int64  `search:"sortable"`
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

```diff
 type Post struct {
 	ID    int64
 	Title string   `search:"text"`
-	Tags  []string `search:"filterable"`
+	Tags  []string
 }

 laravel.New(laravel.Options{
 	Searchable: []any{Post{}},
 })
```

</td>
<td><code>requests.Post.Tags is a []string, which an index can't hold: tag a string, number, bool, or time.Time field</code></td>
</tr>
<tr>
<td>

```diff
 type Post struct {
 	ID    int64
-	Title string
+	Title string `search:"text"`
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

A search matches text only, so a number needs another tag, and the model a text field. An index holds one value for a field, so it can't hold a list, and a search can't filter by one. The tags of a model with a `SearchDocument` method are those of the struct that the method returns, and so are the reports.

#### Methods of a searchable model

The framework finds these methods by their names, so a wrong signature compiles. In the framework's words, what follows `it's` is the signature to write, not the one that the method has. `SearchNeedsReindex` is asked about updates only: a new model always goes into the index.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Post struct {
 	ID    int64
 	Title string
 }

 type PostDocument struct {
 	Title string `search:"text"`
 }

-func (p Post) SearchDocument() PostDocument {
-	return PostDocument{Title: p.Title}
+func (p Post) SearchDocument(
+	ctx context.Context,
+) (PostDocument, error) {
+	return PostDocument{Title: p.Title}, nil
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

```diff
 type Post struct {
 	ID    int64
 	Title string `search:"text"`
 }

-func (Post) SearchIndexed(q *db.Query) *db.Query {
+func (Post) SearchIndexed(
+	q *model.Builder[Post],
+) *model.Builder[Post] {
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

```diff
 type Post struct {
 	ID    int64
 	Title string `search:"text"`
 }

-func (Post) SearchEmbeddingDimensions() int64 {
+func (Post) SearchEmbeddingDimensions() int {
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

```diff
 type Post struct {
 	ID    int64
 	Title string `search:"text"`
 }

 func (Post) SearchEmbeddingDimensions() int {
 	return 1536
 }

-func (p Post) SearchEmbeddingInput() []byte {
-	return []byte(p.Title)
+func (p Post) SearchEmbeddingInput() string {
+	return p.Title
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

```diff
 type Post struct {
 	ID    int64
 	Title string `search:"text"`
 }

-func (Post) SearchNeedsReindex(e model.Created[Post]) bool {
-	return true
+func (Post) SearchNeedsReindex(e model.Updated[Post]) bool {
+	_, ok := e.Changed("title")
+	return ok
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

```diff
 type Post struct {
 	ID    int64
 	Title string `search:"text"`
 }

-func (Post) SearchNeedsReindex(e *model.Updated[Post]) bool {
+func (Post) SearchNeedsReindex(e model.Updated[Post]) bool {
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

```diff
 laravel.New(laravel.Options{
-	Searchable: []any{&models.Post{}},
+	Searchable: []any{models.Post{}},
 })
```

</td>
<td><code>laravel.Options.Searchable lists *models.Post, which isn't a model: list a zero value of each model type, such as models.Post{}</code></td>
</tr>
<tr>
<td>

```diff
 laravel.New(laravel.Options{
-	Searchable: []any{"posts"},
+	Searchable: []any{models.Post{}},
 })
```

</td>
<td><code>laravel.Options.Searchable lists string, which isn't a model: list a zero value of each model type, such as models.Post{}</code></td>
</tr>
</tbody>
</table>

#### A SearchIndexed that a search doesn't call

`laravel.New` takes a `SearchIndexed` whose parameter is a struct that embeds the model's `Builder`, and each sync calls it. A search calls only one with the exact signature, and says nothing about another. So a search on the `database` engine, which is the default, finds the rows that the method hides, such as drafts. An engine that keeps an index holds only the rows that the syncs kept.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Post struct {
 	ID        int64
 	Title     string `search:"text"`
 	Published bool
 }

-type PostQuery struct{ model.Builder[Post] }
-
-func (Post) SearchIndexed(q *PostQuery) *PostQuery {
-	return &PostQuery{*q.WhereEq("published", true)}
+func (Post) SearchIndexed(
+	q *model.Builder[Post],
+) *model.Builder[Post] {
+	return q.WhereEq("published", true)
 }

 laravel.New(laravel.Options{
 	Searchable: []any{Post{}},
 })
```

</td>
<td><code>a search on the database engine finds the rows that requests.Post's SearchIndexed leaves out, since the method takes a *requests.PostQuery: declare it as func (Post) SearchIndexed(q *model.Builder[Post]) *model.Builder[Post]</code></td>
</tr>
</tbody>
</table>

### searchquery

#### Columns without a tag

A search may filter only by the columns tagged `filterable`, and sort only by those tagged `sortable`. With any other, each method that runs the search, such as `Get`, returns an error. `Latest` and `Oldest` sort by `created_at` when they are given no column. For a model with a `SearchDocument`, the columns are those of the struct that it returns. The method has to fill a field that you add there.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Post struct {
 	ID    int64
 	Title string `search:"text"`
-	Views int64
+	Views int64 `search:"filterable"`
 }

 search.Query[Post](terms).
 	WhereEq("views", 3).
 	Get(r)
```

</td>
<td><code>a search of `requests.Post` can't filter on `views`, which isn't tagged `search:"filterable"`; add `filterable` to the search tag of `requests.Post`'s `Views` field</code></td>
</tr>
<tr>
<td>

```diff
 type Post struct {
 	ID     int64
 	Title  string `search:"text"`
-	UserID int64  `search:"filterable"`
+	UserID int64  `search:"filterable,sortable"`
 }

 search.Query[Post](terms).
 	OrderByDesc("user_id").
 	Get(r)
```

</td>
<td><code>a search of `requests.Post` can't sort on `user_id`, which isn't tagged `search:"sortable"`; add `sortable` to the search tag of `requests.Post`'s `UserID` field</code></td>
</tr>
<tr>
<td>

```diff
 search.Query[models.Post](terms).
-	WhereIn("slgu", []string{"go"}).
+	WhereIn("slug", []string{"go"}).
 	Get(r)
```

</td>
<td><code>`models.Post` has no column `slgu` (did you mean "slug"?)</code></td>
</tr>
<tr>
<td>

```diff
 search.Query[models.Ticket](terms).
-	Latest().
+	Latest("code").
 	Get(r)
```

</td>
<td><code>`models.Ticket` has no column `created_at` (give Latest a column, such as "code": without one, it sorts by created_at)</code></td>
</tr>
<tr>
<td>

```diff
 type Article struct {
 	ID     int64
 	UserID int64
 	Title  string
 }

 type ArticleDocument struct {
 	Title  string `search:"text"`
+	UserID int64  `search:"filterable"`
 }

 func (a Article) SearchDocument(
 	context.Context,
 ) (ArticleDocument, error) {
 	return ArticleDocument{
 		Title:  a.Title,
+		UserID: a.UserID,
 	}, nil
 }

 search.Query[Article](terms).
 	WhereEq("user_id", 1).
 	Get(r)
```

</td>
<td><code>`requests.ArticleDocument` has no field for `user_id`; `requests.Article`'s SearchDocument returns a `requests.ArticleDocument`, whose fields replace the model's in the index, so add the field to `requests.ArticleDocument`, tagged `search:"filterable"`</code></td>
</tr>
</tbody>
</table>

#### Options that contradict each other

`Semantic` and `Hybrid` rank a search by meaning. `MinSimilarity` is for these two only, and `Weights` for `Hybrid` only, and neither of the two can sort by a column. The order of the calls makes no difference.

An option outside a `When` whose function calls `Semantic` fails the search only when the condition is false, so it is easy to miss.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 search.Query[models.Post](terms).
 	When(terms != "", func(
 		q *search.Builder[models.Post],
 	) *search.Builder[models.Post] {
-		return q.Semantic()
+		return q.Semantic().MinSimilarity(0.5)
 	}).
-	MinSimilarity(0.5).
 	Get(r)
```

</td>
<td><code>MinSimilarity sets the least similarity of a semantic or hybrid search, but the search of `models.Post` is a text search; call Semantic or Hybrid, or remove MinSimilarity (call MinSimilarity where Semantic is called, in the function given to When)</code></td>
</tr>
<tr>
<td>

```diff
 search.Query[models.Post](terms).
-	Semantic().
+	Hybrid().
 	Weights(1, 2).
 	Get(r)
```

</td>
<td><code>Weights weighs a hybrid search's text and semantic rankings, but the search of `models.Post` is a semantic search; call Hybrid in place of Semantic, or remove Weights</code></td>
</tr>
<tr>
<td>

```diff
 search.Query[models.Post](terms).
 	Semantic().
-	Latest().
 	Get(r)
```

</td>
<td><code>a semantic search of `models.Post` ranks its matches by similarity, so it can't also order them by `created_at`; remove OrderBy, Latest, or Oldest, or search with text alone</code></td>
</tr>
</tbody>
</table>

To let the user choose, sort only when the search doesn't rank by meaning, with a second `When` on the opposite condition.

#### Terms that may be missing

A search that ranks by meaning fails without terms, and a text search doesn't: it lists every model that its filters and `SearchIndexed` keep. So a page with an empty search box answers with an error, which its author, who types something, doesn't see. The report is on a text of the query string when no code before the method that runs the search, such as `Get`, looks at it, or at the request.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type PostSearch struct {
 	Q string `json:"q"`
 }

 params, err := r.Query[PostSearch]()
 if err != nil {
 	return
 }
 search.Query[models.Post](params.Q).
-	Semantic().
-	MinSimilarity(0.5).
+	When(params.Q != "", func(
+		q *search.Builder[models.Post],
+	) *search.Builder[models.Post] {
+		return q.Semantic().MinSimilarity(0.5)
+	}).
 	Get(r)
```

</td>
<td><code>a semantic search of `models.Post` compares the meaning of its terms, so it needs terms; run a text search when the terms are empty (a request may leave out params.Q: call Semantic and MinSimilarity only when it isn't blank)</code></td>
</tr>
</tbody>
</table>

`r.Query` trims the text already. Compare that of `r.URL.Query().Get("q")` after `strings.TrimSpace`. If a search without terms is a mistake of the user, give the struct a `Rules` method with `rule.Required` instead, which ends the report too. The analyzer doesn't see a middleware that refuses requests without terms, so there the report is wrong.

#### A limit that a paginator ignores

`Paginate` and `SimplePaginate` read a page of the size that they are given, and go on to the last match. The framework says nothing about a `Limit` before them. If the number is the size of a page, give it to `r.Page`, as here. If it is the most that a user may see, call `Get` in place of the paginator.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 search.Query[models.Post](terms).
-	Limit(50).
-	Paginate(r, r.Page(15))
+	Paginate(r, r.Page(50))
```

</td>
<td><code>Limit has no effect on this search, since Paginate has a page size of its own, and its pages go on past the limit</code></td>
</tr>
</tbody>
</table>

#### A filter option that replaces the conditions

An option has the place of the parameter of its name. Meilisearch's `filter` and Typesense's `filter_by` replace the filter that the search builds of its `Where` methods, the condition that keeps one tenant from another too. The framework says nothing, so the report is in the analyzer's own words. An engine ignores a name that isn't its own, so the report names the engine that reads it.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 search.Query[models.Post](terms).
 	WhereEq("user_id", 1).
-	Options(map[string]any{"filter": `slug = "hello"`}).
+	WhereEq("slug", "hello").
 	Get(r)
```

</td>
<td><code>the condition on user_id is never sent to Meilisearch, since the option "filter" replaces the filter built of it: remove the option, and call a Where method for each condition in it</code></td>
</tr>
</tbody>
</table>

The `Where` methods are the safe way to say a filter: they join their conditions with AND, and they escape each value. Some filters need the option, such as an OR of two columns. Then the report says to join each condition to the rest with AND, or with `&&` for Typesense, and to put the rest in parentheses. Without them, a document that passes the other side of the OR is found without your condition.

> [!WARNING]
> Never write a text of a request into the option unescaped. It can end its condition and add an OR, which finds the rows of every tenant.

| Engine | A text in the option |
| --- | --- |
| Meilisearch | Put it in double quotes, with a `\` before each `\` and each `"` in it |
| Typesense | Put it in backticks, and refuse a text that has a backtick, since Typesense can't escape one |

For Meilisearch, with `status` a text of the request:

```go
var escaper = strings.NewReplacer(`\`, `\\`, `"`, `\"`)

filter := fmt.Sprintf(`team_id = %d AND (shared = true OR status = "%s")`, teamID, escaper.Replace(status))
```

A filter that names the column of each condition has no report. Neither has a filter that isn't a constant, a condition whose column isn't one, since either may be anything, or an option that a later `Options` may set again.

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
<tr>
<td>

```go
q := search.Query[models.Post](terms).Semantic()
if column != "" {
	q = q.OrderBy("slug")
}
q.Get(r)
```

</td>
<td>The builder is in a variable that changes. The options and the limit are checked in one chain, or in a variable that is set once.</td>
</tr>
<tr>
<td>

```go
search.Query[models.Post](terms).
	Semantic().
	Get(r)
```

</td>
<td>Nothing says that the terms may be empty.</td>
</tr>
<tr>
<td>

```go
q := search.Query[models.Post](terms).Limit(5)
q.Paginate(r, r.Page(15))
q.Get(r)
```

</td>
<td>`Get` uses the limit.</td>
</tr>
<tr>
<td>

```go
search.Query[models.Post](terms).
	Semantic().
	MinSimilarity(1.5).
	Get(r)
```

</td>
<td>The search fails, since the number has to be from 0 to 1, and so does one with a weight or a limit that isn't positive. No analyzer reports them yet.</td>
</tr>
<tr>
<td>

```go
search.Query[models.Post](terms).
	WhereEq("user_id", 1).
	Options(map[string]any{"filter": "user_id = 1 OR views > 100"}).
	Get(r)
```

</td>
<td>The constant filter names <code>user_id</code>.</td>
</tr>
</tbody>
</table>

A search of a model that `laravel.Options.Searchable` doesn't list fails too, with another error. `searchquery` doesn't see the list, which is in a package that imports the one with the search, so it reports the column of such a search as well. The search fails on it once the model is listed.

## What is still planned

[mpyw/laravel-go-lint#2](https://github.com/mpyw/laravel-go-lint/issues/2) lists the rest, such as a tag on a field that isn't a column, a model that is listed twice or not at all, and numbers that a search refuses.

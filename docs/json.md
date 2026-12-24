# JSON values

Laravel stores jobs, and much else, as JSON with `encoding/json/v2`. That package refuses some types whatever their value, such as a `time.Duration`, which `encoding/json` took. The code compiles, and then every dispatch of the job fails, on the `sync` connection too. The jobs and callbacks of `go.laravel.com/queue` are checked today.

| Analyzer | Reports |
| --- | --- |
| [`jsontype`](#jsontype) | A [job or a callback](#a-job-that-json-cant-hold) that fails each time it is dispatched, since JSON can't hold its type |

## What it reports

In the examples, `r` is a `*web.Request`, and `Import` is a job.

### jsontype

The reports are in the analyzer's own words. The framework's error goes on with the words of `encoding/json/v2`, which vary from run to run: it picks between "cannot" and "unable to" as the program starts. For a struct whose fields it refuses, the report ends with the reason that it gives, which doesn't vary.

#### A job that JSON can't hold

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
type Remind struct {
	UserID int64
	Wait   time.Duration
}

func (Remind) Handle(ctx context.Context) error { return nil }

queue.Dispatch(r, Remind{UserID: 1, Wait: time.Hour})
```

</td>
<td><code>every dispatch of requests.Remind fails, since encoding/json/v2 can't encode its field Wait of type time.Duration: use an int64 instead, such as a number of seconds</code></td>
</tr>
<tr>
<td>

```go
type Window struct{ Open, Close time.Duration }

type Book struct {
	RoomID int64
	Window Window
}

func (Book) Handle(ctx context.Context) error { return nil }

queue.Bulk(r, []Book{{RoomID: 1}})
```

</td>
<td><code>every dispatch of requests.Book fails, since encoding/json/v2 can't encode its field Window.Open of type time.Duration: use an int64 instead, such as a number of seconds</code></td>
</tr>
<tr>
<td>

```go
type Publish struct {
	PostID int64     `json:"post_id"`
	At     time.Time `json:"at,format:RFC3339"`
}

func (Publish) Handle(ctx context.Context) error { return nil }

queue.Dispatch(r, Publish{PostID: 1})
```

</td>
<td><code>every dispatch of requests.Publish fails, since encoding/json/v2 can't encode it: Go struct field At has unsupported `format` tag option</code></td>
</tr>
<tr>
<td>

```go
type Export struct {
	Path string
	Done func(path string)
}

func (Export) Handle(ctx context.Context) error { return nil }

queue.Dispatch(r, Export{Path: "users.csv"})
```

</td>
<td><code>every dispatch of requests.Export fails, since encoding/json/v2 can't encode its field Done of type func(string): take the field out, or tag it json:"-" to keep it out of the JSON</code></td>
</tr>
<tr>
<td>

```go
type Ping struct{ url string }

func (Ping) Handle(ctx context.Context) error { return nil }

queue.Dispatch(r, Ping{url: "https://example.com"})
```

</td>
<td><code>every dispatch of requests.Ping fails, since encoding/json/v2 can't encode it: Go struct has no exported fields</code></td>
</tr>
<tr>
<td>

```go
type Sync struct {
	ID   int64
	Lock sync.Mutex
}

func (*Sync) Handle(ctx context.Context) error { return nil }

queue.Dispatch(r, &Sync{ID: 1})
```

</td>
<td><code>every dispatch of *requests.Sync fails, since encoding/json/v2 can't encode its field Lock of type sync.Mutex: Go struct has no exported fields</code></td>
</tr>
<tr>
<td>

```go
type Move struct {
	From int64 `json:"id"`
	To   int64 `json:"id"`
}

func (Move) Handle(ctx context.Context) error { return nil }

queue.Dispatch(r, Move{From: 1, To: 2})
```

</td>
<td><code>every dispatch of requests.Move fails, since encoding/json/v2 can't encode it: Go struct fields From and To conflict over JSON object name "id"</code></td>
</tr>
<tr>
<td>

```go
type Invoice struct {
	ID   int64 `json:"id,string"`
	Paid bool  `json:"paid,string"`
}

func (Invoice) Handle(ctx context.Context) error { return nil }

queue.Dispatch(r, Invoice{ID: 1})
```

</td>
<td><code>every dispatch of requests.Invoice fails, since encoding/json/v2 can't encode its field Paid of type bool: invalid use of `string` tag option</code></td>
</tr>
<tr>
<td>

```go
type Imported struct{ Took time.Duration }

func (Imported) Then(ctx context.Context) error { return nil }

queue.NewBatch(Import{}).Then(Imported{}).Dispatch(r)
```

</td>
<td><code>every dispatch with the callback requests.Imported fails, since encoding/json/v2 can't encode its field Took of type time.Duration: use an int64 instead, such as a number of seconds</code></td>
</tr>
</tbody>
</table>

Each dispatch has a report, as for a job that [can't run](queues.md#a-job-that-the-queue-cant-run). It names the first field that fails for one of the reasons below.

For a `time.Duration`, store a number and convert it where you use it:

```go
type Remind struct {
	UserID      int64
	WaitSeconds int64
}

func (j Remind) Handle(ctx context.Context) error {
	wait := time.Duration(j.WaitSeconds) * time.Second
	// ...
}
```

> [!NOTE]
> A later Go may give a `time.Duration` a form. The linter follows the rules of Go 1.27, whichever Go builds the application.

> [!WARNING]
> A `format` option, as in `json:",format:nano"`, is no fix. In Go 1.27 the option itself fails, on a `time.Time` too, although drafts of `encoding/json/v2` had it. A `time.Time` needs no option: it is stored in the format of RFC 3339.

These fail whatever the job holds:

| In the job | Why |
| --- | --- |
| A `time.Duration` | Go hasn't chosen a form for it yet ([go.dev/issue/71631](https://go.dev/issue/71631)) |
| A `func`, a `chan`, a complex number, or an `unsafe.Pointer` | JSON has no form for it. A nil one fails too |
| A struct with only unexported fields, such as a `sync.Mutex` | Nothing of it would be stored |
| A field with a `format` option | Go 1.27 doesn't support it |
| A `string` option on a `bool`, a string, a struct, a list, a map, an interface, or a `time.Time` | It writes numbers in quotes, and `encoding/json/v2` takes it on nothing else. With `omitempty`, a value that may be empty, such as a string, isn't reported |
| Two fields of one struct with one JSON name | One would be lost |
| An unexported field with a `json` tag other than `"-"` | The field is never stored |
| An embedded type that isn't a struct, without a name in its tag, or an embedded struct with an option such as `omitempty` | The fields of an embedded struct join those around it, and nothing else can |

The field may be in the job itself, in a struct in it, or in an array with elements.

The analyzer reads the jobs given to the functions that [`queuejob`](queues.md#a-job-that-the-queue-cant-run) reads, and the callbacks given to a batch's `Then`, `Catch`, and `Finally` and to a chain's `Catch`.

> [!NOTE]
> A job with a field tagged `queue:"model"` is stored as a struct of its exported fields, with the model's ID. So its own `MarshalJSON` isn't called, and its unexported fields don't matter.

## When it stays silent

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
type Seconds time.Duration

type Remind struct{ Wait Seconds }

func (Remind) Handle(ctx context.Context) error { return nil }

queue.Dispatch(r, Remind{Wait: 60})
```

</td>
<td>Only <code>time.Duration</code> itself is refused. A type of your own that is declared as one is a number.</td>
</tr>
<tr>
<td>

```go
type Wait struct{ time.Duration }

func (w Wait) MarshalText() ([]byte, error) { return []byte(w.String()), nil }

func (w *Wait) UnmarshalText(text []byte) (err error) {
	w.Duration, err = time.ParseDuration(string(text))
	return err
}

type Remind struct{ Wait Wait }

func (Remind) Handle(ctx context.Context) error { return nil }

queue.Dispatch(r, Remind{})
```

</td>
<td>The type encodes itself. One with <code>MarshalJSON</code>, <code>MarshalJSONTo</code>, or <code>AppendText</code> does too.</td>
</tr>
<tr>
<td>

```go
type Remind struct {
	Wait  *time.Duration
	Waits []time.Duration
	Then  any
}

func (Remind) Handle(ctx context.Context) error { return nil }

queue.Dispatch(r, Remind{})
```

</td>
<td>A nil pointer, slice, map, or interface encodes. The analyzer doesn't look at what the job is given, so a job that sets one of these fields fails without a report.</td>
</tr>
<tr>
<td>

```go
type Remind struct {
	Wait time.Duration `json:",omitzero"`
}

func (Remind) Handle(ctx context.Context) error { return nil }

queue.Dispatch(r, Remind{})
```

</td>
<td>A zero is left out. Any other value fails. With <code>omitempty</code>, which leaves out no number, the job is reported.</td>
</tr>
<tr>
<td>

```go
type Export struct {
	Path string
	Done func() `json:"-"`
	lock sync.Mutex
}

func (*Export) Handle(ctx context.Context) error { return nil }

queue.Dispatch(r, &Export{Path: "users.csv"})
```

</td>
<td>The queue leaves out both fields, so the worker gets them empty.</td>
</tr>
<tr>
<td>

```go
type Remind struct{ Wait time.Duration }

func (*Remind) Handle(ctx context.Context) error { return nil }

func remind(r *web.Request, job *Remind) {
	queue.Dispatch(r, job)
}
```

</td>
<td>A nil job is stored as <code>null</code>. Only a pointer that is written in the call, such as <code>&amp;Remind{}</code>, is known to have a value.</td>
</tr>
<tr>
<td>

```go
type Remind struct{ Wait time.Duration }

func (Remind) Handle(ctx context.Context) error { return nil }

func send(ctx context.Context, job any) {
	queue.Dispatch(ctx, job)
}
```

</td>
<td>The job is in an interface, or of a type parameter, so its type isn't known where it is dispatched.</td>
</tr>
<tr>
<td>

```go
type Remind struct{ Wait time.Duration }

func (Remind) Handle(ctx context.Context) error { return nil }

func options() laravel.Options {
	return laravel.Options{Jobs: []any{Remind{}}}
}
```

</td>
<td>The list encodes nothing. A dispatch of the job is reported.</td>
</tr>
<tr>
<td>

```go
type Remind struct {
	UserID int64 `json:"user_id, omitempty"`
}

func (Remind) Handle(ctx context.Context) error { return nil }

queue.Dispatch(r, Remind{UserID: 1})
```

</td>
<td>The space makes each dispatch fail, but a tag that <code>encoding/json/v2</code> can't read isn't checked yet. <code>go vet</code> reports this one.</td>
</tr>
</tbody>
</table>

A job without a `Handle` method that the queue can call has no report here. The queue fails before it encodes one, and [`queuejob`](queues.md#queuejob) reports it.

The cases are in [`encode.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/json/encode/encode.go) and [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/json/encode/unsure.go).

## How it is checked

| Check | What it shows |
| --- | --- |
| [Dispatches](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/oracle/json_test.go) | The oracle dispatches each case on an application that lists the job. One with a report must fail as the queue encodes it, at the type and for the reason that the report names. Each other must be dispatched and run. |
| [Random types](https://github.com/mpyw/laravel-go-lint/blob/main/internal/json/encode/encode_test.go) | Types made at random, and one for each rule, are given to `encoding/json/v2` with many values. When the analyzer finds a field, each value must fail, at that type and for that reason. When it finds none, the zero value must encode. So a Go version that changes a rule fails this check. |
| [Lean proofs](https://github.com/mpyw/laravel-go-lint/blob/main/proof/LaravelGoLint/Json/Encode.lean) | No value of a type that the analyzer reports can be encoded, and some value of each other type can. |
| [Controls](https://github.com/mpyw/laravel-go-lint/blob/main/scripts/controls.sh) | Each check above fails when a known bug is put in. |

The invariants are in [`INVARIANTS.md`](https://github.com/mpyw/laravel-go-lint/blob/main/proof/INVARIANTS.md), family Y.

## What is still planned

- A workflow, step, output, or resume value that can't encode
- A non-empty interface field set to a value the decode can't restore
- A queued message value that can't encode
- A cache, HTTP, response, session, crypt, db, or feature value that can't encode

The plan is in [mpyw/laravel-go-lint#15](https://github.com/mpyw/laravel-go-lint/issues/15), which lists every planned check, in order of value.

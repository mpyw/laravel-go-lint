# JSON values

Laravel stores jobs, and much else, as JSON with `encoding/json/v2`. That package refuses some types whatever their value, such as a `time.Duration`, which `encoding/json` took. The code compiles, and then every dispatch of the job fails, on the `sync` connection too. Other values are stored, and fail later, when a worker reads them back. The jobs and callbacks of `go.laravel.com/queue`, and what `go.laravel.com/workflow` stores of a run, are checked today.

| Analyzer | Reports |
| --- | --- |
| [`jsontype`](#jsontype) | A [job or a callback](#a-job-that-json-cant-hold) that fails each time it is dispatched, since JSON can't hold its type, one that [the worker can't read back](#a-job-that-the-worker-cant-read-back), one that [loses a value](#a-value-that-a-job-loses), and the same mistakes in [what a workflow stores](#what-a-workflow-stores) |

## What it reports

In the examples, `r` is a `*web.Request`, and `Import` is a job. `sendAfter` and `exported` are functions of the package.

Each example is a diff. The code with the `-` lines has the report, and the code with the `+` lines has none.

### jsontype

The reports are in the analyzer's own words. The framework's error goes on with the words of `encoding/json/v2`, which vary from run to run: it picks between "cannot" and "unable to" as the program starts. When it refuses a struct for its fields, it gives a reason, which doesn't vary. The report has that in parentheses, and then what to change.

#### A job that JSON can't hold

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Remind struct {
-	UserID int64
-	Wait   time.Duration
+	UserID      int64
+	WaitSeconds int64
 }

 func (j Remind) Handle(ctx context.Context) error {
-	return sendAfter(ctx, j.Wait)
+	wait := time.Duration(j.WaitSeconds) * time.Second
+
+	return sendAfter(ctx, wait)
 }

-queue.Dispatch(r, Remind{UserID: 1, Wait: time.Hour})
+queue.Dispatch(r, Remind{UserID: 1, WaitSeconds: 3600})
```

</td>
<td><code>every dispatch of requests.Remind fails, since encoding/json/v2 can't encode its field Wait of type time.Duration: use an int64 instead, such as a number of seconds</code></td>
</tr>
<tr>
<td>

```diff
-type Window struct{ Open, Close time.Duration }
+type Window struct{ OpenMinute, CloseMinute int64 }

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

```diff
 type Publish struct {
 	PostID int64     `json:"post_id"`
-	At     time.Time `json:"at,format:RFC3339"`
+	At     time.Time `json:"at"`
 }

 func (Publish) Handle(ctx context.Context) error { return nil }

 queue.Dispatch(r, Publish{PostID: 1})
```

</td>
<td><code>every dispatch of requests.Publish fails, since encoding/json/v2 can't encode it (Go struct field At has unsupported `format` tag option): remove the format option from the json tag of At</code></td>
</tr>
<tr>
<td>

```diff
 type Export struct {
 	Path string
-	Done func(path string)
 }

 func (j Export) Handle(ctx context.Context) error {
-	j.Done(j.Path)
+	exported(j.Path)

 	return nil
 }

-queue.Dispatch(r, Export{Path: "users.csv", Done: exported})
+queue.Dispatch(r, Export{Path: "users.csv"})
```

</td>
<td><code>every dispatch of requests.Export fails, since encoding/json/v2 can't encode its field Done of type func(string): take the field out, or tag it json:"-" to keep it out of the JSON</code></td>
</tr>
<tr>
<td>

```diff
-type Ping struct{ url string }
+type Ping struct{ URL string }

 func (Ping) Handle(ctx context.Context) error { return nil }

-queue.Dispatch(r, Ping{url: "https://example.com"})
+queue.Dispatch(r, Ping{URL: "https://example.com"})
```

</td>
<td><code>every dispatch of requests.Ping fails, since encoding/json/v2 can't encode it (Go struct has no exported fields): export the field url</code></td>
</tr>
<tr>
<td>

```diff
 type Sync struct {
 	ID   int64
-	Lock sync.Mutex
+	Lock sync.Mutex `json:"-"`
 }

 func (*Sync) Handle(ctx context.Context) error { return nil }

 queue.Dispatch(r, &Sync{ID: 1})
```

</td>
<td><code>every dispatch of *requests.Sync fails, since encoding/json/v2 can't encode its field Lock of type sync.Mutex (Go struct has no exported fields): take the field out, or tag it json:"-" to keep it out of the JSON</code></td>
</tr>
<tr>
<td>

```diff
 type Move struct {
-	From int64 `json:"id"`
-	To   int64 `json:"id"`
+	From int64 `json:"from_id"`
+	To   int64 `json:"to_id"`
 }

 func (Move) Handle(ctx context.Context) error { return nil }

 queue.Dispatch(r, Move{From: 1, To: 2})
```

</td>
<td><code>every dispatch of requests.Move fails, since encoding/json/v2 can't encode it (Go struct fields From and To conflict over JSON object name "id"): give From or To another name in its json tag</code></td>
</tr>
<tr>
<td>

```diff
 type Invoice struct {
 	ID   int64 `json:"id,string"`
-	Paid bool  `json:"paid,string"`
+	Paid bool  `json:"paid"`
 }

 func (Invoice) Handle(ctx context.Context) error { return nil }

 queue.Dispatch(r, Invoice{ID: 1})
```

</td>
<td><code>every dispatch of requests.Invoice fails, since encoding/json/v2 can't encode its field Paid of type bool (invalid use of `string` tag option): remove the string option from the json tag of Paid</code></td>
</tr>
<tr>
<td>

```diff
-type Imported struct{ Took time.Duration }
+type Imported struct{ TookSeconds int64 }

 func (Imported) Then(ctx context.Context) error { return nil }

 queue.NewBatch(Import{}).Then(Imported{}).Dispatch(r)
```

</td>
<td><code>every dispatch with the callback requests.Imported fails, since encoding/json/v2 can't encode its field Took of type time.Duration: use an int64 instead, such as a number of seconds</code></td>
</tr>
</tbody>
</table>

Each dispatch has a report, as for a job that [can't run](queues.md#a-job-that-the-queue-cant-run). It names the first field that fails for one of the reasons below.

For a `time.Duration`, store a number and convert it where you use it, as `Remind` does. A lock or a client isn't data. Tag a lock `json:"-"`, and the worker gets a new one. Make a client in `Handle`. A job with only a service, such as a `*sql.DB`, stores nothing, and an exported field wouldn't change that: the dispatch fails once the field is set.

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

#### A job that the worker can't read back

The queue stores these jobs without an error, and the request goes on. Then the worker can't decode the job, and fails it for good, without a retry. The `sync` connection and the fakes of a test decode the job too, so a test that dispatches it fails.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Sender interface{ Send(text string) error }

 type SMTP struct{ Host string }

 func (SMTP) Send(text string) error { return nil }

 type Notify struct {
 	UserID int64
-	Sender Sender
+	Sender SMTP
 }

 func (Notify) Handle(ctx context.Context) error { return nil }

 queue.Dispatch(r, Notify{
 	UserID: 1,
 	Sender: SMTP{Host: "localhost"},
 })
```

</td>
<td><code>the queue can't read requests.Notify back, since encoding/json/v2 can't decode its field Sender of type requests.Sender, an interface with methods: declare the field as requests.SMTP, or make the value in Handle</code></td>
</tr>
<tr>
<td>

```diff
 type Level int

 func (l Level) MarshalText() ([]byte, error) {
 	return strconv.AppendInt(nil, int64(l), 10), nil
 }

+func (l *Level) UnmarshalText(text []byte) error {
+	n, err := strconv.Atoi(string(text))
+	*l = Level(n)
+
+	return err
+}

 type Alert struct {
 	UserID int64
 	Level  Level
 }

 func (Alert) Handle(ctx context.Context) error { return nil }

 queue.Dispatch(r, Alert{UserID: 1})
```

</td>
<td><code>the queue can't read requests.Alert back, since encoding/json/v2 can't decode its field Level of type requests.Level from the text that its own method writes: give requests.Level an UnmarshalText method</code></td>
</tr>
<tr>
<td>

```diff
 type Sender interface{ Send(text string) error }

 type SMTP struct{ host string }

 func (SMTP) Send(text string) error { return nil }

-type Notify struct{ Sender Sender }
+type Notify struct{ Host string }

 func (j Notify) Handle(ctx context.Context) error {
-	return j.Sender.Send("Hello")
+	return SMTP{host: j.Host}.Send("Hello")
 }

 queue.Dispatch(r, Notify{
-	Sender: SMTP{host: "localhost"},
+	Host: "localhost",
 })
```

</td>
<td><code>this dispatch of requests.Notify fails, since encoding/json/v2 can't encode its field Sender of type requests.SMTP (Go struct has no exported fields): take the field out, or tag it json:"-" to keep it out of the JSON</code></td>
</tr>
</tbody>
</table>

| In the job | Why |
| --- | --- |
| A value in a field of an interface type with methods | The JSON doesn't say which type the value had. A nil one is read back, so only a call that sets the field is reported |
| A type with `MarshalText` or `AppendText`, and no method to decode itself | It is stored as a string, which `encoding/json/v2` decodes only into a string, or into a list of bytes |

The last example's old side fails in the call, since what the interface holds can't be encoded.

A service, such as a client with a connection, isn't data. Make it in `Handle` instead, as the last example does, or take it from the application there. Store what tells which one to take, such as a name.

#### A value that a job loses

`encoding/json/v2` stores no unexported field, and says nothing. So the job runs without what the call gave it.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Charge struct {
 	OrderID int64
-	key     string
+	Key     string
 }

 func (Charge) Handle(ctx context.Context) error { return nil }

-queue.Dispatch(r, Charge{OrderID: 1, key: "a1b2"})
+queue.Dispatch(r, Charge{OrderID: 1, Key: "a1b2"})
```

</td>
<td><code>this dispatch of requests.Charge loses a value, since encoding/json/v2 leaves out its field key of type string, which isn't exported: export the field, or set it in Handle</code></td>
</tr>
</tbody>
</table>

Export the field, or give the job a `MarshalJSON` and an `UnmarshalJSON` method that keep it. A field that JSON can't hold, such as a client or a `time.Duration`, would fail when it is exported. The report says only to set such a field in `Handle`.

#### What a workflow stores

A workflow is stored as a job is, and so are the results of its steps, its output, and the values that it is resumed with.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Trial struct {
-	UserID int64
-	Grace  time.Duration
+	UserID    int64
+	GraceDays int64
 }

 func (Trial) Handle(run *workflow.Run) error { return nil }

 workflow.Start(r, Trial{
-	UserID: 1,
-	Grace:  7 * 24 * time.Hour,
+	UserID:    1,
+	GraceDays: 7,
 })
```

</td>
<td><code>every start of requests.Trial fails, since encoding/json/v2 can't encode its field Grace of type time.Duration: use an int64 instead, such as a number of seconds</code></td>
</tr>
<tr>
<td>

```diff
 type Load struct{ Path string }

 func (w Load) Handle(run *workflow.Run) error {
 	_, err := run.Step("import rows", w.rows)

 	return err
 }

-func (w Load) rows(ctx context.Context) (time.Duration, error) {
-	return time.Minute, nil
+func (w Load) rows(ctx context.Context) (seconds int64, err error) {
+	return 60, nil
 }
```

</td>
<td><code>every step that returns time.Duration fails, since encoding/json/v2 can't encode it: use an int64 instead, such as a number of seconds</code></td>
</tr>
<tr>
<td>

```diff
-type Result struct{ Took time.Duration }
+type Result struct{ Seconds int64 }

 type Export struct{ Path string }

 func (Export) Handle(run *workflow.Run) (Result, error) {
 	return Result{}, nil
 }
```

</td>
<td><code>every run that returns requests.Result fails, since encoding/json/v2 can't encode its field Took of type time.Duration: use an int64 instead, such as a number of seconds</code></td>
</tr>
<tr>
<td>

```diff
 type Level int

 func (l Level) MarshalText() ([]byte, error) {
 	return strconv.AppendInt(nil, int64(l), 10), nil
 }

+func (l *Level) UnmarshalText(text []byte) error {
+	n, err := strconv.Atoi(string(text))
+	*l = Level(n)
+
+	return err
+}

 type Review struct{ PostID int64 }

 func (w Review) Handle(run *workflow.Run) error {
 	_, err := run.Step("rate", w.rate)

 	return err
 }

 func (w Review) rate(ctx context.Context) (Level, error) {
 	return 1, nil
 }
```

</td>
<td><code>a run can't read the requests.Level of a step back, since encoding/json/v2 can't decode it from the text that its own method writes: give requests.Level an UnmarshalText method</code></td>
</tr>
<tr>
<td>

```diff
-token := workflow.Token[time.Duration]("orders.1.delay")
-workflow.Resume(r, token, time.Hour)
+token := workflow.Token[int64]("orders.1.delay")
+workflow.Resume(r, token, 3600)
```

</td>
<td><code>every resume with time.Duration fails, since encoding/json/v2 can't encode it: use an int64 instead, such as a number of seconds</code></td>
</tr>
<tr>
<td>

```diff
 type Decision struct {
 	Approved bool
-	by       string
+	By       string
 }

 token := workflow.Token[Decision]("expenses.1")
-workflow.Resume(r, token, Decision{Approved: true, by: "Ann"})
+workflow.Resume(r, token, Decision{Approved: true, By: "Ann"})
```

</td>
<td><code>this resume with requests.Decision loses a value, since encoding/json/v2 leaves out its field by of type string, which isn't exported: export the field, or set it in the workflow</code></td>
</tr>
</tbody>
</table>

| What | When it fails |
| --- | --- |
| The workflow, given to `Start` or `StartOnce` | In the call when it can't be encoded. When it can't be decoded, the run fails as it begins, and its `Failed` method isn't called |
| The result of a step, of `run.Step` or `run.Go` | After the step's work is done, such as a payment. A step whose result can't be encoded isn't tried again |
| What `Handle` returns beside its error | When the last step is done. The framework never decodes it, so it needs only to be encoded |
| The value given to `workflow.Resume` or `workflow.ResumeURL` | In the call when it can't be encoded, and in the run when it can't be decoded |

A step gives what was stored the first time too, and not what its work returned. So a run isn't replayed with another value than it first had, and a field that is lost is lost at once.

> [!WARNING]
> A workflow with a field tagged `queue:"model"` is stored with the whole model, and not with its ID as a job is.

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
<td>A nil pointer, slice, map, or interface encodes. A job that sets the first two fails without a report. What an interface is given in the call <a href="#a-job-that-the-worker-cant-read-back">is read</a>.</td>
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
<tr>
<td>

```go
type Sender interface{ Send(text string) error }

type SMTP struct{ Host string }

func (SMTP) Send(text string) error { return nil }

type Notify struct {
	UserID int64
	Sender Sender
}

func (Notify) Handle(ctx context.Context) error { return nil }

func notify(r *web.Request, sender Sender) {
	queue.Dispatch(r, Notify{
		UserID: 1,
		Sender: sender,
	})
}
```

</td>
<td>The sender may be nil, and then the job is read back. So may a pointer be, unless it is written as <code>&amp;SMTP{}</code>.</td>
</tr>
<tr>
<td>

```go
type Sender interface{ Send(text string) error }

type SMTP struct{ Host string }

func (SMTP) Send(text string) error { return nil }

type Notify struct {
	UserID int64
	Sender Sender
}

func (Notify) Handle(ctx context.Context) error { return nil }

job := Notify{UserID: 1, Sender: SMTP{}}
queue.Dispatch(r, job)
```

</td>
<td>Only what is written in the call is read, and not what a variable holds.</td>
</tr>
<tr>
<td>

```go
type Address struct{ City string }

type Audit struct{ Data any }

func (Audit) Handle(ctx context.Context) error { return nil }

queue.Dispatch(r, Audit{Data: Address{City: "Oslo"}})
```

</td>
<td>The worker gets a <code>map[string]any</code> in the field, without an error. It may be what the job reads.</td>
</tr>
<tr>
<td>

```go
type Level int

func (Level) MarshalJSON() ([]byte, error) {
	return []byte("3"), nil
}

type Alert struct{ Level Level }

func (Alert) Handle(ctx context.Context) error { return nil }

queue.Dispatch(r, Alert{})
```

</td>
<td>What <code>MarshalJSON</code> writes isn't known, and the type may decode it without a method.</td>
</tr>
<tr>
<td>

```go
type Sync struct {
	ID    int64
	queue string
}

func (Sync) Handle(ctx context.Context) error { return nil }

func (j Sync) JobOptions() queue.Options {
	return queue.Options{Queue: j.queue}
}

queue.Dispatch(r, Sync{ID: 1, queue: "slow"})
```

</td>
<td>The dispatch calls <code>JobOptions</code>, <code>UniqueID</code>, and <code>DebounceID</code> before it stores the job, so they can read the field.</td>
</tr>
<tr>
<td>

```go
type Sender interface{ Send(text string) error }

type Pick struct{}

func (w Pick) Handle(run *workflow.Run) error {
	_, err := run.Step("pick", w.sender)
	return err
}

func (w Pick) sender(ctx context.Context) (Sender, error) {
	return nil, nil
}
```

</td>
<td>Only the type of a step's result is read. The run fails once the step returns a value that isn't nil.</td>
</tr>
</tbody>
</table>

A job without a `Handle` method that the queue can call has no report here. The queue fails before it encodes one, and [`queuejob`](queues.md#queuejob) reports it. [`workflow`](queues.md#workflow) reports a workflow without one.

The cases are in the packages of [`testdata/json`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/json).

## How it is checked

| Check | What it shows |
| --- | --- |
| [Dispatches](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/oracle/json_test.go) | The oracle dispatches each case on an application that lists the job. One with a report must fail as the queue encodes it, at the type and for the reason that the report names. Each other must be dispatched and run. |
| [Random types](https://github.com/mpyw/laravel-go-lint/blob/main/internal/json/encode/encode_test.go) | Types made at random, and one for each rule, are given to `encoding/json/v2` with many values. When the analyzer finds a field, each value must fail, at that type and for that reason. When it finds none, the zero value must encode. So a Go version that changes a rule fails this check. |
| [Reading back](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/oracle/json_back_test.go) | The oracle runs each job and each workflow on an application that stores it and reads it back. One with a report must fail where the report says, or run without the field that it names. Each other must run whole. |
| [Random types, decoded](https://github.com/mpyw/laravel-go-lint/blob/main/internal/json/decode/decode_test.go) | The same as above for the types that can't be decoded: each value must encode, and then fail to decode at that type. |
| [Lean proofs](https://github.com/mpyw/laravel-go-lint/blob/main/proof/LaravelGoLint/Json/Encode.lean) | No value of a type that the analyzer reports can be encoded, and some value of each other type can. |
| [Controls](https://github.com/mpyw/laravel-go-lint/blob/main/scripts/controls.sh) | Each check above fails when a known bug is put in. |

The invariants are in [`INVARIANTS.md`](https://github.com/mpyw/laravel-go-lint/blob/main/proof/INVARIANTS.md), family Y.

## What is still planned

- A queued message value that can't encode
- A cache, HTTP, response, session, crypt, db, or feature value that can't encode

The plan is in [mpyw/laravel-go-lint#15](https://github.com/mpyw/laravel-go-lint/issues/15), which lists every planned check, in order of value.

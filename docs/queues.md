# Queues and workflows

The types of the jobs that `go.laravel.com/queue` is given, and of the workflows that `go.laravel.com/workflow` is given, are checked today, by one analyzer each. The framework looks up the methods of both by name while the program runs, so a type with a method that it can't find compiles.

| Analyzer | Reports |
| --- | --- |
| [`queuejob`](#queuejob) | A job that [fails each time it is dispatched](#a-job-that-the-queue-cant-run), since the queue finds no `Handle` method that it can call, and an [optional method](#a-method-that-the-queue-never-calls), such as `JobOptions`, that the queue never calls |
| [`workflow`](#workflow) | A workflow that [stops the boot or fails each start](#a-workflow-that-the-framework-cant-run), since the framework finds no `Handle` method that it can call, and an [optional method](#a-method-that-the-framework-never-calls), such as `WorkflowOptions`, that the framework never calls |

## What it reports

In the examples, `r` is a `*web.Request`, and `s` is the `*schedule.Schedule` that a schedule function gets.

### queuejob

A Go value has only the methods with a value receiver, and a pointer has them all. The queue reads the methods of what it is given, so `jobs.SendMail{}` lacks each method of `func (j *SendMail)`. The compiler says nothing, since a job is an `any`.

#### A job that the queue can't run

What the framework says depends on `laravel.Options.Jobs`. When the job isn't there, each dispatch returns an error that says to add it. When it is, the application doesn't boot. A callback boots, and each dispatch fails. The report holds in each case, so it is in the analyzer's own words.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
type SendMail struct{ To string }

func (j *SendMail) Handle(ctx context.Context) error { return nil }

queue.Dispatch(r, SendMail{To: "a@example.com"})
```

</td>
<td><code>every dispatch of requests.SendMail fails, since its Handle method has a pointer receiver and the job is a value: give the method a value receiver, or list and dispatch a pointer</code></td>
</tr>
<tr>
<td>

```go
type ImportChunk struct{ From, To int }

func (j *ImportChunk) Handle(ctx context.Context) error { return nil }

queue.NewBatch([]ImportChunk{{From: 1, To: 100}}).Dispatch(r)
```

</td>
<td><code>every dispatch of requests.ImportChunk fails, since its Handle method has a pointer receiver and the job is a value: give the method a value receiver, or list and dispatch a pointer</code></td>
</tr>
<tr>
<td>

```go
type SendDigest struct{}

func (j *SendDigest) Handle(ctx context.Context) error { return nil }

s.Job(SendDigest{}).Daily()
```

</td>
<td><code>every dispatch of requests.SendDigest fails, since its Handle method has a pointer receiver and the job is a value: give the method a value receiver, or list and dispatch a pointer</code></td>
</tr>
<tr>
<td>

```go
type Paid struct{ OrderID int64 }

type SendReceipt struct{ OrderID int64 }

func (j *SendReceipt) Handle(ctx context.Context) error { return nil }

func queueReceipt(p Paid) SendReceipt { return SendReceipt{OrderID: p.OrderID} }

laravel.ListenQueued(queueReceipt)
```

</td>
<td><code>every dispatch of requests.SendReceipt fails, since its Handle method has a pointer receiver and the job is a value: give the method a value receiver</code></td>
</tr>
<tr>
<td>

```go
type Cleanup struct{}

func (Cleanup) Handle() error { return nil }

queue.Dispatch(r, Cleanup{})
```

</td>
<td><code>every dispatch of requests.Cleanup fails, since its Handle method has the wrong signature: it takes (ctx context.Context) and returns an error</code></td>
</tr>
<tr>
<td>

```go
type User struct{ ID int64 }

queue.Dispatch(r, User{ID: 1})
```

</td>
<td><code>every dispatch of requests.User fails, since it isn't a job: give it a method Handle(ctx context.Context) error</code></td>
</tr>
<tr>
<td>

```go
type ImportFinished struct{}

func (ImportFinished) Then(ctx context.Context) error { return nil }

queue.Dispatch(r, ImportFinished{})
```

</td>
<td><code>every dispatch of requests.ImportFinished fails, since it is a callback, not a job: give it to a batch's Then, Catch, or Finally, or a chain's Catch</code></td>
</tr>
<tr>
<td>

```go
type Resize struct{ ID int64 }

func (Resize) Handle(ctx context.Context) error { return nil }

queue.Dispatch(r, []Resize{{ID: 1}, {ID: 2}})
```

</td>
<td><code>every dispatch of []requests.Resize fails, since a slice isn't a job: dispatch each job in it</code></td>
</tr>
<tr>
<td>

```go
type Resize struct{ ID int64 }

func (Resize) Handle(ctx context.Context) error { return nil }

type Resizes []Resize

queue.Bulk(r, Resizes{{ID: 1}, {ID: 2}})
```

</td>
<td><code>every dispatch of requests.Resizes fails, since the queue takes a slice as the jobs in it only when its type has no name: convert it to one such as []jobs.ProcessPodcast</code></td>
</tr>
</tbody>
</table>

The analyzer reads the jobs given to these:

| Package | Functions |
| --- | --- |
| `queue` | `Dispatch`, `DispatchSync`, `Bulk`, `NewChain`, and `NewBatch`, the same methods of a `*queue.Queue` and of what `queue.OnQueue` and the like return, a chain's `Then`, and `PrependToChain`, `AppendToChain`, and `AddToBatch` of a `*queue.Attempt` |
| `schedule` | `Job` of the `*schedule.Schedule` that a function gets |
| `laravel` | `ListenQueued`, whose job is what its function returns |

A job that the queue can run may still fail each dispatch, when JSON can't hold one of its fields, such as a `time.Duration`. [`jsonvalue`](json.md#jsonvalue) reports that.

`Bulk`, chains, and batches take a slice such as `[]jobs.ImportChunk` as the jobs in it. They do so only when the slice's type has no name: a `type Chunks []ImportChunk` is one value, and no job.

#### A method that the queue never calls

These methods are optional, so the framework says nothing when a value lacks one. The job runs as if it weren't there.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
type ProcessPodcast struct{ ID int64 }

func (j ProcessPodcast) Handle(ctx context.Context) error { return nil }

func (j *ProcessPodcast) JobOptions() queue.Options {
	return queue.Options{Tries: 5}
}

queue.Dispatch(r, ProcessPodcast{ID: 1})
```

</td>
<td><code>the queue never calls the JobOptions method of requests.ProcessPodcast, since it has a pointer receiver and the job is a value, so the job gets the default options, such as a single try: give the method a value receiver, or list and dispatch a pointer</code></td>
</tr>
<tr>
<td>

```go
type SyncContacts struct{}

func (SyncContacts) Handle(ctx context.Context) error { return nil }

func (*SyncContacts) Middleware() []queue.Middleware { return nil }

func options() laravel.Options {
	return laravel.Options{Jobs: []any{SyncContacts{}}}
}
```

</td>
<td><code>the queue never calls the Middleware method of requests.SyncContacts, since it has a pointer receiver and the job is a value, so the job runs without its middleware: give the method a value receiver, or list and dispatch a pointer</code></td>
</tr>
<tr>
<td>

```go
type Notifies struct{}

func (*Notifies) Failed(ctx context.Context, err error) error { return nil }

type Charge struct{ Notifies }

func (Charge) Handle(ctx context.Context) error { return nil }

queue.Dispatch(r, Charge{})
```

</td>
<td><code>the queue never calls the Failed method of requests.Charge, since it has a pointer receiver and the job is a value, so nothing runs when the job fails for good: give the method a value receiver, or list and dispatch a pointer</code></td>
</tr>
<tr>
<td>

```go
type Charge struct{}

func (Charge) Handle(ctx context.Context) error { return nil }

func (*Charge) JobName() string { return "billing.charge" }

queue.Dispatch(r, Charge{})
```

</td>
<td><code>the queue never calls the JobName method of requests.Charge, since it has a pointer receiver and the job is a value, so the job is stored under the name of its type: give the method a value receiver, or list and dispatch a pointer</code></td>
</tr>
<tr>
<td>

```go
type UpdateIndex struct{ ProductID string }

func (UpdateIndex) Handle(ctx context.Context) error { return nil }

func (UpdateIndex) JobOptions() queue.Options {
	return queue.Options{Unique: true}
}

func (j *UpdateIndex) UniqueID() string { return j.ProductID }

queue.Dispatch(r, UpdateIndex{ProductID: "1"})
```

</td>
<td><code>the queue never calls the UniqueID method of requests.UpdateIndex, since it has a pointer receiver and the job is a value, so a unique job has one lock for all its values: give the method a value receiver, or list and dispatch a pointer</code></td>
</tr>
<tr>
<td>

```go
type UpdateIndex struct{ PostID string }

func (UpdateIndex) Handle(ctx context.Context) error { return nil }

func (UpdateIndex) JobOptions() queue.Options {
	return queue.Options{DebounceFor: 30 * time.Second}
}

func (j *UpdateIndex) DebounceID() string { return j.PostID }

queue.Dispatch(r, UpdateIndex{PostID: "1"})
```

</td>
<td><code>the queue never calls the DebounceID method of requests.UpdateIndex, since it has a pointer receiver and the job is a value, so a debounced job gives way to the next one with any values: give the method a value receiver, or list and dispatch a pointer</code></td>
</tr>
</tbody>
</table>

Besides the calls above, the analyzer reads a job that is only listed, in `laravel.Options{Jobs: []any{...}}` or `(*laravel.Registrar).Jobs`. Each method has one report in a package, at the first value of its type.

A pointer has all the methods, so it is the other fix. The queue tells a pointer from a value, so then list `&jobs.ProcessPodcast{}` in `laravel.Options.Jobs` too, and dispatch a pointer everywhere.

> [!WARNING]
> A pointer is no fix for the job of `laravel.ListenQueued`. The listener lists the job itself, as a nil pointer, and the boot calls `JobName` and `JobOptions` on it. It panics when one of them has a value receiver, or reads a field. So a report on such a job suggests only the value receiver.

A `UniqueID` or a `DebounceID` counts only when `JobOptions` sets `Unique` or `UniqueFor`, or `DebounceFor`. The analyzer reads the options when the same package declares `JobOptions` and it returns a literal. When it can't read them, the method is reported all the same.

### workflow

The framework finds a workflow's methods as the queue finds a job's: `workflows.Checkout{}` lacks each method of `func (w *Checkout)`.

#### A workflow that the framework can't run

`laravel.New` refuses to boot with such a type in its list, and the report on the list is the framework's error. A `Handle` with a pointer receiver on a value has the words of a missing one, since the framework doesn't find it.

A start of such a type fails whether or not the application lists it. When it doesn't, the error says only to list the type. So the report on a start says why in the analyzer's own words.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
type OnboardUser struct{ UserID int64 }

func (w *OnboardUser) Handle(run *workflow.Run) error { return nil }

func options() laravel.Options {
	return laravel.Options{Workflows: []any{OnboardUser{}}}
}
```

</td>
<td><code>requests.OnboardUser isn't a workflow: give it a method Handle(run *workflow.Run) error</code></td>
</tr>
<tr>
<td>

```go
type OnboardUser struct{ UserID int64 }

func (w *OnboardUser) Handle(run *workflow.Run) error { return nil }

workflow.Start(r, OnboardUser{UserID: 1})
```

</td>
<td><code>every start of requests.OnboardUser fails, since its Handle method has a pointer receiver and the workflow is a value: give the method a value receiver, or list and start a pointer</code></td>
</tr>
<tr>
<td>

```go
type Checkout struct{ OrderID int64 }

func (Checkout) Handle(ctx context.Context) error { return nil }

func options() laravel.Options {
	return laravel.Options{Workflows: []any{Checkout{}}}
}
```

</td>
<td><code>the method requests.Checkout.Handle has the wrong signature: it takes (run *workflow.Run) and returns an error, or a value and an error</code></td>
</tr>
<tr>
<td>

```go
type Checkout struct{ OrderID int64 }

func (Checkout) Handle(ctx context.Context) error { return nil }

workflow.StartOnce(r, "orders.1", Checkout{OrderID: 1})
```

</td>
<td><code>every start of requests.Checkout fails, since its Handle method has the wrong signature: it takes (run *workflow.Run) and returns an error, or a value and an error</code></td>
</tr>
<tr>
<td>

```go
type Order struct{ ID int64 }

workflow.OnQueue("orders").Start(r, Order{ID: 1})
```

</td>
<td><code>every start of requests.Order fails, since it isn't a workflow: give it a method Handle(run *workflow.Run) error</code></td>
</tr>
<tr>
<td>

```go
type Checkout struct{}

func (Checkout) Handle(run *workflow.Run) error { return nil }

func (Checkout) Failed(err error) error { return nil }

func options() laravel.Options {
	return laravel.Options{Workflows: []any{Checkout{}}}
}
```

</td>
<td><code>the method requests.Checkout.Failed has the wrong signature: it takes (ctx context.Context, err error) and returns an error</code></td>
</tr>
<tr>
<td>

```go
type Checkout struct{}

func (Checkout) Handle(run *workflow.Run) error { return nil }

func (Checkout) Failed(err error) error { return nil }

workflow.Start(r, Checkout{})
```

</td>
<td><code>every start of requests.Checkout fails, since its Failed method has the wrong signature: it takes (ctx context.Context, err error) and returns an error</code></td>
</tr>
<tr>
<td>

```go
func options() laravel.Options {
	return laravel.Options{Workflows: []any{nil}}
}
```

</td>
<td><code>a workflow is nil: list a value of each workflow type, such as workflows.OnboardUser{}</code></td>
</tr>
</tbody>
</table>

The analyzer reads the workflows given to these:

| Package | Functions and fields |
| --- | --- |
| `workflow` | `Start` and `StartOnce`, and the same methods of what `workflow.OnQueue` and the like return |
| `laravel` | A list written in `laravel.Options{Workflows: []any{...}}`, and `(*laravel.Registrar).Workflows` |

#### A method that the framework never calls

The framework says nothing when a value lacks one of these. The workflow runs as if the method weren't there.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
type Checkout struct{ OrderID int64 }

func (Checkout) Handle(run *workflow.Run) error { return nil }

func (*Checkout) WorkflowOptions() workflow.Options {
	return workflow.Options{Queue: "workflows"}
}

workflow.Start(r, Checkout{OrderID: 1})
```

</td>
<td><code>the framework never calls the WorkflowOptions method of requests.Checkout, since it has a pointer receiver and the workflow is a value, so the workflow gets the default options, without a queue of its own: give the method a value receiver, or list and start a pointer</code></td>
</tr>
<tr>
<td>

```go
type Checkout struct{}

func (Checkout) Handle(run *workflow.Run) error { return nil }

func (*Checkout) WorkflowName() string { return "orders.checkout" }

func options() laravel.Options {
	return laravel.Options{Workflows: []any{Checkout{}}}
}
```

</td>
<td><code>the framework never calls the WorkflowName method of requests.Checkout, since it has a pointer receiver and the workflow is a value, so its runs are stored under the name of its type: give the method a value receiver, or list and start a pointer</code></td>
</tr>
<tr>
<td>

```go
type Checkout struct{ OrderID int64 }

func (Checkout) Handle(run *workflow.Run) error { return nil }

func (w *Checkout) Failed(ctx context.Context, err error) error { return nil }

workflow.StartOnce(r, "orders.1", Checkout{OrderID: 1})
```

</td>
<td><code>the framework never calls the Failed method of requests.Checkout, since it has a pointer receiver and the workflow is a value, so nothing of its own runs when a run fails for good: give the method a value receiver, or list and start a pointer</code></td>
</tr>
</tbody>
</table>

Each method has one report in a package, at the first value of its type. A pointer is the other fix, as for a job: list `&workflows.Checkout{}`, and start a pointer everywhere.

> [!WARNING]
> Once the framework calls a `WorkflowName`, the workflow has another name. The unfinished runs that were saved under the name of its type then fail, since the application no longer knows a workflow of that name.

> [!NOTE]
> A type has one `Handle` method, so it is a job or a workflow, and never both. A workflow given to `queue.Dispatch` is `queuejob`'s to report, and a job given to `workflow.Start` is `workflow`'s. Both read `Failed`, which has one signature for jobs and workflows, and each only on its own.

## When it stays silent

### Silent cases of `queuejob`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
type SendMail struct{ To string }

func (j *SendMail) Handle(ctx context.Context) error { return nil }

func (j *SendMail) JobOptions() queue.Options { return queue.Options{Tries: 5} }

queue.Dispatch(r, &SendMail{To: "a@example.com"})
```

</td>
<td>A pointer has the methods of both receivers.</td>
</tr>
<tr>
<td>

```go
type SendMail struct{ To string }

func (j *SendMail) Handle(ctx context.Context) error { return nil }

func send(ctx context.Context, job any) error {
	_, err := queue.Dispatch(ctx, job)
	return err
}

send(r, SendMail{})
```

</td>
<td>The job is in an interface, or of a type parameter, so its type isn't known where it is dispatched.</td>
</tr>
<tr>
<td>

```go
type SendMail struct{ To string }

func (SendMail) Handle(ctx context.Context) error { return nil }

queue.Dispatch(r, SendMail{})
```

</td>
<td>The analyzer doesn't know whether <code>laravel.Options.Jobs</code> has the job, or has it as a pointer. A dispatch of one that isn't there fails.</td>
</tr>
<tr>
<td>

```go
type Import struct{}

func (Import) Handle(ctx context.Context) error { return nil }

type ImportFinished struct{}

func (ImportFinished) Then(ctx context.Context) error { return nil }

queue.NewBatch(Import{}).Then(ImportFinished{}).Dispatch(r)
```

</td>
<td>A callback is no job. Only <a href="json.md#jsonvalue"><code>jsonvalue</code></a> reads the callbacks of a batch or a chain.</td>
</tr>
<tr>
<td>

```go
type SendMail struct{}

func (SendMail) Handle(ctx context.Context) error { return nil }

func (*SendMail) JobOptions() queue.Options { return queue.Options{Tries: 5} }

var All = []any{SendMail{}}

func options() laravel.Options {
	return laravel.Options{Jobs: All}
}
```

</td>
<td>A list in a variable isn't followed. A dispatch of the job is reported.</td>
</tr>
<tr>
<td>

```go
type SendMail struct{}

func (*SendMail) Handle(ctx context.Context) error { return nil }

func (*SendMail) Failed(ctx context.Context, err error) error { return nil }

func options() (o laravel.Options) {
	o.Jobs = []any{SendMail{}}
	return o
}
```

</td>
<td>Only a list in a <code>laravel.Options{...}</code> literal is read, not one that is assigned to the field, or one in a literal without its type, as in <code>[]*laravel.Options{{...}}</code>. A dispatch of the job is reported.</td>
</tr>
<tr>
<td>

```go
type SendMail struct{}

func (SendMail) Handle(ctx context.Context) error { return nil }

func (*SendMail) Failed(err error) error { return nil }

queue.Dispatch(r, SendMail{})
```

</td>
<td>The method has another signature than the one the queue calls, which is another mistake: with a value receiver it would stop the boot.</td>
</tr>
<tr>
<td>

```go
type SendMail struct{}

func (SendMail) Handle(ctx context.Context) error { return nil }

func (*SendMail) UniqueID() string { return "mail" }

queue.Dispatch(r, SendMail{})
```

</td>
<td>Only the options make a job unique, and this one has none. A <code>JobOptions</code> that returns a literal without <code>Unique</code> and <code>UniqueFor</code> is the same.</td>
</tr>
<tr>
<td>

```go
type SendMail struct{}

func (*SendMail) Handle(ctx context.Context) error { return nil }

schedule.New(schedule.Config{}).Job(SendMail{})
```

</td>
<td>A schedule that a test makes may dispatch its jobs in any way.</td>
</tr>
<tr>
<td>

```go
type SendMail struct{}

func (*SendMail) Handle(ctx context.Context) error { return nil }

func (*SendMail) JobOptions() queue.Options { return queue.Options{Tries: 5} }

(&SendMail{}).Handle(r)
```

</td>
<td>Nothing gives the job to the queue as a value.</td>
</tr>
</tbody>
</table>

The cases are in [`handle.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/queue/handle/handle.go) and [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/queue/handle/unsure.go) for jobs that can't run, and in [`optional.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/queue/optional/optional.go) and [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/queue/optional/unsure.go) for optional methods.

### Silent cases of `workflow`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
type Checkout struct{ OrderID int64 }

func (w *Checkout) Handle(run *workflow.Run) error { return nil }

func (w *Checkout) WorkflowName() string { return "orders.checkout" }

workflow.Start(r, &Checkout{OrderID: 1})
```

</td>
<td>A pointer has the methods of both receivers.</td>
</tr>
<tr>
<td>

```go
type Checkout struct{}

func (*Checkout) Handle(run *workflow.Run) error { return nil }

func start(ctx context.Context, w any) error {
	_, err := workflow.Start(ctx, w)
	return err
}

start(r, Checkout{})
```

</td>
<td>The workflow is in an interface, or of a type parameter, so its type isn't known where it is started.</td>
</tr>
<tr>
<td>

```go
type Checkout struct{}

func (Checkout) Handle(run *workflow.Run) error { return nil }

workflow.Start(r, Checkout{})
```

</td>
<td>The analyzer doesn't know whether <code>laravel.Options.Workflows</code> has the workflow, or has it as a pointer. A start of one that isn't there fails.</td>
</tr>
<tr>
<td>

```go
type Checkout struct{}

func (*Checkout) Handle(run *workflow.Run) error { return nil }

var All = []any{Checkout{}}

func options() laravel.Options {
	return laravel.Options{Workflows: All}
}
```

</td>
<td>A list in a variable isn't followed. A start of the workflow is reported.</td>
</tr>
<tr>
<td>

```go
type Checkout struct{}

func (*Checkout) Handle(run *workflow.Run) error { return nil }

func (*Checkout) Failed(ctx context.Context, err error) error { return nil }

func options() (o laravel.Options) {
	o.Workflows = []any{Checkout{}}
	return o
}
```

</td>
<td>Only a list in a <code>laravel.Options{...}</code> literal is read, not one that is assigned to the field, or one in a literal without its type, as in <code>[]*laravel.Options{{...}}</code>. A start of the workflow is reported.</td>
</tr>
<tr>
<td>

```go
type Checkout struct{}

func (Checkout) Handle(run *workflow.Run) error { return nil }

func (*Checkout) Failed(err error) error { return nil }

workflow.Start(r, Checkout{})
```

</td>
<td>The framework doesn't find the method, so the workflow runs. With the framework's signature it would be reported, and with a value receiver it would stop the boot.</td>
</tr>
<tr>
<td>

```go
type Checkout struct{}

func (Checkout) Handle(run *workflow.Run) error { return nil }

func (Checkout) WorkflowName() string { return "" }

workflow.Start(r, Checkout{})
```

</td>
<td>An empty name stops the boot too. It isn't checked yet.</td>
</tr>
</tbody>
</table>

The cases are in [`listed`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/listed) and [`started`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/started) for workflows that can't run, and in [`uncalled`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/uncalled) for optional methods, each with an `unsure.go`.

## How it is checked

| Check | What it shows |
| --- | --- |
| [Jobs that can't run](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/handle) | The oracle dispatches each on an application that doesn't list it, and on one that does. Both must fail with an error of its type. Each case without a report must be dispatched and run. |
| [Listed workflows that can't run](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/listed) | The oracle boots an application with each. It must fail with the words of the report, whole, and boot in each case without one. |
| [Starts of workflows that can't run](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/started) | The oracle starts each on an application that doesn't list it, and boots one that does. Both must fail with an error of its type. Each case without a report must start. |
| Optional methods, of [jobs](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/optional) and [workflows](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/uncalled) | The oracle runs each job and each workflow. The framework must call every optional method that the type or its pointer has, but for those with a report. |
| [The functions that take jobs and workflows](https://github.com/mpyw/laravel-go-lint/blob/main/internal/queue/dispatch/dispatch_test.go) | The analyzers read every exported function of `queue`, `schedule`, `workflow`, and the root package with a parameter for jobs or workflows, but for `(*queue.Queue).Attempt`, which runs a job in a test, and `(*workflow.Workflows).Save`, which saves a run for one. They don't read the packages for tests either, such as `workflowtest.Start`, which starts a workflow. |
| [Controls](https://github.com/mpyw/laravel-go-lint/blob/main/scripts/controls.sh) | Each check above fails when a known bug is put in. |

The invariants are in [`INVARIANTS.md`](https://github.com/mpyw/laravel-go-lint/blob/main/proof/INVARIANTS.md), family J.

## What is still planned

- A listed job type that stops the boot, such as one whose `Failed` or `Middleware` has the wrong signature, and two listed types with one name
- A job that is listed as a value and dispatched as a pointer, or the reverse, in one package
- A workflow whose `WorkflowName` returns an empty string, and two listed workflows with one name
- A workflow that reaches one step, sleep, wait, or inbox name twice
- Chains and batches nested in a way that the queue refuses, and callbacks without the method that their place calls
- `queue:"model"` tags that the queue refuses, and a dispatched model without an ID

The plan is in [mpyw/laravel-go-lint#12](https://github.com/mpyw/laravel-go-lint/issues/12), which lists every planned check, in order of value.

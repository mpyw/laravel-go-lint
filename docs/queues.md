# Queues and workflows

The types of the jobs that `go.laravel.com/queue` is given, and of the workflows that `go.laravel.com/workflow` is given, are checked today, by one analyzer each, and so are the names of a workflow's steps. The framework looks up the methods of both by name while the program runs, so a type with a method that it can't find compiles.

| Analyzer | Reports |
| --- | --- |
| [`queuejob`](#queuejob) | A job that [fails each time it is dispatched](#a-job-that-the-queue-cant-run), since the queue finds no `Handle` method that it can call, a [listed job](#a-listed-job-that-stops-the-boot) that stops the boot, and an [optional method](#a-method-that-the-queue-never-calls), such as `JobOptions`, that the queue never calls, a job that is [listed as a value and dispatched as a pointer](#a-job-in-a-form-that-the-application-doesnt-know), or the other way round, one that [asks to run again and never does](#a-job-that-never-runs-again), [options](#options-that-only-matter-to-a-job-that-runs-again), such as a `Backoff`, that do nothing for a job with a single try, a [callback that never runs](#a-callback-that-never-runs), such as a job given to a chain's `Catch`, and a [chain or a batch](#a-chain-or-a-batch-where-the-queue-takes-none) that a chain, a batch, or the schedule can't take |
| [`workflow`](#workflow) | A workflow that [stops the boot or fails each start](#a-workflow-that-the-framework-cant-run), since the framework finds no `Handle` method that it can call, a [step, sleep, or wait](#a-name-that-a-workflow-reaches-twice) that fails each run, since its name is used twice, a [sleep or a token](#a-sleep-while-a-task-is-outstanding) that fails it, since a task of `run.Go` is outstanding, a [`workflow.CurrentStep` of the run](#a-step-that-asks-the-run), which panics, a [`queue:"model"` tag](#a-model-that-a-workflow-stores-whole), which does nothing on a workflow, [mail or an increment that runs again](#work-that-runs-again), an [optional method](#a-method-that-the-framework-never-calls), such as `WorkflowOptions`, that the framework never calls, and a workflow that is [listed as a value and started as a pointer](#a-workflow-in-a-form-that-the-application-doesnt-know), or the other way round |

## What it reports

In the examples, `r` is a `*web.Request`, and `s` is the `*schedule.Schedule` that a schedule function gets. `deliver` is a function of the package.

Each example is a diff. The code with the `-` lines has the report, and the code with the `+` lines has none.

### queuejob

A Go value has only the methods with a value receiver, and a pointer has them all. The queue reads the methods of what it is given, so `jobs.SendMail{}` lacks each method of `func (j *SendMail)`. The compiler says nothing, since a job is an `any`.

#### A job that the queue can't run

What the framework says depends on `laravel.Options.Jobs`. When the job isn't there, each dispatch returns an error that says to add it. When it is, the application doesn't boot. A callback boots, and each dispatch fails. The report holds in each case, so it is in the analyzer's own words.

Two fixes are right for a `Handle` with a pointer receiver. The examples give it a value receiver. The other is a pointer in both places: list `&jobs.SendMail{}`, and dispatch one. It is no fix for the job of `laravel.ListenQueued`, as [explained below](#a-method-that-the-queue-never-calls).

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type SendMail struct{ To string }

-func (j *SendMail) Handle(ctx context.Context) error { return nil }
+func (j SendMail) Handle(ctx context.Context) error { return nil }

 queue.Dispatch(r, SendMail{To: "a@example.com"})
```

</td>
<td><code>every dispatch of requests.SendMail fails, since its Handle method has a pointer receiver and the job is a value: give the method a value receiver, or list and dispatch a pointer</code></td>
</tr>
<tr>
<td>

```diff
 type ImportChunk struct{ From, To int }

-func (j *ImportChunk) Handle(ctx context.Context) error {
+func (j ImportChunk) Handle(ctx context.Context) error {
 	return nil
 }

 chunks := []ImportChunk{{From: 1, To: 100}}
 queue.NewBatch(chunks).Dispatch(r)
```

</td>
<td><code>every dispatch of requests.ImportChunk fails, since its Handle method has a pointer receiver and the job is a value: give the method a value receiver, or list and dispatch a pointer</code></td>
</tr>
<tr>
<td>

```diff
 type SendDigest struct{}

-func (j *SendDigest) Handle(ctx context.Context) error { return nil }
+func (j SendDigest) Handle(ctx context.Context) error { return nil }

 s.Job(SendDigest{}).Daily()
```

</td>
<td><code>every dispatch of requests.SendDigest fails, since its Handle method has a pointer receiver and the job is a value: give the method a value receiver, or list and dispatch a pointer</code></td>
</tr>
<tr>
<td>

```diff
 type Paid struct{ OrderID int64 }

 type SendReceipt struct{ OrderID int64 }

-func (j *SendReceipt) Handle(ctx context.Context) error {
+func (j SendReceipt) Handle(ctx context.Context) error {
 	return nil
 }

 func queueReceipt(p Paid) SendReceipt {
 	return SendReceipt{OrderID: p.OrderID}
 }

 laravel.ListenQueued(queueReceipt)
```

</td>
<td><code>every dispatch of requests.SendReceipt fails, since its Handle method has a pointer receiver and the job is a value: give the method a value receiver</code></td>
</tr>
<tr>
<td>

```diff
 type Cleanup struct{}

-func (Cleanup) Handle() error { return nil }
+func (Cleanup) Handle(ctx context.Context) error { return nil }

 queue.Dispatch(r, Cleanup{})
```

</td>
<td><code>every dispatch of requests.Cleanup fails, since its Handle method has another signature than the queue's: declare it as Handle(ctx context.Context) error</code></td>
</tr>
<tr>
<td>

```diff
 type User struct{ ID int64 }

+type Welcome struct{ UserID int64 }
+
+func (Welcome) Handle(ctx context.Context) error { return nil }
+
-queue.Dispatch(r, User{ID: 1})
+queue.Dispatch(r, Welcome{UserID: 1})
```

</td>
<td><code>every dispatch of requests.User fails, since it isn't a job: give it a method Handle(ctx context.Context) error</code></td>
</tr>
<tr>
<td>

```diff
 type Import struct{}

 func (Import) Handle(ctx context.Context) error { return nil }

 type ImportFinished struct{}

 func (ImportFinished) Then(ctx context.Context) error {
 	return nil
 }

-queue.Dispatch(r, ImportFinished{})
+queue.NewBatch(Import{}).Then(ImportFinished{}).Dispatch(r)
```

</td>
<td><code>every dispatch of requests.ImportFinished fails, since it is a callback, not a job: give it to a batch's Then, Catch, or Finally, or a chain's Catch</code></td>
</tr>
<tr>
<td>

```diff
 type Checkout struct{ OrderID int64 }

 func (Checkout) Handle(run *workflow.Run) error { return nil }

-queue.Dispatch(r, Checkout{OrderID: 1})
+workflow.Start(r, Checkout{OrderID: 1})
```

</td>
<td><code>every dispatch of requests.Checkout fails, since its Handle method is a workflow's: start it with workflow.Start, or declare it as Handle(ctx context.Context) error</code></td>
</tr>
<tr>
<td>

```diff
 type Resize struct{ ID int64 }

 func (Resize) Handle(ctx context.Context) error { return nil }

-queue.Dispatch(r, []Resize{{ID: 1}, {ID: 2}})
+queue.Bulk(r, []Resize{{ID: 1}, {ID: 2}})
```

</td>
<td><code>every dispatch of []requests.Resize fails, since a slice isn't a job: dispatch each job in it</code></td>
</tr>
<tr>
<td>

```diff
 type Resize struct{ ID int64 }

 func (Resize) Handle(ctx context.Context) error { return nil }

 type Resizes []Resize

 resizes := Resizes{{ID: 1}, {ID: 2}}
-queue.Bulk(r, resizes)
+queue.Bulk(r, []Resize(resizes))
```

</td>
<td><code>every dispatch of requests.Resizes fails, since the queue takes a slice as the jobs in it only when its type has no name: convert it to []requests.Resize</code></td>
</tr>
</tbody>
</table>

A model is no job. Give a job the model's ID, as `Welcome` has it.

The analyzer reads the jobs given to these:

| Package | Functions |
| --- | --- |
| `queue` | `Dispatch`, `DispatchSync`, `Bulk`, `NewChain`, and `NewBatch`, the same methods of a `*queue.Queue` and of what `queue.OnQueue` and the like return, a chain's `Then`, and `PrependToChain`, `AppendToChain`, and `AddToBatch` of a `*queue.Attempt` |
| `schedule` | `Job` of the `*schedule.Schedule` that a function gets |
| `laravel` | `ListenQueued`, whose job is what its function returns |

A job that the queue can run may still fail each dispatch, when JSON can't hold one of its fields, such as a `time.Duration`. [`jsontype`](json.md#jsontype) reports that.

`Bulk`, chains, and batches take a slice such as `[]jobs.ImportChunk` as the jobs in it. They do so only when the slice's type has no name: a `type Chunks []ImportChunk` is one value, and no job.

#### A listed job that stops the boot

`laravel.New` refuses to boot with such a type in its list, and the report is the framework's error. A type with several of the mistakes below has a report for each, as the framework gives an error for each. Some other mistakes stop the boot and aren't checked yet: an empty `JobName`, a `queue` tag that the queue refuses, a negative `UniqueFor`, and a `MaxWait` shorter than `DebounceFor`.

After "it takes" stands the signature that the framework wants, not the one that the method has. A `Handle` with a pointer receiver on a value has the words of a missing one, since the framework doesn't find it. So the report ends with a hint of the linter's, in parentheses, that says what to change.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type SendMail struct{ To string }

-func (j *SendMail) Handle(ctx context.Context) error { return nil }
+func (j SendMail) Handle(ctx context.Context) error { return nil }

 func options() laravel.Options {
 	return laravel.Options{Jobs: []any{SendMail{}}}
 }
```

</td>
<td><code>requests.SendMail isn't a job or a callback: give it a method Handle(ctx context.Context) error (its Handle method has a pointer receiver: give the method a value receiver, or list and dispatch a pointer)</code></td>
</tr>
<tr>
<td>

```diff
 type SendMail struct{}

 func (SendMail) Handle(ctx context.Context) error { return nil }

-func (SendMail) Failed(err error) error { return nil }
+func (SendMail) Failed(ctx context.Context, err error) error {
+	return nil
+}

 var All = []any{SendMail{}}

 func options() laravel.Options {
 	return laravel.Options{Jobs: All}
 }
```

</td>
<td><code>the method requests.SendMail.Failed has the wrong signature: it takes (ctx context.Context, err error) and returns an error (declare it as Failed(ctx context.Context, err error) error)</code></td>
</tr>
<tr>
<td>

```diff
 type SyncContacts struct{}

 func (SyncContacts) Handle(ctx context.Context) error { return nil }

-func (SyncContacts) Middleware(ctx context.Context) []queue.Middleware {
+func (SyncContacts) Middleware() []queue.Middleware {
 	return nil
 }

 func options() laravel.Options {
 	return laravel.Options{Jobs: []any{SyncContacts{}}}
 }
```

</td>
<td><code>the method requests.SyncContacts.Middleware has the wrong signature: it takes no arguments and returns []queue.Middleware (declare it as Middleware() []queue.Middleware)</code></td>
</tr>
<tr>
<td>

```diff
 type UpdateIndex struct{ ID int64 }

 func (UpdateIndex) Handle(ctx context.Context) error { return nil }

-func (j UpdateIndex) UniqueID() int64 { return j.ID }
+func (j UpdateIndex) UniqueID() string {
+	return strconv.FormatInt(j.ID, 10)
+}

 func options() laravel.Options {
 	return laravel.Options{Jobs: []any{UpdateIndex{}}}
 }
```

</td>
<td><code>the method requests.UpdateIndex.UniqueID has the wrong signature: it takes no arguments and returns a string (declare it as UniqueID() string)</code></td>
</tr>
<tr>
<td>

```diff
 type ImportFailed struct{}

-func (ImportFailed) Catch(ctx context.Context) error {
+func (ImportFailed) Catch(ctx context.Context, err error) error {
 	return nil
 }

 func options() laravel.Options {
 	return laravel.Options{Jobs: []any{ImportFailed{}}}
 }
```

</td>
<td><code>the method requests.ImportFailed.Catch has the wrong signature: it takes (ctx context.Context, err error) or (ctx context.Context, batch *queue.Batch, err error) and returns an error (declare it as Catch(ctx context.Context, err error) error)</code></td>
</tr>
<tr>
<td>

```diff
 type Import struct{}

 func (Import) Handle(ctx context.Context) error { return nil }

-func (Import) Finally(ctx context.Context) error { return nil }
+type ImportEnded struct{}
+
+func (ImportEnded) Finally(ctx context.Context) error {
+	return nil
+}

 func options() laravel.Options {
-	return laravel.Options{Jobs: []any{Import{}}}
+	return laravel.Options{Jobs: []any{Import{}, ImportEnded{}}}
 }
```

</td>
<td><code>requests.Import is a job and a callback: give its Then, Catch, or Finally to a type of its own</code></td>
</tr>
<tr>
<td>

```diff
 type UpdateIndex struct{}

 func (UpdateIndex) Handle(ctx context.Context) error { return nil }

 func (UpdateIndex) JobOptions() queue.Options {
-	return queue.Options{Unique: true, DebounceFor: 30 * time.Second}
+	return queue.Options{DebounceFor: 30 * time.Second}
 }

 func options() laravel.Options {
 	return laravel.Options{Jobs: []any{UpdateIndex{}}}
 }
```

</td>
<td><code>the job requests.UpdateIndex can't be both unique and debounced: choose Unique or UniqueFor to keep the first dispatch, or DebounceFor to keep the latest</code></td>
</tr>
<tr>
<td>

```diff
 type SendMail struct{ To string }

 func (SendMail) Handle(ctx context.Context) error { return nil }

 func options() laravel.Options {
-	return laravel.Options{Jobs: []any{nil}}
+	return laravel.Options{Jobs: []any{SendMail{}}}
 }
```

</td>
<td><code>a job is nil: list a value of each job type, such as jobs.ProcessPodcast{}</code></td>
</tr>
</tbody>
</table>

A callback needs a place in the list too. Give `ImportEnded` to the batch, as in `queue.NewBatch(Import{}).Finally(ImportEnded{})`.

A method called `Failed`, `Middleware`, or `UniqueID` that your package calls itself has a purpose of its own. Then the hint also says to rename it.

The analyzer reads these lists:

| List | Report at |
| --- | --- |
| A literal in `laravel.Options{Jobs: []any{...}}` | The value |
| The arguments of `(*laravel.Registrar).Jobs` | The value |
| A variable in `laravel.Options{Jobs: jobs.All}`, of any package, that starts as a literal and that its package doesn't change. A change in another package isn't seen | The variable, since the list may be in another package |
| The job of `laravel.ListenQueued`, which the listener lists itself | The function that makes it |

A job may be both listed and dispatched. When its `Handle` can't be called, the list has the framework's error, and [each dispatch](#a-job-that-the-queue-cant-run) says why in the analyzer's own words: a pointer has to go in both places. A mistake in another method has a report only where the job is listed. A job of `laravel.ListenQueued` has one report.

#### A method that the queue never calls

These methods are optional, so the framework says nothing when a value lacks one. The job runs as if it weren't there. It lacks one with a pointer receiver, and the framework doesn't find a `JobOptions` or a `DebounceID` with another signature than its own either.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type ProcessPodcast struct{ ID int64 }

 func (ProcessPodcast) Handle(ctx context.Context) error {
 	return nil
 }

-func (*ProcessPodcast) JobOptions() queue.Options {
+func (ProcessPodcast) JobOptions() queue.Options {
 	return queue.Options{Tries: 5}
 }

 queue.Dispatch(r, ProcessPodcast{ID: 1})
```

</td>
<td><code>the queue never calls the JobOptions method of requests.ProcessPodcast, since it has a pointer receiver and the job is a value, so the job gets the default options, such as a single try: give the method a value receiver, or list and dispatch a pointer</code></td>
</tr>
<tr>
<td>

```diff
 type SyncContacts struct{}

 func (SyncContacts) Handle(ctx context.Context) error { return nil }

-func (*SyncContacts) Middleware() []queue.Middleware {
+func (SyncContacts) Middleware() []queue.Middleware {
 	return nil
 }

 func options() laravel.Options {
 	return laravel.Options{Jobs: []any{SyncContacts{}}}
 }
```

</td>
<td><code>the queue never calls the Middleware method of requests.SyncContacts, since it has a pointer receiver and the job is a value, so the job runs without its middleware: give the method a value receiver, or list and dispatch a pointer</code></td>
</tr>
<tr>
<td>

```diff
 type Notifies struct{}

-func (*Notifies) Failed(ctx context.Context, err error) error {
+func (Notifies) Failed(ctx context.Context, err error) error {
 	return nil
 }

 type Charge struct{ Notifies }

 func (Charge) Handle(ctx context.Context) error { return nil }

 queue.Dispatch(r, Charge{})
```

</td>
<td><code>the queue never calls the Failed method of requests.Charge, since it has a pointer receiver and the job is a value, so nothing runs when the job fails for good: give the Failed method of requests.Notifies a value receiver, or list and dispatch a pointer</code></td>
</tr>
<tr>
<td>

```diff
 type Charge struct{}

 func (Charge) Handle(ctx context.Context) error { return nil }

-func (*Charge) JobName() string { return "billing.charge" }
+func (Charge) JobName() string { return "billing.charge" }

 queue.Dispatch(r, Charge{})
```

</td>
<td><code>the queue never calls the JobName method of requests.Charge, since it has a pointer receiver and the job is a value, so the job is stored under the name of its type: give the method a value receiver, or list and dispatch a pointer</code></td>
</tr>
<tr>
<td>

```diff
 type UpdateIndex struct{ ProductID string }

 func (UpdateIndex) Handle(ctx context.Context) error { return nil }

 func (UpdateIndex) JobOptions() queue.Options {
 	return queue.Options{Unique: true}
 }

-func (j *UpdateIndex) UniqueID() string { return j.ProductID }
+func (j UpdateIndex) UniqueID() string { return j.ProductID }

 queue.Dispatch(r, UpdateIndex{ProductID: "1"})
```

</td>
<td><code>the queue never calls the UniqueID method of requests.UpdateIndex, since it has a pointer receiver and the job is a value, so a unique job has one lock for all its values: give the method a value receiver, or list and dispatch a pointer</code></td>
</tr>
<tr>
<td>

```diff
 type UpdateIndex struct{ PostID string }

 func (UpdateIndex) Handle(ctx context.Context) error { return nil }

 func (UpdateIndex) JobOptions() queue.Options {
 	return queue.Options{DebounceFor: 30 * time.Second}
 }

-func (j *UpdateIndex) DebounceID() string { return j.PostID }
+func (j UpdateIndex) DebounceID() string { return j.PostID }

 queue.Dispatch(r, UpdateIndex{PostID: "1"})
```

</td>
<td><code>the queue never calls the DebounceID method of requests.UpdateIndex, since it has a pointer receiver and the job is a value, so a debounced job gives way to the next one with any values: give the method a value receiver, or list and dispatch a pointer</code></td>
</tr>
<tr>
<td>

```diff
 type ProcessPodcast struct{ ID int64 }

 func (ProcessPodcast) Handle(ctx context.Context) error {
 	return nil
 }

-func (ProcessPodcast) JobOptions(ctx context.Context) queue.Options {
+func (ProcessPodcast) JobOptions() queue.Options {
 	return queue.Options{Tries: 5}
 }
```

</td>
<td><code>the queue never calls the JobOptions method of requests.ProcessPodcast, since it has another signature, so the job gets the default options, such as a single try: declare it as JobOptions() queue.Options</code></td>
</tr>
<tr>
<td>

```diff
 type UpdateIndex struct{ PostID int64 }

 func (UpdateIndex) Handle(ctx context.Context) error { return nil }

 func (UpdateIndex) JobOptions() queue.Options {
 	return queue.Options{DebounceFor: 30 * time.Second}
 }

-func (j UpdateIndex) DebounceID() int64 { return j.PostID }
+func (j UpdateIndex) DebounceID() string {
+	return strconv.FormatInt(j.PostID, 10)
+}
```

</td>
<td><code>the queue never calls the DebounceID method of requests.UpdateIndex, since it has another signature, so a debounced job gives way to the next one with any values: declare it as DebounceID() string</code></td>
</tr>
</tbody>
</table>

Besides the calls above, the analyzer reads a job that is only listed, in `laravel.Options{Jobs: []any{...}}` or `(*laravel.Registrar).Jobs`. Each method with a pointer receiver has one report in a package, at the first value of its type.

A method with another signature has its report where it is declared, whether or not the package dispatches the job. A `JobOptions` counts when it takes or gives the framework's options. A method that the package calls itself has a purpose of its own, and no report. A call in a test doesn't count. One in another package isn't seen, and the report stays. A `Middleware`, a `Failed`, or a `UniqueID` with another signature [stops the boot](#a-listed-job-that-stops-the-boot).

A method may come from a type that the job embeds, as `Failed` does in one example. Then the report names that type, where the method is.

A pointer has all the methods, so it is the other fix. The queue tells a pointer from a value, so then list `&jobs.ProcessPodcast{}` in `laravel.Options.Jobs` too, and dispatch a pointer everywhere.

> [!WARNING]
> A pointer is no fix for the job of `laravel.ListenQueued`. The listener lists the job itself, as a nil pointer, and the boot calls `JobName` and `JobOptions` on it. It panics when one of them has a value receiver, or reads a field. So a report on such a job suggests only the value receiver. A `JobOptions` that gets the right signature is called there too, so let the function return a value.

> [!WARNING]
> Once the queue calls a `JobName`, the job has another name. A job that was stored under the name of its type before then fails, since the application no longer knows it.

> [!WARNING]
> Once the queue calls a `JobOptions`, its options hold for the jobs that are stored already too, such as the `Tries` and the `Timeout`. New ones go to its `Queue`, so have a worker work that queue before you deploy.

A `UniqueID` or a `DebounceID` counts only when `JobOptions` sets `Unique` or `UniqueFor`, or `DebounceFor`. The analyzer reads the options when the same package declares `JobOptions` and it returns a literal. When it can't read them, the method is reported all the same.

#### A job in a form that the application doesn't know

The application knows a job by its exact type, and `jobs.SendMail{}` and `&jobs.SendMail{}` have two. When the list has one, a dispatch of the other fails each time, with this error. It says to add the type that the list doesn't have. Beside the one that is there, that stops the boot, since both have one name. So the report ends with a hint of the linter's, in parentheses. List and dispatch the same form. The usual one is the value. A job whose methods have pointer receivers needs a pointer in both places.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type SendMail struct{ To string }

 func (SendMail) Handle(ctx context.Context) error { return nil }

 func options() laravel.Options {
 	return laravel.Options{Jobs: []any{SendMail{}}}
 }

-queue.Dispatch(r, &SendMail{To: "a@example.com"})
+queue.Dispatch(r, SendMail{To: "a@example.com"})
```

</td>
<td><code>*requests.SendMail isn't a job the application knows: add *requests.SendMail{} to laravel.Options.Jobs (the list has requests.SendMail{}, and can't have both: dispatch that)</code></td>
</tr>
<tr>
<td>

```diff
 type SendMail struct{ To string }

 func (SendMail) Handle(ctx context.Context) error { return nil }

-var All = []any{&SendMail{}}
+var All = []any{SendMail{}}

 func options() laravel.Options {
 	return laravel.Options{Jobs: All}
 }

 s.Job(SendMail{To: "a@example.com"}).Daily()
```

</td>
<td><code>requests.SendMail isn't a job the application knows: add requests.SendMail{} to laravel.Options.Jobs (the list has &amp;requests.SendMail{}, and can't have both: dispatch that)</code></td>
</tr>
<tr>
<td>

```diff
 type Import struct{}

 func (Import) Handle(ctx context.Context) error { return nil }

 type ImportFinished struct{}

 func (ImportFinished) Then(ctx context.Context) error { return nil }

 func options() laravel.Options {
 	return laravel.Options{Jobs: []any{Import{}, ImportFinished{}}}
 }

-queue.NewBatch(Import{}).Then(&ImportFinished{}).Dispatch(r)
+queue.NewBatch(Import{}).Then(ImportFinished{}).Dispatch(r)
```

</td>
<td><code>*requests.ImportFinished isn't a job the application knows: add *requests.ImportFinished{} to laravel.Options.Jobs (the list has requests.ImportFinished{}, and can't have both: give that)</code></td>
</tr>
</tbody>
</table>

Most applications list their jobs in the package `jobs`, give the list to `laravel.Options` in `bootstrap`, and dispatch in others. Then the report is where the list is given, as in `Jobs: jobs.All`, and its hint has the places of the dispatches, at most three: `dispatch that at example.com/app/handlers/orders.go:12`.

The analyzer reads the calls and the lists above, and the callbacks of a batch or a chain. What a test lists or dispatches has no report. A job in the wrong form has no report for a [method that the queue never calls](#a-method-that-the-queue-never-calls) until the form is right.

> [!NOTE]
> A test that lists the other form can hide a report on its own package. `go vet` checks a package again with its tests, and the linter then takes the list for that of another application.

> [!WARNING]
> A program with two applications can get a wrong report, when one lists the value and the other the pointer, and a package sees only one of the lists and a dispatch for the other.

#### A job that never runs again

`queue.Release` puts a job back on its queue. Each run is one of its `Tries`, and a job without `Tries` has one. So a job that releases itself in its only run never runs again: a worker takes it from the queue once more, and fails it before `Handle` runs. The framework's error comes then, after the delay. On the `sync` connection there is none at all.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type ProcessPodcast struct{ Uploaded bool }

 func (j ProcessPodcast) Handle(ctx context.Context) error {
 	if !j.Uploaded {
 		return queue.Release(30 * time.Second)
 	}

 	return nil
 }

+func (ProcessPodcast) JobOptions() queue.Options {
+	return queue.Options{RetryFor: time.Hour}
+}
+
 queue.Dispatch(r, ProcessPodcast{})
```

</td>
<td><code>the queue never runs requests.ProcessPodcast again after this release, since it has no JobOptions method, and so a single try: declare JobOptions() queue.Options on requests.ProcessPodcast, and return a RetryFor, such as time.Hour, or a Tries of 2 or more</code></td>
</tr>
<tr>
<td>

```diff
 func ReleaseOnError(ctx context.Context, next func(ctx context.Context) error) error {
 	if err := next(ctx); err != nil {
 		return queue.Release(time.Minute)
 	}

 	return nil
 }

 type SyncContacts struct{}

 func (SyncContacts) Handle(ctx context.Context) error { return nil }

 func (SyncContacts) Middleware() []queue.Middleware { return []queue.Middleware{ReleaseOnError} }

-func (SyncContacts) JobOptions() queue.Options { return queue.Options{Tries: 1} }
+func (SyncContacts) JobOptions() queue.Options { return queue.Options{RetryFor: time.Hour} }

 queue.Dispatch(r, SyncContacts{})
```

</td>
<td><code>the queue never runs requests.SyncContacts again after this middleware releases it, since its JobOptions method allows a single try: set RetryFor, such as time.Hour, or a Tries of 2 or more, in the JobOptions method of requests.SyncContacts</code></td>
</tr>
</tbody>
</table>

Only `JobOptions` sets the tries of a job. No flag of `queue:work`, no connection, and no configuration changes them. A `RetryFor` replaces `Tries`, and suits a job that waits for something. `MaxErrors` counts errors, not releases, and gives no more tries.

The analyzer reads a job that its package dispatches, or lists in any `[]any{...}` of a variable or of `laravel.Options`. A method, or a middleware, has one report, at its first release. A release in a `_test.go` file has none.

#### Options that only matter to a job that runs again

In PHP, `queue:work --tries=3` gives each job three tries, so `$backoff = 10` on a job is enough. Here only `JobOptions` gives a job more than one. Without `Tries` or `RetryFor`, the first error is the last. The queue records the job as failed, and never reads its `Backoff`.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type SyncStock struct{}

 func (SyncStock) Handle(ctx context.Context) error { return nil }

 func (SyncStock) JobOptions() queue.Options {
 	return queue.Options{
+		Tries: 3,
 		Backoff: []time.Duration{
 			10 * time.Second, time.Minute,
 		},
 	}
 }
```

</td>
<td><code>the queue never waits for this Backoff, since these options allow a single try, and a Backoff is the wait before the next: set Tries to 2 or more beside it, or RetryFor, such as time.Hour</code></td>
</tr>
<tr>
<td>

```diff
 type SyncStock struct{}

 func (SyncStock) Handle(ctx context.Context) error { return nil }

 func (SyncStock) JobOptions() queue.Options {
 	return queue.Options{
+		RetryFor: time.Hour,
 		MaxErrors: 3,
 	}
 }
```

</td>
<td><code>this MaxErrors changes nothing, since these options allow a single try, so the first error is the last: set Tries to 3 or more beside it, or RetryFor, such as time.Hour</code><br>With a <code>RetryFor</code>, the job runs again until it has failed three times, or until the hour is over.</td>
</tr>
</tbody>
</table>

The analyzer reads a literal that a `JobOptions` method returns. A method in a `_test.go` file has no report. Nor has one that its package calls itself, since the caller may add the tries.

#### A debounced job without its ID

A job with `DebounceFor` waits, and a later dispatch with the same ID removes it. Without a `DebounceID` method, every job of the type has one ID. So a dispatch for post 2 removes the one for post 1, whose comments are then never counted.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type CountComments struct{ PostID int64 }

 func (j CountComments) Handle(ctx context.Context) error {
 	post, err := model.Find[Post](ctx, j.PostID)
 	if err != nil {
 		return err
 	}
 	count, err := model.Query[Comment]().WhereEq("post_id", post.ID).Count(ctx)
 	if err != nil {
 		return err
 	}
 	return model.Update(ctx, &post, db.Values{"comment_count": count})
 }

 func (CountComments) JobOptions() queue.Options {
 	return queue.Options{DebounceFor: 30 * time.Second}
 }
+
+func (j CountComments) DebounceID() string { return strconv.FormatInt(j.PostID, 10) }
```

</td>
<td><code>a dispatch of CountComments removes the one that still waits, also one for another PostID, since CountComments has no DebounceID: declare DebounceID() string on CountComments that returns the PostID as text</code></td>
</tr>
</tbody>
</table>

A job is reported when all of these hold:

- It stores one field, which is called `ID` or ends in `ID`, or is tagged `queue:"model"`.
- The field's name doesn't tell of something else, such as the dispatch (`TraceID`), a version (`BuildID`), or who asked (`UserID`).
- Its `Handle` writes the record of that field: with `model.Save`, `Update`, `Increment`, `Decrement`, or `Delete`, on the field's model or on what `model.Find` loads by it, or with a query on `WhereEq("id", j.PostID)`.
- Its `Handle` does nothing else that may be about more records. It may count rows, log, and call the likes of `fmt` and `strings`.

#### A job that reads the logged-in user

A job has no user, on the `sync` connection too. So `auth.ID` is `""` there. `ai.OwnerFromContext` gives an empty `ai.Owner`, and `ai` checks no owner for one: the job reads a conversation of anyone, and stores a new one without an owner. `auth.User` and `auth.Check` panic instead, so they have no report.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-type Summarize struct{}
+type Summarize struct{ UserID string }

-func (Summarize) Handle(ctx context.Context) error {
-	return deliver(ctx, auth.ID(ctx))
+func (j Summarize) Handle(ctx context.Context) error {
+	return deliver(ctx, j.UserID)
 }

 func (Summarize) JobOptions() queue.Options { return queue.Options{Tries: 3} }
```

</td>
<td><code>auth.ID is empty here, since a job runs without the user who dispatched it: store the user's ID in a field of Summarize</code></td>
</tr>
</tbody>
</table>

The analyzer reads the `Handle` and `Failed` of a type that its package dispatches or lists, or that has `JobOptions`.

#### A callback that never runs

The `Catch` of a chain takes a callback: a type with a method `Catch`, which runs when a job of the chain fails for good. It takes a job as well, and says nothing. When a job of the chain fails, the callback doesn't run, and nothing tells why.

A batch looks up the method when it is dispatched. So the dispatch returns an error, and the report is that error. It ends with a hint of the linter's in parentheses, when the reason isn't in the framework's words.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Charge struct{ OrderID int64 }

 func (Charge) Handle(ctx context.Context) error { return nil }

 type SendApology struct{ OrderID int64 }

 func (SendApology) Handle(ctx context.Context) error { return nil }

+type ChargeFailed struct{ OrderID int64 }
+
+func (c ChargeFailed) Catch(ctx context.Context, err error) error {
+	_, err = queue.Dispatch(ctx, SendApology{OrderID: c.OrderID})
+	return err
+}
+
 queue.NewChain(Charge{OrderID: 1}).
-	Catch(SendApology{OrderID: 1}).
+	Catch(ChargeFailed{OrderID: 1}).
 	Dispatch(r)
```

</td>
<td><code>the chain never runs requests.SendApology when a job fails, since it is a job, not a callback: give Catch a type of its own, with the method Catch(ctx context.Context, err error) error</code></td>
</tr>
<tr>
<td>

```diff
 type Charge struct{ OrderID int64 }

 func (Charge) Handle(ctx context.Context) error { return nil }

 type OrderEnded struct{ OrderID int64 }

 func (OrderEnded) Finally(ctx context.Context) error { return nil }

+func (OrderEnded) Catch(ctx context.Context, err error) error {
+	return nil
+}
+
 queue.NewChain(Charge{OrderID: 1}).
 	Catch(OrderEnded{OrderID: 1}).
 	Dispatch(r)
```

</td>
<td><code>the chain never runs requests.OrderEnded when a job fails, since it has no Catch method: declare Catch(ctx context.Context, err error) error on requests.OrderEnded</code></td>
</tr>
<tr>
<td>

```diff
 type Import struct{}

 func (Import) Handle(ctx context.Context) error { return nil }

 type ImportFinished struct{}

 func (ImportFinished) Then(ctx context.Context) error {
 	return nil
 }

 queue.NewBatch(Import{}).
-	Finally(ImportFinished{}).
+	Then(ImportFinished{}).
 	Dispatch(r)
```

</td>
<td><code>the batch's Finally callback requests.ImportFinished has no Finally method</code></td>
</tr>
<tr>
<td>

```diff
 type Import struct{}

 func (Import) Handle(ctx context.Context) error { return nil }

 type SendReport struct{}

 func (SendReport) Handle(ctx context.Context) error { return nil }

+type ImportFinished struct{}
+
+func (ImportFinished) Then(ctx context.Context) error {
+	_, err := queue.Dispatch(ctx, SendReport{})
+	return err
+}
+
-queue.NewBatch(Import{}).Then(SendReport{}).Dispatch(r)
+queue.NewBatch(Import{}).Then(ImportFinished{}).Dispatch(r)
```

</td>
<td><code>the batch's Then callback requests.SendReport has no Then method (it is a job, not a callback: give Then a type of its own, with the method Then(ctx context.Context) error)</code></td>
</tr>
</tbody>
</table>

List the new callback in `laravel.Options.Jobs` too. A job can't have a `Catch` method beside its `Handle`: such a type stops the boot. A chain's `Then` is no place for a callback: it takes jobs, which run when all before them have succeeded.

A value whose method for the place has a pointer receiver is reported in the same way, with the fixes of a [method that the queue never calls](#a-method-that-the-queue-never-calls), when it has another method of a callback itself. One with no such method is reported where it is [listed](#a-listed-job-that-stops-the-boot).

#### A chain or a batch where the queue takes none

A chain holds jobs and batches, and a batch holds jobs and chains. The queue refuses the others with an error, which the report gives, with a hint in parentheses where the words don't show the fix.

`Dispatch` returns the error at once. A running job that adds a chain or a batch with `AddToBatch`, `PrependToChain`, or `AppendToChain` gets none. The job does its work, then fails, and does the work again on the next try.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Convert struct{ FileID int64 }

 func (Convert) Handle(ctx context.Context) error {
+	queue.AttemptOf(ctx).AppendToChain(Index{})
+
 	return nil
 }

 type Index struct{}

 func (Index) Handle(ctx context.Context) error { return nil }

 type Split struct{}

 func (Split) Handle(ctx context.Context) error {
-	queue.AttemptOf(ctx).AddToBatch(
-		queue.NewChain(Convert{FileID: 1}, Index{}),
-	)
+	queue.AttemptOf(ctx).AddToBatch(Convert{FileID: 1})

 	return nil
 }
```

</td>
<td><code>a chain can't hold another chain: add its jobs with Then (AddToBatch takes no chain: add its first job, which can add the next with AppendToChain)</code></td>
</tr>
<tr>
<td>

```diff
 type Import struct{}

 func (Import) Handle(ctx context.Context) error { return nil }

 type Index struct{}

 func (Index) Handle(ctx context.Context) error { return nil }

 type Fetch struct{}

 func (Fetch) Handle(ctx context.Context) error {
 	attempt := queue.AttemptOf(ctx)
-	attempt.PrependToChain(queue.NewChain(Import{}, Index{}))
+	attempt.PrependToChain(Import{}, Index{})

 	return nil
 }
```

</td>
<td><code>a chain can't hold another chain: add its jobs with Then (give PrependToChain the jobs of the chain, not the chain)</code></td>
</tr>
<tr>
<td>

```diff
 type Import struct{}

 func (Import) Handle(ctx context.Context) error { return nil }

 type Index struct{}

 func (Index) Handle(ctx context.Context) error { return nil }

 queue.NewBatch(
 	Import{},
-	queue.NewBatch(Index{}),
+	Index{},
 ).Dispatch(r)
```

</td>
<td><code>a chain in a batch can't hold another batch (give the outer batch the jobs of the batch, not the batch)</code></td>
</tr>
<tr>
<td>

```diff
 type Import struct{}

 func (Import) Handle(ctx context.Context) error { return nil }

 type Index struct{}

 func (Index) Handle(ctx context.Context) error { return nil }

-s.Job(queue.NewChain(Import{}, Index{})).Daily()
+s.Call("import", func(ctx context.Context) error {
+	_, err := queue.NewChain(Import{}, Index{}).Dispatch(ctx)
+
+	return err
+}).Daily()
```

</td>
<td><code>*queue.Chain isn't a job the application knows: add *queue.Chain{} to laravel.Options.Jobs (it is no job: schedule a function with Call, which calls its Dispatch method)</code></td>
</tr>
</tbody>
</table>

A chain or a batch with settings of its own, such as `OnQueue`, isn't the same without them. So there is no hint for one, or for one in a variable.

### workflow

The framework finds a workflow's methods as the queue finds a job's: `workflows.Checkout{}` lacks each method of `func (w *Checkout)`.

#### A workflow that the framework can't run

`laravel.New` refuses to boot with such a type in its list, and the report on the list is the framework's error, with a hint in parentheses as for a [listed job](#a-listed-job-that-stops-the-boot).

A start of such a type fails whether or not the application lists it. When it doesn't, the error says only to list the type. So the report on a start says why in the analyzer's own words.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type OnboardUser struct{ UserID int64 }

-func (w *OnboardUser) Handle(run *workflow.Run) error { return nil }
+func (w OnboardUser) Handle(run *workflow.Run) error { return nil }

 func options() laravel.Options {
 	return laravel.Options{Workflows: []any{OnboardUser{}}}
 }
```

</td>
<td><code>requests.OnboardUser isn't a workflow: give it a method Handle(run *workflow.Run) error (its Handle method has a pointer receiver: give the method a value receiver, or list and start a pointer)</code></td>
</tr>
<tr>
<td>

```diff
 type OnboardUser struct{ UserID int64 }

-func (w *OnboardUser) Handle(run *workflow.Run) error { return nil }
+func (w OnboardUser) Handle(run *workflow.Run) error { return nil }

 workflow.Start(r, OnboardUser{UserID: 1})
```

</td>
<td><code>every start of requests.OnboardUser fails, since its Handle method has a pointer receiver and the workflow is a value: give the method a value receiver, or list and start a pointer</code></td>
</tr>
<tr>
<td>

```diff
 type Checkout struct{ OrderID int64 }

-func (Checkout) Handle(ctx context.Context) error { return nil }
+func (Checkout) Handle(run *workflow.Run) error { return nil }

 func options() laravel.Options {
 	return laravel.Options{Workflows: []any{Checkout{}}}
 }
```

</td>
<td><code>the method requests.Checkout.Handle has the wrong signature: it takes (run *workflow.Run) and returns an error, or a value and an error (declare it as Handle(run *workflow.Run) error, or list it with the jobs)</code></td>
</tr>
<tr>
<td>

```diff
 type Checkout struct{ OrderID int64 }

-func (Checkout) Handle(ctx context.Context) error { return nil }
+func (Checkout) Handle(run *workflow.Run) error { return nil }

 workflow.StartOnce(r, "orders.1", Checkout{OrderID: 1})
```

</td>
<td><code>every start of requests.Checkout fails, since its Handle method is a job's: declare it as Handle(run *workflow.Run) error, or dispatch it with queue.Dispatch</code></td>
</tr>
<tr>
<td>

```diff
 type Order struct{ ID int64 }

+type Ship struct{ OrderID int64 }
+
+func (Ship) Handle(run *workflow.Run) error { return nil }
+
-workflow.OnQueue("orders").Start(r, Order{ID: 1})
+workflow.OnQueue("orders").Start(r, Ship{OrderID: 1})
```

</td>
<td><code>every start of requests.Order fails, since it isn't a workflow: give it a method Handle(run *workflow.Run) error</code></td>
</tr>
<tr>
<td>

```diff
 type Checkout struct{}

 func (Checkout) Handle(run *workflow.Run) error { return nil }

-func (Checkout) Failed(err error) error { return nil }
+func (Checkout) Failed(ctx context.Context, err error) error {
+	return nil
+}

 func options() laravel.Options {
 	return laravel.Options{Workflows: []any{Checkout{}}}
 }
```

</td>
<td><code>the method requests.Checkout.Failed has the wrong signature: it takes (ctx context.Context, err error) and returns an error (declare it as Failed(ctx context.Context, err error) error)</code></td>
</tr>
<tr>
<td>

```diff
 type Checkout struct{}

 func (Checkout) Handle(run *workflow.Run) error { return nil }

-func (Checkout) Failed(err error) error { return nil }
+func (Checkout) Failed(ctx context.Context, err error) error {
+	return nil
+}

 workflow.Start(r, Checkout{})
```

</td>
<td><code>every start of requests.Checkout fails, since its Failed method has another signature than the framework's: declare it as Failed(ctx context.Context, err error) error</code></td>
</tr>
<tr>
<td>

```diff
 type Checkout struct{ OrderID int64 }

 func (Checkout) Handle(run *workflow.Run) error { return nil }

 func options() laravel.Options {
-	return laravel.Options{Workflows: []any{nil}}
+	return laravel.Options{Workflows: []any{Checkout{}}}
 }
```

</td>
<td><code>a workflow is nil: list a value of each workflow type, such as workflows.OnboardUser{}</code></td>
</tr>
</tbody>
</table>

A `Handle` with a `ctx` is a job's. In a workflow, a step gets the `ctx`, as in `run.Do("charge", func(ctx context.Context) error { … })`.

The analyzer reads the workflows given to these:

| Package | Functions and fields |
| --- | --- |
| `workflow` | `Start` and `StartOnce`, and the same methods of what `workflow.OnQueue` and the like return |
| `laravel` | A list written in `laravel.Options{Workflows: []any{...}}`, or in a variable, as in `laravel.Options{Workflows: workflows.All}`, and `(*laravel.Registrar).Workflows` |

#### A name that a workflow reaches twice

A run finds the recorded result of a step by its name. So each step, named sleep, and token has one name in a run, and the run fails when it reaches one a second time. The report is the framework's error, without the workflow's name before it.

In a loop, the code has one step, and the run reaches it several times. Put the loop's index in the name, and that of each loop around it. Two loops need two names, such as `send-0` and `remind-0`: the first pass of each has the same index. An inbox numbers its values itself, so open it once. A token that gets another name needs it in the code that resumes the run too.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Remind struct{ Email string }

 func (w Remind) send(ctx context.Context) error { return nil }

 func (w Remind) Handle(run *workflow.Run) error {
 	if err := run.Do("send", w.send); err != nil {
 		return err
 	}
 	if err := run.Sleep(24 * time.Hour); err != nil {
 		return err
 	}

-	return run.Do("send", w.send)
+	return run.Do("send again", w.send)
 }
```

</td>
<td><code>the step `send` runs twice: give each step its own name</code></td>
</tr>
<tr>
<td>

```diff
 type Remind struct{ Email string }

 func (w Remind) send(ctx context.Context) error { return nil }

 func (w Remind) Handle(run *workflow.Run) error {
-	for range 3 {
-		if err := run.Do("send", w.send); err != nil {
+	for i := range 3 {
+		name := fmt.Sprintf("send-%d", i)
+		if err := run.Do(name, w.send); err != nil {
 			return err
 		}
 	}

 	return nil
 }
```

</td>
<td><code>the step `send` runs twice: give each step its own name (it is in a loop: put the index of each loop around it in the name)</code></td>
</tr>
<tr>
<td>

```diff
 type Trial struct{}

 func (Trial) Handle(run *workflow.Run) error {
 	err := run.Sleep(24*time.Hour, workflow.Named("grace"))
 	if err != nil {
 		return err
 	}

-	return run.Sleep(48*time.Hour, workflow.Named("grace"))
+	return run.Sleep(48*time.Hour, workflow.Named("last call"))
 }
```

</td>
<td><code>the sleep `grace` is reached twice: give each sleep its own name</code></td>
</tr>
<tr>
<td>

```diff
 type Release struct{}

 func (Release) Handle(run *workflow.Run) error {
 	const first = workflow.Token[string]("release.approved")
-	const second = workflow.Token[string]("release.approved")
+	const second = workflow.Token[string]("release.confirmed")
 	if _, err := run.WaitFor(first); err != nil {
 		return err
 	}
 	_, _, err := run.WaitWithin(second, time.Hour)

 	return err
 }
```

</td>
<td><code>the token `release.approved` is waited for twice: give each wait its own token</code></td>
</tr>
<tr>
<td>

```diff
 type Release struct{}

 func (Release) Handle(run *workflow.Run) error {
 	const votes = workflow.Token[int]("release.votes")
+	inbox := run.Inbox(votes)
 	for range 2 {
-		if _, err := run.Inbox(votes).Next(); err != nil {
+		if _, err := inbox.Next(); err != nil {
 			return err
 		}
 	}

 	return nil
 }
```

</td>
<td><code>the inbox read `release.votes #1` is reached twice: read each token's inbox once (open the inbox once, before any loop, and read each value from it)</code></td>
</tr>
</tbody>
</table>

`Step`, `Do`, and `Go` share their names, as do `Sleep` and `SleepUntil`, and `WaitFor` and `WaitWithin`. The analyzer reads every function that has a `*workflow.Run` in a variable, not only `Handle`. It reports only what is certain:

- two calls in one block, with nothing between them that may leave it but an error check, `if err != nil { ... }`
- a call in a `for range` over a constant number of 2 or more, or over a literal of two or more elements, with nothing in the loop that may end it but an error check

#### A sleep while a task is outstanding

`run.Go` starts a step beside the others, and gives a task. The task is outstanding until `Wait` collects it, also when the step is done. A run numbers its sleeps without a name and its tokens in the order in which it reaches them, so it refuses both while a task is outstanding, and fails. The report is the framework's error.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Trial struct{ UserID int64 }

 func (Trial) WorkflowName() string { return "trial" }

 func (Trial) count(ctx context.Context) (int, error) { return 1, nil }

 func (w Trial) Handle(run *workflow.Run) error {
 	posts := run.Go("count posts", w.count)
-	err := run.Sleep(24 * time.Hour)
+	err := run.Sleep(24*time.Hour, workflow.Named("trial"))
 	if err != nil {
 		return err
 	}
 	_, err = posts.Wait()

 	return err
 }
```

</td>
<td><code>the workflow trial sleeps without a name while a task is outstanding: name the sleep, as in run.Sleep(d, workflow.Named("..")), or wait for the task first</code></td>
</tr>
<tr>
<td>

```diff
 type Publish struct{ PostID int64 }

 func (Publish) check(ctx context.Context) (bool, error) {
 	return true, nil
 }

 func (Publish) WorkflowName() string { return "publish" }

 func (w Publish) Handle(run *workflow.Run) error {
+	token := run.NewToken[bool]()
 	links := run.Go("check links", w.check)
-	token := run.NewToken[bool]()
 	if _, err := links.Wait(); err != nil {
 		return err
 	}
 	_, err := run.WaitFor(token)

 	return err
 }
```

</td>
<td><code>the workflow publish generates a token while a task is outstanding: wait for the task first</code></td>
</tr>
</tbody>
</table>

A task that no variable holds stays outstanding for the rest of the run. Name each sleep after it, or keep the task and wait for it.

The analyzer reads the `Handle` method of a workflow, since the error begins with the workflow's name. That is the name of its type with its package's path, or the constant that `WorkflowName` returns. It reports an operation only when nothing between the start of the task and it names the task's variable.

#### A step on another goroutine

A run suspends by ending the goroutine that reached a step, a sleep, or a wait. On a goroutine of a `go` statement or of a `sync.WaitGroup`, a step that fails and is to be tried later ends that goroutine alone. `Handle` ends too when it reaches another operation of the run, and the step is then tried again. When `Handle` returns without one, the run is completed, and the step is never tried again. That is what is reported. The framework says nothing, so the report is in the analyzer's own words.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Welcome struct{ UserID int64 }

 func (Welcome) send(context.Context) error { return nil }

 func (w Welcome) Handle(run *workflow.Run) error {
-	go func() {
-		_ = run.Do("send welcome email", w.send)
-	}()
-
-	return nil
+	return run.Do("send welcome email", w.send)
 }
```

</td>
<td><code>the run can't suspend at this Do, since it runs on a goroutine of its own: start the step with run.Go, and wait for it in Handle</code></td>
</tr>
</tbody>
</table>

To run steps side by side, start each with `run.Go`, and collect them with `Wait` in `Handle`. Without the `Wait`, the run is completed before the step is tried again.

#### A step that asks the run

`workflow.CurrentStep` reads the step from the context that the work of a step gets. The run is a context too, and has no step, so the call panics. In a step, the panic fails the step, which is tried again.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Charge struct{ OrderID int64 }

 func (w Charge) Handle(run *workflow.Run) error {
 	return run.Do("charge", func(ctx context.Context) error {
-		key := workflow.CurrentStep(run).Key
+		key := workflow.CurrentStep(ctx).Key

 		return w.pay(ctx, key)
 	})
 }

 func (Charge) pay(ctx context.Context, key string) error {
 	return nil
 }
```

</td>
<td><code>workflow.CurrentStep needs the ctx that a step's work receives, but ctx isn't one: call it inside the work of run.Step (give it ctx, the context of the step, not the run)</code></td>
</tr>
</tbody>
</table>

#### Work that runs again

Each time a run goes on, after a sleep, a wait, or the backoff of a step, `Handle` is called from the top. Only the operations of the run are remembered. So mail, a notification, a text message, or an increment that `Handle` does itself is done again. The report is of one that comes before a `run.Sleep`, `run.WaitFor`, or `run.WaitWithin` of the same `Handle`, a deferred one too, also in a function literal. The framework says nothing, so it is in the analyzer's own words.

What a call is given may be another the second time, since a step may have marked, or deleted, what a query found the first time. Then the second call does nothing, and the code is right. So a call is reported only when what it is given can't change. A fixed value is a constant, or a field of the workflow that `Handle` doesn't change:

| Call | Reported when |
| --- | --- |
| `Increment` or `Decrement` of a query | Nothing but the ID chooses its rows, as in `WhereEq("id", w.ID)`, each ID is fixed, and so is the amount, which isn't 0 |
| `model.Increment` or `model.Decrement` | The model is a literal of fixed values, as `&Stat{ID: w.ID}` is, and the amount is fixed and not 0 |
| Each of these | Nothing between it and the sleep or the wait calls a function, such as a step that may delete the row, and it isn't deferred |
| A notification | The notification and whom it goes to are fixed values, or literals of them, and a slice isn't empty. A user that a query found has columns that may decide what the notification says, or that it says nothing |
| Mail and a text message | Nothing more is asked. Without a recipient or a text, a send returns an error |

A method of the notification that reads the database itself isn't looked into. A statement that may end the run without an error, such as `if err != nil { return nil }` after a query, ends the search, since the run may end there the second time.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Onboard struct{ Email string }

 func (w Onboard) Handle(run *workflow.Run) error {
-	if err := mail.Send(run, w.welcome()); err != nil {
+	if err := run.Do("welcome", func(ctx context.Context) error {
+		return mail.Send(ctx, w.welcome())
+	}); err != nil {
 		return err
 	}

 	return run.Sleep(72 * time.Hour)
 }

 func (w Onboard) welcome() mail.Message {
 	return mail.Message{Subject: "Welcome", Text: "Welcome, " + w.Email}
 }
```

</td>
<td><code>mail.Send runs again when the run goes on after run.Sleep, since each advance calls Handle from the top and only a step is remembered: call it in a step of run.Do, with the context of the step</code></td>
</tr>
</tbody>
</table>

A step that fails after its mail was sent sends it again when it is tried again, so let the mail be the last thing that the step does.

#### A model that a workflow stores whole

A job's field that is tagged `queue:"model"` is stored as the model's ID, and the worker reads the row again. A workflow has no such tag. The framework says nothing of it, and stores the whole model when the run starts. A step that runs a week later gets the row as it was then, unless it reads it itself.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type User struct {
 	ID    int64
 	Email string
 }

 type Trial struct {
-	User User `queue:"model"`
+	UserID int64
 }

 func (w Trial) Handle(run *workflow.Run) error {
 	if err := run.Sleep(7 * 24 * time.Hour); err != nil {
 		return err
 	}

 	return run.Do("remind", w.remind)
 }

 func (w Trial) remind(ctx context.Context) error {
-	return deliver(ctx, w.User.Email)
+	user, err := model.Find[User](ctx, w.UserID)
+	if err != nil {
+		return err
+	}
+
+	return deliver(ctx, user.Email)
 }
```

</td>
<td><code>the tag queue:"model" of User does nothing in the workflow requests.Trial, since only a job's is read, and the run stores the whole model as JSON: give the workflow the ID of the model instead, and read the model in each step that needs it</code></td>
</tr>
</tbody>
</table>

#### A method that the framework never calls

The framework says nothing when a value lacks one of these, or when a `WorkflowOptions` has another signature than its own. The workflow runs as if the method weren't there.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Checkout struct{ OrderID int64 }

 func (Checkout) Handle(run *workflow.Run) error { return nil }

-func (*Checkout) WorkflowOptions() workflow.Options {
+func (Checkout) WorkflowOptions() workflow.Options {
 	return workflow.Options{Queue: "workflows"}
 }

 workflow.Start(r, Checkout{OrderID: 1})
```

</td>
<td><code>the framework never calls the WorkflowOptions method of requests.Checkout, since it has a pointer receiver and the workflow is a value, so the workflow gets the default options, without a queue of its own: give the method a value receiver, or list and start a pointer</code></td>
</tr>
<tr>
<td>

```diff
 type Checkout struct{}

 func (Checkout) Handle(run *workflow.Run) error { return nil }

-func (*Checkout) WorkflowName() string { return "orders.checkout" }
+func (Checkout) WorkflowName() string { return "orders.checkout" }

 func options() laravel.Options {
 	return laravel.Options{Workflows: []any{Checkout{}}}
 }
```

</td>
<td><code>the framework never calls the WorkflowName method of requests.Checkout, since it has a pointer receiver and the workflow is a value, so its runs are stored under the name of its type: give the method a value receiver, or list and start a pointer</code></td>
</tr>
<tr>
<td>

```diff
 type Checkout struct{ OrderID int64 }

 func (Checkout) Handle(run *workflow.Run) error { return nil }

-func (*Checkout) Failed(ctx context.Context, err error) error {
+func (Checkout) Failed(ctx context.Context, err error) error {
 	return nil
 }

 workflow.StartOnce(r, "orders.1", Checkout{OrderID: 1})
```

</td>
<td><code>the framework never calls the Failed method of requests.Checkout, since it has a pointer receiver and the workflow is a value, so nothing of its own runs when a run fails for good: give the method a value receiver, or list and start a pointer</code></td>
</tr>
<tr>
<td>

```diff
 type Checkout struct{ OrderID int64 }

 func (Checkout) Handle(run *workflow.Run) error { return nil }

-func (Checkout) WorkflowOptions() queue.Options {
-	return queue.Options{Queue: "workflows"}
+func (Checkout) WorkflowOptions() workflow.Options {
+	return workflow.Options{Queue: "workflows"}
 }
```

</td>
<td><code>the framework never calls the WorkflowOptions method of requests.Checkout, since it has another signature, so the workflow gets the default options, without a queue of its own: declare it as WorkflowOptions() workflow.Options</code></td>
</tr>
</tbody>
</table>

Each method with a pointer receiver has one report in a package, at the first value of its type, and one with another signature has it where it is declared. A pointer is the other fix for the first, as for a job: list `&workflows.Checkout{}`, and start a pointer everywhere.

> [!WARNING]
> Once the framework calls a `WorkflowName`, the workflow has another name. The unfinished runs that were saved under the name of its type then fail, since the application no longer knows a workflow of that name.

> [!WARNING]
> Once the framework calls a `WorkflowOptions`, new runs go to its `Queue`, and the unfinished ones stay on theirs. Have a worker work both when you deploy, or no new run goes on.

> [!NOTE]
> A type has one `Handle` method, so it is a job or a workflow, and never both. A workflow given to `queue.Dispatch` is `queuejob`'s to report, and a job given to `workflow.Start` is `workflow`'s. Both read `Failed`, which has one signature for jobs and workflows, and each only on its own.

#### A workflow in a form that the application doesn't know

As for a [job](#a-job-in-a-form-that-the-application-doesnt-know), a value and a pointer are two types, and the application knows the one in its list. The report on a start of another package is at the list too.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Checkout struct{ OrderID int64 }

 func (Checkout) Handle(run *workflow.Run) error { return nil }

 func options() laravel.Options {
 	return laravel.Options{Workflows: []any{Checkout{}}}
 }

-workflow.Start(r, &Checkout{OrderID: 1})
+workflow.Start(r, Checkout{OrderID: 1})
```

</td>
<td><code>*requests.Checkout isn't a workflow the application knows: add *requests.Checkout{} to laravel.Options.Workflows (the list has requests.Checkout{}, and can't have both: start that)</code></td>
</tr>
</tbody>
</table>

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
<td>The analyzer doesn't know whether <code>laravel.Options.Jobs</code> has the job. A dispatch of one that isn't there fails, but only one that is there in the other form is reported.</td>
</tr>
<tr>
<td>

```go
type SendMail struct{ To string }

func (SendMail) Handle(ctx context.Context) error { return nil }

func site() laravel.Options { return laravel.Options{Jobs: []any{SendMail{}}} }

func worker() laravel.Options { return laravel.Options{Jobs: []any{&SendMail{}}} }

queue.Dispatch(r, &SendMail{})
```

</td>
<td>Two applications know one form each, and the dispatch may be for either.</td>
</tr>
<tr>
<td>

```go
type SendMail struct{}

func (SendMail) Handle(ctx context.Context) error { return nil }

func (*SendMail) JobName() string { return "mail" }

var All = []any{SendMail{}}

func options() laravel.Options { return laravel.Options{Jobs: All} }

queue.Dispatch(r, &SendMail{})
```

</td>
<td>Only the pointer has the method, so the two have two names, and another list may have the pointer. The same holds for a generic type, and one of a function, which are never compared.</td>
</tr>
<tr>
<td>

```go
type ProcessPodcast struct{ Hours int64 }

func (j ProcessPodcast) Handle(ctx context.Context) error { return queue.Release(time.Minute) }

func (j ProcessPodcast) JobOptions() queue.Options {
	return queue.Options{RetryFor: time.Duration(j.Hours) * time.Hour}
}

queue.Dispatch(r, ProcessPodcast{})
```

</td>
<td>The options depend on the job. They are read only when <code>JobOptions</code> returns a literal with constants, in the package of the job.</td>
</tr>
<tr>
<td>

```go
type SyncStock struct{ Tries int }

func (SyncStock) Handle(ctx context.Context) error { return nil }

func (j SyncStock) JobOptions() queue.Options {
	return queue.Options{
		Tries:   j.Tries,
		Backoff: []time.Duration{time.Minute},
	}
}
```

</td>
<td>The job says how many tries it has. With one, the <code>Backoff</code> does nothing.</td>
</tr>
<tr>
<td>

```go
func again(ctx context.Context, next func(ctx context.Context) error) error {
	if err := next(ctx); err == nil {
		return nil
	}

	return next(ctx)
}

type ProcessPodcast struct{}

func (ProcessPodcast) Handle(ctx context.Context) error { return queue.Release(time.Minute) }

func (ProcessPodcast) Middleware() []queue.Middleware { return []queue.Middleware{again} }

queue.Dispatch(r, ProcessPodcast{})
```

</td>
<td>A middleware gets the release first, and may run the job again itself. So may the first middleware for those after it.</td>
</tr>
<tr>
<td>

```go
type ProcessPodcast struct{}

func (ProcessPodcast) wait() error { return queue.Release(time.Minute) }

func (j ProcessPodcast) Handle(ctx context.Context) error { return j.wait() }

queue.Dispatch(r, ProcessPodcast{})
```

</td>
<td>Only a <code>return queue.Release(...)</code> in <code>Handle</code> itself is read. Nor is an error of a rate limit, such as <code>*rate.TooManyAttemptsError</code>, which releases the job too.</td>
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
<td>A callback is no job. It is reported only when a list has its other form, and when <code>jsontype</code> finds that it can't be encoded.</td>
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
<td>A method that is never called isn't looked for in a list in a variable, only a job that stops the boot. A dispatch of the job is reported.</td>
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
<tr>
<td>

```go
type SendMail struct{}

func (SendMail) Handle(ctx context.Context) error { return nil }

func (SendMail) Failed(err error) error { return nil }

queue.Dispatch(r, SendMail{})
```

</td>
<td>The dispatch fails, but only the list has a report of a method besides <code>Handle</code>.</td>
</tr>
<tr>
<td>

```go
type SendMail struct{}

func (*SendMail) Handle(ctx context.Context) error { return nil }

var All = []any{}

func init() { All = []any{SendMail{}} }

func options() laravel.Options {
	return laravel.Options{Jobs: All}
}
```

</td>
<td>The list is assigned after it starts. One given with <code>...</code>, or made by <code>append</code>, isn't read either.</td>
</tr>
<tr>
<td>

```go
type SendMail struct{ Wait time.Duration }

func (SendMail) Handle(ctx context.Context) error { return nil }

func (j SendMail) JobOptions() queue.Options {
	return queue.Options{Unique: true, DebounceFor: j.Wait}
}

func options() laravel.Options {
	return laravel.Options{Jobs: []any{SendMail{}}}
}
```

</td>
<td>The options depend on the job. They are read only when <code>JobOptions</code> returns a literal with constants, in the package that has the list.</td>
</tr>
<tr>
<td>

```go
type SendMail struct{}

func (SendMail) Handle(ctx context.Context) error { return nil }

func (SendMail) JobOptions() int { return 5 }
```

</td>
<td>The method neither takes nor gives the framework's options, so it may be for something else. So may one that the package calls itself. A call in a test doesn't count. One in another package isn't seen, and the report stays.</td>
</tr>
<tr>
<td>

```go
type SendMail struct{}

func (SendMail) Handle(ctx context.Context) error { return nil }

func (SendMail) DebounceID() int64 { return 1 }
```

</td>
<td>The options don't debounce the job, so nothing asks for the ID.</td>
</tr>
<tr>
<td>

```go
type Charge struct{}

func (Charge) Handle(ctx context.Context) error { return nil }

func refund(ctx context.Context, callback any) error {
	_, err := queue.NewChain(Charge{}).Catch(callback).Dispatch(ctx)
	return err
}

refund(r, Charge{})
```

</td>
<td>The callback is in an interface, so its type isn't known where the chain gets it.</td>
</tr>
<tr>
<td>

```go
type Import struct{}

func (Import) Handle(ctx context.Context) error {
	next := queue.NewBatch(Import{})
	queue.AttemptOf(ctx).AppendToChain(next)

	return nil
}
```

</td>
<td>A job in no batch may add a batch to its chain. One in a batch fails, and the analyzer doesn't know which it is.</td>
</tr>
<tr>
<td>

```go
type Import struct{}

func (Import) Handle(ctx context.Context) error { return nil }

files := queue.NewChain(Import{}, queue.NewBatch(Import{}))
queue.NewBatch(files).Dispatch(r)
```

</td>
<td>The dispatch fails, but a batch in a chain is reported only when the chain is written out in the batch that holds it.</td>
</tr>
<tr>
<td>

```go
type RebuildSitemap struct{ PostID int64 }

func (j RebuildSitemap) Handle(ctx context.Context) error {
	slog.InfoContext(ctx, "rebuilding all", "because of", j.PostID)
	return rebuildAll(ctx)
}

func (RebuildSitemap) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}
```

</td>
<td>The post is only the cause of the run, so one wait for all is right. A <code>Handle</code> that calls a function of the application may always be like this, also when it loads the post or gives it to that function.</td>
</tr>
<tr>
<td>

```go
type Rebuild struct {
	PostID        int64
	RequestedByID int64
}

func (j Rebuild) Handle(ctx context.Context) error {
	_, err := model.Query[Post]().WhereEq("id", j.PostID).Increment(ctx, "builds", 1)
	return err
}

func (Rebuild) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}
```

</td>
<td>A job with more than the record may rightly run once for all. So may one whose one field says who asked, such as <code>RequestedByID</code>, <code>ActorID</code>, or <code>UserID</code>.</td>
</tr>
<tr>
<td>

```go
type Deploy struct{ BuildID int64 }

func (j Deploy) Handle(ctx context.Context) error {
	_, err := model.Query[Build]().WhereEq("id", j.BuildID).Update(ctx, db.Values{"live": true})
	return err
}

func (Deploy) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}
```

</td>
<td>Only the latest build matters, so one wait for all is right. The same goes for a field that names the dispatch, such as <code>TraceID</code>, <code>RequestID</code>, or <code>BatchID</code>.</td>
</tr>
<tr>
<td>

```go
type Summarize struct{}

func (Summarize) Middleware() []queue.Middleware { return nil }

func (Summarize) Handle(ctx context.Context) error {
	return deliver(ctx, auth.ID(ctx))
}

func (Summarize) JobOptions() queue.Options { return queue.Options{Tries: 3} }
```

</td>
<td>A middleware of the job may give its context a user.</td>
</tr>
<tr>
<td>

```go
type Summarize struct{ UserID string }

func (j Summarize) Handle(ctx context.Context) error {
	id := auth.ID(ctx)
	if id == "" {
		id = j.UserID
	}
	return deliver(ctx, id)
}

func (Summarize) JobOptions() queue.Options { return queue.Options{Tries: 3} }
```

</td>
<td>The method asks whether the read is empty, so it knows what to do then.</td>
</tr>
</tbody>
</table>

A debounced job has no report when a `DebounceFor` isn't a constant, when it embeds a struct, or when a struct of its package embeds it. A read of the user has none when the method compares any text or `ai.Owner` with a value that may be empty, takes the length of a text, switches on one, or gives one to `cmp.Or`, when it sets its context again, when its package calls the method itself, or when it is in another function.

The cases are in [`handle.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/queue/handle/handle.go) and [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/queue/handle/unsure.go) for jobs that can't run, in [`boot`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/boot) for listed ones that stop the boot, and in [`optional.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/queue/optional/optional.go) and [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/queue/optional/unsure.go) for optional methods, in [`unknown`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/unknown) for forms that the application doesn't know, in [`released`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/released) for releases, in [`jobsignature`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/jobsignature) for methods with another signature, and in [`callback`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/callback) and [`uncaught`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/uncaught) for callbacks, in [`enclosed`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/enclosed) for chains and batches, in [`debounced`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/debounced) for debounced jobs, and in [`userless`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/userless) for reads of the user.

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
<td>The analyzer doesn't know whether <code>laravel.Options.Workflows</code> has the workflow. A start of one that isn't there fails, but only one that is there in the other form is reported.</td>
</tr>
<tr>
<td>

```go
type Checkout struct{}

func (*Checkout) Handle(run *workflow.Run) error { return nil }

var All = []any{}

func init() { All = []any{Checkout{}} }

func options() laravel.Options {
	return laravel.Options{Workflows: All}
}
```

</td>
<td>The list is assigned after it starts. A start of the workflow is reported.</td>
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
<tr>
<td>

```go
type Charge struct{}

func (Charge) card(ctx context.Context) error { return nil }

func (w Charge) Handle(run *workflow.Run) error {
	if err := run.Do("charge", w.card); err == nil {
		return nil
	}

	return run.Do("charge", w.card)
}
```

</td>
<td>The second step runs only when the first fails. The run fails then too, but it may never get there.</td>
</tr>
<tr>
<td>

```go
type Charge struct{}

func (Charge) card(ctx context.Context) error { return nil }

func (w Charge) Handle(run *workflow.Run) error {
	for range 3 {
		if err := run.Do("charge", w.card); err == nil {
			break
		}
	}

	return nil
}
```

</td>
<td>The loop may end after one step.</td>
</tr>
<tr>
<td>

```go
type Pay struct{ Card bool }

func (Pay) take(ctx context.Context) error { return nil }

func (w Pay) Handle(run *workflow.Run) error {
	if w.Card {
		return run.Do("pay", w.take)
	}

	return run.Do("pay", w.take)
}
```

</td>
<td>Only one of the two runs.</td>
</tr>
<tr>
<td>

```go
type Ship struct{ Orders []int64 }

func (Ship) send(ctx context.Context) error { return nil }

func (w Ship) Handle(run *workflow.Run) error {
	for range w.Orders {
		if err := run.Do("ship", w.send); err != nil {
			return err
		}
	}

	return nil
}
```

</td>
<td>The loop may run once, or never. A <code>for i := 0; i &lt; 3; i++</code> isn't read.</td>
</tr>
<tr>
<td>

```go
type Remind struct{ Step string }

func (Remind) send(ctx context.Context) error { return nil }

func (w Remind) Handle(run *workflow.Run) error {
	if err := run.Do(w.Step, w.send); err != nil {
		return err
	}

	return run.Do(w.Step, w.send)
}
```

</td>
<td>The name isn't a constant. A token that a function makes, such as <code>Decision(w.ID)</code>, is the same.</td>
</tr>
<tr>
<td>

```go
type Release struct{}

func (Release) Handle(run *workflow.Run) error {
	inbox := run.Inbox(workflow.Token[int]("release.votes"))
	for range 2 {
		if _, err := inbox.Next(); err != nil {
			return err
		}
	}

	return nil
}
```

</td>
<td>One inbox numbers its reads, so each has a name of its own. Two inboxes of one token in variables aren't checked yet.</td>
</tr>
<tr>
<td>

```go
type Trial struct{}

func (Trial) count(ctx context.Context) (int, error) { return 1, nil }

func (w Trial) Handle(run *workflow.Run) error {
	posts := run.Go("count posts", w.count)
	if _, err := posts.Wait(); err != nil {
		return err
	}

	return run.Sleep(time.Hour)
}
```

</td>
<td>Nothing is outstanding once <code>Wait</code> has returned.</td>
</tr>
<tr>
<td>

```go
type Trial struct{}

func (Trial) count(ctx context.Context) (int, error) { return 1, nil }

func (w Trial) Handle(run *workflow.Run) error { return w.rest(run) }

func (w Trial) rest(run *workflow.Run) error {
	run.Go("count posts", w.count)

	return run.Sleep(time.Hour)
}
```

</td>
<td>The run fails, but only <code>Handle</code> itself is read. Another workflow may call the method.</td>
</tr>
<tr>
<td>

```go
type Charge struct{ OrderID int64 }

func (w Charge) Handle(run *workflow.Run) error {
	return w.pay(run)
}

func (Charge) pay(ctx context.Context) error {
	_ = workflow.CurrentStep(ctx).Key

	return nil
}
```

</td>
<td>The call panics, but a context may be that of a step, and only a <code>*workflow.Run</code> never is.</td>
</tr>
<tr>
<td>

```go
type Welcome struct{}

func (Welcome) send(context.Context) error { return nil }

func (w Welcome) Handle(run *workflow.Run) error {
	go w.notify(run)

	return nil
}

func (w Welcome) notify(run *workflow.Run) {
	_ = run.Do("send", w.send)
}
```

</td>
<td>The goroutine calls a method. Only what a <code>go</code> statement or a <code>WaitGroup</code> calls itself, or writes in its function literal, is read.</td>
</tr>
<tr>
<td>

```go
type Welcome struct{}

func (Welcome) send(context.Context) error { return nil }

func (w Welcome) Handle(run *workflow.Run) error {
	var wg sync.WaitGroup
	wg.Go(func() { _ = run.Do("send", w.send) })
	wg.Wait()

	return run.Do("notify", w.send)
}
```

</td>
<td>When <code>send</code> is to be tried again, <code>notify</code> ends <code>Handle</code>, and the run goes on later. A goroutine isn't reported when code after it uses the run, or when any code gives the run to a function, a variable, or a deferred call. A step that may have a single try isn't either.</td>
</tr>
<tr>
<td>

```go
type Remind struct{ Quiet bool }

func (w Remind) Handle(run *workflow.Run) error {
	if err := mail.Send(run, mail.Message{}); err != nil {
		return err
	}
	if w.Quiet {
		return nil
	}

	return run.Sleep(time.Hour)
}
```

</td>
<td>The run may end before it sleeps. Only the statements of <code>Handle</code> that every run goes through are read, up to the first that can return without an error: a call under an <code>if</code>, in a loop, or in another function isn't reported. Neither is a <code>Handle</code> with a <code>goto</code>, a sleep of no constant time or <code>run.SleepUntil</code>, or a wait of a <code>Handle</code> that calls <code>run.Inbox</code>.</td>
</tr>
</tbody>
</table>

The cases are in [`listed`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/listed) and [`started`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/started) for workflows that can't run, in [`repeated`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/repeated) for names that are reached twice, and in [`uncalled`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/uncalled) for optional methods, each with an `unsure.go`, in [`unstarted`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/unstarted) for forms that the application doesn't know, in [`flowsignature`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/flowsignature) for methods with another signature, and in [`concurrent`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/concurrent) for sleeps and tokens beside a task, in [`instep`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/instep) for `workflow.CurrentStep`, in [`wholemodel`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/wholemodel) for tags, in [`abandoned`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/abandoned) for goroutines, and in [`replayed`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/replayed) for work that runs again.

## What is still planned

- A job whose `JobName` returns an empty string, and two listed jobs with one name
- A workflow whose `WorkflowName` returns an empty string, and two listed workflows with one name
- `queue:"model"` tags that the queue refuses, and a dispatched model without an ID

The plan is in [mpyw/laravel-go-lint#12](https://github.com/mpyw/laravel-go-lint/issues/12), which lists every planned check, in order of value.

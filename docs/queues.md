# Queues

The jobs that `go.laravel.com/queue` is given are checked today. The queue looks up their methods by name while the program runs, so a type with a method that it can't find compiles.

| Analyzer | Reports |
| --- | --- |
| [`queuejob`](#queuejob) | A job that [fails each time it is dispatched](#a-job-that-the-queue-cant-run), since the queue finds no `Handle` method that it can call, a [listed job](#a-listed-job-that-stops-the-boot) that stops the boot, and an [optional method](#a-method-that-the-queue-cant-use), such as `JobOptions`, that has a pointer receiver or another signature, so that each dispatch fails, a job that is [listed as a value and dispatched as a pointer](#a-job-in-a-form-that-the-application-doesnt-know), or the other way round, one that [asks to run again and never does](#a-job-that-never-runs-again), [options](#options-that-only-matter-to-a-job-that-runs-again), such as a `Backoff`, that do nothing for a job with a single try, a [callback without the method](#a-callback-without-its-method) that its place calls, such as a job given to a chain's `Catch`, and a [chain or a batch](#a-chain-or-a-batch-where-the-queue-takes-none) that a chain, a batch, or the schedule can't take, and a [job that reads the logged-in user](#a-job-that-reads-the-logged-in-user) or asks for a scope of its token |

<a id="workflow"></a>[`workflow`](workflows.md#workflow) is on the page of workflows.

## What it reports

| Label | What happens |
| --- | --- |
| ❌ | The code fails when it runs: a panic, an error, an error response, or a boot that stops |
| ⚠️ | Nothing fails, but the result is wrong |

In the examples, `r` is a `*web.Request`, and `s` is the `*schedule.Schedule` that a schedule function gets. `deliver` is a function of the package.

Each example is a diff. The code with the `-` lines has the report, and the code with the `+` lines has none.

### queuejob

A Go value has only the methods with a value receiver, and a pointer has them all. The queue reads the methods of what it is given, so `jobs.SendMail{}` lacks each method of `func (j *SendMail)`. The compiler says nothing, since a job is an `any`.

#### A job that the queue can't run

What the framework says depends on `laravel.Options.Jobs`. When the job isn't there, each dispatch returns an error that says to add it. When it is, the application doesn't boot. A callback boots, and each dispatch fails. The report holds in each case, so it is in the analyzer's own words.

Two fixes are right for a `Handle` with a pointer receiver. The examples give it a value receiver. The other is a pointer in both places: list `&jobs.SendMail{}`, and dispatch one. When a list that the package can see has the pointer already, the report says only `dispatch a *jobs.SendMail`. It is no fix for the job of `laravel.ListenQueued`, as [explained below](#a-method-that-the-queue-cant-use).

A type whose `Handle` takes a `*workflow.Run` is a workflow. When you meant a job, declare the method as `Handle(ctx context.Context) error`.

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
<td>❌ <code>every dispatch of requests.SendMail fails, since its Handle method has a pointer receiver and the job is a value: give the method a value receiver</code></td>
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
<td>❌ <code>every dispatch of requests.ImportChunk fails, since its Handle method has a pointer receiver and the job is a value: give the method a value receiver</code></td>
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
<td>❌ <code>every dispatch of requests.SendDigest fails, since its Handle method has a pointer receiver and the job is a value: give the method a value receiver</code></td>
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
<td>❌ <code>every dispatch of requests.SendReceipt fails, since its Handle method has a pointer receiver and the job is a value: give the method a value receiver</code></td>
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
<td>❌ <code>every dispatch of requests.Cleanup fails, since its Handle method has the wrong signature: declare it as Handle(ctx context.Context) error</code></td>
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
<td>❌ <code>every dispatch of requests.User fails, since it isn't a job: give it a method Handle(ctx context.Context) error</code></td>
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
<td>❌ <code>every dispatch of requests.ImportFinished fails, since it is a callback, not a job: give it to a batch's Then</code></td>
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
<td>❌ <code>every dispatch of requests.Checkout fails, since it is a workflow: start it with workflow.Start</code></td>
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
<td>❌ <code>every dispatch of []requests.Resize fails, since a slice isn't a job: dispatch each job in it</code></td>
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
<td>❌ <code>every dispatch of requests.Resizes fails, since the queue doesn't look into a slice whose type has a name: convert it to []requests.Resize</code></td>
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

After "it takes" stands the signature that the framework wants, not the one that the method has. So most of the reports end with a hint of the linter's, in parentheses, that says what to change.

A pointer receiver on a value is refused for every method that the queue calls, also for one that this job has no use for, such as a `UniqueID` without `Unique`.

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
<td>❌ <code>the method requests.SendMail.Handle has a pointer receiver, so the queue would ignore it: use a value receiver, or register a *requests.SendMail instead</code></td>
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
<td>❌ <code>the method requests.SendMail.Failed has the wrong signature: it takes (ctx context.Context, err error) and returns an error (declare it as Failed(ctx context.Context, err error) error)</code></td>
</tr>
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

 func options() laravel.Options {
 	return laravel.Options{Jobs: []any{ProcessPodcast{}}}
 }
```

</td>
<td>❌ <code>the method requests.ProcessPodcast.JobOptions has a pointer receiver, so the queue would ignore it: use a value receiver, or register a *requests.ProcessPodcast instead</code></td>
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

 func options() laravel.Options {
 	return laravel.Options{Jobs: []any{ProcessPodcast{}}}
 }
```

</td>
<td>❌ <code>the method requests.ProcessPodcast.JobOptions has the wrong signature: it takes no arguments and returns queue.Options (declare it as JobOptions() queue.Options)</code></td>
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
<td>❌ <code>the method requests.SyncContacts.Middleware has the wrong signature: it takes no arguments and returns []queue.Middleware (declare it as Middleware() []queue.Middleware)</code></td>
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
<td>❌ <code>the method requests.UpdateIndex.UniqueID has the wrong signature: it takes no arguments and returns a string (declare it as UniqueID() string)</code></td>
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
<td>❌ <code>the method requests.ImportFailed.Catch has the wrong signature: it takes (ctx context.Context, err error) or (ctx context.Context, batch *queue.Batch, err error) and returns an error (declare it as Catch(ctx context.Context, err error) error)</code></td>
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
<td>❌ <code>requests.Import is a job and a callback: give its Then, Catch, or Finally to a type of its own</code></td>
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
<td>❌ <code>the job requests.UpdateIndex can't be both unique and debounced: choose Unique or UniqueFor to keep the first dispatch, or DebounceFor to keep the latest</code></td>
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
<td>❌ <code>a job is nil: list a value of each job type, such as jobs.ProcessPodcast{}</code></td>
</tr>
</tbody>
</table>

A callback needs a place in the list too. Give `ImportEnded` to the batch, as in `queue.NewBatch(Import{}).Finally(ImportEnded{})`.

An optional method, such as a `JobOptions`, that your package calls itself has a purpose of its own. Then the hint also says to rename it.

The analyzer reads these lists:

| List | Report at |
| --- | --- |
| A literal in `laravel.Options{Jobs: []any{...}}` | The value |
| The arguments of `(*laravel.Registrar).Jobs` | The value |
| A variable in `laravel.Options{Jobs: jobs.All}`, of any package, that starts as a literal and that its package doesn't change. A change in another package isn't seen | The variable, since the list may be in another package |
| The job of `laravel.ListenQueued`, which the listener lists itself | The function that makes it |

A job may be both listed and dispatched. When its `Handle` can't be called, the list has the framework's error, and [each dispatch](#a-job-that-the-queue-cant-run) says why in the analyzer's own words: a pointer has to go in both places. A mistake in another method has a report only where the job is listed, when its package lists it. A job of `laravel.ListenQueued` has one report.

#### A method that the queue can't use

A list that names a job is often in another package than the code that dispatches it, and the framework refuses the job in both. An application with the job in its list doesn't boot, for [the framework's reason](#a-listed-job-that-stops-the-boot), and any other says that it doesn't know the job. So the report on the dispatch gives the cause in the analyzer's own words.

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
<td>❌ <code>every dispatch of requests.ProcessPodcast fails, since its JobOptions method has a pointer receiver and the job is a value: give the method a value receiver</code></td>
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
<td>❌ <code>every dispatch of requests.Charge fails, since its Failed method has a pointer receiver and the job is a value: give the Failed method of requests.Notifies a value receiver</code></td>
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
<td>❌ <code>every dispatch of requests.Charge fails, since its JobName method has a pointer receiver and the job is a value: give the method a value receiver</code></td>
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
<td>❌ <code>every dispatch of requests.UpdateIndex fails, since its UniqueID method has a pointer receiver and the job is a value: give the method a value receiver</code></td>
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
<td>❌ <code>every dispatch of requests.UpdateIndex fails, since its DebounceID method has a pointer receiver and the job is a value: give the method a value receiver</code></td>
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

 queue.Dispatch(r, ProcessPodcast{})
```

</td>
<td>❌ <code>every dispatch of requests.ProcessPodcast fails, since its JobOptions method has the wrong signature: declare it as JobOptions() queue.Options</code></td>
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

 queue.Dispatch(r, UpdateIndex{})
```

</td>
<td>❌ <code>every dispatch of requests.UpdateIndex fails, since its DebounceID method has the wrong signature: declare it as DebounceID() string</code></td>
</tr>
</tbody>
</table>

These methods are optional: `JobOptions`, `Middleware`, `UniqueID`, `DebounceID`, `JobName`, and `Failed`. Each one with a mistake has a report of its own, at the first dispatch of the type in a package. When the package itself lists the job, only the list has the reports.

A method may come from a type that the job embeds, as `Failed` does in one example. Then the report names that type, where the method is.

A pointer has all the methods, so it is the other fix for a pointer receiver. The queue tells a pointer from a value, so then list `&jobs.ProcessPodcast{}` in `laravel.Options.Jobs` too, and dispatch a pointer everywhere.

> [!WARNING]
> A pointer is no fix for the job of `laravel.ListenQueued`, though the framework's error suggests it. The listener lists the job itself, as a nil pointer, and the boot calls `JobName` and `JobOptions` on it. It panics when one of them has a value receiver, or reads a field. So give the method a value receiver, and let the function return a value.

> [!WARNING]
> Up to v0.5.0, the queue ignored such a method without a word. Once it calls a `JobName`, the job has another name. A job that was stored under the name of its type before then fails, since the application no longer knows it.

> [!WARNING]
> Once the queue calls a `JobOptions`, its options hold for the jobs that are stored already too, such as the `Tries` and the `Timeout`. New ones go to its `Queue`, so have a worker work that queue before you deploy.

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
<td>❌ <code>*requests.SendMail isn't a job the application knows: add *requests.SendMail{} to laravel.Options.Jobs (the list has requests.SendMail{}: don't add this, and dispatch that)</code></td>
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
<td>❌ <code>requests.SendMail isn't a job the application knows: add requests.SendMail{} to laravel.Options.Jobs (the list has &amp;requests.SendMail{}: don't add this, and dispatch that)</code></td>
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
<td>❌ <code>*requests.ImportFinished isn't a job the application knows: add *requests.ImportFinished{} to laravel.Options.Jobs (the list has requests.ImportFinished{}: don't add this, and give that)</code></td>
</tr>
</tbody>
</table>

Most applications list their jobs in the package `jobs`, give the list to `laravel.Options` in `bootstrap`, and dispatch in others. Then the report is where the list is given, as in `Jobs: jobs.All`, and its hint has the places of the dispatches, at most three: `dispatch that at example.com/app/handlers/orders.go:12`.

The analyzer reads the calls and the lists above, and the callbacks of a batch or a chain. What a test lists or dispatches has no report. A job in the wrong form has no report for a [method that the queue can't use](#a-method-that-the-queue-cant-use) until the form is right.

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
<td>❌ <code>requests.ProcessPodcast never runs again after this release, since a job has a single try by default: declare JobOptions() queue.Options on requests.ProcessPodcast, and return a RetryFor, such as time.Hour</code></td>
</tr>
<tr>
<td>

```diff
 func ReleaseOnError(
 	ctx context.Context, next func(ctx context.Context) error,
 ) error {
 	if err := next(ctx); err != nil {
 		return queue.Release(time.Minute)
 	}

 	return nil
 }

 type SyncContacts struct{}

 func (SyncContacts) Handle(ctx context.Context) error { return nil }

 func (SyncContacts) Middleware() []queue.Middleware {
 	return []queue.Middleware{ReleaseOnError}
 }

 func (SyncContacts) JobOptions() queue.Options {
-	return queue.Options{Tries: 1}
+	return queue.Options{RetryFor: time.Hour}
 }

 queue.Dispatch(r, SyncContacts{})
```

</td>
<td>❌ <code>requests.SyncContacts never runs again after this middleware releases it, since its JobOptions method allows a single try: set RetryFor there, such as time.Hour</code></td>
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
<td>⚠️ <code>this Backoff is never used, since these options allow a single try: set Tries to 2 or more</code></td>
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
<td>⚠️ <code>this MaxErrors does nothing, since these options allow a single try: set Tries to 3 or more</code><br>With a <code>RetryFor</code>, the job runs again until it has failed three times, or until the hour is over.</td>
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
 	count, err := model.Query[Comment]().
 		WhereEq("post_id", post.ID).
 		Count(ctx)
 	if err != nil {
 		return err
 	}
 	return model.Update(ctx, &post, db.Values{"comment_count": count})
 }

 func (CountComments) JobOptions() queue.Options {
 	return queue.Options{DebounceFor: 30 * time.Second}
 }
+
+func (j CountComments) DebounceID() string {
+	return strconv.FormatInt(j.PostID, 10)
+}
```

</td>
<td>⚠️ <code>a dispatch of CountComments replaces the waiting one of any other PostID, since CountComments has no DebounceID: declare DebounceID() string on CountComments, and return the PostID as text</code></td>
</tr>
</tbody>
</table>

A job is reported when all of these hold:

- It stores one field, which is called `ID` or ends in `ID`, or is tagged `queue:"model"`.
- The field's name doesn't tell of something else, such as the dispatch (`TraceID`), a version (`BuildID`), or who asked (`UserID`).
- Its `Handle` writes the record of that field: with `model.Save`, `Update`, `Increment`, `Decrement`, or `Delete`, on the field's model or on what `model.Find` loads by it, or with a query on `WhereEq("id", j.PostID)`.
- Its `Handle` does nothing else that may be about more records. It may count rows, log, and call the likes of `fmt` and `strings`.

#### A job that reads the logged-in user

A job has no user, on the `sync` connection too. So `auth.ID` is `""` there. `ai.OwnerFromContext` gives an empty `ai.Owner`, and `ai` checks no owner for one: the job reads a conversation of anyone, and stores a new one without an owner. `ListFor` gives it none. `auth.TokenCan` is false for every scope, also when the token of the user who dispatched the job has it. `auth.User` and `auth.Check` panic instead, so they have no report.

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

 func (Summarize) JobOptions() queue.Options {
 	return queue.Options{Tries: 3}
 }
```

</td>
<td>⚠️ <code>auth.ID is empty here, since a job runs without the user who dispatched it: store the user's ID in a field of Summarize</code></td>
</tr>
<tr>
<td>

```diff
-type RefundOrder struct{ OrderID int64 }
+type RefundOrder struct {
+	OrderID   int64
+	MayRefund bool
+}

-func (RefundOrder) Handle(ctx context.Context) error {
-	if !auth.TokenCan(ctx, "orders:refund") {
+func (j RefundOrder) Handle(ctx context.Context) error {
+	if !j.MayRefund {
 		return fmt.Errorf("the token can't refund")
 	}
 	return nil
 }

 func (RefundOrder) JobOptions() queue.Options {
 	return queue.Options{Tries: 3}
 }
```

</td>
<td>⚠️ <code>auth.TokenCan is always false here, since a job runs without the user who dispatched it: call it before the dispatch, and store the answer in a field of RefundOrder</code></td>
</tr>
</tbody>
</table>

The request that dispatches `RefundOrder` sets `MayRefund: auth.TokenCan(r, "orders:refund")`. When the job isn't to run at all without the scope, check it there, and don't dispatch the job.

`auth.TokenCanFor` has no report. It is true in a job, for any user but nil and any scope, since it asks about the token of a request, and a job has none.

The analyzer reads the `Handle` and `Failed` of a type that its package dispatches or lists, or that has `JobOptions`.

#### A callback without its method

The `Catch` of a chain takes a callback: a type with a method `Catch`, which runs when a job of the chain fails for good. It takes a job as well, and any other value. The queue looks up the method when the chain is dispatched, so each dispatch returns an error. The same holds for the `Then`, `Catch`, and `Finally` of a batch.

The report is that error. It ends with a hint of the linter's in parentheses, when the reason isn't in the framework's words.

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
<td>❌ <code>the chain's Catch callback requests.SendApology has no Catch method (it is a job, not a callback: give Catch a type of its own, with the method Catch(ctx context.Context, err error) error)</code></td>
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
<td>❌ <code>the chain's Catch callback requests.OrderEnded has no Catch method</code></td>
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
<td>❌ <code>the batch's Finally callback requests.ImportFinished has no Finally method</code></td>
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
<td>❌ <code>the batch's Then callback requests.SendReport has no Then method (it is a job, not a callback: give Then a type of its own, with the method Then(ctx context.Context) error)</code></td>
</tr>
</tbody>
</table>

List the new callback in `laravel.Options.Jobs` too. A job can't have a `Catch` method beside its `Handle`: such a type stops the boot. A chain's `Then` is no place for a callback: it takes jobs, which run when all before them have succeeded.

A callback whose method for the place has a pointer receiver or another signature fails each dispatch too, and the report says so in the analyzer's own words, with the fixes of a [method that the queue can't use](#a-method-that-the-queue-cant-use).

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
<td>❌ <code>a chain can't hold another chain: add its jobs with Then (AddToBatch takes no chain: add its first job, which can add the next with AppendToChain)</code></td>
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
<td>❌ <code>a chain can't hold another chain: add its jobs with Then (give PrependToChain the jobs of the chain, not the chain)</code></td>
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
<td>❌ <code>a chain in a batch can't hold another batch (give the outer batch the jobs of the batch, not the batch)</code></td>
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
<td>❌ <code>*queue.Chain isn't a job the application knows: add *queue.Chain{} to laravel.Options.Jobs (it is no job: schedule a function with Call, which calls its Dispatch method)</code></td>
</tr>
</tbody>
</table>

A chain or a batch with settings of its own, such as `OnQueue`, isn't the same without them. So there is no hint for one, or for one in a variable.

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

func (j *SendMail) JobOptions() queue.Options {
	return queue.Options{Tries: 5}
}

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

func site() laravel.Options {
	return laravel.Options{Jobs: []any{SendMail{}}}
}

func worker() laravel.Options {
	return laravel.Options{Jobs: []any{&SendMail{}}}
}

queue.Dispatch(r, &SendMail{})
```

</td>
<td>Two applications know one form each, and the dispatch may be for either.</td>
</tr>
<tr>
<td>

```go
type Send[T any] struct{ To T }

func (Send[T]) Handle(ctx context.Context) error { return nil }

func options() laravel.Options {
	return laravel.Options{Jobs: []any{Send[int]{}}}
}

queue.Dispatch(r, &Send[int]{})
```

</td>
<td>The two forms of a generic type are never compared, nor are those of a type that a function declares.</td>
</tr>
<tr>
<td>

```go
type ProcessPodcast struct{ Hours int64 }

func (j ProcessPodcast) Handle(ctx context.Context) error {
	return queue.Release(time.Minute)
}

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
func again(
	ctx context.Context, next func(ctx context.Context) error,
) error {
	if err := next(ctx); err == nil {
		return nil
	}

	return next(ctx)
}

type ProcessPodcast struct{}

func (ProcessPodcast) Handle(ctx context.Context) error {
	return queue.Release(time.Minute)
}

func (ProcessPodcast) Middleware() []queue.Middleware {
	return []queue.Middleware{again}
}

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

func (j ProcessPodcast) Handle(ctx context.Context) error {
	return j.wait()
}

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

func (*SendMail) JobOptions() queue.Options {
	return queue.Options{Tries: 5}
}

(&SendMail{}).Handle(r)
```

</td>
<td>Nothing gives the job to the queue as a value.</td>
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

func (SendMail) DebounceID() int64 { return 1 }
```

</td>
<td>The package neither lists nor dispatches the job. The report is in the package that does.</td>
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
	_, err := model.Query[Post]().
		WhereEq("id", j.PostID).
		Increment(ctx, "builds", 1)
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
	_, err := model.Query[Build]().
		WhereEq("id", j.BuildID).
		Update(ctx, db.Values{"live": true})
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

func (Summarize) JobOptions() queue.Options {
	return queue.Options{Tries: 3}
}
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

func (Summarize) JobOptions() queue.Options {
	return queue.Options{Tries: 3}
}
```

</td>
<td>The method asks whether the read is empty, so it knows what to do then.</td>
</tr>
<tr>
<td>

```go
type RefundOrder struct{ MayRefund bool }

func (j RefundOrder) Handle(ctx context.Context) error {
	if !auth.TokenCan(ctx, "orders:refund") && !j.MayRefund {
		return fmt.Errorf("the token can't refund")
	}
	return nil
}

func (RefundOrder) JobOptions() queue.Options {
	return queue.Options{Tries: 3}
}
```

</td>
<td>The job has another answer, so it may know that this one is false.</td>
</tr>
</tbody>
</table>

A debounced job has no report when a `DebounceFor` isn't a constant, when it embeds a struct, or when a struct of its package embeds it. A read of the user has none when the method compares any text or `ai.Owner` with a value that may be empty, takes the length of a text, switches on one, or gives one to `cmp.Or`, when it sets its context again, when its package calls the method itself, or when it is in another function. An `auth.TokenCan` has none in these cases too, nor when the method reads a `bool` of the job, calls a method of the job that returns one, or calls `auth.CurrentToken`. It has a report only when it decides an `if` alone, itself or in a variable: one without an `else` that does more for a token with the scope, or one that returns for a token without it. Anywhere else, another answer may stand in for it.

The cases are in [`handle.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/queue/handle/handle.go) and [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/queue/handle/unsure.go) for jobs that can't run, in [`boot`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/boot) for listed ones that stop the boot, and in [`optional.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/queue/optional/optional.go) and [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/queue/optional/unsure.go) for optional methods, in [`unknown`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/unknown) for forms that the application doesn't know, in [`released`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/released) for releases, in [`jobsignature`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/jobsignature) for methods with another signature, and in [`callback`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/callback) and [`uncaught`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/uncaught) for callbacks, in [`enclosed`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/enclosed) for chains and batches, in [`debounced`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/debounced) for debounced jobs, and in [`userless`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/userless) for reads of the user.

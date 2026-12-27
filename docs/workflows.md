# Workflows

The workflows that `go.laravel.com/workflow` is given, and the names of their steps, are checked today. The framework looks up the methods of a workflow by name while the program runs, so a type with a method that it can't find compiles.

| Analyzer | Reports |
| --- | --- |
| [`workflow`](#workflow) | A workflow that [stops the boot or fails each start](#a-workflow-that-the-framework-cant-run), since the framework finds no `Handle` method that it can call, a [step, sleep, or wait](#a-name-that-a-workflow-reaches-twice) that fails each run, since its name is used twice, a [sleep or a token](#a-sleep-while-a-task-is-outstanding) that fails it, since a task of `run.Go` is outstanding, a [`workflow.CurrentStep` of the run](#a-step-that-asks-the-run), which panics, a [`queue:"model"` tag](#a-model-that-a-workflow-stores-whole), which does nothing on a workflow, [mail or a text that is sent again](#mail-or-a-text-that-is-sent-again), an [optional method](#a-method-that-the-framework-cant-use), such as `WorkflowOptions`, that has a pointer receiver or another signature, so that the boot stops or each start fails, and a workflow that is [listed as a value and started as a pointer](#a-workflow-in-a-form-that-the-application-doesnt-know), or the other way round, and a [link that expires within a second](#a-link-that-expires-within-a-second) |

## What it reports

| Label | What happens |
| --- | --- |
| ❌ | The code fails when it runs: a panic, an error, an error response, or a boot that stops |
| ⚠️ | Nothing fails, but the result is wrong |

In the examples, `r` is a `*web.Request`, and `deliver` is a function of the package.

Each example is a diff. The code with the `-` lines has the report, and the code with the `+` lines has none.

### workflow

A Go value has only the methods with a value receiver, and a pointer has them all. The framework finds a workflow's methods as the queue finds a job's: `workflows.Checkout{}` lacks each method of `func (w *Checkout)`.

#### A workflow that the framework can't run

`laravel.New` refuses to boot with such a type in its list, and the report on the list is the framework's error, with a hint in parentheses as for a [listed job](queues.md#a-listed-job-that-stops-the-boot). A type whose `Handle` takes a `context.Context` is a job. When you meant a workflow, declare the method as `Handle(run *workflow.Run) error`.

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
<td>❌ <code>the method requests.OnboardUser.Handle has a pointer receiver, so workflows would ignore it: use a value receiver, or register a *requests.OnboardUser instead</code></td>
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
<td>❌ <code>every start of requests.OnboardUser fails, since its Handle method has a pointer receiver and the workflow is a value: give the method a value receiver</code></td>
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
<td>❌ <code>the method requests.Checkout.Handle has the wrong signature: it takes (run *workflow.Run) and returns an error, or a value and an error (declare it as Handle(run *workflow.Run) error, or list it with the jobs)</code></td>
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
<td>❌ <code>every start of requests.Checkout fails, since it is a job: dispatch it with queue.Dispatch</code></td>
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
<td>❌ <code>every start of requests.Order fails, since it isn't a workflow: give it a method Handle(run *workflow.Run) error</code></td>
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
<td>❌ <code>the method requests.Checkout.Failed has the wrong signature: it takes (ctx context.Context, err error) and returns an error (declare it as Failed(ctx context.Context, err error) error)</code></td>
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
<td>❌ <code>every start of requests.Checkout fails, since its Failed method has the wrong signature: declare it as Failed(ctx context.Context, err error) error</code></td>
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
<td>❌ <code>a workflow is nil: list a value of each workflow type, such as workflows.OnboardUser{}</code></td>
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
<td>❌ <code>the step `send` runs twice: give each step its own name</code></td>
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
<td>❌ <code>the step `send` runs twice: give each step its own name (it is in a loop: put the index of each loop around it in the name)</code></td>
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
<td>❌ <code>the sleep `grace` is reached twice: give each sleep its own name</code></td>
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
<td>❌ <code>the token `release.approved` is waited for twice: give each wait its own token</code></td>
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
<td>❌ <code>the inbox read `release.votes #1` is reached twice: read each token's inbox once (open the inbox once, before any loop, and read each value from it)</code></td>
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
<td>❌ <code>the workflow trial sleeps without a name while a task is outstanding: name the sleep, as in run.Sleep(d, workflow.Named("..")), or wait for the task first</code></td>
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
<td>❌ <code>the workflow publish generates a token while a task is outstanding: wait for the task first</code></td>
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
<td>⚠️ <code>the run can end without this Do, since it runs on a goroutine of its own: start the step with run.Go, and wait for it in Handle</code></td>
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
<td>❌ <code>workflow.CurrentStep needs the ctx that a step's work receives, but ctx isn't one: call it inside the work of run.Step (give it ctx, the context of the step, not the run)</code></td>
</tr>
</tbody>
</table>

#### Mail or a text that is sent again

Each time a run goes on after a `run.Sleep`, `Handle` is called from the top. Only the operations of the run are remembered. So mail or a text that `Handle` itself sends before the sleep is sent again. The framework says nothing, so the report is in the analyzer's own words. A send is reported when all of these hold:

| What | Which |
| --- | --- |
| The function | `mail.Send` or `mail.Queue`, or the `Send` or `Queue` of a `*sms.Texter`, as in `sms.To(number).Send(run, text)` |
| Its context | `run` itself |
| Its error | An `if err != nil` right there returns it, as it is or in a `fmt.Errorf` |
| What comes after | A `run.Sleep` of a constant time, with nothing before it that may end the run without an error |

A second send without a recipient or a text returns an error, which then fails the run. So a send that a step was meant to empty shows too, and one whose error is dropped or logged isn't reported. Nor is one whose message is given the run, or has any variable once a step, a sleep, or `run.ID` came before it, since that may be a key by which it is sent once. A `Handle` that gives the run to a function that takes a `*workflow.Run` has no report.

No other work outside a step is looked at: not a notification, a `Mailer` such as that of `mail.To`, an increment, a deferred call, or a send before a `run.SleepUntil`, `run.WaitFor`, `run.WaitWithin`, or `Inbox`.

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
<td>⚠️ <code>mail.Send runs a second time after run.Sleep, since Handle then starts again from the top: call it in run.Do, with the context of the step</code></td>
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
<td>⚠️ <code>the tag queue:"model" of User does nothing in the workflow requests.Trial, since only a job's is read, and the run stores the whole model as JSON: give the workflow the ID of the model instead, and read the model in each step that needs it</code></td>
</tr>
</tbody>
</table>

#### A method that the framework can't use

`WorkflowOptions`, `WorkflowName`, and `Failed` are optional. The framework refuses one with a pointer receiver on a value, or with another signature than its own. The boot stops when the workflow is listed, and each start fails when it isn't. The report on the list is the framework's error, and the one on a start gives the cause in the analyzer's own words, as for [jobs](queues.md#a-method-that-the-queue-cant-use).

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
<td>❌ <code>every start of requests.Checkout fails, since its WorkflowOptions method has a pointer receiver and the workflow is a value: give the method a value receiver</code></td>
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
<td>❌ <code>the method requests.Checkout.WorkflowName has a pointer receiver, so workflows would ignore it: use a value receiver, or register a *requests.Checkout instead</code></td>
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
<td>❌ <code>every start of requests.Checkout fails, since its Failed method has a pointer receiver and the workflow is a value: give the method a value receiver</code></td>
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

 func options() laravel.Options {
 	return laravel.Options{Workflows: []any{Checkout{}}}
 }
```

</td>
<td>❌ <code>the method requests.Checkout.WorkflowOptions has the wrong signature: it takes no arguments and returns workflow.Options (declare it as WorkflowOptions() workflow.Options)</code></td>
</tr>
</tbody>
</table>

Each method with a mistake has a report of its own, at each value of the list, or at the first start of the type in a package that doesn't list it. A pointer is the other fix for a pointer receiver, as for a job: list `&workflows.Checkout{}`, and start a pointer everywhere. When a list that the package can see has the pointer already, the report says only `start a *workflows.Checkout`.

> [!WARNING]
> Up to v0.5.0, the framework ignored such a method without a word. Once it calls a `WorkflowName`, the workflow has another name. The unfinished runs that were saved under the name of its type then fail, since the application no longer knows a workflow of that name.

> [!WARNING]
> Once the framework calls a `WorkflowOptions`, new runs go to its `Queue`, and the unfinished ones stay on theirs. Have a worker work both when you deploy, or no new run goes on.

> [!NOTE]
> A type has one `Handle` method, so it is a job or a workflow, and never both. A workflow given to `queue.Dispatch` is `queuejob`'s to report, and a job given to `workflow.Start` is `workflow`'s. Both read `Failed`, which has one signature for jobs and workflows, and each only on its own.

#### A workflow in a form that the application doesn't know

As for a [job](queues.md#a-job-in-a-form-that-the-application-doesnt-know), a value and a pointer are two types, and the application knows the one in its list. The report on a start of another package is at the list too.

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
<td>❌ <code>*requests.Checkout isn't a workflow the application knows: add *requests.Checkout{} to laravel.Options.Workflows (the list has requests.Checkout{}: don't add this, and start that)</code></td>
</tr>
</tbody>
</table>

#### A link that expires within a second

`workflow.Expires` counts from the moment that the link is made. A link's end is a whole second, so with a duration of zero, the link works until the second in which it is made is over, and with a negative one it may never work. Whoever opens it later gets a 403, and the run goes on waiting. Zero doesn't mean that the link never expires. For that, leave the option out.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Decision = workflow.Token[bool]

 func link(ctx context.Context) (string, error) {
 	return workflow.ResumeURL(ctx, Decision("order-1"), true,
-		workflow.Expires(0))
+		workflow.Expires(72*time.Hour))
 }
```

</td>
<td>❌ <code>this link expires within a second, since workflow.Expires(0) gives it no time: give it a positive duration</code></td>
</tr>
</tbody>
</table>

## When it stays silent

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
<td>The run may end before it sleeps. Only the statements of a <code>Handle</code> that returns only an error are read, those that every run goes through, up to the first that can return without an error. So a send under an <code>if</code>, in a loop, or in another function isn't reported, nor is one in a <code>Handle</code> with a <code>goto</code> or a named result, or in one that the package calls itself.</td>
</tr>
<tr>
<td>

```go
type Decision = workflow.Token[bool]

func link(ctx context.Context, at time.Time) (string, error) {
	return workflow.ResumeURL(ctx, Decision("order-1"), true,
		workflow.Expires(0), workflow.ExpiresAt(at))
}
```

</td>
<td>The last option decides, and its time isn't known. A duration that isn't a constant isn't read either, nor is a link in a test.</td>
</tr>
</tbody>
</table>

The cases are in [`listed`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/listed) and [`started`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/started) for workflows that can't run, in [`repeated`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/repeated) for names that are reached twice, and in [`uncalled`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/uncalled) for optional methods, each with an `unsure.go`, in [`unstarted`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/unstarted) for forms that the application doesn't know, in [`flowsignature`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/flowsignature) for methods with another signature, and in [`concurrent`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/concurrent) for sleeps and tokens beside a task, in [`instep`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/instep) for `workflow.CurrentStep`, in [`wholemodel`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/wholemodel) for tags, in [`abandoned`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/abandoned) for goroutines, in [`replayed`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/replayed) for mail and texts that are sent again, and in [`expired`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/queue/expired) for links.

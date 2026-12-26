# JSON values

Laravel stores jobs, and much else, as JSON with `encoding/json/v2`. That package refuses some types whatever their value, such as a `time.Duration`, which `encoding/json` took. The code compiles, and then every dispatch of the job fails, on the `sync` connection too. Other values are stored, and fail later, when a worker reads them back. The jobs and callbacks of `go.laravel.com/queue`, what `go.laravel.com/workflow` stores of a run, and the other values that the framework stores or sends as JSON are checked today.

| Analyzer | Reports |
| --- | --- |
| [`jsontype`](#jsontype) | A [job or a callback](#a-job-that-json-cant-hold) that fails each time it is dispatched, since JSON can't hold its type, one that [the worker can't read back](#a-job-that-the-worker-cant-read-back), one that [loses a value](#a-value-that-a-job-loses), a job that [reads or saves a column that JSON left out](#a-column-that-a-job-empties), such as a password, a [model from the cache](#a-column-that-the-cache-loses) that does, the same mistakes in [what a workflow stores](#what-a-workflow-stores), and a [value that is stored or sent outside a job](#a-value-that-is-stored-or-sent-outside-a-job), such as that of a cache, a response, or a queued email |

## What it reports

In the examples, `r` is a `*web.Request`, `Import` is a job, `Onboard` is a workflow, and `Notice` is a notification that sends its `Message` as an email. `sendAfter`, `deliver`, and `exported` are functions of the package.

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

#### A column that a job empties

A model hides its secret columns from a response with the tag `json:"-"`. A job that holds a model stores it as JSON too, unless the field is tagged `queue:"model"`. So the job gets the model without these columns, and nothing says so. A column that it reads has no value. `model.Save` writes every column, so it empties them in the row.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type User struct {
 	ID       int64
 	Name     string
 	Password string `json:"-"`
 }

 type Rename struct {
-	User User
+	User User `queue:"model"`
 	Name string
 }

 func (j Rename) Handle(ctx context.Context) error {
 	j.User.Name = j.Name

 	return model.Save(ctx, &j.User)
 }

 queue.Dispatch(r, Rename{User: User{ID: 1}, Name: "Ada"})
```

</td>
<td><code>model.Save empties password in the row, since the queue stores the User of requests.Rename as JSON, which leaves out Password for the tag json:"-": tag User with queue:"model", which reads the row again for the job</code></td>
</tr>
<tr>
<td>

```diff
 type Member struct {
 	ID    int64
 	Token string `json:"-"`
 }

 type Invite struct {
-	Member Member
+	MemberID int64
 }

 func (w Invite) Handle(run *workflow.Run) error {
 	return run.Do("send", func(ctx context.Context) error {
-		return deliver(ctx, w.Member.Token)
+		member, err := model.Find[Member](ctx, w.MemberID)
+		if err != nil {
+			return err
+		}
+
+		return deliver(ctx, member.Token)
 	})
 }

-workflow.Start(r, Invite{Member: Member{ID: 1}})
+workflow.Start(r, Invite{MemberID: 1})
```

</td>
<td><code>w.Member.Token never has a value here, since the run stores the Member of requests.Invite as JSON, which leaves out Token for the tag json:"-": give the workflow the ID of the model instead, and read the model in each step that needs it</code></td>
</tr>
</tbody>
</table>

The analyzer reads the methods that the framework calls on what it has read back: `Handle` and `Failed` of a job or a workflow, and `Then`, `Catch`, and `Finally` of a callback. It reports the first such use of each field.

> [!IMPORTANT]
> With the tag `queue:"model"`, the worker reads the row again before the job runs.
>
> - Changes that the dispatch made to the model and didn't save are lost. Save them first, or give the job the new values in fields of their own.
> - When the row is gone, the job is removed without running. To fail it instead, set `FailWhenMissingModels` in its `JobOptions`.

The report names no fix where the tag may lose something:

| The job | What the tag would do |
| --- | --- |
| Saves its model without a change of its own | Drop the changes that it may be there to save |
| Needs a relationship of the model in any of its methods, or gives the model to a function that may | Store none |
| Holds two models of one type, such as `Before` and `After` | Read one row for both, when they are the same one |
| Embeds a struct | Stop the boot |
| Uses `db.Connection` | Read the row from the default database |

> [!NOTE]
> The result of a step is stored as JSON too. So read a model in the step that uses a hidden column, and not in one before it.

#### A column that the cache loses

The cache holds a value as JSON. `cache.Remember` and `cache.Flexible` give what their function returns whole on the call that runs it, and each later one gives what JSON read back, without the columns tagged `json:"-"`. So a test that calls once passes. The report is of a model in a variable that a call of `cache.Get`, `Pull`, `Remember`, or `Flexible` declares, where the code then reads such a column, or saves the model. The framework says nothing, so it is in the analyzer's own words.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-user, err := cache.Remember(r, "admin", time.Hour, func(ctx context.Context) (Account, error) {
-	return model.Find[Account](ctx, 1)
-})
+user, err := model.Find[Account](r, 1)
 if err != nil {
 	return
 }
 _ = deliver(r, user.Password)
```

</td>
<td><code>user.Password is empty when the model comes from the cache, since cache.Remember reads it from JSON, which leaves out Password for the tag json:"-": cache its ID, and find the model by it</code></td>
</tr>
</tbody>
</table>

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
<tr>
<td>

```diff
 func start(r *web.Request) error {
-	ctx := log.WithHidden(r, "waited", time.Second)
+	ctx := log.WithHidden(r, "waited_seconds", 1)
 	_, err := workflow.Start(ctx, Onboard{})

 	return err
 }
```

</td>
<td><code>every start of a workflow with the hidden value time.Duration fails, since encoding/json/v2 can't encode it: use an int64 instead, such as a number of seconds</code></td>
</tr>
<tr>
<td>

```diff
-type Track struct{ For time.Duration }
+type Track struct{ Seconds int64 }

 func (Track) TransportOption() string { return "track" }

 type Welcome struct{}

 func (Welcome) Build(ctx context.Context) mail.Message {
 	return mail.Message{
 		Subject: "Welcome",
 		Text:    "Hello!",
 		Options: []mail.TransportOption{Track{}},
 	}
 }

 func welcome(r *web.Request, to mail.Address) error {
 	return mail.To(to).Queue(r, Welcome{})
 }
```

</td>
<td><code>every queued requests.Welcome with the option requests.Track fails, since encoding/json/v2 can't encode its field For of type time.Duration: use an int64 instead, such as a number of seconds</code></td>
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
> A workflow with a field tagged `queue:"model"` is stored with the whole model, and not with its ID as a job is. [`workflow`](queues.md#a-model-that-a-workflow-stores-whole) reports the tag.

#### A value that is stored or sent outside a job

The framework stores and sends much else as JSON with the same package.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-type Stats struct{ Took time.Duration }
+type Stats struct{ Seconds int64 }

 func save(r *web.Request) error {
 	return cache.Put(r, "stats", Stats{}, time.Hour)
 }
```

</td>
<td><code>every caching of requests.Stats fails, since encoding/json/v2 can't encode its field Took of type time.Duration: use an int64 instead, such as a number of seconds</code></td>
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

 func rank(ctx context.Context) (Level, error) { return 1, nil }

 func level(r *web.Request) (Level, error) {
 	return cache.Remember(r, "level", time.Hour, rank)
 }
```

</td>
<td><code>the cache never gives requests.Level back, since encoding/json/v2 can't decode it from the text that its own method writes: give requests.Level an UnmarshalText method</code></td>
</tr>
<tr>
<td>

```diff
 func stats(r *web.Request) *web.Response {
-	return web.JSON(map[string]any{"took": time.Since(time.Now())})
+	return web.JSON(map[string]any{"seconds": time.Since(time.Now()).Seconds()})
 }
```

</td>
<td><code>this response with map[string]interface {} fails, since encoding/json/v2 can't encode its element ["took"] of type time.Duration: use an int64 instead, such as a number of seconds</code></td>
</tr>
<tr>
<td>

```diff
-client := httpclient.JSON(map[string]any{"wait": time.Minute})
+client := httpclient.JSON(map[string]any{"wait": 60})
 client.Post(r, "https://example.com")
```

</td>
<td><code>this request with the JSON body map[string]interface {} fails, since encoding/json/v2 can't encode its element ["wait"] of type time.Duration: use an int64 instead, such as a number of seconds</code></td>
</tr>
<tr>
<td>

```diff
 func remember(r *web.Request) {
-	r.Session().Put("idle", time.Minute)
+	r.Session().Put("idle", 60)
 }
```

</td>
<td><code>every session write of time.Duration panics, since encoding/json/v2 can't encode it: use an int64 instead, such as a number of seconds</code></td>
</tr>
<tr>
<td>

```diff
 type Prefs struct {
-	Every time.Duration
+	EverySeconds int64
 }

 type Profile struct {
 	ID    int64
 	Prefs db.JSON[Prefs]
 }
```

</td>
<td><code>every write of a db.JSON column of requests.Prefs fails, since encoding/json/v2 can't encode its field Every of type time.Duration: use an int64 instead, such as a number of seconds</code></td>
</tr>
<tr>
<td>

```diff
 func wait(r *web.Request) error {
 	_, err := db.Table("jobs").Where("id", "=", 1).Update(r, db.Values{
-		"meta->wait": time.Minute,
+		"meta->wait": 60,
 	})

 	return err
 }
```

</td>
<td><code>every write of time.Duration into a JSON column fails, since encoding/json/v2 can't encode it: use an int64 instead, such as a number of seconds</code></td>
</tr>
<tr>
<td>

```diff
-func window(ctx context.Context, _ feature.Global) (time.Duration, error) {
-	return time.Minute, nil
+func window(ctx context.Context, _ feature.Global) (int64, error) {
+	return 60, nil
 }

 func flag() feature.Definition {
 	return feature.Define("window", window)
 }
```

</td>
<td><code>every activation of a feature with a non-zero time.Duration fails, since encoding/json/v2 can't encode it: use an int64 instead, such as a number of seconds</code></td>
</tr>
<tr>
<td>

```diff
-type Shipped struct{ Took time.Duration }
+type Shipped struct{ Seconds int64 }

 func (Shipped) BroadcastOn() []broadcast.Channel {
 	return []broadcast.Channel{broadcast.Public("orders")}
 }

 broadcast.From(r).Event(r, Shipped{})
```

</td>
<td><code>every broadcast of requests.Shipped fails, since encoding/json/v2 can't encode its field Took of type time.Duration: use an int64 instead, such as a number of seconds</code></td>
</tr>
<tr>
<td>

```diff
-type Snooze struct{ For time.Duration }
+type Snooze struct{ Seconds int64 }

 func (Snooze) Handle(context.Context, *slack.Interaction) error { return nil }

 func later() slack.Element {
 	return slack.Button{Label: "Later", Action: Snooze{}}
 }
```

</td>
<td><code>every message with the action requests.Snooze fails, since encoding/json/v2 can't encode its field For of type time.Duration: use an int64 instead, such as a number of seconds</code></td>
</tr>
</tbody>
</table>

| What | When it fails |
| --- | --- |
| A value of `cache`: `Put`, `PutMany`, `Add`, `CompareAndSwap`, and `Remember` and `Flexible` | In the call, which returns the error |
| The type that `Remember` and `Flexible` read back | Never with an error: the function runs again each time. `Get`, `Many`, and `Pull` of a `time.Duration`, or of an interface with methods, fail each time that a value is stored |
| The body given to `httpclient.JSON` | When a request is sent, which returns the error |
| `web.JSON`, `web.Created`, the items of a `web.JSONStream`, the data of a `web.Event` that is sent where it is written | As the response is written: a 500, or a stream that is cut short |
| `inertia.Flash`, `Session.Put`, `Flash`, `Now`, and `Response.With` | In the call, which panics |
| `crypt.Encrypt` | In the call, which returns the error |
| The `Schemas` of a `head.Head` | As the head is rendered |
| A `db.JSON` or `crypt.Encrypted` column, `WhereJSONContains`, and a path such as `meta->wait` in the `db.Values` of an update | As the query is built or runs |
| The value of a feature | When it is stored. A zero value isn't encoded. A value that doesn't decode is resolved again in each request |
| The payload and the Inertia props of a broadcast event | As the event is broadcast |
| The action of a Slack button or menu | As the message is checked, and, for one that can't be read back, at the click |
| A value of `log.WithHidden`, in the context of a start of a workflow in the same function | In the call, which returns the error, on every connection |
| A transport option of an email, in a call of `Queue` or `QueueEmail` | In the call, which returns the error. An email that is sent at once isn't encoded |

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
<tr>
<td>

```go
type User struct {
	ID       int64
	Name     string
	Password string `json:"-"`
}

type Rename struct{ User User }

func (j Rename) Handle(ctx context.Context) error {
	if err := model.Refresh(ctx, &j.User); err != nil {
		return err
	}
	j.User.Name = "Ada"

	return model.Save(ctx, &j.User)
}

queue.Dispatch(r, Rename{User: User{ID: 1}})
```

</td>
<td>The job reads the row before it saves it. A model whose address another function gets, but for <code>model.Save</code>, <code>model.Load</code>, and the like, may have been filled.</td>
</tr>
<tr>
<td>

```go
type User struct {
	ID       int64
	Password string `json:"-"`
}

type Verify struct{ User User }

func (j Verify) Handle(ctx context.Context) error {
	return check(ctx, j.User)
}

func check(ctx context.Context, user User) error {
	return deliver(ctx, user.Password)
}

queue.Dispatch(r, Verify{User: User{ID: 1}})
```

</td>
<td>The password is empty, but only the method that the framework calls is read, and not the functions that it calls.</td>
</tr>
<tr>
<td>

```go
type User struct {
	ID       int64
	Password string `json:"-"`
}

type Verify struct{ User User }

func (j Verify) Handle(ctx context.Context) error {
	return deliver(ctx, j.User.Password)
}
```

</td>
<td>Nothing in the package dispatches the job or lists it, as in <code>var All = []any{Verify{}}</code>, so it may run in another way.</td>
</tr>
<tr>
<td>

```go
type Admin struct {
	ID       int64
	Password string `json:"-"`
}

func change(*Admin) {}

func show(ctx context.Context) error {
	user, _, err := cache.Get[Admin](ctx, "admin")
	change(&user)
	_ = deliver(ctx, user.Password)
	return err
}
```

</td>
<td>A model that other code may fill isn't read, as for a job. Only a variable that the call of the cache declares is read, in the function that declares it.</td>
</tr>
<tr>
<td>

```go
type Level int

func (l Level) MarshalText() ([]byte, error) {
	return strconv.AppendInt(nil, int64(l), 10), nil
}

cache.Put(r, "level", Level(1), time.Hour)
```

</td>
<td>What reads the value may read it as another type, such as a string. Only <code>Remember</code> and <code>Flexible</code> store a value and read it as the same type.</td>
</tr>
<tr>
<td>

```go
type Level int

func (l Level) MarshalText() ([]byte, error) {
	return strconv.AppendInt(nil, int64(l), 10), nil
}

func level(r *web.Request) (Level, error) {
	if _, err := cache.IncrementOrAdd(r, "level", 1, time.Hour); err != nil {
		return 0, err
	}
	level, _, err := cache.Get[Level](r, "level")

	return level, err
}
```

</td>
<td>Something else may have stored the value, such as a counter, whose number is read as a <code>Level</code>. A <code>db.JSON[Level]</code> column that another program fills is right too.</td>
</tr>
<tr>
<td>

```go
type Prefs struct{ Every time.Duration }

func every(prefs db.JSON[Prefs]) time.Duration {
	kept := struct{ Prefs db.JSON[Prefs] }{prefs}

	return kept.Prefs.V.Every
}
```

</td>
<td>A struct type without a name may only hold the value for the code around it. Only the fields of a declared type, such as <code>type Profile struct</code>, are read as columns. So a mistake in a <code>var row struct{…}</code> that <code>FirstInto</code> fills has no report either.</td>
</tr>
<tr>
<td>

```go
db.Table("jobs").UpdateOrInsert(r,
	db.Values{"meta->wait": time.Minute},
	db.Values{"name": "import"},
)
```

</td>
<td>The first values are a lookup, which compares a number with what the path holds. So are those of <code>AssertDatabaseHas</code>. Only the values of an update are encoded.</td>
</tr>
<tr>
<td>

```go
type Vote struct {
	ID     int64
	choice string
}

func (v Vote) ActionName() string { return "vote." + v.choice }

func (Vote) Handle(context.Context, *slack.Interaction) error { return nil }

func yes() slack.Element {
	return slack.Button{Label: "Yes", Action: Vote{ID: 1, choice: "yes"}}
}
```

</td>
<td>The button calls <code>ActionName</code> before it stores the action, so the method can read the field.</td>
</tr>
<tr>
<td>

```go
type Stats struct{ Took time.Duration }

func events(stats Stats) []web.Event {
	return []web.Event{{Data: stats}}
}
```

</td>
<td>The caller may put other data in the event. Only one that is written in <code>web.Events</code>, <code>web.StreamEvents</code>, or a <code>web.EventStream</code> is certain to be sent as it is.</td>
</tr>
<tr>
<td>

```go
func traced(r *web.Request) context.Context {
	return log.WithHidden(r, "waited", time.Second)
}
```

</td>
<td>A value that no workflow carries is right. A context from another function, or one that a path may change, isn't followed.</td>
</tr>
<tr>
<td>

```go
func imported(r *web.Request) error {
	_, err := queue.Dispatch(log.WithHidden(r, "waited", time.Second), Import{})

	return err
}
```

</td>
<td>The <code>sync</code> connection, the default without a database, runs the job at once, and the job reads the value. On a connection that stores jobs, the dispatch fails.</td>
</tr>
<tr>
<td>

```go
type Track struct{ For time.Duration }

func (Track) TransportOption() string { return "track" }

func shipped(r *web.Request, customer Customer) error {
	return notification.Queue(r, Notice{Message: mail.Message{
		Subject: "Shipped",
		Text:    "It is on its way.",
		Options: []mail.TransportOption{Track{}},
	}}, customer)
}
```

</td>
<td>The queue skips a notifiable without a route for the channel, so it isn't certain that the email is encoded.</td>
</tr>
<tr>
<td>

```go
func save(r *web.Request, value any) error {
	return cache.Put(r, "value", value, time.Hour)
}
```

</td>
<td>The value is in an interface, so its type isn't known.</td>
</tr>
<tr>
<td>

```go
cache.Put(r, "wait", time.Minute, 0)
```

</td>
<td>Nothing is stored for a lifetime that isn't positive.</td>
</tr>
</tbody>
</table>

A job without a `Handle` method that the queue can call has no report here. The queue fails before it encodes one, and [`queuejob`](queues.md#queuejob) reports it. [`workflow`](queues.md#workflow) reports a workflow without one.

The cases are in the packages of [`testdata/json`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/json).

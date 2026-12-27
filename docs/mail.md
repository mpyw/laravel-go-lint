# Mail and notifications

An email, a text message, or a notification can compile and still never reach its recipient, or reach them without what you wrote. Such mistakes are reported today. [`rawinput`](web.md#a-requests-text-in-slack-markup) reports the text of a request in the markup of a Slack message.

| Analyzer | Reports |
| --- | --- |
| [`notification`](#notification) | A notification that panics when it is sent: it builds a message that its notifiable can't receive or that no channel sends, or it goes to a route of the wrong type |
| [`queuemessage`](#queuemessage) | An email, a text message, or a notification that is given a delay, a queue, a connection, or tries, and is then sent at once, and an email with a `Backoff` and a single try |
| [`slackaction`](#slackaction) | A button or a menu of a Slack message that does nothing, since the application doesn't list its action, and an action whose `JobOptions` is ignored |
| [`mailbody`](#mailbody) | An HTML beside a `View`, or a `TextView` beside a `Text`, which the email never holds |

## What it reports

| Label | What happens |
| --- | --- |
| ❌ | The code fails when it runs: a panic, an error, an error response, or a boot that stops |
| ⚠️ | Nothing fails, but the result is wrong |

In the examples, `User` is a model with an `Email` and a `Phone`, but without an address on any channel. `r` is a request, `customer` is an address, `shipped` is an email, and `paid` is a notification. `Approve` and `Refund` are Slack actions.

Each example is a diff. The code with the `-` lines has the report, and the code with the `+` lines has none.

### notification

Laravel builds the messages for all recipients before it sends any. So one of these mistakes stops the whole send, for the other recipients and channels too. Each report is the panic, in the framework's words.

#### A notifiable that can't receive a message

The second parameter of `Messages` is the notifiable. Its type needs a method for each channel that `Messages` fills in:

| Message | Method of the notifiable |
| --- | --- |
| `Mail` | `MailAddress() mail.Address` |
| `sms.Text` | `SMSNumber() string` |
| `slack.Message` | `SlackRoute() slack.Route` |

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type InvoicePaid struct{ ID int64 }

 func (n InvoicePaid) Messages(
 	ctx context.Context, user *User,
 ) (notification.Messages, error) {
 	return notification.Messages{
 		Mail: mail.Message{Subject: "Your invoice is paid"},
 	}, nil
 }
+
+func (u *User) MailAddress() mail.Address {
+	return mail.Addr(u.Email)
+}
```

</td>
<td>❌ <code>*requests.User can't receive the mail channel: implement mail.Recipient (give requests.User a method MailAddress() mail.Address)</code></td>
</tr>
<tr>
<td>

```diff
 type InvoicePaid struct{ ID int64 }

 func (n InvoicePaid) Messages(
 	ctx context.Context, user *User,
 ) (notification.Messages, error) {
 	messages := notification.Messages{}
 	if n.ID > 0 {
 		text := sms.Text{Body: "Your invoice is paid"}
 		messages.Channels = append(messages.Channels, text)
 	}

 	return messages, nil
 }
+
+func (u *User) SMSNumber() string { return u.Phone }
```

</td>
<td>❌ <code>*requests.User can't receive the sms channel: implement sms.Notifiable (give requests.User a method SMSNumber() string)</code>. The messages may be built in a variable</td>
</tr>
<tr>
<td>

```diff
 type Team struct{ Channel string }

 func (t *Team) SlackRoute() slack.Route {
 	return slack.Route{Channel: t.Channel}
 }

 type Deployed struct{}

 func (Deployed) Messages(
-	ctx context.Context, team Team,
+	ctx context.Context, team *Team,
 ) (notification.Messages, error) {
 	return notification.Messages{
 		Channels: []any{slack.Message{Text: "Deployed"}},
 	}, nil
 }
```

</td>
<td>❌ <code>requests.Team can't receive the slack channel: implement slack.Notifiable (take a *requests.Team in Messages, since SlackRoute has a pointer receiver)</code>. The notifiable is a value</td>
</tr>
</tbody>
</table>

#### A message that no channel sends

Laravel finds the channel of a message in `Channels` by its exact type.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Shipped struct{}

 func (Shipped) Messages(
 	ctx context.Context, to notification.Routes,
 ) (notification.Messages, error) {
 	return notification.Messages{
-		Channels: []any{&sms.Text{Body: "Shipped"}},
+		Channels: []any{sms.Text{Body: "Shipped"}},
 	}, nil
 }
```

</td>
<td>❌ <code>no channel sends *sms.Text: register the channel's package, or add the channel to Options.NotificationChannels (remove the &amp;: a channel sends sms.Text)</code>. A <code>*slack.Message</code> is reported too, and so is a <code>nil</code>, which you can leave out</td>
</tr>
</tbody>
</table>

#### A route of the wrong type

A `notification.Routes` holds a `mail.Address` for `"mail"`, a `string` for `"sms"`, and a `slack.Route` for `"slack"`. A route of another type panics when a notification that is sent to it has a message for that channel. Without one, the route has no effect.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-ops := notification.Routes{"mail": "ops@example.com"}
+ops := notification.Routes{
+	"mail": mail.Addr("ops@example.com"),
+}
 _ = ops
```

</td>
<td>❌ <code>the mail route in notification.Routes is a string, but the channel takes a mail.Address</code></td>
</tr>
<tr>
<td>

```diff
 type Phone string

 phone := Phone("+15555550123")
-ops := notification.Routes{"sms": phone}
+ops := notification.Routes{"sms": string(phone)}
 _ = ops
```

</td>
<td>❌ <code>the sms route in notification.Routes is a requests.Phone, but the channel takes a string</code>. The type must be exactly the channel's</td>
</tr>
<tr>
<td>

```diff
 ops := notification.Routes{
-	"slack": "https://hooks.slack.com/services/T0/B0/XXXX",
+	"slack": slack.Route{
+		Webhook: "https://hooks.slack.com/services/T0/B0/XXXX",
+	},
 }
 _ = ops
```

</td>
<td>❌ <code>the slack route in notification.Routes is a string, but the channel takes a slack.Route (put a webhook's URL in slack.Route{Webhook: ...}, or a channel in slack.Route{Channel: ...})</code></td>
</tr>
</tbody>
</table>

### queuemessage

`Delay`, `OnQueue`, and `OnConnection` choose how a message goes through the queue, and so do `Tries` and `Backoff` for an email. Only `Queue` and `QueueAll` put it there. `Send` delivers it at once, in the request, and ignores all of them without a word: an email that fails isn't tried again. In Laravel for PHP, `Mail::to($user)->later(...)` is one call, and a mailable with `ShouldQueue` is queued by `send` too.

The report is in our words, since the framework says nothing.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 _ = mail.To(customer).
 	Delay(10*time.Minute).
-	Send(r, shipped)
+	Queue(r, shipped)
```

</td>
<td>⚠️ <code>Send sends this email at once, since only Queue reads Delay: call Queue</code></td>
</tr>
<tr>
<td>

```diff
 _ = mail.To(customer).
 	Tries(8).
 	Backoff(10*time.Second, time.Minute).
-	Send(r, shipped)
+	Queue(r, shipped)
```

</td>
<td>⚠️ <code>Send sends this email at once, since only Queue reads Tries and Backoff: call Queue</code></td>
</tr>
<tr>
<td>

```diff
-_ = notification.OnQueue("low").Send(r, paid, customer)
+_ = notification.OnQueue("low").Queue(r, paid, customer)
```

</td>
<td>⚠️ <code>Send sends this notification at once, since only Queue reads OnQueue: call Queue</code></td>
</tr>
<tr>
<td>

```diff
 _ = sms.To("+15555550123").
 	OnConnection("redis").
 	Delay(time.Hour).
-	Send(r, "How was your stay?")
+	Queue(r, "How was your stay?")
```

</td>
<td>⚠️ <code>Send sends this text message at once, since only Queue reads OnConnection and Delay: call Queue</code></td>
</tr>
</tbody>
</table>

`Queue` isn't `Send` with a delay in all else:

- It needs a queue worker that runs.
- It returns before the provider answers. When the provider refuses the message, the job fails, and `Queue` has returned no error. Code that shows that error to the user has to find it elsewhere.
- An email with an attachment of `mail.AttachFS` can't be queued, and `Queue` returns an error for it. Attach the file with `mail.AttachDisk`, `mail.AttachFile`, or `mail.AttachData`.

To send the message at once on purpose, remove the calls before `Send`.

An email that is queued with `Tries(1)` fails for good on its first error, so its `Backoff` is never used:

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 _ = mail.To(customer).
-	Tries(1).
+	Tries(3).
 	Backoff(10*time.Second, time.Minute).
 	Queue(r, shipped)
```

</td>
<td>⚠️ <code>this Backoff is never used, since this email has a single try: set Tries to 2 or more</code></td>
</tr>
</tbody>
</table>

`Tries` counts the first try too, not the retries alone. When one try is right, remove the `Backoff`. Without `Tries`, or with `Tries(0)`, an email has the tries of `MAIL_TRIES`, which are 3 by default. A text message and a notification have no `Tries` of their own.

### slackaction

A button or a menu of a Slack message carries an action. Slack sends the action's name back with a click, and Laravel looks for it among `laravel.Options.SlackActions` and those of the application's packages. When it isn't there, the click does nothing: Slack shows no error, and the log has a warning. The report is in our words.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func Options(routes laravel.Routes) laravel.Options {
 	return laravel.Options{
 		Routes: routes,
 		SlackActions: []slack.Action{
 			Approve{},
+			Refund{},
 		},
 	}
 }

 func button(id int64) slack.Button {
 	return slack.Button{
 		Label:  "Refund",
 		Action: Refund{InvoiceID: id},
 	}
 }
```

</td>
<td>⚠️ <code>a click on this button or menu does nothing, since the application doesn't list requests.Refund: add requests.Refund{} to laravel.Options.SlackActions</code></td>
</tr>
</tbody>
</table>

The button is mostly in another package than the options. The report is then at the list, or at the `laravel.Options` when it has `Routes` and no list, and names the file and the line of the button. The package of the options has to import that of the button, at any depth, as it does when its routes or its jobs send the message.

A button of a package that imports that of the options has the report without the fix, since the options may not be able to import its action.

> [!WARNING]
> Two programs can get a wrong report:
>
> - One whose `main` appends to the `SlackActions` of what `bootstrap.Options()` returns. The report is in `bootstrap`, which can't see `main`.
> - One with a second application that imports the package of the buttons only for a plain message. The buttons are never posted there, and its options need no action.
>
> List the action there too, or silence the line. With golangci-lint, a `//nolint:laravelgolint` on it works.

An action is found by its name, which is that of its type, or what its `ActionName` method returns. So a button with the type of an old name has no report when a listed action has that name.

A name with a `#` in it runs on no click, whether the action is listed or not. A button carries the name with a `#` after it, and Laravel takes what comes before the first `#` for the name.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Resend struct{ InvoiceID int64 }

 func (Resend) ActionName() string {
-	return "resend#v2"
+	return "resend.v2"
 }

 func (Resend) Handle(context.Context, *slack.Interaction) error {
 	return nil
 }
```

</td>
<td>⚠️ <code>a click never runs requests.Resend, since the framework cuts an action's name at its first "#": take the "#" out of the name</code></td>
</tr>
</tbody>
</table>

A click runs the action as a job, with the queue, the tries, and the timeout of its `JobOptions` method. Laravel makes the action again as the type that the application lists, and asks that for the method. A value has no method with a pointer receiver, and a method with another signature isn't Laravel's. The action then runs with the default options, without a word: on the default queue, and with a single try. For a job, a dispatch fails.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Charge struct{ Approve }

-func (*Charge) JobOptions() queue.Options {
+func (Charge) JobOptions() queue.Options {
 	return queue.Options{Queue: "billing", Tries: 3}
 }

 func Options(routes laravel.Routes) laravel.Options {
 	return laravel.Options{
 		Routes:       routes,
 		SlackActions: []slack.Action{Charge{}},
 	}
 }
```

</td>
<td>⚠️ <code>requests.Charge runs with the default options, since its JobOptions method has a pointer receiver and the action is a value: give the method a value receiver</code></td>
</tr>
<tr>
<td>

```diff
 type Charge struct{ Approve }

-func (Charge) JobOptions() *queue.Options {
-	return &queue.Options{Queue: "billing", Tries: 3}
+func (Charge) JobOptions() queue.Options {
+	return queue.Options{Queue: "billing", Tries: 3}
 }

 func Options(routes laravel.Routes) laravel.Options {
 	return laravel.Options{
 		Routes:       routes,
 		SlackActions: []slack.Action{Charge{}},
 	}
 }
```

</td>
<td>⚠️ <code>requests.Charge runs with the default options, since its JobOptions method has the wrong signature: declare it as JobOptions() queue.Options</code></td>
</tr>
</tbody>
</table>

The report is at the action in the list, or at the variable that holds the list. The lists of a package's `Registrar.SlackActions` count too.

### mailbody

A `mail.Message` takes its HTML body from `View`, or else from `HTML`, and its plain-text body from `Text`, or else from `TextView`. The field that loses is never read. Nothing says so, and the email goes out without what it holds.

The report is in our words, since the framework says nothing.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 _ = mail.To(customer).Send(r, mail.Message{
 	Subject: "Your order has shipped",
 	View:    "mails.shipped",
-	HTML:    "<p>Your order has shipped.</p>",
 })
```

</td>
<td>⚠️ <code>this HTML is never sent, since View replaces it: remove HTML or View</code></td>
</tr>
<tr>
<td>

```diff
 _ = mail.To(customer).Send(r, mail.Message{
 	Subject:  "Your order has shipped",
 	Text:     "Your order has shipped.",
-	TextView: "mails.shipped",
 })
```

</td>
<td>⚠️ <code>this TextView is never rendered, since Text replaces it: remove TextView or Text</code></td>
</tr>
</tbody>
</table>

A literal is read where the framework gets it as it is written: given to a function of Laravel, or set as the `Mail` of a `notification.Messages`. One that a `Build` method returns, or a function that gives a `mail.Mailable`, is read once a package gives that email to Laravel in one of these two ways. In the package that declares the method or the function, the report is at the field. In any other, it is at the first place that sends the email, and ends with the name, such as `in mails.Welcome.Build`.

## When it stays silent

### Silent cases of `notification`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
type Welcome struct{}

func (Welcome) Messages(
	ctx context.Context, to any,
) (notification.Messages, error) {
	return notification.Messages{
		Mail: mail.Message{Subject: "Welcome"},
	}, nil
}
```

</td>
<td>The notifiable is an interface, so it may hold a type that can receive the email. The same goes for a type parameter</td>
</tr>
<tr>
<td>

```go
type Alert struct{ Text string }

type Failed struct{}

func (Failed) Messages(
	ctx context.Context, user *User,
) (notification.Messages, error) {
	return notification.Messages{
		Channels: []any{Alert{Text: "It failed"}},
	}, nil
}
```

</td>
<td>The application, or a package, may have a channel for the type. The options that list it are most often in another package. So a <code>mail.Message</code> or a <code>string</code> in <code>Channels</code> isn't reported either</td>
</tr>
<tr>
<td>

```go
type Reminder struct{ Email mail.Mailable }

func (n Reminder) Messages(
	ctx context.Context, user *User,
) (notification.Messages, error) {
	return notification.Messages{Mail: n.Email}, nil
}
```

</td>
<td>The email may be nil, which sends none</td>
</tr>
<tr>
<td>

```go
type Digest struct{}

func texts() []any {
	return []any{sms.Text{Body: "Your digest"}}
}

func (Digest) Messages(
	ctx context.Context, user *User,
) (notification.Messages, error) {
	return notification.Messages{Channels: texts()}, nil
}
```

</td>
<td>The analyzer doesn't follow the messages out of <code>Messages</code>, nor a list in a variable of its own</td>
</tr>
<tr>
<td>

```go
type Paid struct{}

func (Paid) Messages(
	ctx context.Context, user *User,
) (notification.Messages, error) {
	return notification.Messages{
		Mail: mail.Message{Subject: "Paid"},
	}, nil
}

type Forwarded struct{ User *User }

func (n Forwarded) Messages(
	ctx context.Context, to notification.Routes,
) (notification.Messages, error) {
	return Paid{}.Messages(ctx, n.User)
}
```

</td>
<td>Another notification calls <code>Paid</code>'s method, and sends its email to a notifiable of another type. A call in a test doesn't count. One in another package isn't seen, nor is a call through an interface</td>
</tr>
<tr>
<td>

```go
ops := notification.Routes{}
ops["mail"] = "ops@example.com"
```

</td>
<td>Only the routes in a literal are read, with constant names</td>
</tr>
</tbody>
</table>

Messages returned beside an error in a variable, as in `return messages, err`, aren't checked, also when the error is nil. The framework drops them when it isn't.

A channel of your own that sends a `*sms.Text` or a `*slack.Message` is seen only in the package of the notification. With one in another package, the report on such a pointer is wrong. A notifier that a program makes itself, with `notification.New`, is taken to have the channels of the application.

The cases are in [`channel.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/event/channel/channel.go), [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/event/channel/unsure.go), [`ownchannel.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/event/ownchannel/ownchannel.go), and [`ondemand.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/event/ondemand/ondemand.go).

### Silent cases of `queuemessage`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
mailer := mail.To(customer).Delay(10 * time.Minute)
_ = mailer.Send(r, shipped)
```

</td>
<td>Only a chain of calls is read, not a variable. The email is sent at once.</td>
</tr>
<tr>
<td>

```go
_ = mail.To(customer).Delay(0).Send(r, shipped)
```

</td>
<td>This is right: there is no delay to lose.</td>
</tr>
<tr>
<td>

```go
mailer := mail.To(customer).Tries(1)
_ = mailer.Backoff(time.Minute).Queue(r, shipped)
```

</td>
<td>The <code>Tries</code> is in another chain. The email has a single try.</td>
</tr>
<tr>
<td>

```go
func ship(r *web.Request, tries int) error {
	return mail.To(customer).
		Tries(tries).
		Backoff(time.Minute).
		Queue(r, shipped)
}
```

</td>
<td>The number of tries is known only when the program runs.</td>
</tr>
</tbody>
</table>

A file of a test has no report. The cases are in [`delayed.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/event/delayed/delayed.go) and [`tries.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/event/delayed/tries.go).

### Silent cases of `slackaction`

One list that can't be read silences each report of the application: the action may be in it. A list is read when it is written in the options, in a call of `Registrar.SlackActions`, or as a variable of a package that nothing changes.

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
func Options(routes laravel.Routes) laravel.Options {
	return laravel.Options{
		Routes:       routes,
		SlackActions: listedActions(),
	}
}

func button(id int64) slack.Button {
	return slack.Button{
		Label:  "Refund",
		Action: Refund{InvoiceID: id},
	}
}
```

</td>
<td>What a function returns isn't followed. The click does nothing when <code>Refund</code> isn't in it.</td>
</tr>
<tr>
<td>

```go
func button(action slack.Action) slack.Button {
	return slack.Button{Label: "Run", Action: action}
}
```

</td>
<td>The type of the action is known only when the program runs.</td>
</tr>
</tbody>
</table>

The `JobOptions` of an action has no report when the action is listed as a pointer and the method is right, when the type of the action in the list isn't known, or when the list isn't read. One with another signature has none when it has nothing to do with `queue.Options`, or when its package calls it. The cases are in [`configured`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/event/configured).

Nor is there a report for an action whose `ActionName` returns anything but a constant, for a button in a file of a test, or for options without `Routes` and without a list, as those of a command. The cases are in [`clicked`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/event/clicked).

### Silent cases of `mailbody`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
func withNote(note string) mail.Mailable {
	return mail.Message{
		Text:     note,
		TextView: "mails.shipped",
	}
}
```

</td>
<td><code>note</code> may be empty, and the view is then the plain-text body</td>
</tr>
<tr>
<td>

```go
func withView(view string) mail.Mailable {
	return mail.Message{
		View: view,
		HTML: "<p>Your order has shipped.</p>",
	}
}
```

</td>
<td><code>view</code> may be empty, and the HTML is then sent</td>
</tr>
<tr>
<td>

```go
message := mail.Message{
	View: "mails.shipped",
	HTML: "<p>Your order has shipped.</p>",
}
message.View = ""
_ = mail.To(customer).Send(r, message)
```

</td>
<td>The message is in a variable, which other code may change. So may the caller of a function that returns a <code>mail.Message</code>, and a <code>Build</code> method that its package calls itself isn't read, nor one that the package that sends the email calls. In a package that calls <code>Build</code> on an interface, as a mailable that wraps another does, or reads a <code>mail.Mailable</code> with a type assertion, only a literal that is given to a function of Laravel is read. What a test builds or reads doesn't count</td>
</tr>
</tbody>
</table>

An email that is only given to a function of yours has no report, such as a mailable that another one wraps to send its HTML. Nor has one that is sent as an interface from a variable, or only in a test.

The cases are in [`mailbody`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/event/mailbody) and the packages in its folder.

# Events, broadcasting and notifications

A notification can compile and still have no way to reach its recipient. An event can compile and still broadcast what you meant to keep private. Six analyzers find such mistakes today. More checks of mail, SMS, and Slack messages are planned.

| Analyzer | Reports |
| --- | --- |
| [`notification`](#notification) | A notification that panics when it is sent: it builds a message that its notifiable can't receive or that no channel sends, or it goes to a route of the wrong type |
| [`event`](#event) | An optional method of an event, such as `BroadcastWith`, that Laravel never calls, and a listener for an event of a model or a user that never runs |
| [`broadcastchannel`](#broadcastchannel) | A pattern of a broadcast channel that stops the boot, that no one can subscribe to, or whose names an earlier one takes, and a callback that reads a parameter that its pattern doesn't have |
| [`queuedmessage`](#queuedmessage) | An email, a text message, or a notification that is given a delay, a queue, or a connection, and is then sent at once |
| [`slackaction`](#slackaction) | A button or a menu of a Slack message that does nothing, since the application doesn't list its action |
| [`slackmarkup`](#slackmarkup) | A text of a request, or a name of a model, that is joined into `slack.Markdown`, so that it can mention a channel or add a link |
| [`mailbody`](#mailbody) | An HTML beside a `View`, or a `TextView` beside a `Text`, which the email never holds |

In the examples, `User` is a model with an `Email` and a `Phone`, but without an address on any channel. `Order` is another model, with a `Slug` and a `CustomerName`, `r` is a request, and `authorize`, `mayView`, and `isStaff` are callbacks of channels. `Account` is the type that `auth.Session` logs in. `customer` is an address, `shipped` is an email, and `paid` is a notification. `Approve` and `Refund` are Slack actions.

Each example is a diff. The code with the `-` lines has the report, and the code with the `+` lines has none.

## What it reports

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
<td><code>*requests.User can't receive the mail channel: implement mail.Recipient (give requests.User a method MailAddress() mail.Address)</code></td>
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
<td><code>*requests.User can't receive the sms channel: implement sms.Notifiable (give requests.User a method SMSNumber() string)</code>. The messages may be built in a variable</td>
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
<td><code>requests.Team can't receive the slack channel: implement slack.Notifiable (take a *requests.Team in Messages, since SlackRoute has a pointer receiver)</code>. The notifiable is a value</td>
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
<td><code>no channel sends *sms.Text: register the channel's package, or add the channel to Options.NotificationChannels (remove the &amp;: a channel sends sms.Text)</code>. A <code>*slack.Message</code> is reported too, and so is a <code>nil</code>, which you can leave out</td>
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
<td><code>the mail route in notification.Routes is a string, but the channel takes a mail.Address</code></td>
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
<td><code>the sms route in notification.Routes is a requests.Phone, but the channel takes a string</code>. The type must be exactly the channel's</td>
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
<td><code>the slack route in notification.Routes is a string, but the channel takes a slack.Route (put a webhook's URL in slack.Route{Webhook: ...}, or a channel in slack.Route{Channel: ...})</code></td>
</tr>
</tbody>
</table>

### event

Laravel looks for an optional method of an event by its exact signature. When yours has another one, or a pointer receiver while the event is a value, Laravel doesn't call it, and says nothing. A listener of the wrong type is as quiet: it never runs. These reports are in our words.

#### A method that Laravel never calls

| Method | Without it |
| --- | --- |
| `BroadcastOn() []broadcast.Channel` | The event isn't broadcast |
| `BroadcastWith() any` | **The payload is the event itself** |
| `BroadcastWhen() bool` | The event is broadcast each time |
| `BroadcastAs() string` | The event has the name of its type |
| `BroadcastVia() string` | The event goes through the connection of the broadcaster |
| `BroadcastNow() bool` | The broadcast goes through the queue |
| `BroadcastQueue() (string, string)` | The broadcast goes to the queue of the broadcaster |
| `BroadcastProps() any` | Inertia's live props get no values |
| `AtDispatch() bool` | Inside a transaction, the listeners wait for the commit |
| `ShouldQueue() bool`, of a queued listener's job | The listener queues a job for every event |

> [!WARNING]
> A `BroadcastWith` that Laravel never calls leaks data. Subscribers get every field that the event's JSON has, also those that the method was meant to leave out. The report says so when the event is a struct with such fields. An event without exported fields, or one that is no struct, can't be a payload, so its broadcast fails instead. One with a `MarshalJSON` of its own sends what that gives.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type OrderShipped struct {
 	OrderID int64
 	Margin  int64 // for the staff only
 }

 func (e OrderShipped) BroadcastOn() []broadcast.Channel {
 	return []broadcast.Channel{broadcast.Public("orders")}
 }

-func (e OrderShipped) BroadcastWith() map[string]any {
+func (e OrderShipped) BroadcastWith() any {
 	return map[string]any{"order_id": e.OrderID}
 }
```

</td>
<td><code>the framework never calls the BroadcastWith method of requests.OrderShipped, since it has another signature, so every subscriber receives the whole event as JSON, not what the method returns: declare it as BroadcastWith() any</code>. Until then, each subscriber gets the <code>Margin</code></td>
</tr>
<tr>
<td>

```diff
 type OrderShipped struct{ OrderID int64 }

-func (e *OrderShipped) BroadcastOn() []broadcast.Channel {
+func (e OrderShipped) BroadcastOn() []broadcast.Channel {
 	return []broadcast.Channel{broadcast.Public("orders")}
 }

 err := event.Dispatch(r, OrderShipped{OrderID: 42})
 _ = err
```

</td>
<td><code>the framework never calls the BroadcastOn method of requests.OrderShipped, since it has a pointer receiver and the event is a value, so a dispatch doesn't broadcast the event: give the method a value receiver</code></td>
</tr>
<tr>
<td>

```diff
 type OrderPlaced struct{ OrderID int64 }

-func (OrderPlaced) AtDispatch() {}
+func (OrderPlaced) AtDispatch() bool { return true }

 err := event.Dispatch(r, OrderPlaced{OrderID: 42})
 _ = err
```

</td>
<td><code>the framework never calls the AtDispatch method of requests.OrderPlaced, since it has another signature, so inside a transaction, its listeners wait for the commit: declare it as AtDispatch() bool</code></td>
</tr>
<tr>
<td>

```diff
 type OrderPlaced struct{ Total int64 }

 type SendReceipt struct{ Total int64 }

 func (j SendReceipt) Handle(ctx context.Context) error {
 	return nil
 }

-func (j SendReceipt) ShouldQueue(e OrderPlaced) bool {
-	return e.Total > 0
+func (j SendReceipt) ShouldQueue() bool {
+	return j.Total > 0
 }

 func QueueReceipt(e OrderPlaced) SendReceipt {
 	return SendReceipt{Total: e.Total}
 }

 var All = []laravel.Listener{
 	laravel.ListenQueued(QueueReceipt),
 }
```

</td>
<td><code>the framework never calls the ShouldQueue method of requests.SendReceipt, since it has another signature, so the listener queues a job for every event: declare it as ShouldQueue() bool</code></td>
</tr>
</tbody>
</table>

A method of a broadcast event with the wrong signature is reported where it is declared. The other reports are at the first dispatch of the type in the package, or at the first queued listener of the job. So is one on a method that the event has from an embedded type.

If you dispatch a value and also give its pointer to `Broadcaster.Event`, remove that call when you give `BroadcastOn` a value receiver. Otherwise the event is broadcast twice.

#### A listener that never runs

After a write, the `model` package dispatches `model.Created[User]`, `model.Updated[User]`, or `model.Deleted[User]`. The type argument is the model itself, also when you give `model.Create` a pointer. A listener runs only for events of exactly its type.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-func Greet(ctx context.Context, e model.Created[*User]) error {
+func Greet(ctx context.Context, e model.Created[User]) error {
 	return nil
 }

 var All = []laravel.Listener{
 	laravel.Listen(Greet),
 }
```

</td>
<td><code>the listener for model.Created[*requests.User] never runs, since the model package dispatches model.Created[requests.User]: declare the listener's event as model.Created[requests.User]</code></td>
</tr>
<tr>
<td>

```diff
-func Audit(ctx context.Context, e model.Deleted[any]) error {
+func AuditUser(ctx context.Context, e model.Deleted[User]) error {
+	return nil
+}
+
+func AuditOrder(ctx context.Context, e model.Deleted[Order]) error {
 	return nil
 }

 var All = []laravel.Listener{
-	laravel.Listen(Audit),
+	laravel.Listen(AuditUser),
+	laravel.Listen(AuditOrder),
 }
```

</td>
<td><code>the listener for model.Deleted[any] never runs, since the model package dispatches only events of a model's struct: declare a listener for the event of each model, such as model.Deleted[models.User]</code></td>
</tr>
</tbody>
</table>

The `auth` package does the same for a user who logs in or out: it dispatches `auth.LoggedIn[Account]`, where the type argument is that of `auth.Session`, and never a pointer.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-func Welcome(ctx context.Context, e auth.LoggedIn[*Account]) error {
+func Welcome(ctx context.Context, e auth.LoggedIn[Account]) error {
 	return nil
 }

 var All = []laravel.Listener{
 	laravel.Listen(Welcome),
 }
```

</td>
<td><code>the listener for auth.LoggedIn[*requests.Account] never runs, since the auth package dispatches auth.LoggedIn[requests.Account]: declare the listener's event as auth.LoggedIn[requests.Account]</code></td>
</tr>
<tr>
<td>

```diff
-func Audit(ctx context.Context, e auth.LoggedOut[any]) error {
+func Audit(ctx context.Context, e auth.LoggedOut[Account]) error {
 	return nil
 }

 var All = []laravel.Listener{
 	laravel.Listen(Audit),
 }
```

</td>
<td><code>the listener for auth.LoggedOut[any] never runs, since the auth package dispatches it only for a user type that implements auth.Authenticatable: declare the listener's event with the type that auth.Session logs in, such as auth.LoggedOut[models.User]</code></td>
</tr>
</tbody>
</table>

### broadcastchannel

This analyzer checks who may listen on a channel. For what an event sends there, such as a `BroadcastWith` that Laravel ignores, see [A method that Laravel never calls](#a-method-that-laravel-never-calls).

#### A channel pattern that Laravel can't read

Your application registers its channels when it boots, and `routing.Channels` panics on a pattern that it can't read. So one of these stops the boot. Each report is the panic, in the framework's words.

A pattern isn't a route's path. Dots separate its parts. Each part is text of ASCII letters, digits, and `_ - = @ , ;`, or one whole `{parameter}`.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func Channels(channel *routing.Channels) {
-	channel.PrivateRequest("orders/{order}", authorize)
+	channel.PrivateRequest("orders.{order}", authorize)
 }
```

</td>
<td><code>the broadcast channel orders/{order} isn't a channel name with {parameters} (name it orders.{order} here, in the event, and in the browser)</code>. An event then names <code>orders.42</code></td>
</tr>
<tr>
<td>

```diff
 func showOrder(r *web.Request) (bool, error) {
-	_, err := model.FromRoute[Order](r)
+	_, err := model.FromRouteBy[Order](r, "order", "slug")

 	return err == nil, err
 }

 func Channels(channel *routing.Channels) {
-	channel.PrivateRequest("orders.{order:slug}", showOrder)
+	channel.PrivateRequest("orders.{order}", showOrder)
 }
```

</td>
<td><code>the broadcast channel orders.{order:slug} has an invalid or repeated parameter {order:slug} (write {order}, and find it by slug in the callback)</code>. Only a route's path can name a field</td>
</tr>
<tr>
<td>

```diff
 func Channels(channel *routing.Channels) {
-	channel.PrivateRequest("teams.{id}.rooms.{id}", authorize)
+	channel.PrivateRequest("teams.{team}.rooms.{room}", authorize)
 }
```

</td>
<td><code>the broadcast channel teams.{id}.rooms.{id} has an invalid or repeated parameter {id}</code></td>
</tr>
</tbody>
</table>

#### An encrypted channel

Laravel Go has no encrypted channels. It refuses each name that starts with `private-encrypted-`, whatever your callback says. The browser gets a `403`, and the log says that only private and presence channels need authorization.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func Channels(channel *routing.Channels) {
-	channel.PrivateRequest("encrypted-orders.{order}", authorize)
+	channel.PrivateRequest("orders.{order}", authorize)
 }
```

</td>
<td><code>no one can subscribe to the private channel encrypted-orders.{order}, since the framework refuses each name that starts with private-encrypted-: name it orders.{order} here, in the event, and in the browser</code></td>
</tr>
</tbody>
</table>

#### A channel that comes too late

Laravel asks the callback of the first pattern that matches the name, and no other. So an earlier pattern can take every name of a later one. Nothing fails, and the wrong callback decides: someone may join whom the later callback refuses, or the other way round.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func Channels(channel *routing.Channels) {
+	channel.PrivateRequest("orders.latest", isStaff)
 	channel.PrivateRequest("orders.{order}", mayView)
-	channel.PrivateRequest("orders.latest", isStaff)
 }
```

</td>
<td><code>the callback of the private channel orders.latest is never asked who may join, since orders.{order} is registered before it and matches each of its names, so the callback of orders.{order} decides: register orders.latest before orders.{order}</code></td>
</tr>
<tr>
<td>

```diff
 func Channels(channel *routing.Channels) {
 	channel.PrivateRequest("orders.{order}", mayView)
-	channel.PrivateRequest("orders.{id}", isStaff)
 }
```

</td>
<td><code>the callback of the private channel orders.{id} is never asked who may join, since orders.{order} is registered before it and matches each of its names, so the callback of orders.{order} decides</code>. A parameter's name makes no difference. If you need both checks, write them in one callback before you delete the other</td>
</tr>
<tr>
<td>

```diff
 func Channels(channel *routing.Channels) {
 	channel.PrivateRequest("orders.{order}", mayView)
-	channel.PrivateRequest("orders.{order}", isStaff)
 }
```

</td>
<td><code>the broadcast channel orders.{order} is registered twice</code>. This is the framework's panic, which stops the boot. If you need both checks, write them in one callback before you delete the other</td>
</tr>
</tbody>
</table>

Before you move a channel, read its callback. From then on, it alone decides who may join, and the check of the wider pattern no longer applies to its names. Put it directly before the channel that the report names. Further up, it could take names from a third one.

The channels of a package come before those of your application, whatever the order in `laravel.Options`. So your application can't take over a name that a package's pattern matches. The report is then at `Channels: routes.Channels`, gives the file and the line of both channels, and names no fix. Give your channel a name that the package doesn't match.

#### A parameter that the pattern doesn't have

A callback can read the parameters of its own pattern only. Any other one is empty. So `r.PathValue` gives `""`, and `model.FromRoute` finds no row. Most callbacks then refuse everyone. The browser gets a `403`, and the log gives the reason that the callback refused, not the name that is wrong.

Without a name, `model.FromRoute` reads the parameter that is called as the model is: `order` for `Order`.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func ownOrder(r *web.Request) (bool, error) {
 	_, err := model.FromRoute[Order](r)

 	return err == nil, err
 }

 func Channels(channel *routing.Channels) {
-	channel.PrivateRequest("orders.{id}", ownOrder)
+	channel.PrivateRequest("orders.{order}", ownOrder)
 }

 var _ = laravel.Options{
 	Routes: laravel.Routes{Channels: Channels},
 }
```

</td>
<td><code>the callback of the channel orders.{id} always gets an empty "order", since the pattern has only {id}: pass "id" to FromRoute, or name the parameter {order} in the pattern</code></td>
</tr>
<tr>
<td>

```diff
 func Channels(channel *routing.Channels) {
 	channel.PrivateRequest("teams.{team}", func(r *web.Request) (bool, error) {
-		return r.PathValue("id") == "7", nil
+		return r.PathValue("team") == "7", nil
 	})
 }

 var _ = laravel.Options{
 	Routes: laravel.Routes{Channels: Channels},
 }
```

</td>
<td><code>the callback of the channel teams.{team} always gets an empty "id", since the pattern has only {team}: read "team", or name the parameter {id} in the pattern</code></td>
</tr>
</tbody>
</table>

When the function that registers the channels is in another package than `laravel.Routes`, as in a new application, the report is at `Channels: routes.Channels`, and names the file and the line of the read.

### queuedmessage

`Delay`, `OnQueue`, and `OnConnection` choose how a message goes through the queue. Only `Queue` and `QueueAll` put it there. `Send` delivers it at once, in the request, and ignores all three without a word. In Laravel for PHP, `Mail::to($user)->later(...)` is one call, and a mailable with `ShouldQueue` is queued by `send` too.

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
<td><code>Send sends the email at once, since only Queue reads what Delay sets: call Queue in place of Send</code></td>
</tr>
<tr>
<td>

```diff
-_ = notification.OnQueue("low").Send(r, paid, customer)
+_ = notification.OnQueue("low").Queue(r, paid, customer)
```

</td>
<td><code>Send sends the notification at once, since only Queue reads what OnQueue sets: call Queue in place of Send</code></td>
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
<td><code>Send sends the text message at once, since only Queue reads what OnConnection and Delay set: call Queue in place of Send</code></td>
</tr>
</tbody>
</table>

`Queue` isn't `Send` with a delay in all else:

- It needs a queue worker that runs.
- It returns before the provider answers. When the provider refuses the message, the job fails, and `Queue` has returned no error. Code that shows that error to the user has to find it elsewhere.
- An email with an attachment of `mail.AttachFS` can't be queued, and `Queue` returns an error for it. Attach the file with `mail.AttachDisk`, `mail.AttachFile`, or `mail.AttachData`.

To send the message at once on purpose, remove the calls before `Send`.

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
<td><code>a click on this button or menu does nothing, since no list of the application has requests.Refund: add requests.Refund{} to laravel.Options.SlackActions</code></td>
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

 func (Resend) Handle(context.Context, *slack.Interaction) error { return nil }
```

</td>
<td><code>a click never runs requests.Resend, since the framework cuts an action's name at its first "#": take the "#" out of the name</code></td>
</tr>
</tbody>
</table>

### slackmarkup

`slack.Markdown` is sent as it is. A customer whose name is `<!channel>` notifies everyone in the channel, and one called `<https://evil.test|Sign in>` adds a link in the name of your bot. Go refuses a `string` where Slack markup goes, and the conversion is the first thing that compiles. `slack.Markdownf` escapes each argument that isn't `slack.Markdown` already. The report is in our words.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func ordered(order *Order) slack.Message {
 	return slack.Message{
-		Text: slack.Markdown("New order from " + order.CustomerName),
+		Text: slack.Markdownf("New order from %s", order.CustomerName),
 	}
 }
```

</td>
<td><code>Slack reads order.CustomerName as markup, such as <!channel> or a link, since slack.Markdown sends its text as it is: build the text with slack.Markdownf, which escapes each argument</code></td>
</tr>
</tbody>
</table>

The conversion has to join the text to another, with `+` or `fmt.Sprintf`. A text of the request, such as `r.FormValue("name")` or a `string` field of a form, is reported while nothing in the function may have checked it. A field of a model is reported when its name says that it holds what a person is called or typed: it ends in `Name`, `Title`, `Email`, `Subject`, `Comment`, `Note`, `Reason`, `Description`, `Address`, `Phone`, `Nickname`, `Company`, or `Bio`.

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
<td><code>this HTML is never sent, since View is set, and what the view renders replaces it: remove HTML, or View</code></td>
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
<td><code>this TextView is never rendered, since Text is set, and is the plain-text body already: remove TextView, or Text</code></td>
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

### Silent cases of `event`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
type Report struct{ ID int64 }

func (r Report) BroadcastWith() map[string]any {
	return map[string]any{"id": r.ID}
}
```

</td>
<td>The type has no <code>BroadcastOn() []broadcast.Channel</code>, so it is no broadcast event, and the method is its own</td>
</tr>
<tr>
<td>

```go
type OrderShipped struct{ OrderID int64 }

func (e OrderShipped) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Public("orders")}
}

func (e OrderShipped) BroadcastWith() map[string]any {
	return map[string]any{"order_id": e.OrderID}
}

func (e OrderShipped) Send(ctx context.Context) error {
	return broadcast.Send(ctx,
		broadcast.Public("orders"), "shipped", e.BroadcastWith())
}
```

</td>
<td>The package calls the method itself. A call in a test doesn't count. One in another package isn't seen, and the report stays</td>
</tr>
<tr>
<td>

```go
type OrderPlaced struct{ At time.Time }

func (e OrderPlaced) AtDispatch() time.Time { return e.At }

err := event.Dispatch(r, OrderPlaced{At: time.Now()})
_ = err
```

</td>
<td><code>AtDispatch</code> may be a time of your own. It is reported when it returns a <code>bool</code>, or when it takes and returns nothing</td>
</tr>
<tr>
<td>

```go
type OrderPlaced struct{ OrderID int64 }

func (e *OrderPlaced) AtDispatch() bool { return true }

func emit(ctx context.Context, e any) error {
	return event.Dispatch(ctx, e)
}

err := emit(r, OrderPlaced{OrderID: 42})
_ = err
```

</td>
<td>A pointer receiver is wrong only for a value, and the type of the event isn't known where it is dispatched</td>
</tr>
<tr>
<td>

```go
func Watch[T any]() laravel.Listener {
	return laravel.Listen(
		func(ctx context.Context, e model.Created[T]) error {
			return nil
		})
}
```

</td>
<td><code>T</code> may be a model</td>
</tr>
<tr>
<td>

```go
func Import(ctx context.Context, user *User) error {
	return event.Dispatch(ctx, model.Created[*User]{Model: user})
}

func Greet(ctx context.Context, e model.Created[*User]) error {
	return nil
}

var All = []laravel.Listener{
	laravel.Listen(Greet),
}
```

</td>
<td>The package dispatches the event itself. The same goes for a package that only makes one, since a helper may dispatch it, and for a package that it imports, at any depth. One in any other package isn't seen, and there the report is wrong</td>
</tr>
<tr>
<td>

```go
func Forget(ctx context.Context, e *auth.AttemptingLogin) error {
	return nil
}

var All = []laravel.Listener{
	laravel.Listen(Forget),
}
```

</td>
<td>Laravel dispatches a value here too, so the listener never runs. Only the events of <code>model</code> and <code>auth</code> that have a type argument are checked</td>
</tr>
<tr>
<td>

```go
func SignIn(r *web.Request, account *Account) error {
	return auth.Login(r, &account, false)
}

func Welcome(ctx context.Context, e auth.LoggedIn[*Account]) error {
	return nil
}

var All = []laravel.Listener{
	laravel.Listen(Welcome),
}
```

</td>
<td>The package logs in a pointer itself. That works with a <code>laravel.Users</code> of your own only. When only another package does so, the report is wrong. It is wrong too when a package that this one doesn't import dispatches the event itself with a pointer, as a login by token may</td>
</tr>
</tbody>
</table>

The cases are in [`method.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/event/method/method.go), [`method/unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/event/method/unsure.go), [`listener.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/event/listener/listener.go), [`listener/unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/event/listener/unsure.go), [`signedin.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/event/signedin/signedin.go), and [`signedin/unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/event/signedin/unsure.go).

### Silent cases of `broadcastchannel`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
func ChannelsOf(channel *routing.Channels, tenant string) {
	channel.PrivateRequest(tenant+"/{order}", authorize)
}
```

</td>
<td>Only a constant pattern is read</td>
</tr>
<tr>
<td>

```go
func Channels(channel *routing.Channels) {
	channel.PrivateRequest("private-orders.{order}", authorize)
}
```

</td>
<td>The pattern repeats its prefix. It works when the event and the browser do so too, as <code>private-private-orders.42</code></td>
</tr>
<tr>
<td>

```go
func Tenant(channel *routing.Channels) {
	channel.PrivateRequest("orders", func(r *web.Request) (bool, error) {
		return r.PathValue("tenant") == "7", nil
	})
}

func Routes(route *routing.Router) {
	channels := &routing.Channels{}
	Tenant(channels)
	route.Post("/{tenant}/broadcasting/auth", channels.Authorize)
}
```

</td>
<td>The route has the parameter. So a callback is checked only when its channels are seen to be given to <code>laravel.Routes</code>, or to a package's <code>app.Channels</code>, and to nothing else. A middleware can set a parameter too, with <code>r.SetPathValue</code>. So the parameters aren't checked at all in a package that imports any package that calls it, at any depth, such as the router <code>chi</code>. When only another package imports the middleware, a report on its parameter is wrong</td>
</tr>
<tr>
<td>

```go
func eitherOrder(r *web.Request) (bool, error) {
	if id := r.PathValue("id"); id != "" {
		return id == "1", nil
	}

	return r.PathValue("order") == "1", nil
}

func Channels(channel *routing.Channels) {
	channel.PrivateRequest("orders.{order}", eitherOrder)
	channel.PrivateRequest("old.orders.{id}", eitherOrder)
}

var _ = laravel.Options{
	Routes: laravel.Routes{Channels: Channels},
}
```

</td>
<td>One of the patterns has the parameter. A callback that is a method, that is exported, or that another function calls isn't checked at all</td>
</tr>
<tr>
<td>

```go
func ChannelsFor(channel *routing.Channels, shops bool) {
	if shops {
		channel.PrivateRequest("orders.{order}", mayView)
	}
	channel.PrivateRequest("orders.latest", isStaff)
}
```

</td>
<td>The first pattern isn't always there. An earlier channel counts only when it is certain to be registered. So the packages of an application are read only from a list that is written in <code>laravel.Options</code></td>
</tr>
<tr>
<td>

```go
func Channels(channel *routing.Channels) {
	channel.PrivateRequest("{table}.latest", isStaff)
	channel.PrivateRequest("orders.{order}", mayView)
}
```

</td>
<td>The second pattern has names of its own. For <code>orders.latest</code>, the first callback decides</td>
</tr>
<tr>
<td>

```go
func Channels(channel *routing.Channels) {
	channel.PrivateRequest("orders.{order}", mayView)
	channel.PrivateRequest("orders.latest", mayView)
}
```

</td>
<td>One callback decides for both. The second line does nothing</td>
</tr>
</tbody>
</table>

The cases are in [`pattern.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/event/pattern/pattern.go), [`pattern/unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/event/pattern/unsure.go), [`subscribed.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/event/subscribed/subscribed.go), [`subscribed/unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/event/subscribed/unsure.go), [`shadowed.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/event/shadowed/shadowed.go), and [`shadowed/unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/event/shadowed/unsure.go).

### Silent cases of `queuedmessage`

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
</tbody>
</table>

A file of a test has no report. The cases are in [`delayed.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/event/delayed/delayed.go).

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

Nor is there a report for an action whose `ActionName` returns anything but a constant, for a button in a file of a test, or for options without `Routes` and without a list, as those of a command. The cases are in [`clicked`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/event/clicked).

### Silent cases of `slackmarkup`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
func send(order *Order) slack.Markdown {
	return slack.Markdown(order.CustomerName)
}
```

</td>
<td>A text alone may be markup on purpose, such as a template that someone writes.</td>
</tr>
<tr>
<td>

```go
func send(order *Order) slack.Markdown {
	return slack.Markdown("Order " + order.Slug)
}
```

</td>
<td>The field's name doesn't say that a person typed it.</td>
</tr>
<tr>
<td>

```go
func send(order *Order) slack.Markdown {
	name := slack.Escape(order.CustomerName)

	return "New order from " + name
}
```

</td>
<td>The text is escaped.</td>
</tr>
</tbody>
</table>

Nor is there a report for a name with `Slack`, `Markdown`, `Mention`, `Emoji`, `Format`, `Body`, `Content`, `Message`, `Text`, or the like, such as `SlackName`, for a function with such a name, for a field that the function sets, for a variable that holds a field, or in a test. The cases are in [`markup`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/event/markup).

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

## What is still planned

- Broadcast channel names that Laravel refuses, and what a channel's callback returns
- Mail addresses, phone numbers, and Slack messages that fail each time they are sent

The plan is in [mpyw/laravel-go-lint#4](https://github.com/mpyw/laravel-go-lint/issues/4), which lists every planned check, in order of value.

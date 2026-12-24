# Events, broadcasting and notifications

A notification can compile and still have no way to reach its recipient. One analyzer finds such notifications of `go.laravel.com/notification` today. The checks of events, broadcasting, mail, SMS, and Slack messages are planned.

| Analyzer | Reports |
| --- | --- |
| [`notification`](#notification) | A notification that panics when it is sent: it builds a message that its notifiable can't receive or that no channel sends, or it goes to a route of the wrong type |

In the examples, `User` is a model without an address on any channel.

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

```go
type InvoicePaid struct{ ID int64 }

func (n InvoicePaid) Messages(
	ctx context.Context, user *User,
) (notification.Messages, error) {
	return notification.Messages{
		Mail: mail.Message{Subject: "Your invoice is paid"},
	}, nil
}
```

</td>
<td><code>*requests.User can't receive the mail channel: implement mail.Recipient</code></td>
</tr>
<tr>
<td>

```go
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
```

</td>
<td><code>*requests.User can't receive the sms channel: implement sms.Notifiable</code>. The messages may be built in a variable</td>
</tr>
<tr>
<td>

```go
type Team struct{ Channel string }

func (t *Team) SlackRoute() slack.Route {
	return slack.Route{Channel: t.Channel}
}

type Deployed struct{}

func (Deployed) Messages(
	ctx context.Context, team Team,
) (notification.Messages, error) {
	return notification.Messages{
		Channels: []any{slack.Message{Text: "Deployed"}},
	}, nil
}
```

</td>
<td><code>requests.Team can't receive the slack channel: implement slack.Notifiable</code>. The method has a pointer receiver, and the notifiable is a value</td>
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

```go
type Shipped struct{}

func (Shipped) Messages(
	ctx context.Context, to notification.Routes,
) (notification.Messages, error) {
	return notification.Messages{
		Channels: []any{&sms.Text{Body: "Shipped"}},
	}, nil
}
```

</td>
<td><code>no channel sends *sms.Text: register the channel's package, or add the channel to Options.NotificationChannels</code>. The channel sends an <code>sms.Text</code>, so drop the <code>&amp;</code>. A <code>*slack.Message</code> and a <code>nil</code> are reported too</td>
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

```go
ops := notification.Routes{"mail": "ops@example.com"}
_ = ops
```

</td>
<td><code>the mail route in notification.Routes is a string, but the channel takes a mail.Address</code>. Write <code>mail.Addr("ops@example.com")</code></td>
</tr>
<tr>
<td>

```go
type Phone string

ops := notification.Routes{"sms": Phone("+15555550123")}
_ = ops
```

</td>
<td><code>the sms route in notification.Routes is a requests.Phone, but the channel takes a string</code>. The type must be exactly the channel's</td>
</tr>
<tr>
<td>

```go
ops := notification.Routes{
	"slack": "https://hooks.slack.com/services/T0/B0/XXXX",
}
_ = ops
```

</td>
<td><code>the slack route in notification.Routes is a string, but the channel takes a slack.Route</code></td>
</tr>
</tbody>
</table>

## When it stays silent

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

## How it is checked

[The oracle](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/oracle/event_test.go) sends each notification through an application, with a fake in place of the providers. One with a report must panic in its words, and one without must be sent. [A test](https://github.com/mpyw/laravel-go-lint/blob/main/internal/event/channel/channel_test.go) holds the list of channels to the framework's source. The invariants are in [`INVARIANTS.md`](https://github.com/mpyw/laravel-go-lint/blob/main/proof/INVARIANTS.md), family Z.

The checks every area has are in [How it is checked](../README.md#how-it-is-checked).

## What is still planned

- An optional method with the wrong signature or receiver, which the framework never calls
- Listeners that never run, and events that are never broadcast
- Broadcast channel names and patterns that Laravel refuses
- Mail addresses, phone numbers, and Slack messages that fail each time they are sent

The plan is in [mpyw/laravel-go-lint#4](https://github.com/mpyw/laravel-go-lint/issues/4), which lists every planned check, in order of value.

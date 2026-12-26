# Events and broadcasting

An event can compile and still broadcast what you meant to keep private, and a listener can compile and never run. Such mistakes are reported today.

| Analyzer | Reports |
| --- | --- |
| [`event`](#event) | An optional method of an event, such as `BroadcastWith`, that Laravel never calls, and a listener for an event of a model or a user that never runs |
| [`broadcastchannel`](#broadcastchannel) | A pattern of a broadcast channel that stops the boot, that no one can subscribe to, or whose names an earlier one takes, and a callback that reads a parameter that its pattern doesn't have |

<a id="notification"></a>[`notification`](mail.md#notification) is on the page of mail and notifications.

## What it reports

| Label | What happens |
| --- | --- |
| ❌ | The code fails when it runs: a panic, an error, an error response, or a boot that stops |
| ⚠️ | Nothing fails, but the result is wrong |

In the examples, `User` is a model, and `Account` is the type that `auth.Session` logs in. `Order` is another model, with a `Slug`, `r` is a request, and `authorize`, `mayView`, and `isStaff` are callbacks of channels.

Each example is a diff. The code with the `-` lines has the report, and the code with the `+` lines has none.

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

> [!NOTE]
> Fixed in the framework by [7efd02d](https://github.com/laravel/go-framework/commit/7efd02d63b3a1ea2e82b9f3b5d88d04fb82fce27), and not released yet. v0.5.0 still has the bug. With the fix, the broadcast returns an error. `BroadcastOn`, `AtDispatch`, and `ShouldQueue` are still ignored without a word.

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
<td>⚠️ <code>every subscriber gets the whole requests.OrderShipped, since its BroadcastWith method has the wrong signature: declare it as BroadcastWith() any</code>. Until then, each subscriber gets the <code>Margin</code></td>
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
<td>⚠️ <code>requests.OrderShipped is never broadcast by a dispatch, since its BroadcastOn method has a pointer receiver and the event is a value: give the method a value receiver</code></td>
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
<td>⚠️ <code>in a transaction, the listeners of requests.OrderPlaced wait for the commit, since its AtDispatch method has the wrong signature: declare it as AtDispatch() bool</code></td>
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
<td>⚠️ <code>requests.SendReceipt is queued for every event, since its ShouldQueue method has the wrong signature: declare it as ShouldQueue() bool</code></td>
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
<td>⚠️ <code>the listener for model.Created[*requests.User] never runs, since the model package dispatches model.Created[requests.User]: declare the listener's event as model.Created[requests.User]</code></td>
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
<td>⚠️ <code>the listener for model.Deleted[any] never runs, since each event has the type of its model: declare one listener for each model, such as model.Deleted[models.User]</code></td>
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
<td>⚠️ <code>the listener for auth.LoggedIn[*requests.Account] never runs, since the auth package dispatches auth.LoggedIn[requests.Account]: declare the listener's event as auth.LoggedIn[requests.Account]</code></td>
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
<td>⚠️ <code>the listener for auth.LoggedOut[any] never runs, since no user who logs in has the type any: declare the listener's event with the type that auth.Session logs in, such as auth.LoggedOut[models.User]</code></td>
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
<td>❌ <code>the broadcast channel orders/{order} isn't a channel name with {parameters} (name it orders.{order} here, in the event, and in the browser)</code>. An event then names <code>orders.42</code></td>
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
<td>❌ <code>the broadcast channel orders.{order:slug} has an invalid or repeated parameter {order:slug} (write {order}, and find it by slug in the callback)</code>. Only a route's path can name a field</td>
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
<td>❌ <code>the broadcast channel teams.{id}.rooms.{id} has an invalid or repeated parameter {id}</code></td>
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
<td>❌ <code>no one can subscribe to the private channel encrypted-orders.{order}, since the framework refuses each name that starts with private-encrypted-: name it orders.{order} here, in the event, and in the browser</code></td>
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
<td>⚠️ <code>the callback of the private channel orders.latest never decides who may join, since orders.{order} comes first and matches it: register orders.latest before orders.{order}</code></td>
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
<td>⚠️ <code>the callback of the private channel orders.{id} never decides who may join, since orders.{order} comes first and matches it</code>. A parameter's name makes no difference. If you need both checks, write them in one callback before you delete the other</td>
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
<td>❌ <code>the broadcast channel orders.{order} is registered twice</code>. This is the framework's panic, which stops the boot. If you need both checks, write them in one callback before you delete the other</td>
</tr>
</tbody>
</table>

Before you move a channel, read its callback. From then on, it alone decides who may join, and the check of the wider pattern no longer applies to its names. Put it directly before the channel that the report names. Further up, it could take names from a third one.

The channels of a package come before those of your application, whatever the order in `laravel.Options`. So your application can't take over a name that a package's pattern matches. The report is then at `Channels: routes.Channels`, gives the file and the line of both channels, and names no fix. Give your channel a name that the package doesn't match.

#### A parameter that the pattern doesn't have

A callback can read the parameters of its own pattern only. Any other one is empty. So `r.PathValue` gives `""`, and `model.FromRoute` finds no row. Most callbacks then refuse everyone. The browser gets a `403`, and the log gives the reason that the callback refused, not the name that is wrong. The other fix is to rename the parameter in the pattern, as in `orders.{order}`.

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
<td>❌ <code>the callback of the channel orders.{id} always gets an empty "order", since the pattern has only {id}: pass "id" to FromRoute</code></td>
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
<td>❌ <code>the callback of the channel teams.{team} always gets an empty "id", since the pattern has only {team}: read "team"</code></td>
</tr>
</tbody>
</table>

When the function that registers the channels is in another package than `laravel.Routes`, as in a new application, the report is at `Channels: routes.Channels`, and names the file and the line of the read.

## When it stays silent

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

## What is still planned

- Broadcast channel names that Laravel refuses, and what a channel's callback returns

The plan is in [mpyw/laravel-go-lint#4](https://github.com/mpyw/laravel-go-lint/issues/4), which lists every planned check, in order of value.

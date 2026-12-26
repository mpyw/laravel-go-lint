# Routes

The routes that a `*routing.Router` of `go.laravel.com/routing` is given, and the URLs that are built of them, are checked today, and so are the calls that leave a middleware out.

| Analyzer | Reports |
| --- | --- |
| [`routetable`](#routetable) | [Paths](#paths) that the router can't read, [routes of a group](#routes-outside-their-group) that are registered outside it, [two routes that can't stand together](#two-routes-that-cant-stand-together), [constraints that stop the boot](#constraints-that-stop-the-boot), [pages that emails link to](#pages-that-emails-link-to) without a parameter, [parameters that a handler reads](#parameters-that-a-handler-reads) and its route lacks, and [routes that answer nothing](#routes-that-answer-nothing) |
| [`builderresult`](#builderresult) | Calls of functions that return a changed copy, when the copy is dropped, such as [`route.Middleware(auth.Authenticate{})`](#a-dropped-router) or [`q.Where("status", "=", "live")`](#a-dropped-query) as a statement of its own, and [answers](#an-answer-that-isnt-returned) that a handler or a job makes and doesn't return, such as `queue.Release(time.Minute)`, and [memoized functions](#a-value-that-nothing-shares) that are called where they are made |
| [`routeurl`](#routeurl) | Parameters that the URL of a named route [can't take](#names-and-values), or [lacks](#parameters-that-a-route-needs), in a call of `urls.Route`, `web.RedirectRoute`, or a function of signed URLs, and [signed links that nothing checks](#a-signed-link-that-nothing-checks) |
| [`middlewareexclusion`](#middlewareexclusion) | `Without`, `Remove`, and `Replace` that match no middleware, for a [function literal](#a-function-literal) or a [global middleware](#a-global-middleware) |

## What it reports

In the examples, `route` is a `*routing.Router`, and `show` is a handler.

Each example of a report is a diff. The code with the `-` lines has the report, and the code with the `+` lines has none. What follows the framework's words in parentheses is a hint of the analyzer's own.

### routetable

`laravel.New` compiles every route when the application boots, and one that the framework rejects stops the boot. The analyzer reports that error before the program runs, in the framework's words. Its last check is of routes that boot.

#### Paths

A parameter fills a whole segment. To keep a text beside one, give the text a segment of its own, as in `/users/user/{id}`. A `{path...}` can end a path, as in `/edit/{path...}`, and a `{page}` stands for one segment anywhere.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-route.Get("/users/user-{id}", show)
+route.Get("/users/{id}", show)
```

</td>
<td><code>"user-{id}" mixes text and a parameter: a parameter fills a whole segment, as in /users/{user}</code></td>
</tr>
<tr>
<td>

```diff
-route.Get("/users/{user-id}", show)
+route.Get("/users/{user_id}", show)
```

</td>
<td><code>"{user-id}" isn't a parameter: write {name}, {name?}, {name...}, or {name:field}, where name and field have letters, digits, and underscores</code></td>
</tr>
<tr>
<td>

```diff
-route.Get("/posts/{post?}/comments", show)
+route.Get("/posts/{post}/comments", show)
```

</td>
<td><code>only the last parameters of a path may be optional, and "comments" follows one</code></td>
</tr>
<tr>
<td>

```diff
-route.Redirect("/{path...}/edit", "/")
+route.Redirect("/{page}/edit", "/")
```

</td>
<td><code>"{path...}" matches the rest of the path, so it must come last</code></td>
</tr>
<tr>
<td>

```diff
-route.Prefix("/teams/{team}").Get("/{team}", show)
+route.Prefix("/teams/{team}").Get("/{user}", show)
```

</td>
<td><code>the parameter "team" appears twice</code>. The prefixes written in the same expression are read with the path</td>
</tr>
<tr>
<td>

```diff
-route.Post("/users//new", show)
+route.Post("/users/new", show)
```

</td>
<td><code>a path can't have an empty segment</code></td>
</tr>
<tr>
<td>

```diff
-route.View("/about us", "about", nil)
+route.View("/about-us", "about", nil)
```

</td>
<td><code>a route's path can't contain spaces</code></td>
</tr>
<tr>
<td>

```diff
-route.Handle("GET /metrics/{}", metrics)
+route.Handle("GET /metrics/{name}", metrics)
```

</td>
<td><code>"{}" isn't a parameter: write {name}, {name?}, {name...}, or {name:field}, where name and field have letters, digits, and underscores</code>. The path is the text after the method</td>
</tr>
<tr>
<td>

```diff
-route.Prefix("/{team}/{team}").Fallback(show)
+route.Prefix("/{team}/{page}").Fallback(show)
```

</td>
<td><code>the parameter "team" appears twice</code>. A fallback has its router's prefix as its path</td>
</tr>
</tbody>
</table>

It reads the path given to `Get`, `Post`, `Put`, `Patch`, `Delete`, `Options`, `Any`, `Match`, `Handle`, `View`, `Inertia`, `Redirect`, and `PermanentRedirect`, and the prefix of a `Fallback`.

A report is at the argument that holds the mistake, the path or a prefix. It leaves out the start of the framework's line, such as `routes/web.go:12: GET /admin/users/user-{id}:`. That line holds the whole path, and a routes function can't see the prefix of the router it is given, such as `/api`.

> [!NOTE]
> A path with a mistake has one under any prefix, so the analyzer reports it without knowing the prefix. It also reports it inside an `if`, or in a helper that is given the router: no application that registers the route boots.

> [!NOTE]
> The framework gives only the first mistake of a path, and so does the analyzer. When the prefix that it can't see has a mistake, or can't come before this path, such as one that holds a parameter of the same name, the framework may give that one first.

#### Two routes that can't stand together

Two routes can each be fine and still stop the boot together. `http.ServeMux`, which the framework registers the routes in, refuses a route when it can't tell which of the two answers a request. And two routes can't have one name. `routetable` reports the later one, as the framework does.

- An optional parameter stands for two paths. When each has a handler of its own, keep both routes, and take the `?` away.
- A redirect answers every method, so it has more methods than a `Get` for a path that covers it. A fallback stands behind every other route, and answers GET and HEAD. Its handler reads the path with `r.PathValue("fallback")`. To keep the `Get`, let the redirect answer only GET too: register it with `Get`, and return `web.Redirect("/new")`.
- The name of a router is the start of the name of each of its routes.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 route.Get("/users/{user}", show)
-route.Get("/users/{id}", show)
```

</td>
<td><code>pattern "GET /users/{id}" conflicts with pattern "GET /users/{user}": GET /users/{id} matches the same requests as GET /users/{user}</code></td>
</tr>
<tr>
<td>

```diff
-route.Get("/posts", show)
 route.Get("/posts/{page?}", show)
```

</td>
<td><code>pattern "GET /posts" conflicts with pattern "GET /posts": GET /posts matches the same requests as GET /posts (/posts/{page?} answers /posts too: write it without a ?, or delete the other route)</code></td>
</tr>
<tr>
<td>

```diff
 route.Redirect("/old", "/new")
-route.Get("/{path...}", show)
+route.Fallback(show)
```

</td>
<td><code>pattern "GET /{path...}" conflicts with pattern "/old": GET /{path...} matches fewer methods than /old, but has a more general path pattern (the redirect at /old answers every method, not only GET)</code></td>
</tr>
<tr>
<td>

```diff
 route.Get("/users/{user}", show).Name("users.show")
-route.Get("/account", show).Name("users.show")
+route.Get("/account", show).Name("account.show")
```

</td>
<td><code>the name "users.show" already belongs to GET /users/{user}</code></td>
</tr>
<tr>
<td>

```diff
 admin := route.Prefix("/admin").Name("admin.")
 admin.Get("/", show).Name("home")
 route.Name("admin.").Group(func(route *routing.Router) {
-	route.Get("/dashboard", show).Name("home")
+	route.Get("/dashboard", show).Name("dashboard")
 })
```

</td>
<td><code>the name "admin.home" already belongs to GET /admin (the router starts each name with "admin.")</code>. The prefixes of a router in a variable and of a group are read</td>
</tr>
</tbody>
</table>

It compares the routes that one function registers on one router, one after the other. It reads the constant parts of each: the methods, the path, and the name of the route, and the `Prefix`, `Name`, and `Domain` of its router, also through a variable set with `:=` or `=`, or the function literal of a `Group`. Routes of two domains don't conflict, but they share their names.

A report leaves out what the function can't see. When its router has a prefix, such as `/api`, the framework's words have it in each path. A report is right with any prefix.

> [!NOTE]
> The words of a conflict come from `net/http`. They are those of the Go version that built the linter, and your application may be built with another. When a route conflicts with several others, the framework names one of them, which may be another one in each run.

> [!NOTE]
> Another function may register routes on the same router first. If one of them has the name too, or conflicts too, the framework names that one, or gives only its error at first. The application doesn't boot either way.

#### Constraints that stop the boot

`Where` on a route restricts one of its parameters. The framework rejects a route that doesn't have the parameter, and the application doesn't boot. In `{post:slug}`, the parameter is `post`, and `slug` is the column that it is looked up by. `routing.Matches` panics for a pattern that doesn't compile, while the routes are registered. `routetable` reports both.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 route.Get("/users/{user}", show).
-	Where("{user}", routing.Number)
+	Where("user", routing.Number)
```

</td>
<td><code>it restricts the parameter "{user}", but the route has no such parameter</code>. The name goes without the braces</td>
</tr>
<tr>
<td>

```diff
 route.Get("/posts/{post:slug}", show).
-	Where("post:slug", routing.Alpha)
+	Where("post", routing.Alpha)
```

</td>
<td><code>it restricts the parameter "post:slug", but the route has no such parameter (write "post", without the :slug)</code></td>
</tr>
<tr>
<td>

```diff
 router := routing.New()
 router.Get("/users/{user}", show).
-	Where("id", routing.Number)
+	Where("user", routing.Number)
```

</td>
<td><code>it restricts the parameter "id", but the route has no such parameter</code>. The function makes the router, so it shows every parameter</td>
</tr>
<tr>
<td>

```diff
 route.Get("/posts/{slug}", show).
-	Where("slug", routing.Matches("[a-z"))
+	Where("slug", routing.Matches("[a-z]+"))
```

</td>
<td><code>routing.Matches: error parsing regexp: missing closing ]: `[a-z)$`</code>. The framework puts the pattern in <code>^(?:</code> and <code>)$</code> first, and the words show the end of that</td>
</tr>
</tbody>
</table>

> [!IMPORTANT]
> Most routes functions are given their router, and that router may have a prefix or a domain with more parameters. There the analyzer reports only a name that no parameter can have, such as `{user}`, `year?`, or `path...`. It doesn't report a wrong name such as `id`, which such a prefix may hold.

> [!NOTE]
> The Go version that built the linter decides which patterns compile, and the words after `routing.Matches:`. Build the linter and your application with the same Go version when a report seems wrong.

#### Parameters that a handler reads

A handler can read only the parameters of its route. `r.PathValue` gives `""` for any other name, `r.PathInt` gives a 404, and so does `model.FromRoute` when it finds no row. No message says why. `model.FromRoute[Order](r)` reads the parameter `order`, whatever the route calls it.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func Web(route *routing.Router, _ *config.Config) {
 	route.Get("/orders/{id}", func(r *web.Request) *web.Response {
-		order, err := model.FromRoute[Order](r)
+		order, err := model.FromRoute[Order](r, "id")
 		return answer(order, err)
 	})
 }

 _ = laravel.Routes{Web: Web}
```

</td>
<td><code>the handler always gets an empty "order", since its route GET /orders/{id} has only {id}: pass "id" to FromRoute</code></td>
</tr>
<tr>
<td>

```diff
 func Web(route *routing.Router, _ *config.Config) {
 	route.Get("/posts/{post}", func(r *web.Request) *web.Response {
-		id, err := r.PathInt("postId")
+		id, err := r.PathInt("post")
 		return answer(id, err)
 	})
 }

 _ = laravel.Routes{Web: Web}
```

</td>
<td><code>the handler always gets an empty "postId", since its route GET /posts/{post} has only {post}: read "post"</code></td>
</tr>
<tr>
<td>

```diff
 func Web(route *routing.Router, _ *config.Config) {
-	route.Get("/posts/{slug}", func(r *web.Request) *web.Response {
+	route.Get("/posts/{post:slug}", func(r *web.Request) *web.Response {
 		post, err := model.FromRoute[Post](r)
 		return answer(post, err)
 	})
 }

 _ = laravel.Routes{Web: Web}
```

</td>
<td><code>the handler always gets an empty "post", since its route GET /posts/{slug} has only {slug}</code>. <code>FromRoute</code> looks for the ID, unless the path names a column, so <code>slug</code> as its parameter would find nothing</td>
</tr>
</tbody>
</table>

The report says what to read only when the names show it, as `{id}` after `/orders` does for an order, and when the handler reads every other parameter of the route. Otherwise the handler may be on the wrong route, or leave out whose order it is.

> [!WARNING]
> Before this change, the handler refused every request. Now it answers, so check that the user may see what it finds. For a path such as `/teams/{team}/orders/{id}`, find the team first, and look the order up through it: `model.Related[Order](&team, "orders").FromRoute(r, "id")`.

Most often the handler, the route, and the application are in three packages. Then the report is where the application is given the routes, since a function that registers routes doesn't show the prefix that its router has:

```go
// handlers/orders/orders.go
func Show(r *web.Request) *web.Response {
	order, err := model.FromRoute[models.Order](r)

// routes/web.go
func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/orders/{id}", orders.Show)
}

// bootstrap/app.go
Routes: laravel.Routes{Web: routes.Web},
```

```text
bootstrap/app.go:2:29: orders.Show always gets an empty "order" at app/handlers/orders/orders.go:3, since its route GET /orders/{id} at app/routes/web.go:3 has only {id}: pass "id" to FromRoute
```

The analyzer follows a router into the functions that it is given to, also those of other packages, and a request into the functions that the handler calls. Of those, it counts a read whose error the function gives back at once.

> [!NOTE]
> A package that calls `r.SetPathValue`, as a middleware may, gives a handler parameters that no route has. When the package that gives the routes, or one that it imports, does so, there is no report on any handler. Tests don't count. The analyzer can't see any other package. So a report can be wrong when only such a package sets the parameter, or registers the handler on a route that has it.

#### Routes that answer nothing

The application boots with these. `routing.In` without values accepts no parameter, so each request that it checks gets a 404. A router keeps the first `Fallback` of its prefix and domain, so a second one for the same paths never answers. The reports are in our words, and code in a test has none.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-route.Get("/posts/{kind}", show).Where("kind", routing.In())
+route.Get("/posts/{kind}", show).Where("kind", routing.In("news", "notes"))
```

</td>
<td><code>each request that this constraint checks gets a 404, since routing.In is given no values: give it the values that it accepts</code></td>
</tr>
<tr>
<td>

```diff
 route.Fallback(show)
-route.Fallback(show)
```

</td>
<td><code>this fallback never answers, since the router has one for the same paths before it: keep one of the two</code></td>
</tr>
</tbody>
</table>

#### Pages that emails link to

The emails of `go.laravel.com/auth` link to the routes named `password.reset` and `verification.verify`, and fill in `{token}`, or `{id}` and `{hash}`. When such a route lacks a parameter, `laravel.New` returns an error. The report is in the framework's words.

It is read where a `laravel.Routes` or a `laravel.Registrar` is given the function that registers the route. A route of the same package is reported at its name. For one of another package, the report is at that place, and says where the route is.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 _ = laravel.Options{Routes: laravel.Routes{
 	Web: func(route *routing.Router, _ *config.Config) {
-		route.Get("/reset-password", show).Name("password.reset")
+		route.Get("/reset-password/{token}", show).Name("password.reset")
 	},
 }}
```

</td>
<td><code>the route named password.reset is /reset-password, so password reset links can't fill its {token} parameter: give it a path such as /reset-password/{token}</code></td>
</tr>
</tbody>
</table>

#### Routes outside their group

`Prefix`, `Middleware`, and `Domain` give a derived router, and leave the first as it was. `Group` only calls its function with that router. So a route that the function registers on the outer router has none of them: a page behind `auth.Authenticate{}` answers a guest, at a path without the prefix. No request fails for it. The report is in our words, and code in a test has none.

Register the route on the group's router. A route that is meant to be open belongs outside the `Group`. `Redirect`, `PermanentRedirect`, and `Fallback` may stand on the outer router, and have no report. Nor has a route that adds a middleware of the group's itself, as in `route.Get("/users", show).Middleware(auth.Authenticate{})`.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 route.Prefix("/admin").Middleware(auth.Authenticate{}).Group(func(admin *routing.Router) {
 	admin.Get("/", show)
-	route.Get("/users", show)
+	admin.Get("/users", show)
 })
```

</td>
<td><code>this route gets none of the group's prefix and middleware, since it is registered on route, not on admin: register on admin, or move this out of the Group</code></td>
</tr>
</tbody>
</table>

### builderresult

#### A dropped router

A router's `Middleware` doesn't change the router. It returns a new router with the middleware, and the old one stays as it was. When the program drops the new router, the routes registered after the call don't have the middleware, and nothing says so. `builderresult` reports each such call.

To fix a report, use the value that the call returns. In the examples, `throttle` is a `middleware.Throttle`.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-route.Middleware(auth.Authenticate{})
-route.Get("/admin", show)
+admin := route.Middleware(auth.Authenticate{})
+admin.Get("/admin", show)
```

</td>
<td><code>Middleware returns a new router and leaves the old one as it was, so this call has no effect: use the router it returns</code>. Anyone can open <code>/admin</code></td>
</tr>
<tr>
<td>

```diff
-_ = route.Prefix("/admin").Name("admin.")
+admin := route.Prefix("/admin").Name("admin.")
+admin.Get("/", show).Name("home")
```

</td>
<td><code>Name returns a new router and leaves the old one as it was, so this call has no effect: use the router it returns</code>. The report names the last call, whose result is dropped</td>
</tr>
<tr>
<td>

```diff
-throttle.WithKey("team:9")
-route.Middleware(throttle).Get("/search", show)
+team := throttle.WithKey("team:9")
+route.Middleware(team).Get("/search", show)
```

</td>
<td><code>WithKey returns a new throttle and leaves the old one as it was, so this call has no effect: use the throttle it returns</code></td>
</tr>
<tr>
<td>

```diff
 func share(r *web.Request, next web.Next) *web.Response {
-	view.Share(r, "team", team)
-
-	return next(r)
+	return next(view.Share(r, "team", team))
 }
```

</td>
<td><code>Share returns a new request and leaves the old one as it was, so this call has no effect: use the request it returns</code></td>
</tr>
</tbody>
</table>

A result is dropped when the call is a statement of its own, is assigned to `_`, or comes after `go` or `defer`.

#### A dropped query

A query never changes either, nor does a page of a paginator, a mailer, an HTTP client, a date, or a decimal. Each method returns a changed copy. In Laravel for PHP, `$query->where(...)` changes the query, so the same line in Go looks right. It does nothing: the query reads, updates, or deletes the rows that the condition should have left out.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func list(ctx context.Context, slug string) ([]Post, error) {
 	q := model.Query[Post]()
 	if slug != "" {
-		q.Where("slug", "=", slug)
+		q = q.Where("slug", "=", slug)
 	}

 	return q.Get(ctx)
 }
```

</td>
<td><code>Where returns a new builder and leaves the old one as it was, so this call has no effect: use the builder it returns</code></td>
</tr>
<tr>
<td>

```diff
 func popular(q *db.Query) *db.Query {
 	return q.WhereGroup(func(q *db.Query) *db.Query {
-		q.Where("votes", ">", 100)
+		q = q.Where("votes", ">", 100)

 		return q
 	})
 }
```

</td>
<td><code>Where returns a new query and leaves the old one as it was, so this call has no effect: use the query it returns</code>. A group without a condition is left out</td>
</tr>
<tr>
<td>

```diff
-func onlyLive(q *db.Query) {
-	q = q.Where("status", "=", "live")
+func onlyLive(q *db.Query) *db.Query {
+	return q.Where("status", "=", "live")
 }
```

</td>
<td><code>this call of Where has no effect, since nothing uses the new query that it gives q</code>. The query of the caller stays as it was</td>
</tr>
</tbody>
</table>

The last report is on a variable that the function only assigns: nothing reads it, returns it, or takes its address.

The methods that change their receiver have no report, such as those of a `*schedule.Task`, a `*routing.Route`, a `*web.Response`, an `*inertia.Prop`, and the columns of a migration. The analyzer has a list of the others, [made from the framework's source](https://github.com/mpyw/laravel-go-lint/blob/main/internal/route/builder/table.go):

| Of | Which |
| --- | --- |
| Queries of `db`, `model`, and `search` | Every method that returns a query |
| `pagination`, `mail`, `notification`, `sms`, `broadcast` | Every method that returns a page, a mailer, a notifier, a texter, or a broadcaster, and the functions that make one, such as `mail.To` |
| `queue`, `workflow` | Those of a chain, a batch, a dispatch, and a start, and the functions that make one, such as `queue.OnQueue` |
| `httpclient`, `process` | Every method that returns a client or a runner, and the functions that make one |
| `factory`, `date`, `numeric`, `str` | Every method and function that returns a changed factory, date, decimal, or text, but for `(*factory.Faker).With` |
| `validation/rule`, and the rules of `model` | Every method that returns a changed rule, and most functions that make one |
| `routing`, `middleware`, `web`, `view` | The methods of a router, a throttle, a feature requirement, and a handler, and `view.Share`, `web.Capture`, `(*web.Request).WithContext`, and `WithHTTP` |
| `laraveltest`, `webtest` | The methods of a test's client that return one, such as `ActingAs` |

#### An answer that isn't returned

In Laravel for PHP, `$this->release(60)` puts a job back on the queue. In Go, `queue.Release` only makes an error, and `web.JSON` only a response. Neither does anything until the function returns it.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func (j Sync) Handle(ctx context.Context) error {
 	if debug {
-		queue.Release(time.Minute)
+		return queue.Release(time.Minute)
 	}

 	return nil
 }
```

</td>
<td><code>Release only returns an error, so this call has no effect, and the code after it runs: return the error</code>. The job counts as done</td>
</tr>
<tr>
<td>

```diff
 func status(r *web.Request) *web.Response {
 	if debug {
-		web.JSON(db.Values{"debug": true})
+		return web.JSON(db.Values{"debug": true})
 	}

 	return web.Text("up")
 }
```

</td>
<td><code>JSON only returns a response and doesn't send it, so this call has no effect, and the code after it runs: return the response</code></td>
</tr>
</tbody>
</table>

It reads every function that only makes a `*web.Response`, such as `web.JSON`, `web.View`, `web.File`, and `inertia.Render`, and those that only make an error, with a fix where the function around the call can return it: `queue.Release`, `queue.Delete`, `queue.Fail`, `workflow.Fatal`, `workflow.RetryAfter`, `workflow.RetryAt`, `console.Exit`, and `console.Usagef`. [`authresult`](auth.md#authresult) reports the refusals, such as `web.Abort`, `web.Redirect`, and `auth.Deny`.

#### A dropped context

A context never changes. `log.With` returns a new one with the value, and only what is given that context sees it. In Laravel for PHP, `Context::add` changes the context of the whole request, so a call of `log.With` on a line of its own looks right. It does nothing, and no log line has the value.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func identify(r *web.Request, next web.Next) *web.Response {
-	log.With(r, "tenant", team)
-
-	return next(r)
+	return next(r.WithContext(log.With(r, "tenant", team)))
 }
```

</td>
<td><code>With returns a new context and leaves the old one as it was, so this call has no effect: use the context it returns</code></td>
</tr>
<tr>
<td>

```diff
 func identify(r *web.Request, next web.Next) *web.Response {
-	r.WithContext(log.With(r, "tenant", team))
-
-	return next(r)
+	return next(r.WithContext(log.With(r, "tenant", team)))
 }
```

</td>
<td><code>WithContext returns a new request and leaves the old one as it was, so this call has no effect: use the request it returns</code></td>
</tr>
<tr>
<td>

```diff
 func sales(ctx context.Context) (int, error) {
-	db.Connection(ctx, "reporting")
-
-	return db.Table("sales").Count(ctx)
+	return db.Table("sales").Count(db.Connection(ctx, "reporting"))
 }
```

</td>
<td><code>Connection returns a new context and leaves the old one as it was, so this call has no effect: use the context it returns</code>. The query runs on the default connection</td>
</tr>
<tr>
<td>

```diff
 func signUp(ctx context.Context, e SignedUp) error {
-	broadcast.ToOthers(ctx)
-
-	return event.Dispatch(ctx, e)
+	return event.Dispatch(broadcast.ToOthers(ctx), e)
 }
```

</td>
<td><code>ToOthers returns a new context and leaves the old one as it was, so this call has no effect: use the context it returns</code></td>
</tr>
<tr>
<td>

```diff
 func dashboard(ctx context.Context) string {
-	lang.WithLocale(ctx, "es")
-
-	return lang.Get(ctx, "Dashboard")
+	return lang.Get(lang.WithLocale(ctx, "es"), "Dashboard")
 }
```

</td>
<td><code>WithLocale returns a new context and leaves the old one as it was, so this call has no effect: use the context it returns</code>. The text stays in the language of the request</td>
</tr>
</tbody>
</table>

These are all the functions and methods of the framework that are given a context first and return a changed one, but for `db.ReadFromWriter`:

| Of | Functions and methods |
| --- | --- |
| `log` | `With`, `WithHidden`, `Without`, `WithoutHidden` |
| `auth`, `auth/social` | `WithUser`, `Fake`, `FakeDenied` |
| `db` | `Concurrent`, `Connection`, `Outside`, `TrackWrites`, `Writer` |
| `broadcast` | `ExceptSocket`, `ToOthers`, `WithRequestSocket` |
| `event`, `search` | `Muted` |
| `lang` | `WithLocale` |
| `factory`, `head`, `vite` | `WithFaker`, `NewContext`, `WithCSPNonce` |
| `*laravel.App`, `*db.DB` | `Context` |

#### A dropped agent

The agents, prompts, classifications, and other builders of `go.laravel.com/ai` return a changed copy too, and so does `ai.Decisions`. A dropped `Tools` leaves the agent without the tool, and a dropped `Approve` leaves the run waiting for an answer.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 agent := ai.Agent("support")
-agent.Tools(search)
+agent = agent.Tools(search)
 _, _ = agent.Prompt("Where is my order?").Run(ctx)
```

</td>
<td><code>Tools returns a new definition and leaves the old one as it was, so this call has no effect: use the definition it returns</code></td>
</tr>
<tr>
<td>

```diff
 decisions := ai.NewDecisions()
 for _, id := range ids {
-	decisions.Approve(id)
+	decisions = decisions.Approve(id)
 }
 _ = decisions
```

</td>
<td><code>Approve returns a new decision list and leaves the old one as it was, so this call has no effect: use the decision list it returns</code></td>
</tr>
</tbody>
</table>

#### A value that nothing shares

`laravel.Once` and `laravel.OnceFor` give a function that computes its value once in each request, job, or command. Each call of `Once` makes a memo of its own. A function that is called where it is made computes the value every time. The framework says nothing, so the report is in the analyzer's own words.

Keep the function in a package variable when its value is the same for the whole request, job, or command, as below. The report doesn't say so, since that isn't always right. Every later call gets the value of the first, whatever its context holds, such as another user of `auth.WithUser`. When the value depends on a user, or on a variable of the function around it, keep a `laravel.OnceFor` in the package variable, and give it that value, such as the user's ID, as the key.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func countOrders(context.Context) (int64, error) { return 1, nil }

+var orderCount = laravel.Once(countOrders)
+
-n, err := laravel.Once(countOrders)(r)
+n, err := orderCount(r)
 _, _ = n, err
```

</td>
<td><code>nothing shares this value, since each call of laravel.Once makes a memo of its own</code></td>
</tr>
</tbody>
</table>

### routeurl

The URL of a named route fails when the call that builds it runs: `urls.Route` returns an error, and `web.RedirectRoute` answers with a 500. `routeurl` reports two mistakes in the parameters before that, and a signed link that nothing checks.

#### Names and values

`urls.Route` takes a route's parameters as names and values in pairs, or as one `urls.Params`. A route with one parameter also takes its value alone, and a route with several takes models without names. Go can't check that, since each parameter is an `any`. When one parameter has a name, each needs one.

In the examples, `r` is a `*web.Request`, `id` is an `int64`, and `post` and `comment` are models.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-urls.Route(r, "posts.show", "post", 1, "tab")
+urls.Route(r, "posts.show", "post", 1, "tab", "all")
```

</td>
<td><code>give the parameters as names and values in pairs, or as one urls.Params</code>. <code>tab</code> has no value</td>
</tr>
<tr>
<td>

```diff
 func back() *web.Response {
 	return web.RedirectRoute("comments.show",
-		"post", &post, &comment)
+		"post", &post, "comment", &comment)
 }
```

</td>
<td><code>give the parameters as names and values in pairs, or as one urls.Params</code></td>
</tr>
<tr>
<td>

```diff
 urls.SignedRoute(r, "posts.show",
-	"post", id, 2, "page")
+	"post", id, "page", 2)
```

</td>
<td><code>the parameter name 2 isn't a string</code>. The name and the value are the wrong way around</td>
</tr>
<tr>
<td>

```diff
 urls.Route(r, "posts.show",
-	"post", id, nil, "all")
+	"post", id, "tab", "all")
```

</td>
<td><code>the parameter name &lt;nil&gt; isn't a string</code></td>
</tr>
</tbody>
</table>

It reads the calls of `Route`, `SignedRoute`, `TemporarySignedRoute`, and `TemporarySignedRouteUntil`, both the functions of `urls` and the methods of `*urls.Generator`, and of `web.RedirectRoute`. A name has to be of the type `string` itself. The framework refuses a constant of a type defined as a string, such as `const tab Field = "tab"`.

Functions that pass their parameters on to these aren't read, such as `auth.RedirectIntendedRoute` and `workflow.Through`.

A report leaves out the start of the framework's message, which names the route: `urls: route "posts.show":`.

> [!NOTE]
> A report is true for every route, so the analyzer doesn't need to know the route. The framework finds three mistakes first: a context that doesn't carry the application, such as `context.Background()`, which panics, a name that no route has, and a signed URL without an application key. The report is what it says once those are fixed.

#### Parameters that a route needs

A call that leaves out a parameter of the route's path or domain fails, unless the parameter is optional. `nil` and `""` count as left out. A parameter that the route doesn't have is no mistake: it goes to the query string.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func Web(route *routing.Router, _ *config.Config) {
 	comments := route.Prefix("/posts/{post}/comments")
 	comments.Get("/{comment}", show).Name("comments.show")
 }

 _ = laravel.Routes{Web: Web}
-urls.Route(r, "comments.show", "post", 1)
+urls.Route(r, "comments.show", "post", 1, "comment", 2)
```

</td>
<td><code>route "comments.show": missing the "comment" parameter</code></td>
</tr>
</tbody>
</table>

In a new application, the call and the route are in two packages. `routes` imports the handlers, so the handlers can't see the routes, and their calls are reported at the route's name:

```go
// handlers/comments/comments.go
func Store(r *web.Request) *web.Response {
	return web.RedirectRoute("comments.show", "post", 1)
}

// routes/web.go
func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/posts/{post}/comments/{comment}", comments.Show).Name("comments.show")
}
```

```text
routes/web.go:3:68: route "comments.show": missing the "comment" parameter, in the call at app/handlers/comments/comments.go:3
```

One report lists all such calls of a route. A call in a package that imports the routes, such as `bootstrap`, is reported where it is.

The analyzer has to know the route's whole name, and a router may have a prefix of names. So a route counts when its function is one that Laravel gives the application's router:

- one given to Laravel in a `laravel.Routes`, or by a method of `*laravel.Registrar`, such as `app.Web(Web)`,
- one declared with the shape that those take, `func(*routing.Router, *config.Config)`. The analyzer can't always see whether the function is registered, so it takes the shape as the sign. A function that any package it sees calls, or uses as a value, doesn't count.

> [!WARNING]
> A report on such a function can be wrong in three programs, which the packages that the analyzer sees don't tell apart from others:
>
> - Another package gives the function a router with a prefix of names, as in `admin.Routes(route.Name("admin."), cfg)`, and no call that the analyzer sees uses a name with the prefix. The likeliest case is an admin area whose handlers link to a page of the site, when the area has a route of the same name without the prefix. A call to a route of a `Resource`, of a helper, or under a condition shows the prefix only when every prefix of names that the analyzer sees is a constant.
> - Two applications in one module share a handler, each has its routes in a package of its own, and both have a route of one name with different parameters.
> - No application is given the function.

To silence a wrong report on a function that another one calls, give the function another shape, such as `func(*routing.Router)`. The analyzer then leaves its routes alone. With golangci-lint, a `//nolint:laravelgolint` at the route hides the report of every call of it, also of calls that are wrong, and what the other analyzers report on that line. `go vet` has only `-routeurl=false`, which turns the analyzer off.

#### A signed link that nothing checks

`urls.SignedRoute` only adds a signature to the URL. `middleware.ValidateSignature` on the route, or `r.HasValidSignature` in its handler, has to check it. Without either, anyone changes the ID in the link, and the route answers. The report is in our words.

`routeurl` reports it when the whole program verifies no signature at all: it has no `ValidateSignature`, `HasValidSignature`, `urls.Verify`, or `auth.VerifyEmail`, no `workflow.Accept` or `workflow.Routes`, and no text or tag of its module with the word `signature`. One check anywhere keeps it silent, so a route that lacks its check beside one that has it isn't found. A route has no report either when a middleware that may refuse a visitor is on it or its groups, such as `auth.Authenticate` or one of your own. The report is in package `main`, at the call, or at the `main` function for a call of another package.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-route.Get("/leave/{user}", show).Name("leave")
+route.Get("/leave/{user}", show).Name("leave").Middleware(middleware.ValidateSignature{})
 route.Post("/invite", func(r *web.Request) *web.Response {
 	link, _ := urls.SignedRoute(r, "leave", "user", 1)
 	return web.Text(link)
 })
```

</td>
<td><code>this signed link is never checked, since nothing in the program verifies a signature: add middleware.ValidateSignature{} to the route "leave", or call Request.HasValidSignature in its handler</code></td>
</tr>
</tbody>
</table>

### middlewareexclusion

The framework says nothing when a middleware to leave out or replace isn't there. The middleware that the code meant runs as it did.

#### A function literal

Middleware of a type is matched by the type. A function, made with `web.MiddlewareFunc` or `web.WrapMiddleware`, is matched by its code. So a function literal that is written in the call matches nothing, also when its body is that of the middleware.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-route.Get("/about", show).Without(web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response { return noIndex(r, next) }))
+route.Get("/about", show).Without(web.MiddlewareFunc(noIndex))
```

</td>
<td><code>Without excludes nothing for this function literal, since it tells functions apart by their code: give it the function that you add as middleware</code></td>
</tr>
</tbody>
</table>

The same holds for `Remove` and `Replace` of a `web.Stack` and of `*laravel.Middleware`.

`Replace` gives the stack the function that it looks for, so it can't put one function in the place of another. The report on it asks for two calls: `Remove` takes the old middleware out, and `Append` or `Prepend` adds the new one. The new one is then at the end or the start of the stack, not in the old one's place, so check that the order is still right:

```go
m.Web.Remove(web.MiddlewareFunc(noIndex))
m.Web.Append(web.MiddlewareFunc(noArchive))
```

#### A global middleware

Laravel runs its global middleware on every request before it chooses a route. A route's `Without` takes middleware out of the stack of the route only, so it can't turn one of these off: `SecurityHeaders`, `TrustHosts`, `HandleCORS`, `SpoofMethods`, `TrimStrings`, and `ConvertEmptyStrings`.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 _ = laravel.Options{Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
-	route.Post("/snippets", show).Without(middleware.TrimStrings{})
+	route.Post("/snippets", show)
 }}}
```

</td>
<td><code>Without excludes no middleware.TrimStrings, since Laravel runs it on every request before it chooses a route: remove it from Without</code></td>
</tr>
</tbody>
</table>

The fix changes nothing that the program does: the input of the route is trimmed, as it was. To turn `TrimStrings`, `ConvertEmptyStrings`, or `SecurityHeaders` off for the route, keep the `Without`, and move the middleware to the `web` group in the `Middleware` function of `laravel.Options`:

```go
m.Remove(middleware.TrimStrings{})
m.Web.Prepend(middleware.TrimStrings{})
```

The routes of `API` and `Bare` then run without it. Add it to `m.API` too when they need it. To leave single fields as they are, name them in `Except` instead, as in `m.Replace(middleware.TrimStrings{Except: []string{"snippet"}})`, and remove the `Without`. `ConvertEmptyStrings` has an `Except` too.

The report is only in a program, package `main`, since `main` may change the options that another package builds. The call is mostly in another package. Then the report is at the `main` function, and names the call:

```text
cmd/server/main.go:9:6: Without, in the call at app/routes/web.go:12, excludes no middleware.TrimStrings in this application, since Laravel runs it on every request before it chooses a route
```

This report names no fix. Another application of the module may share the route and move the middleware, and then it needs the call.

## When it stays silent

### Silent cases of `routetable`

On a route of a group:

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
route.Middleware(auth.Authenticate{}).Group(func(*routing.Router) {
	route.Get("/about", show)
})
```

</td>
<td>The function doesn't name the group's router.</td>
</tr>
<tr>
<td>

```go
route.Name("admin.").Group(func(admin *routing.Router) {
	route.Get("/about", show)
})
```

</td>
<td>The group adds no domain, prefix, or middleware that the route could lack.</td>
</tr>
<tr>
<td>

```go
open := route
route.Middleware(auth.Authenticate{}).Group(func(member *routing.Router) {
	open.Get("/about", show)
})
```

</td>
<td>The group's router isn't derived from the variable <code>open</code>.</td>
</tr>
<tr>
<td>

```go
route.Middleware(auth.Authenticate{}).Group(func(member *routing.Router) {
	route.Prefix("/help").Get("/", show)
})
```

</td>
<td>The route says itself what its router has.</td>
</tr>
</tbody>
</table>

On a path:

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
route.Get(path, show)
```

</td>
<td>The path isn't a constant.</td>
</tr>
<tr>
<td>

```go
team := route.Prefix("/{team}")
team.Get("/{team}", show)
```

</td>
<td>The prefix is in another expression. The path alone is fine.</td>
</tr>
<tr>
<td>

```go
route.Prefix("/{team}").Group(func(route *routing.Router) {
	route.Get("/{team}", show)
})
```

</td>
<td>The same, with a group.</td>
</tr>
<tr>
<td>

```go
route.Resource("user-{id}", routing.Resource{Index: show})
```

</td>
<td><code>Resource</code> and <code>Singleton</code> register several routes, one for each handler they are given. They aren't read yet.</td>
</tr>
<tr>
<td>

```go
route.Get("/users/user-{id}", nil)
```

</td>
<td>The framework rejects a route without a handler before it reads the path. That mistake isn't reported yet.</td>
</tr>
<tr>
<td>

```go
route.Get("/a/../b", show)
```

</td>
<td>The framework can read the path, and <code>http.ServeMux</code> then refuses it in words of its own.</td>
</tr>
</tbody>
</table>

The cases are in [`path.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/route/path/path.go) and [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/route/path/unsure.go).

On two routes:

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
if debug {
	route.Get("/status", show).Name("status")
}
route.Get("/health", show).Name("status")
```

</td>
<td>The first route may not be registered. A loop, and a function literal that isn't the argument of <code>Group</code>, are left out in the same way.</td>
</tr>
<tr>
<td>

```go
if !debug {
	return
}
route.Get("/debug/{id}", show)
route.Get("/debug/{name}", show)
```

</td>
<td>What comes after a statement that may return may not run.</td>
</tr>
<tr>
<td>

```go
admin(route)
route.Get("/admin", show).Name("admin")
```

</td>
<td>Another function registers routes too. The analyzer reads one function at a time, so it doesn't compare the routes for web with those for the API, or with a package's.</td>
</tr>
<tr>
<td>

```go
route.Get(path, show).Name("page")
route.Get("/about", show).Name("page")
```

</td>
<td>The path isn't a constant, so the framework may reject the first route. It then doesn't hold its name.</td>
</tr>
<tr>
<td>

```go
var admin = route.Name("admin.")
admin.Get("/admin", show).Name("home")
route.Get("/", show).Name("admin.home")
```

</td>
<td>The value of a <code>var</code> declaration isn't read. Neither is a router in a struct's field, which is taken as another router at each use.</td>
</tr>
<tr>
<td>

```go
page := route.Get("/about", show)
page.Name("about")
route.Get("/about-us", show).Name("about")
```

</td>
<td>The first route is kept in a variable, so its name may change later.</td>
</tr>
<tr>
<td>

```go
route.Any("/", show)
route.Get("/{path...}", show)
```

</td>
<td>These conflict only on a router without a prefix. Under <code>/api</code>, the second doesn't match <code>/api</code> itself.</td>
</tr>
<tr>
<td>

```go
route.Resource("photos", routing.Resource{Index: show})
route.Get("/pictures", show).Name("photos.index")
```

</td>
<td>The routes of <code>Resource</code> and <code>Singleton</code> aren't read yet.</td>
</tr>
<tr>
<td>

```go
route.Prefix("/{team}/docs").Fallback(show)
route.Prefix("/teams/{page}").Fallback(show)
```

</td>
<td>The framework keeps fallbacks apart from the other routes. Only two of one prefix and domain are <a href="#routes-that-answer-nothing">reported</a>.</td>
</tr>
</tbody>
</table>

The cases are in [`conflict.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/route/conflict/conflict.go), [`table.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/route/table/table.go), and [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/route/table/unsure.go).

On a constraint:

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
route.Get("/users/{user}", show).Where("id", routing.Number)
```

</td>
<td>The router that the function is given may have a prefix such as <code>/teams/{id}</code>.</td>
</tr>
<tr>
<td>

```go
route.Where("id", routing.Number).Get("/about", show)
```

</td>
<td>This is the <code>Where</code> of a router. It is for the routes that have the parameter, and the framework leaves the others alone.</td>
</tr>
<tr>
<td>

```go
route.Fallback(show).Where("{user}", routing.Number)
```

</td>
<td>The framework doesn't check the constraints of a fallback.</td>
</tr>
<tr>
<td>

```go
page := route.Get("/users/{user}", show)
page.Where("{user}", routing.Number)
```

</td>
<td>The route is in a variable, which may hold a fallback.</td>
</tr>
<tr>
<td>

```go
router := routing.New()
if debug {
	router.Get("/users/{user}", show).Where("id", routing.Number)
}
```

</td>
<td>The analyzer follows a router only through the statements that surely run, as for <a href="#two-routes-that-cant-stand-together">two routes</a>. It also leaves out a route whose value is used, as in <code>page := router.Get("/users/{user}", show).Where("id", routing.Number)</code>.</td>
</tr>
<tr>
<td>

```go
route.Get("/posts/{slug}", show).Where("slug", routing.Matches(path))
```

</td>
<td>The pattern isn't a constant.</td>
</tr>
</tbody>
</table>

The cases are in [`constraint.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/route/constraint/constraint.go), [`pattern.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/route/constraint/pattern.go), and [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/route/constraint/unsure.go).

On a parameter that a handler reads:

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
func Web(route *routing.Router, _ *config.Config) {
	list := func(r *web.Request) *web.Response { return web.Text(r.PathValue("order")) }
	route.Get("/orders/{id}", list)
}

_ = laravel.Routes{Web: Web}
```

</td>
<td>The handler is in a variable. Neither is one that a call gives checked, such as <code>orders.Show(services)</code>.</td>
</tr>
<tr>
<td>

```go
func Web(route *routing.Router, _ *config.Config) {
	route.Get("/orders/{id}", showOrder)
	route.Get("/shop/{order}", showOrder)
}

func showOrder(r *web.Request) *web.Response { return web.Text(r.PathValue("order")) }

_ = laravel.Routes{Web: Web}
```

</td>
<td>One route of the handler has the parameter. The same holds when the package that gives the routes, or one that it imports, calls the handler, or gives it to a function of its own.</td>
</tr>
<tr>
<td>

```go
func Web(route *routing.Router, _ *config.Config) {
	route.Get("/orders", func(r *web.Request) *web.Response {
		if order := r.PathValue("order"); order != "" {
			return web.Text(order)
		}
		return web.Text("all")
	})
}

_ = laravel.Routes{Web: Web}
```

</td>
<td>The handler can do without the parameter: it compares the value with <code>""</code> or 0, gives it to <code>cmp.Or</code>, or goes on after the error. It may do so where the analyzer doesn't follow the value or its error, such as in a field, a <code>switch</code> on the value, a pointer that it reads again after a call, or a function of yours that gives back no error. So does one that drops the error of <code>FromRoute</code> with <code>_</code>, or looks at its kind. One that reads a value of <code>PathValue</code> can answer in another way for one kind of error, as <code>if db.IsNotFound(err) { return web.Text("none") }</code> does. With a 404 there, it is reported.</td>
</tr>
<tr>
<td>

```go
func Web(route *routing.Router, _ *config.Config) {
	route.Get("/orders", func(r *web.Request) *web.Response { return web.JSON(sidebar(r)) })
}

func sidebar(r *web.Request) map[string]any {
	return map[string]any{"open": r.PathValue("order")}
}

_ = laravel.Routes{Web: Web}
```

</td>
<td>The text is read in a function that the handler calls. Such a function may serve routes with the parameter and without it.</td>
</tr>
<tr>
<td>

```go
func Web(route *routing.Router, _ *config.Config) {
	route.Get("/orders/{id}", func(r *web.Request) *web.Response { return web.Text(r.PathValue("order")) })
}
```

</td>
<td>No application is seen to be given <code>Web</code>. Another package may give it a router with the prefix <code>/{order}</code>.</td>
</tr>
<tr>
<td>

```go
func Web(route *routing.Router, _ *config.Config) {
	if debug {
		route.Get("/orders/{id}", func(r *web.Request) *web.Response { return web.Text(r.PathValue("order")) })
	}
}

_ = laravel.Routes{Web: Web}
```

</td>
<td>The route may not be registered. Those of a loop, a path that isn't a constant, and a fallback are left out too.</td>
</tr>
</tbody>
</table>

The API routes of a package, which it gives to `app.API`, aren't checked either: the application sets their prefix. Nor are those of an application whose package sets `APIPrefix` after the `laravel.Routes`. The cases are in [`handled.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/route/handled/handled.go), [`handlers.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/route/handled/handlers.go), and [`mounts.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/route/handled/mounts/mounts.go).

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
web := func(route *routing.Router, _ *config.Config) {
	route.Get("/reset-password", show).Name("password.reset")
}
_ = laravel.Options{Routes: laravel.Routes{Web: web}}
```

</td>
<td>A page that emails link to is read in a function that is given by its name or as a literal, not through a variable, and not in a helper that such a function calls. Nor are the API routes of a package, since the application's <code>APIPrefix</code> may have the parameter, or those of an application whose package sets <code>APIPrefix</code> after the literal</td>
</tr>
</tbody>
</table>

### Silent cases of `builderresult`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
route.Get("/admin", show).Middleware(auth.Authenticate{})
```

</td>
<td>This is the <code>Middleware</code> of a <code>*routing.Route</code>, which changes the route in place. So do the other methods of a route, and those of a <code>*web.Response</code>.</td>
</tr>
<tr>
<td>

```go
admin := route.Prefix("/admin")
_ = admin
```

</td>
<td>The result is kept in a variable. The analyzer doesn't look for a use of it.</td>
</tr>
<tr>
<td>

```go
prefix := route.Prefix
prefix("/admin")
```

</td>
<td>The call is through a variable, which may hold any function.</td>
</tr>
<tr>
<td>

```go
db.ReadFromWriter(r)
```

</td>
<td>This marks the request itself, so its later queries read from the writer without the result.</td>
</tr>
<tr>
<td>

```go
_ = db.Connection(r, "reporting")
```

</td>
<td>The call panics when the connection isn't configured, so it may be a check. <code>db.Writer</code> is left alone in the same way.</td>
</tr>
<tr>
<td>

```go
q := db.Table("posts")
q.Scope(published)
```

</td>
<td>The call gives the query to <code>published</code>, which may do anything. A function that is written in the call has a report when it only builds what it returns.</td>
</tr>
<tr>
<td>

```go
_ = model.Query[Post]().Where("slug", "=", "first")
```

</td>
<td>A wrong column panics, so this may be a check that the column is there. <code>_ =</code> has no report when a call in the expression may refuse its value with a panic. In a test, no such call has one, since a test may want the panic, and nor has any <code>_ =</code>.</td>
</tr>
<tr>
<td>

```go
web.JSON("closed").WithStatus(422)
```

</td>
<td>A method of a <code>*web.Response</code> changes the response in place, so the last call has an effect. The response is lost all the same.</td>
</tr>
<tr>
<td>

```go
func countOrders(context.Context) (int64, error) { return 1, nil }

count := laravel.Once(countOrders)
_, _ = count(r)
_, _ = count(r)
```

</td>
<td>The function is kept, so it may be called again. A call in a test file isn't reported either.</td>
</tr>
</tbody>
</table>

The cases are in [`builder.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/route/builder/builder.go), [`contexts.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/route/builder/contexts.go), [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/route/builder/unsure.go), and [`memo`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/app/memo).

### Silent cases of `routeurl`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
urls.Route(r, "posts.show", id)
```

</td>
<td>A route with one parameter takes its value alone. The analyzer doesn't know how many the route has.</td>
</tr>
<tr>
<td>

```go
urls.Route(r, "comments.show", &post, &comment)
```

</td>
<td>The framework matches models to the parameters of a route with several.</td>
</tr>
<tr>
<td>

```go
urls.Route(r, "comments.show", 1, 2)
```

</td>
<td>No route takes these, but what the framework says depends on how many parameters the route has.</td>
</tr>
<tr>
<td>

```go
urls.Route(r, "posts.show", "post", 1, id, "all")
```

</td>
<td>The framework's message holds the value of <code>id</code>, which isn't known before the program runs.</td>
</tr>
<tr>
<td>

```go
urls.Route(r, "posts.show", "post", 1, key, "all")
```

</td>
<td><code>key</code> is an <code>any</code>, which may hold a string.</td>
</tr>
<tr>
<td>

```go
urls.Route(r, "posts.show", params...)
```

</td>
<td>The parameters are in a slice.</td>
</tr>
<tr>
<td>

```go
func Admin(route *routing.Router) {
	route.Get("/{team}/home", show).Name("home")
}

urls.Route(r, "home")
```

</td>
<td><code>Admin</code> doesn't have the shape that Laravel takes, so another function calls it. The router may have a prefix of names, and the name <code>home</code> may be another route's.</td>
</tr>
<tr>
<td>

```go
func Web(route *routing.Router, _ *config.Config) {
	if debug {
		route.Get("/reports/{report}", show).Name("reports")
	} else {
		route.Get("/reports", show).Name("reports")
	}
}

_ = laravel.Routes{Web: Web}
urls.Route(r, "reports")
```

</td>
<td>Either route may have the name. The analyzer reads only routes that are sure to be registered.</td>
</tr>
<tr>
<td>

```go
urls.Route(r, "post.show", "post", 1)
```

</td>
<td>No route here has the name, but another package may register one.</td>
</tr>
<tr>
<td>

```go
_, _ = urls.TemporarySignedURL(r, "/reports/1", time.Hour, nil)
```

</td>
<td>A path may be another application's.</td>
</tr>
</tbody>
</table>

A call isn't compared with the routes either when:

- another call names an unknown route that ends in one of the function's names, such as `admin.users.index` beside its `users.index`: the function's router then has a prefix of names,
- neither the package of the call nor that of the route imports the other,
- a route that may have the same name isn't known whole, such as one of a `Resource`, one whose name is in a variable, or one of a second application in the module,
- the only application with the route is built in a test, and the call isn't in one,
- the call is a method of a `*urls.Generator`, which has routes of its own.

The cases are in [`params.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/route/params/params.go) and [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/route/params/unsure.go), and those of the parameters that a route needs in [`named`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/route/named).

### Silent cases of `middlewareexclusion`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
skipped := web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response { return next(r) })
route.Middleware(skipped).Get("/about", show).Without(skipped)
```

</td>
<td>A function literal in a variable may be added as middleware too.</td>
</tr>
<tr>
<td>

```go
route.Get("/about", show).Without(middleware.ValidateCSRFToken{})
```

</td>
<td>The <code>web</code> group runs this middleware, and <code>Without</code> takes it out.</td>
</tr>
</tbody>
</table>

A global middleware isn't reported either when:

- the program names its type anywhere else, such as `m.Web.Append(middleware.TrimStrings{})`, since a route may then have it in its stack,
- the program reads `Global` of `*laravel.Middleware` other than to call a method, such as `m.Web = append(m.Web, m.Global...)`,
- the program doesn't know the function that changes its stacks where it gives it to the application, such as one in a variable or a parameter in `laravel.Options{Middleware: change}`, or assigns it, as in `o.Middleware = change`,
- no program that builds `laravel.Options` imports the call's package,
- the call is in a package of another module, whose docs may ask the application to move the middleware,
- the call is in a test.

The cases are in [`excluded`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/route/excluded).

## What is still planned

- The paths of `Resource` and `Singleton`
- Two routes that can't stand together when `Resource` or `Singleton` registers one
- The name of a route that isn't there
- A column in a path, such as `slug` in `{post:slug}`, that the model of the handler doesn't have

The plan is in [mpyw/laravel-go-lint#7](https://github.com/mpyw/laravel-go-lint/issues/7), which lists every planned check, in order of value.

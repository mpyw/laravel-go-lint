# Authentication and authorization

These mistakes with `go.laravel.com/auth` are checked today: a password that is stored as a request sent it, a response that sends a password hash or a remember token, a login that is looked up by a column that isn't there, by one of the [model analyzers](models.md), a logged-in user that is read as a type that can't be one, a check that refuses nobody, since its result is dropped, a social provider that can't be added or that nothing adds, and a constant setting of `hash` or `crypt` that fails. A [page that auth's emails link to](routes.md#pages-that-emails-link-to) without a parameter is one of the [route analyzers](routes.md#routetable). A form whose `Authorize` method never runs is one of the [web analyzers](web.md#an-authorize-method-that-never-runs).

The guards and the user providers that a program sets up are checked too: a column that a whole program's lookups need and a user model lacks, two `auth.Session` middleware in one stack, two providers for one user type, and a provider that can't store the verification of an email address. So are a user type that can't use two-factor authentication, a personal access token in an application that has none for the user, and a login on a route without a session.

| Analyzer | Reports |
| --- | --- |
| [`modelcolumn`](#modelcolumn) | A column that `auth.ModelUsers` reads and the user model lacks, such as the one that a `Username` names, or the one of [two-factor credentials](#the-column-of-two-factor-credentials) |
| [`authuser`](#authuser) | A read of the logged-in user, such as `r.User[models.Team]()`, as a type that no guard can log in |
| [`authresult`](#authresult) | A check or a refusal, such as `auth.Authorize` or `web.Fail`, whose result is dropped, so that the code after it runs for everyone, a [check of scopes that names none](#a-check-of-scopes-that-names-none), and a [`Revoke` that revokes nothing](#a-token-that-cant-be-revoked) |
| [`authconfig`](#authconfig) | Two guards or two providers where one is left, a provider that can't store a [verification](#a-provider-that-cant-store-a-verification), a user type whose [two-factor methods](#two-factor-methods-on-the-pointer) `auth` doesn't find, a social provider that [`laravel.New` refuses](#a-social-provider-that-laravel-refuses), a login with one that [nothing registers](#a-login-with-a-provider-that-nothing-registers), a call that needs [personal access tokens](#personal-access-tokens-that-arent-set-up), and one that needs [a session](#a-login-on-a-route-without-a-session), where the application has none |
| [`userpassword`](#userpassword) | A [password](#a-password-that-isnt-hashed) that a form gives and a model stores as it is, and a [response](#a-response-with-a-secret) that sends a password hash or a remember token |
| [`cryptconfig`](#cryptconfig) | A constant setting of `hash` or `crypt` that fails on each run, such as a key of the wrong length |

An `auth.ModelUsers` finds the user of a login by the column that its `Username` names, or by `email`. When the user model has no such column, the first login panics.

In the examples, `r` is a `*web.Request`, and `channel` is the `*routing.Channels` that `Routes.Channels` gets. They use `Team`, a model, `Member`, a user type, and `Accounts`, a provider that embeds `auth.ModelUsers`, from [`testdata/auth/column`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/auth/column/column.go). `team` is the `*Team` that a handler loaded. Each report is the output of `laravelgolint` on the example:

```go
type Member struct {
	ID      int64
	Handle  string
	Email   string
	Options string
	Address models.Address `db:",embed"`
}

type Accounts struct {
	Note string
	auth.ModelUsers[Member]
}

type Team struct{ ID, OwnerID int64 }
```

## What it reports

| Label | What happens |
| --- | --- |
| ❌ | The code fails when it runs: a panic, an error, an error response, or a boot that stops |
| ⚠️ | Nothing fails, but the result is wrong |

Each example is a diff. The code with the `-` lines has the report, and the code with the `+` lines has none.

### modelcolumn

The analyzer reads a value that is written where the framework gets it: given to `laravel.Users`, or with `FindForLogin` called on it. The report is the panic of `FindForLogin`, in the framework's words. The rules for the column are those of [`Where`](models.md#modelcolumn), which `FindForLogin` calls.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 _ = laravel.Users[Member](
-	auth.ModelUsers[Member]{Username: "login"},
+	auth.ModelUsers[Member]{Username: "handle"},
 )
```

</td>
<td>❌ <code>Member has no column "login": its columns are id, handle, email, options, address_street, address_city</code></td>
</tr>
<tr>
<td>

```diff
 _ = laravel.Users[Member](
-	Accounts{Username: "handel"},
+	Accounts{Username: "handle"},
 )
```

</td>
<td>❌ <code>Member has no column "handel": its columns are id, handle, email, options, address_street, address_city (did you mean "handle"?)</code>. A type that embeds <code>auth.ModelUsers</code> is read too, unless it has a <code>FindForLogin</code> of its own</td>
</tr>
<tr>
<td>

```diff
 _, _ = auth.ModelUsers[Member]{
-	Username: "settings->login",
+	Username: "options->login",
 }.FindForLogin(ctx, login)
```

</td>
<td>❌ <code>Member has no column "settings": its columns are id, handle, email, options, address_street, address_city</code>. A JSON path is checked by its column</td>
</tr>
<tr>
<td>

```diff
 _ = laravel.Users[Member](
-	auth.ModelUsers[Member]{Username: "address"},
+	auth.ModelUsers[Member]{Username: "email"},
 )
```

</td>
<td>❌ <code>Member's address is a models.Address, which spans the columns address_*, but it was given a string (the string is the login: set Username to a column that holds it)</code>. An embedded struct spans several columns. Choose one that is unique, since a login finds the first user with the value</td>
</tr>
</tbody>
</table>

#### An application of laravel new

Some checks need to know what a whole program sets up. An application that `laravel new` makes shows it in two files, and gets all of them:

```go
// main.go
func main() {
	laravel.Run(bootstrap.Options())
}

// bootstrap/app.go
func Options() laravel.Options {
	return laravel.Options{ /* ... */ }
}
```

| Mistake | Reported by | Where the report is |
| --- | --- | --- |
| A login by a [column that the user model lacks](#the-guards-of-a-program) | `modelcolumn` | `main.go` |
| A password reset for a model without `email`, or a logout for one without `id` | `modelcolumn` | `main.go` |
| A provider that [can't store a verification](#a-provider-that-cant-store-a-verification) | `authconfig` | `main.go` |
| A login with a [social provider that nothing registers](#a-login-with-a-provider-that-nothing-registers) | `authconfig` | `main.go` |
| A [personal access token](#personal-access-tokens-that-arent-set-up) without `m.Tokens`, or for another user type | `authconfig` | `main.go` |
| A [login or a logout](#a-login-on-a-route-without-a-session) on an API route | `authconfig` | `main.go` |
| [Two guards in one stack, or two providers](#authconfig) of one type | `authconfig` | `bootstrap/app.go` |

A report in `main.go` names the file and the line of the mistake. Three things keep the rows of `main.go` working:

- `Options` only returns the literal. When it builds the options in several statements, the analyzers are silent, since another statement may change what the literal says.
- `main` has one call of `laravel.Run` or `laravel.New`, and gives it `bootstrap.Options()` directly. The function may have another name, be in another package that `main` imports, or be a method.
- The options have a `Middleware` or `SocialProviders`, which only a request needs. A new application has a `Middleware`. Without either, the program may be a worker that has the routes only for the URLs in its mails, and that answers no request.

The analyzers' tests run [such an application](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/auth/skeleton/mistaken) with each of the first four mistakes, and [a right one](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/auth/skeleton/right), which has no report.

#### The guards of a program

Which user type has a provider is known only from the options of a program. So these reports are in package `main`, where it calls `laravel.Run` or `laravel.New` with [options that are written out](#an-application-of-laravel-new), there or in the function of another package that returns them. A report about code in another package names its place. A type that `Options.Users` has no provider for is looked up by `auth.ModelUsers`. Here `Staff` has the columns `id` and `handle`, `Keyed` has its key in `staff_id`, and `staffUsers` and `keyedUsers` embed `auth.ModelUsers` and find or change users themselves.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func main() {
 	laravel.Run(laravel.Options{
 		Routes: laravel.Routes{Web: routes},
 		Middleware: func(m *laravel.Middleware, _ *config.Config) {
-			m.Web.Append(auth.Session[Staff]{})
+			m.Web.Append(auth.Session[Staff]{Username: "handle"})
 		},
 	})
 }
 
 func routes(route *routing.Router, _ *config.Config) {
 	route.Post("/login", signIn)
 }
 
 func signIn(r *web.Request) *web.Response {
 	if err := auth.Attempt(r, "ada", "secret", false); err != nil {
 		return web.Fail(err)
 	}
 
 	return web.Text("Welcome")
 }
```

</td>
<td>❌ <code>Staff has no column "email": its columns are id, handle (set auth.Session's Username to the column of the login)</code>. Without a <code>Username</code>, a login is looked up by <code>email</code></td>
</tr>
<tr>
<td>

```diff
 func main() {
 	laravel.Run(laravel.Options{
 		Routes: laravel.Routes{Web: routes},
 		Middleware: func(m *laravel.Middleware, _ *config.Config) {
-			m.Web.Append(auth.Session[Staff]{Username: "handel"})
+			m.Web.Append(auth.Session[Staff]{Username: "handle"})
 		},
 	})
 }
 
 func routes(route *routing.Router, _ *config.Config) {
 	route.Post("/login", signIn)
 }
 
 func signIn(r *web.Request) *web.Response {
 	if err := auth.Attempt(r, "ada", "secret", false); err != nil {
 		return web.Fail(err)
 	}
 
 	return web.Text("Welcome")
 }
```

</td>
<td>❌ <code>Staff has no column "handel": its columns are id, handle (did you mean "handle"?)</code>. The <code>Username</code> of <code>auth.Session</code> is the column only for a type that <code>Options.Users</code> has no provider for</td>
</tr>
<tr>
<td>

```diff
 func main() {
 	laravel.Run(laravel.Options{
 		Routes:     laravel.Routes{Web: routes},
 		Middleware: staff,
+		Users: []laravel.UserProvider{
+			laravel.Users[Staff](staffUsers{
+				auth.ModelUsers[Staff]{Username: "handle"},
+			}),
+		},
 	})
 }
 
 func staff(m *laravel.Middleware, _ *config.Config) {
 	m.Web.Append(auth.Session[Staff]{Username: "handle"})
 }
 
 func routes(route *routing.Router, _ *config.Config) {
 	route.Post("/reset", reset)
 }
 
 func reset(r *web.Request) *web.Response {
 	_, err := auth.ResetPassword[Staff](r, "ada", "token", "secret")
 	if err != nil {
 		return web.Fail(err)
 	}
 
 	return web.Text("Done")
 }
```

</td>
<td>❌ <code>Staff has no column "email": its columns are id, handle (give laravel.Users a provider with its own FindByEmail, and its ModelUsers the Username "handle")</code>. <code>auth.SendResetLink</code>, <code>SendResetLinkWith</code>, and <code>ValidateResetToken</code> look the user up by <code>email</code> too, and so does <code>auth.Validate</code>, which needs a <code>FindForLogin</code></td>
</tr>
<tr>
<td>

```diff
 func main() {
 	laravel.Run(laravel.Options{
 		Routes:     laravel.Routes{Web: routes},
 		Middleware: keyed,
+		Users: []laravel.UserProvider{
+			laravel.Users[Keyed](keyedUsers{}),
+		},
 	})
 }
 
 func keyed(m *laravel.Middleware, _ *config.Config) {
 	m.Web.Append(auth.Session[Keyed]{})
 }
 
 func routes(route *routing.Router, _ *config.Config) {
 	route.Post("/logout", leave)
 }
 
 func leave(r *web.Request) *web.Response {
 	if err := auth.Logout(r); err != nil {
 		return web.Fail(err)
 	}
 
 	return web.Text("Bye")
 }
```

</td>
<td>❌ <code>Keyed has no column "id": its columns are staff_id, email (give laravel.Users a provider with its own UpdateRememberToken)</code>. A logout changes the remember token of the user with <code>WhereEq("id", …)</code>, whatever the key's column is</td>
</tr>
</tbody>
</table>

> [!WARNING]
> With a provider, the `Username` of `auth.Session` is no longer the column of a login. A provider that embeds `auth.ModelUsers` looks a login up by the `Username` of that `ModelUsers`, or by `email` without one. So give it the same column, as the report asks. The report has no such hint when the guards of the program don't show the column.

A call is read only in a function that a route of the program is certain to run: a handler that `Options.Routes` registers, in the function that it names or in one that this one gives its router. `auth.Attempt` and `auth.Logout` name no user type, so they are read only in the handler of a web route, not of an API route that uses the session with `m.StatefulAPI`, and only where the one guard of the web stack is an `auth.Session`, and every other `auth.Session` of the program is of the same type.

#### The column of two-factor credentials

`auth.ConfirmTwoFactor` stores the credentials in the column `two_factor`, and fails for each right code when the user type has no field for it. The report is in the framework's words. It is where the program starts, or at the call, as for the [guards of a program](#the-guards-of-a-program), when the type has no provider, or one with the `UpdateTwoFactor` of `auth.ModelUsers`.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Owner struct {
 	ID int
 
 	Email, Password, RememberToken string
 
-	Secret *Credentials `json:"-"`
+	Secret *Credentials `db:"two_factor" json:"-"`
 }
 
 type Credentials = crypt.Encrypted[auth.TwoFactorCredentials]
 
 func (o Owner) AuthIdentifier() string    { return strconv.Itoa(o.ID) }
 func (o Owner) AuthPassword() string      { return o.Password }
 func (o Owner) AuthRememberToken() string { return o.RememberToken }
 func (o Owner) TwoFactorAccount() string  { return o.Email }
 
 func (o Owner) TwoFactorCredentials() *auth.TwoFactorCredentials {
 	if o.Secret == nil {
 		return nil
 	}
 
 	return &o.Secret.Value
 }
 
 func main() {
 	laravel.Run(laravel.Options{
 		Routes: laravel.Routes{Web: routes},
 		Middleware: func(m *laravel.Middleware, _ *config.Config) {
 			m.Web.Append(auth.Session[Owner]{})
 		},
 	})
 }
 
 func routes(route *routing.Router, _ *config.Config) {
 	route.Get("/challenge", challenge).Name("two-factor.challenge")
 	route.Post("/two-factor/confirm", confirm)
 }
 
 func confirm(r *web.Request) *web.Response {
 	if err := auth.ConfirmTwoFactor(r, r.FormValue("code")); err != nil {
 		return web.Fail(err)
 	}
 
 	return web.Text("Done")
 }
```

</td>
<td>❌ <code>main.Owner needs a two_factor column (give its field Secret the tag db:"two_factor")</code>. A field called <code>TwoFactor</code> needs no tag</td>
</tr>
</tbody>
</table>

`auth` looks only at the fields of the user type itself. For one in a struct that the type embeds, the report asks to move it, though the table has the column.

### authuser

`auth.User`, `r.User`, and the functions that check an ability for the logged-in user take any type. A guard, which is what `auth.Session`, `auth.Via`, and `auth.WithUser` give a request, logs in only an `auth.Authenticatable`. The compiler holds those three to it, but not the code that reads the user. So the usual mistake is a user model whose auth methods have pointer receivers, or an ability of something other than a user. The fix is to ask for the type that the route's guard logs in, with `auth.Session` or `auth.Via`, here `Member`. When the other type is meant to log in, give it the methods of `auth.Authenticatable` with value receivers, and give its route a guard of its own.

Such a read panics each time, for a guest too. The framework says one thing on a route without a guard, such as `web: GET /teams has no authentication for models.Team`, and another on one with a guard, such as `web: GET /teams logs in models.User, not models.Team`. Neither says that no guard can help, so the report is in the linter's own words.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Customer struct {
 	ID       int64
 	Password string
 }

-func (c *Customer) AuthIdentifier() string {
+func (c Customer) AuthIdentifier() string {
 	return strconv.FormatInt(c.ID, 10)
 }
-func (c *Customer) AuthPassword() string      { return c.Password }
-func (c *Customer) AuthRememberToken() string { return "" }
+func (c Customer) AuthPassword() string      { return c.Password }
+func (c Customer) AuthRememberToken() string { return "" }

 customer := r.User[Customer]()
 _ = customer
```

</td>
<td>❌ <code>Request.User[requests.Customer] panics on every call, since its auth methods have pointer receivers: give them value receivers</code>. The route's guard has to log in a <code>Customer</code> then, as <code>auth.Session[Customer]</code> does, and not a <code>*Customer</code></td>
</tr>
<tr>
<td>

```diff
-func ManageTeam(member *Member) auth.Ability[Team] {
-	return func(_ context.Context, team *Team) error {
+func ManageTeam(team *Team) auth.Ability[Member] {
+	return func(_ context.Context, member *Member) error {
 		return auth.Allow(member.ID == team.OwnerID)
 	}
 }

-if err := auth.Authorize(r, ManageTeam(member)); err != nil {
+if err := auth.Authorize(r, ManageTeam(team)); err != nil {
 	return
 }
```

</td>
<td>❌ <code>auth.Authorize[requests.Team] panics on every call, since a requests.Team can't log in: pass an ability of the type that auth.Session or auth.Via logs in, and check there what this user may do</code>. <code>auth.Can</code> and the <code>Allowed</code> method of an ability are read too</td>
</tr>
<tr>
<td>

```diff
-user := auth.User[any](ctx)
+user := auth.User[Member](ctx)
 _ = user
```

</td>
<td>❌ <code>auth.User[interface {}] panics on every call, since an interface {} can't log in: read the user as the type that auth.Session or auth.Via logs in</code>. The framework compares the types, so an interface isn't the type of any user</td>
</tr>
<tr>
<td>

```diff
 type Clerk struct{ Member }

-func (c Clerk) AuthIdentifier() int64 { return c.ID }
+func (c Clerk) AuthIdentifier() string {
+	return strconv.FormatInt(c.ID, 10)
+}

 clerk := auth.User[Clerk](ctx)
 _ = clerk
```

</td>
<td>❌ <code>auth.User[requests.Clerk] panics on every call, since its AuthIdentifier method has the wrong signature: declare it as AuthIdentifier() string</code>. Here the guard logs in a <code>Clerk</code>. Where it logs in a <code>Member</code>, read a <code>Member</code>. Don't add a second guard for the same table: every member could then be a <code>Clerk</code></td>
</tr>
<tr>
<td>

```diff
 channel.Private("teams.{team}",
-	func(r *web.Request, team *Team) (bool, error) {
-		return strconv.FormatInt(team.ID, 10) ==
-			r.PathValue("team"), nil
+	func(r *web.Request, member *Member) (bool, error) {
+		team, err := model.FromRoute[Team](r)
+
+		return err == nil && team.OwnerID == member.ID, err
 	})
```

</td>
<td>❌ <code>Channels.Private[requests.Team] panics on every subscription, since a requests.Team can't log in: declare the callback's second parameter as a pointer to the type that auth.Session or auth.Via logs in, and check there that this user may join</code>. The team is in the channel's name. Don't change only the type: the old code would then compare a member's ID with a team's, and let member 7 join <code>teams.7</code>. <code>Channels.Presence</code> is read too</td>
</tr>
</tbody>
</table>

A type that the guard logs in needs three methods. What they return decides who is logged in:

| Method | Returns | When it doesn't |
| --- | --- | --- |
| `AuthIdentifier` | The primary key of the user | The session keeps this text, and loads the user by it on the next request. With `""`, `auth.Check` takes the user for a guest. With one text for all, each session loads the same user |
| `AuthPassword` | The hash of the user's password | The session keeps a signature of it. With `""` or a constant, a session and a remember cookie still work after the password has changed |
| `AuthRememberToken` | The user's remember token, or `""` without one | With `""` for all, "remember me" does nothing |

> [!WARNING]
> `auth.AuthorizeFor` and `auth.Allows` check the subject that they are given. They are right when the question is about that subject, such as whether the plan of the route's team allows one more project. They never show who the visitor is, so check the logged-in user as well, with `auth.Authorize`. An ability that asks who may manage the team can pass for every visitor when it is given the team.

A use of such a function that isn't a call, as in `read := auth.User[Team]`, is reported too.

### authresult

A check of `go.laravel.com/auth` stops nothing itself. It gives its caller an error or an answer, and the caller has to stop. When the caller drops the result, the code after the check runs for everyone. Nothing says so: the program compiles, the page works for those who may see it, and only a test with a user who may not would show it.

`auth.Can` and `auth.Allows` have a trap of their own. Their error is nil for a user who may not, so code that reads only the error lets everyone in. `auth.Validate` and `auth.ValidateResetToken` have it too: for a wrong password or token, both the user and the error are nil.

The framework gives no message, so the report is in the linter's own words. In the examples, `UpdateTeam` is a policy function that gives an `auth.Ability[Member]`.

> [!NOTE]
> `auth.Validate` returns no error for a wrong password, which is reported upstream as [#934](https://github.com/laravel/go-framework/issues/934).

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func update(r *web.Request) *web.Response {
-	auth.Authorize(r, UpdateTeam(team))
+	err := auth.Authorize(r, UpdateTeam(team))
+	if err != nil {
+		return web.Fail(err)
+	}

 	return web.Redirect("/teams")
 }
```

</td>
<td>⚠️ <code>auth.Authorize refuses nobody here, since its error is dropped: return web.Fail(err) when its error isn't nil</code>. The same goes for <code>_ = auth.Authorize(…)</code></td>
</tr>
<tr>
<td>

```diff
 func remove(r *web.Request) *web.Response {
-	_, err := auth.Can(r, UpdateTeam(team))
+	err := auth.Authorize(r, UpdateTeam(team))
 	if err != nil {
 		return web.Fail(err)
 	}

 	return web.Redirect("/teams")
 }
```

</td>
<td>⚠️ <code>auth.Can refuses nobody here, since it returns false, not an error, for a user who may not: call auth.Authorize, and stop when it returns an error</code>. The answer of <code>auth.Can</code> is its first result. Its error is for a check that fails itself, as when the database is down</td>
</tr>
<tr>
<td>

```diff
 func confirm(r *web.Request) *web.Response {
-	_, err := auth.Validate[Member](
+	found, err := auth.Validate[Member](
 		r, login, r.Header.Get("X-Password"))
 	if err != nil {
 		return web.Fail(err)
 	}
+	if found == nil {
+		return web.Abort(403)
+	}

 	return web.Redirect("/teams")
 }
```

</td>
<td>⚠️ <code>auth.Validate refuses nobody here, since its user, nil for a wrong password, is dropped: stop when the user is nil</code></td>
</tr>
<tr>
<td>

```diff
 func rename(r *web.Request) *web.Response {
 	err := auth.Authorize(r, UpdateTeam(team))
 	if err != nil {
-		web.Fail(err)
+		return web.Fail(err)
 	}

 	return web.Redirect("/teams")
 }
```

</td>
<td>⚠️ <code>web.Fail refuses nobody here, since its response is dropped: return it</code>. The error is read here, so no other linter sees the mistake</td>
</tr>
<tr>
<td>

```diff
 func LeaveTeam(team *Team) auth.Ability[Member] {
 	return func(_ context.Context, m *Member) error {
 		if m.ID == team.OwnerID {
-			auth.Deny("The owner can't leave.")
+			return auth.Deny("The owner can't leave.")
 		}

 		return nil
 	}
 }
```

</td>
<td>⚠️ <code>auth.Deny refuses nobody here, since its error is dropped: return it</code></td>
</tr>
<tr>
<td>

```diff
 func UnlockBilling(r *web.Request) *web.Response {
-	auth.ConfirmPassword(r, r.FormValue("password"))
+	err := auth.ConfirmPassword(r, r.FormValue("password"))
+	if err != nil {
+		return web.Fail(err)
+	}

 	return web.Redirect("/billing")
 }
```

</td>
<td>⚠️ <code>auth.ConfirmPassword refuses nobody here, since its error is dropped: return web.Fail(err) when its error isn't nil</code></td>
</tr>
</tbody>
</table>

These functions are read:

| Functions | What the code has to do with the result |
| --- | --- |
| `auth.Authorize`, `auth.AuthorizeFor`, `auth.Authenticated`, and `auth.Allow` | Return the error when it isn't nil, in a handler with `web.Fail` |
| `auth.ConfirmPassword`, `auth.LogoutOtherDevices`, `auth.CompleteTwoFactorChallenge`, `auth.ConfirmTwoFactor`, and `auth.VerifyTwoFactor` | The same. Each does nothing for a wrong password or code but return the error. An `auth.ConfirmPassword` after an `auth.Attempt` whose error is kept has no report, since the login has checked the password |
| `auth.LoginWithTwoFactor` | The same. For a user with two-factor login it logs nobody in, and returns the error that leads to the page for the code |
| `urls.Verify`, and `Verify` of a `urls.Generator` | The same. For a link that was changed or has expired, the error has the status 403 |
| `auth.Can`, `auth.Allows`, and the `Allowed` method of an ability | Stop when the answer is false |
| `auth.Validate` and `auth.ValidateResetToken` | Stop when the user is nil |
| `auth.CheckPassword`, `r.HasValidSignature`, `auth.TokenCan`, `auth.TokenCanFor`, and the `Can` method of an `auth.PersonalAccessToken` | Stop when the answer is false |
| `web.Fail`, `web.Abort`, `web.Abortf`, `web.Invalid`, and `web.InvalidErrors` | Return the response |
| `web.Redirect`, `web.RedirectRoute`, and `web.Back`, also with methods after them, as in `web.Back().WithInput()` | Return the response. The report says that the call does nothing, since a redirect needn't be a refusal |
| `auth.Deny`, `auth.DenyAsNotFound`, `auth.DenyWithStatus`, and `web.Errorf` | Return the error |

> [!IMPORTANT]
> `return auth.Allow(…)` ends the ability with this one answer. When other conditions follow, return only an error, as in `if err := auth.Allow(…); err != nil { return err }`. Else the ability never comes to the others.

An ability that is checked only for what it does itself, such as writing an audit log, is reported too: the check still refuses nobody.

The report names no fix when a `return` at that place wouldn't stop the code that the check is for: in a function literal without a result, and after `go` and `defer`.

#### A check of scopes that names none

`auth.RequireScopes` asks for each scope that it names, so without a name it asks for none. `auth.RequireAnyScope` asks for one of those that it names, so without a name nothing passes, not even a token with every scope. In the examples, `route` is a `*routing.Router`, and `orders` is a handler.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func routes(route *routing.Router) {
-	route.Get("/orders", orders).Middleware(auth.RequireScopes())
+	route.Get("/orders", orders).Middleware(
+		auth.RequireScopes("orders:read"),
+	)
 }
```

</td>
<td>⚠️ <code>auth.RequireScopes() refuses no token, since it names no scope: name the scopes that a token needs</code></td>
</tr>
<tr>
<td>

```diff
 func routes(route *routing.Router) {
-	route.Get("/orders", orders).Middleware(auth.RequireAnyScope())
+	route.Get("/orders", orders).Middleware(
+		auth.RequireAnyScope("orders:read", "orders:write"),
+	)
 }
```

</td>
<td>❌ <code>auth.RequireAnyScope() refuses everyone, since it names no scope: name the scopes, any of which is enough</code></td>
</tr>
</tbody>
</table>

When the route only needs a logged-in user, use `auth.Authenticate{}` instead.

#### A token that can't be revoked

An `auth.PersonalAccessToken` keeps the ID that `Revoke` deletes in a field that only the framework sets. So the `Revoke` of a token that the code wrote itself always fails, whatever its `ID` is, and the token still works. The report is in the framework's words.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func revoke(ctx context.Context, member *Member, id int64) error {
-	token := auth.PersonalAccessToken{ID: id}
+	token, err := auth.FindToken(ctx, member, id)
+	if err != nil || token == nil {
+		return err
+	}
 
 	return token.Revoke(ctx)
 }
```

</td>
<td>❌ <code>load the token with auth.FindToken before revoking it</code>. <code>FindToken</code> gives a nil token when the user has none with the ID</td>
</tr>
</tbody>
</table>

### authconfig

An application is set up with guards and with user providers, and `auth` takes one of each. In the examples, `Clerk` and `Staff` are user types, `clerks` embeds `auth.ModelUsers[Clerk]`, and `lookups` is an `auth.Users[Verified]` without `MarkEmailAsVerified`.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func main() {
 	laravel.Run(laravel.Options{
 		Middleware: func(m *laravel.Middleware, _ *config.Config) {
-			m.Web.Append(auth.Session[Clerk]{}, auth.Session[Staff]{})
+			m.Web.Append(auth.Session[Clerk]{})
 		},
 	})
 }
```

</td>
<td>❌ <code>auth.Session[main.Clerk] logs no one in on m.Web, since the auth.Session[main.Staff] after it replaces it: keep one of them</code>. Code that reads or logs in a <code>Clerk</code> panics. A request has one guard, and both read one key of the session. The function that <code>Options.Middleware</code> names, and the list of a route's <code>Middleware</code>, are read. For a function of another package, the report is at its name in the options</td>
</tr>
<tr>
<td>

```diff
 func main() {
 	laravel.Run(laravel.Options{Users: []laravel.UserProvider{
 		laravel.Users[Clerk](clerks{}),
-		laravel.Users[Clerk](auth.ModelUsers[Clerk]{}),
 	}})
 }
```

</td>
<td>❌ <code>Options.Users has two for main.Clerk, main.clerks and auth.ModelUsers[main.Clerk]: keep one</code>. <code>laravel.New</code> returns this error, so the application doesn't start</td>
</tr>
<tr>
<td>

```diff
 func main() {
 	laravel.Run(laravel.Options{
 		Middleware: func(m *laravel.Middleware, _ *config.Config) {
 			m.Tokens = true
-			m.Web.Append(auth.Session[Clerk]{}, auth.Session[Staff]{})
+			m.Web.Append(auth.Session[Clerk]{})
 		},
 	})
 }
```

</td>
<td>❌ <code>API authentication needs a single auth.Session in the web middleware group (keep one of them)</code>. With <code>m.Tokens</code> or <code>m.StatefulAPI</code>, the API routes log in the users of that guard, so <code>laravel.New</code> returns this error for two, also for two of one user type. The report has these words when the function sets one of the two to <code>true</code>, whatever the configuration is</td>
</tr>
</tbody>
</table>

#### A provider that can't store a verification

`auth.VerifyEmail` stores the verification with the provider of the user type. A provider of `laravel.Options.Users` that has no `MarkEmailAsVerified` can't, and `VerifyEmail` returns an error for each user. The report is in package `main`, when a route of the program is certain to run the function that calls `VerifyEmail`. It is at the provider, or, when another package has the options, at the `main` function, with the place of the provider.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-type verifiedUsers struct{ lookups }
+type verifiedUsers struct{ auth.ModelUsers[Verified] }
 
 func main() {
 	laravel.Run(laravel.Options{
 		Middleware: func(m *laravel.Middleware, _ *config.Config) {
 			m.Web.Append(auth.Session[Verified]{})
 		},
 		Routes: laravel.Routes{Web: routes},
 		Users: []laravel.UserProvider{
 			laravel.Users[Verified](verifiedUsers{}),
 		},
 	})
 }
 
 func routes(route *routing.Router, _ *config.Config) {
 	route.Get("/email/verify/{id}/{hash}", verify).
 		Name("verification.verify")
 }
 
 func verify(r *web.Request) *web.Response {
 	if _, err := auth.VerifyEmail[Verified](r); err != nil {
 		return web.Fail(err)
 	}
 
 	return web.Text("Thanks")
 }
```

</td>
<td>❌ <code>VerifyEmail stores the verification with the application's Users, but main.verifiedUsers has no MarkEmailAsVerified method: add one, or embed auth.ModelUsers</code>. The error is what <code>auth.VerifyEmail</code> returns for every user who follows the link</td>
</tr>
</tbody>
</table>

#### Two-factor methods on the pointer

`auth` reads the user as a value, as in `auth.Session[User]`, and asks it for `TwoFactorCredentials` and `TwoFactorAccount`. It doesn't find one that has a pointer receiver. Then `auth.EnableTwoFactor` returns an error for each user. Worse, `auth.Attempt` logs a user in without a code, though the row has credentials, and no error says so. The report is in our words, at each such method, and one is as bad as two.

> [!NOTE]
> `auth.Attempt` logs such a user in without a code and without an error, which is reported upstream as [#1048](https://github.com/laravel/go-framework/issues/1048).

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
-func (s *Subscriber) TwoFactorCredentials() *auth.TwoFactorCredentials {
+func (s Subscriber) TwoFactorCredentials() *auth.TwoFactorCredentials {
 	if s.TwoFactor == nil {
 		return nil
 	}
 
 	return &s.TwoFactor.Value
 }
 
 func (s Subscriber) TwoFactorAccount() string { return s.Email }
```

</td>
<td>❌ <code>auth.EnableTwoFactor fails for a main.Subscriber, and its logins never ask for a code, since its TwoFactorCredentials method has a pointer receiver and the user is a value: give the method a value receiver</code></td>
</tr>
</tbody>
</table>

Once both have a value receiver, the application needs a route called `two-factor.challenge`, and doesn't start without one.

#### A social provider that Laravel refuses

A package adds a social login provider with `SocialProvider` of its `laravel.Registrar`, and an application with `laravel.Options.SocialProviders`. `laravel.New` returns an error for a package's provider with an empty name, without a `User` function, or with the name of one of Laravel's: `google`, `github`, or `microsoft`. The application's `Options.Register` may replace those, so such a name is reported only when a value of the type is listed in `laravel.Options.Packages`, or given to the `Packages` method of a `laravel.Registrar`. When another package has the list, the report is there, and says where the name is. The reports are in the framework's words.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 type Enterprise struct{}

 func (Enterprise) Register(app *laravel.Registrar) error {
-	app.SocialProvider("github", social.OAuth2{
+	app.SocialProvider("github-enterprise", social.OAuth2{
 		User: social.UserInfo("https://git.example.com/userinfo"),
 	})

 	return nil
 }

 _ = laravel.Options{Packages: []laravel.Package{Enterprise{}}}
```

</td>
<td>❌ <code>the social provider name "github" is Laravel's: give the package's provider a name of its own</code></td>
</tr>
<tr>
<td>

```diff
 type Gitlab struct{}

 func (Gitlab) Register(app *laravel.Registrar) error {
 	app.SocialProvider("gitlab", social.OAuth2{
 		ClientID: "laravel",
+		User:     social.UserInfo("https://gitlab.com/oauth/userinfo"),
 	})

 	return nil
 }
```

</td>
<td>❌ <code>the social provider gitlab has no User function: set User, such as to social.UserInfo with the provider's user info URL</code></td>
</tr>
</tbody>
</table>

#### A login with a provider that nothing registers

`social.Redirect` and `social.User` answer a provider that nothing registers with a 404, and say nothing. A name in another case is another provider. The report is in our words, and is made of a program: it reads what every package of the program adds. In package `main`, the report is at the call. For a call in another package, it is at the `main` function, and names the place. Such a call is reported only in a handler that the program is certain to route: a `laravel.Routes` or a `laravel.Registrar` is given the function that registers it, or one that gives its router to that function. The `laravel.Routes` or the `laravel.Registrar` is in package `main`, or the `laravel.Routes` is in the [options that another package returns](#an-application-of-laravel-new) to `laravel.Run`. The options must be [those of a program that answers requests](#an-application-of-laravel-new).

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 _ = laravel.Options{SocialProviders: map[social.Provider]social.OAuth2{
 	"gitlab": {User: social.UserInfo("https://gitlab.com/oauth/userinfo")},
 }}

-_ = social.Redirect(r, "GitLab")
+_ = social.Redirect(r, "gitlab")
```

</td>
<td>❌ <code>social.Redirect answers 404, since no provider has the name "GitLab": write "gitlab"</code></td>
</tr>
</tbody>
</table>

#### Personal access tokens that aren't set up

`auth.CreateToken`, `auth.FindToken`, `auth.Tokens`, and `auth.RevokeAllTokens` return an error in an application that doesn't set `m.Tokens`. With it, only the user type of the `auth.Session` in `m.Web` has tokens, and the four return an error for any other. A call is reported in a function that the [program](#an-application-of-laravel-new) is certain to run for a route. In package `main`, the report is at the call. For a call in another package, it is at the `main` function, and names the place. Without `m.Tokens`, a program has one report, since one line is the fix for all its calls.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func main() {
 	laravel.Run(laravel.Options{
 		Routes: laravel.Routes{Web: routes},
 		Middleware: func(m *laravel.Middleware, _ *config.Config) {
 			m.Web.Append(auth.Session[Staff]{})
+			m.Tokens = true
 		},
 	})
 }

 func routes(route *routing.Router, _ *config.Config) {
 	route.Middleware(auth.Authenticate{}).Post("/tokens", issue)
 }

 func issue(r *web.Request) *web.Response {
 	token, err := auth.CreateToken(r, r.User[Staff](), "phone")
 	if err != nil {
 		return web.Fail(err)
 	}

 	return web.Text(token.PlainText())
 }
```

</td>
<td>❌ <code>enable personal access tokens by setting m.Tokens = true in bootstrap/app.go</code></td>
</tr>
<tr>
<td>

```diff
 func main() {
 	laravel.Run(laravel.Options{
 		Routes: laravel.Routes{API: routes},
 		Middleware: func(m *laravel.Middleware, _ *config.Config) {
-			m.Web.Append(auth.Session[Staff]{})
+			m.Web.Append(auth.Session[Clerk]{})
 			m.Tokens = true
 		},
 	})
 }

 func routes(route *routing.Router, _ *config.Config) {
 	route.Post("/tokens", issue)
 }

 func issue(r *web.Request) *web.Response {
 	clerk, err := auth.Validate[Clerk](r, r.FormValue("email"),
 		r.FormValue("password"))
 	if err != nil {
 		return web.Fail(err)
 	}
 	if clerk == nil {
 		return web.Abort(401)
 	}
 	token, err := auth.CreateToken(r, clerk, "phone")
 	if err != nil {
 		return web.Fail(err)
 	}

 	return web.Text(token.PlainText())
 }
```

</td>
<td>❌ <code>personal access tokens belong to main.Staff, not main.Clerk</code>. An application has tokens for one user type. Users of another type need a guard of your own, with <code>auth.Via</code></td>
</tr>
</tbody>
</table>

#### A login on a route without a session

The routes of `Routes.API` and `Routes.Bare` have no session, unless the application adds one there or sets `m.StatefulAPI`. So `auth.Attempt`, `auth.Login`, `auth.Logout`, `auth.ConfirmPassword`, the functions for two-factor authentication, and the middleware `auth.RequirePassword` fail on them. When the application sets `m.Tokens`, they return an error, and else they panic. `laravel.New` says nothing. The report is where that of [a token](#personal-access-tokens-that-arent-set-up) is. The words in parentheses are ours.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 func main() {
 	laravel.Run(laravel.Options{
-		Routes: laravel.Routes{API: routes},
+		Routes: laravel.Routes{Web: routes},
 		Middleware: func(m *laravel.Middleware, _ *config.Config) {
 			m.Web.Append(auth.Session[Clerk]{})
 			m.Tokens = true
 		},
 	})
 }

 func routes(route *routing.Router, _ *config.Config) {
 	route.Post("/login", login)
 }

 func login(r *web.Request) *web.Response {
 	err := auth.Attempt(r, r.FormValue("email"), r.FormValue("password"),
 		false)
 	if err != nil {
 		return web.Fail(err)
 	}

 	return web.Redirect("/")
 }
```

</td>
<td>❌ <code>Attempt needs a session, but this request uses a request guard or auth.WithUser instead of auth.Session (only the routes of Routes.Web have auth.Session: register it there)</code></td>
</tr>
<tr>
<td>

```diff
 func main() {
 	laravel.Run(laravel.Options{
-		Routes: laravel.Routes{API: routes},
+		Routes: laravel.Routes{Web: routes},
 		Middleware: func(m *laravel.Middleware, _ *config.Config) {
 			m.Web.Append(auth.Session[Clerk]{})
 		},
 	})
 }

 func routes(route *routing.Router, _ *config.Config) {
 	route.Post("/logout", logout)
 }

 func logout(r *web.Request) *web.Response {
 	if err := auth.Logout(r); err != nil {
 		return web.Fail(err)
 	}

 	return web.Redirect("/")
 }
```

</td>
<td>❌ <code>ctx has no authentication: on a route, append auth.Session to the web middleware group, after StartSession, enable personal access tokens with m.Tokens = true, or protect the route with auth.Via; a queued job, a command, and a scheduled task have no logged-in user, so pass one with auth.WithUser(ctx, &user) (only the routes of Routes.Web have auth.Session: register it there)</code></td>
</tr>
</tbody>
</table>

> [!TIP]
> A client without cookies, such as a mobile app, needs no session. Check its password with `auth.Validate`, and answer with a token of `auth.CreateToken`, as in the second example of [personal access tokens](#personal-access-tokens-that-arent-set-up). To log it out, revoke the token.

### userpassword

Laravel for PHP hashes a password that a model casts as `hashed`, and leaves out of JSON what a model names in `$hidden`. Laravel Go does neither: a field is stored as it is, and every exported field is in the JSON. Both mistakes are security holes that no request fails for. A user type is one with the methods of `auth.Authenticatable`, and its password and remember token are the fields that `AuthPassword` and `AuthRememberToken` return.

The framework says nothing about them, so the reports are in the analyzer's own words.

#### A password that isn't hashed

The database gets the password that the visitor typed. Whoever reads the table reads it, and the login fails, since it compares the password with a hash.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 form, err := r.Validate[Join]()
 fmt.Println(err)
+password, err := hash.Make(r, form.Password)
+fmt.Println(err)
 _ = model.Create(r, &Account{
 	Email:    form.Email,
-	Password: form.Password,
+	Password: password,
 })
```

</td>
<td>⚠️ <code>requests.Account.Password is stored in plain text, since nothing hashes it on a write: store what hash.Make(r, form.Password) returns</code></td>
</tr>
<tr>
<td>

```diff
 form, err := r.Bind[Signup]()
 fmt.Println(err)
 account := Account{Email: form.Email}
 if form.Password != "" {
-	account.Password = form.Password
+	account.Password, err = hash.Make(r, form.Password)
+	fmt.Println(err)
 }
 _ = model.Create(r, &account)
```

</td>
<td>⚠️ <code>requests.Account.Password is stored in plain text, since nothing hashes it on a write: store hash.Make of the password when the request has one, and else leave the field alone</code></td>
</tr>
</tbody>
</table>

The second report is for a form whose rules don't require the password, or don't run, as with `Bind`. Keep the check for an empty one: `hash.Make` makes a hash of `""` too, and with that hash in the database, an empty password logs the user in.

#### A response with a secret

A handler that answers with a user sends the password hash and the remember token too, whether with `web.JSON`, `web.Created`, or the props of an Inertia page. Send only what the page shows.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
+type Shown struct {
+	ID   int64
+	Name string
+}
+
 func show(r *web.Request) *web.Response {
 	profile := r.User[Profile]()

-	return web.JSON(profile)
+	return web.JSON(Shown{ID: profile.ID, Name: profile.Name})
 }
```

</td>
<td>⚠️ <code>web.JSON leaks the password hash in requests.Profile.Password, since JSON holds every exported field: send a struct with only the fields that the page needs</code></td>
</tr>
</tbody>
</table>

> [!WARNING]
> The tag `json:"-"` on the field keeps the secret out of every response too, but also out of every input. When a request is read into the same type, as `r.JSON[Profile]()` does, the password is then always empty, and `hash.Make` stores the hash of `""`, so that an empty password logs in. Use the tag only when no request is read into the type.

A value is checked only when the same function shows where it comes from: a read of the framework, such as `model.Find` or the `Get` of a `model.Query`, the logged-in user, or a struct that the function writes with a hash of `hash.Make`. The report needs the value to hold the secret still where it is sent.

### cryptconfig

A `hash.Hasher` takes any number of `Rounds`, and `crypt` any text for a cipher or a key. Each of these returns an error on every run. A key is never shown in a report.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```diff
 hasher := hash.Hasher{
-	Rounds: 2,
+	Rounds: 12,
 }
 _, _ = hasher.Make(login)
```

</td>
<td>❌ <code>crypto/bcrypt: cost 2 is outside allowed inclusive range 4..31</code>. Zero stands for the default of 12</td>
</tr>
<tr>
<td>

```diff
-_, _ = crypt.ParseCipher("aes-256-ctr")
+_, _ = crypt.ParseCipher("aes-256-gcm")
```

</td>
<td>❌ <code>the cipher "aes-256-ctr" isn't supported; supported ciphers are aes-128-cbc, aes-256-cbc, aes-128-gcm, and aes-256-gcm</code></td>
</tr>
<tr>
<td>

```diff
-_, _ = crypt.New("0123456789abcdef", crypt.AES256CBC)
+_, _ = crypt.New(os.Getenv("SIGNING_KEY"), crypt.AES256CBC)
```

</td>
<td>❌ <code>the application encryption key is 16 bytes, but AES-256-CBC needs 32; run `go run . key:generate --force` to replace it (this is the key of the call, not APP_KEY)</code>. The framework's words are those of <code>APP_KEY</code>: don't replace it for this</td>
</tr>
</tbody>
</table>

## When it stays silent

### Silent cases of `modelcolumn`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
func start(options laravel.Options) {
	laravel.Run(options)
}
```

</td>
<td>The options aren't written in the call, or in a function that only returns them, so it isn't known what the program sets up. Neither is it with two calls of <code>laravel.Run</code> or <code>laravel.New</code>, or with a list of <code>Users</code> that another function makes. Nor where <code>main</code> changes the options that <code>bootstrap.Options</code> returns, or where that function does more than return them</td>
</tr>
<tr>
<td>

```go
_ = auth.Session[Member]{Username: "login"}
```

</td>
<td>It isn't in the function that <code>Options.Middleware</code> names. One that is there has no report where <code>Options.Users</code> has a provider for <code>Member</code>, since the <code>Username</code> is then only the form field of a failed login. Nor where no call is certain to look a login up by it: no web route calls <code>auth.Attempt</code>, one may have a guard of <code>auth.Via</code>, a route leaves an <code>auth.Session</code> out with <code>Without</code>, or the program has guards of two user types, or two of <code>Member</code> with two values</td>
</tr>
<tr>
<td>

```go
type Active struct {
	auth.ModelUsers[Member]
}

func (Active) FindForLogin(context.Context, string) (*Member, error) {
	return nil, nil
}

_ = laravel.Users[Member](
	Active{auth.ModelUsers[Member]{Username: "login"}},
)
```

</td>
<td>The type finds the user of a login itself, so <code>Username</code> means what the type makes of it</td>
</tr>
<tr>
<td>

```go
users := auth.ModelUsers[Member]{Username: "login"}
_ = laravel.Users[Member](users)
```

</td>
<td>The value is in a variable, which other code may change. The result of a function isn't read either</td>
</tr>
<tr>
<td>

```go
_, _ = auth.ModelUsers[Member]{
	Username: "login",
}.Find(ctx, "1")
```

</td>
<td>Only <code>FindForLogin</code> reads <code>Username</code></td>
</tr>
<tr>
<td>

```go
_ = laravel.Users[Member](
	auth.ModelUsers[Member]{Username: column},
)
```

</td>
<td>The name isn't a constant</td>
</tr>
<tr>
<td>

```go
_ = laravel.Users[Member](
	auth.ModelUsers[Member]{Username: "profiles.login"},
)
```

</td>
<td>The column is another table's. The framework leaves those to the database</td>
</tr>
<tr>
<td>

```go
func Login[U auth.Authenticatable](ctx context.Context) {
	auth.ModelUsers[U]{Username: "login"}.
		FindForLogin(ctx, "a")
}
```

</td>
<td><code>U</code> is a type parameter, so the model depends on the caller</td>
</tr>
<tr>
<td>

```go
type ownUsers struct{ auth.ModelUsers[Member] }

func (ownUsers) UpdateTwoFactor(
	context.Context, *Member, auth.TwoFactorUpdate,
) (*Member, error) {
	return nil, nil
}
```

</td>
<td>A provider with its own <code>UpdateTwoFactor</code> needs no column <code>two_factor</code></td>
</tr>
</tbody>
</table>

A provider that wraps an `auth.Users` rather than an `auth.ModelUsers` isn't read, and neither is a user type that is a generic instance or a join row.

An empty `Username` means `email`. A user model without an `email` column isn't reported yet.

### Silent cases of `authuser`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
user := r.User[*Member]()
_ = user
```

</td>
<td>This is most often a mistake: a route with <code>auth.Session[Member]</code> panics. But <code>auth.Via</code> can log in a <code>*Member</code> too, so the analyzer needs the whole program to tell</td>
</tr>
<tr>
<td>

```go
type Admin struct{ Member }

admin := auth.User[Admin](ctx)
_ = admin
```

</td>
<td><code>Admin</code> can be logged in. It panics on a route that logs in a <code>Member</code>, which is most often in another package</td>
</tr>
<tr>
<td>

```go
func Current[U any](ctx context.Context) *U {
	return auth.User[U](ctx)
}
```

</td>
<td><code>U</code> is a type parameter, so the type depends on the caller</td>
</tr>
<tr>
<td>

```go
func ManageTeam(owner int64) auth.Ability[Team] {
	return func(_ context.Context, team *Team) error {
		return auth.Allow(team.ID == owner)
	}
}

err := auth.AuthorizeFor(ctx, &Team{ID: 1}, ManageTeam(1))
_ = err
```

</td>
<td><code>auth.AuthorizeFor</code> and <code>auth.Allows</code> are given their subject, and read no guard</td>
</tr>
</tbody>
</table>

An ability that a template checks with `can`, or that is in another interface, isn't read either. Nor is a type whose text in the framework's messages isn't known, such as `Box[struct{ ID int64 }]`, or one declared in a generic function. `middleware.RequireFeature` reads the logged-in user as the scope of its flag, unless `For` gives another, and isn't checked yet. The cases are in [`user.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/auth/user/user.go) and [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/auth/user/unsure.go).

### Silent cases of `authresult`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
func show(r *web.Request) *web.Response {
	ok, _ := auth.Can(r, UpdateTeam(team))

	return web.JSON(ok)
}
```

</td>
<td>The answer is false when the check fails, so the code lets nobody in by mistake</td>
</tr>
<tr>
<td>

```go
func hasGuard(r *web.Request) (has bool) {
	defer func() { has = recover() == nil }()
	auth.Check(r)

	return
}
```

</td>
<td><code>auth.Check</code> panics on a route without a guard, and code calls it to find out. A dropped <code>hash.Check</code> isn't reported either, since a login may call it to take as long for an unknown user</td>
</tr>
<tr>
<td>

```go
func touch(r *web.Request) error {
	err := auth.Authorize(r, UpdateTeam(team))
	err = r.Err()

	return err
}
```

</td>
<td>The error has a name, and is lost later. <code>staticcheck</code> and <code>ineffassign</code> report that</td>
</tr>
<tr>
<td>

```go
func log(r *web.Request) *web.Response {
	err := auth.Authorize(r, UpdateTeam(team))
	if err != nil {
		println(err.Error())
	}

	return web.Redirect("/teams")
}
```

</td>
<td>The code reads the error and goes on, which may be what it is for</td>
</tr>
<tr>
<td>

```go
func routes(route *routing.Router) {
	route.Get("/orders", orders).Without(auth.RequireScopes())
}
```

</td>
<td><code>Without</code> compares types, so a check without a scope stands for each one</td>
</tr>
<tr>
<td>

```go
func revokeAll(ctx context.Context, data []byte) error {
	var token auth.PersonalAccessToken
	if err := json.Unmarshal(data, &token); err != nil {
		return err
	}

	return token.Revoke(ctx)
}
```

</td>
<td>Other code has the address of the token. It is reported only when nothing but its fields and methods are used, and not when it is a parameter, or is assigned again</td>
</tr>
</tbody>
</table>

A test file isn't read, since a test may call a check only to see it panic. Nor is a check that is called through a variable or an interface. A nil check of the user in an `auth.Ability` isn't reported: such an ability never runs for a guest, so the guest is refused, and whether an `auth.GuestAbility` is right depends on who may do it. `auth.WithScopes("orders:*")` isn't reported: it grants that name alone, and no `orders:read`, but the application may check for that very name. The cases are in [`unenforced.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/auth/unenforced/unenforced.go) and [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/auth/unenforced/unsure.go), and in [`scopeless.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/auth/scopeless/scopeless.go) for scopes and [`revoked.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/auth/revoked/revoked.go) for tokens.

### Silent cases of `authconfig`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
func main() {
	laravel.Run(laravel.Options{
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			if cfg.App.Debug {
				m.Web.Append(auth.Session[Clerk]{})
			} else {
				m.Web.Append(auth.Session[Staff]{})
			}
		},
	})
}
```

</td>
<td>Only one of the two runs. Guards in two stacks aren't compared either, nor two with another middleware between them, which may read the user of the first. A function that may take a guard out again is left alone: one that removes, replaces, or prepends one, that assigns a stack, that gives a stack to other code, or that may return early. So is a program that changes <code>Options.Middleware</code> later</td>
</tr>
<tr>
<td>

```go
func main() {
	users := []laravel.UserProvider{
		laravel.Users[Clerk](clerks{}),
		laravel.Users[Clerk](clerks{}),
	}
	laravel.Run(laravel.Options{Users: users[:1]})
}
```

</td>
<td>Only a list that is written as <code>Users</code> is read</td>
</tr>
<tr>
<td>

```go
_ = laravel.Options{Register: func(app *laravel.Registrar) error {
	app.SocialProvider("github", social.OAuth2{
		User: social.UserInfo("https://git.example.com/userinfo"),
	})

	return nil
}}
```

</td>
<td>The application may replace Laravel's providers</td>
</tr>
<tr>
<td>

```go
type Enterprise struct{ Replace bool }

func (e Enterprise) Register(app *laravel.Registrar) error {
	if e.Replace {
		app.SocialProvider("github", social.OAuth2{
			User: social.UserInfo("https://git.example.com/userinfo"),
		})
	}

	return nil
}

_ = laravel.Options{Packages: []laravel.Package{Enterprise{}}}
```

</td>
<td>A type may be a package and the application's <code>Options.Register</code>, and ask which it is. So a name of Laravel's is read only in a statement of the method itself, after none that may return. Nor is a type read that isn't seen in a list of packages, such as one that is only given as <code>Options.Register</code></td>
</tr>
<tr>
<td>

```go
name := social.Provider(r.PathValue("provider"))
_ = social.Redirect(r, name)
```

</td>
<td>The name isn't a constant, and a name that nothing registers gets the 404 that it should</td>
</tr>
<tr>
<td>

```go
const provider = ""

if provider != "" {
	_ = social.Redirect(r, provider)
}
```

</td>
<td>An empty constant with a name may have a value in another build, and code asks first. The same holds for the name that <code>SocialProvider</code> is given</td>
</tr>
<tr>
<td>

```go
_ = laravel.Options{SocialProviders: nil}

_ = social.Redirect(r, "gitlab")
```

</td>
<td>Only a program is read whole, and this is no package <code>main</code>. A login of a package that a program imports isn't reported when package <code>main</code> isn't seen to route its handler: a worker may import the handlers of the web program, or have its routes only for the URLs in its mails. That leaves out a handler whose routes another package gives the application, one that has its route in an <code>if</code>, options that a variable holds, and a login in a function that a handler calls. Nor is a program read that makes no <code>laravel.Options</code>, or that may add a provider whose name the analyzer can't see: a name that isn't a constant, a map that a function makes or that is written to, or <code>SocialProvider</code> as a value or through an interface</td>
</tr>
<tr>
<td>

```go
type Reader struct{ ID int64 }

func (*Reader) TwoFactorCredentials() *auth.TwoFactorCredentials {
	return nil
}

func (*Reader) TwoFactorAccount() string { return "" }
```

</td>
<td><code>Reader</code> is no user type, since it has no <code>AuthIdentifier</code>. Nor is a type reported whose methods have another signature, or that has only one of the two</td>
</tr>
</tbody>
</table>

A call that needs personal access tokens or a session is reported only in a program that is read whole. These have no report:

- a program that names `m.Tokens` anywhere, such as in `m.Tokens = cfg.App.Debug`, has none for tokens that are off. So has one that a package sets it for
- a program that names `auth.Session` anywhere but in one `m.Web.Append`, that names `m.StatefulAPI`, or that reads `m.Web`, as a loop over it does, has none for a session. A route may get one there
- a handler that a web route has too, or that the program also uses in another way
- a call behind a condition that the configuration, a feature flag, a variable of a package, or a function of the program decides. So is one after an `if` of that kind that returns
- a call in a function that a handler calls, in a job, in a command, or in a test
- any call of a program that starts a second application, or that imports a package that starts one, since the call may be for that

The cases are in [`lacking`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/auth/lacking), and each of its other programs shows one of these.

`VerifyEmail` isn't reported where the provider is given as an interface, nor where the program is one that these checks can't read, as for [`modelcolumn`](#silent-cases-of-modelcolumn).

The cases of the two-factor methods are in [`enrolling`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/auth/enrolling).

### Silent cases of `userpassword`

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
form, err := r.Bind[Signup]()
fmt.Println(err)
form.Password, err = hash.Make(r, form.Password)
fmt.Println(err)
_ = model.Create(r, &Account{Password: form.Password})
```

</td>
<td>The form holds the hash by then.</td>
</tr>
<tr>
<td>

```go
form, err := r.Bind[Signup]()
fmt.Println(err)
account := Account{Password: form.Password}
prepare(&account)
_ = model.Create(r, &account)
```

</td>
<td>A function that gets the address of the model may hash the password.</td>
</tr>
<tr>
<td>

```go
account := Account{Password: "imported"}
_ = model.Create(r, &account)
```

</td>
<td>The password doesn't come from a form of the function.</td>
</tr>
<tr>
<td>

```go
account := Account{}
_ = web.JSON(account.Email)
```

</td>
<td>The response holds only the fields that it is given.</td>
</tr>
<tr>
<td>

```go
accounts, err := model.Query[Account]().
	Select("id", "email").
	Get[Account](r)
fmt.Println(err)
_ = web.JSON(accounts)
```

</td>
<td>The query selects its columns, so the secret may be empty.</td>
</tr>
<tr>
<td>

```go
_ = web.JSON(find(r))
```

</td>
<td>A function of the program gives the user, and may empty the secret first.</td>
</tr>
<tr>
<td>

```go
profile := r.User[Profile]()
prepareProfile(profile)
_ = web.JSON(profile)
```

</td>
<td>A function that gets the user may empty its secrets.</td>
</tr>
<tr>
<td>

```go
profile := r.User[Profile]()
if profile.Password == "" {
	_ = web.JSON(profile)
}
```

</td>
<td>The code asks whether the secret is empty, so it may send only a profile without one.</td>
</tr>
<tr>
<td>

```go
column := r.FormValue("missing")
profiles, err := model.Query[Profile]().WhereEq(column, "").Get(r)
fmt.Println(err)
_ = web.JSON(profiles)
```

</td>
<td>The query may ask for the profiles without the secret.</td>
</tr>
<tr>
<td>

```go
form, err := r.Bind[Imported]()
fmt.Println(err)
_ = model.Create(r, &Account{Password: form.PasswordHash})
```

</td>
<td>The name of the field says that it holds a hash.</td>
</tr>
<tr>
<td>

```go
form, err := r.Bind[Signup]()
fmt.Println(err)
if strings.HasPrefix(form.Password, "$2") {
	_ = model.Create(r, &Account{Password: form.Password})
}
```

</td>
<td>The code asks more of the password than whether it is empty, so it may be a hash.</td>
</tr>
</tbody>
</table>

A model with a `Creating` or an `Updating` method has no report on its writes, since the method may hash. Only `model.Create` and `model.Save` are read, and a password that `model.Update` sets isn't checked. A write has no report when a later `model.Update` of the model may set the password: only values written out there, with constant keys that don't name its column, leave the report. A field whose Go or JSON name has `hash`, `digest`, or `encrypt` in it has none either, nor has one with a rule that a hash may be meant to pass, such as `rule.StartsWith`, or a form or a function that is named for an import or a migration. A form is one that the same function reads, with `Validate`, `Bind`, `JSON`, `Query`, or a call like them. A form in a pointer that another name may have, such as `p := &form`, isn't checked. Nor is one with an `UnmarshalJSON`, `UnmarshalJSONFrom`, or `UnmarshalText` of its own that `JSON` or `JSONInto` reads, since the method may hash. `Bind` and `Validate` don't call it, so they are.

A response isn't checked where its value comes from a parameter, another function, a query with selected columns, or a query that a function of yours gets or gives, such as a scope, which may filter the rows, where the type is an interface or writes its own JSON, or where the function changes the value, or gives its address to a function of the program. Nor is a relationship of a model, so a secret that a loaded relationship holds is missed. Nor is the logged-in user where the package, or one that it imports, gives `auth.Via`, `Or`, or `auth.WithUser` a user that may lack the secret, such as one made of the claims of a token. A guard in any other package isn't seen. The cases are in [`password`](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/auth/password).

### Silent cases of `cryptconfig`

A test has no report, since it may give a setting to see it refused.

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
rounds := len(login)
_, _ = hash.Hasher{Rounds: rounds}.Make(login)
```

</td>
<td>The rounds aren't a constant</td>
</tr>
<tr>
<td>

```go
const rounds = 2

if rounds >= hash.MinRounds {
	_, _ = hash.Hasher{Rounds: rounds}.Make(login)
}
```

</td>
<td>A constant with a name may have another value in another build, and code may compare it first. So the rounds are read only when they are a number, and an empty key, or an empty name of a cipher, only when it is written out</td>
</tr>
<tr>
<td>

```go
hasher := hash.Hasher{Rounds: 2}
hasher.Rounds = 12
_, _ = hasher.Make(login)
```

</td>
<td>The Hasher is changed after it is made. Only a literal, or a variable of the function that only calls methods, is read</td>
</tr>
<tr>
<td>

```go
_, _ = crypt.New(os.Getenv("SIGNING_KEY"), crypt.AES256CBC)
```

</td>
<td>The key isn't a constant</td>
</tr>
<tr>
<td>

```go
_, _ = crypt.ParseCipher("base64:c2hvcnQ=")
```

</td>
<td>A text that may be a key in the place of a name isn't shown</td>
</tr>
</tbody>
</table>

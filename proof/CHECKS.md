# How the reports are checked

This is for those who change an analyzer. The [README](../README.md) and the [docs pages](../docs) say what is reported.

A new check adds its row to the tables here, and its cases to the part of its page.

## Every report

A report is a panic that the framework would raise, or a fixed error that it would return. It is in the framework's own words. For a migration file that isn't in `All`, it is the warning of `migrate:status`. Where an analyzer can't be sure, it says nothing.

An analyzer may add to the framework's words, which stay whole before it:

| What it adds | When | Example |
| --- | --- | --- |
| A hint, in parentheses at the end | The framework's words don't show what to change | `no channel sends *sms.Text: … (remove the &: a channel sends sms.Text)` |
| A near name, in parentheses at the end | A name is close to one that exists | `(did you mean "title"?)` |
| The place of the call | `routeurl` reports a call in another package at the route | `, in the call at app/handlers/comments/comments.go:3` |

Some analyzers use other words:

| Analyzer | Why |
| --- | --- |
| `droppedresult` | The framework ignores the call, without a message |
| `logattr` | The framework names the value `!BADKEY`, without a message |
| `middlewareexclusion` | The framework runs the middleware as it did, without a message |
| `middlewareexclusion`, on checks of scopes | The framework takes off each check, without a message |
| `authresult`, on a check without a scope | The framework lets the token in, or refuses each with the words for a missing scope |
| `webresponse`, on a new token | The response is a 200 without the text of the token |
| `modelwrite` | The framework writes nothing, writes what the request says, or removes the row, without a message |
| `queuejob`, on debounced jobs and on reads of the user and of a token's scopes | The queue removes the job, or the read gives nothing or false, without a message |
| `dateformat` | Go writes the layout, without a message |
| `queuejob`, on options that do nothing | The queue doesn't read them, without a message |
| `sessionvalue` | The assertion gives a zero value, and the comparison is false, without a message |
| `queuejob` on dispatches, releases, and callbacks, and `workflow` on starts | The framework ignores the release without a message there, or its message depends on what the application lists |
| `workflow`, on tags | The framework ignores the tag, without a message |
| `workflow`, on a link that expires within a second | The framework says so to the visitor, not where the link is made |
| `workflow`, on mail and texts outside a step | They are sent twice, without a message |
| `event`, on `BroadcastOn`, `AtDispatch`, `ShouldQueue`, and listeners | The framework ignores the method or the listener, without a message |
| `queuemessage` | The framework ignores the delay, the queue, the tries, and the waits of a single try, without a message |
| `slackaction` | The framework logs a warning, and only when someone clicks. It ignores a `JobOptions` without a message |
| `dbnotfound` | The framework says nothing: the code for a missing row doesn't run |
| `webresponse`, on a status | The framework answers with a 500, without a message |
| `rawinput` | The framework takes the text as it is, without a message |
| `routetable`, on a second fallback and on `routing.In` without values | The application boots, and nothing says why the route answers nothing |
| `cachelock` | The framework takes a release by another owner without a message |
| `redisclient` | The error of go-redis doesn't say who closed the client |
| `durationunit` | The framework takes the nanoseconds as they are, mostly without a message |
| `routetable`, on a route outside its group | The route answers without the group's middleware, and nothing says so |
| `routeurl`, on a signed link that nothing checks | The route answers the changed link, without a message |
| `routetable`, on a parameter that a handler reads | The handler gets an empty text or a 404, without a message |
| `consolecommand` | The framework ignores the `Many`, or fills a copy of the command, without a message. A method that stops the boot is in our words when the package doesn't show the command's name and the list that it is in, which the framework's message has |
| `schedule`, on a task that never runs and on a program of `Exec` | The framework says nothing at the boot. The task is never due, or its program is never found, which only a run shows |
| `schedule`, on a task that is due at other times than its chain reads | The scheduler takes the chain as it is, without a message. Only a run shows when the task is due |
| `workflow`, on an operation of another goroutine | `Handle` returns, and the run is completed, without a message |
| `droppedresult`, on a memoized function | The value is computed again, without a message |
| `sharedwrite` | The other requests read what was written, or what was cached for one visitor, without a message |
| `consolemarkup` | The framework prints the tag, without a message |
| `broadcastchannel`, on parameters, encrypted channels, and channels that come too late | The log doesn't say what is wrong with the pattern or the callback, and another callback may let the user in |
| `validationrule`, on rules that always or never fail | The framework doesn't say what is wrong with the rule |
| `authuser` | The message depends on the route's guard |
| `authresult`, and `webform` on a form that is only bound | The framework lets everyone in, without a message |
| `authconfig`, on two guards of one stack | The framework takes the later guard without a message. When the application sets `Tokens` or `StatefulAPI`, the boot stops, and the report has its words |
| `userpassword` | The framework stores the password as it is, and sends the hash, without a message |
| `authconfig`, on a login with a provider that nothing registers | The framework answers 404, without a message |
| `authconfig`, on two-factor methods of a pointer | The framework logs the user in without a code and without a message, and has an error only for a user who turns two-factor authentication on |
| `middlewarestack`, on a second middleware | The framework runs both middleware, without a message |
| `corsorigin` | The framework answers the other site with the headers that let it read, without a message |
| `httpresult` | The request returns no error for a status such as 500 |
| `storagepath`, on an upload under its visitor's name | The framework overwrites the file, without a message |
| `inertiapage`, on functions, scroll props, and empty schema values, and `jsontype` | The message varies |
| `backgroundctx`, on a request or a canceled context | The error, `context canceled`, doesn't tell what is wrong |
| `dbquery`, on a slice for `in (?)` | The message is each driver's, and the query may run |
| `dbquery`, on a name of `LockOnly` | The message is each database's |
| `dbmigrate`, on a column's place, on `Online`, and on seeders | The message is each database's, or the framework skips the seeder without one |
| `searchmodel`, on a parameter that is no struct | The framework panics, and doesn't name the method |
| `searchmodel`, on a `SearchIndexed` that a search ignores, and `searchquery`, on a limit | The framework ignores the method or the limit, without a message |
| `searchquery`, on a filter option | The engine gets the option in the place of the conditions, without a message |
| `dbtransaction` | The framework says nothing. The words are txbypass's |

> [!NOTE]
> `routeurl` and `schedule` can't always see that a function is given to Laravel. They take its shape as the sign.

These checks keep the reports correct:

| Check | What it shows |
| --- | --- |
| [`analysistest`](https://pkg.go.dev/golang.org/x/tools/go/analysis/analysistest) over [`testdata`](../testdata) | Each analyzer reports exactly the `// want` comments, against the real `go.laravel.com` module |
| The [oracle](#the-oracle), [`testdata/oracle`](../testdata/oracle) | The framework itself does what each report says, and doesn't fail in the words of a report on a case without one |
| Lean proofs, [`proof`](.) | <ul><li>A report is a check that fails. It stays one when the call's other mistakes are fixed.</li><li>With every model readable, every panic of the modeled checks is reported.</li><li>[`INVARIANTS.md`](INVARIANTS.md) lists what each invariant is checked by.</li></ul> |
| The site list, [`SITES.md`](SITES.md) | <ul><li>Every panic and fixed error of the checked packages has a row. It says whether an analyzer reports it, and if not, why not.</li><li>[`internal/sites`](../internal/sites) finds them in the source, and fails on one without a row.</li><li>It also fails on a report in the framework's words that no row has, but for those that `SITES.md` names.</li></ul> |
| Differential tests, `-tags leanmodel` | Lean's copy of a Go algorithm and the Go code give the same answer on generated inputs |
| [`internal/readme`](../internal/readme) | Each example in the README and in the docs pages reports what it shows, the fix that a diff shows has no report, and each report has a label |

> [!NOTE]
> The Lean proofs are about a model of the checks. The differential tests tie Lean's copies of the analyzers' algorithms to the Go code, and the oracle ties the Go code to the framework, case by case. Lean's model of the framework is tied to it only by reading its code.

## The oracle

The oracle runs the cases of the tests against the framework, on SQLite. It leaves out those that it can't run, or where the analyzers are unsure:

| Case | What the framework must do |
| --- | --- |
| With a report in the framework's words | Panic with the whole message, or return it as an error. The oracle takes off the hint, which the `// want` marks, and compares the rest whole |
| Without a report | Not fail with a message that the analyzers report |
| A call that `droppedresult` reports | Change nothing, or, for a memoized function, compute the value again |
| A call that `middlewareexclusion` reports | Run the middleware all the same |
| A `Without` of scopes that `middlewareexclusion` reports | Let a token without a scope in |
| A value that `logattr` reports | Give it the key `!BADKEY`, where a later value may replace it |
| An update that `modelwrite` reports | Return no error, and leave the row with another value than the model has |
| An update of a `Value` that `modelwrite` reports | Empty the column for a request that sends nothing, and keep it when the update is given the `Sometimes` |
| A request that `modelwrite` reports | Store, change, or delete the row whose ID it sends |
| A delete that `modelwrite` reports | Remove the row, though it has a `deleted_at` |
| A dispatch or a start that `queuejob` or `workflow` reports | Fail, whether the application lists the type or not, for the methods of the reports, or with the words of the report |
| A release that `queuejob` reports | Fail the job before it runs again |
| An option that `queuejob` says does nothing | Run the job once, though it fails |
| An `or` that `dbquery` reports | Give a row of another parent |
| A debounced job that `queuejob` reports | Run for one record of two dispatched |
| A read of the user that `queuejob` reports | Give no user in a job that a logged-in user dispatched |
| A layout that `dateformat` reports | Write the layout itself |
| A read of a session value that `sessionvalue` reports | Never hold, in the request that puts the value and in the next |
| A method that `event` says is ignored | Never call it |
| A tag that `workflow` reports | Give the run the model as it was stored, after its row has changed |
| A listener that `event` reports | Never run it |
| A channel that `broadcastchannel` reports in its own words | Refuse the signed-in user of the case, who may subscribe but for the mistake, or ask the callback that the report names |
| A function that `inertiapage` reports | Fail the page on a value of that type |
| A value that `jsontype` reports | Fail to encode or decode it, at the type that the report names, or run without the field |
| A column that `jsontype` says a job lacks | Give the job an empty one, though the row has a value, or empty it in the row |
| A column that `jsontype` says a model from the cache lacks | Read it empty on the second call, or empty it in the row |
| A read that `authuser` reports | Panic without a guard, for a guest, and for a logged-in user |
| A check that `authresult` reports | Go on for a user whom the check refuses |
| A check without a scope that `authresult` reports | Let a token without a scope in, or refuse one with every scope |
| A new token that `webresponse` reports | Send no text of a token |
| A link that `workflow` reports | Answer 403 a second later |
| A guard that `authconfig` says a later one replaces | Not be there when the logged-in user is read as its type, or stop the boot with the words of the report |
| A login that `authconfig` reports | Answer 404 on an application that has the registered providers |
| A user type that `authconfig` reports for its two-factor methods | Log in without a code though it has credentials, and fail to turn two-factor authentication on |
| A body that `mailbody` reports | Be left out of the email that is sent |
| A text that `rawinput` reports | Get out of its place: the database, the shell, or the browser runs what a visitor sends, a message to Slack mentions its channel, or a file outside of the folder is sent |
| A form that `webform` says is never authorized | Read it, and never run its `Authorize` method |
| A lock that `cachelock` reports | Never release it, or let the work run beside the owner |
| A duration that `durationunit` reports for a lock or a value of the cache | End it at once |
| A close that `redisclient` reports | Leave the connection closed for the next command |
| A message that `queuemessage` reports | Send it, and queue none, or fail for good on its first error |
| An action that `slackaction` reports | Not run it on a click, and run it once it is listed, or run it on the default queue and not on that of its `JobOptions` |
| Work that `backgroundctx` reports | Fail when it runs after the response, the commit, or the handler |
| A parameter that `searchmodel` reports in its own words | Panic at the boot |
| A `SearchIndexed` that `searchmodel` says a search ignores | Find a row that the method leaves out |
| A limit that `searchquery` reports | Find more than the limit |
| A filter option that `searchquery` reports | Send the option to the engine, and no condition of the search |
| A slice for `in (?)` that `dbquery` reports | Bind it as one value, which SQLite's driver refuses |
| A name of `LockOnly` that `dbquery` reports | Give PostgreSQL and MySQL a lock of a name that the query gives no table, and pass on SQLite |
| Raw SQL with more values than placeholders that `dbquery` reports | Run on SQLite without an error |
| A query that `dbtransaction` reports | Run it outside its transaction, or refuse it |
| A rule that `validationrule` reports in its own words | Fail every value that the case gives, or pass every one, as the report says |
| A migration that `dbmigrate` says fails on MySQL or PostgreSQL | Pass on SQLite, and give that database the SQL that its manual rules out |
| A seeder that `dbmigrate` reports | Never run it in `db:seed` |
| A migration file that `dbmigrate` reports | Warn of it in `migrate:status`, in the same words |

A call with several mistakes panics at the first. So each other mistake also has a case of its own.

## AI

| Check | What it shows |
| --- | --- |
| [Settings](../testdata/ai/settings) | The oracle runs each case with the fakes of `aitest`. It reads which provider is asked when all are overloaded, and the tables of conversations, after a resumed run too. A case with a report must lose the setting. |
| [Limits](../testdata/ai/limits) | A fake model calls a tool at every step: a run with a report fails with `*ai.TooManyStepsError`, and each without one ends. A fake classification answers with probability 1: a threshold with a report isn't passed. |
| [IDs of a stream](../testdata/ai/threaded) | The oracle serves each stream. The answer of one with a report must not hold the ID, and that of one that ends in `AGUI` must. |
| [Tools of a sub-agent](../testdata/ai/delegated) | A fake parent agent asks each sub-agent, which calls the tool. In a case with a report, the tool must not run, and the parent's call must fail while its run ends without an error. In each without one, the tool must run. |
| [Providers](../testdata/ai/lacking) | The oracle runs each case with fakes that answer for every provider. One with a report must fail in its words, and one without must pass. [Tests](../internal/ai/capability/capability_test.go) read from the framework's source what each provider can do, by the methods of its type. |
| [Types read from text](../testdata/ai/typed/read.go) | The model answers with what the schema asks for, and with a string. A case with a report must refuse both, and each case without one must accept its answers. |
| [Enums](../testdata/ai/typed/typed.go) | The model answers with the values that would set each field. A case with a report must refuse every one of them for the enum, and each case without one must accept one of them. So must the agents of [another package](../testdata/ai/leaving), which it gives another schema. |
| [Streams](../testdata/app/streamed/streamed.go) | The oracle serves each handler. One with a report must send no text, and one without must send the model's. Another test shows that a tool of a stream can't query with a transaction that has ended. |
| [Controls](../mutants) | Each check above fails when a known bug is put in. |

The reports are in our words, since the framework says nothing, or, for an enum, names the answer and not the tag. The invariants are in [`INVARIANTS.md`](INVARIANTS.md), families AI and O.

## Localization

| Check | What it shows |
| --- | --- |
| [Placeholders](../testdata/localization/shop/pages/pages.go) | [The oracle](../testdata/oracle/localization_test.go) writes each text in an application with the same language files. A case with a report must show a placeholder, and the texts that a translation fills must show none in its language. |
| [Language files](../testdata/localization) | Packages without a `lang` folder, or with a file that the framework refuses, have no report (analysistest only). |
| [Controls](../mutants) | Each check above fails when a known bug is put in. |

The reports are in our words, since the framework says nothing. The invariants are in [`INVARIANTS.md`](INVARIANTS.md), family LC.

## Application context

| Check | What it shows |
| --- | --- |
| [The table of functions](../internal/appcontext/table/table.go) | A test makes the table from the framework's source. It follows each function that takes a context through the code, and keeps those that reach the panic in every case. A framework upgrade that changes one fails the test. |
| [Each function of the table](../testdata/oracle/appcontext_table_test.go) | The oracle calls all of them with `t.Context()`. Each must panic, with the name that the table has. |
| [Each receiver](../testdata/oracle/appcontext_unbound_test.go) | [Their table](../internal/appcontext/table/unbound.go) comes from the source too. The oracle calls each function that makes one, each method that gives another, and each method that needs the application, and each must panic with the table's name. |
| [`ViewFuncs` and `CallSeeder`](../testdata/appcontext/startup) | The oracle starts an application with each `ViewFuncs`, and runs each call of `CallSeeder`. Each case with a report must panic with its words, and each case without one must start. |
| [Where contexts come from](../testdata/appcontext) | The oracle runs each case, in a test that has a client of `laraveltest`. Each case with a report must panic with its words, and each case without one must run. |
| [Controls](../mutants) | Each check above fails when a known bug is put in. |

The invariants are in [`INVARIANTS.md`](INVARIANTS.md), family X.

## Application, config and console

| Check | What it shows |
| --- | --- |
| [Background work](../testdata/app/background) | The oracle sends a request to each case, and holds its work until the response is sent. Each work with a report must then fail with `context canceled`, and each without one must pass. |
| [Work after a commit](../testdata/app/outlived) | The oracle commits the transaction of each case. Each work with a report must then fail with the framework's words, and each without one must pass. |
| [Services](../testdata/app/registered) | The oracle builds an application with each case, and asks it for the services. Each with a report must panic with its words. Each without one must not panic. |
| [Services of a plain function](../testdata/app/plainly) | The same, with the report at the `main` function of a program. Then the services are asked for as the type that the application keeps, and registered as the type asked for, and neither must panic. |
| [Prompts](../testdata/app/prompted) | The oracle runs each prompt. One with a report must return the error in the report's words, and one without must not return such an error. |
| [Methods of a command](../testdata/app/misdeclared), and [those](../testdata/app/ignored) whose list the package doesn't show | The oracle builds an application with each command. It must stop with the words of each report, or for the method that a report in our words names, and for no other. |
| [Options](../testdata/app/copied) | The oracle runs each command with an option. `Run` must see its value, unless the option has a report. |
| [Keys and values](../testdata/app/paired) | The oracle gives each case to a context and to a span, and reads their values. Each case with a report must have a `!BADKEY`, and each without one must not. |
| [Memoized functions](../testdata/app/memo) | The oracle asks twice for each value in one unit of work. One with a report must be computed twice, and each other one once. |
| [Writes of a request](../testdata/app/writing) | The oracle serves a request with each case with a report. The next request must see the write. |
| [Markup](../testdata/app/marked) | The oracle prints each text with a report. The tag that the report names must be in what is printed. Three texts without a report must print as they are meant to. |
| [Middleware beside a default one](../testdata/app/loosened) | The oracle sends a request to an application with each case. One with a report must answer as without the setting, and must work as the report says to write it. The reports are in package `main`, so a test runs whole programs as `go vet` does. |
| [Settings that stop the boot](../testdata/oracle/middleware_untrusted_test.go) | `laravel.New` gets each application of [`untrusted.go`](../testdata/app/untrusted/untrusted.go). One with a report must fail with its words, and each of `Clean` must start. |
| [Controls](../mutants) | Each check above fails when a known bug is put in. |

The invariants are in [`INVARIANTS.md`](INVARIANTS.md), families O and M.

[The oracle of the arguments](../testdata/oracle/command_arguments_test.go) runs each command of [`arguments.go`](../testdata/app/arguments/arguments.go) through `App.Call`. One with a report must reject a value that its list allows, and each other one must read what it is given.

## Authentication and authorization

The cases of `modelcolumn` are in [`column.go`](../testdata/auth/column/column.go), which the oracle runs against the framework, and [`unsure.go`](../testdata/auth/column/unsure.go). For each provider, the oracle builds an application and checks a login in a request.

The oracle runs each case of `authuser` in three requests: without a guard, as a guest, and as a logged-in user. One with a report must panic in all three, on the type that the report names. One without a report must not panic when there is a guard. [A test](../internal/auth/usertype/usertype_test.go) holds the list of functions that read the user to the framework's source.

The oracle runs each case of `authresult`, in [`unenforced.go`](../testdata/auth/unenforced/unenforced.go), as a visitor whom the check refuses. The code after a reported check must run. After the change that the report names, it must run for the owner, and not for that visitor, who must get a refusal and no 500.

It runs each route of [`scopeless.go`](../testdata/auth/scopeless/scopeless.go) with tokens of every scope, of one, and of none. It runs each case of [`revoked.go`](../testdata/auth/revoked/revoked.go) with the ID of a token that is there, which must stay.

[The oracle of two-factor authentication](../testdata/oracle/auth_two_factor_test.go) logs each user type of [`enrolling.go`](../testdata/auth/enrolling/enrolling.go) in, with credentials and without. One with a report must get in without a code. It confirms the setup of each program such as [`uncolumned`](../testdata/auth/session/uncolumned/uncolumned.go) with a right code, which must fail with the words of its report.

[The oracle of a program's guards](../testdata/oracle/auth_setup_test.go) builds an application for each case. Each call of [`misspelled`](../testdata/auth/session/misspelled/misspelled.go), [`unmailed`](../testdata/auth/session/unmailed/unmailed.go), [`unkeyed`](../testdata/auth/session/unkeyed/unkeyed.go), [`provided`](../testdata/auth/session/provided/provided.go), and [`named`](../testdata/auth/session/named/named.go) is made through a route of its program, and must panic with the words of the report. A member of `named` must log in once the program has the provider that the hints ask for. Each request to [`mistaken`](../testdata/auth/skeleton/mistaken/bootstrap/app.go), an application as `laravel new` lays one out, must fail with the words of its report, and none to [`right`](../testdata/auth/skeleton/right/bootstrap/app.go) may fail. [A test](../authconfig/skeleton_test.go) runs the auth analyzers together on both, and [another](../internal/auth/setup/setup_test.go) runs them as `go vet` does. The guards of [`stacks`](../testdata/auth/guards/stacks/stacks.go) with a report must leave no guard of the type that it names. `laravel.New` gets each list of [`providers`](../testdata/auth/guards/providers/providers.go), and a user of each type of [`verify`](../testdata/auth/guards/verify/verify.go) follows a verification link.

[The oracle of tokens and sessions](../testdata/oracle/auth_lacking_test.go) sends a request to each route with a report of [`unguarded`](../testdata/auth/lacking/unguarded/unguarded.go) and [`bearer`](../testdata/auth/lacking/bearer/bearer.go), which must fail with the words of its report. Then it sends them to the application that the report asks for, where none may fail. [A test](../internal/auth/lacking/lacking_test.go) holds the functions that need tokens or a session to the framework's source.

The oracle runs each case of `userpassword` on SQLite, and reads what is stored. The text that a request sends must be in the database after each case of [`stored.go`](../testdata/auth/password/stored/stored.go) with a report, and a hash of it after each case that hashes. It serves each case of [`exposed.go`](../testdata/auth/password/exposed/exposed.go): the response of one with a report must hold the hash or the token that the report names, and that of a case in `Clean` neither. It serves the users that the guards of [`claims`](../testdata/auth/password/claims) log in, too: one that a guard makes itself has no secret, and one that it reads whole has those that the report names.

[The oracle of the pages](../testdata/oracle/auth_linked_test.go) boots each application of [`linked`](../testdata/auth/linked/linked.go) and of [`linkedpackage`](../testdata/auth/linked/linkedpackage/linkedpackage.go). Its errors must be exactly the wants of that application. [A test](../internal/route/named/pages_test.go) holds the pages, their parameters, and the words to the framework's source.

[The oracle of social providers](../testdata/oracle/auth_social_test.go) boots an application with each package of [`packaged`](../testdata/auth/social/packaged/packaged.go), and with those that [`enlisted`](../testdata/auth/social/enlisted/enlisted.go) lists and [`replacing`](../testdata/auth/social/replacing/replacing.go) gives as `Options.Register`, and runs each login of [`logins`](../testdata/auth/social/logins/logins.go) in a request, on an application where Laravel's providers have credentials: one with a want in [`added`](../testdata/auth/social/added/added.go) must answer 404, and each other one must not. Tests hold the names of Laravel's providers, the functions that log in, and the words to the framework's source. [Another](../internal/auth/unregistered/unregistered_test.go) runs the analyzer as `go vet` does, on a program that gets a provider through a package that seems to reach no framework.

[The oracle of `cryptconfig`](../testdata/oracle/auth_crypto_test.go) runs each case of [`rounds`](../testdata/auth/rounds/rounds.go) and [`ciphers`](../testdata/auth/ciphers/ciphers.go). One with a report must return the error that it says, and one without must return none. [A test](../internal/auth/setting/setting_test.go) holds the words, the rounds, and the ciphers to the source of the framework and of bcrypt.

## Database

| Check | What it shows |
| --- | --- |
| [Fixtures](../testdata/database) | The oracle builds each query of [`operator.go`](../testdata/database/operator/operator.go), [`list.go`](../testdata/database/list/list.go), [`rows.go`](../testdata/database/rows/rows.go), and [`embedding.go`](../testdata/database/embedding/embedding.go), and asks the framework for its SQL. It runs each query of [`destination.go`](../testdata/database/destination/destination.go) each write of [`write.go`](../testdata/database/write/write.go), and each upsert of [`upserted.go`](../testdata/database/upserted/upserted.go) on an SQLite database in memory, and creates a table there with each column of [`defaults.go`](../testdata/database/defaults/defaults.go). It runs each `Create` and `Alter` of [`blueprint.go`](../testdata/database/blueprint/blueprint.go). It gives a migrator the entries of [`refused.go`](../testdata/database/migration/refused/refused.go), and runs `migrate:status` on the files of [`app`](../testdata/database/migration/app/database/migrations). Each report must be the error, the panic, or the warning, word for word. |
| [Production databases](../testdata/oracle/production_test.go) | Each case of `placed` and `online` must pass on SQLite. The framework then writes its SQL for MySQL and MariaDB, or for PostgreSQL, to a driver that only records it: a case with a report must give a `create table` with a place, or a `create index concurrently` in a transaction, and one without must not. That the databases refuse these comes from their manuals. It reads the lock of each query of [`aliasedlock`](../testdata/database/aliasedlock) in the same way. That PostgreSQL 18.6 and MySQL 26.7.0 refuse one of a name that isn't there was seen on servers, once and by hand. `db:seed` runs each list of `seeded`, and a seeder with a report must not run. |
| [Cursors and slices](../testdata/oracle/cursor_test.go) | The framework runs each case of [`cursor`](../testdata/database/cursor) on a table with two rows: in `db.Transaction`, with `db:seed`, or as a migration. One with a report must fail in its words, and one without must pass. It runs each query of [`bound`](../testdata/database/bound) on SQLite, whose driver must refuse the slice of one with a report. What the drivers of the other databases do comes from reading them. It runs each query of [`surplus.go`](../testdata/database/bound/surplus.go) on SQLite too, which must run also with a report ([`surplus_test.go`](../testdata/oracle/surplus_test.go)), and shows that a surplus value goes to a later `?`. That MySQL and PostgreSQL refuse such a query comes from their drivers' argument count. |
| [Transactions](../testdata/oracle/transaction_test.go) | The framework runs each case of [`transaction`](../testdata/database/transaction) on an SQLite database. A query with a report must run outside the transaction, or be refused, and one without must run inside, but for those that are outside on purpose, or that the analyzer is known to miss. |
| [A missing row](../testdata/oracle/missing_row_test.go) | The oracle runs each case of [`missing.go`](../testdata/database/missing/missing.go) on an empty table. Each query must fail with a `*db.NotFoundError`, and the case must take it for a missing row exactly when it has no report. |
| [Loops that drop a query's error](../testdata/database/iterated) | The oracle runs each case on a database without the table. One with a report must run its body once and give no error, and each fixed one must give the error without running it. |
| [A `Chunk` whose loop changes what it matches](../testdata/database/paged) | The oracle runs each case on five rows, with pages of two. One with a report must leave rows that the loop was to change, and one without must leave none. The loops of [`seen.go`](../testdata/database/paged/seen.go) tell each row that they read, with a second database: one with a report must miss a row, and one without must read all five. The loops of `Missed` there miss one and have no report, since the analyzer can't be sure. |
| Source tests | The operators, what counts as a list or an embedding, what each scan needs, what each method of the query builder adds to a query, which of them join a table, the types that a default takes, the calls that make a blueprint fail, what a migration list needs, which migration files the framework warns of, what a cursor holds, what runs in a transaction, how `db` finds a placeholder, the words, and the functions that take an operator, a list, an embedding, a destination, or raw SQL are read from the framework's source. |

## Events, broadcasting and notifications

[The oracle](../testdata/oracle/event_test.go) sends each notification through an application, with a fake in place of the providers. One with a report must panic in its words, and one without must be sent. [A test](../internal/event/channel/channel_test.go) holds the list of channels to the framework's source.

[Another](../testdata/oracle/event_method_test.go) dispatches each event of the fixtures, compares the errors with the reports, and notes the methods that Laravel calls. It writes a model with each listener, and registers each pattern. [A third](../testdata/oracle/event_subscription_test.go) subscribes a signed-in user to each channel: one with a report must be refused, and one without must be granted. [A fourth](../testdata/oracle/event_shadow_test.go) notes whose callback decides for a channel that comes too late, and logs a user in and out with each listener. Tests hold the lists of methods, of listeners, and of a model's and a user's events to the framework's source.

[The oracle of `queuemessage`](../testdata/oracle/queue_message_test.go) sends each message with fakes for the providers. One with a report must be sent, and one that `Queue` is given must be queued. An email with a `Backoff` and a single try is queued, and a worker runs while the provider is down: one with a report must fail for good on the first error, and each other one must be tried again. [That of `slackaction`](../testdata/oracle/slack_action_test.go) posts each button, and clicks it with a signed request, as Slack does. An action with a report must not run, and must run once the application lists it. [Its buttons of names with a `#`](../testdata/oracle/slack_hashed_test.go) are listed, and those with a report must not run. [Its actions with a `JobOptions`](../testdata/oracle/slack_options_test.go) are clicked: one with a report must go to the default queue, and one whose method is right to the queue that this names.

[The oracle of `mailbody`](../testdata/oracle/mail_body_test.go) sends each email with a fake in place of the provider, and with views of its own. One with a report must go out without the body that it writes, and one without must hold it, or the view that stands in for an empty one.

The invariants are in [`INVARIANTS.md`](INVARIANTS.md), family Z.

## Storage, cache and HTTP client

| Check | What it shows |
| --- | --- |
| [Paths](../testdata/infra/disk) | The oracle runs each case on an application with local disks. Each one with a report must fail with its words, and each one without must pass. |
| [The framework's check of a path](../internal/infra/path/path_test.go) | The analyzer has a copy of it. A test compares the copy, and the list of the functions that take a path, with the framework's source. |
| [Decimals](../testdata/infra/decimal) | The analyzer asks `numeric.Parse` itself. The oracle runs each case. |
| [Dropped responses](../testdata/infra/response) | The oracle runs each case against a server that answers 500. One with a report must give no error, and give one as the report says to write it. A test runs whole programs as `go vet` does. |
| [Locks](../testdata/oracle/lock_test.go) | The oracle runs each case on the `memory` store, beside another that wants the same lock. The other waits in vain, or the work runs beside it, just where a report says so. |
| [Durations](../testdata/oracle/lock_test.go) | The oracle stores values and takes locks without a unit. Each must be gone at once, or give up its wait. The places are found from their types, so no list of them can be out of date. |
| [Controls](../mutants) | Each check above fails when a known bug is put in. |
| [Layouts of dates](../testdata/infra/dates) | The oracle formats a date with each case. One with a report must give its layout. |
| [Redis clients](../testdata/oracle/redis_client_test.go) | The oracle runs each case of [`closed`](../testdata/infra/closed) and [`replaced`](../testdata/infra/replaced) on an application with two connections, then sends a command on each. After a case with a report, one must fail with `redis: client is closed`, and after no other. |

The invariants are in [`INVARIANTS.md`](INVARIANTS.md), family SD.

## JSON values

| Check | What it shows |
| --- | --- |
| [Stored and sent values](../testdata/oracle/json_served_test.go) | The oracle runs each case in a handler of an application. One with a report must fail with the framework's error or panic for that boundary, or, for a value that can't be read back without an error, run its function or resolver again. Each other must neither fail nor log an error. |
| [Dispatches](../testdata/oracle/json_test.go) | The oracle dispatches each case on an application that lists the job. One with a report must fail as the queue encodes it, at the type and for the reason that the report names. Each other must be dispatched and run. |
| [Hidden columns](../testdata/json/hidden) | The oracle runs each job and each workflow with a user whose row has a password and a token. One with a report must read an empty password, or leave the row without the columns that the report names. Each other must read and keep both. |
| [Random types](../internal/json/encode/encode_test.go) | Types made at random, and one for each rule, are given to `encoding/json/v2` with many values. When the analyzer finds a field, each value must fail, at that type and for that reason. When it finds none, the zero value must encode. So a Go version that changes a rule fails this check. |
| [Reading back](../testdata/oracle/json_back_test.go) | The oracle runs each job and each workflow on an application that stores it and reads it back. One with a report must fail where the report says, or run without the field that it names. Each other must run whole. |
| [Random types, decoded](../internal/json/decode/decode_test.go) | The same as above for the types that can't be decoded: each value must encode, and then fail to decode at that type. |
| [Lean proofs](LaravelGoLint/Json/Encode.lean) | No value of a type that the analyzer reports can be encoded, and some value of each other type can. |
| [Controls](../mutants) | Each check above fails when a known bug is put in. |

The invariants are in [`INVARIANTS.md`](INVARIANTS.md), family Y.

## Models

The analyzers read schemas the way the framework's reflection reads them. Names are made with the framework's own `str.Snake` and `str.Plural`, so they match by construction.

More checks keep the schemas honest:

| Check | What it shows |
| --- | --- |
| The schema oracle, [`internal/model/schema/oracle_test.go`](../internal/model/schema/oracle_test.go) | Random struct types, read by the framework and by the analyzers, give the same panic or the same columns |
| The tag oracle, [`internal/model/schema/tag_oracle_test.go`](../internal/model/schema/tag_oracle_test.go) | On random models with relationships and aggregates, each report is the framework's panic once the mistakes of the other fields are gone, and the framework reads the fields without a report. So it does for each aggregate function with each of 20 types of field |
| The path test, [`internal/model/check/lean_test.go`](../internal/model/check/lean_test.go) | On random dotted paths, such as `posts.comments`, the report and the edit of `-fix` are those of the Lean model |

[The oracle](../testdata/oracle/model_write_test.go) runs each case of `modelwrite`, and reads the rows afterwards. A case without a report must have the row that its model has, or must not write the row 7 that the request asks for. [A test](../internal/model/trash/trash_test.go) runs the analyzer on an application for each way to set `deleted_at`, and each way to only read it.

[The oracle of encrypted columns](../testdata/oracle/encrypted_test.go) runs each case of [`encrypted`](../testdata/model/encrypted) on a row with an encrypted token. One with a report must not give what a database that compares the values gives, and one without must.

[The oracle of `Updating` hooks](../testdata/oracle/unwritten_test.go) updates a row with each hook of [`unwritten`](../testdata/model/unwritten). The row must hold what a hook without a report sets, and not what one with a report does.

The analyzers also ran over the framework's own repository at `v0.5.0`. Its other packages, tests included, call the functions and methods of `model` in 238 places, and none gives a report. The `model` package's own tests give 65, each one inside a test that expects that panic.

[The oracle](../testdata/oracle/factory_test.go) runs each case of [`faker`](../testdata/factory/faker/faker.go). A case with a report must panic in its words, and one without must return.

## Queues and workflows

| Check | What it shows |
| --- | --- |
| [Jobs that can't run](../testdata/queue/handle) | The oracle dispatches each on an application that doesn't list it, and on one that does. Both must fail with an error of its type. Each case without a report must be dispatched and run. |
| [Listed jobs that stop the boot](../testdata/queue/boot) | The oracle boots an application with each. It must fail with the words of the reports, whole, and with no other error, and boot in each case without one. |
| [Names that a workflow reaches twice](../testdata/queue/repeated) | The oracle runs a workflow with each. The run must fail with the words of the report after the workflow's name, and not for a repeated name in a case without one. |
| [Listed workflows that can't run](../testdata/queue/listed) | The oracle boots an application with each. It must fail with the words of the reports, whole, and with no other error, and boot in each case without one. |
| [Starts of workflows that can't run](../testdata/queue/started) | The oracle starts each on an application that doesn't list it, and boots one that does. Both must fail with an error of its type. Each case without a report must start. |
| Optional methods, of jobs, with [a pointer receiver](../testdata/queue/optional) or [another signature](../testdata/queue/jobsignature), and of workflows, with [the first](../testdata/queue/uncalled) or [the second](../testdata/queue/flowsignature) | The oracle dispatches or starts each on an application that doesn't list it, and boots one that does. Both must fail, the second for exactly the methods of the reports. Each case without a report must run, and the framework must call every optional method that the type or its pointer has. |
| [Callbacks of a chain](../testdata/queue/uncaught) | The oracle dispatches each chain. It must fail with the words of the report, whole. Without a report, its job fails, and the callback must run. |
| [Callbacks with the method on their pointer, or with another signature](../testdata/queue/pointed) | The oracle dispatches each batch and chain on an application that doesn't list the callback, and boots one that does. Both must fail. |
| [Jobs](../testdata/queue/onlypointer) and [workflows](../testdata/queue/onlypointerflow) that a list has as a pointer, given as a value | The oracle gives each to an application that lists the pointers. One with a report must fail since the application doesn't know the value, and one without must run. |
| [Callbacks of a batch](../testdata/queue/callback) | The oracle dispatches each batch. It must fail with the words of the report, whole, and be dispatched in each case without one. |
| [Chains and batches where the queue takes none](../testdata/queue/enclosed) | The oracle runs each in a job of a batch, or when its task is due. It must fail with the words of the report, whole, and run in each case without one. |
| [`workflow.CurrentStep`](../testdata/queue/instep) | The oracle runs each workflow. The run must fail with the words of the report, and complete in a case without one. |
| [Links that expire within a second](../testdata/queue/expired) | The oracle opens the link of each case a second after it is made. One with a report must answer 403, and no other. |
| [Tags of a workflow's model](../testdata/queue/wholemodel) | The oracle changes the row of a user that a workflow and a job hold. The workflow must read the old name, and the job the new one. |
| [Sleeps and tokens beside a task](../testdata/queue/concurrent) | The oracle runs each workflow. The run must fail with the words of the report, whole, and not for a task in a case without one. |
| [Mail and texts outside a step](../testdata/queue/replayed) | The oracle runs each workflow to its end over its sleeps, and counts what is sent. Each message with a report must be sent twice or more, and that of a right workflow at most once. |
| [Operations on another goroutine](../testdata/queue/abandoned) | The oracle runs each workflow. One with a report must be completed with an operation that is still pending, and no other one may be. Where a step fails once, it must be tried twice, and the step after it must run once. |
| Forms that the application doesn't know, of [jobs](../testdata/queue/unknown) and [workflows](../testdata/queue/unstarted) | The oracle dispatches or starts each on an application with its list. It must fail with the words of the report, whole, and run in each case without one. An application that lists both forms must not boot. |
| [Releases](../testdata/queue/released) | The oracle runs a worker on each job. One with a report must release itself once, and then fail for its tries before it runs. Each other one must release itself again. |
| [Options that a single try ignores](../testdata/queue/unread) | The oracle runs a worker on each job, which fails. One with a report must run once, and each other one again. |
| [Debounced jobs](../testdata/queue/debounced) | The oracle dispatches each for two records, and runs the queue. One with a report must run for one of them, and another for both, on its own or in one run for all. |
| [Reads of the user](../testdata/queue/userless) | The oracle dispatches each job as a user who is logged in. Each read with a report must give no user. A job that gives `ai` an Owner from its context must get the conversation of another user, or do what else its report says. No `auth.TokenCan` of a job may be true, though the user who dispatches it has the scope. |
| [The functions that take jobs and workflows](../internal/queue/dispatch/dispatch_test.go) | The analyzers read every exported function of `queue`, `schedule`, `workflow`, and the root package with a parameter for jobs or workflows, but for `(*queue.Queue).Attempt`, which runs a job in a test, and `(*workflow.Workflows).Save`, which saves a run for one. They don't read the packages for tests either, such as `workflowtest.Start`, which starts a workflow. |
| [Controls](../mutants) | Each check above fails when a known bug is put in. |

The invariants are in [`INVARIANTS.md`](INVARIANTS.md), family J.

## Routes

| Check | What it shows |
| --- | --- |
| [Fixtures](../testdata/route) | The oracle compiles each route of [`path.go`](../testdata/route/path/path.go) with the framework, twice: as written, and under a prefix. Each report must be the framework's error both times, word for word, and a case without a report must not have one of these errors. |
| [The parser](../internal/route/uri/uri_test.go) | The analyzer reads a path with a copy of the framework's functions. A test compares the copy with the framework's source. |
| [Proofs](LaravelGoLint/Route/Path.lean) | A Lean model of the parser proves that a reported path is rejected under every prefix, and in the same words under a prefix that is fine and shares no parameter with it. A differential test holds the model to the Go code. |
| [Two routes](../testdata/oracle/route_table_test.go) | The framework compiles the routes of each case of [`conflict.go`](../testdata/route/conflict/conflict.go) and [`table.go`](../testdata/route/table/table.go), on a router that adds nothing and on one with a domain, a prefix, and a prefix of names. The routes that it rejects both times for a conflict or a name must be those with a report, in its words. |
| [Constraints](../testdata/oracle/route_constraint_test.go) | The framework compiles the routes of each case of [`constraint.go`](../testdata/route/constraint/constraint.go). A case that is given its router is compiled on three: one that adds nothing, one whose prefix has a parameter, and one whose domain has. The routes that it rejects on every one must be those with a report, in its words. It also makes each constraint of [`pattern.go`](../testdata/route/constraint/pattern.go), and must panic with the report. |
| [Parameters that a handler reads](../testdata/oracle/route_handled_test.go) | The framework boots an application with the routes of each case of [`handled`](../testdata/route/handled), and sends it a request. The handler of a case with a report must answer with a 404, though the row that it looks for is there, and one without a report with a 200. |
| [Dropped results](../testdata/oracle/builder_test.go) | The framework runs each case of [`builder.go`](../testdata/route/builder/builder.go). After a reported call it must answer requests as it does without the call. With the value that the call returns it must answer in another way. For [`queries.go`](../testdata/route/builder/queries.go), it compares the SQL of a query, the links of a page, what a mailer holds, dates, decimals, and what a handler answers that doesn't return a response. For each case of [`contexts.go`](../testdata/route/builder/contexts.go), it compares what the context holds. |
| [The list of functions](../internal/route/builder/builder_test.go) | A test derives the functions that `droppedresult` reads from the framework's source: those that write to nothing that was there before the call, and call nothing whose effect isn't known. It lists the functions of the same shape that do more, with what they do. |
| [URLs of named routes](../testdata/oracle/route_params_test.go) | The framework builds the URL of each case of [`params.go`](../testdata/route/params/params.go) for seven routes, with no parameter to three. Each report must be its error for all of them, word for word. A case without a report must not have one of these errors for all of them. |
| [Parameters that a route needs](../testdata/oracle/route_named_test.go) | The framework boots an application with the routes of each package of [`named`](../testdata/route/named), and builds the URL of each case. Each report must be its error, word for word, and a case without a report must have a URL. |
| [Exclusions of middleware](../testdata/oracle/exclusion_test.go) | The oracle runs each case of [`literal.go`](../testdata/route/excluded/literal/literal.go): the middleware of a case with a report stays, and that of one without goes or is replaced. It serves the application of [`excluding.go`](../testdata/route/excluded/app/excluding/excluding.go), whose global middleware run on the routes that leave them out, and those of `moved`, `changed`, and `given`, which move `TrimStrings` to the web group, so that their route leaves it out. The last two do so in their `main`, which no test can import, so the test makes the same change. A test holds the global middleware to the framework's source. |
| [Checks of scopes that `Without` takes off](../testdata/oracle/auth_scope_test.go) | The oracle gives each route of [`scoped.go`](../testdata/route/excluded/scoped/scoped.go) a token of every scope, of one, and of none. One with a report must let all in. |
| [Controls](../mutants) | Each check above fails when a known bug is put in. |

The invariants are in [`INVARIANTS.md`](INVARIANTS.md), family R.

[The oracle of routes that answer nothing](../testdata/oracle/route_unanswered_test.go) boots each case of [`unanswered.go`](../testdata/route/unanswered/unanswered.go) and sends it a request, whose status shows that the reported constraint or fallback did nothing.

## Scheduling, ticks, tasks and processes

| Check | What it shows |
| --- | --- |
| [Fixtures](../testdata/schedule) | The oracle runs each case of [`cron.go`](../testdata/schedule/cron/cron.go) against the framework. Each report must be the error `Check` gives, word for word. It builds an application of each case of [`tick.go`](../testdata/schedule/tick/tick.go) but the one of `laravel.Run`, and the reports must be the errors `laravel.New` gives its ticks. It calls each case of [`task.go`](../testdata/schedule/task/task.go), and each report must be the panic. |
| Tasks [that never run](../testdata/schedule/never) and [programs](../testdata/schedule/commandline) | The oracle lists each task of a day, which fails for one without a next run exactly when it has a report. It runs each program with a report, which must not start. |
| [Lean proofs](../proof/LaravelGoLint/Schedule) | A port of the analyzer reports a problem only when a port of the framework gives it (`Analyze.sound`), for any registry when the problem is the task's kind or options (`Analyze.sound_task`). When every argument is read, it reports every one (`Analyze.complete`). Each guard that keeps it silent has a theorem that shows the guard is needed. For ticks, a report is right when no other list has the tick's name (`Tick.sound`), and when every value is read, every problem is reported (`Tick.complete`). |
| [Lean diff test](../internal/schedule/chain/lean_test.go) | The analyzer and the Lean port of the analyzer give the same reports on 3,000 generated chains, and on [3,000 generated lists of ticks](../internal/schedule/tick/lean_test.go). |
| [Runtime oracle](../internal/schedule/chain/runtime_oracle_test.go) | The framework's `Check` and the Lean port of the framework give the same message on 5,000 generated chains, and `laravel.New` and the port of `checkTicks` the same messages on [1,500 generated lists of ticks](../internal/schedule/tick/runtime_oracle_test.go). |
| Source tests | The messages, the ranges and names of the fields, the list of `Task` methods, and the conditions that `task.Map`, `task.Each`, and `task.First` open with are read from the framework's source. |
| [Controls](../mutants) | Each check above fails when a known bug is put in. |

The invariants are in [`INVARIANTS.md`](INVARIANTS.md), family T.

## Validation

| Check | What it shows |
| --- | --- |
| [Fixtures](../testdata/validation) | The oracle runs each case of [`regex.go`](../testdata/validation/regex/regex.go), [`imports.go`](../testdata/validation/regex/imports.go), [`moment.go`](../testdata/validation/moment/moment.go), [`sometimes.go`](../testdata/validation/sometimes/sometimes.go), [`naming.go`](../testdata/validation/naming/naming.go), [`pointer.go`](../testdata/validation/pointer/pointer.go), and [`each.go`](../testdata/validation/each/each.go) against the framework. Each report must be the panic, word for word, and a case without a report must not panic. |
| [Database rules](../testdata/oracle/dbrule_test.go) | Each case of [`database.go`](../testdata/validation/database/database.go) runs without a database. A rule with a report must fail all the same, and one without must ask for the database. |
| [`rule.Distinct` and upload rules](../testdata/oracle/listrule_test.go) | Each case of [`distinct.go`](../testdata/validation/distinct/distinct.go) runs with a repeat in its value. A rule with a report must pass all the same, and one without must fail. Each case of [`upload.go`](../testdata/validation/upload/upload.go) is given a request with images. A rule with a report must fail all the same, and one without must pass. |
| [Date rules](../testdata/oracle/daterule_test.go) | Each case of [`dated.go`](../testdata/validation/dated/dated.go) is given a request with a good date in every field, or one in its layout. A rule with a report must fail all the same, and one without must pass. |
| [Size rules](../testdata/oracle/size_test.go) | Each case of [`size.go`](../testdata/validation/size/size.go) runs with values of the size 1, 2, and 3. A rule with a report must fail all three, and one without must pass one and fail another. |
| [Text and list rules, comparisons of a field with itself, and arguments that no value passes](../testdata/oracle/unfitrule_test.go) | Each case of [`untext.go`](../testdata/validation/untext/untext.go), [`selfsame.go`](../testdata/validation/selfsame/selfsame.go), and [`bounds.go`](../testdata/validation/bounds/bounds.go) is given a fitting value in every field. A rule with a report must fail, or pass when the report says that it never fails, and one without must pass. The comparisons of a NaN and an infinity do the opposite, and no request may give one. |
| [A rule's unseen method](../testdata/oracle/unfitrule_test.go) | Each rule of [`custom.go`](../testdata/validation/custom/custom.go) fails when it runs. Without the `Implicit` that a report names, a blank field has no error. A rule whose `Bail` isn't found has no report and must fail alone, and one whose `Bail` is found must never fail. |
| [Layouts, and patterns that no text matches](../testdata/oracle/argument_test.go) | Each case of [`layout.go`](../testdata/validation/layout/layout.go) and [`delimiter.go`](../testdata/validation/delimiter/delimiter.go) is given texts. A `rule.DateFormat` with a report must accept its layouts and none of the dates, in many forms. A `rule.Regex` with a report must fail every text, a `rule.NotRegex` with one must pass them, and each pattern that a report says to write must match. |
| [Random patterns](../internal/validation/argument/pattern_test.go) | Go's `regexp` matches patterns made at random with every short text. A pattern that the analyzer reports must match none. |
| [Random forms](../internal/validation/form/oracle_test.go) | Forms made at random are given to the framework, which must panic on the `Sometimes`, the `Rules` method, the embedded type, the struct that reads text, or the JSON name that the analyzer finds, and on none when it finds none. |
| [Random pointers](../internal/validation/form/pointer_oracle_test.go) | Pointers to parts of such forms, and of other variables that may lead into them, are given to `validation.For`, which must take each field that the analyzer takes, and refuse the others in the words of the report. |
| [Lean proofs](LaravelGoLint/Validation/Walk.lean) | A report is the framework's first panic. A form that a binding call accepts has no misplaced `Sometimes` at any depth. |
| [Controls](../mutants) | Each check above fails when a known bug is put in. |

The invariants are in [`INVARIANTS.md`](INVARIANTS.md), family K.

## Web requests and responses

| Check | What it shows |
| --- | --- |
| [Fixtures](../testdata/web) | The oracle gives each case of [`binding.go`](../testdata/web/binding/binding.go), [`authorize.go`](../testdata/web/authorize/authorize.go), [`nil.go`](../testdata/web/authorize/nil.go) and [`target.go`](../testdata/web/target/target.go) to the framework. Each report must be its panic, word for word, and a case without a report must not panic in such words. |
| [Random forms](../internal/validation/form/oracle_test.go) | Forms made at random are given to `BindInto` and `ValidateInto`, which must panic on the field or the `Authorize` method that the analyzer finds, and on none when it finds none. |
| [Inertia visits](../testdata/oracle/render_test.go) | The oracle renders each case of [`propfunc.go`](../testdata/web/propfunc/propfunc.go), [`headprop.go`](../testdata/web/headprop/headprop.go), [`title.go`](../testdata/web/title/title.go), [`shape.go`](../testdata/web/shape/shape.go), and [`unfilled.go`](../testdata/web/unfilled/unfilled.go). A page with a report must fail: in the words of the report, or, for a function, on a value of the type that the report names. A case without a report must render. |
| [Forms that are never authorized](../testdata/oracle/auth_unenforced_test.go) | The oracle gives each case of [`unasked.go`](../testdata/web/unasked/unasked.go) a request. The call that is reported must run no `Authorize` method, and the one that the report names must run it, and give its denial. `Validate` must panic on a form that embeds a nil interface with rules, on which the analyzer is silent. |
| [Rules that never run](../testdata/oracle/web_unrun_test.go) | The oracle gives each case of [`unrun.go`](../testdata/web/unrun/unrun.go) an empty object. The call that is reported must give no error, and the one that the report names a 422. The cases of the program [`publisher`](../testdata/web/unrun/publisher/publisher.go), whose reports are at its `main` function, do the same. |
| [Tags that nothing reads](../testdata/oracle/web_untagged_test.go) | The oracle gives each case of [`untagged.go`](../testdata/web/untagged/untagged.go) an input that its tags would refuse or name. The call must pass, and leave the named field empty. The forms of [`fixed.go`](../testdata/web/untagged/fixed/fixed.go), written as the reports say, must refuse or fill it. |
| [`web.Fail` of nil](../testdata/oracle/failnil_test.go) | The oracle gives each case of [`failnil.go`](../testdata/web/failnil/failnil.go) a request. The response of a case with a report must hold the framework's error, and that of one without must not. |
| [Statuses](../testdata/oracle/status_test.go) | The oracle gives each case of [`status.go`](../testdata/web/status/status.go) a request. One with a report must answer with a 500, and each with the status that the case gives. |
| [Committed failures](../testdata/oracle/web_committed_test.go) | The oracle gives each case of [`committed.go`](../testdata/web/committed/committed.go) a database where the write of an item fails. A case with a report must answer with a failure, and keep its order. The database is SQLite: PostgreSQL refuses the commit, as W29 says. |
| [New tokens](../testdata/oracle/auth_scope_test.go) | The oracle looks for the text of a token in the answer of each case of [`unshown.go`](../testdata/web/unshown/unshown.go). One with a report must send none, and each other must send it. |
| [Texts of a request](../testdata/oracle/raw_input_test.go) | The oracle sends each handler of [`holes`](../testdata/web/raw/holes) and [`safe`](../testdata/web/raw/safe) texts that call a function of SQL, start a command, hold a script, mention a channel of Slack, or lead out of a folder. Nothing is sent to Slack: a handler answers with the JSON that Slack would get. They must work in each handler with a report, and in none that has the fix of one or checks the text. An ordinary text must give the same rows with a fix as without it |
| [Session values](../testdata/web/remembered) | The oracle puts the value of each case in a session, and reads it in the same request and in the next. A read with a report must not hold, and one without must. |
| Lean proofs, of [fields](LaravelGoLint/Validation/Bind.lean), of [methods](LaravelGoLint/Validation/Authorize.lean), and of those that run [on nil](LaravelGoLint/Validation/Nil.lean) | A report on a field or an `Authorize` method is the framework's panic. The analyzer finds every such panic, unless it stops at a type that it doesn't know, or at a pointer that may be set. |
| [Controls](../mutants) | Each check above fails when a known bug is put in. |

The invariants are in [`INVARIANTS.md`](INVARIANTS.md), family W.

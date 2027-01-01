# Sites

This file accounts for every panic and fixed error of the framework packages the analyzers check, `go.laravel.com/model`, `go.laravel.com/factory`, `go.laravel.com/schedule`, `go.laravel.com/task`, `go.laravel.com/auth`, `go.laravel.com/validation/rule`, `go.laravel.com/routing`, `go.laravel.com/middleware`, `go.laravel.com/queue`, `go.laravel.com/workflow`, `go.laravel.com/notification`, `go.laravel.com/sms`, `go.laravel.com/slack`, `go.laravel.com/console`, `go.laravel.com/search`, and `go.laravel.com/ai`, of the root package `go.laravel.com`, and of every `go.laravel.com` package the checked ones import, directly or not, at the version `testdata/go.mod` requires.
Each site has one row, which says whether an analyzer reports it, and if not, why not.
`TestEverySiteHasARow` in `internal/sites` holds the table to the framework's source. It parses the source and runs none of it.

## Which packages are listed

- The packages the analyzers check.
- Every `go.laravel.com` package that they import, directly or not. The test reads the imports from the source, so a package that a framework upgrade adds is listed without a change to the test.
- The root package, `go.laravel.com`, whose sites are named `laravel/`. Its `App` implements the interfaces through which the listed packages reach the application, such as `db.Connection`'s, which panics at `laravel/scope.go:70`, and `cache.Use`'s, which gets its words from `laravel/caches.go`. The test lists all of the root package's sites, but not those of the packages it imports, since it imports nearly every package of the framework.

Together they hold all the framework code that a call into a checked package can run, with two exceptions:

- code that the application supplies, through an interface or a function, such as a database driver or a hook,
- code of packages that aren't listed, which the root package's implementations and listeners call, such as:
  - `redis`, whose `Connections.Client` errors `laravel/caches.go:79` wraps for `cache.Use("redis")`,
  - the engines of `search`, such as `search/meilisearch`, whose errors `search` wraps,
  - `internal/viewset`, which renders the views that `web.View` names, such as with an error for a name that no file provides. #8 plans the check of those names.

`dbquery` and `dbmigrate` check calls of `db`, `droppedresult` calls of every package, whose panics it doesn't report, and `routeurl` calls of `urls` and `web`. They are listed with the imported packages, since `model` imports `db`, and `routing` the others.
`validationform`, `validationrule`, and `webform` check calls of `web` and `validation` too. They are listed since `routing` and `validation/rule` import them.
`inertiapage` checks calls of `inertia` and `head`, which are listed since `routing` imports them.
`backgroundctx` checks calls of `laravel`, `web`, and `cache`, and what is given to `db`, `model`, and `httpclient` in them. All are listed. Its reports on a request, and on a context that a function cancels, are no words of a site, since the error is `context canceled`, of the standard library. Those on a transaction are the words of `db/tx.go:286`.
`notification` checks the messages of `sms`, `slack`, and `mail`. The last is listed since `notification` imports it.
`jsontype` checks the jobs and callbacks given to `queue`, what `workflow` stores of a run, and the values that `cache`, `httpclient`, `web`, `inertia`, `head`, `session`, `crypt`, `db`, `feature`, `broadcast`, and `slack` are given to store or send. Its reports are no words of a site, since those of `queue/queue.go:653` and `:688`, those of `workflow`, and the others go on with the words of `encoding/json/v2`, which vary. So the rows are Missed, and name what has no report. A mail `TransportOption` is encoded only when its email is queued, and a hidden value of `log` only when a job on a connection that stores it or a workflow carries it, so each has its report only where a call is certain to do so: a dispatch has none, since the `sync` connection stores no job. A route and a message of a notification have none, since the queue skips a notifiable without a route.
`queuejob` has words of its own for a job that releases itself in its only try (J16), since those of `queue/worker.go:159` come later, on a worker. So that row is Missed.
`modelcolumn` has words of its own for a column with a table before it that `OrderBySum` is given (E27 in `INVARIANTS.md`), since what happens then is in the words of the database.
`dbquery` has words of its own for a slice that raw SQL binds to `in (?)` (Q44 in `INVARIANTS.md`), since what happens then is in the words of each driver, which isn't listed. So has it for a `LockOnly` that names a table by another name than its alias (Q55), since the words are the database's.
`servicetype` checks calls of `laravel`, which is listed. It reports the panic of `laravel/laravel.go:868` only for a pointer to an interface, and for the pointer that a named pointer type is declared as. Services that nothing registers have no report (MR309, MR310).
`inertiapage` has words of its own for a scroll prop that isn't a page of items and for a schema with an empty value, since those of `inertia/resolve.go:215` and `head/render.go:431` name a prop and the first empty value, which the literal alone doesn't settle. So those rows are Missed.
`consolecommand` checks the types of `laravel` and `flag` that a command has. It has words of its own for an option that is lost, since the framework says nothing, and for a method that stops the boot when the package doesn't show what the framework's words hold (M11 in `INVARIANTS.md`).
`aiagent` and `aischema` check calls of `ai`, which is listed, and have words of their own (AI2 to AI7, AI13, and AI15 in `INVARIANTS.md`), but for a provider that lacks a capability (AI14), since the framework says nothing, or, for an enum or a type read from text, names the answer and not the declaration. So the rows that they are about are Missed. `db` calls its embedder too.
`logattr` checks calls of `log` and `tracing`, which have no site, and has words of its own, since the framework says nothing (M17 in `INVARIANTS.md`).
`cachelock` checks calls of `cache`, which is listed. Its reports are in words of its own (SD9 and SD10 in `INVARIANTS.md`), since the framework says nothing. Its sites are the errors that it doesn't report. `durationunit` reads the durations of every package of the framework, and has words of its own (SD7 and SD8): most of the functions say nothing, and `rate.Per` panics for one. `queuemessage` checks calls of `mail`, `notification`, and `sms`, and `slackaction` the actions of `slack`, in words of their own too (Z20 to Z22, Z25, Z26).
`redisclient` checks calls of `redis`, and has words of its own, since the framework says nothing when a shared client is closed (SD16 in `INVARIANTS.md`).
`schedule` has words of its own for a task whose cron fields name no day that exists (T35), since `laravel/schedule_commands.go:295` says so only in `schedule:list --json`. So that row is Missed.
`sessionvalue` checks calls of `session`, which has no site for them, and has words of its own, since the framework says nothing (W21 in `INVARIANTS.md`). So has `queuejob` for options that a job with a single try ignores (J31).
`dbnotfound` checks comparisons of the errors of `db` and `model`, and has words of its own, since the framework says nothing: the code for a missing row doesn't run (Q50 in `INVARIANTS.md`). So have `authconfig` for the two-factor methods that only the pointer of a user type has (U60), since `auth/two_factor.go:548` says so only when a user turns two-factor authentication on, and a login says nothing, `webresponse` for a status that it answers with a 500 (W24) and for a new token whose text isn't sent (W35), `rawinput` for the text of a request that is read as code (W31 to W33), `routetable` for routes that answer nothing (R40, R41), `slackaction` for a name with a `#` (Z24), and `consolecommand` for a `Many` before the last argument (M42).
`event` checks the methods and the listeners of `event`, `broadcast`, and `laravel`, which are listed, and has words of its own for what the framework ignores without a word. `broadcastchannel` checks calls of `routing`, and has words of its own for encrypted channels and for parameters that a pattern doesn't have.
`appcontext` checks calls of any package of the framework, listed or not. Its words are all of `internal/scope`, which is listed, but for those of `laravel.CallSeeder`.
`storagepath` checks calls of `storage` and `web`, and the analyzer `numeric` those of the package `numeric`. They are listed since the checked packages import them. `storagepath` checks the assertions of `laraveltest` too, which isn't listed: they give the error of the disk.

A report can rest on the words of an imported package, as modeltag's on `db/scan.go:115` does, and a user can call an imported package directly, as Q10 to Q12 say of `db`.

## Which sites are listed

A site is a place in a non-test file of a listed package that writes the words of a panic or an error.
The test finds each one in the source, so the list isn't chosen by hand. It lists:

- every call of `panic`, `fmt.Errorf`, and `errors.New`, wherever the error goes,
- every call of `regexp.MustCompile` given anything but a literal, as `rule.Regex` gives it the user's pattern. The standard library writes the words of its panic, so the row's format is those of `regexp`, not of the line. A literal is the framework's own pattern, and compiles,
- every call of `Elem` on `reflect.ValueOf(p)`, or on a variable that starts from it, where `p` is a parameter of type `any`, in a function that reads neither the kind nor the type of the value. `reflect` panics there on a value that isn't a pointer, as `scanOne`'s destination could be in v0.5.0, and writes the words, so the row's format is those of `reflect`,
- every call of a recorder: a function of any `go.laravel.com` package, listed or not, that writes words its caller gives. It passes a string parameter of its own to `fmt.Sprintf` and writes the result to a field, as `schedule`'s `Task.fail` keeps the first problem in `Task.invalid`. Or it passes the parameter in the first argument of `fmt.Errorf`, `errors.New`, or `fmt.Sprintf`, for an error or a panic, as `console.Usagef` gives `&UsageError{fmt.Sprintf(format, args...)}`. Or it writes the parameter itself to a field that an `Error` method returns, in a composite literal, as `validation`'s `Field.Fail` does,
- every message assigned to a holder: a variable that a function starts from a recorder's field, as `Task.check` starts `problem` from `Task.invalid`, or from `""` when an error or a panic ends with a verb that takes it, as `laravel/ticks.go:148` takes `checkTicks`'s `problem`. When the words go on after the verb, as `urls/urls.go:452`'s do, the variable holds a value, not words,
- every message that an `Error() string` method returns, as `db.NotFoundError`'s does, or gives or appends to a variable that it returns whole, as `httpclient.StatusError`'s does, and every message written to a field that such a method returns whole, by an assignment or a composite literal, given without a key to a composite literal of a type with such a method, or converted to such a type.

A message is an expression that holds a string literal, such as `"x"`, `fmt.Sprintf("x %s", v)`, or `"x " + v`.
The test finds the recorders, holders, and error types too. It fails on these, since the list would miss the words they write:

- a write to a recorder's field outside the recorder, by an assignment or a composite literal,
- a holder given anything but a message, the field it starts from, or an error's `Error()`,
- `fmt` or `errors` imported under another name, and `fmt.Errorf` or `errors.New` used as a value.

It reads the source without its types, so it doesn't see words written in any other way, and doesn't fail on them. Words that reach a site through any other variable belong to that site's row. A scan of v0.4.0 with types, made once by hand, found none of these shapes, which the test skips, in the packages listed then. For `auth`, `routing`, `middleware`, and the packages that they and `task` import, a scan by name and a reading of every `Error` method found these, and none writes the words of a mistake in the program. The source that v0.5.0, v0.6.0, v0.7.0, and the commits up to 37b0a07c changed and added in the listed packages, read by hand, has no other:

- `auth.Denial`'s `Error` method returns the policy's message, or the phrase of an HTTP status (`auth/policy.go:67`).
- `web.Abortf` hands its words on to `web.Errorf`. `middleware` and `routing` call it. `middleware`'s words answer a request to a host that isn't trusted (`middleware/hosts.go:43`), or for a feature that isn't active (`middleware/feature.go:80`). `routing`'s words answer a request that isn't a well-formed broadcast authorization (`routing/channels.go:214`, `:251`), or a live validation that the route doesn't take (`routing/table.go:258`).
- `http.ServeMux` writes the words of the panic that `routing/table.go:243` turns into an error. `routetable` reports those of a conflict (R18 in `INVARIANTS.md`).
- `web.Error`'s `Error` method returns the phrase of an HTTP status, which `internal/reason` gives (`web/error.go:160`).
- `web.InputError`'s returns what its method `summary` gives: the message of the first field that failed, which the field's rule wrote, or `The given data was invalid.`, translated, with a translated `(and :count more errors)` after it when more fail (`web/error.go:211`).
- The `telemetry.Failure` that a request's trace span gets for a status of 500 or more has the phrase of that status, from `net/http` (`web/tracing.go:47`).
- `slack.Message`'s `Validate` joins the problems that its `check` appended to a slice, such as `has no text`, and `slack/check.go:32` returns them. #4 plans the check of each that constants decide.

The shapes are:

- a function that hands its parameter on to a recorder, or formats it in a variable first. The call it makes is a site, but not its callers' words,
- a function that writes its parameter to a field through a call other than `fmt.Sprintf`, such as `fmt.Sprint`. When the call is `fmt.Errorf` or `errors.New` and the parameter is in its first argument, the function is a recorder all the same,
- an `Error` method that returns words it gets, without a string literal of its own, from a call other than another error's `Error()`, such as `reason.Phrase(e.Status)`, or from an element of a slice, and a field that such a method returns, given words in the same way,
- a recorder used as a value, or called through a variable that has the name of an imported package,
- an element of a slice or a map of errors that leaves out its type, such as `[]*Failure{{Message: "x"}}`.

The list includes errors that no boundary the analyzers check returns, such as `Schedule.Run`'s. Their rows say so.
A panic that the standard library or the runtime raises, such as the shift of T3, isn't a site, except those of `regexp.MustCompile` and of `Elem`, above.

## Dispositions

One question splits Missed from Out of scope: can constants in the user's source decide the mistake?
Constants are Go constants, and composite literals, nil, and zero values written of them, wherever the user's source gives them to the framework: the arguments of a call, the fields of a value, a type, an Env built from a constant map, the fields of `laravel.Options`, and the arguments of `App.Call`.
A value that only a call returns, such as `time.Now()`, isn't a constant, with one exception: `context.Background()`, `context.TODO()`, and a test's `t.Context()` count as constants, since each always gives a context without the application. So constants decide `internal/scope/scope.go:54`.
A site is Missed when some call that reaches it is decided by constants, even if most calls get the value at run time.
A call of an exported `Scan` method, such as `date.Date`'s, doesn't count: `database/sql` calls it, with what the driver read.

| Disposition | Meaning | Detail |
| --- | --- | --- |
| Reported | An analyzer reports it, when it can decide the call. | The analyzer, a colon, and the INVARIANTS rows that state the report. A `;` comes before each other analyzer that reports it. |
| Missed | Constants in the user's source can decide the mistake, and no analyzer reports it, whether or not an issue plans the check. | The issues that plan the check, then items of "Missed reports still open" in `INVARIANTS.md` for the calls that no issue covers, split by `, `. |
| Out of scope | No constants in the user's source decide it. It depends on what the framework reads while the program runs, such as database contents, a store, a file, the machine, the process environment, or the command line, or on what the application's own code does when it runs. | The reason. |
| Internal | No user sees its words on their own. | The reason. |

## What the test checks

The test fails when:

- a site has no row, or a row names a site that isn't there. A row is keyed by its site, kind, and format, so a framework upgrade that moves a line or changes the words fails until the row is updated. The message gives the row to add.
- a row repeats a site, has no detail, or has a disposition other than the four above. One line can hold two sites, as `panic(fmt.Errorf(...))` does.
- a Reported row names an analyzer that isn't in `analyzers.All` or a row that isn't in `INVARIANTS.md`, or no pattern of the analyzer's `// want` comments in `testdata` is an instance of the format. The oracle requires each want to be the framework's message, so the want ties the row to a report. A format that is only `%v`, which forwards another site's error, matches any want.
- a Missed row names something that is neither an item of "Missed reports still open" nor an issue.
- a pattern of a `// want` comment of the fixtures in `testdata`, each one when a comment has several, isn't, whole but for a `$` or the near name that an analyzer adds at its end, an instance of the format of a Reported row that names its analyzer. A row whose format has no letter besides its prefix and values, such as `%v`, doesn't count, but for the `%w: %s` of `storage/storage.go:889`: a function inside `clean` gives it the reason that a disk refuses a path, which the test doesn't see, so no row has it. A row that wraps other words, whose last verb is `%w` or takes a holder, an error's `Error()`, or a variable named `err`, such as `schedule/task.go:289`'s `"schedule: the task %s: %s"`, counts only when the words in that verb are themselves, whole, the format of such a row. So a report in the words of a package that isn't listed fails the test, even inside a wrapper's words. The wants of `droppedresult` don't count: it reports calls that the framework says nothing about, in words of its own (R10 in `INVARIANTS.md`). Nor do those of the fixture package `conflict`, whose words `net/http` writes, or of the packages called `migrations`, whose words are a warning that `migrate:status` prints (`laravel/migrate.go:477`), not an error, or of `transaction`, whose words are txbypass's (Q31), or of `handle`, `optional`, `jobsignature`, `pointed`, and `onlypointer`, whose words are `queuejob`'s own (J1, J4, and J22), or of `method` and `listener`, some of whose words are `event`'s own (Z7 to Z11). Those of `disallowed` hold the framework's words for `method`. Nor do those, or of `started`, `uncalled`, `flowsignature`, and `onlypointerflow`, whose words are `workflow`'s own (J8 and J11), or of `registered`, whose words are `servicetype`'s own (M1), or of `paired`, whose words are `logattr`'s own (M17), or of `never` and `commandline`, whose words are `schedule`'s own (T35 and T36), or of `abandoned`, whose words are `workflow`'s own (J33), or of `memo`, `writing`, and `marked`, whose words are `droppedresult`'s, `sharedwrite`'s, and `consolemarkup`'s own (M20 to M22), or of `propfunc` and `unfilled`, whose words are `inertiapage`'s own (W14), or of `limited` and `filtered`, whose words are `searchquery`'s and `searchmodel`'s own (SE15 and SE16), or of `routes`, whose reports have the place of a call after the framework's words (R29). Nor do those of `literal` and `serving`, whose words are `middlewareexclusion`'s own (R38 and R39), or of `streamed`, whose words are `backgroundctx`'s own (O14), or of `settings`, `threaded`, and `typed`, whose words are `aiagent`'s and `aischema`'s own (AI2 to AI7 and AI13), or of `aliasedlock`, whose words are `dbquery`'s own (Q55). Nor do those of `cached`, `posted`, `answered`, `sessioned`, `jsoncolumn`, `flagged`, `broadcasted`, and `acted`, whose words are `jsontype`'s own (Y17 and Y18). Nor do those of `stacks` and `stacksapp`, whose words are `authconfig`'s own (U53). Nor do those of `mistaken` and `doubled/bootstrap`, which hold the reports of several analyzers, whose words are in the fixtures of each. Nor do those of `due`, `replaced`, `keyed`, `fetched`, and `replayed`, whose words are `schedule`'s, `searchquery`'s, `sharedwrite`'s, `jsontype`'s, and `workflow`'s own (T37 to T40, SE18, M23, Y16, and J36). The words that `routing.Matches: %v` wraps are `regexp`'s, so they need no row. The oracle compares all of these with the framework's, but for txbypass's, for which it checks where the query ran, and those of `queuejob`, `workflow`, and `event`, for which it checks that the dispatch, the start, or the broadcast fails, or that the method isn't called or the listener doesn't run, `inertiapage`'s on functions, for which it checks that the page fails on a value of the type that the report names, and `authuser`'s, for which it checks that the read panics with and without a guard, and those of `limited` and `filtered`, for which it checks that the search finds more, and `servicetype`'s, for which it checks that `ServicesOf` panics on the type that the report names.
- the Counts table lacks a line for a package that has rows, has a line for one that has none, or doesn't match the rows.

A Reported row says that the analyzer gives the site's words. It doesn't say that it reports every call that reaches the site. The INVARIANTS rows it names say when it does.

## Counts

| package | Reported | Missed | Out of scope | Internal | total |
| --- | --- | --- | --- | --- | --- |
| `model` | 72 | 22 | 1 | 2 | 97 |
| `factory` | 16 | 6 | 2 | 0 | 24 |
| `schedule` | 19 | 1 | 5 | 0 | 25 |
| `task` | 3 | 1 | 0 | 0 | 4 |
| `auth` | 9 | 14 | 16 | 2 | 41 |
| `validation/rule` | 5 | 3 | 0 | 0 | 8 |
| `routing` | 11 | 5 | 2 | 4 | 22 |
| `middleware` | 0 | 6 | 5 | 0 | 11 |
| `queue` | 17 | 33 | 17 | 5 | 72 |
| `workflow` | 16 | 17 | 29 | 2 | 64 |
| `notification` | 3 | 14 | 1 | 0 | 18 |
| `sms` | 0 | 12 | 1 | 0 | 13 |
| `slack` | 0 | 14 | 11 | 2 | 27 |
| `console` | 3 | 9 | 7 | 1 | 20 |
| `search` | 21 | 22 | 14 | 1 | 58 |
| `ai` | 2 | 83 | 111 | 1 | 197 |
| `laravel` | 17 | 128 | 23 | 4 | 172 |
| `broadcast` | 2 | 16 | 2 | 2 | 22 |
| `cache` | 0 | 7 | 2 | 0 | 9 |
| `config` | 0 | 9 | 1 | 27 | 37 |
| `crypt` | 5 | 7 | 0 | 1 | 13 |
| `date` | 0 | 1 | 2 | 0 | 3 |
| `db` | 29 | 62 | 51 | 9 | 151 |
| `event` | 0 | 1 | 1 | 0 | 2 |
| `feature` | 0 | 11 | 2 | 3 | 16 |
| `hash` | 0 | 11 | 1 | 1 | 13 |
| `head` | 2 | 4 | 0 | 0 | 6 |
| `httpclient` | 0 | 16 | 5 | 1 | 22 |
| `inertia` | 3 | 12 | 3 | 0 | 18 |
| `internal/authguard` | 1 | 0 | 0 | 0 | 1 |
| `internal/aws` | 0 | 0 | 45 | 0 | 45 |
| `internal/dot` | 1 | 0 | 0 | 0 | 1 |
| `internal/fake` | 0 | 1 | 0 | 0 | 1 |
| `internal/queryarg` | 1 | 0 | 0 | 0 | 1 |
| `internal/routepattern` | 3 | 0 | 0 | 0 | 3 |
| `internal/scope` | 1 | 2 | 3 | 0 | 6 |
| `internal/translations` | 0 | 10 | 2 | 0 | 12 |
| `internal/values` | 0 | 1 | 1 | 0 | 2 |
| `lang` | 0 | 2 | 0 | 0 | 2 |
| `mail` | 0 | 25 | 1 | 0 | 26 |
| `numeric` | 2 | 1 | 2 | 0 | 5 |
| `pagination` | 0 | 2 | 0 | 0 | 2 |
| `rate` | 0 | 2 | 2 | 0 | 4 |
| `session` | 0 | 2 | 0 | 0 | 2 |
| `storage` | 1 | 37 | 16 | 2 | 56 |
| `urls` | 6 | 15 | 1 | 0 | 22 |
| `validation` | 19 | 10 | 3 | 0 | 32 |
| `view` | 0 | 27 | 0 | 0 | 27 |
| `vite` | 0 | 0 | 6 | 0 | 6 |
| `web` | 22 | 14 | 20 | 5 | 61 |
| `str` | 0 | 0 | 0 | 1 | 1 |
| total | 312 | 698 | 417 | 76 | 1503 |

## Sites

The packages are in the test's order: the checked ones, then the others by path. In a package, the sites are in the order of the files, as `go list` gives them, and of the lines.

| site | kind | format | disposition | detail |
| --- | --- | --- | --- | --- |
| `model/aggregate.go:174` | panic | `"model: %s's %s is a morph_to relationship, which refers to one model, so it has no %s: filter with Has instead"` | Reported | modelrelation: D4, E6 |
| `model/aggregate.go:182` | panic | `` "model: %s's %s has no count field: add %sCount *int `json:\"%s_count,omitzero\" model:\"count\"`" `` | Reported | modelrelation: E9 |
| `model/aggregate.go:188` | panic | `"model: %s has no field for the %s of its %s: add a field tagged model:%q"` | Reported | modelrelation: E9 |
| `model/associate.go:30` | panic | `"model: Associate takes a model or a non-nil pointer to a model, but was given %T"` | Reported | modelrelation: D6, E11 |
| `model/associate.go:36` | panic | `"model: %s's %s holds a %s, but Associate was given a %T, which doesn't implement it"` | Reported | modelrelation: D6, E11 |
| `model/associate.go:43` | panic | `"model: %s's %s is a %s, but Associate was given a %s"` | Reported | modelrelation: D6, E11 |
| `model/associate.go:56` | panic | `"model: Associate sets %s.%s to the %s's key: %v"` | Missed | MR10 |
| `model/associate.go:99` | panic | `"model: Relate sets a foreign key that refers to the %s, but %s's %s is the %s's own foreign key: use Associate"` | Reported | modelrelation: E7, P8 |
| `model/associate.go:104` | panic | `"model: %s's %s are %s models, but Relate was given a %s"` | Reported | modelrelation: D8, P8 |
| `model/associate.go:119` | panic | `"model: %s reads a foreign key of the %s, but %s's %s is a %s relationship, not belongs_to or morph_to"` | Reported | modelrelation: E7, P8 |
| `model/attach.go:408` | error | `"model: %s needs a persisted %s, got nil"` | Missed | MR14 |
| `model/attach.go:436` | error | `"model: %s received multiple join rows for %s ID %s"` | Missed | MR35 |
| `model/attach.go:585` | panic | `"model: %s writes a join table, but %s's %s is a %s relationship, not belongs_to_many, morph_to_many, or morphed_by_many"` | Reported | modelrelation: D5, E7, P8 |
| `model/belongs.go:37` | panic | `"model: %s takes a non-nil pointer to a parent model, but was given %T"` | Reported | modelrelation: D6, E12 |
| `model/belongs.go:46` | panic | `"model: %s's %s refers to a %s, not a %s"` | Reported | modelrelation: D6, E12 |
| `model/belongs.go:58` | panic | `"model: %s's %s refers to a %s, which *%s doesn't implement"` | Reported | modelrelation: D6, E12 |
| `model/belongs.go:71` | panic | `"model: %s keeps models by a belongs_to or morph_to relationship, but %s's %s is %s: query the related models with model.Related"` | Reported | modelrelation: D6, E12 |
| `model/clauses.go:229` | error | `"model: Cursor can't read the join-row columns of %T; use LazyByID"` | Missed | MR11 |
| `model/embed.go:64` | panic | `"model: %s's %s is a %s, which spans the columns %s_*, but it was given a %T"` | Reported | modelcolumn: E14, E15, U4 |
| `model/embed.go:101` | panic | `"model: %s's %s spans several columns, so a condition on it compares with =, not %s: compare one of its columns, such as %s_%s"` | Reported | modelcolumn: E14, N5 |
| `model/hooks.go:69` | panic | `"model: %s's %s method is %s, but a hook is %s, so it would never run"` | Reported | modelcolumn: B11 |
| `model/hooks.go:86` | error | `"model: %s's Creating hook needs a %s, but the value for %s can't fill it: %w"` | Missed | MR12 |
| `model/hooks.go:138` | error | `"a %s isn't a %s"` | Internal | The words of `assign`, which reach no user on their own: every caller wraps them in its own site (`associate.go:56`, `hooks.go:86`, `morph.go:275`, `wrap.go:55`, `write.go:230`, `:234`), and `events.go:92` drops them. |
| `model/model.go:230` | panic | `"model: a model is a struct value with an ID field, not a pointer: use %s instead of %s"` | Reported | modelcolumn: B11, E2; modeltag: H8 |
| `model/model.go:233` | panic | `"model: a model is a struct with an ID field, but %s is a %s"` | Reported | modelcolumn: B12, B12b |
| `model/model.go:281` | panic | `"model: a model's key is its ID field, but %s has no ID column"` | Reported | modelcolumn: A13, B11 |
| `model/model.go:328` | panic | `"model: %s.%s can't be tagged with both uuid and ulid"` | Reported | modeltag: B11 |
| `model/model.go:332` | panic | `"model: %s.%s is tagged db:\",ulid\", so its type must be string (or a defined string type), not %s"` | Reported | modeltag: B11 |
| `model/model.go:339` | panic | `"model: %s.%s is tagged db:\",uuid\", so its type must be uuid.UUID or string, not %s"` | Reported | modeltag: B11 |
| `model/model.go:389` | panic | `` "model: %s holds a join row, so it embeds the related model and has one other field, a struct tagged model:\"join\", as in struct { Role; Join Membership `model:\"join\"` }" `` | Reported | modelcolumn: B5b |
| `model/model.go:472` | panic | `"model: %s has no column %q: its columns are %s"` | Reported | modelcolumn: E13, E16, U1, U4; modeltag: H7 |
| `model/morph.go:44` | panic | `"model: FindMorph's type argument is a morph_to relationship's interface, such as Commentable, but %s is a %s"` | Reported | modelrelation: N8 |
| `model/morph.go:92` | panic | `"model: %s and %s both implement %s and have the morph name %q: give one a MorphName method"` | Missed | MR4 |
| `model/morph.go:97` | panic | `"model: %s reads the models that implement %s, but laravel.Options.Morphs lists none: add them, such as models.Post{}"` | Missed | MR4 |
| `model/morph.go:107` | panic | `"model: the %s relationship holds a %s, but %s was given a function of a *model.Builder[%s], and *%[4]s doesn't implement %[2]s"` | Reported | modelrelation: D7, E10 |
| `model/morph.go:117` | panic | `"model: %s's %s names %s's %s, which is a %s relationship, not morph_to"` | Reported | modeltag: H6 |
| `model/morph.go:120` | panic | `"model: %s's %s reads %s's %s, which holds a %s, but *%s doesn't implement %[5]s"` | Reported | modeltag: H6 |
| `model/morph.go:164` | panic | `"model: HasWhere reads %s's %s as a %s, but laravel.Options.Morphs doesn't list it: add %[3]s{}"` | Missed | MR4 |
| `model/morph.go:219` | error | `"model: a %s's %s is %q, but no model in laravel.Options.Morphs that implements %s has that morph name"` | Out of scope | The morph name is a value of a row, read from the database when `Load` runs. |
| `model/morph.go:277` | panic | `"model: Associate sets %s.%s to the %s's: %v"` | Missed | MR10 |
| `model/query.go:57` | panic | `"model: %s holds a %s with its join row, so it's read through the relationship that joins them, with model.Related[%[1]s] or With"` | Reported | modelcolumn: E3 |
| `model/reflected.go:19` | error | `"model: a model is a struct with an ID field, but %s is a %s"` | Missed | #12, MR17 |
| `model/reflected.go:22` | error | `"model: %s holds a join row, so it isn't a model of its own"` | Missed | #12, MR17 |
| `model/reflected.go:25` | error | `"model: a model's key is its ID field, but %s has no ID field"` | Missed | #12, MR17 |
| `model/reflected.go:55` | panic | `"model: %s's %s refers to a %s, but %s was given a %s"` | Reported | modelrelation: P8 |
| `model/reflected.go:72` | error | `"model: %s has no method func (%[1]s) %[2]s(q *model.Builder[%[1]s]) *model.Builder[%[1]s]"` | Internal | `search` is the one caller, and gives its own words instead (`search/search.go:217`). |
| `model/relation.go:158` | panic | `"model: %s.%s's tag has the option %q, but a %s relationship takes no options"` | Reported | modeltag: C1, C4 |
| `model/relation.go:161` | panic | `"model: %s.%s's tag has the option %q, but a %s relationship takes %s, each with a value"` | Reported | modeltag: C1, C4 |
| `model/relation.go:187` | panic | `"model: %s.%s is a %s relationship, so its tag names the morph_to relationship or the join table's columns it reads, as in model:\"%s,name=commentable\""` | Reported | modeltag: C4 |
| `model/relation.go:190` | panic | `"model: %s.%s is a %s relationship, so its tag names this model's relationship to the intermediate model and that model's relationship to the related model, as in model:\"%s,through=environments.deployments\""` | Reported | modeltag: C4 |
| `model/relation.go:201` | panic | `"model: %s.%s is tagged model:%q, but an aggregate names a relationship and its model's column, as in sum=posts.votes, or a relationship alone for exists, as in exists=posts"` | Reported | modeltag: C3, C8 |
| `model/relation.go:204` | panic | `"model: %s.%s aggregates a morph_to relationship, which refers to one model: filter with Has instead"` | Reported | modeltag: C8 |
| `model/relation.go:211` | panic | `"model: %s.%s is tagged model:%q, so it's %s or a pointer to one, but it's a %s"` | Reported | modeltag: C9 |
| `model/relation.go:226` | panic | `"model: %s.%s is a count, so its name is a relationship's followed by Count, such as CommentsCount for Comments"` | Reported | modeltag: C8 |
| `model/relation.go:229` | panic | `"model: %s.%s counts a morph_to relationship, which refers to one model, so it has no count: filter with Has instead"` | Reported | modeltag: C8 |
| `model/relation.go:264` | panic | `"model: %s.%s's tag has the option of_many=%s, but of_many is latest, oldest, max:column, or min:column"` | Reported | modeltag: C4, C13 |
| `model/relation.go:276` | panic | `"model: %s.%s is a morph_to relationship, so it's an interface that its models implement, such as Commentable, but it's a %s"` | Reported | modeltag: C5 |
| `model/relation.go:281` | panic | `"model: %s.%s is a %s relationship, so it's a pointer to a model, but it's a %s"` | Reported | modeltag: C5 |
| `model/relation.go:286` | panic | `"model: %s.%s is a %s relationship, so it's a slice of models, but it's a %s"` | Reported | modeltag: C5 |
| `model/relation.go:290` | panic | `"model: %s.%s's tag is model:%q, but a model tag is belongs_to, has_one, has_many, belongs_to_many, morph_to, morph_one, morph_many, morph_to_many, morphed_by_many, has_one_through, has_many_through, count, or an aggregate such as sum=posts.votes"` | Reported | modeltag: C3, C4 |
| `model/relation.go:293` | panic | `"model: %s.%s is a %s relationship, but %s holds a join row, which only a belongs_to_many relationship has"` | Reported | modeltag: C5 |
| `model/relation.go:317` | panic | `"model: %s has no relationship %q: it has none, so tag a field such as model:\"has_many\""` | Reported | modelrelation: C11, E4; modeltag: H5 |
| `model/relation.go:323` | panic | `"model: %s has no relationship %q: its relationships are %s"` | Reported | modelrelation: C11, E4; modeltag: H5, H6 |
| `model/relation.go:335` | panic | `"model: %s's %s is a morph_to relationship, so %q can't load past it: load each model's relationships with WithWhere(%q, func(q *model.Builder[M]) *model.Builder[M] { return q.With(...) })"` | Reported | modelrelation: E4 |
| `model/relation.go:360` | panic | `"model: %s's %s are %s models, but %s was given a function of a *model.Builder[%s]"` | Reported | modelrelation: D7, E10 |
| `model/relation.go:363` | panic | `"model: %s holds a join row, but %s's %s is a %s relationship, which has none"` | Reported | modelrelation: D7 |
| `model/relation.go:595` | panic | `"model: %s's tag has the option scope=%s, so %s has the method func (%[3]s) %[2]s(q *model.Builder[%[3]s]) *model.Builder[%[3]s]"` | Reported | modeltag: H8 |
| `model/relation.go:652` | panic | `"model: the %s relationship reads %s's %s column, but %s has no field for it"` | Reported | modeltag: H4, N9 |
| `model/relation.go:902` | panic | `"model: %s's %s is a morph_to relationship, which can point to different tables: filter it with HasWhere[Model](%q, ...)"` | Reported | modelrelation: D4, E7 |
| `model/relation.go:952` | panic | `"model: a count compares with =, <>, <, <=, >, or >=, not %q"` | Reported | modelrelation: E18 |
| `model/relation.go:966` | panic | `"model: %s's %s is a morph_to relationship, which refers to one model, so it has no count: filter with Has instead"` | Reported | modelrelation: D4 |
| `model/relation.go:1123` | panic | `"model: %s's %s is a morph_to relationship, which refers to one model, so it has no %s to order by"` | Reported | modelrelation: D4, E7 |
| `model/relation.go:1187` | panic | `"model: %s's %s is a morph_to relationship, which Related can't query: load it with model.Load, or read it with model.FindMorph"` | Reported | modelrelation: D4 |
| `model/relation.go:1209` | panic | `"model: pass at most one relationship name to %s"` | Reported | modelrelation: E24 |
| `model/relation.go:1221` | panic | `"model: %s has no relationship that %s can use for %s"` | Missed | MR34 |
| `model/relation.go:1225` | panic | `"model: %s has multiple relationships for %s: pass one of %s to %s"` | Missed | MR34 |
| `model/relation.go:1257` | panic | `"model: pass a relationship name to %s when using keys of type %s"` | Reported | modelrelation: E24 |
| `model/route.go:65` | panic | `"model.FromRoute accepts at most one route parameter; pass the name that identifies the model"` | Reported | modelcolumn: E24 |
| `model/route.go:115` | error | `"model: %s has no %s column"` | Missed | MR16 |
| `model/route.go:166` | panic | `"model: %s's RouteKeyName names %q, which isn't one of its columns"` | Reported | modelcolumn: B11 |
| `model/rule.go:85` | panic | `"model: Unique[%s].Ignore takes a %s, *%[1]s, or an ID, not %T"` | Reported | modelcolumn: N7 |
| `model/rule.go:308` | panic | `"model: %s[%s] requires a model type, not a join-row wrapper"` | Reported | modelcolumn: E3 |
| `model/rule.go:323` | panic | `"model: %s[%s] accepts at most one column name, got %d"` | Reported | modelcolumn: E24 |
| `model/rule.go:333` | panic | `"model: Unique[%s]() inferred column %q from field %q, but %s has no such column (its columns are %s; pass the column name explicitly, as in model.Unique[%[1]s](\"column\"))"` | Missed | MR2 |
| `model/through.go:22` | panic | `"model: %s.%s reads %s models, but %s's %s reads %s models"` | Reported | modeltag: H5 |
| `model/through.go:37` | panic | `"model: %s.%s reaches its models through %s's %s, which is a %s relationship, but a through relationship reaches them through has_one, has_many, morph_one, or morph_many relationships without of_many"` | Reported | modeltag: H5 |
| `model/through.go:64` | panic | `"model: %s writes through %s's %s, but a through relationship only reads: write through %s's %s relationship instead"` | Reported | modelrelation: E7, P8 |
| `model/wrap.go:55` | error | `"model: %s's %s column is a %s, which the value can't fill: %w"` | Missed | MR12 |
| `model/write.go:163` | panic | `"model: %s creates a model whose row refers to the %s, but %s's %s is the %s's own type and key columns: create the parent with model.Create, then set it with model.Associate"` | Reported | modelrelation: D4, E7 |
| `model/write.go:168` | panic | `"model: %s's %s are %s models, but %s was given a %s"` | Reported | modelrelation: D8 |
| `model/write.go:171` | panic | `"model: %s creates a model whose row refers to the %s, but %s's %s is the %s's foreign key: create the %s with model.Create, then set the key"` | Reported | modelrelation: E8 |
| `model/write.go:215` | error | `"model: %s sets the keys of %s's %s, which refer to its %s, but this %s's %s is null"` | Missed | MR15 |
| `model/write.go:230` | error | `"model: %s sets %s.%s to the %s's %s: %w"` | Missed | MR10 |
| `model/write.go:234` | error | `"model: %s sets %s.%s to the %s's morph name: %w"` | Missed | MR10 |
| `model/write.go:248` | panic | `"model: %s takes a model, but %s holds a %s with its join row: pass the %[3]s it embeds, such as &x.%[3]s"` | Reported | modelcolumn: E3, P16 |
| `model/write.go:643` | error | `"model: %s needs at least one lookup attribute: use model.Create to insert without a lookup"` | Missed | MR36 |
| `model/write.go:827` | error | `"model: %s writes a %s that exists, but this one's ID is zero: insert it with model.Create"` | Missed | MR14 |
| `factory/factory.go:422` | error | `"factory: InsertMany doesn't create related models, but the %s factory has a Has or Attach: use CreateMany"` | Missed | #9 |
| `factory/factory.go:503` | error | `"factory: InsertMany can't create a %s for the %s relationship: pass For a model that exists, or Recycle one"` | Missed | #9 |
| `factory/factory.go:627` | panic | `"factory: %s takes a model or a factory, but was given a %T"` | Reported | modelrelation: P21 |
| `factory/factory.go:630` | panic | `"factory: %s takes a %s that exists, but its ID is zero: create it first"` | Reported | modelrelation: P21 |
| `factory/faker.go:189` | panic | `"factory: Words requires a non-negative count"` | Reported | faker: P24 |
| `factory/faker.go:239` | panic | `"factory: Paragraphs requires a non-negative count"` | Reported | faker: P24 |
| `factory/faker.go:256` | panic | `"factory: Number requires low to be less than or equal to high"` | Reported | faker: P24 |
| `factory/faker.go:268` | panic | `"factory: Decimal supports 0 to 18 decimal places"` | Reported | faker: P24 |
| `factory/faker.go:271` | panic | `"factory: Decimal requires low to be less than or equal to high"` | Reported | faker: P24 |
| `factory/faker.go:280` | panic | `"factory: Decimal range overflows when scaled"` | Reported | faker: P24 |
| `factory/faker.go:315` | panic | `"factory: Float bounds must be finite numbers"` | Out of scope | No constant is NaN or infinite, and `faker` reads constants alone. |
| `factory/faker.go:318` | panic | `"factory: Float requires low to be less than or equal to high"` | Reported | faker: P24 |
| `factory/faker.go:336` | panic | `"factory: Pick needs at least one item"` | Reported | faker: P24 |
| `factory/faker.go:358` | panic | `"factory: %v requires a non-negative duration"` | Reported | faker: P24 |
| `factory/faker.go:372` | panic | `"factory: Between requires start to be on or before end"` | Out of scope | `Between` takes two `time.Time` values, which only calls such as `time.Date` give. #9 leaves it out. |
| `factory/faker.go:385` | panic | `"factory: PastDate requires a non-negative duration"` | Reported | faker: P24 |
| `factory/faker.go:396` | panic | `"factory: FutureDate requires a non-negative duration"` | Reported | faker: P24 |
| `factory/faker.go:407` | panic | `"factory: DateBetween requires start to be on or before end"` | Missed | MR40 |
| `factory/faker.go:547` | panic | `"factory: Alphanumeric requires a non-negative length"` | Reported | faker: P24 |
| `factory/faker.go:573` | panic | `"factory: the faker's hasher can't hash a password: %v"` | Missed | MR23 |
| `factory/faker.go:669` | panic | `"factory: Unique().Alphanumeric requires a non-negative length"` | Reported | faker: P24 |
| `factory/faker.go:677` | panic | `"factory: Unique().Alphanumeric(%d) gave out nearly every string of %[1]d characters"` | Missed | MR33 |
| `factory/faker.go:685` | panic | `"factory: Unique().Number requires low to be less than or equal to high"` | Reported | faker: P24 |
| `factory/faker.go:702` | panic | `"factory: Unique().Number gave out every number from %d to %d"` | Missed | MR33 |
| `schedule/cron.go:55` | error | `"the cron expression %q: %w"` | Reported | schedule: T1, T4 |
| `schedule/cron.go:71` | error | `"the cron expression %q needs five fields, such as */5 8-17 * * MON-FRI"` | Reported | schedule: T4, T7 |
| `schedule/cron.go:100` | error | `"the %s step %q isn't a whole number above zero"` | Reported | schedule: T4, T18 |
| `schedule/cron.go:117` | error | `"the %s range %q runs backward"` | Reported | schedule: T4, T18 |
| `schedule/cron.go:145` | error | `"the %s %q isn't from %d to %d"` | Reported | schedule: T4, T18 |
| `schedule/frequencies.go:40` | error | `"%v"` | Reported | schedule: T7, T10 |
| `schedule/frequencies.go:138` | error | `"%v"` | Reported | schedule: T6, T10 |
| `schedule/run.go:109` | error | `"schedule: a scheduled task failed"` | Out of scope | `Run` returns it after a task fails at run time. It isn't `Check`'s. |
| `schedule/run.go:246` | error | `"a listener of the task failed"` | Out of scope | It describes a task's trace span when a listener of the task fails at run time. No call returns it. |
| `schedule/run.go:505` | error | `"schedule: a signal ended the process"` | Out of scope | `ExitError` reports a signal that ended a task's process, which happens at run time. |
| `schedule/run.go:508` | error | `"schedule: the process exited with status %d"` | Out of scope | `ExitError` reports a task's process exit status, which the process gives at run time. |
| `schedule/run.go:530` | error | `"panic: %v"` | Out of scope | `PanicError` reports a panic in a task's function when it runs. |
| `schedule/schedule.go:153` | error | `"the command line %q %v"` | Reported | schedule: T22, T18 |
| `schedule/schedule.go:155` | error | `"the command line is empty"` | Reported | schedule: T22, T18 |
| `schedule/schedule.go:281` | error | `"has an unmatched quote or escape"` | Reported | schedule: T22, T18 |
| `schedule/task.go:151` | error | `"the overlap lock needs a lifetime longer than zero, but it was given %s"` | Reported | schedule: T23, T18 |
| `schedule/task.go:182` | error | `"%v"` | Reported | schedule: T6, T10 |
| `schedule/task.go:186` | error | `"%v"` | Reported | schedule: T6, T10 |
| `schedule/task.go:273` | error | `"a function needs a name"` | Reported | schedule: T13, T18 |
| `schedule/task.go:275` | error | `"only commands, programs, and shell commands have output to send to a file: log from a function or job instead"` | Reported | schedule: T13, T18 |
| `schedule/task.go:277` | error | `"OnQueue and OnConnection only apply to jobs scheduled with Schedule.Job"` | Reported | schedule: T13, T18 |
| `schedule/task.go:279` | error | `"the scheduler's commands can't be scheduled"` | Reported | schedule: T13, T18 |
| `schedule/task.go:281` | error | `"the application has no command named %s"` | Missed | #11 |
| `schedule/task.go:289` | error | `"schedule: the task %s: %s"` | Reported | schedule: T1, T18 |
| `schedule/task.go:382` | error | `"the time %q isn't a time of day such as 13:00"` | Reported | schedule: T6, T18 |
| `task/task.go:184` | panic | `"task.Map: the limit is %d, but it must be at least 1, such as 5"` | Reported | schedule: T32, T33 |
| `task/task.go:226` | panic | `"task.Each: the limit is %d, but it must be at least 1, such as 5"` | Reported | schedule: T32, T33 |
| `task/task.go:247` | panic | `"task.First: pass at least one function"` | Reported | schedule: T32, T33 |
| `task/task.go:319` | error | `"task: the work didn't finish within %s"` | Missed | MR43 |
| `auth/auth.go:92` | panic | `"auth: this route's authentication logs in %s, not %s"` | Missed | #6, MR260 |
| `auth/auth.go:153` | error | `"Unauthenticated."` | Out of scope | `ErrUnauthenticated` answers a guest who asks for what needs a user. Whether a request is a guest's depends on what the client sent, or on the user that the application gives `WithUser`. |
| `auth/auth.go:172` | panic | `"auth: this route's authentication logs in %s, not %s"` | Missed | #6 |
| `auth/auth.go:183` | panic | `"auth: ctx has no authentication for %s: on a route, append auth.Session[%[1]s]{} to the web middleware group, after StartSession, enable personal access tokens with m.Tokens = true, or protect the route with auth.Via; %s"` | Reported | authconfig: U63 |
| `auth/auth.go:192` | panic | `"auth: ctx has no authentication: on a route, append auth.Session to the web middleware group, after StartSession, enable personal access tokens with m.Tokens = true, or protect the route with auth.Via; %v"` | Reported | authconfig: U63 |
| `auth/credentials.go:97` | error | `"auth: invalid two-factor secret length"` | Out of scope | The secret is what a `two_factor` column holds, decrypted. |
| `auth/credentials.go:181` | error | `"auth: TwoFactorCredentials doesn't encode as JSON, so secrets stay on the server; tag the field json:\"-\""` | Missed | MR20 |
| `auth/credentials.go:295` | error | `"auth: couldn't generate two-factor QR code: %w"` | Out of scope | The text is too long for a QR code only when the name of the application or of the account is, which the configuration and the user give. |
| `auth/credentials.go:357` | error | `"auth: couldn't generate two-factor secret: %w"` | Out of scope | It fails only when the machine gives no random bytes, which `crypto/rand` never reports. |
| `auth/credentials.go:433` | error | `"auth: couldn't generate recovery codes: %w"` | Out of scope | It fails only when the machine gives no random bytes, which `crypto/rand` never reports. |
| `auth/credentials.go:464` | error | `"auth: invalid pending two-factor setup"` | Out of scope | The setup is what the session of the visitor holds, decrypted. |
| `auth/guard.go:56` | error | `"auth: invalid credentials"` | Internal | It is the cause in the `*web.InputError` of a wrong login, whose own words are the field's message. A program compares it with `errors.Is`. |
| `auth/guard.go:97` | error | `"auth: Session[%s] needs a session: append it to the web middleware group, after StartSession"` | Missed | #6 |
| `auth/guard.go:148` | error | `"auth: Via[%s].OrSession() needs a session guard: move the route to the web group, add auth.Session[%[1]s]{} after StartSession, or remove .OrSession() on stateless routes"` | Missed | MR53 |
| `auth/guard.go:154` | error | `"auth: Via[%s].OrSession() needs auth.Session[%[1]s]{}, but this route's session guard logs in %s"` | Missed | MR53 |
| `auth/guard.go:832` | panic | `"auth: RequireVerifiedEmail reads whether %s verified their email, but %[1]s doesn't implement auth.MustVerifyEmail: add HasVerifiedEmail and EmailForVerification methods with value receivers"` | Missed | #6 |
| `auth/guard.go:902` | error | `"auth: %s needs a session, but this request uses a request guard or auth.WithUser instead of auth.Session"` | Reported | authconfig: U63 |
| `auth/middleware.go:79` | error | `"Your email address is not verified."` | Out of scope | It answers a user who hasn't verified their email address, which the database says. |
| `auth/middleware.go:116` | error | `"auth: RequirePassword needs a session: use it on routes with StartSession and auth.Session"` | Reported | authconfig: U63 |
| `auth/middleware.go:132` | error | `"Password confirmation required."` | Out of scope | It answers a user who hasn't confirmed their password lately, which the session says. |
| `auth/middleware.go:181` | panic | `"auth: Via requires a non-nil guard function"` | Missed | MR53 |
| `auth/middleware.go:201` | panic | `"auth: RequestGuard.Or requires a non-nil guard function"` | Missed | MR53 |
| `auth/passwords.go:26` | error | `"auth: invalid password reset token"` | Internal | It is the cause in the `*web.InputError` of a wrong reset link, whose own words are the field's message. A program compares it with `errors.Is`. |
| `auth/policy.go:84` | error | `"%v"` | Out of scope | `Allow` gives `Deny` the words that a denied user sees. A denial is a policy's answer, not a mistake in the program. |
| `auth/scopes.go:104` | error | `"Invalid scope provided."` | Missed | MR53 |
| `auth/scopes.go:108` | error | `"Invalid scope provided."` | Missed | MR53 |
| `auth/tokens.go:58` | error | `"auth: load the token with auth.FindToken before revoking it"` | Reported | authresult: U59 |
| `auth/tokens.go:152` | error | `"auth: enable personal access tokens by setting m.Tokens = true in bootstrap/app.go"` | Reported | authconfig: U62 |
| `auth/tokens.go:155` | error | `"auth: personal access tokens belong to %s, not %s"` | Reported | authconfig: U62 |
| `auth/two_factor.go:52` | error | `"Two-factor authentication is required."` | Out of scope | `ErrTwoFactorRequired` asks a user who set up two-factor authentication for a code. Whether one did is in the database. |
| `auth/two_factor.go:180` | error | `"auth: %s implements auth.TwoFactorAuthenticatable, so Laravel needs a route named %q to show the two-factor challenge form"` | Missed | MR53 |
| `auth/two_factor.go:449` | error | `"Your two-factor settings changed. Please try again."` | Out of scope | It answers a user whose settings another request changed. |
| `auth/two_factor.go:548` | error | `"auth: %s doesn't implement auth.TwoFactorAuthenticatable: add TwoFactorCredentials and TwoFactorAccount methods with value receivers"` | Missed | MR53 |
| `auth/two_factor.go:573` | error | `"auth: %T doesn't implement auth.TwoFactorUpdater[%s]: embed auth.ModelUsers[%[2]s] or implement UpdateTwoFactor"` | Missed | MR53 |
| `auth/two_factor.go:620` | error | `"auth: couldn't generate random token: %w"` | Out of scope | It fails only when the machine gives no random bytes, which `crypto/rand` never reports. |
| `auth/users.go:21` | error | `"auth: no user matches"` | Out of scope | The rows of the database decide it. |
| `auth/users.go:183` | error | `"auth: %s needs a two_factor column"` | Reported | modelcolumn: U61 |
| `auth/verification.go:26` | error | `"This verification link is invalid."` | Out of scope | It depends on the link that the user followed, and when. |
| `auth/verification.go:125` | error | `"auth: VerifyEmail stores the verification with the application's Users, but %T has no MarkEmailAsVerified method: add one, or embed auth.ModelUsers"` | Reported | authconfig: U55 |
| `auth/verification.go:146` | error | `"This link has expired."` | Out of scope | It depends on the link that the user followed, and when. |
| `auth/verification.go:148` | error | `"Invalid signature."` | Out of scope | It depends on the link that the user followed, and when. |
| `validation/rule/date.go:209` | panic | `"validation: rule.%s requires a valid date.Date (pass &f.Field to compare against another field)"` | Reported | validationrule: K30 |
| `validation/rule/date.go:216` | panic | `"validation: rule.%s requires a non-zero time.Time (pass &f.Field to compare against another field)"` | Reported | validationrule: K30 |
| `validation/rule/date.go:228` | panic | `"validation: rule.%s takes a field pointer, date.Date, or time.Time, not %T"` | Reported | validationrule: K30 |
| `validation/rule/format.go:238` | panic | `"regexp: Compile(%v): %v"` | Reported | validationrule: K1 |
| `validation/rule/format.go:244` | panic | `"regexp: Compile(%v): %v"` | Reported | validationrule: K1 |
| `validation/rule/rule.go:97` | panic | `"validation: rule.%s must be used inside validation.For"` | Missed | MR71 |
| `validation/rule/rule.go:219` | panic | `"validation: rule.Each must be used inside validation.For"` | Missed | MR71 |
| `validation/rule/rule.go:239` | panic | `"validation: rule.When must be used directly inside validation.For"` | Missed | MR71 |
| `routing/channels.go:127` | error | `"unauthenticated"` | Internal | `errUnauthenticated`, which `Channels.authorize` answers with a 403 and logs in other words (`channels.go:228`), so no user sees it. |
| `routing/channels.go:138` | panic | `"routing: the broadcast channel %s is registered twice"` | Reported | broadcastchannel: Z17 |
| `routing/channels.go:148` | panic | `"routing: the broadcast channel %s isn't a channel name with {parameters}"` | Reported | broadcastchannel: Z12 |
| `routing/channels.go:154` | panic | `"routing: the broadcast channel %s has an invalid or repeated parameter %s"` | Reported | broadcastchannel: Z12 |
| `routing/channels.go:235` | error | `"the channel's callback refused it: %w"` | Out of scope | It wraps the error that the application's own channel callback returns for a request. |
| `routing/constraint.go:89` | panic | `"routing.Matches: %v"` | Reported | routetable: R24 |
| `routing/constraint.go:142` | error | `"it restricts the parameter %q, but the route has no such parameter"` | Reported | routetable: R21, R22 |
| `routing/limits.go:88` | error | `"routing: %s took longer than %s to answer"` | Out of scope | It reports a handler that takes longer than its route's timeout, which depends on what the handler does when it runs. |
| `routing/pattern.go:20` | error | `"a route's path can't contain spaces"` | Reported | routetable: R1, R4 |
| `routing/pattern.go:45` | error | `"only the last parameters of a path may be optional, and %q follows one"` | Reported | routetable: R1, R4 |
| `routing/pattern.go:47` | error | `"%q matches the rest of the path, so it must come last"` | Reported | routetable: R1, R4 |
| `routing/pattern.go:52` | error | `"the parameter %q appears twice"` | Reported | routetable: R1, R4 |
| `routing/pattern.go:103` | error | `"%q isn't a domain parameter: write {name}"` | Missed | #7 |
| `routing/pattern.go:111` | error | `"the domain %q must be host labels or {parameters}, without a scheme or a port"` | Missed | #7 |
| `routing/pattern.go:189` | error | `"it redirects to %q, but the route has no %q parameter"` | Missed | #7 |
| `routing/table.go:29` | error | `"%s: %s: %w"` | Internal | It wraps the route's own problem, which has a row of its own, and adds only the route and its place. |
| `routing/table.go:37` | error | `"%s: %s: the name %q already belongs to %s"` | Reported | routetable: R19 |
| `routing/table.go:45` | error | `"%s: %s: %w"` | Internal | It wraps the fallback's own problem, which has a row of its own, and adds only the fallback and its place. |
| `routing/table.go:49` | error | `"routing: %d of the routes can't be registered:\n%w"` | Internal | It counts the routes that can't be registered, and lists the problem of each, which has a row of its own. |
| `routing/table.go:192` | error | `"the handler is nil"` | Missed | #7 |
| `routing/table.go:206` | error | `"the parameter %q is in both the domain and the path"` | Missed | #7 |
| `routing/table.go:243` | error | `"%v"` | Reported | routetable: R18 |
| `middleware/csrf.go:27` | error | `"CSRF token mismatch."` | Out of scope | It answers a request whose CSRF token isn't the session's. |
| `middleware/csrf.go:75` | error | `"middleware: ValidateCSRFToken needs a session: it must run inside the StartSession middleware"` | Missed | #7 |
| `middleware/csrf.go:101` | error | `"Origin mismatch."` | Out of scope | It answers a request from another origin, as its headers say. |
| `middleware/feature.go:96` | panic | `"middleware: RequireFeature(%s) needs a scope of type %s: chain .For(func(r *web.Request) (%[2]s, error) { ... }) or attach authentication middleware for %[2]s"` | Missed | #7 |
| `middleware/feature.go:103` | panic | `"middleware: RequireFeature(%s) checks %s, but %s %s authenticates %s: chain .For(...) to load %[2]s"` | Missed | #7 |
| `middleware/session.go:114` | error | `"middleware: SESSION_DRIVER is %q, but this StartSession has no Store, so it would keep sessions in cookies: give it a Store, or keep the StartSession that the web middleware group starts with"` | Missed | MR95 |
| `middleware/session.go:116` | error | `"middleware: the cookie session driver requires the EncryptCookies middleware"` | Missed | MR95 |
| `middleware/session.go:118` | error | `"middleware: the cookie session driver requires the %s cookie to be encrypted: remove it from EncryptCookies.Except"` | Missed | MR95 |
| `middleware/session.go:166` | error | `"web: the %s cookie payload is %d bytes, and browsers ignore cookies over %d bytes, so they won't keep it: store less in it, or, for the session cookie, choose another session driver"` | Out of scope | It depends on what the application keeps in the session when it runs. |
| `middleware/signature.go:26` | error | `"This link has expired."` | Out of scope | It answers a request whose signed URL has expired. |
| `middleware/signature.go:28` | error | `"Invalid signature."` | Out of scope | It answers a request whose URL doesn't have a valid signature. |
| `queue/attempt.go:48` | error | `"queue: the job failed"` | Out of scope | `Fail` gives the error to a job that asks to fail without a reason. |
| `queue/attempt.go:56` | error | `"queue: the job released itself for %s"` | Internal | The worker reads it as a release and never shows its words. |
| `queue/attempt.go:59` | error | `"queue: the job deleted itself"` | Internal | The worker reads it as a deletion and never shows its words. |
| `queue/attempt.go:80` | error | `"queue: %s ran longer than its %s timeout"` | Out of scope | It reports a job that ran longer than its timeout. |
| `queue/attempt.go:99` | error | `"queue: the job panicked: %v"` | Out of scope | It carries the value that the application's own code panicked with. |
| `queue/attempt.go:131` | panic | `"queue: AttemptOf needs the context of a job's run, which Handle, its middleware, and Failed receive"` | Missed | MR233 |
| `queue/attempt.go:176` | panic | `"queue: AddToBatch needs a job of a batch"` | Missed | MR233 |
| `queue/attempt.go:186` | panic | `"queue: CancelBatch needs a job of a batch"` | Missed | MR233 |
| `queue/attempt.go:294` | error | `"queue: %s has run out of its RetryFor, so it won't be retried: %w"` | Out of scope | It reports a failed job whose `RetryFor` ends before its next try, which depends on when it runs. |
| `queue/batch.go:234` | error | `"queue: a chain in a batch can't hold another batch"` | Reported | queuejob: J26 |
| `queue/queue.go:684` | error | `"queue: the %s's %s callback %T has no %s method"` | Reported | queuejob: J22 |
| `queue/batch.go:308` | error | `"queue: batches keep their progress in the database, but the application has none: set DATABASE_URL"` | Missed | MR231 |
| `queue/batch.go:398` | error | `"queue: failed jobs aren't kept, so the batch's failed jobs can't be retried"` | Missed | MR231 |
| `queue/batch.go:405` | error | ``"queue: no batch has the ID `%s`"`` | Out of scope | It reports a batch ID that the batches table doesn't hold, which is database contents. |
| `queue/batch.go:407` | error | ``"queue: batch `%s` was cancelled, so its failed jobs can't be retried: dispatch it with `AllowFailures` to retry its failed jobs"`` | Out of scope | It reports a batch that was cancelled, which is database contents. |
| `queue/batch_store.go:53` | error | `"queue: the batch couldn't be encoded: %w"` | Internal | The options hold callbacks that are encoded already (`queue/queue.go:649`), so they always encode. |
| `queue/batch_store.go:173` | error | `"queue: the options of the batch %s couldn't be read: %w"` | Out of scope | It reads the options from the row of the batch, which is database contents. |
| `queue/chain.go:145` | error | `"queue: a chain can't hold another chain: add its jobs with Then"` | Reported | queuejob: J26 |
| `queue/driver.go:124` | error | `"%v"` | Internal | It is a call of a driver's `Fail`, which writes no words. The test takes it for `validation`'s `Field.Fail`, by its name. |
| `queue/failed.go:142` | error | `"queue: the job's connection %s isn't a queue connection anymore"` | Out of scope | It reads the connection from the row of a failed job, which is database contents. |
| `queue/failed.go:164` | error | `"queue: another dispatch of %s holds its unique lock"` | Out of scope | It reports a lock that another job holds in the cache. |
| `queue/fake.go:115` | panic | `"%v"` | Missed | #15 |
| `queue/fake.go:142` | panic | `"%v"` | Missed | #15 |
| `queue/job.go:202` | error | `"the job %s needs a positive UniqueFor duration, not %s"` | Missed | MR232 |
| `queue/job.go:205` | error | `"the job %s can't be both unique and debounced: choose Unique or UniqueFor to keep the first dispatch, or DebounceFor to keep the latest"` | Reported | queuejob: J12 |
| `queue/job.go:208` | error | `"the job %s waits at most %s, less than it debounces for"` | Missed | #12 |
| `queue/job.go:278` | error | `"a job is nil: list a value of each job type, such as jobs.ProcessPodcast{}"` | Reported | queuejob: J12 |
| `queue/job.go:295` | error | `"the method %s.%s has a pointer receiver, so the queue would ignore it: use a value receiver, or register a *%s instead"` | Reported | queuejob: J12 |
| `queue/job.go:318` | error | `"the method %s.%s has the wrong signature: it takes %s and returns an error"` | Reported | queuejob: J12 |
| `queue/job.go:330` | error | `"the method %s.Middleware has the wrong signature: it takes no arguments and returns []queue.Middleware"` | Reported | queuejob: J12 |
| `queue/job.go:338` | error | `"the method %s.UniqueID has the wrong signature: it takes no arguments and returns a string"` | Reported | queuejob: J12 |
| `queue/job.go:344` | error | `"the method %s.DebounceID has the wrong signature: it takes no arguments and returns a string"` | Reported | queuejob: J12 |
| `queue/job.go:350` | error | `"the method %s.JobName has the wrong signature: it takes no arguments and returns a string"` | Reported | queuejob: J12 |
| `queue/job.go:356` | error | `"the method %s.JobOptions has the wrong signature: it takes no arguments and returns queue.Options"` | Reported | queuejob: J12 |
| `queue/job.go:373` | error | `"the job %s has an empty JobName"` | Missed | #12 |
| `queue/job.go:375` | error | `"%s isn't a job or a callback: give it a method Handle(ctx context.Context) error"` | Reported | queuejob: J12, J13 |
| `queue/job.go:377` | error | `"%s is a job and a callback: give its Then, Catch, or Finally to a type of its own"` | Reported | queuejob: J12 |
| `queue/job.go:519` | error | `"queue: the job %s couldn't be read back: %v"` | Missed | MR377, MR378, MR379, MR383 |
| `queue/job.go:536` | error | `"queue: no job type is named %v: list it in laravel.Options.Jobs, or give the renamed type a JobName method that returns its old name"` | Out of scope | It reports a job in the queue whose type was renamed or removed since it was dispatched. |
| `queue/models.go:41` | error | `"queue: the job %s can't run, because no %s has the %s %s any more"` | Out of scope | It reports a model of the job whose row is gone, which is database contents. |
| `queue/models.go:115` | error | `"the job %s has model fields, so it can't embed %s: give it a field name, tagged json:\",inline\" to keep its fields at the top level"` | Missed | #12 |
| `queue/models.go:126` | error | `"the field %s.%s has the tag queue:%q: use queue:\"model\", or queue:\"model,connection=name\" for a model in another database"` | Missed | #12 |
| `queue/models.go:129` | error | `"the model field %s.%s is unexported, so the queue can't store it"` | Missed | #12 |
| `queue/models.go:141` | error | `"the field %s.%s is tagged queue:\"model\", so it holds a model, a pointer to one, or a slice of them: %w"` | Missed | #12 |
| `queue/models.go:169` | error | `"queue: the job %s has model fields, which read from the default database, but Config.Databases has none"` | Missed | MR231 |
| `queue/models.go:172` | error | `"queue: the job %s reads its %s field from the database connection %q, which isn't in config.Database.Connections"` | Missed | MR231 |
| `queue/models.go:192` | error | `"queue: the job %s's %s field holds a %s with no ID: create it before you dispatch the job"` | Missed | #12 |
| `queue/payload.go:111` | error | `"queue: the job %s couldn't carry its context: %w"` | Missed | #15 |
| `queue/payload.go:123` | error | `"queue: the context of the job %s couldn't be read: %w"` | Out of scope | It reads what the queue stored when the job was dispatched, at run time. |
| `queue/payload.go:137` | error | `"queue: the job %s couldn't be encoded: %w"` | Internal | The payload holds data that is encoded already, so it always encodes. |
| `queue/payload.go:146` | error | `"queue: a queued job couldn't be read: %w"` | Out of scope | It reads what the queue stored when the job was dispatched, at run time. |
| `queue/payload.go:149` | error | `"queue: the job %s was queued in payload format %d, which this application can't read"` | Out of scope | It reads what the queue stored when the job was dispatched, at run time. |
| `queue/queue.go:162` | error | `"queue: %w"` | Reported | queuejob: J12 |
| `queue/queue.go:164` | error | `"queue: %s and %s are both named %s: give one a JobName method"` | Missed | #12 |
| `queue/queue.go:175` | error | `"laravel: QUEUE_CONNECTION is set to %q, which isn't a queue connection: use one of %v"` | Missed | MR231 |
| `queue/queue.go:206` | panic | `"queue: there is no queue connection named %q: add it to config.Queue.Connections"` | Missed | MR231 |
| `queue/queue.go:309` | error | `"queue: the deduplication ID %s would go to %d jobs, and a FIFO queue keeps only the first: dispatch each job with an ID of its own"` | Missed | #12 |
| `queue/queue.go:345` | error | `"queue: there is no queue connection named %q: add it to config.Queue.Connections"` | Missed | MR231 |
| `queue/queue.go:594` | error | `"queue: there is no queue connection named %q"` | Missed | MR231 |
| `queue/queue.go:611` | error | `"queue: there is no queue connection named %q"` | Missed | MR231 |
| `queue/queue.go:649` | error | `"queue: %s is a callback, not a job: give it to a batch's Then, Catch, or Finally, or a chain's Catch"` | Missed | MR228 |
| `queue/queue.go:653` | error | `"queue: the job %s couldn't be encoded: %w"` | Missed | MR301, MR302, MR303 |
| `queue/queue.go:657` | error | `"queue: %w"` | Missed | #12, MR232, MR335 |
| `queue/queue.go:688` | error | `"queue: the callback %s couldn't be encoded: %w"` | Missed | MR301, MR302, MR303 |
| `queue/queue.go:697` | error | `"queue: %T isn't a job the application knows: add %T{} to laravel.Options.Jobs"` | Reported | queuejob: J18, J26 |
| `queue/queue.go:744` | error | `"queue: the job's connection %s isn't a queue connection anymore"` | Out of scope | It reports a stored job whose connection was removed from the configuration since it was dispatched. |
| `queue/worker.go:74` | error | `"queue: there is no queue connection named %q"` | Missed | MR231 |
| `queue/worker.go:156` | error | `"queue: %s has run past its RetryFor"` | Out of scope | It reports a job that ran past its `RetryFor`, which depends on when it runs. |
| `queue/worker.go:159` | error | `"queue: %s has been attempted more than its %d Tries allow"` | Missed | MR369, MR370, MR371 |
| `queue/worker.go:166` | error | `"queue: %s stopped its worker, and that was the last of its %d MaxErrors"` | Out of scope | It reports a job that stopped its worker too often, which depends on how it runs. |
| `queue/worker.go:538` | error | `"queue: a batch can't hold another batch"` | Reported | queuejob: J26 |
| `queue/worker.go:545` | error | `"queue: a chain in a batch can't hold another batch"` | Missed | MR500 |
| `workflow/advance.go:92` | error | `"the workflow %s isn't one the application knows: add a value of its type to laravel.Options.Workflows"` | Out of scope | It reports a stored run whose workflow was renamed, or taken off the list, since it started. |
| `workflow/advance.go:151` | error | `"the Handle of the workflow %s exited without returning, such as with runtime.Goexit"` | Out of scope | It reports a `Handle` that ended its goroutine, which the application's own code does when it runs. |
| `workflow/advance.go:184` | error | `"the workflow panicked: %v"` | Out of scope | It carries the value that the application's own code panicked with. |
| `workflow/advance.go:196` | error | `"the workflow %s returned a value that doesn't encode as JSON: %w"` | Missed | MR301, MR302 |
| `workflow/advance.go:234` | error | `"workflow: the lease of the run %s couldn't be renewed: %w"` | Out of scope | It reports a store that fails while a run is in progress. |
| `workflow/advance.go:243` | error | `"workflow: the status of the run %s couldn't be read after losing its lease: %w"` | Out of scope | It reports a store that fails while a run is in progress. |
| `workflow/advance.go:277` | error | `"the input of the workflow %s doesn't decode as %s: %w"` | Missed | MR377, MR378, MR379 |
| `workflow/advance.go:292` | error | `"the Failed method of the workflow %s panicked: %v"` | Out of scope | It carries the value that the application's own code panicked with. |
| `workflow/advance.go:416` | error | `"workflow: the run couldn't carry its context: %w"` | Missed | #15 |
| `workflow/advance.go:432` | error | `"workflow: the run's context values couldn't be read: %w"` | Out of scope | It reads what the store kept when the run started, at run time. |
| `workflow/advance.go:443` | error | `"workflow: a listener of %T panicked: %v"` | Out of scope | It carries the value that a listener of the application panicked with. |
| `workflow/database.go:178` | error | `"workflow: the run %s has an invalid status: %w"` | Out of scope | It reads the status from the row of a run, which is database contents. |
| `workflow/database.go:294` | error | `` "workflow: the token `%s` changed hands too often to claim" `` | Out of scope | It reports a token that other runs claim at the same time, which is database contents. |
| `workflow/database.go:381` | error | `` "workflow: the run with the unique key `%s` couldn't be saved" `` | Out of scope | It reports a key that other runs claim at the same time, which is database contents. |
| `workflow/database.go:536` | error | `` "workflow: the token `%s` got too many resumes at once to number its value" `` | Out of scope | It reports a token that is resumed many times at once, which is database contents. |
| `workflow/run.go:237` | error | `` "the step `%s` of the workflow %s recorded a value that doesn't decode as %s: %w" `` | Missed | MR379, MR381 |
| `workflow/run.go:330` | error | `"workflow: step timeout"` | Internal | `attempt` takes it for a timeout, and gives words of its own (`workflow/run.go:391`). |
| `workflow/run.go:367` | error | `"the step panicked: %v"` | Out of scope | It carries the value that the application's own code panicked with. |
| `workflow/run.go:370` | error | `"the step's work exited without returning"` | Out of scope | It reports a step that ended its goroutine, which the application's own code does when it runs. |
| `workflow/run.go:387` | error | `"the step ran longer than its timeout of %s"` | Out of scope | It reports a step that ran longer than its timeout. |
| `workflow/run.go:391` | error | `"the step ran longer than its timeout of %s"` | Out of scope | It reports a step that ran longer than its timeout. |
| `workflow/run.go:398` | error | `"the step returned a value that doesn't encode as JSON: %w"` | Missed | MR301, MR302, MR381 |
| `workflow/run.go:431` | panic | `"workflow.CurrentStep needs the ctx that a step's work receives, but ctx isn't one: call it inside the work of run.Step"` | Reported | workflow: J28 |
| `workflow/run.go:503` | error | `` "the step `%s` failed: %s" `` | Out of scope | `Error` gives the error that a step of the application returned when it ran. |
| `workflow/run.go:609` | error | `"the workflow %s sleeps without a name while a task is outstanding: name the sleep, as in run.Sleep(d, workflow.Named(\"..\")), or wait for the task first"` | Reported | workflow: J24 |
| `workflow/run.go:657` | error | `` "the wait for `%s` of the workflow %s has no timeout, but timed out: give it the timeout it had, with run.WaitWithin" `` | Out of scope | It reports a run whose code lost the timeout of a wait after the wait began, which the store tells. |
| `workflow/run.go:686` | error | `"the workflow %s generates a token while a task is outstanding: wait for the task first"` | Reported | workflow: J24 |
| `workflow/run.go:717` | error | `` "the workflow %s waits for the token `%s`, which the unfinished run %s owns: give each run its own token, such as one with the record's ID" `` | Out of scope | It reports a token that another unfinished run owns, which the store tells. |
| `workflow/run.go:745` | error | `` "the value resumed for the token `%s` of the workflow %s doesn't decode as %s: %w" `` | Missed | MR377, MR378, MR379, MR382 |
| `workflow/run.go:790` | error | `` "the inbox read `%s` of the workflow %s has no timeout, but timed out: give it the timeout it had, with NextWithin" `` | Out of scope | It reports a run whose code lost the timeout of a read after the read began, which the store tells. |
| `workflow/run.go:820` | error | `` "the workflow %s reads the inbox `%s` more than %d times: hand a long conversation to a new run" `` | Missed | MR270 |
| `workflow/run.go:846` | error | `` "the step `%s` runs twice: give each step its own name" `` | Reported | workflow: J14 |
| `workflow/run.go:848` | error | `` "the sleep `%s` is reached twice: give each sleep its own name" `` | Reported | workflow: J14 |
| `workflow/run.go:850` | error | `` "the token `%s` is waited for twice: give each wait its own token" `` | Reported | workflow: J14 |
| `workflow/run.go:852` | error | `` "the inbox read `%s` is reached twice: read each token's inbox once" `` | Reported | workflow: J14 |
| `workflow/run.go:854` | error | `"the workflow %s %s"` | Internal | It adds only the workflow's name to the words of `workflow/run.go:846` to `:852`, each of which has a row of its own. |
| `workflow/start.go:154` | error | `"workflow: StartOnce needs a key, such as expenses.42"` | Missed | #12 |
| `workflow/start.go:234` | error | `` "workflow: the workflow %s can't claim the token `%s`, which the unfinished run %s owns: %w" `` | Out of scope | It reports a token that another unfinished run owns, which the store tells. |
| `workflow/start.go:260` | error | `"workflow: the workflow %s couldn't be encoded: %w"` | Missed | MR301, MR302, MR377, MR382 |
| `workflow/start.go:271` | error | `` "workflow: the queue connection `%s` isn't defined" `` | Missed | MR269 |
| `workflow/start.go:334` | error | `` "workflow: the value for the token `%s` couldn't be encoded: %w" `` | Missed | MR301, MR302, MR377, MR382 |
| `workflow/store.go:143` | error | `` "the unfinished run %s owns the token `%s`" `` | Out of scope | `Error` names the unfinished run that owns a token, which the store tells. |
| `workflow/store.go:321` | error | `"workflow: advance lost its lease"` | Out of scope | It tells the context of a step that another worker took the run over, or that the run was cancelled, while it ran. |
| `workflow/url.go:74` | error | `` "workflow: the value for the token `%s` couldn't be encoded: %w" `` | Missed | MR301, MR302, MR377, MR382 |
| `workflow/url.go:159` | error | `"A HEAD request doesn't resume a workflow."` | Out of scope | It answers a `HEAD` request to a resume URL. |
| `workflow/url.go:163` | error | `"This link has expired."` | Out of scope | It answers a request whose signed URL has expired. |
| `workflow/url.go:165` | error | `"Invalid signature."` | Out of scope | It answers a request whose URL doesn't have a valid signature. |
| `workflow/url.go:175` | error | `"The URL isn't a workflow resume URL."` | Out of scope | It answers a request whose URL isn't that of a resume. |
| `workflow/url.go:182` | error | `"workflow: the value of the resume URL doesn't decode as %T: %w"` | Missed | MR382 |
| `workflow/url.go:193` | error | `"Invalid JSON body: %v"` | Out of scope | It answers a request whose body isn't JSON. |
| `workflow/url.go:197` | error | `"The body doesn't decode as %T."` | Missed | MR382 |
| `workflow/workflow.go:79` | error | `"workflow: %q isn't a status: use pending, running, waiting, completed, failed, or cancelled"` | Missed | MR269 |
| `workflow/workflow.go:153` | error | `"workflow: %w"` | Reported | workflow: J7 |
| `workflow/workflow.go:157` | error | `"workflow: %s and %s are both named %s: give one a WorkflowName method"` | Missed | #12 |
| `workflow/workflow.go:182` | panic | `"%v needs an application with workflows, but the application has none: build it with laravel.New"` | Out of scope | `laravel.New` gives each application its workflows, so only another implementation of an application has none. |
| `workflow/workflow.go:227` | error | `"a workflow is nil: list a value of each workflow type, such as workflows.OnboardUser{}"` | Reported | workflow: J7 |
| `workflow/workflow.go:248` | error | `"the method %s.%s has a pointer receiver, so workflows would ignore it: use a value receiver, or register a *%s instead"` | Reported | workflow: J7 |
| `workflow/workflow.go:256` | error | `"the method %s.WorkflowName has the wrong signature: it takes no arguments and returns a string"` | Reported | workflow: J7 |
| `workflow/workflow.go:262` | error | `"the method %s.WorkflowOptions has the wrong signature: it takes no arguments and returns workflow.Options"` | Reported | workflow: J7 |
| `workflow/workflow.go:266` | error | `"the workflow %s has an empty WorkflowName"` | Missed | #12 |
| `workflow/workflow.go:279` | error | `"the method %s.Handle has the wrong signature: it takes (run *workflow.Run) and returns an error, or a value and an error"` | Reported | workflow: J7 |
| `workflow/workflow.go:282` | error | `"%s isn't a workflow: give it a method Handle(run *workflow.Run) error"` | Reported | workflow: J7 |
| `workflow/workflow.go:288` | error | `"the method %s.Failed has the wrong signature: it takes (ctx context.Context, err error) and returns an error"` | Reported | workflow: J7 |
| `workflow/workflow.go:316` | error | `"workflow: %T isn't a workflow the application knows: add %T{} to laravel.Options.Workflows"` | Reported | workflow: J18 |
| `notification/channel.go:73` | panic | `"notification: the %s route in notification.Routes is a %T, but the channel takes a %s"` | Reported | notification: Z4 |
| `notification/channel.go:95` | error | `"notification: the queued %s message doesn't decode: %w"` | Missed | MR300 |
| `notification/channel.go:136` | panic | `"notification: %T can't receive the %s channel: implement %s"` | Reported | notification: Z1, Z2 |
| `notification/mail.go:21` | panic | `"notification: the notifier has no mailer: set Options.Mailer"` | Missed | MR297 |
| `notification/notification.go:132` | error | `"notification: a channel has no name: build channels with notification.NewChannel"` | Missed | #4, MR297 |
| `notification/notification.go:134` | error | `"notification: two channels are named %q"` | Missed | #4, MR297 |
| `notification/notification.go:136` | error | `"notification: the channels %q and %q both send %s"` | Missed | #4, MR297 |
| `notification/notification.go:190` | error | `"notification: %T on %s: %w"` | Missed | #4, MR299 |
| `notification/notification.go:227` | error | `"notification: %T on %s: %w"` | Missed | #15 |
| `notification/notification.go:247` | error | `"notification: %T on %s: %w"` | Missed | MR297 |
| `notification/notification.go:285` | error | `"notification: %T for %T: %w"` | Out of scope | It wraps the error that the application's own `Messages` method returns. |
| `notification/notification.go:290` | error | `"notification: %T for %T: %w"` | Missed | #4, MR298 |
| `notification/notification.go:322` | panic | `"notification: no channel sends %T: register the channel's package, or add the channel to Options.NotificationChannels"` | Reported | notification: Z3 |
| `notification/notification.go:330` | error | `"the %s message: %w"` | Missed | #4, MR298 |
| `notification/notification.go:354` | error | `"mail: the email can't be queued: %w"` | Missed | #15 |
| `notification/notification.go:361` | error | `"the %s message can't be queued: %w"` | Missed | #15 |
| `notification/queue.go:87` | error | `"notification: there's no channel named %q to send a queued message"` | Missed | MR297 |
| `notification/queue.go:99` | error | `"notification: Queue needs Options.Queue, which laravel.New sets"` | Missed | MR297 |
| `sms/channel.go:47` | error | `"sms: the message has no text"` | Missed | #4 |
| `sms/channel.go:50` | error | `"sms: the sender %q must be a number or a sender ID"` | Missed | MR298 |
| `sms/message.go:46` | error | `"sms: the phone number %q must be in E.164 form, such as +15555550123"` | Missed | #4 |
| `sms/sms.go:138` | error | `"laravel: SMS_SENDER is set to %q, which isn't a sender: use one of %s"` | Missed | MR298 |
| `sms/sms.go:249` | panic | `"sms: there's no sender named %q: use one of %s"` | Missed | MR298 |
| `sms/sms.go:316` | error | `"sms: Queue needs Options.Queue, which laravel.New sets"` | Missed | MR297 |
| `sms/sms.go:320` | error | `"sms: the message can't be queued: %w"` | Missed | MR298 |
| `sms/sms.go:335` | error | `"sms: the queued message doesn't decode: %w"` | Missed | MR297 |
| `sms/sms.go:339` | error | `"sms: there's no sender named %q to send a queued message: use one of %s"` | Missed | MR297 |
| `sms/telnyx.go:57` | error | `"sms: the Telnyx sender has no API key: set TELNYX_KEY or TELNYX_API_KEY"` | Missed | MR298 |
| `sms/telnyx.go:66` | error | `"sms: the Telnyx sender needs a number to send from or a messaging profile: set SMS_FROM or TELNYX_MESSAGING_PROFILE_ID"` | Missed | MR298 |
| `sms/telnyx.go:76` | error | `"sms: couldn't send the message to Telnyx: %w"` | Missed | MR298 |
| `sms/telnyx.go:114` | error | `"sms: Telnyx rejected the message with HTTP %d: %s"` | Out of scope | It depends on what Telnyx answers. |
| `slack/action.go:150` | error | `"slack: the interaction has no response URL to reply to"` | Missed | MR299 |
| `slack/action.go:154` | error | `"slack: couldn't send the reply to Slack: no response arrived"` | Out of scope | It depends on the network. |
| `slack/action.go:157` | error | `"slack: Slack refused the reply with HTTP %d: %s"` | Out of scope | It depends on what Slack answers. |
| `slack/action.go:193` | error | `"slack: the queued action %s doesn't decode: %w"` | Missed | MR297 |
| `slack/action.go:208` | error | `"slack: there's no action named %s: add a value of its type to laravel.Options.SlackActions"` | Missed | MR297 |
| `slack/action.go:216` | error | `"slack: the action %s doesn't decode; did its fields change after the message was sent? %w"` | Missed | #15 |
| `slack/action.go:355` | error | `"slack: the interaction doesn't name the message that holds the element"` | Internal | `Interactions` answers the request that it can't read with words of its own (`slack/action.go:259`). |
| `slack/action.go:407` | error | `"is nil"` | Internal | `check.action` puts it after `couldn't be encoded: ` in a problem of the message (`slack/check.go:137`), which `slack/check.go:32` returns. |
| `slack/bot.go:104` | error | `"slack: an action is nil: list a value of each action type, such as actions.Refund{}"` | Missed | MR299 |
| `slack/bot.go:109` | error | `"slack: %s and %s are both named %s: give one an ActionName method"` | Missed | #4 |
| `slack/bot.go:113` | error | `"slack: the action %s can't be unique: Slack sends each click with its own interaction"` | Missed | MR299 |
| `slack/check.go:32` | error | `"slack: the message can't be sent: %v"` | Missed | #4 |
| `slack/install.go:55` | panic | `"slack.AuthorizeURL needs your Slack app's client ID: set SLACK_CLIENT_ID"` | Missed | MR299 |
| `slack/install.go:71` | error | `"slack: Install needs your Slack app's credentials: set SLACK_CLIENT_ID and SLACK_CLIENT_SECRET"` | Missed | MR299 |
| `slack/install.go:77` | error | `"slack: couldn't reach Slack to install the app: %w"` | Out of scope | It depends on the network. |
| `slack/install.go:96` | error | `"slack: Slack refused the installation with HTTP %d"` | Out of scope | It depends on what Slack answers. |
| `slack/install.go:100` | error | `"slack: Slack's answer doesn't decode: %w"` | Out of scope | It depends on what Slack answers. |
| `slack/install.go:103` | error | `"slack: Slack refused the installation: %s"` | Out of scope | It depends on what Slack answers. |
| `slack/route.go:68` | error | `"slack: the route has a channel and a webhook: give it one"` | Missed | #4 |
| `slack/route.go:71` | error | `"slack: the route has no channel or webhook: set Channel or Webhook"` | Missed | #4 |
| `slack/route.go:99` | error | `"slack: the route has no bot token: set SLACK_BOT_TOKEN or give the route a Token"` | Missed | MR299 |
| `slack/route.go:109` | error | `"slack: couldn't send the message to Slack: %w"` | Out of scope | It depends on the network. |
| `slack/route.go:112` | error | `"slack: Slack refused the message with HTTP %d"` | Out of scope | It depends on what Slack answers. |
| `slack/route.go:120` | error | `"slack: Slack's answer doesn't decode: %w"` | Out of scope | It depends on what Slack answers. |
| `slack/route.go:123` | error | `"slack: Slack refused the message: %s"` | Out of scope | It depends on what Slack answers. |
| `slack/route.go:138` | error | `"slack: couldn't send the message to Slack's webhook: no response arrived"` | Missed | MR299 |
| `slack/route.go:141` | error | `"slack: Slack's webhook refused the message with HTTP %d: %s"` | Out of scope | It depends on what Slack answers. |
| `console/console.go:352` | error | `"exit status %d"` | Out of scope | The words of a `console.Exit`, by which a command's own code ends with a status that it chooses. It's no mistake. |
| `console/progress.go:151` | error | `"%v"` | Internal | No error. The `Fail` of a spinner has the name of a recorder, `validation`'s `Field.Fail`. It prints the spinner's label, and `Spin` returns the work's own error. |
| `console/prompt.go:209` | error | `"Answer yes or no."` | Missed | MR312 |
| `console/prompt.go:478` | error | `"Choose from the options, by their names or numbers, separated by commas."` | Missed | MR312 |
| `console/prompt.go:535` | error | `"console: the search prompt %q requires a search function"` | Missed | MR313 |
| `console/prompt.go:539` | error | `"console: the search prompt %q doesn't accept a default"` | Reported | consoleprompt: M6, M9 |
| `console/prompt.go:580` | error | `` "the answer `%s` to `%s` isn't among the results for %q" `` | Out of scope | The results are what the search function returns when it runs. |
| `console/prompt.go:583` | error | `` "the answer `%s` to `%s` isn't accepted: %w" `` | Out of scope | The command's own check refuses one of the results, which the search function returns when it runs. |
| `console/prompt.go:615` | error | `` "the prompt `%s` needs an answer: no results" `` | Out of scope | The input ends, and what it holds is what a person types. |
| `console/prompt.go:632` | error | `` "the prompt `%s` needs an answer: no option chosen" `` | Out of scope | The input ends, and what it holds is what a person types. |
| `console/prompt.go:704` | error | `"Choose one of the options, by its name or its number."` | Missed | MR312 |
| `console/prompt.go:712` | error | `"Choose at least one option."` | Missed | MR312 |
| `console/prompt.go:777` | error | `"console: the default %v of the prompt %q is a %T, but its answers are %v"` | Reported | consoleprompt: M6, M7 |
| `console/prompt.go:783` | error | `"console: the default %v of the prompt %q isn't one of its choices"` | Missed | #11 |
| `console/prompt.go:790` | error | `` "the prompt `%s` needs an answer, but nobody can give one: pass the value as an option" `` | Out of scope | Whether anybody can answer depends on how the command is run. |
| `console/prompt.go:793` | error | `` "the prompt `%s` needs an answer, but nobody can give one: pass the value as an option, or give the prompt %s" `` | Out of scope | Whether anybody can answer depends on how the command is run. MR314 is of a default that the prompt ignores. |
| `console/prompt.go:797` | error | `` "the prompt `%s` needs an answer: %w" `` | Missed | MR651 |
| `console/prompt.go:806` | error | `"console: the prompt %q validates its answers as %v, but they're %v"` | Reported | consoleprompt: M6, M8 |
| `console/prompt.go:821` | error | `"An answer is required."` | Missed | MR312 |
| `console/prompt.go:866` | error | `` "the answer `%s` to `%s` isn't accepted: %w" `` | Missed | MR312 |
| `search/filter.go:51` | error | ``"search: %s takes a slice of values for `%s`, but got %s"`` | Missed | #2 |
| `search/query.go:246` | error | ``"search: the `database` engine runs `search.Query[%s]` as a query of the model's table, so it has no raw response; use Get, or set SEARCH_ENGINE to an engine that keeps an index"`` | Missed | MR325 |
| `search/query.go:353` | error | ``"search: Limit takes a positive number of models, but the search of `%s` passed %d; pass at least 1, or remove Limit"`` | Missed | #2 |
| `search/query.go:363` | error | ``"search: the `database` engine runs `search.Query[%s]` as a query of the model's table, so it has no request for Options; use the Where methods and Limit, or set SEARCH_ENGINE to an engine that keeps an index"`` | Missed | MR325 |
| `search/query.go:373` | error | ``"search: the `database` engine searches `%s`'s table, which has none of the text fields of `%s`; tag a field that's also a column of `%[1]s`, or set SEARCH_ENGINE to an engine that keeps an index"`` | Missed | MR325 |
| `search/query.go:393` | error | ``"search: the `database` engine searches `%s`'s table, which has no column `%s` for `%s`'s `%s` field; filter and sort by fields that are columns of `%[1]s`, or set SEARCH_ENGINE to an engine that keeps an index"`` | Missed | MR325 |
| `search/query.go:408` | error | ``"search: a search of `%s` can't %s on `%s`, which isn't tagged `search:%q`; add `%[4]s` to the search tag of `%[6]s`'s `%[5]s` field"`` | Reported | searchquery: SE9 |
| `search/query.go:412` | error | ``"search: `%s` has no field for `%s`; `%s`'s SearchDocument returns a `%[1]s`, whose fields replace the model's in the index, so add the field to `%[1]s`, tagged `search:%[4]q`"`` | Reported | searchquery: SE9 |
| `search/query.go:415` | error | ``"search: `%s` has no column `%s`"`` | Reported | searchquery: SE9 |
| `search/query.go:685` | error | `"it's a %s"` | Internal | `parseKeys` wraps it in its own error (`:700`). |
| `search/query.go:689` | error | `"search: the engine found the key %q in index %s, which isn't a key of %s: %w"` | Out of scope | The key is what the search engine's index holds. |
| `search/search.go:163` | error | `"search: SEARCH_ENGINE is set to %q, which isn't a search engine: use database, %s, or an engine in laravel.Options.SearchEngines"` | Missed | MR325 |
| `search/search.go:174` | error | `"search: laravel.Options.Searchable lists %s twice: list it once"` | Missed | #2 |
| `search/search.go:178` | error | `"search: %s and %s both use the index %s: give one a SearchIndex method that names another index"` | Missed | #2 |
| `search/search.go:193` | error | `"search: laravel.Options.Searchable lists %v, which isn't a model: list a zero value of each model type, such as models.Post{}"` | Reported | searchmodel: SE7 |
| `search/search.go:203` | error | `"search: %s's SearchDocument has the wrong signature: it's func (%s) SearchDocument(ctx context.Context) (%[2]sDocument, error), returning a struct with search tags"` | Reported | searchmodel: SE4 |
| `search/search.go:217` | error | `"search: %s's SearchIndexed has the wrong signature: it's func (%s) SearchIndexed(q *model.Builder[%[2]s]) *model.Builder[%[2]s]"` | Reported | searchmodel: SE5 |
| `search/search.go:222` | error | `"search: %s's SearchEmbeddingDimensions has the wrong signature: it's func (%s) SearchEmbeddingDimensions() int"` | Reported | searchmodel: SE5 |
| `search/search.go:225` | error | `"search: %s's SearchEmbeddingDimensions returns %d, but an embedding has at least 1 dimension; return your embedding model's dimensions, such as 1536"` | Missed | #2 |
| `search/search.go:228` | error | ``"search: %s embeds its rows into `%s`, so its tagged `%[2]s` field would be replaced; rename the field's column"`` | Missed | #2 |
| `search/search.go:233` | error | `"search: %s's SearchEmbeddingInput has the wrong signature: it's func (%s) SearchEmbeddingInput() string"` | Reported | searchmodel: SE5 |
| `search/search.go:236` | error | `"search: %s has a SearchEmbeddingInput method, but Laravel doesn't embed it; give it a SearchEmbeddingDimensions method that returns your embedding model's dimensions, such as func (%s) SearchEmbeddingDimensions() int { return 1536 }"` | Missed | #2 |
| `search/search.go:242` | error | `"search: %s's SearchNeedsReindex has the wrong signature: it's func (%s) SearchNeedsReindex(e model.Updated[%[2]s]) bool"` | Reported | searchmodel: SE5 |
| `search/search.go:284` | panic | `"%v needs an application with search, but the application has none: build it with laravel.New"` | Out of scope | `laravel.New` gives each application its searcher, so only another implementation of an application has none. |
| `search/search.go:306` | error | `"search: %s isn't searchable: list %[1]s{} in laravel.Options.Searchable"` | Missed | #2 |
| `search/search.go:318` | error | ``"search: no searchable model is called `%s`, and no model is listed in `laravel.Options.Searchable`"`` | Missed | MR326 |
| `search/search.go:325` | error | ``"search: no searchable model is called `%s`; the searchable models are %s"`` | Missed | MR326 |
| `search/search.go:426` | error | `"search: index %s of %s: %w"` | Out of scope | It wraps an error of the search engine. |
| `search/semantic.go:116` | error | ``"search: MinSimilarity sets the least similarity of a semantic or hybrid search, but the search of `%s` is a text search; call Semantic or Hybrid, or remove MinSimilarity"`` | Reported | searchquery: SE13 |
| `search/semantic.go:119` | error | ``"search: Weights weighs a hybrid search's text and semantic rankings, but the search of `%s` is a text search; call Hybrid, or remove Weights"`` | Reported | searchquery: SE13 |
| `search/semantic.go:125` | error | ``"search: a %s search of `%s` compares the meaning of its terms, so it needs terms; run a text search when the terms are empty"`` | Reported | searchquery: SE14 |
| `search/semantic.go:128` | error | ``"search: a %s search of `%s` ranks its matches by similarity, so it can't also order them by `%s`; remove OrderBy, Latest, or Oldest, or search with text alone"`` | Reported | searchquery: SE13 |
| `search/semantic.go:131` | error | ``"search: MinSimilarity takes a cosine similarity from 0 to 1, but the search of `%s` passed %v"`` | Missed | #2 |
| `search/semantic.go:135` | error | ``"search: Weights weighs a hybrid search's text and semantic rankings, but the search of `%s` is a semantic search; call Hybrid in place of Semantic, or remove Weights"`` | Reported | searchquery: SE13 |
| `search/semantic.go:137` | error | ``"search: Weights takes positive weights, but the search of `%s` passed %v and %v"`` | Missed | #2 |
| `search/semantic.go:143` | error | ``"search: a %s search of `%s` compares embeddings, but Laravel doesn't embed `%[2]s`; give it a SearchEmbeddingDimensions method that returns your embedding model's dimensions, such as func (%s) SearchEmbeddingDimensions() int { return 1536 }, and add a vector column called embedding to its table"`` | Missed | MR325 |
| `search/semantic.go:150` | error | ``"search: the `database` engine runs a %s search of `%s` on PostgreSQL with pgvector and on MariaDB 11.7 or later, but the database is %s; use one of them, or set SEARCH_ENGINE to an engine that keeps an index"`` | Missed | MR325 |
| `search/semantic.go:159` | error | ``"search: a %s of `%s` needs embeddings, and the application has no embedder; set laravel.Options.SearchEmbedder to a search.Embedder that calls your embedding provider"`` | Out of scope | `laravel.New` gives each application an embedder of its own, so only a `Searcher` that is built otherwise lacks one. |
| `search/semantic.go:214` | error | ``"search: embedding %d texts for `%s`: %w"`` | Out of scope | The application's embedder decides it when it runs. |
| `search/semantic.go:217` | error | ``"search: the embedder returned %d embeddings for %d texts of `%s`; return one embedding for each text, in order"`` | Out of scope | The application's embedder decides it when it runs. |
| `search/semantic.go:221` | error | ``"search: the embedder returned an embedding of %d dimensions for `%s`, whose SearchEmbeddingDimensions returns %d; return the dimensions your embedding model returns"`` | Out of scope | The application's embedder decides it when it runs. |
| `search/semantic.go:352` | error | ``"search: storing the embedding of `%s` %v: %w"`` | Out of scope | It wraps an error of the database. |
| `search/sync.go:114` | error | ``"search: the write of %s %v is saved, but syncing it failed, so the index may not have it; sync the row again with search.Sync, or run `search:import %s`: %w"`` | Out of scope | It wraps an error of the search engine, the cache, or the queue, after a row is written. |
| `search/sync.go:273` | error | `"search: %s's SearchDocument for the key %v: %w"` | Out of scope | It wraps the error that the model's `SearchDocument` returns when it runs. |
| `search/sync.go:408` | error | `"search: the key %v of %s couldn't be encoded: %w"` | Out of scope | The key is that of a row that was written. |
| `search/sync.go:442` | error | `"search: the key %s of %s couldn't be decoded: %w"` | Out of scope | The key is what the queue stored. |
| `search/sync.go:469` | error | `"search: syncing %s %v: %w"` | Out of scope | It wraps an error of the search engine or the database. |
| `search/sync.go:480` | error | `"search: syncing %d %s rows, with the keys %s%s: %w"` | Out of scope | It wraps an error of the search engine or the database. |
| `search/tags.go:26` | error | `"search: %w"` | Missed | MR17 |
| `search/tags.go:47` | error | `"search: %s.%s has a search tag, but it isn't a column: tag a column, such as a string field"` | Missed | #2 |
| `search/tags.go:62` | error | `"search: %s has a SearchDocument method, so the index holds %s's tagged fields, and %[1]s.%[3]s's search tag does nothing: move it to %[2]s"` | Missed | #2 |
| `search/tags.go:70` | error | `"search: %s has no field that a search matches: tag the fields to search with search:\"text\", search:\"prefix\", or search:\"fulltext\", such as a Title string field"` | Reported | searchmodel: SE1 |
| `search/tags.go:103` | error | `"search: %s has the search tag option %q, which isn't one of text, prefix, fulltext, weight=N with N at least 1, filterable, and sortable"` | Reported | searchmodel: SE1 |
| `search/tags.go:109` | error | `"search: %s's search tag has more than one of text, prefix, and fulltext: keep the one that says how the field matches"` | Reported | searchmodel: SE1 |
| `search/tags.go:115` | error | `"search: %s is the model's key, which a search doesn't match as text: remove its text, prefix, or fulltext tag, and look a row up by its key in your handler when a query is an ID"` | Reported | searchmodel: SE1 |
| `search/tags.go:117` | error | `"search: %s's search tag has a weight but no text, prefix, or fulltext: a weight ranks text matches, such as search:\"text,weight=3\""` | Reported | searchmodel: SE1 |
| `search/tags.go:119` | error | `"search: %s is tagged to match text, but it's a %s: tag a string field"` | Reported | searchmodel: SE1 |
| `search/tags.go:121` | error | `"search: %s is a %s, which an index can't hold: tag a string, number, bool, or time.Time field"` | Reported | searchmodel: SE1 |
| `ai/classification.go:230` | error | `"ai: missing boolean classification answer %q"` | Missed | MR627 |
| `ai/classification.go:239` | error | `"ai: missing choice classification answer %q"` | Missed | MR627 |
| `ai/classification.go:248` | error | `"ai: missing score classification answer %q"` | Missed | MR627 |
| `ai/classification.go:716` | error | `"ai: ChooseFrom requires at least one item"` | Missed | MR622 |
| `ai/classification.go:744` | error | `"ai: classification returned unknown choice %q"` | Out of scope | the provider's response decides it |
| `ai/classification.go:930` | error | `"ai: ClassifyAs requires a struct type, got %s"` | Missed | MR621 |
| `ai/classification.go:970` | error | `"ai: field %s invalid threshold %q: %w"` | Missed | MR621 |
| `ai/classification.go:980` | error | `"ai: choice field %s requires ai:\"options=a\|b\|c\""` | Missed | MR621 |
| `ai/classification.go:1009` | error | `"ai: score field %s invalid scale %q"` | Missed | MR621 |
| `ai/classification.go:1013` | error | `"ai: score field %s requires ai:\"levels=a\|b\|c\" or ai:\"scale=5\""` | Missed | MR621 |
| `ai/classification.go:1019` | error | `"ai: unsupported ClassifyAs field type %s on %s"` | Missed | MR621 |
| `ai/classification.go:1023` | error | ``"ai: struct %s has no fields with an `ask` tag"`` | Missed | MR621 |
| `ai/classification.go:1056` | error | `"ai: Classify requires at least one question"` | Missed | MR622 |
| `ai/conversation.go:197` | error | `"ai: encoding approval token: %w"` | Out of scope | the paused run, with the model's tool calls, decides it |
| `ai/conversation.go:201` | error | `"ai: sealing approval token (ensure APP_KEY is set): %w"` | Out of scope | APP_KEY comes from the environment |
| `ai/conversation.go:208` | error | `"empty approval token"` | Missed | MR626 |
| `ai/conversation.go:212` | error | `"invalid or tampered approval token"` | Out of scope | the token that the client sends back, and APP_KEY, decide it |
| `ai/conversation.go:216` | error | `"invalid approval token payload"` | Out of scope | the token that a client sends back decides it, which may be another text that the application encrypted |
| `ai/conversation.go:219` | error | `"approval token has no pending tool calls"` | Out of scope | the token that a client sends back decides it, which may be another text that the application encrypted |
| `ai/conversation.go:560` | error | `"the pending tool approvals have changed"` | Out of scope | the stored conversation decides it |
| `ai/conversation.go:567` | error | `"conversation has no pending tool approvals"` | Out of scope | the stored conversation decides it |
| `ai/conversation.go:571` | error | `"ai: decoding pending conversation state: %w"` | Out of scope | the stored conversation decides it |
| `ai/conversation.go:574` | error | `"conversation has no pending tool approvals"` | Out of scope | the stored conversation decides it |
| `ai/embeddings.go:352` | error | `"ai: provider %q returned no embedding"` | Out of scope | the provider's response decides it |
| `ai/embeddings.go:1101` | error | `"ai: provider %q returned %d embeddings for %d inputs"` | Out of scope | the provider's response decides it |
| `ai/embeddings.go:1153` | error | `"ai: provider %q returned %d embeddings for %d inputs"` | Out of scope | the provider's response decides it |
| `ai/embeddings.go:1254` | error | `"invalid base64 embedding: %v"` | Out of scope | the provider's response decides it |
| `ai/embeddings.go:1257` | error | `"base64 embedding byte length isn't a multiple of 4"` | Out of scope | the provider's response decides it |
| `ai/embeddings.go:1269` | error | `"embedding array contains non-number"` | Out of scope | the provider's response decides it |
| `ai/embeddings.go:1275` | error | `"unexpected embedding value type"` | Out of scope | the provider's response decides it |
| `ai/errors.go:14` | error | `"ai: cancelled"` | Out of scope | the context is canceled while the program runs |
| `ai/errors.go:38` | error | `"ai: provider %q failed with status %d (%s): %s"` | Out of scope | the provider's response decides it |
| `ai/errors.go:40` | error | `"ai: provider %q failed with status %d: %s"` | Out of scope | the provider's response decides it |
| `ai/errors.go:42` | error | `"ai: provider %q failed: %s"` | Out of scope | the provider's response decides it |
| `ai/errors.go:68` | error | `"ai: provider %q rate limited (retry after %s): %s"` | Out of scope | the provider's response decides it |
| `ai/errors.go:71` | error | `"ai: provider %q rate limited: %s"` | Out of scope | the provider's response decides it |
| `ai/errors.go:87` | error | `"ai: provider %q overloaded: %s"` | Out of scope | the provider's response decides it |
| `ai/errors.go:102` | error | `"ai: provider %q has insufficient credits: %s"` | Out of scope | the provider's response decides it |
| `ai/errors.go:117` | error | `"ai: agent %q exceeded its limit of %d steps"` | Missed | #156 |
| `ai/errors.go:133` | error | `"ai: invalid structured output: %s"` | Missed | #156 |
| `ai/errors.go:149` | error | `"ai: unknown tool %q"` | Out of scope | the model names the tool |
| `ai/errors.go:163` | error | `"ai: approval mismatch: %s"` | Missed | MR626 |
| `ai/errors.go:180` | error | `"ai: conversation %q not found"` | Out of scope | the stored conversation decides it |
| `ai/errors.go:199` | error | `"ai: provider %q: %s"` | Missed | MR624 |
| `ai/image.go:159` | error | `"ai: image response contains no images"` | Out of scope | the provider's response decides it |
| `ai/image.go:168` | error | `"ai: image response contains no images"` | Out of scope | the provider's response decides it |
| `ai/loop.go:105` | error | `"approval token belongs to stored conversation %q; resume it with Resume(conversationID, decisions, owner)"` | Out of scope | what the token holds decides it |
| `ai/loop.go:109` | error | `"Resume requires an ApprovalToken or ConversationID"` | Missed | MR626 |
| `ai/loop.go:134` | error | `"conversation is awaiting tool approvals"` | Out of scope | the stored conversation decides it |
| `ai/loop.go:307` | error | `"%w: %v"` | Out of scope | the context is canceled while the program runs |
| `ai/loop.go:405` | error | `"%w: %v"` | Out of scope | the context is canceled while the program runs |
| `ai/loop.go:1063` | error | `"the stream ended before the model finished"` | Out of scope | the provider's response decides it |
| `ai/loop.go:1322` | error | `"decision supplied for unknown pending tool call %q"` | Out of scope | the decisions that a client sends decide it |
| `ai/loop.go:1331` | error | `"missing approval decision for tool call %q (%s)"` | Out of scope | the decisions that a client sends decide it |
| `ai/loop.go:1336` | error | `"invalid approval action %q for call %q"` | Out of scope | the decisions that a client sends decide it |
| `ai/loop.go:1441` | error | `"%w: %v"` | Out of scope | the context is canceled while the program runs |
| `ai/loop.go:1487` | error | `"tool %q panicked: %v"` | Out of scope | a tool's own code panics |
| `ai/media.go:133` | error | `"invalid base64 %s: %v"` | Out of scope | the provider's response decides it |
| `ai/media.go:256` | error | `"ai: decoding attachment data: %w"` | Missed | MR625 |
| `ai/media.go:264` | error | `"ai: attachment has no resolved bytes (remote URL attachments aren't supported for this endpoint)"` | Missed | MR625 |
| `ai/message.go:306` | error | `"ai: reading attachment %q: %w"` | Out of scope | the file or the URL that is read decides it |
| `ai/message.go:322` | error | `"ai: reading storage attachment %q: %w"` | Out of scope | the disk that is read decides it |
| `ai/message.go:333` | error | `"ai: upload attachment is nil"` | Missed | MR625 |
| `ai/message.go:347` | error | `"ai: reading uploaded file %q: %w"` | Out of scope | the uploaded file decides it |
| `ai/message.go:354` | error | `"ai: unsupported attachment kind %q"` | Missed | MR625 |
| `ai/provider.go:533` | error | `"ai: no providers configured"` | Internal | each target adds a provider or gives an error |
| `ai/provider.go:541` | error | `"ai: failover target nesting exceeds limit"` | Missed | MR622 |
| `ai/provider.go:553` | error | `"ai: Failover requires at least one provider target"` | Missed | MR622 |
| `ai/provider.go:565` | error | `"ai: unknown provider %q"` | Missed | MR623 |
| `ai/provider.go:569` | error | `"ai: Custom provider is nil"` | Missed | MR623 |
| `ai/provider.go:622` | error | `"ai: unknown provider %q"` | Missed | MR623 |
| `ai/provider.go:629` | error | `"ai: custom provider is nil"` | Missed | MR623 |
| `ai/provider.go:702` | error | `"ai: unknown provider driver %q"` | Missed | MR623 |
| `ai/provider.go:706` | error | `"ai: driver %q failed: %w"` | Out of scope | the application's driver gives the error |
| `ai/provider.go:710` | error | `"ai: unsupported provider target"` | Missed | MR623 |
| `ai/provider.go:724` | error | `"ai: failover target nesting exceeds limit"` | Missed | MR622 |
| `ai/provider.go:731` | error | `"ai: %s does not support failover chains; select a single provider"` | Reported | aiagent: AI14 |
| `ai/provider.go:734` | error | `"ai: Failover requires at least one provider target"` | Missed | MR622 |
| `ai/provider.go:749` | error | `"ai: provider %q does not support %s"` | Reported | aiagent: AI14 |
| `ai/provider_anthropic.go:70` | error | `"ai: provider %q has no API key configured"` | Out of scope | the API key comes from the configuration of the environment |
| `ai/provider_anthropic.go:195` | error | `"decoding response: %v"` | Out of scope | the provider's response decides it |
| `ai/provider_anthropic.go:241` | error | `"invalid Anthropic SSE JSON: %v"` | Out of scope | the provider's response decides it |
| `ai/provider_elevenlabs.go:51` | error | `"ai: provider %q has no ELEVENLABS_API_KEY configured"` | Out of scope | the API key comes from the configuration of the environment |
| `ai/provider_elevenlabs.go:153` | error | `"invalid ElevenLabs transcription JSON: %v"` | Out of scope | the provider's response decides it |
| `ai/provider_gemini.go:66` | error | `"ai: provider %q has no API key configured"` | Out of scope | the API key comes from the configuration of the environment |
| `ai/provider_gemini.go:162` | error | `"decoding Gemini response: %v"` | Out of scope | the provider's response decides it |
| `ai/provider_gemini.go:210` | error | `"invalid Gemini SSE JSON: %v"` | Out of scope | the provider's response decides it |
| `ai/provider_gemini.go:665` | error | `"ai: Gemini doesn't support domain filters for web search"` | Missed | MR624 |
| `ai/provider_gemini_media.go:53` | error | `"ai: provider %q has no GEMINI_API_KEY configured"` | Out of scope | the API key comes from the configuration of the environment |
| `ai/provider_gemini_media.go:102` | error | `"invalid Gemini embeddings JSON: %v"` | Out of scope | the provider's response decides it |
| `ai/provider_gemini_media.go:109` | error | ``"Gemini batch embeddings response missing `embeddings` array"`` | Out of scope | the provider's response decides it |
| `ai/provider_gemini_media.go:123` | error | ``"Gemini embeddings response missing `embedding` object"`` | Out of scope | the provider's response decides it |
| `ai/provider_gemini_media.go:170` | error | `"gemini-embedding-001 only supports text; use gemini-embedding-2 for attachments"` | Missed | MR624 |
| `ai/provider_gemini_media.go:253` | error | `"embedding attachment was not resolved before encoding"` | Out of scope | the file decides it: an empty one has no data |
| `ai/provider_gemini_media.go:261` | error | `"Gemini embedding entry missing values"` | Out of scope | the provider's response decides it |
| `ai/provider_gemini_media.go:290` | error | `"invalid Gemini decisions JSON: %v"` | Out of scope | the provider's response decides it |
| `ai/provider_gemini_media.go:333` | error | `"invalid Gemini interaction JSON: %v"` | Out of scope | the provider's response decides it |
| `ai/provider_gemini_media.go:379` | error | `"no image data received from Gemini API"` | Out of scope | the provider's response decides it |
| `ai/provider_gemini_media.go:435` | error | `"no audio data received from Gemini API"` | Out of scope | the provider's response decides it |
| `ai/provider_gemini_media.go:440` | error | `"no audio data received from Gemini API"` | Out of scope | the provider's response decides it |
| `ai/provider_gemini_media.go:607` | error | `"media attachment was not resolved before encoding for Gemini"` | Out of scope | the file decides it: an empty one has no data |
| `ai/provider_http.go:19` | error | `"%w: %w"` | Out of scope | the timeout of a request has passed while the program runs |
| `ai/provider_http.go:25` | error | `"%w: %v"` | Out of scope | the context has ended while the program runs |
| `ai/provider_http.go:58` | error | `"ai: marshaling request for %s: %w"` | Out of scope | the request, with the application's messages and options, decides it |
| `ai/provider_http.go:63` | error | `"ai: creating request for %s: %w"` | Out of scope | the configured URL decides it |
| `ai/provider_http.go:93` | error | `"ai: creating request for %s: %w"` | Out of scope | the configured URL decides it |
| `ai/provider_http.go:155` | error | `"ai: marshaling stream request for %s: %w"` | Out of scope | the request, with the application's messages and options, decides it |
| `ai/provider_http.go:161` | error | `"ai: creating stream request for %s: %w"` | Out of scope | the configured URL decides it |
| `ai/provider_laravel_cloud.go:105` | error | `"ai: pass separate inputs to ai.Embeddings on Laravel Cloud, or use gemini to combine text and attachments into one vector"` | Missed | MR624 |
| `ai/provider_laravel_cloud.go:108` | error | `"ai: use %q to embed files on Laravel Cloud"` | Missed | MR624 |
| `ai/provider_laravel_cloud.go:114` | error | `"Laravel Cloud can't embed remote URLs; attach the file contents instead"` | Missed | MR624 |
| `ai/provider_laravel_cloud.go:120` | error | `"ai: Amazon Nova can't embed %q files; attach an image, audio clip, or video"` | Missed | MR624 |
| `ai/provider_laravel_cloud.go:125` | error | `"ai: Laravel Cloud accepts 10 MiB of base64 data per request; use smaller files or reduce the batch size"` | Out of scope | the size of the files decides it |
| `ai/provider_laravel_cloud.go:157` | error | `"ai: provider %q has no LARAVEL_CLOUD_MODEL_GATEWAY_API_KEY configured"` | Out of scope | the API key comes from the configuration of the environment |
| `ai/provider_laravel_cloud.go:171` | error | `"ai: classification attachment was not resolved before encoding"` | Out of scope | the file decides it: an empty one has no data |
| `ai/provider_laravel_cloud.go:281` | error | `"the Laravel Cloud AI gateway does not support remote file URLs; attach file contents instead"` | Missed | MR624 |
| `ai/provider_laravel_cloud.go:297` | error | `"ai: the Laravel Cloud AI gateway does not support provider tools such as %q; use your own tools instead"` | Missed | MR624 |
| `ai/provider_laravel_cloud.go:306` | error | `"ai: Cloudflare Clef 2 needs text or structured data to classify, not attachments alone"` | Missed | MR624 |
| `ai/provider_laravel_cloud.go:309` | error | `"ai: Cloudflare Clef 2 needs text or structured data to classify, not attachments alone"` | Missed | MR624 |
| `ai/provider_laravel_cloud.go:315` | error | `"the Laravel Cloud AI gateway does not support remote file URLs; attach file contents instead"` | Missed | MR624 |
| `ai/provider_laravel_cloud.go:321` | error | `"ai: Cloudflare Clef 2 can't classify %q files; attach PNG, JPEG, or WebP images"` | Missed | MR624 |
| `ai/provider_openai.go:59` | error | `"ai: provider %q has no API key configured"` | Out of scope | the API key comes from the configuration of the environment |
| `ai/provider_openai.go:161` | error | `"decoding response: %v"` | Out of scope | the provider's response decides it |
| `ai/provider_openai.go:207` | error | `"invalid OpenAI SSE JSON: %v"` | Out of scope | the provider's response decides it |
| `ai/provider_openai.go:883` | error | `"only images can be attached by URL; attach the file contents instead"` | Missed | MR624 |
| `ai/provider_openai.go:920` | error | `"decoding response: %v"` | Out of scope | the provider's response decides it |
| `ai/provider_openai.go:1009` | error | `"invalid SSE JSON: %v"` | Out of scope | the provider's response decides it |
| `ai/provider_openai_media.go:57` | error | `"ai: xAI image editing doesn't support transparency masks; use openai instead"` | Missed | MR624 |
| `ai/provider_openai_media.go:60` | error | `"ai: provider %q has no XAI_API_KEY configured"` | Out of scope | the API key comes from the configuration of the environment |
| `ai/provider_openai_media.go:115` | error | `"invalid xAI image JSON: %v"` | Out of scope | the provider's response decides it |
| `ai/provider_openai_media.go:119` | error | ``"xAI image response missing `data` array"`` | Out of scope | the provider's response decides it |
| `ai/provider_openai_media.go:128` | error | `"xAI image generation was blocked by moderation"` | Out of scope | the provider's response decides it |
| `ai/provider_openai_media.go:132` | error | ``"xAI image item missing `b64_json` field"`` | Out of scope | the provider's response decides it |
| `ai/provider_openai_media.go:162` | error | `"ai: xAI image attachment was not resolved before sending"` | Out of scope | the file decides it: an empty one has no data |
| `ai/provider_openai_media.go:198` | error | `"ai: provider %q has no API key configured"` | Out of scope | the API key comes from the configuration of the environment |
| `ai/provider_openai_media.go:244` | error | `"invalid embeddings JSON: %v"` | Out of scope | the provider's response decides it |
| `ai/provider_openai_media.go:334` | error | `"invalid embeddings JSON: %v"` | Out of scope | the provider's response decides it |
| `ai/provider_openai_media.go:357` | error | `"provider %q only supports text embeddings; use gemini or laravel-cloud for multimodal inputs"` | Missed | MR624 |
| `ai/provider_openai_media.go:368` | error | ``"embeddings response missing `data` array"`` | Out of scope | the provider's response decides it |
| `ai/provider_openai_media.go:516` | error | `"invalid image response JSON: %v"` | Out of scope | the provider's response decides it |
| `ai/provider_openai_media.go:520` | error | ``"image response missing `data` array"`` | Out of scope | the provider's response decides it |
| `ai/provider_openai_media.go:530` | error | ``"image response item missing `b64_json` field"`` | Out of scope | the provider's response decides it |
| `ai/provider_openai_media.go:623` | error | `"ai: OpenAI model %q doesn't support diarization; use a diarization model such as gpt-4o-transcribe-diarize"` | Missed | MR624 |
| `ai/provider_openai_media.go:627` | error | ``"ai: OpenAI doesn't support the `prompt` option for diarized transcriptions"`` | Missed | MR624 |
| `ai/provider_openai_media.go:693` | error | `"invalid transcription JSON: %v"` | Out of scope | the provider's response decides it |
| `ai/provider_typesafe.go:38` | error | `"ai: provider %q has no TYPESAFE_API_KEY configured"` | Out of scope | the API key comes from the configuration of the environment |
| `ai/provider_typesafe.go:49` | error | `"TypeSafe requires image contents instead of a remote URL"` | Missed | MR624 |
| `ai/provider_typesafe.go:58` | error | `"TypeSafe requires a PNG or JPEG image"` | Missed | MR624 |
| `ai/provider_typesafe.go:90` | error | `"invalid classification response JSON: %v"` | Out of scope | the provider's response decides it |
| `ai/provider_typesafe.go:106` | error | `"provider %q accepts at most 32 images per classification request (got %d)"` | Missed | MR624 |
| `ai/provider_typesafe.go:181` | error | ``"classification response missing `answers` object"`` | Out of scope | the provider's response decides it |
| `ai/provider_typesafe.go:188` | error | `"classification response missing answer for question %q"` | Out of scope | the provider's response decides it |
| `ai/provider_typesafe.go:218` | error | ``"boolean answer %q missing numeric `noul` / `probability` field"`` | Out of scope | the provider's response decides it |
| `ai/provider_typesafe.go:232` | error | ``"choice answer %q missing string `choice` field"`` | Out of scope | the provider's response decides it |
| `ai/provider_typesafe.go:262` | error | ``"score answer %q missing numeric `score` field"`` | Out of scope | the provider's response decides it |
| `ai/schema.go:64` | panic | `"%v"` | Missed | MR620 |
| `ai/schema.go:155` | error | `"ai: schema map key must be string, got %s"` | Missed | MR620 |
| `ai/schema.go:192` | error | `"ai: unsupported schema type %s"` | Missed | MR620 |
| `ai/schema.go:227` | error | `"ai: field %s.%s: %w"` | Missed | MR620 |
| `ai/schema.go:235` | error | `"ai: field %s.%s: %w"` | Missed | MR620 |
| `ai/schema.go:296` | error | `"invalid ai tag %q: enum needs values separated by \|"` | Missed | MR620 |
| `ai/schema.go:306` | error | `"invalid ai tag %q: pattern requires a regex"` | Missed | MR620 |
| `ai/schema.go:309` | error | `"invalid ai pattern %q: %w"` | Missed | MR620 |
| `ai/schema.go:314` | error | `"invalid ai tag %q: min requires a number"` | Missed | MR620 |
| `ai/schema.go:318` | error | `"invalid ai min %q: %w"` | Missed | MR620 |
| `ai/schema.go:330` | error | `"invalid ai tag %q: max requires a number"` | Missed | MR620 |
| `ai/schema.go:334` | error | `"invalid ai max %q: %w"` | Missed | MR620 |
| `ai/schema.go:347` | error | `"invalid ai min_len %q"` | Missed | MR620 |
| `ai/schema.go:357` | error | `"invalid ai max_len %q"` | Missed | MR620 |
| `ai/schema.go:365` | error | `"unknown ai tag option %q"` | Missed | MR620 |
| `ai/schema.go:538` | error | `"invalid JSON: %w"` | Out of scope | the model's answer or arguments decide it |
| `ai/schema.go:550` | error | `"%s: expected non-null value"` | Out of scope | the model's answer or arguments decide it |
| `ai/schema.go:564` | error | `"%s: value %v is not one of the allowed enum values"` | Missed | #156 |
| `ai/schema.go:571` | error | `"%s: unexpected string"` | Missed | #156 |
| `ai/schema.go:575` | error | `"%s: string length %d is below minimum %d"` | Missed | MR628 |
| `ai/schema.go:578` | error | `"%s: string length %d exceeds maximum %d"` | Missed | MR628 |
| `ai/schema.go:583` | error | `"%s: invalid pattern %q: %w"` | Missed | MR628 |
| `ai/schema.go:586` | error | `"%s: string %q does not match pattern %q"` | Out of scope | the model's answer or arguments decide it |
| `ai/schema.go:591` | error | `"%s: expected integer, got %v"` | Out of scope | the model's answer or arguments decide it |
| `ai/schema.go:594` | error | `"%s: unexpected number"` | Out of scope | the model's answer or arguments decide it |
| `ai/schema.go:597` | error | `"%s: value %v is below minimum %v"` | Missed | MR628 |
| `ai/schema.go:600` | error | `"%s: value %v exceeds maximum %v"` | Missed | MR628 |
| `ai/schema.go:604` | error | `"%s: unexpected boolean"` | Out of scope | the model's answer or arguments decide it |
| `ai/schema.go:608` | error | `"%s: unexpected array"` | Out of scope | the model's answer or arguments decide it |
| `ai/schema.go:611` | error | `"%s: array length %d is below minimum %d"` | Missed | MR628 |
| `ai/schema.go:614` | error | `"%s: array length %d exceeds maximum %d"` | Missed | MR628 |
| `ai/schema.go:625` | error | `"%s: unexpected object"` | Out of scope | the model's answer or arguments decide it |
| `ai/schema.go:630` | error | `"%s.%s: missing required field"` | Out of scope | the model's answer or arguments decide it |
| `ai/schema.go:643` | error | `"%s.%s: unknown field"` | Out of scope | the model's answer or arguments decide it |
| `ai/stream.go:122` | error | `"ai: stream already consumed"` | Missed | MR630 |
| `ai/tool.go:122` | error | `"invalid tool arguments: %w"` | Out of scope | the model's arguments decide it, and the words that it wraps have their own rows |
| `ai/tool.go:178` | error | `"decoding tool arguments for approval check: %w"` | Missed | #156 |
| `ai/tool.go:246` | panic | `"ai.Function(%q): %v"` | Missed | MR620 |
| `ai/tool.go:267` | error | `"decoding tool arguments: %w"` | Missed | #156 |
| `ai/tool.go:275` | error | `"encoding tool result: %w"` | Missed | MR629 |
| `ai/tool.go:321` | error | `"encoding tool result: %w"` | Missed | MR629 |
| `ai/tool.go:366` | error | `"the %q sub-agent can't pause for approval of %q; register that tool on the parent agent"` | Missed | MR631 |
| `laravel/api_auth.go:28` | error | `"laravel: API authentication needs a single auth.Session in the web middleware group"` | Reported | authconfig: U53 |
| `laravel/api_auth.go:42` | error | `"laravel: API authentication needs a user type: append auth.Session[models.User]{} to the web middleware group"` | Missed | #183 |
| `laravel/api_auth.go:48` | error | `"laravel: StatefulAPI needs EncryptCookies, StartSession, and ValidateCSRFToken in the web middleware group"` | Missed | #183 |
| `laravel/api_auth.go:61` | error | `"laravel: a token prefix may contain only ASCII letters, digits, and -._~+/"` | Reported | middlewarestack: M45 |
| `laravel/auth_commands.go:30` | error | ``"`--hours` must be between 0 and %d"`` | Out of scope | It reports an option of a built-in command, which the person who runs it gives. |
| `laravel/broadcasting.go:33` | error | `"laravel: the broadcast connection %s has the driver %q, which isn't one: use reverb, log, or discard"` | Missed | MR29 |
| `laravel/broadcasting.go:40` | error | `"laravel: BROADCAST_CONNECTION is set to %q, which isn't a broadcast connection: use reverb, log, or discard, or add it to config.Broadcasting.Connections"` | Missed | MR29 |
| `laravel/broadcasting.go:45` | error | `"laravel: BROADCAST_CONNECTION is set to %s: %w"` | Missed | MR29 |
| `laravel/builtin.go:128` | error | `"expected a whole number"` | Missed | MR30 |
| `laravel/builtin.go:130` | error | `"expected a number from 0 to 65535"` | Missed | MR30 |
| `laravel/builtin.go:421` | error | `` "an application key is already set; pass `--force` to replace it, which signs out every visitor and makes existing encrypted data unreadable unless the old key is in `APP_PREVIOUS_KEYS`" `` | Missed | MR30 |
| `laravel/caches.go:63` | error | `"laravel: %s database, but the application has no database: set DATABASE_URL"` | Missed | MR24, MR29 |
| `laravel/caches.go:70` | error | `"laravel: %s redis, but REDIS_CACHE_CONNECTION or REDIS_CACHE_LOCK_CONNECTION can't be used: %w"` | Missed | MR24, MR29 |
| `laravel/caches.go:85` | error | `"laravel: %s failover, but config.Cache.FailoverStores lists no stores"` | Missed | MR24, MR29 |
| `laravel/caches.go:107` | error | `"laravel: %s %q, which isn't a cache store: use %s, or set Options.Cache to a store of your own"` | Missed | MR24, MR29 |
| `laravel/command.go:195` | error | `` "argument `--quiet` can't be used with `--verbose`" `` | Missed | MR30 |
| `laravel/command.go:229` | error | `"%s"` | Missed | MR30 |
| `laravel/command.go:275` | error | `` "command `%s` needs a positive isolation lock duration" `` | Missed | MR37 |
| `laravel/command.go:491` | error | `"expected a number from 0 to 255"` | Missed | MR30 |
| `laravel/command.go:520` | error | `"give no value, or a level from 0 to 3"` | Missed | MR30 |
| `laravel/command.go:607` | error | `"laravel: the %s method of command %s (%s) from %s has a pointer receiver, so Laravel would ignore it: register a *%s instead, or use a value receiver"` | Reported | consolecommand: M11, M12 |
| `laravel/command.go:610` | error | `"laravel: the %s method of command %s (%s) from %s has signature %s, so Laravel would ignore it: declare it as %s"` | Reported | consolecommand: M11 |
| `laravel/command.go:615` | error | `"laravel: command %s (%s) from %s defines WithTicks without LongRunning, so ticks would never run: declare LongRunning() bool returning true"` | Reported | consolecommand: M13 |
| `laravel/command.go:630` | error | `"laravel: the options of the command %s from %s can't be declared: %v"` | Missed | #11 |
| `laravel/command.go:641` | error | `"laravel: the command %s from %s has the option %s, which every command has: give it another name"` | Missed | #11 |
| `laravel/command.go:644` | error | `"laravel: the command %s from %s declares --isolated, which Isolation already adds: give it another name"` | Missed | MR37 |
| `laravel/command.go:668` | error | `"laravel: %s has a nil command"` | Missed | #11 |
| `laravel/command.go:675` | error | `"laravel: %s has a command named %q: give it a name without spaces, such as posts:prune"` | Missed | #11 |
| `laravel/command.go:677` | error | `"laravel: %s has a command named %s, which is one of Laravel's: give it another name"` | Missed | #11 |
| `laravel/command.go:679` | error | `"laravel: %s has a command named %s, which another command already has"` | Missed | #11 |
| `laravel/command.go:681` | error | `"laravel: %s has a command named %s, which is another command's alias"` | Missed | #11 |
| `laravel/command.go:691` | error | `"laravel: %s has the command %s with the alias %q, which isn't a name of its own: give it another alias"` | Missed | #11 |
| `laravel/command.go:765` | error | `` "%v\n\nFor more information, try `--help`." `` | Missed | MR30 |
| `laravel/command.go:774` | error | `` "unknown command `%s`" `` | Missed | #11 |
| `laravel/command.go:774` | error | `"%v [OPTIONS] <COMMAND>"` | Missed | #11 |
| `laravel/command.go:816` | error | `` "unexpected argument `%s`" `` | Missed | MR30 |
| `laravel/command.go:821` | error | `` "give `--isolated` only once" `` | Missed | MR30 |
| `laravel/command.go:833` | error | `` "argument `%s` requires a value" `` | Missed | MR30 |
| `laravel/command.go:840` | error | `` "invalid value `%s` for `%s`\n%s" `` | Missed | MR30 |
| `laravel/command.go:854` | error | `` "missing required argument `<%s>`" `` | Missed | #11, MR30 |
| `laravel/command.go:856` | error | `` "unexpected argument `%s`" `` | Missed | #11, MR30 |
| `laravel/lang_publish.go:53` | error | `` "`%s` isn't a language code, such as `es` or `pt_BR`" `` | Missed | MR30 |
| `laravel/lang_publish.go:65` | error | `"%s isn't valid: %w"` | Out of scope | It reports a translation file of the application that isn't valid, which is a file. |
| `laravel/lang_publish.go:75` | error | `"%s isn't valid: %w"` | Out of scope | It reports a translation file of the application that isn't valid, which is a file. |
| `laravel/laravel.go:865` | panic | `"laravel: the application has services of type %s, not %s: pass %s to laravel.ServicesOf, or register %s instead"` | Reported | servicetype: M1, M46 |
| `laravel/laravel.go:868` | panic | `"laravel: the application has no services of type %s: build them in laravel.Options.Services, or install the package that registers them in laravel.Options.Packages"` | Reported | servicetype: M1, M46 |
| `laravel/laravel.go:884` | error | `"laravel: Options.LogHandler: %w"` | Out of scope | It wraps the error that the application's own `Options.LogHandler` function returns at startup. |
| `laravel/laravel.go:930` | error | `"laravel: the application has no database: set DATABASE_URL, such as postgres://postgres@127.0.0.1/laravel"` | Missed | MR29 |
| `laravel/laravel.go:961` | error | `"laravel: the database connection %s has no URL: set it in config.Database.Connections"` | Missed | MR29 |
| `laravel/laravel.go:967` | error | `"the database connection %s: %w"` | Missed | MR27 |
| `laravel/laravel.go:1034` | error | `"laravel: Options.SocialProviders[%q] has no User function: set User, such as to social.UserInfo with the provider's user info URL"` | Missed | #6 |
| `laravel/laravel.go:1051` | error | `"laravel: DB_CONNECTION is set to %q, which isn't a connection in config.Database.Connections"` | Missed | MR29 |
| `laravel/laravel.go:1191` | error | `"laravel: %s is set to %q, which isn't a connection in config.Database.Connections"` | Missed | MR29 |
| `laravel/laravel.go:1205` | error | `"laravel: FEATURE_STORE is set to database, but the application has no database: set DATABASE_URL"` | Missed | MR29 |
| `laravel/laravel.go:1209` | error | `"laravel: FEATURE_STORE is set to %q, which isn't a feature store: use %s, or set Options.FeatureStore to a store of your own"` | Missed | MR29 |
| `laravel/laravel.go:1231` | error | `"laravel: SESSION_DRIVER is set to database, but the application has no database: set DATABASE_URL"` | Missed | MR29 |
| `laravel/laravel.go:1244` | error | `"laravel: SESSION_DRIVER is set to redis, but SESSION_CONNECTION can't be used: %w"` | Missed | MR29 |
| `laravel/laravel.go:1249` | error | `"laravel: SESSION_DRIVER is set to %q, which isn't a session driver: use %s, or replace the StartSession middleware with one that has your store"` | Missed | MR29 |
| `laravel/listen.go:279` | error | `"laravel: the queued listener %T can't push to the queue connection %q: %w"` | Missed | MR29 |
| `laravel/log.go:47` | error | `"log: the %s channel is listed twice"` | Missed | MR29 |
| `laravel/log.go:53` | error | `"log: the %s channel's format is %q, which isn't text or json"` | Missed | MR29 |
| `laravel/log.go:62` | error | `"log: log files can't be written in %s: %w"` | Out of scope | It reports a log directory that the process can't write to, which is a fact of the machine. |
| `laravel/log.go:66` | error | `"log: %q isn't a log channel: stderr, stdout, daily, or laravel-cloud-socket"` | Missed | MR29 |
| `laravel/mailers.go:39` | error | `"there's no disk named %s in config.Filesystems.Disks"` | Missed | MR29 |
| `laravel/make_command.go:45` | error | `` "command name `%s` needs to start with a letter and have only letters, digits, colons, dashes, and underscores" `` | Missed | MR30 |
| `laravel/make_command.go:50` | error | `` "command name `%s` can't end in `test`, since Go builds a file whose name ends in `_test.go` only for tests" `` | Missed | MR30 |
| `laravel/make_command.go:65` | error | `` "a command already exists in `%s`" `` | Out of scope | It reports a file that already exists in the application's directory. |
| `laravel/make_command.go:158` | panic | `"laravel: the command stub doesn't parse: %v"` | Internal | The framework's own embedded stub fails to parse, which no user's code or input causes. |
| `laravel/make_job.go:66` | error | `` "`%s` can't import `%s`: %w" `` | Out of scope | It wraps the error of editing the application's jobs file, which depends on the file. |
| `laravel/make_job.go:78` | error | `` "a job already exists in `%s`" `` | Out of scope | It reports a file that already exists in the application's directory. |
| `laravel/make_job.go:104` | error | `` "package `%s` needs a lowercase path, such as `orders`" `` | Missed | MR30 |
| `laravel/make_job.go:112` | error | `` "job name `%s` needs to start with a letter and have only letters, digits, dashes, and underscores" `` | Missed | MR30 |
| `laravel/make_job.go:116` | error | `` "job name `%s` can't end in `test`, since Go builds a file whose name ends in `_test.go` only for tests" `` | Missed | MR30 |
| `laravel/make_job.go:147` | panic | `"laravel: the job stub doesn't parse: %v"` | Internal | The framework's own embedded stub fails to parse, which no user's code or input causes. |
| `laravel/make_job.go:209` | error | `` "the application's `go.mod` can't be read: %w" `` | Out of scope | It reports an application `go.mod` that can't be read, which is a file. |
| `laravel/make_job.go:220` | error | `` "the application's `go.mod` declares no module" `` | Out of scope | It reports an application `go.mod` without a module line, which is a file. |
| `laravel/migrate.go:221` | error | `` "`%s` can't be read: %w" `` | Out of scope | It reports a migrations file that can't be read, which is a file of the application. |
| `laravel/migrate.go:225` | error | `` "`%s` has no `All` list to empty" `` | Out of scope | It reports a migrations file without an `All` list, which is a file of the application. |
| `laravel/migrate.go:228` | error | `` "`%s` can't be formatted: %w" `` | Out of scope | It reports a migrations file that can't be formatted after the edit, which depends on the file. |
| `laravel/migrate.go:284` | error | `` "argument `--create` can't be used with `--table`" `` | Missed | MR30 |
| `laravel/migrate.go:321` | error | `` "database connection `%s` isn't defined; add it to config.Database.Connections" `` | Missed | MR30 |
| `laravel/migrate.go:324` | error | `` "database connection `%s` isn't defined; the connections are `%s`" `` | Missed | MR30 |
| `laravel/migrate.go:377` | error | `` "database `%s` doesn't exist on connection `%s`; use `--force` to create it" `` | Out of scope | It reports a database that doesn't exist on the server, which is the server's state. |
| `laravel/migrate.go:417` | error | `` "database `%s` doesn't exist on connection `%s`; run `migrate` to create it" `` | Out of scope | It reports a database that doesn't exist on the server, which is the server's state. |
| `laravel/migrate.go:517` | error | `` "migration name `%s` needs to start with a letter and have only letters, digits, and underscores" `` | Missed | MR30 |
| `laravel/migrate.go:520` | error | `` "migration name `%s` can't end in `_test`, since Go builds a file whose name ends in `_test.go` only for tests" `` | Missed | MR30 |
| `laravel/migrate.go:526` | error | `` "a migration named `%s` already exists in `%s`" `` | Out of scope | It reports a migration file that already exists in the application's directory. |
| `laravel/migrate.go:571` | panic | `"laravel: the stub for %v doesn't parse: %v"` | Internal | The framework's own embedded stub fails to parse, which no user's code or input causes. |
| `laravel/migrate.go:583` | error | `` "`%s` can't be read: %w" `` | Out of scope | It reports a migrations file that can't be read, which is a file of the application. |
| `laravel/migrate.go:588` | error | `` "`%s` has no `All` list to add to" `` | Out of scope | It reports a migrations file without an `All` list, which is a file of the application. |
| `laravel/migrate.go:598` | error | `` "`%s` can't be formatted: %w" `` | Out of scope | It reports a migrations file that can't be formatted after the edit, which depends on the file. |
| `laravel/migrate.go:670` | panic | `"laravel: the migration stub doesn't parse: %v"` | Internal | The framework's own embedded stub fails to parse, which no user's code or input causes. |
| `laravel/package.go:140` | error | `"Packages is given nil: pass the value that the package's constructor returns, such as inspire.New()"` | Missed | MR31 |
| `laravel/package.go:170` | panic | `"laravel.Builder: registrar is nil"` | Missed | MR31 |
| `laravel/package.go:268` | error | `"the views namespace %s is Laravel's: give the package's views a namespace of its own"` | Missed | #11 |
| `laravel/package.go:296` | error | `"the translations have no files: give them an fs.FS, such as an embed.FS"` | Missed | MR100 |
| `laravel/package.go:327` | error | `"the mailer has no name: give it a name, such as postmark"` | Missed | #11 |
| `laravel/package.go:329` | error | `"the mailer %s has no transport: give it a mail.Transport value"` | Missed | #11 |
| `laravel/package.go:331` | error | `"the mailer %s is already taken by another package"` | Missed | #11 |
| `laravel/package.go:347` | error | `"the search engine has no name: give it a name, such as algolia"` | Missed | #11 |
| `laravel/package.go:349` | error | `"the search engine %s is nil: give it a search.Engine value"` | Missed | #11 |
| `laravel/package.go:351` | error | `"the search engine %s is already taken by another package"` | Missed | #11 |
| `laravel/package.go:366` | error | `"the AI provider has no name: give it a name, such as bedrock"` | Missed | MR31 |
| `laravel/package.go:368` | error | `"the AI provider %s is nil: give it an ai.TextProvider value"` | Missed | MR31 |
| `laravel/package.go:370` | error | `"the AI provider %s is already taken by another package"` | Missed | MR31 |
| `laravel/package.go:385` | error | `"the AI driver has no name: give it a name, such as bedrock"` | Missed | MR31 |
| `laravel/package.go:387` | error | `"the AI driver %s is nil: give it an ai.DriverFactory function"` | Missed | MR31 |
| `laravel/package.go:389` | error | `"the AI driver %s is already taken by another package"` | Missed | MR31 |
| `laravel/package.go:407` | error | `"the social provider name %q is Laravel's: give the package's provider a name of its own"` | Reported | authconfig: U44 |
| `laravel/package.go:409` | error | `"the social provider %s has no User function: set User, such as to social.UserInfo with the provider's user info URL"` | Reported | authconfig: U44 |
| `laravel/package.go:411` | error | `"the social provider %s is already taken by another package"` | Missed | MR31 |
| `laravel/package.go:446` | error | `"Services is given nil: give it the package's own value, such as the one its constructor returns"` | Missed | #11 |
| `laravel/package.go:458` | error | `"its services are a %T, as another package's are: give them a type of the package's own"` | Missed | MR31 |
| `laravel/package.go:460` | error | `"registers %T in Services more than once: register each service type once"` | Missed | MR31 |
| `laravel/package.go:473` | error | `"the queue connection has no name: give it a name, such as cloudflare"` | Missed | #11 |
| `laravel/package.go:475` | error | `"the queue connection %s has no driver: set Connection.Driver"` | Missed | #11 |
| `laravel/package.go:477` | error | `"the queue connection %s is already taken by another package"` | Missed | #11 |
| `laravel/package.go:550` | error | `"the storage driver has no name: give it a name, such as gcs"` | Missed | #198 |
| `laravel/package.go:552` | error | `"the storage driver %s is nil: give it a storage.DriverFactory function"` | Missed | #198 |
| `laravel/package.go:554` | error | `"the storage driver %s is already taken by another package"` | Missed | #198 |
| `laravel/package.go:569` | error | `"the %s store %s is nil: give it the store's value"` | Missed | #11 |
| `laravel/package.go:571` | error | `"the %s store name %q is Laravel's: give the package's store a name of its own"` | Missed | #11 |
| `laravel/package.go:573` | error | `"the %s store %s is already taken by another package"` | Missed | #11 |
| `laravel/package.go:712` | error | `"the %s namespace %q isn't a name: use letters, digits, dashes, and underscores"` | Missed | #11 |
| `laravel/package.go:714` | error | `"the %s namespace %s has no files: give it an fs.FS, such as an embed.FS"` | Missed | #11 |
| `laravel/package.go:716` | error | `"the %s namespace %s is already taken by another package"` | Missed | #11 |
| `laravel/package.go:770` | error | `"laravel: %s: %w"` | Missed | #11, #6, MR31 |
| `laravel/package.go:786` | error | `"laravel: Options.Packages[%d] is nil: list the value that the package's constructor returns, such as inspire.New()"` | Missed | #11 |
| `laravel/queue_commands.go:82` | error | `` "invalid value `%d` for `--concurrency`\nexpected a number from 1 to 65535" `` | Missed | MR30 |
| `laravel/queue_commands.go:202` | error | `` "queue connection `%s` isn't defined" `` | Missed | MR30 |
| `laravel/queue_commands.go:331` | error | `` "queue connection `%s` isn't defined" `` | Missed | MR30 |
| `laravel/queue_commands.go:359` | error | `` "cache store `%s` keeps nothing, so no worker would see this; set `QUEUE_CACHE_STORE` to a shared store, such as `database`" `` | Missed | MR29, MR30 |
| `laravel/queue_commands.go:424` | error | `` "give a queue or `--all`, not both" `` | Missed | MR30 |
| `laravel/queue_commands.go:426` | error | `` "missing required argument `<QUEUE>`" `` | Missed | MR30 |
| `laravel/queue_commands.go:434` | error | `` "queue connection `%s` isn't defined" `` | Missed | MR30 |
| `laravel/queue_commands.go:480` | error | `` "failed jobs aren't kept; the application has no database, or `config.Queue.Failed.Discard` is set" `` | Missed | MR29, MR30 |
| `laravel/queue_commands.go:641` | error | `` "no failed job has the ID `%s`" `` | Out of scope | It reports a failed job ID that the failed jobs table doesn't hold, which is database contents. |
| `laravel/queues.go:36` | error | `"laravel: the %s queue connection's OverflowStore can't be used: %w"` | Missed | MR29 |
| `laravel/queues.go:64` | error | `"laravel: the queue connection %s uses the Redis connection %q, which isn't in config.Redis.Connections"` | Missed | MR29 |
| `laravel/queues.go:75` | error | `"laravel: the queue connection %s has the driver %q, which isn't a queue driver: use database, redis, sqs, sync, or discard, or set Options.QueueConnections[%q] to a driver of your own"` | Missed | MR29 |
| `laravel/queues.go:82` | error | `"laravel: QUEUE_CONNECTION is set to database, but the application has no database: set DATABASE_URL, or use QUEUE_CONNECTION=sync"` | Missed | MR29 |
| `laravel/queues.go:89` | error | `"laravel: QUEUE_CACHE_STORE can't be used: %w"` | Missed | MR29 |
| `laravel/queues.go:157` | error | `"laravel: %s is set to %q, so %s can't be queued: %w"` | Missed | MR29 |
| `laravel/reverb.go:57` | error | `` "no Reverb application is configured; set `REVERB_APP_ID`, `REVERB_APP_KEY`, and `REVERB_APP_SECRET`" `` | Missed | MR29, MR30 |
| `laravel/reverb.go:61` | error | `"each Reverb application needs an ID, a key, and a secret"` | Missed | MR29, MR30 |
| `laravel/reverb.go:75` | error | `` "failed to listen on `%s`: %w" `` | Out of scope | It reports an address the process can't listen on, which is a fact of the machine. |
| `laravel/router.go:88` | error | `"laravel: %s %s can't be reached, since the health check answers %s: give one of them another path"` | Missed | #7 |
| `laravel/schedule_commands.go:289` | error | `` "scheduled task `%s` has no occurrence within four years" `` | Missed | #13 |
| `laravel/schedule_commands.go:361` | error | `` "cache store `%s` keeps nothing, so no scheduler would see this; set `CACHE_STORE` to a shared store, such as `database`, or call `UseCache` with one" `` | Missed | MR29, MR30 |
| `laravel/scope.go:70` | panic | `"laravel: the application has no database connection named %q: add it to config.Database.Connections"` | Missed | #11 |
| `laravel/scope.go:73` | panic | `"laravel: the application has no database connection named %q: its connections are %s"` | Missed | #11 |
| `laravel/seed.go:112` | error | `` "seeding `%s`: %w" `` | Out of scope | It wraps the error that a seeder's own `Run` returns, most often a database error at run time. |
| `laravel/seed.go:140` | error | `` "seeder `%s` isn't defined; add it to Options.Seeders" `` | Missed | #10, MR30 |
| `laravel/seed.go:143` | error | `` "seeder `%s` isn't defined; the seeders are `%s`" `` | Missed | #10, MR30 |
| `laravel/seed.go:210` | panic | `"laravel.CallSeeder needs a seeding run's context: call it from a seeder, with the ctx that its Run received"` | Reported | appcontext: X10 |
| `laravel/ticks.go:135` | error | `"has no name: give it one, such as flush-view-counts"` | Reported | schedule: T24, T25 |
| `laravel/ticks.go:137` | error | `"has the name of another tick: give each a name of its own"` | Reported | schedule: T24, T26 |
| `laravel/ticks.go:139` | error | `"has no Run function"` | Reported | schedule: T24, T25 |
| `laravel/ticks.go:141` | error | `"needs an interval longer than zero in Every"` | Reported | schedule: T24, T25 |
| `laravel/ticks.go:143` | error | `"has a jitter of %s, which must be shorter than its interval of %s"` | Reported | schedule: T24, T25 |
| `laravel/ticks.go:147` | error | `"laravel: the tick %q %s"` | Reported | schedule: T24 |
| `laravel/users.go:31` | error | `"laravel: Options.Users has two for %s, %T and %T: keep one"` | Reported | authconfig: U54 |
| `laravel/vendor_publish.go:41` | error | `` "there are no views in the `%s` namespace; use one of %s" `` | Missed | MR30 |
| `laravel/vendor_publish.go:67` | error | `` "the `%s` namespace has no view named `%s`" `` | Missed | MR30 |
| `laravel/views.go:69` | error | `"laravel: Options.Translations: %w"` | Missed | MR100 |
| `laravel/workflows.go:51` | error | `"laravel: WORKFLOW_STORE is set to %q, which isn't a workflow store: use %s, or set Options.WorkflowStore to a store of your own"` | Missed | MR29 |
| `laravel/workflows.go:86` | error | `"expected pending, running, waiting, completed, failed, or cancelled"` | Missed | MR30 |
| `laravel/workflows.go:96` | error | `` "expected `name=value`" `` | Missed | MR30 |
| `laravel/workflows.go:117` | error | `` "no workflow run has the ID `%s`" `` | Out of scope | It reports a workflow run ID that the store doesn't hold, which is the store's contents. |
| `laravel/workflows.go:326` | error | `"give either the IDs of the runs to cancel or filters, not both"` | Missed | MR30 |
| `laravel/workflows.go:332` | error | `` "give the IDs of the runs to cancel, or select them with `--status`, `--name`, or `--attribute`" `` | Missed | MR30 |
| `laravel/workflows.go:334` | error | `"a run that has completed, failed, or been cancelled can't be cancelled"` | Missed | MR30 |
| `broadcast/broadcast.go:147` | error | `"broadcast: the channel %q must contain ASCII letters, digits, or _ - = @ , . ;, up to 200 bytes with its prefix"` | Missed | #4, MR91 |
| `broadcast/broadcast.go:384` | error | `"broadcast: Event requires a non-nil event"` | Missed | MR91 |
| `broadcast/broadcast.go:412` | error | `"broadcast: the %s method of %s has a pointer receiver, so Laravel would ignore it: use a value receiver, or dispatch a *%s instead"` | Reported | event: Z7 |
| `broadcast/broadcast.go:414` | error | `"broadcast: the %s method of %s has signature %s, so Laravel would ignore it: declare it as %s"` | Reported | event: Z7 |
| `broadcast/broadcast.go:555` | error | `"broadcast: the payload of %s doesn't encode as JSON: %w"` | Missed | #15 |
| `broadcast/broadcast.go:558` | error | `"broadcast: the payload of %s must be a JSON object, not %s"` | Missed | #4 |
| `broadcast/broadcast.go:579` | error | `"broadcast: there's no connection named %q: add it to config.Broadcasting.Connections"` | Missed | MR91 |
| `broadcast/broadcast.go:612` | error | `"broadcast: the Inertia props of %s don't encode as JSON: %w"` | Missed | #15 |
| `broadcast/broadcast.go:616` | error | `"broadcast: the Inertia props of %s must be a JSON object, not %s"` | Missed | MR91 |
| `broadcast/broadcast.go:623` | error | `"broadcast: the payload of %s: %w"` | Internal | Unreachable: `prepare` gives `withProps` only the JSON object that `json.Marshal` made of the payload (`broadcast/broadcast.go:553-561`), which decodes as a map, so no user sees it. |
| `broadcast/broadcast.go:626` | error | `"broadcast: the payload of %s has a %s field, which Inertia's live props use: rename it"` | Missed | MR91 |
| `broadcast/broadcast.go:642` | error | `"broadcast: the event name %q needs 1 to 200 bytes, no control characters, and no pusher: prefix"` | Missed | #4 |
| `broadcast/broadcast.go:685` | error | `"broadcast: the connection %q can't authorize subscriptions: only a Reverb connection can"` | Missed | MR91 |
| `broadcast/broadcast.go:691` | error | `"broadcast: a presence channel's member needs an ID"` | Missed | #4, MR91 |
| `broadcast/broadcast.go:698` | error | `"broadcast: the member's information doesn't encode as JSON: %w"` | Missed | MR91 |
| `broadcast/connection.go:53` | error | `"broadcast: Reverb needs an application ID of ASCII letters, digits, underscores, or hyphens: set REVERB_APP_ID"` | Missed | MR91 |
| `broadcast/connection.go:56` | error | `"broadcast: Reverb needs the application's key and secret: set REVERB_APP_KEY and REVERB_APP_SECRET"` | Missed | MR91 |
| `broadcast/connection.go:60` | error | `"broadcast: Reverb's URL must be an HTTP or HTTPS origin, such as http://localhost:8080: check REVERB_SCHEME, REVERB_HOST, and REVERB_PORT"` | Missed | MR91 |
| `broadcast/connection.go:102` | error | `"broadcast: Reverb's URL is invalid: %w"` | Internal | Unreachable: `Publish` calls `Validate` first (`connection.go:69`), which takes only a URL that parses and is an origin, and the path and the query that follow it are the framework's own, so no user sees it. |
| `broadcast/connection.go:112` | error | `"broadcast: publishing to Reverb failed: %w"` | Out of scope | It reports a request to the Reverb server that failed, which depends on the network. |
| `broadcast/connection.go:122` | error | `"%v"` | Out of scope | It reports the status and the body that the Reverb server answered with. |
| `broadcast/socket.go:63` | error | `"A broadcast socket ID must have the form digits.digits."` | Missed | #4, MR91 |
| `cache/cache.go:95` | error | `"cache: the value isn't an integer"` | Out of scope | `Increment` returns it when the value stored under the key isn't a whole number, which is data in the cache. |
| `cache/cache.go:554` | error | `"cache: the value of %s isn't a %T: %w"` | Missed | #15 |
| `cache/cache.go:579` | error | `"cache: encoding the value of %s: %w"` | Missed | #15 |
| `cache/context.go:26` | panic | `"%v"` | Missed | MR24 |
| `cache/failover.go:45` | panic | `"cache: a failover store needs at least one store"` | Missed | MR24 |
| `cache/lock.go:16` | panic | `"cache: the lock %s needs a positive lifetime, but it was given %s"` | Missed | #3 |
| `cache/lock.go:55` | error | `"cache: the lock %s was restored, so it has no lifetime to be acquired for"` | Missed | #3 |
| `cache/lock.go:156` | panic | `"cache: the lock %s needs a positive lifetime, but it was given %s"` | Missed | #3 |
| `cache/lock.go:212` | error | `"cache: the lock %v is held by someone else"` | Out of scope | `LockTimeoutError` reports a lock that another process held past the wait, which is state at run time. |
| `config/broadcasting.go:90` | error | `"isn't http or https"` | Internal | A parse function's words, which reach no user on their own: `Env.Value` wraps them in `config/env.go:245`. |
| `config/config.go:409` | error | `"isn't a supported cipher: aes-128-cbc, aes-256-cbc, aes-128-gcm, or aes-256-gcm"` | Internal | `parseCipher` puts these words in place of `crypt/crypt.go:82`'s, and they reach no user on their own: `Env.Value` wraps them in `config/env.go:245`. |
| `config/config.go:418` | error | `"isn't a port from 1 to 65535"` | Internal | A parse function's words, which reach no user on their own: `Env.Value` wraps them in `config/env.go:245`, and `config/config.go:389` drops them. |
| `config/config.go:427` | error | `"isn't a whole number of zero or more"` | Internal | A parse function's words, which reach no user on their own: `Env.Value` wraps them in `config/env.go:245`. |
| `config/config.go:455` | error | `"isn't lax, strict, or none"` | Internal | A parse function's words, which reach no user on their own: `Env.Value` wraps them in `config/env.go:245`. |
| `config/database.go:165` | error | `"isn't a number of fractional digits from 0 to 6"` | Internal | A parse function's words, which reach no user on their own: `Env.Value` wraps them in `config/env.go:245`. |
| `config/env.go:72` | error | `"config: %s: %w"` | Out of scope | It reports a .env file that can't be read or parsed, which is a file of the deployment. |
| `config/env.go:175` | panic | `"config.Env.%v accepts at most one fallback; pass the variable name and a single default value"` | Missed | MR38 |
| `config/env.go:185` | error | `"config: %s is required"` | Missed | MR29 |
| `config/env.go:203` | error | `"isn't a whole number"` | Internal | `Env.Int`'s parse words, which reach no user on their own: `Env.Value` wraps them in `config/env.go:245`. |
| `config/env.go:245` | error | `"config: %s is set to %q, which %w"` | Missed | #11 |
| `config/env.go:280` | error | `"isn't true or false"` | Internal | `parseBool`'s words, which reach no user on their own: `Env.Bool`, `parseSecure`, and `parseSticky` return them to `Env.Value`, which wraps them in `config/env.go:245`. |
| `config/filesystems.go:217` | error | `"config: LARAVEL_CLOUD_DISK_CONFIG isn't Laravel Cloud's JSON description of the environment's buckets"` | Missed | MR29 |
| `config/filesystems.go:259` | error | `"a bucket is missing its disk, bucket, endpoint, or keys"` | Internal | `cloudDisksFromJSON`'s words, which reach no user: its only caller, at `config/filesystems.go:214-216`, drops them and records `:217` in their place. |
| `config/hashing.go:52` | error | `"config: ARGON_MEMORY is set to %q, which must be at least 8 times ARGON_THREADS (%d)"` | Missed | MR29 |
| `config/hashing.go:75` | error | `"isn't bcrypt, argon, or argon2id"` | Internal | A parse function's words, which reach no user on their own: `Env.Value` wraps them in `config/env.go:245`. |
| `config/hashing.go:84` | error | `"isn't a whole number from %d to %d"` | Internal | A parse function's words, which reach no user on their own: `Env.Value` wraps them in `config/env.go:245`. |
| `config/hashing.go:93` | error | `"isn't a whole number from %d to %d"` | Internal | A parse function's words, which reach no user on their own: `Env.Value` wraps them in `config/env.go:245`. |
| `config/hashing.go:102` | error | `"isn't a whole number from %d to %d"` | Internal | A parse function's words, which reach no user on their own: `Env.Value` wraps them in `config/env.go:245`. |
| `config/hashing.go:111` | error | `"isn't a whole number from %d to %d"` | Internal | A parse function's words, which reach no user on their own: `Env.Value` wraps them in `config/env.go:245`. |
| `config/log.go:119` | error | `"isn't a log level: debug, info, warning, or error"` | Internal | A parse function's words, which reach no user on their own: `parseLogLevels` and `parseLevel` return them to `Env.Value`, which wraps them in `config/env.go:245`. |
| `config/log.go:121` | error | `"isn't a list of the log channels stderr, stdout, daily, and laravel-cloud-socket"` | Internal | A parse function's words, which reach no user on their own: `Env.Value` wraps them in `config/env.go:245`. |
| `config/log.go:131` | error | `"lists %s twice"` | Internal | A parse function's words, which reach no user on their own: `Env.Value` wraps them in `config/env.go:245`. |
| `config/log.go:166` | error | `"isn't text or json"` | Internal | A parse function's words, which reach no user on their own: `Env.Value` wraps them in `config/env.go:245`. |
| `config/mail.go:98` | error | `"isn't a whole number from 1 up"` | Internal | A parse function's words, which reach no user on their own: `Env.Value` wraps them in `config/env.go:245`. |
| `config/mail.go:110` | error | `"isn't a list of whole seconds separated by commas, such as 10,60,600"` | Internal | A parse function's words, which reach no user on their own: `Env.Value` wraps them in `config/env.go:245`. |
| `config/queue.go:180` | error | `"config: LARAVEL_CLOUD_MANAGED_QUEUES_CONFIG isn't Laravel Cloud's JSON description of managed queues"` | Missed | MR29 |
| `config/reverb.go:191` | error | `"isn't a whole number of seconds from 1 up"` | Internal | A parse function's words, which reach no user on their own: `Env.Value` wraps them in `config/env.go:245`. |
| `config/reverb.go:207` | error | `"isn't all, members, or none"` | Internal | A parse function's words, which reach no user on their own: `Env.Value` wraps them in `config/env.go:245`. |
| `config/search.go:100` | error | `"isn't an embedding source: use huggingFace or openAi"` | Internal | A parse function's words, which reach no user on their own: `Env.Value` wraps them in `config/env.go:245`. |
| `config/search.go:109` | error | `"config: MEILISEARCH_EMBEDDER and MEILISEARCH_EMBEDDING_SOURCE are both set, but Meilisearch embeds with one embedder: set MEILISEARCH_EMBEDDER to use an embedder you set up in each index's settings, or MEILISEARCH_EMBEDDING_SOURCE to have search:index set one up"` | Missed | MR29 |
| `config/search.go:114` | error | `"config: MEILISEARCH_EMBEDDING_SOURCE is set to %q, but MEILISEARCH_EMBEDDING_MODEL isn't set: name the model to embed with, such as %s"` | Missed | MR29 |
| `config/search.go:118` | error | `"config: MEILISEARCH_EMBEDDING_SOURCE is set to \"openAi\", but MEILISEARCH_EMBEDDING_API_KEY isn't set: set it to the OpenAI API key that Meilisearch embeds with"` | Missed | MR29 |
| `config/tracing.go:85` | error | `"isn't an http or https URL, such as http://localhost:4318"` | Internal | A parse function's words, which reach no user on their own: `Env.Value` wraps them in `config/env.go:245`. |
| `config/tracing.go:102` | error | `"isn't a list of key=value pairs, such as x-api-key=secret"` | Internal | A parse function's words, which reach no user on their own: `Env.Value` wraps them in `config/env.go:245`. |
| `config/tracing.go:116` | error | `"isn't a sampler: always_on, always_off, traceidratio, parentbased_always_on, parentbased_always_off, or parentbased_traceidratio"` | Internal | A parse function's words, which reach no user on their own: `Env.Value` wraps them in `config/env.go:245`. |
| `config/tracing.go:122` | error | `"isn't a number from 0 to 1"` | Internal | A parse function's words, which reach no user on their own: `Env.Value` wraps them in `config/env.go:245`. |
| `crypt/crypt.go:82` | error | `"crypt: the cipher %q isn't supported; supported ciphers are aes-128-cbc, aes-256-cbc, aes-128-gcm, and aes-256-gcm"` | Reported | cryptconfig: U46 |
| `crypt/crypt.go:131` | error | `"crypt: the payload is invalid"` | Missed | MR22 |
| `crypt/crypt.go:134` | error | `"crypt: the MAC is invalid"` | Missed | MR22 |
| `crypt/crypt.go:137` | error | `"crypt: could not decrypt the data"` | Missed | MR22 |
| `crypt/crypt.go:140` | error | `` "crypt: no application encryption key has been specified; run `go run . key:generate` to create one" `` | Reported | cryptconfig: U46 |
| `crypt/crypt.go:177` | error | `"crypt: key %d of APP_PREVIOUS_KEYS isn't a valid %s key; list previous keys as they were set in APP_KEY, with their base64: prefix"` | Reported | cryptconfig: U46 |
| `crypt/crypt.go:212` | error | `"crypt: the application encryption key isn't valid base64"` | Reported | cryptconfig: U46 |
| `crypt/crypt.go:218` | error | `` "crypt: the application encryption key is %d bytes, but %s needs %d; run `go run . key:generate --force` to replace it" `` | Reported | cryptconfig: U46 |
| `crypt/crypt.go:266` | error | `"crypt: couldn't serialize the data for encryption: %w"` | Missed | #15 |
| `crypt/encrypted.go:55` | error | `"crypt: couldn't serialize the data for encryption: %w"` | Internal | Only `auth.TwoFactorCredentials` has a codec of the framework's, and it encodes a struct of bytes, texts, and a time. |
| `crypt/encrypted.go:80` | error | `"crypt: the value decrypted, but it isn't the JSON of a %s: %w"` | Missed | MR22 |
| `crypt/encrypted.go:85` | error | `"crypt: the value decrypted, but it isn't the JSON of a %s: %w"` | Missed | MR22 |
| `crypt/encrypted.go:102` | error | `"crypt: an Encrypted value doesn't encode as JSON, so that it stays on the server; tag the field json:\"-\""` | Missed | MR20 |
| `date/civil.go:41` | error | `"date: %q isn't a date written as 2026-10-05"` | Missed | MR25 |
| `date/civil.go:160` | error | `"date: the column is NULL, which a date.Date can't hold: declare the field as a *date.Date"` | Out of scope | Whether the column is NULL is the value of a row. |
| `date/civil.go:163` | error | `"date: a date column holds a time or text, but this one holds a %T"` | Out of scope | The Go type the driver gives for the column is a value at run time. |
| `db/db.go:220` | error | `"db: password provider failed"` | Out of scope | `ErrPassword`, which `db.go:231` wraps the error of the application's own `Config.Password` callback in when a connection opens. |
| `db/db.go:232` | error | `"%w: %w"` | Out of scope | It wraps the error that the application's own `Config.Password` callback returns when a connection opens. |
| `db/db.go:263` | error | `"db: driver connection does not support ExecContext for Init statements"` | Out of scope | Whether the connection implements `driver.ExecerContext` depends on the driver that the database URL picks at run time, and `Init` comes from configuration. |
| `db/db.go:271` | error | `"db: connection init %q: %w"` | Out of scope | It wraps the database server's error for an `Init` statement from configuration, when a connection opens. |
| `db/db.go:298` | error | `"db: the time precision %v isn't a power of ten from 1µs to 1s, such as time.Millisecond"` | Missed | #10 |
| `db/db.go:360` | error | `"db: %q isn't a database URL, such as postgres://user@127.0.0.1/app"` | Missed | MR27 |
| `db/db.go:372` | error | `"db: the database URL's scheme is %s, but the application has no database drivers: add one, such as postgres.Driver, to Options.Drivers"` | Missed | MR27 |
| `db/db.go:378` | error | `"db: the database URL's scheme is %s, but the application's drivers open %s: add the driver for %s to Options.Drivers"` | Missed | MR27 |
| `db/db.go:551` | error | `"db: the database URL isn't valid: %w"` | Missed | MR27 |
| `db/db.go:633` | error | `"db: the query returned %d result sets, but SelectSets was given %d slices to scan them into"` | Out of scope | The number of result sets is what the query, such as a stored procedure, returns from the server at run time. |
| `db/db.go:961` | error | `"%v (SQL: %s)"` | Out of scope | `QueryError` wraps the database server's error for a statement, with its SQL, which depends on the server and its data at run time. |
| `db/db.go:995` | error | `"db: no row matched the query"` | Out of scope | `NotFoundError` reports that no row matched, which is database contents. |
| `db/db.go:998` | error | `"db: no row in %v matched the query"` | Out of scope | `NotFoundError` reports that no row of the table matched, which is database contents. |
| `db/db.go:1022` | error | `"db: more than one row in %v matched a query that expected one"` | Out of scope | `MultipleRowsError` reports that more than one row matched, which is database contents. |
| `db/expand.go:22` | error | `"db: In needs a slice, but it was given %T"` | Reported | dbquery: Q8, Q9 |
| `db/expand.go:24` | error | `"db: In was given an empty slice, which no SQL list can hold: check for one before you run the query"` | Missed | MR26 |
| `db/expand.go:81` | error | `"db: Rows needs a slice, but it was given %T"` | Reported | dbquery: Q42 |
| `db/expand.go:84` | error | `"db: Rows needs at least one row and one column"` | Reported | dbquery: Q42 |
| `db/expand.go:119` | error | `"db: Rows was given a nil row"` | Missed | MR26 |
| `db/expand.go:128` | error | `"db: Rows was given a row without the column %s"` | Missed | MR26 |
| `db/expand.go:137` | error | `"db: Rows was given %s, which has no field for the column %s"` | Reported | dbquery: Q42 |
| `db/expand.go:141` | error | `"db: Rows can't read the column %s of %s: %w"` | Missed | MR26 |
| `db/expand.go:146` | error | `"db: Rows needs rows that are structs or db.Values, but it was given %s"` | Reported | dbquery: Q42 |
| `db/json.go:48` | error | `"db: the JSON path %s has the key %q: a key may hold only letters, digits, _, and -"` | Missed | #10 |
| `db/json.go:55` | error | `"db: the JSON path %s has an array index that isn't a number in brackets, such as [0]"` | Missed | #10 |
| `db/json.go:306` | error | `"db: the value a JSON document should contain can't be JSON: %w"` | Missed | #15 |
| `db/json.go:345` | error | `"db: SQLite can't check that a JSON document at %s contains an object: compare its keys with Where instead"` | Missed | MR28 |
| `db/json.go:395` | error | `"db: WhereJSONContainsKey needs a column with a JSON path, such as options->theme, but it was given %s"` | Missed | #10 |
| `db/json.go:550` | error | `"db: a value written into a JSON column can't be JSON: %w"` | Missed | #15 |
| `db/json_column.go:48` | error | `"db: the %s doesn't encode as JSON: %w"` | Missed | #15 |
| `db/json_column.go:65` | error | `"db: the column is NULL, which a db.JSON[%s] can't hold: declare the field as a *db.JSON"` | Out of scope | A NULL in the column is row data. #10 lists NULLs as not planned (R-4, R-11, R-16, R-17). |
| `db/json_column.go:67` | error | `"db: a JSON column holds text, but this one holds a %T"` | Out of scope | The Go type the driver reads depends on the driver and the column's type in the database. |
| `db/json_column.go:72` | error | `"db: the column isn't the JSON of a %s: %w"` | Out of scope | Whether the stored JSON decodes as T depends on the row's data. |
| `db/keys.go:205` | error | `"db: %s pages by the keys of each row that the page's Get reads, but get returned %d rows for %d that Get read: read the page with Get, and return its rows in order"` | Out of scope | The counts differ only when the user's get returns a page with a different number of rows than Get read, which depends on the rows at run time. An empty page passes. |
| `db/migrate.go:130` | error | ``"loading the schema dump `%s` failed: %w"`` | Out of scope | It wraps the error of loading the schema dump file into the database, which depends on the file and the server at run time. |
| `db/migrate.go:151` | error | ``"migration `%s` failed: %w"`` | Out of scope | It wraps whatever the migration's `Run` returns, most often a database error at run time. The blueprint errors it can carry have rows of their own (`schema_blueprint.go:238` and the rest). |
| `db/migrate.go:179` | error | `"db: the migration ran in another process"` | Internal | `errRanElsewhere`, which `Migrator.run` returns (`migrate.go:208`) and `Migrator.migrate` drops (`migrate.go:147`), so no user sees it. |
| `db/migrate.go:269` | error | `"db: a migration has no name"` | Reported | dbmigrate: Q27, Q28, Q30 |
| `db/migrate.go:271` | error | ``"db: the migration `%s` has no Run function"`` | Reported | dbmigrate: Q27, Q28, Q30 |
| `db/migrate.go:273` | error | ``"db: two migrations are named `%s`"`` | Reported | dbmigrate: Q27, Q28, Q30 |
| `db/migrate.go:343` | error | `"db: migrations need a connection pool, but this DB is a transaction"` | Out of scope | Whether the DB is a transaction depends on the ctx or DB passed at run time; the framework's own commands pass the connection pool. |
| `db/migrate.go:360` | error | `"db: migrations need two or more connections, one of them to hold the migration lock: set DB_MAX_CONNECTIONS to 2 or more"` | Missed | MR29 |
| `db/migrate.go:414` | error | `"db: another migrate held the migration lock for a day"` | Out of scope | Another process holding the migration lock is process state at run time. #10 lists lock errors as not planned (R-8). |
| `db/migrate.go:449` | error | `"db: the database URL isn't valid: %w"` | Missed | MR27 |
| `db/migrate.go:453` | error | `"db: the database URL doesn't name a database to create"` | Missed | MR27 |
| `db/migrate.go:463` | error | `"db: Laravel creates PostgreSQL, MySQL, and MariaDB databases, not %s ones"` | Missed | MR27 |
| `db/paginate.go:100` | error | `"db: CursorPaginate orders by columns only, but the query orders by %s"` | Missed | #10 |
| `db/paginate.go:340` | error | `"db: CursorPaginate can't order by %s: %w"` | Out of scope | A NULL in an ordered column is row data. #10 lists NULLs as not planned (R-4, R-11, R-16, R-17). |
| `db/paginate.go:344` | error | `"db: CursorPaginate can't order by %s: %w"` | Out of scope | It wraps `cursorValueOf`'s error: a NULL in the row, or the type that the driver reads for the column (`paginate.go:392`), neither of which the source holds. |
| `db/paginate.go:392` | error | `"a cursor can't hold a %s"` | Internal | The words of `cursorValueOf`, which reach no user on their own: its only caller wraps them in `paginate.go:344`. |
| `db/paginate.go:395` | error | `"a row holds NULL in it, and a cursor can't place a row past NULL: order by columns that can't be NULL"` | Internal | The sentinel `errNullCursor`, which reaches no user on its own: `paginate.go:340` wraps it, and `cursorValueOf` returns it only to `paginate.go:344`, which wraps it. |
| `db/prepared.go:91` | error | `"db: a prepared statement's connection only runs the statement"` | Internal | `errPrepared` is returned only by `preparer.Begin` and `prepared.Exec` and `Query`, which database/sql never calls: no one begins a transaction on the private pools of preparers, and database/sql runs a statement through its `ExecContext` and `QueryContext`. |
| `db/query.go:411` | error | `"db: a %s needs a condition: add one in the function, or use CrossJoin"` | Missed | #10 |
| `db/query.go:437` | error | `"db: %q isn't an operator: use one of %s"` | Reported | dbquery: Q1, Q3 |
| `db/query.go:729` | error | `"db: WhereIn needs a slice or a subquery, but it was given %T"` | Reported | dbquery: Q6, Q9 |
| `db/query.go:1257` | error | `"db: %s isn't an aggregate: only count takes *"` | Reported | modelcolumn: E26 |
| `db/query.go:1344` | error | `"db: the sort direction must be asc or desc, but it was %q"` | Missed | MR26 |
| `db/read.go:43` | error | `"db: a query with a union can't lock its rows or use LimitPer"` | Missed | #10 |
| `db/read.go:1011` | error | `"db: the aggregate reads %s from the rows of a union, but the union doesn't select it: select it in each query"` | Missed | MR18 |
| `db/read.go:1027` | error | `"db: the aggregate reads %s from the query's distinct or grouped rows, but the query doesn't select it: select it"` | Missed | MR18 |
| `db/read.go:1130` | error | `"db: ChunkByID pages by %s, but a row holds NULL in it: page by a column that can't be NULL"` | Out of scope | A NULL in the key column is row data. #10 lists NULLs as not planned (R-4, R-11, R-16, R-17). |
| `db/read.go:1205` | error | `"db: Chunk needs an order, so the pages don't overlap: add OrderBy, or use ChunkByID"` | Missed | #10 |
| `db/read.go:1208` | error | `"db: Chunk needs a size of at least 1, but it was given %d"` | Missed | #10 |
| `db/replay.go:108` | error | `"db: replayed rows run no statements"` | Internal | `errReplay` is returned only by the `Prepare` and `Begin` methods of `replay` (`replay.go:110`, `:112`) and `stream` (`:181`, `:183`), which database/sql never calls: each of their pools runs one query through `QueryContext`, the replay pool inside `replay.row` and `rows`, and the stream pool inside `stream.rows` (`db.go:730`) and `prepared.go:170`. |
| `db/replicas.go:28` | error | `"db: the write URL %s: %w"` | Missed | MR27 |
| `db/replicas.go:51` | error | `"db: the read host %s needs a database server's URL to take the rest of its URL from, such as postgres://user@primary/app, but the URL is %s"` | Missed | MR27 |
| `db/replicas.go:62` | error | `"db: the read host %s: %w"` | Missed | MR27 |
| `db/replicas.go:85` | error | `"its scheme is %s, but the connection's driver opens %s"` | Internal | The words of `openEndpoint`, which reach no user on their own: its two callers wrap them in their own sites (`replicas.go:28`, `:62`). |
| `db/scan.go:115` | panic | `"db: %s.%s is tagged db:\",embed\", so it's a struct whose fields are columns, but it's a %s"` | Reported | modeltag: A6 |
| `db/scan.go:482` | error | `"db: %s has no column %s: name the column in a db tag, such as db:\"column_name\", or tag a field that isn't a column db:\"-\""` | Out of scope | Which columns the table has is the database's schema. #10 lists checks against the live table schema as not planned (R-2, R-3, R-12, R-13). |
| `db/scan.go:616` | panic | `"db: scanning rows needs a pointer to a slice, but it was given %T"` | Reported | dbquery: Q10, Q14 |
| `db/scan.go:619` | panic | `"db: scanning rows needs a non-nil pointer to a slice, but it was given a nil %T"` | Reported | dbquery: Q10, Q14 |
| `db/scan.go:630` | panic | `"db: %s needs a pointer, but it was given %T"` | Reported | dbquery: Q11, Q12, Q14 |
| `db/scan.go:633` | panic | `"db: %s needs a non-nil pointer, but it was given a nil %T"` | Reported | dbquery: Q11, Q12, Q14 |
| `db/scan.go:760` | error | `"db: a %s holds one column, but the query reads %d"` | Missed | MR19 |
| `db/schema_blueprint.go:238` | error | ``"db: the enum column `%s` needs at least one value"`` | Reported | dbmigrate: Q32, Q36 |
| `db/schema_blueprint.go:331` | error | `` "db: the set column `%s` runs on MySQL and MariaDB, not %s: use a JSON column" `` | Missed | MR28 |
| `db/schema_blueprint.go:334` | error | ``"db: the set column `%s` needs at least one value"`` | Missed | MR238 |
| `db/schema_blueprint.go:350` | error | `` "db: the vector column `%s` can't be created: %w" `` | Missed | MR28 |
| `db/schema_blueprint.go:353` | error | ``"db: the vector column `%s` needs at least one dimension"`` | Missed | MR238 |
| `db/schema_blueprint.go:467` | error | `` "db: the full-text index on `%s` can't be created: full-text indexes run on PostgreSQL, MySQL, and MariaDB, not SQLite" `` | Missed | MR28 |
| `db/schema_blueprint.go:479` | error | `` "db: the spatial index on `%s` can't be created: spatial indexes don't run on SQLite" `` | Missed | MR28 |
| `db/schema_blueprint.go:491` | error | `` "db: the vector index on `%s` can't be created: %w" `` | Missed | MR28 |
| `db/schema_blueprint.go:510` | error | ``"db: an index on `%s` needs at least one column"`` | Reported | dbmigrate: Q33, Q34, Q36 |
| `db/schema_blueprint.go:685` | error | ``"db: the foreign key `%s` references no table: call References or Constrained"`` | Reported | dbmigrate: Q33, Q35, Q36 |
| `db/schema_blueprint.go:779` | error | ``"db: the default of `%s` can't have ? placeholders: write its values into the SQL"`` | Reported | dbmigrate: Q24, Q26 |
| `db/schema_blueprint.go:783` | error | ``"db: the default of `%s` is a %T: use a string, a number, a bool, or db.Raw"`` | Reported | dbmigrate: Q23, Q26 |
| `db/schema_blueprint.go:949` | error | ``"db: Fixed is for Binary columns, but `%s` isn't one"`` | Reported | dbmigrate: Q32, Q36 |
| `db/schema_blueprint.go:1016` | error | ``"db: the column `%s` can't change in Create, which makes a new table: use Alter"`` | Reported | dbmigrate: Q33, Q34, Q36 |
| `db/schema_dump.go:45` | error | `"db: dumping a schema needs a connection pool, but this DB is a transaction"` | Out of scope | Whether the DB is a transaction depends on the ctx or DB passed at run time; the framework's own commands pass the connection pool. |
| `db/schema_dump.go:152` | error | `"db: the database URL isn't valid: %w"` | Missed | MR27 |
| `db/schema_dump.go:253` | error | `"db: the database URL isn't valid: %w"` | Missed | MR27 |
| `db/schema_dump.go:323` | error | `"db: sqlite3 can't open an in-memory database, so it can't dump one"` | Missed | MR27 |
| `db/schema_dump.go:390` | error | ``"db: schema dumps need `%s`, which isn't installed; install %s"`` | Out of scope | Whether the database's command-line client is installed is a fact of the machine at run time. |
| `db/schema_dump.go:399` | error | ``"db: `%s` failed: %s"`` | Out of scope | It carries the command-line client's own failure, at run time. |
| `db/schema_grammar.go:192` | error | `"db: the schema command %d has no SQL"` | Internal | Unreachable: `alterSQL`'s switch has a case for each of the 13 `commandKind` constants (`schema_blueprint.go:62-75`), so no user sees it. |
| `db/schema_grammar.go:225` | error | `` "db: PostgreSQL can't change `%s` to a generated column: drop the column and add it again" `` | Missed | MR28 |
| `db/schema_inspect.go:132` | error | `"db: only PostgreSQL has user-defined types"` | Missed | MR28 |
| `db/schema_sqlite.go:93` | error | ``"db: `%s` has no index named `%s`"`` | Out of scope | It runs only on SQLite, which the database URL picks at run time, and reads the live table's definition. #10 lists checks against the live table schema as not planned (R-2, R-3, R-12, R-13). |
| `db/schema_sqlite.go:103` | error | ``"db: `%s` has no index named `%s`"`` | Out of scope | It runs only on SQLite, which the database URL picks at run time, and reads the live table's definition. #10 lists checks against the live table schema as not planned (R-2, R-3, R-12, R-13). |
| `db/schema_sqlite.go:109` | error | ``"db: SQLite can't rename index `%s` because a table constraint created it"`` | Out of scope | It runs only on SQLite, which the database URL picks at run time, and reads the live table's definition. #10 lists checks against the live table schema as not planned (R-2, R-3, R-12, R-13). |
| `db/schema_sqlite.go:116` | error | ``"db: the definition of index `%s` can't be read"`` | Out of scope | It runs only on SQLite, which the database URL picks at run time, and reads the live table's definition. #10 lists checks against the live table schema as not planned (R-2, R-3, R-12, R-13). |
| `db/schema_sqlite.go:158` | error | ``"db: SQLite rebuilds `%s` to make this change, which it can't do in a transaction with foreign key checks on while `%s` refers to it: change the table in a migration, which turns the checks off"`` | Out of scope | It runs only on SQLite, which the database URL picks at run time, and depends on whether foreign key checks are on and which live tables refer to the table. |
| `db/schema_sqlite.go:198` | error | ``"db: the table `%s` doesn't exist"`` | Out of scope | It runs only on SQLite, which the database URL picks at run time, and reads the live table's definition. #10 lists checks against the live table schema as not planned (R-2, R-3, R-12, R-13). |
| `db/schema_sqlite.go:207` | error | ``"db: the definition of `%s` can't be read: %s"`` | Out of scope | It runs only on SQLite, which the database URL picks at run time, and reads the live table's definition. #10 lists checks against the live table schema as not planned (R-2, R-3, R-12, R-13). |
| `db/schema_sqlite.go:266` | error | ``"db: `%s` has no column `%s` to change"`` | Out of scope | It runs only on SQLite, which the database URL picks at run time, and reads the live table's definition. #10 lists checks against the live table schema as not planned (R-2, R-3, R-12, R-13). |
| `db/schema_sqlite.go:276` | error | ``"db: `%s` has no column `%s` to drop"`` | Out of scope | It runs only on SQLite, which the database URL picks at run time, and reads the live table's definition. #10 lists checks against the live table schema as not planned (R-2, R-3, R-12, R-13). |
| `db/schema_sqlite.go:302` | error | ``"db: `%s` has no %s named `%s`"`` | Out of scope | It runs only on SQLite, which the database URL picks at run time, and reads the live table's definition. #10 lists checks against the live table schema as not planned (R-2, R-3, R-12, R-13). |
| `db/schema_sqlite.go:317` | error | ``"db: the column `%s` of `%s` is its primary key: change the column to give the table another one"`` | Out of scope | It runs only on SQLite, which the database URL picks at run time, and reads the live table's definition. #10 lists checks against the live table schema as not planned (R-2, R-3, R-12, R-13). |
| `db/schema_sqlite.go:414` | error | ``"db: the change leaves rows in `%s` that refer to rows missing from `%s`"`` | Out of scope | It runs only on SQLite and depends on the rows in the tables. #10 lists data-dependent failures as not planned (R-4, R-11, R-16, R-17). |
| `db/search.go:80` | error | `"db: a full-text search needs at least one column"` | Missed | #10 |
| `db/search.go:123` | error | `"db: full-text search runs on PostgreSQL, MySQL, and MariaDB, not SQLite"` | Missed | MR28 |
| `db/search.go:143` | error | `"db: %q isn't a text search configuration's name: use letters, digits, and _"` | Missed | #10 |
| `db/search.go:156` | error | `"db: the %s search mode runs on %s, not %s"` | Missed | MR28 |
| `db/serial.go:79` | error | `"db: a nested transaction on this transaction is still open, and a query would run inside it: run queries inside db.Transaction with the ctx its function receives, and give goroutines of your own db.Concurrent(ctx)"` | Missed | MR193 |
| `db/serial.go:84` | error | `"db: a cursor holds the transaction's connection until its loop ends: read the rows with Select or Get first when the loop needs to run queries"` | Reported | dbquery: Q37 |
| `db/tx.go:85` | panic | `"%v"` | Internal | It re-raises whatever the callback of `complete` panicked with, after the rollback. The words are those of the panic it forwards: the user's own, or another site's, which has its own row. |
| `db/tx.go:288` | error | `"db: the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db.Outside(ctx), or run it after the commit with db.AfterCommit"` | Reported | backgroundctx: O7 |
| `db/tx.go:311` | error | `"db: Commit needs a transaction, but this DB is a connection pool"` | Out of scope | A pool and a transaction are the same type, `*db.DB`, so which one a receiver holds is a value at run time, most often a parameter, a field, or the ctx's connection. |
| `db/tx.go:368` | error | `"db: Rollback needs a transaction, but this DB is a connection pool"` | Out of scope | A pool and a transaction are the same type, `*db.DB`, so which one a receiver holds is a value at run time, most often a parameter, a field, or the ctx's connection. |
| `db/tx.go:553` | error | `"db: the transaction committed, but work that waited for the commit failed: %v"` | Out of scope | `AfterCommitError` wraps the error of work that waited for a commit, which that work returns when it runs. |
| `db/tx.go:778` | error | `"db: AfterCommit can't run because the transaction's commit outcome is unknown"` | Out of scope | It depends on whether the connection dropped before the database replied to COMMIT, which happens at run time. |
| `db/tx.go:780` | error | `"db: AfterCommit needs a transaction that hasn't rolled back"` | Out of scope | It depends on whether the ctx's transaction has already rolled back when AfterCommit runs, which is state at run time. #10 lists goroutines and transactions as not planned (R-5, R-6). |
| `db/tx.go:785` | error | `"db: AfterCommit needs a transaction that hasn't rolled back"` | Internal | Unreachable: `hold`'s switch returns for each of the three `frameState` constants (`db/tx.go:714-716`), so no user sees it. `db/tx.go:780` gives the same words. |
| `db/values.go:171` | error | `"db: a crypt.Encrypted column needs an encrypter, but this connection has none; the application's connections have its encrypter when APP_KEY holds a valid key, and a connection you open yourself takes one from WithEncrypter"` | Missed | MR29 |
| `db/values.go:216` | error | `"db: the column is NULL, which a %s can't hold: declare the field as a *%[1]s"` | Out of scope | A NULL in the column is row data. #10 lists NULLs as not planned (R-4, R-11, R-16, R-17). |
| `db/values.go:243` | error | `"db: a %s reads text, but the column holds a %T"` | Out of scope | The Go type the driver reads depends on the driver and the column's type in the database. |
| `db/values.go:258` | error | `"db: an encrypted column holds text, but this one holds a %T"` | Out of scope | The Go type the driver reads depends on the driver and the column's type in the database. |
| `db/values.go:277` | error | `"db: a time column holds a time or text, but this one holds a %T"` | Out of scope | It runs only on SQLite, chosen by the URL at run time, and the Go type depends on the driver and the column. |
| `db/values.go:287` | error | `"db: the column is NULL, which a time.Time can't hold: declare the field as a *time.Time"` | Out of scope | A NULL in the column is row data. #10 lists NULLs as not planned (R-4, R-11, R-16, R-17). |
| `db/values.go:349` | error | `"db: %q isn't a time that SQLite writes"` | Out of scope | The text stored in the column is row data, read on SQLite only. |
| `db/vector.go:40` | error | `"db: embedding text in a query needs an embedder, but this connection has none; connections opened by laravel.New use the AI SDK automatically, and a standalone connection takes one from WithEmbedder"` | Missed | MR101 |
| `db/vector.go:82` | error | `"db: %q isn't a vector: %w"` | Out of scope | It reads a value of a row that the database returns. |
| `db/vector.go:87` | error | `"db: a vector of %d bytes isn't a whole number of floats"` | Out of scope | It reads a value of a row that the database returns. |
| `db/vector.go:95` | error | `"db: a %T can't be read as a vector"` | Out of scope | It depends on the Go type that the driver gives the column's value at run time. |
| `db/vector.go:160` | error | `"db: %s expects a string, db.Vector, or []float32, got %T"` | Reported | dbquery: Q15, Q16 |
| `db/vector.go:239` | error | `"db: embedder returned %d vectors for %d texts"` | Out of scope | It depends on what the connection's embedder, such as an AI provider, returns when the query runs. |
| `db/vector.go:249` | error | `"db: vectors run on PostgreSQL with pgvector and on MariaDB 11.7 or later, not %s"` | Missed | MR28 |
| `db/write.go:138` | error | `"db: an upsert needs at least one unique column"` | Reported | dbquery: Q54 |
| `db/write.go:225` | error | `"db: db.Excluded(%q) names an upsert's incoming column, so it's only for Query.UpsertSet"` | Missed | #10 |
| `db/write.go:279` | error | `"db: an insert needs at least one column"` | Missed | #10 |
| `db/write.go:300` | error | `"db: every inserted row needs the same columns, but row %d has %d and row 0 has %d"` | Missed | #10 |
| `db/write.go:309` | error | `"db: every inserted row needs the same columns, but row %d has no %s"` | Missed | #10 |
| `db/write.go:411` | error | `"db: UpdateFrom needs a condition that pairs the rows: add one in the function"` | Missed | MR26 |
| `db/write.go:439` | error | `"db: UpdateFrom reads a table's name, a *db.Query, or a db.Raw expression, but it was given %T"` | Missed | MR26 |
| `db/write.go:639` | error | `"db: an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn(\"id\", subquery)"` | Reported | dbquery: Q18, Q22 |
| `db/write.go:670` | error | `"db: the query reads the subquery %s, so it can't insert, update, or delete rows"` | Reported | dbquery: Q19, Q22 |
| `db/write.go:689` | error | `"db: UpdateOrInsert needs at least one lookup attribute or Where condition: use Insert to insert without a lookup"` | Missed | MR36 |
| `db/write.go:737` | error | `"db: InsertReturning needs at least one row"` | Missed | #10 |
| `db/write.go:769` | error | `"db: UpdateReturning needs at least one column to update"` | Missed | #10 |
| `db/write.go:870` | error | `"db: %s has no returning clause for %s statements: run the %[2]s, then read the rows"` | Missed | MR28 |
| `event/event.go:237` | error | `"event: a listener of %T panicked: %v"` | Out of scope | It reports a panic in one of the application's own listeners when it runs. |
| `event/event.go:256` | panic | `"event: Dispatch needs an event, such as OrderPlaced{OrderID: 42}, but got nil"` | Missed | #4 |
| `feature/check.go:71` | error | `"feature: deciding %s for %s: %w"` | Out of scope | It wraps the error that the feature's own function returns when it decides a scope. |
| `feature/check.go:73` | error | `"%v"` | Internal | It gives `encode` the feature's name, for the words of `feature/check.go:227` and `:230`, which have rows of their own. |
| `feature/check.go:103` | error | `"%v"` | Internal | It gives `encode` the feature's name, for the words of `feature/check.go:227` and `:230`, which have rows of their own. |
| `feature/check.go:131` | error | `"feature: %s can't change for a guest, since it doesn't run for guests: call ForGuests where it's defined"` | Missed | #11 |
| `feature/check.go:194` | error | `"The value doesn't fit the %s feature: %v"` | Missed | MR92 |
| `feature/check.go:215` | error | `"feature: encoding the value of %s: %w"` | Missed | #11, #15 |
| `feature/check.go:218` | error | `"feature: the value of %v encodes as false, which the store keeps as inactive"` | Missed | #11 |
| `feature/features.go:50` | error | `"feature: a feature needs a name"` | Missed | #11 |
| `feature/features.go:52` | error | `"feature: two features are named %s: give one of them another name"` | Missed | #11 |
| `feature/features.go:97` | error | `"feature: %s is checked for %s, not <nil>"` | Missed | MR92 |
| `feature/features.go:113` | error | `"feature: %s is checked for %s, not %s"` | Missed | MR92 |
| `feature/features.go:144` | panic | `"feature: %s isn't one of the application's features: add it to laravel.Options.Features, or to Registrar.Features in the package that defines it"` | Missed | #11 |
| `feature/features.go:347` | error | `"feature: %s can't activate with the zero value, which is inactive: call Deactivate"` | Missed | #11 |
| `feature/features.go:461` | error | `"feature: %s is checked for %s, not %s"` | Missed | MR92 |
| `feature/features.go:515` | error | `"%v"` | Internal | It gives `encode` the feature's name, for the words of `feature/check.go:227` and `:230`, which have rows of their own. |
| `feature/store.go:209` | error | `"feature: can't store the value of %s for %s: another process keeps deleting it"` | Out of scope | It reports a row that other processes keep deleting, which depends on the database. |
| `hash/argon.go:64` | error | `"hash: generate salt: %w"` | Internal | Unreachable: `crypto/rand.Read` returns no error, and ends the program instead, so no user sees it. |
| `hash/argon.go:188` | error | `"hash: argon threads must be between %d and %d, not %d"` | Missed | #198, MR23 |
| `hash/argon.go:191` | error | `"hash: argon time must be between %d and %d, not %d"` | Missed | #198, MR23 |
| `hash/argon.go:194` | error | `"hash: argon memory must be between %d and %d KiB, not %d"` | Missed | #198, MR23 |
| `hash/argon.go:197` | error | `"hash: argon memory (%d KiB) must be at least 8 times threads (%d)"` | Missed | #198, MR23 |
| `hash/hash.go:64` | error | ``"hash: the driver `%s` isn't supported; supported drivers are bcrypt, argon, and argon2id"`` | Missed | MR23 |
| `hash/hash.go:88` | error | `"The password may not be longer than 72 bytes."` | Missed | MR23 |
| `hash/hash.go:127` | error | `"The :attribute field must not be greater than :max bytes."` | Out of scope | `hash.Password`'s message for a password that is too long reports input that a rule rejects, the result validation exists to give, not a mistake in the program. |
| `hash/hash.go:214` | error | ``"hash: the driver `%s` isn't supported; supported drivers are bcrypt, argon, and argon2id"`` | Missed | MR23 |
| `hash/hash.go:219` | error | `"hash: %w"` | Missed | MR23 |
| `hash/hash.go:246` | error | `"hash: %w"` | Missed | MR23 |
| `hash/hash.go:250` | error | `"hash: %w"` | Missed | MR23 |
| `hash/hash.go:259` | error | ``"hash: the driver `%s` isn't supported; supported drivers are bcrypt, argon, and argon2id"`` | Missed | #198, MR23 |
| `head/head.go:335` | panic | `"head.%v needs the context of a request that Laravel handles: pass r, or the ctx that a handler or middleware passes on"` | Missed | MR44 |
| `head/render.go:109` | error | `"head: the title template %q must hold %%s once"` | Reported | inertiapage: W17 |
| `head/render.go:414` | error | `"head: a %T schema has an empty @type"` | Reported | inertiapage: W34 |
| `head/render.go:419` | error | `"head: the %s schema can't encode as JSON: %w"` | Missed | #15 |
| `head/render.go:423` | error | `"head: the %s schema doesn't encode as a JSON object"` | Missed | MR44 |
| `head/render.go:431` | error | `"head: the %s schema has %s at %s: leave the field out instead"` | Missed | #8 |
| `httpclient/body.go:111` | error | `"httpclient: the body file can't be read: %w"` | Out of scope | `BodyFile` returns it when the file can't be read, which depends on the machine's files. |
| `httpclient/body.go:137` | error | `"httpclient: files can't be attached to a JSON or raw body: give the other fields to Form instead"` | Missed | #3 |
| `httpclient/body.go:142` | error | `"httpclient: the file name of the %s attachment can't hold a line break or another control character"` | Missed | MR45 |
| `httpclient/body.go:199` | error | `"httpclient: the %s attachment can't be read: %w"` | Out of scope | It wraps the error of opening an attached file, which depends on the machine's files. |
| `httpclient/client.go:123` | error | `"httpclient: no fake answers the request"` | Missed | MR45 |
| `httpclient/client.go:210` | error | `"httpclient: %q isn't a valid header name"` | Missed | #3 |
| `httpclient/client.go:213` | error | `"httpclient: the %s header's value isn't valid"` | Missed | MR45 |
| `httpclient/client.go:292` | error | `"httpclient: give the URL parameters as names and values in pairs"` | Missed | #3 |
| `httpclient/client.go:311` | error | `"httpclient: the JSON body can't be encoded: %w"` | Missed | #15 |
| `httpclient/response.go:106` | error | `"httpclient: the request to %s failed: %s"` | Missed | MR45 |
| `httpclient/response.go:129` | error | `"httpclient: the request to %s returned %d %s"` | Out of scope | `StatusError` reports a status outside 2xx, which the other server answers. A test's fake that answers one does so on purpose, which isn't a mistake. |
| `httpclient/response.go:131` | error | `": %v"` | Out of scope | `StatusError` adds the start of the body that came with the status. |
| `httpclient/response.go:175` | error | `"httpclient: the response from %s (%d) can't be decoded as %s (%s): %v"` | Missed | MR45 |
| `httpclient/send.go:27` | error | `"timed out"` | Internal | `errTimedOut`, the cause of an attempt's context, which reaches no user: `connectionError` (`send.go:266`) and `idleBody.Read` (`:349`) give `context.DeadlineExceeded` in its place. |
| `httpclient/send.go:197` | error | `"httpclient: the request to %s can't be made: %w"` | Missed | MR45 |
| `httpclient/tracing.go:104` | error | `"HTTP %v"` | Out of scope | It describes a request's trace span by the status that the other server answered. No call returns it. |
| `httpclient/url.go:33` | error | `"httpclient: the URL %s isn't valid: %w"` | Missed | MR45 |
| `httpclient/url.go:35` | error | `"httpclient: the URL %s isn't absolute, and the client has no base URL"` | Missed | #3 |
| `httpclient/url.go:37` | error | `"httpclient: the URL %s must start with http:// or https://"` | Missed | #3 |
| `httpclient/url.go:39` | error | `"httpclient: the URL %s has no host"` | Missed | MR45 |
| `httpclient/url.go:70` | error | `"httpclient: the URL has a {%s} placeholder without a value: give it one with URLParameters"` | Missed | #3 |
| `httpclient/url.go:79` | error | `"httpclient: the URL parameter %s can't be %q"` | Missed | MR45 |
| `inertia/inertia.go:104` | error | `"inertia.%s: %s %s has no Inertia: add inertia.Middleware to its route's middleware"` | Missed | MR93 |
| `inertia/inertia.go:115` | panic | `"%v"` | Missed | MR93 |
| `inertia/inertia.go:268` | error | `"inertia: the %s prop %q would replace the page's head, which Laravel sends as the prop %q: rename it"` | Reported | inertiapage: W16 |
| `inertia/page.go:102` | panic | `"inertia: RenderPage needs a struct Page, not %T"` | Reported | inertiapage: W34 |
| `inertia/page.go:156` | error | `"inertia: encoding the props of %s: %w"` | Missed | MR93, MR272 |
| `inertia/page.go:160` | error | `"inertia: encoding the flash data of %s: %w"` | Out of scope | It encodes the flash data that the session kept, which `inertia.Flash` encoded before (`page.go:343`), so it fails only for data that the session's store changed. |
| `inertia/page.go:168` | error | `"inertia: encoding the props of %s: %w"` | Missed | MR93, MR272 |
| `inertia/page.go:338` | panic | `"inertia.Flash: the %T flashed as %q can't encode as JSON: %v"` | Missed | #15 |
| `inertia/page.go:363` | panic | `"inertia.Share: the shared prop %q would replace the page's head, which Laravel sends as the prop %q: rename it"` | Reported | inertiapage: W16 |
| `inertia/page.go:440` | error | `"inertia: server-side rendering at %s failed, so the page renders in the browser: %w"` | Out of scope | It reports a request to the server-side rendering server that failed, which depends on that server. |
| `inertia/page.go:473` | error | `"the server answered %s"` | Out of scope | It reports the status that the server-side rendering server answered with. |
| `inertia/props.go:179` | error | `"Live needs at least one event"` | Missed | #8 |
| `inertia/props.go:184` | error | `"%s broadcasts on no channels, so the prop can't listen for it: return its channels from BroadcastOn, or name one with LiveOn"` | Missed | MR93 |
| `inertia/props.go:204` | error | `"LiveOn needs at least one event"` | Missed | #8 |
| `inertia/resolve.go:223` | error | `"inertia: the scroll prop %s is a %T, which isn't a page of items: pass a paginator, such as a query's CursorPaginate returns"` | Missed | #8 |
| `inertia/resolve.go:381` | error | `"inertia: the live prop %s: %w"` | Missed | #4, #8, MR93 |
| `inertia/resolve.go:383` | error | `"inertia: the prop %s has a Throttle but isn't live: give it Live or LiveOn"` | Missed | #8 |
| `inertia/resolve.go:386` | error | `"inertia: the prop %s is live, and live props can't merge"` | Missed | #8 |
| `internal/authguard/pages.go:35` | error | `"auth: the route named %s is %s, so %s can't fill its {%s} parameter: give it a path such as %s"` | Reported | routetable: R44 |
| `internal/aws/chain.go:20` | error | `"aws: no credentials found"` | Out of scope | `ErrNoCredentials`, which `chain.go:145` wraps when neither the process environment, the machine's files, nor its metadata services hold AWS credentials. |
| `internal/aws/chain.go:101` | error | `"aws: %v"` | Out of scope | `notLoaded` says why one place holds no credentials, which the process environment and the machine decide. `required` (`chain.go:112`) gives its words to the caller. |
| `internal/aws/chain.go:112` | error | `"%v"` | Out of scope | It gives the words of `notLoaded` (`chain.go:101`) for a provider that the machine's AWS config asks for by name. |
| `internal/aws/chain.go:147` | error | `"%w: %s"` | Out of scope | It lists the places that hold no AWS credentials, which the process environment and the machine decide. |
| `internal/aws/chain.go:160` | error | `"aws: set both AWS_ACCESS_KEY_ID and AWS_SECRET_ACCESS_KEY, or neither"` | Out of scope | It depends on the AWS environment variables, which the default credential chain reads from the process environment, not from the application's `Env`. |
| `internal/aws/chain.go:172` | error | `"aws: set both AWS_WEB_IDENTITY_TOKEN_FILE and AWS_ROLE_ARN, or neither"` | Out of scope | It depends on the AWS environment variables, which the default credential chain reads from the process environment, not from the application's `Env`. |
| `internal/aws/chain.go:197` | error | `"aws: reading AWS_CONTAINER_AUTHORIZATION_TOKEN_FILE: %w"` | Out of scope | It depends on the AWS environment variables, which the default credential chain reads from the process environment, not from the application's `Env`. |
| `internal/aws/chain.go:211` | error | `"aws: the container credentials endpoint: %w"` | Out of scope | It depends on what the container's or the EC2 instance's metadata service answers. |
| `internal/aws/chain.go:223` | error | `"aws: AWS_CONTAINER_CREDENTIALS_FULL_URI is %q, which isn't a URL"` | Out of scope | It depends on the AWS environment variables, which the default credential chain reads from the process environment, not from the application's `Env`. |
| `internal/aws/chain.go:232` | error | `"aws: AWS_CONTAINER_CREDENTIALS_FULL_URI is %q, but over HTTP it must be on this machine or an ECS or EKS address"` | Out of scope | It depends on the AWS environment variables, which the default credential chain reads from the process environment, not from the application's `Env`. |
| `internal/aws/chain.go:257` | error | `"aws: the EC2 instance metadata service: %w"` | Out of scope | It depends on what the container's or the EC2 instance's metadata service answers. |
| `internal/aws/chain.go:310` | error | `"aws: the metadata service answered %s: %s"` | Out of scope | It depends on what the container's or the EC2 instance's metadata service answers. |
| `internal/aws/chain.go:313` | error | `"aws: the metadata service answered without keys"` | Out of scope | It depends on what the container's or the EC2 instance's metadata service answers. |
| `internal/aws/chain.go:319` | error | `"aws: the metadata service's expiration %q: %w"` | Out of scope | It depends on what the container's or the EC2 instance's metadata service answers. |
| `internal/aws/chain.go:334` | error | `"answered %d: %s"` | Out of scope | It reports an answer other than 200 from AWS or from a metadata service, at run time. |
| `internal/aws/profile.go:86` | error | `"aws: reading %s: %w"` | Out of scope | It depends on the machine's shared AWS config and credentials files, which the default credential chain reads. |
| `internal/aws/profile.go:127` | error | `"aws: AWS_PROFILE is set to %s, which isn't a profile in %s or %s"` | Out of scope | It depends on AWS_PROFILE in the process environment and on the machine's shared AWS files. |
| `internal/aws/profile.go:142` | error | `"aws: the profiles %s name each other as their source_profile"` | Out of scope | It depends on the machine's shared AWS config and credentials files, which the default credential chain reads. |
| `internal/aws/profile.go:148` | error | `"aws: the %s profile names %s as its source_profile, but there's no such profile"` | Out of scope | It depends on the machine's shared AWS config and credentials files, which the default credential chain reads. |
| `internal/aws/profile.go:158` | error | `"aws: the %s profile has an aws_access_key_id but no aws_secret_access_key"` | Out of scope | It depends on the machine's shared AWS config and credentials files, which the default credential chain reads. |
| `internal/aws/profile.go:174` | error | `"aws: the %s profile has no credentials"` | Out of scope | It depends on the machine's shared AWS config and credentials files, which the default credential chain reads. |
| `internal/aws/profile.go:198` | error | `"aws: the %s profile's credential_source is %s: use Environment, Ec2InstanceMetadata, or EcsContainer"` | Out of scope | It depends on the machine's shared AWS config and credentials files, which the default credential chain reads. |
| `internal/aws/profile.go:202` | error | `"aws: the %s profile has a role_arn but no source_profile, credential_source, or web_identity_token_file"` | Out of scope | It depends on the machine's shared AWS config and credentials files, which the default credential chain reads. |
| `internal/aws/profile.go:205` | error | `"aws: the %s profile needs an MFA code, which a server can't enter"` | Out of scope | It depends on the machine's shared AWS config and credentials files, which the default credential chain reads. |
| `internal/aws/profile.go:211` | error | `"aws: the %s profile's duration_seconds is %q, which isn't a number"` | Out of scope | It depends on the machine's shared AWS config and credentials files, which the default credential chain reads. |
| `internal/aws/profile.go:226` | error | `"aws: the %s profile's sso_session is %s, but there's no [sso-session %s] section"` | Out of scope | It depends on the machine's shared AWS config and credentials files, which the default credential chain reads. |
| `internal/aws/profile.go:232` | error | `"aws: the %s profile's SSO login needs sso_region, sso_account_id, and sso_role_name"` | Out of scope | It depends on the machine's shared AWS config and credentials files, which the default credential chain reads. |
| `internal/aws/profile.go:255` | error | `"aws: the %s profile's SSO role %s: %w"` | Out of scope | It depends on what AWS answers for the role of the profile's SSO login. |
| `internal/aws/profile.go:271` | error | `"aws: the %s profile has no SSO login: run aws sso login --profile %s"` | Out of scope | It depends on the login that `aws sso login` cached on the machine, and on what AWS answers when the chain refreshes it. |
| `internal/aws/profile.go:282` | error | `"aws: reading the %s profile's SSO login: %w"` | Out of scope | It depends on the login that `aws sso login` cached on the machine, and on what AWS answers when the chain refreshes it. |
| `internal/aws/profile.go:295` | error | `"aws: the %s profile's SSO login has expired, and %w: run aws sso login --profile %s"` | Out of scope | It depends on the login that `aws sso login` cached on the machine, and on what AWS answers when the chain refreshes it. |
| `internal/aws/profile.go:325` | error | `"its cache has no refresh token"` | Out of scope | It depends on the login that `aws sso login` cached on the machine, and on what AWS answers when the chain refreshes it. |
| `internal/aws/profile.go:328` | error | `"its client registration has expired"` | Out of scope | It depends on the login that `aws sso login` cached on the machine, and on what AWS answers when the chain refreshes it. |
| `internal/aws/profile.go:343` | error | `"refreshing it %w"` | Out of scope | It depends on the login that `aws sso login` cached on the machine, and on what AWS answers when the chain refreshes it. |
| `internal/aws/profile.go:346` | error | `"refreshing it answered no access token"` | Out of scope | It depends on the login that `aws sso login` cached on the machine, and on what AWS answers when the chain refreshes it. |
| `internal/aws/profile.go:374` | error | `"aws: the %s profile's credential_process failed: %w: %s"` | Out of scope | It depends on what the profile's `credential_process`, a program that the machine's AWS config names, does when it runs. |
| `internal/aws/profile.go:377` | error | `"aws: the %s profile's credential_process: %w"` | Out of scope | It depends on what the profile's `credential_process`, a program that the machine's AWS config names, does when it runs. |
| `internal/aws/profile.go:388` | error | `"aws: the %s profile's credential_process didn't print version 1 credentials as JSON"` | Out of scope | It depends on what the profile's `credential_process`, a program that the machine's AWS config names, does when it runs. |
| `internal/aws/profile.go:393` | error | `"aws: the %s profile's credential_process printed the expiration %q: %w"` | Out of scope | It depends on what the profile's `credential_process`, a program that the machine's AWS config names, does when it runs. |
| `internal/aws/sts.go:60` | error | `"aws: reading the web identity token: %w"` | Out of scope | It wraps the error of reading the web identity token's file, which the environment or the machine's AWS config names. |
| `internal/aws/sts.go:87` | error | `"aws: the credentials to call %s with: %w"` | Out of scope | It wraps the error of the credentials that the role's source gives, which the environment and the machine decide. |
| `internal/aws/sts.go:100` | error | `"aws: STS %s for %s answered %s: %s"` | Out of scope | It depends on what AWS's token service answers, for a role that the environment or the machine's AWS config names. |
| `internal/aws/sts.go:104` | error | `"aws: STS %s for %s: %w"` | Out of scope | It depends on what AWS's token service answers, for a role that the environment or the machine's AWS config names. |
| `internal/aws/sts.go:118` | error | `"aws: reading STS's answer to %s: %w"` | Out of scope | It depends on what AWS's token service answers, for a role that the environment or the machine's AWS config names. |
| `internal/aws/sts.go:122` | error | `"aws: STS answered %s without credentials"` | Out of scope | It depends on what AWS's token service answers, for a role that the environment or the machine's AWS config names. |
| `internal/dot/struct.go:220` | panic | `"validation: %s can only be used as a direct struct field"` | Reported | validationform: K4 |
| `internal/fake/fake.go:110` | panic | `"%v needs a test client, such as the one tests.New returns: pass the client, not t.Context() or context.Background()"` | Missed | MR41 |
| `internal/queryarg/queryarg.go:34` | panic | `"%s accepts at most one column, got %d; chain calls to break ties"` | Reported | modelcolumn: E24 |
| `internal/routepattern/routepattern.go:41` | error | `"a path can't have an empty segment"` | Reported | routetable: R1, R4 |
| `internal/routepattern/routepattern.go:47` | error | `"%q mixes text and a parameter: a parameter fills a whole segment, as in /users/{user}"` | Reported | routetable: R1, R4 |
| `internal/routepattern/routepattern.go:58` | error | `"%q isn't a parameter: write {name}, {name?}, {name...}, or {name:field}, where name and field have letters, digits, and underscores"` | Reported | routetable: R1, R4 |
| `internal/scope/finish.go:78` | panic | `"%v: callback must not be nil"` | Missed | MR39 |
| `internal/scope/finish.go:85` | panic | `"%s needs a unit of work owned by Laravel (a request, command, job, scheduled task, tick, background task, or client.Context() in a test); contexts from app.Context() have no finish lifecycle"` | Out of scope | Whether a ctx that carries the application belongs to a unit of work depends on the call that made it, such as `App.Context`, whose result is a value at run time. A ctx without the application panics at `internal/scope/scope.go:54` first. |
| `internal/scope/finish.go:92` | panic | `"%s cannot register a callback after its unit of work has already finished; wait for spawned goroutines before returning or start independent work with laravel.Background"` | Out of scope | It depends on whether the unit of work has finished when `laravel.OnFinish` or `laravel.OnFinishFor` runs, as in a goroutine that outlives it, which is state at run time. |
| `internal/scope/finish.go:166` | error | `"panic: %v"` | Out of scope | It logs a panic in the application's own finish callback when it runs. |
| `internal/scope/once.go:71` | panic | `"%s: the function calls itself with the same key while it computes the value, directly or through another value it needs, so it would wait for itself forever; compute the inner value with another function or key"` | Missed | #11 |
| `internal/scope/scope.go:54` | panic | `"%v needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client.Context() in a test, not context.Background() or t.Context()"` | Reported | appcontext: X1, X6, X8 |
| `internal/translations/files.go:31` | error | `"the translations can't be read: %w"` | Out of scope | It wraps the error of reading the directory of an `fs.FS` at startup. |
| `internal/translations/files.go:42` | error | `"the translations can't be read: %w"` | Out of scope | It wraps the error of reading a file of an `fs.FS` at startup. |
| `internal/translations/files.go:46` | error | `"the translations in %s aren't valid: %w"` | Missed | MR100 |
| `internal/translations/files.go:51` | error | `"the translations have no JSON files, such as es.json, at the root of their fs.FS: embed them from their own directory, or pass it with fs.Sub(files, \"lang\")"` | Missed | MR100 |
| `internal/translations/files.go:75` | error | `"the translation of %q %w"` | Missed | MR100 |
| `internal/translations/files.go:104` | error | `"must be a string or an object of plural forms"` | Missed | MR100 |
| `internal/translations/files.go:112` | error | `"has plural forms but no form named other, which the rest fall back to"` | Missed | MR100 |
| `internal/translations/files.go:118` | error | `"has the unknown plural form %q: use zero, one, two, few, many, other, or a number such as =0"` | Missed | MR100 |
| `internal/translations/files.go:122` | error | `"has a plural form %q that isn't a string"` | Missed | MR100 |
| `internal/translations/replace.go:16` | error | `"give the placeholders as names and values in pairs, such as \"name\", user.Name"` | Missed | MR94, MR99 |
| `internal/translations/replace.go:20` | error | `"give the placeholders as names and values in pairs, such as \"name\", user.Name: %v is a %T, not a name"` | Missed | MR94, MR99 |
| `internal/translations/replace.go:98` | error | `"the count must be a number, not %T"` | Missed | MR94 |
| `internal/values/codec.go:68` | error | `"context values are a JSON %s, not an object"` | Out of scope | `decodeObject` reads the context values that a job or a workflow run stored, read back from the queue or the store at run time. Only `queue`, whose `payload.go:123` wraps it, and `workflow` call `values.Restore`, which reaches it. |
| `internal/values/values.go:191` | error | `` "the hidden context value `%s` can't be encoded as JSON: %w" `` | Missed | #15 |
| `lang/lang.go:70` | panic | `"lang.Get: %v"` | Missed | MR99 |
| `lang/lang.go:103` | panic | `"lang.Choice: %v"` | Missed | MR99 |
| `mail/attachment.go:184` | error | `"the disk %s isn't open: send the email with a mailer that has disks"` | Missed | MR54 |
| `mail/attachment.go:195` | error | `"mail: couldn't read the attachment %s: %w"` | Missed | MR54 |
| `mail/attachment.go:228` | error | `"%s answered %s"` | Out of scope | It depends on the answer of the server that `AttachURL` names. |
| `mail/attachment.go:251` | error | `"mail: the attachment %s is on the disk %s, but the mailer has no disks"` | Missed | MR54 |
| `mail/attachment.go:255` | error | `"mail: the attachment %s is on the disk %s: %w"` | Missed | MR54 |
| `mail/attachment.go:276` | error | `"mail: the attachment %s reads from an fs.FS, which can't be encoded: attach it with AttachDisk, AttachFile, or AttachData"` | Missed | #15 |
| `mail/attachment.go:304` | error | `"mail: the attachment %s has the content type %q, which isn't valid: %w"` | Missed | #4 |
| `mail/attachment.go:314` | error | `"mail: the attachment %s must use HTTPS and can't include credentials in its URL"` | Missed | #4 |
| `mail/attachment.go:322` | error | `"mail: the attachment %s takes the email's attachments over %d MiB"` | Missed | MR54 |
| `mail/email.go:87` | error | `"mail: couldn't read the transport option %s: %w"` | Missed | MR54 |
| `mail/email.go:144` | error | `"mail: couldn't encode the transport option %s: %w"` | Missed | #15 |
| `mail/email.go:201` | error | `"mail: the email has no recipients: add them with To, or in the message"` | Missed | #4 |
| `mail/mail.go:178` | error | `"mail: the failover mailer names %q, which isn't a mailer: use one of %s"` | Missed | MR29 |
| `mail/mail.go:186` | error | `"laravel: MAIL_MAILER is set to %q, which isn't a mailer: use one of %s"` | Missed | MR29 |
| `mail/mail.go:306` | panic | `"mail: there's no mailer named %q: use one of %s"` | Missed | MR54 |
| `mail/mail.go:501` | error | `"mail: the mailer has no views, so it can't render the email's view: set mail.Options.Views"` | Missed | MR54 |
| `mail/mail.go:517` | error | `"mail: the email's view failed to render: %w"` | Missed | MR54 |
| `mail/mail.go:550` | error | `"mail: the %s mailer didn't send the email: %w"` | Missed | MR29 |
| `mail/message.go:68` | error | `"mail: the %s address %q isn't a valid email address"` | Missed | #4 |
| `mail/message.go:176` | error | `"mail: the header name %q must be printable ASCII without spaces or colons"` | Missed | #4 |
| `mail/message.go:179` | error | `"mail: the %s header comes from the message's own fields, so it can't be set as a header"` | Missed | #4 |
| `mail/message.go:211` | error | `"mail: %s %q can't contain line breaks or control characters"` | Missed | MR54 |
| `mail/message.go:224` | error | `"mail: %s %q must be 1 to 256 ASCII letters, digits, _, or -"` | Missed | #4 |
| `mail/queue.go:137` | error | `"mail: the email can't be queued: %w"` | Missed | #15 |
| `mail/queue.go:156` | error | `"mail: Queue needs Options.Queue, which laravel.New sets"` | Missed | MR54 |
| `mail/transport.go:69` | error | `"the %s mailer: %w"` | Missed | MR29 |
| `numeric/numeric.go:114` | error | `"numeric: %q isn't a decimal number, such as 19.99"` | Reported | numeric: SD5 |
| `numeric/numeric.go:122` | panic | `"%v"` | Reported | numeric: SD5 |
| `numeric/numeric.go:194` | panic | `"numeric: division by zero"` | Missed | #3 |
| `numeric/numeric.go:364` | error | `"numeric: the column is NULL, which a Decimal can't hold: scan it into a *numeric.Decimal"` | Out of scope | Whether the column is NULL is the value of a row. |
| `numeric/numeric.go:367` | error | `"numeric: a Decimal can't hold the column's %T"` | Out of scope | The Go type the driver gives for the column is a value at run time. |
| `pagination/cursor.go:36` | error | `"pagination: the text isn't a cursor"` | Missed | MR25 |
| `pagination/cursor.go:128` | panic | `"pagination: a cursor holds a value JSON can't encode: %v"` | Missed | MR25 |
| `rate/rate.go:78` | panic | `"rate: a limit must allow at least one attempt, but it was given %d"` | Missed | #7 |
| `rate/rate.go:81` | panic | `"rate: a limit's span must be at least a millisecond, but it was given %s"` | Missed | #7 |
| `rate/rate.go:122` | error | `"Too Many Attempts."` | Out of scope | It refuses an attempt over its limit, which depends on the attempts made before it. |
| `rate/rate.go:282` | error | `"rate: the count %s kept changing while it was counted"` | Out of scope | It depends on how often other attempts change the count at the same moment. |
| `session/session.go:231` | panic | `"session: a %T can't be stored: %v"` | Missed | #15 |
| `session/store.go:274` | error | `"session: invalid session ID"` | Missed | MR46 |
| `storage/driver.go:174` | error | `"storage: custom driver returned a nil reader for %s"` | Out of scope | It depends on what the application's own storage driver returns. |
| `storage/driver.go:306` | error | `"storage: custom driver returned a nil reader for %s"` | Out of scope | It depends on what the application's own storage driver returns. |
| `storage/driver.go:315` | error | `"storage: custom driver returned a nil reader for %s"` | Out of scope | It depends on what the application's own storage driver returns. |
| `storage/driver.go:344` | error | `"storage: can't seek %s without a known file size: %w"` | Out of scope | It depends on the size that the application's own storage driver tells. |
| `storage/driver.go:353` | error | `"storage: invalid seek whence"` | Missed | MR48 |
| `storage/driver.go:356` | error | `"storage: seek before the start of the file"` | Missed | MR48 |
| `storage/local.go:150` | error | `"is a directory: use DeleteDirectory"` | Out of scope | Whether the path is a directory depends on the disk's files at run time. |
| `storage/s3.go:89` | error | `"storage: the S3 disk has no bucket: set AWS_BUCKET"` | Missed | MR47 |
| `storage/s3.go:92` | error | `"the bucket %s can't be part of a host name: set AWS_USE_PATH_STYLE_ENDPOINT"` | Missed | MR47 |
| `storage/s3.go:135` | error | `"%q isn't an HTTP or HTTPS URL"` | Missed | MR47 |
| `storage/s3.go:148` | error | `"storage: the Laravel Cloud disk needs its bucket, endpoint, and access key: copy them from the Laravel Cloud dashboard"` | Missed | MR47 |
| `storage/s3.go:220` | error | `"storage: S3: %w"` | Out of scope | It wraps the error of finding credentials to sign the request with, which the process environment and the machine decide. |
| `storage/s3.go:225` | error | `"storage: S3: %w"` | Out of scope | It wraps the error of a request that got no response, which the network and the S3 server decide. |
| `storage/s3.go:292` | error | `"storage: S3 answered %d %s: %s"` | Out of scope | It depends on what the S3 server answers. |
| `storage/s3.go:365` | error | `"storage: S3 answered a range request for %s with %d"` | Out of scope | It depends on what the S3 server answers. |
| `storage/s3.go:382` | error | `"storage: can't seek %s without a Content-Length from S3: %w"` | Out of scope | It depends on what the S3 server answers. |
| `storage/s3.go:391` | error | `"storage: seek before the start of the file"` | Missed | MR48 |
| `storage/s3.go:465` | error | `"storage: S3 takes at most 10,000 parts of 8 MiB in one upload"` | Out of scope | Whether the stream is longer than the 80,000 MiB that S3 takes in one upload is known only once it's read. |
| `storage/s3.go:501` | error | `"storage: reading S3's answer: %w"` | Out of scope | It depends on what the S3 server answers. |
| `storage/s3.go:735` | error | `"storage: S3 signs URLs for a second to a week, not %s"` | Missed | MR48 |
| `storage/s3.go:743` | error | `"storage: S3: %w"` | Out of scope | It wraps the error of finding credentials to sign the URL with, which the process environment and the machine decide. |
| `storage/storage.go:51` | error | `"storage: file is too large to read into memory"` | Missed | MR48 |
| `storage/storage.go:55` | error | `"storage: a disk from storage.Use finds its disk in each call's context, so this method needs a disk from storage.From(ctx)"` | Missed | #3 |
| `storage/storage.go:78` | error | `"storage: %d of the files couldn't be deleted, including %s: %v"` | Out of scope | It wraps the errors of the files that the disk or the S3 server didn't delete, at run time. |
| `storage/storage.go:153` | error | `"storage: the %s disk: %w"` | Missed | #3 |
| `storage/storage.go:156` | error | `"storage: the %s and %s disks both mount %s: give one of them another mount"` | Missed | MR47 |
| `storage/storage.go:163` | error | `"storage: %w"` | Missed | #3, MR47 |
| `storage/storage.go:167` | error | `"storage: FILESYSTEM_DISK is set to %q, which isn't a disk in config.Filesystems.Disks"` | Missed | MR47 |
| `storage/storage.go:183` | error | `"a read-through cycle reaches the %s disk again"` | Missed | MR47 |
| `storage/storage.go:187` | error | `"there's no disk named %s in config.Filesystems.Disks"` | Missed | MR47 |
| `storage/storage.go:194` | error | `"the %s disk: %w"` | Missed | #3, MR47 |
| `storage/storage.go:205` | error | `"a local disk needs a root"` | Missed | #3 |
| `storage/storage.go:230` | error | `"a custom disk needs a Driver name"` | Missed | MR47 |
| `storage/storage.go:234` | error | `"there's no storage driver named %q: register it with laravel.Registrar.StorageDriver or laravel.Options.StorageDrivers"` | Missed | MR47 |
| `storage/storage.go:241` | error | `"the %s storage driver returned a nil Driver"` | Out of scope | It depends on what the application's own factory returns. |
| `storage/storage.go:247` | error | `"%T isn't a kind of disk"` | Missed | MR47 |
| `storage/storage.go:256` | error | `"the mount %q isn't a URL path below the root, such as /storage"` | Missed | #3 |
| `storage/storage.go:270` | panic | `"storage: there's no disk named %s in config.Filesystems.Disks"` | Missed | MR48 |
| `storage/storage.go:291` | error | `"storage: a built disk isn't served, so it can't have a mount"` | Missed | #3 |
| `storage/storage.go:298` | error | `"there's no disk named %s in config.Filesystems.Disks"` | Missed | MR47 |
| `storage/storage.go:301` | error | `"storage: %w"` | Missed | #3, MR47 |
| `storage/storage.go:370` | error | `"%w: %s is %d bytes, over the limit of %d"` | Missed | MR48 |
| `storage/storage.go:377` | error | `"%w: %s grew past the limit of %d bytes"` | Out of scope | The file grew while it was read, or the disk didn't tell its size, both at run time. |
| `storage/storage.go:583` | error | `"storage: the %s disk has no public URL for %s: %w"` | Missed | MR48 |
| `storage/storage.go:589` | error | `"storage: the %s disk is a private bucket, so its files have only temporary URLs: %w"` | Missed | MR48 |
| `storage/storage.go:598` | error | `"storage: the %s disk has no public URLs: %w"` | Missed | MR48 |
| `storage/storage.go:606` | error | `"storage: the %s disk has no public URLs: %w"` | Internal | Unreachable: `storeOf` gives a `*local`, an `*s3`, a `*custom`, or an `unavailable`, and `URL`'s switch returns for each, so no user sees it. |
| `storage/storage.go:658` | error | `"storage: invalid Content-Type for a temporary URL"` | Missed | MR48 |
| `storage/storage.go:681` | error | `"storage: invalid Content-Type for a temporary upload URL"` | Missed | MR48 |
| `storage/storage.go:722` | error | `"storage: the %s disk isn't a local disk, so it has no filesystem path: %w"` | Missed | MR48 |
| `storage/storage.go:741` | error | `"storage: the %s disk doesn't serve %s, so it can't have a temporary URL for it: %w"` | Missed | MR48 |
| `storage/storage.go:760` | error | `"storage: the %s disk can't have temporary upload URLs: %w"` | Missed | MR48 |
| `storage/storage.go:767` | error | `"storage: the %s disk can't have temporary URLs: %w"` | Missed | MR48 |
| `storage/storage.go:779` | error | `"storage: the %s disk can't have temporary URLs: %w"` | Internal | Unreachable: `storeOf` and `writeStore` give a `*local`, an `*s3`, a `*custom`, or an `unavailable`, and `sign`'s switch returns for each, so no user sees it. |
| `storage/storage.go:889` | error | `"%w: %s"` | Reported | storagepath: SD1 |
| `storage/transfer.go:74` | error | `"%w: a file can't be copied or moved onto itself"` | Missed | MR48 |
| `str/inflect.go:53` | panic | `"regexp: Compile(%v): %v"` | Internal | The patterns are in files of the package itself. |
| `urls/signed.go:22` | error | `"urls: invalid signature"` | Missed | MR49 |
| `urls/signed.go:25` | error | `"urls: signed URL has expired"` | Out of scope | `ErrExpired` reports a link whose signature is right, so a call made it, and whose time has passed, which the clock decides. |
| `urls/signed.go:87` | error | `"urls: %w"` | Missed | #7 |
| `urls/signed.go:91` | error | `"urls: %w"` | Missed | MR49 |
| `urls/signed.go:95` | error | `"urls: %w"` | Missed | MR49 |
| `urls/signed.go:98` | error | `"urls: %w"` | Missed | MR49 |
| `urls/signed.go:130` | error | `"%q is reserved in signed URLs, so rename the parameter"` | Missed | #7, MR49 |
| `urls/urls.go:273` | error | `"give the parameters as names and values in pairs, or as one urls.Params"` | Reported | routeurl: R13 |
| `urls/urls.go:280` | error | `"the parameter name %v isn't a string"` | Reported | routeurl: R13, R15 |
| `urls/urls.go:293` | error | `"can't match %T to a route parameter; name the parameters explicitly"` | Missed | MR49 |
| `urls/urls.go:296` | error | `"multiple models match the %q parameter; name the parameters explicitly"` | Missed | MR49 |
| `urls/urls.go:316` | error | `"urls: no route is named %q"` | Missed | #7 |
| `urls/urls.go:321` | error | `"urls: route %q: %w"` | Missed | #7, MR49, MR103 |
| `urls/urls.go:325` | error | `"urls: route %q: %w"` | Missed | #7 |
| `urls/urls.go:332` | error | `"urls: route %q: %w"` | Missed | MR16 |
| `urls/urls.go:344` | error | `"urls: route %q: %w"` | Reported | routeurl: R25 |
| `urls/urls.go:351` | error | `"urls: route %q: %w"` | Reported | routeurl: R25 |
| `urls/urls.go:378` | error | `"the %q parameter: %w"` | Missed | MR16 |
| `urls/urls.go:440` | error | `"missing the %q parameter"` | Reported | routeurl: R25 |
| `urls/urls.go:442` | error | `"%q is given, but %q before it isn't"` | Missed | #7 |
| `urls/urls.go:465` | error | `"missing the %q parameter"` | Reported | routeurl: R25 |
| `urls/urls.go:468` | error | `"the domain parameter %q must be one host label, such as acme, not %q"` | Missed | MR49 |
| `validation/for.go:55` | panic | `"validation: For requires a non-nil pointer to a struct, not %T"` | Missed | #5 |
| `validation/for.go:59` | panic | `"validation: For requires a pointer to a struct, not %T"` | Missed | #5 |
| `validation/for.go:148` | panic | `"validation: rule.Each on %s.%s requires a slice, array, or map field, not %s"` | Reported | validationrule: K10 |
| `validation/for.go:245` | panic | `"validation: field reference on %s cannot be nil"` | Missed | MR32 |
| `validation/for.go:249` | panic | `"validation: field reference on %s must be a non-nil pointer to a struct field, not %T"` | Missed | MR32 |
| `validation/for.go:268` | panic | `"validation: JSON name %q in %s.%s contains validation path syntax; use a JSON name without dots or a literal *"` | Reported | validationrule: K14 |
| `validation/for.go:369` | panic | `"validation: field pointer of type %T on %s is ambiguous (multiple zero-sized fields share the same address)"` | Missed | MR21 |
| `validation/for.go:378` | panic | `"validation: cannot reference a field through pointer field %s.%s; define rules on %s or guard with rule.When"` | Reported | validationrule: K14 |
| `validation/for.go:383` | panic | `"validation: cannot reference subfield inside scalar field %s.%s (%s); validate %s.%s directly"` | Reported | validationrule: K14 |
| `validation/for.go:387` | panic | `"validation: field pointer of type %T on %s refers to an unexported or json:\"-\" field"` | Reported | validationrule: K14 |
| `validation/for.go:390` | panic | `"validation: field pointer of type %T does not point to a field of %s (pass pointers to fields of the struct given to validation.For)"` | Reported | validationrule: K14 |
| `validation/structs.go:293` | panic | `"validation: embedded interface %s on %s defines Rules, which cannot run on a nil interface; initialize it before validating or define Rules on %s"` | Missed | MR32 |
| `validation/structs.go:368` | panic | `"validation: embedded pointer struct *%s on %s embeds interface %s on %s defining Rules, which cannot run on a nil pointer; embed by value or initialize it before validating"` | Missed | MR32 |
| `validation/structs.go:435` | panic | `"validation: %s can only be used as a direct struct field"` | Reported | validationform: K4 |
| `validation/structs.go:455` | panic | `"validation: nested struct %s implements encoding.TextUnmarshaler and defines Rules; TextUnmarshaler types bind as scalar text, so validate the enclosing field instead"` | Reported | validationform: K54 |
| `validation/structs.go:468` | panic | `"validation: struct %s has multiple fields with JSON name %q; rename one or tag it json:\"-\""` | Reported | validationform: K45 |
| `validation/structs.go:477` | panic | `"validation: JSON name %q in %s.%s contains validation path syntax; use a JSON name without dots or a literal *"` | Reported | validationform: K46 |
| `validation/structs.go:501` | panic | `"validation: unexported embedded struct %s on %s defines Rules, which Laravel cannot invoke; export %s or call it from %s's own Rules method"` | Reported | validationform: K54 |
| `validation/structs.go:504` | panic | `"validation: unexported embedded interface %s on %s defines Rules, which Laravel cannot invoke; export %s or define Rules on %s"` | Reported | validationform: K54 |
| `validation/structs.go:507` | panic | `"validation: unexported embedded type %s on %s defines Rules, which Laravel cannot invoke; define Rules on %s instead"` | Reported | validationform: K54 |
| `validation/structs.go:520` | panic | `"validation: embedded struct %s on %s is tagged json:\"-\" and defines Rules, so Laravel would ignore its rules; remove the json:\"-\" tag or define Rules on %s"` | Reported | validationform: K54 |
| `validation/structs.go:525` | panic | `"validation: embedded non-struct type %s on %s defines Rules, which Laravel cannot invoke; embed a struct or define Rules on %s"` | Reported | validationform: K54 |
| `validation/structs.go:543` | panic | `"validation: the Rules method of %s returns %s, so Laravel would ignore it: declare it as Rules() validation.Rules"` | Reported | validationform: K54 |
| `validation/structs.go:546` | panic | `"validation: the Rules method of %s has signature %s, which cannot be called here: declare it as Rules() validation.Rules or validate through web.Request when using Rules(*web.Request) (validation.Rules, error)"` | Reported | validationform: K54 |
| `validation/structs.go:571` | panic | `"validation: the Rules method of %s returns %s, so Laravel would ignore it: declare it as func (*%s) Rules() validation.Rules"` | Reported | validationform: K17 |
| `validation/structs.go:574` | panic | `"validation: the Rules method of %s has signature %s, which cannot be called here: declare it as func (*%s) Rules() validation.Rules or validate through web.Request when using Rules(*web.Request) (validation.Rules, error)"` | Reported | validationform: K17 |
| `validation/validation.go:120` | error | `"the %v rule failed"` | Out of scope | `Failure`'s words for a failed rule without a message report input that a rule rejects, the result validation exists to give, not a mistake in the program. |
| `validation/validation.go:268` | panic | `"validation: Validate requires a non-nil pointer to a struct, not nil %T"` | Missed | #5 |
| `validation/validation.go:271` | panic | `"validation: Validate requires a pointer to a struct, not %T"` | Missed | #5 |
| `validation/validation.go:302` | panic | `"validation: Input.Target must be a non-nil pointer to a struct, not %T"` | Missed | #5 |
| `validation/validation.go:734` | error | `"validation: %s: %w"` | Out of scope | It wraps an error other than a failure that a rule returns at run time, such as a database rule's query error. |
| `validation/validation.go:759` | error | `"validation: %s: %w"` | Out of scope | It wraps an error other than a failure that a rule returns at run time, such as a database rule's query error. |
| `view/auth.go:40` | error | `"view: the ability must be an auth.Ability or an auth.GuestAbility, such as a policy returns, not a %T"` | Missed | MR94 |
| `view/feature.go:17` | error | `"view: feature %q takes at most one scope, got %d"` | Missed | MR94 |
| `view/feature.go:22` | error | `"view: there is no feature named %s"` | Missed | MR94 |
| `view/feature.go:35` | error | `"view: feature %q needs a scope or a request with authentication middleware; pass a scope such as {{feature %q .User}}"` | Missed | MR94 |
| `view/format.go:26` | error | `"date takes a time, after an optional layout and location, as in {{date .CreatedAt}} or {{date \"Jan 2, 15:04\" .CreatedAt}}, but has %d arguments"` | Missed | MR94 |
| `view/format.go:37` | error | `"the layout must be a string, such as \"Jan 2, 15:04\", not %T"` | Missed | MR94 |
| `view/format.go:44` | error | `"%v isn't a location, such as UTC or America/Chicago"` | Missed | MR94 |
| `view/format.go:101` | error | `"a time.Time or date.Date is needed, not %T"` | Missed | MR94 |
| `view/format.go:128` | error | `"round takes a number, after an optional number of decimals, but has %d arguments"` | Missed | MR94 |
| `view/format.go:134` | error | `"the number of decimals must be an integer, not %T"` | Missed | MR94 |
| `view/format.go:145` | error | `"round needs a number, not %T"` | Missed | MR94 |
| `view/lists.go:34` | error | `"a list is needed, not %T"` | Missed | MR94 |
| `view/lists.go:72` | error | `"the field must be a string, not %T"` | Missed | MR94 |
| `view/lists.go:78` | error | `"a list is needed, after an optional field, but there are %d arguments"` | Missed | MR94 |
| `view/lists.go:95` | error | `"%s has no exported field %s"` | Missed | MR94 |
| `view/lists.go:100` | error | `"%s has no field %s, because its keys aren't strings"` | Missed | MR94 |
| `view/lists.go:104` | error | `"%s has no field %s"` | Missed | MR94 |
| `view/lists.go:233` | error | `"%s values can't be compared, so unique can't find duplicates"` | Missed | MR94 |
| `view/lists.go:278` | error | `"%s values can't be compared, so groupBy can't group by %s"` | Missed | MR94 |
| `view/lists.go:294` | error | `"a batch's size must be at least 1, not %d"` | Missed | MR94 |
| `view/lists.go:353` | error | `"sum adds numbers, not %s"` | Missed | MR94 |
| `view/lists.go:358` | error | `"sum can't add a float to a numeric.Decimal exactly, so make every number a Decimal"` | Missed | MR94 |
| `view/lists.go:414` | error | `"seq takes a last number, a first and a last, or a first, a step, and a last, but has %d arguments"` | Missed | MR94 |
| `view/lists.go:417` | error | `"seq's step can't be 0"` | Missed | MR94 |
| `view/lists.go:463` | error | `"%s and %s can't be compared"` | Missed | MR94 |
| `view/markup.go:39` | error | `"view: %q isn't a valid attribute name"` | Missed | MR94 |
| `view/view.go:231` | panic | `"view: the function needs the request, but the view isn't rendering for one: render it with web.View, or view.Render with the request, and leave it out of mail views"` | Missed | MR94 |
| `vite/vite.go:38` | error | ``"vite: the manifest can't be read: run `npm run build`, or `npm run dev` for the development server"`` | Out of scope | It depends on the build's manifest file, which the npm build writes. #8 lists Vite entries and assets as not planned. |
| `vite/vite.go:178` | error | `"vite: %s isn't in the manifest %s: add it to the plugin's input and build again"` | Out of scope | It depends on the build's manifest file, which the npm build writes. #8 lists Vite entries and assets as not planned. |
| `vite/vite.go:264` | error | `"vite: %s isn't in the manifest %s: add it to the plugin's assets and build again"` | Out of scope | It depends on the build's manifest file, which the npm build writes. #8 lists Vite entries and assets as not planned. |
| `vite/vite.go:296` | error | `"%w: %w"` | Out of scope | It depends on the build's manifest file, which the npm build writes. #8 lists Vite entries and assets as not planned. |
| `vite/vite.go:304` | error | `"%w: %w"` | Out of scope | It depends on the build's manifest file, which the npm build writes. #8 lists Vite entries and assets as not planned. |
| `vite/vite.go:308` | error | `"vite: %s isn't a Vite manifest: %w"` | Out of scope | It depends on the build's manifest file, which the npm build writes. #8 lists Vite entries and assets as not planned. |
| `web/bind.go:54` | panic | `"web: Bind and Validate need a non-nil pointer, not %T"` | Reported | webform: W1 |
| `web/bind.go:197` | panic | `"web: field %s on %s has unbindable non-empty interface type %s; tag it json:\"-\", unexport it, or use a concrete type"` | Reported | webform: W8 |
| `web/bind.go:199` | panic | `"web: cannot bind request input into non-empty interface type %s; use a concrete type"` | Reported | webform: W8 |
| `web/bind.go:203` | panic | `"web: field %s on %s has unbindable type %s; tag it json:\"-\", unexport it, or use a supported type"` | Reported | webform: W8 |
| `web/bind.go:205` | panic | `"web: cannot bind request input into type %s; use a supported type"` | Reported | webform: W8 |
| `web/bind.go:216` | panic | `"web: field %s on %s has unknown transform %q; use \"lowercase\" or \"uppercase\""` | Reported | webform: W8 |
| `web/bind.go:219` | panic | `"web: field %s on %s has transform %q, which only supports string fields (or pointers, Sometimes, slices, arrays, or maps of strings), not %s"` | Reported | webform: W8 |
| `web/bind.go:294` | panic | `"validation: %s can only be used as a direct struct field"` | Internal | Unreachable: `BindInto` and `structTarget` call `dot.CheckSometimes` first, which panics in the same words (`internal/dot/struct.go:220`) for each type that `decode` would meet here. |
| `web/body.go:106` | error | `"The request body is empty."` | Out of scope | It depends on the body that the client sent with the request. |
| `web/body.go:121` | error | `"The request body must be valid JSON."` | Missed | MR50 |
| `web/body.go:131` | error | `"The request body could not be read."` | Out of scope | It depends on the body that the client sent with the request. |
| `web/body.go:145` | error | `"The request body is not valid JSON."` | Out of scope | It depends on the body that the client sent with the request. |
| `web/body.go:204` | error | `"The request body is nested more than %d levels deep."` | Out of scope | It depends on the body that the client sent with the request. |
| `web/body.go:328` | error | `"The request body must be valid JSON."` | Out of scope | It depends on the body that the client sent with the request. |
| `web/body.go:386` | error | `"web: encode transformed JSON value at %q: %w"` | Out of scope | It wraps the error of encoding the value that one of the application's own input transforms returned. |
| `web/body.go:441` | error | `"The request body is not a valid form."` | Out of scope | It depends on the body that the client sent with the request. |
| `web/body.go:460` | error | `"The multipart body has no boundary."` | Out of scope | It depends on the body that the client sent with the request. |
| `web/body.go:668` | error | `"%s: %w"` | Out of scope | Whether the request passes its limits depends on what the client sent. |
| `web/body.go:668` | error | `"The POST data is too large."` | Out of scope | Whether the request passes its limits depends on what the client sent. |
| `web/connbody.go:124` | error | `"The request body took too long to arrive."` | Out of scope | It depends on how fast the client sends the request's body. |
| `web/error.go:32` | error | `"web: the server shut down while the request was in progress"` | Out of scope | `ErrShutdown` is the cause of a context that the server's shutdown ends while a request runs. |
| `web/error.go:94` | error | `"web: Fail needs an error, but it was given nil"` | Reported | webresponse: W23 |
| `web/error.go:132` | error | `"%v"` | Out of scope | `Abortf` hands `Errorf` the words that the application shows its visitor, not a mistake in the program. |
| `web/error.go:147` | error | `"%v"` | Out of scope | `Errorf` formats the words that the application shows its visitor, not a mistake in the program. |
| `web/error.go:157` | error | `"%v: %v"` | Out of scope | `Error` gives the status text, and the error that the application wrapped at run time. |
| `web/error.go:255` | error | `"panic: %v"` | Out of scope | `PanicError` reports a panic in a handler, or in a function given to package `task`, when it runs. |
| `web/error.go:268` | panic | `"%v"` | Internal | It panics again with `http.ErrAbortHandler`, which net/http's server recovers without logging it. |
| `web/precognition.go:39` | error | `"precognitive validation passed"` | Out of scope | Whether the request is a live validation that passes depends on what the client sent. `Fail` answers it with a 204. |
| `web/proxy.go:38` | error | `"web: %q isn't an IP address or network, such as 10.0.0.0/8"` | Reported | middlewarestack: M45 |
| `web/proxy.go:62` | error | `"web: %q isn't a forwarded header: use %s"` | Reported | middlewarestack: M45 |
| `web/request.go:593` | panic | `"web: %s %s has no session: add the StartSession middleware to its route"` | Missed | MR51 |
| `web/request.go:610` | panic | `"web: %s %s has no authentication for %s: append auth.Session[%[3]s]{} to the web middleware group, after StartSession, or protect the route with auth.Via"` | Missed | #6, MR260 |
| `web/request.go:615` | panic | `"web: %s %s logs in %s, not %s"` | Missed | #6, MR260 |
| `web/request.go:722` | error | `"web: the %s cookie is %d bytes, and browsers ignore cookies over %d bytes, so they won't keep it: store less in it, or, for the session cookie, choose another session driver"` | Missed | MR50 |
| `web/response.go:84` | error | `"web: encoding a JSON response: %w"` | Missed | #15 |
| `web/response.go:387` | error | `"web: can't redirect to %q: it isn't a valid header value"` | Missed | MR50 |
| `web/stream.go:83` | error | `"web: encoding a JSON stream's key: %w"` | Missed | MR50 |
| `web/stream.go:99` | error | `"web: encoding a JSON stream's item: %w"` | Missed | #15 |
| `web/stream.go:116` | error | `"web: the client is no longer receiving the response"` | Out of scope | `errClientGone` marks a write that failed because the client left. |
| `web/stream.go:139` | error | `"%w: %w"` | Out of scope | It wraps the error of a write to a client that left. |
| `web/stream.go:153` | panic | `"%v"` | Internal | It panics with `http.ErrAbortHandler`, which net/http's server recovers without logging it, to cut the connection. |
| `web/stream.go:171` | panic | `"%v"` | Internal | It panics with `http.ErrAbortHandler`, which net/http's server recovers without logging it, to cut the connection. |
| `web/stream.go:372` | error | `"update"` | Internal | It is the name of an event that has none, not words. The error at `web/stream.go:374` quotes the name only when it holds a line break. |
| `web/stream.go:374` | error | `"web: an event's name can't contain line breaks: %q"` | Missed | MR50 |
| `web/stream.go:378` | error | `"web: an event's ID can't contain line breaks: %q"` | Missed | MR50 |
| `web/stream.go:390` | error | `"web: rendering an event's view: %w"` | Missed | #8 |
| `web/stream.go:396` | error | `"web: encoding an event's data: %w"` | Missed | #15 |
| `web/validate.go:143` | panic | `"web: %s needs a non-nil pointer to a struct, not %T"` | Reported | webform: W1 |
| `web/validate.go:195` | panic | `"web: embedded interface %s on %s defines Authorize, which cannot run on a nil interface; initialize it before ValidateInto"` | Reported | webform: W11 |
| `web/validate.go:211` | panic | `"web: embedded pointer struct *%s on %s defines Authorize, which cannot run on a nil pointer; embed %s by value or initialize it before ValidateInto"` | Reported | webform: W11 |
| `web/validate.go:266` | panic | `"web: struct %s has multiple fields with JSON name %q; rename one or tag it json:\"-\""` | Reported | validationform: K45 |
| `web/validate.go:274` | panic | `"web: the Authorize method of %s has signature %s, so Laravel would ignore it: declare it as func (*%s) Authorize(*web.Request) error"` | Reported | webform: W3 |
| `web/validate.go:277` | panic | `"web: nested struct %s defines Authorize, which only runs on the top-level form; call it from the root form's Authorize method or extract a struct without Authorize"` | Reported | webform: W3 |
| `web/validate.go:295` | panic | `"web: unexported embedded struct %s on %s defines Authorize, which Laravel cannot invoke; export %s or call it from %s's own Authorize method"` | Reported | webform: W3 |
| `web/validate.go:298` | panic | `"web: unexported embedded interface %s on %s defines Authorize, which Laravel cannot invoke; export %s or call it from %s's own Authorize method"` | Reported | webform: W3 |
| `web/validate.go:302` | panic | `"web: unexported embedded type %s on %s defines Authorize, which Laravel cannot invoke; call it from %s's own Authorize method"` | Reported | webform: W3 |
| `web/validate.go:310` | panic | `"web: the Authorize method of %s has signature %s, so Laravel would ignore it: declare it as Authorize(*web.Request) error"` | Reported | webform: W3 |
| `web/validate.go:313` | panic | `"web: nested struct %s embeds %s which defines Authorize, and Authorize only runs on the top-level form; call it from the root form's Authorize method or extract a struct without Authorize"` | Reported | webform: W3 |
| `web/validate.go:320` | panic | `"web: embedded non-struct type %s on %s defines Authorize, which Laravel cannot invoke; embed a struct or call it from %s's own Authorize method"` | Reported | webform: W3 |
| `web/view.go:198` | error | `"web: the request rendered no view"` | Out of scope | `Rerender` returns it when the request, as it ran, rendered no view. |
| `web/view.go:302` | error | `"web: there's no view named %s, because the kernel has no views: set its Views"` | Missed | MR50 |

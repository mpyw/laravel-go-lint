# Repository instructions

laravel-go-lint holds Go analyzers that report, before a program runs, the mistakes that Laravel Go (`go.laravel.com`) panics on, area by area. Today they cover `go.laravel.com/model`, the names and tags it checks with reflection, the relationship methods of `go.laravel.com/factory` and the parents its `For` and `Recycle` take, the arguments of its faker, the tasks of `go.laravel.com/schedule`, `laravel.Tick` literals, the calls of `go.laravel.com/task`, the `Username` of `go.laravel.com/auth`'s `ModelUsers`, the type that its logged-in user is read as, the checks of what a user may do whose result is dropped, the checks of a token's scopes that name none or that a `Without` takes off with another, the tokens that the code writes itself and can't revoke, the two-factor methods that a user type has only on its pointer, the columns that the default user provider reads and a program's user model lacks, the guards and the providers of users that are set up twice, the providers that can't store the verification of an email address, the personal access tokens and the logins that need what the application doesn't set up, the social providers that the boot refuses or that nothing registers, the hash rounds, the cipher names, and the keys that `go.laravel.com/hash` and `go.laravel.com/crypt` refuse, the patterns, the date layouts, and the dates that the rules of `go.laravel.com/validation/rule` are built with, the field pointers, the `Each`, the database rules, such as `rule.Exists`, the date rules, such as `rule.Date`, the rules that need a `rule.Each`, such as `rule.Distinct`, and the rules of a size, such as `rule.Max`, that a form's rules are given, the `validation.Sometimes` fields, the `Rules` methods, those of the types that a form embeds too, and the JSON names of the forms that `go.laravel.com/web` and `go.laravel.com/validation` are given, the fields that input can't bind to, the `transform` tags, and the `Authorize` methods of those that `web` is given, and the destinations that it binds input to, the texts of a request that become a part of raw SQL, a shell line, HTML, Slack markup, or the path of a file, the nil errors that `web.Fail` is given, the new tokens whose text no response shows, the functions among the props of `go.laravel.com/inertia`'s pages, the props called `head`, the scroll props without a page of items, the pages that are no struct, and the title templates and the schemas merged for them, the operators, lists, embeddings, and scan destinations of `go.laravel.com/db` queries, and their updates and deletes, the rows of its `db.Rows`, the upserts without a unique column, the names that its `LockOnly` can't lock, the slices that its raw SQL binds to `in (?)`, the values that it has no `?` for, the raw SQL with more values than placeholders, the queries in the loop of a cursor that holds their transaction, the conditions on an encrypted column, the fields that a model's `Updating` hook sets and that are never written, the loops over a query that drop its error, the writes in a loop over a `Chunk` that make it skip rows, the defaults of a migration's columns, the calls of its blueprint that fail on every database, those that pass a test on SQLite and fail on MySQL or PostgreSQL, the seeders that never run, the lists of migrations and the files that they leave out, the queries outside the transaction around them, the paths of `go.laravel.com/routing`'s routes, two of them that can't stand together, their constraints, the pages that the emails of `auth` can't link to, and the parameters that their handlers read, the middleware that is left out or replaced and that nothing runs there, the trusted proxies and headers and the token prefix that the boot refuses, the parameters of the URLs that `go.laravel.com/urls` builds of them, the jobs that `go.laravel.com/queue` is given and the workflows that `go.laravel.com/workflow` is, whose `Handle` and optional methods it may not find, the lists of both that stop the boot, the names that a workflow's steps, sleeps, and waits use twice, the mail and increments of a workflow that run again, the links to a workflow that have expired when they are made, the jobs and workflows that are listed as a value and given as a pointer, or the other way round, the jobs that release themselves in their only try, the options that do nothing for a job with a single try, the chains and batches in a place that takes none, the columns that a model loses in a job, a workflow, or the cache, the jobs, callbacks, and workflows, the results of steps, and the other values that are stored or sent as JSON, as in a cache, a response, or a broadcast, and `encoding/json/v2` can't encode, can't decode again, or decodes without a field, the models that `go.laravel.com/search` is given as searchable, the columns that its searches filter and sort by, the options of its semantic searches, the filter options that replace their conditions, and the limits that its paginators ignore, a context without the application, such as `context.Background()` or that of a `ViewFuncs`, given to a function or a query of any package that needs one, the work that uses a request, a transaction, or a canceled context that is over when it runs, the services that an application builds as another type than `laravel.ServicesOf` asks for, the memoized functions of `laravel.Once` that are called once and thrown away, the writes of a request to the configuration or a feature flag that every request shares, one user's value in the cache under a key for everyone, the options of the prompts of `go.laravel.com/console`, the tags that its `Markup` prints as text, the optional methods of a console command that stop the boot, such as `Flags`, and the options that it binds to a copy of the command, the messages that a notification of `go.laravel.com/notification` builds for a notifiable that can't receive them or that no channel sends, and the routes of the wrong type in its `Routes`, the bodies of an email that another body replaces, the optional methods of an event of `go.laravel.com/event` that a broadcast refuses or ignores, such as `BroadcastWith`, and the listeners for the event of a model or a user that never run, the patterns of `go.laravel.com/routing`'s broadcast channels, and their order, the paths that a disk of `go.laravel.com/storage` is given, the texts that `go.laravel.com/numeric` reads as a decimal, the durations without a unit that any package is given, the types that values of `go.laravel.com/session` are read as, the placeholders of the texts of `go.laravel.com/lang` that no name fills, the locks of `go.laravel.com/cache` that don't guard their work or are never released, the closes of a Redis client of `go.laravel.com/redis` that the application shares, the delays, the queues, and the tries of an email, a text, or a notification that `Send` ignores, the waits of an email with a single try, the Slack actions that an application doesn't list, and those whose `JobOptions` is ignored, the dropped results of functions that return a changed copy, such as a query's `Where`, a router's `Middleware`, or `log.With`, and of those that make a response or an error, such as `web.JSON` or `queue.Release`, and the keys and values that `log.With` and `tracing.Start` are given. They report too the passwords that a form gives and a model stores unhashed, the responses that send a password hash or a remember token, the middleware added beside a default one to loosen it, the writes over HTTP whose response is dropped, the settings of a chain of `go.laravel.com/ai` that are never stored or that are undone, the IDs of its streams that are never sent, the tools of its sub-agents that always need an approval, its providers that can't do what they are asked for, the `enum` tags that no answer of a model passes or that keep spaces, the types that such an answer can't fill, and the streams of an agent that a function returns with a context that it cancels. A report must be a panic the framework raises, or a fixed error it returns, in the framework's words, or a silent no-op, a query outside its transaction, a failure whose message varies or doesn't tell what is wrong, or a security hole that nothing fails for, in ours or txbypass's. The [area-delivery](.agents/skills/area-delivery/SKILL.md) skill gives the rules. When the analyzers can't be sure, they stay silent: a false report costs more than a missed one.

The code is grouped by area of the framework. Each area has its own folder at each level, next to the folders that every area shares.

| Path | Holds |
| --- | --- |
| `modelrelation`, `modelcolumn`, `modeltag` | The model area's analyzers. `modelcolumn` checks the auth area's `ModelUsers` too, since its `Username` is a column, and, with `internal/auth/setup`, the columns that it reads for the guards of a whole program. Users import these paths, so they stay at the top level |
| `faker` | The model area's analyzer of the calls of a factory's faker that panic for their constant arguments, such as `Number(10, 1)`. It is an analyzer of its own since it reads constants alone, and no model |
| `modelwrite` | The model area's analyzer of writes that go wrong without a word: an ID that a request chooses, a field that an `Updating` hook sets and no write takes, a `model.Delete` of a model with a `DeletedAt`, and an update of the `Value` of a `validation.Sometimes` that a request omitted. Its reports are in our words. It is an analyzer of its own since it reads what the code around a call does with a model, not a name that the call is given |
| `schedule` | The schedule area's analyzer, at the top level for the same reason. It reports too, in our words, the tasks that never run, those that are due at other times than their chains read, and the programs of `Exec` that never start |
| `validationform`, `validationrule` | The validation area's analyzers: of how a form's struct is built, and of how its rules are written. `validationrule` holds the check that a pattern of `rule.Regex` or `rule.NotRegex` compiles |
| `dbquery` | The database area's analyzer of queries, at the top level for the same reason |
| `dbmigrate` | The database area's analyzer of migrations. It is an analyzer of its own since a migration builds a blueprint, not a query, and fails when it is deployed. It reads the lists of migrations and of seeders too |
| `dbtransaction` | The database area's analyzer of transactions. It is `github.com/mpyw/txbypass` under a name of ours: its rules, words, and most of its tests are in that repository, and a change to them goes there. Here are the cases that show it running, and the oracle that runs them on the framework |
| `dbnotfound` | The database area's analyzer of the comparisons of a query's error with `sql.ErrNoRows`, which a missing row never matches. Its reports are in our words. It is an analyzer of its own since it follows an error to the call that returned it, and reads nothing of the query |
| `webform` | The web area's analyzer of the forms that a request binds and validates. Its reports are the framework's panics, but for a form whose `Authorize` method never runs, which is in our words |
| `inertiapage` | The web area's analyzer of Inertia pages: of what fails one each time it renders. It is an analyzer of its own since it reads what a handler answers with, not what a request gives it. The checks of views and of other responses go to other analyzers |
| `webresponse` | The web area's analyzer of the responses that are certain to be another than the handler meant, such as `web.Fail` of a nil error, the statuses that answer with a 500, and the new tokens that are sent without their text. It is an analyzer of its own since it reads the values that reach a call, not a form or a page |
| `rawinput` | The web area's analyzer of the text of a request that becomes a part of raw SQL, a shell line, HTML, Slack markup, or the path of a file. Its reports are in our words. It is an analyzer of its own since it reads the calls of six packages, and follows a text through a function |
| `sessionvalue` | The web area's analyzer of what is read from a session: of the types that JSON never gives back. Its reports are in our words. It is an analyzer of its own since it reads neither a form nor a page. Checks of session keys belong here too |
| `routetable` | The route area's analyzer of the route table: of the routes that stop the boot, and, in our words, of those that answer nothing, of the routes of a group that are registered outside it, and of the handlers that read a parameter that their routes lack. It reports too the page routes that auth's emails link to and that lack a parameter, which it reads with `internal/route/named` |
| `droppedresult` | The analyzer of dropped results, which reports silent no-ops in our words: a query, a router, a context, or another value that a call returned a changed copy of, and a response or an error that a handler or a job makes and doesn't return, but for the refusals, which are `authresult`'s. It reads the functions of `laravel.Once` and `OnceFor` too that are called where they are made, so that their memo is thrown away. It began in the route area, and reads the functions of every package now |
| `routeurl` | The route area's analyzer of the URLs of named routes, and of the signed links of a program that never verifies a signature. It is an analyzer of its own since a mistake there fails one call, not the boot |
| `middlewareexclusion` | The route area's analyzer of the calls that leave out or replace a middleware and match none, or that leave out more checks of scopes than they name. Its reports are in our words. It is an analyzer of its own since it reads no route table, and compares packages |
| `queuejob` | The queue area's analyzer of jobs: those that the queue can't run, those that stop the boot when they are listed, those that are listed in another form than they are dispatched in, those that fail each dispatch for an optional method, the releases after which it never runs one again, the callbacks of a chain or a batch without the method that their place calls, and the chains and batches in a place that takes none. Its reports are in our words, but for those on a list, on a form, on a batch, and on a chain or a batch in the wrong place |
| `workflow` | The queue area's analyzer of workflows: those that the framework can't run, which stop the boot when they are listed, those that are listed in another form than they are started in, those that fail each start for an optional method, the names that a run reaches twice, the sleeps and tokens that it reaches while a task is outstanding, the calls of `workflow.CurrentStep` that are given the run, the tags `queue:"model"` that it ignores, the mail and texts outside a step that are sent again, and the links that expire within a second. It is an analyzer of its own since a workflow is no job, and since some of its checks read the body of functions |
| `authuser` | The auth area's analyzer of the type that the logged-in user is read as. Its reports are in our words. Checks of which user types the program's guards log in belong here too. One of the order of the middleware will be an analyzer of its own, since it reads stacks, not types |
| `authresult` | The auth area's analyzer of checks that refuse nobody, since the code drops their result, or takes the error of `auth.Can` for a denial. It reads the refusals that a handler makes and doesn't return too, such as `web.Fail`, and the checks of scopes that name none. Its reports are in our words, but for one on the `Revoke` of a token that the code wrote itself. It is an analyzer of its own since it reads statements, not types |
| `authconfig` | The auth area's analyzer of the guards, the user providers, and the social login providers that a program sets up: a guard that a later one replaces, two providers of one user type, a provider that can't store a verification, a user type whose two-factor methods `auth` doesn't find, a social provider of a package that `laravel.New` refuses, a login with one that nothing in the program registers, which answers 404, and a call that needs personal access tokens or a session where the application has none. The first, that on a user type, and that on a login are in our words, but for two guards that stop the boot, since the application sets `Tokens` or `StatefulAPI`. It is an analyzer of its own since no other reads which providers a program registers |
| `userpassword` | The auth area's analyzer of the secrets of users: the passwords that are stored as a request sent them, and the responses that send a hash or a remember token. Both are security holes, and its reports are in our words. It is an analyzer of its own since it follows values from a form and into a response. When it isn't certain where a value comes from, it is silent |
| `cryptconfig` | The auth area's analyzer of the constant settings of `go.laravel.com/hash` and `go.laravel.com/crypt`: rounds that bcrypt doesn't take, and cipher names and keys that `crypt` refuses. No report shows a key. Its reports are in the framework's words. It is an analyzer of its own since it reads the constants of two packages that no other analyzer reads |
| `middlewarestack` | The application area's analyzer of the middleware that an application adds beside a default one to loosen it, and of the settings beside the stacks that stop the boot, such as a `TrustedProxies` with a host name, in the framework's words. Its other reports are in our words. It is an analyzer of its own since it reads `laravel.Options`, not routes. It reports in package `main`, since any package may take the default one out, or change a setting |
| `corsorigin` | The application area's analyzer of a `middleware.HandleCORS` that lets other sites in: every site with the visitor's cookies, or one that a pattern of an origin matches. Both are security holes, and its reports are in our words. It is an analyzer of its own since it reads one literal, and not what the stacks hold |
| `httpresult` | The infrastructure area's analyzer of the writes of `go.laravel.com/httpclient` whose response is dropped. Its reports are in our words. Those on the application's client are in package `main`, since any package may set it up |
| `backgroundctx` | The application area's analyzer of work that runs later: what it runs with the request that started it, which is canceled once the response is sent, with a transaction that has ended, or with a context that the function around it cancels. Its reports are in our words, but for the framework's of a transaction. It is an analyzer of its own since it follows contexts through functions, which no other check of the area needs |
| `servicetype` | The application area's analyzer of services: those that `laravel.ServicesOf` can't find, since it asks for a value and `laravel.BuildServices` always keeps a pointer, or for a pointer where a function of the program's own returns a value. The second are reported in package `main`. Its reports are in the framework's words. It is an analyzer of its own since it compares two packages, and one report of it is of the whole application, not of one call |
| `consoleprompt` | The application area's analyzer of the prompts of a command: those that fail for the options that they are given. It is an analyzer of its own since it reads one call, and more checks of prompts belong here, such as a menu's default that isn't a choice. Those of a command's methods and flags don't |
| `sharedwrite` | The application area's analyzer of writes that a request makes to what every request shares: its `Config`, feature flags, and a value of the cache that is made of one visitor and stored under a constant key. Its reports are in our words. It is an analyzer of its own since it reads statements of handlers, of two packages. Other writes to shared state belong here too |
| `consolemarkup` | The application area's analyzer of the tags that `Console.Markup` prints as text. Its reports are in our words. It is an analyzer of its own since it reads the text of one call, which is no prompt and no command's method |
| `consolecommand` | The application area's analyzer of console commands: the optional methods that stop the boot, in the framework's words when the package shows the command's name and its list, and in our words, the options that a `Flags` method binds to a copy of the command, and a `Many` on an argument that isn't the last. The planned checks of a command's name, aliases, and flags, which stop the boot, belong here too |
| `logattr` | The application area's analyzer of the keys and values that `log.With` and `tracing.Start` are given. Its reports are in our words. It is an analyzer of its own since it reads the arguments of one call, as `go vet`'s check of `log/slog` does, which doesn't know these functions |
| `searchmodel` | The search area's analyzer of the models that `laravel.Options.Searchable` lists: those that stop the boot, and those with a `SearchIndexed` that a search ignores, in our words |
| `searchquery` | The search area's analyzer of searches. It is an analyzer of its own since a mistake there fails one call, not the boot, and since it doesn't see the list. Its report of a limit is in our words. The checks of a search's lists and numbers that are planned belong here |
| `aiagent` | The AI area's analyzer of the chains of agents, prompts, and media: a setting that a later call undoes, a setting of a conversation that isn't stored, a `StepCountIs` above the limit of steps, a threshold above 1, an ID that a stream never sends, a tool of a sub-agent that always needs an approval, and a provider that can't do what it is asked for. Its reports are in our words, but for the last |
| `aischema` | The AI area's analyzer of the types that a model answers with: an `enum` that no answer passes, or that keeps spaces, and a type that is read from text, which the schema asks for in another form. Its reports are in our words. It is an analyzer of its own since it reads types and tags, not calls |
| `appcontext` | The analyzer of the contexts that have no application. It belongs to no area: one analyzer checks the functions of every package of the framework, so that no area's repeats it |
| `notification` | The events area's analyzer of notifications: those that panic when they are sent. It takes the name of the framework's package, and other checks of notifications belong here too. Those of events, broadcasting, and mail go to analyzers of their own |
| `jsontype` | The JSON area's analyzer of the values that the framework stores as JSON: those that `encoding/json/v2` can't encode, those that it encodes and can't decode, and those that lose a field. The area crosses every other, and one analyzer checks each place that stores a value, so that a user can turn it off once. Today these are the jobs and callbacks of `queue`, what `workflow` stores of a run, the values that `cache`, `httpclient`, responses, `session`, `crypt`, `db`, `feature`, `broadcast`, `slack`, and queued `mail` store or send, the hidden values of `log` that a workflow carries, and the columns of a model that jobs, workflows, and the cache lose. Its reports are in our words |
| `event` | The events area's analyzer of events and their listeners: the optional methods for which a broadcast fails, in the framework's words, and, in ours, those that it ignores, and the listeners that never run. Checks of what an event broadcasts belong here too |
| `broadcastchannel` | The events area's analyzer of broadcast channels: the patterns that stop the boot, those that no one can subscribe to, those whose names an earlier pattern takes, so that another callback decides, and the callbacks that read a parameter that their pattern doesn't have. It is an analyzer of its own since its reports are about the application's routes, not about an event. The first are the framework's panics, and the others are in our words. Checks of channel names and of what a callback returns belong here too |
| `queuemessage` | The events area's analyzer of the emails, texts, and notifications that are given a delay, a queue, a connection, or tries, and sent at once, and of the `Backoff` of an email that has a single try. Its reports are in our words. It is an analyzer of its own since it reads the calls of three packages, and nothing of the message |
| `slackaction` | The events area's analyzer of the actions of Slack buttons and menus: those that no list of the application has, so that a click does nothing, the names with a `#`, which no click runs, and those that run without their `JobOptions`. Its reports are in our words. It is an analyzer of its own since it compares packages, and since an action isn't only used in a notification. Checks of an action's name and of what it stores belong here too |
| `mailbody` | The events area's analyzer of the bodies of an email that are never sent, since another field replaces them. Its reports are in our words. It is an analyzer of its own since it reads a literal of `mail.Message`, and no notification or event. Other checks of an email's fields belong here too |
| `translation` | The localization area's analyzer: the texts of `lang.Get` and `lang.Choice` that show a placeholder, since a name that is given fills nothing. Its reports are in our words. It is an analyzer of its own since no other area reads translations. Checks of the language files belong here too |
| `storagepath` | The infrastructure area's analyzer of the paths that a storage disk is given, and of the uploads that are stored under the name that the visitor sends, so that one replaces another. Its reports on those are in our words |
| `dateformat` | The infrastructure area's analyzer of the layouts that a `date.Date` of `go.laravel.com/date` is formatted by. Its reports are in our words. It is an analyzer of its own since it reads one call, of a package that no other analyzer reads |
| `numeric` | The infrastructure area's analyzer of `go.laravel.com/numeric`, whose name it takes: of the constant texts that are read as a decimal number. A division by a constant zero belongs here too. Checks of HTTP clients, and disks' configuration go to analyzers of their own |
| `cachelock` | The infrastructure area's analyzer of the locks of `go.laravel.com/cache`: the work that runs without one, since the result of `Acquire` is dropped, and the releases that free nothing. Its reports are in our words. It is an analyzer of its own since it follows a lock through a function. The planned checks of a lifetime that isn't positive and of a restored lock belong here too |
| `redisclient` | The infrastructure area's analyzer of the Redis clients of `go.laravel.com/redis`: a `Close` of one that every caller shares, so that each later command fails. Its reports are in our words. It is an analyzer of its own since it reads what a local variable holds, which no other check of the area does |
| `durationunit` | The analyzer of the durations that any function or field of the framework is given without a unit. It belongs to no area, as `appcontext` doesn't: one analyzer reads the durations of every package from their types. Its reports are in our words, and its docs are on the page of dates |
| `analyzers` | `All`, the list of every analyzer, which `cmd/laravelgolint` and `plugin` use |
| `internal/model/schema` | A model's schema read from its Go type, mirroring the framework's reflection |
| `internal/model/calls` | Which argument of each `model` function and `Builder` method is a name, and what it names. Finds the calls of `factory` and `auth` that reach those functions |
| `internal/model/check` | The checks of calls, shared by `modelrelation` and `modelcolumn` |
| `internal/model/fix` | The hints of the model area's reports: what to change where the framework's words name another function than the call does, or don't show the cause |
| `internal/model/tables` | An analyzer that finds, across packages, the tables that models' `TableName` methods return and the columns their `RouteKeyName` methods return |
| `internal/model/encrypted` | The check of the conditions on a column that is stored encrypted, which no value equals, in our words. `modelcolumn` runs it |
| `internal/model/unwritten` | The check of the fields that an `Updating` hook sets and that are never written, in our words. `modelwrite` runs it |
| `internal/model/bound` | The check of a model that a request is read into and that is then written, so that the request chooses its ID. Its analyzer also finds, across packages, the `Rules` methods that name an ID |
| `internal/model/absent` | An analyzer that finds, across packages, the fields that the methods of a form use, and the check of the updates that are given the `Value` of a `validation.Sometimes` that a request may omit, in our words |
| `internal/model/trash` | An analyzer that finds, across packages, the models with a `deleted_at` column that a program deletes, and whether any code sets that column, and reports the deletes when none does, in package `main`: at the call or at the `main` function |
| `internal/schedule/chain`, `internal/schedule/cron` | The check of a task built in one statement, of its cron fields and times of day, and of a task that is due at other times than its chain reads |
| `internal/schedule/tick`, `internal/schedule/task` | The checks of `laravel.Tick` literals, and of calls of `go.laravel.com/task` |
| `internal/schedule/program` | The check of a program of `Schedule.Exec` that is a whole command line |
| `internal/schedule/boot` | What the schedule area's checks share, such as reading constants |
| `internal/database/iterated` | The check of the loops over a query that drop its error, in our words |
| `internal/database/paged` | The check of the writes in a loop over `Chunk` that take rows out of what its query matches, in our words |
| `internal/database/operator` | The check of the operators that the query builder refuses, in `db.Query`'s methods and `model.Builder`'s |
| `internal/database/list` | The check of the values that `WhereIn`, `FindMany`, and `db.In` refuse as a list |
| `internal/database/embedding` | The check of the values that `WhereVectorSimilarTo` and `OrderByVectorDistance` refuse as an embedding |
| `internal/database/destination` | The check of the values that `GetInto` and the other functions that scan rows into one panic on |
| `internal/database/write` | The check of the updates and deletes that the framework refuses for their query: one with joins, groups, an order, or a limit, or one that reads a subquery |
| `internal/database/rows` | The check of the rows and the columns that `db.Rows` refuses |
| `internal/database/bound` | The check of the slices that raw SQL binds to `in (?)` without `db.In`, and of the values that no placeholder takes, in our words |
| `internal/database/upsert` | The check of the upserts without a unique column |
| `internal/database/lockonly` | The check of the names of `LockOnly` that a query gives no table, since it gives the table an alias, in our words |
| `internal/database/cursor` | The check of the queries in the loop of a cursor that holds their transaction. It finds the functions that query with `internal/app/ended` |
| `internal/database/notfound` | The check of the comparisons with `sql.ErrNoRows` of the errors of queries that return a `*db.NotFoundError` |
| `internal/database/defaults` | The check of the values that a column's `Default` refuses |
| `internal/database/blueprint` | The check of the calls that a table's blueprint refuses on every database, such as an `Enum` without values, and of the places of columns in a new table, which MySQL and MariaDB refuse, in our words |
| `internal/database/migrations` | The check of a package's list of migrations, and of the files of `database/migrations` that it leaves out |
| `internal/database/online` | The check of the indexes that a migration builds online in a transaction, which PostgreSQL refuses, in our words |
| `internal/database/seeders` | The check of the seeders that never run, since an earlier one of their list has their name, in our words |
| `internal/database/call` | What the database area's checks share: reading a call, whether the framework gets past the names it gives, and the column that an expression adds |
| `internal/validation/form` | The framework's walks over the type of a form, mirrored, and its lookup of a field pointer. Tests compare the walks with the Lean model, and both with the framework. The web area uses it too: a call of `web.Request` makes the walks in one order, and its report is the first of their panics |
| `internal/validation/entry` | Which calls give the framework a form, and the report of the first problem in it. `validationform` reports a misplaced `validation.Sometimes`, a `Rules` method that can't be called, and a JSON name that validation can't use, and `webform` a field that input can't bind to and an `Authorize` method, one that would run on nil included |
| `internal/validation/argument` | The arguments that a rule is built with, and `validationrule`'s reports of a value that `rule.After` and the like refuse, of a `rule.DateFormat` layout without a date or a time, of a pattern that no text matches, of constants that no value passes, and of a rule's `Implicit` or `Bail` method that validation never calls |
| `internal/validation/rules` | Which calls give the framework a form's rules, and `validationrule`'s reports of a field pointer that it refuses, of a `rule.Each` on a field without items, of a database rule on a field that it can't compare with a column, of a `rule.Distinct` outside `rule.Each`, of an upload rule on a list, of a date rule on a field without a date that it can read or compare, or beside a `rule.DateFormat` whose texts it can't compare, of a size rule on a field without a size, or on two that it can't compare, of a text or list rule on a field that holds neither, and of a comparison of a field with itself |
| `internal/web/destination` | The check of the values that `BindInto` and the like refuse to bind input to |
| `internal/web/nilfail` | The check of the calls of `web.Fail` that are certain to be given nil |
| `internal/web/committed` | The check of the failed responses of a write that roll no transaction back, since its function returns a nil error, in our words |
| `internal/web/prop` | The check of the props and the pages that no Inertia page can render: a function that the framework doesn't call and a scroll prop that isn't a page of items, in our words, a prop called `head`, and a page that isn't a struct |
| `internal/web/title` | The check of the title templates that a handler merges right before it renders an Inertia page. It gives the schemas of the same head to `internal/web/jsonld` |
| `internal/web/jsonld` | The check of the JSON-LD schemas of a head that the framework refuses for an empty value or an empty `@type` |
| `internal/web/unasked` | An analyzer that finds, across packages, the forms that are only read, as `r.Bind` does, and those that are validated, and reports one whose `Authorize` or `Rules` method never runs, in our words: at the call, or, for rules of a form that another package can use, in package `main` |
| `internal/web/untagged` | The check of the `validate`, `binding`, `form`, and `query` tags of a form, which the framework doesn't read, in our words |
| `internal/formvar` | The variable that a call of `web.Request` reads a form into, and whether the program does more with it than read its fields |
| `internal/web/held` | The check of the types that a session value is asserted to, or compared with |
| `internal/web/unshown` | The check of the responses that send a new token of `auth.CreateToken` without its text, in our words |
| `internal/web/status` | The check of the statuses outside 400 to 599 that an error is given, which the framework answers with a 500 |
| `internal/web/input` | The texts that a handler reads of its request, followed through the variables of the function, but for those that anything may have checked or changed. The rules of a form are read with `internal/auth/credential` |
| `internal/web/raw` | The check of such a text in a function that takes it as SQL, a shell line, HTML, or a path, or in a conversion to `slack.Markdown`, and the words that say how to write it instead. A test compares the functions of SQL and of the shell with the framework's source |
| `internal/route/registration` | Which calls register a route, and the constant prefixes and path that each gives |
| `internal/route/outside` | The check of the routes that the function of a group registers on the router outside the group |
| `internal/route/table` | The routes that a function is certain to register on one router, in order, with their constant parts, those whose parameters are all known, the handlers of each, and the functions that it gives a router |
| `internal/route/clash` | The check of two routes that can't stand together: they conflict in `http.ServeMux`, or have one name, and of a fallback that never answers |
| `internal/route/constraint` | The check of a route's `Where` on a parameter that it is certain to lack, of the patterns of `routing.Matches`, and of a `routing.In` without values |
| `internal/route/uri` | The framework's parser of a route's path and domain, and its registration in a mux, copied. A test compares it with the framework's source |
| `internal/route/builder` | The functions that return a changed copy, or make a value, and do nothing else, and the statements that drop one. A test derives `table.go` from the framework's source, by what each function writes to and calls, and `go test ./internal/route/builder -args -update` writes it. `others.golden` lists the functions of the same shape that do more, with what they do. When one of them does nothing that a program can see, add that effect to `harmless` in the test, with the reason |
| `internal/route/exclusion` | The check of the function literals that a call looks for among middleware, and an analyzer that finds, across packages, the routes that leave a global middleware out, and reports them in package `main`. A test compares the global middleware with the framework's source |
| `internal/route/unscoped` | The check of a `Without` of one check of scopes that takes off another, in our words. It compares the scopes as sets |
| `internal/route/chain` | The calls that make a router or a route, followed back through a chain of calls, a group, and a variable, for any area |
| `internal/route/handler` | An analyzer that finds, across packages, the routes of each handler and the parameters that it reads, and reports one that no route of the handler has, at the route or where an application is given it. The `Routed` of its fact tells which functions an application is certain to run for its routes, `Within` which ones get no other router than those of given functions, and its result which functions the package itself gives a router, for any area |
| `internal/route/need` | Whether a handler needs a text that it reads. It follows the text, and the error of what is made of it, and says no where one gets to a place that it doesn't follow |
| `internal/route/reads` | The parameters that a function reads of its request, itself or in a function that it calls, but for those that it can do without |
| `internal/route/pathvalue` | Which functions read a parameter of a request, and an analyzer that finds, across packages, those that set one, for handlers and for the callbacks of channels |
| `internal/route/params` | The check of the parameters that `urls.Route` and the functions like it are given, and the names of those that a call gives |
| `internal/route/guard` | What may guard a route: a middleware that may refuse a visitor, on the route, its router, or one that a function is given. When it can't tell, the route is guarded |
| `internal/route/signature` | An analyzer that finds, across packages, the signed links to named routes and whether anything verifies a signature, and reports each link in package `main` when nothing does, but for those of a route that a middleware may guard. A test compares what verifies with the framework's source |
| `internal/route/named` | An analyzer that finds, across packages, the named routes that an application registers, and the calls that build their URLs, and reports a call that leaves out a parameter that its route needs, at the call or at the route. It finds too the routes that auth's emails link to where a function that registers them is given to an application, and reports there one that lacks a parameter |
| `internal/queue/jobtype` | The methods of a job's, a workflow's, an event's, or a command's type as the framework finds them: in the method set of the exact type. It also says how to change a method, at the type that declares it |
| `internal/queue/dispatch` | Which calls and lists give the framework a job or a workflow, and the type of each |
| `internal/queue/handle` | The check that a job in a function that takes any value, such as `queue.Bulk`, has a `Handle` method that the queue can call. The compiler checks those of the others, which take a `queue.Job` |
| `internal/queue/workflow` | The check that a started workflow has a `Handle` method that the framework can call |
| `internal/queue/boot` | The check that a listed job or workflow doesn't stop the boot, and an analyzer that finds, across packages, the variables that hold a list, with its types and what stops the boot. A test compares the methods that it reads with the framework's lists |
| `internal/queue/known` | An analyzer that finds, across packages, the jobs and workflows that are listed and those that are given, and reports one that is given as a pointer and listed as a value, or the other way round, at the call or at the list |
| `internal/queue/debounce` | The check of a debounced job that writes one record and has no `DebounceID` |
| `internal/queue/userless` | The check of the reads of the logged-in user, and of the scopes of its token, from a job's own context |
| `internal/queue/release` | The check that a job that releases itself has more than one try |
| `internal/queue/unread` | The check of the options, such as a `Backoff`, that do nothing for a job with a single try |
| `internal/queue/repeat` | The check that a run of a workflow doesn't reach one name twice |
| `internal/queue/outstanding` | The check that a workflow doesn't sleep without a name, or generate a token, while a task of `run.Go` is outstanding |
| `internal/queue/replayed` | The check of the mail and texts that a workflow's `Handle` sends outside a step and before a `run.Sleep`, which are sent again |
| `internal/queue/expired` | The check of the links to a workflow whose `workflow.Expires` is zero or less, so that they expire within a second, in our words |
| `internal/queue/bare` | The check of the operations that a workflow's `Handle` leaves to a goroutine of a `go` statement or a `WaitGroup`, and then does nothing more with the run, so that it is completed without them |
| `internal/queue/callback` | The check that a callback of a chain or a batch has the method that its place calls, itself and not on its pointer |
| `internal/queue/nested` | The check of the chains and the batches that are given where the queue takes none, or to `queue.Bulk` |
| `internal/queue/step` | The check that `workflow.CurrentStep` isn't given the run |
| `internal/queue/wholemodel` | The check of the `queue:"model"` tags of a workflow, which nothing reads |
| `internal/queue/optional` | The check of the optional methods, such as `JobOptions` and `WorkflowOptions`, of a job that is dispatched or a workflow that is started: each time fails, since they have a pointer receiver, or another signature than the framework's |
| `internal/auth/usertype` | Which functions of `auth`, `web`, and `routing` read the logged-in user as a type that may be any, and the check that a guard can log in that type |
| `internal/auth/enforce` | The functions of `auth`, `urls`, and `web` that check who may go on or make a refusal, and the check that a statement doesn't drop what they give |
| `internal/auth/scope` | The checks of a token's scopes that a route or a stack is given, and the report of one that names none |
| `internal/auth/credential` | An analyzer that finds, across packages, the methods that return a user's password or remember token, those that set a field, and the rules that a form gives its fields |
| `internal/auth/revoked` | The check of a `Revoke` on an `auth.PersonalAccessToken` that the code wrote itself |
| `internal/auth/twofactor` | The check of the two-factor methods that a user type has only on its pointer, in our words, and the error of `auth.ModelUsers` for a user type without the column `two_factor`, for `internal/auth/setup` |
| `internal/auth/stored` | The check of the passwords that a model stores as a form gave them |
| `internal/auth/exposed` | The check of the password hashes and remember tokens that a response sends |
| `internal/auth/login` | An analyzer that finds, across packages, the users that `auth.Via` and `auth.WithUser` are given, and which of their secrets may be missing |
| `internal/auth/origin` | The secrets that a value is certain to hold, by where the function gets it and what it does with it |
| `internal/auth/setup` | An analyzer that finds, across packages, the `auth.Session` values of a program and the calls of `auth` that reach them, and reports, in package `main`, what the guards and providers of its application can't do. It reports too the guards that a later one replaces, where options name the function that adds them |
| `internal/auth/application` | An analyzer that finds, across packages, the functions that only return a literal of `laravel.Options`, as `bootstrap.Options` of a new application does, and gives a `main` package the application that it starts: the middleware, the providers, and the routed functions of its options, or none when they aren't all written out, or when the program may answer no request, as a worker does. Any check of what a program sets up may use it |
| `internal/auth/lacking` | An analyzer that finds, across packages, the calls of `auth` that need personal access tokens or a session, and what may set these up, and reports in package `main` a call that a route is certain to run without them. A test compares the functions with the framework's source |
| `internal/auth/doubt` | Whether a condition that the settings of an application may decide, such as one on its configuration, keeps a function from getting to a call, for any area |
| `internal/auth/stacks` | The guards that a function of an application's middleware is certain to leave in its stacks, whether it turns personal access tokens on, and those that a later one replaces, or that stop the boot beside it |
| `internal/auth/twice` | The check of two `auth.Session` on one route, and of two providers of one user type |
| `internal/auth/register` | The check of the providers that a package gives `(*laravel.Registrar).SocialProvider`. It is an analyzer that finds, across packages, the `Register` methods that give a name of Laravel's, and reports one once its type is listed as a package, at the name or at the list. A test compares the words and Laravel's names with the framework's source |
| `internal/auth/unregistered` | An analyzer that finds, across packages, the social providers that are registered and the logins with one, and reports in package `main` a login with a provider that nothing registers. It asks `internal/route/handler` which handlers of other packages the program routes, by the routes of package `main` and those of `internal/auth/application` |
| `internal/auth/setting` | The check of the constant rounds of bcrypt, cipher names, and keys. A test compares them and their words with the framework's and bcrypt's source |
| `internal/app/removed` | The middleware that code takes out of an application's stacks, and the functions that `laravel.Options.Middleware` names |
| `internal/app/refused` | The check of the constant `TrustedProxies`, `TrustedHeaders`, and `TokenPrefix` that such a function sets and `laravel.New` refuses. `internal/app/stack` reports them |
| `internal/app/cors` | The check of a `middleware.HandleCORS` that lets every site call with cookies, or whose pattern of an origin matches another site's. A test follows its advice on many patterns, and looks for another site that still gets in |
| `internal/app/stack` | An analyzer that finds, across packages, the middleware that is added beside a default one and loosens nothing, and what may take the default one out, and reports in package `main`, with what `internal/app/refused` finds |
| `internal/infra/unread` | An analyzer that finds, across packages, the writes over HTTP whose response is dropped, and the packages that name `laravel.Options.HTTP`, and reports a write with the application's client in package `main` |
| `internal/app/ended` | An analyzer that finds, across packages, the functions that fail when the context that they are given has ended, or its transaction has, and the parameter that a context comes from |
| `internal/app/work` | Which calls run work after the response, a commit, or the handler, or answer with a stream of `ai`, and the check that the work doesn't use the request, the transaction, or a context that is canceled by then |
| `internal/app/services` | An analyzer that finds, across packages, the types that services are registered as and asked for as, and reports a `laravel.BuildServices` that keeps another type than the one asked for. Another one finds the plain functions that `laravel.Options.Services` is given, with the type that each is certain to return, and reports in package `main` |
| `internal/app/prompt` | The check of the options that a prompt is given: the types of its defaults and its checks, and a default of a search |
| `internal/app/once` | The check of the memoized functions that are called where they are made |
| `internal/app/shared` | The check of the writes of a request to the `Config` and to feature flags, and of one visitor's value in the cache under a key for all |
| `internal/app/markup` | The check of the tags that `Markup` prints. It copies the framework's grammar, which a test compares with its source |
| `internal/app/command` | The check of the optional methods of a console command that stop the boot, since they have another signature or a pointer receiver, or since a `WithTicks` has no `LongRunning` beside it, and of a `Many` on an argument that isn't the last. It reads the methods with `internal/queue/jobtype` |
| `internal/app/binding` | Whether an option that a command's `Flags` method binds is certain to be lost, since its receiver is a copy |
| `internal/app/pair` | The check of the keys and values of `log.With` and `tracing.Start`. A test compares the functions, and how they read their arguments, with the framework's source |
| `internal/search/declared` | A searchable model read from its Go type, mirroring the framework: its `search` tags, or those of the struct that its `SearchDocument` returns, and its optional methods. Tests compare it with the framework on random models |
| `internal/search/list` | The check of the values that `laravel.Options.Searchable` lists |
| `internal/search/column` | The check of the columns that a search filters or sorts by |
| `internal/search/chain` | A search read as a whole, from `search.Query` to the method that runs it, with what each `When` adds |
| `internal/search/rank` | The check of the options for a search's ranking, such as `Semantic` and `MinSimilarity`, against each other and against the terms |
| `internal/search/limit` | The check of a limit that a paginator ignores |
| `internal/search/replaced` | The check of the filter option of an engine that replaces the conditions of a search |
| `internal/ai/chain` | The checks of one chain of calls: `Provider` with `Failover`, `Meta` and `ConversationTitle`, `StepCountIs` with `MaxSteps`, and `ThreadID` and `RunID` with `Vercel` and `Response` |
| `internal/ai/threshold` | The check of the thresholds above 1 |
| `internal/ai/approval` | The check of an agent that `ai.AgentTool` is given and that has a tool with `NeedsApproval()`, which it can never run, in our words. It follows the variables of the package |
| `internal/ai/capability` | The check of a provider that can't do what it is asked for. A test compares what each one can do with the framework's source |
| `internal/ai/enum` | The framework's walk over a type that it makes a schema of, mirrored, the check of each `enum`, and that of the types that are read from text |
| `internal/ai/kept` | Whether an agent, a prompt, or a tool is certain to keep the schema that it is made with: it follows the value through its package |
| `internal/appcontext/table` | The functions and methods of the framework that panic for a context without the application, and the name that each panic gives. `unbound.go` holds the methods that do so only on a receiver without an application, such as a query of `db.Table`, with what makes and gives such receivers. A test makes the tables from the framework's source, and `go test ./internal/appcontext/table -args -update` writes them. The oracle needs a call of each entry |
| `internal/appcontext/root` | Whether a context is certain to have no application, from where it starts |
| `internal/appcontext/receiver` | Whether what a method is called on is certain to have no application, from where it starts |
| `internal/appcontext/entry` | The check of the contexts that those functions are given, and of the context of `CallSeeder` |
| `internal/appcontext/startup` | Whether a call is given the context that a `ViewFuncs` has while the application starts, which every run of it gets to |
| `internal/event/channel` | The channels that every application sends notifications through, and which notifiables can't receive one. A test compares them with the framework's source |
| `internal/event/message` | The check of the messages that a notification's `Messages` method returns |
| `internal/event/route` | The check of the routes in a `notification.Routes` |
| `internal/json/encode` | The walk of `encoding/json/v2` over a type, mirrored: the first thing in each value of it that can't be encoded. It knows nothing of the framework, so that each place that stores a value can use it |
| `internal/json/decode` | The types whose values `encoding/json/v2` encodes and can't decode again, whatever they are. It knows nothing of the framework either |
| `internal/json/given` | What goes wrong with a value that is written out in the call: one that an interface holds, and an unexported field that is set |
| `internal/json/stored` | The report of a value that the framework stores, which every place that stores one uses |
| `internal/json/job` | The check of the jobs and callbacks that the queue stores |
| `internal/json/run` | The check of what a workflow stores: the workflow, the results of its steps, its output, and the values that it is resumed with |
| `internal/json/cached` | The check of what the cache stores, and of the types that it reads a value as |
| `internal/json/posted` | The check of the JSON bodies of `httpclient` |
| `internal/json/answered` | The check of what a response writes: `web.JSON`, streams, events, `inertia.Flash`, and a head's schemas |
| `internal/json/kept` | The check of what a session and `crypt` write |
| `internal/json/column` | The check of the JSON of a column: `db.JSON` and `crypt.Encrypted` fields, the values that a query looks for in a document, and those that it writes into one |
| `internal/json/flagged` | The check of the values of feature flags |
| `internal/json/broadcasted` | The check of the payloads and Inertia props of broadcast events |
| `internal/json/carried` | The check of the values of `log.WithHidden` that a started workflow carries. A dispatched job is left out, since the `sync` connection stores none. It follows the context back through its function |
| `internal/json/mailed` | An analyzer that finds, across packages, the emails with a transport option that JSON can't hold, and reports one once it is queued |
| `internal/json/acted` | The check of the actions of Slack buttons and menus, with the carriers of `internal/event/action` |
| `internal/json/hidden` | The check of the columns that JSON leaves out of a model in a job, a workflow, or the cache, and that code then reads, or empties with `model.Save` |
| `internal/event/given` | The events that a package dispatches or broadcasts, and the listeners that it makes |
| `internal/event/optional` | The check of the optional methods of an event, and of `ShouldQueue`, that have another signature or a pointer receiver, so that the framework refuses the event or ignores the method. It reads the methods with `internal/queue/jobtype` |
| `internal/event/listener` | The check of the listeners for an event of the `model` or the `auth` package that it never dispatches, and an analyzer that finds, across packages, those that an application dispatches itself |
| `internal/event/pattern` | The check of the patterns that `routing.Channels` refuses, and of those that no subscription reaches |
| `internal/event/parameter` | An analyzer that finds, across packages, the functions that register an application's channels, and reports a callback that reads a parameter that its pattern doesn't have |
| `internal/event/shadow` | An analyzer that finds, across packages, the channels that functions register, in their order, and reports one that an earlier one takes the names of, or that is registered twice |
| `internal/event/placement` | The check of the calls of `Delay`, `OnQueue`, `OnConnection`, `Tries`, and `Backoff` before a `Send`, and of the `Backoff` of an email that is queued with a single try, with the words of `internal/queue/unread`. A test compares what reads them with the framework's source |
| `internal/event/action` | An analyzer that finds, across packages, the Slack actions that buttons and menus carry and those that an application lists, and reports one that isn't listed, or whose name has a `#`, and a listed one whose `JobOptions` is ignored, with the words of `internal/queue/optional` |
| `internal/event/body` | An analyzer that finds, across packages, the emails with a body that another field of `mail.Message` replaces, and reports one once the framework is given it, at the field or where it is sent |
| `internal/localization/placeholder` | The check of those placeholders. It reads the JSON files of the `lang` folders from the package's folder up to its module's, and is silent without one that it can read |
| `internal/infra/upload` | The check of the uploads that are stored under the visitor's file name, on a disk of the application, and an analyzer that finds, across packages, the forms whose rules may look that name up first |
| `internal/infra/path` | The framework's check of a path, copied, which a test compares with its source, and the functions that are given one |
| `internal/infra/decimal` | The check of the texts given to `numeric.MustParse` and `numeric.Parse`. It calls the framework's `Parse`, which reads nothing but the text |
| `internal/infra/lock` | The check of the locks of `cache`. It also tells `internal/infra/duration` whose lifetime nobody reads. A test compares the methods of a lock with the framework's source |
| `internal/infra/redis` | The check of the closes of a shared Redis client, and an analyzer that finds, across packages, those that replace or remove a connection |
| `internal/infra/duration` | The check of the durations without a unit |
| `internal/datelayout` | Whether Go finds a date or a time in a layout, for the validation area and `dateformat` |
| `internal/suggest` | The "did you mean" suggestion of a near name, for any area |
| `internal/want` | Takes the hint off a want, for the tests. The oracle has a copy, which a test compares with it |
| `internal/hint` | Adds a hint of ours to a report in the framework's words, for any area |
| `internal/printed` | What the framework's words hold for a constant, for any area |
| `internal/testfile` | The test files of a package, for a walk that leaves them out. Ask it once before the walk: a question to the `token.FileSet` for each node takes a lock that all analyzers share, which once took a quarter of a run's CPU time |
| `internal/lazyssa` | The SSA form of a package, built only when its code names what a check looks for |
| `internal/typename` | Whether a type is the one that a name spells, such as `*go.laravel.com/web.Request`, for any area. Never compare the text that `types.TypeString` or `String` prints: with `type Request = web.Request`, a `*Request` prints another name. A test fails on such a comparison in any analyzer. `Function` gives the full name of a function of the framework, and "" for any other, without building a text for that one |
| `internal/variable` | Whether code may change a variable that a check takes for the value it started with, what that value is, and whether a value is written out, not a constant with a name that code may compare first, for any area |
| `internal/release` | The line that the command begins with when the project has another minor version of the framework than the linter mirrors, or a release and the linter an unreleased version |
| `internal/program` | What an analyzer needs that reports on a whole program, in package `main`, for any area. `vetted` in it runs one as `go vet` does, with the facts of direct imports alone, read from export data, for the tests |
| `internal/correct` | A test that writes the lines of the fixtures without a report in other forms that mean the same, and demands no new report and no panic. A form that hides a value on purpose, where an analyzer stays silent, is left out in `evidence`, with the reason. Another test writes every type of the fixtures as an alias, in all packages at once, and demands the same reports on the same lines |
| `internal/oddcode` | Writes the fixtures and the docs' examples in forms that hardly anyone uses, for the tests that no analyzer panics on, and for those of `internal/correct`. Add a change there when a panic is found that none of them shows, and its smallest code to `testdata/oddcode`. Another test runs the linter under `go vet` on `testdata/through`, where the types of the framework come from export data. Add a call there when an analyzer looks a name up in a package of the framework |
| `internal/framework` | Loads the framework's source, without running it, for the tests that compare the tables in `internal/model/calls`, `internal/model/schema`, `internal/model/check`, `internal/database/operator`, `internal/database/list`, `internal/database/embedding`, `internal/database/destination`, `internal/database/write`, `internal/database/rows`, `internal/database/bound`, `internal/database/upsert`, `internal/database/lockonly`, `internal/database/cursor`, `internal/database/call`, `internal/database/defaults`, `internal/database/blueprint`, `internal/database/migrations`, `internal/event/channel`, `internal/event/given`, `internal/event/optional`, `internal/event/listener`, `internal/event/pattern`, `internal/queue/boot`, `internal/route/table`, `internal/route/pathvalue`, `internal/route/exclusion`, `internal/ai/capability`, and `internal/appcontext/table` with the framework |
| `internal/leanmodel` | Runs the Lean model for the differential tests, as one process for each test |
| `internal/random` | Runs a test on random inputs, the same in each run, and makes the one that fails small. It is over `pgregory.net/rapid` |
| `internal/generated` | Type-checks the Go code that a random test writes, runs an analyzer on it, and runs it as a program |
| `internal/readme` | Checks that each report the README and the docs pages show is the analyzers' output, that the fix of each diff leaves none, and that each report has a label |
| `internal/sites` | Holds each panic and fixed error of the checked framework packages, the framework packages they import, and the root package `go.laravel.com` to a row of `proof/SITES.md` |
| `testdata/model` | The model area's fixtures, in the `example.com/app` module |
| `testdata/factory` | The fixtures of factory relationships, and of the faker |
| `testdata/schedule` | The schedule area's fixtures |
| `testdata/auth` | The auth area's fixtures. Those of the pages that emails link to, which `routetable` reports, are in `linked` |
| `testdata/validation` | The validation area's fixtures |
| `testdata/database` | The database area's fixtures |
| `testdata/route` | The route area's fixtures |
| `testdata/web` | The web area's fixtures |
| `testdata/queue` | The queue area's fixtures |
| `testdata/app` | The application area's fixtures |
| `testdata/event` | The events area's fixtures |
| `testdata/search` | The search area's fixtures |
| `testdata/ai` | The AI area's fixtures. Those of its streams are in `testdata/app` |
| `testdata/appcontext` | The fixtures of `appcontext` |
| `testdata/json` | The JSON area's fixtures. `cases` holds what the oracle runs of those that store or send a value outside a job |
| `testdata/infra` | The infrastructure area's fixtures |
| `testdata/localization` | The localization area's fixtures, with their `lang` folders |
| `testdata/through` | A package that uses the framework through another one, without importing it, for the test of `go vet` in `internal/oddcode` |
| `testdata/oracle` | Runs every test case of every area against the framework |
| `proof/LaravelGoLint/Core` | Lean: what a report means and the name suggestion, for every area |
| `proof/LaravelGoLint/Model` | Lean: proofs that the model area's checks are sound and complete, over a model of them |
| `proof/LaravelGoLint/Factory` | Lean: the same for factory relationships |
| `proof/LaravelGoLint/Schedule` | Lean: the same for the schedule area's checks of tasks and ticks |
| `proof/LaravelGoLint/Route` | Lean: what a report on a route's path says when the router's prefix isn't known |
| `proof/LaravelGoLint/Validation` | Lean: the walks over a form's type, those for what input can't bind to, for `Authorize` methods, and for those that run on nil included, and what the analyzer's end of each says of the framework's |
| `proof/LaravelGoLint/Json` | Lean: the walk for what JSON can't hold, and that no value of a type that it reports encodes |
| `proof/INVARIANTS.md` | Every invariant the analyzers rely on, by area and family, with how each is checked |
| `proof/CHECKS.md` | How the reports are checked: what the oracle asks of each kind of case, which analyzers use words of ours and why, and the tests of each area. A new check adds its rows here. The README and the docs pages are for users, and say none of it |
| `proof/SITES.md` | Every panic and fixed error of the checked framework packages, the framework packages they import, and the root package, each reported, missed, out of scope, or internal |

When the framework changes a rule, change the mirror in `internal/model/schema` or `internal/model/calls`, then add a case with a `// want` comment. The want holds the framework's whole message, quoted for regexp. The oracle fails when a want matches only a part of it.

Keep the docs and the analyzers' behavior in sync: each report the README and the docs pages show is the output of `laravelgolint`. `internal/readme` runs every row of every `Code`/`Report` and `Code`/`Why it isn't checked` table, and each page with such tables needs its source in `settings` there. The README holds what is true of every area, and one example. Its tables stay short: one row for each analyzer in "What it checks", with one phrase of at most 90 characters, and no list of cases. A new check of an analyzer that has a row changes the topic's page, and not the README, nor say there how it is checked. `check-docs-links.py` checks the length. Each report and silent case goes on the page of its topic.

The site has a folder for each minor version, such as `0.5`. `pages.yml` builds `v0.5.x` into `0.5`, and `main` into the version after the newest such branch. `latest` is another name of the newest version that has a tag, and a version without a tag, such as that of `main`, is marked as unreleased. An analyzer's `URL` has `latest`, so no bump changes it.

One page has one topic, such as `docs/cache.md`, so that a user finds it by its name. An area may have several. The "What it checks" of the README has the groups of pages and their order, and the site's menu takes both from there. `docs/app.md` and `docs/infra.md` were split. They stay, and only name the new page of each analyzer, since released versions link to them.

## Writing a report and its example

A reader must see at once what to change.

An example of a report on a docs page is a ` ```diff ` block, as in `docs/console.md`, which shows the mistake and the fix that you would recommend:

- It changes as little as it can, and keeps the unchanged lines that show where it is. Where two fixes are common, show the usual one, and name the other in a sentence above the table.
- Each line starts with a space, `-`, or `+`. An empty line needs no mark.
- `internal/readme` runs both sides. The old side, with the space and `-` lines, must give exactly the report shown. The new side, with the space and `+` lines, must build and give no report of any analyzer, in the preamble either. A line of a preamble that has a report on purpose ends in `// reported on purpose`.
- A line of code in a table has at most 76 columns, with a tab as 4, since a longer one leaves no room for the report beside it. Break it as `gofmt` allows, the same way on both sides. `check-docs-links.py` checks it.
- No report doesn't prove a fix. Read the framework's source, and check that the new side isn't one of the page's silent cases.
- Each report has a label right before it, on the docs page and never in the linter's output. ❌ is for code that fails when it runs: a panic, an error, an error response, or a boot that stops, also when its message hides the cause. ⚠️ is for code that nothing fails for, but that does something wrong, such as a write that is lost or a security hole. Go by what the code does, not by whose words the report is in.
- A heading has no label, since it would change the anchor. `internal/readme` fails for a report without one. Write a report outside a table as a label and inline code, not as a ` ```text ` block.
- When the framework's main has fixed the mistake, a `> [!NOTE]` before the table links the commit or the pull request, and says that no release has it. When an issue is open upstream, it links that. Take the note away, or the check, when a release has the fix.
- An import goes in the page's preamble in `settings`, not in the diff. One that only one side uses needs a use in the preamble, such as `_ = strconv.Itoa`.
- A key of `standalone` in `settings` is looked for in each side alone, so the two sides may get different sources.
- A silent example has no fix, so it is a ` ```go ` block.

A report in our own words has this shape: `<what goes wrong>, since <the one cause>: <the one fix>`, as in `internal/app/shared`.

- Begin with what goes wrong for the user, not with what the framework doesn't do. "X runs with the default options" is better than "the queue never calls the JobOptions method of X".
- When it is a security hole with a usual name that is exact, begin with that name, as in "this query allows SQL injection".
- Name the thing in the user's code, such as `r.FormValue("sort")`, not its kind. The first words name what the reader sees at the report's position, or say where it is.
- The cause is what the code does. How the framework works goes on the docs page.
- The fix is one command, for the usual fix. Give the code to type when the analyzer can write it, as in "write db.In(ids)" or "declare it as Aliases() []string". Any other fix goes on the docs page.
- The only colon is before the fix. When no fix is certain, there is no colon. Don't write a guess.
- Keep each condition that makes the fix safe, however long, such as "and refuse one that starts with -".
- Say each thing once. Leave out "instead of X" when the report has named X.
- Write one mistake with the same words in every analyzer, and from one place, as `internal/queue/jobtype` does for a method with the wrong signature.
- When the fix is at a method, name the type that declares it, not one that embeds it.

A report in the framework's words keeps them word for word, and the diff shows its fix. When they mislead, or don't show the cause, a hint follows them: a few words of ours in parentheses, such as `(remove the &: a channel sends sms.Text)`.

- Add it with `hint.Add` of `internal/hint`. Prefer a command. Aim for less than 80 characters.
- Add one only when the analyzer knows the cause. Read in the framework's source that the fix works, and add a case with the fix applied, which has no report and passes the oracle.
- Follow the hint in odd code too: does it work then, and does no other analyzer ask for the opposite? Never tell the user to edit a type that `hint.Editable` refuses, or to use a name that stands for something else there. When you aren't sure, add no hint.
- Mark the hint in the want as the last group, with a `$` after it: `` // want `the framework's words(?<hint> \(remove the &\))$` ``. The oracle and `internal/sites` compare what is before the group. `TestNoWantLeavesOutAHint` fails for a want without the hint of its report.

## Running the checks

Most checks run the framework's code: `go test`, the oracles, the `leanmodel` tests, `coverage.sh`, and `mutpatch`. Run them only with the network blocked. `scripts/sandboxed.sh` downloads the modules, then runs `./test_all.sh` under `sandbox-exec -f scripts/nonet.sb` with `GOPROXY=off`. It first checks that the profile blocks the network, and prints a PASS or FAIL line for each check. To run one check, wrap it the same way:

```bash
sandbox-exec -f scripts/nonet.sb env GOPROXY=off go test ./modelcolumn
```

These run no framework code, so they may run anywhere: `go build`, `go vet`, `go mod download`, `golangci-lint`, `declscope`, `lake build`, `./proof/verify.sh`, and the Python scripts under `scripts/` and `.github/scripts/`.

Before claiming the full gate passes, run `scripts/sandboxed.sh`.

## Writing a random test

- Draw with rapid's own generators, or with `random.Rand`. rapid's favor small numbers and the first of a list. A `Rand` picks evenly, so use it where a share matters, and log the shares.
- Use `random.Check` when a case takes about a millisecond. The Lean model answers that fast, and so does `generated.Imports.Check`, which type-checks a package without `go list`.
- Use `random.Batch` when a check builds a program. It gives the program many cases at once, also while it makes a failing one small.
- Let 0 be the plainest choice of a `Rand`, so that a small case is a plain one. `OneIn` does so for a rare shape.
- Count the shapes and the outcomes that matter, and fail when one is rare.
- A failure prints the `-rapid.seed` that begins with it. Runs write no files to `testdata/rapid`.

## The controls

Each patch in `mutants` is a control: a bug, and the check that must fail with it. [mutpatch](https://github.com/mpyw/mutpatch) runs them.

Each one takes time in CI, and must be made again when its code changes. There were once 4677, which took 400 minutes of CI twice for each pull request. So keep them few:

- Most changes need none. The fixtures, the oracle, and the coverage of 100% test the code. A control only tests a test.
- Add one for a bug that would matter to a user, such as a false report or a lost one, and that a test could miss. Add no more than one for a function, and none for each operand, comparison, or branch.
- Before you add a second one for a function, take the first away.
- Give the fastest check that catches the bug, which is most often the analyzer's own test. Avoid `internal/readme`, `internal/correct`, and the oracle, which take minutes.

To add one:

1. Put the bug in the code, and save `git diff` to `mutants/<folder of the file>/<name>.patch`. Take the bug out again.
2. Above the diff, write the name, an empty line, and `Check: ` with the command that must fail. No two controls have one name.
3. Run it: `sandbox-exec -f scripts/nonet.sb env GOPROXY=off mutpatch --fail-fast mutants/<folder of the file>/<name>.patch`.

When the code of a control changes, its patch may no longer apply. CI then fails. Make the patch again for the same bug, or delete it when another control of the function is enough.

mutpatch keeps the result of a control until something that its check reads changes. `.mutpatch.yaml` says what that is:

- `packages` stands for the packages that the tests are built from. They are found in the code.
- `files` has the rest, such as the folders in `testdata` whose fixtures a test loads. When a test loads another folder, add it there. The check runs with only these files, so most tests fail without a bug when one is missing.
- A test that skips or passes when a file is missing hides the mistake, and the kept result can then be wrong. So don't write such a test.
- A check that no entry matches runs again in each run. So give the package of a new analyzer an entry.

`controls.yml` runs them all once a week, on `main`, and mails the owner when one isn't caught. It takes the kept results of the week before when GitHub still has them, which it may delete after 7 days. A change of `env` in `.mutpatch.yaml`, or of `mise.toml` outside mutpatch's own version, runs them all again. A change of a `go.mod` runs again those whose check reads that file, which are most of them. You can start it by hand too: `gh workflow run controls.yml --ref main`. Do so before a release that changes a lot, and not for each pull request.

A pull request runs only the controls that it adds or changes, but for those of the Lean model, and fails when any patch no longer applies. A push to `main` runs none. The schedule is for `main` alone, so start the workflow by hand on a branch such as `v0.6.x`.

`tag.yml` and `release.yml` don't look at CI. So release only a commit whose files were green in CI, on its branch or in its pull request. When the run on `main` is red, fix that before anything else is merged.

## The branches

| Branch | Holds | Takes |
| --- | --- | --- |
| `main` | The next minor version: upstream's `0.x` branch, at the commit that `go.mod` names | Everything |
| `v0.7.x`, and so on | A released minor version | A fix of a false report, a crash, or its docs. No new check |

- `main` doesn't wait for a release of Laravel Go. `go.mod` requires a commit of upstream's `0.x` by its pseudo-version. Take the newer commits in batches, one pull request for each: `go get go.laravel.com@<commit>` and `go mod tidy` at the root and in `testdata`, then read `git diff` between the two commits in the framework's repository. The [follow-upstream](.agents/skills/follow-upstream/SKILL.md) skill has the steps.
- When upstream releases v0.8.0, `main` moves to that tag, and our v0.8.0 is released from `main`. Then cut the branch `v0.8.x`, before `main` takes any newer commit. Each later release of v0.8 comes from that branch.
- Before v1.0, only the newest released minor version gets fixes. The branches of the older ones stay, since the site and its version menu are built from them, and take a fix when somebody asks for it.
- Fix on `main` first, then `git cherry-pick -x` to the branch of each version that gets the fix. When the bug is only in the old version, fix it on the branch alone.
- A pull request goes to the branch that it is for, and CI, the site, and releases work the same on each: `gh workflow run tag_and_release.yml --ref v0.5.x -f version=v0.5.12`.
- The bump of the README's version is a part of each release. The [release](.agents/skills/release/SKILL.md) skill has the steps. On `main`, the install lines name the newest release, and the Overview names the commit. A linter that is built from `main` tells a project on a release to use that release's version (`internal/release`).

## Working as an agent

- Every PR gets a review before merge from a reviewer that didn't write it. Green CI is not that review.
- Give each fix round to a new agent, with the original brief and the review's report.

## Adding an area

An area is one part of the framework, such as `go.laravel.com/route`. The [area-delivery](.agents/skills/area-delivery/SKILL.md) skill covers the survey and the issue that come first. For an area named `route`, add these:

| What | Where |
| --- | --- |
| Analyzers | A top-level package for each, named for the area, such as `routename` |
| The list | Append the analyzers to `All` in `analyzers/analyzers.go`, after the last area's. Then update the names in `analyzers/analyzers_test.go` |
| Internals | `internal/route/...`. Put code that a second area could use in a shared package at `internal/`, as `internal/suggest` is |
| Fixtures | `testdata/route/...`, imported as `example.com/app/route/...` |
| Oracle | `testdata/oracle/route_test.go`, which declares a `routeArea` of the area's cases. Add it to `areas` in `testdata/oracle/oracle_test.go` |
| Lean | `proof/LaravelGoLint/Route/`, imported from `proof/LaravelGoLint.lean`. It may import `Core/`, and `Core/` must not import it. Then rerun `./theorems.sh` into `proof/Axioms.lean`, below its header |
| Sites | The area's packages in `TestEverySiteHasARow` in `internal/sites`, and a row in `proof/SITES.md` for each site the test finds, in them and in the framework packages they import, with the Counts table updated |
| Invariants | A family in `proof/INVARIANTS.md` after the model area's, with a letter of its own. `scripts/check-invariants.py` finds the family by its heading and checks the Counts table |
| Docs | A page for each topic of the area, such as `docs/routes.md`, which holds the coming-soon shape until the first check ships. Then it takes the shape of `docs/models.md`: a table of the analyzers, `## What it reports` with a `### routename` heading for each analyzer and a `####` heading for each of its topics, and `## When it stays silent`, with a `` ### Silent cases of `routename` `` heading for each when they share no cases. `internal/readme` runs the tables of reports and of silent cases, with the page's source in its `settings`. The analyzer's `URL` ends in `latest/routes/#routename`. Add the page to a table in the README's "What it checks", with a row for each analyzer. Link a fixture or a source file by its GitHub URL, since the site serves only the docs pages and the README. `.github/scripts/check-docs-links.py` checks the links and the headings |

# Scheduling, ticks, tasks and processes

The `schedule` analyzer checks the cron fields, times, and options of `go.laravel.com/schedule` tasks. `laravel.New` runs `Schedule.Check`, and a task it rejects stops the application from booting. The analyzer reports that error before the program runs, in the framework's words. It also checks [`laravel.Tick` literals](#ticks), which `laravel.New` rejects in the same way, and the [calls of `go.laravel.com/task`](#concurrent-tasks) that panic for their arguments.

It reads a task built in one statement on the schedule a schedule function receives, from the method that makes it (`Call`, `Command`, `Exec`, `Shell`, or `Job`) through each method chained on it. A schedule function is a function or method shaped `func(context.Context, *schedule.Schedule)`, as `Options.Schedule` and `Registrar.Schedule` take, that never assigns its schedule or takes its address. `laravel.New` calls those with the schedule it checks. The analyzer can't see whether the function is registered, so it takes the shape as the sign. It reads the function's own statements and the calls it defers, not the statements inside a closure: `laravel.New` calls the function and then `Check` once, so a task that a run function, a hook, or a goroutine adds later is never checked. It replays what each method writes into the five cron fields and the task's options, and reports at the call that wrote the field or option that `Check` rejects, or that failed.

## What it reports

`s` is the `*schedule.Schedule` that the application's `Schedule` function receives, and `run` a `func(context.Context) error`. The application registers the command `emails:send`.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
s.Command("emails:send").Cron("*/5 8-17 * *")
```

</td>
<td><code>the task emails:send: the cron expression "*/5 8-17 * *" needs five fields, such as */5 8-17 * * MON-FRI</code></td>
</tr>
<tr>
<td>

```go
s.Command("emails:send").Cron("0 0 * * 8")
```

</td>
<td><code>the task emails:send: the cron expression "0 0 * * 8": the day of the week "8" isn't from 0 to 7</code></td>
</tr>
<tr>
<td>

```go
s.Command("emails:send").Cron("*/0 * * * *")
```

</td>
<td><code>the task emails:send: the cron expression "*/0 * * * *": the minute step "0" isn't a whole number above zero</code></td>
</tr>
<tr>
<td>

```go
s.Command("emails:send").Cron("* 17-8 * * *")
```

</td>
<td><code>the task emails:send: the cron expression "* 17-8 * * *": the hour range "17-8" runs backward</code></td>
</tr>
<tr>
<td>

```go
s.Command("emails:send").DailyAt("8am")
```

</td>
<td><code>the task emails:send: the time "8am" isn't a time of day such as 13:00</code></td>
</tr>
<tr>
<td>

```go
s.Command("emails:send").Between("08:00", "nine")
```

</td>
<td><code>the task emails:send: the time "nine" isn't a time of day such as 13:00</code></td>
</tr>
<tr>
<td>

```go
s.Command("emails:send").HourlyAt(60)
```

</td>
<td><code>the task emails:send: the cron expression "60 * * * *": the minute "60" isn't from 0 to 59</code></td>
</tr>
<tr>
<td>

```go
s.Command("emails:send").HourlyAt(-1)
```

</td>
<td><code>the task emails:send: the cron expression "-1 * * * *": the minute "" isn't from 0 to 59</code></td>
</tr>
<tr>
<td>

```go
s.Command("emails:send").MonthlyOn(0, "10:00")
```

</td>
<td><code>the task emails:send: the cron expression "0 10 0 * *": the day of the month "0" isn't from 1 to 31</code></td>
</tr>
<tr>
<td>

```go
s.Command("emails:send").TwiceDaily(9, 24)
```

</td>
<td><code>the task emails:send: the cron expression "0 9,24 * * *": the hour "24" isn't from 0 to 23</code></td>
</tr>
<tr>
<td>

```go
s.Command("emails:send").Days()
```

</td>
<td><code>the task emails:send: the cron expression "* * * * " needs five fields, such as */5 8-17 * * MON-FRI</code></td>
</tr>
<tr>
<td>

```go
s.Command("emails:send").DaysOfMonth()
```

</td>
<td><code>the task emails:send: the cron expression "0 0 &nbsp;* *" needs five fields, such as */5 8-17 * * MON-FRI</code></td>
</tr>
<tr>
<td>

```go
s.Call("report", run).
	At("nine").
	Cron("* * *")
```

</td>
<td><code>the task report: the time "nine" isn't a time of day such as 13:00</code></td>
</tr>
<tr>
<td>

```go
s.Call("", run).Hourly()
```

</td>
<td><code>the task : a function needs a name</code></td>
</tr>
<tr>
<td>

```go
s.Call("report", run).SendOutputTo("report.log")
```

</td>
<td><code>the task report: only commands, programs, and shell commands have output to send to a file: log from a function or job instead</code></td>
</tr>
<tr>
<td>

```go
s.Command("emails:send").OnQueue("emails")
```

</td>
<td><code>the task emails:send: OnQueue and OnConnection only apply to jobs scheduled with Schedule.Job</code></td>
</tr>
<tr>
<td>

```go
s.Command("schedule:run").Hourly()
```

</td>
<td><code>the task schedule:run: the scheduler's commands can't be scheduled</code></td>
</tr>
<tr>
<td>

```go
s.Command(`emails:send "unclosed`)
```

</td>
<td><code>the task emails:send "unclosed: the command line "emails:send \"unclosed" has an unmatched quote or escape</code></td>
</tr>
<tr>
<td>

```go
s.Command("# a comment")
```

</td>
<td><code>the task # a comment: the command line is empty</code></td>
</tr>
<tr>
<td>

```go
s.Call("report", run).WithoutOverlappingFor(0)
```

</td>
<td><code>the task report: the overlap lock needs a lifetime longer than zero, but it was given 0s</code></td>
</tr>
</tbody>
</table>

The report is `Check`'s error without its `schedule: ` prefix. The task's name is the one the framework gives it: the name passed to `Call` or `Name`, the trimmed command line with its arguments quoted, the program line, the shell script, or `%T` of the job, such as `jobs.Digest`.

> [!NOTE]
> `Check` reports one problem per task: the first method that failed, such as `At` with a time it can't parse, `WithoutOverlappingFor` with a lifetime of zero, or `Command` with a line it can't split, then the task's kind and options, then the first field that doesn't parse, as the last method to write it left it. In the `At("nine")` example, `Cron` fails too, but `At` failed first. `HourlyAt(60).Hourly()` is not reported: `Hourly` writes the minute again.

> [!NOTE]
> A method that writes a number, such as `HourlyAt` or `MonthlyOn`, writes it as text and checks nothing, so `Check` finds the problem when it parses the fields. `Days()` and `DaysOfMonth()` with no arguments leave a field empty, so the expression has four fields.

> [!NOTE]
> Before it parses the fields, `Check` checks the task's kind and options, in this order: a function needs a name, only commands, programs, and shell scripts send output to a file, only jobs take `OnQueue` and `OnConnection`, a command can't be one of the scheduler's own, whose first word starts with `schedule:`, and a command must be one the application registers. The analyzer reports all but the last. It reports a kind check at the call that last wrote the name, the output, or the queue (else the connection), and the scheduler's command at `Command`. When a command isn't registered, `Check` fails with `the application has no command named` before it parses the fields, and the analyzer's report of a field is the problem `Check` gives once the command is registered.

The cases are in [`testdata/schedule/cron`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/schedule/cron/cron.go). The oracle runs each case on the framework and holds `Check`'s error to the report.

## When it stays silent

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
s.Call("report", run).Cron(expr)
```

</td>
<td>The expression isn't a constant.</td>
</tr>
<tr>
<td>

```go
schedule.New(schedule.Config{}).
	Command("emails:send").
	Cron("0 0 * * 8")
```

</td>
<td>The schedule isn't one a schedule function receives, so nothing shows that <code>laravel.New</code> checks it.</td>
</tr>
<tr>
<td>

```go
func register(s *schedule.Schedule) {
	s.Command("emails:send").Cron("0 0 * * 8")
}
```

</td>
<td>The function isn't shaped as a schedule function, so nothing shows that <code>laravel.New</code> checks <code>s</code>.</td>
</tr>
<tr>
<td>

```go
s.Call("report", func(ctx context.Context) error {
	s.Command("emails:send").Cron("0 0 * * 8")
	return nil
})
```

</td>
<td>The chain is in a closure, here the task's run function. <code>Check</code> runs once, before any task runs, so it never sees a task a closure adds later.</td>
</tr>
<tr>
<td>

```go
s.Call(name, run).HourlyAt(60)
```

</td>
<td>The message names the task, by a name that isn't a constant.</td>
</tr>
<tr>
<td>

```go
t := s.Call("report", run)
t.HourlyAt(60)
```

</td>
<td>The task is in a variable, which other code may configure.</td>
</tr>
<tr>
<td>

```go
s.Call("report", run).At(at).HourlyAt(60)
```

</td>
<td>An earlier time that isn't a constant may fail first, and <code>At</code> may write the minute that <code>HourlyAt</code> overwrites.</td>
</tr>
<tr>
<td>

```go
s.Command("reports:missing").Hourly()
```

</td>
<td><code>Check</code> fails on a command the application doesn't register, which the analyzer can't see.</td>
</tr>
<tr>
<td>

```go
s.Call("report", run).SendOutputTo(name)
```

</td>
<td>The output isn't a constant, so the analyzer can't tell whether the output check fails, or the checks after it.</td>
</tr>
<tr>
<td>

```go
s.Call("report", run).Cron("1/9223372036854775807 99 * * *")
```

</td>
<td>The minute's loop passes the largest int and panics with a runtime error, before the hour is read.</td>
</tr>
<tr>
<td>

```go
s.Call("report", run).YearlyOn(time.February, 30, "00:00")
```

</td>
<td>The fields parse; the task never runs, which is planned.</td>
</tr>
</tbody>
</table>

The cases are in [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/schedule/cron/unsure.go), [`receiver.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/schedule/cron/receiver.go), and [`later.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/schedule/cron/later.go), and the kinds and options in `Kinds` in [`cron.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/schedule/cron/cron.go).

## Ticks

The `schedule` analyzer also checks `laravel.Tick` literals. `laravel.New` joins the ticks that packages register with those of `Options.Ticks`, and a tick it rejects stops the application from booting. The analyzer reads the ticks of:

- a `laravel.Options` literal that a function returns, or that is given to `laravel.New` or `laravel.Run`,
- a call of `Registrar.Ticks` in a function or method shaped `func(*laravel.Registrar) error`, as `Package.Register` and `Options.Register` are. As in a schedule function, it doesn't read a closure inside one.

It can't see whether a function that returns options is the application's, whether its caller changes them, or whether a package is installed, so it takes the shape as the sign.

`flush` is a function, and `run`, `name`, `every`, and `more` are variables.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
func Options() laravel.Options {
	return laravel.Options{
		Ticks: []laravel.Tick{
			{Every: time.Second, Run: flush},
		},
	}
}
```

</td>
<td><code>the tick "" has no name: give it one, such as flush-view-counts</code></td>
</tr>
<tr>
<td>

```go
func Options() laravel.Options {
	return laravel.Options{
		Ticks: []laravel.Tick{
			{Name: "a", Every: time.Second, Run: flush},
			{Name: "a", Every: time.Minute, Run: flush},
		},
	}
}
```

</td>
<td><code>the tick "a" has the name of another tick: give each a name of its own</code></td>
</tr>
<tr>
<td>

```go
func Options() laravel.Options {
	return laravel.Options{
		Ticks: []laravel.Tick{
			{Name: "a", Every: time.Second},
		},
	}
}
```

</td>
<td><code>the tick "a" has no Run function</code></td>
</tr>
<tr>
<td>

```go
func Options() laravel.Options {
	return laravel.Options{
		Ticks: []laravel.Tick{
			{Name: "a", Run: flush},
		},
	}
}
```

</td>
<td><code>the tick "a" needs an interval longer than zero in Every</code></td>
</tr>
<tr>
<td>

```go
func Options() laravel.Options {
	return laravel.Options{
		Ticks: []laravel.Tick{
			{
				Name:   "a",
				Every:  time.Second,
				Jitter: time.Second,
				Run:    flush,
			},
		},
	}
}
```

</td>
<td><code>the tick "a" has a jitter of 1s, which must be shorter than its interval of 1s</code></td>
</tr>
<tr>
<td>

```go
func (Package) Register(app *laravel.Registrar) error {
	app.Ticks(laravel.Tick{Name: "a", Run: flush})
	return nil
}
```

</td>
<td><code>the tick "a" needs an interval longer than zero in Every</code></td>
</tr>
</tbody>
</table>

The report is `laravel.New`'s error without its `laravel: ` prefix. It is at the field that is wrong, or at the tick when the tick leaves the field out.

> [!NOTE]
> `laravel.New` reports one problem per tick, the first in the order of the table: the name, `Run`, `Every`, then `Jitter`. A negative `Jitter` has the last problem too. The analyzer reports a problem only when it can tell that every check before it passes. A name counts as taken even when its tick has another problem.

> [!NOTE]
> Names are compared across the whole application, but the analyzer reads one list at a time: one `Options.Ticks`, or one call of `Registrar.Ticks`. It doesn't report a name that two lists share. When a reported tick shares its name with a tick of an earlier list, `laravel.New` says that first, and the report is what it says once the name is changed.

### When it stays silent on a tick

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
func Options() laravel.Options {
	return laravel.Options{
		Ticks: []laravel.Tick{
			{Name: name, Every: time.Second},
		},
	}
}
```

</td>
<td>The message names the tick, by a name that isn't a constant.</td>
</tr>
<tr>
<td>

```go
func Options() laravel.Options {
	return laravel.Options{
		Ticks: []laravel.Tick{
			{Name: name, Every: time.Second, Run: flush},
			{Name: "a", Run: flush},
		},
	}
}
```

</td>
<td>The first tick may be named <code>a</code> too. Then the second's first problem is its name, not its interval.</td>
</tr>
<tr>
<td>

```go
func Options() laravel.Options {
	return laravel.Options{
		Ticks: []laravel.Tick{
			{Name: "a", Run: run},
		},
	}
}
```

</td>
<td><code>run</code> is a variable, which may be nil. Then the tick's first problem is that it has no <code>Run</code>.</td>
</tr>
<tr>
<td>

```go
func Options() laravel.Options {
	return laravel.Options{
		Ticks: []laravel.Tick{
			{Name: "a", Every: every, Jitter: -1, Run: flush},
		},
	}
}
```

</td>
<td>The interval isn't a constant. When it is zero, that is the first problem.</td>
</tr>
<tr>
<td>

```go
func Options() laravel.Options {
	o := laravel.Options{
		Ticks: []laravel.Tick{{Name: "a"}},
	}
	o.Ticks = nil
	return o
}
```

</td>
<td>The options are in a variable, which other code may change before <code>laravel.New</code> gets them. An assignment to <code>Ticks</code> isn't read either.</td>
</tr>
<tr>
<td>

```go
func Options() laravel.Options {
	return laravel.Options{
		Ticks: append([]laravel.Tick{
			{Name: "a"},
		}, more...),
	}
}
```

</td>
<td>The list is the result of a call.</td>
</tr>
<tr>
<td>

```go
func add(app *laravel.Registrar) {
	app.Ticks(laravel.Tick{Name: "a"})
}
```

</td>
<td>The function isn't shaped as a <code>Register</code> function, so nothing shows that <code>laravel.New</code> calls it.</td>
</tr>
</tbody>
</table>

A tick with an index, as in `1: {...}`, isn't read, and neither are the ticks that an index leaves out, which have no name. A `Run` that is a call, a conversion, or a generic function with its type argument, as `work[int]`, isn't read either.

The cases are in [`tick.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/schedule/tick/tick.go) and [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/schedule/tick/unsure.go).

## Concurrent tasks

The `schedule` analyzer also checks the calls of `go.laravel.com/task` that panic for their arguments. `task.Map` and `task.Each` need a limit of at least 1, and `task.First` needs at least one function.

`items` is a slice of ints, `double` and `show` are functions, and `limit` and `fns` are variables.

<table>
<thead>
<tr><th>Code</th><th>Report</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
task.Map(ctx, items, 0, double)
```

</td>
<td><code>task.Map: the limit is 0, but it must be at least 1, such as 5</code></td>
</tr>
<tr>
<td>

```go
task.Each(ctx, items, -1, show)
```

</td>
<td><code>task.Each: the limit is -1, but it must be at least 1, such as 5</code></td>
</tr>
<tr>
<td>

```go
task.First[int](ctx)
```

</td>
<td><code>task.First: pass at least one function</code></td>
</tr>
</tbody>
</table>

The report is the framework's whole panic message. It is at the limit, or at the call of `task.First`.

> [!NOTE]
> Each function checks this before anything else, so the call panics even when `items` is empty. The analyzer reports it wherever the call is, also in code that never runs, or that recovers from the panic.

### When it stays silent on a call

<table>
<thead>
<tr><th>Code</th><th>Why it isn't checked</th></tr>
</thead>
<tbody>
<tr>
<td>

```go
task.Map(ctx, items, limit, double)
```

</td>
<td>The limit isn't a constant.</td>
</tr>
<tr>
<td>

```go
each := task.Each[int]
each(ctx, items, 0, show)
```

</td>
<td>The call is through a variable, which may hold any function.</td>
</tr>
<tr>
<td>

```go
task.First(ctx, fns...)
```

</td>
<td>The functions are in a slice, which may be empty. The analyzer doesn't read the slice, even when it is <code>nil</code> or an empty literal.</td>
</tr>
</tbody>
</table>

A call whose arguments are one call of several results, as in `task.Map(args())`, isn't read either.

The cases are in [`task.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/schedule/task/task.go), [`imports.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/schedule/task/imports.go), and [`unsure.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/schedule/task/unsure.go).

## How it is checked

| Check | What it shows |
| --- | --- |
| [Fixtures](https://github.com/mpyw/laravel-go-lint/tree/main/testdata/schedule) | The oracle runs each case of [`cron.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/schedule/cron/cron.go) against the framework. Each report must be the error `Check` gives, word for word. It builds an application of each case of [`tick.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/schedule/tick/tick.go) but the one of `laravel.Run`, and the reports must be the errors `laravel.New` gives its ticks. It calls each case of [`task.go`](https://github.com/mpyw/laravel-go-lint/blob/main/testdata/schedule/task/task.go), and each report must be the panic. |
| [Lean proofs](https://github.com/mpyw/laravel-go-lint/tree/main/proof/LaravelGoLint/Schedule) | A port of the analyzer reports a problem only when a port of the framework gives it (`Analyze.sound`), for any registry when the problem is the task's kind or options (`Analyze.sound_task`). When every argument is read, it reports every one (`Analyze.complete`). Each guard that keeps it silent has a theorem that shows the guard is needed. For ticks, a report is right when no other list has the tick's name (`Tick.sound`), and when every value is read, every problem is reported (`Tick.complete`). |
| [Lean diff test](https://github.com/mpyw/laravel-go-lint/blob/main/internal/schedule/chain/lean_test.go) | The analyzer and the Lean port of the analyzer give the same reports on 3,000 generated chains, and on [3,000 generated lists of ticks](https://github.com/mpyw/laravel-go-lint/blob/main/internal/schedule/tick/lean_test.go). |
| [Runtime oracle](https://github.com/mpyw/laravel-go-lint/blob/main/internal/schedule/chain/runtime_oracle_test.go) | The framework's `Check` and the Lean port of the framework give the same message on 5,000 generated chains, and `laravel.New` and the port of `checkTicks` the same messages on [1,500 generated lists of ticks](https://github.com/mpyw/laravel-go-lint/blob/main/internal/schedule/tick/runtime_oracle_test.go). |
| Source tests | The messages, the ranges and names of the fields, the list of `Task` methods, and the conditions that `task.Map`, `task.Each`, and `task.First` open with are read from the framework's source. |
| [Controls](https://github.com/mpyw/laravel-go-lint/blob/main/scripts/controls.sh) | Each check above fails when a known bug is put in. |

The invariants are in [`INVARIANTS.md`](https://github.com/mpyw/laravel-go-lint/blob/main/proof/INVARIANTS.md), family T.

## What is still planned

- `process.Run` or `Start` given a whole command line as the program
- A schedule whose fields never match a day, such as February 30
- `laravel.Once` or `OnceFor` built and called in one expression

The plan is in [mpyw/laravel-go-lint#13](https://github.com/mpyw/laravel-go-lint/issues/13), which lists every planned check, in order of value.

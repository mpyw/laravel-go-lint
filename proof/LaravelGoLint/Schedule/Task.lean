import LaravelGoLint.Schedule.Cron
import LaravelGoLint.Schedule.Time

/-!
# The framework's tasks

A port of what `go.laravel.com/schedule` v0.3.0 does to a task between
the call that makes it and `Schedule.Check`: the constructors
(`schedule/schedule.go:128-198`), every method of `*Task` that writes
what `Task.check` reads (`schedule/task.go`, `schedule/frequencies.go`),
and `Task.check` itself (`schedule/task.go:266-291`).

A `Chain` is a constructor and the methods called on its result, in
order. The model's arguments are `A`-wrapped: `Chain Id` holds every
value, as the program runs it, and `Chain Option` the analyzer's view,
where `none` is an argument it can't read. `run` and `runtime` take a
`Chain Id`.

`runtime` takes two parameters the program decides elsewhere, which are
free here:

- `cls`, `unicode.IsLetter(r) || unicode.IsDigit(r)`, which `quoted`
  reads to name a task. The analyzer names a task only from ASCII
  arguments, where `Analyze.sound` needs `cls` to agree with ASCII
  (`Analyze.AsciiAgrees`).
- `commands`, the application's console commands. `Analyze.sound`
  holds for every `commands` that holds the command a command task runs,
  and `Analyze.registry_needed` shows a list that doesn't.
-/

namespace LaravelGoLint.Schedule

/-- What a task runs (`schedule/task.go:15-23`). -/
inductive Kind where
  | func | command | program | shell | job
  deriving DecidableEq, Repr

/-- Why a task is invalid: the first `fail` (`schedule/task.go:76-82`).
`ours` are the problems this area reports. The rest are the framework's
other words, which `Analyze` stays silent on. -/
inductive Invalid where
  | ours (p : Problem)
  /-- `"the overlap lock needs a lifetime longer than zero, but it was
  given %s"` (`schedule/task.go:149`), with the nanoseconds. -/
  | overlap (d : Int)
  /-- `"the command line %q %v"` (`schedule/schedule.go:152`). -/
  | line (line : Str)
  /-- `"the command line is empty"` (`schedule/schedule.go:154`). -/
  | emptyLine
  deriving DecidableEq, Repr

/-- The part of a `Task` that `check` reads. -/
structure Task where
  kind : Kind
  name : Str
  command : Str
  output : Str
  queue : Str
  connection : Str
  fields : List Str
  invalid : Option Invalid

/-- `newTask` (`schedule/task.go:72-74`). -/
def newTask (kind : Kind) (name : Str) : Task :=
  { kind, name, command := [], output := [], queue := [], connection := [],
    fields := [['*'], ['*'], ['*'], ['*'], ['*']], invalid := none }

namespace Task

/-- `fail` keeps the first problem (`schedule/task.go:76-82`). -/
def fail (t : Task) (i : Invalid) : Task :=
  if t.invalid.isSome then t else { t with invalid := some i }

/-- `set` (`schedule/frequencies.go:17-21`). -/
def set (t : Task) (i : Nat) (v : Str) : Task := { t with fields := t.fields.set i v }

end Task

/-- `list` (`schedule/frequencies.go:23-30`): the values with `strconv.Itoa`,
between commas. -/
def list (vs : List Int) : Str := join [','] (vs.map itoa)

/-- `split` (`schedule/schedule.go:231-287`), from its state: the words
so far, reversed, the word so far, reversed, whether a word started, the
open quote, and whether a backslash came last. None is the error
`"has an unmatched quote or escape"`. -/
def splitFrom (words : List Str) (word : Str) (inWord : Bool) (quote : Option Char) (escaped : Bool) :
    Str → Option (List Str)
  | [] =>
    if quote.isSome || escaped then none
    else some (if inWord then (word.reverse :: words).reverse else words.reverse)
  | r :: rs =>
    if escaped then
      let word := if quote = some '"' && !("$`\"\\\n".toList.contains r) then '\\' :: word else word
      splitFrom words (r :: word) inWord quote false rs
    else if quote = some '\'' then
      if r = '\'' then splitFrom words word inWord none false rs
      else splitFrom words (r :: word) inWord quote false rs
    else if quote = some '"' then
      if r = '"' then splitFrom words word inWord none false rs
      else if r = '\\' then splitFrom words word inWord quote true rs
      else splitFrom words (r :: word) inWord quote false rs
    else if r = '\\' then splitFrom words word true quote true rs
    else if r = '\'' || r = '"' then splitFrom words word true (some r) false rs
    else if isSpace r then
      if inWord then splitFrom (word.reverse :: words) [] false quote false rs
      else splitFrom words word inWord quote false rs
    else if r = '#' && !inWord then some words.reverse
    else splitFrom words (r :: word) true quote false rs

/-- `split`: a command line's words, as a POSIX shell splits it. -/
def split (line : Str) : Option (List Str) := splitFrom [] [] false none false line

/-- `quoted` (`schedule/schedule.go:290-303`) of one argument, where
`cls r` is `unicode.IsLetter(r) || unicode.IsDigit(r)`. -/
def quoted (cls : Char → Bool) (arg : Str) : Str :=
  if arg ≠ [] ∧ arg.all (fun r => cls r || "-_./:=,@%+".toList.contains r) then arg
  else ['\''] ++ join "'\\''".toList (arg.splitOn '\'') ++ ['\'']

/-- How a task is made, with its arguments. -/
inductive Ctor (A : Type → Type) where
  /-- `Schedule.Call(name, run)`. -/
  | call (name : A Str)
  /-- `Schedule.Command(line, args...)`. -/
  | command (line : A Str) (args : A (List Str))
  /-- `Schedule.Exec(program, args...)`. -/
  | exec (program : A Str) (args : A (List Str))
  /-- `Schedule.Shell(script)`. -/
  | shell (script : A Str)
  /-- `Schedule.Job(job)`, with `%T` of `job`. -/
  | job (type : A Str)

/-- The task a constructor makes (`schedule/schedule.go:128-198`). -/
def Ctor.task (cls : Char → Bool) : Ctor Id → Task
  | .call name => newTask .func name
  | .command line args =>
    let line := trimSpace line
    let t := newTask .command line
    let t := match split line with
      | none => t.fail (.line line)
      | some [] => t.fail .emptyLine
      | some (w :: _) => { t with command := w }
    if args.isEmpty then t
    else { t with name := trimSpace (line ++ [' '] ++ join [' '] (args.map (quoted cls))) }
  | .exec program args =>
    { newTask .program (join [' '] ((program :: args).map (quoted cls))) with command := program }
  | .shell script => { newTask .shell script with command := script }
  | .job type => newTask .job type

/-- The methods of `*Task` that take no argument, or none that `check`
reads. `inert` is every one that writes nothing `check` reads:
`Blocking`, `OnOneRunner`, `Environments`, `When`, `Skip`, `Before`,
`After`, `OnSuccess`, and `OnFailure`. -/
inductive Plain where
  | everyMinute | everySecond | everyTwoSeconds | everyFiveSeconds | everyTenSeconds
  | everyFifteenSeconds | everyTwentySeconds | everyThirtySeconds
  | everyTwoMinutes | everyThreeMinutes | everyFourMinutes | everyFiveMinutes
  | everyTenMinutes | everyFifteenMinutes | everyThirtyMinutes
  | hourly | everyTwoHours | everyThreeHours | everyFourHours | everySixHours
  | daily | weekly | weekdays | weekends
  | mondays | tuesdays | wednesdays | thursdays | fridays | saturdays | sundays
  | monthly | quarterly | yearly
  | withoutOverlapping
  | inert
  deriving DecidableEq, Repr

/-- A method of `*Task` with its arguments. -/
inductive Method (A : Type → Type) where
  | name (s : A Str)
  | onQueue (s : A Str)
  | onConnection (s : A Str)
  | sendOutputTo (s : A Str)
  | appendOutputTo (s : A Str)
  /-- `WithoutOverlappingFor(d)`, in nanoseconds. -/
  | withoutOverlappingFor (d : A Int)
  | between (a b : A Str)
  | unlessBetween (a b : A Str)
  | cron (e : A Str)
  | atTime (s : A Str)
  | dailyAt (s : A Str)
  | hourlyAt (m : A Int)
  | twiceDaily (a b : A Int)
  | twiceDailyAt (a b m : A Int)
  | weeklyOn (d : A Int) (s : A Str)
  | days (ds : A (List Int))
  | monthlyOn (d : A Int) (s : A Str)
  | daysOfMonth (ds : A (List Int))
  | twiceMonthly (a b : A Int) (s : A Str)
  | lastDayOfMonth (s : A Str)
  | quarterlyOn (d : A Int) (s : A Str)
  | yearlyOn (m d : A Int) (s : A Str)
  | plain (p : Plain)

/-- A constructor and the methods called on what it returns. -/
structure Chain (A : Type → Type) where
  ctor : Ctor A
  methods : List (Method A)

namespace Task

/-- `At` (`schedule/frequencies.go:135-142`). -/
def atTime (t : Task) (s : Str) : Task :=
  match parseTime s with
  | none => t.fail (.ours (.time s))
  | some m => (t.set 0 (itoa ↑(m % 60))).set 1 (itoa ↑(m / 60))

/-- `Daily` (`:128`). -/
def daily (t : Task) : Task := t.atTime "00:00".toList

/-- `Days` (`:160-162`). -/
def days (t : Task) (ds : List Int) : Task := t.set 4 (list ds)

/-- `MonthlyOn` (`:196-198`). -/
def monthlyOn (t : Task) (d : Int) (s : Str) : Task := (t.set 2 (itoa d)).atTime s

/-- `DaysOfMonth` (`:202-204`). -/
def daysOfMonth (t : Task) (ds : List Int) : Task := t.daily.set 2 (list ds)

/-- `QuarterlyOn` (`:224-226`). -/
def quarterlyOn (t : Task) (d : Int) (s : Str) : Task := (t.monthlyOn d s).set 3 "1,4,7,10".toList

/-- `YearlyOn` (`:233-235`). -/
def yearlyOn (t : Task) (m d : Int) (s : Str) : Task := (t.monthlyOn d s).set 3 (itoa m)

/-- `HourlyAt` (`:107-109`). -/
def hourlyAt (t : Task) (m : Int) : Task := (t.set 0 (itoa m)).set 1 ['*']

/-- `everyHours` (`:123-125`). -/
def everyHours (t : Task) (h : Int) : Task := (t.set 0 ['0']).set 1 (['*', '/'] ++ itoa h)

/-- `TwiceDailyAt` (`:148-150`). -/
def twiceDailyAt (t : Task) (a b m : Int) : Task := (t.set 0 (itoa m)).set 1 (list [a, b])

/-- `window` (`schedule/task.go:177-189`): the start's problem, else the
end's. -/
def window (t : Task) (a b : Str) : Task :=
  match parseTime a with
  | none => t.fail (.ours (.time a))
  | some _ =>
    match parseTime b with
    | none => t.fail (.ours (.time b))
    | some _ => t

/-- `WithoutOverlappingFor` (`schedule/task.go:147-154`). -/
def withoutOverlappingFor (t : Task) (d : Int) : Task :=
  if d ≤ 0 then t.fail (.overlap d) else t

/-- A method without arguments (`schedule/frequencies.go`). Each calls the
others as the framework's does: `Weekly` is `Daily().Sundays()`. -/
def plain (t : Task) : Plain → Task
  | .everyMinute => t.set 0 ['*']
  -- repeatEvery (`:75-79`) sets the repeat, then calls EveryMinute.
  | .everySecond | .everyTwoSeconds | .everyFiveSeconds | .everyTenSeconds
  | .everyFifteenSeconds | .everyTwentySeconds | .everyThirtySeconds => t.set 0 ['*']
  | .everyTwoMinutes => t.set 0 "*/2".toList
  | .everyThreeMinutes => t.set 0 "*/3".toList
  | .everyFourMinutes => t.set 0 "*/4".toList
  | .everyFiveMinutes => t.set 0 "*/5".toList
  | .everyTenMinutes => t.set 0 "*/10".toList
  | .everyFifteenMinutes => t.set 0 "*/15".toList
  | .everyThirtyMinutes => t.set 0 "*/30".toList
  | .hourly => t.hourlyAt 0
  | .everyTwoHours => t.everyHours 2
  | .everyThreeHours => t.everyHours 3
  | .everyFourHours => t.everyHours 4
  | .everySixHours => t.everyHours 6
  | .daily => t.daily
  | .weekly => t.daily.days [0]
  | .weekdays => t.set 4 "1-5".toList
  | .weekends => t.set 4 "0,6".toList
  -- time.Sunday is 0, through time.Saturday, 6.
  | .mondays => t.days [1]
  | .tuesdays => t.days [2]
  | .wednesdays => t.days [3]
  | .thursdays => t.days [4]
  | .fridays => t.days [5]
  | .saturdays => t.days [6]
  | .sundays => t.days [0]
  | .monthly => t.monthlyOn 1 "00:00".toList
  | .quarterly => t.quarterlyOn 1 "00:00".toList
  | .yearly => t.yearlyOn 1 1 "00:00".toList
  -- WithoutOverlappingFor(24 * time.Hour) (`schedule/task.go:138-140`).
  | .withoutOverlapping => t.withoutOverlappingFor (24 * 3600 * 1000000000)
  | .inert => t

/-- What a method does to the task. -/
def apply (t : Task) : Method Id → Task
  | .name s => { t with name := s }
  | .onQueue s => { t with queue := s }
  | .onConnection s => { t with connection := s }
  | .sendOutputTo s | .appendOutputTo s => { t with output := s }
  | .withoutOverlappingFor d => t.withoutOverlappingFor d
  | .between a b | .unlessBetween a b => t.window a b
  -- Cron (`schedule/frequencies.go:37-45`) copies splitFields' five.
  | .cron e =>
    match fieldsOf e with
    | [a, b, c, d, f] => { t with fields := [a, b, c, d, f] }
    | _ => t.fail (.ours (.fields e))
  | .atTime s | .dailyAt s => t.atTime s
  | .hourlyAt m => t.hourlyAt m
  | .twiceDaily a b => t.twiceDailyAt a b 0
  | .twiceDailyAt a b m => t.twiceDailyAt a b m
  | .weeklyOn d s => (t.days [d]).atTime s
  | .days ds => t.days ds
  | .monthlyOn d s => t.monthlyOn d s
  | .daysOfMonth ds => t.daysOfMonth ds
  | .twiceMonthly a b s => (t.daysOfMonth [a, b]).atTime s
  | .lastDayOfMonth s => (t.set 2 ['L']).atTime s
  | .quarterlyOn d s => t.quarterlyOn d s
  | .yearlyOn m d s => t.yearlyOn m d s
  | .plain p => t.plain p

end Task

/-- What the framework reports that this area doesn't: the other
`Invalid`s, and `check`'s kind checks (`schedule/task.go:270-279`). -/
inductive Other where
  | invalid (i : Invalid)
  /-- `"a function needs a name"`. -/
  | needsName
  /-- `"only commands, programs, and shell commands have output to send to a file: log from a function or job instead"`. -/
  | output
  /-- `"OnQueue and OnConnection only apply to jobs scheduled with Schedule.Job"`. -/
  | queue
  /-- `"the scheduler's commands can't be scheduled"`. -/
  | scheduler
  /-- `"the application has no command named %s"`. -/
  | noCommand (command : Str)
  deriving DecidableEq, Repr

/-- What `Task.check` gives. -/
inductive Result where
  | ok
  /-- `"schedule: the task %s: %s"` with a problem of this area. -/
  | ours (name : Str) (p : Problem)
  /-- The same, with another problem. -/
  | other (name : Str) (o : Other)
  /-- A run-time panic, from `fill`. -/
  | panic
  deriving DecidableEq, Repr

/-- `Task.check` (`schedule/task.go:266-291`): the kept problem, the kind
checks, then the cron expression, joined from the fields
(`schedule/task.go:293-295`). -/
def Task.check (commands : List Str) (t : Task) : Result :=
  match t.invalid with
  | some (.ours p) => .ours t.name p
  | some i => .other t.name (.invalid i)
  | none =>
    if t.kind = .func ∧ t.name = [] then .other t.name .needsName
    else if (t.kind = .func ∨ t.kind = .job) ∧ t.output ≠ [] then .other t.name .output
    else if t.kind ≠ .job ∧ (t.queue ≠ [] ∨ t.connection ≠ []) then .other t.name .queue
    else if t.kind = .command ∧ "schedule:".toList.isPrefixOf t.command then .other t.name .scheduler
    else if t.kind = .command ∧ t.command ∉ commands then .other t.name (.noCommand t.command)
    else match parseExpr (join [' '] t.fields) with
      | .ok _ => .ok
      | .problem p => .ours t.name p
      | .panic => .panic

/-- The task a chain leaves. -/
def run (cls : Char → Bool) (c : Chain Id) : Task := c.methods.foldl Task.apply (c.ctor.task cls)

/-- What `Schedule.Check` says of the task a chain makes, when the chain
is all the program does to it. -/
def runtime (cls : Char → Bool) (commands : List Str) (c : Chain Id) : Result :=
  (run cls c).check commands

end LaravelGoLint.Schedule

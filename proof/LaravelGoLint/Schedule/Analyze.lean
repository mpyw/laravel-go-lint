import LaravelGoLint.Schedule.Task

/-!
# The analyzer's side

A port of `internal/schedule/chain`: what the `schedule` analyzer reads of
a chain such as `s.Command("emails:send").Cron("0 0 * * 8")`, which is a
statement of its own, so the chain is all the program does to the task.

The analyzer replays the chain from its constructor, as a table of
operations per method (`ops`), not as the framework's methods call each
other. It tracks what it can't read: an argument that isn't a constant
is `none`, and so is every field it writes. It validates the five fields
without building their sets (`checkField`), and reports at the call that
wrote the field, or that failed.

It reports a problem only when it knows it is `check`'s:

- the first `fail` is known: a time, `Cron`'s field count, an overlap
  lock that isn't positive, or the command line's, and no earlier method
  may have failed with an argument it can't read;
- or no method failed, and the first of the kind checks that fails is
  known, with every check before it known to pass (`kindTests`);
- or no method failed, the kind checks pass, it knows every field, and
  the joined expression has a problem before any item panics.

`sound` says the report is what `Schedule.Check` says of the task, for
every value of the arguments it can't read, and, for a problem of the
joined expression, every application whose commands hold the task's
command; every other problem comes before the registry check, so it
holds for every application. `complete` says that when it reads every
argument, it reports every problem of this area that `Check` gives.
-/

namespace LaravelGoLint.Schedule.Analyze

open LaravelGoLint.Schedule

/-- `unicode.IsLetter(r) || unicode.IsDigit(r)` on ASCII, which is all the
analyzer names a task from. -/
def asciiCls (c : Char) : Bool := c.isAlpha || c.isDigit

/-- Whether every rune is ASCII. -/
def isAscii (s : Str) : Bool := s.all (·.toNat < 128)

/-- A field's text as the analyzer knows it, and the call that wrote it:
0 for the constructor, `i` for the chain's `i`th method. -/
structure Val where
  text : Option Str
  call : Nat

/-- The first `fail` as the analyzer knows it. -/
inductive Fail where
  /-- No method failed. -/
  | none
  /-- The first fail is `p`, at the call `call`. -/
  | ours (p : Problem) (call : Nat)
  /-- A method or the constructor may have failed, with an argument the
  analyzer can't read. -/
  | silent

/-- What the analyzer knows of the task, with the call that last wrote
the name, the output, the queue, and the connection, where a kind check
on them reports. -/
structure State where
  kind : Kind
  command : Option Str
  fields : List Val
  fail : Fail
  name : Option Str
  output : Option Str
  queue : Option Str
  connection : Option Str
  nameAt : Nat
  outputAt : Nat
  queueAt : Nat
  connectionAt : Nat

/-- One step of a method, in the analyzer's table. -/
inductive Op where
  /-- Write a field. -/
  | set (i : Nat) (v : Option Str)
  /-- Parse a time, fail on it, and with `writes` write its minute and
  hour. -/
  | time (s : Option Str) (writes : Bool)
  /-- `Cron`: five fields, or fail. -/
  | cron (e : Option Str)
  /-- `WithoutOverlappingFor`: fail on a lifetime that isn't positive. -/
  | overlap (d : Option Int)
  | name (s : Option Str)
  | output (s : Option Str)
  | queue (s : Option Str)
  | connection (s : Option Str)

/-- The writes of the methods without arguments. -/
def plainWrites : Plain → List (Nat × Str)
  | .everyMinute | .everySecond | .everyTwoSeconds | .everyFiveSeconds | .everyTenSeconds
  | .everyFifteenSeconds | .everyTwentySeconds | .everyThirtySeconds => [(0, ['*'])]
  | .everyTwoMinutes => [(0, "*/2".toList)]
  | .everyThreeMinutes => [(0, "*/3".toList)]
  | .everyFourMinutes => [(0, "*/4".toList)]
  | .everyFiveMinutes => [(0, "*/5".toList)]
  | .everyTenMinutes => [(0, "*/10".toList)]
  | .everyFifteenMinutes => [(0, "*/15".toList)]
  | .everyThirtyMinutes => [(0, "*/30".toList)]
  | .hourly => [(0, ['0']), (1, ['*'])]
  | .everyTwoHours => [(0, ['0']), (1, "*/2".toList)]
  | .everyThreeHours => [(0, ['0']), (1, "*/3".toList)]
  | .everyFourHours => [(0, ['0']), (1, "*/4".toList)]
  | .everySixHours => [(0, ['0']), (1, "*/6".toList)]
  | .daily => [(0, ['0']), (1, ['0'])]
  | .weekly => [(0, ['0']), (1, ['0']), (4, ['0'])]
  | .weekdays => [(4, "1-5".toList)]
  | .weekends => [(4, "0,6".toList)]
  | .mondays => [(4, ['1'])]
  | .tuesdays => [(4, ['2'])]
  | .wednesdays => [(4, ['3'])]
  | .thursdays => [(4, ['4'])]
  | .fridays => [(4, ['5'])]
  | .saturdays => [(4, ['6'])]
  | .sundays => [(4, ['0'])]
  | .monthly => [(2, ['1']), (0, ['0']), (1, ['0'])]
  | .quarterly => [(2, ['1']), (0, ['0']), (1, ['0']), (3, "1,4,7,10".toList)]
  | .yearly => [(2, ['1']), (0, ['0']), (1, ['0']), (3, ['1'])]
  | .withoutOverlapping | .inert => []

/-- `strconv.Itoa` of a value the analyzer may not know. -/
def itoaO (n : Option Int) : Option Str := n.map itoa

/-- `list` of values the analyzer may not know. -/
def listO (ns : Option (List Int)) : Option Str := ns.map list

/-- Two values, as a list. -/
def pair (a b : Option Int) : Option (List Int) :=
  match a, b with
  | some a, some b => some [a, b]
  | _, _ => none

/-- Each method's steps, in the analyzer's table. -/
def ops : Method Option → List Op
  | .name s => [.name s]
  | .onQueue s => [.queue s]
  | .onConnection s => [.connection s]
  | .sendOutputTo s | .appendOutputTo s => [.output s]
  | .withoutOverlappingFor d => [.overlap d]
  | .between a b | .unlessBetween a b => [.time a false, .time b false]
  | .cron e => [.cron e]
  | .atTime s | .dailyAt s => [.time s true]
  | .hourlyAt m => [.set 0 (itoaO m), .set 1 (some ['*'])]
  | .twiceDaily a b => [.set 0 (some ['0']), .set 1 (listO (pair a b))]
  | .twiceDailyAt a b m => [.set 0 (itoaO m), .set 1 (listO (pair a b))]
  | .weeklyOn d s => [.set 4 (listO (d.map ([·]))), .time s true]
  | .days ds => [.set 4 (listO ds)]
  | .monthlyOn d s => [.set 2 (itoaO d), .time s true]
  | .daysOfMonth ds => [.set 0 (some ['0']), .set 1 (some ['0']), .set 2 (listO ds)]
  | .twiceMonthly a b s =>
    [.set 0 (some ['0']), .set 1 (some ['0']), .set 2 (listO (pair a b)), .time s true]
  | .lastDayOfMonth s => [.set 2 (some ['L']), .time s true]
  | .quarterlyOn d s => [.set 2 (itoaO d), .time s true, .set 3 (some "1,4,7,10".toList)]
  | .yearlyOn m d s => [.set 2 (itoaO d), .time s true, .set 3 (itoaO m)]
  | .plain p => (plainWrites p).map fun (i, v) => .set i (some v)

namespace State

/-- Fail, unless a method failed before. -/
def failWith (st : State) (f : Fail) : State :=
  match st.fail with
  | .none => { st with fail := f }
  | _ => st

/-- Write a field. -/
def write (st : State) (i : Nat) (v : Val) : State := { st with fields := st.fields.set i v }

/-- One step, by the call `call`. -/
def step (call : Nat) (st : State) : Op → State
  | .set i v => st.write i ⟨v, call⟩
  | .time none w =>
    let st := st.failWith .silent
    if w then (st.write 0 ⟨none, call⟩).write 1 ⟨none, call⟩ else st
  | .time (some s) w =>
    match parseTime s with
    | none => st.failWith (.ours (.time s) call)
    | some m =>
      if w then (st.write 0 ⟨some (itoa ↑(m % 60)), call⟩).write 1 ⟨some (itoa ↑(m / 60)), call⟩ else st
  | .cron none => { st.failWith .silent with fields := List.replicate 5 ⟨none, call⟩ }
  | .cron (some e) =>
    match fieldsOf e with
    | [a, b, c, d, f] => { st with fields := [a, b, c, d, f].map fun x => ⟨some x, call⟩ }
    | _ => st.failWith (.ours (.fields e) call)
  | .overlap none => st.failWith .silent
  | .overlap (some d) => if d ≤ 0 then st.failWith (.ours (.overlap d) call) else st
  | .name s => { st with name := s, nameAt := call }
  | .output s => { st with output := s, outputAt := call }
  | .queue s => { st with queue := s, queueAt := call }
  | .connection s => { st with connection := s, connectionAt := call }

end State

/-- A task the constructor makes, as the analyzer knows it. -/
def fresh (kind : Kind) (name : Option Str) : State :=
  { kind, command := none, fields := List.replicate 5 ⟨some ['*'], 0⟩, fail := .none, name,
    output := some [], queue := some [], connection := some [],
    nameAt := 0, outputAt := 0, queueAt := 0, connectionAt := 0 }

/-- `quoted` of known ASCII arguments, joined: none when one isn't known
or isn't ASCII. -/
def quotedAll (args : Option (List Str)) : Option Str :=
  match args with
  | some args => if args.all isAscii then some (join [' '] (args.map (quoted asciiCls))) else none
  | none => none

/-- What the analyzer knows of the task its constructor makes. A command
line it can't read may fail, and one it reads fails as the framework's
`Command` does, at call 0. -/
def start : Ctor Option → State
  | .call name => fresh .func name
  | .command none _ => { fresh .command none with fail := .silent }
  | .command (some line) args =>
    let line := trimSpace line
    let name := match args with
      | some [] => some line
      | args => (quotedAll args).map fun q => trimSpace (line ++ [' '] ++ q)
    match split line with
    | some (w :: _) => { fresh .command name with command := some w }
    | some [] => { fresh .command name with fail := .ours .emptyLine 0 }
    | none => { fresh .command name with fail := .ours (.line line) 0 }
  | .exec program args =>
    let name := match program, args with
      | some p, some as => quotedAll (some (p :: as))
      | _, _ => none
    fresh .program name
  | .shell script => fresh .shell script
  | .job type => fresh .job type

/-- The state after the chain. -/
def replay (c : Chain Option) : State :=
  ((c.methods.zip (List.range' 1 c.methods.length)).foldl
    (fun st (m, i) => (ops m).foldl (State.step i) st) (start c.ctor))

/-- How the analyzer's validation of a field ends. -/
inductive Check where
  | ok
  | error (e : FieldError)
  /-- The framework panics before any later problem. -/
  | panic
  deriving DecidableEq, Repr

/-- The analyzer's `value`: a name, or a number from `min` to `max`. -/
def value (f : Field) (text : Str) : Option Nat :=
  match f.names.findIdx? (equalFold text) with
  | some i => some (i + f.min)
  | none =>
    match atoi text with
    | some n => if f.min ≤ n ∧ n ≤ f.max then some n.toNat else none
    | none => none

/-- The low end of an item's span, once its values are checked. -/
def low (f : Field) (span : Str) : Except FieldError Nat :=
  if span = ['*'] then .ok f.min
  else match cut '-' span with
    | (fr, to, true) =>
      match value f fr, value f to with
      | none, _ => .error (.value fr)
      | some _, none => .error (.value to)
      | some l, some h => if l > h then .error (.backward span) else .ok l
    | (_, _, false) =>
      match value f span with
      | none => .error (.value span)
      | some l => .ok l

/-- One item: its step, then its span. The framework panics once
`low + step` passes `maxInt` (`fill`). -/
def item (f : Field) (it : Str) : Check :=
  let (span, stepText, stepped) := cut '/' it
  let step : Option Int := if stepped then (atoi stepText).filter (1 ≤ ·) else some 1
  match step with
  | none => .error (.step stepText)
  | some step =>
    match low f span with
    | .error e => .error e
    | .ok l => if l + step > maxInt then .panic else .ok

/-- A field: its items in order, up to the first that isn't ok. -/
def checkField (f : Field) (part : Str) : Check :=
  (part.splitOn ',').foldl (fun c it => match c with | .ok => item f it | c => c) .ok

/-- The day field without its `L` items, as `withoutLast` leaves it. -/
def dropL (part : Str) : Str := join [','] ((part.splitOn ',').filter fun i => !equalFold i ['L'])

/-- The field at `i`, with the day field's `L` items left out. -/
def checkAt (i : Nat) (part : Str) : Check :=
  if i = 2 then (if dropL part = [] then .ok else checkField (fieldAt 2) (dropL part))
  else checkField (fieldAt i) part

/-- The first field, from `start`, whose check isn't ok. -/
def firstBad (start : Nat) : List Str → Option (Nat × Check)
  | [] => none
  | t :: ts => if checkAt start t = .ok then firstBad (start + 1) ts else some (start, checkAt start t)

/-- Whether a text the analyzer may not know is not empty. -/
def nonEmpty (s : Option Str) : Option Bool := s.map (· != [])

/-- `a || b` of tests the analyzer may not know: true when either is
known true, false when both are known false. -/
def orO : Option Bool → Option Bool → Option Bool
  | some true, _ | _, some true => some true
  | some false, some false => some false
  | _, _ => none

/-- `check`'s kind checks, in order (`schedule/task.go:270-277`), all
but the command registry, as far as the analyzer knows: each is the call
to report at, the problem, and whether the check fails, or `none` when
it can't tell. `n` is the task's name. A function's name is reported at
the call that last named it, the output at the call that last wrote it,
the queue's check at the call that wrote a queue that isn't empty, else
the connection's, and the scheduler's command at the constructor. -/
def kindTests (st : State) (n : Str) : List (Nat × Problem × Option Bool) :=
  [(st.nameAt, .needsName, some (st.kind == .func && n == [])),
   (st.outputAt, .output, if st.kind == .func || st.kind == .job then nonEmpty st.output else some false),
   (if st.queue.any (· != []) then st.queueAt else st.connectionAt, .queue,
     if st.kind != .job then orO (nonEmpty st.queue) (nonEmpty st.connection) else some false),
   (0, .scheduler, if st.kind == .command then st.command.map ("schedule:".toList.isPrefixOf ·) else some false)]

/-- What the kind checks give, as far as the analyzer knows. -/
inductive Kinds where
  /-- Every check passes. -/
  | pass
  /-- The first check that fails gives `p`, reported at `call`. -/
  | fail (call : Nat) (p : Problem)
  /-- A check it can't tell comes before any it knows fails. -/
  | unsure

/-- The first test that fails, unless one it can't tell comes first. -/
def firstKind : List (Nat × Problem × Option Bool) → Kinds
  | [] => .pass
  | (c, p, some true) :: _ => .fail c p
  | (_, _, some false) :: ts => firstKind ts
  | (_, _, none) :: _ => .unsure

/-- The report: the call, the task's name, and the problem. -/
def report (st : State) : Option (Nat × Str × Problem) :=
  match st.name with
  | none => none
  | some n =>
    match st.fail with
    | .silent => none
    | .ours p call => some (call, n, p)
    | .none =>
      match firstKind (kindTests st n) with
      | .unsure => none
      | .fail call p => some (call, n, p)
      | .pass =>
        match st.fields.mapM (·.text) with
          | none => none
          | some texts =>
            let expr := join [' '] texts
            match texts.findIdx? (· = []) with
            | some j => some ((st.fields.getD j ⟨none, 0⟩).call, n, .fields expr)
            | none =>
              match firstBad 0 texts with
              | some (j, .error e) => some ((st.fields.getD j ⟨none, 0⟩).call, n, .cron expr j e)
              | _ => none

/-- The analyzer's report on a chain. -/
def analyze (c : Chain Option) : Option (Nat × Str × Problem) := report (replay c)

end LaravelGoLint.Schedule.Analyze

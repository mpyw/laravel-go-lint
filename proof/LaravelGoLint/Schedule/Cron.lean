import LaravelGoLint.Schedule.Text

/-!
# The framework's cron parser

A port of `schedule/cron.go` of `go.laravel.com` v0.3.0: `parseExpression`
(`:38-68`), `splitFields` (`:70-77`), `withoutLast` (`:80-92`),
`field.parse` (`:94-137`), and `field.value` (`:139-151`). A field's set
is a `Nat` whose bits are the values it matches, as the framework's
`uint64` is.

The problems it returns are `Problem`, which both the framework's model
and the analyzer's give, beside the problems of a task's kind and
options that `Task.check` gives (`Task.lean`). Their words are the framework's format strings,
which the Go side fills in: `TestScheduleMessagesAreTheFrameworks` reads
them from the framework's source.
-/

namespace LaravelGoLint.Schedule

/-- A field of a cron expression (`schedule/cron.go:22-26`). -/
structure Field where
  name : String
  min : Nat
  max : Nat
  names : List Str

/-- The five fields, in order (`schedule/cron.go:28-34`). -/
def table : List Field :=
  [⟨"minute", 0, 59, []⟩,
   ⟨"hour", 0, 23, []⟩,
   ⟨"day of the month", 1, 31, []⟩,
   ⟨"month", 1, 12, ["JAN", "FEB", "MAR", "APR", "MAY", "JUN", "JUL", "AUG", "SEP", "OCT", "NOV", "DEC"].map String.toList⟩,
   ⟨"day of the week", 0, 7, ["SUN", "MON", "TUE", "WED", "THU", "FRI", "SAT"].map String.toList⟩]

/-- The field at `i`, from 0 to 4. -/
def fieldAt (i : Nat) : Field := table.getD i ⟨"", 0, 0, []⟩

/-- What a field's text gets wrong, in `field.parse` and `field.value`. -/
inductive FieldError where
  /-- `"the %s step %q isn't a whole number above zero"` (`:101`). -/
  | step (text : Str)
  /-- `"the %s %q isn't from %d to %d"` (`:147`). -/
  | value (text : Str)
  /-- `"the %s range %q runs backward"` (`:118`). -/
  | backward (span : Str)
  deriving DecidableEq, Repr

/-- Why the scheduler rejects a task's schedule. The framework prefixes
it with `"schedule: the task %s: "` (`schedule/task.go:287`). -/
inductive Problem where
  /-- `"the cron expression %q needs five fields, such as */5 8-17 * * MON-FRI"`
  (`schedule/cron.go:73`). -/
  | fields (expr : Str)
  /-- `"the cron expression %q: %w"` (`:56`), wrapping the field `field`'s
  error. -/
  | cron (expr : Str) (field : Nat) (e : FieldError)
  /-- `"the time %q isn't a time of day such as 13:00"`
  (`schedule/task.go:380`). -/
  | time (text : Str)
  /-- `"the overlap lock needs a lifetime longer than zero, but it was
  given %s"` (`schedule/task.go:149`), with the nanoseconds, which the Go
  side prints as a `time.Duration`. -/
  | overlap (d : Int)
  /-- `"the command line %q %v"` (`schedule/schedule.go:152`), with
  `split`'s `"has an unmatched quote or escape"` (`:280`). -/
  | line (line : Str)
  /-- `"the command line is empty"` (`schedule/schedule.go:154`). -/
  | emptyLine
  /-- `"a function needs a name"` (`schedule/task.go:271`). -/
  | needsName
  /-- `"only commands, programs, and shell commands have output to send
  to a file: log from a function or job instead"` (`schedule/task.go:273`). -/
  | output
  /-- `"OnQueue and OnConnection only apply to jobs scheduled with
  Schedule.Job"` (`schedule/task.go:275`). -/
  | queue
  /-- `"the scheduler's commands can't be scheduled"`
  (`schedule/task.go:277`). -/
  | scheduler
  deriving DecidableEq, Repr

/-- A problem of the joined cron expression's kind: the field count, or a
field's error. Only these can come from the parse that `check` runs
after the command registry (`schedule/task.go:278-284`); every other
problem comes before it. -/
def Problem.isCron : Problem → Bool
  | .fields _ | .cron _ _ _ => true
  | _ => false

/-- How a field's parse stops: an error, or a run-time panic. -/
inductive Stop where
  | error (e : FieldError)
  | panic
  deriving DecidableEq, Repr

/-- `field.value` (`:139-151`): a name, matched with `strings.EqualFold`,
counts from `min`, and otherwise the text is a number from `min` to
`max`. Either way the value is from `min` to `max`, so not negative. -/
def Field.value (f : Field) (text : Str) : Except Stop Nat :=
  match f.names.findIdx? (equalFold text) with
  | some i => .ok (i + f.min)
  | none =>
    match atoi text with
    | some n => if n < f.min ∨ n > f.max then .error (.error (.value text)) else .ok n.toNat
    | none => .error (.error (.value text))

/-- The loop `for v := low; v <= high; v += step { set |= 1 << v }`
(`:131-133`), from a `v` from `min` to `max`, so below 64. `v` is an
`int`: once `v + step` passes `maxInt`, it wraps to a negative value,
which is at most `high`, and the next `1 << v` panics on the negative
shift. Both steps are one here. `"1/9223372036854775807"` in the minute
field panics. `step` is at least 1, as `Field.item` gives it. -/
def fill (high step : Nat) (hstep : 0 < step) (v : Nat) (set : Nat) : Except Stop Nat :=
  if v ≤ high then
    if v + step > maxInt then .error .panic
    else fill high step hstep (v + step) (set ||| 1 <<< v)
  else .ok set
termination_by high + 1 - v

/-- An item's step (`:97-105`): 1, or the whole number after `/`. -/
def stepOf (stepText : Str) (stepped : Bool) : Except Stop { n : Nat // 0 < n } :=
  if stepped then
    match atoi stepText with
    | some n => if h : n < 1 then .error (.error (.step stepText)) else .ok ⟨n.toNat, by omega⟩
    | none => .error (.error (.step stepText))
  else .ok ⟨1, by decide⟩

/-- An item's span (`:107-129`): `*`, `a-b`, or a value, which a step
runs to `max`. -/
def Field.span (f : Field) (span : Str) (stepped : Bool) : Except Stop (Nat × Nat) :=
  if span = ['*'] then .ok (f.min, f.max)
  else match cut '-' span with
    | (fr, to, true) =>
      match f.value fr with
      | .error e => .error e
      | .ok low =>
        match f.value to with
        | .error e => .error e
        | .ok high => if low > high then .error (.error (.backward span)) else .ok (low, high)
    | (_, _, false) =>
      match f.value span with
      | .error e => .error e
      | .ok low => .ok (low, if stepped then f.max else low)

/-- One item of a field's list (`:96-133`): its step, its span, then the
loop. -/
def Field.item (f : Field) (set : Nat) (item : Str) : Except Stop Nat :=
  let (span, stepText, stepped) := cut '/' item
  match stepOf stepText stepped with
  | .error e => .error e
  | .ok step =>
    match f.span span stepped with
    | .error e => .error e
    | .ok (low, high) => fill high step.1 step.2 low set

/-- `field.parse` (`:94-137`): the union of the items between commas. -/
def Field.parse (f : Field) (part : Str) : Except Stop Nat :=
  (part.splitOn ',').foldlM f.item 0

/-- `withoutLast` (`:80-92`): the day field's list without its `L`
items, and whether it had one. -/
def withoutLast (part : Str) : Str × Bool :=
  let items := part.splitOn ','
  (join [','] (items.filter fun i => !equalFold i ['L']), items.any fun i => equalFold i ['L'])

/-- A parsed expression (`:12-20`). -/
structure Expr where
  minute : Nat
  hour : Nat
  day : Nat
  month : Nat
  weekday : Nat
  lastDay : Bool
  anyDay : Bool
  anyWeekday : Bool
  deriving DecidableEq, Repr

/-- How `parseExpression` ends. -/
inductive Parsed where
  | ok (e : Expr)
  | problem (p : Problem)
  | panic
  deriving DecidableEq, Repr

/-- A field's parse inside `parseExpression`, with its error wrapped in
the expression's (`:55-58`). -/
def parseAt (text : Str) (i : Nat) (part : Str) (k : Nat → Parsed) : Parsed :=
  match (fieldAt i).parse part with
  | .ok s => k s
  | .error (.error e) => .problem (.cron text i e)
  | .error .panic => .panic

/-- `parseExpression` (`:38-68`). -/
def parseExpr (text : Str) : Parsed :=
  match fieldsOf text with
  | [p0, p1, p2, p3, p4] =>
    parseAt text 0 p0 fun minute =>
    parseAt text 1 p1 fun hour =>
    let (p2', lastDay) := withoutLast p2
    let dayThen (k : Nat → Parsed) : Parsed := if p2' = [] then k 0 else parseAt text 2 p2' k
    dayThen fun day =>
    parseAt text 3 p3 fun month =>
    parseAt text 4 p4 fun weekday =>
    .ok { minute, hour, day, month,
          weekday := if weekday.testBit 7 then weekday ||| 1 else weekday,
          lastDay, anyDay := p2 = ['*'], anyWeekday := p4 = ['*'] }
  | _ => .problem (.fields text)

end LaravelGoLint.Schedule

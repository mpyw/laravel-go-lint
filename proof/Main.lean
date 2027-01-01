import Lean.Data.Json
import LaravelGoLint

/-!
The model as a program, for the differential tests in the Go packages.
Each line on stdin is a JSON object naming a function and its arguments.
Each line on stdout is that function's result, as JSON.
-/

open Lean (Json ToJson toJson)
open LaravelGoLint

def kindOf : String → Except String Tag.Kind
  | "belongs_to" => .ok .belongsTo
  | "has_one" => .ok .hasOne
  | "has_many" => .ok .hasMany
  | "belongs_to_many" => .ok .belongsToMany
  | "morph_to" => .ok .morphTo
  | "morph_one" => .ok .morphOne
  | "morph_many" => .ok .morphMany
  | "morph_to_many" => .ok .morphToMany
  | "morphed_by_many" => .ok .morphedByMany
  | "has_one_through" => .ok .hasOneThrough
  | "has_many_through" => .ok .hasManyThrough
  | other => .error s!"unknown kind {other}"

def problemName : Tag.Problem → String
  | .takesNoOptions _ => "takesNoOptions"
  | .badOption _ => "badOption"
  | .badOfMany _ => "badOfMany"
  | .needsName => "needsName"
  | .needsThrough => "needsThrough"

def kindName : Tag.Kind → String
  | .belongsTo => "belongs_to"
  | .hasOne => "has_one"
  | .hasMany => "has_many"
  | .belongsToMany => "belongs_to_many"
  | .morphTo => "morph_to"
  | .morphOne => "morph_one"
  | .morphMany => "morph_many"
  | .morphToMany => "morph_to_many"
  | .morphedByMany => "morphed_by_many"
  | .hasOneThrough => "has_one_through"
  | .hasManyThrough => "has_many_through"

def methodOf : String → Except String Factory.Method
  | "For" => .ok .for_
  | "Has" => .ok .has
  | "HasOne" => .ok .hasOne
  | "HasWith" => .ok .hasWith
  | "AttachTo" => .ok .attachTo
  | "AttachWith" => .ok .attachWith
  | other => .error s!"unknown method {other}"

/-- The operation a message names for a call: `hooks.FactoryRelation`
names For's lookup factory.For (`model/reflected.go:49`). A lookup of
the other methods names none. -/
def viaName : Factory.Via → String
  | .lookup => "lookup"
  | .parent => "factory.For"
  | .associated => "Associated"
  | .relate => "Relate"
  | .attachTo => "AttachTo"
  | .attachWith => "AttachWith"

/-- `relater`'s reads: `null` is no, yes, or valuer, with `value` for a
valuer: null, notNull, or panics. -/
def factoryKeys (j : Json) : Except String Factory.Keys := do
  let null ← match (← j.getObjValAs? String "null") with
    | "no" => pure Factory.Null.no
    | "yes" => pure .yes
    | "valuer" => match (← j.getObjValAs? String "value") with
      | "null" => pure (.valuer (some true))
      | "notNull" => pure (.valuer (some false))
      | "panics" => pure (.valuer none)
      | other => throw s!"unknown valuer {other}"
    | other => throw s!"unknown null {other}"
  return { localKey := ← j.getObjValAs? Bool "local", null, foreign := ← j.getObjValAs? Bool "foreign" }

/-- A type of a factory world: `schema` is model, joinRow, problem, or
unread. -/
def factoryModel (j : Json) : Except String (Factory.Model × Bool) := do
  let schema ← match (← j.getObjValAs? String "schema") with
    | "model" => pure Factory.Schema.model
    | "joinRow" => pure (.joinRow (← j.getObjValAs? Nat "embedded"))
    | "problem" => pure (.problem (← j.getObjValAs? String "problem"))
    | "unread" => pure .unread
    | other => throw s!"unknown schema {other}"
  let rels ← (← j.getObjValAs? (List Json) "rels").mapM fun r => do
    pure ({ name := ← r.getObjValAs? String "name", kind := ← kindOf (← r.getObjValAs? String "kind"),
            target := ← r.getObjValAs? Nat "target", hops := ← r.getObjValAs? (List String) "hops",
            keys := ← factoryKeys (← r.getObjValAs? Json "keys") } : Factory.Rel)
  let owns := (j.getObjValAs? Bool "owns").toOption.getD false
  return ({ name := ← j.getObjValAs? String "name", type := ← j.getObjValAs? String "type", schema, rels,
            owns },
    ← j.getObjValAs? Bool "seen")

/-- A factory world, refused unless it is well-formed. -/
def factoryWorld (j : Json) : Except String Factory.World := do
  let types ← (← j.getObjValAs? (List Json) "models").mapM factoryModel
  unless Factory.wellFormedB types do
    throw "the world isn't well-formed: a morph_to relationship reads a usable type, or a join row differs from the model it embeds"
  return Factory.World.ofList types

def viaOf : String → Except String Factory.Via
  | "factory.For" => .ok .parent
  | "Associated" => .ok .associated
  | "Relate" => .ok .relate
  | "AttachTo" => .ok .attachTo
  | "AttachWith" => .ok .attachWith
  | other => .error s!"unknown via {other}"

/-- A message: `msg` names the constructor, the rest its arguments. -/
def factoryMsg (j : Json) : Except String Factory.Msg := do
  let nat (k : String) := j.getObjValAs? Nat k
  let str (k : String) := j.getObjValAs? String k
  match (← str "msg") with
  | "problem" => return .problem (← nat "t")
  | "takesModel" =>
    let op ← match (← str "op") with
      | "Create" => pure Factory.Op.create
      | v => pure (.via (← viaOf v))
    return .takesModel op (← nat "m")
  | "noRelation" => return .noRelation (← nat "m") (← str "n")
  | "notParent" => return .notParent (← viaOf (← str "via")) (← nat "m") (← str "n") (← kindOf (← str "kind"))
  | "wrongParent" => return .wrongParent (← nat "m") (← str "n") (← nat "want") (← nat "got")
  | "relateParent" => return .relateParent (← nat "m") (← str "n")
  | "through" => return .through (← nat "m") (← str "n") (← nat "intermediate") (← str "hop")
  | "wrongModel" => return .wrongModel (← nat "m") (← str "n") (← nat "want") (← nat "got")
  | "notJoined" => return .notJoined (← viaOf (← str "via")) (← nat "m") (← str "n") (← kindOf (← str "kind"))
  | other => throw s!"unknown message {other}"

/-- The analyzer's message for a report, in the words of `check.go`. The
"did you mean" hint isn't the model's: the test strips it. -/
def factoryMessage (w : Factory.World) : Factory.Msg → String
  | .problem t =>
    match (w.model t).schema with
    | .problem text => text
    | _ => ""
  | .takesModel op m =>
    let mm := w.model m
    let o := match op with
      | .via v => viaName v
      | .create => "Create"
    s!"{o} takes a model, but {mm.type} holds a {mm.name} with its join row: pass the {mm.name} it embeds, such as &x.{mm.name}"
  | .noRelation m n =>
    let mm := w.model m
    let list := if mm.rels.isEmpty then "it has none, so tag a field such as model:\"has_many\""
      else "its relationships are " ++ ", ".intercalate (mm.rels.map (·.name))
    s!"{mm.name} has no relationship \"{n}\": {list}"
  | .notParent v m n k =>
    let mn := (w.model m).name
    s!"{viaName v} reads a foreign key of the {mn}, but {mn}'s {n} is a {kindName k} relationship, not belongs_to or morph_to"
  | .wrongParent m n want got =>
    s!"{(w.model m).name}'s {n} refers to a {(w.model want).type}, but factory.For was given a {(w.model got).type}"
  | .relateParent m n =>
    let mn := (w.model m).name
    s!"Relate sets a foreign key that refers to the {mn}, but {mn}'s {n} is the {mn}'s own foreign key: use Associate"
  | .through m n i hop =>
    let mn := (w.model m).name
    s!"Relate writes through {mn}'s {n}, but a through relationship only reads: write through {(w.model i).name}'s {hop} relationship instead"
  | .wrongModel m n want got =>
    let mn := (w.model m).name
    s!"{mn}'s {n} are {(w.model want).type} models, but Relate was given a {(w.model got).type}"
  | .notJoined v m n k =>
    let mn := (w.model m).name
    s!"{viaName v} writes a join table, but {mn}'s {n} is a {kindName k} relationship, not belongs_to_many, morph_to_many, or morphed_by_many"

def msgName : Factory.Msg → String
  | .problem _ => "problem"
  | .takesModel (.via _) _ => "takesModel"
  | .takesModel .create _ => "takesModel Create"
  | .noRelation .. => "noRelation"
  | .notParent .. => "notParent"
  | .wrongParent .. => "wrongParent"
  | .relateParent .. => "relateParent"
  | .through .. => "through"
  | .wrongModel .. => "wrongModel"
  | .notJoined .. => "notJoined"

/-- Why `Factory.runtime` gives `.other`: `why` names the step, and `t`
the type that an unread step reads. -/
def otherWhy : Factory.Other → List (String × Json)
  | .unread t => [("why", "unread"), ("t", toJson t)]
  | .localKey => [("why", "localKey")]
  | .valuer => [("why", "valuer")]
  | .foreign => [("why", "foreign")]
  | .tail => [("why", "tail")]

/-- What `Factory.runtime` does, with a tail that returns: `outcome` is
ok, other, or panic, `message` the panic's words and `msg` its kind,
`why` and `t` the reason for other (`otherWhy`), and `tailed` is
`Factory.reachesTail`, past which `runtime` is the tail's. -/
def factoryRuntime (w : Factory.World) (f : Factory.Method) (m : Nat) (n : String) (r : Nat) : Json :=
  let res := Factory.runtime w (fun _ => .ok) f m n r
  let tailed := ("tailed", toJson (Factory.reachesTail w f m n r))
  match res with
  | .ok => Json.mkObj [("outcome", "ok"), tailed]
  | .other why => Json.mkObj ([("outcome", Json.str "other"), tailed] ++ otherWhy why)
  | .panic msg => Json.mkObj [("outcome", "panic"), ("message", toJson (factoryMessage w msg)),
      ("msg", toJson (msgName msg)), tailed]

/-! The schedule area. A chain is `{"ctor": M, "methods": [M]}`, where `M`
is `{"name": the Go method's name, "args": [...]}`: each argument a
string, an integer, or a list of either, or `null` for one the analyzer
can't read. A variadic method's arguments are one list. -/

open Schedule in
/-- A Go string, as the model's runes. -/
def schedStr (s : String) : Schedule.Str := s.toList

open Schedule in
/-- An argument, `none` for `null`. -/
def schedArg {α} [Lean.FromJson α] (args : List Json) (i : Nat) : Except String (Option α) :=
  match args[i]? with
  | none => throw s!"no argument {i}"
  | some Json.null => pure none
  | some j => some <$> Lean.fromJson? j

def schedS (args : List Json) (i : Nat) : Except String (Option Schedule.Str) :=
  return (← schedArg (α := String) args i).map schedStr

def schedSs (args : List Json) (i : Nat) : Except String (Option (List Schedule.Str)) :=
  return (← schedArg (α := List String) args i).map (·.map schedStr)

def schedI (args : List Json) (i : Nat) : Except String (Option Int) := schedArg args i

def schedIs (args : List Json) (i : Nat) : Except String (Option (List Int)) := schedArg args i

def schedPlain : String → Option Schedule.Plain
  | "EveryMinute" => some .everyMinute | "EverySecond" => some .everySecond
  | "EveryTwoSeconds" => some .everyTwoSeconds | "EveryFiveSeconds" => some .everyFiveSeconds
  | "EveryTenSeconds" => some .everyTenSeconds | "EveryFifteenSeconds" => some .everyFifteenSeconds
  | "EveryTwentySeconds" => some .everyTwentySeconds | "EveryThirtySeconds" => some .everyThirtySeconds
  | "EveryTwoMinutes" => some .everyTwoMinutes | "EveryThreeMinutes" => some .everyThreeMinutes
  | "EveryFourMinutes" => some .everyFourMinutes | "EveryFiveMinutes" => some .everyFiveMinutes
  | "EveryTenMinutes" => some .everyTenMinutes | "EveryFifteenMinutes" => some .everyFifteenMinutes
  | "EveryThirtyMinutes" => some .everyThirtyMinutes | "Hourly" => some .hourly
  | "EveryTwoHours" => some .everyTwoHours | "EveryThreeHours" => some .everyThreeHours
  | "EveryFourHours" => some .everyFourHours | "EverySixHours" => some .everySixHours
  | "Daily" => some .daily | "Weekly" => some .weekly | "Weekdays" => some .weekdays
  | "Weekends" => some .weekends | "Mondays" => some .mondays | "Tuesdays" => some .tuesdays
  | "Wednesdays" => some .wednesdays | "Thursdays" => some .thursdays | "Fridays" => some .fridays
  | "Saturdays" => some .saturdays | "Sundays" => some .sundays | "Monthly" => some .monthly
  | "Quarterly" => some .quarterly | "Yearly" => some .yearly
  | "WithoutOverlapping" => some .withoutOverlapping
  | "Blocking" | "OnOneRunner" | "Environments" | "When" | "Skip" | "Before" | "After"
  | "OnSuccess" | "OnFailure" => some .inert
  | _ => none

def schedMethod (j : Json) : Except String (Schedule.Method Option) := do
  let a ← j.getObjValAs? (List Json) "args"
  match (← j.getObjValAs? String "name") with
  | "Name" => return .name (← schedS a 0)
  | "OnQueue" => return .onQueue (← schedS a 0)
  | "OnConnection" => return .onConnection (← schedS a 0)
  | "SendOutputTo" => return .sendOutputTo (← schedS a 0)
  | "AppendOutputTo" => return .appendOutputTo (← schedS a 0)
  | "WithoutOverlappingFor" => return .withoutOverlappingFor (← schedI a 0)
  | "Between" => return .between (← schedS a 0) (← schedS a 1)
  | "UnlessBetween" => return .unlessBetween (← schedS a 0) (← schedS a 1)
  | "Cron" => return .cron (← schedS a 0)
  | "At" => return .atTime (← schedS a 0)
  | "DailyAt" => return .dailyAt (← schedS a 0)
  | "HourlyAt" => return .hourlyAt (← schedI a 0)
  | "TwiceDaily" => return .twiceDaily (← schedI a 0) (← schedI a 1)
  | "TwiceDailyAt" => return .twiceDailyAt (← schedI a 0) (← schedI a 1) (← schedI a 2)
  | "WeeklyOn" => return .weeklyOn (← schedI a 0) (← schedS a 1)
  | "Days" => return .days (← schedIs a 0)
  | "MonthlyOn" => return .monthlyOn (← schedI a 0) (← schedS a 1)
  | "DaysOfMonth" => return .daysOfMonth (← schedIs a 0)
  | "TwiceMonthly" => return .twiceMonthly (← schedI a 0) (← schedI a 1) (← schedS a 2)
  | "LastDayOfMonth" => return .lastDayOfMonth (← schedS a 0)
  | "QuarterlyOn" => return .quarterlyOn (← schedI a 0) (← schedS a 1)
  | "YearlyOn" => return .yearlyOn (← schedI a 0) (← schedI a 1) (← schedS a 2)
  | n => match schedPlain n with
    | some p => return .plain p
    | none => throw s!"unknown Task method {n}"

def schedCtor (j : Json) : Except String (Schedule.Ctor Option) := do
  let a ← j.getObjValAs? (List Json) "args"
  match (← j.getObjValAs? String "name") with
  | "Call" => return .call (← schedS a 0)
  | "Command" => return .command (← schedS a 0) (← schedSs a 1)
  | "Exec" => return .exec (← schedS a 0) (← schedSs a 1)
  | "Shell" => return .shell (← schedS a 0)
  | "Job" => return .job (← schedS a 0)
  | n => throw s!"unknown Schedule method {n}"

def schedChain (j : Json) : Except String (Schedule.Chain Option) := do
  return { ctor := ← schedCtor (← j.getObjValAs? Json "ctor"),
           methods := ← (← j.getObjValAs? (List Json) "methods").mapM schedMethod }

/-- Every argument, or an error when one is `null`: the runtime runs a
program, whose arguments all have values. -/
def schedKnown {α} (o : Option α) : Except String α :=
  match o with
  | some v => pure v
  | none => throw "the runtime needs every argument"

def schedCtorId : Schedule.Ctor Option → Except String (Schedule.Ctor Id)
  | .call n => return .call (← schedKnown n)
  | .command l as => return .command (← schedKnown l) (← schedKnown as)
  | .exec p as => return .exec (← schedKnown p) (← schedKnown as)
  | .shell s => return .shell (← schedKnown s)
  | .job t => return .job (← schedKnown t)

def schedMethodId : Schedule.Method Option → Except String (Schedule.Method Id)
  | .name s => return .name (← schedKnown s)
  | .onQueue s => return .onQueue (← schedKnown s)
  | .onConnection s => return .onConnection (← schedKnown s)
  | .sendOutputTo s => return .sendOutputTo (← schedKnown s)
  | .appendOutputTo s => return .appendOutputTo (← schedKnown s)
  | .withoutOverlappingFor d => return .withoutOverlappingFor (← schedKnown d)
  | .between a b => return .between (← schedKnown a) (← schedKnown b)
  | .unlessBetween a b => return .unlessBetween (← schedKnown a) (← schedKnown b)
  | .cron e => return .cron (← schedKnown e)
  | .atTime s => return .atTime (← schedKnown s)
  | .dailyAt s => return .dailyAt (← schedKnown s)
  | .hourlyAt m => return .hourlyAt (← schedKnown m)
  | .twiceDaily a b => return .twiceDaily (← schedKnown a) (← schedKnown b)
  | .twiceDailyAt a b m => return .twiceDailyAt (← schedKnown a) (← schedKnown b) (← schedKnown m)
  | .weeklyOn d s => return .weeklyOn (← schedKnown d) (← schedKnown s)
  | .days ds => return .days (← schedKnown ds)
  | .monthlyOn d s => return .monthlyOn (← schedKnown d) (← schedKnown s)
  | .daysOfMonth ds => return .daysOfMonth (← schedKnown ds)
  | .twiceMonthly a b s => return .twiceMonthly (← schedKnown a) (← schedKnown b) (← schedKnown s)
  | .lastDayOfMonth s => return .lastDayOfMonth (← schedKnown s)
  | .quarterlyOn d s => return .quarterlyOn (← schedKnown d) (← schedKnown s)
  | .yearlyOn m d s => return .yearlyOn (← schedKnown m) (← schedKnown d) (← schedKnown s)
  | .plain p => return .plain p

def schedChainId (c : Schedule.Chain Option) : Except String (Schedule.Chain Id) := do
  return { ctor := ← schedCtorId c.ctor, methods := ← c.methods.mapM schedMethodId }

def schedText (s : Schedule.Str) : Json := toJson (String.ofList s)

/-- A problem: `kind` is fields, step, value, backward, time, overlap,
line, emptyLine, needsName, output, queue, or scheduler, with `expr`,
`field`, `text`, and the lifetime `d` in nanoseconds, as it holds them.
The Go side words it from the framework's formats. -/
def schedProblem : Schedule.Problem → Json
  | .fields e => Json.mkObj [("kind", "fields"), ("expr", schedText e)]
  | .cron e i fe =>
    let (k, t) := match fe with
      | .step t => ("step", t)
      | .value t => ("value", t)
      | .backward t => ("backward", t)
    Json.mkObj [("kind", k), ("expr", schedText e), ("field", toJson i), ("text", schedText t)]
  | .time t => Json.mkObj [("kind", "time"), ("text", schedText t)]
  | .overlap d => Json.mkObj [("kind", "overlap"), ("d", toJson d)]
  | .line l => Json.mkObj [("kind", "line"), ("text", schedText l)]
  | .emptyLine => Json.mkObj [("kind", "emptyLine")]
  | .needsName => Json.mkObj [("kind", "needsName")]
  | .output => Json.mkObj [("kind", "output")]
  | .queue => Json.mkObj [("kind", "queue")]
  | .scheduler => Json.mkObj [("kind", "scheduler")]

/-- `Analyze.analyze`: the call reported at, the task's name, and the
problem, or `null`. -/
def schedAnalyze (c : Schedule.Chain Option) : Json :=
  match Schedule.Analyze.analyze c with
  | none => Json.null
  | some (call, n, p) => Json.mkObj [("call", toJson call), ("name", schedText n), ("problem", schedProblem p)]

/-- `Schedule.runtime` with ASCII's letters and digits for `quoted`'s
classes, which the generators' quoted arguments keep to: `outcome` is ok,
ours, other, or panic, with the task's `name`, and the `problem`, or,
for other, `why`, which is noCommand, and `arg`, the command. -/
def schedRuntime (commands : List String) (c : Schedule.Chain Id) : Json :=
  match Schedule.runtime Schedule.Analyze.asciiCls (commands.map schedStr) c with
  | .ok => Json.mkObj [("outcome", "ok")]
  | .ours n p => Json.mkObj [("outcome", "ours"), ("name", schedText n), ("problem", schedProblem p)]
  | .noCommand n c =>
    Json.mkObj [("outcome", "other"), ("name", schedText n), ("why", "noCommand"), ("arg", schedText c)]
  | .panic => Json.mkObj [("outcome", "panic")]

/-- The ticks of a list, each a JSON object with a `null` for a value the
analyzer can't read. -/
def tickList (j : Json) : Except String (List Schedule.Tick.Literal) := do
  (← j.getObjValAs? (List Json) "ticks").mapM fun t => do
    let args := [← t.getObjVal? "name", ← t.getObjVal? "run", ← t.getObjVal? "every", ← t.getObjVal? "jitter"]
    return { name := ← schedS args 0, run := ← schedArg args 1, every := ← schedI args 2, jitter := ← schedI args 3 }

/-- The error of each tick, its `name` and `kind`, with the durations of a
jitter's in nanoseconds, or `null`. -/
def tickErrors (es : List (Option (Schedule.Str × Schedule.Tick.Problem))) : Json :=
  toJson (es.map fun
    | none => Json.null
    | some (n, p) =>
      let (kind, jitter, every) := match p with
        | .noName => ("noName", 0, 0)
        | .sameName => ("sameName", 0, 0)
        | .noRun => ("noRun", 0, 0)
        | .noEvery => ("noEvery", 0, 0)
        | .jitter j e => ("jitter", j, e)
      Json.mkObj [("name", schedText n), ("kind", kind), ("jitter", toJson jitter), ("every", toJson every)])

/-- What the framework says of a route's path, `routeProblem` in
`internal/route/uri/lean_test.go`: a `kind`, with the segment or the name
in its message, or `null`. -/
def routeProblem (p : Option Route.Path.Problem) : Json :=
  let of (kind : String) (text : Route.Path.Str) := Json.mkObj [("kind", kind), ("text", String.ofList text)]
  match p with
  | none => Json.null
  | some .spaces => of "spaces" []
  | some .empty => of "empty" []
  | some (.mixes s) => of "mixes" s
  | some (.notParameter s) => of "notParameter" s
  | some (.followsOptional s) => of "followsOptional" s
  | some (.notLast s) => of "notLast" s
  | some (.twice n) => of "twice" n

/-- A type of a form, `formTypes` in `internal/validation/form/lean_test.go`:
its `kind`, with the type it holds, `of`, or what the walk reads of a
struct. `analyze` doesn't read what the framework does with the struct's
embedded types, `fails` and `scalarFails`. -/
def formNode (j : Json) : Except String Validation.Walk.Node := do
  match (← j.getObjValAs? String "kind") with
  | "leaf" => return .leaf
  | "open" => return .open_
  | "sometimes" => return .sometimes (← j.getObjValAs? Nat "of")
  | "wrap" => return .wrap (← j.getObjValAs? Nat "of")
  | "struct" =>
    let check : Validation.Walk.Embeds := match (← j.getObjVal? "check") with
      | .null => .goesOn
      | k => match k.getNat? with
        | .ok k => .panics k
        | .error _ => .stops
    return .struct { embeds := ← j.getObjValAs? (List Nat) "embeds",
                     fields := ← j.getObjValAs? (List (Nat × Bool)) "fields", twice := ← j.getObjValAs? Bool "twice",
                     text := ← j.getObjValAs? Bool "text", refuses := ← j.getObjValAs? Bool "refuses",
                     fails := none, check,
                     scalarFails := false, scalarReports := ← j.getObjValAs? Bool "scalarReports", scalarDoubt := ← j.getObjValAs? Bool "scalarDoubt" }
  | other => throw s!"unknown kind of type {other}"

/-- `Validation.Walk.analyze` on a form of type 0: clean, other, or stuck, or
the number of the misplaced Sometimes, or, in a list, that of the struct whose
`Rules` method is refused, or of the one with two fields of one name, after
"twice", or of the one with a name with path syntax and the field's place, after
"syntax", or, after "embed", of a struct with a refused embedded type and the
field's place, or, after "scalar", of a struct that reads text. -/
def formWalk (j : Json) : Except String Json := do
  let types := (← (← j.getObjValAs? (List Json) "types").mapM formNode).toArray
  let w : Validation.Walk.World := fun t => types.getD t .leaf
  return match Validation.Walk.analyze (← j.getObjValAs? Bool "schema") (← j.getObjValAs? Bool "given")
      w 0 (← j.getObjValAs? Nat "steps") with
    | .clean => "clean"
    | .found t => toJson t
    | .refused t => toJson [t]
    | .twice t => toJson [toJson "twice", toJson t]
    | .badName t k => toJson [toJson "syntax", toJson t, toJson k]
    | .embed t k => toJson [toJson "embed", toJson t, toJson k]
    | .scalar t => toJson [toJson "scalar", toJson t]
    | .other => "other"
    | .stuck => "stuck"

/-- A field that a struct embeds, `formTypes.embeds` in `lean_test.go`: the type
that the walk goes to, whether an interface's method is right, or null. -/
def authorizeEmbed : Json → Except String Validation.Authorize.Embed
  | .null => return .refused
  | .bool right => return .interface right
  | j => return .walked (← j.getNat?)

/-- A type of a form, `formTypes.authorizeNode` in `lean_test.go`. The `method` of a
struct is null when the walk doesn't ask about it. -/
def authorizeNode (j : Json) : Except String Validation.Authorize.Node := do
  match (← j.getObjValAs? String "kind") with
  | "leaf" => return .leaf
  | "open" => return .open_
  | "sometimes" => return .sometimes (← j.getObjValAs? Nat "of")
  | "pointer" => return .pointer (← j.getObjValAs? Nat "of")
  | "list" => return .list (← j.getObjValAs? Nat "of")
  | "struct" =>
    return .struct { twice := ← j.getObjValAs? Bool "twice", method := ← j.getObjValAs? (Option Bool) "method",
                     embeds := ← (← j.getObjValAs? (List Json) "embeds").mapM authorizeEmbed,
                     fields := ← j.getObjValAs? (List Nat) "fields" }
  | other => throw s!"unknown kind of type {other}"

/-- `Validation.Authorize.analyze` on a form of type 0: clean, other, or stuck, or
the panic's name and the number of its struct, and for an embedded field its place
among the struct's `embeds`. -/
def authorizeWalk (j : Json) : Except String Json := do
  let types := (← (← j.getObjValAs? (List Json) "types").mapM authorizeNode).toArray
  return match Validation.Authorize.analyze (types.getD · .leaf) 0 (← j.getObjValAs? Nat "steps") with
    | .clean => "clean"
    | .twice t => toJson [toJson "twice", toJson t]
    | .ignored t => toJson [toJson "ignored", toJson t]
    | .nested t => toJson [toJson "nested", toJson t]
    | .embed t k => toJson [toJson "embed", toJson t, toJson k]
    | .other => "other"
    | .stuck => "stuck"

/-- A field that a struct embeds, `formTypes.nilStruct` in `lean_test.go`: null for an
interface, and otherwise the type, in a list when the field is a pointer. -/
def nilEmbed : Json → Except String Validation.Nil.Embed
  | .null => return .interface
  | .arr #[j] => return .pointer (← j.getNat?)
  | j => return .value (← j.getNat?)

/-- A struct of a form, `formTypes.nilStruct` in `lean_test.go`. `own` is whether the
receiver of its `Authorize` method is a pointer, or null when it has none. -/
def nilStruct (j : Json) : Except String Validation.Nil.Struct := do
  return { own := (← j.getObjValAs? (Option Bool) "own").map fun pointer => if pointer then .pointer else .value,
           embeds := ← (← j.getObjValAs? (List Json) "embeds").mapM nilEmbed }

/-- `Validation.Nil.analyze` on a form of type 0: clean, other, or stuck, or the
number of the struct whose embedded field is nil, and the field's place among the
struct's `embeds`. -/
def nilWalk (j : Json) : Except String Json := do
  let types := (← (← j.getObjValAs? (List Json) "types").mapM nilStruct).toArray
  let root := .struct [] 0 !(← j.getObjValAs? Bool "fresh")
  return match Validation.Nil.analyze (types.getD · ⟨none, []⟩) (← j.getObjValAs? Nat "steps") [root] with
    | .clean => "clean"
    | .refused => "refused"
    | .nil t k => toJson [t, k]
    | .other => "other"
    | .stuck => "stuck"

/-- A field's transform tag, in `formTypes.bindNode` in `lean_test.go`. -/
def bindTag : String → Except String Validation.Bind.Tag
  | "absent" => return .absent
  | "unknown" => return .unknown
  | "casing" => return .casing
  | other => throw s!"unknown kind of tag {other}"

/-- A type of a form, `formTypes.bindNode` in `lean_test.go`. -/
def bindNode (j : Json) : Except String Validation.Bind.Node := do
  match (← j.getObjValAs? String "kind") with
  | "leaf" => return .leaf
  | "text" => return .text
  | "open" => return .open_
  | "refused" => return .refused
  | "sometimes" => return .sometimes (← j.getObjValAs? Nat "of")
  | "pointer" => return .pointer (← j.getObjValAs? Nat "of")
  | "list" => return .list (← j.getObjValAs? Nat "of")
  | "struct" =>
    return .struct (← (← j.getObjValAs? (List (Nat × String)) "fields").mapM fun (t, tag) => return (t, ← bindTag tag))
  | other => throw s!"unknown kind of type {other}"

/-- `Validation.Bind.analyze` on a form of type 0: clean, other, or stuck, or the
panic's name, the numbers of the struct and of the refused type, and the field's
place, without what the panic doesn't have. -/
def bindWalk (j : Json) : Except String Json := do
  let types := (← (← j.getObjValAs? (List Json) "types").mapM bindNode).toArray
  return match Validation.Bind.analyze (types.getD · .leaf) 0 (← j.getObjValAs? Nat "steps") with
    | .clean => "clean"
    | .refused t none => toJson [toJson "refused", toJson t]
    | .refused t (some (s, k)) => toJson [toJson "refused", toJson s, toJson k, toJson t]
    | .unknown s k => toJson [toJson "unknown", toJson s, toJson k]
    | .misplaced s k => toJson [toJson "misplaced", toJson s, toJson k]
    | .other => "other"
    | .stuck => "stuck"

/-- A type of a value, `encodeTypes.node` in `internal/json/encode/lean_test.go`. -/
def encodeNode (j : Json) : Except String LaravelGoLint.Json.Encode.Node := do
  match (← j.getObjValAs? String "kind") with
  | "leaf" => return .leaf
  | "own" => return .own
  | "open" => return .open_
  | "refused" => return .refused
  | "wraps" => return .wraps (← j.getObjValAs? Nat "of")
  | "array" => return .array (← j.getObjValAs? Nat "len") (← j.getObjValAs? Nat "of")
  | "struct" => return .struct (← j.getObjValAs? (List (Nat × Bool)) "fields")
  | other => throw s!"unknown kind of type {other}"

/-- `LaravelGoLint.Json.Encode.find` on type 0: clean, stuck, or the refused type's number after
the way to it. -/
def encodeFind (j : Json) : Except String Json := do
  let types := (← (← j.getObjValAs? (List Json) "types").mapM encodeNode).toArray
  return match LaravelGoLint.Json.Encode.find (types.getD · .leaf) (← j.getObjValAs? Nat "steps") 0 with
    | .clean => "clean"
    | .found path t => toJson (path ++ [t])
    | .stuck => "stuck"

/-- The walk of a path from model 0, and one round of `-fix` with `Name.nearest`. A model
is its relationships, each a name, whether it is a morph_to, and its target. `known` is
whether the analyzer reads each model and finds it usable. The answer is null, or the
report's kind, the model and the segment that it is at, the segment's index, and the path
after the fix. -/
def pathWalk (j : Json) : Except String Json := do
  let models ← j.getObjValAs? (List (List (String × Bool × Nat))) "models"
  let known ← j.getObjValAs? (List Bool) "known"
  let path ← j.getObjValAs? (List String) "path"
  let w : Path.World := fun n => (models.getD n []).map fun (name, morphTo, target) =>
    { name, kind := if morphTo then .morphTo else .other, target }
  let known (n : Nat) := known.getD n false
  let of (kind : String) (m : Nat) (s : String) := Json.mkObj [("kind", kind), ("model", toJson m), ("segment", s),
    ("index", toJson (Fix.walk w known 0 path).index), ("fixed", toJson (Fix.round w known 0 Name.nearest true path))]
  return match Monotone.reason w known 0 path with
    | none => Json.null
    | some (.missing m s) => of "missing" m s
    | some (.morphPast m s) => of "morphPast" m s

def call (j : Json) : Except String Json := do
  let fn ← j.getObjValAs? String "fn"
  match fn with
  | "distance" =>
    return toJson (Name.distance (← j.getObjValAs? String "a") (← j.getObjValAs? String "b"))
  | "nearest" =>
    let r := Name.nearest (← j.getObjValAs? String "name") (← j.getObjValAs? (List String) "names")
    return toJson (r.getD "")
  | "tagOptions" =>
    let kind ← kindOf (← j.getObjValAs? String "kind")
    return match Tag.analyze kind (← j.getObjValAs? String "opts") with
      | .error p => Json.mkObj [("problem", problemName p)]
      | .ok os => Json.mkObj [("options", toJson (os.map fun (k, v) => [k, v]))]
  | "takes" =>
    return toJson (Tag.takes (← kindOf (← j.getObjValAs? String "kind")))
  | "dedupe" =>
    return toJson (Fields.dedupeColumns (← j.getObjValAs? (List (String × Nat × List Nat)) "columns"))
  | "fieldByName" =>
    let types ← j.getObjValAs? (List (List (String × Option Nat))) "types"
    return toJson (Fields.fieldByName types (← j.getObjValAs? Nat "root") (← j.getObjValAs? String "name"))
  | "fixable" =>
    let rels ← j.getObjValAs? (List (String × Bool)) "relations"
    let rels := rels.map fun (n, m) => ({ name := n, kind := if m then .morphTo else .other, target := 0 } : Path.Rel)
    return toJson (Fix.fixable rels (← j.getObjValAs? Bool "last"))
  | "pathWalk" => pathWalk j
  | "factoryMessage" =>
    return toJson (factoryMessage (← factoryWorld j) (← factoryMsg (← j.getObjValAs? Json "message")))
  | "factory" =>
    let w ← factoryWorld j
    let f ← methodOf (← j.getObjValAs? String "method")
    let r := Factory.analyze w f (← j.getObjValAs? Nat "m") (← j.getObjValAs? String "n")
      (← j.getObjValAs? Nat "r") (← j.getObjValAs? Bool "rKnown")
    return toJson ((r.map (factoryMessage w)).getD "")
  | "factoryRuntime" =>
    return factoryRuntime (← factoryWorld j) (← methodOf (← j.getObjValAs? String "method"))
      (← j.getObjValAs? Nat "m") (← j.getObjValAs? String "n") (← j.getObjValAs? Nat "r")
  | "scheduleAnalyze" => return schedAnalyze (← schedChain j)
  | "scheduleRuntime" =>
    return schedRuntime (← j.getObjValAs? (List String) "commands") (← schedChainId (← schedChain j))
  | "ticksAnalyze" => return tickErrors (Schedule.Tick.analyze [] false (← tickList j))
  | "ticksRuntime" =>
    return tickErrors (Schedule.Tick.runtime [] (← (← tickList j).mapM fun t => do
      return { name := ← schedKnown t.name, run := ← schedKnown t.run,
               every := ← schedKnown t.every, jitter := ← schedKnown t.jitter }))
  | "routePath" =>
    return routeProblem (Route.Path.analyze ((← j.getObjValAs? (List String) "parts").map String.toList))
  | "formWalk" => formWalk j
  | "authorizeWalk" => authorizeWalk j
  | "nilWalk" => nilWalk j
  | "bindWalk" => bindWalk j
  | "encodeFind" => encodeFind j
  | other => throw s!"unknown fn {other}"

partial def loop (stdin : IO.FS.Stream) (stdout : IO.FS.Stream) : IO Unit := do
  let line ← stdin.getLine
  if line.isEmpty then return
  let out := match Json.parse line >>= call with
    | .ok v => v.compress
    | .error e => (Json.mkObj [("error", e)]).compress
  stdout.putStrLn out
  stdout.flush
  loop stdin stdout

def main : IO Unit := do
  loop (← IO.getStdin) (← IO.getStdout)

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
  | "Attach" => .ok .attach
  | "AttachWith" => .ok .attachWith
  | other => .error s!"unknown method {other}"

def viaName : Factory.Via → String
  | .associated => "Associated"
  | .relate => "Relate"
  | .attach => "Attach"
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
  return ({ name := ← j.getObjValAs? String "name", type := ← j.getObjValAs? String "type", schema, rels },
    ← j.getObjValAs? Bool "seen")

/-- A factory world, refused unless it is well-formed. -/
def factoryWorld (j : Json) : Except String Factory.World := do
  let types ← (← j.getObjValAs? (List Json) "models").mapM factoryModel
  unless Factory.wellFormedB types do
    throw "the world isn't well-formed: a morph_to relationship reads a usable type, or a join row differs from the model it embeds"
  return Factory.World.ofList types

def viaOf : String → Except String Factory.Via
  | "Associated" => .ok .associated
  | "Relate" => .ok .relate
  | "Attach" => .ok .attach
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
  | "notParent" => return .notParent (← nat "m") (← str "n") (← kindOf (← str "kind"))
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
  | .notParent m n k =>
    let mn := (w.model m).name
    s!"Associated reads a foreign key of the {mn}, but {mn}'s {n} is a {kindName k} relationship, not belongs_to or morph_to"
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

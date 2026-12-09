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

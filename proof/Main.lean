import Lean.Data.Json
import LaravelGoLint

/-!
The model as a program, for the differential tests in the Go packages.
Each line on stdin is a JSON object naming a function and its arguments.
Each line on stdout is that function's result, as JSON.
-/

open Lean (Json ToJson toJson)
open LaravelGoLint

def call (j : Json) : Except String Json := do
  let fn ← j.getObjValAs? String "fn"
  match fn with
  | "distance" =>
    return toJson (Name.distance (← j.getObjValAs? String "a") (← j.getObjValAs? String "b"))
  | "nearest" =>
    let r := Name.nearest (← j.getObjValAs? String "name") (← j.getObjValAs? (List String) "names")
    return toJson (r.getD "")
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

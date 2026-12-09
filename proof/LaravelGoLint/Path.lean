/-!
# Relationship paths

The framework's `schema.path` follows a dotted relationship name such as
`comments.user` one segment at a time and panics on a segment that the
current model has no relationship by, or on a `morph_to` relationship that
isn't the last segment. The analyzer's `checker.relation` walks the same
path over the schemas it reads from Go types, and gives up silently when it
reaches a model whose schema it can't read.

This file proves that the analyzer reports a path only when the framework
panics on it (soundness), and reports every path the framework panics on
when it can read every model (completeness).
-/

namespace LaravelGoLint.Path

/-- A relationship's kind, as far as paths care. -/
inductive Kind where
  | morphTo
  | other
  deriving DecidableEq

/-- A relationship of a model: its name, its kind, and the model it reads,
which a `morph_to` relationship has none of. -/
structure Rel where
  name : String
  kind : Kind
  target : Nat

/-- Each model's relationships, by model. -/
abbrev World := Nat → List Rel

/-- The relationship of `rels` called `n`, as `schema.relation` finds it:
the last one by that name. The framework fills its `relationByName` map in
order, so of two fields with one snake-case name, as `UserID` and `UserId`
have, the later one wins. -/
def find (rels : List Rel) (n : String) : Option Rel :=
  rels.reverse.find? (fun r => r.name == n)

/-- What the framework does with a path. -/
inductive Outcome where
  | ok
  | panic
  deriving DecidableEq

/-- The framework's `schema.path`. -/
def runtime (w : World) : Nat → List String → Outcome
  | _, [] => .ok
  | m, s :: rest =>
    match find (w m) s with
    | none => .panic
    | some r =>
      if r.kind = .morphTo then
        if rest = [] then .ok else .panic
      else runtime w r.target rest

/-- What the analyzer does with a path. -/
inductive Verdict where
  | report
  | silent
  deriving DecidableEq

/-- The analyzer's `checker.relation`. `known m` says whether it can read
model `m`'s schema; it stops, silent, at a model it can't. -/
def analyze (w : World) (known : Nat → Bool) : Nat → List String → Verdict
  | _, [] => .silent
  | m, s :: rest =>
    match find (w m) s with
    | none => .report
    | some r =>
      if r.kind = .morphTo then
        if rest = [] then .silent else .report
      else if known r.target then analyze w known r.target rest
      else .silent

/-- Soundness: a reported path makes the framework panic. -/
theorem sound (w : World) (known : Nat → Bool) :
    ∀ (m : Nat) (p : List String),
      analyze w known m p = .report → runtime w m p = .panic := by
  intro m p
  induction p generalizing m with
  | nil => simp [analyze]
  | cons s rest ih =>
    simp only [analyze, runtime]
    cases h : find (w m) s with
    | none => simp
    | some r =>
      simp only
      by_cases hk : r.kind = .morphTo
      · simp [hk]
      · simp only [hk, ite_false]
        cases hknown : known r.target
        · simp
        · simp only [ite_true]
          exact ih r.target

/-- Completeness: when the analyzer can read every model, it reports every
path that makes the framework panic. -/
theorem complete (w : World) (known : Nat → Bool) (all : ∀ n, known n = true) :
    ∀ (m : Nat) (p : List String),
      runtime w m p = .panic → analyze w known m p = .report := by
  intro m p
  induction p generalizing m with
  | nil => simp [runtime]
  | cons s rest ih =>
    simp only [analyze, runtime]
    cases h : find (w m) s with
    | none => simp
    | some r =>
      simp only
      by_cases hk : r.kind = .morphTo
      · simp [hk]
      · simp only [hk, ite_false, all r.target, ite_true]
        exact ih r.target

/-- So with every model readable, the analyzer and the framework agree on
every path. -/
theorem agree (w : World) (known : Nat → Bool) (all : ∀ n, known n = true)
    (m : Nat) (p : List String) :
    analyze w known m p = .report ↔ runtime w m p = .panic :=
  ⟨sound w known m p, complete w known all m p⟩

end LaravelGoLint.Path

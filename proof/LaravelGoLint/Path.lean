/-!
# Relationship paths

The framework's `schema.path` (`model/relation.go:329-343`) splits a
dotted relationship name such as `comments.user` at `.` and follows it one
segment at a time. It panics on a segment that the current model has no
relationship by (`schema.relation`, `relation.go:311-324`), and on a
`morph_to` relationship that isn't the last segment. After every other
relationship, the last one included, it reads the related model's schema
with `schemaFor` (`relation.go:338`), which panics on a type it can't read
as a model.

The analyzer's `checker.relation` (`internal/check/check.go`) walks the
same path over the schemas it reads from Go types. `run` reaches it only
when the call's own model is `Usable`. The walk stops silently at a model
it can't read, or reads but that isn't `Usable`.

A path is a list of segments, as `strings.Split` gives them. That is never
the empty list: the empty string gives `[""]`, which `empty_panics` covers.
So the `[]` cases below are only the end of a walk.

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

/-- The framework's `schema.path`, from a model whose schema it has read.
`reads n` says whether `schemaFor` reads model `n` without a panic. -/
def runtime (w : World) (reads : Nat → Bool) : Nat → List String → Outcome
  | _, [] => .ok
  | m, s :: rest =>
    match find (w m) s with
    | none => .panic
    | some r =>
      if r.kind = .morphTo then
        if rest = [] then .ok else .panic
      else if reads r.target then runtime w reads r.target rest
      else .panic

/-- What the analyzer does with a path. -/
inductive Verdict where
  | report
  | silent
  deriving DecidableEq

/-- The loop of the analyzer's `checker.relation`, from a model it has
read. `known n` says whether `Reader.Read` gives model `n` and it is
`Usable`; the walk stops, silent, at a model that isn't. -/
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

/-- What the analyzer does with a call's path: `run` returns before
`relation` when the call's model `m` isn't `Usable`. -/
def check (w : World) (known : Nat → Bool) (m : Nat) (p : List String) : Verdict :=
  if known m then analyze w known m p else .silent

/-- Soundness of the walk: a reported path makes the framework panic,
whatever models the framework can read. -/
theorem sound (w : World) (known reads : Nat → Bool) :
    ∀ (m : Nat) (p : List String),
      analyze w known m p = .report → runtime w reads m p = .panic := by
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
        · cases reads r.target
          · simp
          · simp only [ite_true]
            exact ih r.target

/-- Soundness of a call's path. -/
theorem sound_check (w : World) (known reads : Nat → Bool) (m : Nat) (p : List String) :
    check w known m p = .report → runtime w reads m p = .panic := by
  unfold check
  cases known m
  · simp
  · exact sound w known reads m p

/-- Completeness: when the analyzer reads every model as `Usable`, and the
framework reads every model the analyzer finds `Usable` (`usable_reads`,
which the schema oracle in `internal/schema/oracle_test.go` checks), the
analyzer reports every path that makes the framework panic. Without
`usable_reads`, a path whose last relationship reads a model the framework
panics on is a panic the analyzer can't see. -/
theorem complete (w : World) (known reads : Nat → Bool) (all : ∀ n, known n = true)
    (usable_reads : ∀ n, known n = true → reads n = true) :
    ∀ (m : Nat) (p : List String),
      runtime w reads m p = .panic → check w known m p = .report := by
  intro m p
  simp only [check, all m, ite_true]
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
      · simp only [hk, ite_false, all r.target, usable_reads r.target (all r.target), ite_true]
        exact ih r.target

/-- So with every model readable on both sides, the analyzer and the
framework agree on every path. -/
theorem agree (w : World) (known reads : Nat → Bool) (all : ∀ n, known n = true)
    (usable_reads : ∀ n, known n = true → reads n = true) (m : Nat) (p : List String) :
    check w known m p = .report ↔ runtime w reads m p = .panic :=
  ⟨sound_check w known reads m p, complete w known reads all usable_reads m p⟩

/-- The empty path, which `strings.Split` gives as `[""]`, panics in the
framework and is reported, since no relationship has the empty name: a
relationship's name is the snake case of a Go field's name. -/
theorem empty_panics (w : World) (known reads : Nat → Bool) (m : Nat)
    (h : ∀ r ∈ w m, r.name ≠ "") :
    runtime w reads m [""] = .panic ∧ analyze w known m [""] = .report := by
  have : find (w m) "" = none := by
    unfold find
    rw [List.find?_eq_none]
    intro r hr
    have := h r (List.mem_reverse.mp hr)
    simpa using this
  simp [runtime, analyze, this]

end LaravelGoLint.Path

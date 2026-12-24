/-!
# The walk for what input can't bind to

Each call of `web.Request` that is given a form walks its type with
`checkBindSchema` (`web/bind.go:157-213`), after the walk for a misplaced
`validation.Sometimes` (`Walk.lean`). It panics on a `transform` tag that it
doesn't know, on one of a field that holds no text, and on a type that input
can't bind to, such as a func.

`walk` is a port of that function, and `holds` of `isTransformableStringType`,
which it asks about a field with a tag. The analyzer's `bindWalk`
(`internal/validation/form/bind.go`) is one too, which differs in two places: it
stops at a type parameter, and at a pointer that points to itself, which the
framework never gets out of. `runtime` is the framework, and `analyze` the
analyzer.

`agree`: the analyzer's walk ends as the framework's does, or stops. So a report
is the panic of the framework, on the same field and type (`sound`), and when the
framework panics here, the analyzer reports it or stops first (`complete`).
`tag_first` gives the order in a field.

`TestBindWalkAgreesWithLean` holds the analyzer to `analyze`, and
`TestWalkAgreesWithTheFramework` the analyzer to the framework, both on
generated types.
-/

namespace LaravelGoLint.Validation.Bind

/-- A field's `transform` tag. -/
inductive Tag where
  /-- There is none, or an empty one. -/
  | absent
  /-- It isn't one that the framework knows: `dot.ValidTransform`. -/
  | unknown
  | casing
  deriving DecidableEq

inductive Node where
  /-- A type that input can bind to and that holds no other: a number, an empty
  interface, a map whose keys aren't strings, or any type that reads text. -/
  | leaf
  /-- A string, which doesn't read text itself. -/
  | text
  /-- A type parameter, which the analyzer meets, and the framework doesn't. -/
  | open_
  /-- A type that input can't bind to: an interface with methods, a func, a chan, a
  complex number, a `uintptr`, or an `unsafe.Pointer`. -/
  | refused
  | sometimes (value : Nat)
  | pointer (elem : Nat)
  /-- A slice, an array, or a map with string keys. -/
  | list (elem : Nat)
  /-- A struct, with the types and the tags of `dot.Fields`: the fields that input
  names, those of the embedded structs included. -/
  | struct (fields : List (Nat × Tag))
  deriving DecidableEq

/-- Types are numbers. -/
abbrev World := Nat → Node

/-- The answer of `holds`. -/
inductive Holds where
  | text
  | other
  /-- A type parameter decides. -/
  | open_
  | stuck
  deriving DecidableEq

/-- Whether a type holds text whose casing input can change, asked for `n` steps:
`isTransformableStringType` (`web/bind.go:215-245`). `seen` are the types around
it. -/
def holds (w : World) : Nat → List Nat → Nat → Holds
  | 0, _, _ => .stuck
  | n + 1, seen, t =>
    if t ∈ seen then .other
    else match w t with
      | .text => .text
      | .open_ => .open_
      | .sometimes u | .pointer u | .list u => holds w n (t :: seen) u
      | .leaf | .refused | .struct _ => .other

/-- A step of the walk that is still to come. -/
inductive Item where
  /-- A type, with the struct and the place of the field that it is in, unless it is
  in none, and the pointers around it. -/
  | type (t : Nat) (field : Option (Nat × Nat)) (pointers : List Nat)
  /-- The field at place `k` of the struct `t`, whose type is `u`. -/
  | field (t k u : Nat) (tag : Tag)

inductive Outcome where
  /-- The walk ends without a panic. -/
  | clean
  /-- The panic on a type that input can't bind to, which names the type, and the
  struct and the field that it is in, if any. -/
  | refused (t : Nat) (field : Option (Nat × Nat))
  /-- The panic on a tag that the framework doesn't know. -/
  | unknown (t k : Nat)
  /-- The panic on a tag of a field that holds no text. -/
  | misplaced (t k : Nat)
  /-- The analyzer stops, since it can't tell what the framework does. -/
  | other
  /-- The walk isn't over yet. The framework never ends when it never is. -/
  | stuck
  deriving DecidableEq

/-- The walk, for `n` steps, with the calls still to come in a list, as in
`Walk.lean`. `stops` is whether the walk stops at a pointer to itself, as the
analyzer's does. The framework also returns at once for a `*web.Upload` and a
`[]*web.Upload`, which hold nothing that it refuses, so they need no case. -/
def walk (stops : Bool) (w : World) : Nat → List Nat → List Item → Outcome
  | 0, _, _ => .stuck
  | _ + 1, _, [] => .clean
  | n + 1, seen, .field t k u tag :: rest =>
    match tag with
    | .absent => walk stops w n seen (.type u (some (t, k)) [] :: rest)
    | .unknown => .unknown t k
    | .casing =>
      match holds w n [] u with
      | .text => walk stops w n seen (.type u (some (t, k)) [] :: rest)
      | .other => .misplaced t k
      | .open_ => .other
      | .stuck => .stuck
  | n + 1, seen, .type t field pointers :: rest =>
    match w t with
    | .leaf | .text => walk stops w n seen rest
    | .open_ => .other
    | .refused => .refused t field
    | .sometimes u => walk stops w n seen (.type u field [] :: rest)
    | .pointer u =>
      if stops && decide (t ∈ pointers) then .other
      else walk stops w n seen (.type u field (t :: pointers) :: rest)
    | .list u =>
      if t ∈ seen then walk stops w n seen rest
      else walk stops w n (t :: seen) (.type u field [] :: rest)
    | .struct fields =>
      if t ∈ seen then walk stops w n seen rest
      else walk stops w n (t :: seen) (fields.mapIdx (fun k f => .field t k f.1 f.2) ++ rest)

/-- The framework's walk of a form of type `root`. -/
def runtime (w : World) (root n : Nat) : Outcome := walk false w n [] [.type root none []]

/-- The analyzer's: `bindWalk`. -/
def analyze (w : World) (root n : Nat) : Outcome := walk true w n [] [.type root none []]

/-- `w'` is `w` with something in the place of each type parameter. -/
def Fills (w w' : World) : Prop := ∀ t, w t ≠ .open_ → w' t = w t

/-- What a field holds is the same whatever takes the places of the type
parameters, unless one decides. -/
theorem holds_agree {w w' : World} (hw : Fills w w') : ∀ n seen t,
    holds w n seen t = .open_ ∨ holds w n seen t = holds w' n seen t := by
  intro n
  induction n with
  | zero => intros; exact .inr rfl
  | succ n ih =>
    intro seen t
    by_cases hs : t ∈ seen
    · exact .inr (by simp only [holds, hs, ite_true])
    by_cases ho : w t = .open_
    · exact .inl (by simp only [holds, hs, ho, ite_false])
    simp only [holds, hs, ite_false, hw t ho]
    cases hn : w t with
    | open_ => exact absurd hn ho
    | sometimes u => exact ih _ _
    | pointer u => exact ih _ _
    | list u => exact ih _ _
    | leaf => exact .inr rfl
    | text => exact .inr rfl
    | refused => exact .inr rfl
    | struct fields => exact .inr rfl

theorem lockstep {w w' : World} (hw : Fills w w') : ∀ n seen todo,
    walk true w n seen todo = .other ∨ walk true w n seen todo = walk false w' n seen todo := by
  intro n
  induction n with
  | zero => intros; exact .inr rfl
  | succ n ih =>
    intro seen todo
    cases todo with
    | nil => exact .inr rfl
    | cons i rest =>
      cases i with
      | field t k u tag =>
        cases tag with
        | absent => simpa only [walk] using ih _ _
        | unknown => exact .inr rfl
        | casing =>
          simp only [walk]
          rcases holds_agree hw n [] u with h | h
          · exact .inl (by simp only [h])
          · rw [← h]
            cases holds w n [] u with
            | text => exact ih _ _
            | other => exact .inr rfl
            | open_ => exact .inl rfl
            | stuck => exact .inr rfl
      | type t field pointers =>
        by_cases ho : w t = .open_
        · exact .inl (by simp only [walk, ho])
        simp only [walk, hw t ho]
        cases hn : w t with
        | open_ => exact absurd hn ho
        | leaf => exact ih _ _
        | text => exact ih _ _
        | refused => exact .inr rfl
        | sometimes u => exact ih _ _
        | pointer u =>
          simp only [Bool.true_and, Bool.false_and, Bool.false_eq_true, ite_false]
          split
          · exact .inl rfl
          · exact ih _ _
        | list u =>
          simp only
          split <;> exact ih _ _
        | struct fields =>
          simp only
          split <;> exact ih _ _

/-- The analyzer's walk ends as the framework's, or stops. This holds for whatever
types take the places of the type parameters. -/
theorem agree {w w' : World} {root n : Nat} (hw : Fills w w') :
    analyze w root n = .other ∨ analyze w root n = runtime w' root n :=
  lockstep hw _ _ _

/-- A report is the framework's panic, on the same field and type, and when the
analyzer's walk ends without one, so does the framework's. -/
theorem sound {w w' : World} {root n : Nat} {r : Outcome} (hw : Fills w w') (other : r ≠ .other)
    (h : analyze w root n = r) : runtime w' root n = r := by
  rcases agree (root := root) (n := n) hw with h' | h'
  · exact absurd (h.symm.trans h') other
  · exact h'.symm.trans h

/-- When the framework panics in this walk, the analyzer finds the same, unless it
stops. -/
theorem complete {w w' : World} {root n : Nat} {r : Outcome} (hw : Fills w w') (h : runtime w' root n = r) :
    analyze w root n = r ∨ analyze w root n = .other := by
  rcases agree (root := root) (n := n) hw with h' | h'
  · exact .inr h'
  · exact .inl (h'.trans h)

/-- The tag of a form's first field comes before its type, whatever that is. So a
report of an unknown tag needs nothing of the type. -/
theorem tag_first {w w' : World} {root n u : Nat} {fields : List (Nat × Tag)} (hw : Fills w w')
    (hs : w root = .struct ((u, .unknown) :: fields)) :
    analyze w root (n + 2) = .unknown root 0 ∧ runtime w' root (n + 2) = .unknown root 0 := by
  have hs' : w' root = .struct ((u, .unknown) :: fields) := by rw [hw root (by simp [hs]), hs]
  simp [analyze, runtime, walk, hs, hs', List.mapIdx_cons]

/-! ## Each guard is needed -/

/-- `struct{ Value T; Then func() }`, whose first field has a tag when `tagged`. -/
def generic (tagged : Bool) : World
  | 0 => .struct [(1, if tagged then .casing else .absent), (2, .absent)]
  | 1 => .open_
  | 2 => .refused
  | _ => .leaf

/-- The same with a chan for `T`. -/
def filled (tagged : Bool) : World
  | 1 => .refused
  | t => generic tagged t

/-- Going on past a type parameter names another field than the framework. -/
theorem open_needed : Fills (generic false) (filled false) ∧ runtime (filled false) 0 9 = .refused 1 (some (0, 0)) ∧
    analyze (generic false) 0 9 = .other ∧
    analyze (fun t => if t = 1 then .leaf else generic false t) 0 9 = .refused 2 (some (0, 1)) := by
  refine ⟨?_, by decide, by decide, by decide⟩
  intro t h
  match t with
  | 1 => exact absurd rfl h
  | 0 | 2 | _ + 3 => rfl

/-- So does taking a type parameter for text, or for a type that holds none. -/
theorem open_tag_needed : runtime (filled true) 0 9 = .misplaced 0 0 ∧ analyze (generic true) 0 9 = .other ∧
    runtime (fun t => if t = 1 then .text else generic true t) 0 9 = .refused 2 (some (0, 1)) := by decide

/-- `struct{ Knot Knot; Then func() }`, with `type Knot *Knot`. -/
def knot : World
  | 0 => .struct [(1, .absent), (2, .absent)]
  | 1 => .pointer 1
  | 2 => .refused
  | _ => .leaf

/-- The framework never gets out of the pointer, so it never comes to the func. -/
theorem loop_needed : (∀ n, runtime knot 0 n = .stuck) ∧ analyze knot 0 9 = .other := by
  refine ⟨?_, by decide⟩
  have loop : ∀ n field pointers seen rest, walk false knot n seen (.type 1 field pointers :: rest) = .stuck := by
    intro n
    induction n with
    | zero => intros; rfl
    | succ n ih => intros; simp [walk, knot, ih]
  intro n
  match n with
  | 0 => rfl
  | 1 => rfl
  | n + 2 => simp [runtime, walk, knot, loop]

/-- `struct{ Tree Tree; Then func() }`, with `type Tree []Tree`, whose first field
has a tag when `tagged`. -/
def tree (tagged : Bool) : World
  | 0 => .struct [(1, if tagged then .casing else .absent), (2, .absent)]
  | 1 => .list 1
  | 2 => .refused
  | _ => .leaf

/-- A list of itself ends this walk, unlike those of `Walk.lean` and
`Authorize.lean`, and holds no text. -/
theorem tree_ends : runtime (tree false) 0 9 = .refused 2 (some (0, 1)) ∧ runtime (tree true) 0 9 = .misplaced 0 0 := by
  decide

/-- A form with text under a tag, a list of the form itself, and a `Sometimes` of a
pointer to a func. -/
def witness : World
  | 0 => .struct [(1, .casing), (3, .absent), (4, .absent)]
  | 1 => .list 2
  | 2 => .text
  | 3 => .list 0
  | 4 => .sometimes 5
  | 5 => .pointer 6
  | 6 => .refused
  | _ => .leaf

/-- The hypotheses of `sound` can be met, by a form whose first fields pass. -/
theorem sound_witness : runtime witness 0 14 = .refused 6 (some (0, 2)) :=
  sound (w := witness) (fun _ _ => rfl) (by simp) (by decide)

end LaravelGoLint.Validation.Bind

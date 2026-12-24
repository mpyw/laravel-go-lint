/-!
# The walk for a form's Authorize methods

A call of `web.Request` that validates a form walks its type with
`checkAuthorizeSchema` (`web/validate.go:235-328`), after the walk for a
misplaced `validation.Sometimes` (`Walk.lean`) and the one for a type that input
can't bind to. It panics on two fields of one name, and on an `Authorize` method
that it would ignore or can't call: one of another signature, one of a struct
inside the form, or one of an embedded type that it doesn't run.

`walk` is a port of that function. The analyzer's `authorizeWalk`
(`internal/validation/form/authorize.go`) is one too, which differs in two
places: it stops at a type parameter, and at a type that holds itself without a
struct between. `runtime` is the framework, and `analyze` the analyzer.

`agree`: the analyzer's walk ends as the framework's does, or stops. So a report
is the panic of the framework, on the same struct or embedded field (`sound`),
and when the framework panics here, the analyzer reports it or stops first
(`complete`). `twice_first` and `own_first` give the order in a struct.

`TestAuthorizeWalkAgreesWithLean` holds the analyzer to `analyze`, and
`TestWalkAgreesWithTheFramework` the analyzer to the framework, both on
generated types.
-/

namespace LaravelGoLint.Validation.Authorize

/-- A field that a struct embeds, as the walk reads it. One that no case covers,
such as an embedded struct that its tag names, isn't here. -/
inductive Embed where
  /-- An exported struct without a name in its tag, whose methods run where the
  struct's do: `isExportedEmbed` (`web/validate.go:331`). -/
  | walked (t : Nat)
  /-- An exported interface with an `Authorize` method, and whether the framework
  can call that. -/
  | interface (right : Bool)
  /-- A type with an `Authorize` method that the framework never runs: one that
  isn't exported, or isn't a struct. -/
  | refused
  deriving DecidableEq

/-- A struct type, as the walk reads it. Types are numbers. -/
structure Struct where
  /-- Whether two fields at one depth claim one name: `dot.DuplicateName`. -/
  twice : Bool
  /-- Its `Authorize` method, when it is its own or no embedded type runs one
  (`web/validate.go:271`), and whether the framework can call that. A type
  parameter can change the method's signature, and `Fills` leaves that out:
  `TypeWords` gives no words for such a struct, so the analyzer is silent in Go,
  outside the proof. -/
  method : Option Bool
  /-- The fields that it embeds, in order. -/
  embeds : List Embed
  /-- The types of `dot.Fields`: the fields that input names, those of the
  embedded structs included. -/
  fields : List Nat
  deriving DecidableEq

inductive Node where
  /-- A type that holds no other, such as a string or an interface, or a map whose
  keys aren't strings. -/
  | leaf
  /-- A type parameter, which the analyzer meets, and the framework doesn't. -/
  | open_
  | sometimes (value : Nat)
  | pointer (elem : Nat)
  /-- A slice, an array, or a map with string keys. -/
  | list (elem : Nat)
  | struct (s : Struct)
  deriving DecidableEq

abbrev World := Nat → Node

/-- A step of the walk that is still to come. `nested` is whether it is inside
the form: `!allowAuthorize`. -/
inductive Item where
  /-- A type, with the wrappers around it since the last struct. -/
  | type (t : Nat) (nested : Bool) (wraps : List Nat)
  /-- The embedded field at place `k` of the struct `t`. -/
  | embed (t k : Nat) (e : Embed) (nested : Bool)

inductive Outcome where
  /-- The walk ends without a panic. -/
  | clean
  /-- The panic on two fields of one name, which names the struct. -/
  | twice (t : Nat)
  /-- The panic on a method that the framework would ignore. -/
  | ignored (t : Nat)
  /-- The panic on a method of a struct inside the form. -/
  | nested (t : Nat)
  /-- The panic on an embedded field, which names its type. -/
  | embed (t k : Nat)
  /-- The analyzer stops, since it can't tell what the framework does. -/
  | other
  /-- The walk isn't over yet. The framework's stack overflows when it never is. -/
  | stuck
  deriving DecidableEq

/-- What the struct `s` of type `t` adds to the walk: its embedded fields, then
its named ones, which are inside the form. -/
def Struct.items (t : Nat) (nested : Bool) (s : Struct) : List Item :=
  s.embeds.mapIdx (fun k e => .embed t k e nested) ++ s.fields.map (.type · true [])

/-- The walk, for `n` steps, with the calls still to come in a list, as in
`Walk.lean`. `seen` is keyed by the struct and by whether it is inside the form:
`authSeenKey` (`web/validate.go:172`). `stops` is whether the walk stops at a type
that holds itself, as the analyzer's does. -/
def walk (stops : Bool) (w : World) : Nat → List (Nat × Bool) → List Item → Outcome
  | 0, _, _ => .stuck
  | _ + 1, _, [] => .clean
  | n + 1, seen, .embed t k e nested :: rest =>
    match e with
    | .walked u => walk stops w n seen (.type u nested [] :: rest)
    | .interface right => if !right || nested then .embed t k else walk stops w n seen rest
    | .refused => .embed t k
  | n + 1, seen, .type t nested wraps :: rest =>
    match w t with
    | .leaf => walk stops w n seen rest
    | .open_ => .other
    | .sometimes v => walk stops w n seen (.type v nested wraps :: rest)
    | .pointer e =>
      if stops && decide (t ∈ wraps) then .other else walk stops w n seen (.type e nested (t :: wraps) :: rest)
    | .list e =>
      if stops && decide (t ∈ wraps) then .other else walk stops w n seen (.type e true (t :: wraps) :: rest)
    | .struct s =>
      if (t, nested) ∈ seen then walk stops w n seen rest
      else if s.twice then .twice t
      else if s.method = some false then .ignored t
      else if s.method = some true && nested then .nested t
      else walk stops w n ((t, nested) :: seen) (s.items t nested ++ rest)

/-- The framework's walk of a form of type `root`. -/
def runtime (w : World) (root n : Nat) : Outcome := walk false w n [] [.type root false []]

/-- The analyzer's: `authorizeWalk`. -/
def analyze (w : World) (root n : Nat) : Outcome := walk true w n [] [.type root false []]

/-- `w'` is `w` with something in the place of each type parameter. -/
def Fills (w w' : World) : Prop := ∀ t, w t ≠ .open_ → w' t = w t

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
      | embed t k e nested =>
        cases e with
        | walked u => simpa only [walk] using ih _ _
        | interface right =>
          simp only [walk]
          split
          · exact .inr rfl
          · exact ih _ _
        | refused => exact .inr rfl
      | type t nested wraps =>
        by_cases ho : w t = .open_
        · exact .inl (by simp only [walk, ho])
        simp only [walk, hw t ho]
        cases hn : w t with
        | open_ => exact absurd hn ho
        | leaf => exact ih _ _
        | sometimes v => exact ih _ _
        | pointer e =>
          simp only [Bool.true_and, Bool.false_and, Bool.false_eq_true, ite_false]
          split
          · exact .inl rfl
          · exact ih _ _
        | list e =>
          simp only [Bool.true_and, Bool.false_and, Bool.false_eq_true, ite_false]
          split
          · exact .inl rfl
          · exact ih _ _
        | struct s =>
          simp only
          split
          · exact ih _ _
          · split
            · exact .inr rfl
            · split
              · exact .inr rfl
              · split
                · exact .inr rfl
                · exact ih _ _

/-- The analyzer's walk ends as the framework's, or stops. This holds for whatever
types take the places of the type parameters. -/
theorem agree {w w' : World} {root n : Nat} (hw : Fills w w') :
    analyze w root n = .other ∨ analyze w root n = runtime w' root n :=
  lockstep hw _ _ _

/-- A report is the framework's panic, on the same struct or embedded field, and
when the analyzer's walk ends without one, so does the framework's. -/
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

/-- Two fields of one name in the form come before its `Authorize` method. So a
report of the method needs nothing of the names, and one of the names nothing of
the method. -/
theorem twice_first {w w' : World} {root n : Nat} {s : Struct} (hw : Fills w w') (hs : w root = .struct s)
    (ht : s.twice = true) : analyze w root (n + 1) = .twice root ∧ runtime w' root (n + 1) = .twice root := by
  have hs' : w' root = .struct s := by rw [hw root (by simp [hs]), hs]
  simp [analyze, runtime, walk, hs, hs', ht]

/-- The form's own `Authorize` method comes before every problem of what the form
embeds and holds. -/
theorem own_first {w w' : World} {root n : Nat} {s : Struct} (hw : Fills w w') (hs : w root = .struct s)
    (ht : s.twice = false) (hm : s.method = some false) :
    analyze w root (n + 1) = .ignored root ∧ runtime w' root (n + 1) = .ignored root := by
  have hs' : w' root = .struct s := by rw [hw root (by simp [hs]), hs]
  simp [analyze, runtime, walk, hs, hs', ht, hm]

/-! ## Each guard is needed -/

/-- `struct{ Guard; Billing Guard }`, where the framework can call `Guard`'s
method. -/
def both : World
  | 0 => .struct ⟨false, none, [.walked 1], [1]⟩
  | 1 => .struct ⟨false, some true, [], []⟩
  | _ => .leaf

/-- The walk goes to one struct twice when it is once at the top level of the form
and once inside it. By its type alone, the second would be skipped, and with it a
method that never runs. -/
theorem key_needed : runtime both 0 9 = .nested 1 ∧ analyze both 0 9 = .nested 1 ∧
    walk false both 9 [(1, true)] [.type 0 false []] = .clean := by decide

/-- `struct{ Guard *Guard }` and `struct{ *Guard }`: only a named field makes a
struct nested, and a pointer changes nothing. -/
theorem pointer_keeps_level :
    runtime (fun | 0 => .struct ⟨false, none, [], [2]⟩ | 2 => .pointer 1 | t => both t) 0 9 = .nested 1 ∧
    runtime (fun | 0 => .struct ⟨false, none, [.walked 2], []⟩ | 2 => .pointer 1 | t => both t) 0 9 = .clean := by
  decide

/-- `struct{ Tree Tree; Guard Guard }`, with `type Tree []Tree`. -/
def tree : World
  | 0 => .struct ⟨false, none, [], [2, 1]⟩
  | 1 => .struct ⟨false, some true, [], []⟩
  | 2 => .list 2
  | _ => .leaf

/-- The framework never ends on the tree, so it never comes to the guard. -/
theorem loop_needed : (∀ n, runtime tree 0 n = .stuck) ∧ analyze tree 0 9 = .other := by
  refine ⟨?_, by decide⟩
  have loop : ∀ n nested wraps seen rest, walk false tree n seen (.type 2 nested wraps :: rest) = .stuck := by
    intro n
    induction n with
    | zero => intros; rfl
    | succ n ih => intros; simp [walk, tree, ih]
  intro n
  match n with
  | 0 => rfl
  | n + 1 => simp [runtime, walk, tree, Struct.items, loop]

/-- `struct{ Value T; Guard Guard }`. -/
def generic : World
  | 0 => .struct ⟨false, none, [], [2, 1]⟩
  | 1 => .struct ⟨false, some true, [], []⟩
  | 2 => .open_
  | _ => .leaf

/-- The same with a struct for `T` whose method the framework would ignore. -/
def filled : World
  | 2 => .struct ⟨false, some false, [], []⟩
  | t => generic t

/-- Going on past a type parameter names another struct than the framework. -/
theorem open_needed : Fills generic filled ∧ runtime filled 0 9 = .ignored 2 ∧ analyze generic 0 9 = .other ∧
    analyze (fun t => if t = 2 then .leaf else generic t) 0 9 = .nested 1 := by
  refine ⟨?_, by decide, by decide, by decide⟩
  intro t h
  match t with
  | 2 => exact absurd rfl h
  | 0 | 1 | _ + 3 => rfl

/-- A form that embeds a struct with a right method, an interface with a wrong
one, and an unexported type. -/
def witness : World
  | 0 => .struct ⟨false, none, [.walked 1, .interface false, .refused], [2]⟩
  | 1 => .struct ⟨false, some true, [], []⟩
  | _ => .leaf

/-- The hypotheses of `sound` can be met, by a form whose first embedded struct
passes. -/
theorem sound_witness : runtime witness 0 9 = .embed 0 1 :=
  sound (w := witness) (fun _ _ => rfl) (by simp) (by decide)

end LaravelGoLint.Validation.Authorize

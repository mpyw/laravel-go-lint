/-!
# Running a form's Authorize methods on nil

Once `checkAuthorizeSchema` accepts a form (`Authorize.lean`), a validating call
of `web.Request` runs the `Authorize` methods of the form and of what it embeds,
with `authorizeStruct` (`web/validate.go:181-233`). It does so before it binds any
input. It panics on an embedded pointer or interface that is nil and has such a
method. Each is nil in a form that the call makes, unless a method that ran before
set it.

`run` is a port of that function, on a form whose pointers and interfaces are set
or not. `analyze` is the analyzer's `authorizeOnNil`
(`internal/validation/form/authorize.go`), which reads the type alone.

`agree`: the framework ends as the analyzer says, unless one of the form's methods
refuses the request, or the analyzer stops. So a report is the panic of each
request that the form's methods let through (`sound`), and when one panics here,
the analyzer reports it or stops first (`complete`). `filled_needed` and
`refusal_needed` show what the two exceptions are for.

`TestAuthorizeOnNilAgreesWithLean` holds the analyzer to `analyze`, and
`TestWalkAgreesWithTheFramework` the analyzer to the framework, both on generated
types.
-/

namespace LaravelGoLint.Validation.Nil

/-- A field that a struct embeds, as the framework reads it. One that it runs
nothing of isn't here: a field that `isExportedEmbed` refuses, and a pointer to a
struct without an `Authorize` method at any depth, which the framework skips when
it is nil, and finds nothing in otherwise. -/
inductive Embed where
  /-- A struct, by value. -/
  | value (t : Nat)
  /-- A pointer to a struct that has an `Authorize` method, or that embeds a type
  with one: `structOrEmbedHasAuthorize` (`web/validate.go:342`). -/
  | pointer (t : Nat)
  /-- An interface with an `Authorize` method. -/
  | interface
  deriving DecidableEq

/-- The receiver of an `Authorize` method that a struct declares itself. -/
inductive Receiver where
  | value
  | pointer
  deriving DecidableEq

structure Struct where
  own : Option Receiver
  /-- The fields that it embeds, in order. -/
  embeds : List Embed
  deriving DecidableEq

abbrev World := Nat → Struct

/-- A place in the form: the embedded fields that lead to it. -/
abbrev Path := List Nat

/-- Which of the form's embedded pointers and interfaces are set. -/
abbrev State := Path → Bool

/-- What the application's methods do, each named by the place of its struct or
interface. This is free. -/
structure Methods where
  refuses : Path → Bool
  /-- The form after a method of a pointer receiver. `Local` says what it can't
  reach. -/
  sets : Path → State → State

/-- A method of a pointer receiver changes only the struct that it is called on, and
what that embeds. -/
def Methods.Local (m : Methods) : Prop := ∀ p s q, ¬ p <+: q → m.sets p s q = s q

inductive Outcome where
  /-- No panic. -/
  | clean
  /-- A method returns an error, and so does the call. -/
  | refused
  /-- The panic on the embedded field at place `k` of the struct `t`. -/
  | nil (t k : Nat)
  /-- The analyzer stops, since the field may be nil or not. -/
  | other
  /-- The walk isn't over yet. -/
  | stuck
  deriving DecidableEq

/-- A step that is still to come. `filled` is the analyzer's: whether the pointers
in it may be set. `run` carries it, and doesn't read it. -/
inductive Item where
  | struct (p : Path) (t : Nat) (filled : Bool)
  /-- The embedded field at place `k` of the struct `t`, which is at `p`. -/
  | embed (p : Path) (t k : Nat) (e : Embed) (filled : Bool)

/-- What the struct `s` of type `t` adds to the walk. Its own method may set what it
embeds, when its receiver is a pointer. -/
def Struct.items (s : Struct) (p : Path) (t : Nat) (filled : Bool) : List Item :=
  s.embeds.mapIdx fun k e => .embed p t k e (filled || s.own == some .pointer)

/-- `authorizeStruct`, for `n` steps, with the calls still to come in a list. It skips
a pointer that it is already inside of, which `run` leaves out: no theorem says
anything of a walk that goes through a pointer. -/
def run (w : World) (m : Methods) : Nat → State → List Item → Outcome
  | 0, _, _ => .stuck
  | _ + 1, _, [] => .clean
  | n + 1, s, .struct p t filled :: rest =>
    match (w t).own with
    | none => run w m n s ((w t).items p t filled ++ rest)
    | some r =>
      if m.refuses p then .refused
      else run w m n (if r = .pointer then m.sets p s else s) ((w t).items p t filled ++ rest)
  | n + 1, s, .embed p t k e filled :: rest =>
    match e with
    | .value u => run w m n s (.struct (p ++ [k]) u filled :: rest)
    | .pointer u => if s (p ++ [k]) then run w m n s (.struct (p ++ [k]) u filled :: rest) else .nil t k
    | .interface =>
      if s (p ++ [k]) then (if m.refuses (p ++ [k]) then .refused else run w m n s rest) else .nil t k

/-- `authorizeOnNil`, for `n` steps. -/
def analyze (w : World) : Nat → List Item → Outcome
  | 0, _ => .stuck
  | _ + 1, [] => .clean
  | n + 1, .struct p t filled :: rest =>
    analyze w n ((w t).items p t filled ++ rest)
  | n + 1, .embed p t k e filled :: rest =>
    match e with
    | .value u => analyze w n (.struct (p ++ [k]) u filled :: rest)
    | .pointer _ | .interface => if filled then .other else .nil t k

/-- The place of an item. -/
def Item.at : Item → Path
  | .struct p _ _ => p
  | .embed p _ k _ _ => p ++ [k]

def Item.filled : Item → Bool
  | .struct _ _ f => f
  | .embed _ _ _ _ f => f

/-- No place is inside both. -/
def Apart (p q : Path) : Prop := ∀ x, p <+: x → ¬ q <+: x

/-- The items are apart, and nothing is set in one that the analyzer calls unfilled. -/
def Holds (s : State) (todo : List Item) : Prop :=
  todo.Pairwise (fun i j => Apart i.at j.at) ∧ ∀ i ∈ todo, i.filled = false → ∀ q, i.at <+: q → s q = false

theorem apart_embeds {p : Path} {i j : Nat} (h : i ≠ j) : Apart (p ++ [i]) (p ++ [j]) := by
  rintro x ⟨a, rfl⟩ ⟨b, hb⟩
  simp only [List.append_assoc, List.singleton_append, List.append_cancel_left_eq, List.cons.injEq] at hb
  exact h hb.1.symm

theorem apart_inside {p q : Path} {k : Nat} (h : Apart p q) : Apart (p ++ [k]) q :=
  fun x hx => h x ((List.prefix_append p [k]).trans hx)

/-- A struct's embedded fields take its place. `s'` is the form once the struct's own
method ran. -/
theorem holds_items {w : World} {s s' : State} {p : Path} {t : Nat} {filled : Bool} {rest : List Item}
    (h : Holds s (.struct p t filled :: rest)) (outside : ∀ q, ¬ p <+: q → s' q = s q)
    (kept : (w t).own ≠ some .pointer → s' = s) : Holds s' ((w t).items p t filled ++ rest) := by
  obtain ⟨hp, hs⟩ := h
  rw [List.pairwise_cons] at hp
  constructor
  · rw [List.pairwise_append]
    refine ⟨?_, hp.2, ?_⟩
    · rw [List.pairwise_iff_getElem]
      intro i j hi hj hij
      simp only [Struct.items, List.getElem_mapIdx, Item.at]
      exact apart_embeds (Nat.ne_of_lt hij)
    · intro a ha b hb
      simp only [Struct.items, List.mem_mapIdx] at ha
      obtain ⟨k, _, rfl⟩ := ha
      exact apart_inside (hp.1 b hb)
  · intro i hi hf q hq
    rw [List.mem_append] at hi
    rcases hi with hi | hi
    · simp only [Struct.items, List.mem_mapIdx] at hi
      obtain ⟨k, _, rfl⟩ := hi
      simp only [Item.filled, Bool.or_eq_false_iff, beq_eq_false_iff_ne] at hf
      rw [kept hf.2]
      exact hs _ (List.mem_cons_self ..) hf.1 q ((List.prefix_append p [k]).trans hq)
    · rw [outside q fun h => hp.1 i hi q h hq]
      exact hs i (List.mem_cons_of_mem _ hi) hf q hq

/-- An embedded struct takes the place of its field. -/
theorem holds_value {s : State} {p : Path} {t k u : Nat} {e : Embed} {filled : Bool} {rest : List Item}
    (h : Holds s (.embed p t k e filled :: rest)) : Holds s (.struct (p ++ [k]) u filled :: rest) := by
  obtain ⟨hp, hs⟩ := h
  rw [List.pairwise_cons] at hp
  refine ⟨List.pairwise_cons.2 ⟨hp.1, hp.2⟩, ?_⟩
  intro i hi hf q hq
  rcases List.mem_cons.1 hi with rfl | hi
  · exact hs _ (List.mem_cons_self ..) hf q hq
  · exact hs i (List.mem_cons_of_mem _ hi) hf q hq

theorem lockstep {w : World} {m : Methods} (hm : m.Local) : ∀ n s todo, Holds s todo →
    analyze w n todo = .other ∨ run w m n s todo = .refused ∨ run w m n s todo = analyze w n todo := by
  intro n
  induction n with
  | zero => intros; exact .inr (.inr rfl)
  | succ n ih =>
    intro s todo h
    cases todo with
    | nil => exact .inr (.inr rfl)
    | cons i rest =>
      cases i with
      | struct p t filled =>
        simp only [run, analyze]
        cases ho : (w t).own with
        | none => exact ih _ _ (holds_items h (fun _ _ => rfl) (fun _ => rfl))
        | some r =>
          simp only
          split
          · exact .inr (.inl rfl)
          · refine ih _ _ (holds_items h ?_ ?_)
            · intro q hq
              split
              · exact hm p s q hq
              · rfl
            · intro hr
              rw [ite_eq_right]
              rintro rfl
              exact hr ho
      | embed p t k e filled =>
        cases e with
        | value u => exact ih _ _ (holds_value h)
        | pointer u =>
          cases filled with
          | true => exact .inl rfl
          | false =>
            have := h.2 _ (List.mem_cons_self ..) rfl (p ++ [k]) (List.prefix_refl _)
            exact .inr (.inr (by simp [run, analyze, this]))
        | interface =>
          cases filled with
          | true => exact .inl rfl
          | false =>
            have := h.2 _ (List.mem_cons_self ..) rfl (p ++ [k]) (List.prefix_refl _)
            exact .inr (.inr (by simp [run, analyze, this]))

/-- The form as a call starts with it. `fresh` is whether the call shows a new one, as
`Validate` makes. -/
def Starts (fresh : Bool) (s : State) : Prop := fresh = true → ∀ q, s q = false

/-- The framework ends as the analyzer says, unless a method refuses the request, or
the analyzer stops. -/
theorem agree {w : World} {m : Methods} {s : State} {fresh : Bool} {root n : Nat} (hm : m.Local)
    (hs : Starts fresh s) :
    analyze w n [.struct [] root !fresh] = .other ∨ run w m n s [.struct [] root !fresh] = .refused ∨
      run w m n s [.struct [] root !fresh] = analyze w n [.struct [] root !fresh] := by
  refine lockstep hm _ _ _ ⟨List.pairwise_singleton .., ?_⟩
  intro i hi hf q _
  cases List.mem_singleton.1 hi
  exact hs (by simpa [Item.filled] using hf) q

/-- A report is the framework's panic, on the same field, for each request that the
form's methods let through. -/
theorem sound {w : World} {m : Methods} {s : State} {fresh : Bool} {root n t k : Nat} (hm : m.Local)
    (hs : Starts fresh s) (h : analyze w n [.struct [] root !fresh] = .nil t k) :
    run w m n s [.struct [] root !fresh] = .refused ∨ run w m n s [.struct [] root !fresh] = .nil t k := by
  rcases agree (w := w) (root := root) (n := n) hm hs with h' | h' | h'
  · rw [h] at h'; cases h'
  · exact .inl h'
  · exact .inr (h'.trans h)

/-- When the framework panics on nil, the analyzer finds the same, unless it stops. -/
theorem complete {w : World} {m : Methods} {s : State} {fresh : Bool} {root n t k : Nat} (hm : m.Local)
    (hs : Starts fresh s) (h : run w m n s [.struct [] root !fresh] = .nil t k) :
    analyze w n [.struct [] root !fresh] = .nil t k ∨ analyze w n [.struct [] root !fresh] = .other := by
  rcases agree (w := w) (root := root) (n := n) hm hs with h' | h' | h'
  · exact .inr h'
  · rw [h] at h'; cases h'
  · exact .inl (h'.symm.trans h)

/-! ## Each guard is needed -/

/-- `struct{ *Guard }`, whose own `Authorize` method has the receiver `own`. -/
def guarded (own : Option Receiver) : World
  | 0 => ⟨own, [.pointer 1]⟩
  | _ => ⟨some .value, []⟩

def nothing : State := fun _ => false

/-- A method that sets every pointer of its struct. -/
def filling : Methods := ⟨fun _ => false, fun p s q => p.isPrefixOf q || s q⟩

theorem filling_local : filling.Local := by
  intro p s q h
  have : p.isPrefixOf q = false := by
    rw [Bool.eq_false_iff]
    exact fun h' => h (List.isPrefixOf_iff_prefix.1 h')
  simp [filling, this]

/-- The form's own method may set the pointer, and nothing then panics. One of a value
receiver has a copy, so the call panics all the same. A form that the call is given
may have the pointer from the start. -/
theorem filled_needed :
    run (guarded (some .pointer)) filling 9 nothing [.struct [] 0 false] = .clean ∧
    analyze (guarded (some .pointer)) 9 [.struct [] 0 false] = .other ∧
    run (guarded (some .value)) filling 9 nothing [.struct [] 0 false] = .nil 0 0 ∧
    analyze (guarded (some .value)) 9 [.struct [] 0 false] = .nil 0 0 ∧
    run (guarded none) filling 9 (fun _ => true) [.struct [] 0 true] = .clean ∧
    analyze (guarded none) 9 [.struct [] 0 true] = .other := by decide

/-- A request that the form's own method refuses doesn't come to the pointer. -/
theorem refusal_needed :
    run (guarded (some .value)) ⟨fun _ => true, fun _ s => s⟩ 9 nothing [.struct [] 0 false] = .refused := by
  decide

/-- `struct{ Desk; *Guard }`, where `Desk` has a method of a pointer receiver. -/
def beside : World
  | 0 => ⟨none, [.value 1, .pointer 2]⟩
  | 1 => ⟨some .pointer, []⟩
  | _ => ⟨some .value, []⟩

/-- The hypotheses of `sound` can be met, by a form that embeds a struct whose method
sets all that it can reach, which isn't the pointer beside it. -/
theorem sound_witness : run beside filling 9 nothing [.struct [] 0 (!true)] = .refused ∨
    run beside filling 9 nothing [.struct [] 0 (!true)] = .nil 0 1 :=
  sound filling_local (fun _ _ => rfl) (by decide)

end LaravelGoLint.Validation.Nil

/-!
# The walk over a form's type

Before the framework reads any rule, it walks the type of a form and
panics on a `validation.Sometimes` that isn't the type of a struct's named
field. It has two such walks: `checkSometimes`
(`internal/dot/struct.go:214-248`), for a call of `web.Request`, and
`checkSchema` (`validation/structs.go:446-499`), last for such a call that
validates, and alone for `validation.Validate`. Between the two, a call of
`web.Request` makes the walk of `Bind.lean`, and one that validates also that of
`Authorize.lean`.
The second also panics on two fields of one name, on a name with path syntax,
on a struct's `Rules` method that it can't call, and on a `Rules` method that
an embedded type, or a struct that reads text, has where it can't call or reach
it.

The analyzer's `walk` (`internal/validation/form/form.go`) is a port of the
two. So `walk` here is one port for both, and `Guards` holds where they
differ. `runtime` is the framework, and `analyze` the analyzer, which stops
where the framework stops, or may, without a report.

`sound`: a report is the panic of the framework, in the same words, so also
the first, and when the analyzer's walk ends without one, so does the
framework's. `bind_exact`: a binding call with every type known panics
exactly when it is reported. `found_misplaced` and `bind_complete` say what
the walk itself finds, without its order. `refused_first`: a form's own `Rules`
method comes before every other problem of `checkSchema`, and `twice_first`:
two fields of one name come next. `syntax_in_order`: a name with path syntax
comes in its field's turn.
`embed_witness` shows that a report of an embedded type can be made.

`TestWalkAgreesWithLean` holds the analyzer to `analyze`, and
`TestWalkAgreesWithTheFramework` the analyzer to the framework, both on
generated types.
-/

namespace LaravelGoLint.Validation.Walk

/-- What the analyzer makes of the types that a struct embeds: `mayRefuseEmbeds`
and `refusedEmbed`. -/
inductive Embeds where
  /-- None may be refused. -/
  | goesOn
  /-- One may be, and `refusedEmbed` refuses none, so the walk ends without a
  report. -/
  | stops
  /-- The embedded field at this place is refused. -/
  | panics (field : Nat)
  deriving DecidableEq

/-- A struct type, as the walks read it. Types are numbers. -/
structure Struct where
  /-- The types of the embedded structs whose fields are the struct's own. A
  pointer to a struct is a type of its own. -/
  embeds : List Nat
  /-- The types of `dot.Fields`: the fields that input names, those of the
  embedded structs included, and whether the name of each has path syntax. -/
  fields : List (Nat × Bool)
  /-- Whether two fields at one depth claim one name: `dot.DuplicateName`. The
  analyzer's `inputFields` says the same, and `TestWalkAgreesWithTheFramework`
  holds it to that. -/
  twice : Bool
  /-- Whether it reads text, so that `checkSchema` takes it as a scalar. -/
  text : Bool
  /-- Whether `checkSchema` can't call its `Rules` method: `checkMethods`
  panics on it. The analyzer's `refusedRules` says the same.
  `TestWalkAgreesWithTheFramework` holds it to that. A type parameter can change
  the method's signature, as in `func (Page[T]) Rules() T`, and `Fills` leaves
  that out: `TypeWords` gives no words for such a struct, so the analyzer is
  silent in Go, outside the proof. -/
  refuses : Bool
  /-- The place of the embedded field that `checkSchema` panics on, for a
  `Rules` method that it can't call or reach: `checkAnonymousEmbeds`. -/
  fails : Option Nat
  /-- What the analyzer says of it. -/
  check : Embeds
  /-- Whether `checkSchema` panics on it as a scalar, for a `Rules` method of
  its own or of a type it embeds: `structOrEmbedHasRules`. -/
  scalarFails : Bool
  /-- Whether the analyzer reports that: `hasRules`. -/
  scalarReports : Bool
  /-- Whether the analyzer thinks that it may, without a report:
  `mayHaveMethod`. -/
  scalarDoubt : Bool
  deriving DecidableEq

inductive Node where
  /-- A type that holds no other, such as a string or an interface, or a
  map whose keys aren't strings. -/
  | leaf
  /-- A type parameter, which the analyzer meets, and the framework
  doesn't. -/
  | open_
  | sometimes (value : Nat)
  /-- A pointer, a slice, an array, or a map with string keys. -/
  | wrap (elem : Nat)
  | struct (s : Struct)
  deriving DecidableEq

abbrev World := Nat → Node

/-- A call of the walk that is still to come: the type, whether it is a
named field's, the wrappers around it since the last struct, and, when it is
the field of a name that `checkSchema` refuses, the struct and the field's place
in it. -/
structure Item where
  t : Nat
  direct : Bool
  wraps : List Nat
  syntaxOf : Option (Nat × Nat) := none

inductive Outcome where
  /-- The walk ends without a panic. -/
  | clean
  /-- The panic on a misplaced Sometimes, which names its type. -/
  | found (t : Nat)
  /-- The panic on a struct's `Rules` method, which names the struct. -/
  | refused (t : Nat)
  /-- The panic on two fields of one name, which names the struct. -/
  | twice (t : Nat)
  /-- The panic on a name with path syntax, which names the struct and the
  field. -/
  | badName (t field : Nat)
  /-- The panic on a type that a struct embeds, which names the struct and the
  field's place in it. -/
  | embed (t field : Nat)
  /-- The panic on a struct that reads text and has a `Rules` method, which names
  it. -/
  | scalar (t : Nat)
  /-- The analyzer stops without a report: the framework may panic. -/
  | other
  /-- The walk isn't over yet. The framework's stack overflows when it
  never is. -/
  | stuck
  deriving DecidableEq

structure Guards where
  /-- `checkSchema`, not `checkSometimes`. -/
  schema : Bool
  /-- Whether the call gives rules for the form, so that `checkSchema` doesn't
  look at the form's own `Rules` method: `skipOwnRules`. -/
  skip : Bool
  /-- How the walk ends at a struct, of a number, taken as a scalar or not,
  for a type that it embeds or a method of a scalar. -/
  stop : Bool → Nat → Struct → Option Outcome
  /-- Whether the walk stops at a type that holds itself without a struct
  between, on which `checkSchema` never ends. -/
  loops : Bool

/-- Where the framework's walk panics. -/
def fails (scalar : Bool) (t : Nat) (s : Struct) : Option Outcome :=
  if scalar then (if s.scalarFails then some (.scalar t) else none)
  else s.fails.map (.embed t)

/-- Where the analyzer's ends. -/
def doubts (scalar : Bool) (t : Nat) (s : Struct) : Option Outcome :=
  if scalar then
    if s.scalarReports then some (.scalar t) else if s.scalarDoubt then some .other else none
  else
    match s.check with
    | .goesOn => none
    | .stops => some .other
    | .panics k => some (.embed t k)

/-- What the struct `s` of type `t` adds to the walk: its embedded structs, then
its named fields. -/
def Struct.items (g : Guards) (t : Nat) (s : Struct) : List Item :=
  s.embeds.map (⟨·, false, [], none⟩) ++
    s.fields.mapIdx (fun k f => ⟨f.1, true, [], if g.schema && f.2 then some (t, k) else none⟩)

/-- The walk, for `n` steps. The functions in Go call themselves for each
type inside a type. Nothing happens after such a call, so the calls still to
come are a list here. -/
def walk (g : Guards) (w : World) : Nat → List Nat → List Item → Outcome
  | 0, _, _ => .stuck
  | _ + 1, _, [] => .clean
  | n + 1, seen, i :: rest =>
    match i.syntaxOf with
    | some (t, k) => .badName t k
    | none =>
    match w i.t with
    | .sometimes v =>
      if i.direct then walk g w n seen (⟨v, false, i.wraps, none⟩ :: rest) else .found i.t
    | .open_ => .other
    | .struct s =>
      if g.schema && !seen.isEmpty && s.text then
        match g.stop true i.t s with
        | some o => o
        | none => walk g w n seen rest
      else if g.schema && !(g.skip && seen.isEmpty) && s.refuses then .refused i.t
      else if i.t ∈ seen then walk g w n seen rest
      else if g.schema && s.twice then .twice i.t
      else
        match if g.schema then g.stop false i.t s else none with
        | some o => o
        | none => walk g w n (i.t :: seen) (s.items g i.t ++ rest)
    | .leaf =>
      if g.schema || decide (i.t ∈ seen) then walk g w n seen rest
      else walk g w n (i.t :: seen) rest
    | .wrap e =>
      if g.schema then
        if g.loops && decide (i.t ∈ i.wraps) then .other
        else walk g w n seen (⟨e, false, i.t :: i.wraps, none⟩ :: rest)
      else if i.t ∈ seen then walk g w n seen rest
      else walk g w n (i.t :: seen) (⟨e, false, i.t :: i.wraps, none⟩ :: rest)

/-- The framework's walk of a form of type `root`. `checkSchema` is told
whether a struct is inside another. Its form is a struct, so that is whether
it has seen one. -/
def runtime (schema skip : Bool) (w : World) (root n : Nat) : Outcome :=
  walk ⟨schema, skip, fails, false⟩ w n [] [⟨root, false, [], none⟩]

/-- The analyzer's: the first walk of `form.Bound`, before `Bind.analyze`, or, with
`schema`, `form.Validated`. `form.Requested` is `form.Bound`, then
`Authorize.analyze`, then the second. -/
def analyze (schema skip : Bool) (w : World) (root n : Nat) : Outcome :=
  walk ⟨schema, skip, doubts, true⟩ w n [] [⟨root, false, [], none⟩]

/-! ## A report is the framework's panic -/

/-- `w'` is `w` with something in the place of each type parameter. -/
def Fills (w w' : World) : Prop := ∀ t, w t ≠ .open_ → w' t = w t

/-- Where the analyzer doesn't stop in silence, it says of a struct what the
framework does: that it goes on, or the same panic. No proof covers it:
`TestWalkAgreesWithTheFramework` generates such structs. -/
def Agrees (w : World) : Prop :=
  ∀ t s scalar, w t = .struct s → doubts scalar t s ≠ some .other → doubts scalar t s = fails scalar t s

theorem lockstep {schema skip : Bool} {w w' : World} (hw : Fills w w') (hd : Agrees w) :
    ∀ n seen todo r, r ≠ .stuck → r ≠ .other →
      walk ⟨schema, skip, doubts, true⟩ w n seen todo = r →
      walk ⟨schema, skip, fails, false⟩ w' n seen todo = r := by
  intro n
  induction n with
  | zero =>
    intro seen todo r hr _ h
    simp only [walk] at h
    exact absurd h.symm hr
  | succ n ih =>
    intro seen todo r hr other h
    cases todo with
    | nil => simpa [walk] using h
    | cons i rest =>
      cases hs : i.syntaxOf with
      | some _ => simpa only [walk, hs] using h
      | none =>
      by_cases ho : w i.t = .open_
      · simp only [walk, hs, ho] at h
        exact absurd h.symm other
      have hi := hw i.t ho
      simp only [walk, hs, hi] at h ⊢
      cases hn : w i.t with
      | open_ => exact absurd hn ho
      | leaf =>
        simp only [hn] at h ⊢
        split at h <;> rename_i c <;> simp only [c] <;> exact ih _ _ _ hr other h
      | sometimes v =>
        simp only [hn] at h ⊢
        split at h <;> rename_i c <;> simp only [c]
        · exact ih _ _ _ hr other h
        · exact h
      | wrap e =>
        simp only [hn] at h ⊢
        cases schema
        · simp only [Bool.false_eq_true, ite_false] at h ⊢
          split at h <;> rename_i c <;> simp only [c, ite_true, ite_false] <;> exact ih _ _ _ hr other h
        · simp only [ite_true] at h ⊢
          split at h
          · exact absurd h.symm other
          · simpa using ih _ _ _ hr other h
      | struct s =>
        simp only [hn] at h ⊢
        split at h <;> rename_i c <;> simp only [c]
        · cases ha : doubts true i.t s with
          | some o =>
            simp only [ha] at h
            subst h
            have same := hd _ _ true hn (by simpa [ha] using other)
            rw [ha] at same
            simp [← same]
          | none =>
            have same := hd _ _ true hn (by simp [ha])
            rw [ha] at same
            simp only [ha] at h
            simp only [← same]
            exact ih _ _ _ hr other h
        · split at h <;> rename_i c <;> simp only [c]
          · exact h
          · split at h <;> rename_i c <;> simp only [c]
            · exact ih _ _ _ hr other h
            · split at h <;> rename_i c <;> simp only [c]
              · exact h
              · cases schema
                · simp only [Bool.false_eq_true, ite_false] at h ⊢
                  exact ih _ _ _ hr other h
                · simp only [ite_true] at h ⊢
                  cases ha : doubts false i.t s with
                  | some o =>
                    simp only [ha] at h
                    subst h
                    have same := hd _ _ false hn (by simpa [ha] using other)
                    rw [ha] at same
                    simp [← same]
                  | none =>
                    have same := hd _ _ false hn (by simp [ha])
                    rw [ha] at same
                    simp only [ha] at h
                    simp only [← same]
                    exact ih _ _ _ hr other h

/-- When the analyzer's walk ends in anything but a doubt, the framework's ends
in the same: with the panic on the same Sometimes, on the `Rules` method or the
two names of the same struct, on the name of the same field, on the same
embedded field or scalar, or with none. This holds for whatever types take the
places of the type parameters. -/
theorem sound {schema skip : Bool} {w w' : World} {root n : Nat} {r : Outcome} (hw : Fills w w') (hd : Agrees w)
    (stuck : r ≠ .stuck) (other : r ≠ .other) (h : analyze schema skip w root n = r) :
    runtime schema skip w' root n = r :=
  lockstep hw hd _ _ _ _ stuck other h

/-- The form's own `Rules` method is the first thing that `checkSchema` looks
at, so its report needs nothing of the form's other problems: a name with path
syntax, two fields of one name, or a misplaced Sometimes in a field. -/
theorem refused_first {w w' : World} {root n : Nat} {s : Struct} (hw : Fills w w')
    (hs : w root = .struct s) (hr : s.refuses = true) :
    analyze true false w root (n + 1) = .refused root ∧ runtime true false w' root (n + 1) = .refused root := by
  have hs' : w' root = .struct s := by rw [hw root (by simp [hs]), hs]
  simp [analyze, runtime, walk, hs, hs', hr]

/-- Two fields of one name in the form itself come next, before the types that
it embeds, on which the analyzer has a doubt, and before all that it holds. -/
theorem twice_first {w w' : World} {root n : Nat} {s : Struct} (hw : Fills w w')
    (hs : w root = .struct s) (ht : s.twice = true) (hr : s.refuses = false) :
    analyze true false w root (n + 1) = .twice root ∧ runtime true false w' root (n + 1) = .twice root := by
  have hs' : w' root = .struct s := by rw [hw root (by simp [hs]), hs]
  simp [analyze, runtime, walk, *]

/-- Without type parameters, the walk of a binding call is the framework's
own, step by step. -/
theorem bind_exact {w : World} (root n : Nat) :
    analyze false false w root n = runtime false false w root n := by
  have : ∀ n seen todo, walk ⟨false, false, doubts, true⟩ w n seen todo =
      walk ⟨false, false, fails, false⟩ w n seen todo := by
    intro n
    induction n with
    | zero => intros; rfl
    | succ n ih =>
      intro seen todo
      cases todo with
      | nil => rfl
      | cons i rest => simp [walk, Struct.items, ih]
  exact this _ _ _

/-! ## What the walk finds -/

/-- The types that a type holds, and whether each is a named field's. -/
def children (w : World) (t : Nat) : List (Nat × Bool) :=
  match w t with
  | .sometimes v => [(v, false)]
  | .wrap e => [(e, false)]
  | .struct s => s.embeds.map (·, false) ++ s.fields.map (·.1, true)
  | _ => []

/-- The places in a form, at any depth. -/
inductive Reach (w : World) (root : Nat) : Nat → Bool → Prop where
  | root : Reach w root root false
  | step {t d c} : Reach w root t d → c ∈ children w t → Reach w root c.1 c.2

/-- A Sometimes in a place other than a struct's named field. -/
def Misplaced (w : World) (root t : Nat) : Prop := Reach w root t false ∧ ∃ v, w t = .sometimes v

theorem items_children {g : Guards} {w : World} {t : Nat} {s : Struct} (hn : w t = .struct s) :
    (∀ j ∈ s.items g t, (j.t, j.direct) ∈ children w t) ∧
      ∀ c ∈ children w t, ∃ j ∈ s.items g t, j.t = c.1 ∧ j.direct = c.2 := by
  constructor
  · intro j hj
    simp only [Struct.items, List.mem_append, List.mem_map, List.mem_mapIdx] at hj
    simp only [children, hn, List.mem_append, List.mem_map]
    rcases hj with ⟨a, ha, rfl⟩ | ⟨k, hk, rfl⟩
    · exact .inl ⟨a, ha, rfl⟩
    · exact .inr ⟨s.fields[k], List.getElem_mem hk, rfl⟩
  · intro c hc
    simp only [children, hn, List.mem_append, List.mem_map] at hc
    simp only [Struct.items, List.mem_append, List.mem_map, List.mem_mapIdx]
    rcases hc with ⟨a, ha, rfl⟩ | ⟨a, ha, rfl⟩
    · exact ⟨_, .inl ⟨a, ha, rfl⟩, rfl, rfl⟩
    · obtain ⟨k, hk, rfl⟩ := List.mem_iff_getElem.mp ha
      exact ⟨_, .inr ⟨k, hk, rfl⟩, rfl, rfl⟩

/-- Neither walk ends at a struct with a misplaced Sometimes. -/
theorem doubts_found (scalar : Bool) (t u : Nat) (s : Struct) : doubts scalar t s ≠ some (.found u) := by
  unfold doubts
  split
  · split
    · simp
    · split <;> simp
  · split <;> simp

theorem walk_found {g : Guards} {w : World} {root t : Nat}
    (hg : ∀ scalar u s, g.stop scalar u s ≠ some (.found t)) :
    ∀ n seen todo, (∀ i ∈ todo, Reach w root i.t i.direct) →
      walk g w n seen todo = .found t → Misplaced w root t := by
  intro n
  induction n with
  | zero => intro _ _ _ h; simp [walk] at h
  | succ n ih =>
    intro seen todo ht h
    cases todo with
    | nil => simp [walk] at h
    | cons i rest =>
      have hi := ht i (by simp)
      have hrest : ∀ j ∈ rest, Reach w root j.t j.direct := fun j hj => ht j (by simp [hj])
      have grow {js : List Item} (hj : ∀ j ∈ js, (j.t, j.direct) ∈ children w i.t) :
          ∀ j ∈ js ++ rest, Reach w root j.t j.direct := by
        intro j h
        rcases List.mem_append.mp h with h | h
        · exact .step hi (hj j h)
        · exact hrest j h
      cases hs : i.syntaxOf with
      | some _ => simp [walk, hs] at h
      | none =>
      simp only [walk, hs] at h
      cases hn : w i.t with
      | open_ => simp [hn] at h
      | leaf =>
        simp only [hn] at h
        split at h <;> exact ih _ _ hrest h
      | sometimes v =>
        simp only [hn] at h
        split at h
        · exact ih _ _ (grow (js := [_]) (by simp [children, hn])) h
        · rename_i c
          cases h
          refine ⟨?_, v, hn⟩
          have : i.direct = false := by simpa using c
          exact this ▸ hi
      | wrap e =>
        simp only [hn] at h
        split at h
        · split at h
          · simp at h
          · exact ih _ _ (grow (js := [_]) (by simp [children, hn])) h
        · split at h
          · exact ih _ _ hrest h
          · exact ih _ _ (grow (js := [_]) (by simp [children, hn])) h
      | struct s =>
        simp only [hn] at h
        split at h
        · split at h
          · rename_i o ho
            exact absurd (h ▸ ho) (hg _ _ _)
          · exact ih _ _ hrest h
        · split at h
          · simp at h
          · split at h
            · exact ih _ _ hrest h
            · split at h
              · simp at h
              · split at h
                · rename_i o ho
                  split at ho
                  · exact absurd (h ▸ ho) (hg _ _ _)
                  · simp at ho
                · exact ih _ _ (grow (items_children hn).1) h

/-- A report names a Sometimes that is misplaced in the form. -/
theorem found_misplaced {schema skip : Bool} {w : World} {root n t : Nat}
    (h : analyze schema skip w root n = .found t) : Misplaced w root t :=
  walk_found (fun _ _ _ => doubts_found _ _ _ _) _ _ _ (by simp; exact .root) h

/-- A place that the walk is done with, or will come to: its type was seen,
or it is still to come, or it is a well-placed Sometimes around such a
place. -/
def Covered (w : World) (seen : List Nat) (todo : List Item) (t : Nat) (d : Bool) : Prop :=
  let here t d := t ∈ seen ∨ ∃ i ∈ todo, i.t = t ∧ i.direct = d
  here t d ∨ d = true ∧ ∃ v, w t = .sometimes v ∧ here v false

/-- The walk has seen no Sometimes, and covers each place in what it saw. -/
def Closed (w : World) (seen : List Nat) (todo : List Item) : Prop :=
  ∀ t ∈ seen, (∀ v, w t ≠ .sometimes v) ∧ ∀ c ∈ children w t, Covered w seen todo c.1 c.2

theorem Covered.mono {w : World} {seen seen' : List Nat} {todo todo' : List Item} {t : Nat} {d : Bool}
    (hs : ∀ t ∈ seen, t ∈ seen')
    (ht : ∀ i ∈ todo, i.t ∈ seen' ∨ ∃ j ∈ todo', j.t = i.t ∧ j.direct = i.direct)
    (h : Covered w seen todo t d) : Covered w seen' todo' t d := by
  have here : ∀ t d, (t ∈ seen ∨ ∃ i ∈ todo, i.t = t ∧ i.direct = d) →
      (t ∈ seen' ∨ ∃ i ∈ todo', i.t = t ∧ i.direct = d) := by
    rintro t d (h | ⟨i, hi, rfl, rfl⟩)
    · exact .inl (hs t h)
    · exact ht i hi
  rcases h with h | ⟨hd, v, hv, h⟩
  · exact .inl (here _ _ h)
  · exact .inr ⟨hd, v, hv, here _ _ h⟩

/-- A place that is covered when nothing is left to come holds no misplaced
Sometimes, and neither does anything inside it. -/
theorem reach_covered {w : World} {root : Nat} {seen : List Nat} (hc : Closed w seen [])
    (hr : Covered w seen [] root false) {t : Nat} {d : Bool} (h : Reach w root t d) :
    Covered w seen [] t d := by
  induction h with
  | root => exact hr
  | step _ hm ih =>
    rename_i t d c _
    rcases ih with (h | ⟨_, hi, _⟩) | ⟨_, v, hv, h | ⟨_, hi, _⟩⟩
    · exact (hc t h).2 c hm
    · simp at hi
    · simp only [children, hv, List.mem_singleton] at hm
      subst hm
      exact .inl (.inl h)
    · simp at hi

theorem walk_clean {stop : Bool → Nat → Struct → Option Outcome} {loops : Bool} {w : World} {root : Nat} :
    ∀ n seen todo, Closed w seen todo → Covered w seen todo root false →
      walk ⟨false, false, stop, loops⟩ w n seen todo = .clean →
      ∃ seen', Closed w seen' [] ∧ Covered w seen' [] root false := by
  intro n
  induction n with
  | zero => intro _ _ _ _ h; simp [walk] at h
  | succ n ih =>
    intro seen todo hc hr h
    cases todo with
    | nil => exact ⟨seen, hc, hr⟩
    | cons i rest =>
      -- The type of `i` was seen before.
      have skip (hs : i.t ∈ seen) (h : walk ⟨false, false, stop, loops⟩ w n seen rest = .clean) :
          ∃ seen', Closed w seen' [] ∧ Covered w seen' [] root false := by
        have mono {t d} : Covered w seen (i :: rest) t d → Covered w seen rest t d :=
          Covered.mono (fun _ h => h) (by
            intro j hj
            rcases List.mem_cons.mp hj with rfl | hj
            · exact .inl hs
            · exact .inr ⟨j, hj, rfl, rfl⟩)
        exact ih _ _ (fun t ht => ⟨(hc t ht).1, fun c hm => mono ((hc t ht).2 c hm)⟩) (mono hr) h
      -- It is seen now, and what it holds is still to come.
      have enter (js : List Item) (hn : ∀ v, w i.t ≠ .sometimes v)
          (hj : ∀ c ∈ children w i.t, ∃ j ∈ js, j.t = c.1 ∧ j.direct = c.2)
          (h : walk ⟨false, false, stop, loops⟩ w n (i.t :: seen) (js ++ rest) = .clean) :
          ∃ seen', Closed w seen' [] ∧ Covered w seen' [] root false := by
        have mono {t d} : Covered w seen (i :: rest) t d → Covered w (i.t :: seen) (js ++ rest) t d :=
          Covered.mono (fun _ h => List.mem_cons_of_mem _ h) (by
            intro j hj
            rcases List.mem_cons.mp hj with rfl | hj
            · exact .inl (by simp)
            · exact .inr ⟨j, by simp [hj], rfl, rfl⟩)
        refine ih _ _ ?_ (mono hr) h
        intro t ht
        rcases List.mem_cons.mp ht with rfl | ht
        · refine ⟨hn, fun c hm => ?_⟩
          obtain ⟨j, hj, h1, h2⟩ := hj c hm
          exact .inl (.inr ⟨j, by simp [hj], h1, h2⟩)
        · exact ⟨(hc t ht).1, fun c hm => mono ((hc t ht).2 c hm)⟩
      cases hs : i.syntaxOf with
      | some _ => simp [walk, hs] at h
      | none =>
      simp only [walk, hs, Bool.false_and, Bool.false_or, Bool.false_eq_true, ite_false,
        decide_eq_true_eq] at h
      cases hn : w i.t with
      | open_ => simp [hn] at h
      | leaf =>
        simp only [hn] at h
        split at h
        · rename_i c; exact skip c h
        · exact enter [] (by simp [hn]) (by simp [children, hn]) h
      | wrap e =>
        simp only [hn] at h
        split at h
        · rename_i c; exact skip c h
        · exact enter [_] (by simp [hn]) (by simp [children, hn]) h
      | struct s =>
        simp only [hn] at h
        split at h
        · rename_i c; exact skip c h
        · exact enter _ (by simp [hn]) (items_children hn).2 h
      | sometimes v =>
        simp only [hn] at h
        split at h
        · rename_i hd
          -- A place at `i` is now covered through its value.
          have mono {t d} (hcov : Covered w seen (i :: rest) t d) :
              Covered w seen (⟨v, false, i.wraps, none⟩ :: rest) t d := by
            have value : ∃ j ∈ (⟨v, false, i.wraps, none⟩ :: rest : List Item), j.t = v ∧ j.direct = false :=
              ⟨_, List.mem_cons_self, rfl, rfl⟩
            rcases hcov with (h | ⟨j, hj, rfl, rfl⟩) | ⟨hd', u, hu, h | ⟨j, hj, h1, h2⟩⟩
            · exact .inl (.inl h)
            · rcases List.mem_cons.mp hj with rfl | hj
              · exact .inr ⟨hd, v, hn, .inr value⟩
              · exact .inl (.inr ⟨j, by simp [hj], rfl, rfl⟩)
            · exact .inr ⟨hd', u, hu, .inl h⟩
            · rcases List.mem_cons.mp hj with rfl | hj
              · simp [hd] at h2
              · exact .inr ⟨hd', u, hu, .inr ⟨j, by simp [hj], h1, h2⟩⟩
          exact ih _ _ (fun t ht => ⟨(hc t ht).1, fun c hm => mono ((hc t ht).2 c hm)⟩) (mono hr) h
        · simp at h

/-- When the walk of a binding call ends without a report, no Sometimes in
the form is misplaced, however deep. A walk that skips a type it saw before
misses nothing in it. -/
theorem bind_complete {w : World} {root n : Nat} (h : analyze false false w root n = .clean) :
    ∀ t, ¬ Misplaced w root t := by
  obtain ⟨seen, hc, hr⟩ := walk_clean (root := root) _ _ _
    (by intro t ht; simp at ht) (.inl (.inr ⟨_, List.mem_cons_self, rfl, rfl⟩)) h
  rintro t ⟨hreach, v, hv⟩
  rcases reach_covered hc hr hreach with (h | ⟨_, hi, _⟩) | ⟨hd, _⟩
  · exact (hc t h).1 v hv
  · simp at hi
  · simp at hd

/-! ## Each guard is needed -/

/-- A struct without problems. -/
def plain (embeds fields : List Nat) : Struct :=
  ⟨embeds, fields.map (·, false), false, false, false, none, .goesOn, false, false, false⟩

/-- `struct{ Tree Tree; Tags []Sometimes[string] }`, with `type Tree []Tree`. -/
def treeForm : World
  | 0 => .struct (plain [] [1, 2])
  | 1 => .wrap 1
  | 2 => .wrap 3
  | 3 => .sometimes 4
  | _ => .leaf

/-- `checkSchema` never ends on the tree, so it never comes to the tags.
The analyzer is silent. A binding call panics on the tags. -/
theorem loop_needed : (∀ n, runtime true false treeForm 0 n = .stuck) ∧
    analyze true false treeForm 0 4 = .other ∧ runtime false false treeForm 0 6 = .found 3 := by
  refine ⟨?_, by decide, by decide⟩
  have tree : ∀ n wraps rest, ∀ direct, walk ⟨true, false, fails, false⟩ treeForm n [0] (⟨1, direct, wraps, none⟩ :: rest) = .stuck := by
    intro n
    induction n with
    | zero => intros; rfl
    | succ n ih => intro wraps rest direct; simp [walk, treeForm, ih]
  intro n
  match n with
  | 0 => rfl
  | 1 => rfl
  | n + 2 => simp [runtime, walk, treeForm, plain, fails, Struct.items, tree]

/-- A form that embeds a type whose method can't be reached, with a misplaced
Sometimes. -/
def doubtful : World
  | 0 => .struct { plain [] [1] with fails := some 0, check := .stops }
  | 1 => .wrap 2
  | 2 => .sometimes 3
  | _ => .leaf

/-- A walk that doesn't ask about the struct's other problems reports the
Sometimes, and the framework panics in other words. -/
theorem doubt_needed : walk ⟨true, false, fun _ _ _ => none, true⟩ doubtful 5 [] [⟨0, false, [], none⟩] = .found 2 ∧
    runtime true false doubtful 0 5 = .embed 0 0 ∧ analyze true false doubtful 0 5 = .other := by decide

/-- `struct{ Tags []Sometimes[string]; City string "a.b" }`, or, when `first` is
set, the two the other way around. -/
def cities (first : Bool) : World
  | 0 => .struct { plain [] [] with fields := if first then [(3, true), (1, false)] else [(1, false), (3, true)] }
  | 1 => .wrap 2
  | 2 => .sometimes 3
  | _ => .leaf

/-- `checkSchema` reads the name of a field when it comes to it, so what an
earlier field holds is first. A call that binds the form reads no name. -/
theorem syntax_in_order : analyze true false (cities true) 0 9 = .badName 0 0 ∧
    analyze true false (cities false) 0 9 = .found 2 ∧
    analyze false false (cities true) 0 9 = .found 2 := by decide

/-- `struct{ Items []T; Tags []Sometimes[string] }`. -/
def generic : World
  | 0 => .struct (plain [] [1, 3])
  | 1 => .wrap 2
  | 2 => .open_
  | 3 => .wrap 4
  | 4 => .sometimes 5
  | _ => .leaf

/-- The same with `Sometimes[int]` for `T`. -/
def filled : World
  | 2 => .sometimes 5
  | t => generic t

/-- Going on past a type parameter names another Sometimes than the
framework, which panics on what takes its place. -/
theorem open_needed : Fills generic filled ∧ runtime false false filled 0 9 = .found 2 ∧
    analyze false false generic 0 9 = .other ∧
    walk ⟨false, false, doubts, true⟩ (fun t => if t = 2 then .leaf else generic t) 9 [] [⟨0, false, [], none⟩] = .found 4 := by
  refine ⟨?_, by decide, by decide, by decide⟩
  intro t h
  match t with
  | 2 => exact absurd rfl h
  | 0 | 1 | 3 | 4 | _ + 5 => rfl

/-- A form whose `Rules` method can't be called, which holds a list of its own
type. -/
def ruled : World
  | 0 => .struct { plain [] [1] with refuses := true }
  | 1 => .wrap 0
  | _ => .leaf

/-- Rules that the call gives take the place of the form's method, but not of
the same method on the items. Without the list, the call panics on nothing. -/
theorem given_needed : runtime true false ruled 0 9 = .refused 0 ∧ runtime true true ruled 0 9 = .refused 0 ∧
    (∀ n, runtime true true (fun t => if t = 1 then .leaf else ruled t) 0 (n + 3) = .clean) := by
  refine ⟨by decide, by decide, fun n => ?_⟩
  simp [runtime, walk, ruled, plain, fails, Struct.items]

/-- A form that `validation.Validate` walks: an embedded struct, a field
that reads text, and a misplaced Sometimes after them. -/
def witness : World
  | 0 => .struct (plain [1] [2, 3])
  | 1 => .struct (plain [] [4])
  | 2 => .struct { plain [] [3] with text := true }
  | 3 => .wrap 5
  | 5 => .sometimes 4
  | _ => .leaf

/-- The hypotheses of `sound` can be met, by both walks, which find the same
Sometimes in different places. -/
theorem sound_witness : runtime true false witness 0 9 = .found 5 ∧ runtime false false witness 0 9 = .found 5 := by
  have fills : Fills witness witness := fun _ _ => rfl
  have doubts : Agrees witness := by
    intro t s scalar h _
    match t with
    | 0 | 1 | 2 => simp only [witness, Node.struct.injEq] at h; subst h; cases scalar <;> simp [fails, doubts, plain]
    | 3 | 4 | 5 | _ + 6 => simp [witness] at h
  exact ⟨sound fills doubts (by simp) (by simp) (by decide), sound fills doubts (by simp) (by simp) (by decide)⟩

/-- A form that embeds a type whose method can't be reached. -/
def embedded : World
  | 0 => .struct { plain [] [] with fails := some 0, check := .panics 0 }
  | _ => .leaf

/-- The hypotheses of `sound` can be met by a report of an embedded type. -/
theorem embed_witness : runtime true false embedded 0 9 = .embed 0 0 := by
  have agrees : Agrees embedded := by
    intro t s scalar h _
    match t with
    | 0 => simp only [embedded, Node.struct.injEq] at h; subst h; cases scalar <;> simp [fails, doubts, plain]
    | _ + 1 => simp [embedded] at h
  exact sound (fun _ _ => rfl) agrees (by simp) (by simp) (by decide)

end LaravelGoLint.Validation.Walk

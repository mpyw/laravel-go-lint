/-!
# Relationship tags

The framework's `relationsOf` (`model/relation.go:127-214`) reads each
field's `model` tag. For a relationship it first reads the field's type
with `relatedType` (`relation.go:152`, `:271-297`), then the options one
by one, assigning each to a field of the relation, so the last of a
repeated option wins. For an aggregate it checks, once every relationship
is read, that the field names a relationship and fits the function.

The analyzer's `relationsOf` (`internal/model/schema/relation.go:90-137`,
`internal/model/schema/aggregate.go`) mirrors both. It keeps a relationship's
options as a list in order, and `Relation.Option` searches it backward.
It lists every problem, where the framework panics at the first.
`readModel` (`internal/model/schema/read.go:136-197`) reads the relationships
last, and keeps their issues only up to the first it can't spell.

This file ports both sides and proves they agree: on which tags they
accept, on the first problem, on the value of each option, and, over a
whole model's read, on the first panic.

The Go helpers both sides share (`strings.Cut`, `strings.Split`,
`strings.CutSuffix`) are written once here. `str.Snake`, which the
framework calls as `db.ColumnName` (`db/scan.go:135`), is the parameter
`snake`.
-/

namespace LaravelGoLint.Tag

/-! ## Shared Go helpers -/

/-- `strings.Cut`. -/
def cut (s sep : String) : String × String × Bool :=
  match s.splitOn sep with
  | [] | [_] => (s, "", false)
  | a :: rest => (a, String.intercalate sep rest, true)

/-- `strings.CutSuffix`. -/
def cutSuffix (s suffix : String) : String × Bool :=
  let l := s.toList
  let n := l.length - suffix.toList.length
  if suffix.toList.length ≤ l.length ∧ l.drop n = suffix.toList then (String.ofList (l.take n), true)
  else (s, false)

/-! ## Relationship options -/

/-- A relationship's kind, `relation.go:84-96`. -/
inductive Kind where
  | belongsTo | hasOne | hasMany | belongsToMany | morphTo | morphOne | morphMany
  | morphToMany | morphedByMany | hasOneThrough | hasManyThrough
  deriving DecidableEq, Repr

/-- The options each kind takes, `relation.go:100-112`, which the
analyzer copies as `relationTagOptions`. -/
def takes : Kind → List String
  | .belongsTo => ["foreign_key", "owner_key", "scope"]
  | .hasOne => ["foreign_key", "local_key", "of_many", "scope"]
  | .hasMany => ["foreign_key", "local_key", "scope"]
  | .belongsToMany => ["table", "parent_column", "related_column", "scope"]
  | .morphTo => []
  | .morphOne => ["name", "local_key", "of_many", "scope"]
  | .morphMany => ["name", "local_key", "scope"]
  | .morphToMany => ["name", "table", "related_column", "scope"]
  | .morphedByMany => ["name", "table", "parent_column", "scope"]
  | .hasOneThrough => ["through", "of_many", "scope"]
  | .hasManyThrough => ["through", "scope"]

/-- `relationKind.isThrough`, `relation.go:121-123`. -/
def Kind.isThrough : Kind → Bool
  | .hasOneThrough | .hasManyThrough => true
  | _ => false

/-- What the framework panics on while it reads a relationship's options.
Each carries what its message quotes. -/
inductive Problem where
  /-- `relation.go:159`: an option on a kind that takes none. -/
  | takesNoOptions (opt : String)
  /-- `relation.go:162`: a key the kind doesn't take, or an empty value. -/
  | badOption (opt : String)
  /-- `relation.go:264`: an `of_many` value it can't read. -/
  | badOfMany (value : String)
  /-- `relation.go:188`: a kind that takes `name`, with none. -/
  | needsName
  /-- `relation.go:191`: a through kind without two relationships. -/
  | needsThrough
  deriving DecidableEq, Repr

/-- `ofMany`, `relation.go:77-80`. -/
structure OfMany where
  column : String
  desc : Bool
  deriving DecidableEq, Repr

/-- The framework's `parseOfMany`, `relation.go:255-265`. -/
def parseOfMany (value : String) : Option OfMany :=
  let fn := (cut value ":").1
  let column := (cut value ":").2.1
  if value = "latest" then some ⟨"", true⟩
  else if value = "oldest" then some ⟨"", false⟩
  else if (fn = "max" ∨ fn = "min") ∧ column ≠ "" then some ⟨column, fn = "max"⟩
  else none

/-- The option fields of the framework's `relation`, `relation.go:19-51`. -/
structure Fields where
  foreignKey : String := ""
  ownerKey : String := ""
  localKey : String := ""
  table : String := ""
  parentColumn : String := ""
  relatedColumn : String := ""
  morph : String := ""
  scope : String := ""
  ofMany : Option OfMany := none
  through : List String := []
  deriving DecidableEq, Repr

/-- The framework's `switch key`, `relation.go:164-185`. -/
def assign (r : Fields) (key value : String) : Except Problem Fields :=
  match key with
  | "foreign_key" => .ok { r with foreignKey := value }
  | "owner_key" => .ok { r with ownerKey := value }
  | "local_key" => .ok { r with localKey := value }
  | "table" => .ok { r with table := value }
  | "parent_column" => .ok { r with parentColumn := value }
  | "related_column" => .ok { r with relatedColumn := value }
  | "name" => .ok { r with morph := value }
  | "scope" => .ok { r with scope := value }
  | "of_many" =>
    match parseOfMany value with
    | some o => .ok { r with ofMany := some o }
    | none => .error (.badOfMany value)
  | "through" => .ok { r with through := value.splitOn "." }
  | _ => .ok r

/-- One pass of the framework's option loop, `relation.go:153-186`. -/
def runtimeOption (kind : Kind) (r : Fields) (opt : String) : Except Problem Fields :=
  if opt = "" then .ok r
  else
    let (key, value, _) := cut opt "="
    if takes kind = [] then .error (.takesNoOptions opt)
    else if key ∉ takes kind ∨ value = "" then .error (.badOption opt)
    else assign r key value

/-- The framework's reading of a tag's options, `relation.go:153-192`. -/
def runtime (kind : Kind) (opts : String) : Except Problem Fields := do
  let r ← (opts.splitOn ",").foldlM (runtimeOption kind) {}
  if r.morph = "" ∧ "name" ∈ takes kind then throw .needsName
  if kind.isThrough ∧ r.through.length ≠ 2 then throw .needsThrough
  return r

/-- The analyzer's `Relation.Option`: the value of the last option `key`,
or `""`. -/
def option (os : List (String × String)) (key : String) : String :=
  match os.reverse.find? (fun o => o.1 == key) with
  | some o => o.2
  | none => ""

/-- The analyzer's `Relation.Through`. -/
def through (os : List (String × String)) : List String :=
  let v := option os "through"
  if v = "" then [] else v.splitOn "."

/-- One pass of `readRelationOptions`' loop. -/
def analyzeOption (kind : Kind) (os : List (String × String)) (opt : String) :
    Except Problem (List (String × String)) :=
  if opt = "" then .ok os
  else
    let (key, value, _) := cut opt "="
    if takes kind = [] then .error (.takesNoOptions opt)
    else if key ∉ takes kind ∨ value = "" then .error (.badOption opt)
    else
      let fn := (cut value ":").1
      let column := (cut value ":").2.1
      if key = "of_many" ∧ value ≠ "latest" ∧ value ≠ "oldest" ∧
          ((fn ≠ "max" ∧ fn ≠ "min") ∨ column = "") then .error (.badOfMany value)
      else .ok (os ++ [(key, value)])

/-- The analyzer's `readRelationOptions`: the options it stores, or the
problem it reports. -/
def analyze (kind : Kind) (opts : String) : Except Problem (List (String × String)) := do
  let os ← (opts.splitOn ",").foldlM (analyzeOption kind) []
  if option os "name" = "" ∧ "name" ∈ takes kind then throw .needsName
  if kind.isThrough ∧ (through os).length ≠ 2 then throw .needsThrough
  return os

/-- The problem a run ends with, if any. -/
def problemOf {α : Type} : Except Problem α → Option Problem
  | .error p => some p
  | .ok _ => none

/-- The options the framework keeps as strings, with the field each sets. -/
def stringKeys : List String :=
  ["foreign_key", "owner_key", "local_key", "table", "parent_column", "related_column", "name", "scope"]

/-- The framework's field for a string option. -/
def field (r : Fields) : String → String
  | "foreign_key" => r.foreignKey
  | "owner_key" => r.ownerKey
  | "local_key" => r.localKey
  | "table" => r.table
  | "parent_column" => r.parentColumn
  | "related_column" => r.relatedColumn
  | "name" => r.morph
  | "scope" => r.scope
  | _ => ""

/-- The framework's `of_many` field, read from the analyzer's option. -/
def ofManyOf (v : String) : Option OfMany := if v = "" then none else parseOfMany v

/-- What the analyzer's stored options say about the framework's fields. -/
def Agree (r : Fields) (os : List (String × String)) : Prop :=
  (∀ k ∈ stringKeys, option os k = field r k) ∧
    r.ofMany = ofManyOf (option os "of_many") ∧ r.through = through os

theorem option_append (os : List (String × String)) (k v key : String) :
    option (os ++ [(k, v)]) key = if k = key then v else option os key := by
  unfold option
  by_cases h : k = key <;> simp [h]

theorem parseOfMany_none (value : String) :
    parseOfMany value = none ↔
      (value ≠ "latest" ∧ value ≠ "oldest" ∧
        (((cut value ":").1 ≠ "max" ∧ (cut value ":").1 ≠ "min") ∨ (cut value ":").2.1 = "")) := by
  unfold parseOfMany
  by_cases h1 : value = "latest" <;> by_cases h2 : value = "oldest" <;> simp_all <;> grind

theorem agree_empty : Agree {} [] := by
  refine ⟨?_, rfl, rfl⟩
  intro k hk
  simp only [stringKeys, List.mem_cons, List.not_mem_nil, or_false] at hk
  rcases hk with h | h | h | h | h | h | h | h <;> subst h <;> rfl

theorem allKeys {kind : Kind} {key : String} (h : key ∈ takes kind) :
    key = "foreign_key" ∨ key = "owner_key" ∨ key = "local_key" ∨ key = "table" ∨
      key = "parent_column" ∨ key = "related_column" ∨ key = "name" ∨ key = "scope" ∨
      key = "of_many" ∨ key = "through" := by
  cases kind <;> simp only [takes, List.mem_cons, List.not_mem_nil, or_false] at h <;>
    rcases h with rfl | rfl | rfl | rfl <;> simp

/-- Both runs fail with the same problem, or both succeed with results
related by `P`. -/
def Sim {α β : Type} (P : α → β → Prop) : Except Problem α → Except Problem β → Prop
  | .ok a, .ok b => P a b
  | .error p, .error q => p = q
  | _, _ => False

/-- The analyzer keeps only options the kind takes. -/
def Takes (kind : Kind) (os : List (String × String)) : Prop := ∀ o ∈ os, o.1 ∈ takes kind

theorem assign_agree (kind : Kind) (r : Fields) (os : List (String × String)) (key value : String)
    (hr : Agree r os) (hk : key ∈ takes kind) (hv : value ≠ "") :
    Sim (fun r os => Agree r os) (assign r key value)
      (if key = "of_many" ∧ parseOfMany value = none then .error (.badOfMany value)
       else .ok (os ++ [(key, value)])) := by
  obtain ⟨hs, ho, ht⟩ := hr
  simp only [stringKeys, List.mem_cons, List.not_mem_nil, or_false, forall_eq_or_imp,
    forall_eq, field] at hs
  obtain ⟨h1, h2, h3, h4, h5, h6, h7, h8⟩ := hs
  unfold through at ht
  rcases allKeys hk with h | h | h | h | h | h | h | h | h | h <;> subst h
  case inr.inr.inr.inr.inr.inr.inr.inr.inl =>
    cases hp : parseOfMany value with
    | none => simp [assign, hp, Sim]
    | some o =>
      simp only [assign, hp, Sim, reduceCtorEq, and_false, ite_false, Agree, stringKeys,
        List.mem_cons, List.not_mem_nil, or_false, forall_eq_or_imp, forall_eq, field, through]
      simp [option_append, h1, h2, h3, h4, h5, h6, h7, h8, ht, ofManyOf, hv, hp]
  all_goals
    simp only [assign, Sim, Agree, stringKeys, List.mem_cons, List.not_mem_nil, or_false,
      forall_eq_or_imp, forall_eq, field, through]
    simp [option_append, h1, h2, h3, h4, h5, h6, h7, h8, ht, ho, hv]

theorem step_sim (kind : Kind) (r : Fields) (os : List (String × String)) (opt : String)
    (hr : Agree r os) (ht : Takes kind os) :
    Sim (fun r os => Agree r os ∧ Takes kind os) (runtimeOption kind r opt) (analyzeOption kind os opt) := by
  unfold runtimeOption analyzeOption
  by_cases he : opt = ""
  · simp [he, Sim, hr, ht]
  · simp only [he, ite_false]
    obtain ⟨key, value, found⟩ := cut opt "="
    simp only
    by_cases hn : takes kind = []
    · simp [hn, Sim]
    · simp only [hn, ite_false]
      by_cases hb : key ∉ takes kind ∨ value = ""
      · simp [hb, Sim]
      · simp only [hb, ite_false]
        simp only [not_or, Classical.not_not] at hb
        have h := assign_agree kind r os key value hr hb.1 hb.2
        simp only [parseOfMany_none] at h
        generalize assign r key value = a at h ⊢
        split
        · rename_i hc
          rw [ite_eq_left hc] at h
          cases a <;> simp_all [Sim]
        · rename_i hc
          rw [ite_eq_right hc] at h
          cases a with
          | error => simp [Sim] at h
          | ok r' =>
            simp only [Sim] at h ⊢
            refine ⟨h, ?_⟩
            intro o ho
            simp only [List.mem_append, List.mem_singleton] at ho
            rcases ho with ho | ho
            · exact ht o ho
            · subst ho; exact hb.1

theorem loop_sim (kind : Kind) (opts : List String) :
    ∀ (r : Fields) (os : List (String × String)), Agree r os → Takes kind os →
      Sim (fun r os => Agree r os ∧ Takes kind os)
        (opts.foldlM (runtimeOption kind) r) (opts.foldlM (analyzeOption kind) os) := by
  induction opts with
  | nil => intro r os hr ht; simp [Sim, hr, ht, pure, Except.pure]
  | cons opt rest ih =>
    intro r os hr ht
    simp only [List.foldlM_cons]
    have h := step_sim kind r os opt hr ht
    revert h
    cases runtimeOption kind r opt <;> cases analyzeOption kind os opt <;>
      simp [Sim, bind, Except.bind] <;> intro hab htb <;> exact ih _ _ hab htb

/-- The framework's `name` field is empty just when the analyzer's option
is. -/
theorem morph_agree {r : Fields} {os : List (String × String)} (h : Agree r os) :
    option os "name" = r.morph := h.1 "name" (by simp [stringKeys])

theorem runtime_analyze (kind : Kind) (opts : String) :
    Sim (fun r os => Agree r os ∧ Takes kind os) (runtime kind opts) (analyze kind opts) := by
  have h := loop_sim kind (opts.splitOn ",") {} [] agree_empty (by simp [Takes])
  unfold runtime analyze
  revert h
  cases (opts.splitOn ",").foldlM (runtimeOption kind) {} <;>
    cases (opts.splitOn ",").foldlM (analyzeOption kind) [] <;>
    simp [Sim, bind, Except.bind]
  · rename_i r os
    intro hr ht
    rw [morph_agree hr, ← hr.2.2]
    by_cases h1 : r.morph = "" ∧ "name" ∈ takes kind
    · simp [h1, throw, throwThe, MonadExceptOf.throw]
    · simp only [h1]
      by_cases h2 : kind.isThrough = true ∧ r.through.length ≠ 2
      · simp [h2, throw, throwThe, MonadExceptOf.throw]
      · simp [h2, pure, Except.pure, hr, ht]

/-- (G2) The framework and the analyzer reject the same options, with the
same first problem. -/
theorem same_problem (kind : Kind) (opts : String) :
    problemOf (runtime kind opts) = problemOf (analyze kind opts) := by
  have h := runtime_analyze kind opts
  revert h
  cases runtime kind opts <;> cases analyze kind opts <;> simp [Sim, problemOf]

/-- (G1) For options both accept, the analyzer's `Option` of each key is
what the framework's field holds at the end: the string itself for the
string options, and `of_many` and `through` once read the framework's way. -/
theorem option_final (kind : Kind) (opts : String) (r : Fields) (os : List (String × String))
    (hr : runtime kind opts = .ok r) (ho : analyze kind opts = .ok os) :
    (∀ k ∈ stringKeys, option os k = field r k) ∧
      ofManyOf (option os "of_many") = r.ofMany ∧ through os = r.through := by
  have h := runtime_analyze kind opts
  rw [hr, ho] at h
  obtain ⟨⟨hs, hm, ht⟩, _⟩ := h
  exact ⟨hs, hm.symm, ht.symm⟩

theorem option_absent (os : List (String × String)) (key : String) (h : ∀ o ∈ os, o.1 ≠ key) :
    option os key = "" := by
  unfold option
  have : os.reverse.find? (fun o => o.1 == key) = none := by
    rw [List.find?_eq_none]
    intro o ho
    simpa using h o (List.mem_reverse.1 ho)
  rw [this]

/-- (G3) The analyzer's `Option` of an accepted tag is `""` for a key the
kind doesn't take. -/
theorem option_untaken (kind : Kind) (opts : String) (os : List (String × String))
    (ho : analyze kind opts = .ok os) (key : String) (hk : key ∉ takes kind) :
    option os key = "" := by
  have h := runtime_analyze kind opts
  rw [ho] at h
  revert h
  cases runtime kind opts with
  | error => simp [Sim]
  | ok r =>
    simp only [Sim]
    rintro ⟨_, ht⟩
    apply option_absent
    intro o hmem e
    exact hk (e ▸ ht o hmem)

/-! ## A relationship's type

Before it reads the options, the framework's `relationsOf` calls
`relatedType` (`relation.go:152`, `:271-297`), which panics on a field
whose type the kind can't hold, and on a kind it doesn't know. The
analyzer's `relatedTypeOfRelation` (`internal/model/schema/relation.go:172-201`)
mirrors it, before `readRelationOptions`
(`internal/model/schema/relation.go:109-112`).

Both are the same switch over the kind. They differ in how they read a Go
type: `reflect.Kind` in the framework, `go/types` in the analyzer. `RelType`
is what both read from it. Which `RelType` a field's type is, on each side,
is not ported: the tag oracle (`TestFrameworkPanicsOnExactlyTheTagsReported`)
runs the framework on the fixtures in `testdata/model/tag`, which give a field of
each wrong shape. -/

/-- `relationKind(kind)` for the kinds `relatedType`'s switch names, or
none for its `default` (`relation.go:289-290`). -/
def parseKind : String → Option Kind
  | "belongs_to" => some .belongsTo
  | "has_one" => some .hasOne
  | "has_many" => some .hasMany
  | "belongs_to_many" => some .belongsToMany
  | "morph_to" => some .morphTo
  | "morph_one" => some .morphOne
  | "morph_many" => some .morphMany
  | "morph_to_many" => some .morphToMany
  | "morphed_by_many" => some .morphedByMany
  | "has_one_through" => some .hasOneThrough
  | "has_many_through" => some .hasManyThrough
  | _ => none

/-- A relationship field's type, as `relatedType` reads it: an interface,
a pointer to a struct, a slice of structs, or anything else. `joinRow`
says the struct holds a join row (`holdsJoinRow`, `model.go:380`). -/
inductive RelType where
  | iface
  | ptrStruct (joinRow : Bool)
  | sliceStruct (joinRow : Bool)
  | other
  deriving DecidableEq, Repr

/-- `relationKind.joined`, `relation.go:115-117`. -/
def Kind.joined : Kind → Bool
  | .belongsToMany | .morphToMany | .morphedByMany => true
  | _ => false

/-- The kinds whose field points to one model, `relation.go:279`. -/
def Kind.single : Kind → Bool
  | .belongsTo | .hasOne | .morphOne | .hasOneThrough => true
  | _ => false

/-- What `relatedType` panics on. -/
inductive TypeProblem where
  /-- `relation.go:276`: a morph_to field that isn't an interface. -/
  | notInterface
  /-- `relation.go:281`: a field of a kind of one model that isn't a
  pointer to a struct. -/
  | notPointer (kind : Kind)
  /-- `relation.go:286`: a field of a kind of many models that isn't a
  slice of structs. -/
  | notSlice (kind : Kind)
  /-- `relation.go:290`: a kind the framework doesn't know. -/
  | unknownKind (kind : String)
  /-- `relation.go:293`: a related model with a join row, for a kind
  without a join table. -/
  | joinRow (kind : Kind)
  deriving DecidableEq, Repr

/-- The framework's `relatedType`, `relation.go:271-297`, with the kind it
reads. -/
def runtimeRelatedType (kind : String) (t : RelType) : Except TypeProblem Kind :=
  match parseKind kind with
  | none => .error (.unknownKind kind)
  | some .morphTo => if t = .iface then .ok .morphTo else .error .notInterface
  | some k =>
    let elem : Option Bool :=
      if k.single then (match t with | .ptrStruct j => some j | _ => none)
      else (match t with | .sliceStruct j => some j | _ => none)
    match elem with
    | none => .error (if k.single then .notPointer k else .notSlice k)
    | some j => if !k.joined && j then .error (.joinRow k) else .ok k

/-- The analyzer's `relatedTypeOfRelation`, `internal/model/schema/relation.go:172-201`. -/
def analyzeRelatedType (kind : String) (t : RelType) : Except TypeProblem Kind :=
  match parseKind kind with
  | none => .error (.unknownKind kind)
  | some .morphTo => if t = .iface then .ok .morphTo else .error .notInterface
  | some k =>
    let elem : Option Bool :=
      if k.single then (match t with | .ptrStruct j => some j | _ => none)
      else (match t with | .sliceStruct j => some j | _ => none)
    match elem with
    | none => .error (if k.single then .notPointer k else .notSlice k)
    | some j => if !k.joined && j then .error (.joinRow k) else .ok k

/-- The framework and the analyzer read a relationship's type the same
way. The two are the same switch, so this holds by definition. -/
theorem relatedType_same (kind : String) (t : RelType) :
    runtimeRelatedType kind t = analyzeRelatedType kind t := rfl

/-- What the framework panics on while it reads a relationship field: its
type, then its options. -/
inductive FieldProblem where
  | type (p : TypeProblem)
  | options (p : Problem)
  deriving DecidableEq, Repr

/-- The framework's reading of one relationship field, `relation.go:151-192`:
`relatedType`, then the options. -/
def runtimeRelation (kind : String) (t : RelType) (opts : String) :
    Except FieldProblem (Kind × Fields) := do
  let k ← (runtimeRelatedType kind t).mapError .type
  let r ← (runtime k opts).mapError .options
  return (k, r)

/-- The analyzer's reading of one relationship field,
`internal/model/schema/relation.go:106-121`: `relatedTypeOfRelation`, then
`readRelationOptions`. -/
def analyzeRelation (kind : String) (t : RelType) (opts : String) :
    Except FieldProblem (Kind × List (String × String)) := do
  let k ← (analyzeRelatedType kind t).mapError .type
  let os ← (analyze k opts).mapError .options
  return (k, os)

/-- (G2) for a whole relationship field: the framework and the analyzer
reject the same fields with the same first problem, and read the same
kind from the rest. -/
theorem relation_same (kind : String) (t : RelType) (opts : String) :
    (runtimeRelation kind t opts).map Prod.fst = (analyzeRelation kind t opts).map Prod.fst := by
  unfold runtimeRelation analyzeRelation
  rw [relatedType_same]
  cases analyzeRelatedType kind t with
  | error p => rfl
  | ok k =>
    have h := runtime_analyze k opts
    simp only [bind, Except.bind, Except.mapError, Except.map, pure, Except.pure]
    generalize runtime k opts = a at h ⊢
    generalize analyze k opts = b at h ⊢
    cases a <;> cases b <;>
      simp_all [Sim]

/-! ## Aggregates -/

/-- The aggregate functions, with the kind of field each fills,
`relation.go:64-71`, which the analyzer copies in `aggregate.go`. -/
def aggregateKinds : List (String × String) :=
  [("count", "an integer"), ("sum", "a number"), ("avg", "a float"),
   ("min", "a value"), ("max", "a value"), ("exists", "a bool")]

/-- `aggregateKinds[fn]`: `""` for a function it doesn't have. -/
def aggregateKind (fn : String) : String :=
  match aggregateKinds.find? (fun p => p.1 == fn) with
  | some p => p.2
  | none => ""

/-- The `reflect.Kind` of a field's type, or what it points to. -/
inductive RKind where
  | bool | int | int8 | int16 | int32 | int64
  | uint | uint8 | uint16 | uint32 | uint64 | uintptr
  | float32 | float64 | complex64 | complex128 | string | unsafePointer
  /-- Any kind that isn't a `*types.Basic`'s underlying kind: struct,
  slice, map, and so on. -/
  | other
  deriving DecidableEq, Repr

/-- A field's type: a kind, or a pointer to a type. -/
inductive FieldType where
  | kind (k : RKind)
  | ptr (elem : FieldType)
  deriving DecidableEq, Repr

/-- The framework's `isInteger`, `relation.go:299-307`. -/
def isInteger : RKind → Bool
  | .int | .int8 | .int16 | .int32 | .int64
  | .uint | .uint8 | .uint16 | .uint32 | .uint64 => true
  | _ => false

/-- The framework's `isNumber`, `hooks.go:137-139`. -/
def isNumber (k : RKind) : Bool := isInteger k || k == .float32 || k == .float64

/-- `reflect.Type.Kind`, with every pointer `Pointer`. -/
def FieldType.reflectKind : FieldType → Option RKind
  | .kind k => some k
  | .ptr _ => none

/-- The framework's `fitsAggregate`, `relation.go:235-251`. `none` is
`reflect.Pointer`, left after one dereference. -/
def runtimeFits (fn : String) (t : FieldType) : Bool :=
  let k := (match t with | .ptr e => e | t => t).reflectKind
  match fn with
  | "count" => k.any isInteger
  | "sum" => k.any isNumber
  | "avg" => k == some .float32 || k == some .float64
  | "exists" => k == some .bool
  | _ => true

/-- `go/types`' `BasicInfo` flags the analyzer reads, by the kind of a
`*types.Basic`, from `go/types/universe.go:41-61`. -/
structure Info where
  isBoolean : Bool := false
  isInteger : Bool := false
  isFloat : Bool := false

/-- A `*types.Basic`'s info, or none for a type whose underlying type
isn't basic. -/
def basicInfo : RKind → Option Info
  | .bool => some { isBoolean := true }
  | .int | .int8 | .int16 | .int32 | .int64
  | .uint | .uint8 | .uint16 | .uint32 | .uint64 | .uintptr => some { isInteger := true }
  | .float32 | .float64 => some { isFloat := true }
  | .complex64 | .complex128 | .string | .unsafePointer => some {}
  | .other => none

/-- The analyzer's `fitsAggregate`, `aggregate.go`. -/
def analyzeFits (fn : String) (t : FieldType) : Bool :=
  let t := match t with | .ptr e => e | t => t
  let b := match t with | .kind k => basicInfo k | .ptr _ => none
  let info : Info := b.getD {}
  let integer := b.isSome && info.isInteger && t != .kind .uintptr
  match fn with
  | "count" => integer
  | "sum" => integer || info.isFloat
  | "avg" => info.isFloat
  | "exists" => info.isBoolean
  | _ => true

theorem fits_same (fn : String) (t : FieldType) : runtimeFits fn t = analyzeFits fn t := by
  by_cases h1 : fn = "count"
  · subst h1; rcases t with k | (k | e) <;> (try cases k) <;> rfl
  by_cases h2 : fn = "sum"
  · subst h2; rcases t with k | (k | e) <;> (try cases k) <;> rfl
  by_cases h3 : fn = "avg"
  · subst h3; rcases t with k | (k | e) <;> (try cases k) <;> rfl
  by_cases h4 : fn = "exists"
  · subst h4; rcases t with k | (k | e) <;> (try cases k) <;> rfl
  unfold runtimeFits analyzeFits
  split <;> simp_all

/-- A field tagged with an aggregate, before its relationship is known:
`tagged` in `relationsOf`, `aggregateTag` in the analyzer. -/
structure Tagged where
  fn : String
  relation : String
  column : String
  /-- The field's Go name. -/
  field : String
  type : FieldType
  /-- The field's whole `model` tag. -/
  tag : String
  deriving DecidableEq, Repr

/-- The framework's test for an aggregate tag, `relation.go:140-149`. -/
def runtimeTagged (field : String) (type : FieldType) (tag : String) : Option Tagged :=
  let (kind, _, _) := cut tag ","
  if kind = "count" then some ⟨"count", "", "", field, type, tag⟩
  else
    let (fn, target, ok) := cut kind "="
    if ok ∧ fn ≠ "count" ∧ aggregateKind fn ≠ "" then
      let (relation, column, _) := cut target "."
      some ⟨fn, relation, column, field, type, tag⟩
    else none

/-- The analyzer's `aggregateTagOf`. -/
def analyzeTagged (field : String) (type : FieldType) (tag : String) : Option Tagged :=
  let (kind, _, _) := cut tag ","
  if kind = "count" then some ⟨"count", "", "", field, type, tag⟩
  else
    let (fn, target, ok) := cut kind "="
    if ok ∧ fn ≠ "count" ∧ aggregateKind fn ≠ "" then
      let (relation, column, _) := cut target "."
      some ⟨fn, relation, column, field, type, tag⟩
    else none

/-- A relationship as aggregates see it: its name, and whether it is
`morph_to`. -/
structure Rel where
  name : String
  morphTo : Bool
  deriving DecidableEq, Repr

/-- What the framework panics on for an aggregate field. Each carries the
field's name. -/
inductive AggProblem where
  /-- `relation.go:223`: a count whose name isn't a relationship's plus
  `Count`. -/
  | notCount (field : String)
  /-- `relation.go:226`. -/
  | countsMorphTo (field : String)
  /-- `relation.go:202`: no such relationship, or a column where there is
  none or none where there is one. -/
  | badTarget (field : String)
  /-- `relation.go:205`. -/
  | aggregatesMorphTo (field : String)
  /-- `relation.go:208`: a field of the wrong type. -/
  | badType (field : String)
  deriving DecidableEq, Repr

/-- `slices.IndexFunc` by name, as the relationship found. -/
def findRel (rels : List Rel) (name : String) : Option Rel := rels.find? (fun r => r.name == name)

/-- The framework's `countOf`, `relation.go:219-230`. -/
def countOf (snake : String → String) (rels : List Rel) (a : Tagged) : Except AggProblem String :=
  let (of, isCount) := cutSuffix (snake a.field) "_count"
  match isCount, findRel rels of with
  | true, some r => if r.morphTo then .error (.countsMorphTo a.field) else .ok of
  | _, _ => .error (.notCount a.field)

/-- The framework's check of one aggregate, `relation.go:196-211`. -/
def runtimeAggregate (snake : String → String) (rels : List Rel) (a : Tagged) : Except AggProblem Unit := do
  let relation ← if a.fn = "count" then countOf snake rels a else pure a.relation
  match findRel rels relation with
  | none => throw (.badTarget a.field)
  | some r =>
    if (a.fn = "count" ∨ a.fn = "exists") ≠ (a.column = "") then throw (.badTarget a.field)
    if r.morphTo then throw (.aggregatesMorphTo a.field)
    if !runtimeFits a.fn a.type then throw (.badType a.field)

/-- The analyzer's `aggregateProblem`. -/
def analyzeAggregate (snake : String → String) (rels : List Rel) (a : Tagged) : Option AggProblem :=
  let relation? : Except AggProblem String :=
    if a.fn = "count" then
      let (of, isCount) := cutSuffix (snake a.field) "_count"
      match isCount, findRel rels of with
      | true, some r => if r.morphTo then .error (.countsMorphTo a.field) else .ok of
      | _, _ => .error (.notCount a.field)
    else .ok a.relation
  match relation? with
  | .error p => some p
  | .ok relation =>
    match findRel rels relation with
    | none => some (.badTarget a.field)
    | some r =>
      if (a.fn = "count" ∨ a.fn = "exists") ≠ (a.column = "") then some (.badTarget a.field)
      else if r.morphTo then some (.aggregatesMorphTo a.field)
      else if !analyzeFits a.fn a.type then some (.badType a.field)
      else none

/-- The framework and the analyzer agree on each aggregate. -/
theorem aggregate_same (snake : String → String) (rels : List Rel) (a : Tagged) :
    (match runtimeAggregate snake rels a with | .error p => some p | .ok _ => none) =
      analyzeAggregate snake rels a := by
  obtain ⟨fn, relation, column, field, type, tag⟩ := a
  unfold runtimeAggregate analyzeAggregate countOf
  rw [← fits_same]
  simp only
  by_cases hc : fn = "count"
  · subst hc
    simp only [ite_true]
    obtain ⟨of, isCount⟩ := cutSuffix (snake field) "_count"
    cases isCount
    · simp [bind, Except.bind]
    · cases hf : findRel rels of with
      | none => simp [bind, Except.bind]
      | some r =>
        by_cases hm : r.morphTo = true
        · simp [hm, bind, Except.bind]
        · by_cases hcol : column = "" <;> by_cases hft : runtimeFits "count" type = true <;>
            simp [hf, hm, hcol, hft, bind, Except.bind, pure, Except.pure, throw, throwThe,
              MonadExceptOf.throw]
  · simp only [hc, ite_false]
    cases hf : findRel rels relation with
    | none => simp [hf, bind, Except.bind, pure, Except.pure, throw, throwThe, MonadExceptOf.throw]
    | some r =>
      by_cases hx : fn = "exists"
      · subst hx
        by_cases hm : r.morphTo = true <;> by_cases hcol : column = "" <;>
          by_cases hft : runtimeFits "exists" type = true <;>
          simp [hf, hm, hcol, hft, bind, Except.bind, pure, Except.pure, throw, throwThe,
            MonadExceptOf.throw]
      · by_cases hm : r.morphTo = true <;> by_cases hcol : column = "" <;>
          by_cases hft : runtimeFits fn type = true <;>
          simp [hf, hm, hcol, hx, hft, bind, Except.bind, pure, Except.pure, throw, throwThe,
            MonadExceptOf.throw]

/-- The framework's aggregate loop: the first aggregate it panics on. -/
def runtimeAggregates (snake : String → String) (rels : List Rel) (as : List Tagged) : Option AggProblem :=
  match as.foldlM (fun _ a => runtimeAggregate snake rels a) () with
  | .error p => some p
  | .ok _ => none

/-- The relationship an aggregate names, as `aggregateOfAny` reads it: a
count's from its field's name. -/
def target (snake : String → String) (a : Tagged) : String :=
  if a.fn = "count" then (cutSuffix (snake a.field) "_count").1 else a.relation

/-- The analyzer's aggregate loop: every aggregate's problem, skipping
those of a broken relationship. -/
def analyzeAggregates (snake : String → String) (rels : List Rel) (broken : List String)
    (as : List Tagged) : List AggProblem :=
  as.filterMap fun a => if target snake a ∈ broken then none else analyzeAggregate snake rels a

theorem runtimeAggregates_cons (snake : String → String) (rels : List Rel) (a : Tagged) (as : List Tagged) :
    runtimeAggregates snake rels (a :: as) =
      match runtimeAggregate snake rels a with
      | .error p => some p
      | .ok _ => runtimeAggregates snake rels as := by
  unfold runtimeAggregates
  simp only [List.foldlM_cons]
  cases runtimeAggregate snake rels a <;> simp [bind, Except.bind]

/-- (G4) The framework and the analyzer take the same tags as aggregates'.
The two are the same Go code, so this holds by definition. -/
theorem tagged_same (field : String) (type : FieldType) (tag : String) :
    runtimeTagged field type tag = analyzeTagged field type tag := rfl

/-- (G4) With every relationship read, the analyzer reports a problem
for an aggregate just when the framework panics, and its first is the
framework's. -/
theorem aggregates_same (snake : String → String) (rels : List Rel) (as : List Tagged) :
    (analyzeAggregates snake rels [] as).head? = runtimeAggregates snake rels as := by
  induction as with
  | nil => rfl
  | cons a as ih =>
    rw [runtimeAggregates_cons]
    have h := aggregate_same snake rels a
    unfold analyzeAggregates at ih ⊢
    simp only [List.not_mem_nil, ite_false] at ih ⊢
    rw [List.filterMap_cons]
    revert h
    cases runtimeAggregate snake rels a <;> intro h <;> simp only at h <;> rw [← h]
    · rfl
    · exact ih

/-! ## A relationship's tag and its aggregates together

The framework reads every relationship before any aggregate, so a broken
relationship panics first, whatever its aggregates say. The analyzer
reports every broken relationship, as `Call` lets it report every failing
check. But an aggregate of a broken relationship is a check that depends
on an earlier one, in `Call`'s sense: the framework never makes it while
the relationship is broken, and once the relationship is fixed, its
verdict may change. `findRel` then finds the fixed relationship, which can
turn a `badTarget` into an aggregate that's right. So the analyzer skips
it: reporting it could name a mistake that isn't one.
-/

/-- A field tagged with a relationship: its name in snake case, its kind
as the tag spells it, its type, and the tag's options. -/
structure RelField where
  name : String
  kind : String
  type : RelType
  opts : String
  deriving DecidableEq, Repr

/-- A field with a `model` tag, as `relationsOf` reads it: a relationship
or an aggregate. `tagged_same` shows both sides tell them apart the same
way. -/
inductive Field where
  | rel (f : RelField)
  | agg (a : Tagged)

/-- What the framework reads from a relationship field: its kind, or the
problem it panics on. -/
def runtimeKind (f : RelField) : Except FieldProblem Kind :=
  (runtimeRelation f.kind f.type f.opts).map Prod.fst

/-- What the analyzer reads from a relationship field. -/
def analyzeKind (f : RelField) : Except FieldProblem Kind :=
  (analyzeRelation f.kind f.type f.opts).map Prod.fst

theorem kind_same : runtimeKind = analyzeKind := by
  funext f
  exact relation_same f.kind f.type f.opts

/-- The relationships read without a problem, by `read`. -/
def readRels (read : RelField → Except FieldProblem Kind) : List Field → List Rel
  | [] => []
  | .rel f :: fs =>
    match read f with
    | .ok k => ⟨f.name, k == .morphTo⟩ :: readRels read fs
    | .error _ => readRels read fs
  | .agg _ :: fs => readRels read fs

/-- The names of the broken relationships. -/
def brokenNames (read : RelField → Except FieldProblem Kind) : List Field → List String
  | [] => []
  | .rel f :: fs =>
    match read f with
    | .ok _ => brokenNames read fs
    | .error _ => f.name :: brokenNames read fs
  | .agg _ :: fs => brokenNames read fs

/-- The aggregates, in field order. -/
def aggregates : List Field → List Tagged
  | [] => []
  | .agg a :: fs => a :: aggregates fs
  | _ :: fs => aggregates fs

/-- The broken relationships' problems, in field order. -/
def relProblems (read : RelField → Except FieldProblem Kind) : List Field → List FieldProblem
  | [] => []
  | .rel f :: fs =>
    match read f with
    | .ok _ => relProblems read fs
    | .error p => p :: relProblems read fs
  | .agg _ :: fs => relProblems read fs

/-- A problem of either kind. -/
inductive Issue where
  | rel (problem : FieldProblem)
  | agg (problem : AggProblem)
  deriving DecidableEq, Repr

/-- The framework's `relationsOf`, `relation.go:127-214`: the first broken
relationship, or else the first aggregate it panics on. -/
def runtimeRelationsOf (snake : String → String) (fs : List Field) : Option Issue :=
  match relProblems runtimeKind fs with
  | p :: _ => some (.rel p)
  | [] => (runtimeAggregates snake (readRels runtimeKind fs) (aggregates fs)).map .agg

/-- The analyzer's `relationsOf`, `internal/model/schema/relation.go:90-137`:
every broken relationship, then every aggregate's problem, skipping the
aggregates of broken relationships. -/
def analyzeRelationsOf (snake : String → String) (fs : List Field) : List Issue :=
  (relProblems analyzeKind fs).map .rel ++
    (analyzeAggregates snake (readRels analyzeKind fs) (brokenNames analyzeKind fs)
      (aggregates fs)).map .agg

theorem relProblems_nil (read : RelField → Except FieldProblem Kind) (fs : List Field)
    (h : relProblems read fs = []) : brokenNames read fs = [] := by
  induction fs with
  | nil => rfl
  | cons f fs ih =>
    rcases f with f | a
    · cases hr : read f <;> simp_all [relProblems, brokenNames]
    · simp_all [relProblems, brokenNames]

/-- The analyzer's first issue is the framework's panic, over a whole
model's tags: relationship types and options first, in field order, then
aggregates. -/
theorem relationsOf_first (snake : String → String) (fs : List Field) :
    (analyzeRelationsOf snake fs).head? = runtimeRelationsOf snake fs := by
  unfold analyzeRelationsOf runtimeRelationsOf
  rw [← kind_same]
  cases h : relProblems runtimeKind fs with
  | cons p ps => simp
  | nil =>
    rw [relProblems_nil runtimeKind fs h, ← aggregates_same]
    simp [List.head?_map]

/-- (G5) The analyzer reports no aggregate of a broken relationship. -/
theorem broken_skipped (snake : String → String) (fs : List Field) (p : AggProblem)
    (hp : p ∈ analyzeAggregates snake (readRels analyzeKind fs) (brokenNames analyzeKind fs)
      (aggregates fs)) :
    ∃ a ∈ aggregates fs, target snake a ∉ brokenNames analyzeKind fs ∧
      analyzeAggregate snake (readRels analyzeKind fs) a = some p := by
  unfold analyzeAggregates at hp
  rw [List.mem_filterMap] at hp
  obtain ⟨a, ha, h⟩ := hp
  by_cases hb : target snake a ∈ brokenNames analyzeKind fs
  · simp [hb] at h
  · exact ⟨a, ha, hb, by simpa [hb] using h⟩

theorem findRel_filter (rels : List Rel) (keep : Rel → Bool) (name : String)
    (h : ∀ r ∈ rels, r.name = name → keep r = true) :
    findRel (rels.filter keep) name = findRel rels name := by
  induction rels with
  | nil => rfl
  | cons r rs ih =>
    have ih := ih (fun r' hr => h r' (List.mem_cons_of_mem _ hr))
    by_cases hn : r.name = name
    · have := h r (by simp) hn
      simp [findRel, this, hn]
    · by_cases hk : keep r = true
      · simp only [findRel] at ih ⊢
        simp [hk, hn, ih]
      · simp only [findRel] at ih ⊢
        simp [hk, hn, ih]

/-- The fixes of the broken relationships: any list of relationships whose
read ones, in order, are `rels`, with the rest named as broken ones. -/
def Fixes (rels : List Rel) (broken : List String) (rels' : List Rel) : Prop :=
  rels'.filter (fun r => decide (r.name ∉ broken)) = rels.filter (fun r => decide (r.name ∉ broken))

/-- (G5) What the analyzer reports for an aggregate of a relationship that
isn't broken stays the framework's verdict however the broken ones are
fixed: fixing them can't change it. -/
theorem reported_stable (snake : String → String) (rels rels' : List Rel) (broken : List String)
    (hf : Fixes rels broken rels') (a : Tagged) (ha : target snake a ∉ broken) :
    analyzeAggregate snake rels' a = analyzeAggregate snake rels a := by
  have key : ∀ (l : List Rel) (n : String), n ∉ broken →
      findRel l n = findRel (l.filter (fun r => decide (r.name ∉ broken))) n := by
    intro l n hn
    rw [findRel_filter]
    intro r _ e
    simp [e, hn]
  have hfind : ∀ n, n ∉ broken → findRel rels' n = findRel rels n := by
    intro n hn
    rw [key rels' n hn, key rels n hn, hf]
  unfold analyzeAggregate
  by_cases hc : a.fn = "count"
  · have ht : (cutSuffix (snake a.field) "_count").1 ∉ broken := by
      simpa [target, hc] using ha
    simp only [hc, ite_true]
    revert ht
    obtain ⟨of, isCount⟩ := cutSuffix (snake a.field) "_count"
    intro ht
    simp only at ht ⊢
    cases isCount
    · rfl
    · cases hr : findRel rels of with
      | none => simp [hfind of ht, hr]
      | some r => by_cases hm : r.morphTo = true <;> simp [hfind of ht, hr, hm]
  · have ht : a.relation ∉ broken := by simpa [target, hc] using ha
    simp only [hc, ite_false]
    simp only [hfind _ ht]

/-- (G5) Reporting an aggregate of a broken relationship could be wrong: a
`sum=posts.votes` whose `posts` relationship is broken has no
relationship to find, but once `posts` is fixed the framework takes it. -/
theorem broken_would_be_wrong :
    analyzeAggregate id [] ⟨"sum", "posts", "votes", "Votes", .kind .int, "sum=posts.votes"⟩ =
        some (.badTarget "Votes") ∧
      runtimeAggregate id [⟨"posts", false⟩]
        ⟨"sum", "posts", "votes", "Votes", .kind .int, "sum=posts.votes"⟩ = .ok () :=
  ⟨by rfl, by rfl⟩

/-! ## A model's whole read

`relationsOf_first` is about the relationships alone. The framework's
`readSchema` (`model/model.go:214-306`) reads them last, so its panic for
a model is the relationships' only when every step before passes. The
analyzer's `readModel` (`internal/model/schema/read.go:136-197`) makes the same
steps in the same order:

1. a pointer, or a type that isn't a struct, stops the read;
2. a join row: a wrapper of the wrong shape stops it, and the join row's
   columns add issues;
3. `checkHooks` may stop it;
4. `embedsOf` may stop it;
5. `columnsOf` adds issues, and may stop it;
6. the key adds an issue, or no ID column stops it;
7. `routeColumn` may stop it;
8. `relationsOf` adds the issues `analyzeRelationsOf` lists.

A `reading` (`read.go:98-133`) keeps the issues in order. `stop` ends the
read: with no issue before, it keeps the problem, or marks the model
opaque when the analyzer can't spell the framework's words. `add` stops at
the first issue it can't spell (`unspelled`), so the issues it keeps are
the ones before it.

This section ports `reading` over abstract steps, and proves that the
model's first issue, or its problem, is the framework's panic, and that
the model is usable just when the framework reads it without one. -/

/-- One step of `readModel`: the issues it adds, each with whether the
analyzer can spell it, then the panic it stops the read at, if any, with
the same. -/
structure Step (P : Type) where
  issues : List (P × Bool)
  stop : Option (P × Bool)

/-- The framework panics at a step's first issue, or else at its stop. -/
def Step.panic {P : Type} (s : Step P) : Option P :=
  (s.issues.head?.map (·.1)).or (s.stop.map (·.1))

/-- The framework's read: the panic of the first step that has one. -/
def runtimeRead {P : Type} (steps : List (Step P)) : Option P := steps.findSome? Step.panic

/-- `reading`, `read.go:98-101`, with the fields of `Model` it sets. -/
structure Reading (P : Type) where
  issues : List P := []
  problem : Option P := none
  hidden : Bool := false
  stopped : Bool := false

/-- `reading.stop`, `read.go:106-118`. -/
def Reading.stop {P : Type} (r : Reading P) (p : P) (spelled : Bool) : Reading P :=
  if r.stopped then r
  else if !r.issues.isEmpty then { r with stopped := true }
  else if spelled then { r with stopped := true, problem := some p }
  else { r with stopped := true, hidden := true }

/-- `reading.add`, `read.go:122-133`. -/
def Reading.add {P : Type} (r : Reading P) : List (P × Bool) → Reading P
  | [] => r
  | (p, spelled) :: is =>
    if r.stopped then r
    else if !spelled then r.stop p false
    else ({ r with issues := r.issues ++ [p] } : Reading P).add is

/-- One step of `readModel`. -/
def Reading.step {P : Type} (r : Reading P) (s : Step P) : Reading P :=
  let r := r.add s.issues
  match s.stop with
  | none => r
  | some (p, spelled) => r.stop p spelled

/-- The analyzer's `readModel`. -/
def analyzeRead {P : Type} (steps : List (Step P)) : Reading P := steps.foldl Reading.step {}

/-- A reading that has settled on the framework's panic `p`: its first
issue is `p`, or it stopped with no issue, at `p` or opaque. -/
def Settled {P : Type} (r : Reading P) (p : P) : Prop :=
  (r.issues.head? = some p ∧ r.problem = none) ∨
    (r.stopped = true ∧ r.issues = [] ∧ r.problem = some p) ∨
    (r.stopped = true ∧ r.issues = [] ∧ r.problem = none ∧ r.hidden = true)

theorem settled_stop {P : Type} (r : Reading P) (p q : P) (sp : Bool) (h : Settled r p) :
    Settled (r.stop q sp) p := by
  unfold Reading.stop
  rcases h with ⟨hh, hp⟩ | h2 | h3
  · by_cases hs : r.stopped = true
    · simp only [hs, ite_true]; exact Or.inl ⟨hh, hp⟩
    · have : r.issues.isEmpty = false := by
        cases hi : r.issues with
        | nil => rw [hi] at hh; cases hh
        | cons => rfl
      simp only [hs, this, Bool.not_false, ite_true, Bool.false_eq_true, ite_false]
      exact Or.inl ⟨hh, hp⟩
  · simp only [h2.1, ite_true]; exact Or.inr (Or.inl h2)
  · simp only [h3.1, ite_true]; exact Or.inr (Or.inr h3)

theorem settled_add {P : Type} (is : List (P × Bool)) (r : Reading P) (p : P) (h : Settled r p) :
    Settled (r.add is) p := by
  induction is generalizing r with
  | nil => exact h
  | cons x is ih =>
    obtain ⟨q, sp⟩ := x
    unfold Reading.add
    by_cases hs : r.stopped = true
    · simp only [hs, ite_true]; exact h
    · simp only [hs, Bool.false_eq_true, ite_false]
      cases sp
      · exact settled_stop r p q false h
      · simp only [Bool.not_true, Bool.false_eq_true, ite_false]
        apply ih
        rcases h with ⟨hh, hp⟩ | ⟨hs', _⟩ | ⟨hs', _⟩
        · refine Or.inl ⟨?_, hp⟩
          cases hi : r.issues with
          | nil => rw [hi] at hh; cases hh
          | cons a l => rw [hi] at hh; simpa using hh
        · exact absurd hs' hs
        · exact absurd hs' hs

theorem settled_step {P : Type} (r : Reading P) (s : Step P) (p : P) (h : Settled r p) :
    Settled (r.step s) p := by
  unfold Reading.step
  have := settled_add s.issues r p h
  cases s.stop with
  | none => exact this
  | some x => exact settled_stop _ p x.1 x.2 this

theorem settled_foldl {P : Type} (steps : List (Step P)) (r : Reading P) (p : P) (h : Settled r p) :
    Settled (steps.foldl Reading.step r) p := by
  induction steps generalizing r with
  | nil => exact h
  | cons s steps ih => exact ih _ (settled_step r s p h)

/-- A step with no panic leaves a fresh reading fresh, and a step with
one settles it on that panic. -/
theorem fresh_step {P : Type} (s : Step P) :
    (s.panic = none → ({} : Reading P).step s = {}) ∧
      (∀ p, s.panic = some p → Settled (({} : Reading P).step s) p) := by
  obtain ⟨issues, stop⟩ := s
  constructor
  · intro h
    cases issues with
    | cons => simp [Step.panic] at h
    | nil =>
      cases stop with
      | some => simp [Step.panic] at h
      | none => rfl
  · intro p h
    unfold Reading.step
    simp only
    cases issues with
    | cons x is =>
      obtain ⟨q, sp⟩ := x
      simp only [Step.panic, List.head?_cons, Option.map_some, Option.some_or,
        Option.some.injEq] at h
      subst h
      have hset : Settled (({} : Reading P).add ((q, sp) :: is)) q := by
        unfold Reading.add
        cases sp
        · simp only [Bool.false_eq_true, ite_false, Bool.not_false, ite_true]
          unfold Reading.stop
          simp only [Bool.false_eq_true, ite_false, List.isEmpty_nil, Bool.not_true]
          exact Or.inr (Or.inr ⟨rfl, rfl, rfl, rfl⟩)
        · simp only [Bool.false_eq_true, ite_false, Bool.not_true]
          apply settled_add
          exact Or.inl ⟨rfl, rfl⟩
      cases stop with
      | none => exact hset
      | some y => exact settled_stop _ q y.1 y.2 hset
    | nil =>
      cases stop with
      | none => simp [Step.panic] at h
      | some y =>
        obtain ⟨q, sp⟩ := y
        simp only [Step.panic, List.head?_nil, Option.map_none, Option.none_or, Option.map_some,
          Option.some.injEq] at h
        subst h
        simp only [Reading.add]
        unfold Reading.stop
        cases sp
        · exact Or.inr (Or.inr ⟨rfl, rfl, rfl, rfl⟩)
        · exact Or.inr (Or.inl ⟨rfl, rfl, rfl⟩)

/-- What the analyzer's read says, by the framework's panic. -/
theorem analyzeRead_spec {P : Type} (steps : List (Step P)) :
    match runtimeRead steps with
    | none => analyzeRead steps = {}
    | some p => Settled (analyzeRead steps) p := by
  unfold analyzeRead runtimeRead
  induction steps with
  | nil => rfl
  | cons s steps ih =>
    rw [List.findSome?_cons, List.foldl_cons]
    cases h : s.panic with
    | none =>
      simp only
      rw [(fresh_step s).1 h]
      exact ih
    | some p =>
      simp only
      exact settled_foldl steps _ p ((fresh_step s).2 p h)

/-- (G6) The model's first issue is the framework's panic. -/
theorem read_first {P : Type} (steps : List (Step P)) (p : P)
    (h : (analyzeRead steps).issues.head? = some p) : runtimeRead steps = some p := by
  have hs := analyzeRead_spec steps
  revert hs
  cases runtimeRead steps with
  | none => intro hs; rw [hs] at h; cases h
  | some q =>
    intro hs
    rcases hs with ⟨hh, _⟩ | ⟨_, hi, _⟩ | ⟨_, hi, _⟩
    · rw [h] at hh; exact hh.symm ▸ rfl
    · rw [hi] at h; cases h
    · rw [hi] at h; cases h

/-- (G6) A model's problem is the framework's panic, and comes with no
issue. -/
theorem read_problem {P : Type} (steps : List (Step P)) (p : P)
    (h : (analyzeRead steps).problem = some p) :
    (analyzeRead steps).issues = [] ∧ runtimeRead steps = some p := by
  have hs := analyzeRead_spec steps
  revert hs
  cases runtimeRead steps with
  | none => intro hs; rw [hs] at h; cases h
  | some q =>
    intro hs
    rcases hs with ⟨_, hp⟩ | ⟨_, hi, hp⟩ | ⟨_, _, hp, _⟩
    · rw [h] at hp; cases hp
    · rw [h] at hp; cases hp; exact ⟨hi, rfl⟩
    · rw [h] at hp; cases hp

/-- (G6) A model is usable, with no issue, problem, or opacity, just when
the framework reads it without a panic. -/
theorem read_usable {P : Type} (steps : List (Step P)) :
    ((analyzeRead steps).issues = [] ∧ (analyzeRead steps).problem = none ∧
      (analyzeRead steps).hidden = false) ↔ runtimeRead steps = none := by
  have hs := analyzeRead_spec steps
  revert hs
  cases runtimeRead steps with
  | none => intro hs; rw [hs]; simp
  | some q =>
    intro hs
    simp only [reduceCtorEq, iff_false, not_and]
    intro hi hp ho
    rcases hs with ⟨hh, _⟩ | ⟨_, _, hp'⟩ | ⟨_, _, _, ho'⟩
    · rw [hi] at hh; cases hh
    · rw [hp] at hp'; cases hp'
    · rw [ho] at ho'; cases ho'

/-- `relationsOf`'s step, the last of `readModel`: the issues
`analyzeRelationsOf` lists, as the model's issues by `emb`, each spelled
or not. -/
def relationsStep {P : Type} (snake : String → String) (fs : List Field) (emb : Issue → P)
    (spelled : Issue → Bool) : Step P :=
  ⟨(analyzeRelationsOf snake fs).map fun i => (emb i, spelled i), none⟩

/-- (G6) The relationships' step panics where the framework's
`relationsOf` does, and a model's read panics there when every step
before it passes. -/
theorem read_relations {P : Type} (snake : String → String) (fs : List Field) (emb : Issue → P)
    (spelled : Issue → Bool) (pre : List (Step P)) :
    runtimeRead (pre ++ [relationsStep snake fs emb spelled]) =
      (runtimeRead pre).or ((runtimeRelationsOf snake fs).map emb) := by
  unfold runtimeRead
  rw [List.findSome?_append]
  congr 1
  simp only [List.findSome?_cons, List.findSome?_nil]
  have : (relationsStep snake fs emb spelled).panic = (runtimeRelationsOf snake fs).map emb := by
    unfold relationsStep Step.panic
    rw [← relationsOf_first]
    simp [List.head?_map, Option.map_map, Function.comp_def]
  rw [this]
  cases (runtimeRelationsOf snake fs).map emb <;> rfl

end LaravelGoLint.Tag

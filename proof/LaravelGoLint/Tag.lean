/-!
# Relationship tags

The framework's `relationsOf` (`model/relation.go:127-214`) reads each
field's `model` tag. For a relationship it reads the options one by one,
assigning each to a field of the relation, so the last of a repeated
option wins. For an aggregate it checks, once every relationship is read,
that the field names a relationship and fits the function.

The analyzer's `relationsOf` (`internal/schema/relation.go`,
`internal/schema/aggregate.go`) mirrors both. It keeps a relationship's
options as a list in order, and `Relation.Option` searches it backward.
It reports every problem, where the framework panics at the first.

This file ports both sides and proves they agree: on which tags they
accept, on the first problem, and on the value of each option.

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

/-- The framework's reading of a tag's options, `relation.go:153-193`. -/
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

/-- The framework's test for an aggregate tag, `relation.go:141-150`. -/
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

/-- A field with a `model` tag, as `relationsOf` reads it: a relationship,
which is read or broken, or an aggregate. -/
inductive Field where
  | rel (r : Rel) (problem : Option String)
  | agg (a : Tagged)

/-- The relationships read without a problem. -/
def readRels : List Field → List Rel
  | [] => []
  | .rel r none :: fs => r :: readRels fs
  | _ :: fs => readRels fs

/-- The names of the broken relationships. -/
def brokenNames : List Field → List String
  | [] => []
  | .rel r (some _) :: fs => r.name :: brokenNames fs
  | _ :: fs => brokenNames fs

/-- The aggregates, in field order. -/
def aggregates : List Field → List Tagged
  | [] => []
  | .agg a :: fs => a :: aggregates fs
  | _ :: fs => aggregates fs

/-- The broken relationships' problems, in field order. -/
def relProblems : List Field → List String
  | [] => []
  | .rel _ (some p) :: fs => p :: relProblems fs
  | _ :: fs => relProblems fs

/-- A problem of either kind. -/
inductive Issue where
  | rel (problem : String)
  | agg (problem : AggProblem)
  deriving DecidableEq, Repr

/-- The framework's `relationsOf`: the first broken relationship, or else
the first aggregate it panics on. -/
def runtimeRelationsOf (snake : String → String) (fs : List Field) : Option Issue :=
  match relProblems fs with
  | p :: _ => some (.rel p)
  | [] => (runtimeAggregates snake (readRels fs) (aggregates fs)).map .agg

/-- The analyzer's `relationsOf`: every broken relationship, then every
aggregate's problem, skipping the aggregates of broken relationships. -/
def analyzeRelationsOf (snake : String → String) (fs : List Field) : List Issue :=
  (relProblems fs).map .rel ++
    (analyzeAggregates snake (readRels fs) (brokenNames fs) (aggregates fs)).map .agg

theorem relProblems_nil (fs : List Field) (h : relProblems fs = []) : brokenNames fs = [] := by
  induction fs with
  | nil => rfl
  | cons f fs ih =>
    rcases f with ⟨r, _ | p⟩ | a <;> simp_all [relProblems, brokenNames]

/-- The analyzer's first issue is the framework's panic, over a whole
model's tags. -/
theorem relationsOf_first (snake : String → String) (fs : List Field) :
    (analyzeRelationsOf snake fs).head? = runtimeRelationsOf snake fs := by
  unfold analyzeRelationsOf runtimeRelationsOf
  cases h : relProblems fs with
  | cons p ps => simp
  | nil =>
    rw [relProblems_nil fs h, ← aggregates_same]
    simp [List.head?_map]

/-- (G5) The analyzer reports no aggregate of a broken relationship. -/
theorem broken_skipped (snake : String → String) (fs : List Field) (p : AggProblem)
    (hp : p ∈ analyzeAggregates snake (readRels fs) (brokenNames fs) (aggregates fs)) :
    ∃ a ∈ aggregates fs, target snake a ∉ brokenNames fs ∧
      analyzeAggregate snake (readRels fs) a = some p := by
  unfold analyzeAggregates at hp
  rw [List.mem_filterMap] at hp
  obtain ⟨a, ha, h⟩ := hp
  by_cases hb : target snake a ∈ brokenNames fs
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

end LaravelGoLint.Tag

/-!
# Relationship options

The framework's `relationsOf` (`model/relation.go:126-217`) reads the options
of a relationship's `model` tag one by one, and assigns each to a field of the
relation, so the last of a repeated option wins.

The analyzer's `readRelationOptions` (`internal/model/schema/relation.go`) keeps
the options as a list in order, and `Relation.Option` searches it backward.

This file ports both, and proves that they agree for any number of options: on
which tags they accept, on the first problem, and on the value of each option.

What else a tag can get wrong has no theorem. Both sides are one switch for a
field's type and an aggregate's, so `TestRelationsAgreeWithTheFramework` in
`internal/model/schema/tag_oracle_test.go` runs the framework on generated models
instead.
-/

namespace LaravelGoLint.Tag

/-- `strings.Cut`. -/
def cut (s sep : String) : String × String × Bool :=
  match s.splitOn sep with
  | [] | [_] => (s, "", false)
  | a :: rest => (a, String.intercalate sep rest, true)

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

/-- `relationKind.joined`, `relation.go:115-117`. -/
def Kind.joined : Kind → Bool
  | .belongsToMany | .morphToMany | .morphedByMany => true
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

end LaravelGoLint.Tag

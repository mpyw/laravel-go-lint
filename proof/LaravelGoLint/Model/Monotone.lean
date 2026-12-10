import LaravelGoLint.Model.Path
import LaravelGoLint.Model.Column

/-!
# Learning more never takes a report back

The analyzer is silent where it can't read a model, or doesn't know a
model's table. When it learns more, say because a `TableName` method now
returns a constant or a model's package now loads, it reports more, but it
never drops a report it gave: each report rests only on what it knew, and
that stays true.

The other side of this: silence where the analyzer knows little says
nothing about the code. It is not a sign the framework accepts it.
-/

namespace LaravelGoLint.Monotone

open LaravelGoLint.Path
open LaravelGoLint.Column (Model analyzeWhere runtimeWhere)

/-- (M1) Reading more models never takes back a report on a path. -/
theorem analyze_mono (w : World) (known known' : Nat → Bool)
    (hk : ∀ n, known n = true → known' n = true) :
    ∀ (m : Nat) (p : List String), analyze w known m p = .report → analyze w known' m p = .report := by
  intro m p
  induction p generalizing m with
  | nil => simp [analyze]
  | cons s rest ih =>
    simp only [analyze]
    cases find (w m) s with
    | none => simp
    | some r =>
      simp only
      by_cases hmt : r.kind = .morphTo
      · simp [hmt]
      · simp only [hmt, ite_false]
        cases hkn : known r.target
        · simp
        · simp only [hk r.target hkn, ite_true]
          exact ih r.target

/-- (M2) Knowing a model's table never takes back a report on a column:
what the analyzer reports without the table it reports with any table. -/
theorem analyzeWhere_mono (parse : String → Column.Name) (m : Model) (c : Column.Cond) (t : String) :
    analyzeWhere parse m none c = .report → analyzeWhere parse m (some t) c = .report := by
  unfold analyzeWhere Column.analyzeName
  cases m.embed c.column with
  | some _ => exact id
  | none =>
    simp only
    cases (parse c.column).table with
    | none => exact id
    | some _ => simp

/-- (M2) with the model's own table, which is the one the analyzer
learns. -/
theorem analyzeWhere_mono_table (parse : String → Column.Name) (m : Model) (c : Column.Cond) :
    analyzeWhere parse m none c = .report → analyzeWhere parse m (some m.table) c = .report :=
  analyzeWhere_mono parse m c m.table

/-- A user model whose `user` relationship reads a model with no
relationships. -/
def userWorld : World := fun n => if n = 0 then [⟨"user", .other, 1⟩] else []

/-- (M3) Silence is not evidence: when the analyzer can't read the user
model, it is silent on `With("user.posts")`, which the framework panics on
and which the analyzer reports once it can read every model. -/
theorem silent_not_evidence :
    analyze userWorld (fun _ => false) 0 ["user", "posts"] = .silent ∧
      runtime userWorld (fun _ => true) 0 ["user", "posts"] = .panic ∧
      analyze userWorld (fun _ => true) 0 ["user", "posts"] = .report := by
  refine ⟨rfl, rfl, rfl⟩

/-- A `users` table with a `name` column. -/
def users : Model := ⟨"users", ["name"], []⟩

/-- (M3) for columns: without the table, the analyzer is silent on
`Where("users.nmae", ...)`, which the framework panics on, and which it
reports once it knows the table. -/
theorem silent_not_evidence_column :
    let parse : String → Column.Name := fun _ => ⟨some "users", "nmae"⟩
    let c : Column.Cond := ⟨"users.nmae", .arg "=" true, true, true⟩
    analyzeWhere parse users none c = .silent ∧
      runtimeWhere parse users c = .panic ∧
      analyzeWhere parse users (some users.table) c = .report := by
  refine ⟨?_, ?_, ?_⟩ <;> decide

/-! ## Adding a column or a relationship (E22)

More columns or relationships take reports away. On a column every report
of a larger model is one of the smaller's. On a path a report may change
kind: a segment with no relationship can become a `morph_to` relationship
that isn't last (`morphTo_appears`). A "no relationship" report of the
larger world is still a "no relationship" report of the smaller one,
though possibly on an earlier segment. Adding a relationship by a name the
model already has is not adding: it shadows the old one, and the path can
then gain a report (`shadow_adds_report`). -/

open LaravelGoLint.Column (analyzeName analyzeWrite analyzeField)

/-- (E22) More columns never add a report on a cut name, every one of
which says the model has no such column. -/
theorem analyzeName_antitone (cols cols' : List String) (h : ∀ c ∈ cols, c ∈ cols')
    (table : Option String) (c : Column.Name) :
    analyzeName cols' table c = .report → analyzeName cols table c = .report := by
  unfold analyzeName
  have hm : c.name ∈ cols → c.name ∈ cols' := h c.name
  cases c.table with
  | none => by_cases h1 : c.name ∈ cols <;> by_cases h2 : c.name ∈ cols' <;> simp_all
  | some t =>
    cases table with
    | none => simp
    | some k => by_cases h1 : c.name ∈ cols <;> by_cases h2 : c.name ∈ cols' <;> simp_all

/-- (E22) for `Where`: a model with more columns, and the same
embeds, reports no condition the smaller one doesn't, whatever table the
analyzer knows. -/
theorem analyzeWhere_antitone (parse : String → Column.Name) (m m' : Model)
    (he : m'.embeds = m.embeds) (h : ∀ c ∈ m.columns, c ∈ m'.columns)
    (table : Option String) (c : Column.Cond) :
    analyzeWhere parse m' table c = .report → analyzeWhere parse m table c = .report := by
  have hemb : m'.embed c.column = m.embed c.column := by simp [Model.embed, he]
  unfold analyzeWhere
  rw [hemb]
  cases m.embed c.column with
  | some _ => exact id
  | none => exact analyzeName_antitone m.columns m'.columns h table (parse c.column)

/-- (E22) for a written column. -/
theorem analyzeWrite_antitone (json : String → String) (m m' : Model)
    (he : m'.embeds = m.embeds) (h : ∀ c ∈ m.columns, c ∈ m'.columns) (s : String) (adds : Bool) :
    analyzeWrite json m' s adds = .report → analyzeWrite json m s adds = .report := by
  have hemb : m'.embed s = m.embed s := by simp [Model.embed, he]
  unfold analyzeWrite
  rw [hemb]
  cases m.embed s with
  | some _ => exact id
  | none =>
    have := h (json s)
    by_cases h1 : json s ∈ m.columns <;> by_cases h2 : json s ∈ m'.columns <;> simp_all

/-- (E22) for `Field`. -/
theorem analyzeField_antitone (m m' : Model) (h : ∀ c ∈ m.columns, c ∈ m'.columns) (s : String) :
    analyzeField m' s = .report → analyzeField m s = .report := by
  unfold analyzeField
  have := h s
  by_cases h1 : s ∈ m.columns <;> by_cases h2 : s ∈ m'.columns <;> simp_all

/-- Why `analyze` reports a path: a segment the model has no relationship
by, or a `morph_to` relationship that isn't the last segment. Each names
the model and the segment. -/
inductive Reason where
  | missing (m : Nat) (s : String)
  | morphPast (m : Nat) (s : String)
  deriving DecidableEq

/-- `analyze`, with the reason for its report. -/
def reason (w : World) (known : Nat → Bool) : Nat → List String → Option Reason
  | _, [] => none
  | m, s :: rest =>
    match find (w m) s with
    | none => some (.missing m s)
    | some r =>
      if r.kind = .morphTo then
        if rest = [] then none else some (.morphPast m s)
      else if known r.target then reason w known r.target rest
      else none

/-- `reason` gives a reason exactly when `analyze` reports. -/
theorem analyze_eq_report_iff (w : World) (known : Nat → Bool) :
    ∀ (m : Nat) (p : List String), analyze w known m p = .report ↔ (reason w known m p).isSome := by
  intro m p
  induction p generalizing m with
  | nil => simp [analyze, reason]
  | cons s rest ih =>
    simp only [analyze, reason]
    cases find (w m) s with
    | none => simp
    | some r =>
      simp only
      by_cases hmt : r.kind = .morphTo
      · by_cases hr : rest = [] <;> simp [hmt, hr]
      · simp only [hmt, ite_false]
        cases known r.target
        · simp
        · exact ih r.target

/-- `w'` has every relationship `w` has: each name `w` finds, `w'` finds
the same relationship by. -/
def Extends (w w' : World) : Prop :=
  ∀ m s r, find (w m) s = some r → find (w' m) s = some r

/-- (E22) for paths: every "no relationship" report of a world with more
relationships is a "no relationship" report of the smaller world, on the
same path, maybe at an earlier segment. -/
theorem missing_antitone (w w' : World) (hw : Extends w w') (known : Nat → Bool) :
    ∀ (m : Nat) (p : List String) (m' : Nat) (s' : String),
      reason w' known m p = some (.missing m' s') →
        ∃ m0 s0, reason w known m p = some (.missing m0 s0) := by
  intro m p
  induction p generalizing m with
  | nil => simp [reason]
  | cons s rest ih =>
    intro m' s' h
    simp only [reason] at h ⊢
    cases hf : find (w m) s with
    | none => exact ⟨m, s, rfl⟩
    | some r =>
      rw [hw m s r hf] at h
      simp only at h ⊢
      by_cases hmt : r.kind = .morphTo
      · by_cases hr : rest = [] <;> simp [hmt, hr] at h
      · simp only [hmt, ite_false] at h ⊢
        cases hk : known r.target
        · simp [hk] at h
        · simp only [hk, ite_true] at h ⊢
          exact ih r.target m' s' h

/-- (E22) for every report on a path: with more relationships the walk
reports no path it didn't, though the reason may change. -/
theorem analyze_antitone (w w' : World) (hw : Extends w w') (known : Nat → Bool) :
    ∀ (m : Nat) (p : List String), analyze w' known m p = .report → analyze w known m p = .report := by
  intro m p
  induction p generalizing m with
  | nil => simp [analyze]
  | cons s rest ih =>
    simp only [analyze]
    cases hf : find (w m) s with
    | none => simp
    | some r =>
      rw [hw m s r hf]
      simp only
      by_cases hmt : r.kind = .morphTo
      · simp [hmt]
      · simp only [hmt, ite_false]
        cases known r.target
        · simp
        · exact ih r.target

/-- (E22) for a call's path. -/
theorem check_antitone (w w' : World) (hw : Extends w w') (known : Nat → Bool) (m : Nat)
    (p : List String) : check w' known m p = .report → check w known m p = .report := by
  unfold check
  cases known m
  · simp
  · exact analyze_antitone w w' hw known m p

/-- Inserting a relationship by a name the model doesn't have, anywhere in
its fields, extends the world. -/
theorem find_insert (a b : List Rel) (x : Rel) (hx : ∀ r ∈ a ++ b, r.name ≠ x.name) (s : String)
    (r : Rel) (h : find (a ++ b) s = some r) : find (a ++ x :: b) s = some r := by
  have hr : r.name = s := by
    have := List.find?_some h
    simpa using this
  have hxs : (x.name == s) = false := by
    have hm : r ∈ a ++ b := List.mem_reverse.mp (List.mem_of_find?_eq_some h)
    have := hx r hm
    simp only [beq_eq_false_iff_ne, ne_eq]
    exact fun e => this (hr.trans e.symm)
  unfold find at h ⊢
  simp only [List.reverse_append, List.reverse_cons, List.append_assoc, List.singleton_append,
    List.find?_append, List.find?_cons, hxs] at h ⊢
  exact h

/-- A model with a relationship `comments` of kind `k` to model 1, or none. -/
def commentsWorld (k : Option Kind) : World := fun n =>
  if n = 0 then (match k with | some k => [⟨"comments", k, 1⟩] | none => []) else []

/-- Adding a `morph_to` relationship can give a report of another kind:
`With("comments.user")` is reported for no `comments` relationship, and,
once `comments` is a `morph_to`, for a `morph_to` that isn't last. -/
theorem morphTo_appears :
    Extends (commentsWorld none) (commentsWorld (some .morphTo)) ∧
      reason (commentsWorld none) (fun _ => true) 0 ["comments", "user"] =
        some (.missing 0 "comments") ∧
      reason (commentsWorld (some .morphTo)) (fun _ => true) 0 ["comments", "user"] =
        some (.morphPast 0 "comments") := by
  refine ⟨?_, rfl, rfl⟩
  intro m s r h
  simp [commentsWorld, find] at h

/-- Model 0's `user` reads model 1, which has `posts`; with a second
`user` field, as `UserID` and `UserId` give, `user` reads model 2. -/
def shadowWorld (shadow : Bool) : World := fun n =>
  if n = 0 then [⟨"user", .other, 1⟩] ++ (if shadow then [⟨"user", .other, 2⟩] else [])
  else if n = 1 then [⟨"posts", .other, 3⟩] else []

/-- Why `Extends` asks for the same relationship by each name: adding a
second `user` shadows the first, since `find` takes the last, and
`With("user.posts")` gains a "no relationship" report. -/
theorem shadow_adds_report :
    (∀ m, ∀ r ∈ shadowWorld false m, r ∈ shadowWorld true m) ∧
      analyze (shadowWorld false) (fun _ => true) 0 ["user", "posts"] = .silent ∧
      reason (shadowWorld true) (fun _ => true) 0 ["user", "posts"] = some (.missing 2 "posts") := by
  refine ⟨?_, rfl, rfl⟩
  intro m r h
  by_cases h0 : m = 0
  · subst h0; simp [shadowWorld] at h ⊢; exact Or.inl h
  · by_cases h1 : m = 1 <;> simp_all [shadowWorld]

end LaravelGoLint.Monotone

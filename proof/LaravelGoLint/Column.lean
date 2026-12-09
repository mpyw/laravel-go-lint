import LaravelGoLint.Path

/-!
# Column names

The framework's `schema.column` cuts a JSON path off a column, trims
spaces, and cuts off a table the column is qualified with. It checks the
name against the model's columns unless the table is another one's. The
analyzer does the same with the same `strings` calls, but it knows the
model's table only when it can read the table name, from the model's name
or from a `TableName` method that returns a constant; otherwise it leaves
every qualified column alone.

`Where` also takes the name of an embedded struct's columns as a whole,
before any cutting, and so does the analyzer.

The cutting is the same Go code on both sides, so it is a parameter here:
`parse` turns what a call passes into an optional table and a name.
-/

namespace LaravelGoLint.Column

open LaravelGoLint.Path (Outcome Verdict)

/-- A column a call names, once `schema.column` has cut it. -/
structure Name where
  table : Option String
  name : String

/-- The parts of a model's schema that columns are checked against. -/
structure Model where
  table : String
  columns : List String
  embeds : List String

/-- The framework's check of a name, once cut. -/
def runtimeName (m : Model) (c : Name) : Outcome :=
  match c.table with
  | none => if c.name ∈ m.columns then .ok else .panic
  | some t =>
    if t = m.table then (if c.name ∈ m.columns then .ok else .panic) else .ok

/-- The analyzer's check of a name, knowing the model's columns and maybe
its table. -/
def analyzeName (columns : List String) (table : Option String) (c : Name) : Verdict :=
  match c.table with
  | none => if c.name ∈ columns then .silent else .report
  | some t =>
    match table with
    | some known => if t = known then (if c.name ∈ columns then .silent else .report) else .silent
    | none => .silent

/-- The framework's `Where`: an embedded struct's name, or a column. -/
def runtimeWhere (parse : String → Name) (m : Model) (s : String) : Outcome :=
  if s ∈ m.embeds then .ok else runtimeName m (parse s)

/-- The analyzer's `Where`. -/
def analyzeWhere (parse : String → Name) (m : Model) (table : Option String) (s : String) : Verdict :=
  if s ∈ m.embeds then .silent else analyzeName m.columns table (parse s)

/-- Soundness of a cut name: when the analyzer knows the model's table or
knows it doesn't, a report means the framework panics. -/
theorem soundName (m : Model) (table : Option String) (c : Name)
    (h : table = none ∨ table = some m.table) :
    analyzeName m.columns table c = .report → runtimeName m c = .panic := by
  intro hr
  unfold analyzeName at hr
  unfold runtimeName
  cases hc : c.table with
  | none =>
    simp only [hc] at hr ⊢
    by_cases hn : c.name ∈ m.columns <;> simp_all
  | some t =>
    simp only [hc] at hr ⊢
    rcases h with h | h <;> subst h
    · simp at hr
    · by_cases ht : t = m.table <;> by_cases hn : c.name ∈ m.columns <;> simp_all

/-- Completeness of a cut name: knowing the table, the analyzer reports
every name the framework panics on. -/
theorem completeName (m : Model) (c : Name) :
    runtimeName m c = .panic → analyzeName m.columns (some m.table) c = .report := by
  intro hr
  unfold runtimeName at hr
  unfold analyzeName
  cases hc : c.table with
  | none =>
    simp only [hc] at hr ⊢
    by_cases hn : c.name ∈ m.columns <;> simp_all
  | some t =>
    simp only [hc] at hr ⊢
    by_cases ht : t = m.table <;> by_cases hn : c.name ∈ m.columns <;> simp_all

/-- Soundness of `Where`. -/
theorem soundWhere (parse : String → Name) (m : Model) (table : Option String) (s : String)
    (h : table = none ∨ table = some m.table) :
    analyzeWhere parse m table s = .report → runtimeWhere parse m s = .panic := by
  unfold analyzeWhere runtimeWhere
  by_cases he : s ∈ m.embeds
  · simp [he]
  · simp only [he, ite_false]
    exact soundName m table (parse s) h

/-- Completeness of `Where`, knowing the table. -/
theorem completeWhere (parse : String → Name) (m : Model) (s : String) :
    runtimeWhere parse m s = .panic → analyzeWhere parse m (some m.table) s = .report := by
  unfold analyzeWhere runtimeWhere
  by_cases he : s ∈ m.embeds
  · simp [he]
  · simp only [he, ite_false]
    exact completeName m (parse s)

end LaravelGoLint.Column

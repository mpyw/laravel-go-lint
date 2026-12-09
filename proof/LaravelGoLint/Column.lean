import LaravelGoLint.Path

/-!
# Column names

The framework checks a column name one of four ways, and the analyzer's
`checker.column` (`internal/check/check.go`) has a role for each
(`internal/calls/calls.go`, `Role`):

| Role | Framework | What it checks |
| --- | --- | --- |
| `Column`, `AggregateColumn` | `schema.column`, `model/model.go:464-481` | cut a JSON path, trim spaces, cut a table; check unless the table is another one's |
| `WhereColumn`, `RelatedColumn` | `Builder.Where`, `query.go:103-109`; `whereRelation`, `relation.go:906-907` | an embedded struct's name, else as `Column` |
| `WriteColumn` | `schema.touched`, `query.go:829-833`; `updating`, `write.go:418-421` | an embedded struct's name, else the name before `->`, exactly |
| `CreateColumn` | `FirstOrCreate`, `write.go:610-613` | an embedded struct's name, else the name exactly |
| `Field` | `schema.field`, `model.go:452-458` | the name exactly |

For `Column` the analyzer does the cutting with the same `strings` calls,
but it knows the model's table only when it can read the table name, from
the model's name or from a `TableName` method that returns a constant;
otherwise it leaves every qualified column alone. The cutting is the same
Go code on both sides, so it is a parameter here: `parse` turns what a
call passes into an optional table and a name, and `json` cuts what a
write passes at `->`.

A `Where` on an embedded struct's name, before any cutting, goes to
`embed.equals` (`model/embed.go:99-112`). That panics on an operator other
than `=` (`embed.go:100-101`), and on a value that isn't of the embed's
type or a pointer to one (`embed.columns`, `embed.go:63-64`). The analyzer's
`embedOperator` reports the operator when it is a constant, and stays
silent when the embed spans no columns: the framework's message then
indexes past their end and raises a runtime error instead. It doesn't
check the value. A write expands an embedded struct's name the same way
(`schema.expand`, `embed.go:80-95`), so a value of the wrong type panics
there too; for a `db.Values` literal `keys` and `embedValue` check that,
which this file doesn't model.

The `Where` of a `UniqueRule` or `ExistsRule` (`model/rule.go:242-258`)
checks an embedded struct's name with `schema.column` when the value is
nil, which panics, and otherwise compares it later through `Builder.Where`
with `=`. The analyzer's spec for it has no operator, so it is silent on
every embedded struct's name.
-/

namespace LaravelGoLint.Column

open LaravelGoLint.Path (Outcome Verdict)

/-- A column a call names, once `schema.column` has cut it. -/
structure Name where
  table : Option String
  name : String

/-- A field tagged `db:",embed"`: the name `Where` takes for its columns,
and whether it spans any (`EmbedFirst` is `""` when it spans none). -/
structure Embed where
  name : String
  spans : Bool

/-- The parts of a model's schema that columns are checked against. -/
structure Model where
  table : String
  columns : List String
  embeds : List Embed

/-- The embedded struct `s` names, as `schema.embedded` and `HasEmbed`
find it: the first by that name. -/
def Model.embed (m : Model) (s : String) : Option Embed :=
  m.embeds.find? (·.name == s)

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

/-- A condition of a `Where`: its column, its operator, and its value as
far as an embedded struct cares. -/
structure Cond where
  column : String
  operator : String
  /-- Whether the analyzer reads the operator as a constant string. -/
  operatorKnown : Bool
  /-- Whether the value is of the embed's type or a pointer to one. -/
  valueFits : Bool

/-- The framework's `Where`: an embedded struct's name, or a column. -/
def runtimeWhere (parse : String → Name) (m : Model) (c : Cond) : Outcome :=
  match m.embed c.column with
  | some _ => if c.operator = "=" ∧ c.valueFits = true then .ok else .panic
  | none => runtimeName m (parse c.column)

/-- The analyzer's `Where`: `embedOperator` for an embedded struct's name,
or a column. -/
def analyzeWhere (parse : String → Name) (m : Model) (table : Option String) (c : Cond) : Verdict :=
  match m.embed c.column with
  | some e => if c.operatorKnown = true ∧ c.operator ≠ "=" ∧ e.spans = true then .report else .silent
  | none => analyzeName m.columns table (parse c.column)

/-- The framework's `Where` of a rule, with whether its value is nil. -/
def runtimeRuleWhere (parse : String → Name) (m : Model) (s : String) (isNil valueFits : Bool) :
    Outcome :=
  match m.embed s with
  | some _ => if isNil then runtimeName m (parse s) else if valueFits then .ok else .panic
  | none => runtimeName m (parse s)

/-- The analyzer's `Where` of a rule: with no operator in its spec,
`embedOperator` returns at once. -/
def analyzeRuleWhere (parse : String → Name) (m : Model) (table : Option String) (s : String) :
    Verdict :=
  match m.embed s with
  | some _ => .silent
  | none => analyzeName m.columns table (parse s)

/-- The framework's check of a written column: `json` is `jsonColumn` for
`WriteColumn` and `id` for `CreateColumn`. -/
def runtimeWrite (json : String → String) (m : Model) (s : String) (valueFits : Bool) : Outcome :=
  match m.embed s with
  | some _ => if valueFits then .ok else .panic
  | none => if json s ∈ m.columns then .ok else .panic

/-- The analyzer's check of a written column: `strings.Cut` at `->` for
`WriteColumn`, nothing for `CreateColumn`, and no trimming or table. -/
def analyzeWrite (json : String → String) (m : Model) (s : String) : Verdict :=
  match m.embed s with
  | some _ => .silent
  | none => if json s ∈ m.columns then .silent else .report

/-- The framework's `schema.field`. -/
def runtimeField (m : Model) (s : String) : Outcome :=
  if s ∈ m.columns then .ok else .panic

/-- The analyzer's `Field`. -/
def analyzeField (m : Model) (s : String) : Verdict :=
  if s ∈ m.columns then .silent else .report

/-- Soundness of a cut name, which is the `Column` role: when the analyzer
knows the model's table or knows it doesn't, a report means the framework
panics. -/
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

/-- Soundness of `Where`: an operator report on an embedded struct is a
panic in `embed.equals`, and a column report is one in `schema.column`. -/
theorem soundWhere (parse : String → Name) (m : Model) (table : Option String) (c : Cond)
    (h : table = none ∨ table = some m.table) :
    analyzeWhere parse m table c = .report → runtimeWhere parse m c = .panic := by
  unfold analyzeWhere runtimeWhere
  cases he : m.embed c.column with
  | some e =>
    simp only
    intro hr
    have : c.operator ≠ "=" := by
      by_cases hc : c.operatorKnown = true ∧ c.operator ≠ "=" ∧ e.spans = true
      · exact hc.2.1
      · simp [hc] at hr
    simp [this]
  | none => exact soundName m table (parse c.column) h

/-- Completeness of `Where`, knowing the table. On an embedded struct it
needs three things the analyzer doesn't see: the operator is a constant,
the value fits (`where_value_unchecked`), and the embed spans a column
(with none, the framework's panic is a runtime error, which `embedOperator`
leaves alone). -/
theorem completeWhere (parse : String → Name) (m : Model) (c : Cond)
    (hk : c.operatorKnown = true) (hv : c.valueFits = true)
    (hs : ∀ e ∈ m.embeds, e.spans = true) :
    runtimeWhere parse m c = .panic → analyzeWhere parse m (some m.table) c = .report := by
  unfold analyzeWhere runtimeWhere
  cases he : m.embed c.column with
  | some e =>
    have hsp := hs e (List.mem_of_find?_eq_some he)
    by_cases ho : c.operator = "=" <;> simp [ho, hk, hv, hsp]
  | none => exact completeName m (parse c.column)

/-- Why `completeWhere` needs `valueFits`: `Where("total", "=", 5)` on an
embed `total` panics in `embed.columns`, and the analyzer is silent. -/
theorem where_value_unchecked :
    let m : Model := ⟨"orders", ["total_amount"], [⟨"total", true⟩]⟩
    let c : Cond := ⟨"total", "=", true, false⟩
    runtimeWhere (fun s => ⟨none, s⟩) m c = .panic ∧
      analyzeWhere (fun s => ⟨none, s⟩) m (some m.table) c = .silent := by
  decide

/-- Soundness of a rule's `Where`. -/
theorem soundRuleWhere (parse : String → Name) (m : Model) (table : Option String) (s : String)
    (isNil valueFits : Bool) (h : table = none ∨ table = some m.table) :
    analyzeRuleWhere parse m table s = .report → runtimeRuleWhere parse m s isNil valueFits = .panic := by
  unfold analyzeRuleWhere runtimeRuleWhere
  cases m.embed s with
  | some _ => simp
  | none => exact soundName m table (parse s) h

/-- Completeness of a rule's `Where`, knowing the table, for a value that
isn't nil and fits. A nil value on an embedded struct's name is a panic
the analyzer misses (`ruleWhere_nil_embed`). -/
theorem completeRuleWhere (parse : String → Name) (m : Model) (s : String) (valueFits : Bool)
    (hv : valueFits = true) :
    runtimeRuleWhere parse m s false valueFits = .panic →
      analyzeRuleWhere parse m (some m.table) s = .report := by
  unfold analyzeRuleWhere runtimeRuleWhere
  cases m.embed s with
  | some _ => simp [hv]
  | none => exact completeName m (parse s)

/-- `UniqueRule[Order]().Where("total", nil)` on an embed `total` panics
in `schema.column`, since `total` isn't a column, and the analyzer is
silent. -/
theorem ruleWhere_nil_embed :
    let m : Model := ⟨"orders", ["total_amount"], [⟨"total", true⟩]⟩
    runtimeRuleWhere (fun s => ⟨none, s⟩) m "total" true true = .panic ∧
      analyzeRuleWhere (fun s => ⟨none, s⟩) m (some m.table) "total" = .silent := by
  decide

/-- Soundness of `WriteColumn` and `CreateColumn`. -/
theorem soundWrite (json : String → String) (m : Model) (s : String) (valueFits : Bool) :
    analyzeWrite json m s = .report → runtimeWrite json m s valueFits = .panic := by
  unfold analyzeWrite runtimeWrite
  cases m.embed s with
  | some _ => simp
  | none => by_cases h : json s ∈ m.columns <;> simp [h]

/-- Completeness of `WriteColumn` and `CreateColumn`, for a value that
fits. `Increment` and `Decrement` write a `db.Expr`, which never fits an
embed, so `Increment(ctx, "total", 1)` on an embed `total` is a panic the
analyzer misses. -/
theorem completeWrite (json : String → String) (m : Model) (s : String) (valueFits : Bool)
    (hv : valueFits = true) :
    runtimeWrite json m s valueFits = .panic → analyzeWrite json m s = .report := by
  unfold analyzeWrite runtimeWrite
  cases m.embed s with
  | some _ => simp [hv]
  | none => by_cases h : json s ∈ m.columns <;> simp [h]

/-- `Field`: the analyzer and the framework agree. -/
theorem agreeField (m : Model) (s : String) :
    analyzeField m s = .report ↔ runtimeField m s = .panic := by
  unfold analyzeField runtimeField
  by_cases h : s ∈ m.columns <;> simp [h]

end LaravelGoLint.Column

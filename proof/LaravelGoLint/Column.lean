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
`embedCondition` takes the operator from the call's operator argument, or
from `Spec.Compares` for the `WhereEq` family, which fixes it. It reports
a constant operator other than `=`, `""` included, unless the embed spans no
columns: the framework's message then indexes past their end and raises a
runtime error instead. On `=` it checks the value with `embedValue`,
which reports a value only when it knows the value's type and reflect's
spelling of both types. A write expands an embedded struct's name the same
way (`schema.expand`, `embed.go:80-95`), so a value of the wrong type
panics there too. `Increment` and `Decrement` (`Spec.Adds`) write a
`db.Expr`, which is never an embed's type, and `embedGiven` reports them.
For a `db.Values` literal, `keys` and `embedValue` check the value, which
this file doesn't model.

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
whether it spans any (`EmbedFirst` is `""` when it spans none), and
whether the analyzer knows how reflect spells its type (`plainTypeString`
in `embedGiven`), without which it reports no value. -/
structure Embed where
  name : String
  spans : Bool
  spelled : Bool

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

/-- The operator of a condition: fixed by a method of the `WhereEq`
family (`Spec.Compares`), or passed as an argument (`Spec.Operator`) that
the analyzer may read as a constant string. -/
inductive Operator where
  | compares (o : String)
  | arg (o : String) (known : Bool)

/-- The operator the framework compares with. -/
def Operator.runtime : Operator → String
  | .compares o => o
  | .arg o _ => o

/-- The operator `embedCondition` reads, if any. -/
def Operator.read : Operator → Option String
  | .compares o => some o
  | .arg o known => if known then some o else none

/-- The operator the analyzer reads is the one the framework compares
with. -/
theorem Operator.read_runtime (op : Operator) (o : String) (h : op.read = some o) :
    op.runtime = o := by
  cases op with
  | compares p => simp_all [Operator.read, Operator.runtime]
  | arg p k => cases k <;> simp_all [Operator.read, Operator.runtime]

/-- A condition of a `Where`: its column, its operator, and its value as
far as an embedded struct cares. -/
structure Cond where
  column : String
  operator : Operator
  /-- Whether `embedValue` knows the value's type: it isn't an interface,
  a type parameter, or optional, and the analyzer knows how reflect spells
  it. A nil value counts as known. -/
  valueKnown : Bool
  /-- Whether the value is of the embed's type or a pointer to one. When
  `valueKnown`, this is what `embedValue` computes with `types.Identical`,
  and the oracle checks that the two agree (E14). -/
  valueFits : Bool

/-- The framework's `Where`: an embedded struct's name, or a column. -/
def runtimeWhere (parse : String → Name) (m : Model) (c : Cond) : Outcome :=
  match m.embed c.column with
  | some _ => if c.operator.runtime = "=" ∧ c.valueFits = true then .ok else .panic
  | none => runtimeName m (parse c.column)

/-- The analyzer's `Where`: `embedCondition` for an embedded struct's
name, or a column. -/
def analyzeWhere (parse : String → Name) (m : Model) (table : Option String) (c : Cond) : Verdict :=
  match m.embed c.column with
  | some e =>
    match c.operator.read with
    | none => .silent
    | some o =>
      if o = "=" then
        (if c.valueKnown = true ∧ c.valueFits = false ∧ e.spelled = true then .report else .silent)
      else if e.spans = true then .report
      else .silent
  | none => analyzeName m.columns table (parse c.column)

/-- The framework's `Where` of a rule, with whether its value is nil. -/
def runtimeRuleWhere (parse : String → Name) (m : Model) (s : String) (isNil valueFits : Bool) :
    Outcome :=
  match m.embed s with
  | some _ => if isNil then runtimeName m (parse s) else if valueFits then .ok else .panic
  | none => runtimeName m (parse s)

/-- The analyzer's `Where` of a rule. `nilKnown` is whether the value is
the constant nil (`Spec.NilValue`): then the framework checks the
embedded struct's name as a column, and so does the analyzer. Any other
value on an embed is left alone. -/
def analyzeRuleWhere (parse : String → Name) (m : Model) (table : Option String) (s : String)
    (nilKnown : Bool) : Verdict :=
  match m.embed s with
  | some _ => if nilKnown then analyzeName m.columns table (parse s) else .silent
  | none => analyzeName m.columns table (parse s)

/-- The framework's check of a written column: `json` is `jsonColumn` for
`WriteColumn` and `id` for `CreateColumn`. With `adds`, as for `Increment`
and `Decrement`, the value is a `db.Expr`, which never fits an embed. -/
def runtimeWrite (json : String → String) (m : Model) (s : String) (adds valueFits : Bool) :
    Outcome :=
  match m.embed s with
  | some _ => if !adds && valueFits then .ok else .panic
  | none => if json s ∈ m.columns then .ok else .panic

/-- The analyzer's check of a written column: `strings.Cut` at `->` for
`WriteColumn`, nothing for `CreateColumn`, and no trimming or table. On an
embedded struct's name it reports only `Spec.Adds`, through `embedGiven`. -/
def analyzeWrite (json : String → String) (m : Model) (s : String) (adds : Bool) : Verdict :=
  match m.embed s with
  | some e => if adds && e.spelled then .report else .silent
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

/-- Soundness of `Where`: an operator or value report on an embedded
struct is a panic in `embed.equals`, and a column report is one in
`schema.column`. -/
theorem soundWhere (parse : String → Name) (m : Model) (table : Option String) (c : Cond)
    (h : table = none ∨ table = some m.table) :
    analyzeWhere parse m table c = .report → runtimeWhere parse m c = .panic := by
  unfold analyzeWhere runtimeWhere
  cases he : m.embed c.column with
  | some e =>
    simp only
    cases hr : c.operator.read with
    | none => simp
    | some o =>
      have ho := Operator.read_runtime c.operator o hr
      simp only [ho]
      by_cases heq : o = "=" <;> simp_all
  | none => exact soundName m table (parse c.column) h

/-- Completeness of `Where`, knowing the table. On an embedded struct it
needs what `embedCondition` must see: a constant operator
(`where_operator_unknown`), a value whose type it
knows (`where_value_unknown`), and an embed that spans a column, for an
operator other than `=` (with none, the framework's panic is a runtime
error, which it leaves alone), and whose type it can spell, for a value. -/
theorem completeWhere (parse : String → Name) (m : Model) (c : Cond)
    (hk : ∃ o, c.operator.read = some o) (hv : c.valueKnown = true)
    (hs : ∀ e ∈ m.embeds, e.spans = true ∧ e.spelled = true) :
    runtimeWhere parse m c = .panic → analyzeWhere parse m (some m.table) c = .report := by
  unfold analyzeWhere runtimeWhere
  cases he : m.embed c.column with
  | some e =>
    have hsp := hs e (List.mem_of_find?_eq_some he)
    obtain ⟨o, hr⟩ := hk
    have ho := Operator.read_runtime c.operator o hr
    simp only [hr, ho]
    by_cases heq : o = "=" <;> cases hf : c.valueFits <;> simp_all
  | none => exact completeName m (parse c.column)

/-- An `orders` model whose embed `total` spans `total_amount`. -/
def orders : Model := ⟨"orders", ["total_amount"], [⟨"total", true, true⟩]⟩

/-- Why `completeWhere` needs `valueKnown`: `Where("total", "=", v)` with
a `v any` that holds an `int` panics in `embed.columns`, and the analyzer
is silent, since an `any` could hold the embed's type. Before `embedValue`
checked a `Where`'s value, the analyzer was silent on
`Where("total", "=", 5)` too (the former `where_value_unchecked`). It now
reports that. -/
theorem where_value_unknown :
    let unknown : Cond := ⟨"total", .arg "=" true, false, false⟩
    let five : Cond := ⟨"total", .arg "=" true, true, false⟩
    runtimeWhere (fun s => ⟨none, s⟩) orders unknown = .panic ∧
      analyzeWhere (fun s => ⟨none, s⟩) orders (some orders.table) unknown = .silent ∧
      runtimeWhere (fun s => ⟨none, s⟩) orders five = .panic ∧
      analyzeWhere (fun s => ⟨none, s⟩) orders (some orders.table) five = .report := by
  decide

/-- Why `completeWhere` needs a constant operator: `Where("total", op, m)`
with a variable `op` that holds `"!="` panics, and the analyzer is silent.
`WhereNe("total", m)` fixes the same operator, and the analyzer reports
it. -/
theorem where_operator_unknown :
    let passed : Cond := ⟨"total", .arg "!=" false, true, true⟩
    let fixed : Cond := ⟨"total", .compares "!=", true, true⟩
    runtimeWhere (fun s => ⟨none, s⟩) orders passed = .panic ∧
      analyzeWhere (fun s => ⟨none, s⟩) orders (some orders.table) passed = .silent ∧
      analyzeWhere (fun s => ⟨none, s⟩) orders (some orders.table) fixed = .report := by
  decide

/-- `Where("total", "", m)` panics, and the analyzer reports it. Before
this model, `embedCondition` read a constant `""` as no operator and
stayed silent; this case found that. -/
theorem where_empty_operator :
    let c : Cond := ⟨"total", .arg "" true, true, true⟩
    runtimeWhere (fun s => ⟨none, s⟩) orders c = .panic ∧
      analyzeWhere (fun s => ⟨none, s⟩) orders (some orders.table) c = .report := by
  decide

/-- Soundness of a rule's `Where`. -/
theorem soundRuleWhere (parse : String → Name) (m : Model) (table : Option String) (s : String)
    (nilKnown isNil valueFits : Bool) (h : table = none ∨ table = some m.table)
    (hn : nilKnown = true → isNil = true) :
    analyzeRuleWhere parse m table s nilKnown = .report →
      runtimeRuleWhere parse m s isNil valueFits = .panic := by
  unfold analyzeRuleWhere runtimeRuleWhere
  cases m.embed s with
  | some _ =>
    cases nilKnown with
    | false => simp
    | true => simp only [hn rfl, if_true]; exact soundName m table (parse s) h
  | none => exact soundName m table (parse s) h

/-- Completeness of a rule's `Where`, knowing the table, for a value that
fits, or is nil and known to be. A nil held in a variable is a panic the
analyzer misses (`ruleWhere_nil_variable`). -/
theorem completeRuleWhere (parse : String → Name) (m : Model) (s : String)
    (nilKnown isNil valueFits : Bool) (hv : valueFits = true) (hn : isNil = true → nilKnown = true) :
    runtimeRuleWhere parse m s isNil valueFits = .panic →
      analyzeRuleWhere parse m (some m.table) s nilKnown = .report := by
  unfold analyzeRuleWhere runtimeRuleWhere
  cases m.embed s with
  | some _ =>
    cases isNil with
    | false => simp [hv]
    | true => simp only [hn rfl, if_true]; exact completeName m (parse s)
  | none => exact completeName m (parse s)

/-- `UniqueRule[Order]().Where("total", nil)` on an embed `total` panics
in `schema.column`, since `total` isn't a column, and is reported. -/
theorem ruleWhere_nil_embed :
    runtimeRuleWhere (fun s => ⟨none, s⟩) orders "total" true true = .panic ∧
      analyzeRuleWhere (fun s => ⟨none, s⟩) orders (some orders.table) "total" true = .report := by
  decide

/-- The same `Where` with a nil pointer held in a variable panics too, and
the analyzer, which can't tell the value is nil, is silent. -/
theorem ruleWhere_nil_variable :
    runtimeRuleWhere (fun s => ⟨none, s⟩) orders "total" true true = .panic ∧
      analyzeRuleWhere (fun s => ⟨none, s⟩) orders (some orders.table) "total" false = .silent := by
  decide

/-- Soundness of `WriteColumn` and `CreateColumn`: a report on an embed,
which only `Increment` and `Decrement` give, is a panic in
`embed.columns`, and a column report is one in `schema.touched` or
`FirstOrCreate`. -/
theorem soundWrite (json : String → String) (m : Model) (s : String) (adds valueFits : Bool) :
    analyzeWrite json m s adds = .report → runtimeWrite json m s adds valueFits = .panic := by
  unfold analyzeWrite runtimeWrite
  cases m.embed s with
  | some _ => cases adds <;> simp
  | none => by_cases h : json s ∈ m.columns <;> simp [h]

/-- Completeness of `WriteColumn` and `CreateColumn`. On an embed it needs
a value that fits unless the call adds, since `keys` checks a `db.Values`
literal's values outside this model, and an embed whose type the analyzer
can spell. -/
theorem completeWrite (json : String → String) (m : Model) (s : String) (adds valueFits : Bool)
    (hv : adds = false → valueFits = true) (hs : ∀ e ∈ m.embeds, e.spelled = true) :
    runtimeWrite json m s adds valueFits = .panic → analyzeWrite json m s adds = .report := by
  unfold analyzeWrite runtimeWrite
  cases he : m.embed s with
  | some e =>
    have hsp := hs e (List.mem_of_find?_eq_some he)
    cases adds <;> simp_all
  | none => by_cases h : json s ∈ m.columns <;> simp [h]

/-- `Increment(ctx, "total", 1)` on an embed `total` panics in
`embed.columns`, and the analyzer reports it. Before `Spec.Adds`, the
analyzer was silent on it. -/
theorem increment_embed :
    runtimeWrite id orders "total" true true = .panic ∧
      analyzeWrite id orders "total" true = .report := by
  decide

/-- `Field`: the analyzer and the framework agree. -/
theorem agreeField (m : Model) (s : String) :
    analyzeField m s = .report ↔ runtimeField m s = .panic := by
  unfold analyzeField runtimeField
  by_cases h : s ∈ m.columns <;> simp [h]

end LaravelGoLint.Column

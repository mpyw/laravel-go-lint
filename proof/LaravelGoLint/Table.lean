import LaravelGoLint.Column

/-!
# A model's table

`Column.soundWhere` assumes the analyzer's idea of the model's table is
unknown or right. This file takes that assumption away: it ports how the
framework picks a model's table and how the analyzer reads it, and proves
the analyzer's table is unknown or the framework's.

The framework (`model/model.go:214-234`, `readSchema`) starts from
`db.TableName` of the reflect name: the model's, or for a type that holds a
join row, the embedded model's (`model.go:222-226`). It then calls
`TableName` when `*T` implements `interface{ TableName() string }`
(`model.go:232-234`).

The analyzer (`internal/schema/read.go`, `Reader.Read` and `Reader.table`)
gives up on a generic instance or a type that holds a type parameter. It
names the model, or for a join row the embedded model, by `nameOf`
(`internal/schema/schema.go`), which writes reflect's name, `Box[int]` for
an instance. For a `TableName` method of the `func() string` signature
(`readStringMethod`) it knows the table only when
`internal/tables/tables.go` read a constant: a body that is one
`return <constant string>`. `check.go` treats the table `""` as unknown.

`db.TableName` is `str.Plural(str.Snake(name))` on both sides
(`db/schema_blueprint.go:1192-1194`, `read.go`'s `table`), the same Go
code, so it is the parameter `plural` here.

Both sides take the name from the same `Named`, its `reflectName`, so the
name agrees by construction. That `nameOf` writes what reflect's `Name`
does is the link this file can't reach: the fixture `Related[BoxRole]` in
`testdata/column/column.go`, which the oracle runs, pins the table
`box_ints`, and `TestTypeStringIsReflects` in
`internal/schema/type_test.go` holds `TypeString`, which `nameOf` cuts the
package off, to what reflect writes.
`joinRow_generic_wrong` shows what goes wrong without it.
-/

namespace LaravelGoLint.Table

open LaravelGoLint.Path (Outcome Verdict)
open LaravelGoLint.Column (Name Cond runtimeWhere analyzeWhere)

/-- A named type as both sides see it. -/
structure Named where
  /-- `go/types`' `Obj().Name()`, which is `Box` for `Box[int]`. -/
  name : String
  /-- Whether the type is an instance such as `Box[int]`, or holds a type
  parameter. -/
  generic : Bool
  /-- `reflect.Type.Name()`, which is `Box[int]` for `Box[int]`, and what
  `nameOf` writes. -/
  reflectName : String

/-- The `TableName` method that `*T`'s method set has, found as
`types.LookupFieldOrMethod(types.NewPointer(t), ...)` finds it. -/
structure Method where
  /-- Whether its signature is `func() string`, so that `*T` implements
  `interface{ TableName() string }`. -/
  funcString : Bool
  /-- The constant `tables.go` read from its body, if any. -/
  constant : Option String
  /-- What it returns when the framework calls it. -/
  value : String
  /-- A body of one `return <constant>` returns that constant. -/
  returns : ∀ c, constant = some c → value = c

/-- A type the framework reads as a model. -/
structure Model where
  self : Named
  /-- The embedded model, when the type holds a join row (`elementOf`). -/
  joinRowOf : Option Named
  method : Option Method

/-- The type both sides name the model after: the embedded model for a
join row, else the type itself. -/
def Model.named (t : Model) : Named := t.joinRowOf.getD t.self

/-- The framework's table, `model.go:222-234`. -/
def runtime (plural : String → String) (t : Model) : String :=
  match t.method with
  | some m => if m.funcString then m.value else plural t.named.reflectName
  | none => plural t.named.reflectName

/-- `Reader.table` for a model named `name`: `""` when the method's result
isn't known. -/
def table (plural : String → String) (name : String) (t : Model) : String :=
  match t.method with
  | none => plural name
  | some m => if m.funcString then m.constant.getD "" else plural name

/-- `Reader.Read`'s table for a model named `name`, as `check.go` reads
`m.Table`: none for a generic type, which `Read` returns nil for, and none
for `""`. -/
def readNamed (plural : String → String) (name : String) (t : Model) : Option String :=
  if t.self.generic then none
  else
    let s := table plural name t
    if s = "" then none else some s

/-- `Reader.Read`'s table, with the name `nameOf` writes. -/
def read (plural : String → String) (t : Model) : Option String :=
  readNamed plural t.named.reflectName t

/-- (T4) A generic type's table isn't known. -/
theorem generic_none (plural : String → String) (t : Model) (h : t.self.generic = true) :
    read plural t = none := by
  simp [read, readNamed, h]

/-- (T1) The analyzer's table is unknown or the framework's. -/
theorem sound (plural : String → String) (t : Model) :
    read plural t = none ∨ read plural t = some (runtime plural t) := by
  unfold read readNamed
  cases t.self.generic
  · simp only [Bool.false_eq_true, ite_false]
    by_cases hs : table plural t.named.reflectName t = ""
    · simp [hs]
    · simp only [hs, ite_false]
      right
      unfold table at hs ⊢
      unfold runtime
      cases hm : t.method with
      | none => rfl
      | some m =>
        simp only [hm] at hs ⊢
        cases hf : m.funcString
        · rfl
        · cases hc : m.constant with
          | none => simp [hf, hc] at hs
          | some c => simp [m.returns c hc]
  · simp

/-- The historical counterexample: before `nameOf` wrote reflect's names,
the analyzer named a join row that embeds `Box[int]` by `Obj().Name()`,
`Box`, and with no `TableName` knew the table of `Box`, not `Box[int]`'s.
`Read`'s generic check doesn't catch it, since the join row type itself has
no type arguments. -/
theorem joinRow_generic_wrong :
    ∃ (plural : String → String) (t : Model),
      ¬(readNamed plural t.named.name t = none ∨
        readNamed plural t.named.name t = some (runtime plural t)) := by
  refine ⟨id, ⟨⟨"BoxPivot", false, "BoxPivot"⟩, some ⟨"Box", true, "Box[int]"⟩, none⟩, ?_⟩
  decide

/-- (T2) `Where` is sound with no assumption on the table: the analyzer
reads it from the type, and the framework uses its own. -/
theorem soundWhere (parse : String → Name) (plural : String → String) (t : Model)
    (m : Column.Model) (hm : m.table = runtime plural t) (c : Cond) :
    analyzeWhere parse m (read plural t) c = .report → runtimeWhere parse m c = .panic := by
  apply Column.soundWhere
  rw [hm]
  exact sound plural t

/-- When the analyzer knows the table: the type isn't generic, and either
the framework takes `db.TableName`'s, or `TableName` returns a constant. -/
theorem known_iff (plural : String → String) (t : Model) :
    read plural t ≠ none ↔
      t.self.generic = false ∧
        ((∀ m, t.method = some m → m.funcString = false) ∧ plural t.named.reflectName ≠ "" ∨
          ∃ m c, t.method = some m ∧ m.funcString = true ∧ m.constant = some c ∧ c ≠ "") := by
  unfold read readNamed table
  cases hg : t.self.generic
  · cases hm : t.method with
    | none => simp
    | some m =>
      cases hf : m.funcString
      · simp [hf]
      · cases hc : m.constant <;> simp [hf, hc]
  · simp

/-- (T3) Completeness: when the analyzer knows the table, it reports every
`Where` the framework panics on, under `Column.completeWhere`'s conditions
on an embedded struct. -/
theorem completeWhere (parse : String → Name) (plural : String → String) (t : Model)
    (hk : read plural t ≠ none)
    (m : Column.Model) (hm : m.table = runtime plural t) (c : Cond)
    (hop : ∃ o, c.operator.read = some o ∧ o ≠ "") (hv : c.valueKnown = true)
    (hs : ∀ e ∈ m.embeds, e.spans = true ∧ e.spelled = true) :
    runtimeWhere parse m c = .panic → analyzeWhere parse m (read plural t) c = .report := by
  rcases sound plural t with h | h
  · exact absurd h hk
  · rw [h, ← hm]
    exact Column.completeWhere parse m c hop hv hs

end LaravelGoLint.Table

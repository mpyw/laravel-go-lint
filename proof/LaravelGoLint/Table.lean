import LaravelGoLint.Column

/-!
# A model's table

`Column.soundWhere` assumes the analyzer's idea of the model's table is
unknown or right. This file takes that assumption away: it ports how the
framework picks a model's table and how the analyzer reads it, and proves
the analyzer's table is unknown or the framework's.

The framework (`model/model.go:215-234`, `readSchema`) starts from
`db.TableName` of the reflect name: the model's, or for a type that holds a
join row, the embedded model's. It then calls `TableName` when `*T`
implements `interface{ TableName() string }`.

The analyzer (`internal/schema/read.go`, `Reader.Read` and `Reader.table`)
gives up on a generic instance or a type that holds a type parameter. It
names the model by `nameOf`, which writes reflect's name, `Box[int]` for
an instance, and leaves the model unknown where it can't. For a `TableName` method of the
`func() string` signature it knows the table only when
`internal/tables/tables.go` read a constant: a body that is one
`return <constant string>`. `check.go` treats the table `""` as unknown.

`db.TableName` is `str.Plural(str.Snake(name))` on both sides
(`db/schema_blueprint.go:1192`, `read.go`'s `table`), the same Go code, so
it is the parameter `plural` here.

One case falls outside the analyzer's generic check: a type that holds a
join row and embeds a generic instance, as in
`struct { Box[int]; Join Pivot `model:"join"` }`. The type itself has no
type arguments, so `Read` goes on and names the table from the embedded
model. `joinRow_generic_wrong` proves that a name dropping the type
arguments gives a wrong table, so `sound` takes `JoinRowNamed`: the name
is reflect's. The Go code meets it since `nameOf` writes reflect's names,
and the fixture `Related[BoxRole]` in `testdata/column/column.go`, which
the oracle runs, pins the table `box_ints`.
-/

namespace LaravelGoLint.Table

open LaravelGoLint.Path (Outcome Verdict)
open LaravelGoLint.Column (Name runtimeWhere analyzeWhere)

/-- A named type as both sides see it. -/
structure Named where
  /-- `go/types`' `Obj().Name()`, which is `Box` for `Box[int]`. -/
  name : String
  /-- Whether the type is an instance such as `Box[int]`, or holds a type
  parameter. -/
  generic : Bool
  /-- `reflect.Type.Name()`, which is `Box[int]` for `Box[int]`. -/
  reflectName : String
  /-- reflect names a type with no type arguments as Go source does. -/
  reflects : generic = false → reflectName = name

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

/-- The framework's table, `model.go:222-234`. -/
def runtime (plural : String → String) (t : Model) : String :=
  let table := match t.joinRowOf with
    | none => plural t.self.reflectName
    | some e => plural e.reflectName
  match t.method with
  | some m => if m.funcString then m.value else table
  | none => table

/-- The name `readModel` gives the model: the embedded model's for a join
row, by `nameOf`. -/
def schemaName (t : Model) : String :=
  match t.joinRowOf with
  | none => t.self.name
  | some e => e.name

/-- `Reader.table`: `""` when the method's result isn't known. -/
def table (plural : String → String) (t : Model) : String :=
  match t.method with
  | none => plural (schemaName t)
  | some m => if m.funcString then m.constant.getD "" else plural (schemaName t)

/-- `Reader.Read`'s table, as `check.go` reads `m.Table`: none for a
generic type, which `Read` returns nil for, and none for `""`. -/
def read (plural : String → String) (t : Model) : Option String :=
  if t.self.generic then none
  else
    let s := table plural t
    if s = "" then none else some s

/-- A type that holds a join row embeds a model with no type arguments. -/
def JoinRowNamed (t : Model) : Prop := ∀ e, t.joinRowOf = some e → e.generic = false

/-- (T4) A generic type's table isn't known. -/
theorem generic_none (plural : String → String) (t : Model) (h : t.self.generic = true) :
    read plural t = none := by
  simp [read, h]

/-- (T1) The analyzer's table is unknown or the framework's. -/
theorem sound (plural : String → String) (t : Model) (hj : JoinRowNamed t) :
    read plural t = none ∨ read plural t = some (runtime plural t) := by
  unfold read
  cases hg : t.self.generic
  · simp only [Bool.false_eq_true, ite_false]
    have hname : plural (schemaName t) = (match t.joinRowOf with
        | none => plural t.self.reflectName
        | some e => plural e.reflectName) := by
      unfold schemaName
      cases he : t.joinRowOf with
      | none => simp [t.self.reflects hg]
      | some e => simp [e.reflects (hj e he)]
    by_cases hs : table plural t = ""
    · simp [hs]
    · simp only [hs, ite_false]
      right
      unfold table at hs ⊢
      unfold runtime
      cases hm : t.method with
      | none => simp [hm] at hs ⊢; exact hname
      | some m =>
        simp only [hm] at hs ⊢
        cases hf : m.funcString
        · simp [hname]
        · cases hc : m.constant with
          | none => simp [hf, hc] at hs
          | some c => simp [m.returns c hc]
  · simp

/-- Without `JoinRowNamed` the analyzer can know a wrong table: a join row
that embeds `Box[int]`, with no `TableName`, named `Box`, gets the table
of `Box`. This is the analyzer before `nameOf` wrote reflect's names. -/
theorem joinRow_generic_wrong :
    ∃ (plural : String → String) (t : Model),
      ¬(read plural t = none ∨ read plural t = some (runtime plural t)) := by
  refine ⟨id, ⟨⟨"BoxPivot", false, "BoxPivot", fun _ => rfl⟩,
    some ⟨"Box", true, "Box[int]", fun h => nomatch h⟩, none⟩, ?_⟩
  decide

/-- (T2) `Where` is sound with no assumption on the table: the analyzer
reads it from the type, and the framework uses its own. -/
theorem soundWhere (parse : String → Name) (plural : String → String) (t : Model)
    (hj : JoinRowNamed t) (m : Column.Model) (hm : m.table = runtime plural t) (s : String) :
    analyzeWhere parse m (read plural t) s = .report → runtimeWhere parse m s = .panic := by
  apply Column.soundWhere
  rw [hm]
  exact sound plural t hj

/-- When the analyzer knows the table: the type isn't generic, and either
the framework takes `db.TableName`'s, or `TableName` returns a constant. -/
theorem known_iff (plural : String → String) (t : Model) :
    read plural t ≠ none ↔
      t.self.generic = false ∧
        ((∀ m, t.method = some m → m.funcString = false) ∧ plural (schemaName t) ≠ "" ∨
          ∃ m c, t.method = some m ∧ m.funcString = true ∧ m.constant = some c ∧ c ≠ "") := by
  unfold read table
  cases hg : t.self.generic
  · cases hm : t.method with
    | none => simp
    | some m =>
      cases hf : m.funcString
      · simp [hf]
      · cases hc : m.constant <;> simp [hf, hc]
  · simp

/-- (T3) Completeness: when the analyzer knows the table, it reports every
`Where` the framework panics on. -/
theorem completeWhere (parse : String → Name) (plural : String → String) (t : Model)
    (hj : JoinRowNamed t) (hk : read plural t ≠ none)
    (m : Column.Model) (hm : m.table = runtime plural t) (s : String) :
    runtimeWhere parse m s = .panic → analyzeWhere parse m (read plural t) s = .report := by
  rcases sound plural t hj with h | h
  · exact absurd h hk
  · rw [h, ← hm]
    exact Column.completeWhere parse m s

end LaravelGoLint.Table

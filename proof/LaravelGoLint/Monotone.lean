import LaravelGoLint.Path
import LaravelGoLint.Column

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

end LaravelGoLint.Monotone

import LaravelGoLint.Core.Outcome
import LaravelGoLint.Model.Path
import LaravelGoLint.Model.Tag

/-!
# Factory methods that pass a relationship name

`go.laravel.com/factory`'s `Factory[M]` has methods that call model
functions on a `new(M)` with their `relation` argument
(`factory/factory.go` of v0.3.0):

| Method | Calls |
| --- | --- |
| `For` | `model.Associated` (`:149`) |
| `Has`, `HasOne` | `model.Relate` (`:178`, `:190` calls `Has`) |
| `HasWith` | `model.Relate`, then `model.AttachWith` (`:203-204`) |
| `Attach`, `AttachWith` | `model.Attach`, `model.AttachWith`, when `Create` runs (`:255`, `:264`) |

So each method panics with the model function's words. `runtime` ports
the framework's side: the factory method, and each model function up to
the checks the analyzer makes. Where a model function goes on past
them, `tail` is what it does, and every theorem holds for any `tail`.
`Relate` is ported whole, since `HasWith` goes on past it: it returns
before it reads keys for a join table, and otherwise its `relater`
(`model/write.go:205-216`) reads the keys, which `Rel.keys` says it can.

`analyze` ports the analyzer's side: `calls.Of` gives the model calls of
a factory method in order, and `check.Run` checks each with
`checker.run`, going on to the next only when `run` knows the framework
returns from the last (`internal/model/check/check.go`). `checkVia` is
`run` on one of them, restricted to what a factory call reaches: one
relationship name, and no other argument.

Both sides read one `World`. The analyzer reads a model only where
`seen` says the schema reader gives one. That the reader gives the
framework's schema when it gives one is the schema oracle's
(`TestReaderAgreesWithTheFramework`), not this file's. That `relates`
in Go decides `Rel.keys` is the differential test's
(`TestFactoryAgreesWithLean`), which generates the keys it declares.

What this file proves:

- `sound`: a report is the framework's first panic, in its words.
- `complete`: when the analyzer reads every model, and the framework
  does nothing past the modeled checks, every panic is reported.
- `returns_sound`: when the analyzer goes on past a call, the framework
  returns from it, which `sound` rests on for `HasWith`.
- The order of the calls (`hasWith_extends_has`,
  `hasWith_attach_after`), the kind and model cases of each method
  (`for_iff`, `attach_iff`, `has_iff`), agreement with the model area's
  path walk on both sides (`find_toPath`, `noRelation_iff_path`,
  `noRelation_runtime_iff_path`), knowing more
  (`analyze_mono`), and adding a relationship of another name
  (`checkVia_insert`, with `shadow_changes` for one of the same name).
- The two guards, each with a world where dropping it gives a false
  report: the keys of `Relate` (`keys_guard_needed`) and a join row at
  `Create` (`create_guard_needed`).

The kinds are `Tag.Kind`, with its `isThrough` and `joined`, and the
lookup is `Path.find`'s, which `find_toPath` proves. `Core/Check`'s lists
of checks, each presupposing some earlier ones, aren't used: here each
check presupposes every one before it, and the framework makes them in
one order, so its `genuine` and `first_some_run_iff` say no more than
`sound` does.
-/

namespace LaravelGoLint.Factory

open LaravelGoLint.Tag (Kind)

instance : Inhabited Kind := ⟨.belongsTo⟩

/-- belongs_to or morph_to: a relationship through the model's own
columns. -/
def _root_.LaravelGoLint.Tag.Kind.parent : Kind → Bool
  | .belongsTo | .morphTo => true
  | _ => false

/-- How the framework reads a type as a model (`model/model.go:214`). -/
inductive Schema where
  /-- It reads, and doesn't hold a join row. -/
  | model
  /-- It reads, and holds a join row of the model `embedded`, whose
  relationships it has. -/
  | joinRow (embedded : Nat)
  /-- It panics, in the words of the reader's `Problem`. -/
  | problem (text : String)
  /-- It panics in words the reader doesn't give, such as on a tag
  `modeltag` reports where it's declared. -/
  | unread
  deriving DecidableEq, Repr, Inhabited

/-- The reader's `Usable`. -/
def Schema.usable : Schema → Bool
  | .model | .joinRow _ => true
  | _ => false

def Schema.isJoinRow : Schema → Bool
  | .joinRow _ => true
  | _ => false

/-- A relationship of a model. -/
structure Rel where
  name : String
  kind : Kind
  /-- The type it reads. A morph_to relationship's isn't read. -/
  target : Nat
  /-- A through relationship's two relationships. -/
  hops : List String := []
  /-- Whether `relater` reads its keys without a panic: for has_one and
  has_many, the local key on the model and the foreign key on the
  target, and for morph_one and morph_many, the inverse, then those. -/
  keys : Bool := true
  deriving Repr, Inhabited

/-- A through relationship's first relationship, `r.through[0]`. -/
def Rel.hop0 (r : Rel) : String := r.hops.headD ""

/-- A through relationship's second relationship, `r.through[1]`. -/
def Rel.hop1 (r : Rel) : String := r.hops.getD 1 ""

/-- A type, as the framework's messages name it. -/
structure Model where
  /-- reflect's name of the model, the embedded model's for a join row. -/
  name : String
  /-- `TypeString` of the type, as in `models.Post`. -/
  type : String
  schema : Schema
  /-- Its relationships, in field order: the embedded model's for a join
  row. -/
  rels : List Rel
  deriving Repr, Inhabited

structure World where
  model : Nat → Model
  /-- Whether the schema reader gives a model for the type: not for a
  type parameter or an instance. -/
  seen : Nat → Bool

/-- `schema.relation` (`model/relation.go:311-324`): the last
relationship by the name, as `Model.Relation` finds it in Go. -/
def find (rels : List Rel) (n : String) : Option Rel :=
  rels.reverse.find? (fun r => r.name == n)

/-- The model a type reads: the embedded one for a join row, as
`schema.model` and `Reader.ModelOf` give it. -/
def modelOf (w : World) (t : Nat) : Nat :=
  match (w.model t).schema with
  | .joinRow k => k
  | _ => t

/-- A model function that a factory method calls. -/
inductive Via where
  | associated
  | relate
  | attach
  | attachWith
  deriving DecidableEq, Repr

/-- The model functions that read T's schema with `writeSchema`
(`model/write.go:239-246`), which panics on a join row. Attach and
AttachWith read it with `schemaOf`. -/
def Via.writes : Via → Bool
  | .associated | .relate => true
  | _ => false

/-- An operation that a message names. -/
inductive Op where
  | via (v : Via)
  | create
  deriving DecidableEq, Repr

/-- A panic in words the analyzer can give. -/
inductive Msg where
  /-- The type's Problem. -/
  | problem (t : Nat)
  /-- `writeSchema`'s join-row panic. -/
  | takesModel (op : Op) (m : Nat)
  /-- `schema.relation`'s. -/
  | noRelation (m : Nat) (n : String)
  /-- `parentOf`'s (`model/associate.go:106-110`). -/
  | notParent (m : Nat) (n : String) (k : Kind)
  /-- Relate's on belongs_to or morph_to (`model/associate.go:84-85`). -/
  | relateParent (m : Nat) (n : String)
  /-- `readOnly`'s (`model/through.go:59-65`). -/
  | through (m : Nat) (n : String) (intermediate : Nat) (hop : String)
  /-- Relate's on another model (`model/associate.go:88-91`). -/
  | wrongModel (m : Nat) (n : String) (want got : Nat)
  /-- `joinOf`'s (`model/attach.go:443-449`). -/
  | notJoined (v : Via) (m : Nat) (n : String) (k : Kind)
  deriving DecidableEq, Repr

/-- What the framework does. -/
inductive Result where
  | ok
  | panic (msg : Msg)
  /-- A panic in words the analyzer doesn't give. -/
  | other
  deriving DecidableEq, Repr

/-! ## The framework -/

/-- `schemaFor(t)` (`model/model.go:205-212`), then `rest`. -/
def read (w : World) (t : Nat) (rest : Result) : Result :=
  match (w.model t).schema with
  | .problem _ => .panic (.problem t)
  | .unread => .other
  | .model | .joinRow _ => rest

/-- The model function `v` on a `new(M)` once `schema.relation` finds
`rel`, with `m` its model, `n` the name, and `r` the children's model.
`tail` is what Associated, Attach, and AttachWith do past their checks of
the kind. -/
def runtimeFound (w : World) (tail : Result) (v : Via) (m : Nat) (n : String) (r : Nat) (rel : Rel) :
    Result :=
  match v with
  | .associated => if rel.kind.parent then tail else .panic (.notParent m n rel.kind)
  | .attach => if rel.kind.joined then tail else .panic (.notJoined .attach m n rel.kind)
  | .attachWith => if rel.kind.joined then tail else .panic (.notJoined .attachWith m n rel.kind)
  | .relate =>
    if rel.kind.parent then .panic (.relateParent m n)
    else if rel.kind.isThrough then
      match find (w.model m).rels rel.hop0 with
      | none => .panic (.noRelation m rel.hop0)
      | some hop => read w hop.target (.panic (.through m n hop.target rel.hop1))
    else read w rel.target <|
      if r ≠ modelOf w rel.target then .panic (.wrongModel m n (modelOf w rel.target) r)
      else if rel.kind.joined || rel.keys then .ok else .other

/-- The model function `v` on a `new(M)`: it reads M's schema, then finds
the relationship. -/
def runtimeVia (w : World) (tail : Result) (v : Via) (m : Nat) (n : String) (r : Nat) : Result :=
  match (w.model m).schema with
  | .problem _ => .panic (.problem m)
  | .unread => .other
  | s =>
    if v.writes && s.isJoinRow then .panic (.takesModel (.via v) m) else
    match find (w.model m).rels n with
    | none => .panic (.noRelation m n)
    | some rel => runtimeFound w tail v m n r rel

/-- A factory method. -/
inductive Method where
  | for_
  | has
  | hasOne
  | hasWith
  | attach
  | attachWith
  deriving DecidableEq, Repr

/-- The model functions each method calls, in order: `calls.go`'s
`factory` table. -/
def Method.vias : Method → List Via
  | .for_ => [.associated]
  | .has | .hasOne => [.relate]
  | .hasWith => [.relate, .attachWith]
  | .attach => [.attach]
  | .attachWith => [.attachWith]

/-- The methods that make their calls when `Create` runs, after
`model.Create[M]` (`factory/factory.go:356`, `:422-429`). -/
def Method.atCreate : Method → Bool
  | .attach | .attachWith => true
  | _ => false

/-- `model.Create`'s `writeSchema` (`model/write.go:48-49`), then `rest`. -/
def create (w : World) (m : Nat) (rest : Result) : Result :=
  match (w.model m).schema with
  | .problem _ => .panic (.problem m)
  | .unread => .other
  | .joinRow _ => .panic (.takesModel .create m)
  | .model => rest

/-- The calls in order, each reached when the last returns. -/
def runtimeVias (w : World) (tail : Via → Result) (m : Nat) (n : String) (r : Nat) : List Via → Result
  | [] => .ok
  | v :: vs =>
    match runtimeVia w (tail v) v m n r with
    | .ok => runtimeVias w tail m n r vs
    | res => res

/-- What the framework does with the factory method `f` of model `m`,
name `n`, and children's model `r`. For Attach and AttachWith it is what
`Create` does once it gets to them. -/
def runtime (w : World) (tail : Via → Result) (f : Method) (m : Nat) (n : String) (r : Nat) : Result :=
  if f.atCreate then create w m (runtimeVias w tail m n r f.vias) else runtimeVias w tail m n r f.vias

/-! ## The analyzer -/

/-- `relation()` found the type's model and it is `Usable`. -/
def known (w : World) (t : Nat) : Bool := w.seen t && (w.model t).schema.usable

/-- `checks` once `relation()` finds `rel`: `kind`, then for Relate
`related` (`check.go`). The second part is whether the framework is
known to return: only Relate's can be, once `relates` decides its keys. -/
def checkFound (w : World) (v : Via) (m : Nat) (n : String) (r : Nat) (rKnown : Bool) (rel : Rel) :
    Option Msg × Bool :=
  match v with
  | .associated => (if rel.kind.parent then none else some (.notParent m n rel.kind), false)
  | .attach => (if rel.kind.joined then none else some (.notJoined .attach m n rel.kind), false)
  | .attachWith => (if rel.kind.joined then none else some (.notJoined .attachWith m n rel.kind), false)
  | .relate =>
    if rel.kind.parent then (some (.relateParent m n), false)
    else if rel.kind.isThrough then
      match find (w.model m).rels rel.hop0 with
      | none => (none, false)
      | some hop =>
        if known w hop.target then (some (.through m n hop.target rel.hop1), false)
        else (none, false)
    else if !known w rel.target || !rKnown then (none, false)
    else if r ≠ modelOf w rel.target then (some (.wrongModel m n (modelOf w rel.target) r), false)
    else (none, rel.kind.joined || rel.keys)

/-- `checker.run` on one model call of a factory method: its report, and
whether it knows the framework returns. `atCreate` is `Call.AtCreate`.
`rKnown` is `calls.Usable(R)`. -/
def checkVia (w : World) (atCreate : Bool) (v : Via) (m : Nat) (n : String) (r : Nat) (rKnown : Bool) :
    Option Msg × Bool :=
  if w.seen m then
    match (w.model m).schema with
    | .problem _ => (some (.problem m), false)
    | .unread => (none, false)
    | s =>
      if v.writes && s.isJoinRow then (some (.takesModel (.via v) m), false)
      else if atCreate && s.isJoinRow then (none, false)
      else
        match find (w.model m).rels n with
        | none => (some (.noRelation m n), false)
        | some rel => checkFound w v m n r rKnown rel
  else (none, false)

/-- `check.Run`'s loop over the calls of one factory method. -/
def analyzeVias (w : World) (atCreate : Bool) (m : Nat) (n : String) (r : Nat) (rKnown : Bool) :
    List Via → Option Msg
  | [] => none
  | v :: vs =>
    match checkVia w atCreate v m n r rKnown with
    | (some msg, _) => some msg
    | (none, true) => analyzeVias w atCreate m n r rKnown vs
    | (none, false) => none

/-- What the analyzer reports on the factory method `f`. -/
def analyze (w : World) (f : Method) (m : Nat) (n : String) (r : Nat) (rKnown : Bool) : Option Msg :=
  analyzeVias w f.atCreate m n r rKnown f.vias

/-! ## Soundness -/

/-- `read` passes a model the analyzer knows. -/
theorem read_known (w : World) (t : Nat) (rest : Result) (h : known w t = true) :
    read w t rest = rest := by
  simp only [known, Bool.and_eq_true] at h
  unfold read
  cases hs : (w.model t).schema <;> simp_all [Schema.usable]

/-- `checkFound`'s report is what the framework panics with once it
finds `rel`. -/
theorem checkFound_sound (w : World) (tail : Result) (v : Via) (m : Nat) (n : String) (r : Nat)
    (rKnown : Bool) (rel : Rel) (msg : Msg) (b : Bool)
    (h : checkFound w v m n r rKnown rel = (some msg, b)) :
    runtimeFound w tail v m n r rel = .panic msg := by
  cases v <;> simp only [checkFound, runtimeFound] at h ⊢
  · split at h <;> simp_all
  · by_cases hp : rel.kind.parent
    · simp_all
    · simp only [hp, Bool.false_eq_true, ite_false] at h ⊢
      by_cases ht : rel.kind.isThrough
      · simp only [ht, ite_true] at h ⊢
        cases hh : find (w.model m).rels rel.hop0 with
        | none => simp [hh] at h
        | some hop =>
          simp only [hh] at h ⊢
          by_cases hk : known w hop.target
          · simp only [hk, ite_true, Prod.mk.injEq, Option.some.injEq] at h
            rw [read_known w _ _ hk, h.1]
          · simp [hk] at h
      · simp only [ht, Bool.false_eq_true, ite_false] at h ⊢
        by_cases hk : (!known w rel.target || !rKnown) = true
        · simp [hk] at h
        · simp only [hk, Bool.false_eq_true, ite_false] at h
          simp only [Bool.or_eq_true, Bool.not_eq_true', not_or, Bool.not_eq_false] at hk
          rw [read_known w _ _ hk.1]
          by_cases hr : r ≠ modelOf w rel.target
          · simp only [hr, ite_true, ne_eq, not_false_eq_true, Prod.mk.injEq, Option.some.injEq] at h ⊢
            rw [h.1]
          · simp [hr] at h
  · split at h <;> simp_all
  · split at h <;> simp_all

/-- The lookup, then `checkFound`: a report is the framework's panic. -/
theorem lookup_sound (w : World) (tail : Result) (v : Via) (m : Nat) (n : String) (r : Nat)
    (rKnown : Bool) (msg : Msg) (b : Bool)
    (h : (match find (w.model m).rels n with
      | none => (some (.noRelation m n), false)
      | some rel => checkFound w v m n r rKnown rel) = (some msg, b)) :
    (match find (w.model m).rels n with
      | none => Result.panic (.noRelation m n)
      | some rel => runtimeFound w tail v m n r rel) = .panic msg := by
  cases hf : find (w.model m).rels n with
  | none =>
    simp only [hf, Prod.mk.injEq, Option.some.injEq] at h
    simp [← h.1]
  | some rel =>
    simp only [hf] at h ⊢
    exact checkFound_sound w tail v m n r rKnown rel msg b h

/-- One model call: a report of `checkVia` is the framework's panic, in
the same words, whatever the model function does past its checks. -/
theorem via_sound (w : World) (tail : Result) (v : Via) (m : Nat) (n : String) (r : Nat)
    (rKnown : Bool) (msg : Msg) (b : Bool) (h : checkVia w false v m n r rKnown = (some msg, b)) :
    runtimeVia w tail v m n r = .panic msg := by
  unfold checkVia at h
  by_cases hseen : w.seen m
  · simp only [hseen, ite_true] at h
    unfold runtimeVia
    cases hs : (w.model m).schema with
    | problem t =>
      simp only [hs, Prod.mk.injEq, Option.some.injEq] at h
      simp [← h.1]
    | unread => simp [hs] at h
    | model | joinRow k =>
      cases hw : v.writes <;>
        simp only [hs, hw, Schema.isJoinRow, Bool.and_false, Bool.and_true,
          Bool.false_eq_true, ite_false, ite_true] at h ⊢ <;>
        first
        | (simp only [Prod.mk.injEq, Option.some.injEq] at h; rw [h.1])
        | exact lookup_sound w tail v m n r rKnown msg b h
  · simp [hseen] at h

/-- A model call that `Create` reaches, as Attach's and AttachWith's: a
report is the framework's panic, which `Create`'s own read of M comes
before. Neither of their model functions reads M with `writeSchema`. -/
theorem create_sound (w : World) (tail : Result) (v : Via) (m : Nat) (n : String) (r : Nat)
    (rKnown : Bool) (msg : Msg) (b : Bool) (hv : v.writes = false)
    (h : checkVia w true v m n r rKnown = (some msg, b)) :
    create w m (runtimeVia w tail v m n r) = .panic msg := by
  unfold checkVia at h
  by_cases hseen : w.seen m
  · simp only [hseen, ite_true] at h
    unfold create
    cases hs : (w.model m).schema with
    | problem t =>
      simp only [hs, Prod.mk.injEq, Option.some.injEq] at h
      simp [← h.1]
    | unread => simp [hs] at h
    | joinRow k => simp [hs, hv, Schema.isJoinRow] at h
    | model =>
      simp only [hs, hv, Schema.isJoinRow, Bool.and_false, Bool.false_eq_true, ite_false] at h
      unfold runtimeVia
      simp only [hs, hv, Schema.isJoinRow, Bool.and_false, Bool.false_eq_true, ite_false]
      exact lookup_sound w tail v m n r rKnown msg b h
  · simp [hseen] at h

/-- `checkFound` goes on only for Relate, when the framework returns. -/
theorem checkFound_returns (w : World) (tail : Result) (v : Via) (m : Nat) (n : String) (r : Nat)
    (rKnown : Bool) (rel : Rel) (h : checkFound w v m n r rKnown rel = (none, true)) :
    runtimeFound w tail v m n r rel = .ok ∧ v = .relate := by
  cases v <;> simp only [checkFound, runtimeFound] at h ⊢
  · simp at h
  · by_cases hp : rel.kind.parent
    · simp [hp] at h
    · simp only [hp, Bool.false_eq_true, ite_false] at h ⊢
      by_cases ht : rel.kind.isThrough
      · simp only [ht, ite_true] at h
        cases hh : find (w.model m).rels rel.hop0 with
        | none => simp [hh] at h
        | some hop => simp only [hh] at h; split at h <;> simp at h
      · simp only [ht, Bool.false_eq_true, ite_false] at h ⊢
        by_cases hk : (!known w rel.target || !rKnown) = true
        · simp [hk] at h
        · simp only [hk, Bool.false_eq_true, ite_false] at h
          simp only [Bool.or_eq_true, Bool.not_eq_true', not_or, Bool.not_eq_false] at hk
          rw [read_known w _ _ hk.1]
          by_cases hr : r ≠ modelOf w rel.target
          · simp [hr] at h
          · simp only [hr, ite_false, Prod.mk.injEq, true_and] at h
            simp [hr, h]
  · simp at h
  · simp at h

/-- When the analyzer goes on past a model call, the framework returns
from it, so the next call is reached. Only Relate's can, after its
keys. -/
theorem returns_sound (w : World) (tail : Result) (atCreate : Bool) (v : Via) (m : Nat) (n : String)
    (r : Nat) (rKnown : Bool) (h : checkVia w atCreate v m n r rKnown = (none, true)) :
    runtimeVia w tail v m n r = .ok ∧ v = .relate := by
  unfold checkVia at h
  by_cases hseen : w.seen m
  · simp only [hseen, ite_true] at h
    unfold runtimeVia
    cases hs : (w.model m).schema with
    | problem t => simp [hs] at h
    | unread => simp [hs] at h
    | model | joinRow k =>
      cases hw : v.writes <;> cases atCreate <;>
        simp only [hs, hw, Schema.isJoinRow, Bool.and_false, Bool.and_true, Bool.false_eq_true,
          ite_false, ite_true] at h ⊢ <;>
        first
        | (simp at h; done)
        | (cases hf : find (w.model m).rels n with
          | none => simp [hf] at h
          | some rel =>
            simp only [hf] at h ⊢
            exact checkFound_returns w tail v m n r rKnown rel h)
  · simp [hseen] at h

/-- The calls of a method that makes them at the call. -/
theorem vias_sound (w : World) (tail : Via → Result) (m : Nat) (n : String) (r : Nat) (rKnown : Bool)
    (msg : Msg) : ∀ vs : List Via,
      analyzeVias w false m n r rKnown vs = some msg → runtimeVias w tail m n r vs = .panic msg := by
  intro vs
  induction vs with
  | nil => simp [analyzeVias]
  | cons v vs ih =>
    intro h
    simp only [analyzeVias] at h
    simp only [runtimeVias]
    cases hc : checkVia w false v m n r rKnown with
    | mk report goes =>
      cases report with
      | some msg' =>
        simp only [hc, Option.some.injEq] at h
        rw [via_sound w (tail v) v m n r rKnown msg' goes hc, h]
      | none =>
        cases goes with
        | false => simp [hc] at h
        | true =>
          simp only [hc] at h
          rw [(returns_sound w (tail v) false v m n r rKnown hc).1]
          exact ih h

/-- One call is that call. -/
theorem runtimeVias_single (w : World) (tail : Via → Result) (m : Nat) (n : String) (r : Nat) (v : Via) :
    runtimeVias w tail m n r [v] = runtimeVia w (tail v) v m n r := by
  simp only [runtimeVias]
  split <;> simp_all

/-- The one call of a method that makes it at `Create`. -/
theorem single_create_sound (w : World) (tail : Via → Result) (v : Via) (m : Nat) (n : String)
    (r : Nat) (rKnown : Bool) (msg : Msg) (hv : v.writes = false)
    (h : analyzeVias w true m n r rKnown [v] = some msg) :
    create w m (runtimeVias w tail m n r [v]) = .panic msg := by
  rw [runtimeVias_single]
  simp only [analyzeVias] at h
  cases hc : checkVia w true v m n r rKnown with
  | mk report goes =>
    cases report with
    | some msg' =>
      simp only [hc, Option.some.injEq] at h
      rw [← h]
      exact create_sound w (tail v) v m n r rKnown msg' goes hv hc
    | none => cases goes <;> simp [hc] at h

/-- Soundness: a report on a factory method is the framework's first
panic on it, in the same words, whatever the model functions do past
their checks. -/
theorem sound (w : World) (tail : Via → Result) (f : Method) (m : Nat) (n : String) (r : Nat)
    (rKnown : Bool) (msg : Msg) (h : analyze w f m n r rKnown = some msg) :
    runtime w tail f m n r = .panic msg := by
  cases f
  case attach =>
    exact single_create_sound w tail .attach m n r rKnown msg rfl h
  case attachWith =>
    exact single_create_sound w tail .attachWith m n r rKnown msg rfl h
  all_goals
    simp only [analyze, runtime, Method.atCreate, Bool.false_eq_true, ite_false] at h ⊢
    exact vias_sound w tail m n r rKnown msg _ h

/-! ## Completeness -/

/-- `read` of a type the framework reads. -/
theorem read_of_usable (w : World) (t : Nat) (rest : Result) (hu : (w.model t).schema.usable = true) :
    read w t rest = rest := by
  unfold read
  cases hs : (w.model t).schema <;> simp_all [Schema.usable]

/-- `checkFound` reports every panic of the framework past the lookup,
when every type reads, the analyzer reads R, and a through
relationship's first relationship is there. -/
theorem checkFound_complete (w : World) (v : Via) (m : Nat) (n : String) (r : Nat) (rel : Rel)
    (msg : Msg) (hseen : ∀ t, w.seen t = true) (hu : ∀ t, (w.model t).schema.usable = true)
    (hhop : rel.kind.isThrough = true → (find (w.model m).rels rel.hop0).isSome = true)
    (h : runtimeFound w .ok v m n r rel = .panic msg) :
    (checkFound w v m n r true rel).1 = some msg := by
  have hk : ∀ t, known w t = true := fun t => by simp [known, hseen t, hu t]
  cases v <;> simp only [runtimeFound, checkFound] at h ⊢
  · split at h <;> simp_all
  · by_cases hp : rel.kind.parent
    · simp_all
    · simp only [hp, Bool.false_eq_true, ite_false] at h ⊢
      by_cases ht : rel.kind.isThrough
      · simp only [ht, ite_true] at h ⊢
        cases hh : find (w.model m).rels rel.hop0 with
        | none => simp [hh, ht] at hhop
        | some hop =>
          simp only [hh, hk hop.target, ite_true] at h ⊢
          rw [read_of_usable w _ _ (hu _)] at h
          simp only [Result.panic.injEq] at h
          simp [h]
      · simp only [ht, Bool.false_eq_true, ite_false, hk rel.target, Bool.not_true, Bool.or_false] at h ⊢
        rw [read_of_usable w _ _ (hu _)] at h
        by_cases hr : r ≠ modelOf w rel.target
        · simp only [hr, ite_true, ne_eq, not_false_eq_true, Result.panic.injEq] at h ⊢
          simp [h]
        · simp only [hr, ite_false] at h ⊢
          split at h <;> simp at h
  · split at h <;> simp_all
  · split at h <;> simp_all

/-- The lookup, then `checkFound`, reports every panic. -/
theorem lookup_complete (w : World) (v : Via) (m : Nat) (n : String) (r : Nat) (msg : Msg)
    (hseen : ∀ t, w.seen t = true) (hu : ∀ t, (w.model t).schema.usable = true)
    (hhop : ∀ rel, find (w.model m).rels n = some rel → rel.kind.isThrough = true →
      (find (w.model m).rels rel.hop0).isSome = true)
    (h : (match find (w.model m).rels n with
      | none => Result.panic (.noRelation m n)
      | some rel => runtimeFound w .ok v m n r rel) = .panic msg) :
    (match find (w.model m).rels n with
      | none => (some (Msg.noRelation m n), false)
      | some rel => checkFound w v m n r true rel).1 = some msg := by
  cases hf : find (w.model m).rels n with
  | none => simp only [hf, Result.panic.injEq] at h; simp [h]
  | some rel =>
    simp only [hf] at h ⊢
    exact checkFound_complete w v m n r rel msg hseen hu (hhop rel hf) h

/-- One model call: `checkVia` reports every panic of the framework when
every type it reads but M reads. -/
theorem via_complete (w : World) (v : Via) (m : Nat) (n : String) (r : Nat) (msg : Msg)
    (hseen : ∀ t, w.seen t = true) (hu : ∀ t, (w.model t).schema.usable = true ∨ t = m)
    (hhop : ∀ rel, find (w.model m).rels n = some rel → rel.kind.isThrough = true →
      (find (w.model m).rels rel.hop0).isSome = true)
    (h : runtimeVia w .ok v m n r = .panic msg) :
    (checkVia w false v m n r true).1 = some msg := by
  unfold checkVia
  unfold runtimeVia at h
  simp only [hseen m, ite_true]
  cases hs : (w.model m).schema with
  | problem t => simp only [hs, Result.panic.injEq] at h; simp [h]
  | unread => simp [hs] at h
  | model | joinRow k =>
    have hall : ∀ t, (w.model t).schema.usable = true := fun t =>
      (hu t).elim id (fun e => by rw [e, hs]; rfl)
    cases hw : v.writes <;>
      simp only [hs, hw, Schema.isJoinRow, Bool.and_false, Bool.and_true, Bool.false_eq_true,
        ite_false, ite_true] at h ⊢ <;>
      first
      | (simp only [Result.panic.injEq] at h; simp [h])
      | exact lookup_complete w v m n r msg hseen hall hhop h

/-- Relate: when the framework returns, the analyzer knows it does, under
`via_complete`'s conditions. -/
theorem returns_complete (w : World) (m : Nat) (n : String) (r : Nat)
    (hseen : ∀ t, w.seen t = true) (hu : ∀ t, (w.model t).schema.usable = true ∨ t = m)
    (h : runtimeVia w .ok .relate m n r = .ok) :
    checkVia w false .relate m n r true = (none, true) := by
  unfold checkVia
  unfold runtimeVia at h
  simp only [hseen m, ite_true]
  cases hs : (w.model m).schema with
  | problem t => simp [hs] at h
  | unread => simp [hs] at h
  | joinRow k => simp [hs, Via.writes, Schema.isJoinRow] at h
  | model =>
    have hall : ∀ t, (w.model t).schema.usable = true := fun t =>
      (hu t).elim id (fun e => by rw [e, hs]; rfl)
    have hk : ∀ t, known w t = true := fun t => by simp [known, hseen t, hall t]
    simp only [hs, Via.writes, Schema.isJoinRow, Bool.and_false, Bool.false_eq_true, ite_false] at h ⊢
    cases hf : find (w.model m).rels n with
    | none => simp [hf] at h
    | some rel =>
      simp only [hf, runtimeFound, checkFound] at h ⊢
      by_cases hp : rel.kind.parent
      · simp [hp] at h
      · simp only [hp, Bool.false_eq_true, ite_false] at h ⊢
        by_cases ht : rel.kind.isThrough
        · simp only [ht, ite_true] at h
          cases hh : find (w.model m).rels rel.hop0 with
          | none => simp [hh] at h
          | some hop =>
            simp only [hh] at h
            rw [read_of_usable w _ _ (hall _)] at h
            simp at h
        · simp only [ht, Bool.false_eq_true, ite_false, hk rel.target, Bool.not_true,
            Bool.or_false] at h ⊢
          rw [read_of_usable w _ _ (hall _)] at h
          by_cases hr : r ≠ modelOf w rel.target
          · simp [hr] at h
          · simp only [hr, ite_false] at h ⊢
            split at h
            · rename_i hjk; simp [hjk]
            · simp at h

/-- At `Create`, a model that isn't a join row is checked as at the
call. -/
theorem checkVia_create (w : World) (v : Via) (m : Nat) (n : String) (r : Nat) (rKnown : Bool)
    (hj : (w.model m).schema.isJoinRow = false) :
    checkVia w true v m n r rKnown = checkVia w false v m n r rKnown := by
  unfold checkVia
  cases hs : (w.model m).schema <;> simp_all [Schema.isJoinRow]

/-- Completeness: when the analyzer reads every type and R, every type
but M reads, a through relationship's first relationship is there, the
model is no join row where `Create` comes first, and the model functions
do nothing past the checks the analyzer makes, the analyzer reports
every panic of a factory method. Each condition is one where it stays
silent by design: an unread type, a through relationship whose tag
modeltag reports, the join row that `create_guard_needed` shows, and the
key reads of Associated and of `relater` that it doesn't mirror. -/
theorem complete (w : World) (f : Method) (m : Nat) (n : String) (r : Nat) (msg : Msg)
    (hseen : ∀ t, w.seen t = true) (hu : ∀ t, (w.model t).schema.usable = true ∨ t = m)
    (hhop : ∀ rel, find (w.model m).rels n = some rel → rel.kind.isThrough = true →
      (find (w.model m).rels rel.hop0).isSome = true)
    (hcreate : f.atCreate = true → (w.model m).schema.isJoinRow = false)
    (h : runtime w (fun _ => .ok) f m n r = .panic msg) :
    analyze w f m n r true = some msg := by
  have single : ∀ v, runtimeVia w .ok v m n r = .panic msg →
      analyzeVias w false m n r true [v] = some msg := fun v hv => by
    have := via_complete w v m n r msg hseen hu hhop hv
    simp only [analyzeVias]
    cases hc : checkVia w false v m n r true with
    | mk report goes => simp only [hc] at this; simp [this]
  cases f
  case for_ | has | hasOne =>
    simp only [runtime, analyze, Method.atCreate, Method.vias, Bool.false_eq_true, ite_false,
      runtimeVias_single] at h ⊢
    exact single _ h
  case attach | attachWith =>
    simp only [runtime, analyze, Method.atCreate, Method.vias, ite_true, runtimeVias_single] at h ⊢
    have hj := hcreate rfl
    unfold create at h
    cases hs : (w.model m).schema with
    | problem t =>
      simp only [hs, Result.panic.injEq] at h
      simp [analyzeVias, checkVia, hseen m, hs, h]
    | unread => simp [hs] at h
    | joinRow k => simp [hs, Schema.isJoinRow] at hj
    | model =>
      simp only [hs] at h
      rw [analyzeVias, checkVia_create w _ m n r true (by simp [hs, Schema.isJoinRow])]
      have := single _ h
      simp only [analyzeVias] at this
      exact this
  case hasWith =>
    simp only [runtime, analyze, Method.atCreate, Method.vias, Bool.false_eq_true, ite_false,
      runtimeVias] at h ⊢
    simp only [analyzeVias]
    cases hr : runtimeVia w .ok .relate m n r with
    | panic msg' =>
      simp only [hr, Result.panic.injEq] at h
      have := via_complete w .relate m n r msg' hseen hu hhop hr
      cases hc : checkVia w false .relate m n r true with
      | mk report goes => simp only [hc] at this; simp [this, h]
    | other => simp [hr] at h
    | ok =>
      simp only [hr] at h
      rw [returns_complete w m n r hseen hu hr]
      have h' : runtimeVia w .ok .attachWith m n r = .panic msg := by split at h <;> simp_all
      exact single _ h'

/-! ## The order of the calls -/

/-- HasWith reports whatever Has reports: Relate comes first. -/
theorem hasWith_extends_has (w : World) (m : Nat) (n : String) (r : Nat) (rKnown : Bool) (msg : Msg)
    (h : analyze w .has m n r rKnown = some msg) : analyze w .hasWith m n r rKnown = some msg := by
  simp only [analyze, Method.vias, Method.atCreate, analyzeVias] at h ⊢
  cases hc : checkVia w false .relate m n r rKnown with
  | mk report goes =>
    cases report with
    | some msg' => simp_all
    | none => cases goes <;> simp_all

/-- What HasWith reports beyond Has is AttachWith's join-table panic,
and the framework returns from Relate before it, whatever follows. -/
theorem hasWith_attach_after (w : World) (m : Nat) (n : String) (r : Nat) (rKnown : Bool) (msg : Msg)
    (h : analyze w .hasWith m n r rKnown = some msg) (hhas : analyze w .has m n r rKnown = none) :
    (∀ tail, runtimeVia w tail .relate m n r = .ok) ∧ ∃ k, msg = .notJoined .attachWith m n k := by
  simp only [analyze, Method.vias, Method.atCreate, analyzeVias] at h hhas
  cases hc : checkVia w false .relate m n r rKnown with
  | mk report goes =>
    cases report with
    | some msg' => simp [hc] at hhas
    | none =>
      cases goes with
      | false => simp [hc] at h
      | true =>
        simp only [hc] at h
        refine ⟨fun tail => (returns_sound w tail false .relate m n r rKnown hc).1, ?_⟩
        -- AttachWith on a model that Relate returned from: only its kind is left.
        unfold checkVia at hc h
        by_cases hseen : w.seen m
        · simp only [hseen, ite_true] at hc h
          cases hs : (w.model m).schema with
          | problem t => simp [hs] at hc
          | unread => simp [hs] at hc
          | joinRow k => simp [hs, Via.writes, Schema.isJoinRow] at hc
          | model =>
            simp only [hs, Via.writes, Schema.isJoinRow, Bool.and_false, Bool.false_eq_true,
              ite_false] at hc h
            cases hf : find (w.model m).rels n with
            | none => simp [hf] at hc
            | some rel =>
              simp only [hf, checkFound] at h
              cases hjn : rel.kind.joined <;> simp [hjn] at h
              exact ⟨rel.kind, h.symm⟩
        · simp [hseen] at hc

/-! ## The kind and model cases of each method -/

/-- For on a model the analyzer reads: a name the model lacks, or a
relationship that isn't belongs_to or morph_to. -/
theorem for_iff (w : World) (m : Nat) (n : String) (r : Nat) (rKnown : Bool) (msg : Msg)
    (hseen : w.seen m = true) (hs : (w.model m).schema = .model) :
    analyze w .for_ m n r rKnown = some msg ↔
      (find (w.model m).rels n = none ∧ msg = .noRelation m n) ∨
      ∃ rel, find (w.model m).rels n = some rel ∧ rel.kind.parent = false ∧
        msg = .notParent m n rel.kind := by
  simp only [analyze, Method.vias, Method.atCreate, analyzeVias, checkVia, hseen, ite_true, hs,
    Via.writes, Schema.isJoinRow, Bool.and_false, Bool.false_eq_true, ite_false]
  cases hf : find (w.model m).rels n with
  | none => simp [@eq_comm Msg msg]
  | some rel =>
    simp only [checkFound]
    cases hp : rel.kind.parent <;> simp [hp, @eq_comm Msg msg]

/-- Attach on a model the analyzer reads: a name the model lacks, or a
relationship without a join table. AttachWith is the same, by name. -/
theorem attach_iff (w : World) (m : Nat) (n : String) (r : Nat) (rKnown : Bool) (msg : Msg)
    (hseen : w.seen m = true) (hs : (w.model m).schema = .model) :
    analyze w .attach m n r rKnown = some msg ↔
      (find (w.model m).rels n = none ∧ msg = .noRelation m n) ∨
      ∃ rel, find (w.model m).rels n = some rel ∧ rel.kind.joined = false ∧
        msg = .notJoined .attach m n rel.kind := by
  simp only [analyze, Method.vias, Method.atCreate, analyzeVias, checkVia, hseen, ite_true, hs,
    Via.writes, Schema.isJoinRow, Bool.and_false, Bool.false_eq_true, ite_false]
  cases hf : find (w.model m).rels n with
  | none => simp [@eq_comm Msg msg]
  | some rel =>
    simp only [checkFound]
    cases hp : rel.kind.joined <;> simp [hp, @eq_comm Msg msg]

/-- Has on a model the analyzer reads: a name the model lacks, a
belongs_to or morph_to relationship, a through relationship whose
intermediate model it reads, or another model than the relationship's,
once it reads the relationship's model and R. -/
theorem has_iff (w : World) (m : Nat) (n : String) (r : Nat) (rKnown : Bool) (msg : Msg)
    (hseen : w.seen m = true) (hs : (w.model m).schema = .model) :
    analyze w .has m n r rKnown = some msg ↔
      (find (w.model m).rels n = none ∧ msg = .noRelation m n) ∨
      ∃ rel, find (w.model m).rels n = some rel ∧
        ((rel.kind.parent = true ∧ msg = .relateParent m n) ∨
         (rel.kind.parent = false ∧ rel.kind.isThrough = true ∧ ∃ hop,
            find (w.model m).rels rel.hop0 = some hop ∧ known w hop.target = true ∧
            msg = .through m n hop.target rel.hop1) ∨
         (rel.kind.parent = false ∧ rel.kind.isThrough = false ∧ known w rel.target = true ∧
            rKnown = true ∧ r ≠ modelOf w rel.target ∧
            msg = .wrongModel m n (modelOf w rel.target) r)) := by
  simp only [analyze, Method.vias, Method.atCreate, analyzeVias, checkVia, hseen, ite_true, hs,
    Via.writes, Schema.isJoinRow, Bool.and_false, Bool.false_eq_true, ite_false]
  cases hf : find (w.model m).rels n with
  | none => simp [@eq_comm Msg msg]
  | some rel =>
    simp only [checkFound, Option.some.injEq, reduceCtorEq, false_and, false_or, exists_eq_left']
    cases hp : rel.kind.parent
    · cases ht : rel.kind.isThrough
      · cases hk : known w rel.target <;> cases rKnown <;> simp
        by_cases hr : r = modelOf w rel.target
        · cases hj : (rel.kind.joined || rel.keys) <;> simp [hr]
        · simp [hr, @eq_comm Msg msg]
      · cases hh : find (w.model m).rels rel.hop0 with
        | none => simp
        | some hop => cases hk : known w hop.target <;> simp [hk, @eq_comm Msg msg]
    · simp [@eq_comm Msg msg]

/-! ## Agreement with the model area's path walk -/

/-- A relationship as `Path.lean` sees it. -/
def toPath (r : Rel) : Path.Rel :=
  { name := r.name, kind := if r.kind = .morphTo then .morphTo else .other, target := r.target }

/-- The world as `Path.lean` sees it. -/
def pathWorld (w : World) : Path.World := fun t => (w.model t).rels.map toPath

/-- The lookup is `Path.find`'s: the last relationship by the name. -/
theorem find_toPath (rels : List Rel) (n : String) :
    (find rels n).map toPath = Path.find (rels.map toPath) n := by
  unfold find Path.find
  rw [List.map_reverse.symm]
  induction rels.reverse with
  | nil => rfl
  | cons x xs ih =>
    simp only [List.find?_cons, List.map_cons, toPath]
    cases h : x.name == n <;> simp_all [toPath]

/-- A one-segment path is reported by the path walk exactly when the
model has no relationship by the name. -/
theorem lookup_iff_path (w : World) (known' : Nat → Bool) (m : Nat) (n : String) :
    Path.analyze (pathWorld w) known' m [n] = .report ↔ find (w.model m).rels n = none := by
  have := find_toPath (w.model m).rels n
  simp only [Path.analyze, pathWorld]
  rw [← this]
  cases hf : find (w.model m).rels n with
  | none => simp
  | some rel =>
    simp only [Option.map_some, reduceCtorEq, iff_false]
    split <;> simp_all

/-- Past the lookup, no report is the lookup's. -/
theorem checkFound_not_noRelation (w : World) (v : Via) (m : Nat) (n : String) (r : Nat)
    (rKnown : Bool) (rel : Rel) (a : Nat) (b : String) :
    (checkFound w v m n r rKnown rel).1 ≠ some (.noRelation a b) := by
  cases v <;> simp only [checkFound] <;> repeat' (first | split | simp_all)

/-- The factory's "no relationship" report is the model area's report on
the one-segment path, where every factory call reaches the lookup. -/
theorem noRelation_iff_path (w : World) (atCreate : Bool) (v : Via) (m : Nat) (n : String) (r : Nat)
    (rKnown : Bool) (hseen : w.seen m = true) (hs : (w.model m).schema = .model) :
    (checkVia w atCreate v m n r rKnown).1 = some (.noRelation m n) ↔
      Path.check (pathWorld w) (known w) m [n] = .report := by
  have hk : known w m = true := by simp [known, hseen, hs, Schema.usable]
  simp only [Path.check, hk, ite_true, lookup_iff_path]
  simp only [checkVia, hseen, ite_true, hs, Schema.isJoinRow, Bool.and_false, Bool.false_eq_true,
    ite_false]
  cases hf : find (w.model m).rels n with
  | none => simp
  | some rel =>
    simp only [reduceCtorEq, iff_false]
    exact checkFound_not_noRelation w v m n r rKnown rel m n

/-- The framework's lookup panics exactly where the path walk of the
model area does on the one-segment path, with every model read: the
walk's read of the target is the next step's, not the lookup's. -/
theorem noRelation_runtime_iff_path (w : World) (m : Nat) (n : String) :
    Path.runtime (pathWorld w) (fun _ => true) m [n] = .panic ↔ find (w.model m).rels n = none := by
  have := find_toPath (w.model m).rels n
  simp only [Path.runtime, pathWorld]
  rw [← this]
  cases hf : find (w.model m).rels n with
  | none => simp
  | some rel =>
    simp only [Option.map_some, reduceCtorEq, iff_false]
    split <;> simp_all

/-! ## Knowing more -/

/-- The world with more types read. -/
def World.reading (w : World) (seen : Nat → Bool) : World := { w with seen }

theorem known_mono (w : World) (seen : Nat → Bool) (hs : ∀ t, w.seen t = true → seen t = true)
    (t : Nat) (h : known w t = true) : known (w.reading seen) t = true := by
  simp only [known, World.reading, Bool.and_eq_true] at h ⊢
  exact ⟨hs t h.1, h.2⟩

/-- `checkFound` with more read keeps its report, and still goes on
where it went on. -/
theorem checkFound_mono (w : World) (seen : Nat → Bool) (hs : ∀ t, w.seen t = true → seen t = true)
    (v : Via) (m : Nat) (n : String) (r : Nat) (rKnown rKnown' : Bool)
    (hr : rKnown = true → rKnown' = true) (rel : Rel) :
    ((checkFound w v m n r rKnown rel).1.isSome = true →
      checkFound (w.reading seen) v m n r rKnown' rel = checkFound w v m n r rKnown rel) ∧
    (checkFound w v m n r rKnown rel = (none, true) →
      checkFound (w.reading seen) v m n r rKnown' rel = (none, true)) := by
  have hk := known_mono w seen hs
  have hmodel : (w.reading seen).model = w.model := rfl
  have hof : ∀ t, modelOf (w.reading seen) t = modelOf w t := fun _ => rfl
  cases v <;> simp only [checkFound, hmodel, hof]
  · constructor <;> intro h <;> simp_all
  · cases hp : rel.kind.parent
    · cases ht : rel.kind.isThrough
      · simp only [Bool.false_eq_true, ite_false]
        cases hkt : known w rel.target
        · simp
        · cases rKnown
          · simp
          · simp only [hk _ hkt, hr rfl, Bool.not_true, Bool.or_self, Bool.false_eq_true, ite_false]
            constructor <;> intro h <;> simp_all
      · simp only [Bool.false_eq_true, ite_false, ite_true]
        cases hh : find (w.model m).rels rel.hop0 with
        | none => simp
        | some hop =>
          cases hkt : known w hop.target
          · simp [hkt]
          · simp [hkt, hk _ hkt]
    · simp
  · constructor <;> intro h <;> simp_all
  · constructor <;> intro h <;> simp_all

/-- `checkVia` with more read keeps its report, and still goes on where
it went on. -/
theorem checkVia_mono (w : World) (seen : Nat → Bool) (hs : ∀ t, w.seen t = true → seen t = true)
    (atCreate : Bool) (v : Via) (m : Nat) (n : String) (r : Nat) (rKnown rKnown' : Bool)
    (hr : rKnown = true → rKnown' = true) :
    ((checkVia w atCreate v m n r rKnown).1.isSome = true →
      checkVia (w.reading seen) atCreate v m n r rKnown' = checkVia w atCreate v m n r rKnown) ∧
    (checkVia w atCreate v m n r rKnown = (none, true) →
      checkVia (w.reading seen) atCreate v m n r rKnown' = (none, true)) := by
  have hmodel : (w.reading seen).model = w.model := rfl
  have hseen : (w.reading seen).seen = seen := rfl
  unfold checkVia
  simp only [hmodel, hseen]
  cases hm : w.seen m
  · simp
  · rw [hs m hm]
    simp only [ite_true]
    split
    · exact ⟨fun _ => rfl, fun h => h⟩
    · simp
    · split
      · exact ⟨fun _ => rfl, fun h => h⟩
      · split
        · simp
        · split
          · exact ⟨fun _ => rfl, fun h => h⟩
          · exact checkFound_mono w seen hs v m n r rKnown rKnown' hr _

theorem vias_mono (w : World) (seen : Nat → Bool) (hs : ∀ t, w.seen t = true → seen t = true)
    (atCreate : Bool) (m : Nat) (n : String) (r : Nat) (rKnown rKnown' : Bool)
    (hr : rKnown = true → rKnown' = true) (msg : Msg) : ∀ vs : List Via,
    analyzeVias w atCreate m n r rKnown vs = some msg →
      analyzeVias (w.reading seen) atCreate m n r rKnown' vs = some msg := by
  intro vs
  induction vs with
  | nil => simp [analyzeVias]
  | cons v vs ih =>
    intro h
    simp only [analyzeVias] at h ⊢
    have hm := checkVia_mono w seen hs atCreate v m n r rKnown rKnown' hr
    cases hc : checkVia w atCreate v m n r rKnown with
    | mk report goes =>
      cases report with
      | some msg' =>
        rw [hm.1 (by simp [hc]), hc]
        simpa [hc] using h
      | none =>
        cases goes with
        | false => simp [hc] at h
        | true =>
          rw [hm.2 hc]
          simp only [hc] at h
          exact ih h

/-- Knowing more: with more types read and R read, a report stays the
same report. -/
theorem analyze_mono (w : World) (seen : Nat → Bool) (hs : ∀ t, w.seen t = true → seen t = true)
    (f : Method) (m : Nat) (n : String) (r : Nat) (rKnown rKnown' : Bool)
    (hr : rKnown = true → rKnown' = true) (msg : Msg) (h : analyze w f m n r rKnown = some msg) :
    analyze (w.reading seen) f m n r rKnown' = some msg := by
  exact vias_mono w seen hs f.atCreate m n r rKnown rKnown' hr msg f.vias h

/-! ## Adding a relationship -/

theorem find_insert (a b : List Rel) (x : Rel) (s : String) (hx : x.name ≠ s) :
    find (a ++ x :: b) s = find (a ++ b) s := by
  have hxs : (x.name == s) = false := by simpa using hx
  unfold find
  simp only [List.reverse_append, List.reverse_cons, List.append_assoc, List.singleton_append,
    List.find?_append, List.find?_cons, hxs]

/-- The world with `x` among model `m`'s relationships. -/
def World.inserting (w : World) (m : Nat) (a b : List Rel) (x : Rel) : World :=
  { w with model := fun t => if t = m then { w.model m with rels := a ++ x :: b } else w.model t }

/-- Adding a relationship of another name than the call's, and than the
through relationship's first one it finds, changes no report and no
going on. -/
theorem checkVia_insert (w : World) (atCreate : Bool) (v : Via) (m : Nat) (n : String) (r : Nat)
    (rKnown : Bool) (a b : List Rel) (x : Rel) (hrels : (w.model m).rels = a ++ b)
    (hn : x.name ≠ n) (hhop : ∀ rel, find (a ++ b) n = some rel → x.name ≠ rel.hop0) :
    checkVia (w.inserting m a b x) atCreate v m n r rKnown = checkVia w atCreate v m n r rKnown := by
  have hmod : ∀ t, ((w.inserting m a b x).model t).schema = (w.model t).schema := by
    intro t; simp only [World.inserting]; split <;> simp_all
  have hseen : (w.inserting m a b x).seen = w.seen := rfl
  have hknown : ∀ t, known (w.inserting m a b x) t = known w t := by
    intro t; simp [known, hseen, hmod]
  have hof : ∀ t, modelOf (w.inserting m a b x) t = modelOf w t := by
    intro t; simp [modelOf, hmod]
  have hm : ((w.inserting m a b x).model m).rels = a ++ x :: b := by simp [World.inserting]
  unfold checkVia
  rw [hseen, hmod m, hm, find_insert a b x n hn, ← hrels]
  rw [← hrels] at hhop
  cases w.seen m <;> simp only [Bool.false_eq_true, ite_false, ite_true]
  split <;> try rfl
  split <;> try rfl
  split <;> try rfl
  cases hf : find (w.model m).rels n with
  | none => rfl
  | some rel =>
    simp only
    cases v <;> simp only [checkFound, hknown, hof, hm, find_insert a b x _ (hhop rel hf), ← hrels]

/-! Small worlds for the theorems below. -/

def author (rels : List Rel) : Model :=
  { name := "Author", type := "models.Author", schema := .model, rels }

def book : Model := { name := "Book", type := "models.Book", schema := .model, rels := [] }

/-- Author at 0, Book at 1, both read. -/
def authorBook (rels : List Rel) : World :=
  { model := fun t => if t = 0 then author rels else book, seen := fun _ => true }

def role : Model := { name := "Role", type := "models.Role", schema := .model, rels := [] }

/-- `UserRole`, which embeds Role and holds its join row. -/
def userRole : Model := { name := "Role", type := "models.UserRole", schema := .joinRow 0, rels := [] }

/-- Role at 0, UserRole at 1, both read. -/
def roles : World :=
  { model := fun t => if t = 0 then role else userRole, seen := fun _ => true }

/-- A relationship of the call's name, added after the one there, shadows
it: the framework's lookup takes the last one. So `checkVia_insert`
needs its name to differ. -/
theorem shadow_changes :
    analyze (authorBook [{ name := "books", kind := .hasMany, target := 1 }]) .for_ 0 "books" 1 true =
      some (.notParent 0 "books" .hasMany) ∧
    analyze ((authorBook [{ name := "books", kind := .hasMany, target := 1 }]).inserting 0
      [{ name := "books", kind := .hasMany, target := 1 }] [] { name := "books", kind := .belongsTo, target := 1 })
      .for_ 0 "books" 1 true = none := by
  decide

/-! ## The two guards -/

/-- `relates` is needed: Relate passes its checks of the kind and model,
but `relater` panics on a key it can't read, so the framework never gets
to AttachWith. Without the keys, the analyzer would go on and report
AttachWith's has_many panic, which never happens. -/
theorem keys_guard_needed :
    let w := authorBook [{ name := "books", kind := .hasMany, target := 1, keys := false }]
    runtime w (fun _ => .ok) .hasWith 0 "books" 1 = .other ∧
    analyze w .hasWith 0 "books" 1 true = none ∧
    (checkVia w false .attachWith 0 "books" 1 true).1 =
      some (.notJoined .attachWith 0 "books" .hasMany) := by
  decide

/-- The `Create` guard is needed: on a join row, `Create` panics before
Attach is reached, in `writeSchema`'s words, which modelcolumn reports.
Without the guard, the analyzer would report Attach's own panic, which
never happens. -/
theorem create_guard_needed :
    runtime roles (fun _ => .ok) .attach 1 "users" 0 = .panic (.takesModel .create 1) ∧
    analyze roles .attach 1 "users" 0 true = none ∧
    (checkVia roles false .attach 1 "users" 0 true).1 = some (.noRelation 1 "users") := by
  decide

end LaravelGoLint.Factory

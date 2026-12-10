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
them, `tail` is what it does, and what the factory method does after
it: For's `modelValue` panics on a nil parent there
(`factory/factory.go:149-155`, `:605-618`). `runtime_tail` shows that
the tail is reached only past every check, and `reachesTail` tells
when. The soundness theorems (`sound` and the
lemmas it rests on, `returns_sound`, `hasWith_attach_after`,
`chain_sound`) and `returns_complete` hold for any `tail`. The rest fix
it: the completeness theorems, `complete_applies`, and the examples
(`keys_guard_needed`, `create_guard_needed`, `null_reaches_attachWith`,
`valuer_silent`, `attach_then_has`) take `.ok`, since past the checks
the framework reads what the analyzer doesn't mirror. `Relate` is ported
whole, since `HasWith` goes on past it: it returns before it reads keys
for a join table, and otherwise its `relater` (`model/write.go:205-216`)
reads the keys as `Rel.keys` says, and returns an error, which Has and
HasWith drop, when a `new(M)`'s local key is null. Whether it is null
can rest on a `driver.Valuer` that the analyzer doesn't run
(`Null.valuer`), except `uuid.UUID`'s, whose `Value` the analyzer knows
(`Null.no`).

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
(`TestFactoryAgreesWithLean`), which generates the keys it declares,
and checks that each world it generates is well-formed (`wellFormedB`).

What this file proves:

- `sound`: a report on a call is the panic that call makes when the
  program reaches it, in its words. Each method's model calls are on a
  `new(M)`, so what a method before it in a chain did doesn't change
  them. `chain_call_sound` says it of a chain: the chain panics with the
  report unless a method before it stops the chain first.
  `chain_sound` adds the hypothesis that makes the report the chain's
  first panic, and `for_tail_first` and `has_then_has` show chains
  without it.
- `complete`: when the analyzer reads what the call reads (`Reads`),
  and the framework does nothing past the modeled checks, every panic is
  reported. `complete_applies` shows a world with an unread type that it
  applies to.
- `returns_sound`: when the analyzer goes on past a call, the framework
  returns from it, which `sound` rests on for `HasWith`.
- The keys: `Keys.relates_run`, `Keys.run_relates`, and
  `Keys.valuer_undecided`, which shows why a `driver.Valuer` key stays
  silent.
- Where the tail matters (`runtime_tail`, `reachesTail_ok`,
  `not_reachesTail`), which `TestLeanRuntimeAgreesWithTheFramework`
  relies on to compare `runtime` with the framework.
- The order of the calls (`hasWith_extends_has`,
  `hasWith_attach_after`), and of a chain's methods (`chain_call_sound`,
  `chain_sound`, `attach_then_has`), the kind and model cases of each method
  (`for_iff`, `attach_iff`, `has_iff`), agreement with the model area's
  path walk on both sides (`find_toPath`, `noRelation_iff_path`,
  `noRelation_runtime_iff_path`), knowing more
  (`analyze_mono`), and adding a relationship of another name
  (`checkVia_insert`, with `shadow_changes` for one of the same name).
- Well-formed worlds (`World.WellFormed`): a through relationship whose
  first relationship is morph_to is silent (`through_morphTo`), and a
  report of another model names a model (`wrongModel_names_model`).
- The guards, each with a world where dropping it gives a false
  report or misses one: the keys of `Relate` (`keys_guard_needed`), a
  null local key (`null_reaches_attachWith`), and a join row at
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

/-- What `keyValue` (`model/relation.go:660-675`) finds in the local key
of a `new(M)`, which holds the zero value of the key's type. -/
inductive Null where
  /-- A zero value that isn't null, and that the analyzer knows isn't: of
  a type that isn't a pointer, an interface, or a `driver.Valuer`, or of
  `uuid.UUID`, a `driver.Valuer` whose `Value` returns its string
  (`zeroKey` in `check.go`). -/
  | no
  /-- A pointer or an interface: nil, so null. -/
  | yes
  /-- Any other `driver.Valuer`, whose `Value` decides: null
  (`some true`), not null (`some false`), or a panic (`none`). The
  analyzer doesn't run it, so it doesn't know which. -/
  | valuer (null : Option Bool)
  deriving DecidableEq, Repr, Inhabited

/-- Whether the analyzer knows what `keyValue` finds. -/
def Null.decided : Null → Bool
  | .valuer _ => false
  | _ => true

/-- What `relater` (`model/write.go:205-216`) reads on a `new(M)`, in
order: the local key, then whether it's null, and only when it isn't,
the keys on the related model. -/
structure Keys where
  /-- `r.keys` and the local key's `keyField` read without a panic. For
  morph_one and morph_many, `r.keys` reads the inverse with
  `checkInverse` first. -/
  localKey : Bool := true
  /-- What `keyValue` finds in the local key. On null `relater` returns
  an error, which Has and HasWith drop (`factory/factory.go:178`,
  `:203`). -/
  null : Null := .no
  /-- The foreign key's `keyField`, and for morph_one and morph_many the
  type column's, read without a panic. -/
  foreign : Bool := true
  deriving DecidableEq, Repr, Inhabited

/-- A relationship of a model. -/
structure Rel where
  name : String
  kind : Kind
  /-- The type it reads. A morph_to relationship's isn't read. -/
  target : Nat
  /-- A through relationship's two relationships. -/
  hops : List String := []
  /-- What `relater` reads, for has_one, has_many, morph_one, and
  morph_many. -/
  keys : Keys := {}
  deriving DecidableEq, Repr, Inhabited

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

/-- Why the framework panics in words the analyzer doesn't give. Each is
one step of the framework, so `TestLeanRuntimeAgreesWithTheFramework`
holds the framework's panic to that step's words. -/
inductive Other where
  /-- `schemaFor(t)` panics in words the reader doesn't give. -/
  | unread (t : Nat)
  /-- `relater`'s `r.keys`, which for morph_one and morph_many runs
  `checkInverse`, or the local key's `keyField` (`Keys.localKey`). -/
  | localKey
  /-- The local key's `driver.Valuer` panics (`Null.valuer none`). -/
  | valuer
  /-- The foreign key's or the type column's `keyField` (`Keys.foreign`). -/
  | foreign
  /-- A model function's tail panics: `runtime` makes it only through its
  `tail` argument, as `reachesTail` does. -/
  | tail
  deriving DecidableEq, Repr

/-- What the framework does. -/
inductive Result where
  | ok
  | panic (msg : Msg)
  /-- A panic in words the analyzer doesn't give, and why. -/
  | other (why : Other)
  deriving DecidableEq, Repr

/-! ## The framework -/

/-- What `relater` does on a `new(M)`, then what Relate does with its
result: an error on a null key, which Relate returns, is no panic. -/
def Keys.run (k : Keys) : Result :=
  if !k.localKey then .other .localKey else
  match k.null with
  | .yes | .valuer (some true) => .ok
  | .valuer none => .other .valuer
  | .no | .valuer (some false) => if k.foreign then .ok else .other .foreign

/-- `schemaFor(t)` (`model/model.go:205-212`), then `rest`. -/
def read (w : World) (t : Nat) (rest : Result) : Result :=
  match (w.model t).schema with
  | .problem _ => .panic (.problem t)
  | .unread => .other (.unread t)
  | .model | .joinRow _ => rest

/-- The model function `v` on a `new(M)` once `schema.relation` finds
`rel`, with `m` its model, `n` the name, and `r` the children's model.
`tail` is what Associated, Attach, and AttachWith do past their checks of
the kind, and what the factory method does after them. -/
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
      else if rel.kind.joined then .ok else rel.keys.run

/-- The model function `v` on a `new(M)`: it reads M's schema, then finds
the relationship. -/
def runtimeVia (w : World) (tail : Result) (v : Via) (m : Nat) (n : String) (r : Nat) : Result :=
  match (w.model m).schema with
  | .problem _ => .panic (.problem m)
  | .unread => .other (.unread m)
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
  | .unread => .other (.unread m)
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

/-- `relates`' decision on the keys (`check.go`): whether the framework
is known to return. It doesn't run a `driver.Valuer`. -/
def Keys.relates (k : Keys) : Bool :=
  k.localKey && match k.null with
    | .yes => true
    | .no => k.foreign
    | .valuer _ => false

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
    else (none, rel.kind.joined || rel.keys.relates)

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

/-- When `relates` says the framework returns, it does. -/
theorem Keys.relates_run (k : Keys) (h : k.relates = true) : k.run = .ok := by
  rcases k with ⟨l, null, f⟩
  cases l <;> cases null <;> simp_all [Keys.relates, Keys.run]

/-- When the framework returns and no `driver.Valuer` decides the null,
`relates` says so. -/
theorem Keys.run_relates (k : Keys) (hd : k.null.decided = true) (h : k.run = .ok) :
    k.relates = true := by
  rcases k with ⟨l, null, f⟩
  cases l <;> cases null <;> cases f <;> simp_all [Keys.relates, Keys.run, Null.decided]

/-- A `driver.Valuer` leaves the null undecided: `relates` is the same
whatever `Value` does, but the framework returns for one and panics for
another. So `relates` must stay silent on it. -/
theorem Keys.valuer_undecided :
    (∀ a b : Option Bool, ({ null := .valuer a, foreign := false } : Keys).relates =
      ({ null := .valuer b, foreign := false } : Keys).relates) ∧
    ({ null := .valuer (some true), foreign := false } : Keys).run = .ok ∧
    ({ null := .valuer (some false), foreign := false } : Keys).run = .other .foreign := by
  refine ⟨fun _ _ => rfl, rfl, rfl⟩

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
            cases hj : rel.kind.joined
            · simp only [hj, Bool.false_or] at h
              simp [hr, Keys.relates_run _ h]
            · simp [hr]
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

/-- Soundness: a report on a factory method is the panic the framework
makes on it when the program reaches it, in the same words, whatever the
model functions do past their checks. -/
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

/-! ## Where the tail matters

`runtime` leaves what a model function does past its checks to `tail`.
These theorems show that the tail is reached only once every check
passes, so `TestLeanRuntimeAgreesWithTheFramework` can compare `runtime`
with the framework exactly wherever `reachesTail` is false. -/

/-- Relate is ported whole: it doesn't read the tail. -/
theorem relate_tail (w : World) (t t' : Result) (m : Nat) (n : String) (r : Nat) :
    runtimeVia w t .relate m n r = runtimeVia w t' .relate m n r := rfl

/-- One model call reads its tail only as its result. -/
theorem via_tail (w : World) (v : Via) (m : Nat) (n : String) (r : Nat) :
    (∀ t t', runtimeVia w t v m n r = runtimeVia w t' v m n r) ∨
    ∀ t, runtimeVia w t v m n r = t := by
  cases v
  case relate => exact .inl fun t t' => relate_tail w t t' m n r
  all_goals
    unfold runtimeVia
    split
    · exact .inl fun _ _ => rfl
    · exact .inl fun _ _ => rfl
    · split
      · exact .inl fun _ _ => rfl
      · split
        · exact .inl fun _ _ => rfl
        · simp only [runtimeFound]
          split
          · exact .inr fun _ => rfl
          · exact .inl fun _ _ => rfl

/-- What the framework does on a factory method is the same whatever the
tail, or is one model call's tail. -/
theorem runtime_tail (w : World) (f : Method) (m : Nat) (n : String) (r : Nat) :
    (∀ t t', runtime w t f m n r = runtime w t' f m n r) ∨
    ∃ v ∈ f.vias, ∀ t, runtime w t f m n r = t v := by
  have single : ∀ v, (∀ t t', runtimeVias w t m n r [v] = runtimeVias w t' m n r [v]) ∨
      ∀ t, runtimeVias w t m n r [v] = t v := by
    intro v
    simp only [runtimeVias_single]
    rcases via_tail w v m n r with h | h
    · exact .inl fun t t' => h (t v) (t' v)
    · exact .inr fun t => h (t v)
  cases f
  case for_ | has | hasOne =>
    simp only [runtime, Method.atCreate, Method.vias, Bool.false_eq_true, ite_false]
    rcases single _ with h | h
    · exact .inl h
    · exact .inr ⟨_, by simp, h⟩
  case attach | attachWith =>
    simp only [runtime, Method.atCreate, Method.vias, ite_true]
    unfold create
    split
    · exact .inl fun _ _ => rfl
    · exact .inl fun _ _ => rfl
    · exact .inl fun _ _ => rfl
    · rcases single _ with h | h
      · exact .inl h
      · exact .inr ⟨_, by simp, h⟩
  case hasWith =>
    simp only [runtime, Method.atCreate, Method.vias, Bool.false_eq_true, ite_false, runtimeVias]
    have hr : ∀ t : Via → Result, runtimeVia w (t .relate) .relate m n r =
        runtimeVia w .ok .relate m n r := fun t => relate_tail w _ _ m n r
    simp only [hr]
    cases runtimeVia w .ok .relate m n r with
    | ok =>
      simp only
      rcases single .attachWith with h | h
      · exact .inl h
      · exact .inr ⟨.attachWith, by simp, h⟩
    | panic _ => exact .inl fun _ _ => rfl
    | other _ => exact .inl fun _ _ => rfl

/-- Whether the framework gets past every check the model ports on the
factory method, to a model function's tail: then what it does there is
the tail's, which the model leaves open. -/
def reachesTail (w : World) (f : Method) (m : Nat) (n : String) (r : Nat) : Bool :=
  runtime w (fun _ => .ok) f m n r != runtime w (fun _ => .other .tail) f m n r

/-- Where the tail isn't reached, what the framework does is the same
whatever the tail. -/
theorem not_reachesTail (w : World) (f : Method) (m : Nat) (n : String) (r : Nat)
    (h : reachesTail w f m n r = false) (t : Via → Result) :
    runtime w t f m n r = runtime w (fun _ => .ok) f m n r := by
  simp only [reachesTail, bne_eq_false_iff_eq] at h
  rcases runtime_tail w f m n r with ht | ⟨v, _, ht⟩
  · exact ht t _
  · rw [ht (fun _ => .ok), ht (fun _ => .other .tail)] at h
    cases h

/-- Where the tail is reached, every check passed: with a tail that
returns, the framework returns, and with any other, it does what one
model call's tail does. -/
theorem reachesTail_ok (w : World) (f : Method) (m : Nat) (n : String) (r : Nat)
    (h : reachesTail w f m n r = true) :
    runtime w (fun _ => .ok) f m n r = .ok ∧ ∃ v ∈ f.vias, ∀ t, runtime w t f m n r = t v := by
  rcases runtime_tail w f m n r with ht | ⟨v, hv, ht⟩
  · simp [reachesTail, ht (fun _ => .ok) (fun _ => .other .tail)] at h
  · exact ⟨ht _, v, hv, ht⟩

/-! ## Completeness

Completeness needs the analyzer to read the types the call reads: M,
and for Relate the relationship's model, or a through relationship's
intermediate model. Other types, such as a type parameter elsewhere in
the program, don't matter (`complete_applies`). Every theorem here
takes the model functions to do nothing past the checks: a `tail` of
`.ok`. Past them the framework reads what the analyzer doesn't mirror,
such as Associated's keys, so with another `tail` a panic can go
unreported. -/

/-- `read` of a type the framework reads. -/
theorem read_of_usable (w : World) (t : Nat) (rest : Result) (hu : (w.model t).schema.usable = true) :
    read w t rest = rest := by
  unfold read
  cases hs : (w.model t).schema <;> simp_all [Schema.usable]

/-- `relater` never panics in the analyzer's words. -/
theorem Keys.run_ne_panic (k : Keys) (msg : Msg) : k.run ≠ .panic msg := by
  rcases k with ⟨l, null, f⟩
  cases l <;> cases null <;> cases f <;> simp [Keys.run] <;> split <;> simp

/-- What Relate reads past M: the relationship's model, or a through
relationship's first relationship and its model. -/
def relateReads (w : World) (m : Nat) (rel : Rel) : Prop :=
  rel.kind.parent = false →
    (rel.kind.isThrough = true →
      ∃ hop, find (w.model m).rels rel.hop0 = some hop ∧ known w hop.target = true) ∧
    (rel.kind.isThrough = false → known w rel.target = true)

/-- What completeness needs the analyzer to read for the factory method
`f` of M and name `n`: M, what Relate reads past it, and for HasWith,
whose AttachWith comes after Relate, a null in the keys that no
`driver.Valuer` decides. -/
structure Reads (w : World) (f : Method) (m : Nat) (n : String) : Prop where
  model : w.seen m = true
  relate : Via.relate ∈ f.vias → ∀ rel, find (w.model m).rels n = some rel → relateReads w m rel
  keys : f = .hasWith → ∀ rel, find (w.model m).rels n = some rel → rel.kind.joined = false →
    rel.keys.null.decided = true

/-- `checkFound` reports every panic of the framework past the lookup,
when the analyzer reads what Relate reads and R. -/
theorem checkFound_complete (w : World) (v : Via) (m : Nat) (n : String) (r : Nat) (rel : Rel)
    (msg : Msg) (hr : v = .relate → relateReads w m rel)
    (h : runtimeFound w .ok v m n r rel = .panic msg) :
    (checkFound w v m n r true rel).1 = some msg := by
  cases v <;> simp only [runtimeFound, checkFound] at h ⊢
  · split at h <;> simp_all
  · have hr := hr rfl
    by_cases hp : rel.kind.parent
    · simp_all
    · have hr := hr (by simpa using hp)
      simp only [hp, Bool.false_eq_true, ite_false] at h ⊢
      by_cases ht : rel.kind.isThrough
      · obtain ⟨hop, hh, hk⟩ := hr.1 ht
        simp only [ht, ite_true, hh, hk] at h ⊢
        rw [read_known w _ _ hk] at h
        simp only [Result.panic.injEq] at h
        simp [h]
      · have hk := hr.2 (by simpa using ht)
        simp only [ht, Bool.false_eq_true, ite_false, hk, Bool.not_true, Bool.or_false] at h ⊢
        rw [read_known w _ _ hk] at h
        by_cases hr' : r ≠ modelOf w rel.target
        · simp only [hr', ite_true, ne_eq, not_false_eq_true, Result.panic.injEq] at h ⊢
          simp [h]
        · simp only [hr', ite_false] at h ⊢
          split at h
          · simp at h
          · exact absurd h (Keys.run_ne_panic _ _)
  · split at h <;> simp_all
  · split at h <;> simp_all

/-- The lookup, then `checkFound`, reports every panic. -/
theorem lookup_complete (w : World) (v : Via) (m : Nat) (n : String) (r : Nat) (msg : Msg)
    (hr : v = .relate → ∀ rel, find (w.model m).rels n = some rel → relateReads w m rel)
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
    exact checkFound_complete w v m n r rel msg (fun hv => hr hv rel hf) h

/-- One model call: `checkVia` reports every panic of the framework when
the analyzer reads M, what Relate reads past it, and R. -/
theorem via_complete (w : World) (v : Via) (m : Nat) (n : String) (r : Nat) (msg : Msg)
    (hseen : w.seen m = true)
    (hr : v = .relate → ∀ rel, find (w.model m).rels n = some rel → relateReads w m rel)
    (h : runtimeVia w .ok v m n r = .panic msg) :
    (checkVia w false v m n r true).1 = some msg := by
  unfold checkVia
  unfold runtimeVia at h
  simp only [hseen, ite_true]
  cases hs : (w.model m).schema with
  | problem t => simp only [hs, Result.panic.injEq] at h; simp [h]
  | unread => simp [hs] at h
  | model | joinRow k =>
    cases hw : v.writes <;>
      simp only [hs, hw, Schema.isJoinRow, Bool.and_false, Bool.and_true, Bool.false_eq_true,
        ite_false, ite_true] at h ⊢ <;>
      first
      | (simp only [Result.panic.injEq] at h; simp [h])
      | exact lookup_complete w v m n r msg hr h

/-- Relate: when the framework returns, the analyzer knows it does, when
it reads M, what Relate reads past it, and R, and no `driver.Valuer`
decides the null in the keys. -/
theorem returns_complete (w : World) (tail : Result) (m : Nat) (n : String) (r : Nat)
    (hseen : w.seen m = true)
    (hr : ∀ rel, find (w.model m).rels n = some rel → relateReads w m rel)
    (hk : ∀ rel, find (w.model m).rels n = some rel → rel.kind.joined = false →
      rel.keys.null.decided = true)
    (h : runtimeVia w tail .relate m n r = .ok) :
    checkVia w false .relate m n r true = (none, true) := by
  unfold checkVia
  unfold runtimeVia at h
  simp only [hseen, ite_true]
  cases hs : (w.model m).schema with
  | problem t => simp [hs] at h
  | unread => simp [hs] at h
  | joinRow k => simp [hs, Via.writes, Schema.isJoinRow] at h
  | model =>
    simp only [hs, Via.writes, Schema.isJoinRow, Bool.and_false, Bool.false_eq_true, ite_false] at h ⊢
    cases hf : find (w.model m).rels n with
    | none => simp [hf] at h
    | some rel =>
      have hr := hr rel hf
      simp only [hf, runtimeFound, checkFound] at h ⊢
      by_cases hp : rel.kind.parent
      · simp [hp] at h
      · have hr := hr (by simpa using hp)
        simp only [hp, Bool.false_eq_true, ite_false] at h ⊢
        by_cases ht : rel.kind.isThrough
        · obtain ⟨hop, hh, hkn⟩ := hr.1 ht
          simp only [ht, ite_true, hh] at h
          rw [read_known w _ _ hkn] at h
          simp at h
        · have hkt := hr.2 (by simpa using ht)
          simp only [ht, Bool.false_eq_true, ite_false, hkt, Bool.not_true, Bool.or_false] at h ⊢
          rw [read_known w _ _ hkt] at h
          by_cases hr' : r ≠ modelOf w rel.target
          · simp [hr'] at h
          · simp only [hr', ite_false] at h ⊢
            cases hj : rel.kind.joined
            · simp only [hj, Bool.false_eq_true, ite_false] at h
              simp [Keys.run_relates _ (hk rel hf hj) h]
            · simp

/-- At `Create`, a model that isn't a join row is checked as at the
call. -/
theorem checkVia_create (w : World) (v : Via) (m : Nat) (n : String) (r : Nat) (rKnown : Bool)
    (hj : (w.model m).schema.isJoinRow = false) :
    checkVia w true v m n r rKnown = checkVia w false v m n r rKnown := by
  unfold checkVia
  cases hs : (w.model m).schema <;> simp_all [Schema.isJoinRow]

/-- Completeness: when the analyzer reads what the call reads (`Reads`)
and R, the model is no join row where `Create` comes first, and the
model functions do nothing past the checks the analyzer makes, the
analyzer reports every panic of a factory method. Each condition is one
where it stays silent by design: a type parameter, a through
relationship whose first relationship is missing, which modeltag
reports, a `driver.Valuer` key, the join row that `create_guard_needed`
shows, and the key reads of Associated that it doesn't mirror. -/
theorem complete (w : World) (f : Method) (m : Nat) (n : String) (r : Nat) (msg : Msg)
    (hreads : Reads w f m n)
    (hcreate : f.atCreate = true → (w.model m).schema.isJoinRow = false)
    (h : runtime w (fun _ => .ok) f m n r = .panic msg) :
    analyze w f m n r true = some msg := by
  have hrel : ∀ v, v ∈ f.vias → v = .relate →
      ∀ rel, find (w.model m).rels n = some rel → relateReads w m rel := by
    intro v hv he; subst he; exact hreads.relate hv
  have single : ∀ v, v ∈ f.vias → runtimeVia w .ok v m n r = .panic msg →
      analyzeVias w false m n r true [v] = some msg := fun v hm hv => by
    have := via_complete w v m n r msg hreads.model (hrel v hm) hv
    simp only [analyzeVias]
    cases hc : checkVia w false v m n r true with
    | mk report goes => simp only [hc] at this; simp [this]
  cases f
  case for_ | has | hasOne =>
    simp only [runtime, analyze, Method.atCreate, Method.vias, Bool.false_eq_true, ite_false,
      runtimeVias_single] at h ⊢
    exact single _ (by simp [Method.vias]) h
  case attach | attachWith =>
    simp only [runtime, analyze, Method.atCreate, Method.vias, ite_true, runtimeVias_single] at h ⊢
    have hj := hcreate rfl
    unfold create at h
    cases hs : (w.model m).schema with
    | problem t =>
      simp only [hs, Result.panic.injEq] at h
      simp [analyzeVias, checkVia, hreads.model, hs, h]
    | unread => simp [hs] at h
    | joinRow k => simp [hs, Schema.isJoinRow] at hj
    | model =>
      simp only [hs] at h
      rw [analyzeVias, checkVia_create w _ m n r true (by simp [hs, Schema.isJoinRow])]
      have := single _ (by simp [Method.vias]) h
      simp only [analyzeVias] at this
      exact this
  case hasWith =>
    simp only [runtime, analyze, Method.atCreate, Method.vias, Bool.false_eq_true, ite_false,
      runtimeVias] at h ⊢
    simp only [analyzeVias]
    cases hr : runtimeVia w .ok .relate m n r with
    | panic msg' =>
      simp only [hr, Result.panic.injEq] at h
      have := via_complete w .relate m n r msg' hreads.model
        (fun _ => hreads.relate (by simp [Method.vias])) hr
      cases hc : checkVia w false .relate m n r true with
      | mk report goes => simp only [hc] at this; simp [this, h]
    | other _ => simp [hr] at h
    | ok =>
      simp only [hr] at h
      rw [returns_complete w .ok m n r hreads.model (hreads.relate (by simp [Method.vias]))
        (hreads.keys rfl) hr]
      have h' : runtimeVia w .ok .attachWith m n r = .panic msg := by split at h <;> simp_all
      exact single _ (by simp [Method.vias]) h'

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
        · cases hj : (rel.kind.joined || rel.keys.relates) <;> simp [hr]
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
    let w := authorBook [{ name := "books", kind := .hasMany, target := 1, keys := { foreign := false } }]
    runtime w (fun _ => .ok) .hasWith 0 "books" 1 = .other .foreign ∧
    analyze w .hasWith 0 "books" 1 true = none ∧
    (checkVia w false .attachWith 0 "books" 1 true).1 =
      some (.notJoined .attachWith 0 "books" .hasMany) := by
  decide

/-- The `Create` guard is needed: on a join row, `Create` panics before
Attach is reached, in `writeSchema`'s words. No analyzer reports that
panic: Factory's Create isn't a call the analyzers check. Without the
guard, the analyzer would report Attach's own panic, which never
happens. -/
theorem create_guard_needed :
    runtime roles (fun _ => .ok) .attach 1 "users" 0 = .panic (.takesModel .create 1) ∧
    analyze roles .attach 1 "users" 0 true = none ∧
    (checkVia roles false .attach 1 "users" 0 true).1 = some (.noRelation 1 "users") := by
  decide


/-- A has_many relationship whose keys are on M only, as
`Shelf.Books` in `relation/relation.go`: the local key's zero value is
`null`, and the related model has no foreign key. -/
def shelf (null : Null) : World :=
  authorBook [{ name := "books", kind := .hasMany, target := 1, keys := { null, foreign := false } }]

/-- A null local key reaches AttachWith: `relater` returns an error
before it reads the foreign key, Has and HasWith drop it, and AttachWith
panics. The analyzer goes on, and reports it. -/
theorem null_reaches_attachWith :
    runtime (shelf .yes) (fun _ => .ok) .hasWith 0 "books" 1 =
      .panic (.notJoined .attachWith 0 "books" .hasMany) ∧
    analyze (shelf .yes) .hasWith 0 "books" 1 true = some (.notJoined .attachWith 0 "books" .hasMany) := by
  decide

/-- A `driver.Valuer` local key: the framework reaches AttachWith or
panics in `relater`, as `Value` decides, and the analyzer, which doesn't
run it, is silent whatever it does. -/
theorem valuer_silent (x : Option Bool) :
    analyze (shelf (.valuer x)) .hasWith 0 "books" 1 true = none ∧
    runtime (shelf (.valuer (some true))) (fun _ => .ok) .hasWith 0 "books" 1 =
      .panic (.notJoined .attachWith 0 "books" .hasMany) ∧
    runtime (shelf (.valuer (some false))) (fun _ => .ok) .hasWith 0 "books" 1 = .other .foreign := by
  rcases x with _ | _ | _ <;> decide

/-- `complete` applies to a world with a type the analyzer doesn't read,
such as a type parameter, at 2: its conditions are on what the call
reads only. -/
theorem complete_applies :
    let w : World := { authorBook [{ name := "books", kind := .hasMany, target := 1 }] with
      seen := fun t => t != 2 }
    w.seen 2 = false ∧ Reads w .hasWith 0 "books" ∧
    runtime w (fun _ => .ok) .hasWith 0 "books" 1 = .panic (.notJoined .attachWith 0 "books" .hasMany) ∧
    analyze w .hasWith 0 "books" 1 true = some (.notJoined .attachWith 0 "books" .hasMany) := by
  intro w
  have hfind : ∀ rel, find (w.model 0).rels "books" = some rel →
      rel = { name := "books", kind := .hasMany, target := 1 } := by
    intro rel h
    simp [w, authorBook, author, find] at h
    exact h.symm
  have hr : Reads w .hasWith 0 "books" := by
    refine ⟨rfl, fun _ rel h => ?_, fun _ rel h _ => ?_⟩
    · rw [hfind rel h]
      intro _
      exact ⟨fun h => by simp [Kind.isThrough] at h, fun _ => by decide⟩
    · rw [hfind rel h]; rfl
  have hrun : runtime w (fun _ => .ok) .hasWith 0 "books" 1 =
      .panic (.notJoined .attachWith 0 "books" .hasMany) := by decide
  exact ⟨rfl, hr, hrun, complete w .hasWith 0 "books" 1 _ hr (by simp [Method.atCreate]) hrun⟩

/-! ## Well-formed worlds

A world the analyzer meets is well-formed: a morph_to relationship's
target is its interface, which the reader gives a Problem, and a join
row has the relationships and name of the model it embeds, which is no
join row. `Main.lean` checks each world of the diff test with
`wellFormedB`, which `ofList_wellFormed` proves enough. -/

def World.WellFormed (w : World) : Prop :=
  (∀ t rel, rel ∈ (w.model t).rels → rel.kind = .morphTo →
    (w.model rel.target).schema.usable = false) ∧
  (∀ t k, (w.model t).schema = .joinRow k →
    (w.model k).schema = .model ∧ (w.model t).rels = (w.model k).rels ∧
      (w.model t).name = (w.model k).name)

theorem find_mem (rels : List Rel) (n : String) (rel : Rel) (h : find rels n = some rel) :
    rel ∈ rels := by
  unfold find at h
  exact List.mem_reverse.mp (List.mem_of_find?_eq_some h)

/-- A through relationship whose first relationship is morph_to: the
framework reads the interface as a model and panics on its Problem, not
in `readOnly`'s words, and the analyzer reports neither. -/
theorem through_morphTo (w : World) (hw : w.WellFormed) (tail : Result) (m : Nat) (n : String)
    (r : Nat) (rKnown : Bool) (rel hop : Rel) (ht : rel.kind.isThrough = true)
    (hh : find (w.model m).rels rel.hop0 = some hop) (hk : hop.kind = .morphTo) :
    checkFound w .relate m n r rKnown rel = (none, false) ∧
    ∀ i h, runtimeFound w tail .relate m n r rel ≠ .panic (.through m n i h) := by
  have hu := hw.1 m hop (find_mem _ _ _ hh) hk
  have hp : rel.kind.parent = false := by
    cases hc : rel.kind <;> simp_all [Kind.isThrough, Kind.parent]
  have hkn : known w hop.target = false := by simp [known, hu]
  refine ⟨by simp [checkFound, hp, ht, hh, hkn], fun i h' => ?_⟩
  simp only [runtimeFound, hp, ht, hh, Bool.false_eq_true, ite_false, ite_true, read]
  cases hs : (w.model hop.target).schema <;> simp_all [Schema.usable]

/-- The model a usable type reads is a model, not a join row. -/
theorem modelOf_model (w : World) (hw : w.WellFormed) (t : Nat)
    (hu : (w.model t).schema.usable = true) : (w.model (modelOf w t)).schema = .model := by
  unfold modelOf
  cases hs : (w.model t).schema with
  | model => simp [hs]
  | joinRow k => exact (hw.2 t k hs).1
  | problem _ => simp [hs, Schema.usable] at hu
  | unread => simp [hs, Schema.usable] at hu

/-- Relate's report of another model names the relationship's model,
never a join row, so its `type` is the model's. -/
theorem wrongModel_names_model (w : World) (hw : w.WellFormed) (v : Via) (m : Nat) (n : String)
    (r : Nat) (rKnown : Bool) (rel : Rel) (a : Nat) (b : String) (want got : Nat) (g : Bool)
    (h : checkFound w v m n r rKnown rel = (some (.wrongModel a b want got), g)) :
    (w.model want).schema = .model := by
  cases v <;> simp only [checkFound] at h
  · split at h <;> simp at h
  · by_cases hp : rel.kind.parent
    · simp [hp] at h
    · simp only [hp, Bool.false_eq_true, ite_false] at h
      by_cases ht : rel.kind.isThrough
      · simp only [ht, ite_true] at h
        split at h
        · simp at h
        · split at h <;> simp at h
      · simp only [ht, Bool.false_eq_true, ite_false] at h
        by_cases hk : (!known w rel.target || !rKnown) = true
        · simp [hk] at h
        · simp only [hk, Bool.false_eq_true, ite_false] at h
          simp only [Bool.or_eq_true, Bool.not_eq_true', not_or, Bool.not_eq_false] at hk
          by_cases hr : r ≠ modelOf w rel.target
          · simp only [hr, ite_true, ne_eq, not_false_eq_true, Prod.mk.injEq, Option.some.injEq,
              Msg.wrongModel.injEq] at h
            rw [← h.1.2.2.1]
            have hu : (w.model rel.target).schema.usable = true := by
              simp only [known, Bool.and_eq_true] at hk; exact hk.1.2
            exact modelOf_model w hw _ hu
          · simp [hr] at h
  · split at h <;> simp at h
  · split at h <;> simp at h

/-- A world of types listed in order, as `Main.lean` reads one. -/
def World.ofList (types : List (Model × Bool)) : World :=
  { model := fun t => (types.getD t default).1, seen := fun t => (types.getD t default).2 }

/-- `World.WellFormed` on the listed types, which `Main.lean` checks. -/
def wellFormedB (types : List (Model × Bool)) : Bool :=
  let w := World.ofList types
  (List.range types.length).all fun t =>
    (w.model t).rels.all (fun rel => rel.kind != .morphTo || !(w.model rel.target).schema.usable) &&
    match (w.model t).schema with
    | .joinRow k => (w.model k).schema == .model && (w.model t).rels == (w.model k).rels &&
        (w.model t).name == (w.model k).name
    | _ => true

theorem ofList_default (types : List (Model × Bool)) (t : Nat) (ht : ¬ t < types.length) :
    (World.ofList types).model t = default := by
  simp [World.ofList, List.getElem?_eq_none (Nat.le_of_not_lt ht)]
  rfl

/-- A world that `wellFormedB` passes is well-formed, beyond the listed
types too. -/
theorem ofList_wellFormed (types : List (Model × Bool)) (h : wellFormedB types = true) :
    (World.ofList types).WellFormed := by
  have hall := List.all_eq_true.mp h
  constructor
  · intro t rel hmem hk
    by_cases ht : t < types.length
    · have := hall t (List.mem_range.mpr ht)
      simp only [Bool.and_eq_true] at this
      have := List.all_eq_true.mp this.1 rel hmem
      simpa [hk] using this
    · rw [ofList_default types t ht] at hmem
      exact absurd hmem (List.not_mem_nil)
  · intro t k hs
    by_cases ht : t < types.length
    · have := hall t (List.mem_range.mpr ht)
      simp only [Bool.and_eq_true, hs] at this
      simp only [beq_iff_eq] at this
      exact ⟨this.2.1.1, this.2.1.2, this.2.2⟩
    · rw [ofList_default types t ht] at hs
      cases hs

/-! ## Chains

A chain such as `ms.Attach("tags", 1).Has("posts", 1, ps)` makes each
method's calls at the call, in order, and Attach's and AttachWith's only
when Create runs. The analyzer checks each method on its own, so a chain
can hold several reports. Each is the panic its method makes when the
program reaches it (`chain_call_sound`). It is the chain's first panic
only when the methods before it return (`chain_sound`): `for_tail_first`
and `has_then_has` show an earlier method that panics first. Attach's
report is what Create would panic with once it's reached. -/

/-- The at-call methods of a chain on M, each with its name and R, in
order. Attach and AttachWith make no call here. -/
def runtimeAtCall (w : World) (tail : Via → Result) (m : Nat) :
    List (Method × String × Nat) → Result
  | [] => .ok
  | (f, n, r) :: cs =>
    if f.atCreate then runtimeAtCall w tail m cs
    else match runtime w tail f m n r with
      | .ok => runtimeAtCall w tail m cs
      | res => res

/-- The chain, then Create, which does `later`: whatever Create and the
Attach and AttachWith calls it makes do. -/
def runtimeChain (w : World) (tail : Via → Result) (m : Nat) (cs : List (Method × String × Nat))
    (later : Result) : Result :=
  match runtimeAtCall w tail m cs with
  | .ok => later
  | res => res

/-- A report on an at-call method of a chain is the panic that method
makes when the chain reaches it: the chain panics with it when the
methods before it return, and otherwise does what the first of them that
doesn't return does. There is no hypothesis on the methods before it. -/
theorem chain_call_sound (w : World) (tail : Via → Result) (m : Nat)
    (pre post : List (Method × String × Nat)) (f : Method) (n : String) (r : Nat) (rKnown : Bool)
    (msg : Msg) (hf : f.atCreate = false) (h : analyze w f m n r rKnown = some msg) :
    runtimeAtCall w tail m (pre ++ (f, n, r) :: post) =
      match runtimeAtCall w tail m pre with
      | .ok => .panic msg
      | res => res := by
  induction pre with
  | nil => simp [runtimeAtCall, hf, sound w tail f m n r rKnown msg h]
  | cons c cs ih =>
    obtain ⟨g, n', r'⟩ := c
    simp only [List.cons_append, runtimeAtCall]
    cases hg : g.atCreate
    · simp only [Bool.false_eq_true, ite_false]
      cases runtime w tail g m n' r' with
      | ok => exact ih
      | panic _ => rfl
      | other => rfl
    · simp only [ite_true]
      exact ih

/-- The at-call methods of a chain return when each does. -/
theorem runtimeAtCall_ok (w : World) (tail : Via → Result) (m : Nat) :
    ∀ cs : List (Method × String × Nat),
      (∀ c ∈ cs, c.1.atCreate = false → runtime w tail c.1 m c.2.1 c.2.2 = .ok) →
      runtimeAtCall w tail m cs = .ok := by
  intro cs
  induction cs with
  | nil => intro _; rfl
  | cons c cs ih =>
    intro h
    obtain ⟨g, n', r'⟩ := c
    simp only [runtimeAtCall]
    have ih' := ih (fun c hc => h c (by simp [hc]))
    cases hg : g.atCreate
    · simp only [Bool.false_eq_true, ite_false]
      rw [h (g, n', r') (by simp) hg]
      exact ih'
    · simp only [ite_true]
      exact ih'

/-- A report on an at-call method of a chain is the chain's first panic,
whatever Create does and wherever the chain's Attach calls are, when the
at-call methods before it return. `hpre` is what makes it the first:
without it a method before it can panic first, as in `for_tail_first`
and `has_then_has`, and the report is then only the panic its method
makes when reached (`chain_call_sound`). -/
theorem chain_sound (w : World) (tail : Via → Result) (m : Nat)
    (pre post : List (Method × String × Nat)) (f : Method) (n : String) (r : Nat) (rKnown : Bool)
    (msg : Msg) (hf : f.atCreate = false)
    (hpre : ∀ c ∈ pre, c.1.atCreate = false → runtime w tail c.1 m c.2.1 c.2.2 = .ok)
    (h : analyze w f m n r rKnown = some msg) (later : Result) :
    runtimeChain w tail m (pre ++ (f, n, r) :: post) later = .panic msg := by
  have hat := chain_call_sound w tail m pre post f n r rKnown msg hf h
  rw [runtimeAtCall_ok w tail m pre hpre] at hat
  simp [runtimeChain, hat]

/-- `For("owner", nil).Has("zzz", …)`: For passes Associated's checks,
so the analyzer is silent on it, and then panics on the nil parent in
its tail (`modelValue`, `factory/factory.go:610-611`), in words the
analyzer doesn't give. The chain panics there. Has is reported, and its
report is the panic Has makes once reached, but not the chain's first.
`relation/chain.go` holds the case. -/
theorem for_tail_first :
    let w := authorBook [{ name := "owner", kind := .belongsTo, target := 1 }]
    analyze w .for_ 0 "owner" 1 true = none ∧
    analyze w .has 0 "zzz" 1 true = some (.noRelation 0 "zzz") ∧
    runtimeAtCall w (fun _ => .other .tail) 0 [(.for_, "owner", 1), (.has, "zzz", 1)] = .other .tail ∧
    runtimeAtCall w (fun _ => .other .tail) 0 [(.has, "zzz", 1)] = .panic (.noRelation 0 "zzz") := by
  decide

/-- `Has("zzz", …).Has("yyy", …)`: both are reported, and the chain
panics on the first. The second is the panic its Has makes once
reached, which it never is. `relation/chain.go` holds the case. -/
theorem has_then_has :
    let w := authorBook [{ name := "books", kind := .hasMany, target := 1 }]
    analyze w .has 0 "zzz" 1 true = some (.noRelation 0 "zzz") ∧
    analyze w .has 0 "yyy" 1 true = some (.noRelation 0 "yyy") ∧
    runtimeAtCall w (fun _ => .ok) 0 [(.has, "zzz", 1), (.has, "yyy", 1)] =
      .panic (.noRelation 0 "zzz") := by
  decide

/-- Attach before Has: both are reported, but the chain panics on Has, at
the call, and never reaches the Create that Attach's report is about. -/
theorem attach_then_has :
    let w := authorBook [{ name := "books", kind := .hasMany, target := 1 }]
    analyze w .attach 0 "books" 1 true = some (.notJoined .attach 0 "books" .hasMany) ∧
    analyze w .has 0 "bookz" 1 true = some (.noRelation 0 "bookz") ∧
    ∀ later, runtimeChain w (fun _ => .ok) 0 [(.attach, "books", 1), (.has, "bookz", 1)] later =
      .panic (.noRelation 0 "bookz") := by
  intro w
  have hat : runtimeAtCall w (fun _ => .ok) 0 [(.attach, "books", 1), (.has, "bookz", 1)] =
      .panic (.noRelation 0 "bookz") := by decide
  exact ⟨by decide, by decide, fun later => by simp [runtimeChain, hat]⟩

end LaravelGoLint.Factory

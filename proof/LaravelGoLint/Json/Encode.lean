/-!
# The walk for what JSON can't hold

The queue stores a job as JSON, with `encoding/json/v2` (`queue/job.go:407`). The
package refuses some types whatever their value: a func, a `time.Duration`, or a
struct with two fields of one name. A job that is certain to hold one fails each
dispatch.

`find` is a port of the analyzer's walk (`find`, `internal/json/encode/encode.go`).
It goes where every value goes: into each field of a struct that no value leaves
out, and into the elements of an array that has some. `Encodes` is what json/v2 does
with a value: it encodes a struct when it encodes each field that it doesn't skip
(`arshal_default.go:1145`), an array, a slice, or a map when it encodes each element
(`:1642`), and a nil pointer, slice, map, or interface without a look at its type.

`sound`: when the walk finds a type, no value encodes, so every dispatch fails.
`complete`: when it finds none, and knows each type, some value encodes, so a report
would be false. `place` says that the type that it names is there, and is refused.

`TestFindAgreesWithLean` holds the analyzer to `find`, and `TestFindAgreesWithJSON`
the analyzer to json/v2, both on generated types. Which types json/v2 refuses, and
which fields it encodes, is no part of the model: the second test holds the
analyzer's answer to json/v2.
-/

namespace LaravelGoLint.Json.Encode

/-- A field that gives a member of the object, with its type and whether a value may
leave it out: it has `omitzero`, or is in a struct that a pointer embeds. The walk
passes over one with a `string` option in the same way, since json/v2 may refuse the
option first. -/
abbrev Field := Nat × Bool

inductive Node where
  /-- A type whose values encode, such as a string. -/
  | leaf
  /-- A type with a marshal method, which may do anything. -/
  | own
  /-- A type that the analyzer can't tell anything of: a type parameter, an
  interface, or a struct with a tag that it doesn't read. -/
  | open_
  /-- A type that json/v2 refuses, whatever the value. -/
  | refused
  /-- A pointer, a slice, or a map. -/
  | wraps (elem : Nat)
  | array (len elem : Nat)
  | struct (fields : List Field)
  deriving DecidableEq

/-- Types are numbers. -/
abbrev World := Nat → Node

inductive Value where
  | scalar
  | nil
  /-- What a pointer, a slice, a map, or an array holds. -/
  | many (values : List Value)
  /-- The fields of a struct, with none for one that is left out. -/
  | struct (fields : List (Option Value))

/-- json/v2 encodes a value of a type. -/
inductive Encodes (w : World) : Nat → Value → Prop where
  | leaf {t} : w t = .leaf → Encodes w t .scalar
  /-- The method of a type may take any value. -/
  | own {t v} : w t = .own → Encodes w t v
  | empty {t u} : w t = .wraps u → Encodes w t .nil
  | full {t u vs} : w t = .wraps u → (∀ v ∈ vs, Encodes w u v) → Encodes w t (.many vs)
  | array {t n u vs} : w t = .array n u → vs.length = n → (∀ v ∈ vs, Encodes w u v) → Encodes w t (.many vs)
  | struct {t fs vs} : w t = .struct fs → vs.length = fs.length →
      (∀ p ∈ fs.zip vs, p.2 = none → p.1.2 = true) →
      (∀ p ∈ fs.zip vs, ∀ v, p.2 = some v → Encodes w p.1.1 v) → Encodes w t (.struct vs)

inductive Outcome where
  /-- The walk finds nothing. -/
  | clean
  /-- The refused type, and the way to it: the places of the fields, and 0 for an
  array's first element. -/
  | found (path : List Nat) (t : Nat)
  /-- The walk isn't over yet. -/
  | stuck
  deriving DecidableEq

def Outcome.under (k : Nat) : Outcome → Outcome
  | .found path t => .found (k :: path) t
  | o => o

/-- The first outcome that isn't clean. -/
def first : List Outcome → Outcome
  | [] => .clean
  | .clean :: rest => first rest
  | o :: _ => o

/-- The analyzer's walk, for `n` steps. Go's needs no limit, since a type can hold
itself only behind a pointer, a slice, or a map. -/
def find (w : World) : Nat → Nat → Outcome
  | 0, _ => .stuck
  | n + 1, t =>
    match w t with
    | .leaf | .own | .open_ | .wraps _ => .clean
    | .refused => .found [] t
    | .array len u => if len = 0 then .clean else (find w n u).under 0
    | .struct fields => first (fields.mapIdx fun k f => if f.2 then .clean else (find w n f.1).under k)

/-- `w'` is `w` with something in the place of each type that isn't known. -/
def Fills (w w' : World) : Prop := ∀ t, w t ≠ .open_ → w' t = w t

theorem under_found {o : Outcome} {k : Nat} {p : List Nat} {u : Nat} (h : o.under k = .found p u) :
    ∃ q, p = k :: q ∧ o = .found q u := by
  cases o with
  | found q t => simp only [Outcome.under, Outcome.found.injEq] at h; exact ⟨q, h.1.symm, by rw [h.2]⟩
  | clean => simp [Outcome.under] at h
  | stuck => simp [Outcome.under] at h

theorem under_clean {o : Outcome} {k : Nat} (h : o.under k = .clean) : o = .clean := by
  cases o <;> simp_all [Outcome.under]

theorem first_found {os : List Outcome} {p : List Nat} {u : Nat} (h : first os = .found p u) :
    .found p u ∈ os := by
  induction os with
  | nil => simp [first] at h
  | cons o rest ih =>
    cases o with
    | clean => exact List.mem_cons_of_mem _ (ih h)
    | found q t => simp only [first] at h; simp [h]
    | stuck => simp [first] at h

theorem first_clean {os : List Outcome} (h : first os = .clean) : ∀ o ∈ os, o = .clean := by
  induction os with
  | nil => simp
  | cons o rest ih =>
    cases o with
    | clean =>
      intro o ho
      rcases List.mem_cons.mp ho with rfl | ho
      · rfl
      · exact ih h o ho
    | found q t => simp [first] at h
    | stuck => simp [first] at h

/-- What a walk that finds a type in a struct went through. -/
theorem struct_found {w : World} {n t : Nat} {fields : List Field} {p : List Nat} {u : Nat}
    (hs : w t = .struct fields) (h : find w (n + 1) t = .found p u) :
    ∃ k q, ∃ hk : k < fields.length, p = k :: q ∧ fields[k].2 = false ∧ find w n fields[k].1 = .found q u := by
  simp only [find, hs] at h
  obtain ⟨k, hk, hf⟩ := List.mem_mapIdx.mp (first_found h)
  cases hb : fields[k].2 with
  | true => simp [hb] at hf
  | false =>
    simp only [hb, Bool.false_eq_true, ite_false] at hf
    obtain ⟨q, hp, hq⟩ := under_found hf
    exact ⟨k, q, hk, hp, hb, hq⟩

/-- A report means that no value of the type encodes. This holds for whatever types
take the places of those that aren't known. -/
theorem sound {w w' : World} (hw : Fills w w') : ∀ {n t p u},
    find w n t = .found p u → ∀ v, ¬ Encodes w' t v := by
  intro n
  induction n with
  | zero => intro t p u h; simp [find] at h
  | succ n ih =>
    intro t p u h v hv
    by_cases ho : w t = .open_
    · simp [find, ho] at h
    have ht := hw t ho
    cases hn : w t with
    | open_ => exact ho hn
    | leaf => simp [find, hn] at h
    | own => simp [find, hn] at h
    | wraps e => simp [find, hn] at h
    | refused => rw [hn] at ht; cases hv <;> simp_all
    | array len e =>
      rw [hn] at ht
      by_cases hl : len = 0
      · simp [find, hn, hl] at h
      simp only [find, hn, hl, ite_false] at h
      obtain ⟨q, _, hq⟩ := under_found h
      cases hv with
      | array h' hlen all =>
        rw [ht] at h'
        cases h'
        match hvs : ‹List Value› with
        | [] => subst hvs; exact hl hlen.symm
        | x :: rest => subst hvs; exact ih hq x (all x List.mem_cons_self)
      | leaf h' => simp_all
      | own h' => simp_all
      | empty h' => simp_all
      | full h' => simp_all
      | struct h' => simp_all
    | struct fields =>
      rw [hn] at ht
      obtain ⟨k, q, hk, _, hb, hq⟩ := struct_found hn h
      cases hv with
      | struct h' hlen skipped each =>
        rw [ht] at h'
        cases h'
        rename_i vs
        have hk' : k < vs.length := hlen ▸ hk
        have hm : (fields[k], vs[k]) ∈ fields.zip vs := by
          have hz : k < (fields.zip vs).length := by simp [List.length_zip]; omega
          have := List.getElem_mem hz
          rwa [List.getElem_zip] at this
        cases hx : vs[k] with
        | none => have := skipped _ hm hx; simp [hb] at this
        | some x => exact ih hq x (each _ hm x hx)
      | leaf h' => simp_all
      | own h' => simp_all
      | empty h' => simp_all
      | full h' => simp_all
      | array h' => simp_all

/-- A value for each field of a struct: none for one that may be left out, and one
that encodes for the others. -/
theorem fill {w : World} : ∀ fields : List Field,
    (∀ f ∈ fields, f.2 = false → ∃ v, Encodes w f.1 v) →
    ∃ vs : List (Option Value), vs.length = fields.length ∧
      (∀ p ∈ fields.zip vs, p.2 = none → p.1.2 = true) ∧
      (∀ p ∈ fields.zip vs, ∀ v, p.2 = some v → Encodes w p.1.1 v) := by
  intro fields
  induction fields with
  | nil => intro _; exact ⟨[], rfl, by simp, by simp⟩
  | cons f rest ih =>
    intro h
    obtain ⟨vs, hl, hs, he⟩ := ih fun g hg => h g (List.mem_cons_of_mem _ hg)
    cases hb : f.2 with
    | true =>
      refine ⟨none :: vs, by simp [hl], ?_, ?_⟩
      · intro p hp; rcases List.mem_cons.mp hp with rfl | hp
        · intro _; exact hb
        · exact hs p hp
      · intro p hp; rcases List.mem_cons.mp hp with rfl | hp
        · intro v hv; simp at hv
        · exact he p hp
    | false =>
      obtain ⟨x, hx⟩ := h f List.mem_cons_self hb
      refine ⟨some x :: vs, by simp [hl], ?_, ?_⟩
      · intro p hp; rcases List.mem_cons.mp hp with rfl | hp
        · intro hv; simp at hv
        · exact hs p hp
      · intro p hp; rcases List.mem_cons.mp hp with rfl | hp
        · intro v hv; simp only [Option.some.injEq] at hv; exact hv ▸ hx
        · exact he p hp

/-- When the walk ends without a report, and each type is known, some value encodes:
the zero value, but for what a method does. So the analyzer misses no type that never
encodes, but for one behind a type that it doesn't know. -/
theorem complete {w : World} (known : ∀ t, w t ≠ .open_) : ∀ {n t},
    find w n t = .clean → ∃ v, Encodes w t v := by
  intro n
  induction n with
  | zero => intro t h; simp [find] at h
  | succ n ih =>
    intro t h
    cases hn : w t with
    | open_ => exact absurd hn (known t)
    | leaf => exact ⟨_, .leaf hn⟩
    | own => exact ⟨.nil, .own hn⟩
    | wraps e => exact ⟨_, .empty hn⟩
    | refused => simp [find, hn] at h
    | array len e =>
      by_cases hl : len = 0
      · exact ⟨.many [], .array hn hl.symm (by simp)⟩
      simp only [find, hn, hl, ite_false] at h
      obtain ⟨x, hx⟩ := ih (under_clean h)
      exact ⟨.many (List.replicate len x), .array hn (by simp) fun v hv => (List.eq_of_mem_replicate hv) ▸ hx⟩
    | struct fields =>
      simp only [find, hn] at h
      have all := first_clean h
      obtain ⟨vs, hl, hs, he⟩ := fill (w := w) fields fun f hf hb => by
        obtain ⟨k, hk, rfl⟩ := List.getElem_of_mem hf
        have := all _ (List.mem_mapIdx.mpr ⟨k, hk, rfl⟩)
        simp only [hb, Bool.false_eq_true, ite_false] at this
        exact ih (under_clean this)
      exact ⟨.struct vs, .struct hn hl hs he⟩

/-- The type at the end of a way into a type. -/
def follow (w : World) (t : Nat) : List Nat → Option Nat
  | [] => some t
  | k :: rest =>
    match w t with
    | .array _ u => follow w u rest
    | .struct fields => fields[k]?.bind fun f => follow w f.1 rest
    | _ => none

/-- The type that a report names is where the report says, and json/v2 refuses it. -/
theorem place {w : World} : ∀ {n t p u}, find w n t = .found p u → follow w t p = some u ∧ w u = .refused := by
  intro n
  induction n with
  | zero => intro t p u h; simp [find] at h
  | succ n ih =>
    intro t p u h
    cases hn : w t with
    | open_ => simp [find, hn] at h
    | leaf => simp [find, hn] at h
    | own => simp [find, hn] at h
    | wraps e => simp [find, hn] at h
    | refused =>
      simp only [find, hn, Outcome.found.injEq] at h
      obtain ⟨rfl, rfl⟩ := h
      exact ⟨rfl, hn⟩
    | array len e =>
      by_cases hl : len = 0
      · simp [find, hn, hl] at h
      simp only [find, hn, hl, ite_false] at h
      obtain ⟨q, rfl, hq⟩ := under_found h
      simpa only [follow, hn] using ih hq
    | struct fields =>
      obtain ⟨k, q, hk, rfl, _, hq⟩ := struct_found hn h
      simpa only [follow, hn, List.getElem?_eq_getElem hk, Option.bind_some] using ih hq

/-! ## Each guard is needed

A func behind each kind of type that a value may do without. The walk finds nothing,
and a value encodes, so a report would be false. -/

/-- `struct{ F func() }`, whose field may be left out when `skips`. -/
def one (skips : Bool) : World
  | 0 => .struct [(1, skips)]
  | 1 => .refused
  | _ => .leaf

theorem skip_needed : find (one true) 9 0 = .clean ∧ (∃ v, Encodes (one true) 0 v) ∧
    find (one false) 9 0 = .found [0] 1 := by
  refine ⟨by decide, ⟨.struct [none], .struct rfl rfl ?_ ?_⟩, by decide⟩ <;> simp

/-- `[n]func()`. -/
def row (n : Nat) : World
  | 0 => .array n 1
  | 1 => .refused
  | _ => .leaf

theorem empty_needed : find (row 0) 9 0 = .clean ∧ (∃ v, Encodes (row 0) 0 v) ∧
    find (row 2) 9 0 = .found [0] 1 :=
  ⟨by decide, ⟨.many [], .array rfl rfl (by simp)⟩, by decide⟩

/-- `*func()`. -/
def behind : World
  | 0 => .wraps 1
  | 1 => .refused
  | _ => .leaf

theorem nil_needed : find behind 9 0 = .clean ∧ (∃ v, Encodes behind 0 v) ∧
    ¬ ∃ v, Encodes behind 0 (.many [v]) := by
  refine ⟨by decide, ⟨.nil, .empty rfl⟩, ?_⟩
  rintro ⟨v, hv⟩
  have never : ∀ v, ¬ Encodes behind 1 v := sound (w := behind) (n := 1) (p := []) (u := 1) (fun _ _ => rfl) (by decide)
  cases hv with
  | full h all => cases h; exact never v (all v List.mem_cons_self)
  | own h => simp [behind] at h
  | array h => simp [behind] at h

/-- `struct{ Value T; Waits [2]struct{ Wait time.Duration } }`. -/
def generic : World
  | 0 => .struct [(1, false), (2, false)]
  | 1 => .open_
  | 2 => .array 2 3
  | 3 => .struct [(4, false)]
  | 4 => .refused
  | _ => .leaf

/-- The hypotheses of `sound` can be met, by a type with a type parameter: with a
string in its place, no value encodes. -/
theorem sound_witness : ∀ v, ¬ Encodes (fun t => if t = 1 then .leaf else generic t) 0 v :=
  sound (w := generic) (n := 9) (p := [1, 0, 0]) (u := 4)
    (fun t h => by by_cases ht : t = 1 <;> simp_all [generic]) (by decide)

end LaravelGoLint.Json.Encode

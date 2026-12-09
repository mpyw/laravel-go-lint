import LaravelGoLint.Path
import LaravelGoLint.Name

/-!
# The fix for a relationship path

When `check.go`'s `relation` finds no relationship by a segment of a
dotted path, it reports the segment, and `reportName` lets `nearest` pick
one of the names `fixable` gives: every relationship of that model for the
last segment, and only those that aren't `morph_to` before it. The message
still lists every relationship; this file models only the candidates. The
fix puts the chosen name in place of the segment. When a `morph_to`
relationship isn't the last segment, `relation` reports that instead, with
no fix.

This file ports the walk, with the index of the segment each report is at,
and proves what the fix promises: the walk gets strictly past the fixed
segment, the segments before it don't change, and fixing again and again
ends within as many rounds as the path has segments.

A path is a list of segments. The Go code splits the string at `.`, and
no segment holds a `.`: a relationship's name is the snake case of a Go
field's name, which has only letters, digits and `_`. So splitting the
joined path gives the same segments back, and the list is the whole path.
-/

namespace LaravelGoLint.Fix

open LaravelGoLint.Path

/-- What `relation` does with a path. -/
inductive Walk where
  /-- No report: the path is fine, or the walk reached a model it can't
  read. -/
  | silent
  /-- No relationship by segment `i`, with the names a fix may put in, of
  the relationships of the model the segment is looked up in
  (`fixable`). -/
  | missing (i : Nat) (segment : String) (names : List String)
  /-- Segment `i` is a `morph_to` relationship, and segments follow it. -/
  | morphPast (i : Nat)
  deriving DecidableEq, Repr

/-- The segment a report is at. -/
def Walk.index : Walk → Option Nat
  | .silent => none
  | .missing i _ _ => some i
  | .morphPast i => some i

/-- `check.go`'s `fixable`: the names of `rels` that a fix may put in a
segment. Before the last segment, a `morph_to` relationship can't be one. -/
def fixable (rels : List Rel) (last : Bool) : List String :=
  (rels.filter (fun r => last || r.kind != .morphTo)).map (·.name)

/-- `relation`'s loop, from segment `k` on, at model `m`. -/
def walkFrom (w : World) (known : Nat → Bool) (k m : Nat) : List String → Walk
  | [] => .silent
  | s :: rest =>
    match find (w m) s with
    | none => .missing k s (fixable (w m) rest.isEmpty)
    | some r =>
      if r.kind = .morphTo then
        if rest = [] then .silent else .morphPast k
      else if known r.target then walkFrom w known (k + 1) r.target rest
      else .silent

/-- `check.go`'s `relation` on a path from model `m`. -/
def walk (w : World) (known : Nat → Bool) (m : Nat) (p : List String) : Walk :=
  walkFrom w known 0 m p

/-- The fix: segment `i` replaced by `n`. -/
def fix (p : List String) (i : Nat) (n : String) : List String := p.set i n

/-- One round of `-fix`: put the chosen name in place of the missing
segment, when the chooser has one. `choose` stands for `nearest`. -/
def round (w : World) (known : Nat → Bool) (m : Nat)
    (choose : String → List String → Option String) (p : List String) : List String :=
  match walk w known m p with
  | .missing i s names =>
    match choose s names with
    | some n => fix p i n
    | none => p
  | _ => p

/-- `k` rounds of `-fix`. -/
def rounds (w : World) (known : Nat → Bool) (m : Nat)
    (choose : String → List String → Option String) : Nat → List String → List String
  | 0, p => p
  | k + 1, p => round w known m choose (rounds w known m choose k p)

/-- The walk is past segment `i`: no missing segment at or before `i`, and
no `morph_to` report before `i`. -/
def Past (i : Nat) : Walk → Prop
  | .silent => True
  | .missing j _ _ => i < j
  | .morphPast j => i ≤ j

/-- The port reports exactly the paths `Path.analyze` reports, so
`Path.sound` covers it. -/
theorem walkFrom_silent_iff (w : World) (known : Nat → Bool) :
    ∀ (k m : Nat) (p : List String), walkFrom w known k m p = .silent ↔ analyze w known m p = .silent := by
  intro k m p
  induction p generalizing k m with
  | nil => simp [walkFrom, analyze]
  | cons s rest ih =>
    simp only [walkFrom, analyze]
    cases find (w m) s with
    | none => simp
    | some r =>
      simp only
      by_cases hk : r.kind = .morphTo
      · by_cases hr : rest = [] <;> simp [hk, hr]
      · simp only [hk, ite_false]
        cases known r.target
        · simp
        · simp only [ite_true]; exact ih (k + 1) r.target

/-- Each report of the walk is at a segment from `k` on. -/
theorem walkFrom_index_ge (w : World) (known : Nat → Bool) :
    ∀ (k m : Nat) (p : List String) (j : Nat), (walkFrom w known k m p).index = some j → k ≤ j := by
  intro k m p
  induction p generalizing k m with
  | nil => simp [walkFrom, Walk.index]
  | cons s rest ih =>
    intro j
    simp only [walkFrom]
    cases find (w m) s with
    | none => simp [Walk.index]; omega
    | some r =>
      simp only
      by_cases hk : r.kind = .morphTo
      · by_cases hr : rest = [] <;> simp [hk, hr, Walk.index]; omega
      · simp only [hk, ite_false]
        cases known r.target
        · simp [Walk.index]
        · simp only [ite_true]; intro h; have := ih (k + 1) r.target j h; omega

/-- Each report of the walk is at a segment of the path. -/
theorem walkFrom_index_lt (w : World) (known : Nat → Bool) :
    ∀ (k m : Nat) (p : List String) (j : Nat), (walkFrom w known k m p).index = some j → j < k + p.length := by
  intro k m p
  induction p generalizing k m with
  | nil => simp [walkFrom, Walk.index]
  | cons s rest ih =>
    intro j
    simp only [walkFrom, List.length_cons]
    cases find (w m) s with
    | none => simp [Walk.index]; omega
    | some r =>
      simp only
      by_cases hk : r.kind = .morphTo
      · by_cases hr : rest = [] <;> simp [hk, hr, Walk.index]; omega
      · simp only [hk, ite_false]
        cases known r.target
        · simp [Walk.index]
        · simp only [ite_true]; intro h; have := ih (k + 1) r.target j h; omega

/-- A name among a model's relationship names finds a relationship. -/
theorem find_of_mem (rels : List Rel) (n : String) (h : n ∈ rels.map (·.name)) :
    ∃ r, find rels n = some r := by
  cases hf : find rels n with
  | some r => exact ⟨r, rfl⟩
  | none =>
    obtain ⟨r, hr, rfl⟩ := List.mem_map.mp h
    have := List.find?_eq_none.mp hf r hr
    simp at this

/-- A name `fixable` gives is the name of one of the relationships, and of
one that isn't `morph_to` unless the segment is the last. -/
theorem mem_fixable {rels : List Rel} {last : Bool} {n : String} (h : n ∈ fixable rels last) :
    ∃ r ∈ rels, r.name = n ∧ (last = true ∨ r.kind ≠ .morphTo) := by
  simp only [fixable, List.mem_map, List.mem_filter] at h
  obtain ⟨r, ⟨hr, hk⟩, rfl⟩ := h
  refine ⟨r, hr, rfl, ?_⟩
  cases last <;> simp_all

/-- Every model's relationship names are distinct. The Go code doesn't
check this: two fields whose names have the same snake case would break it
(`fix_strict_needs_distinct`). -/
def Distinct (w : World) : Prop := ∀ m, ((w m).map (·.name)).Nodup

/-- With distinct names, a relationship is the one found by its name. -/
theorem find_of_nodup : ∀ (rels : List Rel) (r : Rel),
    (rels.map (·.name)).Nodup → r ∈ rels → find rels r.name = some r := by
  intro rels r
  induction rels with
  | nil => simp
  | cons x xs ih =>
    intro hnd hr
    simp only [List.map_cons, List.nodup_cons, List.mem_map] at hnd
    simp only [find, List.find?_cons] at ih ⊢
    rcases List.mem_cons.mp hr with rfl | hr
    · simp
    · have hne : (x.name == r.name) = false := by
        simp only [beq_eq_false_iff_ne]
        intro e; exact hnd.1 ⟨r, hr, e.symm⟩
      rw [hne]; exact ih hnd.2 hr

/-- (X1), from segment `k` on: the walk gets past segment `k + i`, and with
distinct names it doesn't stop at it. -/
theorem walkFrom_fix_past (w : World) (known : Nat → Bool) :
    ∀ (k m : Nat) (p : List String) (i : Nat) (s : String) (names : List String) (n : String),
      walkFrom w known k m p = .missing (k + i) s names → n ∈ names →
        Past (k + i) (walkFrom w known k m (fix p i n)) ∧
          (Distinct w → walkFrom w known k m (fix p i n) ≠ .morphPast (k + i)) := by
  intro k m p
  induction p generalizing k m with
  | nil => intro i s names n h; simp [walkFrom] at h
  | cons t rest ih =>
    intro i s names n h hn
    cases i with
    | zero =>
      simp only [fix, List.set_cons_zero, walkFrom, Nat.add_zero] at h ⊢
      cases hf : find (w m) t with
      | none =>
        rw [hf] at h
        simp only [Walk.missing.injEq] at h
        obtain ⟨_, _, rfl⟩ := h
        obtain ⟨r', hr', hname, hlast⟩ := mem_fixable hn
        obtain ⟨r, hr⟩ := find_of_mem (w m) n (List.mem_map.mpr ⟨r', hr', hname⟩)
        rw [hr]
        simp only
        by_cases hk : r.kind = .morphTo
        · by_cases hrest : rest = []
          · simp [hk, hrest, Past]
          · refine ⟨by simp [hk, hrest, Past], fun hd => ?_⟩
            have hk' : r'.kind ≠ .morphTo := by
              rcases hlast with e | e
              · simp [hrest] at e
              · exact e
            have := find_of_nodup (w m) r' (hd m) hr'
            rw [hname, hr] at this
            cases this
            exact absurd hk hk'
        · simp only [hk, ite_false]
          cases hkn : known r.target
          · simp [Past]
          · simp only [ite_true]
            cases hw : walkFrom w known (k + 1) r.target rest with
            | silent => simp [Past]
            | missing j _ _ =>
              have := walkFrom_index_ge w known (k + 1) r.target rest j (by simp [hw, Walk.index])
              simp [Past]; omega
            | morphPast j =>
              have := walkFrom_index_ge w known (k + 1) r.target rest j (by simp [hw, Walk.index])
              simp [Past]; omega
      | some r =>
        rw [hf] at h
        simp only at h
        by_cases hk : r.kind = .morphTo
        · by_cases hrest : rest = [] <;> simp [hk, hrest] at h
        · simp only [hk, ite_false] at h
          cases hkn : known r.target
          · simp [hkn] at h
          · simp only [hkn, ite_true] at h
            have := walkFrom_index_ge w known (k + 1) r.target rest k (by simp [h, Walk.index])
            omega
    | succ i =>
      simp only [fix, List.set_cons_succ, walkFrom] at h ⊢
      cases hf : find (w m) t with
      | none => rw [hf] at h; simp at h <;> omega
      | some r =>
        rw [hf] at h
        simp only at h ⊢
        by_cases hk : r.kind = .morphTo
        · by_cases hrest : rest = [] <;> simp [hk, hrest] at h
        · simp only [hk, ite_false] at h ⊢
          cases hkn : known r.target
          · simp [hkn] at h
          · simp only [hkn, ite_true] at h ⊢
            have h' : walkFrom w known (k + 1) r.target rest = .missing ((k + 1) + i) s names := by
              rw [h]; congr 1; omega
            have := ih (k + 1) r.target i s names n h' hn
            have e : k + (i + 1) = (k + 1) + i := by omega
            rw [e]; exact this

/-- (X1) After the fix, the walk gets past the fixed segment: it reports
no missing segment at or before `i`. This holds for any names; that the
walk doesn't stop at `i` itself needs distinct names (`fix_not_morph_to`). -/
theorem fix_past (w : World) (known : Nat → Bool) (m : Nat) (p : List String) (i : Nat)
    (s : String) (names : List String) (n : String)
    (h : walk w known m p = .missing i s names) (hn : n ∈ names) :
    Past i (walk w known m (fix p i n)) := by
  have := walkFrom_fix_past w known 0 m p i s names n (by simpa [walk] using h) hn
  simpa [walk] using this.1

/-- (X1) The fix never lands on a `morph_to` relationship that has segments
after it: since `fixable` leaves `morph_to` names out before the last
segment, the walk of the fixed path never reports a `morph_to`-past at the
fixed segment `i`. It needs distinct names: with two relationships by one
name, `find` can take a `morph_to` one that `fixable` didn't offer
(`fix_strict_needs_distinct`). -/
theorem fix_not_morph_to (w : World) (known : Nat → Bool) (hd : Distinct w) (m : Nat)
    (p : List String) (i : Nat) (s : String) (names : List String) (n : String)
    (h : walk w known m p = .missing i s names) (hn : n ∈ names) :
    walk w known m (fix p i n) ≠ .morphPast i := by
  have := walkFrom_fix_past w known 0 m p i s names n (by simpa [walk] using h) hn
  simpa [walk] using this.2 hd

/-- (X1) Strict progress: after the fix, the walk is silent, or reports at a
segment after `i`, missing or `morph_to`-past. -/
theorem fix_strict (w : World) (known : Nat → Bool) (hd : Distinct w) (m : Nat)
    (p : List String) (i : Nat) (s : String) (names : List String) (n : String)
    (h : walk w known m p = .missing i s names) (hn : n ∈ names) :
    ∀ j, (walk w known m (fix p i n)).index = some j → i < j := by
  intro j hj
  have hpast := fix_past w known m p i s names n h hn
  have hnot := fix_not_morph_to w known hd m p i s names n h hn
  revert hpast hnot hj
  cases walk w known m (fix p i n) with
  | silent => simp [Walk.index]
  | missing j' _ _ => simp only [Walk.index, Past, Option.some.injEq]; intro e _ hp; omega
  | morphPast j' =>
    simp only [Walk.index, Past, Option.some.injEq, ne_eq, Walk.morphPast.injEq]
    intro e hne hp; omega

/-- The walk before a missing segment passes every segment, from `k` on. -/
theorem walkFrom_take_silent (w : World) (known : Nat → Bool) :
    ∀ (k m : Nat) (p : List String) (i : Nat) (s : String) (names : List String),
      walkFrom w known k m p = .missing (k + i) s names → walkFrom w known k m (p.take i) = .silent := by
  intro k m p
  induction p generalizing k m with
  | nil => intro i s names h; simp [walkFrom] at h
  | cons t rest ih =>
    intro i s names h
    cases i with
    | zero => simp [walkFrom]
    | succ i =>
      simp only [List.take_succ_cons, walkFrom] at h ⊢
      cases hf : find (w m) t with
      | none => rw [hf] at h; simp at h <;> omega
      | some r =>
        rw [hf] at h
        simp only at h ⊢
        by_cases hk : r.kind = .morphTo
        · by_cases hrest : rest = [] <;> simp [hk, hrest] at h
        · simp only [hk, ite_false] at h ⊢
          cases hkn : known r.target
          · simp [hkn] at h
          · simp only [hkn, ite_true] at h ⊢
            exact ih (k + 1) r.target i s names (by rw [h]; congr 1; omega)

/-- (X2) The fix leaves the segments before `i` as they are, and the walk
over them is the same: it passes all of them, before the fix and after. -/
theorem fix_prefix (w : World) (known : Nat → Bool) (m : Nat) (p : List String) (i : Nat)
    (s : String) (names : List String) (n : String) (h : walk w known m p = .missing i s names) :
    (fix p i n).take i = p.take i ∧
      walk w known m ((fix p i n).take i) = walk w known m (p.take i) ∧
      walk w known m (p.take i) = .silent := by
  have ht : (fix p i n).take i = p.take i := by
    simp only [fix, List.take_set]
    exact List.set_eq_of_length_le (by simp; omega)
  refine ⟨ht, by rw [ht], ?_⟩
  exact walkFrom_take_silent w known 0 m p i s names (by simpa [walk] using h)

/-- How far the walk got: the missing segment's index, or the path's
length when no segment is missing. -/
def progress (w : World) (known : Nat → Bool) (m : Nat) (p : List String) : Nat :=
  match walk w known m p with
  | .missing i _ _ => i
  | _ => p.length

/-- The chooser had nothing to put in: no missing segment, or none of the
model's names is near it. -/
def Done (w : World) (known : Nat → Bool) (m : Nat)
    (choose : String → List String → Option String) (p : List String) : Prop :=
  ∀ i s names, walk w known m p = .missing i s names → choose s names = none

theorem round_length (w : World) (known : Nat → Bool) (m : Nat)
    (choose : String → List String → Option String) (p : List String) :
    (round w known m choose p).length = p.length := by
  unfold round
  split
  · split
    · simp [fix]
    · rfl
  · rfl

theorem round_done (w : World) (known : Nat → Bool) (m : Nat)
    (choose : String → List String → Option String) (p : List String)
    (h : Done w known m choose p) : round w known m choose p = p := by
  unfold round
  split
  · next i s names hw => rw [h i s names hw]
  · rfl

/-- A round that puts a name in makes progress. -/
theorem round_progress (w : World) (known : Nat → Bool) (m : Nat)
    (choose : String → List String → Option String)
    (hchoose : ∀ s names n, choose s names = some n → n ∈ names) (p : List String)
    (i : Nat) (s : String) (names : List String) (n : String)
    (hw : walk w known m p = .missing i s names) (hc : choose s names = some n) :
    round w known m choose p = fix p i n ∧ i < progress w known m (fix p i n) := by
  refine ⟨by simp [round, hw, hc], ?_⟩
  have hpast := fix_past w known m p i s names n hw (hchoose s names n hc)
  have hlt : i < p.length := by
    have := walkFrom_index_lt w known 0 m p i (by simp [walk] at hw; simp [hw, Walk.index])
    omega
  unfold progress
  split
  · next j _ _ hj => rw [hj] at hpast; exact hpast
  · simp [fix]; exact hlt

/-- After `k` rounds, the chooser is done, or the walk got to segment `k`
or past it. -/
theorem rounds_progress (w : World) (known : Nat → Bool) (m : Nat)
    (choose : String → List String → Option String)
    (hchoose : ∀ s names n, choose s names = some n → n ∈ names) (p : List String) :
    ∀ k, Done w known m choose (rounds w known m choose k p) ∨
      k ≤ progress w known m (rounds w known m choose k p) := by
  intro k
  induction k with
  | zero => right; exact Nat.zero_le _
  | succ k ih =>
    simp only [rounds]
    generalize hq : rounds w known m choose k p = q at ih
    by_cases hd : Done w known m choose q
    · left; rw [round_done w known m choose q hd]; exact hd
    · right
      rcases ih with ih | ih
      · exact absurd ih hd
      · simp only [Done, Classical.not_forall] at hd
        obtain ⟨i, s, names, hw, hc⟩ := hd
        cases hcs : choose s names with
        | none => exact absurd hcs hc
        | some n =>
          obtain ⟨hr, hp⟩ := round_progress w known m choose hchoose q i s names n hw hcs
          have : progress w known m q = i := by simp [progress, hw]
          rw [hr]; omega

/-- (X3) Fixing until done ends within as many rounds as the path has
segments: then a round changes nothing, and no missing segment is left
that the chooser has a name for. -/
theorem converges (w : World) (known : Nat → Bool) (m : Nat)
    (choose : String → List String → Option String)
    (hchoose : ∀ s names n, choose s names = some n → n ∈ names) (p : List String) :
    Done w known m choose (rounds w known m choose p.length p) ∧
      round w known m choose (rounds w known m choose p.length p) =
        rounds w known m choose p.length p := by
  have hlen : ∀ k, (rounds w known m choose k p).length = p.length := by
    intro k
    induction k with
    | zero => rfl
    | succ k ih => simp only [rounds]; rw [round_length, ih]
  have hdone : Done w known m choose (rounds w known m choose p.length p) := by
    rcases rounds_progress w known m choose hchoose p p.length with h | h
    · exact h
    · intro i s names hw
      have hi : progress w known m (rounds w known m choose p.length p) = i := by
        simp [progress, hw]
      have := walkFrom_index_lt w known 0 m (rounds w known m choose p.length p) i
        (by simp [walk] at hw; simp [hw, Walk.index])
      rw [hlen] at this
      omega
  exact ⟨hdone, round_done w known m choose _ hdone⟩

/-- Every name `nearest`'s loop keeps is the start's or one of the names. -/
theorem foldl_step_best (name : String) :
    ∀ (names : List String) (b : Name.Best),
      (names.foldl (Name.step name) b).best = b.best ∨ (names.foldl (Name.step name) b).best ∈ names := by
  intro names
  induction names with
  | nil => intro b; left; rfl
  | cons x xs ih =>
    intro b
    simp only [List.foldl_cons]
    have hstep : (Name.step name b x).best = x ∨ (Name.step name b x).best = b.best := by
      unfold Name.step
      dsimp only
      split
      · left; rfl
      · split
        · right; rfl
        · right; rfl
    rcases ih (Name.step name b x) with h | h
    · rcases hstep with h' | h'
      · right; rw [h, h']; exact List.mem_cons_self
      · left; rw [h, h']
    · right; exact List.mem_cons_of_mem x h

/-- `nearest` picks one of the names, so it is a chooser `converges`
takes. -/
theorem nearest_mem (name : String) (names : List String) (n : String)
    (h : Name.nearest name names = some n) : n ∈ names := by
  unfold Name.nearest at h
  simp only at h
  split at h
  · cases h
  · next hne =>
    cases h
    rcases foldl_step_best name names ⟨"", 0, false⟩ with h | h
    · exact absurd (Or.inl h) hne
    · exact h

/-- (X3) for `-fix` as `check.go` makes it, with `nearest` choosing. -/
theorem converges_nearest (w : World) (known : Nat → Bool) (m : Nat) (p : List String) :
    Done w known m Name.nearest (rounds w known m Name.nearest p.length p) :=
  (converges w known m Name.nearest nearest_mem p).1

/-- `morph_to`-past, from segment `k` on. -/
theorem walkFrom_morphPast (w : World) (known : Nat → Bool) :
    ∀ (k m : Nat) (p q : List String) (i : Nat),
      walkFrom w known k m p = .morphPast (k + i) → q.take (i + 1) = p.take (i + 1) →
        i + 1 < q.length → walkFrom w known k m q = .morphPast (k + i) := by
  intro k m p
  induction p generalizing k m with
  | nil => intro q i h; simp [walkFrom] at h
  | cons t rest ih =>
    intro q i h hq hlen
    match q with
    | [] => simp at hlen
    | u :: qs =>
      simp only [List.take_succ_cons, List.cons.injEq] at hq
      obtain ⟨rfl, hq⟩ := hq
      simp only [List.length_cons] at hlen
      simp only [walkFrom] at h ⊢
      cases hf : find (w m) u with
      | none => rw [hf] at h; simp at h
      | some r =>
        rw [hf] at h
        simp only at h ⊢
        by_cases hk : r.kind = .morphTo
        · by_cases hrest : rest = [] <;> simp [hk, hrest] at h
          have hi : i = 0 := by omega
          subst hi
          have : qs ≠ [] := by intro e; subst e; simp at hlen
          simp [hk, this]
        · simp only [hk, ite_false] at h ⊢
          cases hkn : known r.target
          · simp [hkn] at h
          · simp only [hkn, ite_true] at h ⊢
            cases i with
            | zero =>
              have := walkFrom_index_ge w known (k + 1) r.target rest k (by simp [h, Walk.index])
              omega
            | succ i =>
              have := ih (k + 1) r.target qs i (by rw [h]; congr 1; omega) hq (by omega)
              rw [this]; congr 1; omega

/-- (X4) A `morph_to`-past report has no fix, and needs none from `-fix`:
a round leaves the path as it is, and no change to the segments after the
`morph_to` one takes the report away, since the framework panics on every
such path. Only a change to the path up to that segment, or cutting it
there, does. -/
theorem morphPast_no_fix (w : World) (known : Nat → Bool) (m : Nat)
    (choose : String → List String → Option String) (p : List String) (i : Nat)
    (h : walk w known m p = .morphPast i) :
    round w known m choose p = p ∧
      ∀ q : List String, q.take (i + 1) = p.take (i + 1) → i + 1 < q.length →
        walk w known m q = .morphPast i ∧ runtime w m q = .panic := by
  refine ⟨by simp [round, h], fun q hq hlen => ?_⟩
  have hw : walk w known m q = .morphPast i := by
    simpa [walk] using walkFrom_morphPast w known 0 m p q i (by simpa [walk] using h) hq hlen
  refine ⟨hw, sound w known m q ?_⟩
  cases ha : analyze w known m q
  · rfl
  · have := (walkFrom_silent_iff w known 0 m q).mpr ha
    simp [walk] at hw
    rw [hw] at this
    cases this

/-- (X4) The fix never brings in a `morph_to`-past report before the fixed
segment. -/
theorem fix_no_earlier_morphPast (w : World) (known : Nat → Bool) (m : Nat) (p : List String)
    (i : Nat) (s : String) (names : List String) (n : String)
    (h : walk w known m p = .missing i s names) (hn : n ∈ names) (j : Nat)
    (hj : walk w known m (fix p i n) = .morphPast j) : i ≤ j := by
  have := fix_past w known m p i s names n h hn
  rw [hj] at this
  exact this

/-- A model with a `morph_to` relationship `commentable`, for the example
below. -/
def commentableWorld : World := fun _ => [⟨"commentable", .morphTo, 0⟩]

/-- Why `fixable` leaves `morph_to` names out only before the last segment:
`With("comentable")` gets `commentable` as a candidate, which is right,
since a `morph_to` relationship can be the last segment.
`With("comentable.user")` gets none, since putting in `commentable` there
would make a `morph_to`-past mistake. -/
theorem fixable_morph_to_last_only :
    walk commentableWorld (fun _ => true) 0 ["comentable"] = .missing 0 "comentable" ["commentable"] ∧
      walk commentableWorld (fun _ => true) 0 ["comentable", "user"] = .missing 0 "comentable" [] := by
  constructor <;> rfl

/-- A model with two relationships by one name, a `morph_to` one first. -/
def duplicateWorld : World := fun _ => [⟨"commentable", .morphTo, 0⟩, ⟨"commentable", .other, 0⟩]

/-- Why `fix_not_morph_to` and `fix_strict` need distinct names: `fixable`
offers `commentable` for the other relationship, but `find` takes the
`morph_to` one, and the fix lands on it. -/
theorem fix_strict_needs_distinct :
    ¬ Distinct duplicateWorld ∧
      walk duplicateWorld (fun _ => true) 0 ["comentable", "user"] = .missing 0 "comentable" ["commentable"] ∧
      walk duplicateWorld (fun _ => true) 0 (fix ["comentable", "user"] 0 "commentable") = .morphPast 0 := by
  refine ⟨fun hd => ?_, rfl, rfl⟩
  have := hd 0
  simp [duplicateWorld] at this

end LaravelGoLint.Fix

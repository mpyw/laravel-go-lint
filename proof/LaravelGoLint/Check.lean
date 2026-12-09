import LaravelGoLint.Path

/-!
# Checks that depend on other checks

`Call.lean` treats each check of a call as passing or failing on its own.
But some checks presuppose others. `WithCount("comments")` checks that the
model has a relationship called `comments`, and then that the relationship
has a count field. The count check means nothing when the relationship is
missing: the framework panics on the name before it looks for the field.
In the same way, `WithSum("orders", "total")` reads the column `total` only
after it finds the field for the sum.

So a call's checks are a list, in the order the framework makes them, and
each check names the earlier checks it presupposes. The framework panics at
the first check that fails. The analyzer reports a check when it can tell
the check fails and every check it presupposes passes. `check.go`'s `run`
does this: it skips `kind` and `aggregate` for a relationship that
`relation` didn't find, and it skips an aggregate's column when the
relationship has no field for the aggregate.

This file proves that this guard makes each report genuine: the framework
panics at the reported check even after every mistake the report doesn't
depend on is fixed. Without the guard, a report can be a mere echo of an
earlier mistake.
-/

namespace LaravelGoLint.Check

open LaravelGoLint.Path (Outcome)

/-- A check the framework makes while it runs a call. `deps` are the
indices of the earlier checks it presupposes, `passes` says whether it
passes, and `decided` whether the analyzer can tell. -/
structure Check where
  deps : List Nat
  passes : Bool
  decided : Bool
  deriving Repr, DecidableEq

/-- Whether check `j` passes. There is no check past the end, so nothing
fails there. -/
def passesAt (cs : List Check) (j : Nat) : Bool := (cs[j]?.map (·.passes)).getD true

/-- Whether the analyzer can tell check `j`. -/
def decidedAt (cs : List Check) (j : Nat) : Bool := (cs[j]?.map (·.decided)).getD false

/-- The checks that check `j` presupposes. -/
def depsAt (cs : List Check) (j : Nat) : List Nat := (cs[j]?.map (·.deps)).getD []

/-- A check presupposes only checks the framework makes before it. -/
def WellFormed (cs : List Check) : Prop := ∀ j, ∀ d ∈ depsAt cs j, d < j

/-- A check passes only when what it presupposes holds: a count field
can't be present on a relationship that is missing. -/
def Coherent (cs : List Check) : Prop :=
  ∀ j, passesAt cs j = true → ∀ d ∈ depsAt cs j, passesAt cs d = true

/-- The framework: the index of the check it panics at, the first that
fails, or none when every check passes. -/
def firstFail : List Check → Option Nat
  | [] => none
  | c :: cs => if c.passes then (firstFail cs).map (· + 1) else some 0

/-- What the framework does with the call. -/
def runtime (cs : List Check) : Outcome :=
  match firstFail cs with
  | none => .ok
  | some _ => .panic

/-- The framework panics at check `i`: it fails, and every check before
it passes. -/
def PanicsAt (cs : List Check) (i : Nat) : Prop :=
  i < cs.length ∧ passesAt cs i = false ∧ ∀ j < i, passesAt cs j = true

/-- The analyzer reports check `i`: it can tell the check fails, and every
check the check presupposes passes. -/
def reported (cs : List Check) (i : Nat) : Bool :=
  match cs[i]? with
  | none => false
  | some c => c.decided && !c.passes && c.deps.all (passesAt cs)

/-- The checks the analyzer reports, in order. -/
def reports (cs : List Check) : List Nat :=
  (List.range cs.length).filter (reported cs)

/-- The analyzer as `check.go` writes it: it reaches a check only through
the checks it presupposes, so it knows each of them passes. -/
def reportedStrict (cs : List Check) (i : Nat) : Bool :=
  match cs[i]? with
  | none => false
  | some c => c.decided && !c.passes && c.deps.all (fun d => decidedAt cs d && passesAt cs d)

/-- The analyzer without the guard, which reported a count field beside a
missing relationship. -/
def reportedUnguarded (cs : List Check) (i : Nat) : Bool :=
  match cs[i]? with
  | none => false
  | some c => c.decided && !c.passes

/-- The checks that check `i` rests on: itself, and what each of them
presupposes. -/
inductive Needed (cs : List Check) (i : Nat) : Nat → Prop where
  | self : Needed cs i i
  | dep {j d : Nat} : Needed cs i j → d ∈ depsAt cs j → Needed cs i d

/-- A repair for check `i`: the checks it rests on stay as they are, and
every other check passes. It is the call after the programmer fixes every
mistake that check `i` doesn't depend on. -/
structure Repair (cs : List Check) (i : Nat) (cs' : List Check) : Prop where
  length : cs'.length = cs.length
  keep : ∀ j, Needed cs i j → passesAt cs' j = passesAt cs j
  fix : ∀ j < cs.length, ¬ Needed cs i j → passesAt cs' j = true

theorem passesAt_cons_zero (c : Check) (cs : List Check) : passesAt (c :: cs) 0 = c.passes := rfl

theorem passesAt_cons_succ (c : Check) (cs : List Check) (j : Nat) :
    passesAt (c :: cs) (j + 1) = passesAt cs j := rfl

theorem passesAt_of_ge (cs : List Check) (j : Nat) (h : cs.length ≤ j) : passesAt cs j = true := by
  simp [passesAt, List.getElem?_eq_none_iff.mpr h]

/-- `firstFail` finds the check the framework panics at. -/
theorem firstFail_eq_some (cs : List Check) (i : Nat) : firstFail cs = some i ↔ PanicsAt cs i := by
  induction cs generalizing i with
  | nil => simp [firstFail, PanicsAt]
  | cons c cs ih =>
    cases hc : c.passes
    · cases i with
      | zero => simp [firstFail, PanicsAt, hc, passesAt_cons_zero]
      | succ i =>
        simp only [firstFail, hc, PanicsAt]
        refine ⟨fun h => (by simp at h), fun ⟨_, _, h⟩ => ?_⟩
        have := h 0 (Nat.succ_pos i)
        rw [passesAt_cons_zero, hc] at this
        cases this
    · cases i with
      | zero => simp [firstFail, PanicsAt, hc, passesAt_cons_zero]
      | succ i =>
        simp only [firstFail, hc, ite_true, Option.map_eq_some_iff]
        constructor
        · rintro ⟨k, hk, hki⟩
          have hki : k = i := by omega
          subst hki
          obtain ⟨hlen, hfail, hbefore⟩ := (ih k).mp hk
          refine ⟨by simp; omega, by rw [passesAt_cons_succ]; exact hfail, fun j hj => ?_⟩
          cases j with
          | zero => rw [passesAt_cons_zero, hc]
          | succ j => rw [passesAt_cons_succ]; exact hbefore j (by omega)
        · rintro ⟨hlen, hfail, hbefore⟩
          refine ⟨i, (ih i).mpr ⟨by simp at hlen; omega, ?_, fun j hj => ?_⟩, rfl⟩
          · rw [passesAt_cons_succ] at hfail; exact hfail
          · have := hbefore (j + 1) (by omega)
            rw [passesAt_cons_succ] at this; exact this

/-- The framework panics on nothing exactly when every check passes. -/
theorem firstFail_eq_none (cs : List Check) : firstFail cs = none ↔ ∀ j, passesAt cs j = true := by
  induction cs with
  | nil => simp [firstFail, passesAt]
  | cons c cs ih =>
    cases hc : c.passes
    · simp only [firstFail, hc]
      refine ⟨fun h => (by cases h), fun h => ?_⟩
      have := h 0
      rw [passesAt_cons_zero, hc] at this
      cases this
    · simp only [firstFail, hc, ite_true, Option.map_eq_none_iff, ih]
      constructor
      · intro h j
        cases j with
        | zero => rw [passesAt_cons_zero, hc]
        | succ j => rw [passesAt_cons_succ]; exact h j
      · intro h j
        have := h (j + 1)
        rw [passesAt_cons_succ] at this; exact this

/-- What `reported` says, check by check. -/
theorem reported_iff (cs : List Check) (i : Nat) :
    reported cs i = true ↔
      i < cs.length ∧ decidedAt cs i = true ∧ passesAt cs i = false ∧
        ∀ d ∈ depsAt cs i, passesAt cs d = true := by
  unfold reported decidedAt passesAt depsAt
  cases h : cs[i]? with
  | none =>
    simp only [Bool.false_eq_true, false_iff, Option.map_none, Option.getD_none]
    simp
  | some c =>
    have hi : i < cs.length := by
      rw [List.getElem?_eq_some_iff] at h
      exact h.1
    simp [hi]
    constructor
    · rintro ⟨⟨hd, hp⟩, hdeps⟩
      exact ⟨hd, hp, fun d hd => by simpa [passesAt] using hdeps d hd⟩
    · rintro ⟨hd, hp, hdeps⟩
      exact ⟨⟨hd, hp⟩, fun d hd => by simpa [passesAt] using hdeps d hd⟩

/-- The analyzer `check.go` writes reports no more than `reported` does,
so every theorem below about `reported` holds for it too. -/
theorem reportedStrict_reported (cs : List Check) (i : Nat) :
    reportedStrict cs i = true → reported cs i = true := by
  unfold reportedStrict reported
  cases cs[i]? with
  | none => simp
  | some c =>
    simp only [Bool.and_eq_true, List.all_eq_true]
    rintro ⟨h, hdeps⟩
    exact ⟨h, fun d hd => (hdeps d hd).2⟩

/-- (C1) Soundness: a reported check makes the framework panic, at that
check or before it. This is why the analyzer may report every check it can
tell fails, not only the first. -/
theorem sound (cs : List Check) (i : Nat) (h : reported cs i = true) :
    ∃ k, k ≤ i ∧ firstFail cs = some k := by
  obtain ⟨hi, _, hfail, _⟩ := (reported_iff cs i).mp h
  cases hf : firstFail cs with
  | none =>
    have := (firstFail_eq_none cs).mp hf i
    rw [hfail] at this; cases this
  | some k =>
    obtain ⟨_, _, hbefore⟩ := (firstFail_eq_some cs k).mp hf
    refine ⟨k, ?_, rfl⟩
    apply Nat.le_of_not_lt
    intro hik
    have := hbefore i hik
    rw [hfail] at this; cases this

/-- (C1) as an outcome: a call with a report panics. -/
theorem sound_runtime (cs : List Check) (i : Nat) (h : reported cs i = true) :
    runtime cs = .panic := by
  obtain ⟨k, _, hk⟩ := sound cs i h
  simp [runtime, hk]

/-- Everything a reported check rests on, other than the check itself,
passes. -/
theorem needed_passes (cs : List Check) (i : Nat) (hc : Coherent cs)
    (hr : reported cs i = true) {j : Nat} (hj : Needed cs i j) : j = i ∨ passesAt cs j = true := by
  obtain ⟨_, _, _, hdeps⟩ := (reported_iff cs i).mp hr
  induction hj with
  | self => exact Or.inl rfl
  | @dep j d _ hd ih =>
    right
    rcases ih with rfl | hpass
    · exact hdeps d hd
    · exact hc j hpass d hd

/-- (C2) Genuine: under every repair for a reported check, the framework
still panics, and at that very check. So each diagnostic names a mistake of
its own, not an echo of an earlier one. This is what `check.go`'s guards
buy: `run` skips `kind` and `aggregate` for a relationship that `relation`
didn't find, and skips an aggregate's column without the aggregate's
field. -/
theorem genuine (cs : List Check) (i : Nat) (hc : Coherent cs) (hr : reported cs i = true)
    (cs' : List Check) (hrep : Repair cs i cs') : firstFail cs' = some i := by
  obtain ⟨hi, _, hfail, _⟩ := (reported_iff cs i).mp hr
  rw [firstFail_eq_some]
  refine ⟨hrep.length ▸ hi, by rw [hrep.keep i .self]; exact hfail, fun j hj => ?_⟩
  by_cases hn : Needed cs i j
  · rw [hrep.keep j hn]
    rcases needed_passes cs i hc hr hn with rfl | hpass
    · exact absurd hj (Nat.lt_irrefl _)
    · exact hpass
  · exact hrep.fix j (by omega) hn

/-- `WithCount("comments")` on a model without a `comments` relationship:
check 0 finds the relationship and fails, check 1 finds its count field,
which presupposes check 0, and fails too. -/
def brokenCount : List Check := [⟨[], false, true⟩, ⟨[0], false, true⟩]

/-- (C3) The guard is needed. On `brokenCount` the unguarded analyzer
reports the count field, but under every repair for that check the framework
panics at the relationship, never at the count field, and such a repair
exists. So the count report says nothing the relationship report didn't:
the guarded analyzer leaves it out. -/
theorem guard_needed :
    WellFormed brokenCount ∧ Coherent brokenCount ∧
      reportedUnguarded brokenCount 1 = true ∧ reported brokenCount 1 = false ∧
      (∃ cs', Repair brokenCount 1 cs') ∧
      (∀ cs', Repair brokenCount 1 cs' → firstFail cs' = some 0) ∧
      ¬ (∀ cs', Repair brokenCount 1 cs' → firstFail cs' = some 1) := by
  have n0 : Needed brokenCount 1 0 := .dep .self (by simp [depsAt, brokenCount])
  have panic0 : ∀ cs', Repair brokenCount 1 cs' → firstFail cs' = some 0 := by
    intro cs' hrep
    rw [firstFail_eq_some]
    refine ⟨by rw [hrep.length]; decide, by rw [hrep.keep 0 n0]; rfl, fun j hj => absurd hj (Nat.not_lt_zero _)⟩
  have hrep : Repair brokenCount 1 brokenCount :=
    ⟨rfl, fun _ _ => rfl, fun j hj hn => by
      match j, hj with
      | 0, _ => exact absurd n0 hn
      | 1, _ => exact absurd .self hn⟩
  refine ⟨?_, ?_, rfl, rfl, ⟨_, hrep⟩, panic0, fun h => ?_⟩
  · intro j d hd
    match j with
    | 0 => simp [depsAt, brokenCount] at hd
    | 1 => simp [depsAt, brokenCount] at hd; omega
    | j + 2 => simp [depsAt, brokenCount] at hd
  · intro j hj d hd
    match j with
    | 0 => simp [passesAt, brokenCount] at hj
    | 1 => simp [passesAt, brokenCount] at hj
    | j + 2 => simp [depsAt, brokenCount] at hd
  · have := (h _ hrep).symm.trans (panic0 _ hrep)
    simp at this

/-- A check the framework panics at, which the analyzer can tell, is
reported: every check before it passes, so every check it presupposes
does. -/
theorem reported_of_panicsAt (cs : List Check) (k : Nat) (hw : WellFormed cs)
    (hp : PanicsAt cs k) (hd : decidedAt cs k = true) : reported cs k = true := by
  obtain ⟨hk, hfail, hbefore⟩ := hp
  exact (reported_iff cs k).mpr ⟨hk, hd, hfail, fun d hdep => hbefore d (hw k d hdep)⟩

/-- (C4) Complete: when the analyzer can tell every check, it reports the
check the framework panics at. The guard never hides the first mistake,
since everything before it passes. -/
theorem complete (cs : List Check) (hw : WellFormed cs)
    (all : ∀ j < cs.length, decidedAt cs j = true) (k : Nat) (h : firstFail cs = some k) :
    reported cs k = true := by
  have hp := (firstFail_eq_some cs k).mp h
  exact reported_of_panicsAt cs k hw hp (all k hp.1)

/-- (C5) The first report is the framework's panic: when the analyzer can
tell every check before the first one it reports, the framework panics at
that check. So the top diagnostic of a call is the one the program hits. -/
theorem first_report (cs : List Check) (hw : WellFormed cs) (i : Nat)
    (hr : reported cs i = true) (hfirst : ∀ j < i, reported cs j = false)
    (hdec : ∀ j < i, decidedAt cs j = true) : firstFail cs = some i := by
  obtain ⟨k, hki, hk⟩ := sound cs i hr
  rcases Nat.lt_or_eq_of_le hki with hlt | rfl
  · have := reported_of_panicsAt cs k hw ((firstFail_eq_some cs k).mp hk) (hdec k hlt)
    rw [hfirst k hlt] at this; cases this
  · exact hk

/-- `reports` lists exactly the reported checks. -/
theorem mem_reports (cs : List Check) (i : Nat) : i ∈ reports cs ↔ reported cs i = true := by
  simp only [reports, List.mem_filter, List.mem_range]
  exact ⟨fun h => h.2, fun h => ⟨((reported_iff cs i).mp h).1, h⟩⟩

/-- (C5) for `reports`: its head is the check the framework panics at. -/
theorem head_reports (cs : List Check) (hw : WellFormed cs) (i : Nat)
    (h : (reports cs).head? = some i) (hdec : ∀ j < i, decidedAt cs j = true) :
    firstFail cs = some i := by
  rw [reports, List.head?_filter, List.find?_range_eq_some] at h
  obtain ⟨hr, _, hfirst⟩ := h
  exact first_report cs hw i hr (fun j hj => by simpa using hfirst j hj) hdec

end LaravelGoLint.Check

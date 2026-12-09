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

So a call's checks are a list, in the order the analyzer walks them, and
each check names the earlier checks it presupposes. The analyzer reports a
check when it can tell the check fails and every check it presupposes
passes. `check.go`'s `run` does this: it skips `kind` and `aggregate` for a
relationship that `relation` didn't find, and it skips an aggregate's
column when the relationship has no field for the aggregate.

This file proves that this guard makes each report genuine: the framework
panics at the reported check even after every mistake the report doesn't
depend on is fixed. Without the guard, a report can be a mere echo of an
earlier mistake.

## Stops

`run` also stops a whole call at some checks, and reports nothing after
them (`haltsAt`, `stoppedReports`):

- `modelProblem` (`check.go:216-242`) stops at a T the framework can't
  read. It reports a Problem or a join-row T, but a T that isn't Usable
  for another reason stops the call with no report at all, since modeltag
  reports its tags where they're declared.
- `Unique` and `Exists` (`check.go:125-137`) stop at more than one column,
  which the framework counts before it checks one, and at a `...` argument,
  whose count the analyzer can't tell.
- `keys` (`check.go:675-726`) stops at a `db.Values` value for an embedded
  struct that isn't of the embed's type: the framework panics on it before
  it reaches the arguments after it.

The stopped analyzer reports a sublist of `reports` (`stopped_sublist`), so
every theorem about one report holds for it (`stopped_sound`,
`stopped_genuine`). Its first report is still the first of `reports`
(`stopped_head`), and it still reports the framework's panic when it can
tell every check and it stops only at a check that fails (`stopped_complete`).

## Orders the framework doesn't fix

The framework doesn't make every check in a fixed order. It walks a
`db.Values` literal in Go's map order: `expand` (`model/embed.go:80-95`)
for each embedded struct's value, then, for each column, `touched`
(`model/query.go:830-833`), `updating` after an Updating hook
(`model/write.go:418-421`), and `FirstOrCreate`'s values
(`model/write.go:610-613`). `checkHooks` (`model/hooks.go:60-70`) walks
a map of hooks too, which is why the schema reader marks a model with two
wrong hooks opaque. `FirstOrCreate` compares its attributes one by one in
sorted order (`model/write.go:607-609`), which the analyzer copies
(`check.go:697-708`). So `Update(db.Values{"a": 1, "b": 2})`
with two wrong columns panics on either, and no run panics on both.

A check's `group` says this: the framework makes the groups in order, and
the checks of one group in any order (`Run`). The repo's claim S0, "each
diagnostic is the framework's first panic for some run of the call", is
too strong for checks in a fixed order: `With("a", "b")` with neither
relationship reports both, but every run panics at `a` (`s0_too_strong`).
What holds:

- Every run panics, at a check whose group is no later than the report's
  (`sound_run`).
- After every mistake the report doesn't depend on is fixed, every order
  of the checks panics at the report (`genuine_run`). This is the precise
  form of S0.
- A report is the first panic of some run exactly when every check of an
  earlier group passes (`first_some_run_iff`). So each of two wrong keys of
  one literal is the first panic of some run, and the first report is the
  first panic of some run when the analyzer tells every check before it
  (`head_reports_run`).
-/

namespace LaravelGoLint.Check

open LaravelGoLint.Path (Outcome)

/-- A check the framework makes while it runs a call. `deps` are the
indices of the earlier checks it presupposes, `passes` says whether it
passes, and `decided` whether the analyzer can tell. `group` is the group
of checks the framework makes in an order it doesn't fix, such as the keys
of one `db.Values` literal. `halts` says that the analyzer reports nothing
after this check's group. -/
structure Check where
  deps : List Nat
  passes : Bool
  decided : Bool
  group : Nat
  halts : Bool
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

/-- The framework, making the checks in index order: the index of the
check it panics at, the first that fails, or none when every check passes.
`Run` below lets it make a group's checks in any order. -/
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
def brokenCount : List Check := [⟨[], false, true, 0, false⟩, ⟨[0], false, true, 1, false⟩]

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


/-! ## Stops -/

/-- Whether the analyzer stops the call after check `j`'s group. -/
def haltsAt (cs : List Check) (j : Nat) : Bool := (cs[j]?.map (·.halts)).getD false

/-- Check `j`'s group. -/
def groupAt (cs : List Check) (j : Nat) : Nat := (cs[j]?.map (·.group)).getD 0

/-- The groups come in the order of the checks. -/
def Grouped (cs : List Check) : Prop :=
  ∀ j k, j ≤ k → k < cs.length → groupAt cs j ≤ groupAt cs k

/-- The first check the analyzer stops at. -/
def firstHalt (cs : List Check) : Option Nat := (List.range cs.length).find? (haltsAt cs)

/-- Whether the analyzer gets to report check `i`: no check of an earlier
group stopped it. -/
def kept (cs : List Check) (i : Nat) : Bool :=
  match firstHalt cs with
  | none => true
  | some h => decide (groupAt cs i ≤ groupAt cs h)

/-- The checks the analyzer reports, with its stops. -/
def stoppedReports (cs : List Check) : List Nat := (reports cs).filter (kept cs)

/-- The stopped analyzer reports a sublist of `reports`. -/
theorem stopped_sublist (cs : List Check) : (stoppedReports cs).Sublist (reports cs) :=
  List.filter_sublist

theorem mem_stoppedReports (cs : List Check) (i : Nat) (h : i ∈ stoppedReports cs) :
    reported cs i = true :=
  (mem_reports cs i).mp ((stopped_sublist cs).subset h)

/-- (C1) with stops. -/
theorem stopped_sound (cs : List Check) (i : Nat) (h : i ∈ stoppedReports cs) :
    ∃ k, k ≤ i ∧ firstFail cs = some k :=
  sound cs i (mem_stoppedReports cs i h)

/-- (C2) with stops. -/
theorem stopped_genuine (cs : List Check) (i : Nat) (hc : Coherent cs) (h : i ∈ stoppedReports cs)
    (cs' : List Check) (hrep : Repair cs i cs') : firstFail cs' = some i :=
  genuine cs i hc (mem_stoppedReports cs i h) cs' hrep

theorem kept_of_le (cs : List Check) (hg : Grouped cs) {i j : Nat} (hji : j ≤ i)
    (hi : i < cs.length) (h : kept cs i = true) : kept cs j = true := by
  unfold kept at h ⊢
  cases hf : firstHalt cs with
  | none => rfl
  | some h' =>
    simp only [hf, decide_eq_true_eq] at h ⊢
    exact Nat.le_trans (hg j i hji hi) h

/-- (C5) with stops: the stopped analyzer's first report is the first of
`reports`, so `head_reports` holds for it. -/
theorem stopped_head (cs : List Check) (hg : Grouped cs) (i : Nat)
    (h : (stoppedReports cs).head? = some i) : (reports cs).head? = some i := by
  unfold stoppedReports reports at h
  rw [List.filter_filter, List.head?_filter, List.find?_range_eq_some] at h
  obtain ⟨hp, hmem, hbefore⟩ := h
  simp only [Bool.and_eq_true] at hp
  have hi : i < cs.length := List.mem_range.mp hmem
  unfold reports
  rw [List.head?_filter, List.find?_range_eq_some]
  refine ⟨hp.2, hmem, fun j hj => ?_⟩
  have := hbefore j hj
  rw [kept_of_le cs hg (Nat.le_of_lt hj) hi hp.1] at this
  simpa using this

/-- (C4) with stops: when the analyzer can tell every check, and it stops
only at a check that fails, it reports the check the framework panics at. -/
theorem stopped_complete (cs : List Check) (hw : WellFormed cs) (hg : Grouped cs)
    (all : ∀ j < cs.length, decidedAt cs j = true)
    (honest : ∀ j < cs.length, haltsAt cs j = true → passesAt cs j = false)
    (k : Nat) (h : firstFail cs = some k) : k ∈ stoppedReports cs := by
  have hr := complete cs hw all k h
  obtain ⟨hk, _, hbefore⟩ := (firstFail_eq_some cs k).mp h
  unfold stoppedReports
  rw [List.mem_filter, mem_reports]
  refine ⟨hr, ?_⟩
  unfold kept
  cases hh : firstHalt cs with
  | none => rfl
  | some h' =>
    unfold firstHalt at hh
    rw [List.find?_range_eq_some] at hh
    obtain ⟨hhalt, hmem, _⟩ := hh
    have hh' : h' < cs.length := List.mem_range.mp hmem
    have hfail := honest h' hh' hhalt
    have hkh : k ≤ h' := by
      apply Nat.le_of_not_lt
      intro hlt
      rw [hbefore h' hlt] at hfail
      cases hfail
    simpa using hg k h' hkh hh'

/-! ## Orders the framework doesn't fix -/

/-- A run of the framework: an order of every check that keeps the groups
in order, and a group's checks in any order. -/
def Run (cs : List Check) (o : List Nat) : Prop :=
  o.Perm (List.range cs.length) ∧ o.Pairwise (fun j k => groupAt cs j ≤ groupAt cs k)

/-- The check a run panics at: the first in its order that fails. -/
def firstFailIn (cs : List Check) (o : List Nat) : Option Nat := o.find? (fun j => !passesAt cs j)

/-- Index order is a run. -/
theorem range_run (cs : List Check) (hg : Grouped cs) : Run cs (List.range cs.length) := by
  refine ⟨List.Perm.refl _, ?_⟩
  refine List.Pairwise.imp_of_mem (fun {a b} _ hb hab => ?_) List.pairwise_lt_range
  exact hg a b (Nat.le_of_lt hab) (List.mem_range.mp hb)

/-- `firstFail` is the panic of the run in index order. -/
theorem firstFailIn_range (cs : List Check) : firstFailIn cs (List.range cs.length) = firstFail cs := by
  unfold firstFailIn
  cases h : firstFail cs with
  | none =>
    rw [List.find?_eq_none]
    intro j _
    simp [(firstFail_eq_none cs).mp h j]
  | some k =>
    obtain ⟨hk, hfail, hbefore⟩ := (firstFail_eq_some cs k).mp h
    rw [List.find?_range_eq_some]
    exact ⟨by simp [hfail], List.mem_range.mpr hk, fun j hj => by simp [hbefore j hj]⟩

/-- A run panics at a check whose group is no later than any failing
check's. -/
theorem firstFailIn_group (cs : List Check) (o : List Nat) (hr : Run cs o) (k : Nat)
    (h : firstFailIn cs o = some k) (j : Nat) (hj : passesAt cs j = false) :
    groupAt cs k ≤ groupAt cs j := by
  unfold firstFailIn at h
  rw [List.find?_eq_some_iff_append] at h
  obtain ⟨_, as, bs, ho, has⟩ := h
  have hjlen : j < cs.length := by
    apply Nat.lt_of_not_le
    intro hle
    rw [passesAt_of_ge cs j hle] at hj
    cases hj
  have hjo : j ∈ o := hr.1.mem_iff.mpr (List.mem_range.mpr hjlen)
  have hpw := hr.2
  rw [ho, List.pairwise_append, List.pairwise_cons] at hpw
  rw [ho] at hjo
  rcases List.mem_append.mp hjo with ha | hb
  · have := has j ha
    simp [hj] at this
  · rcases List.mem_cons.mp hb with rfl | hb
    · exact Nat.le_refl _
    · exact hpw.2.1.1 j hb

/-- A run panics at `i` when `i` fails and every other check passes. -/
theorem firstFailIn_only (cs : List Check) (o : List Nat) (i : Nat) (hi : i ∈ o)
    (hf : passesAt cs i = false) (honly : ∀ j, j ≠ i → passesAt cs j = true) :
    firstFailIn cs o = some i := by
  unfold firstFailIn
  cases h : o.find? (fun j => !passesAt cs j) with
  | none =>
    rw [List.find?_eq_none] at h
    have := h i hi
    simp [hf] at this
  | some k =>
    have hk := List.find?_some h
    by_cases hki : k = i
    · rw [hki]
    · simp [honly k hki] at hk

/-- (C1) in every run: a reported check makes every run of the framework
panic, at a check of its group or an earlier one. -/
theorem sound_run (cs : List Check) (i : Nat) (h : reported cs i = true) (o : List Nat)
    (hr : Run cs o) : ∃ k, firstFailIn cs o = some k ∧ groupAt cs k ≤ groupAt cs i := by
  obtain ⟨hi, _, hfail, _⟩ := (reported_iff cs i).mp h
  cases hk : firstFailIn cs o with
  | none =>
    unfold firstFailIn at hk
    rw [List.find?_eq_none] at hk
    have := hk i (hr.1.mem_iff.mpr (List.mem_range.mpr hi))
    simp [hfail] at this
  | some k => exact ⟨k, rfl, firstFailIn_group cs o hr k hk i hfail⟩

/-- (C2) in every order, the precise form of S0: once every mistake a
reported check doesn't depend on is fixed, the framework panics at that
check in whatever order it makes the checks. -/
theorem genuine_run (cs : List Check) (i : Nat) (hc : Coherent cs) (hr : reported cs i = true)
    (cs' : List Check) (hrep : Repair cs i cs') (o : List Nat)
    (ho : o.Perm (List.range cs'.length)) : firstFailIn cs' o = some i := by
  obtain ⟨hi, _, hfail, _⟩ := (reported_iff cs i).mp hr
  apply firstFailIn_only
  · exact ho.mem_iff.mpr (List.mem_range.mpr (hrep.length ▸ hi))
  · rw [hrep.keep i .self]; exact hfail
  · intro j hji
    by_cases hn : Needed cs i j
    · rw [hrep.keep j hn]
      rcases needed_passes cs i hc hr hn with rfl | hpass
      · exact absurd rfl hji
      · exact hpass
    · by_cases hj : j < cs.length
      · exact hrep.fix j hj hn
      · exact passesAt_of_ge cs' j (by rw [hrep.length]; omega)

/-- (C6) A failing check is the first panic of some run exactly when every
check of an earlier group passes. -/
theorem first_some_run_iff (cs : List Check) (hg : Grouped cs) (i : Nat) (hi : i < cs.length)
    (hf : passesAt cs i = false) :
    (∃ o, Run cs o ∧ firstFailIn cs o = some i) ↔
      ∀ j, groupAt cs j < groupAt cs i → passesAt cs j = true := by
  constructor
  · rintro ⟨o, hr, h⟩ j hj
    cases hp : passesAt cs j
    · exact absurd (firstFailIn_group cs o hr i h j hp) (Nat.not_le.mpr hj)
    · rfl
  · intro hearlier
    let early : Nat → Bool := fun j => decide (groupAt cs j < groupAt cs i)
    let l1 := (List.range cs.length).filter early
    let l2 := (List.range cs.length).filter (fun j => !early j)
    have hi2 : i ∈ l2 := by simp [l2, early, hi]
    have hrange := (range_run cs hg).2
    refine ⟨l1 ++ i :: l2.erase i, ⟨?_, ?_⟩, ?_⟩
    · exact ((List.perm_cons_erase hi2).append_left l1).symm.trans
        (List.filter_append_perm early _)
    · rw [List.pairwise_append, List.pairwise_cons]
      have hl2 : ∀ b ∈ l2.erase i, groupAt cs i ≤ groupAt cs b := by
        intro b hb
        have := (List.erase_sublist).subset hb
        simp [l2, early] at this
        exact this.2
      refine ⟨hrange.sublist List.filter_sublist, ⟨hl2,
        hrange.sublist ((List.erase_sublist).trans List.filter_sublist)⟩, ?_⟩
      intro a ha b hb
      simp only [l1, early, List.mem_filter, decide_eq_true_eq] at ha
      rcases List.mem_cons.mp hb with rfl | hb
      · exact Nat.le_of_lt ha.2
      · exact Nat.le_trans (Nat.le_of_lt ha.2) (hl2 b hb)
    · unfold firstFailIn
      rw [List.find?_append]
      have : l1.find? (fun j => !passesAt cs j) = none := by
        rw [List.find?_eq_none]
        intro j hj
        simp only [l1, early, List.mem_filter, decide_eq_true_eq] at hj
        simp [hearlier j hj.2]
      rw [this]
      simp [hf]

/-- (C6) for the first report: when the analyzer can tell every check
before it, the first report is the first panic of some run. -/
theorem head_reports_run (cs : List Check) (hw : WellFormed cs) (hg : Grouped cs) (i : Nat)
    (h : (reports cs).head? = some i) (hdec : ∀ j < i, decidedAt cs j = true) :
    ∃ o, Run cs o ∧ firstFailIn cs o = some i :=
  ⟨_, range_run cs hg, by rw [firstFailIn_range]; exact head_reports cs hw i h hdec⟩

/-- `With("a", "b")` on a model with neither relationship: two checks
that the framework makes one after the other, both failing and reported. -/
def sequential : List Check := [⟨[], false, true, 0, false⟩, ⟨[], false, true, 1, false⟩]

/-- `Update(db.Values{"a": 1, "b": 2})` with neither column: two checks
of one literal, which the framework makes in map order. -/
def unordered : List Check := [⟨[], false, true, 0, false⟩, ⟨[], false, true, 0, false⟩]

/-- S0 as the repo states it is too strong: on `sequential` the analyzer
reports `b`, but no run of the framework panics at `b`. -/
theorem s0_too_strong :
    reported sequential 1 = true ∧ ¬ ∃ o, Run sequential o ∧ firstFailIn sequential o = some 1 := by
  have hg : Grouped sequential := by
    intro j k hjk hk
    have hlen : sequential.length = 2 := rfl
    match j, k, hk with
    | 0, 0, _ => decide
    | 0, 1, _ => decide
    | 1, 1, _ => decide
    | 1, 0, _ => omega
    | j + 2, _, _ => omega
  refine ⟨rfl, fun h => ?_⟩
  have := (first_some_run_iff sequential hg 1 (by decide) rfl).mp h 0 (by decide)
  cases this

/-- On `unordered` each of the two reports is the first panic of some run. -/
theorem unordered_each_first :
    ∀ i < 2, reported unordered i = true ∧ ∃ o, Run unordered o ∧ firstFailIn unordered o = some i := by
  have hg : Grouped unordered := by
    intro j k _ hk
    match j, k, hk with
    | 0, 0, _ | 0, 1, _ | 1, 0, _ | 1, 1, _ => decide
    | j + 2, _, _ => simp [groupAt, unordered]
  intro i hi
  match i, hi with
  | 0, _ | 1, _ =>
    refine ⟨rfl, (first_some_run_iff unordered hg _ (by decide) rfl).mpr fun j hj => ?_⟩
    match j with
    | 0 | 1 => simp [groupAt, unordered] at hj
    | j + 2 => exact passesAt_of_ge _ _ (by simp [unordered])

end LaravelGoLint.Check

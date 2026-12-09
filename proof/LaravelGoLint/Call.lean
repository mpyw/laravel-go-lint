import LaravelGoLint.Path

/-!
# Whole calls

A call makes several checks, in order, and the framework panics at the
first that fails: `With("a", "b")` checks a, then b. The analyzer reports
every check that it can tell fails, not only the first, so that one run
finds every mistake. A check that depends on an earlier one, such as a
column of a relationship's model, is one the analyzer tells only once the
earlier one passes.

This file proves that reporting every failing check is still sound: if the
analyzer reports anything for a call, the framework panics on the call.
-/

namespace LaravelGoLint.Call

open LaravelGoLint.Path (Outcome)

/-- A check the framework makes while it runs a call. `passes` says whether
it passes, and `decided` whether the analyzer can tell. -/
structure Check where
  passes : Bool
  decided : Bool

/-- The framework runs the checks in order and panics at the first that
fails. -/
def runtime : List Check → Outcome
  | [] => .ok
  | c :: cs => if c.passes then runtime cs else .panic

/-- The checks the analyzer reports: those it can tell fail. -/
def reports (cs : List Check) : List Check :=
  cs.filter (fun c => c.decided && !c.passes)

/-- The framework panics exactly when some check fails. -/
theorem panics_iff (cs : List Check) : runtime cs = .panic ↔ ∃ c ∈ cs, c.passes = false := by
  induction cs with
  | nil => simp [runtime]
  | cons c cs ih =>
    cases hc : c.passes <;> simp [runtime, hc, ih]

/-- Soundness: a call the analyzer reports anything for makes the framework
panic, however many of its checks the analyzer reports. -/
theorem sound (cs : List Check) : reports cs ≠ [] → runtime cs = .panic := by
  intro h
  rw [panics_iff]
  obtain ⟨c, hc⟩ := List.exists_mem_of_ne_nil _ h
  simp [reports, List.mem_filter] at hc
  exact ⟨c, hc.1, hc.2.2⟩

/-- Completeness: when the analyzer can tell every check, it reports some
check of every call the framework panics on. -/
theorem complete (cs : List Check) (all : ∀ c ∈ cs, c.decided = true) :
    runtime cs = .panic → reports cs ≠ [] := by
  rw [panics_iff]
  rintro ⟨c, hmem, hfail⟩ hnil
  have : c ∈ reports cs := by
    simp [reports, List.mem_filter, hmem, all c hmem, hfail]
  simp [hnil] at this

/-- Each check the analyzer reports really fails, so every diagnostic it
gives for a call names a real mistake, not only the first. -/
theorem each_reported_fails (cs : List Check) : ∀ c ∈ reports cs, c.passes = false := by
  intro c hc
  simp [reports, List.mem_filter] at hc
  exact hc.2.2

end LaravelGoLint.Call

import LaravelGoLint.Path

/-!
# Whole calls

A call makes several checks, and the framework panics at the first that
fails: `With("a", "b")` checks a, then b. `reports` here is every check
that the analyzer can tell fails, not only the first, so that one run
finds every mistake.

The analyzer reports at most that. It doesn't report a check that depends
on an earlier one, such as a column of a relationship's model, until the
earlier one passes. And it stops a whole call at some checks: a T that
isn't Usable, `Unique` or `Exists` with more than one column, and a
`db.Values` value of the wrong type for an embedded struct. `Check.lean`
models both, and proves its `stoppedReports` a sublist of what it
reports without the stops (`Check.stopped_sublist`). So `sound` and
`each_reported_fails` hold for what the analyzer reports. `complete`
holds when it stops only at a check that fails (`Check.stopped_complete`).

The framework doesn't fix the order of every check either: it walks a
`db.Values` literal in map order. `runtime` takes one order, but
whether it panics doesn't depend on which (`panics_iff`). `Check.Run`
takes every order.

This file proves that reporting every failing check is sound: if the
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
check of every call the framework panics on. With the analyzer's stops,
this needs each stop to be at a failing check (`Check.stopped_complete`). -/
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

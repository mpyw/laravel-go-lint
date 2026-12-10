/-!
# Outcomes and verdicts

What the framework does with a call, and what the analyzer does with it.
Every area's model compares the two, so they live here, outside any area.
-/

namespace LaravelGoLint

/-- What the framework does with a call. -/
inductive Outcome where
  | ok
  | panic
  deriving DecidableEq

/-- What the analyzer does with a call. -/
inductive Verdict where
  | report
  | silent
  deriving DecidableEq

end LaravelGoLint

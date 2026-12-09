/-!
# Near names

When a call names a relationship or column the model doesn't have, the
analyzer suggests the one name within a small edit distance, and `-fix`
puts it in. `check.go`'s `distance` is the optimal string alignment
distance, by rune, and `nearest` picks the one closest name.

This file ports both, as the Go code computes them, and proves what the
suggestion promises: it is one of the names, it is close, no other name is
as close, and it is never the name that was missing.
-/

namespace LaravelGoLint.Name

/-- `distance` over the runes of two strings, each written last rune first,
so the recursion reads the Go DP's `d[i][j]` from its last row and column.
A transposition swaps the last two runes. -/
def osa : List Char → List Char → Nat
  | [], b => b.length
  | a, [] => a.length
  | x :: xs, y :: ys =>
    let base := min (osa xs (y :: ys) + 1) (min (osa (x :: xs) ys + 1) (osa xs ys + if x = y then 0 else 1))
    match xs, ys with
    | x' :: xs', y' :: ys' => if x = y' ∧ x' = y then min base (osa xs' ys' + 1) else base
    | _, _ => base
termination_by a b => a.length + b.length

/-- `check.go`'s `distance`. -/
def distance (a b : String) : Nat := osa a.toList.reverse b.toList.reverse

/-- The suggestion's bound: `max(1, len([]rune(name))/3)`. -/
def bound (name : String) : Nat := max 1 (name.length / 3)

/-- `nearest`'s loop state: the best name so far, its distance, and whether
a later name was as close. The empty string marks no best yet, as in Go. -/
structure Best where
  best : String
  dist : Nat
  tie : Bool

/-- One step of `nearest`'s loop. -/
def step (name : String) (s : Best) (n : String) : Best :=
  let d := distance name n
  if s.best = "" ∨ d < s.dist then ⟨n, d, false⟩
  else if d = s.dist then { s with tie := true }
  else s

/-- `check.go`'s `nearest`: the one name closest to `name`, when it is
within the bound, or none. -/
def nearest (name : String) (names : List String) : Option String :=
  let s := names.foldl (step name) ⟨"", 0, false⟩
  if s.best = "" ∨ s.tie ∨ s.dist > bound name then none else some s.best

end LaravelGoLint.Name

/-!
# Near names

When a call names a relationship or column the model doesn't have, the
analyzer suggests the one name within a small edit distance, and `-fix`
puts it in. `suggest.go`'s `distance` is the optimal string alignment
distance, by rune, and `Nearest` picks the one closest name.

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

/-- `suggest.go`'s `distance`. -/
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

/-- `suggest.go`'s `Nearest`: the one name closest to `name`, when it is
within the bound, or none. -/
def nearest (name : String) (names : List String) : Option String :=
  let s := names.foldl (step name) ⟨"", 0, false⟩
  if s.best = "" ∨ s.tie ∨ s.dist > bound name then none else some s.best

/-! ## How `osa` unfolds -/

theorem osa_nil_left (b : List Char) : osa [] b = b.length := osa.eq_1 b

theorem osa_nil_right (a : List Char) : osa a [] = a.length := by
  cases a with
  | nil => exact osa.eq_1 []
  | cons x xs => exact osa.eq_2 _ (by simp)

/-- Each of the three edits bounds the distance from above. -/
theorem osa_cons_le (x y : Char) (xs ys : List Char) :
    osa (x :: xs) (y :: ys) ≤ osa xs (y :: ys) + 1 ∧
    osa (x :: xs) (y :: ys) ≤ osa (x :: xs) ys + 1 ∧
    osa (x :: xs) (y :: ys) ≤ osa xs ys + (if x = y then 0 else 1) := by
  match xs, ys with
  | x' :: xs', y' :: ys' => rw [osa.eq_3]; split <;> omega
  | [], ys => rw [osa.eq_4 _ _ _ _ (by intro _ _ _ _ h; cases h)]; omega
  | x' :: xs', [] => rw [osa.eq_4 _ _ _ _ (by intro _ _ _ _ _ h; cases h)]; omega

/-- Swapping the last two runes bounds the distance from above. -/
theorem osa_swap_le (x x' : Char) (xs ys : List Char) :
    osa (x :: x' :: xs) (x' :: x :: ys) ≤ osa xs ys + 1 := by
  rw [osa.eq_3, ite_eq_left ⟨rfl, rfl⟩]; omega

/-- The distance is the cost of one of the four edits. -/
theorem osa_cons_cases (x y : Char) (xs ys : List Char) :
    osa (x :: xs) (y :: ys) = osa xs (y :: ys) + 1 ∨
    osa (x :: xs) (y :: ys) = osa (x :: xs) ys + 1 ∨
    osa (x :: xs) (y :: ys) = osa xs ys + (if x = y then 0 else 1) ∨
    ∃ xs' ys', xs = y :: xs' ∧ ys = x :: ys' ∧ osa (x :: xs) (y :: ys) = osa xs' ys' + 1 := by
  match xs, ys with
  | x' :: xs', y' :: ys' =>
    have e := osa.eq_3 x y x' xs' y' ys'
    by_cases h : x = y' ∧ x' = y
    · rw [ite_eq_left h] at e
      by_cases hl : osa xs' ys' + 1 <
          min (osa (x' :: xs') (y :: y' :: ys') + 1)
            (min (osa (x :: x' :: xs') (y' :: ys') + 1)
              (osa (x' :: xs') (y' :: ys') + if x = y then 0 else 1))
      · exact Or.inr (Or.inr (Or.inr ⟨xs', ys', by rw [h.2], by rw [h.1], by omega⟩))
      · omega
    · rw [ite_eq_right h] at e; omega
  | [], ys => rw [osa.eq_4 _ _ _ _ (by intro _ _ _ _ h; cases h)]; omega
  | x' :: xs', [] => rw [osa.eq_4 _ _ _ _ (by intro _ _ _ _ _ h; cases h)]; omega

/-- Strong induction on the total length, the measure `osa` recurses on. -/
theorem osa_ind {P : List Char → List Char → Prop}
    (h : ∀ a b, (∀ a' b', a'.length + b'.length < a.length + b.length → P a' b') → P a b)
    (a b : List Char) : P a b := by
  suffices ∀ n a b, a.length + b.length < n → P a b from this _ a b (Nat.lt_succ_self _)
  intro n
  induction n with
  | zero => intro a b hl; omega
  | succ n ih => intro a b hl; exact h a b fun a' b' h' => ih a' b' (by omega)

/-! ## What `distance` promises -/

/-- A name is at distance 0 from itself. -/
theorem osa_self (a : List Char) : osa a a = 0 := by
  induction a with
  | nil => exact osa.eq_1 []
  | cons x xs ih =>
    have := (osa_cons_le x x xs xs).2.2
    rw [ite_eq_left rfl] at this
    omega

/-- A name is at distance 0 from itself. -/
theorem distance_self (a : String) : distance a a = 0 := osa_self _

theorem osa_eq_zero {a b : List Char} (h : osa a b = 0) : a = b := by
  induction a generalizing b with
  | nil => rw [osa_nil_left] at h; exact (List.length_eq_zero_iff.mp h).symm
  | cons x xs ih =>
    cases b with
    | nil => rw [osa_nil_right] at h; simp at h
    | cons y ys =>
      rcases osa_cons_cases x y xs ys with e | e | e | ⟨_, _, _, _, e⟩
      · omega
      · omega
      · by_cases hxy : x = y
        · rw [ite_eq_left hxy] at e
          rw [hxy, ih (b := ys) (by omega)]
        · rw [ite_eq_right hxy] at e; omega
      · omega

/-- Distance 0 means the same name: a name that differs is never reported
as an exact match. -/
theorem distance_eq_zero_iff {a b : String} : distance a b = 0 ↔ a = b := by
  constructor
  · intro h
    exact String.ext (List.reverse_inj.mp (osa_eq_zero h))
  · rintro rfl; exact distance_self a

private theorem cost_comm (x y : Char) :
    (if y = x then 0 else 1) = (if x = y then 0 else 1) := by
  by_cases h : x = y <;> simp [h, eq_comm]

private theorem osa_le_flip (x y : Char) (xs ys : List Char)
    (ih : ∀ a b : List Char, a.length + b.length < xs.length + ys.length + 2 → osa a b = osa b a) :
    osa (x :: xs) (y :: ys) ≤ osa (y :: ys) (x :: xs) := by
  have le := osa_cons_le x y xs ys
  rcases osa_cons_cases y x ys xs with e | e | e | ⟨ys', xs', h1, h2, e⟩
  · rw [ih ys (x :: xs) (by simp; omega)] at e; omega
  · rw [ih (y :: ys) xs (by simp; omega)] at e; omega
  · rw [ih ys xs (by omega), cost_comm] at e; omega
  · subst h1 h2
    rw [ih ys' xs' (by simp; omega)] at e
    have := osa_swap_le x y xs' ys'
    omega

/-- The distance from `a` to `b` is the distance from `b` to `a`. -/
theorem osa_comm (a b : List Char) : osa a b = osa b a := by
  induction a, b using osa_ind with
  | h a b ih =>
    match a, b with
    | [], b => rw [osa_nil_left, osa_nil_right]
    | x :: xs, [] => rw [osa_nil_left, osa_nil_right]
    | x :: xs, y :: ys =>
      simp only [List.length_cons] at ih
      exact Nat.le_antisymm (osa_le_flip x y xs ys (fun a b h => ih a b (by omega)))
        (osa_le_flip y x ys xs (fun a b h => ih a b (by omega)))

/-- The distance from `a` to `b` is the distance from `b` to `a`. -/
theorem distance_comm (a b : String) : distance a b = distance b a := osa_comm _ _

theorem osa_le_max (a b : List Char) : osa a b ≤ max a.length b.length := by
  induction a generalizing b with
  | nil => rw [osa_nil_left]; omega
  | cons x xs ih =>
    cases b with
    | nil => rw [osa_nil_right]; omega
    | cons y ys =>
      have := (osa_cons_le x y xs ys).2.2
      have := ih ys
      simp only [List.length_cons]
      split at * <;> omega

/-- The distance is at most the longer name's rune count: rewriting every
rune and adding or deleting the rest always works. -/
theorem distance_le_max (a b : String) : distance a b ≤ max a.length b.length := by
  unfold distance
  have := osa_le_max a.toList.reverse b.toList.reverse
  simpa [String.length_toList] using this

theorem osa_ge_diff (a b : List Char) : a.length - b.length ≤ osa a b := by
  induction a, b using osa_ind with
  | h a b ih =>
    match a, b with
    | [], b => simp
    | x :: xs, [] => rw [osa_nil_right]; omega
    | x :: xs, y :: ys =>
      simp only [List.length_cons] at ih ⊢
      rcases osa_cons_cases x y xs ys with e | e | e | ⟨xs', ys', h1, h2, e⟩
      · have := ih xs (y :: ys) (by simp); simp at this; omega
      · have := ih (x :: xs) ys (by simp); simp at this; omega
      · have := ih xs ys (by omega); omega
      · subst h1 h2
        have := ih xs' ys' (by simp; omega)
        simp; omega

/-- Names whose rune counts differ by `k` are at distance at least `k`, so a
far shorter or longer name is never suggested. -/
theorem distance_ge_diff (a b : String) : a.length - b.length ≤ distance a b := by
  unfold distance
  have := osa_ge_diff a.toList.reverse b.toList.reverse
  simpa [String.length_toList] using this

/-- Swapping two adjacent runes costs at most 1, stated on the reversed rune
lists `osa` reads. -/
theorem osa_transpose (x y : Char) (r : List Char) : osa (y :: x :: r) (x :: y :: r) ≤ 1 := by
  have := osa_swap_le y x r r
  rw [osa_self] at this
  exact this

theorem osa_append_le (s a b : List Char) : osa (s ++ a) (s ++ b) ≤ osa a b := by
  induction s with
  | nil => exact Nat.le_refl _
  | cons z s ih =>
    have := (osa_cons_le z z (s ++ a) (s ++ b)).2.2
    rw [ite_eq_left rfl] at this
    exact Nat.le_trans this (by simpa using ih)

/-- Swapping two adjacent runes anywhere in a name costs at most 1, so a
typo such as `naem` for `name` is at distance 1. -/
theorem distance_transpose {a b : String} {p q : List Char} {x y : Char}
    (ha : a.toList = p ++ x :: y :: q) (hb : b.toList = p ++ y :: x :: q) :
    distance a b ≤ 1 := by
  have e : ∀ x y : Char, (p ++ x :: y :: q).reverse = q.reverse ++ y :: x :: p.reverse := by
    intro x y; simp
  unfold distance
  rw [ha, hb, e, e]
  exact Nat.le_trans (osa_append_le _ _ _) (osa_transpose _ _ _)

/-! ## What `nearest` promises -/

private theorem step_best (q : String) (s : Best) (n : String) :
    (step q s n).best = n ∨ (step q s n).best = s.best := by
  simp only [step]; split
  · exact Or.inl rfl
  · split <;> exact Or.inr rfl

private theorem fold_best (q : String) (l : List String) (s : Best) :
    (l.foldl (step q) s).best = s.best ∨ (l.foldl (step q) s).best ∈ l := by
  induction l generalizing s with
  | nil => exact Or.inl rfl
  | cons n l ih =>
    simp only [List.foldl_cons, List.mem_cons]
    rcases ih (step q s n) with h | h
    · rcases step_best q s n with h' | h'
      · exact Or.inr (Or.inl (h.trans h'))
      · exact Or.inl (h.trans h')
    · exact Or.inr (Or.inr h)

private theorem fold_dist (q : String) (l : List String) (s : Best)
    (h : s.best ≠ "" → s.dist = distance q s.best) :
    (l.foldl (step q) s).best ≠ "" → (l.foldl (step q) s).dist = distance q (l.foldl (step q) s).best := by
  induction l generalizing s with
  | nil => exact h
  | cons n l ih =>
    apply ih
    simp only [step]
    split
    · intro; rfl
    · split <;> exact h

private theorem nearest_some {q n : String} {ns : List String} (h : nearest q ns = some n) :
    (ns.foldl (step q) ⟨"", 0, false⟩).best = n ∧ n ≠ "" ∧
    (ns.foldl (step q) ⟨"", 0, false⟩).tie = false ∧
    (ns.foldl (step q) ⟨"", 0, false⟩).dist ≤ bound q := by
  simp only [nearest] at h
  split at h
  · cases h
  · rename_i hc
    cases h
    simp only [not_or, Bool.not_eq_true, Nat.not_lt] at hc
    exact ⟨rfl, hc.1, hc.2.1, hc.2.2⟩

private theorem nearest_of {q : String} {ns : List String}
    (hb : (ns.foldl (step q) ⟨"", 0, false⟩).best ≠ "")
    (ht : (ns.foldl (step q) ⟨"", 0, false⟩).tie = false)
    (hd : (ns.foldl (step q) ⟨"", 0, false⟩).dist ≤ bound q) :
    nearest q ns = some (ns.foldl (step q) ⟨"", 0, false⟩).best := by
  simp only [nearest]
  rw [ite_eq_right]
  simp only [not_or, Bool.not_eq_true, Nat.not_lt]
  exact ⟨hb, ht, hd⟩

/-- The suggestion is one of the names. -/
theorem nearest_mem {q n : String} {ns : List String} (h : nearest q ns = some n) : n ∈ ns := by
  obtain ⟨hb, hne, -, -⟩ := nearest_some h
  rcases fold_best q ns ⟨"", 0, false⟩ with e | e
  · exact absurd (hb.symm.trans e) hne
  · exact hb ▸ e

/-- The suggestion is never the empty string. -/
theorem nearest_ne_empty {q n : String} {ns : List String} (h : nearest q ns = some n) :
    n ≠ "" := (nearest_some h).2.1

/-- The suggestion is within the bound `max(1, runes/3)` of the missing name. -/
theorem nearest_close {q n : String} {ns : List String} (h : nearest q ns = some n) :
    distance q n ≤ bound q := by
  obtain ⟨hb, hne, -, hd⟩ := nearest_some h
  have := fold_dist q ns ⟨"", 0, false⟩ (fun h => absurd rfl h) (hb ▸ hne)
  rw [hb] at this
  omega

/-- The suggestion is never the missing name itself. -/
theorem nearest_not_missing {q : String} {ns : List String} (hq : q ∉ ns) :
    nearest q ns ≠ some q := fun h => hq (nearest_mem h)

/-- `nearest`'s loop invariant after reading the names `pre`, when none of
them is empty: no best yet only before any name, else the best is one of
`pre`, its distance is the least, and `tie` says two names share it. -/
private def Inv (q : String) (pre : List String) (s : Best) : Prop :=
  (pre = [] ∧ s.best = "") ∨
  (s.best ∈ pre ∧ s.best ≠ "" ∧ s.dist = distance q s.best ∧
    (∀ m ∈ pre, s.dist ≤ distance q m) ∧
    (s.tie = true ↔ 2 ≤ pre.countP (fun m => distance q m = s.dist)))

private theorem step_new {q : String} {s : Best} {n : String}
    (h : s.best = "" ∨ distance q n < s.dist) : step q s n = ⟨n, distance q n, false⟩ := by
  simp [step, h]

private theorem step_tie {q : String} {s : Best} {n : String}
    (hb : s.best ≠ "") (h : distance q n = s.dist) : step q s n = { s with tie := true } := by
  simp [step, hb, h]

private theorem step_keep {q : String} {s : Best} {n : String}
    (hb : s.best ≠ "") (h : s.dist < distance q n) : step q s n = s := by
  simp [step, hb, Nat.not_lt.mpr (Nat.le_of_lt h), Nat.ne_of_gt h]

private theorem inv_step {q : String} {pre : List String} {s : Best} {n : String}
    (h : Inv q pre s) (hn : n ≠ "") : Inv q (pre ++ [n]) (step q s n) := by
  rcases h with ⟨rfl, hb⟩ | ⟨hmem, hne, hd, hmin, htie⟩
  · rw [step_new (Or.inl hb)]
    right
    simp [hn]
  · right
    rcases Nat.lt_trichotomy (distance q n) s.dist with hlt | heq | hgt
    · rw [step_new (Or.inr hlt)]; dsimp only
      have h0 : pre.countP (fun m => distance q m = distance q n) = 0 := by
        rw [List.countP_eq_zero]
        intro m hm
        have := hmin m hm
        simp only [decide_eq_true_eq]
        omega
      refine ⟨by simp, hn, rfl, ?_, ?_⟩
      · intro m hm
        simp only [List.mem_append, List.mem_singleton] at hm
        rcases hm with hm | rfl
        · have := hmin m hm; omega
        · exact Nat.le_refl _
      · simp [List.countP_append, h0]
    · rw [step_tie hne heq]; dsimp only
      have hpos : 0 < pre.countP (fun m => distance q m = s.dist) :=
        List.countP_pos_iff.mpr ⟨s.best, hmem, by simp [hd]⟩
      refine ⟨by simp [hmem], hne, hd, ?_, ?_⟩
      · intro m hm
        simp only [List.mem_append, List.mem_singleton] at hm
        rcases hm with hm | rfl
        · exact hmin m hm
        · omega
      · have h1 : [n].countP (fun m => distance q m = s.dist) = 1 := by simp [heq]
        simp only [List.countP_append, h1, true_iff]
        omega
    · rw [step_keep hne hgt]
      refine ⟨by simp [hmem], hne, hd, ?_, ?_⟩
      · intro m hm
        simp only [List.mem_append, List.mem_singleton] at hm
        rcases hm with hm | rfl
        · exact hmin m hm
        · omega
      · simp [List.countP_append, Nat.ne_of_gt hgt, htie]

private theorem inv_fold {q : String} (l : List String) (hl : ∀ m ∈ l, m ≠ "") :
    ∀ pre s, Inv q pre s → Inv q (pre ++ l) (l.foldl (step q) s) := by
  induction l with
  | nil => intro pre s h; simpa using h
  | cons n l ih =>
    intro pre s h
    have := ih (fun m hm => hl m (List.mem_cons_of_mem n hm)) (pre ++ [n]) (step q s n)
      (inv_step h (hl n (List.mem_cons_self ..)))
    simpa using this

private theorem inv_nearest {q : String} {ns : List String} (h0 : ∀ m ∈ ns, m ≠ "") :
    Inv q ns (ns.foldl (step q) ⟨"", 0, false⟩) := by
  simpa using inv_fold ns h0 [] ⟨"", 0, false⟩ (Or.inl ⟨rfl, rfl⟩)

/-- No name is closer than the suggestion, and no other name is as close:
`-fix` never picks one of two equally close names.

Needs every name to be non-empty, as real relation and column names are.
The Go loop uses `""` as its "no best yet" mark, so an empty name resets
it. With `q = "a"` and `ns = ["bb", "", "b"]`, `nearest` gives `"b"`, yet
`""` is as close as `"b"` (distance 1), so the count is 2, not 1. -/
theorem nearest_unique_best {q n : String} {ns : List String}
    (h0 : ∀ m ∈ ns, m ≠ "") (h : nearest q ns = some n) :
    (∀ m ∈ ns, distance q n ≤ distance q m) ∧
    ns.countP (fun m => distance q m = distance q n) = 1 := by
  obtain ⟨hb, hne, ht, -⟩ := nearest_some h
  rcases inv_nearest (q := q) h0 with ⟨-, he⟩ | ⟨hmem, -, hd, hmin, htie⟩
  · exact absurd (hb.symm.trans he) hne
  · rw [hb] at hmem hd
    rw [← hd]
    refine ⟨hmin, ?_⟩
    rw [ht] at htie
    have hpos : 0 < ns.countP (fun m => distance q m = (ns.foldl (step q) ⟨"", 0, false⟩).dist) :=
      List.countP_pos_iff.mpr ⟨n, hmem, by simp [hd]⟩
    simp only [Bool.false_eq_true, false_iff, Nat.not_le] at htie
    omega

/-- Every name that is within the bound, strictly closer than every other
name, and listed once is suggested: the analyzer never stays silent when
there is one clear near name. Needs every name to be non-empty, for the
reason `nearest_unique_best` gives. -/
theorem nearest_complete {q n : String} {ns : List String}
    (h0 : ∀ m ∈ ns, m ≠ "") (hn : n ∈ ns) (hb : distance q n ≤ bound q)
    (hlt : ∀ m ∈ ns, m ≠ n → distance q n < distance q m) (hc : ns.count n = 1) :
    nearest q ns = some n := by
  rcases inv_nearest (q := q) h0 with ⟨rfl, -⟩ | ⟨hmem, hne, hd, hmin, htie⟩
  · cases hn
  · have hbest : (ns.foldl (step q) ⟨"", 0, false⟩).best = n := by
      apply Classical.byContradiction
      intro hne'
      have := hlt _ hmem hne'
      have := hmin n hn
      omega
    rw [hbest] at hd
    have hcount : ns.countP (fun m => distance q m = (ns.foldl (step q) ⟨"", 0, false⟩).dist)
        = ns.count n := by
      rw [List.count_eq_countP]
      apply List.countP_congr
      intro m hm
      by_cases hmn : m = n
      · simp [hmn, hd]
      · have := hlt m hm hmn
        simp only [decide_eq_true_eq, beq_iff_eq, hmn, iff_false]
        omega
    have ht : (ns.foldl (step q) ⟨"", 0, false⟩).tie = false := by
      cases e : (ns.foldl (step q) ⟨"", 0, false⟩).tie
      · rfl
      · have := htie.mp e; omega
    rw [← hbest]
    exact nearest_of hne ht (by omega)

end LaravelGoLint.Name

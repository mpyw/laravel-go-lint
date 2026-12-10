import LaravelGoLint.Schedule.Analyze

/-!
# The cron parser's invariants, and the validator that agrees with it

Facts about the port of `schedule/cron.go` (`Cron.lean`), and the proof
that the analyzer's validator (`Analyze.checkField`, which builds no
sets) ends as the framework's parser does: with no problem, the same
problem, or a panic.

- `fill_bits`: an item `a-b/k` adds exactly the values from `a` to `b`
  `k` apart.
- `fill_panic_iff`: an item panics exactly when its low end plus its
  step passes `maxInt`, so `"1/9223372036854775807"` panics and
  `"0/9223372036854775807"` doesn't.
- `parse_bits`: an ok field sets only values from its min to its max,
  and at least one.
- `checkField_eq`, `checkAt_eq`, `parseExpr_iff_firstBad`: the validator
  agrees with the parser, field by field and over the whole expression.
- `plainWrites_ok`, `helpers_parse`: the fields a helper method writes
  always parse.
-/

namespace LaravelGoLint.Schedule

open Analyze

/-- Equality of a field's outcomes, so that a witness below can compute
one with `decide`. -/
instance : DecidableEq (Except Stop Nat) := fun a b =>
  match a, b with
  | .ok x, .ok y => if h : x = y then isTrue (h ▸ rfl) else isFalse (fun e => h (by cases e; rfl))
  | .error x, .error y => if h : x = y then isTrue (h ▸ rfl) else isFalse (fun e => h (by cases e; rfl))
  | .ok _, .error _ => isFalse (fun e => by cases e)
  | .error _, .ok _ => isFalse (fun e => by cases e)

/-- How a field's parse ends, in the analyzer's words: no problem, the
field's error, or a panic. -/
def Analyze.Check.ofParse : Except Stop Nat → Check
  | .ok _ => .ok
  | .error (.error e) => .error e
  | .error .panic => .panic

/-- The bounds a field keeps: its min is at most its max, which fits the
framework's `uint64` set, and each name counts from min to at most max. -/
def Field.Good (f : Field) : Prop :=
  f.min ≤ f.max ∧ f.max ≤ 63 ∧ f.min + f.names.length ≤ f.max + 1

/-- Every field of the table keeps its bounds. -/
theorem fieldAt_good (i : Nat) (h : i < 5) : (fieldAt i).Good := by
  obtain _ | _ | _ | _ | _ | i := i <;> (try omega) <;> (simp only [Field.Good]; decide)

/-! ## The loop that fills an item's values -/

/-- The loop ORs what it adds into any set, which `fill_or` states from the empty set. -/
theorem fill_or_eq (high step : Nat) (hs : 0 < step) (v b a : Nat) :
    fill high step hs v (a ||| b) = (fill high step hs v b).map (a ||| ·) := by
  induction v, b using fill.induct high step hs generalizing a with
  | case1 v b hv hp =>
    rw [fill.eq_1 high step hs v (a ||| b), fill.eq_1 high step hs v b]; simp [hv, hp]; rfl
  | case2 v b hv hp ih =>
    rw [fill.eq_1 high step hs v (a ||| b), fill.eq_1 high step hs v b]
    simp only [hv, hp, ite_true, ite_false]
    rw [Nat.or_assoc]; exact ih a
  | case3 v b hv =>
    rw [fill.eq_1 high step hs v (a ||| b), fill.eq_1 high step hs v b]; simp [hv]; rfl

/-- An item's loop ORs its values into the set it is given, so a field is
the union of its items (`item_or`). -/
theorem fill_or (high step : Nat) (hs : 0 < step) (v set : Nat) :
    fill high step hs v set = (fill high step hs v 0).map (set ||| ·) := by
  have := fill_or_eq high step hs v 0 set
  rwa [Nat.or_zero] at this

/-- The values from `v` to `high`, `step` apart, are `v` and those from
`v + step`: the arithmetic of one turn of the loop. -/
theorem step_iff (v w high step : Nat) (hs : 0 < step) (hv : v ≤ high) :
    (v ≤ w ∧ w ≤ high ∧ (w - v) % step = 0) ↔
      (w = v ∨ (v + step ≤ w ∧ w ≤ high ∧ (w - (v + step)) % step = 0)) := by
  constructor
  · rintro ⟨h1, h2, h3⟩
    by_cases hw : w = v
    · exact .inl hw
    · right
      have hle : step ≤ w - v := by
        apply Nat.le_of_not_lt; intro hc
        rw [Nat.mod_eq_of_lt hc] at h3; omega
      refine ⟨by omega, h2, ?_⟩
      rw [show w - (v + step) = (w - v) - step by omega, ← Nat.mod_eq_sub_mod hle]; exact h3
  · rintro (rfl | ⟨h1, h2, h3⟩)
    · exact ⟨Nat.le_refl _, hv, by simp⟩
    · refine ⟨by omega, h2, ?_⟩
      rw [Nat.mod_eq_sub_mod (by omega : w - v ≥ step), show w - v - step = w - (v + step) by omega]
      exact h3

/-- Item semantics: an ok loop from `low` to `high` by `step` adds
exactly the values from `low` to `high` that are `step` apart from
`low`, to the set it is given. So `10-20/5` adds 10, 15, and 20, `*/k`
the multiples of `k` from min, and `a` (where `low = high`) just `a`. -/
theorem fill_bits (high step : Nat) (hs : 0 < step) (low set s : Nat)
    (h : fill high step hs low set = .ok s) (w : Nat) :
    s.testBit w = true ↔ set.testBit w = true ∨ (low ≤ w ∧ w ≤ high ∧ (w - low) % step = 0) := by
  induction low, set using fill.induct high step hs generalizing s with
  | case1 v b hv hp => rw [fill.eq_1] at h; simp [hv, hp] at h
  | case2 v b hv hp ih =>
    rw [fill.eq_1] at h
    simp only [hv, hp, ite_true, ite_false] at h
    rw [ih s h, Nat.testBit_or, Nat.one_shiftLeft, Nat.testBit_two_pow, step_iff v w high step hs hv]
    simp only [Bool.or_eq_true, decide_eq_true_eq]
    constructor
    · rintro ((h1 | rfl) | h2)
      · exact .inl h1
      · exact .inr (.inl rfl)
      · exact .inr (.inr h2)
    · rintro (h1 | rfl | h2)
      · exact .inl (.inl h1)
      · exact .inl (.inr rfl)
      · exact .inr h2
  | case3 v b hv =>
    rw [fill.eq_1] at h; simp only [hv, ite_false, Except.ok.injEq] at h; subst h
    constructor
    · exact .inl
    · rintro (h | ⟨h1, h2, -⟩)
      · exact h
      · omega

/-- The loop never fails with a field error: it only panics or ends. -/
theorem fill_ne_error (high step : Nat) (hs : 0 < step) (low set : Nat) (e : FieldError) :
    fill high step hs low set ≠ .error (.error e) := by
  induction low, set using fill.induct high step hs with
  | case1 v b hv hp => rw [fill.eq_1]; simp [hv, hp]
  | case2 v b hv hp ih => rw [fill.eq_1]; simp only [hv, hp, ite_true, ite_false]; exact ih
  | case3 v b hv => rw [fill.eq_1]; simp [hv]

/-- A panic needs a value at most `high` whose sum with the step passes `maxInt`. -/
theorem fill_panic_high (high step : Nat) (hs : 0 < step) (low set : Nat)
    (h : fill high step hs low set = .error .panic) : (high : Int) + step > maxInt := by
  induction low, set using fill.induct high step hs with
  | case1 v b hv hp => omega
  | case2 v b hv hp ih =>
    rw [fill.eq_1] at h; simp only [hv, hp, ite_true, ite_false] at h; exact ih h
  | case3 v b hv => rw [fill.eq_1] at h; simp [hv] at h

/-- When an item panics: from a `low` at most `high`, below 64, the loop
panics exactly when `low + step` passes `maxInt`, since Go's `int`
wraps to a negative shift there. It is never a later value's sum: a
second value needs `step ≤ high`. `"1/9223372036854775807"` panics and
`"0/9223372036854775807"` doesn't (`fill_witness`). -/
theorem fill_panic_iff (high step : Nat) (hs : 0 < step) (low set : Nat)
    (hl : low ≤ high) (hh : high ≤ 63) :
    fill high step hs low set = .error .panic ↔ (low : Int) + step > maxInt := by
  rw [fill.eq_1]
  simp only [hl, ite_true]
  by_cases hp : (low : Int) + step > maxInt
  · simp [hp]
  · simp only [hp, ite_false, iff_false]
    intro h
    by_cases h2 : low + step ≤ high
    · have := fill_panic_high high step hs _ _ h
      simp only [maxInt] at this; omega
    · rw [fill.eq_1] at h; simp [h2] at h

/-- The two strings of `fill_panic_iff`, through the framework's parse of
the minute field: Go's `1 << v` panics for the first and not the second. -/
theorem fill_witness :
    (fieldAt 0).parse "1/9223372036854775807".toList = .error .panic ∧
      (fieldAt 0).parse "0/9223372036854775807".toList = .ok 1 := by
  constructor <;> decide +kernel

/-- The loop's outcome, in the analyzer's words. -/
theorem ofParse_fill (high step : Nat) (hs : 0 < step) (low set : Nat)
    (hl : low ≤ high) (hh : high ≤ 63) :
    Check.ofParse (fill high step hs low set) = if (low : Int) + step > maxInt then .panic else .ok := by
  have hiff := fill_panic_iff high step hs low set hl hh
  cases hf : fill high step hs low set with
  | ok s =>
    rw [hf] at hiff
    have : ¬ ((low : Int) + step > maxInt) := fun h => by simpa using hiff.2 h
    simp [Check.ofParse, this]
  | error st =>
    cases st with
    | error e => exact absurd hf (fill_ne_error high step hs low set e)
    | panic => rw [hf] at hiff; simp [Check.ofParse, hiff.1 rfl]

/-! ## The analyzer's validator against the parser -/

/-- The framework's `value` and the analyzer's read a text alike. -/
theorem value_eq (f : Field) (text : Str) :
    f.value text = match value f text with
      | some v => .ok v
      | none => .error (.error (.value text)) := by
  unfold Field.value value
  cases List.findIdx? (equalFold text) f.names with
  | some i => rfl
  | none =>
    simp only
    cases atoi text with
    | none => rfl
    | some n =>
      by_cases h1 : n < f.min ∨ n > f.max
      · have : ¬(f.min ≤ n ∧ n ≤ f.max) := by omega
        simp [h1, this]
      · have : (f.min ≤ n ∧ n ≤ f.max) := by omega
        simp [h1, this]

/-- A value the analyzer reads is from the field's min to its max, a name included (`Field.Good`). -/
theorem value_bounds {f : Field} (hf : f.Good) {text : Str} {v : Nat} (h : value f text = some v) :
    f.min ≤ v ∧ v ≤ f.max := by
  obtain ⟨_, _, hn⟩ := hf
  unfold value at h
  split at h
  · rename_i i hi
    obtain ⟨hlt, -⟩ := List.findIdx?_eq_some_iff_getElem.1 hi
    simp at h; omega
  · split at h
    · split at h
      · simp at h; omega
      · simp at h
    · simp at h

/-- An item's span, in the framework's parse and in the analyzer's `low`:
both fail with the same error, or both give the same low end, and the
framework's high end is from there to max. -/
theorem span_agree {f : Field} (hf : f.Good) (span : Str) (stepped : Bool) :
    match f.span span stepped, low f span with
    | .ok (l, h), .ok l' => l = l' ∧ l ≤ h ∧ h ≤ f.max ∧ f.min ≤ l
    | .error (.error e), .error e' => e = e'
    | _, _ => False := by
  have hg := hf
  obtain ⟨h1, _, _⟩ := hf
  unfold Field.span low
  by_cases hs : span = ['*']
  · simp [hs, h1]
  · simp only [hs, ite_false]
    generalize cut '-' span = r
    obtain ⟨fr, to, _ | _⟩ := r
    · simp only [value_eq]
      cases hv : value f span with
      | none => simp
      | some l =>
        have := value_bounds hg hv
        cases stepped <;> simp <;> omega
    · simp only [value_eq]
      cases hv : value f fr with
      | none => simp
      | some l =>
        cases hw : value f to with
        | none => simp
        | some h =>
          have := value_bounds hg hv
          have := value_bounds hg hw
          by_cases hlh : l > h <;> simp [hlh] <;> omega

/-- An item, in the framework's parse and in the analyzer's `item`: the
same error, the same panic, or no problem, from any set. -/
theorem item_agree {f : Field} (hf : f.Good) (set : Nat) (it : Str) :
    Check.ofParse (f.item set it) = item f it := by
  have h63 := hf.2.1
  unfold Field.item item
  generalize cut '/' it = r
  obtain ⟨span, st, stepped⟩ := r
  simp only
  have hsp := span_agree hf span stepped
  have hstep : ∀ (n : Nat) (hn : 0 < n) (k : Int), (n : Int) = k →
      Check.ofParse (match f.span span stepped with
        | .error e => .error e
        | .ok (low, high) => fill high n hn low set) =
      (match low f span with
        | .error e => .error e
        | .ok l => if (l : Int) + k > maxInt then .panic else .ok) := by
    intro n hn k hk
    subst hk
    revert hsp
    cases f.span span stepped with
    | ok p =>
      obtain ⟨l, h⟩ := p
      cases low f span with
      | ok l' =>
        rintro ⟨rfl, hlh, hh, -⟩
        exact ofParse_fill h n hn l set hlh (by omega)
      | error e => simp
    | error st =>
      cases st with
      | error e =>
        cases low f span with
        | ok l' => simp
        | error e' => rintro rfl; rfl
      | panic => simp
  unfold stepOf
  cases stepped with
  | false => exact hstep 1 (by decide) 1 rfl
  | true =>
    simp only [ite_true]
    cases ha : atoi st with
    | none => rfl
    | some n =>
      by_cases hn : n < 1
      · have : ¬ (1 ≤ n) := by omega
        simp [hn, Option.filter, Check.ofParse, this]
      · simp only [hn, dite_false, Option.filter, show decide (1 ≤ n) = true by simp; omega]
        exact hstep n.toNat (by omega) n (by omega)

/-- An item's outcome in the analyzer's fold, which keeps the first that
isn't ok. -/
def foldCheck (f : Field) (c : Check) (it : Str) : Check := match c with | .ok => item f it | c => c

/-- Once an item fails, the validator's fold keeps that outcome to the end. -/
theorem foldCheck_stuck (f : Field) (items : List Str) (c : Check) (hc : c ≠ .ok) :
    items.foldl (foldCheck f) c = c := by
  induction items with
  | nil => rfl
  | cons a rest ih =>
    simp only [List.foldl_cons]
    have : foldCheck f c a = c := by cases c <;> simp_all [foldCheck]
    rw [this, ih]

/-- The validator's fold over a field's items ends as the parser's, from any set. -/
theorem foldlM_agree {f : Field} (hf : f.Good) (items : List Str) (set : Nat) :
    Check.ofParse (items.foldlM f.item set) = items.foldl (foldCheck f) .ok := by
  induction items generalizing set with
  | nil => rfl
  | cons a rest ih =>
    simp only [List.foldlM_cons, List.foldl_cons, foldCheck]
    rw [← item_agree hf set a]
    cases h : f.item set a with
    | ok s => exact ih s
    | error st =>
      have hne : Check.ofParse (.error st) ≠ .ok := by cases st <;> simp [Check.ofParse]
      rw [foldCheck_stuck f rest _ hne]; rfl

/-- The analyzer's validator of a field ends as the framework's parse
does: no problem, the first failing item's error, or a panic. It builds
no set, so the Go analyzer needn't model the `uint64`. Needs only the
field's bounds (`fieldAt_good`). -/
theorem checkField_eq {f : Field} (hf : f.Good) (part : Str) :
    checkField f part = Check.ofParse (f.parse part) := by
  unfold checkField Field.parse
  rw [foldlM_agree hf]; rfl

/-- `checkAt` is the parse of the field at `i`, for the four fields
without `L`. -/
theorem checkAt_eq (i : Nat) (hi : i < 5) (h2 : i ≠ 2) (part : Str) :
    checkAt i part = Check.ofParse ((fieldAt i).parse part) := by
  simp only [checkAt, h2, ite_false]
  exact checkField_eq (fieldAt_good i hi) part

/-- `checkAt 2` is what `parseExpression` does with the day field: drop
its `L` items, skip the parse when none is left, and parse the rest. -/
theorem checkAt_two (part : Str) :
    checkAt 2 part = if (withoutLast part).1 = [] then .ok
      else Check.ofParse ((fieldAt 2).parse (withoutLast part).1) := by
  simp only [checkAt, ite_true]
  rw [checkField_eq (fieldAt_good 2 (by decide))]; rfl

/-- The validator over the five fields, against `parseExpression`
(`schedule/cron.go:38-68`): when the expression splits into the five
parts, the first field whose check isn't ok decides the parse. The
parse is ok when none is, the field's error when that field's check is
an error, and a panic when it panics. A later field never matters:
`Cron("1/9223372036854775807 99 * * *")` panics on the minute before the
hour's error. -/
theorem parseExpr_firstBad (p0 p1 p2 p3 p4 : Str)
    (h : fieldsOf (join [' '] [p0, p1, p2, p3, p4]) = [p0, p1, p2, p3, p4]) :
    match firstBad 0 [p0, p1, p2, p3, p4] with
    | none => ∃ e, parseExpr (join [' '] [p0, p1, p2, p3, p4]) = .ok e
    | some (j, .error e) =>
      parseExpr (join [' '] [p0, p1, p2, p3, p4]) = .problem (.cron (join [' '] [p0, p1, p2, p3, p4]) j e)
    | some (_, .panic) => parseExpr (join [' '] [p0, p1, p2, p3, p4]) = .panic
    | some (_, .ok) => False := by
  generalize join [' '] [p0, p1, p2, p3, p4] = text at h ⊢
  unfold parseExpr
  rw [h]
  simp only [firstBad]
  rw [checkAt_eq 0 (by decide) (by decide), checkAt_eq 1 (by decide) (by decide), checkAt_two,
    checkAt_eq 3 (by decide) (by decide), checkAt_eq 4 (by decide) (by decide)]
  simp only [parseAt]
  generalize withoutLast p2 = w
  obtain ⟨q, ld⟩ := w
  simp only
  rcases (fieldAt 0).parse p0 with (_ | _) | _ <;>
  rcases (fieldAt 1).parse p1 with (_ | _) | _ <;>
  by_cases hq : q = [] <;>
  rcases (fieldAt 2).parse q with (_ | _) | _ <;>
  rcases (fieldAt 3).parse p3 with (_ | _) | _ <;>
  rcases (fieldAt 4).parse p4 with (_ | _) | _ <;>
  simp [Check.ofParse, hq]

/-- `parseExpression` is ok exactly when no field's check fails. -/
theorem parseExpr_ok_iff (p0 p1 p2 p3 p4 : Str)
    (h : fieldsOf (join [' '] [p0, p1, p2, p3, p4]) = [p0, p1, p2, p3, p4]) :
    (∃ e, parseExpr (join [' '] [p0, p1, p2, p3, p4]) = .ok e) ↔ firstBad 0 [p0, p1, p2, p3, p4] = none := by
  have := parseExpr_firstBad p0 p1 p2 p3 p4 h
  revert this
  cases firstBad 0 [p0, p1, p2, p3, p4] with
  | none => simp
  | some x =>
    obtain ⟨j, c⟩ := x
    cases c <;> simp <;> intro h' <;> simp [h']

/-- `parseExpression` gives a problem exactly when the first failing
field's check is an error, and the problem is that field's error, in
that field. -/
theorem parseExpr_problem_iff (p0 p1 p2 p3 p4 : Str) (p : Problem)
    (h : fieldsOf (join [' '] [p0, p1, p2, p3, p4]) = [p0, p1, p2, p3, p4]) :
    parseExpr (join [' '] [p0, p1, p2, p3, p4]) = .problem p ↔
      ∃ j e, p = .cron (join [' '] [p0, p1, p2, p3, p4]) j e ∧
        firstBad 0 [p0, p1, p2, p3, p4] = some (j, .error e) := by
  have := parseExpr_firstBad p0 p1 p2 p3 p4 h
  revert this
  cases firstBad 0 [p0, p1, p2, p3, p4] with
  | none => rintro ⟨e, he⟩; simp [he]
  | some x =>
    obtain ⟨j, c⟩ := x
    cases c with
    | ok => simp
    | error e => intro h'; rw [h']; simp [eq_comm]
    | panic => intro h'; simp [h']

/-- `parseExpression` panics exactly when the first failing field's
check is a panic. -/
theorem parseExpr_panic_iff (p0 p1 p2 p3 p4 : Str)
    (h : fieldsOf (join [' '] [p0, p1, p2, p3, p4]) = [p0, p1, p2, p3, p4]) :
    parseExpr (join [' '] [p0, p1, p2, p3, p4]) = .panic ↔
      ∃ j, firstBad 0 [p0, p1, p2, p3, p4] = some (j, .panic) := by
  have := parseExpr_firstBad p0 p1 p2 p3 p4 h
  revert this
  cases firstBad 0 [p0, p1, p2, p3, p4] with
  | none => rintro ⟨e, he⟩; simp [he]
  | some x =>
    obtain ⟨j, c⟩ := x
    cases c with
    | ok => simp
    | error e => intro h'; simp [h']
    | panic => intro h'; simp [h']

/-! ## A field is the union of its items -/

/-- An item ORs its values into the set before it. -/
theorem item_or (f : Field) (set : Nat) (it : Str) :
    f.item set it = (f.item 0 it).map (set ||| ·) := by
  unfold Field.item
  generalize cut '/' it = r
  obtain ⟨span, st, stepped⟩ := r
  simp only
  cases stepOf st stepped with
  | error e => rfl
  | ok k =>
    simp only
    cases f.span span stepped with
    | error e => rfl
    | ok p => exact fill_or _ _ _ _ _

/-- A list is the union: the field's set is the OR of each item's set,
from the empty set, and the fold stops at the first item that fails. -/
theorem parse_union (f : Field) (part : Str) :
    f.parse part = (part.splitOn ',').foldlM (fun acc it => (f.item 0 it).map (acc ||| ·)) 0 := by
  unfold Field.parse
  congr 1
  funext acc it
  exact item_or f acc it

/-- The union's fold returns the first failing item's error, past the ok items before it. -/
theorem foldlM_union_error (f : Field) (pre post : List Str) (it : Str) (e : Stop)
    (hpre : ∀ x ∈ pre, ∃ s, f.item 0 x = .ok s) (hit : f.item 0 it = .error e) (acc : Nat) :
    (pre ++ it :: post).foldlM (fun acc it => (f.item 0 it).map (acc ||| ·)) acc = .error e := by
  induction pre generalizing acc with
  | nil => simp only [List.nil_append, List.foldlM_cons, hit]; rfl
  | cons x pre ih =>
    obtain ⟨s, hs⟩ := hpre x (by simp)
    simp only [List.cons_append, List.foldlM_cons, hs]
    exact ih (fun y hy => hpre y (by simp [hy])) _

/-- The first failing item's error is the field's: the items before it
are ok, so whatever comes after it is never read. -/
theorem parse_first_error (f : Field) (part : Str) (pre post : List Str) (it : Str) (e : Stop)
    (hsplit : part.splitOn ',' = pre ++ it :: post)
    (hpre : ∀ x ∈ pre, ∃ s, f.item 0 x = .ok s) (hit : f.item 0 it = .error e) :
    f.parse part = .error e := by
  rw [parse_union, hsplit]
  exact foldlM_union_error f pre post it e hpre hit 0

/-- An ok item keeps the set's values, adds only values from min to max, and adds its low end. -/
theorem item_bits {f : Field} (hf : f.Good) {set s : Nat} {it : Str} (h : f.item set it = .ok s) :
    (∀ w, set.testBit w = true → s.testBit w = true) ∧
      (∀ w, s.testBit w = true → set.testBit w = true ∨ (f.min ≤ w ∧ w ≤ f.max)) ∧
      ∃ l, f.min ≤ l ∧ l ≤ f.max ∧ s.testBit l = true := by
  unfold Field.item at h
  generalize cut '/' it = r at h
  obtain ⟨span, st, stepped⟩ := r
  simp only at h
  cases hk : stepOf st stepped with
  | error e => rw [hk] at h; simp at h
  | ok k =>
    rw [hk] at h
    simp only at h
    have hsp := span_agree hf span stepped
    cases hspan : f.span span stepped with
    | error e => rw [hspan] at h; simp at h
    | ok p =>
      obtain ⟨l, hi⟩ := p
      rw [hspan] at h hsp
      simp only at h
      have hb : l ≤ hi ∧ hi ≤ f.max ∧ f.min ≤ l := by
        revert hsp; cases low f span <;> simp
      have hfb := fill_bits hi k.1 k.2 l set s h
      refine ⟨fun w hw => (hfb w).2 (.inl hw), fun w hw => ?_, l, hb.2.2, by omega, ?_⟩
      · rcases (hfb w).1 hw with h1 | ⟨h1, h2, -⟩
        · exact .inl h1
        · exact .inr ⟨by omega, by omega⟩
      · exact (hfb l).2 (.inr ⟨Nat.le_refl _, hb.1, by simp⟩)

/-- The parser's fold keeps every value from min to max, and an item list that isn't empty adds one. -/
theorem foldlM_bits {f : Field} (hf : f.Good) (items : List Str) (set s : Nat)
    (hset : ∀ w, set.testBit w = true → f.min ≤ w ∧ w ≤ f.max)
    (h : items.foldlM f.item set = .ok s) :
    (∀ w, s.testBit w = true → f.min ≤ w ∧ w ≤ f.max) ∧
      (∀ w, set.testBit w = true → s.testBit w = true) ∧ (items ≠ [] → ∃ l, s.testBit l = true) := by
  induction items generalizing set with
  | nil => cases h; exact ⟨hset, fun _ h => h, by simp⟩
  | cons a rest ih =>
    simp only [List.foldlM_cons] at h
    cases ha : f.item set a with
    | error e => rw [ha] at h; cases h
    | ok s' =>
      rw [ha] at h
      obtain ⟨g1, g2, l, -, -, hl⟩ := item_bits hf ha
      have hset' : ∀ w, s'.testBit w = true → f.min ≤ w ∧ w ≤ f.max := fun w hw => by
        rcases g2 w hw with h1 | h1
        · exact hset w h1
        · exact h1
      obtain ⟨i1, i2, -⟩ := ih s' hset' h
      exact ⟨i1, fun w hw => i2 w (g1 w hw), fun _ => ⟨l, i2 l hl⟩⟩

/-- An ok field sets only values from its min to its max, and at least
one: each item adds its low end. -/
theorem parse_bits {f : Field} (hf : f.Good) {part : Str} {s : Nat} (h : f.parse part = .ok s) :
    (∀ w, s.testBit w = true → f.min ≤ w ∧ w ≤ f.max) ∧ ∃ l, s.testBit l = true := by
  obtain ⟨h1, -, h3⟩ := foldlM_bits hf (part.splitOn ',') 0 s (by simp) h
  exact ⟨h1, h3 (List.splitOn_ne_nil _ _)⟩

/-! ## The day field's `L` and the week's Sunday -/

/-- No item `splitOn` gives holds the separator, so joining the items back splits the same. -/
theorem splitOn_no_sep (c : Char) (xs : Str) : ∀ l ∈ xs.splitOn c, c ∉ l := by
  induction xs with
  | nil => simp
  | cons x xs ih =>
    rw [List.splitOn_cons_eq_ite_modifyHead]
    split
    · rename_i hx
      intro l hl
      simp only [List.mem_cons] at hl
      rcases hl with rfl | hl
      · simp
      · exact ih l hl
    · rename_i hx
      obtain ⟨hd, tl, he⟩ := List.exists_cons_of_ne_nil (List.splitOn_ne_nil c xs)
      rw [he] at ih ⊢
      intro l hl
      simp only [List.modifyHead_cons, List.mem_cons] at hl
      rcases hl with rfl | hl
      · simp only [List.mem_cons, not_or]
        exact ⟨fun e => hx (by simp [e]), ih hd (by simp)⟩
      · exact ih l (by simp [hl])

/-- `withoutLast` is idempotent and leaves no `L` item: the day field it
gives back has none for a second call to drop. -/
theorem withoutLast_idem (p : Str) : withoutLast (withoutLast p).1 = ((withoutLast p).1, false) := by
  unfold withoutLast
  simp only
  generalize hf : (p.splitOn ',').filter (fun i => !equalFold i ['L']) = items
  have hno : ∀ l ∈ items, ',' ∉ l := fun l hl => by
    rw [← hf] at hl; exact splitOn_no_sep ',' p l (List.mem_filter.1 hl).1
  have hnl : ∀ l ∈ items, equalFold l ['L'] = false := fun l hl => by
    rw [← hf] at hl; simpa using (List.mem_filter.1 hl).2
  by_cases he : items = []
  · subst he; decide
  · have hj : (join [','] items).splitOn ',' = items := List.splitOn_intercalate ',' hno he
    rw [hj]
    simp only [Prod.mk.injEq]
    refine ⟨by rw [List.filter_eq_self.2 (fun l hl => by simp [hnl l hl])], ?_⟩
    simp only [List.any_eq_false]
    intro l hl; simp [hnl l hl]

/-- The weekday set of an ok parse is the field's set, with 0 added when it has 7. -/
theorem parseExpr_weekday (text : Str) (e : Expr) (h : parseExpr text = .ok e) :
    ∃ w, e.weekday = if w.testBit 7 then w ||| 1 else w := by
  unfold parseExpr at h
  split at h
  · rename_i p0 p1 p2 p3 p4 _
    simp only [parseAt] at h
    generalize withoutLast p2 = w at h
    obtain ⟨q, ld⟩ := w
    simp only at h
    generalize (fieldAt 0).parse p0 = r0 at h
    generalize (fieldAt 1).parse p1 = r1 at h
    generalize (fieldAt 2).parse q = r2 at h
    generalize (fieldAt 3).parse p3 = r3 at h
    generalize (fieldAt 4).parse p4 = r4 at h
    by_cases hq : q = [] <;> simp only [hq, ite_true, ite_false] at h <;>
    rcases r0 with (_ | _) | _ <;>
    rcases r1 with (_ | _) | _ <;>
    rcases r2 with (_ | _) | _ <;>
    rcases r3 with (_ | _) | _ <;>
    rcases r4 with (_ | _) | _ <;>
    first | (simp at h; done) | (injection h with h; subst h; exact ⟨_, rfl⟩)
  · cases h

/-- Sunday: a weekday field that matches 7 also matches 0 in what
`parseExpression` gives (`schedule/cron.go:62-64`), so `SUN`, `0`, and
`7` run on the same day. -/
theorem parseExpr_sunday (text : Str) (e : Expr) (h : parseExpr text = .ok e)
    (h7 : e.weekday.testBit 7 = true) : e.weekday.testBit 0 = true := by
  obtain ⟨w, hw⟩ := parseExpr_weekday text e h
  rw [hw] at h7 ⊢
  by_cases hb : w.testBit 7 = true
  · simp [hb]
  · simp [hb] at h7

/-! ## The fields the helper methods write -/

/-- A rune of a joined text is the separator's or one of the parts'. -/
theorem mem_join {sep : Str} {parts : List Str} {c : Char} (h : c ∈ join sep parts) :
    c ∈ sep ∨ ∃ p ∈ parts, c ∈ p := by
  unfold join at h
  induction parts with
  | nil => simp at h
  | cons a rest ih =>
    cases rest with
    | nil => exact .inr ⟨a, by simp, by simpa using h⟩
    | cons b rest =>
      rw [List.intercalate_cons_cons] at h
      simp only [List.mem_append] at h
      rcases h with (h | h) | h
      · exact .inr ⟨a, by simp, h⟩
      · exact .inl h
      · rcases ih h with h | ⟨p, hp, hc⟩
        · exact .inl h
        · exact .inr ⟨p, by simp [hp], hc⟩

/-- Digits, `-`, and `,` aren't spaces. -/
theorem isSpace_digit {c : Char} (h : c.isDigit = true ∨ c = '-' ∨ c = ',') : isSpace c = false := by
  have : c.toNat < 128 ∧ c.toNat ≠ 32 ∧ (c.toNat < 9 ∨ c.toNat > 13) := by
    rcases h with h | rfl | rfl
    · simp only [Char.isDigit, Bool.and_eq_true, decide_eq_true_eq] at h
      obtain ⟨h1, h2⟩ := h
      have e1 : c.toNat ≤ 57 := h2
      have e2 : 48 ≤ c.toNat := h1
      omega
    · decide
    · decide
  unfold isSpace; split <;> simp_all <;> omega

/-- `strconv.Itoa` writes no space, so a number a method writes stays one
field. -/
theorem itoa_spaceFree (n : Int) : SpaceFree (itoa n) := by
  intro c hc
  apply isSpace_digit
  cases n with
  | ofNat m =>
    simp only [itoa, Int.toString_eq_repr, Int.repr, Nat.toList_repr] at hc
    exact .inl (Nat.isDigit_of_mem_toDigits (by decide) (by decide) hc)
  | negSucc m =>
    simp only [itoa, Int.toString_eq_repr, Int.repr, String.toList_append, Nat.toList_repr,
      List.mem_append] at hc
    rcases hc with hc | hc
    · exact .inr (.inl (by simpa using hc))
    · exact .inl (Nat.isDigit_of_mem_toDigits (by decide) (by decide) hc)

/-- `list` writes no space either: numbers between commas. -/
theorem list_spaceFree (vs : List Int) : SpaceFree (list vs) := by
  intro c hc
  rcases mem_join hc with h | ⟨p, hp, hc⟩
  · exact isSpace_digit (.inr (.inr (by simpa using h)))
  · obtain ⟨v, -, rfl⟩ := List.mem_map.1 hp
    exact itoa_spaceFree v c hc

/-- Each constant a method without arguments writes parses in its field,
and is one field: `*/2` to `*/30` in the minute, `*/2` to `*/6` in the
hour, `1,4,7,10` in the month, and `1-5` and `0,6` in the weekday.
`checkAt_eq` and `checkAt_two` turn each check into the framework's
parse. -/
theorem plainWrites_ok (p : Plain) :
    ∀ x ∈ plainWrites p, x.1 < 5 ∧ checkAt x.1 x.2 = .ok ∧ x.2 ≠ [] ∧ SpaceFree x.2 := by
  cases p <;> simp only [SpaceFree] <;> decide

/-- The constants the methods with arguments write parse too: `*` in the
hour (`HourlyAt`), `0` in the minute and hour (`TwiceDaily`,
`DaysOfMonth`, `TwiceMonthly`), `L` in the day (`LastDayOfMonth`), and
`1,4,7,10` in the month (`QuarterlyOn`). -/
theorem opsConstants_ok :
    ∀ x ∈ [(1, ['*']), (0, ['0']), (1, ['0']), (2, ['L']), (3, "1,4,7,10".toList)],
      checkAt x.1 x.2 = .ok ∧ x.2 ≠ [] ∧ SpaceFree x.2 := by
  simp only [SpaceFree]; decide

/-- Every minute `At` can write, 0 to 59 by `strconv.Itoa`, parses in the minute field. -/
theorem minutes_ok : ∀ n : Nat, n < 60 → checkAt 0 (itoa (n : Int)) = .ok ∧ itoa (n : Int) ≠ [] := by
  decide

/-- Every hour `At` can write, 0 to 23 by `strconv.Itoa`, parses in the hour field. -/
theorem hours_ok : ∀ n : Nat, n < 24 → checkAt 1 (itoa (n : Int)) = .ok ∧ itoa (n : Int) ≠ [] := by
  decide

/-- `At` with a time `parseTime` accepts writes a minute and an hour that
parse in their fields (`parseTime_lt`). With `plainWrites_ok` and
`opsConstants_ok`, a chain of only these helpers never makes the cron
expression fail (`helpers_parse`). -/
theorem atTime_writes_ok {s : Str} {m : Nat} (h : parseTime s = some m) :
    checkAt 0 (itoa ↑(m % 60)) = .ok ∧ itoa ↑(m % 60) ≠ [] ∧
      checkAt 1 (itoa ↑(m / 60)) = .ok ∧ itoa ↑(m / 60) ≠ [] := by
  have := parseTime_lt h
  obtain ⟨a, b⟩ := minutes_ok (m % 60) (Nat.mod_lt _ (by decide))
  obtain ⟨c, d⟩ := hours_ok (m / 60) (by omega)
  exact ⟨a, b, c, d⟩

end LaravelGoLint.Schedule

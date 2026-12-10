import LaravelGoLint.Schedule.Text

/-!
# The framework's time of day

`parseTime` (`schedule/task.go:377-384` of `go.laravel.com` v0.3.0) calls
`time.Parse("15:04", text)`. With that layout, Go's `time.Parse`
(`time/format.go`, Go 1.27) reads `15` as `stdHour` with `getnum(value,
false)`, so one or two digits below 24 (`:1145-1149`), then the literal
`:`, then `04` as `stdZeroMinute` with `getnum(value, true)`, so exactly
two digits below 60, and fails on any text left over (`:1081-1083`).

`parseTime_iff` states the strings it accepts, and `parseTime_lt` that
the minutes are within a day.
-/

namespace LaravelGoLint.Schedule

/-- An ASCII digit's value. -/
def digitVal (c : Char) : Nat := c.toNat - '0'.toNat

/-- `getnum` (`time/format.go:926-937`): one or two leading digits, or
exactly two when `fixed`, and the rest. -/
def getnum (s : Str) (fixed : Bool) : Option (Nat × Str) :=
  match s with
  | d0 :: rest =>
    if !d0.isDigit then none
    else match rest with
      | d1 :: rest' =>
        if d1.isDigit then some (digitVal d0 * 10 + digitVal d1, rest')
        else if fixed then none else some (digitVal d0, rest)
      | [] => if fixed then none else some (digitVal d0, [])
  | [] => none

/-- `parseTime`: the minutes after midnight of a time such as `13:00`, or
none where the framework returns `"the time %q isn't a time of day such
as 13:00"`. The steps are `time.Parse`'s, in its order. -/
def parseTime (s : Str) : Option Nat :=
  match getnum s false with
  | none => none
  | some (hour, r) =>
    if hour ≥ 24 then none
    else match r with
      | ':' :: r =>
        match getnum r true with
        | none => none
        | some (min, r) => if min ≥ 60 then none else if r ≠ [] then none else some (hour * 60 + min)
      | _ => none

theorem digitVal_lt {c : Char} (h : c.isDigit) : digitVal c < 10 := by
  simp only [Char.isDigit, Bool.and_eq_true, decide_eq_true_eq] at h
  obtain ⟨h1, h2⟩ := h
  have e1 : c.toNat ≤ 57 := h2
  simp [digitVal]; omega

theorem getnum_fixed (s r : Str) (n : Nat) :
    getnum s true = some (n, r) ↔
      ∃ a b, s = a :: b :: r ∧ a.isDigit ∧ b.isDigit ∧ n = digitVal a * 10 + digitVal b := by
  match s with
  | [] => simp [getnum]
  | [a] => simp [getnum]
  | a :: b :: t =>
    cases ha : a.isDigit <;> cases hb : b.isDigit <;> simp [getnum, ha, hb] <;> grind

theorem getnum_loose (s r : Str) (n : Nat) :
    getnum s false = some (n, r) ↔
      (∃ a, s = a :: r ∧ a.isDigit ∧ (∀ b r', r = b :: r' → b.isDigit = false) ∧ n = digitVal a) ∨
      (∃ a b, s = a :: b :: r ∧ a.isDigit ∧ b.isDigit ∧ n = digitVal a * 10 + digitVal b) := by
  match s with
  | [] => simp [getnum]
  | [a] => cases ha : a.isDigit <;> simp [getnum, ha] <;> grind
  | a :: b :: t =>
    cases ha : a.isDigit <;> cases hb : b.isDigit <;> simp [getnum, ha, hb] <;> grind

theorem parseTime_some (s : Str) (m : Nat) :
    parseTime s = some m ↔
      ∃ hour a b, getnum s false = some (hour, [':', a, b]) ∧ hour < 24 ∧
        a.isDigit ∧ b.isDigit ∧ digitVal a * 10 + digitVal b < 60 ∧
          m = hour * 60 + digitVal a * 10 + digitVal b := by
  unfold parseTime
  split
  · grind
  · rename_i hour r hg
    split
    · grind
    · split
      · rename_i r'
        split
        · rename_i hn
          have := fun a b => (getnum_fixed [a, b] [] (digitVal a * 10 + digitVal b)).2
          grind
        · rename_i mn r'' hn
          obtain ⟨a, b, rfl, ha, hb, rfl⟩ := (getnum_fixed _ _ _).1 hn
          grind
      · grind

/-- The strings `parseTime` accepts: an hour of one or two digits below
24, a colon, and two digits below 60. So `8:00` and `08:00` are times,
and `8am`, `24:00`, `8:0`, and ` 8:00` aren't. -/
theorem parseTime_iff (s : Str) (m : Nat) :
    parseTime s = some m ↔
      (∃ h a b, s = [h, ':', a, b] ∧ h.isDigit ∧ a.isDigit ∧ b.isDigit ∧
        digitVal a * 10 + digitVal b < 60 ∧ m = digitVal h * 60 + digitVal a * 10 + digitVal b) ∨
      (∃ h1 h2 a b, s = [h1, h2, ':', a, b] ∧ h1.isDigit ∧ h2.isDigit ∧ a.isDigit ∧ b.isDigit ∧
        digitVal h1 * 10 + digitVal h2 < 24 ∧ digitVal a * 10 + digitVal b < 60 ∧
        m = (digitVal h1 * 10 + digitVal h2) * 60 + digitVal a * 10 + digitVal b) := by
  rw [parseTime_some]
  constructor
  · rintro ⟨hour, a, b, hg, h24, ha, hb, h60, rfl⟩
    rcases (getnum_loose _ _ _).1 hg with ⟨h, rfl, hh, -, rfl⟩ | ⟨h1, h2, rfl, hh1, hh2, rfl⟩
    · exact .inl ⟨h, a, b, rfl, hh, ha, hb, h60, rfl⟩
    · exact .inr ⟨h1, h2, a, b, rfl, hh1, hh2, ha, hb, h24, h60, rfl⟩
  · rintro (⟨h, a, b, rfl, hh, ha, hb, h60, rfl⟩ | ⟨h1, h2, a, b, rfl, hh1, hh2, ha, hb, h24, h60, rfl⟩)
    · refine ⟨digitVal h, a, b, (getnum_loose _ _ _).2 (.inl ⟨h, rfl, hh, ?_, rfl⟩), ?_, ha, hb, h60, rfl⟩
      · intro c r' e; cases e; rfl
      · have := digitVal_lt hh; omega
    · exact ⟨_, a, b, (getnum_loose _ _ _).2 (.inr ⟨h1, h2, rfl, hh1, hh2, rfl⟩), h24, ha, hb, h60, rfl⟩

/-- A time is within the day, so `At` writes a minute below 60 and an
hour below 24. -/
theorem parseTime_lt {s : Str} {m : Nat} (h : parseTime s = some m) : m < 24 * 60 := by
  obtain ⟨hour, a, b, -, h24, -, -, h60, rfl⟩ := (parseTime_some s m).1 h
  omega

end LaravelGoLint.Schedule

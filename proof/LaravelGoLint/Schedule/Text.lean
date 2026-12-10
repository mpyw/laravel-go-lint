/-!
# The standard library's text functions that the scheduler calls

`go.laravel.com/schedule` (v0.3.0) parses cron expressions, times, and
command lines with Go's `strings`, `strconv`, and `unicode` packages.
These are ports of the functions it calls, at Go 1.27, over text as a
list of runes. Go strings may hold bytes that aren't UTF-8; the analyzer
reads only constants that are (`utf8.ValidString`), and is silent on the
rest, so a list of `Char` is every string it reads.

Both sides use these ports: the framework's model and the analyzer's.
The Go analyzer calls the standard library itself, and the differential
tests hold these ports to it.
-/

namespace LaravelGoLint.Schedule

/-- A Go string, as its runes. -/
abbrev Str := List Char

/-- `unicode.IsSpace` (`unicode/graphic.go:128`): the Latin-1 spaces it
lists, then the `White_Space` table (`unicode/tables.go:9029`). -/
def isSpace (c : Char) : Bool :=
  match c.toNat with
  | 0x09 | 0x0A | 0x0B | 0x0C | 0x0D | 0x20 | 0x85 | 0xA0
  | 0x1680 | 0x2028 | 0x2029 | 0x202F | 0x205F | 0x3000 => true
  | n => 0x2000 ≤ n && n ≤ 0x200A

/-- `strings.Fields` after a run of runes in `cur`, reversed. -/
def fieldsFrom (cur : Str) : Str → List Str
  | [] => if cur = [] then [] else [cur.reverse]
  | c :: cs =>
    if isSpace c then
      if cur = [] then fieldsFrom [] cs else cur.reverse :: fieldsFrom [] cs
    else fieldsFrom (c :: cur) cs

/-- `strings.Fields`: the runs of runes between spaces, none empty. -/
def fieldsOf (s : Str) : List Str := fieldsFrom [] s

/-- `strings.TrimSpace`: `s` without its leading and trailing spaces. -/
def trimSpace (s : Str) : Str :=
  ((s.dropWhile isSpace).reverse.dropWhile isSpace).reverse

/-- `strings.Join`. -/
def join (sep : Str) (parts : List Str) : Str := sep.intercalate parts

/-- `strings.Cut`: the text before and after the first `sep`, and whether
there is one. -/
def cut (sep : Char) : Str → Str × Str × Bool
  | [] => ([], [], false)
  | c :: cs =>
    if c = sep then ([], cs, true)
    else let (a, b, f) := cut sep cs; (c :: a, b, f)

/-- The value of ASCII digits, or none when there are none or one isn't a
digit. -/
def digits : Str → Option Nat
  | [] => none
  | [d] => if d.isDigit then some (d.toNat - '0'.toNat) else none
  | d :: ds =>
    if d.isDigit then (digits ds).map fun n => (d.toNat - '0'.toNat) * 10 ^ ds.length + n
    else none

/-- The largest `int` on a 64-bit platform. -/
def maxInt : Int := 2 ^ 63 - 1

/-- `strconv.Atoi` (`strconv/atoi.go`): an optional sign, then ASCII
digits, whose value is an `int`. Both its fast path and `ParseInt` read
this way, with base 10, so neither a prefix nor an underscore. -/
def atoi (s : Str) : Option Int :=
  let (neg, ds) := match s with
    | '-' :: r => (true, r)
    | '+' :: r => (false, r)
    | r => (false, r)
  match digits ds with
  | none => none
  | some n =>
    let v : Int := if neg then -(n : Int) else n
    if -(2 ^ 63) ≤ v ∧ v ≤ maxInt then some v else none

/-- `strconv.Itoa`. -/
def itoa (n : Int) : Str := (toString n).toList

/-- Whether `strings.EqualFold` matches the rune `r` with the ASCII
upper-case letter `c`: Unicode simple folding puts with `c` its lower
case, and with `K` and `S` the Kelvin sign and the long s, too (`caseOrbit`
in `unicode/tables.go`). Every other ASCII letter folds only with its
other case. -/
def foldsWith (c r : Char) : Bool :=
  r == c || r == c.toLower || (c == 'K' && r == 'K') || (c == 'S' && r == 'ſ')

/-- `strings.EqualFold(s, name)` for a `name` of ASCII upper-case letters,
which every name the scheduler compares is. -/
def equalFold (s name : Str) : Bool :=
  s.length == name.length && (s.zip name).all fun (r, c) => foldsWith c r

/-- No rune of `s` is a space. -/
def SpaceFree (s : Str) : Prop := ∀ c ∈ s, isSpace c = false

theorem fieldsFrom_append (cur w rest : Str) (hw : SpaceFree w) :
    fieldsFrom cur (w ++ rest) = fieldsFrom (w.reverse ++ cur) rest := by
  induction w generalizing cur with
  | nil => rfl
  | cons c w ih =>
    have hc : isSpace c = false := hw c (by simp)
    simp only [List.cons_append, fieldsFrom, hc, Bool.false_eq_true, ite_false]
    rw [ih _ (fun x hx => hw x (by simp [hx]))]
    simp

theorem fieldsFrom_nil (cur : Str) : fieldsFrom cur [] = if cur = [] then [] else [cur.reverse] := by
  simp [fieldsFrom]

theorem isSpace_space : isSpace ' ' = true := by decide

/-- Joining space-free words with a space and splitting the result gives
the words that aren't empty: `Check` parses the fields joined
(`schedule/task.go:293-295`), so a field a method left empty drops out,
and the expression has fewer than five. -/
theorem fieldsOf_join (fs : List Str) (h : ∀ f ∈ fs, SpaceFree f) :
    fieldsOf (join [' '] fs) = fs.filter (· ≠ []) := by
  induction fs with
  | nil => rfl
  | cons f rest ih =>
    have hf := h f (by simp)
    cases rest with
    | nil =>
      simp only [join, List.intercalate_singleton, fieldsOf]
      rw [← List.append_nil f, fieldsFrom_append _ _ _ hf]
      simp [fieldsFrom_nil]
      split <;> simp_all
    | cons g rest =>
      have : join [' '] (f :: g :: rest) = f ++ ' ' :: join [' '] (g :: rest) := by
        simp [join, List.intercalate_cons_cons]
      rw [fieldsOf, this, fieldsFrom_append _ _ _ hf]
      simp only [List.append_nil, fieldsFrom, isSpace_space, ite_true, List.reverse_eq_nil_iff,
        List.reverse_reverse]
      have ih' := ih (fun x hx => h x (by simp_all))
      simp only [fieldsOf] at ih'
      rw [ih']
      split <;> simp_all

theorem fieldsFrom_spaceFree (cur s : Str) (hc : SpaceFree cur) :
    ∀ w ∈ fieldsFrom cur s, w ≠ [] ∧ SpaceFree w := by
  induction s generalizing cur with
  | nil =>
    simp only [fieldsFrom]
    split
    · simp
    · intro w hw; simp at hw; subst hw
      refine ⟨by simp_all, fun x hx => hc x (by simpa using hx)⟩
  | cons c s ih =>
    simp only [fieldsFrom]
    split
    · split
      · exact ih [] (by simp [SpaceFree])
      · intro w hw
        simp only [List.mem_cons] at hw
        rcases hw with rfl | hw
        · exact ⟨by simp_all, fun x hx => hc x (by simpa using hx)⟩
        · exact ih [] (by simp [SpaceFree]) w hw
    · rename_i hs
      exact ih (c :: cur) (by
        intro x hx; simp at hx; rcases hx with rfl | hx
        · simpa using hs
        · exact hc x hx)

/-- `strings.Fields` gives no empty word and no word with a space. -/
theorem fieldsOf_spaceFree (s : Str) : ∀ w ∈ fieldsOf s, w ≠ [] ∧ SpaceFree w :=
  fieldsFrom_spaceFree [] s (by simp [SpaceFree])

/-- `strings.Fields` is a normal form: `Cron("0  0 * * 8")` and
`Cron("0 0 * * 8")` leave the same fields, and parse the same. -/
theorem fieldsOf_idem (s : Str) : fieldsOf (join [' '] (fieldsOf s)) = fieldsOf s := by
  rw [fieldsOf_join _ (fun w hw => (fieldsOf_spaceFree s w hw).2)]
  exact List.filter_eq_self.2 (fun w hw => by simpa using (fieldsOf_spaceFree s w hw).1)

end LaravelGoLint.Schedule

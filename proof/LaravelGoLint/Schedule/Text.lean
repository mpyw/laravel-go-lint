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

end LaravelGoLint.Schedule

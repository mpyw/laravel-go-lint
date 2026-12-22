/-!
# The paths of routes

`(*routing.Router).Handler` rejects a route whose path it can't read
(`routing/table.go:28-30`), and `laravel.New` then fails. `runtime` is a
port of what it does with a path: `join` (`routing/router.go:476-480`),
`Parse` (`internal/routepattern/routepattern.go:38-61`), and the checks of
`expand` (`routing/pattern.go:18-66`), without the paths it returns.

The analyzer runs a copy of the same functions, but on less: it sees the
constant prefixes and the path in one expression, `parts`, and not the
prefix that the router had before, `head`. So `analyze` is the framework's
check of the parts alone, and the question is what a report on them says of
the whole path.

`sound`: the framework rejects the route whatever `head` is.
`sound_words`: with a `head` that is fine and shares no parameter with the
parts, it gives the reported problem and no other. `complete`: with no
`head`, the analyzer reports every problem. `other_words` shows why
`sound_words` needs its hypothesis, and `missed` a problem that only the
whole path has, on which the analyzer is silent.
-/

namespace LaravelGoLint.Route.Path

/-- A Go string, as its runes. The framework splits at ASCII characters
only, so it reads runes and bytes alike. -/
abbrev Str := List Char

/-- `routepattern.Kind`. -/
inductive Kind where
  | literal
  | parameter
  | optional
  | wildcard
  deriving DecidableEq

/-- The errors of `Parse` and `expand`, with the text their messages
hold. -/
inductive Problem where
  /-- A space or a tab. -/
  | spaces
  | empty
  /-- Text beside a parameter. -/
  | mixes (segment : Str)
  /-- Braces around something that isn't a parameter. -/
  | notParameter (segment : Str)
  /-- A segment after an optional parameter. -/
  | followsOptional (segment : Str)
  /-- A `{name...}` before the last segment. -/
  | notLast (segment : Str)
  | twice (name : Str)
  deriving DecidableEq

/-! ## The framework -/

/-- `strings.TrimLeft(s, "/")`. -/
def trimLeft (s : Str) : Str := s.dropWhile (· == '/')

/-- `strings.Trim(s, "/")`. -/
def trim (s : Str) : Str := (trimLeft (trimLeft s).reverse).reverse

/-- `join` (`routing/router.go:476-480`). -/
def join (pre uri : Str) : Str := '/' :: trim (trim pre ++ '/' :: trim uri)

/-- `strings.Split(s, "/")`. -/
def split : Str → List Str
  | [] => [[]]
  | c :: cs =>
    if c = '/' then [] :: split cs
    else match split cs with
      | [] => [[c]]
      | s :: ss => (c :: s) :: ss

/-- `strings.CutSuffix`. -/
def cutSuffix (suffix s : Str) : Option Str :=
  if suffix.isSuffixOf s then some (s.take (s.length - suffix.length)) else none

/-- `strings.Cut` at a colon. -/
def cutColon : Str → Str × Option Str
  | [] => ([], none)
  | c :: cs => if c = ':' then ([], some cs) else let (a, b) := cutColon cs; (c :: a, b)

def isLetter (c : Char) : Bool := ('a' ≤ c && c ≤ 'z') || ('A' ≤ c && c ≤ 'Z') || c == '_'

/-- `IsName` (`internal/routepattern/routepattern.go:27-33`). -/
def isName : Str → Bool
  | [] => false
  | c :: cs => isLetter c && cs.all fun c => isLetter c || ('0' ≤ c && c ≤ '9')

/-- `Parse` (`internal/routepattern/routepattern.go:38-61`): a segment's
parameter and its kind. The field after a colon is checked and left out,
since `expand` doesn't read it. -/
def parse (segment : Str) : Except Problem (Str × Kind) :=
  if segment = [] then .error .empty
  else if !segment.any (fun c => c == '{' || c == '}') then .ok ([], .literal)
  else if segment.head? ≠ some '{' ∨ segment.getLast? ≠ some '}' then .error (.mixes segment)
  else
    let inner := (segment.drop 1).dropLast
    let (inner, kind) := match cutSuffix ['?'] inner with
      | some t => (t, Kind.optional)
      | none => match cutSuffix ['.', '.', '.'] inner with
        | some t => (t, .wildcard)
        | none => (inner, .parameter)
    let (name, field) := cutColon inner
    if !isName name || field.any (fun f => kind == .wildcard || !isName f) then .error (.notParameter segment)
    else .ok (name, kind)

/-- The loop of `expand` (`routing/pattern.go:28-56`) over the segments to
come, after the parameters `params`. `after` is `required < len(segments)`:
whether an optional parameter came before, or is this one, whose case is
first. -/
def walk (params : List Str) (after : Bool) : List Str → Except Problem (List Str)
  | [] => .ok params
  | s :: rest => match parse s with
    | .error p => .error p
    | .ok (name, kind) =>
      if kind ≠ .optional ∧ after = true then .error (.followsOptional s)
      else if kind = .wildcard ∧ rest ≠ [] then .error (.notLast s)
      else if kind ≠ .literal ∧ name ∈ params then .error (.twice name)
      else walk (if kind = .literal then params else params ++ [name]) (after || decide (kind = .optional)) rest

def hasSpace (s : Str) : Bool := s.any fun c => c == ' ' || c == '\t'

/-- `expand` (`routing/pattern.go:18-66`): the parameters of a path, or its
first problem. -/
def expand (uri : Str) : Except Problem (List Str) :=
  if hasSpace uri then .error .spaces
  else if uri = ['/'] then .ok []
  else walk [] false (split (uri.drop 1))

/-- What the framework says of a route registered with the path that ends
`parts`, whose other elements are its router's prefixes, on a router that
had the prefix `head` before. `Router.Prefix` joins each to the ones before
it (`routing/router.go:252`), as `Router.route` joins the path to them
(`:358`), and a fallback's path is `/` (`routing/table.go:153`). -/
def runtime (head : Str) (parts : List Str) : Option Problem :=
  match expand (parts.foldl join head) with
  | .error p => some p
  | .ok _ => none

/-! ## The analyzer -/

/-- `uri.Problem`: the framework's check, of the parts alone. Its loop
starts at `/`. -/
def analyze (parts : List Str) : Option Problem := runtime ['/'] parts

/-! ## Joining paths appends their segments -/

theorem trimLeft_slash (s : Str) : trimLeft ('/' :: s) = trimLeft s := by simp [trimLeft]

theorem trimLeft_head {s : Str} (h : s.head? ≠ some '/') : trimLeft s = s := by
  cases s with
  | nil => rfl
  | cons c cs => simp only [List.head?_cons, ne_eq, Option.some.injEq] at h; simp [trimLeft, h]

theorem trimLeft_head_ne (s : Str) : (trimLeft s).head? ≠ some '/' := by
  induction s with
  | nil => simp [trimLeft]
  | cons c cs ih =>
    by_cases h : c = '/'
    · subst h; rw [trimLeft_slash]; exact ih
    · rw [trimLeft_head (by simpa using h)]; simpa using h

theorem trimLeft_suffix (s : Str) : ∃ t, s = t ++ trimLeft s :=
  ⟨s.takeWhile (· == '/'), (List.takeWhile_append_dropWhile ..).symm⟩

/-- A trimmed text doesn't start or end with a slash. -/
def Trimmed (s : Str) : Prop := s.head? ≠ some '/' ∧ s.getLast? ≠ some '/'

theorem trim_trimmed (s : Str) : Trimmed (trim s) := by
  constructor
  · unfold trim
    obtain ⟨t, ht⟩ := trimLeft_suffix (trimLeft s).reverse
    intro h
    have hs : trimLeft s = (trimLeft (trimLeft s).reverse).reverse ++ t.reverse := by
      rw [← List.reverse_append, ← ht, List.reverse_reverse]
    refine trimLeft_head_ne s ?_
    rw [hs, List.head?_append, h]
    rfl
  · unfold trim
    rw [List.getLast?_reverse]
    exact trimLeft_head_ne _

theorem trim_of_trimmed {s : Str} (h : Trimmed s) : trim s = s := by
  unfold trim
  rw [trimLeft_head h.1, trimLeft_head (by rw [List.head?_reverse]; exact h.2), List.reverse_reverse]

theorem trim_slash (s : Str) : trim ('/' :: s) = trim s := by simp [trim, trimLeft_slash]

theorem trim_concat_slash (s : Str) (h : s ≠ []) (t : Trimmed s) : trim (s ++ ['/']) = s := by
  unfold trim
  have : (s ++ ['/']).head? ≠ some '/' := by
    cases s with
    | nil => exact absurd rfl h
    | cons c cs => simpa using t.1
  rw [trimLeft_head this]
  simp only [List.reverse_append, List.reverse_cons, List.reverse_nil, List.nil_append, List.singleton_append,
    trimLeft_slash]
  rw [trimLeft_head (by rw [List.head?_reverse]; exact t.2), List.reverse_reverse]

/-- The segments of a prefix or a path, none for one of slashes only. -/
def segments (s : Str) : List Str := if trim s = [] then [] else split (trim s)

theorem split_ne_nil (s : Str) : split s ≠ [] := by
  cases s with
  | nil => simp [split]
  | cons c cs =>
    unfold split
    split
    · simp
    · split <;> simp

theorem split_append (a b : Str) : split (a ++ '/' :: b) = split a ++ split b := by
  induction a with
  | nil => simp [split]
  | cons c cs ih =>
    simp only [List.cons_append, split, ih]
    split
    · rfl
    · cases h : split cs with
      | nil => exact absurd h (split_ne_nil cs)
      | cons s ss => simp

/-- `join` trims to its two parts, with a slash between them when neither
is empty. -/
theorem trim_join (p u : Str) :
    trim (join p u) = if trim p = [] then trim u else if trim u = [] then trim p else trim p ++ '/' :: trim u := by
  have tt : ∀ s, trim (trim s) = trim s := fun s => trim_of_trimmed (trim_trimmed s)
  unfold join
  rw [trim_slash, tt]
  split
  · next h => rw [h, List.nil_append, trim_slash, tt]
  · next h =>
    split
    · next h' => rw [h']; exact trim_concat_slash _ h (trim_trimmed p)
    · next h' =>
      refine trim_of_trimmed ⟨?_, ?_⟩
      · have := (trim_trimmed p).1
        cases hp : trim p with
        | nil => exact absurd hp h
        | cons c cs => rw [hp] at this; simpa using this
      · have := (trim_trimmed u).2
        cases hu : trim u with
        | nil => exact absurd hu h'
        | cons c cs => rw [hu] at this; simpa [List.getLast?_append, List.getLast?_cons_cons] using this

theorem segments_join (p u : Str) : segments (join p u) = segments p ++ segments u := by
  unfold segments
  rw [trim_join]
  by_cases hp : trim p = [] <;> by_cases hu : trim u = [] <;> simp [hp, hu, split_append]

theorem segments_foldl (parts : List Str) (head : Str) :
    segments (parts.foldl join head) = segments head ++ parts.flatMap segments := by
  induction parts generalizing head with
  | nil => simp
  | cons p ps ih => simp [ih, segments_join]

theorem hasSpace_trimLeft (s : Str) : hasSpace (trimLeft s) = hasSpace s := by
  induction s with
  | nil => rfl
  | cons c cs ih =>
    by_cases h : c = '/'
    · subst h; rw [trimLeft_slash, ih]; simp [hasSpace]
    · rw [trimLeft_head (by simpa using h)]

theorem hasSpace_reverse (s : Str) : hasSpace s.reverse = hasSpace s := by simp [hasSpace]

theorem hasSpace_trim (s : Str) : hasSpace (trim s) = hasSpace s := by
  unfold trim; rw [hasSpace_reverse, hasSpace_trimLeft, hasSpace_reverse, hasSpace_trimLeft]

theorem hasSpace_join (p u : Str) : hasSpace (join p u) = (hasSpace p || hasSpace u) := by
  have h : hasSpace (join p u) = hasSpace (trim (trim p ++ '/' :: trim u)) := by simp [join, hasSpace]
  rw [h, hasSpace_trim]
  have a : ∀ x y, hasSpace (x ++ '/' :: y) = (hasSpace x || hasSpace y) := by intro x y; simp [hasSpace]
  rw [a, hasSpace_trim, hasSpace_trim]

theorem hasSpace_foldl (parts : List Str) (head : Str) :
    hasSpace (parts.foldl join head) = (hasSpace head || parts.any hasSpace) := by
  induction parts generalizing head with
  | nil => simp
  | cons p ps ih => simp [ih, hasSpace_join, Bool.or_assoc]

/-- A path that `join` makes has a slash, then a trimmed text. -/
theorem expand_joined {s : Str} (h : ∃ p u, s = join p u) :
    expand s = if hasSpace s then .error .spaces else walk [] false (segments s) := by
  obtain ⟨p, u, rfl⟩ := h
  have ht : trim (join p u) = trim (trim p ++ '/' :: trim u) := by
    unfold join; rw [trim_slash, trim_of_trimmed (trim_trimmed _)]
  unfold expand segments
  rw [ht]
  unfold join
  by_cases h : trim (trim p ++ '/' :: trim u) = [] <;> simp [h, walk]

/-- The path of a route is the segments of its prefixes and of its own
text, in order, and a space in any comes first. -/
theorem runtime_eq (head : Str) {parts : List Str} (h : parts ≠ []) :
    runtime head parts =
      if hasSpace head || parts.any hasSpace then some .spaces
      else match walk [] false (segments head ++ parts.flatMap segments) with
        | .error p => some p
        | .ok _ => none := by
  have joined : ∃ p u, parts.foldl join head = join p u := by
    have : ∀ (ps : List Str) (h : Str), (∃ p u, h = join p u) → ∃ p u, ps.foldl join h = join p u := by
      intro ps
      induction ps with
      | nil => intro h hj; exact hj
      | cons q qs ih => intro h _; exact ih _ ⟨h, q, rfl⟩
    cases parts with
    | nil => exact absurd rfl h
    | cons q qs => exact this qs _ ⟨head, q, rfl⟩
  unfold runtime
  rw [expand_joined joined, hasSpace_foldl, segments_foldl]
  split
  · next he => split at he <;> simp_all
  · next he => split at he <;> simp_all

/-! ## Soundness -/

/-- What stops the walk after few parameters stops it after more. -/
theorem walk_mono {ss : List Str} : ∀ {few many : List Str} {a b : Bool} {p : Problem},
    (∀ x ∈ few, x ∈ many) → (a = true → b = true) → walk few a ss = .error p → ∃ q, walk many b ss = .error q := by
  induction ss with
  | nil => intro _ _ _ _ _ _ _ h; simp [walk] at h
  | cons s rest ih =>
    intro few many a b p sub imp h
    unfold walk at h ⊢
    cases hp : parse s with
    | error q => exact ⟨q, rfl⟩
    | ok r =>
      obtain ⟨name, kind⟩ := r
      simp only [hp] at h ⊢
      split at h
      · next c => rw [ite_eq_left ⟨c.1, imp c.2⟩]; exact ⟨_, rfl⟩
      · split
        · exact ⟨_, rfl⟩
        · split at h
          · next c => rw [ite_eq_left c]; exact ⟨_, rfl⟩
          · split
            · exact ⟨_, rfl⟩
            · split at h
              · next c => rw [ite_eq_left ⟨c.1, sub _ c.2⟩]; exact ⟨_, rfl⟩
              · split
                · exact ⟨_, rfl⟩
                · refine ih ?_ ?_ h
                  · intro x hx
                    split at hx
                    · next l => rw [ite_eq_left l]; exact sub x hx
                    · next l =>
                      rw [ite_eq_right l]
                      simp only [List.mem_append, List.mem_singleton] at hx ⊢
                      exact hx.imp (sub x) id
                  · intro hb
                    simp only [Bool.or_eq_true] at hb ⊢
                    exact hb.imp imp id

/-- What stops the walk of the last segments stops the walk of all. -/
theorem walk_append {pre ss : List Str} {p : Problem} (h : walk [] false ss = .error p) :
    ∀ (params : List Str) (after : Bool), ∃ q, walk params after (pre ++ ss) = .error q := by
  induction pre with
  | nil => intro params after; exact walk_mono (by simp) (by simp) h
  | cons s rest ih =>
    intro params after
    simp only [List.cons_append]
    unfold walk
    split
    · exact ⟨_, rfl⟩
    · split
      · exact ⟨_, rfl⟩
      · split
        · exact ⟨_, rfl⟩
        · split
          · exact ⟨_, rfl⟩
          · exact ih _ _

/-- A report means that the framework rejects the route, whatever prefix
the router had before the parts that the analyzer sees. `parts` holds at
least the route's own path. -/
theorem sound {parts : List Str} {p : Problem} (ne : parts ≠ []) (h : analyze parts = some p) (head : Str) :
    ∃ q, runtime head parts = some q := by
  unfold analyze at h
  rw [runtime_eq _ ne] at h ⊢
  have hs : segments ['/'] = [] := rfl
  have hh : hasSpace ['/'] = false := rfl
  rw [hs, hh, List.nil_append, Bool.false_or] at h
  split
  · exact ⟨_, rfl⟩
  · next hn =>
    simp only [Bool.or_eq_true, not_or] at hn
    rw [ite_eq_right hn.2] at h
    split at h
    · next q hw =>
      obtain ⟨r, hr⟩ := walk_append (pre := segments head) hw [] false
      exact ⟨r, by rw [hr]⟩
    · simp at h

/-- Every segment is text or a `{name}`. -/
def Plain (ss : List Str) : Prop := ∀ s ∈ ss, ∃ n k, parse s = .ok (n, k) ∧ (k = .literal ∨ k = .parameter)

/-- The parameters of the segments that parse, in order. -/
def names (ss : List Str) : List Str :=
  ss.filterMap fun s => match parse s with
    | .ok (n, k) => if k = .literal then none else some n
    | .error _ => none

/-- Parameters that no segment to come has don't change the walk's
problem. -/
theorem walk_apart {ss : List Str} : ∀ {before params : List Str} {after : Bool} {p : Problem},
    (∀ n ∈ names ss, n ∉ before) → walk params after ss = .error p → walk (before ++ params) after ss = .error p := by
  induction ss with
  | nil => intro _ _ _ _ _ h; simp [walk] at h
  | cons s rest ih =>
    intro before params after p apart h
    have rest_apart : ∀ n ∈ names rest, n ∉ before := by
      intro n hn
      refine apart n ?_
      unfold names at hn ⊢
      rw [List.filterMap_cons]
      split
      · exact hn
      · exact List.mem_cons_of_mem _ hn
    unfold walk at h ⊢
    cases hp : parse s with
    | error q => simpa [hp] using h
    | ok r =>
      obtain ⟨name, kind⟩ := r
      simp only [hp] at h ⊢
      split
      · next c => rwa [ite_eq_left c] at h
      · next c =>
        rw [ite_eq_right c] at h
        split
        · next c => rwa [ite_eq_left c] at h
        · next c =>
          rw [ite_eq_right c] at h
          have here : kind ≠ .literal → name ∉ before := by
            intro hk
            refine apart name ?_
            simp [names, hp, hk]
          by_cases ct : kind ≠ .literal ∧ name ∈ params
          · rw [ite_eq_left ct] at h
            rw [ite_eq_left ⟨ct.1, List.mem_append_right _ ct.2⟩]
            exact h
          · rw [ite_eq_right ct] at h
            rw [ite_eq_right (fun c' => (List.mem_append.1 c'.2).elim (here c'.1) (fun m => ct ⟨c'.1, m⟩))]
            have := ih rest_apart h
            by_cases l : kind = .literal
            · simpa [l] using this
            · simpa [l] using this

/-- A prefix of text and distinct `{name}`s is walked through, and leaves
its parameters. -/
theorem walk_plain {pre ss : List Str} : ∀ {params : List Str},
    Plain pre → (names pre).Nodup → (∀ n ∈ names pre, n ∉ params) →
    walk params false (pre ++ ss) = walk (params ++ names pre) false ss := by
  induction pre with
  | nil => intro _ _ _ _; simp [names]
  | cons s rest ih =>
    intro params plain nodup apart
    obtain ⟨n, k, hp, hk⟩ := plain s (by simp)
    have plain' : Plain rest := fun x hx => plain x (List.mem_cons_of_mem _ hx)
    rcases hk with rfl | rfl
    · have hn : names (s :: rest) = names rest := by simp [names, hp]
      rw [hn] at nodup apart ⊢
      rw [List.cons_append, walk]
      simpa [hp] using ih plain' nodup apart
    · have hn : names (s :: rest) = n :: names rest := by simp [names, hp]
      rw [hn] at nodup apart ⊢
      have fresh : n ∉ params := apart n (by simp)
      rw [List.cons_append, walk]
      simp only [hp]
      rw [ite_eq_right (by simp), ite_eq_right (by simp), ite_eq_right (fun c => fresh c.2)]
      have := ih (params := params ++ [n]) plain' (List.nodup_cons.1 nodup).2 (by
        intro m hm
        simp only [List.mem_append, List.mem_singleton, not_or]
        exact ⟨apart m (List.mem_cons_of_mem _ hm), fun e => (List.nodup_cons.1 nodup).1 (e ▸ hm)⟩)
      simpa using this

/-- The words of a report are the framework's when the prefix that the
analyzer can't see is fine by itself, holds no optional parameter and no
`{name...}`, and has no parameter that the parts have. -/
theorem sound_words {parts : List Str} {p : Problem} {head : Str} (ne : parts ≠ []) (h : analyze parts = some p)
    (space : hasSpace head = false) (plain : Plain (segments head)) (nodup : (names (segments head)).Nodup)
    (apart : ∀ n ∈ names (parts.flatMap segments), n ∉ names (segments head)) :
    runtime head parts = some p := by
  unfold analyze at h
  rw [runtime_eq _ ne] at h ⊢
  have hs : segments ['/'] = [] := rfl
  have hh : hasSpace ['/'] = false := rfl
  rw [hs, hh, List.nil_append, Bool.false_or] at h
  rw [space, Bool.false_or]
  split
  · next c => rwa [ite_eq_left c] at h
  · next c =>
    rw [ite_eq_right c] at h
    split at h
    · next q hw =>
      have := walk_apart (before := names (segments head)) apart hw
      rw [List.append_nil] at this
      rw [walk_plain plain nodup (by simp), List.nil_append, this]
      exact h
    · simp at h

/-! ## Completeness -/

/-- On a router without a prefix before the parts, the analyzer reports
the framework's problem, and is silent when there is none. -/
theorem complete {parts : List Str} (ne : parts ≠ []) : analyze parts = runtime [] parts := by
  unfold analyze
  rw [runtime_eq _ ne, runtime_eq _ ne]
  rfl

/-! ## Witnesses -/

/-- `sound_words` applies: under `/api/{zone}`, the framework says of
`/users/user-{id}` what the analyzer does. -/
theorem sound_words_witness :
    runtime "/api/{zone}".toList ["/users/user-{id}".toList] = some (.mixes "user-{id}".toList) :=
  sound_words (by decide) (by decide) (by decide)
    (by
      intro s hs
      have : s = "api".toList ∨ s = "{zone}".toList := by
        have e : segments "/api/{zone}".toList = ["api".toList, "{zone}".toList] := by decide
        rw [e] at hs
        simpa using hs
      rcases this with rfl | rfl
      · exact ⟨[], .literal, rfl, .inl rfl⟩
      · exact ⟨"zone".toList, .parameter, rfl, .inr rfl⟩)
    (by decide) (by decide)

/-- `sound_words` needs a prefix that is fine, and `sound` is all that is
left without one: the framework gives the first problem of the whole path,
so the report is what it says once the prefix is changed. A space is the
exception, which comes before any other. -/
theorem other_words :
    analyze ["/user-{id}".toList] = some (.mixes "user-{id}".toList) ∧
    runtime "/a//b".toList ["/user-{id}".toList] = some .empty ∧
    runtime "/{a?}".toList ["/b//c".toList] = some (.followsOptional "b".toList) ∧
    runtime "/{a...}".toList ["/b//c".toList] = some (.notLast "{a...}".toList) ∧
    runtime "/{a}".toList ["/{a}//c".toList] = some (.twice "a".toList) ∧
    runtime "/a//b".toList ["/b c".toList] = some .spaces := by decide

/-- The analyzer is silent on a problem that only the whole path has. -/
theorem missed :
    analyze ["/{team}".toList] = none ∧
    runtime "/{team}".toList ["/{team}".toList] = some (.twice "team".toList) ∧
    runtime "/{a?}".toList ["/{team}".toList] = some (.followsOptional "{team}".toList) ∧
    runtime "/a b".toList ["/{team}".toList] = some .spaces := by decide

end LaravelGoLint.Route.Path

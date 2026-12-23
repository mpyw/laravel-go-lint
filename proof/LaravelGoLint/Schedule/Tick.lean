import LaravelGoLint.Schedule.Text

/-!
# Ticks

`laravel.New` joins the ticks that packages register with
`Options.Ticks`, and stops on the ones that `checkTicks` rejects
(`laravel.go:587-588`, `ticks.go:129-152`). `runtime` is a port of
`checkTicks`. `analyze` is a port of `internal/schedule/tick`, which reads
one list of `laravel.Tick` literals, and so sees neither the ticks of the
lists before it nor a value that isn't a constant.

`sound`: each report is the problem `checkTicks` gives that tick, for
every value the analyzer can't read, when no list before has its name.
`sound_name`: a missing name, and a name given twice in the list, need no
such hypothesis. `complete`: when the analyzer reads every value, it
reports every problem. Each guard comes with a list where dropping it is
wrong: `unread_name_needed`, `unread_run_needed`, `unread_every_needed`,
and `apart_needed`.
-/

namespace LaravelGoLint.Schedule.Tick

/-- What `checkTicks` reads of a `laravel.Tick`: whether `run` holds a
function, and the durations in nanoseconds. -/
structure Tick where
  name : Str
  run : Bool
  every : Int
  jitter : Int

/-- What the analyzer reads of a tick's literal: none for a value it can't
read. A field the literal leaves out has its zero value, which it reads. -/
structure Literal where
  name : Option Str
  run : Option Bool
  every : Option Int
  jitter : Option Int

/-- The problems of a tick, with the values their messages hold. -/
inductive Problem where
  | noName
  | sameName
  | noRun
  | noEvery
  | jitter (jitter every : Int)
  deriving DecidableEq

/-! ## The framework -/

/-- `checkTicks`'s switch (`ticks.go:134-145`), after ticks with `names`. -/
def problem (names : List Str) (t : Tick) : Option Problem :=
  if t.name = [] then some .noName
  else if t.name ∈ names then some .sameName
  else if t.run = false then some .noRun
  else if t.every ≤ 0 then some .noEvery
  else if t.jitter < 0 ∨ t.jitter ≥ t.every then some (.jitter t.jitter t.every)
  else none

/-- `checkTicks`'s loop (`ticks.go:132-150`): the error of each tick, its
name and its problem, or none. A name counts though its tick has a
problem. -/
def runtime (names : List Str) : List Tick → List (Option (Str × Problem))
  | [] => []
  | t :: ts => (problem names t).map (t.name, ·) :: runtime (t.name :: names) ts

/-- The list that `laravel.New` checks is several lists joined: the
problems of one are those after the names of the lists before it. -/
theorem runtime_append (names : List Str) (as bs : List Tick) :
    runtime names (as ++ bs) = runtime names as ++ runtime ((as.map (·.name)).reverse ++ names) bs := by
  induction as generalizing names with
  | nil => simp [runtime]
  | cons a as ih => simp [runtime, ih]

/-! ## The analyzer -/

/-- `tick.problem`: the first problem of the tick named `n`, when the
analyzer can tell. `unread` is whether a tick before has a name it can't
read. -/
def guess (names : List Str) (unread : Bool) (n : Str) (t : Literal) : Option Problem :=
  if n = [] then some .noName
  else if n ∈ names then some .sameName
  else if unread then none
  else match t.run with
  | none => none
  | some false => some .noRun
  | some true => match t.every with
    | none => none
    | some e =>
      if e ≤ 0 then some .noEvery
      else match t.jitter with
        | none => none
        | some j => if j < 0 ∨ j ≥ e then some (.jitter j e) else none

/-- `check`: the report on each tick of the list, or none. -/
def analyze (names : List Str) (unread : Bool) : List (Literal) → List (Option (Str × Problem))
  | [] => []
  | t :: ts => match t.name with
    | none => none :: analyze names true ts
    | some n => (guess names unread n t).map (n, ·) :: analyze (n :: names) unread ts

/-! ## Soundness -/

/-- The analyzer read the tick `c` as `t`: each value it read is `c`'s. -/
structure Reads (t : Literal) (c : Tick) : Prop where
  name : ∀ v, t.name = some v → c.name = v
  run : ∀ v, t.run = some v → c.run = v
  every : ∀ v, t.every = some v → c.every = v
  jitter : ∀ v, t.jitter = some v → c.jitter = v

/-- It read the list `cs` as `ts`, tick by tick. -/
inductive ReadsAll : List (Literal) → List Tick → Prop where
  | nil : ReadsAll [] []
  | cons {t c ts cs} : Reads t c → ReadsAll ts cs → ReadsAll (t :: ts) (c :: cs)

/-- A problem the analyzer guesses is the framework's, when the framework
has seen every name the analyzer has. For a problem after the names, it
must have seen no other: `fresh`. -/
theorem guess_sound {known names : List Str} {unread : Bool} {t : Literal} {c : Tick} {n : Str} {p : Problem}
    (sub : ∀ x ∈ known, x ∈ names) (r : Reads t c) (hn : t.name = some n)
    (fresh : p ≠ .noName → p ≠ .sameName → unread = false → c.name ∈ names → c.name ∈ known)
    (h : guess known unread n t = some p) : problem names c = some p := by
  have hc := r.name n hn
  unfold guess at h
  unfold problem
  split at h
  · next h0 => simp_all
  · next h0 =>
    split at h
    · next hk => simp_all
    · next hk =>
      split at h
      · simp at h
      · next hu =>
        split at h
        · simp at h
        · next hr =>
          obtain rfl : Problem.noRun = p := by simpa using h
          have hm : c.name ∉ names := fun m => hk (hc ▸ fresh (by simp) (by simp) (by simpa using hu) m)
          have := r.run _ hr
          simp_all
        · next hr =>
          have hrun := r.run _ hr
          split at h
          · simp at h
          · next e he =>
            have hev := r.every _ he
            split at h
            · next hz =>
              obtain rfl : Problem.noEvery = p := by simpa using h
              have hm : c.name ∉ names := fun m => hk (hc ▸ fresh (by simp) (by simp) (by simpa using hu) m)
              simp_all
            · next hz =>
              split at h
              · simp at h
              · next j hj =>
                have hji := r.jitter _ hj
                split at h
                · next hb =>
                  obtain rfl : Problem.jitter j e = p := by simpa using h
                  have hm : c.name ∉ names := fun m => hk (hc ▸ fresh (by simp) (by simp) (by simpa using hu) m)
                  simp_all
                · simp at h

/-- `sound` and `sound_name` from any point of the list. `apart` is that a
name the framework has seen and the analyzer hasn't, `before`'s or an
unread tick's, isn't one of the ticks to come. -/
theorem sound_from {ts : List (Literal)} {cs : List Tick} (r : ReadsAll ts cs) :
    ∀ {known names : List Str} {unread : Bool} {i : Nat} {n : Str} {p : Problem},
      (∀ x ∈ known, x ∈ names) →
      (p ≠ .noName → p ≠ .sameName → unread = false → ∀ c ∈ cs, c.name ∈ names → c.name ∈ known) →
      (analyze known unread ts)[i]? = some (some (n, p)) → (runtime names cs)[i]? = some (some (n, p)) := by
  induction r with
  | nil => intro _ _ _ _ _ _ _ _ h; simp [analyze] at h
  | @cons t c ts cs r _ ih =>
    intro known names unread i n p sub apart h
    unfold analyze at h
    unfold runtime
    cases hn : t.name with
    | none =>
      rw [hn] at h
      cases i with
      | zero => simp at h
      | succ i =>
        simp only [List.getElem?_cons_succ] at h ⊢
        exact ih (fun x hx => List.mem_cons_of_mem _ (sub x hx)) (by simp) h
    | some m =>
      rw [hn] at h
      have hc := r.name m hn
      cases i with
      | zero =>
        simp only [List.getElem?_cons_zero, Option.some.injEq, Option.map_eq_some_iff, Prod.mk.injEq] at h ⊢
        obtain ⟨q, hq, rfl, rfl⟩ := h
        exact ⟨q, guess_sound sub r hn (fun a b u => apart a b u c (by simp)) hq, hc, rfl⟩
      | succ i =>
        simp only [List.getElem?_cons_succ] at h ⊢
        refine ih ?_ ?_ h
        · intro x hx
          rcases List.mem_cons.1 hx with rfl | hx
          · simp [hc]
          · exact List.mem_cons_of_mem _ (sub x hx)
        · intro a b u d hd hm
          rcases List.mem_cons.1 hm with he | hm
          · simp [he, hc]
          · exact List.mem_cons_of_mem _ (apart a b u d (List.mem_cons_of_mem _ hd) hm)

/-- A report is the error `checkTicks` gives that tick, for every value
the analyzer can't read. `before` are the names of the lists that
`laravel.New` joins before this one (`runtime_append`), none of which is a
name of this list. -/
theorem sound {ts : List (Literal)} {cs : List Tick} {before : List Str} {i : Nat} {e : Str × Problem}
    (r : ReadsAll ts cs) (apart : ∀ c ∈ cs, c.name ∉ before)
    (h : (analyze [] false ts)[i]? = some (some e)) : (runtime before cs)[i]? = some (some e) :=
  sound_from r (by simp) (fun _ _ _ c hc m => absurd m (apart c hc)) h

/-- A report of a missing name, or of a name given twice in the list,
holds whatever the lists before it name. -/
theorem sound_name {ts : List (Literal)} {cs : List Tick} {before : List Str} {i : Nat} {n : Str} {p : Problem}
    (r : ReadsAll ts cs) (hp : p = .noName ∨ p = .sameName)
    (h : (analyze [] false ts)[i]? = some (some (n, p))) : (runtime before cs)[i]? = some (some (n, p)) :=
  sound_from r (by simp) (fun a b => by rcases hp with rfl | rfl <;> contradiction) h

/-! ## Completeness -/

/-- The tick, with every value read. -/
def Tick.read (c : Tick) : Literal :=
  { name := some c.name, run := some c.run, every := some c.every, jitter := some c.jitter }

/-- When the analyzer reads every value, its reports are `checkTicks`'s
errors, tick for tick. -/
theorem complete (names : List Str) (cs : List Tick) :
    analyze names false (cs.map Tick.read) = runtime names cs := by
  induction cs generalizing names with
  | nil => rfl
  | cons c cs ih =>
    simp only [List.map_cons, analyze, Tick.read, runtime]
    rw [← ih]
    congr 2
    unfold guess problem
    cases c.run <;> simp

/-! ## Witnesses, and why each guard is needed -/

/-- A tick that is fine: every second, with a function. -/
def ok (n : String) : Tick := { name := n.toList, run := true, every := 1000000000, jitter := 0 }

/-- `sound` applies: the second tick repeats the first's name, which
counts though the first has no function, and the third's jitter is
negative. The first's `Every`, which the analyzer can't read, hides none
of them. -/
theorem sound_witness (every : Int) :
    let errors := runtime ["package".toList]
      [{ ok "a" with run := false, every := every }, ok "a", { ok "b" with jitter := -1 }]
    errors[0]? = some (some ("a".toList, .noRun)) ∧ errors[1]? = some (some ("a".toList, .sameName)) ∧
      errors[2]? = some (some ("b".toList, .jitter (-1) 1000000000)) := by
  have r : ReadsAll
      [{ (ok "a").read with run := some false, every := none }, (ok "a").read, { (ok "b").read with jitter := some (-1) }]
      [{ ok "a" with run := false, every := every }, ok "a", { ok "b" with jitter := -1 }] := by
    refine .cons ⟨?_, ?_, ?_, ?_⟩ (.cons ⟨?_, ?_, ?_, ?_⟩ (.cons ⟨?_, ?_, ?_, ?_⟩ .nil)) <;> simp [ok, Tick.read]
  have apart : ∀ c ∈ [{ ok "a" with run := false, every := every }, ok "a", { ok "b" with jitter := -1 }],
      c.name ∉ ["package".toList] := by simp [ok]
  exact ⟨sound r apart rfl, sound r apart rfl, sound r apart rfl⟩

/-- An unread name silences the ticks after it: with the name `b` the
second tick's first problem is the name, and with another it is `Run`. -/
theorem unread_name_needed :
    analyze [] false [{ (ok "a").read with name := none }, { (ok "b").read with run := some false }] = [none, none] ∧
    runtime [] [ok "b", { ok "b" with run := false }] = [none, some ("b".toList, .sameName)] ∧
    runtime [] [ok "a", { ok "b" with run := false }] = [none, some ("b".toList, .noRun)] := by decide

/-- An unread `Run` silences the interval's problem: a nil `Run` is
first. -/
theorem unread_run_needed :
    analyze [] false [{ (ok "a").read with run := none, every := some 0 }] = [none] ∧
    runtime [] [{ ok "a" with run := false, every := 0 }] = [some ("a".toList, .noRun)] ∧
    runtime [] [{ ok "a" with run := true, every := 0 }] = [some ("a".toList, .noEvery)] := by decide

/-- An unread `Every` silences even a negative jitter: an interval of zero
is first. -/
theorem unread_every_needed :
    analyze [] false [{ (ok "a").read with every := none, jitter := some (-1) }] = [none] ∧
    runtime [] [{ ok "a" with every := 0, jitter := -1 }] = [some ("a".toList, .noEvery)] ∧
    runtime [] [{ ok "a" with every := 2, jitter := -1 }] = [some ("a".toList, .jitter (-1) 2)] := by decide

/-- `sound` needs the lists before to have other names: with the tick's
name in one, `checkTicks` says that first. The analyzer can't see those
lists, so its report is what `checkTicks` says once the name is
changed. -/
theorem apart_needed :
    analyze [] false [{ (ok "a").read with run := some false }] = [some ("a".toList, .noRun)] ∧
    runtime ["a".toList] [{ ok "a" with run := false }] = [some ("a".toList, .sameName)] := by decide

end LaravelGoLint.Schedule.Tick

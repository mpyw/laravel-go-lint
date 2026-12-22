import LaravelGoLint.Schedule.Sim

/-!
# The analyzer against the framework

`sound`: when the analyzer reports a problem on a chain, `Schedule.Check`
gives that problem, with that name, for every value of the arguments the
analyzer can't read. `sound_task`: a problem that isn't the joined
expression's holds in every application, whatever commands it
registers. `complete`: when the analyzer reads every argument, it
reports every problem of this area that `Check` gives. All are per
chain: a chain is a statement of its own, so it is all the program does
to its task.

The guards each come with a chain where dropping the guard is wrong:
`registry_needed`, `fail_guard_needed`, `fail_guard_kind_needed`,
`kind_unsure_needed`, `scheduler_unsure_needed`, `line_needed`,
`name_needed`, `unknown_field_needed`, `ascii_needed`, and
`silent_panic` for the panic. `kind_before_cron`, `fail_before_kind`, and
`queue_known_connection` show the order, and an `||` the analyzer
decides from one side.
-/

namespace LaravelGoLint.Schedule.Analyze

open LaravelGoLint.Schedule

/-! ## What the framework does with five fields -/

/-- A field a method left empty drops out of the joined expression, so
the expression has fewer than five fields (`schedule/task.go:293-295`). -/
theorem parseExpr_empty_field (fs : List Str) (hs : ∀ x ∈ fs, SpaceFree x) (hl : fs.length = 5)
    (he : [] ∈ fs) : parseExpr (join [' '] fs) = .problem (.fields (join [' '] fs)) := by
  unfold parseExpr
  rw [fieldsOf_join fs hs]
  have hlt : (fs.filter (· ≠ [])).length < 5 := by
    rw [← hl]; exact List.length_filter_lt_length_iff_exists.2 ⟨[], he, by simp⟩
  split
  · rename_i a b c d e h; rw [h] at hlt; simp at hlt
  · rfl

/-- A list of five is five texts. -/
theorem five_of_length {fs : List Str} (hl : fs.length = 5) : ∃ a b c d e, fs = [a, b, c, d, e] := by
  match fs, hl with
  | [a, b, c, d, e], _ => exact ⟨a, b, c, d, e, rfl⟩

/-- Five space-free, non-empty fields split back into themselves. -/
theorem fieldsOf_five {fs : List Str} (hs : ∀ x ∈ fs, SpaceFree x) (hne : ∀ x ∈ fs, x ≠ []) :
    fieldsOf (join [' '] fs) = fs := by
  rw [fieldsOf_join fs hs]
  exact List.filter_eq_self.2 (fun x hx => by simpa using hne x hx)

/-- No empty field means every field has a rune. -/
theorem findIdx_none {fs : List Str} (h : fs.findIdx? (· = []) = none) : ∀ x ∈ fs, x ≠ [] := by
  intro x hx he
  rw [List.findIdx?_eq_none_iff] at h
  simpa [he] using h x hx

/-- An empty field found means one is empty. -/
theorem findIdx_some {fs : List Str} {j : Nat} (h : fs.findIdx? (· = []) = some j) : [] ∈ fs := by
  obtain ⟨hj, hp, -⟩ := List.findIdx?_eq_some_iff_getElem.1 h
  have : fs[j] = [] := by simpa using hp
  rw [← this]; exact List.getElem_mem hj

/-- `check`'s kind checks of a task (`schedule/task.go:270-277`), all but
the command registry: the first that fails, or none. A proof device,
which `check_none` shows is `check`'s own order. -/
def taskKinds (t : Task) : Option Problem :=
  if t.kind = .func ∧ t.name = [] then some .needsName
  else if (t.kind = .func ∨ t.kind = .job) ∧ t.output ≠ [] then some .output
  else if t.kind ≠ .job ∧ (t.queue ≠ [] ∨ t.connection ≠ []) then some .queue
  else if t.kind = .command ∧ "schedule:".toList.isPrefixOf t.command = true then some .scheduler
  else none

/-- With no problem kept, `check` gives the first kind check that fails,
else the registry's problem, else the joined fields' parse. -/
theorem check_none (commands : List Str) (t : Task) (hinv : t.invalid = none) :
    t.check commands = match taskKinds t with
      | some p => .ours t.name p
      | none =>
        if t.kind = .command ∧ t.command ∉ commands then .noCommand t.name t.command
        else match parseExpr (join [' '] t.fields) with
          | .ok _ => .ok
          | .problem p => .ours t.name p
          | .panic => .panic := by
  unfold Task.check taskKinds
  rw [hinv]
  simp only
  by_cases a : t.kind = .func ∧ t.name = []
  · rw [ite_eq_left a, ite_eq_left a]
  rw [ite_eq_right a, ite_eq_right a]
  by_cases b : (t.kind = .func ∨ t.kind = .job) ∧ t.output ≠ []
  · rw [ite_eq_left b, ite_eq_left b]
  rw [ite_eq_right b, ite_eq_right b]
  by_cases c : t.kind ≠ .job ∧ (t.queue ≠ [] ∨ t.connection ≠ [])
  · rw [ite_eq_left c, ite_eq_left c]
  rw [ite_eq_right c, ite_eq_right c]
  by_cases d : t.kind = .command ∧ "schedule:".toList.isPrefixOf t.command = true
  · rw [ite_eq_left d, ite_eq_left d]
  rw [ite_eq_right d, ite_eq_right d]
  rfl

/-- Whether the analyzer's test reads a check: when it knows the test,
it knows whether the check fails. -/
def ReadsTest (o : Option Bool) (P : Prop) : Prop := ∀ b, o = some b → (b = true ↔ P)

/-- Whether a text the analyzer reads is not empty reads the task's. -/
theorem readsTest_nonEmpty {o : Option Str} {x : Str} (h : ReadsArg o x) : ReadsTest (nonEmpty o) (x ≠ []) := by
  intro b hb
  cases o with
  | none => cases hb
  | some y => simp only [ReadsArg] at h; subst h; simp [nonEmpty] at hb; subst hb; simp

/-- `orO` reads `∨`. -/
theorem readsTest_orO {a b : Option Bool} {P Q : Prop} (ha : ReadsTest a P) (hb : ReadsTest b Q) :
    ReadsTest (orO a b) (P ∨ Q) := by
  intro r hr
  rcases a with _ | _ | _ <;> rcases b with _ | _ | _ <;> simp [orO] at hr <;> subst hr <;>
    simp_all [ReadsTest]

/-- A known test reads the check. -/
theorem readsTest_some {b : Bool} {P : Prop} (h : b = true ↔ P) : ReadsTest (some b) P := by
  intro b' hb; cases hb; exact h

/-- An `if` of known conditions reads the check under the same `if`. -/
theorem readsTest_ite {c : Bool} {P : Prop} {o : Option Bool} (ho : c = true → ReadsTest o P) :
    ReadsTest (if c then o else some false) (c = true ∧ P) := by
  cases c
  · intro b hb; simp at hb; subst hb; simp
  · simpa using ho rfl

/-- The analyzer's kind tests read the task's kind checks, in order. -/
theorem kindTests_read {k : Prop} {st : State} {t : Task} (h : Sim k st t) (n : Str) (hn : t.name = n) :
    ∃ c₁ c₂ c₃ c₄ o₁ o₂ o₃ o₄,
      kindTests st n = [(c₁, .needsName, o₁), (c₂, .output, o₂), (c₃, .queue, o₃), (c₄, .scheduler, o₄)] ∧
      ReadsTest o₁ (t.kind = .func ∧ t.name = []) ∧
      ReadsTest o₂ ((t.kind = .func ∨ t.kind = .job) ∧ t.output ≠ []) ∧
      ReadsTest o₃ (t.kind ≠ .job ∧ (t.queue ≠ [] ∨ t.connection ≠ [])) ∧
      ReadsTest o₄ (t.kind = .command ∧ "schedule:".toList.isPrefixOf t.command = true) := by
  refine ⟨_, _, _, _, _, _, _, _, rfl, ?_, ?_, ?_, ?_⟩
  · apply readsTest_some
    rw [← h.kind, hn]; simp
  · have := readsTest_ite (c := st.kind == .func || st.kind == .job) (fun _ => readsTest_nonEmpty h.output)
    rw [← h.kind]; simpa using this
  · have := readsTest_ite (c := st.kind != .job)
      (fun _ => readsTest_orO (readsTest_nonEmpty h.queue) (readsTest_nonEmpty h.connection))
    rw [← h.kind]; simpa using this
  · have hc : ReadsTest (st.command.map ("schedule:".toList.isPrefixOf ·))
        ("schedule:".toList.isPrefixOf t.command = true) := by
      intro b hb
      have h9 := h.command
      cases hc : st.command with
      | none => rw [hc] at hb; cases hb
      | some c => rw [hc] at hb h9; simp only [ReadsArg] at h9; subst h9; simp at hb; subst hb; simp
    have := readsTest_ite (c := st.kind == .command) (fun _ => hc)
    rw [← h.kind]; simpa using this

/-- What `firstKind` says of four tests that read the kind checks:
a fail is `taskKinds`' problem, and a pass is none. -/
theorem firstKind_read {t : Task} {c₁ c₂ c₃ c₄ : Nat} {o₁ o₂ o₃ o₄ : Option Bool}
    (h₁ : ReadsTest o₁ (t.kind = .func ∧ t.name = []))
    (h₂ : ReadsTest o₂ ((t.kind = .func ∨ t.kind = .job) ∧ t.output ≠ []))
    (h₃ : ReadsTest o₃ (t.kind ≠ .job ∧ (t.queue ≠ [] ∨ t.connection ≠ [])))
    (h₄ : ReadsTest o₄ (t.kind = .command ∧ "schedule:".toList.isPrefixOf t.command = true)) :
    (∀ c p, firstKind [(c₁, .needsName, o₁), (c₂, .output, o₂), (c₃, .queue, o₃), (c₄, .scheduler, o₄)] =
      .fail c p → taskKinds t = some p) ∧
    (firstKind [(c₁, .needsName, o₁), (c₂, .output, o₂), (c₃, .queue, o₃), (c₄, .scheduler, o₄)] =
      .pass → taskKinds t = none) := by
  have key : ∀ (o : Option Bool) (P : Prop), ReadsTest o P →
      o = none ∨ (o = some true ∧ P) ∨ (o = some false ∧ ¬P) := by
    intro o P h
    rcases o with _ | ⟨_ | _⟩
    · exact .inl rfl
    · exact .inr (.inr ⟨rfl, fun hp => by simpa using (h false rfl).2 hp⟩)
    · exact .inr (.inl ⟨rfl, (h true rfl).1 rfl⟩)
  unfold taskKinds
  rcases key _ _ h₁ with rfl | ⟨rfl, e₁⟩ | ⟨rfl, e₁⟩
  · simp [firstKind]
  · rw [ite_eq_left e₁]; simp [firstKind]
  rw [ite_eq_right e₁]
  rcases key _ _ h₂ with rfl | ⟨rfl, e₂⟩ | ⟨rfl, e₂⟩
  · simp [firstKind]
  · rw [ite_eq_left e₂]; simp [firstKind]
  rw [ite_eq_right e₂]
  rcases key _ _ h₃ with rfl | ⟨rfl, e₃⟩ | ⟨rfl, e₃⟩
  · simp [firstKind]
  · rw [ite_eq_left e₃]; simp [firstKind]
  rw [ite_eq_right e₃]
  rcases key _ _ h₄ with rfl | ⟨rfl, e₄⟩ | ⟨rfl, e₄⟩
  · simp [firstKind]
  · rw [ite_eq_left e₄]; simp [firstKind]
  rw [ite_eq_right e₄]
  simp [firstKind]

/-- When every test is known, `firstKind` is never `unsure`. -/
theorem firstKind_ne_unsure (ts : List (Nat × Problem × Option Bool)) (h : ∀ x ∈ ts, x.2.2.isSome) :
    firstKind ts ≠ .unsure := by
  induction ts with
  | nil => simp [firstKind]
  | cons x ts ih =>
    obtain ⟨c, p, o⟩ := x
    have ho := h (c, p, o) List.mem_cons_self
    rcases o with _ | ⟨_ | _⟩
    · simp at ho
    · simpa [firstKind] using ih (fun y hy => h y (List.mem_cons_of_mem _ hy))
    · simp [firstKind]

/-- With the output, queue, connection, and a command task's command
known, the analyzer knows every kind test. -/
theorem kindTests_known {st : State} (n : Str) (ho : st.output.isSome) (hq : st.queue.isSome)
    (hc : st.connection.isSome) (hcmd : st.kind = .command → st.command.isSome) :
    ∀ x ∈ kindTests st n, x.2.2.isSome := by
  obtain ⟨o, ho⟩ := Option.isSome_iff_exists.1 ho
  obtain ⟨q, hq⟩ := Option.isSome_iff_exists.1 hq
  obtain ⟨cn, hc⟩ := Option.isSome_iff_exists.1 hc
  intro x hx
  simp only [kindTests, List.mem_cons, List.mem_nil_iff, or_false] at hx
  rcases hx with rfl | rfl | rfl | rfl
  · rfl
  · simp only [ho, nonEmpty]; split <;> rfl
  · simp only [hq, hc, nonEmpty]
    split
    · simp only [Option.map]
      generalize (q != []) = a
      generalize (cn != []) = b
      cases a <;> cases b <;> rfl
    · rfl
  · simp only
    split
    · rename_i hk
      obtain ⟨c, hc'⟩ := Option.isSome_iff_exists.1 (hcmd (by simpa using hk))
      simp [hc']
    · rfl

/-- The analyzer can't tell a kind test only when it doesn't report:
`unsure` makes it silent. -/
theorem report_unsure {st : State} {n : Str} (hn : st.name = some n) (hf : st.fail = .none)
    (hk : firstKind (kindTests st n) = .unsure) : report st = none := by
  unfold report; rw [hn, hf]; simp only [hk]

/-- A report the analyzer makes from a state it simulates is `check`'s.
Only a problem of the joined expression (`Problem.isCron`) needs the
registry to hold the command: `check` parses the expression after the
registry check, and gives every other problem before it. -/
theorem report_sound {k : Prop} {st : State} {t : Task} (h : Sim k st t) {commands : List Str}
    {call : Nat} {n : Str} {p : Problem} (hr : report st = some (call, n, p))
    (hcmd : p.isCron = true → HoldsCommand commands t) : t.check commands = .ours n p := by
  unfold report at hr
  cases hn : st.name with
  | none => rw [hn] at hr; cases hr
  | some n' =>
    rw [hn] at hr
    simp only at hr
    have htn : t.name = n' := by have := h.name; rw [hn] at this; exact this.symm
    have hfr := h.fail
    cases hf : st.fail with
    | silent => rw [hf] at hr; cases hr
    | ours q c =>
      rw [hf] at hr hfr
      simp only [Option.some.injEq, Prod.mk.injEq] at hr
      obtain ⟨-, rfl, rfl⟩ := hr
      simp only [FailReads] at hfr
      unfold Task.check; rw [hfr, htn]
    | none =>
      rw [hf] at hr hfr
      simp only [FailReads] at hfr
      simp only at hr
      obtain ⟨c₁, c₂, c₃, c₄, o₁, o₂, o₃, o₄, hts, h₁, h₂, h₃, h₄⟩ := kindTests_read h n' htn
      obtain ⟨kf, kp⟩ := firstKind_read (c₁ := c₁) (c₂ := c₂) (c₃ := c₃) (c₄ := c₄) h₁ h₂ h₃ h₄
      rw [check_none commands t hfr]
      cases hk : firstKind (kindTests st n') with
      | unsure => rw [hk] at hr; cases hr
      | fail c q =>
        rw [hk] at hr
        simp only [Option.some.injEq, Prod.mk.injEq] at hr
        obtain ⟨-, rfl, rfl⟩ := hr
        rw [kf c q (by rw [← hts]; exact hk), htn]
      | pass =>
        rw [hk] at hr
        simp only at hr
        rw [kp (by rw [← hts]; exact hk)]
        simp only
        cases hm : st.fields.mapM (·.text) with
        | none => rw [hm] at hr; cases hr
        | some texts =>
          rw [hm] at hr
          have hte := fieldsRead_mapM h.fields hm
          subst hte
          simp only at hr
          cases hj : t.fields.findIdx? (· = []) with
          | some j =>
            rw [hj] at hr
            simp only [Option.some.injEq, Prod.mk.injEq] at hr
            obtain ⟨-, rfl, rfl⟩ := hr
            have k5 : ¬(t.kind = .command ∧ t.command ∉ commands) := fun ⟨a, b⟩ => b (hcmd rfl a)
            rw [ite_eq_right k5, parseExpr_empty_field _ h.spaces h.len (findIdx_some hj), htn]
          | none =>
            rw [hj] at hr
            simp only at hr
            obtain ⟨a, b, c, d, e, hfs⟩ := five_of_length h.len
            have hfo := fieldsOf_five h.spaces (findIdx_none hj)
            rw [hfs] at hr hfo ⊢
            cases hb : firstBad 0 [a, b, c, d, e] with
            | none => rw [hb] at hr; cases hr
            | some x =>
              obtain ⟨j, ch⟩ := x
              rw [hb] at hr
              cases ch with
              | ok => cases hr
              | panic => cases hr
              | error er =>
                simp only [Option.some.injEq, Prod.mk.injEq] at hr
                obtain ⟨-, rfl, rfl⟩ := hr
                have k5 : ¬(t.kind = .command ∧ t.command ∉ commands) := fun ⟨a, b⟩ => b (hcmd rfl a)
                rw [ite_eq_right k5, (parseExpr_problem_iff a b c d e _ hfo).2 ⟨j, er, rfl, hb⟩, htn]

/-- A report `check` gives on a task the analyzer simulates with every
argument known is the analyzer's. -/
theorem report_complete {st : State} {t : Task} (h : Sim True st t) {commands : List Str}
    {n : Str} {p : Problem} (hc : t.check commands = .ours n p) :
    ∃ call, report st = some (call, n, p) := by
  obtain ⟨e1, e2, e3, e4, e5, e6, e7⟩ := h.exact trivial
  obtain ⟨n', hn⟩ := Option.isSome_iff_exists.1 e2
  have htn : t.name = n' := by have := h.name; rw [hn] at this; exact this.symm
  have hfr := h.fail
  unfold report
  rw [hn]
  simp only
  cases hinv : t.invalid with
  | some q =>
    have hc' := hc
    unfold Task.check at hc'
    rw [hinv] at hc'
    simp only [Result.ours.injEq] at hc'
    obtain ⟨rfl, rfl⟩ := hc'
    cases hf : st.fail with
    | none => rw [hf] at hfr; simp [FailReads, hinv] at hfr
    | ours q' c =>
      rw [hf] at hfr; simp only [FailReads, hinv, Option.some.injEq] at hfr
      subst hfr
      exact ⟨c, by rw [htn]⟩
    | silent => exact absurd hf e7
  | none =>
    have hf : st.fail = .none := by
      cases hf : st.fail with
      | none => rfl
      | ours q c => rw [hf] at hfr; simp [FailReads, hinv] at hfr
      | silent => exact absurd hf e7
    rw [hf]
    simp only
    rw [check_none commands t hinv] at hc
    obtain ⟨c₁, c₂, c₃, c₄, o₁, o₂, o₃, o₄, hts, h₁, h₂, h₃, h₄⟩ := kindTests_read h n' htn
    obtain ⟨kf, kp⟩ := firstKind_read (c₁ := c₁) (c₂ := c₂) (c₃ := c₃) (c₄ := c₄) h₁ h₂ h₃ h₄
    have hku : firstKind (kindTests st n') ≠ .unsure :=
      firstKind_ne_unsure _ (kindTests_known n' e3 e4 e5 (fun hk => by simpa [hf] using e6 hk))
    cases hk : firstKind (kindTests st n') with
    | unsure => exact absurd hk hku
    | fail c q =>
      rw [kf c q (by rw [← hts]; exact hk)] at hc
      simp only [Result.ours.injEq] at hc
      obtain ⟨rfl, rfl⟩ := hc
      exact ⟨c, by rw [htn]⟩
    | pass =>
      rw [kp (by rw [← hts]; exact hk)] at hc
      simp only at hc
      split at hc
      · cases hc
      rw [fieldsRead_known h.fields e1]
      simp only
      cases hj : t.fields.findIdx? (· = []) with
      | some j =>
        rw [parseExpr_empty_field _ h.spaces h.len (findIdx_some hj)] at hc
        simp only [Result.ours.injEq] at hc
        obtain ⟨rfl, rfl⟩ := hc
        exact ⟨_, by rw [htn]⟩
      | none =>
        obtain ⟨a, b, c, d, e, hfs⟩ := five_of_length h.len
        have hfo := fieldsOf_five h.spaces (findIdx_none hj)
        rw [hfs] at hc hfo ⊢
        cases hpe : parseExpr (join [' '] [a, b, c, d, e]) with
        | ok _ => rw [hpe] at hc; cases hc
        | panic => rw [hpe] at hc; cases hc
        | problem q =>
          rw [hpe] at hc
          simp only [Result.ours.injEq] at hc
          obtain ⟨rfl, rfl⟩ := hc
          obtain ⟨j, er, rfl, hb⟩ := (parseExpr_problem_iff a b c d e q hfo).1 hpe
          rw [hb]
          exact ⟨_, by rw [htn]⟩

/-! ## Soundness and completeness -/

/-- The analyzer reads every argument of the chain. -/
def Known (c : Chain Option) : Prop := ctorKnown c.ctor ∧ methodsKnown c.methods

/-- The arguments a `Command` or `Exec` quotes into the task's name are
ASCII. -/
def QuotesAscii (c : Chain Option) : Prop := quotesAscii c.ctor

/-- Soundness: when the analyzer reports problem `p` for the task named
`n`, `Schedule.Check` says `"schedule: the task n: p"` of the task the
program's chain makes. It holds for every value of the arguments the
analyzer can't read, since `c` reads `c'` whatever they are.

Its two hypotheses are about what the analyzer can't see:

- `AsciiAgrees cls`: Go's `unicode.IsLetter || unicode.IsDigit` agrees
  with `asciiCls` on the 128 ASCII runes, which is all the analyzer
  names a task from (`quotedAll`). It is a fact about Go's `unicode`
  tables, not about the chain.
- `HoldsCommand`, for a problem of the joined expression only
  (`Problem.isCron`): the application registers the command a command
  task runs. The registry is free; `registry_needed` shows a list
  without the command, where `Check` reports the registry instead. Every
  other problem comes before the registry check, so `sound_task` drops
  the hypothesis for them.

`sound_weekday` and `sound_partial` pass witnesses through it. -/
theorem sound {c : Chain Option} {c' : Chain Id} {cls : Char → Bool} {commands : List Str}
    {call : Nat} {n : Str} {p : Problem}
    (h : analyze c = some (call, n, p)) (hr : Reads c c') (hc : AsciiAgrees cls)
    (hcmd : p.isCron = true → HoldsCommand commands (run cls c')) :
    runtime cls commands c' = .ours n p :=
  report_sound (sim_replay (k := False) hc hr (fun f => f.elim)) h hcmd

/-- Soundness without the registry: a report whose problem isn't the
joined expression's, such as a kind check, a time, or the command line,
is what `Check` says in every application, whatever commands it
registers, since `check` gives it before the registry check
(`schedule/task.go:266-279`). `queue_before_registry` passes a witness
through it. -/
theorem sound_task {c : Chain Option} {c' : Chain Id} {cls : Char → Bool} (commands : List Str)
    {call : Nat} {n : Str} {p : Problem}
    (h : analyze c = some (call, n, p)) (hp : p.isCron = false) (hr : Reads c c') (hc : AsciiAgrees cls) :
    runtime cls commands c' = .ours n p :=
  sound h hr hc (fun e => by rw [hp] at e; cases e)

/-- Completeness: when the analyzer reads every argument (`Known`), the
arguments a command's or program's name quotes are ASCII (`QuotesAscii`,
the only names it builds), and `cls` agrees with ASCII, then every
problem of this area that `Check` gives, the analyzer reports, with the
same name. Both added hypotheses are about the chain's own arguments.
`ascii_needed` shows a non-ASCII argument, whose name depends on
Go's `unicode` tables. `complete_minute` passes a witness through it. -/
theorem complete {c : Chain Option} {c' : Chain Id} {cls : Char → Bool} {commands : List Str}
    {n : Str} {p : Problem}
    (hk : Known c) (hq : QuotesAscii c) (hr : Reads c c') (hc : AsciiAgrees cls)
    (h : runtime cls commands c' = .ours n p) :
    ∃ call, analyze c = some (call, n, p) :=
  report_complete (sim_replay (k := True) hc hr (fun _ => ⟨hk.1, hq, hk.2⟩)) h

/-- `check` reaches the cron expression only past the registry check, so
a panic means the registry holds a command task's command. -/
theorem holdsCommand_of_panic {commands : List Str} {t : Task} (h : t.check commands = .panic) :
    HoldsCommand commands t := by
  intro hk
  unfold Task.check at h
  split at h
  · cases h
  · simp only [hk, true_and] at h
    split at h; · cases h
    split at h; · cases h
    split at h; · cases h
    split at h; · cases h
    split at h; · cases h
    rename_i hn
    simpa using hn

/-- The analyzer is silent whenever the framework panics, which it does
when an item's low end plus its step passes `maxInt` (`fill_panic_iff`).
It needs no registry hypothesis: a panic means the registry passed.
`silent_panic_witness` shows the case the analyzer must not get wrong. -/
theorem silent_panic {c : Chain Option} {c' : Chain Id} {cls : Char → Bool} {commands : List Str}
    (hr : Reads c c') (hc : AsciiAgrees cls) (h : runtime cls commands c' = .panic) :
    analyze c = none := by
  cases ha : analyze c with
  | none => rfl
  | some x =>
    obtain ⟨call, n, p⟩ := x
    have := sound ha hr hc (fun _ => holdsCommand_of_panic h)
    rw [h] at this; cases this

/-! ## Witnesses -/

/-- The analyzer's own classes agree with ASCII, so a witness can use them. -/
theorem asciiAgrees_ascii : AsciiAgrees asciiCls := fun _ _ => rfl

/-- `s.Command("emails:send").Cron("0 0 * * 8")` in an application that
registers `emails:send`, through `sound`: `Check` reports the weekday 8. -/
theorem sound_weekday :
    runtime asciiCls ["emails:send".toList]
      ⟨.command "emails:send".toList [], [.cron "0 0 * * 8".toList]⟩ =
      .ours "emails:send".toList (.cron "0 0 * * 8".toList 4 (.value ['8'])) :=
  sound (c := ⟨.command (some "emails:send".toList) (some []), [.cron (some "0 0 * * 8".toList)]⟩)
    (call := 1) (by decide) ⟨⟨rfl, rfl⟩, ⟨rfl, trivial⟩⟩ asciiAgrees_ascii
    (fun _ _ => by decide +kernel)

/-- `s.Call("report", f).HourlyAt(m).Cron("* * *")` with `m` an argument
the analyzer can't read, through `sound`: for every `m`, `cls` that
agrees with ASCII, and registry, `Check` reports the three fields. -/
theorem sound_partial (m : Int) (cls : Char → Bool) (commands : List Str) (hc : AsciiAgrees cls) :
    runtime cls commands ⟨.call "report".toList, [.hourlyAt m, .cron "* * *".toList]⟩ =
      .ours "report".toList (.fields "* * *".toList) :=
  sound (c := ⟨.call (some "report".toList), [.hourlyAt none, .cron (some "* * *".toList)]⟩)
    (call := 2) (by decide) ⟨rfl, ⟨trivial, ⟨rfl, trivial⟩⟩⟩ hc (fun _ h => by cases h)

/-- `s.Call("report", f).HourlyAt(60)` through `complete`: `Check`
reports the minute 60, so the analyzer reports it too. -/
theorem complete_minute :
    ∃ call, analyze ⟨.call (some "report".toList), [.hourlyAt (some 60)]⟩ =
      some (call, "report".toList, .cron "60 * * * *".toList 0 (.value "60".toList)) :=
  complete (c' := ⟨.call "report".toList, [.hourlyAt 60]⟩) (cls := asciiCls) (commands := [])
    ⟨rfl, fun m hm => by simp at hm; subst hm; rfl⟩ trivial ⟨rfl, ⟨rfl, trivial⟩⟩ asciiAgrees_ascii
    (by decide +kernel)

/-- The panic `silent_panic` covers: `Cron("1/9223372036854775807 99 *
* *")` panics on the minute, so `Check` never reaches the hour's 99.
The analyzer is silent, and a validator that skipped the panicking
field to report the next would report the hour, which is wrong. -/
theorem silent_panic_witness :
    runtime asciiCls [] ⟨.call "report".toList, [.cron "1/9223372036854775807 99 * * *".toList]⟩ = .panic ∧
      analyze ⟨.call (some "report".toList), [.cron (some "1/9223372036854775807 99 * * *".toList)]⟩ = none ∧
      firstBad 0 ["1/9223372036854775807".toList, "99".toList, ['*'], ['*'], ['*']] = some (0, .panic) ∧
      checkAt 1 "99".toList = .error (.value "99".toList) := by
  refine ⟨by decide +kernel, by decide, by decide, by decide⟩

/-! ## Guards and their counterexamples -/

/-- The registry hypothesis of `sound` is needed: in an application that
doesn't register `emails:send`, `Check` reports the registry, while the
analyzer, which can't see the registry, reports the weekday. -/
theorem registry_needed :
    runtime asciiCls [] ⟨.command "emails:send".toList [], [.cron "0 0 * * 8".toList]⟩ =
      .noCommand "emails:send".toList "emails:send".toList ∧
      analyze ⟨.command (some "emails:send".toList) (some []), [.cron (some "0 0 * * 8".toList)]⟩ =
        some (1, "emails:send".toList, .cron "0 0 * * 8".toList 4 (.value ['8'])) := by
  refine ⟨by decide +kernel, by decide⟩

/-- The fail guard is needed: after `At(s)` with an `s` the analyzer
can't read, it stays silent on `HourlyAt(60)`. For `s = "nine"`, `Check`
reports the time, not the minute; for `s = "09:00"`, the minute. A
validator that ignored the unreadable earlier fail would report the
minute for both. -/
theorem fail_guard_needed :
    analyze ⟨.call (some "report".toList), [.atTime none, .hourlyAt (some 60)]⟩ = none ∧
      runtime asciiCls [] ⟨.call "report".toList, [.atTime "nine".toList, .hourlyAt 60]⟩ =
        .ours "report".toList (.time "nine".toList) ∧
      runtime asciiCls [] ⟨.call "report".toList, [.atTime "09:00".toList, .hourlyAt 60]⟩ =
        .ours "report".toList (.cron "60 * * * *".toList 0 (.value "60".toList)) := by
  refine ⟨by decide, by decide +kernel, by decide +kernel⟩

/-- Per chain: `At("nine").Cron("* * *")` reports only the time, at call
1, which is what `Check` says; the `Cron` problem behind it is never
reached. Without the `At`, the `Cron` problem is the chain's. -/
theorem chain_first :
    analyze ⟨.call (some "r".toList), [.atTime (some "nine".toList), .cron (some "* * *".toList)]⟩ =
        some (1, "r".toList, .time "nine".toList) ∧
      runtime asciiCls [] ⟨.call "r".toList, [.atTime "nine".toList, .cron "* * *".toList]⟩ =
        .ours "r".toList (.time "nine".toList) ∧
      analyze ⟨.call (some "r".toList), [.cron (some "* * *".toList)]⟩ =
        some (1, "r".toList, .fields "* * *".toList) ∧
      runtime asciiCls [] ⟨.call "r".toList, [.cron "* * *".toList]⟩ =
        .ours "r".toList (.fields "* * *".toList) := by
  refine ⟨by decide, by decide +kernel, by decide, by decide +kernel⟩

/-- The name is needed: with a name it can't read, the analyzer is
silent even though the problem is known, since `Check`'s message holds
the name, which is every `n`. -/
theorem name_needed (n : Str) (cls : Char → Bool) (commands : List Str) :
    analyze ⟨.call none, [.cron (some "* * *".toList)]⟩ = none ∧
      runtime cls commands ⟨.call n, [.cron "* * *".toList]⟩ = .ours n (.fields "* * *".toList) := by
  refine ⟨by decide, rfl⟩

/-- The kind checks come before the cron check: `Call("r", f)
.SendOutputTo("x").Cron("0 0 * * 8")` fails `Check`'s output check
before the weekday, so the analyzer reports the output, at the
`SendOutputTo` call, and not the weekday that the fields hold. -/
theorem kind_before_cron :
    analyze ⟨.call (some "r".toList), [.sendOutputTo (some "x".toList), .cron (some "0 0 * * 8".toList)]⟩ =
        some (1, "r".toList, .output) ∧
      runtime asciiCls [] ⟨.call "r".toList, [.sendOutputTo "x".toList, .cron "0 0 * * 8".toList]⟩ =
        .ours "r".toList .output ∧
      firstBad 0 [['0'], ['0'], ['*'], ['*'], ['8']] = some (4, .error (.value ['8'])) := by
  refine ⟨by decide, by decide +kernel, by decide⟩

/-- A kind check the analyzer can't tell silences the checks after it:
with `SendOutputTo(o)` for an `o` it can't read, `Check` on
`Call("r", f).SendOutputTo(o).OnQueue("q")` reports the output for
`o = "x"` and the queue for `o = ""`. A validator that skipped the
unknown check to report the next would report the queue for both. -/
theorem kind_unsure_needed :
    analyze ⟨.call (some "r".toList), [.sendOutputTo none, .onQueue (some ['q'])]⟩ = none ∧
      runtime asciiCls [] ⟨.call "r".toList, [.sendOutputTo ['x'], .onQueue ['q']]⟩ = .ours "r".toList .output ∧
      runtime asciiCls [] ⟨.call "r".toList, [.sendOutputTo [], .onQueue ['q']]⟩ = .ours "r".toList .queue := by
  refine ⟨by decide, by decide +kernel, by decide +kernel⟩

/-- The same for the queue's check before the scheduler's: on
`Command("schedule:run").OnConnection(c)`, `Check` reports the queue for
`c = "redis"` and the scheduler's command for `c = ""`. -/
theorem scheduler_unsure_needed :
    analyze ⟨.command (some "schedule:run".toList) (some []), [.onConnection none]⟩ = none ∧
      runtime asciiCls [] ⟨.command "schedule:run".toList [], [.onConnection "redis".toList]⟩ =
        .ours "schedule:run".toList .queue ∧
      runtime asciiCls [] ⟨.command "schedule:run".toList [], [.onConnection []]⟩ =
        .ours "schedule:run".toList .scheduler := by
  refine ⟨by decide, by decide +kernel, by decide +kernel⟩

/-- An `||` known from one side: `OnQueue(q).OnConnection("redis")` on a
command, with `q` it can't read, fails the queue's check whatever `q`
is, so the analyzer reports it, at the `OnConnection` call, through
`sound_task` for every `q`, `cls` that agrees with ASCII, and registry. -/
theorem queue_known_connection (q : Str) (cls : Char → Bool) (commands : List Str) (hc : AsciiAgrees cls) :
    runtime cls commands ⟨.command "emails:send".toList [], [.onQueue q, .onConnection "redis".toList]⟩ =
      .ours "emails:send".toList .queue :=
  sound_task (c := ⟨.command (some "emails:send".toList) (some []), [.onQueue none, .onConnection (some "redis".toList)]⟩)
    commands (call := 2) (by decide) rfl ⟨⟨rfl, rfl⟩, ⟨trivial, ⟨rfl, trivial⟩⟩⟩ hc

/-- The registry comes after the kind checks: `Command("reports:missing")
.OnQueue("emails")` in an application that registers no command fails
the queue's check, through `sound_task`. The registry's problem would
come only after it. -/
theorem queue_before_registry :
    runtime asciiCls [] ⟨.command "reports:missing".toList [], [.onQueue "emails".toList]⟩ =
      .ours "reports:missing".toList .queue :=
  sound_task (c := ⟨.command (some "reports:missing".toList) (some []), [.onQueue (some "emails".toList)]⟩)
    [] (call := 1) (by decide) rfl ⟨⟨rfl, rfl⟩, ⟨rfl, trivial⟩⟩ asciiAgrees_ascii

/-- A kept fail comes before the kind checks: `Call("", f)
.WithoutOverlappingFor(0)` reports the lifetime, at call 1, not the
missing name, and `Check` agrees. -/
theorem fail_before_kind :
    analyze ⟨.call (some []), [.withoutOverlappingFor (some 0)]⟩ = some (1, [], .overlap 0) ∧
      runtime asciiCls [] ⟨.call [], [.withoutOverlappingFor 0]⟩ = .ours [] (.overlap 0) := by
  refine ⟨by decide, by decide +kernel⟩

/-- The fail guard guards the kind checks too: after `At(s)` with an `s`
the analyzer can't read, it stays silent on `Call("", f)`'s missing
name. For `s = "nine"`, `Check` reports the time; for `s = "09:00"`, the
name. -/
theorem fail_guard_kind_needed :
    analyze ⟨.call (some []), [.atTime none]⟩ = none ∧
      runtime asciiCls [] ⟨.call [], [.atTime "nine".toList]⟩ = .ours [] (.time "nine".toList) ∧
      runtime asciiCls [] ⟨.call [], [.atTime "09:00".toList]⟩ = .ours [] .needsName := by
  refine ⟨by decide, by decide +kernel, by decide +kernel⟩

/-- A command line the analyzer can't read silences the task: for
`"emails:send 'x"`, `Check` reports the line's unmatched quote; for
`"emails:send"`, in an application that registers it, nothing. -/
theorem line_needed :
    analyze ⟨.command none (some []), []⟩ = none ∧
      runtime asciiCls [] ⟨.command "emails:send 'x".toList [], []⟩ =
        .ours "emails:send 'x".toList (.line "emails:send 'x".toList) ∧
      runtime asciiCls ["emails:send".toList] ⟨.command "emails:send".toList [], []⟩ = .ok := by
  refine ⟨by decide, by decide +kernel, by decide +kernel⟩

/-- `s.Command("schedule:run")` through `complete`: `Check` reports the
scheduler's command, so the analyzer reports it too. -/
theorem complete_scheduler :
    ∃ call, analyze ⟨.command (some "schedule:run".toList) (some []), []⟩ =
      some (call, "schedule:run".toList, .scheduler) :=
  complete (c' := ⟨.command "schedule:run".toList [], []⟩) (cls := asciiCls) (commands := [])
    ⟨⟨rfl, rfl⟩, fun m hm => by simp at hm⟩ (fun a ha => by simp at ha) ⟨⟨rfl, rfl⟩, trivial⟩ asciiAgrees_ascii
    (by decide +kernel)

/-- A field the analyzer can't read makes it silent: `HourlyAt(m)` with
`m` unknown has a problem for `m = 60` and none for `m = 5`. -/
theorem unknown_field_needed :
    analyze ⟨.call (some "r".toList), [.hourlyAt none]⟩ = none ∧
      runtime asciiCls [] ⟨.call "r".toList, [.hourlyAt 60]⟩ =
        .ours "r".toList (.cron "60 * * * *".toList 0 (.value "60".toList)) ∧
      runtime asciiCls [] ⟨.call "r".toList, [.hourlyAt 5]⟩ = .ok := by
  refine ⟨by decide, by decide +kernel, by decide +kernel⟩

/-- `QuotesAscii` is needed by `complete`: `Exec("tool", "é").Cron("* * *")`
has the fields problem, but its name is `tool é` when Go's `unicode`
calls `é` a letter and `tool 'é'` when it doesn't, so the analyzer,
which reads only ASCII, is silent. -/
theorem ascii_needed :
    analyze ⟨.exec (some "tool".toList) (some ["é".toList]), [.cron (some "* * *".toList)]⟩ = none ∧
      runtime (fun ch => asciiCls ch || ch == 'é') []
        ⟨.exec "tool".toList ["é".toList], [.cron "* * *".toList]⟩ =
        .ours "tool é".toList (.fields "* * *".toList) ∧
      runtime asciiCls [] ⟨.exec "tool".toList ["é".toList], [.cron "* * *".toList]⟩ =
        .ours "tool 'é'".toList (.fields "* * *".toList) := by
  refine ⟨by decide, by decide +kernel, by decide +kernel⟩

/-- A method can empty a field: `Days()` with no days writes an empty
weekday, so the joined expression has four fields, and both the
analyzer and `Check` report the field count, at the `Days` call. -/
theorem empty_days :
    analyze ⟨.call (some "r".toList), [.days (some [])]⟩ = some (1, "r".toList, .fields "* * * * ".toList) ∧
      runtime asciiCls [] ⟨.call "r".toList, [.days []]⟩ = .ours "r".toList (.fields "* * * * ".toList) := by
  refine ⟨by decide, by decide +kernel⟩

/-! ## Where a report points -/

/-- Every call the state names is at most `N`. -/
def CallsLe (N : Nat) (st : State) : Prop :=
  (∀ v ∈ st.fields, v.call ≤ N) ∧ (∀ p c, st.fail = .ours p c → c ≤ N) ∧
    st.nameAt ≤ N ∧ st.outputAt ≤ N ∧ st.queueAt ≤ N ∧ st.connectionAt ≤ N

/-- A fail at a call at most `N` keeps every call the state names at most `N`. -/
theorem callsLe_failWith {N : Nat} {st : State} (h : CallsLe N st) (f : Fail)
    (hf : ∀ p c, f = .ours p c → c ≤ N) : CallsLe N (st.failWith f) := by
  refine ⟨by simpa using h.1, fun p c e => ?_, ?_⟩
  · rw [failWith_fail] at e
    cases hs : st.fail with
    | none => rw [hs] at e; exact hf p c e
    | ours q d => rw [hs] at e; exact h.2.1 p c (hs.trans e)
    | silent => rw [hs] at e; cases e
  · unfold State.failWith; split <;> exact h.2.2

/-- A write at a call at most `N` keeps every call at most `N`. -/
theorem callsLe_write {N : Nat} {st : State} (h : CallsLe N st) (i : Nat) {v : Val} (hv : v.call ≤ N) :
    CallsLe N (st.write i v) :=
  ⟨fun w hw => by
    rcases List.mem_or_eq_of_mem_set hw with hw | rfl
    · exact h.1 w hw
    · exact hv, h.2⟩

/-- A step at a call at most `N` keeps every call at most `N`. -/
theorem callsLe_step {N : Nat} {st : State} (h : CallsLe N st) {c : Nat} (hc : c ≤ N) (o : Op) :
    CallsLe N (st.step c o) := by
  cases o with
  | set i v => exact callsLe_write h i hc
  | time so w =>
    cases so with
    | none =>
      have := callsLe_failWith h .silent (fun _ _ e => by cases e)
      simp only [State.step]
      split
      · exact callsLe_write (callsLe_write this 0 hc) 1 hc
      · exact this
    | some s =>
      simp only [State.step]
      split
      · exact callsLe_failWith h _ (fun _ _ e => by cases e; exact hc)
      · split
        · exact callsLe_write (callsLe_write h 0 hc) 1 hc
        · exact h
  | cron eo =>
    cases eo with
    | none =>
      have := callsLe_failWith h .silent (fun _ _ e => by cases e)
      simp only [State.step]
      exact ⟨fun v hv => by simp at hv; subst hv; exact hc, this.2⟩
    | some e =>
      simp only [State.step]
      split
      · exact ⟨fun v hv => by simp at hv; rcases hv with rfl | rfl | rfl | rfl | rfl <;> exact hc, h.2⟩
      · exact callsLe_failWith h _ (fun _ _ e => by cases e; exact hc)
  | overlap dO =>
    cases dO with
    | none => exact callsLe_failWith h .silent (fun _ _ e => by cases e)
    | some d =>
      simp only [State.step]
      split
      · exact callsLe_failWith h _ (fun _ _ e => by cases e; exact hc)
      · exact h
  | name s => exact ⟨h.1, h.2.1, hc, h.2.2.2⟩
  | output s => exact ⟨h.1, h.2.1, h.2.2.1, hc, h.2.2.2.2⟩
  | queue s => exact ⟨h.1, h.2.1, h.2.2.1, h.2.2.2.1, hc, h.2.2.2.2.2⟩
  | connection s => exact ⟨h.1, h.2.1, h.2.2.1, h.2.2.2.1, h.2.2.2.2.1, hc⟩

/-- Replaying methods numbered up to `N` keeps every call at most `N`. -/
theorem callsLe_methods {N : Nat} (ms : List (Method Option)) (k : Nat) {st : State} (h : CallsLe N st)
    (hk : k + ms.length ≤ N + 1) :
    CallsLe N ((ms.zip (List.range' k ms.length)).foldl
      (fun st (m, i) => (ops m).foldl (State.step i) st) st) := by
  induction ms generalizing k st with
  | nil => exact h
  | cons m ms ih =>
    simp only [List.length_cons, List.range'_succ, List.zip_cons_cons, List.foldl_cons]
    refine ih (k + 1) ?_ (by simp at hk; omega)
    have hkN : k ≤ N := by simp at hk; omega
    generalize ops m = os
    induction os generalizing st with
    | nil => exact h
    | cons o os ih' => exact ih' (callsLe_step h hkN o)

/-- The constructor's state names only call 0. -/
theorem callsLe_start (c : Ctor Option) : CallsLe 0 (start c) := by
  have hf : ∀ (k : Kind) (n : Option Str), CallsLe 0 (fresh k n) := fun k n =>
    ⟨fun v hv => by simp [fresh] at hv; subst hv; exact Nat.le_refl _, fun p c e => by simp [fresh] at e,
      Nat.le_refl _, Nat.le_refl _, Nat.le_refl _, Nat.le_refl _⟩
  cases c with
  | call a => exact hf _ _
  | command a as =>
    cases a with
    | none => exact ⟨(hf .command none).1, fun p c e => by simp [start] at e, (hf .command none).2.2⟩
    | some l =>
      simp only [start]
      split
      · exact ⟨fun v hv => by simp [fresh] at hv; subst hv; exact Nat.le_refl _,
          fun p c e => by simp [fresh] at e, Nat.le_refl _, Nat.le_refl _, Nat.le_refl _, Nat.le_refl _⟩
      · exact ⟨fun v hv => by simp [fresh] at hv; subst hv; exact Nat.le_refl _,
          fun p c e => by cases e; exact Nat.le_refl _, Nat.le_refl _, Nat.le_refl _, Nat.le_refl _, Nat.le_refl _⟩
      · exact ⟨fun v hv => by simp [fresh] at hv; subst hv; exact Nat.le_refl _,
          fun p c e => by cases e; exact Nat.le_refl _, Nat.le_refl _, Nat.le_refl _, Nat.le_refl _, Nat.le_refl _⟩
  | exec a as => exact hf _ _
  | shell a => exact hf _ _
  | job a => exact hf _ _

/-- A report at most `M` is at most any `N` above it. -/
theorem callsLe_mono {M N : Nat} {st : State} (h : CallsLe M st) (hMN : M ≤ N) : CallsLe N st :=
  ⟨fun v hv => Nat.le_trans (h.1 v hv) hMN, fun p c e => Nat.le_trans (h.2.1 p c e) hMN,
    Nat.le_trans h.2.2.1 hMN, Nat.le_trans h.2.2.2.1 hMN, Nat.le_trans h.2.2.2.2.1 hMN,
    Nat.le_trans h.2.2.2.2.2 hMN⟩

/-- The call a kind check fails at is one of its tests'. -/
theorem firstKind_call {ts : List (Nat × Problem × Option Bool)} {c : Nat} {p : Problem}
    (h : firstKind ts = .fail c p) : ∃ x ∈ ts, x.1 = c := by
  induction ts with
  | nil => simp [firstKind] at h
  | cons x ts ih =>
    obtain ⟨c', p', o⟩ := x
    rcases o with _ | ⟨_ | _⟩
    · simp [firstKind] at h
    · obtain ⟨y, hy, e⟩ := ih (by simpa [firstKind] using h)
      exact ⟨y, List.mem_cons_of_mem _ hy, e⟩
    · simp only [firstKind, Kinds.fail.injEq] at h
      exact ⟨_, List.mem_cons_self, h.1⟩

/-- A report points at a call of the chain: 0 for the constructor, or one
of its methods, from 1 to their count. The Go analyzer reports at the
call this names. -/
theorem report_call {c : Chain Option} {call : Nat} {n : Str} {p : Problem}
    (h : analyze c = some (call, n, p)) : call ≤ c.methods.length := by
  have hst : CallsLe c.methods.length (replay c) := by
    unfold replay
    exact callsLe_methods c.methods 1 (callsLe_mono (callsLe_start c.ctor) (Nat.zero_le _)) (by omega)
  have hget : ∀ j, ((replay c).fields.getD j ⟨none, 0⟩).call ≤ c.methods.length := fun j => by
    rw [List.getD_eq_getElem?_getD]
    cases hj : (replay c).fields[j]? with
    | none => simp
    | some v => exact hst.1 v (List.mem_of_getElem? hj)
  have hkind : ∀ n, ∀ x ∈ kindTests (replay c) n, x.1 ≤ c.methods.length := fun n x hx => by
    simp only [kindTests, List.mem_cons, List.mem_nil_iff, or_false] at hx
    rcases hx with rfl | rfl | rfl | rfl
    · exact hst.2.2.1
    · exact hst.2.2.2.1
    · simp only; split
      · exact hst.2.2.2.2.1
      · exact hst.2.2.2.2.2
    · exact Nat.zero_le _
  unfold analyze report at h
  split at h
  · cases h
  · rename_i n' _
    split at h
    · cases h
    · rename_i p' c' hf
      simp only [Option.some.injEq, Prod.mk.injEq] at h
      obtain ⟨rfl, -, -⟩ := h
      exact hst.2.1 _ _ hf
    · split at h
      · cases h
      · rename_i c' p' hk
        simp only [Option.some.injEq, Prod.mk.injEq] at h
        obtain ⟨rfl, -, -⟩ := h
        obtain ⟨x, hx, rfl⟩ := firstKind_call hk
        exact hkind n' x hx
      · split at h
        · cases h
        · split at h
          · simp only [Option.some.injEq, Prod.mk.injEq] at h
            obtain ⟨rfl, -, -⟩ := h
            exact hget _
          · split at h
            · simp only [Option.some.injEq, Prod.mk.injEq] at h
              obtain ⟨rfl, -, -⟩ := h
              exact hget _
            · cases h

/-! ## Helpers never break the expression -/

/-- The methods that write only constants and times, or nothing the cron
expression reads. -/
def Helper : Method Id → Prop
  | .plain _ | .atTime _ | .dailyAt _ | .lastDayOfMonth _ | .name _ | .onQueue _ | .onConnection _
  | .sendOutputTo _ | .appendOutputTo _ | .withoutOverlappingFor _ | .between _ _
  | .unlessBetween _ _ => True
  | _ => False

/-- Five fields, each of which parses in its place. -/
def FieldsOk (fs : List Str) : Prop :=
  fs.length = 5 ∧ ∀ i (h : i < fs.length), checkAt i fs[i] = .ok ∧ fs[i] ≠ [] ∧ SpaceFree fs[i]

/-- Writing a field that parses keeps five fields that parse. -/
theorem fieldsOk_set {fs : List Str} (h : FieldsOk fs) {i : Nat} {v : Str}
    (hv : checkAt i v = .ok ∧ v ≠ [] ∧ SpaceFree v) : FieldsOk (fs.set i v) := by
  refine ⟨by simp [h.1], fun j hj => ?_⟩
  rw [List.getElem_set]
  split
  · rename_i e; subst e; exact hv
  · exact h.2 j (by simpa using hj)

/-- A run of writes that parse keeps five fields that parse. -/
theorem fieldsOk_writes {fs : List Str} (h : FieldsOk fs) (ws : List (Nat × Str))
    (hw : ∀ x ∈ ws, checkAt x.1 x.2 = .ok ∧ x.2 ≠ [] ∧ SpaceFree x.2) (t : Task) (ht : t.fields = fs) :
    FieldsOk (ws.foldl (fun t x => t.set x.1 x.2) t).fields := by
  induction ws generalizing t fs with
  | nil => simpa [ht] using h
  | cons x ws ih =>
    simp only [List.foldl_cons]
    exact ih (fieldsOk_set h (hw x List.mem_cons_self)) (fun y hy => hw y (List.mem_cons_of_mem _ hy))
      _ (by simp [Task.set, ht])

/-- `At` keeps five fields that parse, whatever its time. -/
theorem fieldsOk_atTime {t : Task} (h : FieldsOk t.fields) (s : Str) : FieldsOk (t.atTime s).fields := by
  rcases atTime_cases t s with ⟨m, hm, ht⟩ | ⟨-, ht⟩ <;> rw [ht]
  · obtain ⟨a, b, c, d⟩ := atTime_writes_ok hm
    exact fieldsOk_set (fieldsOk_set h ⟨a, b, itoa_spaceFree _⟩) ⟨c, d, itoa_spaceFree _⟩
  · rw [fail_fields]; exact h

/-- A time check leaves the fields alone. -/
theorem fieldsOk_chk {t : Task} (h : FieldsOk t.fields) (s : Str) : FieldsOk (chk t s).fields := by
  unfold chk; split
  · rw [fail_fields]; exact h
  · exact h

/-- Each helper method keeps five fields that parse. -/
theorem fieldsOk_helper {t : Task} (h : FieldsOk t.fields) {m : Method Id} (hm : Helper m) :
    FieldsOk (t.apply m).fields := by
  cases m <;> (try exact False.elim hm) <;> simp only [Task.apply]
  case plain p =>
    rw [plain_eq]
    exact fieldsOk_writes h _ (fun x hx => (plainWrites_ok p x hx).2) t rfl
  case atTime s => exact fieldsOk_atTime h s
  case dailyAt s => exact fieldsOk_atTime h s
  case lastDayOfMonth s =>
    exact fieldsOk_atTime (fieldsOk_set h (opsConstants_ok (2, ['L']) (by simp))) s
  case name => exact h
  case onQueue => exact h
  case onConnection => exact h
  case sendOutputTo => exact h
  case appendOutputTo => exact h
  case withoutOverlappingFor d =>
    unfold Task.withoutOverlappingFor; split
    · rw [fail_fields]; exact h
    · exact h
  case between a b => rw [window_eq]; exact fieldsOk_chk (fieldsOk_chk h a) b
  case unlessBetween a b => rw [window_eq]; exact fieldsOk_chk (fieldsOk_chk h a) b

/-- A new task's five `*` parse. -/
theorem fieldsOk_stars : FieldsOk [['*'], ['*'], ['*'], ['*'], ['*']] := by
  refine ⟨rfl, fun i hi => ?_⟩
  simp only [SpaceFree]
  obtain _ | _ | _ | _ | _ | i := i <;> simp at hi ⊢ <;> first | omega | decide

/-- Every constructor leaves the five `*`. -/
theorem ctor_fields (cls : Char → Bool) (c : Ctor Id) :
    (c.task cls).fields = [['*'], ['*'], ['*'], ['*'], ['*']] := by
  cases c with
  | command line args => exact (command_task cls line args).2.1
  | _ => rfl

/-- A chain of only helpers never breaks the cron expression: whatever
times `At` was given and whatever constants the methods without
arguments write, the five fields the task keeps parse (`plainWrites_ok`,
`opsConstants_ok`, `atTime_writes_ok`). So the area's cron problems come
only from `Cron` and from the numbers and lists the other methods
take. -/
theorem helpers_parse (cls : Char → Bool) (c : Chain Id) (h : ∀ m ∈ c.methods, Helper m) :
    ∃ e, parseExpr (join [' '] (run cls c).fields) = .ok e := by
  have hok : FieldsOk (run cls c).fields := by
    unfold run
    have h0 := ctor_fields cls c.ctor
    generalize c.ctor.task cls = t at h0
    have ht : FieldsOk t.fields := h0 ▸ fieldsOk_stars
    clear h0
    generalize c.methods = ms at h
    induction ms generalizing t with
    | nil => exact ht
    | cons m ms ih =>
      exact ih _ (fieldsOk_helper ht (h m List.mem_cons_self)) (fun x hx => h x (List.mem_cons_of_mem _ hx))
  obtain ⟨hl, hf⟩ := hok
  obtain ⟨a, b, c', d, e, hfs⟩ := five_of_length hl
  have hsp : ∀ x ∈ (run cls c).fields, SpaceFree x := fun x hx => by
    obtain ⟨i, hi, rfl⟩ := List.getElem_of_mem hx; exact (hf i hi).2.2
  have hne : ∀ x ∈ (run cls c).fields, x ≠ [] := fun x hx => by
    obtain ⟨i, hi, rfl⟩ := List.getElem_of_mem hx; exact (hf i hi).2.1
  have hfo := fieldsOf_five hsp hne
  rw [hfs] at hfo hf ⊢
  refine (parseExpr_ok_iff a b c' d e hfo).2 ?_
  have f0 : checkAt 0 a = .ok := (hf 0 (by simp)).1
  have f1 : checkAt 1 b = .ok := (hf 1 (by simp)).1
  have f2 : checkAt 2 c' = .ok := (hf 2 (by simp)).1
  have f3 : checkAt 3 d = .ok := (hf 3 (by simp)).1
  have f4 : checkAt 4 e = .ok := (hf 4 (by simp)).1
  simp [firstBad, f0, f1, f2, f3, f4]

end LaravelGoLint.Schedule.Analyze

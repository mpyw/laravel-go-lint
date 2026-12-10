import LaravelGoLint.Schedule.Sim

/-!
# The analyzer against the framework

`sound`: when the analyzer reports a problem on a chain, `Schedule.Check`
gives that problem, with that name, for every value of the arguments the
analyzer can't read. `complete`: when the analyzer reads every argument,
it reports every problem of this area that `Check` gives. Both are per
chain: a chain is a statement of its own, so it is all the program does
to its task.

The guards each come with a chain where dropping the guard is wrong:
`registry_needed`, `fail_guard_needed`, `kind_guard_needed`,
`name_needed`, `unknown_field_needed`, `ascii_needed`, and
`silent_panic` for the panic.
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

/-- With no problem kept and the kind checks passed, `check` is the
joined fields' parse. -/
theorem check_fields (commands : List Str) (t : Task) (hinv : t.invalid = none)
    (h1 : ¬(t.kind = .func ∧ t.name = []))
    (h2 : ¬((t.kind = .func ∨ t.kind = .job) ∧ t.output ≠ []))
    (h3 : ¬(t.kind ≠ .job ∧ (t.queue ≠ [] ∨ t.connection ≠ [])))
    (h4 : ¬(t.kind = .command ∧ "schedule:".toList.isPrefixOf t.command = true))
    (h5 : ¬(t.kind = .command ∧ t.command ∉ commands)) :
    t.check commands = match parseExpr (join [' '] t.fields) with
      | .ok _ => .ok
      | .problem p => .ours t.name p
      | .panic => .panic := by
  unfold Task.check
  rw [hinv]
  simp only [h1, h2, h3, h4, h5, ite_false]
  rfl

/-- What the analyzer's `kindPasses` says of a task it simulates. -/
theorem kindPasses_sound {k : Prop} {st : State} {t : Task} (h : Sim k st t) (hn : st.name.isSome)
    (hk : kindPasses st = true) :
    ¬(t.kind = .func ∧ t.name = []) ∧ ¬((t.kind = .func ∨ t.kind = .job) ∧ t.output ≠ []) ∧
      ¬(t.kind ≠ .job ∧ (t.queue ≠ [] ∨ t.connection ≠ [])) ∧
      ¬(t.kind = .command ∧ "schedule:".toList.isPrefixOf t.command = true) := by
  obtain ⟨h1, -, -, -, h5, h6, h7, h8, h9, -, -⟩ := h
  obtain ⟨n, hn'⟩ := Option.isSome_iff_exists.1 hn
  unfold kindPasses at hk
  rw [hn'] at h5 hk
  simp only [ReadsArg] at h5
  subst h5
  rw [← h1]
  cases hcmd : st.command <;> simp only [hcmd] at h9 hk <;>
    cases hkind : st.kind <;> simp [hkind] at hk ⊢ <;> simp_all [ReadsArg, ← List.isPrefixOf_iff_prefix]

/-- A report the analyzer makes from a state it simulates is `check`'s,
when the registry holds the command. -/
theorem report_sound {k : Prop} {st : State} {t : Task} (h : Sim k st t) {commands : List Str}
    {call : Nat} {n : Str} {p : Problem} (hr : report st = some (call, n, p))
    (hcmd : HoldsCommand commands t) : t.check commands = .ours n p := by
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
      by_cases hkp : kindPasses st = true
      · simp only [hkp, Bool.not_true, Bool.false_eq_true, ite_false] at hr
        obtain ⟨k1, k2, k3, k4⟩ := kindPasses_sound h (by simp [hn]) hkp
        have k5 : ¬(t.kind = .command ∧ t.command ∉ commands) := fun ⟨a, b⟩ => b (hcmd a)
        rw [check_fields commands t hfr k1 k2 k3 k4 k5, htn]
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
            rw [parseExpr_empty_field _ h.spaces h.len (findIdx_some hj)]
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
                rw [(parseExpr_problem_iff a b c d e _ hfo).2 ⟨j, er, rfl, hb⟩]
      · simp only [Bool.not_eq_true] at hkp
        simp [hkp] at hr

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
  | some i =>
    have hc' := hc
    unfold Task.check at hc'
    rw [hinv] at hc'
    cases i with
    | ours q =>
      simp only [Result.ours.injEq] at hc'
      obtain ⟨rfl, rfl⟩ := hc'
      cases hf : st.fail with
      | none => rw [hf] at hfr; simp [FailReads, hinv] at hfr
      | ours q' c =>
        rw [hf] at hfr; simp only [FailReads, hinv, Option.some.injEq, Invalid.ours.injEq] at hfr
        subst hfr
        exact ⟨c, by rw [htn]⟩
      | silent =>
        obtain ⟨j, hj, hn'⟩ := e7 hf
        rw [hinv] at hj; cases hj
        exact absurd rfl (hn' q)
    | _ => simp at hc'
  | none =>
    have hf : st.fail = .none := by
      cases hf : st.fail with
      | none => rfl
      | ours q c => rw [hf] at hfr; simp [FailReads, hinv] at hfr
      | silent => obtain ⟨j, hj, -⟩ := e7 hf; rw [hinv] at hj; cases hj
    rw [hf]
    simp only
    have hc' := hc
    unfold Task.check at hc'
    rw [hinv] at hc'
    simp only at hc'
    -- the kind checks passed, so the analyzer's do too
    split at hc'
    · cases hc'
    rename_i k1
    split at hc'
    · cases hc'
    rename_i k2
    split at hc'
    · cases hc'
    rename_i k3
    split at hc'
    · cases hc'
    rename_i k4
    split at hc'
    · cases hc'
    rename_i k5
    have hkp : kindPasses st = true := by
      obtain ⟨h1, -, -, -, -, h6, h7, h8, h9, -, -⟩ := h
      obtain ⟨o, ho⟩ := Option.isSome_iff_exists.1 e3
      obtain ⟨q, hq⟩ := Option.isSome_iff_exists.1 e4
      obtain ⟨cn, hcn⟩ := Option.isSome_iff_exists.1 e5
      rw [ho] at h6; rw [hq] at h7; rw [hcn] at h8
      simp only [ReadsArg] at h6 h7 h8
      subst h6 h7 h8
      unfold kindPasses
      rw [hn, ho, hq, hcn, h1]
      rw [← htn]
      cases hkind : t.kind <;> simp_all
      obtain ⟨c, hc⟩ := Option.isSome_iff_exists.1 e6
      rw [hc] at h9 ⊢
      simp only [ReadsArg] at h9
      subst h9
      simpa [← List.isPrefixOf_iff_prefix] using k4
    simp only [hkp, Bool.not_true, Bool.false_eq_true, ite_false]
    rw [fieldsRead_known h.fields e1]
    simp only
    cases hj : t.fields.findIdx? (· = []) with
    | some j =>
      rw [parseExpr_empty_field _ h.spaces h.len (findIdx_some hj)] at hc'
      simp only [Result.ours.injEq] at hc'
      obtain ⟨rfl, rfl⟩ := hc'
      exact ⟨_, by rw [htn]⟩
    | none =>
      obtain ⟨a, b, c, d, e, hfs⟩ := five_of_length h.len
      have hfo := fieldsOf_five h.spaces (findIdx_none hj)
      rw [hfs] at hc' hfo ⊢
      cases hpe : parseExpr (join [' '] [a, b, c, d, e]) with
      | ok _ => rw [hpe] at hc'; cases hc'
      | panic => rw [hpe] at hc'; cases hc'
      | problem q =>
        rw [hpe] at hc'
        simp only [Result.ours.injEq] at hc'
        obtain ⟨rfl, rfl⟩ := hc'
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
- `HoldsCommand`: the application registers the command a command task
  runs. The registry is free; `registry_needed` shows a list without
  the command, where `Check` reports the registry instead.

`sound_weekday` and `sound_partial` pass witnesses through it. -/
theorem sound {c : Chain Option} {c' : Chain Id} {cls : Char → Bool} {commands : List Str}
    {call : Nat} {n : Str} {p : Problem}
    (h : analyze c = some (call, n, p)) (hr : Reads c c') (hc : AsciiAgrees cls)
    (hcmd : HoldsCommand commands (run cls c')) :
    runtime cls commands c' = .ours n p :=
  report_sound (sim_replay (k := False) hc hr (fun f => f.elim)) h hcmd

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
    have := sound ha hr hc (holdsCommand_of_panic h)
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
    (fun _ => by decide +kernel)

/-- `s.Call("report", f).HourlyAt(m).Cron("* * *")` with `m` an argument
the analyzer can't read, through `sound`: for every `m`, `cls` that
agrees with ASCII, and registry, `Check` reports the three fields. -/
theorem sound_partial (m : Int) (cls : Char → Bool) (commands : List Str) (hc : AsciiAgrees cls) :
    runtime cls commands ⟨.call "report".toList, [.hourlyAt m, .cron "* * *".toList]⟩ =
      .ours "report".toList (.fields "* * *".toList) :=
  sound (c := ⟨.call (some "report".toList), [.hourlyAt none, .cron (some "* * *".toList)]⟩)
    (call := 2) (by decide) ⟨rfl, ⟨trivial, ⟨rfl, trivial⟩⟩⟩ hc (fun h => by cases h)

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
      .other "emails:send".toList (.noCommand "emails:send".toList) ∧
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

/-- The kind checks guard the cron check: `Call("r", f).SendOutputTo("x")
.Cron("0 0 * * 8")` fails `Check`'s output check before the weekday, so
the analyzer, whose `kindPasses` fails, is silent. Without the guard it
would report the weekday. -/
theorem kind_guard_needed :
    analyze ⟨.call (some "r".toList), [.sendOutputTo (some "x".toList), .cron (some "0 0 * * 8".toList)]⟩ =
        none ∧
      runtime asciiCls [] ⟨.call "r".toList, [.sendOutputTo "x".toList, .cron "0 0 * * 8".toList]⟩ =
        .other "r".toList .output ∧
      firstBad 0 [['0'], ['0'], ['*'], ['*'], ['8']] = some (4, .error (.value ['8'])) := by
  refine ⟨by decide, by decide +kernel, by decide⟩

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
  (∀ v ∈ st.fields, v.call ≤ N) ∧ ∀ p c, st.fail = .ours p c → c ≤ N

/-- A fail at a call at most `N` keeps every call the state names at most `N`. -/
theorem callsLe_failWith {N : Nat} {st : State} (h : CallsLe N st) (f : Fail)
    (hf : ∀ p c, f = .ours p c → c ≤ N) : CallsLe N (st.failWith f) := by
  refine ⟨by simpa using h.1, fun p c e => ?_⟩
  rw [failWith_fail] at e
  cases hs : st.fail with
  | none => rw [hs] at e; exact hf p c e
  | ours q d => rw [hs] at e; exact h.2 p c (hs.trans e)
  | silent => rw [hs] at e; cases e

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
      · exact callsLe_failWith h .silent (fun _ _ e => by cases e)
      · exact h
  | name s => exact h
  | output s => exact h
  | queue s => exact h
  | connection s => exact h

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
    ⟨fun v hv => by simp [fresh] at hv; subst hv; exact Nat.le_refl _, fun p c e => by simp [fresh] at e⟩
  cases c with
  | call a => exact hf _ _
  | command a as =>
    cases a with
    | none => exact ⟨(hf .command none).1, fun p c e => by simp [start] at e⟩
    | some l =>
      simp only [start]
      split
      · exact ⟨fun v hv => by simp [fresh] at hv; subst hv; exact Nat.le_refl _,
          fun p c e => by simp [fresh] at e⟩
      · exact ⟨fun v hv => by simp [fresh] at hv; subst hv; exact Nat.le_refl _,
          fun p c e => by simp at e⟩
  | exec a as => exact hf _ _
  | shell a => exact hf _ _
  | job a => exact hf _ _

/-- A report points at a call of the chain: 0 for the constructor, or one
of its methods, from 1 to their count. The Go analyzer reports at the
call this names. -/
theorem report_call {c : Chain Option} {call : Nat} {n : Str} {p : Problem}
    (h : analyze c = some (call, n, p)) : call ≤ c.methods.length := by
  have hst : CallsLe c.methods.length (replay c) := by
    unfold replay
    exact callsLe_methods c.methods 1
      ⟨fun v hv => Nat.le_trans ((callsLe_start c.ctor).1 v hv) (Nat.zero_le _),
       fun p c' e => Nat.le_trans ((callsLe_start c.ctor).2 p c' e) (Nat.zero_le _)⟩ (by omega)
  have hget : ∀ j, ((replay c).fields.getD j ⟨none, 0⟩).call ≤ c.methods.length := fun j => by
    rw [List.getD_eq_getElem?_getD]
    cases hj : (replay c).fields[j]? with
    | none => simp
    | some v => exact hst.1 v (List.mem_of_getElem? hj)
  unfold analyze report at h
  split at h
  · cases h
  · split at h
    · cases h
    · rename_i p' c' hf
      simp only [Option.some.injEq, Prod.mk.injEq] at h
      obtain ⟨rfl, -, -⟩ := h
      exact hst.2 _ _ hf
    · split at h
      · cases h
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

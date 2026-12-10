import LaravelGoLint.Schedule.Field

/-!
# The analyzer's replay simulates the framework's task

What it means for the analyzer's view of a chain (`Chain Option`) to
read a program's chain (`Chain Id`), and the invariant between the
analyzer's `replay` and the framework's `run` that `Sound.lean` builds
on: every field, name, output, queue, connection, and command the
analyzer knows is the task's, the kind is the task's, the analyzer's
first fail is the task's when it isn't `silent`, and every field of the
task is free of spaces.

`Sim k` carries a second part when `k` holds: then the analyzer knows
everything, and a `silent` fail is a problem in the framework's other
words. `Sound.sound` uses `Sim False`, and `Sound.complete` uses
`Sim True` with every argument known.
-/

namespace LaravelGoLint.Schedule.Analyze

open LaravelGoLint.Schedule

/-! ## Reading a chain -/

/-- An argument the analyzer knows is the program's value; one it
doesn't (`none`) may be any value. -/
def ReadsArg {α : Type} : Option α → α → Prop
  | none, _ => True
  | some x, y => x = y

/-- A known argument reads its own value. -/
theorem readsArg_some {α : Type} (x : α) : ReadsArg (some x) x := rfl

/-- The analyzer's constructor reads the program's: the same
constructor, and each argument it knows is the program's. -/
def ctorReads : Ctor Option → Ctor Id → Prop
  | .call a, .call b => ReadsArg a b
  | .command a as, .command b bs => ReadsArg a b ∧ ReadsArg as bs
  | .exec a as, .exec b bs => ReadsArg a b ∧ ReadsArg as bs
  | .shell a, .shell b => ReadsArg a b
  | .job a, .job b => ReadsArg a b
  | _, _ => False

/-- The analyzer's method reads the program's. -/
def methodReads : Method Option → Method Id → Prop
  | .name a, .name b | .onQueue a, .onQueue b | .onConnection a, .onConnection b
  | .sendOutputTo a, .sendOutputTo b | .appendOutputTo a, .appendOutputTo b => ReadsArg a b
  | .withoutOverlappingFor a, .withoutOverlappingFor b => ReadsArg a b
  | .between a b, .between a' b' | .unlessBetween a b, .unlessBetween a' b' =>
    ReadsArg a a' ∧ ReadsArg b b'
  | .cron a, .cron b | .atTime a, .atTime b | .dailyAt a, .dailyAt b
  | .lastDayOfMonth a, .lastDayOfMonth b => ReadsArg a b
  | .hourlyAt a, .hourlyAt b => ReadsArg a b
  | .twiceDaily a b, .twiceDaily a' b' => ReadsArg a a' ∧ ReadsArg b b'
  | .twiceDailyAt a b m, .twiceDailyAt a' b' m' => ReadsArg a a' ∧ ReadsArg b b' ∧ ReadsArg m m'
  | .weeklyOn d s, .weeklyOn d' s' | .monthlyOn d s, .monthlyOn d' s'
  | .quarterlyOn d s, .quarterlyOn d' s' => ReadsArg d d' ∧ ReadsArg s s'
  | .days a, .days b | .daysOfMonth a, .daysOfMonth b => ReadsArg a b
  | .twiceMonthly a b s, .twiceMonthly a' b' s' => ReadsArg a a' ∧ ReadsArg b b' ∧ ReadsArg s s'
  | .yearlyOn m d s, .yearlyOn m' d' s' => ReadsArg m m' ∧ ReadsArg d d' ∧ ReadsArg s s'
  | .plain p, .plain q => p = q
  | _, _ => False

/-- The analyzer's methods read the program's, in order. -/
def methodsRead : List (Method Option) → List (Method Id) → Prop
  | [], [] => True
  | m :: ms, m' :: ms' => methodReads m m' ∧ methodsRead ms ms'
  | _, _ => False

/-- The analyzer's chain `c` reads the program's chain `c'`: the same
constructor and methods in order, and each argument the analyzer knows
is the program's. An argument it doesn't know is any value. -/
def Reads (c : Chain Option) (c' : Chain Id) : Prop :=
  ctorReads c.ctor c'.ctor ∧ methodsRead c.methods c'.methods

/-- `cls`, which is `unicode.IsLetter(r) || unicode.IsDigit(r)` in the
program, agrees with the analyzer's on ASCII. -/
def AsciiAgrees (cls : Char → Bool) : Prop := ∀ ch : Char, ch.toNat < 128 → cls ch = asciiCls ch

/-- The application's commands hold the command a command task runs.
`commands` is free in `runtime`: the analyzer can't see the registry. -/
def HoldsCommand (commands : List Str) (t : Task) : Prop := t.kind = .command → t.command ∈ commands

/-! ## The invariant -/

/-- The fields the analyzer knows are the task's. -/
def FieldsRead : List Val → List Str → Prop
  | [], [] => True
  | v :: vs, x :: xs => ReadsArg v.text x ∧ FieldsRead vs xs
  | _, _ => False

/-- The analyzer's first fail against the task's. -/
def FailReads : Fail → Option Invalid → Prop
  | .none, i => i = none
  | .ours p _, i => i = some (.ours p)
  | .silent, _ => True

/-- What the analyzer knows when it reads every argument. -/
structure Exact (st : State) (t : Task) : Prop where
  fields : ∀ v ∈ st.fields, v.text.isSome
  name : st.name.isSome
  output : st.output.isSome
  queue : st.queue.isSome
  connection : st.connection.isSome
  command : st.kind = .command → st.command.isSome ∨ st.fail = .silent
  silent : st.fail = .silent → ∃ i, t.invalid = some i ∧ ∀ p, i ≠ .ours p

/-- The simulation between the analyzer's state and the framework's task. -/
structure Sim (k : Prop) (st : State) (t : Task) : Prop where
  kind : st.kind = t.kind
  fields : FieldsRead st.fields t.fields
  len : t.fields.length = 5
  spaces : ∀ x ∈ t.fields, SpaceFree x
  name : ReadsArg st.name t.name
  output : ReadsArg st.output t.output
  queue : ReadsArg st.queue t.queue
  connection : ReadsArg st.connection t.connection
  command : ReadsArg st.command t.command
  fail : FailReads st.fail t.invalid
  exact : k → Exact st t

/-! ## Lists of fields -/

/-- Writing a field the analyzer reads as the task's keeps the fields read. -/
theorem fieldsRead_set {vs : List Val} {xs : List Str} (h : FieldsRead vs xs) (i : Nat) {v : Val} {x : Str}
    (hv : ReadsArg v.text x) : FieldsRead (vs.set i v) (xs.set i x) := by
  induction vs generalizing xs i with
  | nil => cases xs <;> simp_all [FieldsRead]
  | cons a vs ih =>
    cases xs with
    | nil => simp [FieldsRead] at h
    | cons y xs =>
      cases i with
      | zero => exact ⟨hv, h.2⟩
      | succ i => exact ⟨h.1, ih h.2 i⟩

/-- Forgetting a field keeps the fields read, whatever the task's value. -/
theorem fieldsRead_set_none {vs : List Val} {xs : List Str} (h : FieldsRead vs xs) (i c : Nat) :
    FieldsRead (vs.set i ⟨none, c⟩) xs := by
  induction vs generalizing xs i with
  | nil => cases xs <;> simp_all [FieldsRead]
  | cons a vs ih =>
    cases xs with
    | nil => simp [FieldsRead] at h
    | cons y xs =>
      cases i with
      | zero => exact ⟨trivial, h.2⟩
      | succ i => exact ⟨h.1, ih h.2 i⟩

/-- Fields the analyzer doesn't know read any task's fields of that count. -/
theorem fieldsRead_replicate (xs : List Str) (c : Nat) :
    FieldsRead (List.replicate xs.length ⟨none, c⟩) xs := by
  induction xs with
  | nil => trivial
  | cons x xs ih => exact ⟨trivial, ih⟩

/-- Fields the analyzer knows read the same texts. -/
theorem fieldsRead_some (xs : List Str) (c : Nat) :
    FieldsRead (xs.map fun x => ⟨some x, c⟩) xs := by
  induction xs with
  | nil => trivial
  | cons x xs ih => exact ⟨rfl, ih⟩

/-- When the analyzer knows every field, its texts are the task's fields. -/
theorem fieldsRead_mapM {vs : List Val} {xs texts : List Str} (h : FieldsRead vs xs)
    (hm : vs.mapM (·.text) = some texts) : texts = xs := by
  induction vs generalizing xs texts with
  | nil => cases xs <;> simp_all [FieldsRead]
  | cons a vs ih =>
    cases xs with
    | nil => simp [FieldsRead] at h
    | cons y xs =>
      obtain ⟨h1, h2⟩ := h
      cases ha : a.text with
      | none => simp [ha] at hm
      | some z =>
        cases hv : vs.mapM (·.text) with
        | none => simp [ha, hv] at hm
        | some ts =>
          simp [ha, hv] at hm
          subst hm
          rw [ha] at h1; cases h1
          rw [ih h2 hv]

/-- When every field is known, the analyzer's texts are the task's. -/
theorem fieldsRead_known {vs : List Val} {xs : List Str} (h : FieldsRead vs xs)
    (hk : ∀ v ∈ vs, v.text.isSome) : vs.mapM (·.text) = some xs := by
  induction vs generalizing xs with
  | nil => cases xs <;> simp_all [FieldsRead]
  | cons a vs ih =>
    cases xs with
    | nil => simp [FieldsRead] at h
    | cons y xs =>
      obtain ⟨h1, h2⟩ := h
      have ha := hk a (by simp)
      cases hat : a.text with
      | none => simp [hat] at ha
      | some z =>
        rw [hat] at h1; cases h1
        simp [hat, ih h2 (fun v hv => hk v (by simp [hv]))]

/-- Writing a field without spaces keeps every field free of spaces. -/
theorem spaces_set {xs : List Str} (h : ∀ x ∈ xs, SpaceFree x) (i : Nat) {y : Str} (hy : SpaceFree y) :
    ∀ x ∈ xs.set i y, SpaceFree x := fun x hx => by
  rcases List.mem_or_eq_of_mem_set hx with hx | rfl
  · exact h x hx
  · exact hy

/-- Writing a known field keeps every field known. -/
theorem known_set {vs : List Val} (h : ∀ v ∈ vs, v.text.isSome) (i : Nat) {w : Val} (hw : w.text.isSome) :
    ∀ v ∈ vs.set i w, v.text.isSome := fun v hv => by
  rcases List.mem_or_eq_of_mem_set hv with hv | rfl
  · exact h v hv
  · exact hw

/-! ## The task's fails -/

/-- `fail` leaves the fields alone. -/
theorem fail_fields (t : Task) (i : Invalid) : (t.fail i).fields = t.fields := by
  unfold Task.fail; split <;> rfl

/-- `fail` changes only the kept problem, which it sets when there is none. -/
theorem fail_eq (t : Task) (i : Invalid) :
    t.fail i = { t with invalid := if t.invalid.isSome then t.invalid else some i } := by
  unfold Task.fail; split <;> simp_all

/-- `failWith` leaves the kind alone. -/
theorem failWith_kind (st : State) (f : Fail) : (st.failWith f).kind = st.kind := by
  unfold State.failWith; split <;> rfl
/-- `failWith` leaves the fields alone. -/
theorem failWith_fields (st : State) (f : Fail) : (st.failWith f).fields = st.fields := by
  unfold State.failWith; split <;> rfl
/-- `failWith` leaves the name alone. -/
theorem failWith_name (st : State) (f : Fail) : (st.failWith f).name = st.name := by
  unfold State.failWith; split <;> rfl
/-- `failWith` leaves the output alone. -/
theorem failWith_output (st : State) (f : Fail) : (st.failWith f).output = st.output := by
  unfold State.failWith; split <;> rfl
/-- `failWith` leaves the queue alone. -/
theorem failWith_queue (st : State) (f : Fail) : (st.failWith f).queue = st.queue := by
  unfold State.failWith; split <;> rfl
/-- `failWith` leaves the connection alone. -/
theorem failWith_connection (st : State) (f : Fail) :
    (st.failWith f).connection = st.connection := by
  unfold State.failWith; split <;> rfl
/-- `failWith` leaves the command alone. -/
theorem failWith_command (st : State) (f : Fail) : (st.failWith f).command = st.command := by
  unfold State.failWith; split <;> rfl

attribute [simp] failWith_kind failWith_fields failWith_name failWith_output failWith_queue
  failWith_connection failWith_command

/-- `failWith` sets the fail only when there is none. -/
theorem failWith_fail (st : State) (f : Fail) :
    (st.failWith f).fail = (match st.fail with | .none => f | g => g) := by
  unfold State.failWith; split <;> simp_all

/-- Failing with a problem of this area keeps the analyzer's fail the task's. -/
theorem failReads_ours {st : State} {inv : Option Invalid} (h : FailReads st.fail inv) (p : Problem) (c : Nat) :
    FailReads (st.failWith (.ours p c)).fail (if inv.isSome then inv else some (.ours p)) := by
  rw [failWith_fail]
  cases hf : st.fail <;> simp_all [FailReads]

/-- A silent fail reads any task whose kept problem stays. -/
theorem failReads_silent {st : State} {inv inv' : Option Invalid} (h : FailReads st.fail inv)
    (h' : ∀ x, inv = some x → inv' = some x) :
    FailReads (st.failWith .silent).fail inv' := by
  rw [failWith_fail]
  cases hf : st.fail with
  | none => trivial
  | ours p c => rw [hf] at h; exact h' _ h
  | silent => trivial

/-- A fail other than `silent` leaves the fail `silent` only when it was. -/
theorem failWith_silent_iff (st : State) (f : Fail) (hf : f ≠ .silent) :
    (st.failWith f).fail = .silent ↔ st.fail = .silent := by
  rw [failWith_fail]; cases st.fail <;> simp_all

/-! ## One step of the analyzer's table against the task -/

/-- Writing a field the analyzer reads keeps the simulation. -/
theorem sim_write {k : Prop} {st : State} {t : Task} (h : Sim k st t) {i : Nat} {v : Option Str}
    {x : Str} (hr : ReadsArg v x) (hs : SpaceFree x) (hk : k → v.isSome) (c : Nat) :
    Sim k (st.write i ⟨v, c⟩) (t.set i x) := by
  obtain ⟨h1, h2, h3, h4, h5, h6, h7, h8, h9, h10, h11⟩ := h
  refine ⟨h1, fieldsRead_set h2 i hr, by simp [Task.set, h3], spaces_set h4 i hs, h5, h6, h7, h8, h9, h10,
    fun hk' => ?_⟩
  obtain ⟨e1, e2, e3, e4, e5, e6, e7⟩ := h11 hk'
  exact ⟨known_set e1 i (hk hk'), e2, e3, e4, e5, e6, e7⟩

/-- A step the analyzer can't read: it may have failed, and it forgets
the fields it may have written. The task's other parts stay, and the
problem it kept stays. -/
theorem sim_silent {k : Prop} {st st' : State} {t t' : Task} (h : Sim k st t) (hk : ¬k)
    (hst : st'.kind = st.kind ∧ st'.name = st.name ∧ st'.output = st.output ∧ st'.queue = st.queue ∧
      st'.connection = st.connection ∧ st'.command = st.command ∧ st'.fail = (st.failWith .silent).fail)
    (hf : FieldsRead st'.fields t'.fields) (hlen : t'.fields.length = 5) (hsp : ∀ x ∈ t'.fields, SpaceFree x)
    (hinv : ∀ x, t.invalid = some x → t'.invalid = some x)
    (hrest : t'.kind = t.kind ∧ t'.name = t.name ∧ t'.output = t.output ∧ t'.queue = t.queue ∧
      t'.connection = t.connection ∧ t'.command = t.command) :
    Sim k st' t' := by
  obtain ⟨h1, -, -, -, h5, h6, h7, h8, h9, h10, -⟩ := h
  obtain ⟨r1, r2, r3, r4, r5, r6⟩ := hrest
  obtain ⟨s1, s2, s3, s4, s5, s6, s7⟩ := hst
  refine ⟨by simp [s1, h1, r1], hf, hlen, hsp, by simpa [s2, r2], by simpa [s3, r3], by simpa [s4, r4],
    by simpa [s5, r5], by simpa [s6, r6], ?_, fun hk' => absurd hk' hk⟩
  rw [s7]
  exact failReads_silent h10 hinv

/-- A fail of this area's: the analyzer keeps it as the task does, unless
a method failed before. -/
theorem sim_failOurs {k : Prop} {st : State} {t : Task} (h : Sim k st t) (p : Problem) (c : Nat) :
    Sim k (st.failWith (.ours p c)) (t.fail (.ours p)) := by
  obtain ⟨h1, h2, h3, h4, h5, h6, h7, h8, h9, h10, h11⟩ := h
  rw [fail_eq]
  refine ⟨by simpa using h1, by simpa using h2, h3, h4, by simpa using h5, by simpa using h6,
    by simpa using h7, by simpa using h8, by simpa using h9, failReads_ours h10 p c, fun hk => ?_⟩
  obtain ⟨e1, e2, e3, e4, e5, e6, e7⟩ := h11 hk
  refine ⟨by simpa using e1, by simpa using e2, by simpa using e3, by simpa using e4, by simpa using e5,
    fun hc => ?_, fun hs => ?_⟩
  · rw [failWith_silent_iff _ _ (by simp)]; simpa using e6 (by simpa using hc)
  · rw [failWith_silent_iff _ _ (by simp)] at hs
    obtain ⟨i, hi, hn⟩ := e7 hs
    exact ⟨i, by simp [hi], hn⟩

/-- A fail in the framework's other words, which the analyzer reads. -/
theorem sim_failOther {k : Prop} {st : State} {t : Task} (h : Sim k st t) (i : Invalid)
    (hi : ∀ p, i ≠ .ours p) :
    Sim k (st.failWith .silent) (t.fail i) := by
  obtain ⟨h1, h2, h3, h4, h5, h6, h7, h8, h9, h10, h11⟩ := h
  rw [fail_eq]
  refine ⟨by simpa using h1, by simpa using h2, h3, h4, by simpa using h5, by simpa using h6,
    by simpa using h7, by simpa using h8, by simpa using h9,
    failReads_silent h10 (fun x hx => by simp [hx]), fun hk => ?_⟩
  obtain ⟨e1, e2, e3, e4, e5, e6, e7⟩ := h11 hk
  refine ⟨by simpa using e1, by simpa using e2, by simpa using e3, by simpa using e4, by simpa using e5,
    fun hc => ?_, fun hs => ?_⟩
  · rw [failWith_fail]
    rcases e6 (by simpa using hc) with h | h
    · exact .inl (by simpa using h)
    · simp [h]
  · cases hf : st.fail with
    | none =>
      rw [hf] at h10; simp only [FailReads] at h10
      exact ⟨i, by simp [h10], hi⟩
    | ours p c => rw [failWith_fail, hf] at hs; cases hs
    | silent =>
      obtain ⟨j, hj, hn⟩ := e7 hf
      exact ⟨j, by simp [hj], hn⟩

/-- `At` writes a time's minute and hour, or fails with the time's problem. -/
theorem atTime_cases (t : Task) (s : Str) :
    (∃ m, parseTime s = some m ∧ t.atTime s = (t.set 0 (itoa ↑(m % 60))).set 1 (itoa ↑(m / 60))) ∨
      (parseTime s = none ∧ t.atTime s = t.fail (.ours (.time s))) := by
  unfold Task.atTime
  cases parseTime s with
  | none => exact .inr ⟨rfl, rfl⟩
  | some m => exact .inl ⟨m, rfl, rfl⟩

/-- `At`'s step, with the time known or not, keeps the simulation. -/
theorem sim_time_true {k : Prop} {st : State} {t : Task} (h : Sim k st t) {so : Option Str} {s : Str}
    (hr : ReadsArg so s) (hk : k → so.isSome) (c : Nat) :
    Sim k (st.step c (.time so true)) (t.atTime s) := by
  cases so with
  | none =>
    have hk' : ¬k := fun h => by simpa using hk h
    have h2 := h.fields
    simp only [State.step, ite_true]
    rcases atTime_cases t s with ⟨m, -, ht⟩ | ⟨-, ht⟩ <;> rw [ht]
    · refine sim_silent h hk' (by simp [State.write]) ?_ ?_ ?_ (fun _ h => h) ⟨rfl, rfl, rfl, rfl, rfl, rfl⟩
      · exact fieldsRead_set (fieldsRead_set (by simpa using h2) 0 (v := ⟨none, c⟩) trivial) 1
          (v := ⟨none, c⟩) trivial
      · simp [Task.set, h.len]
      · exact spaces_set (spaces_set h.spaces 0 (itoa_spaceFree _)) 1 (itoa_spaceFree _)
    · rw [fail_eq]
      refine sim_silent h hk' (by simp [State.write]) ?_ h.len h.spaces (fun x hx => by simp [hx])
        ⟨rfl, rfl, rfl, rfl, rfl, rfl⟩
      exact fieldsRead_set_none (fieldsRead_set_none (by simpa using h2) 0 c) 1 c
  | some s' =>
    cases hr
    simp only [State.step]
    rcases atTime_cases t s with ⟨m, hm, ht⟩ | ⟨hm, ht⟩ <;> rw [ht] <;> simp only [hm, ite_true]
    · exact sim_write (sim_write h (readsArg_some _) (itoa_spaceFree _) (fun _ => rfl) c)
        (readsArg_some _) (itoa_spaceFree _) (fun _ => rfl) c
    · exact sim_failOurs h _ c

/-- `window` checks the start's time, then the end's. -/
def chk (t : Task) (s : Str) : Task :=
  match parseTime s with
  | none => t.fail (.ours (.time s))
  | some _ => t

/-- A second `fail` keeps the first problem. -/
theorem fail_fail (t : Task) (i j : Invalid) : (t.fail i).fail j = t.fail i := by
  unfold Task.fail; split <;> simp_all

/-- `window` is the two checks in order: once the start fails, the end's
check keeps the start's problem. -/
theorem window_eq (t : Task) (a b : Str) : t.window a b = chk (chk t a) b := by
  unfold Task.window chk
  cases parseTime a <;> cases parseTime b <;> simp [fail_fail]

/-- `Between`'s check of one time, known or not, keeps the simulation. -/
theorem sim_time_false {k : Prop} {st : State} {t : Task} (h : Sim k st t) {so : Option Str} {s : Str}
    (hr : ReadsArg so s) (hk : k → so.isSome) (c : Nat) :
    Sim k (st.step c (.time so false)) (chk t s) := by
  cases so with
  | none =>
    have hk' : ¬k := fun h => by simpa using hk h
    simp only [State.step, Bool.false_eq_true, ite_false]
    unfold chk
    split
    · rw [fail_eq]
      exact sim_silent h hk' (by simp) (by simpa using h.fields) h.len h.spaces (fun x hx => by simp [hx])
        ⟨rfl, rfl, rfl, rfl, rfl, rfl⟩
    · exact sim_silent h hk' (by simp) (by simpa using h.fields) h.len h.spaces (fun x hx => hx)
        ⟨rfl, rfl, rfl, rfl, rfl, rfl⟩
  | some s' =>
    cases hr
    simp only [State.step, Bool.false_eq_true, ite_false]
    unfold chk
    cases parseTime s with
    | none => exact sim_failOurs h _ c
    | some m => exact h

/-- `Cron`'s step, with the expression known or not, keeps the simulation. -/
theorem sim_cron {k : Prop} {st : State} {t : Task} (h : Sim k st t) {eo : Option Str} {e : Str}
    (hr : ReadsArg eo e) (hk : k → eo.isSome) (c : Nat) :
    Sim k (st.step c (.cron eo)) (t.apply (.cron e)) := by
  cases eo with
  | none =>
    have hk' : ¬k := fun h => by simpa using hk h
    simp only [State.step, Task.apply]
    split
    · rename_i a b c' d f hfe
      have hsp := fieldsOf_spaceFree e
      rw [hfe] at hsp
      exact sim_silent h hk' (by simp) (fieldsRead_replicate [a, b, c', d, f] c) rfl
        (fun x hx => (hsp x hx).2) (fun _ h => h) ⟨rfl, rfl, rfl, rfl, rfl, rfl⟩
    · rw [fail_eq]
      have := fieldsRead_replicate t.fields c
      rw [h.len] at this
      exact sim_silent h hk' (by simp) this h.len h.spaces (fun x hx => by simp [hx])
        ⟨rfl, rfl, rfl, rfl, rfl, rfl⟩
  | some e' =>
    cases hr
    simp only [State.step, Task.apply]
    split
    · rename_i a b c' d f hfe
      have hsp := fieldsOf_spaceFree e
      rw [hfe] at hsp
      simp only [hfe]
      obtain ⟨h1, -, -, -, h5, h6, h7, h8, h9, h10, h11⟩ := h
      refine ⟨h1, fieldsRead_some _ c, rfl, fun x hx => (hsp x hx).2, h5, h6, h7, h8, h9, h10, fun hk => ?_⟩
      obtain ⟨-, e2, e3, e4, e5, e6, e7⟩ := h11 hk
      exact ⟨fun v hv => by simp at hv; rcases hv with rfl | rfl | rfl | rfl | rfl <;> rfl,
        e2, e3, e4, e5, e6, e7⟩
    · rename_i hne
      split
      · rename_i a b c' d f hfe; exact absurd hfe (hne a b c' d f)
      · exact sim_failOurs h _ c

/-- `WithoutOverlappingFor`'s step, known or not, keeps the simulation. -/
theorem sim_overlap {k : Prop} {st : State} {t : Task} (h : Sim k st t) {dO : Option Int} {d : Int}
    (hr : ReadsArg dO d) (hk : k → dO.isSome) (c : Nat) :
    Sim k (st.step c (.overlap dO)) (t.withoutOverlappingFor d) := by
  cases dO with
  | none =>
    have hk' : ¬k := fun h => by simpa using hk h
    simp only [State.step]
    unfold Task.withoutOverlappingFor
    split
    · rw [fail_eq]
      exact sim_silent h hk' (by simp) (by simpa using h.fields) h.len h.spaces (fun x hx => by simp [hx])
        ⟨rfl, rfl, rfl, rfl, rfl, rfl⟩
    · exact sim_silent h hk' (by simp) (by simpa using h.fields) h.len h.spaces (fun x hx => hx)
        ⟨rfl, rfl, rfl, rfl, rfl, rfl⟩
  | some d' =>
    cases hr
    simp only [State.step]
    unfold Task.withoutOverlappingFor
    split
    · exact sim_failOther h _ (fun p => by simp)
    · exact h

/-- `Name`'s step keeps the simulation. -/
theorem sim_name {k : Prop} {st : State} {t : Task} (h : Sim k st t) {so : Option Str} {s : Str}
    (hr : ReadsArg so s) (hk : k → so.isSome) (c : Nat) :
    Sim k (st.step c (.name so)) { t with name := s } := by
  obtain ⟨h1, h2, h3, h4, -, h6, h7, h8, h9, h10, h11⟩ := h
  refine ⟨h1, h2, h3, h4, hr, h6, h7, h8, h9, h10, fun hk' => ?_⟩
  obtain ⟨e1, -, e3, e4, e5, e6, e7⟩ := h11 hk'
  exact ⟨e1, hk hk', e3, e4, e5, e6, e7⟩

/-- `SendOutputTo`'s and `AppendOutputTo`'s step keeps the simulation. -/
theorem sim_output {k : Prop} {st : State} {t : Task} (h : Sim k st t) {so : Option Str} {s : Str}
    (hr : ReadsArg so s) (hk : k → so.isSome) (c : Nat) :
    Sim k (st.step c (.output so)) { t with output := s } := by
  obtain ⟨h1, h2, h3, h4, h5, -, h7, h8, h9, h10, h11⟩ := h
  refine ⟨h1, h2, h3, h4, h5, hr, h7, h8, h9, h10, fun hk' => ?_⟩
  obtain ⟨e1, e2, -, e4, e5, e6, e7⟩ := h11 hk'
  exact ⟨e1, e2, hk hk', e4, e5, e6, e7⟩

/-- `OnQueue`'s step keeps the simulation. -/
theorem sim_queue {k : Prop} {st : State} {t : Task} (h : Sim k st t) {so : Option Str} {s : Str}
    (hr : ReadsArg so s) (hk : k → so.isSome) (c : Nat) :
    Sim k (st.step c (.queue so)) { t with queue := s } := by
  obtain ⟨h1, h2, h3, h4, h5, h6, -, h8, h9, h10, h11⟩ := h
  refine ⟨h1, h2, h3, h4, h5, h6, hr, h8, h9, h10, fun hk' => ?_⟩
  obtain ⟨e1, e2, e3, -, e5, e6, e7⟩ := h11 hk'
  exact ⟨e1, e2, e3, hk hk', e5, e6, e7⟩

/-- `OnConnection`'s step keeps the simulation. -/
theorem sim_connection {k : Prop} {st : State} {t : Task} (h : Sim k st t) {so : Option Str} {s : Str}
    (hr : ReadsArg so s) (hk : k → so.isSome) (c : Nat) :
    Sim k (st.step c (.connection so)) { t with connection := s } := by
  obtain ⟨h1, h2, h3, h4, h5, h6, h7, -, h9, h10, h11⟩ := h
  refine ⟨h1, h2, h3, h4, h5, h6, h7, hr, h9, h10, fun hk' => ?_⟩
  obtain ⟨e1, e2, e3, e4, -, e6, e7⟩ := h11 hk'
  exact ⟨e1, e2, e3, e4, hk hk', e6, e7⟩

/-- A `set` step keeps the simulation. -/
theorem sim_set {k : Prop} {st : State} {t : Task} (h : Sim k st t) {i : Nat} {v : Option Str}
    {x : Str} (hr : ReadsArg v x) (hs : SpaceFree x) (hk : k → v.isSome) (c : Nat) :
    Sim k (st.step c (.set i v)) (t.set i x) := sim_write h hr hs hk c

/-! ## A method against the framework's -/

/-- Every argument of the analyzer's method is known. -/
def methodKnown : Method Option → Prop
  | .name a | .onQueue a | .onConnection a | .sendOutputTo a | .appendOutputTo a => a.isSome
  | .withoutOverlappingFor a => a.isSome
  | .between a b | .unlessBetween a b => a.isSome ∧ b.isSome
  | .cron a | .atTime a | .dailyAt a | .lastDayOfMonth a => a.isSome
  | .hourlyAt a => a.isSome
  | .twiceDaily a b => a.isSome ∧ b.isSome
  | .twiceDailyAt a b m => a.isSome ∧ b.isSome ∧ m.isSome
  | .weeklyOn d s | .monthlyOn d s | .quarterlyOn d s => d.isSome ∧ s.isSome
  | .days a | .daysOfMonth a => a.isSome
  | .twiceMonthly a b s => a.isSome ∧ b.isSome ∧ s.isSome
  | .yearlyOn m d s => m.isSome ∧ d.isSome ∧ s.isSome
  | .plain _ => True

/-- `strconv.Itoa` of an argument the analyzer reads is read. -/
theorem readsArg_itoaO {a : Option Int} {b : Int} (h : ReadsArg a b) : ReadsArg (itoaO a) (itoa b) := by
  cases a <;> simp_all [ReadsArg, itoaO]

/-- `list` of an argument the analyzer reads is read. -/
theorem readsArg_listO {a : Option (List Int)} {b : List Int} (h : ReadsArg a b) :
    ReadsArg (listO a) (list b) := by
  cases a <;> simp_all [ReadsArg, listO]

/-- Two arguments the analyzer reads make a pair it reads. -/
theorem readsArg_pair {a b : Option Int} {a' b' : Int} (ha : ReadsArg a a') (hb : ReadsArg b b') :
    ReadsArg (pair a b) [a', b'] := by
  cases a <;> cases b <;> simp_all [ReadsArg, pair]

/-- One argument the analyzer reads makes a list it reads. -/
theorem readsArg_single {a : Option Int} {a' : Int} (ha : ReadsArg a a') :
    ReadsArg (a.map ([·])) [a'] := by
  cases a <;> simp_all [ReadsArg]

/-- A text whose runes all aren't spaces is free of spaces, so `decide` can check a constant. -/
theorem sf (s : Str) (h : s.all (fun c => !isSpace c) = true) : SpaceFree s := by
  intro c hc; simpa using List.all_eq_true.1 h c hc

/-- `Daily` writes `0` in the minute and the hour. -/
theorem daily_eq (t : Task) : t.daily = (t.set 0 ['0']).set 1 ['0'] := rfl

/-- The methods without arguments, as the analyzer's table writes them. -/
theorem plain_eq (t : Task) (p : Plain) :
    t.plain p = (plainWrites p).foldl (fun t x => t.set x.1 x.2) t := by
  cases p <;> rfl

/-- A run of constant writes keeps the simulation. -/
theorem sim_writes {k : Prop} {st : State} {t : Task} (h : Sim k st t) (ws : List (Nat × Str))
    (hw : ∀ x ∈ ws, SpaceFree x.2) (c : Nat) :
    Sim k ((ws.map fun (i, v) => Op.set i (some v)).foldl (State.step c) st)
      (ws.foldl (fun t x => t.set x.1 x.2) t) := by
  induction ws generalizing st t with
  | nil => exact h
  | cons x ws ih =>
    obtain ⟨i, v⟩ := x
    simp only [List.map_cons, List.foldl_cons]
    exact ih (sim_set h (readsArg_some v) (hw (i, v) List.mem_cons_self) (fun _ => rfl) c)
      (fun y hy => hw y (List.mem_cons_of_mem _ hy))

/-- One method: the analyzer's steps from its table simulate what the
framework's method does, for every value of the arguments the analyzer
doesn't know. -/
theorem sim_method {k : Prop} {st : State} {t : Task} (h : Sim k st t) {m : Method Option} {m' : Method Id}
    (hr : methodReads m m') (hk : k → methodKnown m) (c : Nat) :
    Sim k ((ops m).foldl (State.step c) st) (t.apply m') := by
  cases m <;> cases m' <;> (try exact False.elim hr) <;>
    simp only [methodReads, methodKnown] at hr hk <;> simp only [ops, List.foldl, Task.apply]
  case name.name => exact sim_name h hr hk c
  case onQueue.onQueue => exact sim_queue h hr hk c
  case onConnection.onConnection => exact sim_connection h hr hk c
  case sendOutputTo.sendOutputTo => exact sim_output h hr hk c
  case appendOutputTo.appendOutputTo => exact sim_output h hr hk c
  case withoutOverlappingFor.withoutOverlappingFor => exact sim_overlap h hr hk c
  case between.between =>
    rw [window_eq]
    exact sim_time_false (sim_time_false h hr.1 (fun k => (hk k).1) c) hr.2 (fun k => (hk k).2) c
  case unlessBetween.unlessBetween =>
    rw [window_eq]
    exact sim_time_false (sim_time_false h hr.1 (fun k => (hk k).1) c) hr.2 (fun k => (hk k).2) c
  case cron.cron => exact sim_cron h hr hk c
  case atTime.atTime => exact sim_time_true h hr hk c
  case dailyAt.dailyAt => exact sim_time_true h hr hk c
  case hourlyAt.hourlyAt =>
    exact sim_set (sim_set h (readsArg_itoaO hr) (itoa_spaceFree _) (fun k => by simpa [itoaO] using hk k) c)
      (readsArg_some _) (sf _ rfl) (fun _ => rfl) c
  case twiceDaily.twiceDaily =>
    exact sim_set (sim_set h (readsArg_some _) (sf _ rfl) (fun _ => rfl) c)
      (readsArg_listO (readsArg_pair hr.1 hr.2)) (list_spaceFree _)
      (fun k => by obtain ⟨h1, h2⟩ := hk k; simp [listO, pair, Option.isSome_iff_exists] at h1 h2 ⊢;
                   obtain ⟨_, rfl⟩ := h1; obtain ⟨_, rfl⟩ := h2; simp) c
  case twiceDailyAt.twiceDailyAt =>
    exact sim_set (sim_set h (readsArg_itoaO hr.2.2) (itoa_spaceFree _)
      (fun k => by simpa [itoaO] using (hk k).2.2) c)
      (readsArg_listO (readsArg_pair hr.1 hr.2.1)) (list_spaceFree _)
      (fun k => by obtain ⟨h1, h2, -⟩ := hk k; simp [listO, pair, Option.isSome_iff_exists] at h1 h2 ⊢;
                   obtain ⟨_, rfl⟩ := h1; obtain ⟨_, rfl⟩ := h2; simp) c
  case weeklyOn.weeklyOn =>
    exact sim_time_true (sim_set h (readsArg_listO (readsArg_single hr.1)) (list_spaceFree _)
      (fun k => by simpa [listO] using (hk k).1) c) hr.2 (fun k => (hk k).2) c
  case days.days =>
    exact sim_set h (readsArg_listO hr) (list_spaceFree _) (fun k => by simpa [listO] using hk k) c
  case monthlyOn.monthlyOn =>
    exact sim_time_true (sim_set h (readsArg_itoaO hr.1) (itoa_spaceFree _)
      (fun k => by simpa [itoaO] using (hk k).1) c) hr.2 (fun k => (hk k).2) c
  case daysOfMonth.daysOfMonth =>
    rw [Task.daysOfMonth, daily_eq]
    exact sim_set (sim_set (sim_set h (readsArg_some _) (sf _ rfl) (fun _ => rfl) c)
      (readsArg_some _) (sf _ rfl) (fun _ => rfl) c) (readsArg_listO hr) (list_spaceFree _)
      (fun k => by simpa [listO] using hk k) c
  case twiceMonthly.twiceMonthly =>
    rw [Task.daysOfMonth, daily_eq]
    exact sim_time_true (sim_set (sim_set (sim_set h (readsArg_some _) (sf _ rfl) (fun _ => rfl) c)
      (readsArg_some _) (sf _ rfl) (fun _ => rfl) c) (readsArg_listO (readsArg_pair hr.1 hr.2.1))
      (list_spaceFree _)
      (fun k => by obtain ⟨h1, h2, -⟩ := hk k; simp [listO, pair, Option.isSome_iff_exists] at h1 h2 ⊢;
                   obtain ⟨_, rfl⟩ := h1; obtain ⟨_, rfl⟩ := h2; simp) c) hr.2.2 (fun k => (hk k).2.2) c
  case lastDayOfMonth.lastDayOfMonth =>
    exact sim_time_true (sim_set h (readsArg_some _) (sf _ rfl) (fun _ => rfl) c) hr hk c
  case quarterlyOn.quarterlyOn =>
    rw [Task.quarterlyOn, Task.monthlyOn]
    exact sim_set (sim_time_true (sim_set h (readsArg_itoaO hr.1) (itoa_spaceFree _)
      (fun k => by simpa [itoaO] using (hk k).1) c) hr.2 (fun k => (hk k).2) c)
      (readsArg_some _) (sf _ rfl) (fun _ => rfl) c
  case yearlyOn.yearlyOn =>
    rw [Task.yearlyOn, Task.monthlyOn]
    exact sim_set (sim_time_true (sim_set h (readsArg_itoaO hr.2.1) (itoa_spaceFree _)
      (fun k => by simpa [itoaO] using (hk k).2.1) c) hr.2.2 (fun k => (hk k).2.2) c)
      (readsArg_itoaO hr.1) (itoa_spaceFree _) (fun k => by simpa [itoaO] using (hk k).1) c
  case plain.plain =>
    subst hr
    rw [plain_eq]
    exact sim_writes h _ (fun x hx => (plainWrites_ok _ x hx).2.2.2) c

/-- Every argument of the analyzer's methods is known. -/
def methodsKnown (ms : List (Method Option)) : Prop := ∀ m ∈ ms, methodKnown m

/-- The analyzer's replay of the methods simulates the framework's, from any start it simulates. -/
theorem sim_methods {k : Prop} (ms : List (Method Option)) (ms' : List (Method Id)) (n : Nat)
    {st : State} {t : Task} (h : Sim k st t) (hr : methodsRead ms ms') (hk : k → methodsKnown ms) :
    Sim k ((ms.zip (List.range' n ms.length)).foldl
      (fun st (m, i) => (ops m).foldl (State.step i) st) st) (ms'.foldl Task.apply t) := by
  induction ms generalizing ms' n st t with
  | nil => cases ms' with
    | nil => exact h
    | cons _ _ => exact False.elim hr
  | cons m ms ih =>
    cases ms' with
    | nil => exact False.elim hr
    | cons m' ms' =>
      obtain ⟨hr1, hr2⟩ := hr
      simp only [List.length_cons, List.range'_succ, List.zip_cons_cons, List.foldl_cons]
      exact ih ms' (n + 1) (sim_method h hr1 (fun k => hk k m List.mem_cons_self) n) hr2
        (fun k x hx => hk k x (List.mem_cons_of_mem _ hx))

/-! ## The constructor against the framework's -/

/-- Every argument of the analyzer's constructor is known. -/
def ctorKnown : Ctor Option → Prop
  | .call a | .shell a | .job a => a.isSome
  | .command a as => a.isSome ∧ as.isSome
  | .exec a as => a.isSome ∧ as.isSome

/-- The arguments a command's or a program's name quotes are ASCII, which
is all the analyzer names a task from. -/
def quotesAscii : Ctor Option → Prop
  | .command _ (some as) => ∀ a ∈ as, isAscii a = true
  | .exec (some p) (some as) => ∀ a ∈ p :: as, isAscii a = true
  | _ => True

/-- On an ASCII argument, `quoted`'s test reads `cls` only where it agrees with `asciiCls`. -/
theorem all_cls_eq {cls : Char → Bool} (hc : AsciiAgrees cls) (q : Char → Bool) (a : Str)
    (ha : isAscii a = true) :
    a.all (fun r => cls r || q r) = a.all (fun r => asciiCls r || q r) := by
  induction a with
  | nil => rfl
  | cons x xs ih =>
    simp only [isAscii, List.all_cons, Bool.and_eq_true, decide_eq_true_eq] at ha
    simp only [List.all_cons, hc x ha.1, ih ha.2]

/-- `quoted` of an ASCII argument doesn't depend on `cls` past ASCII. -/
theorem quoted_ascii {cls : Char → Bool} (hc : AsciiAgrees cls) (a : Str) (ha : isAscii a = true) :
    quoted cls a = quoted asciiCls a := by
  unfold quoted
  rw [all_cls_eq hc _ a ha]

/-- `quoted` of ASCII arguments is the analyzer's. -/
theorem map_quoted_ascii {cls : Char → Bool} (hc : AsciiAgrees cls) (as : List Str)
    (ha : ∀ a ∈ as, isAscii a = true) : as.map (quoted cls) = as.map (quoted asciiCls) :=
  List.map_congr_left (fun a h => quoted_ascii hc a (ha a h))

/-- The analyzer's quoted arguments read the framework's, or are unknown. -/
theorem quotedAll_reads {cls : Char → Bool} (hc : AsciiAgrees cls) {ao : Option (List Str)} {as : List Str}
    (hr : ReadsArg ao as) : ReadsArg (quotedAll ao) (join [' '] (as.map (quoted cls))) := by
  cases ao with
  | none => trivial
  | some as' =>
    cases hr
    simp only [quotedAll]
    split
    · rename_i h
      simp only [ReadsArg]
      rw [map_quoted_ascii hc _ (fun a ha => List.all_eq_true.1 h a ha)]
    · trivial

/-- A new task's five `*` are free of spaces. -/
theorem stars_spaceFree : ∀ x ∈ [['*'], ['*'], ['*'], ['*'], ['*']], SpaceFree x := by
  simp only [SpaceFree]; decide

/-- A task the analyzer starts with a name it reads simulates the framework's new task. -/
theorem sim_fresh {k : Prop} (kind : Kind) (n : Option Str) (name : Str) (hn : ReadsArg n name)
    (hk : k → n.isSome) (hkind : kind ≠ .command) :
    Sim k (fresh kind n) (newTask kind name) := by
  refine ⟨rfl, ⟨rfl, rfl, rfl, rfl, rfl, trivial⟩, rfl, stars_spaceFree, hn, rfl, rfl, rfl, trivial, rfl,
    fun hk' => ⟨?_, hk hk', rfl, rfl, rfl, fun h => absurd h hkind, fun h => by cases h⟩⟩
  simp [fresh]

/-- What the framework's `Command` makes (`schedule/schedule.go:144-159`). -/
theorem command_task (cls : Char → Bool) (line : Str) (args : List Str) :
    let T := (Ctor.command line args).task cls
    T.kind = .command ∧ T.fields = [['*'], ['*'], ['*'], ['*'], ['*']] ∧ T.output = [] ∧ T.queue = [] ∧
      T.connection = [] ∧
      T.name = (if args.isEmpty then trimSpace line
        else trimSpace (trimSpace line ++ [' '] ++ join [' '] (args.map (quoted cls)))) ∧
      (match split (trimSpace line) with
        | some (w :: _) => T.command = w ∧ T.invalid = none
        | _ => ∃ i, T.invalid = some i ∧ ∀ p, i ≠ .ours p) := by
  simp only [Ctor.task]
  cases hs : split (trimSpace line) with
  | none => cases args <;> simp [fail_eq, newTask]
  | some ws =>
    cases ws with
    | nil => cases args <;> simp [fail_eq, newTask]
    | cons w ws => cases args <;> simp [newTask]

/-- The analyzer's start simulates what each constructor makes, for every value it doesn't read. -/
theorem sim_start {k : Prop} {cls : Char → Bool} (hc : AsciiAgrees cls) {c : Ctor Option} {c' : Ctor Id}
    (hr : ctorReads c c') (hk : k → ctorKnown c ∧ quotesAscii c) :
    Sim k (start c) (c'.task cls) := by
  cases c <;> cases c' <;> (try exact False.elim hr) <;> simp only [ctorReads] at hr
  case call.call =>
    exact sim_fresh .func _ _ hr (fun k => (hk k).1) (by decide)
  case shell.shell =>
    simp only [start, Ctor.task]
    have := sim_fresh (k := k) .shell _ _ hr (fun k => (hk k).1) (by decide)
    obtain ⟨h1, h2, h3, h4, h5, h6, h7, h8, -, h10, h11⟩ := this
    refine ⟨h1, h2, h3, h4, h5, h6, h7, h8, trivial, h10, fun k => ?_⟩
    obtain ⟨e1, e2, e3, e4, e5, e6, -⟩ := h11 k
    exact ⟨e1, e2, e3, e4, e5, e6, fun h => nomatch h⟩
  case job.job =>
    exact sim_fresh .job _ _ hr (fun k => (hk k).1) (by decide)
  case exec.exec p as p' as' =>
    simp only [start, Ctor.task]
    have hn : ReadsArg (match p, as with
        | some p, some as => quotedAll (some (p :: as))
        | _, _ => none) (join [' '] ((p' :: as').map (quoted cls))) := by
      cases p <;> cases as <;> try trivial
      exact quotedAll_reads hc (by cases hr.1; cases hr.2; rfl)
    have := sim_fresh (k := k) .program _ _ hn (fun k => ?_) (by decide)
    · obtain ⟨h1, h2, h3, h4, h5, h6, h7, h8, -, h10, h11⟩ := this
      refine ⟨h1, h2, h3, h4, h5, h6, h7, h8, trivial, h10, fun k => ?_⟩
      obtain ⟨e1, e2, e3, e4, e5, e6, -⟩ := h11 k
      exact ⟨e1, e2, e3, e4, e5, e6, fun h => nomatch h⟩
    · obtain ⟨⟨hp, has⟩, hq⟩ := hk k
      cases p <;> cases as <;> simp_all [quotesAscii, quotedAll]
  case command.command lo ao line args =>
    obtain ⟨g1, g2, g3, g4, g5, g6, g7⟩ := command_task cls line args
    cases lo with
    | none =>
      have hk' : ¬k := fun h => by simpa [ctorKnown] using (hk h).1
      exact ⟨by simp [start, fresh, g1], by rw [g2]; exact ⟨rfl, rfl, rfl, rfl, rfl, trivial⟩,
        by rw [g2]; rfl, by rw [g2]; exact stars_spaceFree, trivial, by simp [start, fresh, g3, ReadsArg],
        by simp [start, fresh, g4, ReadsArg], by simp [start, fresh, g5, ReadsArg], trivial, trivial,
        fun h => absurd h hk'⟩
    | some l =>
      cases hr.1
      have hname : ReadsArg (match ao with
          | some [] => some (trimSpace line)
          | args => (quotedAll args).map fun q => trimSpace (trimSpace line ++ [' '] ++ q))
          ((Ctor.command line args).task cls).name := by
        rw [g6]
        cases ao with
        | none => trivial
        | some as =>
          have hr2 := hr.2
          simp only [ReadsArg] at hr2
          subst hr2
          cases as with
          | nil => rfl
          | cons a as =>
            have := quotedAll_reads hc (ao := some (a :: as)) rfl (cls := cls)
            simp only [List.isEmpty_cons, Bool.false_eq_true, ite_false]
            revert this
            cases quotedAll (some (a :: as)) with
            | none => intro; trivial
            | some q => intro h; simp only [ReadsArg] at h ⊢; rw [h]; rfl
      have hnk : k → (match ao with
          | some [] => some (trimSpace line)
          | args => (quotedAll args).map fun q => trimSpace (trimSpace line ++ [' '] ++ q)).isSome := by
        intro k
        obtain ⟨⟨-, has⟩, hq⟩ := hk k
        cases ao with
        | none => simp at has
        | some as =>
          cases as with
          | nil => rfl
          | cons a as =>
            simp only [quotesAscii] at hq
            simp [quotedAll, hq]
            exact fun x hx => hq x (List.mem_cons_of_mem _ hx)
      simp only [start]
      revert g7
      cases split (trimSpace line) with
      | none =>
        intro g7
        obtain ⟨i, hi, hn⟩ := g7
        exact ⟨by simp [fresh, g1], by rw [g2]; exact ⟨rfl, rfl, rfl, rfl, rfl, trivial⟩,
          by rw [g2]; rfl, by rw [g2]; exact stars_spaceFree, hname, by simp [fresh, g3, ReadsArg],
          by simp [fresh, g4, ReadsArg], by simp [fresh, g5, ReadsArg], trivial, trivial,
          fun k => ⟨by simp [fresh], hnk k, rfl, rfl, rfl, fun _ => .inr rfl, fun _ => ⟨i, hi, hn⟩⟩⟩
      | some ws =>
        cases ws with
        | nil =>
          intro g7
          obtain ⟨i, hi, hn⟩ := g7
          exact ⟨by simp [fresh, g1], by rw [g2]; exact ⟨rfl, rfl, rfl, rfl, rfl, trivial⟩,
            by rw [g2]; rfl, by rw [g2]; exact stars_spaceFree, hname, by simp [fresh, g3, ReadsArg],
            by simp [fresh, g4, ReadsArg], by simp [fresh, g5, ReadsArg], trivial, trivial,
            fun k => ⟨by simp [fresh], hnk k, rfl, rfl, rfl, fun _ => .inr rfl, fun _ => ⟨i, hi, hn⟩⟩⟩
        | cons w ws =>
          intro g7
          obtain ⟨gc, gi⟩ := g7
          exact ⟨by simp [fresh, g1], by rw [g2]; exact ⟨rfl, rfl, rfl, rfl, rfl, trivial⟩,
            by rw [g2]; rfl, by rw [g2]; exact stars_spaceFree, hname, by simp [fresh, g3, ReadsArg],
            by simp [fresh, g4, ReadsArg], by simp [fresh, g5, ReadsArg], by simp [gc, ReadsArg], by simp [gi, FailReads, fresh],
            fun k => ⟨by simp [fresh], hnk k, rfl, rfl, rfl, fun _ => .inl rfl, fun h => by cases h⟩⟩

/-- The analyzer's replay simulates the framework's run of a chain it
reads: for every value of the arguments it doesn't know, each field,
name, output, queue, connection, and command it knows is the task's,
the kind is the task's, its first fail is the task's unless `silent`,
and every field of the task is free of spaces. With `k`, the analyzer
knows everything and `silent` means a problem in other words. -/
theorem sim_replay {k : Prop} {cls : Char → Bool} (hc : AsciiAgrees cls) {c : Chain Option} {c' : Chain Id}
    (hr : Reads c c') (hk : k → ctorKnown c.ctor ∧ quotesAscii c.ctor ∧ methodsKnown c.methods) :
    Sim k (replay c) (run cls c') := by
  unfold replay run
  exact sim_methods c.methods c'.methods 1 (sim_start hc hr.1 (fun k => ⟨(hk k).1, (hk k).2.1⟩)) hr.2
    (fun k => (hk k).2.2)

end LaravelGoLint.Schedule.Analyze

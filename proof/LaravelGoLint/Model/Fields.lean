/-!
# A model's fields

Two algorithms that the analyzer mirrors from the framework.

* **Duplicate columns.** The framework's `db.fieldsOf`
  (`go.laravel.com@v0.3.0/db/scan.go:59-78`) keeps one field per column
  name: the shallowest, or the first of those as shallow. The analyzer's
  `dedupeColumns` (`internal/model/schema/column.go:129-142`) does the same with
  a linear search. Both are ported here, proved equal, and the result is
  characterized (F0-F8).
* **The key field.** The framework finds a model's key with reflect's
  `FieldByName("ID")`, which is `(*structType).FieldByNameFunc` in
  `$GOROOT/src/reflect/type.go:1239` (Go 1.27.3; every `type.go` line
  below is from that file). The analyzer's `columnFieldByName`
  (`internal/model/schema/column.go:183-243`) ports it. It is ported here over a
  finite type graph and proved to return the unique path, counted with
  multiplicity, to a field of the name at the shallowest depth that has one.
-/

namespace LaravelGoLint.Fields

/-! ## Part 1: duplicate columns -/

/-- A column the framework collects (`rankedField`, `scan.go:53-56`): its
name, the depth of embedding it was found at, and its field index. -/
abbrev Column := String × Nat × List Nat

/-- The names of some columns, in order. -/
def names (cs : List Column) : List String := cs.map (·.1)

/-- The position of the first `n` in a list of names. -/
def posOf : List String → String → Option Nat
  | [], _ => none
  | m :: ms, n => if m = n then some 0 else (posOf ms n).map (· + 1)

/-- The framework's `fieldsOf` (`scan.go:59-78`) after `collectFields`:
`ranked` is what `collectFields` returns. The Go map `at` from a column's
name to its position in `kept` is an association list here, looked up with
`List.lookup`; a name is inserted only when absent, so consing it on is
the same map. `kept` holds what Go's `Field` holds of a column, its name
and index, and `depths` the depth of each kept field. A later field of a
kept name replaces it only when strictly shallower. -/
def fieldsOf (ranked : List Column) : List (String × List Nat) :=
  go [] [] [] ranked
where
  /-- The loop of `fieldsOf` (`scan.go:64-75`). -/
  go (at_ : List (String × Nat)) (kept : List (String × List Nat)) (depths : List Nat) :
      List Column → List (String × List Nat)
    | [] => kept
    | (n, d, ix) :: rs =>
      match at_.lookup n with
      | some i =>
        if d < depths.getD i 0 then go at_ (kept.set i (n, ix)) (depths.set i d) rs
        else go at_ kept depths rs
      | none => go ((n, kept.length) :: at_) (kept ++ [(n, ix)]) (depths ++ [d]) rs

/-- One step of the analyzer's `dedupeColumns` (`column.go:131-138`):
`slices.IndexFunc` finds the kept column of `c`'s name, and `c` replaces
it only when strictly shallower; with none, `c` is appended. The search
and the assignment `kept[i] = c` are one walk down the list here. -/
def upsert : List Column → Column → List Column
  | [], c => [c]
  | k :: ks, c =>
    if k.1 = c.1 then (if c.2.1 < k.2.1 then c :: ks else k :: ks)
    else k :: upsert ks c

/-- The analyzer's `dedupeColumns` (`column.go:129-142`). -/
def dedupeColumns (cs : List Column) : List Column := cs.foldl upsert []

/-- The names of a list in the order they first occur in it, each once:
a name is kept where it occurs unless it occurred before (`seen`). -/
def firstOccurrences (seen : List String) : List String → List String
  | [] => []
  | n :: ns => if n ∈ seen then firstOccurrences seen ns else n :: firstOccurrences (n :: seen) ns

/-! ### fieldsOf and dedupeColumns agree (F0) -/

/-- A found position is in range. -/
theorem posOf_lt {ns : List String} {n : String} {i : Nat} (h : posOf ns n = some i) :
    i < ns.length := by
  induction ns generalizing i with
  | nil => simp [posOf] at h
  | cons m ms ih =>
    unfold posOf at h
    split at h
    · simp at h; subst h; simp
    · cases h' : posOf ms n with
      | none => simp [h'] at h
      | some j => simp [h'] at h; subst h; have := ih h'; simp; omega

/-- `posOf` finds nothing iff the name is absent. -/
theorem posOf_none {ns : List String} {n : String} : posOf ns n = none ↔ n ∉ ns := by
  induction ns with
  | nil => simp [posOf]
  | cons m ms ih =>
    unfold posOf
    by_cases h : m = n
    · simp [h]
    · simp only [h, ite_false, Option.map_eq_none_iff, ih, List.mem_cons]
      exact ⟨fun hn hc => hc.elim (fun e => h e.symm) hn, fun hc hn => hc (Or.inr hn)⟩

/-- Appending a new name puts it at the end. -/
theorem posOf_snoc_self {ns : List String} {n : String} (h : n ∉ ns) :
    posOf (ns ++ [n]) n = some ns.length := by
  induction ns with
  | nil => simp [posOf]
  | cons m ms ih =>
    simp only [List.mem_cons, not_or] at h
    simp [posOf, Ne.symm h.1, ih h.2]

/-- Appending a name moves no other name. -/
theorem posOf_snoc_ne {ns : List String} {n m : String} (h : m ≠ n) :
    posOf (ns ++ [n]) m = posOf ns m := by
  induction ns with
  | nil => simp [posOf, Ne.symm h]
  | cons k ks ih => simp [posOf, ih]

/-- `upsert` is the index search followed by `kept[i] = c`. -/
theorem upsert_some {ks : List Column} {c : Column} {i : Nat}
    (h : posOf (names ks) c.1 = some i) :
    upsert ks c = if c.2.1 < (ks.getD i c).2.1 then ks.set i c else ks := by
  induction ks generalizing i with
  | nil => simp [names, posOf] at h
  | cons k ks ih =>
    simp only [names, List.map_cons, posOf] at h
    by_cases hk : k.1 = c.1
    · simp [hk] at h; subst h; simp [upsert, hk]
    · simp [hk] at h
      obtain ⟨j, hj, rfl⟩ := h
      have := ih (by simpa [names] using hj)
      simp [upsert, hk, this]
      split <;> simp

/-- `upsert` appends a column whose name is not kept (`column.go:134-135`). -/
theorem upsert_none {ks : List Column} {c : Column} (h : posOf (names ks) c.1 = none) :
    upsert ks c = ks ++ [c] := by
  induction ks with
  | nil => rfl
  | cons k ks ih =>
    simp only [names, List.map_cons, posOf] at h
    by_cases hk : k.1 = c.1
    · simp [hk] at h
    · simp [hk] at h
      simp [upsert, hk, ih (by simpa [names] using h)]

/-- Reading a mapped list in range reads the list. -/
theorem getD_map_of_lt {ks : List Column} {f : Column → Nat} {i : Nat} {c : Column} {d : Nat}
    (h : i < ks.length) : (ks.map f).getD i d = f (ks.getD i c) := by
  induction ks generalizing i with
  | nil => simp at h
  | cons k ks ih => cases i with
    | zero => simp
    | succ j =>
      simp only [List.length_cons] at h
      simpa using ih (i := j) (by omega)

/-- The column at a found position has the name searched for. -/
theorem getD_name_of_posOf {ks : List Column} {n : String} {i : Nat} {c : Column}
    (h : posOf (names ks) n = some i) : (ks.getD i c).1 = n := by
  induction ks generalizing i with
  | nil => simp [names, posOf] at h
  | cons k ks ih =>
    simp only [names, List.map_cons, posOf] at h
    by_cases hk : k.1 = n
    · simp [hk] at h; subst h; simpa using hk
    · simp [hk] at h
      obtain ⟨j, hj, rfl⟩ := h
      simpa using ih (by simpa [names] using hj)

/-- Replacing a column by one of its name keeps the names. -/
theorem names_set_same {ks : List Column} {i : Nat} {c : Column}
    (h : (ks.getD i c).1 = c.1) : names (ks.set i c) = names ks := by
  induction ks generalizing i with
  | nil => simp
  | cons k ks ih => cases i with
    | zero => simp [names] at h ⊢; exact h.symm
    | succ j => simp [names] at h ⊢; simpa [names] using ih h

/-- How `fieldsOf`'s loop state stands for the analyzer's kept columns `ks`. -/
def Mirrors (ks : List Column) (at_ : List (String × Nat)) (kept : List (String × List Nat))
    (depths : List Nat) : Prop :=
  kept = ks.map (fun c => (c.1, c.2.2)) ∧ depths = ks.map (·.2.1) ∧
    ∀ n, at_.lookup n = posOf (names ks) n

/-- `fieldsOf`'s loop, from a state that `Mirrors` `ks`, ends as the analyzer's fold from `ks`. -/
theorem go_eq (ks : List Column) (at_ kept depths) (rs : List Column)
    (h : Mirrors ks at_ kept depths) :
    fieldsOf.go at_ kept depths rs = (rs.foldl upsert ks).map (fun c => (c.1, c.2.2)) := by
  induction rs generalizing ks at_ kept depths with
  | nil => simp [fieldsOf.go, h.1]
  | cons r rs ih =>
    obtain ⟨n, d, ix⟩ := r
    obtain ⟨hk, hd, ha⟩ := h
    simp only [fieldsOf.go, List.foldl_cons]
    cases hl : at_.lookup n with
    | some i =>
      have hp : posOf (names ks) (n, d, ix).1 = some i := by rw [← ha]; exact hl
      have hlt : i < ks.length := by simpa [names] using posOf_lt hp
      have hname := getD_name_of_posOf (c := (n, d, ix)) hp
      rw [upsert_some hp]
      have hdi : depths.getD i 0 = (ks.getD i (n, d, ix)).2.1 := by
        rw [hd]; exact getD_map_of_lt hlt
      simp only [hdi]
      split
      · apply ih
        refine ⟨?_, ?_, ?_⟩
        · rw [hk, List.map_set]
        · rw [hd, List.map_set]
        · intro m; rw [ha, names_set_same hname]
      · exact ih ks _ _ _ ⟨hk, hd, ha⟩
    | none =>
      have hp : posOf (names ks) (n, d, ix).1 = none := by rw [← ha]; exact hl
      rw [upsert_none hp]
      apply ih
      refine ⟨by simp [hk], by simp [hd], ?_⟩
      intro m
      have hn : n ∉ names ks := posOf_none.mp hp
      simp only [List.lookup_cons]
      by_cases hm : m = n
      · subst hm
        have : posOf (names (ks ++ [(m, d, ix)])) m = some ks.length := by
          have := posOf_snoc_self hn
          simpa [names] using this
        simp [this, hk]
      · have : posOf (names (ks ++ [(n, d, ix)])) m = posOf (names ks) m := by
          have := posOf_snoc_ne (ns := names ks) hm
          simpa [names] using this
        have hne : (m == n) = false := by simpa using hm
        simp [hne, this, ha]

/-- (F0) The framework's `fieldsOf` and the analyzer's `dedupeColumns`
keep the same fields, in the same order, on every input. The framework
keeps no depth, so the analyzer's columns are compared by name and
index. -/
theorem fieldsOf_eq_dedupeColumns (cs : List Column) :
    fieldsOf cs = (dedupeColumns cs).map (fun c => (c.1, c.2.2)) :=
  go_eq [] [] [] [] cs ⟨rfl, rfl, fun _ => rfl⟩

/-! ### What dedupeColumns keeps (F1-F8) -/

/-- The first kept column called `n`. -/
def findName : List Column → String → Option Column
  | [], _ => none
  | k :: ks, n => if k.1 = n then some k else findName ks n

/-- What `upsert` keeps for each name: the new column for a new name or a strictly shallower one, else the old. -/
theorem findName_upsert (ks : List Column) (x : Column) (n : String) :
    findName (upsert ks x) n =
      if n = x.1 then
        (match findName ks n with
          | none => some x
          | some k => if x.2.1 < k.2.1 then some x else some k)
      else findName ks n := by
  induction ks with
  | nil => by_cases h : n = x.1 <;> simp [upsert, findName, h] <;> exact fun e => h e.symm
  | cons k ks ih =>
    by_cases hk : k.1 = x.1
    · by_cases hd : x.2.1 < k.2.1
      · by_cases hn : n = x.1
        · subst hn; simp [upsert, findName, hk, hd]
        · simp [upsert, findName, hk, hd, hn, Ne.symm hn]
      · by_cases hn : n = x.1 <;> simp [upsert, findName, hk, hd, hn]
    · by_cases hn : k.1 = n
      · have : n ≠ x.1 := fun e => hk (hn.trans e)
        simp [upsert, findName, hn, this]
      · simp [upsert, findName, hk, hn, ih]

/-- A found column has the name and is kept. -/
theorem findName_spec {ks : List Column} {n : String} {c : Column} (h : findName ks n = some c) :
    c.1 = n ∧ c ∈ ks := by
  induction ks with
  | nil => simp [findName] at h
  | cons k ks ih =>
    simp only [findName] at h
    split at h
    · simp at h; subst h; simp_all
    · have := ih h; exact ⟨this.1, by simp [this.2]⟩

/-- No column is found iff the name is not kept. -/
theorem findName_none {ks : List Column} {n : String} : findName ks n = none ↔ n ∉ names ks := by
  induction ks with
  | nil => simp [findName, names]
  | cons k ks ih =>
    simp only [findName, names, List.map_cons, List.mem_cons]
    by_cases hk : k.1 = n
    · simp [hk]
    · simp only [hk, ite_false, ih, names]
      exact ⟨fun h c => c.elim (fun e => hk e.symm) h, fun h c => h (Or.inr c)⟩

/-- The names of a list with one column appended. -/
theorem names_snoc (cs : List Column) (x : Column) : names (cs ++ [x]) = names cs ++ [x.1] := by
  simp [names]

/-- With names distinct, every kept column is the one found for its name. -/
theorem findName_of_mem {ks : List Column} {c : Column} (hn : (names ks).Nodup) (h : c ∈ ks) :
    findName ks c.1 = some c := by
  induction ks with
  | nil => simp at h
  | cons k ks ih =>
    simp only [names, List.map_cons, List.nodup_cons] at hn
    simp only [findName]
    rcases List.mem_cons.mp h with rfl | h
    · simp
    · have : k.1 ≠ c.1 := fun e => hn.1 (by rw [e]; exact List.mem_map.mpr ⟨c, h, rfl⟩)
      simp [this, ih hn.2 h]

/-- A name is listed iff it occurs and was not seen before. -/
theorem mem_firstOccurrences {seen ns : List String} {n : String} :
    n ∈ firstOccurrences seen ns ↔ n ∈ ns ∧ n ∉ seen := by
  induction ns generalizing seen with
  | nil => simp [firstOccurrences]
  | cons m ms ih =>
    simp only [firstOccurrences]
    split
    · rw [ih]; constructor
      · intro h; exact ⟨List.mem_cons_of_mem _ h.1, h.2⟩
      · rintro ⟨h1, h2⟩
        rcases List.mem_cons.mp h1 with rfl | h1
        · contradiction
        · exact ⟨h1, h2⟩
    · simp only [List.mem_cons, ih]
      constructor
      · rintro (rfl | ⟨h1, h2⟩)
        · simp_all
        · simp at h2; exact ⟨Or.inr h1, h2.2⟩
      · rintro ⟨rfl | h1, h2⟩
        · simp
        · by_cases e : n = m
          · simp [e]
          · exact Or.inr ⟨h1, by simp [e, h2]⟩

/-- Appending a name lists it last, unless it occurred already. -/
theorem firstOccurrences_snoc (seen ns : List String) (x : String) :
    firstOccurrences seen (ns ++ [x]) =
      firstOccurrences seen ns ++ (if x ∈ seen ∨ x ∈ ns then [] else [x]) := by
  induction ns generalizing seen with
  | nil => by_cases h : x ∈ seen <;> simp [firstOccurrences, h]
  | cons n ns ih =>
    by_cases hn : n ∈ seen
    · simp only [List.cons_append, firstOccurrences, hn, ite_true, ih]
      by_cases hx : x = n
      · subst hx; simp [hn]
      · simp [hx]
    · simp only [List.cons_append, firstOccurrences, hn, ite_false, ih]
      by_cases hx : x = n
      · subst hx; simp
      · simp [hx]

/-- What `ks`, the columns kept from the columns `pre` seen so far, says
of `pre`: one column per name, in first-occurrence order, and the kept
column of each name is from `pre`, of minimal depth, and the first in
`pre` of that depth. -/
structure Kept (pre ks : List Column) : Prop where
  nodup : (names ks).Nodup
  order : names ks = firstOccurrences [] (names pre)
  best : ∀ n c, findName ks n = some c →
    c ∈ pre ∧ (∀ c' ∈ pre, c'.1 = n → c.2.1 ≤ c'.2.1) ∧
      ∃ a b, pre = a ++ c :: b ∧ ∀ c' ∈ a, c'.1 = n → c.2.1 < c'.2.1

/-- `upsert` keeps the names, or appends a new one. -/
theorem names_upsert (ks : List Column) (x : Column) :
    names (upsert ks x) = if x.1 ∈ names ks then names ks else names ks ++ [x.1] := by
  induction ks with
  | nil => simp [upsert, names]
  | cons k ks ih =>
    by_cases hk : k.1 = x.1
    · simp only [upsert, hk, ite_true]; split <;> simp [names, hk]
    · simp only [upsert, hk, ite_false]
      simp only [names, List.map_cons, List.mem_cons] at ih ⊢
      rw [ih]
      have : ¬ x.1 = k.1 := fun e => hk e.symm
      by_cases hm : x.1 ∈ ks.map (·.1) <;> simp [hm, this]

/-- One step of `dedupeColumns` keeps `Kept`. -/
theorem Kept.snoc {pre ks : List Column} (x : Column) (h : Kept pre ks) :
    Kept (pre ++ [x]) (upsert ks x) := by
  have hmem : x.1 ∈ names ks ↔ x.1 ∈ names pre := by
    rw [h.order, mem_firstOccurrences]; simp
  refine ⟨?_, ?_, ?_⟩
  · rw [names_upsert]
    split
    · exact h.nodup
    · rename_i hx
      refine List.nodup_append.mpr ⟨h.nodup, by simp, ?_⟩
      intro a ha b hb e
      simp at hb; subst hb; subst e; exact hx ha
  · rw [names_upsert, names_snoc, firstOccurrences_snoc, ← h.order]
    simp only [List.not_mem_nil, false_or]
    by_cases hx : x.1 ∈ names ks
    · simp [hx, hmem.mp hx]
    · simp [hx, mt hmem.mpr hx]
  · intro n c hc
    rw [findName_upsert] at hc
    by_cases hn : n = x.1
    · subst hn
      simp only [ite_true] at hc
      cases hk : findName ks x.1 with
      | none =>
        simp [hk] at hc; subst hc
        have hno : x.1 ∉ names pre := by rw [← hmem]; exact findName_none.mp hk
        have hpre : ∀ c' ∈ pre, c'.1 ≠ x.1 := fun c' hc' e =>
          hno (List.mem_map.mpr ⟨c', hc', e⟩)
        refine ⟨by simp, ?_, ⟨pre, [], by simp, fun c' hc' e => absurd e (hpre c' hc')⟩⟩
        intro c' hc' e
        rcases List.mem_append.mp hc' with hc' | hc'
        · exact absurd e (hpre c' hc')
        · simp at hc'; subst hc'; exact Nat.le_refl _
      | some k =>
        obtain ⟨hkpre, hkmin, a, b, hab, ha⟩ := h.best _ k hk
        simp only [hk] at hc
        by_cases hd : x.2.1 < k.2.1
        · simp [hd] at hc; subst hc
          refine ⟨by simp, ?_, ⟨pre, [], by simp, fun c' hc' e => ?_⟩⟩
          · intro c' hc' e
            rcases List.mem_append.mp hc' with hc' | hc'
            · have := hkmin c' hc' e; omega
            · simp at hc'; subst hc'; exact Nat.le_refl _
          · have := hkmin c' hc' e; omega
        · simp [hd] at hc; subst hc
          refine ⟨by simp [hkpre], ?_, ⟨a, b ++ [x], by simp [hab], ha⟩⟩
          intro c' hc' e
          rcases List.mem_append.mp hc' with hc' | hc'
          · exact hkmin c' hc' e
          · simp at hc'; subst hc'; omega
    · simp only [hn, ite_false] at hc
      obtain ⟨hcpre, hcmin, a, b, hab, ha⟩ := h.best n c hc
      refine ⟨by simp [hcpre], ?_, ⟨a, b ++ [x], by simp [hab], ha⟩⟩
      intro c' hc' e
      rcases List.mem_append.mp hc' with hc' | hc'
      · exact hcmin c' hc' e
      · simp at hc'; subst hc'; exact absurd e.symm hn

/-- `dedupeColumns`'s fold keeps `Kept`. -/
theorem kept_foldl (pre ks rest : List Column) (h : Kept pre ks) :
    Kept (pre ++ rest) (rest.foldl upsert ks) := by
  induction rest generalizing pre ks with
  | nil => simpa using h
  | cons r rest ih =>
    have := ih (pre ++ [r]) (upsert ks r) (h.snoc r)
    simpa using this

/-- `dedupeColumns` keeps `Kept` of its whole input. -/
theorem kept_dedupe (cs : List Column) : Kept cs (dedupeColumns cs) := by
  have := kept_foldl [] [] cs ⟨by simp [names], by simp [names, firstOccurrences],
    fun _ _ h => by simp [findName] at h⟩
  simpa [dedupeColumns] using this

/-- (F1) `dedupeColumns` keeps at most one column of each name. -/
theorem dedupe_nodup (cs : List Column) : (names (dedupeColumns cs)).Nodup :=
  (kept_dedupe cs).nodup

/-- (F6) `dedupeColumns` lists names in the order they first occur in its
input. -/
theorem dedupe_order (cs : List Column) :
    names (dedupeColumns cs) = firstOccurrences [] (names cs) :=
  (kept_dedupe cs).order

/-- (F2) A name is kept iff some input column has it. -/
theorem dedupe_names_iff (cs : List Column) (n : String) :
    n ∈ names (dedupeColumns cs) ↔ n ∈ names cs := by
  rw [dedupe_order, mem_firstOccurrences]; simp

/-- (F3) Every kept column is an input column. -/
theorem dedupe_sub (cs : List Column) : ∀ c ∈ dedupeColumns cs, c ∈ cs := fun c hc =>
  ((kept_dedupe cs).best c.1 c (findName_of_mem (dedupe_nodup cs) hc)).1

/-- (F4) A kept column is at least as shallow as every input column of its
name. -/
theorem dedupe_min (cs : List Column) :
    ∀ c ∈ dedupeColumns cs, ∀ c' ∈ cs, c'.1 = c.1 → c.2.1 ≤ c'.2.1 := fun c hc =>
  ((kept_dedupe cs).best c.1 c (findName_of_mem (dedupe_nodup cs) hc)).2.1

/-- (F5) A kept column occurs in the input after only strictly deeper
columns of its name: with F4, it is the first of the shallowest. -/
theorem dedupe_first (cs : List Column) :
    ∀ c ∈ dedupeColumns cs, ∃ a b, cs = a ++ c :: b ∧ ∀ c' ∈ a, c'.1 = c.1 → c.2.1 < c'.2.1 :=
  fun c hc => ((kept_dedupe cs).best c.1 c (findName_of_mem (dedupe_nodup cs) hc)).2.2

/-- The fold appends every column when no two names repeat. -/
theorem foldl_upsert_nodup (ks rest : List Column) (h : (names (ks ++ rest)).Nodup) :
    rest.foldl upsert ks = ks ++ rest := by
  induction rest generalizing ks with
  | nil => simp
  | cons r rest ih =>
    have hr : r.1 ∉ names ks := by
      intro hm
      simp only [names, List.map_append, List.map_cons] at h hm
      exact (List.nodup_append.mp h).2.2 _ hm _ (List.mem_cons_self ..) rfl
    rw [List.foldl_cons, upsert_none (posOf_none.mpr hr), ih]
    · simp
    · simpa using h

/-- (F7) A list with distinct names is its own deduplication. -/
theorem dedupe_of_nodup (cs : List Column) (h : (names cs).Nodup) : dedupeColumns cs = cs := by
  simpa [dedupeColumns] using foldl_upsert_nodup [] cs (by simpa using h)

/-- (F8) `dedupeColumns` is idempotent. -/
theorem dedupe_idem (cs : List Column) : dedupeColumns (dedupeColumns cs) = dedupeColumns cs :=
  dedupe_of_nodup _ (dedupe_nodup cs)

/-! ## Part 2: the key field

A type is a `Nat`, and a type graph lists each type's fields. A type past
the end of the list has no fields. Every type is a struct here: a field
that embeds something other than a struct, or a pointer to one, has no
target. reflect tells structs apart by type (`*structType`), and so does
the analyzer (`types.Identical`), so one `Nat` per type is faithful. -/

/-- A struct field: its name, and the struct type it embeds, if it embeds
a struct or a pointer to one. -/
abbrev Field := String × Option Nat

/-- A finite type graph: `G[t]` is the fields of type `t`. -/
abbrev Graph := List (List Field)

/-- The fields of a type. -/
def fieldsOfType (G : Graph) (t : Nat) : List Field := G.getD t []

/-- An entry of the search queue (`fieldScan` in reflect, `scan` in
`column.go:184-188`). `count` is reflect's `nextCount[t]` and the
analyzer's `nextCount[k]`: 1 if the type was reached once at this depth,
2 if more often. The Go maps are keyed by the type or the queue position;
each type is queued once per depth, so the count can live in the entry.
The root has no count in Go (the map is nil, so it reads 0); it is 1
here, and only `count > 1` is ever tested. -/
structure Scan where
  typ : Nat
  index : List Nat
  count : Nat
  deriving DecidableEq, Repr

/-- Queue the embedded struct `u` reached from an entry of count `count`
(`type.go:1315-1333`, `column.go:223-234`): if `u` is queued already, it
is now reached more than once; otherwise append it, reached more than
once if its parent was. -/
def enqueue (next : List Scan) (u : Nat) (index : List Nat) (count : Nat) : List Scan :=
  if next.any (·.typ == u) then next.map (fun s => if s.typ = u then { s with count := 2 } else s)
  else next ++ [⟨u, index, if count > 1 then 2 else 1⟩]

/-- The loop over one struct's fields (`type.go:1284-1334`,
`column.go:203-235`). `none` is the early `return StructField{}, false`:
a second field called `n` at this depth, or one in a struct reached more
than once. Otherwise the state is what was found at this depth and the
next queue; once a field is found, nothing more is queued. -/
def scanFields (n : String) (c : Scan) :
    Nat → List Field → Option (List Nat) × List Scan → Option (Option (List Nat) × List Scan)
  | _, [], st => some st
  | i, (name, tgt) :: fs, (found, next) =>
    if name = n then
      if c.count > 1 || found.isSome then none
      else scanFields n c (i + 1) fs (some (c.index ++ [i]), next)
    else
      match found, tgt with
      | none, some u => scanFields n c (i + 1) fs (none, enqueue next u (c.index ++ [i]) c.count)
      | _, _ => scanFields n c (i + 1) fs (found, next)

/-- The loop over one depth's queue (`type.go:1275-1335`,
`column.go:198-236`): skip a type visited before, else mark it visited
and scan its fields. The state is visited types, found, next queue. -/
def scanLevel (G : Graph) (n : String) :
    List Scan → List Nat × Option (List Nat) × List Scan →
      Option (List Nat × Option (List Nat) × List Scan)
  | [], st => some st
  | c :: cs, (visited, found, next) =>
    if c.typ ∈ visited then scanLevel G n cs (visited, found, next)
    else
      match scanFields n c 0 (fieldsOfType G c.typ) (found, next) with
      | none => none
      | some (found', next') => scanLevel G n cs (visited ++ [c.typ], found', next')

/-- The search, one depth per step (`type.go:1266-1339`,
`column.go:192-240`): stop at the first depth that finds a field, or when
the queue is empty. `fuel` bounds the depths; `fieldByName` gives enough
(`fieldByName_spec`). -/
def search (G : Graph) (n : String) : Nat → List Nat → List Scan → Option (List Nat)
  | 0, _, _ => none
  | fuel + 1, visited, current =>
    if current.isEmpty then none
    else
      match scanLevel G n current (visited, none, []) with
      | none => none
      | some (_, some p, _) => some p
      | some (visited', none, next) => search G n fuel visited' next

/-- Every type the search can reach from `t0`: `t0` and every embedded
target in the graph. -/
def typesOf (G : Graph) (t0 : Nat) : List Nat := t0 :: G.flatMap (fun fs => fs.filterMap (·.2))

/-- The analyzer's `columnFieldByName(t, n)` (`column.go:183-243`) and
reflect's `FieldByNameFunc` (`type.go:1239-1341`) on the struct type
`t0`: the index of the field called `n`, if exactly one is at the
shallowest depth that has any. The fuel is one more than the number of
types, which `fieldByName_spec` proves is enough.

reflect's `FieldByName` (`type.go:1345-1362`) first returns the first
top-level field called `n`, before it searches. That differs from the
search only when `t0` has two fields called `n`, which Go rejects; the
graph here allows it, and the search annihilates them. -/
def fieldByName (G : Graph) (t0 : Nat) (n : String) : Option (List Nat) :=
  search G n ((typesOf G t0).length + 1) [] [⟨t0, [], 1⟩]

/-! ### The earlier mirror, which did not count -/

/-- One depth of the analyzer's first `columnFieldByName` (before commit
9dab77b): every embedded struct is queued, a struct seen before, even at
this depth, is skipped, and every field called `n` is collected. The state
is seen types, found indices, next queue. -/
def oldLevel (G : Graph) (n : String) :
    List (Nat × List Nat) → List Nat × List (List Nat) × List (Nat × List Nat) →
      List Nat × List (List Nat) × List (Nat × List Nat)
  | [], st => st
  | (t, ix) :: cs, (seen, found, next) =>
    if t ∈ seen then oldLevel G n cs (seen, found, next)
    else
      let (found', next') := (fieldsOfType G t).zipIdx.foldl
        (fun (acc : List (List Nat) × List (Nat × List Nat)) (f, i) =>
          if f.1 = n then (acc.1 ++ [ix ++ [i]], acc.2)
          else match f.2 with
            | some u => (acc.1, acc.2 ++ [(u, ix ++ [i])])
            | none => acc)
        (found, next)
      oldLevel G n cs (seen ++ [t], found', next')

/-- The search loop of the first mirror: one field found at a depth is the
answer, two or more annihilate, none goes one deeper. -/
def oldSearch (G : Graph) (n : String) : Nat → List Nat → List (Nat × List Nat) → Option (List Nat)
  | 0, _, _ => none
  | fuel + 1, seen, level =>
    if level.isEmpty then none
    else
      match oldLevel G n level (seen, [], []) with
      | (seen', [], next) => oldSearch G n fuel seen' next
      | (_, [p], _) => some p
      | _ => none

/-- The first mirror's `columnFieldByName`, with the same fuel. -/
def oldFieldByName (G : Graph) (t0 : Nat) (n : String) : Option (List Nat) :=
  oldSearch G n ((typesOf G t0).length + 1) [] [(t0, [])]

/-- `type Diamond struct{ Left; Right }`, `type Left struct{ Inner }`,
`type Right struct{ Inner }`, `type Inner struct{ ID int }`: types 0 to 3. -/
def diamond : Graph :=
  [[("Left", some 1), ("Right", some 2)], [("Inner", some 3)], [("Inner", some 3)], [("ID", none)]]

/-- (K1) The diamond has no key: Inner is reached twice at depth 2, so
reflect's `FieldByName("ID")` finds nothing, and so does the port. -/
theorem diamond_no_key : fieldByName diamond 0 "ID" = none := by decide

/-- (K1) The first mirror found Inner.ID in the diamond, because it
skipped Inner's second reach instead of counting it. -/
theorem diamond_old_key : oldFieldByName diamond 0 "ID" = some [0, 0, 0] := by decide

/-! ### The specification: paths, counted -/

/-- A place a search reaches: a type and the field index that leads to it. -/
abbrev Entry := Nat × List Nat

/-- The embedded structs among fields `fs`, numbered from `i`, reached from
the place with index `q`. -/
def kids : List Field → Nat → List Nat → List Entry
  | [], _, _ => []
  | (_, none) :: fs, i, q => kids fs (i + 1) q
  | (_, some u) :: fs, i, q => (u, q ++ [i]) :: kids fs (i + 1) q

/-- The positions of the fields called `n` among `fs`, numbered from `i`. -/
def named (n : String) : List Field → Nat → List Nat
  | [], _ => []
  | (m, _) :: fs, i => if m = n then i :: named n fs (i + 1) else named n fs (i + 1)

/-- The places one embedding below `e`. -/
def children (G : Graph) (e : Entry) : List Entry := kids (fieldsOfType G e.1) 0 e.2

/-- The fields called `n` in the struct at `e`, by index. -/
def hits (G : Graph) (n : String) (e : Entry) : List (List Nat) :=
  (named n (fieldsOfType G e.1) 0).map (e.2 ++ [·])

/-- Every path of `d` embedded fields from `t0`, one entry per path: a
type reached along two paths is listed twice. -/
def reach (G : Graph) (t0 : Nat) : Nat → List Entry
  | 0 => [(t0, [])]
  | d + 1 => (reach G t0 d).flatMap (children G)

/-- Every field called `n` at depth `d` below `t0`, one per path. -/
def foundAt (G : Graph) (t0 : Nat) (n : String) (d : Nat) : List (List Nat) :=
  (reach G t0 d).flatMap (hits G n)

/-! ### An intermediate search: every reach kept, visited types pruned -/

/-- The places of a state not visited yet. -/
def freshOf (s : List Nat × List Entry) : List Entry := s.2.filter (fun e => decide (e.1 ∉ s.1))

/-- One depth of the intermediate search: the state is the visited types
and the places at this depth, with every reach kept. -/
def absStep (G : Graph) (s : List Nat × List Entry) : List Nat × List Entry :=
  (s.1 ++ (freshOf s).map (·.1), (freshOf s).flatMap (children G))

/-- The intermediate search's state at depth `d`. -/
def abs (G : Graph) (t0 : Nat) : Nat → List Nat × List Entry
  | 0 => ([], [(t0, [])])
  | d + 1 => absStep G (abs G t0 d)

section Pruning
variable (G : Graph) (t0 : Nat) (n : String)

/-- The types visited before depth `d`. -/
abbrev V (d : Nat) : List Nat := (abs G t0 d).1
/-- The places reached at depth `d`, visited ones included. -/
abbrev A (d : Nat) : List Entry := (abs G t0 d).2
/-- The places searched at depth `d`. -/
abbrev P (d : Nat) : List Entry := freshOf (abs G t0 d)

/-- A searched place is reached and not yet visited. -/
theorem mem_P {d : Nat} {e : Entry} : e ∈ P G t0 d ↔ e ∈ A G t0 d ∧ e.1 ∉ V G t0 d := by
  simp [P, freshOf]

/-- The places at the next depth are those embedded in the searched ones. -/
theorem A_succ (d : Nat) : A G t0 (d + 1) = (P G t0 d).flatMap (children G) := rfl

/-- The visited types grow by the searched ones. -/
theorem V_succ (d : Nat) : V G t0 (d + 1) = V G t0 d ++ (P G t0 d).map (·.1) := rfl

/-- A type is visited before depth `d` iff it was searched at a shallower depth. -/
theorem mem_V {d : Nat} {T : Nat} : T ∈ V G t0 d ↔ ∃ j < d, ∃ q, (T, q) ∈ P G t0 j := by
  induction d with
  | zero => simp [V, abs]
  | succ d ih =>
    rw [V_succ, List.mem_append, ih]
    constructor
    · rintro (⟨j, hj, q, hq⟩ | h)
      · exact ⟨j, by omega, q, hq⟩
      · obtain ⟨⟨T', q⟩, he, rfl⟩ := List.mem_map.mp h
        exact ⟨d, by omega, q, he⟩
    · rintro ⟨j, hj, q, hq⟩
      by_cases hjd : j < d
      · exact Or.inl ⟨j, hjd, q, hq⟩
      · have : j = d := by omega
        subst this
        exact Or.inr (List.mem_map.mpr ⟨(T, q), hq, rfl⟩)

/-- Visited types stay visited. -/
theorem V_mono {j d : Nat} (h : j ≤ d) {T : Nat} (hT : T ∈ V G t0 j) : T ∈ V G t0 d := by
  rw [mem_V] at hT ⊢
  obtain ⟨i, hi, q, hq⟩ := hT
  exact ⟨i, by omega, q, hq⟩

/-- Which structs a struct embeds does not depend on where it is. -/
theorem kids_types (fs : List Field) (i : Nat) (q q' : List Nat) :
    (kids fs i q).map (·.1) = (kids fs i q').map (·.1) := by
  induction fs generalizing i with
  | nil => rfl
  | cons f fs ih => obtain ⟨_, t⟩ := f; cases t <;> simp [kids, ih]

/-- A struct embeds the same types wherever it is reached. -/
theorem mem_children_shift {T u : Nat} {q r : List Nat} (q' : List Nat)
    (h : (u, r) ∈ children G (T, q)) : ∃ r', (u, r') ∈ children G (T, q') := by
  have hu : u ∈ (children G (T, q)).map (·.1) := List.mem_map.mpr ⟨_, h, rfl⟩
  simp only [children] at hu
  rw [kids_types _ _ q q'] at hu
  obtain ⟨⟨u', r'⟩, h', e⟩ := List.mem_map.mp hu
  simp at e; subst e
  exact ⟨r', h'⟩

/-- A struct embedded in a visited one is visited one depth later. -/
theorem child_visited {d : Nat} {e e' : Entry} (he : e.1 ∈ V G t0 d) (he' : e' ∈ children G e) :
    e'.1 ∈ V G t0 (d + 1) := by
  obtain ⟨T, q⟩ := e
  obtain ⟨u, r⟩ := e'
  obtain ⟨j, hj, q', hq'⟩ := (mem_V G t0).mp he
  obtain ⟨r', hr'⟩ := mem_children_shift G q' he'
  have hA : (u, r') ∈ A G t0 (j + 1) := by
    rw [A_succ]; exact List.mem_flatMap.mpr ⟨_, hq', hr'⟩
  by_cases hv : u ∈ V G t0 (j + 1)
  · exact V_mono G t0 (by omega) hv
  · have : (u, r') ∈ P G t0 (j + 1) := (mem_P G t0).mpr ⟨hA, hv⟩
    exact V_mono G t0 (j := j + 2) (by omega)
      (by rw [V_succ]; exact List.mem_append_right _ (List.mem_map.mpr ⟨_, this, rfl⟩))

end Pruning

/-- `Dom D l₁ l₂`: `l₁` is `l₂` with some entries dropped, each of which
satisfies `D`. -/
inductive Dom (D : Entry → Prop) : List Entry → List Entry → Prop
  | nil : Dom D [] []
  | keep {e l₁ l₂} : Dom D l₁ l₂ → Dom D (e :: l₁) (e :: l₂)
  | drop {e l₁ l₂} : D e → Dom D l₁ l₂ → Dom D l₁ (e :: l₂)

/-- Dropping nothing. -/
theorem Dom.refl {D : Entry → Prop} : ∀ l, Dom D l l
  | [] => .nil
  | _ :: l => .keep (Dom.refl l)

/-- Dropping everything, when everything may be dropped. -/
theorem Dom.dropAll {D : Entry → Prop} : ∀ l, (∀ e ∈ l, D e) → Dom D [] l
  | [], _ => .nil
  | _ :: l, h => .drop (h _ (by simp)) (Dom.dropAll l (fun e he => h e (by simp [he])))

/-- Dropping from two lists drops from their concatenation. -/
theorem Dom.append {D : Entry → Prop} {a₁ a₂ b₁ b₂ : List Entry} (ha : Dom D a₁ a₂)
    (hb : Dom D b₁ b₂) : Dom D (a₁ ++ b₁) (a₂ ++ b₂) := by
  induction ha with
  | nil => simpa
  | keep _ ih => exact .keep ih
  | drop hd _ ih => exact .drop hd ih

/-- Expanding each entry keeps `Dom` when what a dropped entry expands to may be dropped. -/
theorem Dom.flatMap {D D' : Entry → Prop} {f : Entry → List Entry} {l₁ l₂ : List Entry}
    (h : Dom D l₁ l₂) (hf : ∀ e, D e → ∀ e' ∈ f e, D' e') :
    Dom D' (l₁.flatMap f) (l₂.flatMap f) := by
  induction h with
  | nil => exact .nil
  | keep _ ih => simpa using (Dom.refl _).append ih
  | drop hd _ ih => simpa using (Dom.dropAll _ (hf _ hd)).append ih

/-- Filtering out entries that may be dropped keeps `Dom`. -/
theorem Dom.filter {D : Entry → Prop} {p : Entry → Bool} {l₁ l₂ : List Entry} (h : Dom D l₁ l₂)
    (hp : ∀ e, p e = false → D e) : Dom D (l₁.filter p) l₂ := by
  induction h with
  | nil => exact .nil
  | @keep e _ _ _ ih =>
    by_cases he : p e
    · simpa [he] using Dom.keep ih
    · simpa [he] using Dom.drop (hp e (by simpa using he)) ih
  | drop hd _ ih => exact .drop hd ih

/-- A map that is empty on droppable entries does not see what was dropped. -/
theorem Dom.flatMap_eq {D : Entry → Prop} {β} {f : Entry → List β} {l₁ l₂ : List Entry}
    (h : Dom D l₁ l₂) (hf : ∀ e, D e → f e = []) : l₂.flatMap f = l₁.flatMap f := by
  induction h with
  | nil => rfl
  | keep _ ih => simp [ih]
  | drop hd _ ih => simp [hf _ hd, ih]

section Pruning2
variable (G : Graph) (t0 : Nat) (n : String)

/-- The searched places at depth `d` are the paths of length `d` less some
whose type was visited at a shallower depth. -/
theorem dom_reach (d : Nat) : Dom (fun e => e.1 ∈ V G t0 d) (P G t0 d) (reach G t0 d) := by
  induction d with
  | zero => simpa [P, freshOf, abs, reach] using Dom.refl [(t0, ([] : List Nat))]
  | succ d ih =>
    have h1 := ih.flatMap (D' := fun e => e.1 ∈ V G t0 (d + 1)) (f := children G)
      (fun e he e' he' => child_visited G t0 he he')
    have : P G t0 (d + 1) = (A G t0 (d + 1)).filter (fun e => decide (e.1 ∉ V G t0 (d + 1))) := rfl
    rw [this, A_succ]
    exact h1.filter (fun e he => by simpa using he)

/-- The fields found at depth `d`, by the searched places. -/
abbrev M (d : Nat) : List (List Nat) := (P G t0 d).flatMap (hits G n)

/-- Whether a struct has a field called `n` does not depend on where it is. -/
theorem hits_nil_of_type {T : Nat} {q q' : List Nat} (h : hits G n (T, q) = []) :
    hits G n (T, q') = [] := by
  simp only [hits, List.map_eq_nil_iff] at h ⊢; exact h

/-- Pruning loses no field at the first depth with one: a pruned path's
type was searched shallower and had no field called `n`. -/
theorem foundAt_eq_M {d : Nat} (h : ∀ j < d, M G t0 n j = []) : foundAt G t0 n d = M G t0 n d := by
  unfold foundAt M
  refine (dom_reach G t0 d).flatMap_eq (fun e he => ?_)
  obtain ⟨T, q⟩ := e
  obtain ⟨j, hj, q', hq'⟩ := (mem_V G t0).mp he
  have hj' := h j hj
  have : hits G n (T, q') = [] := by
    rw [List.flatMap_eq_nil_iff] at hj'; exact hj' _ hq'
  exact hits_nil_of_type G n this

/-- No field before depth `m` on paths iff none in the intermediate search. -/
theorem prefix_iff (m : Nat) : (∀ j < m, foundAt G t0 n j = []) ↔ (∀ j < m, M G t0 n j = []) := by
  induction m with
  | zero => simp
  | succ m ih =>
    constructor
    · intro h j hj
      have hm : ∀ j < m, M G t0 n j = [] := ih.mp (fun j hj => h j (by omega))
      by_cases hjm : j < m
      · exact hm j hjm
      · have : j = m := by omega
        subst this; rw [← foundAt_eq_M G t0 n hm]; exact h j hj
    · intro h j hj
      have hm : ∀ j < m, M G t0 n j = [] := fun j hj => h j (by omega)
      by_cases hjm : j < m
      · exact ih.mpr hm j hjm
      · have : j = m := by omega
        subst this; rw [foundAt_eq_M G t0 n hm]; exact h j hj

end Pruning2


/-! ### The port refines the intermediate search

The port keeps one queue entry per type with a count capped at 2, where
the intermediate search keeps every reach. `Queues Q B` says the entries
`Q` stand for the places `B`. -/

/-- How many places in `B` are of type `T`. -/
def cnt (B : List Entry) (T : Nat) : Nat := B.countP (fun e => e.1 == T)

/-- The queue `Q` stands for the places `B`: one entry per type in `B`,
count 2 iff the type is in `B` twice or more, and an entry of count 1 has
the index of the one place. -/
structure Queues (Q : List Scan) (B : List Entry) : Prop where
  nodup : (Q.map (·.typ)).Nodup
  mem : ∀ T, T ∈ Q.map (·.typ) ↔ ∃ q, (T, q) ∈ B
  count : ∀ s ∈ Q, (2 ≤ s.count ↔ 2 ≤ cnt B s.typ)
  path : ∀ s ∈ Q, s.count ≤ 1 → (s.typ, s.index) ∈ B

/-- The empty queue stands for no places. -/
theorem Queues.nil : Queues [] [] := ⟨by simp, by simp, by simp, by simp⟩

/-- `Queues` depends on the places, not their order. -/
theorem Queues.perm {Q : List Scan} {B B' : List Entry} (h : Queues Q B) (p : B.Perm B') :
    Queues Q B' :=
  ⟨h.nodup, fun T => by rw [h.mem]; exact exists_congr (fun _ => p.mem_iff),
    fun s hs => by rw [h.count s hs, cnt, cnt, p.countP_eq],
    fun s hs hc => p.mem_iff.mp (h.path s hs hc)⟩

/-- Counting places of two lists. -/
theorem cnt_append (B N : List Entry) (T : Nat) : cnt (B ++ N) T = cnt B T + cnt N T :=
  List.countP_append

/-- A type is counted iff some place has it. -/
theorem cnt_pos {B : List Entry} {T : Nat} : 0 < cnt B T ↔ ∃ q, (T, q) ∈ B := by
  unfold cnt
  rw [List.countP_pos_iff]
  constructor
  · rintro ⟨⟨T', q⟩, h, e⟩; simp at e; subst e; exact ⟨q, h⟩
  · rintro ⟨q, h⟩; exact ⟨(T, q), h, by simp⟩

/-- Counting a type all places have. -/
theorem cnt_all {N : List Entry} {u : Nat} (h : ∀ e ∈ N, e.1 = u) : cnt N u = N.length :=
  List.countP_eq_length.mpr (fun e he => by simp [h e he])

/-- Counting a type no place has. -/
theorem cnt_other {N : List Entry} {u T : Nat} (h : ∀ e ∈ N, e.1 = u) (hT : T ≠ u) : cnt N T = 0 :=
  List.countP_eq_zero.mpr (fun e he => by simp [h e he]; exact fun e => hT e.symm)

/-- Queueing `u` from a struct reached along the places `N` (`type.go:1315-1333`): the queue stands for the places with `N` added. -/
theorem enqueue_spec {Q : List Scan} {B N : List Entry} {u : Nat} {idx : List Nat} {c : Nat}
    (h : Queues Q B) (hN : ∀ e ∈ N, e.1 = u) (hne : N ≠ []) (hc : 2 ≤ c ↔ 2 ≤ N.length)
    (h1 : c ≤ 1 → N = [(u, idx)]) : Queues (enqueue Q u idx c) (B ++ N) := by
  have hNlen : 1 ≤ N.length := by
    cases N with
    | nil => exact absurd rfl hne
    | cons _ _ => simp
  obtain ⟨e0, he0⟩ : ∃ e, e ∈ N := by
    cases N with
    | nil => exact absurd rfl hne
    | cons e _ => exact ⟨e, by simp⟩
  unfold enqueue
  split
  · rename_i hany
    have hu : u ∈ Q.map (·.typ) := by
      obtain ⟨s, hs, e⟩ := List.any_eq_true.mp hany
      exact List.mem_map.mpr ⟨s, hs, by simpa using e⟩
    have htyp : (Q.map (fun s => if s.typ = u then { s with count := 2 } else s)).map (·.typ) =
        Q.map (·.typ) := by
      simp only [List.map_map]
      apply List.map_congr_left
      intro s _
      simp only [Function.comp]
      split <;> rfl
    refine ⟨htyp ▸ h.nodup, ?_, ?_, ?_⟩
    · intro T
      rw [htyp, h.mem]
      constructor
      · rintro ⟨q, hq⟩; exact ⟨q, List.mem_append_left _ hq⟩
      · rintro ⟨q, hq⟩
        rcases List.mem_append.mp hq with hq | hq
        · exact ⟨q, hq⟩
        · have := hN _ hq; simp at this; subst this; exact (h.mem _).mp hu
    · intro s' hs'
      obtain ⟨s, hs, rfl⟩ := List.mem_map.mp hs'
      by_cases hsu : s.typ = u
      · simp only [hsu, ite_true]
        have : 0 < cnt B u := cnt_pos.mpr ((h.mem u).mp hu)
        rw [cnt_append, cnt_all hN]
        simp; omega
      · simp only [hsu, ite_false]
        rw [cnt_append, cnt_other hN hsu, Nat.add_zero]
        exact h.count s hs
    · intro s' hs' hc'
      obtain ⟨s, hs, rfl⟩ := List.mem_map.mp hs'
      by_cases hsu : s.typ = u
      · simp [hsu] at hc'
      · simp only [hsu, ite_false] at hc' ⊢
        exact List.mem_append_left _ (h.path s hs hc')
  · rename_i hany
    have hu : u ∉ Q.map (·.typ) := by
      intro hm
      obtain ⟨s, hs, e⟩ := List.mem_map.mp hm
      exact hany (List.any_eq_true.mpr ⟨s, hs, by simp [e]⟩)
    have huB : ¬ ∃ q, (u, q) ∈ B := fun hq => hu ((h.mem u).mpr hq)
    refine ⟨?_, ?_, ?_, ?_⟩
    · simp only [List.map_append, List.map_cons, List.map_nil]
      refine List.nodup_append.mpr ⟨h.nodup, by simp, ?_⟩
      intro a ha b hb e
      simp at hb; subst hb; subst e; exact hu ha
    · intro T
      simp only [List.map_append, List.map_cons, List.map_nil, List.mem_append, List.mem_singleton,
        h.mem]
      constructor
      · rintro (⟨q, hq⟩ | hT)
        · exact ⟨q, Or.inl hq⟩
        · exact ⟨e0.2, Or.inr (by rw [hT, ← hN e0 he0]; exact he0)⟩
      · rintro ⟨q, hq | hq⟩
        · exact Or.inl ⟨q, hq⟩
        · exact Or.inr (by simpa using hN _ hq)
    · intro s hs
      rcases List.mem_append.mp hs with hs | hs
      · have hsu : s.typ ≠ u := fun e => hu (e ▸ List.mem_map.mpr ⟨s, hs, rfl⟩)
        rw [cnt_append, cnt_other hN hsu, Nat.add_zero]
        exact h.count s hs
      · simp at hs; subst hs
        have : cnt B u = 0 := by
          have := mt (cnt_pos (B := B) (T := u)).mp huB; omega
        rw [cnt_append, this, cnt_all hN]
        simp only [Nat.zero_add]
        split <;> omega
    · intro s hs hc'
      rcases List.mem_append.mp hs with hs | hs
      · exact List.mem_append_left _ (h.path s hs hc')
      · simp at hs; subst hs
        simp only at hc' ⊢
        have : c ≤ 1 := by split at hc' <;> omega
        rw [h1 this]; simp

/-- Reordering a flatMap whose pieces each start with one element. -/
theorem flatMap_cons_perm {α β} (C : List α) (a : α → β) (g : α → List β) :
    (C.flatMap (fun e => a e :: g e)).Perm (C.map a ++ C.flatMap g) := by
  induction C with
  | nil => simp
  | cons x C ih =>
    simp only [List.flatMap_cons, List.map_cons, List.cons_append]
    refine List.Perm.cons _ ?_
    refine (List.Perm.append_left (g x) ih).trans ?_
    simpa [List.append_assoc] using
      (List.perm_append_comm (l₁ := g x) (l₂ := C.map a)).append_right (C.flatMap g)

section ScanFields
variable (n : String)

/-- After a field is found, a struct with no field called `n` changes nothing (`type.go:1315`). -/
theorem scanFields_found {c : Scan} {i : Nat} {fs : List Field} {p : List Nat} {Q : List Scan}
    (h : named n fs i = []) : scanFields n c i fs (some p, Q) = some (some p, Q) := by
  induction fs generalizing i with
  | nil => rfl
  | cons f fs ih =>
    obtain ⟨m, t⟩ := f
    by_cases hm : m = n
    · simp [named, hm] at h
    · simp only [named, hm, ite_false] at h
      cases t <;> simp [scanFields, hm, ih h]

/-- A field called `n`, after one was found or in a struct reached twice, annihilates (`type.go:1300-1302`). -/
theorem scanFields_annihilate {c : Scan} {i : Nat} {fs : List Field} {found : Option (List Nat)}
    {Q : List Scan} (h : named n fs i ≠ []) (hc : found.isSome ∨ 1 < c.count) :
    scanFields n c i fs (found, Q) = none := by
  induction fs generalizing i Q with
  | nil => simp [named] at h
  | cons f fs ih =>
    obtain ⟨m, t⟩ := f
    by_cases hm : m = n
    · have : (decide (c.count > 1) || found.isSome) = true := by
        rcases hc with hc | hc <;> simp [hc]
      simp [scanFields, hm, this]
    · simp only [named, hm, ite_false] at h
      cases found <;> cases t <;> simp [scanFields, hm, ih h]

/-- Two fields called `n` in one struct annihilate. -/
theorem scanFields_two {c : Scan} {i : Nat} {fs : List Field} {found : Option (List Nat)}
    {Q : List Scan} (h : 2 ≤ (named n fs i).length) : scanFields n c i fs (found, Q) = none := by
  induction fs generalizing i Q found with
  | nil => simp [named] at h
  | cons f fs ih =>
    obtain ⟨m, t⟩ := f
    by_cases hm : m = n
    · simp only [named, hm, ite_true, List.length_cons] at h
      have hne : named n fs (i + 1) ≠ [] := by
        intro e; rw [e] at h; simp at h
      simp only [scanFields, hm, ite_true]
      split
      · rfl
      · exact scanFields_annihilate n hne (Or.inl rfl)
    · simp only [named, hm, ite_false] at h
      cases found <;> cases t <;> simp [scanFields, hm, ih h]

/-- A struct reached once with one field called `n` finds it. -/
theorem scanFields_one {c : Scan} {i : Nat} {fs : List Field} {j : Nat} {Q : List Scan}
    (h : named n fs i = [j]) (hc : c.count ≤ 1) :
    ∃ Q', scanFields n c i fs (none, Q) = some (some (c.index ++ [j]), Q') := by
  induction fs generalizing i Q with
  | nil => simp [named] at h
  | cons f fs ih =>
    obtain ⟨m, t⟩ := f
    by_cases hm : m = n
    · simp only [named, hm, ite_true, List.cons.injEq] at h
      obtain ⟨rfl, h⟩ := h
      have : ¬ (c.count > 1) := by omega
      exact ⟨Q, by simp [scanFields, hm, this, scanFields_found n h]⟩
    · simp only [named, hm, ite_false] at h
      cases t <;> simp [scanFields, hm, ih h]

/-- A struct with no field called `n`, before anything is found, queues each struct it embeds. -/
theorem scanFields_continue {c : Scan} {i : Nat} {fs : List Field} {C B : List Entry}
    {Q : List Scan} (h : named n fs i = []) (hQ : Queues Q B) (hne : C ≠ [])
    (hcC : 2 ≤ c.count ↔ 2 ≤ C.length) (h1 : c.count ≤ 1 → C = [(c.typ, c.index)]) :
    ∃ Q', scanFields n c i fs (none, Q) = some (none, Q') ∧
      Queues Q' (B ++ C.flatMap (fun e => kids fs i e.2)) := by
  induction fs generalizing i Q B with
  | nil =>
    have : C.flatMap (fun e => kids [] i e.2) = [] := List.flatMap_eq_nil_iff.mpr (fun _ _ => rfl)
    exact ⟨Q, rfl, by rw [this, List.append_nil]; exact hQ⟩
  | cons f fs ih =>
    obtain ⟨m, t⟩ := f
    by_cases hm : m = n
    · simp [named, hm] at h
    · simp only [named, hm, ite_false] at h
      cases t with
      | none =>
        obtain ⟨Q', hs, hq⟩ := ih h hQ
        exact ⟨Q', by simpa [scanFields, hm] using hs, by simpa [kids] using hq⟩
      | some u =>
        have hN := enqueue_spec (u := u) (N := C.map (fun e => (u, e.2 ++ [i]))) (idx := c.index ++ [i])
          (c := c.count) hQ
          (fun e he => by obtain ⟨e', _, rfl⟩ := List.mem_map.mp he; rfl) (by simpa using hne) (by simpa using hcC)
          (fun hc => by rw [h1 hc]; simp)
        obtain ⟨Q', hs, hq⟩ := ih h hN
        refine ⟨Q', by simpa [scanFields, hm] using hs, ?_⟩
        refine hq.perm ?_
        simp only [kids, List.append_assoc]
        exact (List.Perm.append_left B
          (flatMap_cons_perm C (fun e => (u, e.2 ++ [i])) (fun e => kids fs (i + 1) e.2))).symm

end ScanFields

/-- The places of `A` whose type is not in `V`. -/
def fresh (A : List Entry) (V : List Nat) : List Entry := A.filter (fun e => decide (e.1 ∉ V))

/-- The places of `A` of a type in `X` and not in `V`. -/
def freshIn (A : List Entry) (V X : List Nat) : List Entry :=
  A.filter (fun e => decide (e.1 ∈ X ∧ e.1 ∉ V))

/-- Places of no type. -/
theorem freshIn_nil (A : List Entry) (V : List Nat) : freshIn A V [] = [] :=
  List.filter_eq_nil_iff.mpr (fun _ _ => by simp)

/-- What one depth of the port returns, in terms of the intermediate
search's places `A` and visited types `V` at that depth. -/
def LevelOK (G : Graph) (n : String) (A : List Entry) (V : List Nat) :
    Option (List Nat × Option (List Nat) × List Scan) → Prop
  | none => 2 ≤ ((fresh A V).flatMap (hits G n)).length
  | some (_, some p, _) => (fresh A V).flatMap (hits G n) = [p]
  | some (vis, none, next) => (fresh A V).flatMap (hits G n) = [] ∧
      Queues next ((fresh A V).flatMap (children G)) ∧ ∀ T, T ∈ vis ↔ T ∈ V ∨ ∃ q, (T, q) ∈ A

/-- Filtering by a disjoint `p || q` is filtering by `p` then by `q`, up to order. -/
theorem filter_perm_split {α} (l : List α) (r p q : α → Bool) (h : ∀ x ∈ l, r x = (p x || q x))
    (hd : ∀ x ∈ l, ¬ (p x = true ∧ q x = true)) :
    (l.filter r).Perm (l.filter p ++ l.filter q) := by
  induction l with
  | nil => simp
  | cons x l ih =>
    have ih := ih (fun y hy => h y (by simp [hy])) (fun y hy => hd y (by simp [hy]))
    have hx := h x (by simp)
    have hdx := hd x (by simp)
    cases hp : p x <;> cases hq : q x <;> simp_all
    exact (List.Perm.cons x ih).trans List.perm_middle.symm

/-- The length of a flatMap whose pieces have one length. -/
theorem length_flatMap_const {α β} (C : List α) (f : α → List β) (k : Nat)
    (h : ∀ e ∈ C, (f e).length = k) : (C.flatMap f).length = C.length * k := by
  induction C with
  | nil => simp
  | cons x C ih =>
    simp only [List.flatMap_cons, List.length_append, List.length_cons, Nat.succ_mul]
    rw [h x (by simp), ih (fun e he => h e (by simp [he]))]
    omega

/-- A list of at most one element that has `x` is `[x]`. -/
theorem eq_singleton_of_mem {α} {l : List α} {x : α} (h : x ∈ l) (hl : l.length ≤ 1) : l = [x] := by
  match l, h, hl with
  | [y], h, _ => simp at h; simp [h]
  | _ :: _ :: _, _, hl => simp at hl

/-- Filtering by a stronger predicate gives a sublist. -/
theorem filter_sublist_of_imp {α} (l : List α) (p q : α → Bool) (h : ∀ x ∈ l, q x = true → p x = true) :
    (l.filter q).Sublist (l.filter p) := by
  induction l with
  | nil => simp
  | cons x l ih =>
    have ih := ih (fun y hy => h y (by simp [hy]))
    cases hq : q x <;> cases hp : p x <;> simp [hq, hp] <;>
      first
      | exact ih
      | exact ih.cons x
      | exact ih.cons_cons x
      | (have := h x (by simp) hq; simp [hp] at this)

/-- flatMap keeps sublists. -/
theorem sublist_flatMap {α β} {l₁ l₂ : List α} (h : l₁.Sublist l₂) (f : α → List β) :
    (l₁.flatMap f).Sublist (l₂.flatMap f) := by
  induction h with
  | slnil => simp
  | cons a _ ih => simpa using ih.trans (List.sublist_append_right (f a) _)
  | cons_cons a _ ih => simpa using ih.append_left (f a)

/-- flatMap by maps that agree on the list. -/
theorem flatMap_congr' {α β} {l : List α} {f g : α → List β} (h : ∀ x ∈ l, f x = g x) :
    l.flatMap f = l.flatMap g := by
  induction l with
  | nil => rfl
  | cons x l ih => simp [h x (by simp), ih (fun y hy => h y (by simp [hy]))]

section Level
variable (G : Graph) (n : String)

/-- One depth of the port (`type.go:1275-1335`), after scanning the entries `done` of a queue that stands for the places `A`, returns what `LevelOK` says. -/
theorem scanLevel_ok (A : List Entry) (V : List Nat) (Q : List Scan) (hQ : Queues Q A) :
    ∀ (rest done : List Scan), Q = done ++ rest → ∀ vis found next,
      (∀ T, T ∈ vis ↔ T ∈ V ∨ T ∈ done.map (·.typ)) →
      (found = none → (freshIn A V (done.map (·.typ))).flatMap (hits G n) = [] ∧
        Queues next ((freshIn A V (done.map (·.typ))).flatMap (children G))) →
      (∀ p, found = some p → (freshIn A V (done.map (·.typ))).flatMap (hits G n) = [p]) →
      LevelOK G n A V (scanLevel G n rest (vis, found, next)) := by
  have hall : ∀ X, (∀ e ∈ A, e.1 ∈ X) → freshIn A V X = fresh A V := fun X hX =>
    List.filter_congr (fun e he => by simp [hX e he])
  have hsub : ∀ X, ((freshIn A V X).flatMap (hits G n)).Sublist ((fresh A V).flatMap (hits G n)) :=
    fun X => sublist_flatMap (filter_sublist_of_imp A _ _ (fun e _ h => by simp at h ⊢; exact h.2)) _
  intro rest
  induction rest with
  | nil =>
    intro done hd vis found next hvis hnone hsome
    simp only [List.append_nil] at hd; rw [hd] at hQ
    have hf := hall (done.map (·.typ)) (fun e he => (hQ.mem e.1).mpr ⟨e.2, he⟩)
    cases found with
    | none =>
      obtain ⟨h1, h2⟩ := hnone rfl
      rw [hf] at h1 h2
      refine ⟨h1, h2, fun T => ?_⟩
      rw [hvis, hQ.mem]
    | some p => have := hsome p rfl; rw [hf] at this; exact this
  | cons s rest ih =>
    intro done hd vis found next hvis hnone hsome
    have hsQ : s ∈ Q := by rw [hd]; simp
    have hnd := hQ.nodup
    rw [hd] at hnd
    have hsdone : s.typ ∉ done.map (·.typ) := by
      simp only [List.map_append, List.map_cons] at hnd
      intro hm
      exact (List.nodup_append.mp hnd).2.2 _ hm _ (by simp) rfl
    have hd' : Q = (done ++ [s]) ++ rest := by rw [hd]; simp
    have hX : ∀ T, T ∈ (done ++ [s]).map (·.typ) ↔ T ∈ done.map (·.typ) ∨ T = s.typ := by simp
    by_cases hv : s.typ ∈ vis
    · -- visited before this depth: skipped
      have hsV : s.typ ∈ V := by
        rcases (hvis _).mp hv with h | h
        · exact h
        · exact absurd h hsdone
      have hsame : freshIn A V ((done ++ [s]).map (·.typ)) = freshIn A V (done.map (·.typ)) :=
        List.filter_congr (fun e _ => by
          simp only [hX]; by_cases he : e.1 = s.typ
          · simp [he, hsV]
          · simp [he])
      simp only [scanLevel, hv, ite_true]
      refine ih (done ++ [s]) hd' vis found next (fun T => ?_) (by rw [hsame]; exact hnone)
        (by rw [hsame]; exact hsome)
      rw [hvis, hX]
      constructor
      · rintro (h | h)
        · exact Or.inl h
        · exact Or.inr (Or.inl h)
      · rintro (h | h | rfl)
        · exact Or.inl h
        · exact Or.inr h
        · exact Or.inl hsV
    · have hsV : s.typ ∉ V := fun h => hv ((hvis _).mpr (Or.inl h))
      let C := A.filter (fun e => e.1 == s.typ)
      have hperm : (freshIn A V ((done ++ [s]).map (·.typ))).Perm
          (freshIn A V (done.map (·.typ)) ++ C) := by
        refine filter_perm_split A _ _ _ (fun e _ => ?_) (fun e _ => ?_)
        · simp only [hX]
          by_cases he : e.1 = s.typ
          · simp [he, hsV]
          · simp [he]
        · simp only [decide_eq_true_eq, beq_iff_eq]
          rintro ⟨⟨h1, _⟩, h2⟩; exact hsdone (h2 ▸ h1)
      have hCt : ∀ e ∈ C, e.1 = s.typ := fun e he => by simpa [C] using (List.mem_filter.mp he).2
      have hCne : C ≠ [] := by
        obtain ⟨q, hq⟩ := (hQ.mem s.typ).mp (List.mem_map.mpr ⟨s, hsQ, rfl⟩)
        intro e
        have : (s.typ, q) ∈ C := List.mem_filter.mpr ⟨hq, by simp⟩
        rw [e] at this; simp at this
      have hCc : 2 ≤ s.count ↔ 2 ≤ C.length := by
        rw [hQ.count s hsQ, cnt, List.countP_eq_length_filter]
      have hC1 : s.count ≤ 1 → C = [(s.typ, s.index)] := fun hc =>
        eq_singleton_of_mem (List.mem_filter.mpr ⟨hQ.path s hsQ hc, by simp⟩) (by omega)
      have hCpos : 1 ≤ C.length := by
        cases hC : C with
        | nil => exact absurd hC hCne
        | cons _ _ => simp
      let ms := named n (fieldsOfType G s.typ) 0
      have hChits : (C.flatMap (hits G n)).length = C.length * ms.length :=
        length_flatMap_const C _ _ (fun e he => by simp [hits, hCt e he, ms])
      have hpermH := (hperm.flatMap_right (hits G n)).trans (by rw [List.flatMap_append])
      have hlenH := hpermH.length_eq
      simp only [List.length_append] at hlenH
      have hleM := (hsub ((done ++ [s]).map (·.typ))).length_le
      have hvis' : ∀ T, T ∈ vis ++ [s.typ] ↔ T ∈ V ∨ T ∈ (done ++ [s]).map (·.typ) := by
        intro T; rw [List.mem_append, hvis, hX]; simp [or_assoc]
      simp only [scanLevel, hv, ite_false]
      cases found with
      | none =>
        obtain ⟨hM, hQn⟩ := hnone rfl
        by_cases hms : ms = []
        · obtain ⟨Q', hs, hq⟩ := scanFields_continue n hms hQn hCne hCc hC1
          rw [hs]
          simp only
          refine ih (done ++ [s]) hd' _ none Q' hvis' (fun _ => ⟨?_, ?_⟩) (fun _ h => by cases h)
          · have : C.flatMap (hits G n) = [] := by
              rw [List.flatMap_eq_nil_iff]; intro e he
              simp [hits, hCt e he]; exact hms
            have hp2 := hpermH; rw [hM, this] at hp2; simpa using hp2
          · refine hq.perm ?_
            rw [flatMap_congr' (f := fun e => kids (fieldsOfType G s.typ) 0 e.2) (g := children G)
              (fun e he => by simp [children, hCt e he]), ← List.flatMap_append]
            exact (hperm.flatMap_right _).symm
        · have hmsl : 1 ≤ ms.length := by
            cases hm : ms with
            | nil => exact absurd hm hms
            | cons _ _ => simp
          by_cases h2 : 2 ≤ s.count ∨ 2 ≤ ms.length
          · have : scanFields n s 0 (fieldsOfType G s.typ) (none, next) = none := by
              rcases h2 with h2 | h2
              · exact scanFields_annihilate n hms (Or.inr (by omega))
              · exact scanFields_two n h2
            rw [this]
            show 2 ≤ _
            have : 2 ≤ C.length * ms.length := by
              rcases h2 with h2 | h2
              · exact Nat.le_trans (by omega) (Nat.mul_le_mul ((hCc).mp h2) hmsl)
              · exact Nat.le_trans (by omega) (Nat.mul_le_mul hCpos h2)
            omega
          · have hc1 : s.count ≤ 1 := by omega
            have hms1 : ms.length = 1 := by omega
            obtain ⟨j, hj⟩ : ∃ j, ms = [j] := by
              match hm : ms, hms1 with
              | [j], _ => exact ⟨j, rfl⟩
            obtain ⟨Q', hs⟩ := scanFields_one n hj hc1 (Q := next)
            rw [hs]
            simp only
            refine ih (done ++ [s]) hd' _ _ Q' hvis' (fun h => by cases h) (fun p hp => ?_)
            simp at hp; subst hp
            have hCh : C.flatMap (hits G n) = [s.index ++ [j]] := by
              rw [hC1 hc1]; simp [hits]; exact hj
            have hp2 := hpermH; rw [hM, hCh] at hp2; simpa using hp2
      | some p =>
        have hM := hsome p rfl
        by_cases hms : ms = []
        · rw [scanFields_found n hms]
          simp only
          refine ih (done ++ [s]) hd' _ (some p) next hvis' (fun h => by cases h) (fun p' hp => ?_)
          simp at hp; subst hp
          have : C.flatMap (hits G n) = [] := by
            rw [List.flatMap_eq_nil_iff]; intro e he
            simp [hits, hCt e he]; exact hms
          have hp2 := hpermH; rw [hM, this] at hp2; simpa using hp2
        · rw [scanFields_annihilate n hms (Or.inl rfl)]
          show 2 ≤ _
          have hmsl : 1 ≤ ms.length := by
            cases hm : ms with
            | nil => exact absurd hm hms
            | cons _ _ => simp
          have : 1 ≤ C.length * ms.length := Nat.le_trans (by omega) (Nat.mul_le_mul hCpos hmsl)
          rw [hM, List.length_singleton] at hlenH
          omega

end Level

section Search
variable (G : Graph) (t0 : Nat) (n : String)

/-- The searched places, by `fresh`. -/
theorem P_eq_fresh (d : Nat) : P G t0 d = fresh (A G t0 d) (V G t0 d) := rfl

/-- Once no place is reached, none is reached deeper. -/
theorem A_nil {d : Nat} (h : A G t0 d = []) : ∀ k, A G t0 (d + k) = [] := by
  intro k
  induction k with
  | zero => exact h
  | succ k ih =>
    rw [← Nat.add_assoc, A_succ, P_eq_fresh, ih]; rfl

/-- Once no place is reached, no field is found deeper. -/
theorem M_nil_of_A {d : Nat} (h : A G t0 d = []) {j : Nat} (hj : d ≤ j) : M G t0 n j = [] := by
  obtain ⟨k, rfl⟩ := Nat.exists_eq_add_of_le hj
  simp [M, P_eq_fresh, A_nil G t0 h k, fresh]

/-- The port's search from depth `d` (`type.go:1266-1339`) finds `p` iff the intermediate search finds only `p` at the first depth from `d` with a field, within the fuel. -/
theorem search_iff (fuel d : Nat) (vis : List Nat) (Q : List Scan)
    (hQ : Queues Q (A G t0 d)) (hv : ∀ T, T ∈ vis ↔ T ∈ V G t0 d) (p : List Nat) :
    search G n fuel vis Q = some p ↔
      ∃ m, d ≤ m ∧ m < d + fuel ∧ M G t0 n m = [p] ∧ ∀ j, d ≤ j → j < m → M G t0 n j = [] := by
  induction fuel generalizing d vis Q with
  | zero => simp [search]; intro m h1 h2; omega
  | succ fuel ih =>
    simp only [search]
    by_cases hQe : Q.isEmpty = true
    · have hA : A G t0 d = [] := by
        cases hA : A G t0 d with
        | nil => rfl
        | cons e _ =>
          have := (hQ.mem e.1).mpr ⟨e.2, by rw [hA]; simp⟩
          simp at hQe; subst hQe; simp at this
      simp only [hQe, ite_true]
      constructor
      · intro h; cases h
      · rintro ⟨m, hm, _, hM, _⟩
        rw [M_nil_of_A G t0 n hA hm] at hM; cases hM
    · have hQf : Q.isEmpty = false := by simpa using hQe
      simp only [hQf, Bool.false_eq_true, ite_false]
      have hok := scanLevel_ok G n (A G t0 d) (V G t0 d) Q hQ Q [] (by simp) vis none []
        (fun T => by simp [hv]) (fun _ => by rw [List.map_nil, freshIn_nil]; exact ⟨rfl, Queues.nil⟩) (fun _ h => by cases h)
      revert hok
      cases scanLevel G n Q (vis, none, []) with
      | none =>
        intro hok
        simp only [LevelOK, ← P_eq_fresh] at hok
        simp only [reduceCtorEq, false_iff]
        rintro ⟨m, hm1, _, hM, hpre⟩
        by_cases hmd : m = d
        · subst hmd; rw [M] at hM; rw [hM] at hok; simp at hok
        · have := hpre d (Nat.le_refl _) (by omega); rw [M] at this; rw [this] at hok; simp at hok
      | some r =>
        obtain ⟨vis', found, next⟩ := r
        cases found with
        | some p' =>
          intro hok
          simp only [LevelOK, ← P_eq_fresh] at hok
          simp only [Option.some.injEq]
          constructor
          · rintro rfl; exact ⟨d, Nat.le_refl _, by omega, hok, fun j h1 h2 => by omega⟩
          · rintro ⟨m, hm1, _, hM, hpre⟩
            by_cases hmd : m = d
            · subst hmd; rw [M] at hM; rw [hM] at hok; simpa using hok.symm
            · have := hpre d (Nat.le_refl _) (by omega); rw [M] at this; rw [this] at hok; cases hok
        | none =>
          intro hok
          simp only [LevelOK, ← P_eq_fresh] at hok
          obtain ⟨hM, hq, hv'⟩ := hok
          have hv2 : ∀ T, T ∈ vis' ↔ T ∈ V G t0 (d + 1) := by
            intro T
            rw [hv', V_succ, List.mem_append]
            constructor
            · rintro (h | ⟨q, hq⟩)
              · exact Or.inl h
              · by_cases hT : T ∈ V G t0 d
                · exact Or.inl hT
                · exact Or.inr (List.mem_map.mpr ⟨(T, q), (mem_P G t0).mpr ⟨hq, hT⟩, rfl⟩)
            · rintro (h | h)
              · exact Or.inl h
              · obtain ⟨⟨T', q⟩, he, rfl⟩ := List.mem_map.mp h
                exact Or.inr ⟨q, ((mem_P G t0).mp he).1⟩
          rw [ih (d + 1) vis' next (by rw [A_succ]; exact hq) hv2]
          constructor
          · rintro ⟨m, hm1, hm2, hMm, hpre⟩
            refine ⟨m, by omega, by omega, hMm, fun j h1 h2 => ?_⟩
            by_cases hjd : j = d
            · subst hjd; exact hM
            · exact hpre j (by omega) h2
          · rintro ⟨m, hm1, hm2, hMm, hpre⟩
            have hmd : m ≠ d := by rintro rfl; rw [M] at hMm; rw [hMm] at hM; cases hM
            exact ⟨m, by omega, by omega, hMm, fun j h1 h2 => hpre j (by omega) h2⟩

/-! ### The fuel is enough -/

/-- Every embedded struct is some field's target. -/
theorem kids_target {fs : List Field} {i : Nat} {q : List Nat} {e : Entry} (h : e ∈ kids fs i q) :
    ∃ m, (m, some e.1) ∈ fs := by
  induction fs generalizing i with
  | nil => simp [kids] at h
  | cons f fs ih =>
    obtain ⟨m, t⟩ := f
    cases t with
    | none =>
      obtain ⟨m', h'⟩ := ih (by simpa [kids] using h)
      exact ⟨m', by simp [h']⟩
    | some u =>
      simp only [kids, List.mem_cons] at h
      rcases h with rfl | h
      · exact ⟨m, by simp⟩
      · obtain ⟨m', h'⟩ := ih h
        exact ⟨m', by simp [h']⟩

/-- A field's target is among `typesOf`. -/
theorem target_in_types {T u : Nat} {m : String} (h : (m, some u) ∈ fieldsOfType G T) :
    u ∈ typesOf G t0 := by
  unfold fieldsOfType at h
  rw [List.getD_eq_getElem?_getD] at h
  cases hg : G[T]? with
  | none => rw [hg] at h; simp at h
  | some fs =>
    rw [hg] at h
    simp only [Option.getD_some] at h
    have hfs : fs ∈ G := List.mem_of_getElem? hg
    simp only [typesOf, List.mem_cons, List.mem_flatMap, List.mem_filterMap]
    exact Or.inr ⟨fs, hfs, ⟨(m, some u), h, rfl⟩⟩

/-- Every reached type is among `typesOf`. -/
theorem types_A (d : Nat) : ∀ e ∈ A G t0 d, e.1 ∈ typesOf G t0 := by
  induction d with
  | zero => intro e he; simp [A, abs] at he; subst he; simp [typesOf]
  | succ d _ =>
    intro e he
    rw [A_succ] at he
    obtain ⟨e0, _, he⟩ := List.mem_flatMap.mp he
    obtain ⟨m, hm⟩ := kids_target he
    exact target_in_types G t0 hm

/-- How many reachable types are not visited before depth `d`. -/
def unvisited (d : Nat) : Nat := ((typesOf G t0).filter (fun T => decide (T ∉ V G t0 d))).length

/-- Filtering by a stronger predicate that drops one more element is shorter. -/
theorem filter_length_lt {α} (l : List α) (p q : α → Bool) (h : ∀ x ∈ l, q x = true → p x = true)
    (hx : ∃ x ∈ l, p x = true ∧ q x = false) : (l.filter q).length < (l.filter p).length := by
  induction l with
  | nil => simp at hx
  | cons y l ih =>
    have hle := (filter_sublist_of_imp l p q (fun z hz => h z (by simp [hz]))).length_le
    obtain ⟨x, hxl, hpx, hqx⟩ := hx
    rcases List.mem_cons.mp hxl with rfl | hxl
    · simp [hpx, hqx]; omega
    · have := ih (fun z hz => h z (by simp [hz])) ⟨x, hxl, hpx, hqx⟩
      cases hq : q y <;> cases hp : p y <;> simp [hq, hp] <;> try omega
      have := h y (by simp) hq; simp [hp] at this

/-- A depth that searches anything visits a new type. -/
theorem unvisited_lt {d : Nat} (h : P G t0 d ≠ []) : unvisited G t0 (d + 1) < unvisited G t0 d := by
  obtain ⟨e, he⟩ : ∃ e, e ∈ P G t0 d := by
    cases hP : P G t0 d with
    | nil => exact absurd hP h
    | cons e _ => exact ⟨e, by simp⟩
  have ⟨heA, heV⟩ := (mem_P G t0).mp he
  unfold unvisited
  refine filter_length_lt _ _ _ (fun T _ hT => ?_) ⟨e.1, types_A G t0 d e heA, by simpa using heV, ?_⟩
  · simp only [decide_eq_true_eq] at hT ⊢
    exact fun hv => hT (V_mono G t0 (Nat.le_succ d) hv)
  · simp only [decide_eq_false_iff_not, Decidable.not_not]
    rw [V_succ]; exact List.mem_append_right _ (List.mem_map.mpr ⟨e, he, rfl⟩)

/-- A depth that searches anything follows depths that did. -/
theorem P_ne_of_le {m : Nat} (h : P G t0 m ≠ []) {j : Nat} (hj : j ≤ m) : P G t0 j ≠ [] := by
  intro hP
  have hA : A G t0 (j + 1) = [] := by rw [A_succ, hP]; rfl
  obtain ⟨k, rfl⟩ := Nat.exists_eq_add_of_le hj
  cases k with
  | zero => exact h hP
  | succ k =>
    have := A_nil G t0 hA k
    apply h
    rw [P_eq_fresh, show j + (k + 1) = j + 1 + k by omega, this]; rfl

/-- A depth that searches anything is shallower than the number of types. -/
theorem depth_lt {m : Nat} (h : P G t0 m ≠ []) : m < (typesOf G t0).length := by
  have key : ∀ j, j ≤ m + 1 → unvisited G t0 j + j ≤ unvisited G t0 0 := by
    intro j
    induction j with
    | zero => intro _; simp
    | succ j ih =>
      intro hj
      have := unvisited_lt G t0 (P_ne_of_le G t0 h (j := j) (by omega))
      have := ih (by omega)
      omega
  have h1 := key (m + 1) (Nat.le_refl _)
  have h2 : unvisited G t0 0 ≤ (typesOf G t0).length := List.length_filter_le _ _
  omega

/-- (K) The port of reflect's `FieldByName` returns the index `p` iff `p`
is the only path to a field called `n` at the shallowest depth that has
any. Paths are counted with multiplicity: a struct reached along two paths
at one depth puts each of its fields there twice, so none of them is
unique. reflect's `visited` (a struct searched at a shallower depth is
skipped) needs no caveat: it changes nothing the result depends on. The
one gap to reflect is `FieldByName`'s top-level fast path, on structs Go
rejects (see `fieldByName`). -/
theorem fieldByName_spec (G : Graph) (t0 : Nat) (n : String) (p : List Nat) :
    fieldByName G t0 n = some p ↔
      ∃ m, foundAt G t0 n m = [p] ∧ ∀ j < m, foundAt G t0 n j = [] := by
  unfold fieldByName
  have hQ : Queues [⟨t0, [], 1⟩] (A G t0 0) :=
    ⟨by simp, fun T => by simp [A, abs], fun s hs => by simp at hs; subst hs; simp [cnt, A, abs],
      fun s hs _ => by simp at hs; subst hs; simp [A, abs]⟩
  rw [search_iff G t0 n _ 0 [] _ hQ (fun T => by simp [V, abs]) p]
  constructor
  · rintro ⟨m, _, _, hM, hpre⟩
    have hpre' : ∀ j < m, M G t0 n j = [] := fun j hj => hpre j (Nat.zero_le _) hj
    exact ⟨m, by rw [foundAt_eq_M G t0 n hpre']; exact hM, (prefix_iff G t0 n m).mpr hpre'⟩
  · rintro ⟨m, hF, hpre⟩
    have hpre' := (prefix_iff G t0 n m).mp hpre
    have hM : M G t0 n m = [p] := by rw [← foundAt_eq_M G t0 n hpre']; exact hF
    have hP : P G t0 m ≠ [] := by intro h; rw [M, h] at hM; cases hM
    exact ⟨m, Nat.zero_le _, by have := depth_lt G t0 hP; omega, hM, fun j _ hj => hpre' j hj⟩

end Search
end LaravelGoLint.Fields

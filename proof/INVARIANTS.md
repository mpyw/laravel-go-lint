# Invariants

This file lists every invariant the analyzers rely on, with how each is checked.
The rows start from an independent enumeration that did not read `proof/`.
They are updated to the code on `main`, and grouped by family.

## Status key

| Status | Meaning |
| --- | --- |
| Lean | A theorem in `proof/LaravelGoLint` states it. The model is a port, tied to Go by reading only. |
| Lean + diff | A theorem states it, and a `leanmodel` test compares the port with the Go code. The model program is `proof/Main.lean`. |
| Oracle | The real framework checks it. Either `testdata/oracle` matches every want comment in full against the framework's panic, or `TestReaderAgreesWithTheFramework` (build tag `schemaoracle`) compares the Reader with the framework on random struct types. |
| Test | Only an `analysistest` fixture checks it. |
| Out of scope | Not checkable here, for the reason given. |
| Open | Nothing checks it. The row says what would. |

A row's evidence column names every check that applies. The status is the strongest one.
Fixture paths are under `testdata/`.

> [!NOTE]
> `relation.go:190-205` is `OrderUnsure`.
> The oracle doesn't run it, so its cases are checked by `analysistest` only.
> The tag triggers for `Cyclic`, `cyclicEmbeds`, `Loop`, `LoopPart`, `EmbedMemberRole`, `NoKeyRow`, and `UnnamedScope` are empty, for the same reason.

## Counts

| Status | Rows |
| --- | --- |
| Lean | 15 |
| Lean + diff | 10 |
| Oracle | 56 |
| Test | 13 |
| Out of scope | 1 |
| Open | 23 |
| Total | 118 |

This command recounts them. It skips the violations table.

```bash
awk -F'|' '/^\| [ABCDEFGHINS][0-9]/ {gsub(/^ +| +$/, "", $4); print $4}' proof/INVARIANTS.md | sort | uniq -c
```

## How the links chain

Each link checks one step from the framework to a report.

1. **Lean proves the model.** A theorem shows that a port of the analyzer agrees with a port of the framework. Some prove a property instead, such as strict progress. `proof/verify.sh` builds every file and fails when a theorem in `proof/Axioms.lean` rests on an axiom beyond Lean's standard three.
2. **Diff tests tie the model to Go.** `internal/check/lean_test.go` and `internal/schema/lean_test.go` send thousands of generated inputs to `proof/Main.lean` and to the Go function. Any difference fails the test.
3. **The oracle ties Go to the framework.** `testdata/oracle` runs each fixture case against `go.laravel.com`. A case with a want comment must panic with a message the comment matches in full. A case without one must not panic with the framework's own message. `internal/schema/oracle_test.go` does the same for schema reading on random types.
4. **Controls show each check can fail.** `scripts/controls.sh` seeds a known bug, runs the check, and fails if the check still passes.

> [!IMPORTANT]
> A Lean row without a diff test is tied to Go by reading.
> Path, Column, Table, Check, Call, Monotone, the aggregate half of Tag, and the walk in Fix have no diff test.
> For those, the oracle fixtures named in the row are the only run-time link to the framework.

## Global contract

| id | statement | status | evidence |
| --- | --- | --- | --- |
| S0 | Each diagnostic is the framework's first panic for some run of the call, or for some use of the type, in the framework's words. When unsure, the analyzer stays silent. | Oracle | `TestFrameworkPanicsExactlyWhereTheAnalyzersReport`, `TestFrameworkPanicsOnExactlyTheTagsReported`, `TestReaderAgreesWithTheFramework` |

## A. Columns

| id | statement | status | evidence |
| --- | --- | --- | --- |
| A1 | The Reader's columns equal `db.Fields(t)`'s, in order, when `db.Fields` doesn't panic. | Oracle | `TestReaderAgreesWithTheFramework` compares the columns. `column.go:30` lists User's columns in full. |
| A2 | A field with db tag name `-`, or with any model tag, `model:"join"` included, has no column. | Oracle | The random oracle writes `db:"-"`. `column.go:30` (User's model-tagged fields). `column.go:83` (BoxRole's join field). |
| A3 | An anonymous struct field with an empty db tag name is flattened one level deeper when it is exported or not a pointer. | Oracle | The random oracle embeds exported `E` and unexported `e` types, by value and by pointer. |
| A3b | An anonymous `time.Time` is not flattened. An anonymous field tagged `db:",embed"` is flattened, with no prefix. | Open | The random oracle never embeds `time.Time` or tags an anonymous field. A generator case for each would verify it. |
| A4 | An unexported field that A3 doesn't flatten has no column and no Issue. | Oracle | The random oracle embeds `*eN`. |
| A4b | A4 holds for an unexported field tagged `db:",embed"`. | Open | No fixture or generated type has one. A tag fixture would verify it. |
| A5 | A column is named by its db tag, else by `str.Snake` of the field name. | Oracle | The random oracle uses `HTTPCode`, `CreatedAt`, `UserID`, `UserId`, and db tags. |
| A6 | A `db:",embed"` field that isn't a struct, or is `time.Time`, gives one Issue in the framework's words. The owner is the struct being walked. | Oracle | `tag.go:158`, `:258`, `:290`, `:310`. The random oracle tags `int64`, `string`, `time.Time`, and `*int64` fields. |
| A7 | A `db:",embed"` struct field adds `name_c` for each deduplicated column `c`, at the outer field's depth. | Oracle | The random oracle's `BoxEn` fields. Control "embed columns lose their prefix". |
| A8 | Each column's index path equals the framework's `Field.Index`. | Open | No test compares indices. The key check uses the ID column's index only. Comparing `Index` in the random oracle would verify it. |
| A9 | `dedupeColumns` keeps what `db.fieldsOf` keeps: per name, the shallowest field, and the first of those. | Lean + diff | `Fields.fieldsOf_eq_dedupeColumns`, `Fields.dedupe_min`, `Fields.dedupe_first`. `TestDedupeColumnsAgreesWithLean`. Controls "dedupe keeps the deeper column" and "dedupe keeps a later column as deep". |
| A10 | `dedupeColumns` keeps one column per name, in first-occurrence order, each an input column. | Lean + diff | `Fields.dedupe_nodup`, `Fields.dedupe_order`, `Fields.dedupe_names_iff`, `Fields.dedupe_sub`. `TestDedupeColumnsAgreesWithLean`. |
| A10b | `dedupeColumns` is idempotent. | Open | No theorem states it. A Lean lemma `dedupeColumns (dedupeColumns cs) = dedupeColumns cs` would verify it. |
| A11 | Column Issues come in field order, so the first is the first panic of `db.Fields`. | Oracle | `TestReaderAgreesWithTheFramework` requires the Reader's first message to be the panic. |
| A12 | Reading columns and embeds ends on every type, a struct that reaches itself included. | Test | `models.go:161` Node, built only at `column.go:100`. `tag.go:263-285` Cyclic, cyclicEmbeds, Loop. The framework overflows its stack on these, so the oracle can't run them. |
| A13 | The model has its key when `FieldByName("ID")` finds a field and a kept column has its index. | Oracle | The random oracle's "model: a model's key" outcome. `column.go:91` Diamond, `column.go:92` NoID. |
| A14 | `columnFieldByName` is reflect's `FieldByName`: the one path to the name at the shallowest depth, with paths counted with multiplicity. | Lean + diff | `Fields.fieldByName_spec`, `Fields.diamond_no_key`. `TestFieldByNameAgreesWithLean`. Controls "a struct reached twice keeps its key" and "a struct queued twice at one depth still counts once". |
| A15 | `firstColumnOf(T)` is `db.Fields(T)[0].Column`, or `""` when T has no columns. | Oracle | `column.go:31` (`address_street`), `:87` (`total_amount`), `:103` (Bare, no report). |

## B. Embeds, join rows, tables, read order

| id | statement | status | evidence |
| --- | --- | --- | --- |
| B1 | `embedsOf` lists each `db:",embed"` field, in field order, with column `cmp.Or(tag, Snake(name))`. | Oracle | `column.go:31`, `:32`, `:57`, `:87`. |
| B1b | `embedsOf` recurses through anonymous structs and unexported pointers, and doesn't skip `db:"-"` or model-tagged fields. | Open | No fixture has an embed inside an anonymous struct. A column fixture with one would verify it. |
| B2 | `HasEmbed` and `EmbedFirst` take the first embed of a column. | Open | No fixture has two embeds with one column. |
| B3 | The embed operator message suggests `column_first`. | Oracle | `column.go:31`, `:87`. |
| B4 | A type holds a join row iff a field's model tag is exactly `join`. | Oracle | `column.go:76`, `:94`, `:95`. |
| B5 | A join row of two fields, an exported embedded struct and a struct tagged `model:"join"`, is read as a join row. | Oracle | `column.go:83` (BoxRole), `:95` (UserRole). |
| B5b | A join row of another shape gets the framework's shape message. | Open | No fixture has a malformed join row. A three-field join row in `column.go` would verify it. |
| B6 | A join row takes the embedded model's name and relationships. Its columns leave out the join field. | Oracle | `column.go:83` (`Box[int]`, columns `id, name, value`). `relation.go:64`. |
| B7 | The default table is `str.Plural(str.Snake(name))`, with reflect's name, the embedded model's for a join row. | Oracle | `column.go:33`, `:36`, `:83` (`box_ints`). `Table.sound` takes `plural` as a parameter. |
| B8 | `TableName` overrides the table iff `*T` has `TableName() string`, with the predeclared `string`. | Oracle | `column.go:37-39` (Land). `column.go:85-86` (Widget's `tableName` result is ignored). Method sets are outside the Lean model. |
| B9 | With an override, the table is the constant the tables fact read, else unknown. It is never a guess. | Lean | `Table.sound`, `Table.known_iff`, `Table.completeWhere`. `column.go:36-39`. |
| B10 | The tables fact records a method whose body is one `return <constant string>`. | Test | Land and Routed in `models.go`, through `column.go:37-39` and `:108-109`. AST rules are outside the Lean model. |
| B11 | The Reader follows `readSchema`'s steps in order. These are pointer, non-struct, join row shape and columns, hooks, embeds, `db.Fields`, key tag, missing key, `RouteKeyName`, and relationships. | Oracle | `TestReaderAgreesWithTheFramework` (first problem). `column.go:90-108`. `tag.go:290-303`. |
| B12 | The kind in the non-struct message is reflect's for `int`, `byte` (`uint8`), and `unsafe.Pointer`. | Oracle | `column.go:93`, `:96`, `:97`. |
| B12b | B12 holds for slices, maps, chans, funcs, interfaces, and pointers to non-structs. | Open | No fixture. `Query[[]int]()` and similar cases in `column.go` would verify it. |
| B13 | Column Issues come before the missing key. | Oracle | `tag.go:290` NoKeyEmbed. |
| B14 | `Read` returns nil for an instance and for a type that holds a type parameter. | Test | `relation.go:136-152`, `column.go:81`, `tag.go:351`. `Table.generic_none` models the nil. |
| B14b | `Read` returns one cached `*Model` per type. | Open | No test. Reading a type twice and comparing pointers would verify it. |
| B15 | `HasTypeParam` ends, and finds a type parameter through type arguments, fields, pointers, slices, arrays, and maps. | Test | `relation.go:141` (field `*T`), `tag.go:351`. |
| B16 | No name is checked on a model with a Problem, Issues, or Opaque set. | Test | `column.go:90-108`: no column report follows a model problem. |
| B17 | A join row's `Model` is the embedded struct type. Otherwise `Model` is the type. | Test | `column.go:82-83`, `relation.go:64`. |

## C. Relationship tags and aggregates

| id | statement | status | evidence |
| --- | --- | --- | --- |
| C1 | `relationTagOptions` lists the framework's options per kind, in order. | Lean + diff | `Tag.takes`. `TestRelationTagOptionTablesAgreeWithLean`. Control "has_one loses of_many". `tag.go:84` lists has_many's options. |
| C2 | `aggregateKinds` equals the framework's table. | Open | Equal by reading (`aggregate.go:22`, framework `relation.go:64`). `Tag.aggregateKinds` is a third copy, and no test compares the three. |
| C3 | `count` is an aggregate. `fn=target`, with `fn` another `aggregateKinds` key, is an aggregate split at the first dot. Anything else is a relationship. | Lean | `Tag.tagged_same`. `tag.go:122`, `:135`, `:141`, `:147`. |
| C4 | A relationship's first problem is the framework's. The order is related type, each option, a missing name, then through's two parts. | Lean + diff | `Tag.same_problem`. `TestRelationTagOptionsAgreeWithLean`. Control "an option may have an empty value". `tag.go:84-111`. |
| C5 | The related type fits the kind. morph_to takes an interface, one kinds a pointer to a struct, many kinds a slice of structs. Kinds without a join table reject a join row. | Oracle | `tag.go:69`, `:74`, `:79`, `:116`, `:322-346`. |
| C6 | A repeated option keeps its last value. | Lean + diff | `Tag.option_final`, `Tag.option_untaken`. `TestRelationTagOptionsAgreeWithLean`. `tag.go:248`. |
| C7 | A relationship's name is `str.Snake` of the field name. | Oracle | `relation.go:39`, `relation.go:109-110`. |
| C8 | Aggregates are checked after every relationship, in field order, with the framework's checks and words. | Lean | `Tag.aggregate_same`, `Tag.aggregates_same`, `Tag.relationsOf_first`. `tag.go:122`, `:130`, `:135`, `:141`. |
| C9 | count takes an integer other than `uintptr`. sum takes a number, avg a float, exists a bool, min and max anything, after one pointer. | Lean | `Tag.fits_same`. `tag.go:147`, `:153`. |
| C10 | An aggregate of a broken relationship gives no Issue. | Lean | `Tag.broken_skipped`, `Tag.reported_stable`, `Tag.broken_would_be_wrong`. `tag.go:242`. |
| C11 | A lookup by name finds the last relationship of the name, as `relationByName` does. | Oracle | `relation.go:109-110` (Twin), `relation.go:44` (Dup). `Path.find` models it. |
| C12 | A relationship field has at most one Issue, and `Relations` leaves out a field with one. | Test | Each `tag.go` field has one want, and `analysistest` fails on an extra diagnostic. |
| C13 | `OfManyColumn` is the column of `max:` or `min:`, else `""`. | Oracle | `tag.go:237`, `:450`. |

## D. The calls table

| id | statement | status | evidence |
| --- | --- | --- | --- |
| D1 | Each `Arg.Index` is the parameter's index in the framework's signature. | Open | Fixtures exercise some functions only. A test that type-checks `go.laravel.com/model` and checks each Spec against its signature would verify it. |
| D2 | Each role checks a name as the framework's function does. | Oracle | `relation.go:38-55`, `column.go:28-67`, `column.go:150-155`. |
| D3 | `Shape` matches the parameter type: Variadic on `...string`, List on `[]string`, Keys on `db.Values`. | Open | The test D1 names would verify it. |
| D4 | `NotMorphTo` marks the functions that panic on morph_to, HasCount and WhereHasCount included. | Oracle | `relation.go:72`, `:106`, `:132`, `:164`, `:168`, `:170`. |
| D5 | `JoinTable` marks the join table writes, and the message names the function. | Oracle | `relation.go:86`, `:87`, `:109`. Only Attach and Sync have fixtures. |
| D6 | WhereBelongsTo and OrWhereBelongsTo use the method message. Associate and Associated use the function message. | Oracle | `relation.go:91-105`, `:110`, `:159-160`. |
| D7 | `SameModel` marks the functions that call `checkRelated`, with `said(name)` in the message. | Oracle | `relation.go:62`, `:66-68`, `:71`, `:131`, `:171`. |
| D8 | `ExactModel` marks Relate, CreateRelated, and CreateManyRelated. | Oracle | `relation.go:76`. Only CreateRelated has a fixture. |
| D9 | `Parent > 0` implies `Want == Parent`. `Operator > 0` points at a WhereColumn argument. | Open | No test asserts it. A unit test over the tables would verify it. |
| D10 | A spec with RelatedColumn or AggregateColumn has one relation argument. AggregateColumn appears iff `Aggregate` is sum, avg, min, or max. | Open | The unit test D9 names would verify it. |
| D11 | `calls.Of` finds the origin function, shifts arguments for a method expression, and reads T and R. | Oracle | `column.go:88-89` (method expressions). go/types is outside the Lean model. |
| D12 | Method specs come only from Builder, UniqueRule, and ExistsRule. | Open | The unit test D9 names would verify it. |

## E. The call checks

| id | statement | status | evidence |
| --- | --- | --- | --- |
| E1 | The analyzer is silent on an unknown or generic T, a non-constant string, a variadic call with `...`, and a list that isn't a literal. | Test | `relation.go:46-47`, `:129`, `:136-152`. `column.go:35`. |
| E2 | Names are checked only on a Usable T. A function that reads T stops at T's problem. | Oracle | `column.go:90-97`, `:105-108`, `:117-131`. |
| E3 | `modelProblem` gives the framework's words for a join row in Unique and Exists, the Query family, and the writes. | Oracle | `column.go:76`, `:94-95`, `:117-131`. |
| E4 | A dotted path is reported iff the framework panics on it, when every model on the path is readable. | Lean | `Path.sound`, `Path.complete`, `Path.agree`, `Fix.walkFrom_silent_iff`. `relation.go:39-45`, `:49`, `:172-173`. |
| E5 | `relation()` returns nil iff it reported, or a hop model is unknown or not Usable. | Test | `relation.go:38-49`. |
| E6 | `kind` and `aggregate` run only for a relationship that was found, so each report names a mistake of its own. | Lean | `Check.genuine`, `Check.guard_needed`, `Check.reportedStrict_reported`. `relation.go:125-135`. |
| E7 | `kind()` gives the framework's words for NotMorphTo, JoinTable, Parent, and Child. | Oracle | `relation.go:72`, `:77-79`, `:86-87`, `:91`, `:96`, `:101`, `:106`, `:110`. |
| E8 | CreateRelated's belongs_to report needs a Usable related model and a known R that matches. | Oracle | `relation.go:77`. `relation.go:199-200` are analysistest only. |
| E9 | `aggregate()` needs a field with the exact function and column. A non-constant column is silent. | Oracle | `relation.go:125-135`. |
| E10 | For SameModel, a morph_to needs `*R` to implement the interface. Otherwise R's model must equal the relation's. An R with Issues is silent. | Oracle | `relation.go:62-71`. `relation.go:201` is analysistest only. Implements is outside the Lean model. |
| E11 | The function form of `parent()` peels one pointer. morph_to needs Implements, belongs_to needs identity. | Oracle | `relation.go:89-95`. |
| E12 | The method form of `parent()` checks the pointer before the kind. | Oracle | `relation.go:98-105`, `:159-161`. |
| E13 | A column is cut at `->`, trimmed, and split at the first `.`. A qualified name is checked only against the known model table. | Lean | `Column.soundName`, `Column.completeName`, `Column.soundWhere`, `Column.completeWhere`, `Table.soundWhere`, `Table.completeWhere`. `column.go:33-41`. |
| E14 | WhereColumn checks the embed, then a constant operator other than `=`. An embed with no columns is silent. | Oracle | `column.go:31`, `:87`, `:103`. |
| E15 | Write and create columns accept an exact embed. A value of the wrong type for an embed is reported first and stops the call. | Oracle | `column.go:57-67`, `:133-142`. |
| E16 | The column message is the framework's, with the name it looked up. | Oracle | Every column want, matched in full. |
| E17 | A related or aggregate column is checked only on a found, known relationship that isn't morph_to, with a Usable model. An aggregate column also needs the field. | Oracle | `column.go:49-52`, `:154-155`. `relation.go:129`, `:134-135`. |
| E18 | `countOperators` equals the keys of the framework's `counts`. | Open | Equal by reading (`check.go:659`, framework `relation.go:948`). Fixtures cover `>=`, `!=`, `like`, and `=>` only. |
| E19 | Every reported check fails in the framework. The first report is the framework's panic when the analyzer decides each earlier check. | Lean | `Call.sound`, `Call.each_reported_fails`, `Check.sound`, `Check.genuine`, `Check.first_report`, `Check.head_reports`. The oracle requires each case's panic to match one of its wants. |
| E20 | modelcolumn and modelrelation report disjoint diagnostics. | Test | Each analysistest package runs one analyzer, and an extra diagnostic fails it. |
| E21 | Knowing more never takes a report back. | Lean | `Monotone.analyze_mono`, `Monotone.analyzeWhere_mono`, `Monotone.analyzeWhere_mono_table`. `relation.go:199`. |
| E22 | Adding a column or relationship never adds a "no column" or "no relationship" report. | Open | No theorem. A lemma over `Column.analyzeName` and `Path.analyze` would verify it. |
| E23 | Messages name the model by reflect's name, the embedded model's for a join row. | Oracle | `column.go:83` (`Box[int]`), and every `User has no column` want. |

## F. Suggestions and -fix

| id | statement | status | evidence |
| --- | --- | --- | --- |
| F1 | `distance` is the OSA distance by rune. It is 0 iff the names are equal, symmetric, bounded by the length difference and the longer length, and a swap costs 1. | Lean + diff | `Name.distance_eq_zero_iff`, `Name.distance_comm`, `Name.distance_ge_diff`, `Name.distance_le_max`, `Name.distance_transpose`. `TestDistanceAgreesWithLean`. Controls "a transposition costs 2" and "the Lean model's transposition costs 2". |
| F2 | `nearest` gives `""` or a name strictly closer than every other, within `max(1, runes/3)`. | Lean + diff | `Name.nearest_mem`, `Name.nearest_ne_empty`, `Name.nearest_close`, `Name.nearest_unique_best`, `Name.nearest_complete`. `TestNearestAgreesWithLean`. Control "ties pick the first name". |
| F3 | The suggestion is never the missing name. | Lean | `Name.nearest_not_missing`. |
| F4 | A fix replaces exactly the string literal with the quoted fixed name. | Open | No test checks `SuggestedFixes`. `analysistest.RunWithSuggestedFixes` with golden files would verify it. |
| F5 | A path fix changes only the missing segment. The walk then gets past it, and `-fix` ends within as many rounds as the path has segments. | Lean | `Fix.fix_past`, `Fix.fix_prefix`, `Fix.fix_strict`, `Fix.fix_not_morph_to`, `Fix.fix_no_earlier_morphPast`, `Fix.converges`, `Fix.converges_nearest`, `Fix.morphPast_no_fix`. |
| F5b | The fix candidates give each name once, and before the last segment leave out a name whose lookup finds a morph_to. | Lean + diff | `Fix.mem_fixable`, `Fix.fixable_nodup`, `Fix.fixable_morph_to_last_only`. `TestFixableAgreesWithLean`. Control "a fix candidate is judged by its own kind". `relation.go:44`, `:172-173`. |
| F6 | After a column fix, the model has the column. | Lean | `Name.nearest_mem`: the suggestion is one of the columns. |
| F6b | A column fix is offered only when the literal is the name that was checked. | Open | No fix test. The golden test F4 names would verify it. |
| F7 | No candidate reaches `nearest` twice. Columns are deduplicated, and `fixable` gives each name once. | Lean + diff | `Fields.dedupe_nodup`, `Fix.fixable_nodup`. `TestDedupeColumnsAgreesWithLean`, `TestFixableAgreesWithLean`. This replaces the audit's tie quirk. |
| F8 | The suggestion follows the framework's message, so the message stays the framework's. | Oracle | `readWants` drops "did you mean" and matches the rest in full. |

## G. Type text

| id | statement | status | evidence |
| --- | --- | --- | --- |
| G1 | `TypeString` writes a type as reflect's `String` does. A type it can't spell leaves the model Opaque. | Oracle | `tag.go:258`, `:302`, `:322`, `:327`, `:332`, `:337`, `:346`. `column.go:96-97`. reflect is outside the Lean model. |
| G2 | Untyped nil prints `<nil>`. | Oracle | `relation.go:105`, `column.go:134`. |
| G3 | `any` prints `interface {}`. | Oracle | `tag.go:258`. `type.go` now writes types itself, so the audit's whole-word rewrite is gone. |

## H. modeltag

| id | statement | status | evidence |
| --- | --- | --- | --- |
| H1 | modeltag checks a non-generic struct with a model or db tag. It reports each Issue once, at the tag, in the declaring type. | Test | modeltag's analysistest over `tag.go` and `models.go`. |
| H2 | Relationship checks run only for relationships the type declares, not promoted ones. | Open | No fixture embeds a model with a broken relationship. One in `tag.go` would verify it. |
| H3 | Relationship checks run only on a Usable model. | Test | `tag.go:431` NoKeyRow. |
| H4 | A belongs_to foreign key, an owner key, and a local key must be columns. | Oracle | `tag.go:163`, `:169`, `:174`. |
| H5 | A through relationship's hops, intermediate model, hop kinds, and final model follow the framework. | Oracle | `tag.go:180`, `:186`, `:192`. `tag.go:34` passes. |
| H6 | An inverse `name` must be a morph_to of the related model that `*Owner` implements. | Oracle | `tag.go:197`, `:202`, `:207`. Implements is outside the Lean model. |
| H7 | Aggregate and of_many columns are checked as `schema.column` does, and the message names the column it looked up. | Oracle | `tag.go:213`, `:237`, `:439`, `:445`, `:450`. |
| H8 | A scope is a method of the related model with one parameter identical to its result, a `*model.Builder` of that model. Unreadable cases are silent. | Oracle | `tag.go:218`, `:223`, `:228`, `:463`, `:468`. `tag.go:476` is analysistest only. |
| H9 | modeltag's `columnOf` and check.go's `column()` decide the same predicate. | Open | No test compares them. A table test over both would verify it. |

## I. Cross-cutting

| id | statement | status | evidence |
| --- | --- | --- | --- |
| I1 | A call reads schemas in the framework's order: T, the hop models along the path, then R. | Oracle | `relation.go:171`, `column.go:117-131`. `relation.go:199-203` are analysistest only. |
| I2 | A report assumes the run reaches the check. | Out of scope | It depends on values at run time: `model.Update` returns early on a zero ID. The one value the analyzer reads is an embed's literal type (E15). |
| I3 | Analyzers in one pass don't share Readers. | Open | No test. The test B14b names would verify it too. |

## N. Rows from the fixes and proofs

| id | statement | status | evidence |
| --- | --- | --- | --- |
| N1 | The Reader's first problem is the framework's first panic. | Oracle | `TestReaderAgreesWithTheFramework`. |
| N2 | Where the framework's words can't be told, the model is Opaque: not Usable, with no Problem, so nothing is reported. | Test | Node, Cyclic, cyclicEmbeds, Loop, EmbedMemberRole, UnnamedScope. |
| N2b | Two wrong hooks, which the framework checks in map order, and a non-constant `RouteKeyName` leave the model Opaque. | Open | No fixture. Cases in `models.go` would verify it. |
| N3 | The analyzer's table is unknown or the framework's. | Lean | `Table.sound`, `Table.generic_none`. `column.go:81-83` covers the join row of `Box[int]` that `Table.sound` assumes away. |
| N4 | Silence is not evidence that the framework accepts a call. | Lean | `Monotone.silent_not_evidence`, `Monotone.silent_not_evidence_column`. |

## Violations found

The independent enumeration found V1 to V25. The proofs found two more.
Commits are on `main`.

| id | what was wrong | fix | checked by |
| --- | --- | --- | --- |
| V1 | `fieldColumns` and `embedsOf` recursed forever on a struct that reaches itself. | ffbc6be: a path of structs in progress. The model is Opaque. | Test: `models.go:161` Node, `tag.go:263-285`. The framework overflows, so the oracle can't run them. |
| V2 | The key search skipped a struct reached twice at one depth, so Diamond had a key. | 9dab77b: count reaches as reflect does. | Lean + diff: `Fields.diamond_no_key`, `Fields.diamond_old_key`, `Fields.fieldByName_spec`, `TestFieldByNameAgreesWithLean`. Oracle: `column.go:91`. |
| V3 | An embed with no columns got a report the framework can't give. Its message indexes past the end. | ffbc6be, aa82da5: `EmbedFirst` is `""`, and no report. | Oracle: `column.go:103`. |
| V4 | Hooks were not mirrored. | ffbc6be: `checkHooks`. | Oracle: `column.go:105-107`. |
| V5 | The missing key was reported before column Issues. | ffbc6be: a Problem only when no Issue comes first. | Oracle: `tag.go:290`. |
| V6 | `keyGeneratorFor` was not mirrored. | ffbc6be: `readKeyIssue`. | Oracle: `tag.go:294-306`. |
| V7 | `routeColumn` was not mirrored. | ffbc6be: `routeColumn`, with RouteKeyName constants in the tables fact. | Oracle: `column.go:108-109`. |
| V8 | A join row's join struct was not read. | ffbc6be: its columns are read with `db.Fields`' rules. | Oracle: `tag.go:310`. Test: `tag.go:315-318`, whose trigger is empty. |
| V9 | `byte`, `rune`, and `unsafe.Pointer` were written as go/types writes them. | ffbc6be: `TypeString` writes reflect's names. | Oracle: `column.go:96-97`, `tag.go:302`, `:322`, `:337`. |
| V10 | A lookup took the first relationship of a name. | ffbc6be: `Model.Relation` takes the last. | Oracle: `relation.go:109-110`. |
| V11 | WhereBelongsTo checked the kind before the parent. | 02618ed: the pointer check first. | Oracle: `relation.go:159-160`. |
| V12 | modelrelation went on past a join-row T in a write. | 02618ed: a join row stops every check. | Oracle: `column.go:117`. Test: `relation.go:194-198`. |
| V13 | Increment, Decrement, CreateRelated, and CreateManyRelated were missing from the writes. | 02618ed. | Oracle: `column.go:118-121`. |
| V14 | Find, FindMany, FromRoute, FromRouteBy, FirstOrCreate, and UpdateOrCreate were missing from the queries. | 02618ed. | Oracle: `column.go:122-131`. |
| V15 | CreateRelated's belongs_to report ignored a related model the framework can't read. | 02618ed. | Test: `relation.go:200`. |
| V16 | CreateRelated's belongs_to report fired with an unknown R. | 02618ed. | Test: `relation.go:199`. |
| V17 | The R check ignored R's tag Issues. | 02618ed. | Test: `relation.go:201`. |
| V18 | A wrong value for an embed wasn't reported, and later columns were. | 02618ed: `embedValue`. | Oracle: `column.go:133-142`. |
| V19 | Unique and Exists checked a column before their arity. | 02618ed. | Oracle: `column.go:145-147`. |
| V20 | The count operator was checked before the path and R. | 02618ed: it waits for `passed`. | Oracle: `relation.go:169`, `:171`. Test: `relation.go:202-203`. |
| V21 | Struct and interface literals and instances were spaced as go/types writes them. | ffbc6be: `TypeString` writes reflect's spacing and link names. | Oracle: `tag.go:258`, `:327`, `:332`, `:346`. |
| V22 | modeltag checked relationships of a type the framework can't read. | 02618ed: only on a Usable model. | Test: `tag.go:431`. |
| V23 | Aggregate and of_many column messages printed the raw tag column. | 02618ed: they print the column looked up. | Oracle: `tag.go:439`, `:450`. |
| V24 | A scope on a generic model was reported. | 02618ed: silent when the related model can't be read. | Oracle: `tag.go:463`. |
| V25 | An unnamed related type and a Builder of a pointer got the scope message. | 02618ed: silent, and the pointer's own problem. | Oracle: `tag.go:468`. Test: `tag.go:476`. |
| L1 | `Table.joinRow_generic_wrong`: a join row that embeds `Box[int]` got the table of `Box`. | 25f266f: `nameOf` writes reflect's names, so the table is `box_ints`. | Oracle: `column.go:81-83`. |
| L2 | `Fix.oldFixable_needs_distinct`: of two relationships with one name, `fixable` judged the one it was at, not the one a lookup finds. A fix could stop a path at a morph_to. | 13dc8ca: judge the name by `m.Relation`. | Lean + diff: `Fix.fix_not_morph_to`, `TestFixableAgreesWithLean`. Control "a fix candidate is judged by its own kind". Oracle: `relation.go:44`. |

## Controls

`scripts/controls.sh` seeds each bug in turn and requires the named check to fail.
All 11 substitutions still apply to the current files (measured with perl on a copy).
This session did not run the checks, since they run the framework.

| control | seeded bug | check that must fail | rows |
| --- | --- | --- | --- |
| dedupe keeps the deeper column | `c.depth < kept[i].depth` becomes `>` | `TestReaderAgreesWithTheFramework` | A1, A9 |
| embed columns lose their prefix | the `name + "_"` prefix is dropped | `TestReaderAgreesWithTheFramework` | A7 |
| a struct reached twice keeps its key | the count check in the key search is dropped | modelcolumn analysistest | A14, V2 |
| a transposition costs 2 | `distance` charges 2 for a swap | `leanmodel` tests in `internal/check` | F1 |
| ties pick the first name | `nearest` ignores ties | `leanmodel` tests in `internal/check` | F2 |
| the Lean model's transposition costs 2 | `Name.osa` charges 2 for a swap | `leanmodel` tests in `internal/check` | F1, the link from Lean to Go |
| an option may have an empty value | `key=` is accepted | `leanmodel` tests in `internal/schema` | C4 |
| has_one loses of_many | `of_many` is dropped from has_one | `leanmodel` tests in `internal/schema` | C1 |
| a struct queued twice at one depth still counts once | `nextCount[k] = 2` becomes `1` | `TestFieldByNameAgreesWithLean` | A14 |
| dedupe keeps a later column as deep | `<` becomes `<=` | `TestDedupeColumnsAgreesWithLean` | A9 |
| a fix candidate is judged by its own kind | `fixable` uses `r`, not `m.Relation(r.Name)` | `TestFixableAgreesWithLean` | F5b, L2 |

## Missed reports still open

These break no report, since each is a mistake the analyzers don't report.

- modeltag doesn't check a morph_to's `_type` and `_id` fields.
- modeltag doesn't check the has_one and has_many foreign key that Relate and CreateRelated read on the related model.
- A rule's `Where(embed, nil)` panics in the framework, and isn't reported.

## Stale

These texts no longer match the code. The `.lean` files are left as they are.

| where | what is stale |
| --- | --- |
| `Table.lean:16-19` | It says the analyzer names the model by `Obj().Name()`, so it can't spell `Box[int]`. Since 25f266f, `nameOf` writes reflect's name. |
| `Table.lean:28-34`, `:83-84`, `:142-143` | They say `Read` names a join row's table from `Box`. The Go code now gives `box_ints`. `schemaName` still uses `Named.name`, so the model ports the code before 25f266f. `joinRow_generic_wrong` is now about that old code, and `sound` no longer needs `JoinRowNamed` for the Go code. |
| `Path.lean:7-9`, `:64-65` | They say the walk stops at a model it can't read. `check.go`'s `relation` also stops at a model it reads that isn't Usable: one with a Problem, Issues, or Opaque set. |
| `Call.lean:3-12` | It says the analyzer reports every check it can tell fails. Since 02618ed, a call stops after a join-row T, a wrong embed value, and Unique's or Exists's arity. |
| `Fields.lean:9`, `:16`, `:58`, `:68`, `:135`, `:499-568` | The `column.go` line numbers are old. `dedupeColumns` is at 129-142, and `columnFieldByName` at 183-247. |
| `proof/Axioms.lean` | It prints the axioms of `Fields.Dom` six times, `Fields.Queues` twice, and `Fields.Kept` once. Those are types. The 9 lemmas `Dom.refl`, `Dom.dropAll`, `Dom.append`, `Dom.flatMap`, `Dom.filter`, `Dom.flatMap_eq`, `Kept.snoc`, `Queues.nil`, and `Queues.perm` have no line. `fieldByName_spec` and `kept_dedupe` use them, so their axioms are still checked. |
| `internal/schema/read.go:32-33` | This Go comment says an instance's table isn't known because reflect writes its type arguments. `nameOf` writes them now, so that reason no longer holds. `Read` still returns nil. |

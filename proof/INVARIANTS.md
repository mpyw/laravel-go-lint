# Invariants

This file lists every invariant the analyzers rely on, with how each is checked.
The rows start from an independent enumeration that did not read `proof/`.
They are updated to the code on `main`, and grouped by family.
The families A to N are of the model area, `go.laravel.com/model`, and P of the factory area, `go.laravel.com/factory`. A later area adds its own families after them, each with a letter of its own. `scripts/check-invariants.py` reads the families from the tables, so a new family needs no other change.

## Status key

| Status | Meaning |
| --- | --- |
| Lean | A theorem in `proof/LaravelGoLint` states it: in `Core/` for what every area shares, in `Model/` for the model area, in `Factory/` for the factory area. The model is a port, tied to Go by reading only. |
| Lean + diff | A theorem states it, and a `leanmodel` test compares the port with the Go code. The model program is `proof/Main.lean`. |
| Oracle | The real framework checks it. Either `testdata/oracle` runs each case and requires the framework's panic to match one of its want comments in full, and every want to be the panic of some case (for a tag, the panic of some type under that type's name), or `TestReaderAgreesWithTheFramework` (build tag `schemaoracle`) compares the Reader with the framework on random struct types, or `TestLeanRuntimeAgreesWithTheFramework` (build tag `factoryoracle`) compares the Lean model of the framework's factory methods, `Factory.runtime`, with the framework on generated calls. |
| Test | Only a Go test that doesn't run the framework checks it: an `analysistest` fixture, or a test that type-checks or parses the framework's source through `internal/framework`. |
| Out of scope | Not checkable here, for the reason given. |
| Open | Nothing checks it. The row says what would. |

A row's evidence column names every check that applies. The status is the strongest one.
Fixture paths are under `testdata/model/`, and in family P under `testdata/factory/`.

> [!NOTE]
> `relation.go:190-205` is `OrderUnsure`.
> The oracle doesn't run it, so its cases are checked by `analysistest` only.
> The tag triggers for `Cyclic`, `cyclicEmbeds`, `Loop`, `LoopPart`, `EmbedMemberRole`, `PromotedRow`, `NoKeyRow`, and `UnnamedScope` are empty, for the same reason.

## Counts

| Status | Rows |
| --- | --- |
| Lean | 23 |
| Lean + diff | 22 |
| Oracle | 87 |
| Test | 36 |
| Out of scope | 1 |
| Open | 0 |
| Total | 169 |

`scripts/check-invariants.py` recounts them from the tables, skipping the violations table, and fails when a count or the total above is wrong. `test_all.sh` and CI run it.

## How the links chain

Each link checks one step from the framework to a report.

1. **Lean proves the model.** A theorem shows that a port of the analyzer agrees with a port of the framework. Some prove a property instead, such as strict progress. `proof/verify.sh` builds every file and fails when a theorem in `proof/Axioms.lean` rests on an axiom beyond Lean's standard three.
2. **Diff tests tie the model to Go.** `internal/suggest/lean_test.go`, `internal/model/check/lean_test.go`, `internal/model/schema/lean_test.go`, and `internal/schedule/chain/lean_test.go` send thousands of generated inputs to `proof/Main.lean` and to the Go function. Any difference fails the test.
3. **The oracle ties Go to the framework.** `testdata/oracle` runs each fixture case against `go.laravel.com`. A case with want comments must panic with a message one of them matches in full, and each want must be the panic of some case, since a call with several mistakes panics at only one. A case without one must not panic with the framework's own message. `internal/model/schema/oracle_test.go` does the same for schema reading on random types, `internal/model/check/runtime_oracle_test.go` for `Factory.runtime`, the Lean model of the framework's factory methods, on generated calls, and `internal/schedule/chain/runtime_oracle_test.go` for `Schedule.runtime`, the Lean model of the scheduler's `Check`, on generated chains. A schedule case must make `Check` fail with an error a want matches in full, in place of a panic.
4. **Controls show each check can fail.** `scripts/controls.sh` seeds a known bug, runs the check, and fails if the check still passes.

> [!IMPORTANT]
> A Lean row without a diff test is tied to Go by reading.
> Path, Column, Table, Check, Call, Monotone, the aggregate half of Tag, and the walk in Fix have no diff test.
> Factory's model is tested on both sides: `TestFactoryAgreesWithLean` holds the analyzer to `Factory.analyze`, and `TestLeanRuntimeAgreesWithTheFramework` holds the framework to `Factory.runtime`, on one generator. It compares a call exactly where `Factory.reachesTail` is false. A panic in words the analyzer doesn't give, `.other`, carries the step that panics (`Factory.Other`), and must be the framework's panic at that step, rendered from the framework's format. A call that reaches a model function's tail, which the model leaves open, must do what the oracle predicts from the world, in the scoped silence of P20. Its unread type is a Loop whose tag the framework panics on, which the analyzer's side reads too, so `Schema.unread` is tested on both sides.
> The scheduler's model is tested on both sides too: `TestScheduleAgreesWithLean` holds the analyzer to `Analyze.analyze`, and `TestLeanRuntimeAgreesWithTheFramework` in `internal/schedule/chain` holds `Check` to `Schedule.runtime`, on one generator, exactly on every chain. A problem in another area's words, `.other`, carries the step that fails (`Schedule.Other`), rendered from the framework's format.
> No other test runs Lean's model of the framework: every other framework-side definition is tied to go.laravel.com by reading.
> For those, the oracle fixtures named in the row are the only run-time link to the framework.

## Global contract

| id | statement | status | evidence |
| --- | --- | --- | --- |
| S0 | Each diagnostic names a check that fails: with the call's other mistakes fixed, every order the framework may take panics with it, in the framework's words. The first diagnostic of a call is the first panic of some run. A later one need not be (`With("a", "b")` with both wrong). When unsure, the analyzer stays silent. | Oracle | `Check.genuine_run`, `Check.head_reports_run`, `Check.stopped_genuine`; `Check.s0_too_strong` refutes "every diagnostic is a first panic". `TestFrameworkPanicsExactlyWhereTheAnalyzersReport`, `TestFrameworkPanicsOnExactlyTheTagsReported`, `TestReaderAgreesWithTheFramework`. |
| S1 | Every panic and fixed error of `model`, `factory`, `schedule`, the root package `go.laravel.com`, and the `go.laravel.com` packages the first three import has one row in `proof/SITES.md`: Reported by analyzers, under rows of this file; Missed, when constants in the user's source can decide it, under issues or items of "Missed reports still open"; Out of scope, when they can't; or Internal, each with its reason. A fixed error includes the words of an error type's `Error` method. Each pattern of each want of the fixtures is the words of a row Reported by its analyzer, and a want inside a wrapper's words, such as `the task %s: %s`, counts only when its inner words are too. | Test | `TestEverySiteHasARow` (`internal/sites`) finds the packages and the sites in the framework's source and fails on a site without a row, a row without a site, an id this file doesn't have, a Reported row that no want of its analyzer's fixtures gives the words of, and a want pattern that no Reported row gives the words of. `TestEnumerateFindsRecorders` holds the enumeration to recorders, holders, error types, and the writes it must fail on, `TestReadWantsReadsEveryPattern` to every pattern of a want, and `TestUnreportedPeelsWrappers` to a wrapper's inner words. Controls "a site has no row in SITES.md", "SITES.md has a row for a site that isn't there", "a want is the words of no row of SITES.md", "the site list leaves out the imported packages", "the site list leaves out the root package", "a recorder's call isn't a site", "a recorder of a format parameter isn't found", "a recorder through fmt.Sprint isn't found", "an Error method's words aren't sites", "a local declaration ends a function's holders", "a var declaration doesn't start a holder", "a multiple assignment to a recorder's field is allowed", "a composite literal may set a recorder's field", "a want's second pattern isn't read", "a wrapper's inner words aren't checked". |

## A. Columns

| id | statement | status | evidence |
| --- | --- | --- | --- |
| A1 | The Reader's columns equal `db.Fields(t)`'s, in order, when `db.Fields` doesn't panic. | Oracle | `TestReaderAgreesWithTheFramework` compares the columns. `column.go:30` lists User's columns in full. |
| A2 | A field with db tag name `-`, or with any model tag, `model:"join"` included, has no column. | Oracle | The random oracle writes `db:"-"`. `column.go:30` (User's model-tagged fields). `column.go:83` (BoxRole's join field). |
| A3 | An anonymous struct field with an empty db tag name is flattened one level deeper when it is exported or not a pointer. | Oracle | The random oracle embeds exported `E` and unexported `e` types, by value and by pointer. |
| A3b | An anonymous `time.Time` is not flattened. An anonymous field tagged `db:",embed"` is flattened, with no prefix. | Oracle | The random oracle embeds `time.Time` and `*time.Time`, and tags embedded `E`, `*E`, and `e` types `db:",embed"`. Its coverage floor requires each shape. |
| A4 | An unexported field that A3 doesn't flatten has no column and no Issue. | Oracle | The random oracle embeds `*eN`. |
| A4b | A4 holds for an unexported field tagged `db:",embed"`. | Oracle | The random oracle embeds `*eN` tagged `db:",embed"`. Its coverage floor requires one. |
| A5 | A column is named by its db tag, else by `str.Snake` of the field name. | Oracle | The random oracle uses `HTTPCode`, `CreatedAt`, `UserID`, `UserId`, and db tags. |
| A6 | A `db:",embed"` field that isn't a struct, or is `time.Time`, gives one Issue in the framework's words. The owner is the struct being walked. | Oracle | `tag.go:158`, `:258`, `:290`, `:310`. The random oracle tags `int64`, `string`, `time.Time`, and `*int64` fields. |
| A7 | A `db:",embed"` struct field adds `name_c` for each deduplicated column `c`, at the outer field's depth. | Oracle | The random oracle's `BoxEn` fields. Control "embed columns lose their prefix". |
| A8 | Each column's index path equals the framework's `Field.Index`. | Oracle | The random oracle compares each column's index with the `Index` that `db.Fields` gives. The Reader keeps only the key's index, so `oracleIndices` reads the indices as `columnsOf` does, with `fieldColumns` and `dedupeColumns`. |
| A9 | `dedupeColumns` keeps what `db.fieldsOf` keeps: per name, the shallowest field, and the first of those. | Lean + diff | `Fields.fieldsOf_eq_dedupeColumns`, `Fields.dedupe_min`, `Fields.dedupe_first`. `TestDedupeColumnsAgreesWithLean`. Controls "dedupe keeps the deeper column" and "dedupe keeps a later column as deep". |
| A10 | `dedupeColumns` keeps one column per name, in first-occurrence order, each an input column. | Lean + diff | `Fields.dedupe_nodup`, `Fields.dedupe_order`, `Fields.dedupe_names_iff`, `Fields.dedupe_sub`. `TestDedupeColumnsAgreesWithLean`. |
| A10b | `dedupeColumns` is idempotent. | Lean + diff | `Fields.dedupe_idem`, from `Fields.dedupe_of_nodup` (a list with distinct names is unchanged) and `Fields.dedupe_nodup`. `TestDedupeColumnsAgreesWithLean`. |
| A11 | Column Issues come in field order, so the first is the first panic of `db.Fields`. | Oracle | `TestReaderAgreesWithTheFramework` requires the Reader's first message to be the panic. |
| A12 | Reading columns and embeds ends on every type, a struct that reaches itself included. | Test | `models.go:161` Node, built only at `column.go:100`. `tag.go:263-285` Cyclic, cyclicEmbeds, Loop. The framework overflows its stack on these, so the oracle can't run them. |
| A13 | The model has its key when `FieldByName("ID")` finds a field and a kept column has its index. | Oracle | The random oracle's "model: a model's key" outcome. `column.go:91` Diamond, `column.go:92` NoID. |
| A14 | `columnFieldByName` is reflect's `FieldByName`: the one path to the name at the shallowest depth, with paths counted with multiplicity. | Lean + diff | `Fields.fieldByName_spec`, `Fields.diamond_no_key`. `TestFieldByNameAgreesWithLean`. Controls "a struct reached twice keeps its key" and "a struct queued twice at one depth still counts once". |
| A15 | `firstColumnOf(T)` is `db.Fields(T)[0].Column`, or `""` when T has no columns. | Oracle | `column.go:31` (`address_street`), `:87` (`total_amount`), `:103` (Bare, no report). |

## B. Embeds, join rows, tables, read order

| id | statement | status | evidence |
| --- | --- | --- | --- |
| B1 | `embedsOf` lists each `db:",embed"` field, in field order, with column `cmp.Or(tag, Snake(name))`. | Oracle | `column.go:31`, `:32`, `:57`, `:87`. |
| B1b | `embedsOf` recurses through anonymous structs and unexported pointers, and doesn't skip `db:"-"` or model-tagged fields. | Oracle | `column/cover_open.go:19-25` (DeepEmbeds: an embed in an exported embedded struct, in an unexported pointer, tagged `db:"-,embed"`, and on a belongs_to). |
| B2 | `HasEmbed` and `EmbedFirst` take the first embed of a column. | Oracle | `column/cover_open.go:13-16` (TwoTotals: two embeds called total, Money then Coin. The operator message names `total_amount`, and the value message `models.Money`). |
| B3 | The embed operator message suggests `column_first`. | Oracle | `column.go:31`, `:87`. |
| B4 | A type holds a join row iff a field's model tag is exactly `join`. | Oracle | `column.go:76`, `:94`, `:95`. |
| B5 | A join row of two fields, an exported embedded struct and a struct tagged `model:"join"`, is read as a join row. | Oracle | `column.go:83` (BoxRole), `:95` (UserRole). |
| B5b | A join row of another shape gets the framework's shape message. | Oracle | `column/cover_schema.go:13` (BadJoin, a third field). `column/cover_open.go:29` (PtrJoin, an embedded pointer), `:30` (PtrRowJoin, a pointer join row). `:28` is the silent neighbour. |
| B6 | A join row takes the embedded model's name and relationships. Its columns leave out the join field. | Oracle | `column.go:83` (`Box[int]`, columns `id, name, value`). `relation.go:64`. |
| B7 | The default table is `str.Plural(str.Snake(name))`, with reflect's name, the embedded model's for a join row. | Oracle | `column.go:33`, `:36`, `:83` (`box_ints`). `Table.sound` takes `plural` as a parameter. |
| B8 | `TableName` overrides the table iff `*T` has `TableName() string`, with the predeclared `string`. | Oracle | `column.go:37-39` (Land). `column.go:85-86` (Widget's `tableName` result is ignored). Method sets are outside the Lean model. |
| B9 | With an override, the table is the constant the tables fact read, else unknown. It is never a guess. | Lean | `Table.sound`, `Table.known_iff`, `Table.completeWhere`. `column.go:36-39`. |
| B10 | The tables fact records a method whose body is one `return <constant string>`. | Test | Land and Routed in `models.go`, through `column.go:37-39` and `:108-109`. AST rules are outside the Lean model. |
| B11 | The Reader follows `readSchema`'s steps in order. These are pointer, non-struct, join row shape and columns, hooks, embeds, `db.Fields`, key tag, missing key, `RouteKeyName`, and relationships. | Oracle | `TestReaderAgreesWithTheFramework` (first problem). `column.go:90-108`. `tag.go:290-303`. |
| B12 | The kind in the non-struct message is reflect's for `int`, `byte` (`uint8`), and `unsafe.Pointer`. | Oracle | `column.go:93`, `:96`, `:97`. |
| B12b | B12 holds for slices, arrays, maps, chans, funcs, interfaces, and pointers to non-structs. | Oracle | `column/cover_open.go:34-41`. `:33` is the silent neighbour. |
| B13 | Column Issues come before the missing key. | Oracle | `tag.go:290` NoKeyEmbed. |
| B14 | `Read` returns nil for an instance and for a type that holds a type parameter. | Test | `relation.go:136-152`, `column.go:81`, `tag.go:351`. `Table.generic_none` models the nil. |
| B14b | `Read` returns one cached `*Model` per `types.Type` value. A named type is one value however often it is evaluated. An unnamed type written twice, such as `*User`, is two values, and is read twice. | Test | `TestReadReadsEachTypeOnce` (unit test). The cache is keyed by the value, not by `types.Identical`, so the unnamed case costs only a second read: `readModel` gives the same schema. |
| B15 | `HasTypeParam` ends, and finds a type parameter through type arguments, fields, pointers, slices, arrays, and maps. | Test | `relation.go:141` (field `*T`), `tag.go:351`. |
| B16 | No name is checked on a model with a Problem, Issues, or Opaque set. | Test | `column.go:90-108`: no column report follows a model problem. |
| B17 | A join row's `Model` is the embedded struct type. Otherwise `Model` is the type. | Test | `column.go:82-83`, `relation.go:64`. |

## C. Relationship tags and aggregates

| id | statement | status | evidence |
| --- | --- | --- | --- |
| C1 | `relationTagOptions` lists the framework's options per kind, in order. | Lean + diff | `Tag.takes`. `TestRelationTagOptionTablesAgreeWithLean`. Control "has_one loses of_many". `tag.go:84` lists has_many's options. |
| C2 | `aggregateKinds` equals the framework's table. | Test | `TestAggregateKindsAreTheFrameworks` parses the framework's `aggregateKinds` (`relation.go:64`) and requires the same keys and values as `aggregate.go:22`. `Tag.aggregateKinds` in the Lean model is a third copy, which no test compares. |
| C3 | `count` is an aggregate. `fn=target`, with `fn` another `aggregateKinds` key, is an aggregate split at the first dot. Anything else is a relationship. | Lean | `Tag.tagged_same`. `tag.go:122`, `:135`, `:141`, `:147`. |
| C4 | A relationship's first problem is the framework's. The order is related type, each option, a missing name, then through's two parts. | Lean + diff | `Tag.relation_same`, `Tag.relatedType_same`, `Tag.same_problem`. `TestRelationTagOptionsAgreeWithLean` compares the options only; the related type is tied to Go by reading and by `tag.go:64-79`. Control "an option may have an empty value". `tag.go:84-111`. |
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
| D1 | Each `Arg.Index` is the parameter's index in the framework's signature. | Test | `TestSpecsFitTheFrameworksSignatures` type-checks `go.laravel.com/model` and requires each spec to be of a function the framework has, found through `specOf`, with each Arg a parameter named as its role says (relation, column, operator, and so on), and Operator, Value, NilValue, and Parent parameters of the types the checks read. `TestEveryNameParameterHasASpec` requires every string parameter named like a column or a relationship to have an Arg, or a reason in its `unchecked` list. It found no missing spec. |
| D2 | Each role checks a name as the framework's function does. | Oracle | `relation.go:38-55`, `column.go:28-67`, `column.go:150-155`. |
| D3 | `Shape` matches the parameter type: One on `string`, Variadic on `...string`, List on `[]string`, Keys on `db.Values`, FullText on `db.FullText`. | Test | `TestSpecsFitTheFrameworksSignatures`. |
| D4 | `NotMorphTo` marks the functions that panic on a morph_to relationship. HasCount and WhereHasCount check it after the count operator (`check.go:161`), and `kind` checks it for the WhereRelation family and CreateRelated (`check.go:407-417`). | Oracle | `relation.go:72`, `:106`, `:132`, `:164`, `:168`, `:170`. |
| D5 | `JoinTable` marks the join table writes, and the message names the function. | Oracle | `relation.go:86`, `:87`, `:109`. Only Attach and Sync have fixtures. |
| D6 | WhereBelongsTo and OrWhereBelongsTo use the method message. Associate and Associated use the function message. | Oracle | `relation.go:91-105`, `:110`, `:159-160`. |
| D7 | `SameModel` marks the functions that call `checkRelated`, with `said(name)` in the message. | Oracle | `relation.go:62`, `:66-68`, `:71`, `:131`, `:171`. |
| D8 | `ExactModel` marks Relate, CreateRelated, and CreateManyRelated. | Oracle | `relation.go:76`. Only CreateRelated has a fixture. |
| D9 | `Parent > 0` implies `Want == Parent`. `Operator > 0` is the argument after a WhereColumn or RelatedColumn, and excludes `Compares`. `NilValue > 0` needs a WhereColumn. | Test | `TestParentAndOperatorFitTheirSpecs`. |
| D10 | A spec with RelatedColumn or AggregateColumn has one relation argument, a single string. AggregateColumn appears iff `Aggregate` is sum, avg, min, or max. | Test | `TestRelatedColumnsHaveOneRelationship`. |
| D11 | `calls.Of` finds the origin function, shifts arguments for a method expression, and reads T and R. | Oracle | `column.go:88-89` (method expressions). go/types is outside the Lean model. |
| D12 | Method specs come only from Builder, UniqueRule, and ExistsRule. | Test | `TestMethodSpecsAreOfBuilderAndRules`: `specOf` gives no other type's method a spec, every `builder` key is a method of Builder, and every `rule` key one of UniqueRule or ExistsRule. |

## E. The call checks

| id | statement | status | evidence |
| --- | --- | --- | --- |
| E1 | The analyzer is silent on an unknown or generic T, a non-constant string, a variadic call with `...`, and a list that isn't a literal. | Test | `relation.go:46-47`, `:129`, `:136-152`. `column.go:35`. |
| E2 | Names are checked only on a Usable T. A function that reads T stops at T's problem. | Oracle | `column.go:90-97`, `:105-108`, `:117-131`. |
| E3 | `modelProblem` gives the framework's words for a join row in Unique and Exists, the Query family, and the writes. | Oracle | `column.go:76`, `:94-95`, `:117-131`. |
| E4 | A dotted path is reported iff the framework panics on it, when every model on the path is readable. | Lean | `Path.sound`, `Path.sound_check`, `Path.complete`, `Path.agree`, `Path.empty_panics`, `Fix.walkFrom_silent_iff`. Completeness also needs the framework to read every model the analyzer finds Usable, which the schema oracle covers. `relation.go:39-45`, `:49`, `:172-173`. |
| E5 | `relation()` returns nil iff it reported, or a hop model is unknown or not Usable. | Test | `relation.go:38-49`. |
| E6 | `kind` and `aggregate` run only for a relationship that was found, so each report names a mistake of its own. | Lean | `Check.genuine`, `Check.guard_needed`, `Check.reportedStrict_reported`. `relation.go:125-135`. |
| E7 | `kind()` gives the framework's words for NotMorphTo, JoinTable, Parent, and Child. | Oracle | `relation.go:72`, `:77-79`, `:86-87`, `:91`, `:96`, `:101`, `:106`, `:110`. |
| E8 | CreateRelated's belongs_to report needs a Usable related model and a known R that matches. | Oracle | `relation.go:77`. `relation.go:199-200` are analysistest only. |
| E9 | `aggregate()` needs a field with the exact function and column. A non-constant column is silent. | Oracle | `relation.go:125-135`. |
| E10 | For SameModel, a morph_to needs `*R` to implement the interface. Otherwise R's model must equal the relation's. An R with Issues is silent. | Oracle | `relation.go:62-71`. `relation.go:201` is analysistest only. Implements is outside the Lean model. |
| E11 | The function form of `parent()` peels one pointer. morph_to needs Implements, belongs_to needs identity. | Oracle | `relation.go:89-95`. |
| E12 | The method form of `parent()` checks the pointer before the kind. | Oracle | `relation.go:98-105`, `:159-161`. |
| E13 | A column is cut at `->`, trimmed, and split at the first `.`. A qualified name is checked only against the known model table. | Lean | `Column.soundName`, `Column.completeName`, `Column.soundWhere`, `Column.completeWhere`, `Column.soundRuleWhere`, `Column.completeRuleWhere`, `Column.soundWrite`, `Column.completeWrite`, `Column.agreeField`, `Table.soundWhere`, `Table.completeWhere`. `column.go:33-41`. |
| E14 | WhereColumn checks the embed. The operator comes from the operator argument, or from `Spec.Compares` for the WhereEq family. A constant operator other than `=`, `""` included, is reported, except on an embed with no columns. On `=`, a value whose static type is known, spellable, not an interface, and not the embed's type or a pointer to it is reported. | Oracle | `Column.soundWhere`, `Column.completeWhere`, `Column.where_value_unknown`, `Column.where_operator_unknown`, `Column.where_empty_operator`. `column.go:31`, `:87`, `:103`. `cover_embed.go:20-57`. `EmbUnsure` is analysistest only. |
| E15 | Write and create columns accept an exact embed. A value of the wrong type for an embed is reported first and stops the call. Increment and Decrement on an embed are reported, since they write a `db.Expr`. | Oracle | `Column.soundWrite`, `Column.completeWrite`, `Column.increment_embed`. `column.go:57-67`, `:133-142`. `cover_embed.go:62-67`. |
| E16 | The column message is the framework's, with the name it looked up. | Oracle | Every column want, matched in full. |
| E17 | A related or aggregate column is checked only on a found, known relationship that isn't morph_to, with a Usable model. An aggregate column also needs the field. | Oracle | `column.go:49-52`, `:154-155`. `relation.go:129`, `:134-135`. |
| E18 | `countOperators` equals the keys of the framework's `counts`. | Test | `TestCountOperatorsAreTheFrameworks` parses the framework's `counts` (`relation.go:948`) and compares its keys with `countOperators`. Fixtures cover `>=`, `!=`, `like`, and `=>` only. |
| E19 | Every reported check fails in the framework. The first report is the framework's panic when the analyzer decides each earlier check. | Lean | `Call.sound`, `Call.each_reported_fails`, `Check.sound`, `Check.genuine`, `Check.first_report`, `Check.head_reports`. The oracle requires each case's panic to match one of its wants. |
| E20 | modelcolumn and modelrelation report disjoint diagnostics. | Test | Each analysistest package runs one analyzer, and an extra diagnostic fails it. |
| E21 | Knowing more never takes a report back. | Lean | `Monotone.analyze_mono`, `Monotone.analyzeWhere_mono`, `Monotone.analyzeWhere_mono_table`. `relation.go:199`. |
| E22 | Adding a column or relationship never adds a "no column" or "no relationship" report. With the embeds unchanged, more columns add no column report of any kind. More relationships add no path report, but its kind can change: a missing segment can become a `morph_to` that isn't last. A "no relationship" report of the larger world is one of the smaller world on the same path, maybe at an earlier segment. A relationship by a name the model already has shadows the old one, so it doesn't count as adding. | Lean | `Monotone.analyzeName_antitone`, `Monotone.analyzeWhere_antitone`, `Monotone.analyzeWrite_antitone`, `Monotone.analyzeField_antitone`, `Monotone.missing_antitone`, `Monotone.analyze_antitone`, `Monotone.check_antitone`, `Monotone.analyze_eq_report_iff`. `Monotone.find_insert`: a relationship with a new name, inserted anywhere, extends the world. Counterexamples: `Monotone.morphTo_appears`, `Monotone.shadow_adds_report`. |
| E23 | Messages name the model by reflect's name, the embedded model's for a join row. | Oracle | `column.go:83` (`Box[int]`), and every `User has no column` want. |

## F. Suggestions and -fix

| id | statement | status | evidence |
| --- | --- | --- | --- |
| F1 | `suggest`'s `distance` is the OSA distance by rune. It is 0 iff the names are equal, symmetric, bounded by the length difference and the longer length, and a swap costs 1. | Lean + diff | `Name.distance_eq_zero_iff`, `Name.distance_comm`, `Name.distance_ge_diff`, `Name.distance_le_max`, `Name.distance_transpose`. `TestDistanceAgreesWithLean`. Control "a transposition costs 2". |
| F2 | `suggest.Nearest` gives `""` or a name strictly closer than every other, within `max(1, runes/3)`. | Lean + diff | `Name.nearest_mem`, `Name.nearest_ne_empty`, `Name.nearest_close`, `Name.nearest_unique_best`, `Name.nearest_complete`. `TestNearestAgreesWithLean`. Controls "ties pick the first name" and "the Lean model's bound is half the runes". |
| F3 | The suggestion is never the missing name. | Lean | `Name.nearest_not_missing`. |
| F4 | A fix replaces exactly the string literal with the quoted fixed name. | Test | `TestSuggestedFixes` in modelrelation and modelcolumn apply the fixes and compare the files with `fix.go.golden`. They fix a name (`fix/relation/fix.go:16`), a path's segment (`fix/relation/fix.go:18`), and a column (`fix/column/fix.go:16`). The oracle runs these cases too, for their messages, but not their edits. |
| F5 | A path fix changes only the missing segment. The walk then gets past it, and `-fix` ends within as many rounds as the path has segments. | Lean | `Fix.fix_past`, `Fix.fix_prefix`, `Fix.fix_strict`, `Fix.fix_not_morph_to`, `Fix.fix_no_earlier_morphPast`, `Fix.converges`, `Fix.converges_nearest`, `Fix.morphPast_no_fix`. |
| F5b | The fix candidates give each name once, and before the last segment leave out a name whose lookup finds a morph_to. | Lean + diff | `Fix.mem_fixable`, `Fix.fixable_nodup`, `Fix.fixable_morph_to_last_only`. `TestFixableAgreesWithLean`. Control "a fix candidate is judged by its own kind". `relation.go:44`, `:172-173`. |
| F6 | After a column fix, the model has the column. | Lean | `Name.nearest_mem`: the suggestion is one of the columns. |
| F6b | A column fix is offered only when the literal is the name that was checked. | Test | modelcolumn's `TestSuggestedFixes`: a qualified column (`fix/column/fix.go:19`), a JSON path (`:20`), and a named constant (`:22`) get a suggestion but no edit, and `fix.go.golden` keeps them. `fix/relation/fix.go:20` does the same for a constant relationship name. |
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
| H2 | Relationship checks run only for relationships the type declares, not promoted ones. | Test | modeltag's analysistest: `cover_promoted.go:11` reports PromotedBase's owner once, at PromotedBase, and PromotedRow, the join row it is promoted to, gets no report. Only a join row has promoted relationships: the framework's `relationsOf` reads a type's own fields, and copies the embedded model's for a join row (`model.go:286-297` of go.laravel.com v0.3.0). By reading, the framework's panic for PromotedRow is PromotedBase's word for word, since it names a join row by its model (`model.go:225`, `relation.go:1074-1083`). PromotedRow's trigger is empty, because the oracle fails on a panic at a type without a want. |
| H3 | Relationship checks run only on a Usable model. | Test | `tag.go:431` NoKeyRow. |
| H4 | A belongs_to foreign key, an owner key, and a local key must be columns. | Oracle | `tag.go:163`, `:169`, `:174`. |
| H5 | A through relationship's hops, intermediate model, hop kinds, and final model follow the framework. | Oracle | `tag.go:180`, `:186`, `:192`. `tag.go:34` passes. |
| H6 | An inverse `name` must be a morph_to of the related model that `*Owner` implements. | Oracle | `tag.go:197`, `:202`, `:207`. Implements is outside the Lean model. |
| H7 | Aggregate and of_many columns are checked as `schema.column` does, and the message names the column it looked up. | Oracle | `tag.go:213`, `:237`, `:439`, `:445`, `:450`. |
| H8 | A scope is a method of the related model with one parameter identical to its result, a `*model.Builder` of that model. Unreadable cases are silent. | Oracle | `tag.go:218`, `:223`, `:228`, `:463`, `:468`. `tag.go:476` is analysistest only. |
| H9 | modeltag's `columnOf` and check.go's `column()` decide the same predicate. | Test | One function decides it. Both call `Model.ReadColumn` (`schema.go:84`): `column()` at `check.go:667` and `columnOf` at `modeltag.go:284`, which adds only that an empty tag option names no column. `TestReadColumn` pins its cases to the framework's `schema.column` (`model.go:464`). |
| H10 | A struct type written in parentheses, `type T (struct{ ... })`, declares the same type, so modeltag and the tag oracle's harness read it as a struct. | Oracle | `tag/cover_tag.go` CoverParenKind and CoverParenKey, which the oracle runs, and CoverParenOK, which stays silent. Controls "a struct type in parentheses isn't unwrapped", "the tag oracle skips a struct type in parentheses". |

## I. Cross-cutting

| id | statement | status | evidence |
| --- | --- | --- | --- |
| I1 | A call reads schemas in the framework's order: T, the hop models along the path, then R. | Oracle | `relation.go:171`, `column.go:117-131`. `relation.go:199-203` are analysistest only. |
| I2 | A report assumes the run reaches the check. | Out of scope | It depends on values at run time: `model.Update` returns early on a zero ID. The analyzer reads no value, only the static type of an embed's value (E14, E15). |
| I3 | Analyzers in one pass don't share Readers. | Test | `TestReadersShareNothing` (unit test): two Readers keep their own caches and constants. Each analyzer makes its own in its run (`check.go:40`, `modeltag.go:34`), tied by reading. |

## N. Rows from the fixes and proofs

| id | statement | status | evidence |
| --- | --- | --- | --- |
| N1 | The Reader's first problem is the framework's first panic. | Oracle | `TestReaderAgreesWithTheFramework`. |
| N2 | Where the framework's words can't be told, the model is Opaque: not Usable, with no Problem, so nothing is reported. | Test | Node, Cyclic, cyclicEmbeds, Loop, EmbedMemberRole, UnnamedScope. |
| N2b | Two wrong hooks, which the framework checks in map order, and a non-constant `RouteKeyName` leave the model Opaque. | Test | `column/cover_open.go:46` (TwoHooks), `:47` (VarMisrouted). The framework panics on both in words the analysis can't tell, so the cases only build the calls. `column/cover_schema.go:14` (VarRouted) runs in the oracle and stays silent. |
| N3 | The analyzer's table is unknown or the framework's. | Lean | `Table.sound`, `Table.generic_none`. `column.go:81-83` covers the join row of `Box[int]` that `Table.sound` assumes away. |
| N4 | Silence is not evidence that the framework accepts a call. | Lean | `Monotone.silent_not_evidence`, `Monotone.silent_not_evidence_column`. |
| N5 | The WhereEq family, WhereNe, WhereGt and the rest, on an embed, report an operator other than `=`; on `=` a value of another type; Increment and Decrement report an embed column. | Oracle | `column/cover_embed.go`. `Column.completeWhere`, `Column.completeWrite`, `Column.where_empty_operator`, `Column.increment_embed`. |
| N6 | WhereFullText and OrderByRelevance check each constant column of a `db.FullText` literal. | Oracle | `column/cover_calls.go`. |
| N7 | `Unique[T].Ignore` reports a struct other than T and its key type, in the framework's words, which end in "not string" whatever the type, since its `%T` follows an explicit `%[1]s`. | Oracle | `column/cover_calls.go` Rules. |
| N8 | FindMorph reports a type argument that isn't an interface. | Oracle | `relation/cover_calls.go`. |
| N9 | modeltag reports a morph_to without its `_type` or `_id` field, and a has_one or has_many `foreign_key=` the related model has no field for. | Oracle | `tag/cover_keys.go`. |
| N10 | modeltag reports a tag on an embed with several type arguments, and a scope that names a generic method, which reflect doesn't see. | Oracle | `tag/cover_tag.go` CoverPairEmbed, CoverGenericScope. |
| N11 | Each example in the README and the docs pages reports what the page shows, and the README names the framework version both modules require. | Test | `internal/readme`. Controls "the models page shows a report the analyzer doesn't give", "the models page lists a silent example that reports", "the factories page shows a report the analyzer doesn't give", "the README's Overview shows another column", "the README names another framework version", "testdata requires another framework version". |
| N12 | A rule's `Where` with a constant nil value on an embedded struct's name gets the column message, since the framework checks the name as a column (`model/rule.go:242-247`). A nil in a variable is silent. | Oracle | `column/cover_rule.go`, through `Spec.NilValue`. `Column.soundRuleWhere`, `Column.completeRuleWhere`, `Column.ruleWhere_nil_embed`, `Column.ruleWhere_nil_variable`. |

## P. Factories

The factory area, `go.laravel.com/factory`. Its methods that take a relationship name call model functions, so their checks are the model area's, through `calls.Of`. Fixture paths in this family are under `testdata/factory/`. The Lean theorems are in `Factory/Relation.lean`, and `TestFactoryAgreesWithLean` is their diff test: it generates packages of models with every relationship kind, a join row, a model with no ID, the interface that morph_to relationships hold, a type the reader can't read, and calls on them and on a type parameter, and compares the reports of modelrelation and modelcolumn with `Factory.analyze`'s. `TestLeanRuntimeAgreesWithTheFramework` runs the framework on calls from the same generator and compares what it does with `Factory.runtime`. `TestFactoryMessagesAreTheFrameworks` ties the model's words to the framework's.

| id | statement | status | evidence |
| --- | --- | --- | --- |
| P1 | For calls Associated; Has and HasOne call Relate; HasWith calls Relate, then AttachWith; Attach and AttachWith call Attach and AttachWith when Create runs. No other method of Factory takes a relationship name. | Test | `TestFactoryRowsAreTheFrameworksCalls` parses `factory/factory.go` and compares its calls with `calls.go`'s `factory` table. Control "HasWith calls only Relate". |
| P2 | A factory call checks only its relationship name: the model function's spec, with no Parent, Operator, Value, Compares, Aggregate, or Adds role. | Test | `TestFactoryCallsCheckOnlyTheName`. |
| P3 | A report on a factory call is the panic that call makes when the program reaches it, in its words, whatever the model functions do past the checks the analyzer makes. In a chain, a method before it may panic first (P17). | Oracle | `Factory.sound`, from `Factory.via_sound`, `Factory.create_sound`, `Factory.vias_sound`, `Factory.single_create_sound`, `Factory.checkFound_sound`, `Factory.lookup_sound`, `Factory.read_known`, `Factory.runtimeVias_single`. `relation/relation.go:90-138`, `column/column.go:27-33`. `TestFactoryAgreesWithLean` on the analyzer's side, `TestLeanRuntimeAgreesWithTheFramework` on the framework's. |
| P4 | When the analyzer reads what the call reads (`Factory.Reads`: M, and for Relate the relationship's model, or a through relationship's first relationship and its model), and R, for HasWith no `driver.Valuer` decides the local key's null, M isn't a join row where Create comes first, and the model functions do nothing past the checks, every panic of a factory method is reported. Types the call doesn't read, such as a type parameter elsewhere, don't matter. | Lean + diff | `Factory.complete`, from `Factory.via_complete`, `Factory.lookup_complete`, `Factory.checkFound_complete`, `Factory.returns_complete`, `Factory.checkVia_create`, `Factory.read_known`, `Factory.Keys.run_ne_panic`, `Factory.Keys.run_relates`. `Factory.complete_applies` applies it to a world with an unread type. `Factory.read_of_usable`. `TestFactoryAgreesWithLean` on the analyzer's side, `TestLeanRuntimeAgreesWithTheFramework` on the framework's. |
| P5 | One model call of a factory method is checked as `checker.run` checks it: T's Problem, a join-row T in a write, the lookup, then the kind, then for Relate a through relationship and R. | Lean + diff | `Factory.via_sound`, `Factory.via_complete`. `TestFactoryAgreesWithLean`. |
| P6 | The analyzer goes on to a method's next model call only when the framework returns from the last, which only Relate can. | Lean + diff | `Factory.returns_sound`, `Factory.checkFound_returns`, `Factory.returns_complete`, `Factory.Keys.relates_run`. `TestFactoryAgreesWithLean`. Control "the factory chain goes on past a call that may panic". |
| P7 | HasWith reports whatever Has reports. What it reports beyond is AttachWith's join-table panic, after Relate returns. | Oracle | `Factory.hasWith_extends_has`, `Factory.hasWith_attach_after`. `relation/relation.go:117-127`. |
| P8 | For reports a missing name or a kind other than belongs_to and morph_to; Attach and AttachWith a missing name or a kind without a join table; Has a missing name, belongs_to or morph_to, a through relationship whose intermediate model reads, or an R that isn't the relationship's model. | Oracle | `Factory.for_iff`, `Factory.attach_iff`, `Factory.has_iff`. `relation/relation.go:96-138`. |
| P9 | The factory's lookup is the model area's: `Path.find`, so the "no relationship" report and panic are the one-segment path's. | Lean | `Factory.find_toPath`, `Factory.lookup_iff_path`, `Factory.noRelation_iff_path`, `Factory.noRelation_runtime_iff_path`, `Factory.checkFound_not_noRelation`. |
| P10 | Reading more types, or R, keeps every report the same report. | Lean | `Factory.analyze_mono`, from `Factory.known_mono`, `Factory.checkFound_mono`, `Factory.checkVia_mono`, `Factory.vias_mono`. |
| P11 | Adding a relationship of another name than the call's and its through relationship's first changes no report. One of the same name after it shadows it. | Lean | `Factory.checkVia_insert`, `Factory.find_insert`, `Factory.shadow_changes`. |
| P12 | HasWith goes on to AttachWith only when Relate returns. Relate's `relater` reads the local key on M, a morph relationship's inverse first. When a new M's local key is null, as a nil pointer or interface is, it returns an error, which HasWith drops. Otherwise it reads the foreign key, or a morph relationship's columns, on the related model. The local key is the `local_key` column, or by default the model's key. A local key of a `driver.Valuer` type is silent: its `Value` decides, and the analyzer doesn't run it. `uuid.UUID`'s `Value` returns its string, so its key is not null (`Factory.Null.no`). | Oracle | `Factory.keys_guard_needed` refutes going on without the keys, and `Factory.null_reaches_attachWith` stopping on a null. `Factory.valuer_silent` and `Factory.Keys.valuer_undecided` show the Valuer undecided. `TestFactoryAgreesWithLean` generates the keys, a `local_key` or the default key, of the types string, int64, `*string`, `*int64`, `uuid.UUID`, and a Valuer, and `TestLeanRuntimeAgreesWithTheFramework` runs them. `relation/cover_keys.go:83-89` (analysistest only), `relation/relation.go:122-123`, where Vault's `uuid.UUID` key reaches AttachWith. Controls "HasWith goes on past Relate without its keys", "a null local key stops HasWith at Relate", "a driver.Valuer key is taken as known", "a uuid.UUID key is taken as a driver.Valuer". |
| P13 | Attach and AttachWith on a join row are silent: Create panics first, in writeSchema's words, which no analyzer reports either. | Lean + diff | `Factory.create_guard_needed`, `Factory.checkVia_create`. `relation/cover_keys.go:90-91` (analysistest only). Control "a factory of a join row is checked at Create". |
| P14 | Attach and AttachWith are reported at the call, though the framework panics only when Create makes them. | Oracle | The oracle cases call Create: `relation/relation.go:132-138`, `column/column.go:33`. |
| P15 | A factory of a type parameter, or an R of one, is silent where the check needs it. | Lean + diff | `Factory.checkVia` reads only a seen M; `Factory.has_iff` needs R. `relation/relation.go:144` (analysistest only). `TestFactoryAgreesWithLean` calls on a `*factory.Factory[P]`. |
| P16 | For, Has, and HasOne on a join row report writeSchema's words, as modelcolumn. A model with no ID reports its Problem, Attach included. | Oracle | `column/column.go:29-33`. |
| P17 | In a chain such as `ms.Attach(...).Has(...)`, each method is checked on its own: a report on For, Has, HasOne, or HasWith is the panic its method makes when the chain reaches it, with no condition on the methods before it. It is the chain's first panic, wherever the chain's Attach and AttachWith are, only when the at-call methods before it return: `For("user", nil).Has("zzz", ...)` panics in For's `modelValue` first, and `Has("zzz", ...).Has("yyy", ...)` is reported twice and panics once. Attach's report is what Create panics with once Create runs. | Lean | `Factory.chain_call_sound`, `Factory.chain_sound`, `Factory.runtimeAtCall_ok`, `Factory.for_tail_first`, `Factory.has_then_has`, `Factory.attach_then_has`. `relation/chain.go` (analysistest only). |
| P18 | Every world is well-formed: a morph_to relationship's target is its interface, which the reader gives a Problem, and a join row has the relationships and name of the model it embeds, which is a model. A through relationship whose first relationship is morph_to is then silent, and the framework panics on the interface's Problem, not in readOnly's words. | Lean + diff | `Factory.World.WellFormed`, `Factory.ofList_wellFormed`, `Factory.ofList_default`, `Factory.find_mem`, `Factory.through_morphTo`, `Factory.modelOf_model`, `Factory.wrongModel_names_model`. `proof/Main.lean` refuses a world that `Factory.wellFormedB` rejects, so `TestFactoryAgreesWithLean` fails on one. |
| P19 | The Lean model's messages, `factoryMessage` in `proof/Main.lean`, are the framework's format strings, filled with the values their arguments take. | Oracle | `TestFactoryMessagesAreTheFrameworks` (build tag `leanmodel`) parses the panics of `writeSchema`, `schema.relation`, `parentOf`, `Relate`, `readOnly`, and `joinOf`, and the operation names their callers pass, and fills each format from the world and message the Lean model reads, with a kind printed as the framework's `relationKind` constant. Which part of the world each argument expression is, such as `s.name` being M's name, is read from the framework's code by hand. `TestLeanRuntimeAgreesWithTheFramework` compares the words with the framework's panics. Control "the Lean model's factory words differ from the framework's". |
| P20 | `Factory.runtime` is what the framework does on a factory call: the panic, in its words, a panic in other words at the step `Factory.Other` names, or none. It reads a model function's tail only once every check it ports passes, and is otherwise the same whatever the tail. Past the checks, the analyzer is silent on a scoped set of panics, and the framework panics with nothing else: For panics with exactly one of a belongs_to relationship's model's Problem or unread type's panic, the `keyField` panic of the key column Associated reads (`{name}_id`, or a morph_to relationship's `{name}_type` then `{name}_id`), or `modelValue`'s on the nil parent, and never returns; HasWith's AttachWith returns `requireID`'s error; Attach and AttachWith return `requireID`'s error when M's key is still zero once Create inserts it (`model/attach.go:451`), and otherwise panic with the related model's Problem or unread type's panic from `joinOf` (`:455`), or return. | Oracle | `TestLeanRuntimeAgreesWithTheFramework` (build tag `factoryoracle`) runs generated calls on the framework, Attach and AttachWith through Create on SQLite. Where `Factory.reachesTail` is false it compares each with `Factory.runtime`: an other must be the framework's panic at its step (`relater`'s `checkInverse`, `schema.relation` on the inverse, or `keyField` of the local or foreign key, or for an unread type `relationsOf`'s panic on Loop's tag, `model/relation.go:162`), and a Valuer or tail step fails, since no runnable world reaches one. Where it is true, the framework must do what `tailPanic` predicts, as above: Create leaves a zero key out (`model/write.go:256`) and generates only the standard library's `uuid.UUID` or a string tagged `uuid` or `ulid` (`model/model.go:309-349`), so of the worlds' keys only an int64 or `*int64`, which SQLite fills in, is set, and `requireID` returns its error for a `string`, `Ref`, or `github.com/google/uuid` key. Every format is the framework's, read by `frameworkPanics`. Each panic the Lean model words, and each branch of `otherPanic` and of `tailPanic`, must happen at the 3 seeds `controls.sh` runs. `Factory.runtime_tail`, `Factory.not_reachesTail`, `Factory.reachesTail_ok`, `Factory.via_tail`, `Factory.relate_tail`. Controls "the Lean model's Associated reads a join row", "the Lean model's read passes a Problem off as unread", "the Lean model's read gives an unread type another reason", "the Lean model's model function gives an unread M another reason", "the Lean model's Create gives an unread M another reason". |

## T. Scheduling

The schedule area, `go.laravel.com/schedule`. Its report is the error `Schedule.Check` returns, which stops `laravel.New`, in the framework's words without `schedule: `. Fixture paths in this family are under `testdata/schedule/`. The Lean ports of the framework are `Schedule/Text.lean` (the standard library's text functions), `Schedule/Cron.lean` (`schedule/cron.go`'s parser), `Schedule/Time.lean` (`time.Parse("15:04")`), and `Schedule/Task.lean` (the constructors, every `*Task` method that writes what `check` reads, and `check`). The analyzer's port is `Schedule/Analyze.lean`, mirrored by `internal/schedule/chain` and `internal/schedule/cron`. The theorems are in `Schedule/Field.lean`, `Schedule/Sim.lean`, and `Schedule/Sound.lean`. `TestScheduleAgreesWithLean` holds the analyzer to `Analyze.analyze` on generated chains, and `TestLeanRuntimeAgreesWithTheFramework` (build tag `scheduleoracle`) holds the framework's `Check` to `Schedule.runtime` on chains from the same generator, message for message.

| id | statement | status | evidence |
| --- | --- | --- | --- |
| T1 | A report on a chain is the error `Check` gives its task, `"the task %s: %s"`, for every value of the arguments the analyzer can't read, when the application registers the task's command and `unicode.IsLetter` or `unicode.IsDigit` holds on an ASCII rune just when it is an ASCII letter or digit. | Oracle | `Analyze.sound`, from `Analyze.sim_replay`, `Analyze.report_sound`, `Analyze.kindPasses_sound`. Witnesses through it: `Analyze.sound_weekday`, `Analyze.sound_partial` (an unread `HourlyAt` overwritten). `TestScheduleAgreesWithLean`, `TestLeanRuntimeAgreesWithTheFramework`, and the oracle on `cron/cron.go`. `TestQuotedClassesAreASCIIs` checks the classes. |
| T2 | When the analyzer reads every argument, and the arguments `Command` and `Exec` quote into the name are ASCII, it reports every problem of this area that `Check` gives. | Lean + diff | `Analyze.complete`, from `Analyze.report_complete`. `Analyze.complete_minute` applies it. `Analyze.ascii_needed` shows the name depends on the classes for `é`. `TestScheduleAgreesWithLean`. Control "the Lean model calls a bad step a bad value". |
| T3 | The analyzer stays silent when `Check` panics: an item whose low end plus its step passes the largest int wraps the loop negative, and the shift panics before any later field is read. | Lean + diff | `Analyze.silent_panic`, `Analyze.silent_panic_witness`, `fill_panic_iff`, `fill_witness` (`1/9223372036854775807` panics, `0/9223372036854775807` doesn't). `cron/cron.go:58-59`. Control "a step to the largest int panics". |
| T4 | The analyzer's validator decides each field as the framework's parser does, without building its set: the same error, the same panic, or none, with the day field's `L` items left out. Over five fields, the first field it doesn't accept is `parseExpression`'s problem. | Lean + diff | `checkField_eq`, `checkAt_eq`, `checkAt_two`, `item_agree`, `span_agree`, `value_eq`, `parseExpr_firstBad`, `parseExpr_ok_iff`, `parseExpr_problem_iff`, `parseExpr_panic_iff`. `TestScheduleAgreesWithLean`. Controls "a cron step of zero is taken", "the day field keeps its L", "the Lean model's atoi reads a number past the largest int". |
| T5 | The parser's sets: an ok field sets only values from its min to its max, and at least one; an item adds exactly the values from low to high a whole number of steps from low; a list is the union of its items, and fails at its first failing item; `withoutLast` is idempotent and leaves no `L`; a weekday set with 7 holds 0. | Lean | `parse_bits`, `fill_bits`, `fill_or`, `item_or`, `parse_union`, `parse_first_error`, `fill_ne_error`, `withoutLast_idem`, `parseExpr_sunday`, `fieldAt_good`. |
| T6 | A time is one or two digits of an hour below 24, a colon, and two digits of a minute below 60, and nothing else, so `8:00` is one and `8am`, `24:00`, `8:0`, and ` 8:00` aren't. The minutes are within a day. | Oracle | `parseTime_iff`, `parseTime_lt`, `getnum_fixed`, `getnum_loose`. `cron/cron.go:62-77`. `TestLeanRuntimeAgreesWithTheFramework` generates times. |
| T7 | `strings.Fields` is a normal form, and the fields joined with spaces split back into the ones that aren't empty. So `Cron("0  0 * * 8")` reports `"0 0 * * 8"`, and `Days()` or `DaysOfMonth()` with no arguments gives the five-fields message. | Oracle | `fieldsOf_idem`, `fieldsOf_join`, `fieldsOf_spaceFree`, `Analyze.parseExpr_empty_field`, `Analyze.empty_days`, `itoa_spaceFree`, `list_spaceFree`. `cron/cron.go:44`, `:103-104`. Controls "a field a method left empty is parsed", "the Lean model's spaces leave out U+0085". |
| T8 | The analyzer's table of steps per method writes what the framework's methods write, in their order: `Weekly` is `Daily` then `Sundays`, `MonthlyOn` writes the day before `At`, and so on. Every helper's constants, and every time `At` accepts, parse in their fields, so a chain of only helpers never fails. | Lean + diff | `Analyze.sim_method`, `Analyze.sim_writes`, `Analyze.plain_eq`, `Analyze.daily_eq`, `Analyze.window_eq`, `plainWrites_ok`, `opsConstants_ok`, `atTime_writes_ok`, `Analyze.helpers_parse`. `TestScheduleAgreesWithLean`, `TestLeanRuntimeAgreesWithTheFramework`. Controls "EveryTwoHours writes a step of zero", "YearlyOn swaps its month and day". |
| T9 | The table holds every method of `*schedule.Task` that returns the task, and the constructors every method of `*schedule.Schedule` that makes one. A method it doesn't hold, which a later framework may add, silences the task. | Test | `TestEveryTaskMethodIsInTheTable`, `TestAnalyzeIsSilentPastAMethodTheTableDoesntHold`. Controls "the table drops Blocking", "a method the table doesn't hold writes nothing". |
| T10 | `Check` reports a task's first failed method, else its first field that doesn't parse, as the last method to write it left it. The analyzer reports the same one, at the call that failed or wrote the field. | Oracle | `Analyze.chain_first`, `Analyze.report_call`. `cron/cron.go:153-180` (the Chains cases). Control "a later fail replaces the first". |
| T11 | A method that may have failed with an argument the analyzer can't read silences the task: it may be the first fail, and the fields it would write may differ. | Lean + diff | `Analyze.fail_guard_needed` (`At(?)` then `HourlyAt(60)`: "nine" fails with the time, "09:00" with the minute). `cron/unsure.go:49-52` (analysistest only). Controls "a time it can't read doesn't silence the task", "a Cron it can't read doesn't silence the task". |
| T12 | A field the analyzer can't read silences a report on the fields. | Lean | `Analyze.unknown_field_needed`. `cron/unsure.go:54-56` (analysistest only). |
| T13 | `check`'s kind checks come before the fields: a function needs a name, only commands, programs, and shell scripts send output, only jobs take `OnQueue` and `OnConnection`, and the scheduler's own commands can't be scheduled. Where one may fail, the analyzer is silent. | Oracle | `Analyze.kindPasses_sound`, `Analyze.kind_guard_needed`. `cron/cron.go:127-148` (the Kinds cases), including a quoted `'schedule:run'`, whose first word the ported `split` reads. Controls "the scheduler's own commands pass the kind checks", "a single quote doesn't quote a command's word". |
| T14 | The analyzer takes the registry as holding the task's command, which it can't see. When it doesn't, `Check` fails first with `the application has no command named`, and the report is the problem `Check` gives once the command is registered. | Lean | `Analyze.registry_needed`. `cron/unsure.go` (`reports:missing`, analysistest only). |
| T15 | The message names the task, so the analyzer reports only a name it knows: the `Call` or `Name` constant, the trimmed command line with its arguments quoted, the program line, the shell script, or `%T` of a package-level defined type that isn't generic, or a pointer to one. | Oracle | `Analyze.name_needed`, `Analyze.quoted_ascii`, `Analyze.map_quoted_ascii`. `cron/cron.go:109-120` (the Names cases), `cron/unsure.go` (analysistest only). Control "a pointer job's task is named without its star". |
| T16 | The analyzer reads a string only when it is a valid UTF-8 constant, so the Lean model's lists of runes are every string it reads. | Test | `cron/unsure.go` (`"\xff"`, analysistest only). |
| T17 | The analyzer reads a task built in one statement, from a constructor called as a method value, with any of its methods or the constructor in parentheses. A task in a variable, a method expression, or a call whose arguments are one call of several results, as in `Between(times())`, is silent: that call's arguments aren't one expression per parameter. | Test | `cron/cron.go` (the parenthesized Chains cases, which the oracle runs), `cron/unsure.go` (analysistest only, with a call of several results for every constructor and method of more than one parameter, and for `Days` and `DaysOfMonth`). Controls "a method in parentheses isn't unwrapped", "a call of several results is read as the arguments". |
| T18 | The analyzer's words, `Problem.Message`, the report's `"the task %s: %s"`, and the five fields' names, ranges, and names of values, are the framework's. | Test | `TestScheduleMessagesAreTheFrameworks`, `TestTaskFormatIsTheFrameworks`, `TestFieldsAreTheFrameworks` parse the framework's source. Controls "the analyzer's range words differ from the framework's", "the day of the week ends at 6". |
| T19 | `Schedule.runtime` is what `Check` says of a chain of constants: the error in this area's words, the error of each other problem at the step `Schedule.Other` names, a runtime panic on a negative shift, or none. | Oracle | `TestLeanRuntimeAgreesWithTheFramework` renders each from the framework's formats, read from its source, and requires every outcome, every problem in every field it can be in, and every other step at the 3 seeds `controls.sh` runs, with a function's output before its queue in at least 10 chains a seed. Both diff tests generate every rune `unicode.IsSpace` holds, three that look like spaces, leading and trailing runs, a bare sign, and numbers past the largest int, each at least once (`genFloors`). Controls "the Lean model's spaces leave out U+3000", "the Lean model's Saturday is SAU", "the Lean model's check reads the queue before the output", "the Lean model's runtime drops a registered command". |
| T20 | The oracle runs each case, a schedule function, on a new schedule that registers the fixture's commands, and holds `Check`'s error to the want. It reads the problem after `"the task %s: "` with the task's own name, which may hold `": "`. A case without a want doesn't fail in this area's words. | Oracle | `testdata/oracle/schedule_test.go`, `cron/cron.go` (the task `a: b` in Names, `a: the time b` in Kinds). Controls "the oracle takes any error of Check as the schedule area's", "the oracle cuts the task's name at its first colon". |
| T21 | The analyzer reads a chain only on the `*schedule.Schedule` parameter of a function or method shaped `func(context.Context, *schedule.Schedule)`, which the function never assigns or takes the address of. `laravel.New` calls the functions `Options.Schedule` and `Registrar.Schedule` take with the schedule it checks (`schedule_commands.go:31-70`, `laravel.go:678`). The analyzer can't see whether a function is registered, and takes the shape as the sign, as T14 takes the registry. A schedule made by `schedule.New`, held in a variable, or received by a function of another shape is silent, since `Check` may never run on it. It reads only the statements whose closest enclosing function is the schedule function, as expression statements and `defer` statements. `buildSchedule` calls each schedule function once and then `Check` once (`schedule_commands.go:59-69`), so `Check` sees the tasks the function adds before it returns, a deferred call's included. A closure may run after `Check`, as a task's run function, a hook, or a goroutine does, and then `Check` never sees its task (`parsed` drops the error, and the task is never due). The analyzer can't tell when a closure runs, so it reads none, also one that runs before `Check`. A function of the schedule shape is still taken as registered when a run function calls it later, so its chains are reported though `Check` never sees them. Skipping nested functions of that shape would miss the usual `laravel.Options{Schedule: func(...) {...}}`, itself a closure in `main`. A parameter whose schedule the function overwrites (`*s = ...`) is treated as assigned. | Test | `cron/receiver.go` (analysistest only: on the oracle's schedule `Check` rejects each, including a schedule function's chain on another schedule). `cron/later.go`: `Later`, which the oracle runs (a run function, a `Before` hook, and a `When` check that `Check` never sees, and a deferred chain it rejects), and `Closures` (analysistest only: a goroutine, and closures called or deferred at once, which `Check` may reject). Every oracle case is a schedule function. Controls "a chain on any schedule is read", "a schedule parameter the function assigns is read", "a schedule the function overwrites through its parameter is read", "a function of any two parameters is a schedule function", "a chain in a closure of the schedule function is read", "a deferred chain isn't read". |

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

`scripts/controls.sh` seeds each bug in turn and requires the check after it to fail.
All 81 controls were caught when run in the sandbox on e4a727a. Since then this branch adds ten, which haven't been run in the sandbox yet: "the site list leaves out the root package", "a recorder of a format parameter isn't found", "a recorder through fmt.Sprint isn't found", "an Error method's words aren't sites", "a local declaration ends a function's holders", "a var declaration doesn't start a holder", "a multiple assignment to a recorder's field is allowed", "a composite literal may set a recorder's field", "a want's second pattern isn't read", and "a wrapper's inner words aren't checked". The script names the check for each.

| control |
| --- |
| dedupe keeps the deeper column |
| embed columns lose their prefix |
| a struct reached twice keeps its key |
| a transposition costs 2 |
| ties pick the first name |
| the Lean model's bound is half the runes |
| an option may have an empty value |
| has_one loses of_many |
| a struct queued twice at one depth still counts once |
| dedupe keeps a later column as deep |
| a fix candidate is judged by its own kind |
| the models page shows a report the analyzer doesn't give |
| the models page lists a silent example that reports |
| the factories page shows a report the analyzer doesn't give |
| the scheduling page shows a report the analyzer doesn't give |
| the scheduling page lists a silent example that reports |
| the scheduling page shows two spaces as one |
| a page writes two spaces that HTML shows as one |
| the README names another framework version |
| testdata requires another framework version |
| a second want has no case of its own |
| the README's Overview shows another column |
| a role is added without a case in column |
| HasWith goes on past Relate without its keys |
| a factory of a join row is checked at Create |
| HasWith calls only Relate |
| the factory chain goes on past a call that may panic |
| a null local key stops HasWith at Relate |
| a driver.Valuer key is taken as known |
| a uuid.UUID key is taken as a driver.Valuer |
| the Lean model's factory words differ from the framework's |
| the Lean model's Associated reads a join row |
| the Lean model's read passes a Problem off as unread |
| the Lean model's read gives an unread type another reason |
| the Lean model's model function gives an unread M another reason |
| the Lean model's Create gives an unread M another reason |
| the oracle predicts requireID for an int64 key |
| a struct type in parentheses isn't unwrapped |
| the tag oracle skips a struct type in parentheses |
| a statement no test runs |
| a proof skips the kernel's check |
| a proof file is not imported |
| INVARIANTS.md states another total |
| a site has no row in SITES.md |
| SITES.md has a row for a site that isn't there |
| a want is the words of no row of SITES.md |
| the site list leaves out the imported packages |
| the site list leaves out the root package |
| a recorder's call isn't a site |
| a recorder of a format parameter isn't found |
| a recorder through fmt.Sprint isn't found |
| an Error method's words aren't sites |
| a local declaration ends a function's holders |
| a var declaration doesn't start a holder |
| a multiple assignment to a recorder's field is allowed |
| a composite literal may set a recorder's field |
| a want's second pattern isn't read |
| a wrapper's inner words aren't checked |
| a cron step of zero is taken |
| a step to the largest int panics |
| the day field keeps its L |
| a field a method left empty is parsed |
| a time it can't read doesn't silence the task |
| a Cron it can't read doesn't silence the task |
| a later fail replaces the first |
| the scheduler's own commands pass the kind checks |
| a pointer job's task is named without its star |
| a single quote doesn't quote a command's word |
| EveryTwoHours writes a step of zero |
| YearlyOn swaps its month and day |
| a method in parentheses isn't unwrapped |
| a call of several results is read as the arguments |
| a method the table doesn't hold writes nothing |
| a chain on any schedule is read |
| a schedule parameter the function assigns is read |
| a schedule the function overwrites through its parameter is read |
| a chain in a closure of the schedule function is read |
| a deferred chain isn't read |
| a function of any two parameters is a schedule function |
| the table drops Blocking |
| the analyzer's range words differ from the framework's |
| the day of the week ends at 6 |
| the oracle takes any error of Check as the schedule area's |
| the oracle cuts the task's name at its first colon |
| the Lean model's spaces leave out U+3000 |
| the Lean model's Saturday is SAU |
| the Lean model's check reads the queue before the output |
| the Lean model's runtime drops a registered command |
| the Lean model calls a bad step a bad value |
| the Lean model's spaces leave out U+0085 |
| the Lean model's atoi reads a number past the largest int |

## Missed reports still open

These break no report, since each is a mistake the analyzers don't report. A Missed row of `SITES.md` names one of these, or the issue of the area that plans the check.

| id | missed report |
| --- | --- |
| MR1 | A rule's `Where(embed, v)` with a nil pointer in a variable panics in the framework, as a constant nil does (N12), and isn't reported (`Column.ruleWhere_nil_variable`). |
| MR2 | `Unique[T]()` and `Exists[T]()` without a column take the last part of the validated field's path as the column, and panic when the model has no such column (`model/rule.go:330`). The path comes from the form at Validate time, but its last part is a key of a `validation.Rules` literal or a JSON name of the struct being validated, so the common case is in the source. No analyzer reads it. |
| MR3 | A has_one or has_many default foreign key that the related model lacks is read only by Relate and CreateRelated, so modeltag reports only a `foreign_key=` the tag names. |
| MR4 | FindMorph, Has, and Load of a morph_to relationship panic when `laravel.Options.Morphs` lists no model that implements the interface, or two with one morph name (`model/morph.go:92`, `:97`). `WhereHas` with a type argument that Morphs doesn't list panics in the same way (`model/morph.go:164`). The framework reads Morphs at run time, but it is a composite literal in the application's `laravel.Options` in the common case, so it is in the source, as the tables that `internal/model/tables` reads across packages are. No analyzer reads it. |
| MR5 | Factory's Create on a join row panics in writeSchema's words (`model/write.go:239-246`, from `model.Create`), and no analyzer reports it: Factory's Create isn't a call the analyzers check (`Factory.create_guard_needed`). |
| MR6 | HasWith whose local key is a `driver.Valuer` type reaches AttachWith when `Value` returns nil for the zero value, as `sql.NullString`'s does, and isn't reported, since the analyzer doesn't run `Value` (`Factory.valuer_silent`, `relation/cover_keys.go:75`). |
| MR7 | For, Has, HasOne, and HasWith whose relationship's model has a Problem panic on it, past the checks the analyzer makes or as Relate reads it, and aren't reported (`Factory.complete` needs the model read, `relation/cover_keys.go:112-113`). A through relationship whose first relationship is morph_to panics on the interface's Problem, and isn't reported (`Factory.through_morphTo`). |
| MR8 | Attach and AttachWith whose relationship's model has a Problem panic on it in `joinOf` (`model/attach.go:455`), past the checks the analyzer makes, once Create has inserted M with a key that isn't zero, and aren't reported (`relation/cover_keys.go:114-115`, P20). |
| MR9 | A non-pointer destination (`db/read.go:688`, `db/scan.go:613`) is reached only through direct calls into `db`, which the analyzers don't check. |
| MR10 | A key whose type can't fill the field it is copied to: `Associate` sets the foreign key to the parent's key (`model/associate.go:48`) or a morph_to relationship's type and key columns (`model/morph.go:282`), and Relate's `relater` sets the related model's foreign key and morph type (`model/write.go:224`, `:228`). Whether `assign` takes the value follows from the two fields' types, and no analyzer compares them. |
| MR11 | `Cursor` on a Builder of a type that holds a join row returns an error (`model/clauses.go:215`), which follows from the type. No analyzer checks `Cursor`. |
| MR12 | A `db.Values` value of a type that can't fill its column's field: an encrypted column in a write (`model/encrypted.go:37`), and a column of a model with a `Creating` hook in `FirstOrCreate` or `UpdateOrCreate` (`model/hooks.go:86`). The analyzers check the columns of `db.Values`, not the values' types, except for an embed (E15). |
| MR13 | A command that the application doesn't register fails `Check` with `the application has no command named` (`schedule/task.go:279`). The analyzer takes the registry as holding it, since the commands are registered elsewhere (T14). |
| MR14 | `Save` and `Update`, `CreateRelated` and `CreateManyRelated` on their parent, and `Attach`, `AttachWith`, `UpdateJoinRow`, `Detach`, `Sync`, `SyncWith`, and `Toggle` on their model, and `Attach`, `UpdateJoinRow`, and `Detach` on a related model given in place of a key, return `requireID`'s error when that model's ID is zero (`model/write.go:788`, from `write.go:275`, `:316`, `:168`, `attach.go:451`, `:314`). A model written as a composite literal without its ID, as in `model.Save(ctx, &User{Name: "a"})`, shows the zero ID in the source, and no analyzer reports it. A model read from a query or a variable has an ID only at run time (I2, P20). |
| MR15 | `Relate` and `CreateRelated` return an error when the parent's local key is null (`model/write.go:209`), which happens only for a nil pointer or interface (P12). A parent written as a composite literal that leaves such a key field out shows the nil in the source, and no analyzer reports it. |
| MR16 | URL generation passes the field that a route parameter names, as `{post:slug}` does, to `model.RouteKey` (`urls/urls.go:326`), which returns `has no %s column` when the model lacks that column (`model/route.go:86`). The route pattern and the model are in the source. No analyzer reads them, and #7 plans `FromRoute`'s column check, which panics at `model/model.go:457`, not this one. |
| MR17 | `model.KeyField`'s errors (`model/reflected.go:18`, `:21`, `:24`) reach the user through the queue's `queue:"model"` fields, which #12 plans, and through search's `declare` for a model that `laravel.Options.Searchable` lists (`search/tags.go:23`). #2 reads the key field there but stays silent when it can't be resolved, so no check it plans reports these errors. |
| MR18 | An aggregate (`Sum`, `Avg`, `Min`, `Max`, `CountDistinct`) of a table-qualified column, such as `posts.votes`, that a union (`db/read.go:947`), or a distinct or grouped query (`db/read.go:963`), doesn't select or group by returns an error. The select list, the union, the distinct, and the groups are in the query's chain, and the column is most often a constant, but no analyzer reads `db` query chains. |
| MR19 | `CursorPaginate` or `ChunkByID` with a row type that scans as one value, such as `int64`, `time.Time`, or a `sql.Scanner`, on a query that doesn't read exactly one column returns an error (`db/scan.go:717`). The row type is a type argument, and the select list is in the query's chain, but no analyzer checks direct calls into `db`. |
| MR20 | A struct with a `crypt.Encrypted` field that has no `json:"-"` tag fails every JSON encode with `crypt/encrypted.go:88`'s words, which `Encrypted.MarshalJSON` always returns, once a value of it reaches a JSON boundary such as `web.JSON`, `cache.Put`, or a job. The failure follows from the struct type. No analyzer checks the types that reach a JSON boundary, and #15's planned walker stays silent on a type with a `MarshalJSON` method. |
| MR21 | `rule.Field` or a comparison rule given a pointer to a zero-sized field that shares its address and type with another zero-sized JSON field of the `validation.For` target, such as two exported `struct{}` fields in a row, panics as ambiguous (`validation/for.go:378`). Which fields share an address follows from the struct type. No analyzer checks `validation`, and #5's VALIDATION-1 doesn't list this message. |
| MR22 | Constants given to `crypt` decide its errors: `crypt.ParseCipher` of a name that isn't a supported cipher (`crypt/crypt.go:82`); `crypt.New` of an empty key, a key that isn't valid base64 or has the wrong length, or a previous key that isn't valid (`crypt.go:140`, `:212`, `:218`, `:177`), as APP_KEY and APP_PREVIOUS_KEYS in an Env literal are too (MR29); and a payload given to `Decrypt` or `Encrypted.Decrypt` that isn't a payload, whose MAC matches no key, that doesn't decrypt, or whose value isn't the JSON of T (`crypt.go:131`, `:134`, `:137`, `crypt/encrypted.go:71`). A payload is read at run time in the common case. No analyzer reads `crypt` calls, and no issue plans it. |
| MR23 | A `hash.Hasher` whose `Rounds` is a constant below 4 or above 31 fails every `Make` (`hash/hash.go:149`, `:153`), as a `factory.Faker` with such a `Hasher` panics in `Password` (`factory/faker.go:568`), and `Options.Config` or `Options.Configure` can set `Hashing.Rounds` to one, which BCRYPT_ROUNDS can't, since `config/hashing.go:25` rejects it. `Make` of a constant password longer than 72 bytes returns `hash.ErrTooLong`, whose words its `Error` method gives (`hash/hash.go:59`). No analyzer reads them. #9 lists the faker's case as not planned (R-10). |
| MR24 | `cache.Use` with a constant name that the application has no store for panics with the root package's words (`cache/context.go:35`, from `laravel/caches.go:72`, `:79`, `:96`, `:118`), and the same errors come from CACHE_STORE in an Env literal (MR29). `cache.NewFailoverStore()` with no stores panics (`cache/failover.go:45`). No analyzer reads them, and #3 lists both as not planned. |
| MR25 | `date.Parse` of a constant that isn't a date written as 2026-10-05 returns an error (`date/civil.go:41`), and `pagination.ParseCursor` of a constant that isn't a cursor returns one (`pagination/cursor.go:34`). Their text is read at run time in the common case. No analyzer reads them, and #3 lists a constant `date.Parse` as not planned. |
| MR26 | Values written as constants decide `db`'s errors: `db.In` of an empty slice literal (`db/expand.go:24`); `db.Rows` of a literal with a nil row, a map row without a column it names, or a row whose embedded pointer is nil (`expand.go:119`, `:128`, `:141`); and `db.ParseDirection` of a constant other than asc or desc, whose `DirectionError` words its `Error` method gives (`db/query.go:1270`). No analyzer reads direct calls into `db` (MR9), and #10 lists data-dependent failures as not planned (R-4, R-11, R-16, R-17). |
| MR27 | A database URL written as a constant, in a `db.Config` literal given to `db.Open` or `db.CreateDatabase`, or as DATABASE_URL, DB_WRITE_URL, or DB_READ_HOSTS in an Env literal (MR29), decides the errors for a URL that isn't one, a scheme that no driver in `Options.Drivers` opens, a read host without a URL to take the rest from, a URL that names no database to create, a dialect `CreateDatabase` doesn't create, and an in-memory SQLite database that can't be dumped (`db/db.go:330`, `:342`, `:348`, `:512`, `db/replicas.go:28`, `:51`, `:62`, `db/migrate.go:408`, `:412`, `:422`, `db/schema_dump.go:149`, `:237`, `:271`), and the root package wraps them for a named connection (`laravel/laravel.go:868`). No analyzer reads URLs, and #10 lists URL errors as not planned (R-8). |
| MR28 | A dialect-only feature on a connection whose URL is a constant naming another dialect (MR27) fails: a JSON contains check on SQLite (`db/json.go:270`), a set, vector, full-text, spatial, or vector index column or index (`db/schema_blueprint.go:326`, `:345`, `:449`, `:461`, `:473`), changing a column to a generated one on PostgreSQL (`db/schema_grammar.go:228`), user-defined types off PostgreSQL (`db/schema_inspect.go:132`), full-text search and its modes (`db/search.go:123`, `:156`), vectors (`db/vector.go:133`), and a returning clause on MySQL or MariaDB (`db/write.go:710`). No analyzer reads the dialect, and #10 lists dialect-only features as not planned (R-1). |
| MR29 | Configuration written as constants decides the errors that the configuration's readers record and that the root package returns for it at startup: an Env built from a constant map, by `config.NewEnv`, `Env.With`, `laraveltest.Env`, or as `Options.Env`, and the fields set on `Options.Config` or in `Options.Configure`. They cover a required variable that is unset (`config/env.go:171`), Laravel Cloud's JSON variables (`config/filesystems.go:181`, `config/queue.go:170`), the MEILISEARCH_ variables (`config/search.go:109`, `:114`, `:118`), a missing encrypter for an encrypted column (`db/values.go:154`), a pool too small for the migration lock (`db/migrate.go:361`), and the root package's errors for broadcast connections, cache, feature, session, and workflow stores, database connections, log channels, mail disks, queue connections and queued listeners, and Reverb (`laravel/broadcasting.go`, `caches.go`, `laravel.go`, `listen.go`, `log.go`, `mailers.go`, `queues.go`, `reverb.go`, `workflows.go`, `queue_commands.go`, `schedule_commands.go`). No analyzer reads configuration. #11 plans only a value that a parser rejects (APP-34, `config/env.go:231`), and lists the values of DB_CONNECTION, SESSION_DRIVER, CACHE_STORE, and LOG_CHANNEL, an empty connection URL, and literal log channels as not planned. |
| MR30 | Command-line arguments given as constants to `App.Call` decide the errors of the root package's commands for them: a bad option value or a missing or unexpected argument (`laravel/command.go:162`, `:419`, `:601`, `:652`, `:659`, `:666`, `:680`, `:682`, `laravel/builtin.go:125`, `:127`, `laravel/queue_commands.go:82`, `laravel/workflows.go:87`, `:97`), a name that `make:command`, `make:job`, or `make:migration` rejects (`laravel/make_command.go:48`, `:53`, `laravel/make_job.go:116`, `:124`, `:128`, `laravel/migrate.go:523`, `:526`), a connection, seeder, view namespace, or view the application doesn't have (`laravel/migrate.go:311`, `:314`, `laravel/queue_commands.go:202`, `:329`, `:425`, `laravel/seed.go:138`, `:141`, `laravel/vendor_publish.go:41`, `:67`), a command that the configuration doesn't support (`laravel/queue_commands.go:350`, `:471`, `laravel/reverb.go:55`, `:59`, `laravel/schedule_commands.go:373`), and `key:generate` without `--force` once a key is set (`laravel/builtin.go:346`). The real command line isn't in the source. No analyzer reads `App.Call`. #11 plans only an unknown command name (APP-35), and lists the `make:*` and `vendor:publish` name rules as not planned. |
| MR31 | `laravel.Options` and a package's `Register` written as constants decide startup errors that no issue plans: an `Options.SocialProviders` entry without a `User` function (`laravel/laravel.go:935`), a package's social provider name that another package took (`laravel/package.go:269`), and two packages with one services type, or one package that registers a type twice (`package.go:310`, `:312`). `package.go:571` wraps these with the rest of a package's problems. No analyzer reads them. #11 lists two packages with one services type as not planned, and #6's AUTH-11 covers only a reserved provider name and a missing `User`. |
| MR32 | `validation` panics on nil values that a constant gives: a `FieldRules` type of the user's own whose field reference is a nil interface (`validation/for.go:367`), `rule.Field` or a comparison rule given a typed nil pointer such as `(*string)(nil)` (`for.go:371`), and a validated composite literal whose embedded interface or pointer that defines `Rules` is nil (`validation/structs.go:310`, `:385`). Pointers and values are nil at run time in the common case. No analyzer checks `validation`. #5 plans only `&x.f` (VALIDATION-1) and a typed nil target of `For` and `Validate` (VALIDATION-22), and lists nil embeds as not planned. |
| MR33 | `Unique().Alphanumeric(n)` and `Unique().Number(min, max)` panic once one faker has given out nearly every value (`factory/faker.go:672`, `:697`). With constant bounds and a constant `Count` that asks for more values than the bounds hold, the panic follows from the source. No analyzer reads it, and #9 lists it as not planned (R-9). |

# Invariants

This file lists every invariant the analyzers rely on, with how each is checked.
The rows start from an independent enumeration that did not read `proof/`.
They are updated to the code on `main`, and grouped by family.
The families A to N are of the model area, `go.laravel.com/model`, P of the factory area, `go.laravel.com/factory`, T of the scheduling area, U of the auth area, `go.laravel.com/auth`, K of the validation area, `go.laravel.com/validation`, Q of the queries of `go.laravel.com/db`, R of the route area, `go.laravel.com/routing`, W of the web area, `go.laravel.com/web`, J of the jobs of `go.laravel.com/queue` and the workflows of `go.laravel.com/workflow`, SE of the search area, `go.laravel.com/search`, O of the application area's background work, M of its services, prompts, commands, and keys and values, MW of the writes of models that go wrong without a message, X of the context that every package of the framework takes, Z of the events area: the notifications of `go.laravel.com/notification`, the events of `go.laravel.com/event`, and the broadcast channels of `go.laravel.com/routing`, Y of the values that the framework stores as JSON, and SD of the infrastructure area: the paths of `go.laravel.com/storage` and the decimals of `go.laravel.com/numeric`. A later area adds its own families after them, each with a letter of its own. `scripts/check-invariants.py` reads the families from the tables, so a new family needs no other change.

## Status key

| Status | Meaning |
| --- | --- |
| Lean | A theorem in `proof/LaravelGoLint` states it: in `Core/` for what every area shares, in `Model/` for the model area, in `Factory/` for the factory area. The model is a port, tied to Go by reading only. |
| Lean + diff | A theorem states it, and a `leanmodel` test compares the port with the Go code. The model program is `proof/Main.lean`. |
| Oracle | The real framework checks it. Either `testdata/oracle` runs each case and requires the framework's panic to match one of its want comments in full, and every want to be the panic of some case (for a tag, the panic of some type under that type's name), or `TestReaderAgreesWithTheFramework` (build tag `schemaoracle`) compares the Reader with the framework on random struct types, or `TestWalkAgreesWithTheFramework` (build tag `schemaoracle`) compares the walk over a form's type with the framework's on random forms, or `TestLookupAgreesWithTheFramework` (build tag `schemaoracle`) compares the lookup of a field pointer with the framework's on random forms, or `TestReadAgreesWithTheFramework` (build tag `schemaoracle`) compares the reader of searchable models with the framework on random models, or `TestLeanRuntimeAgreesWithTheFramework` (build tag `factoryoracle`) compares the Lean model of the framework's factory methods, `Factory.runtime`, with the framework on generated calls. For Q31, `TestAQueryWithAnOuterContextRunsOutside` asks the framework where each query ran. |
| Test | Only a Go test that doesn't run the framework checks it: an `analysistest` fixture, or a test that type-checks or parses the framework's source through `internal/framework`. |
| Out of scope | Not checkable here, for the reason given. |
| Open | Nothing checks it. The row says what would. |

A row's evidence column names every check that applies. The status is the strongest one.
Fixture paths are under `testdata/model/`, in family P under `testdata/factory/`, in family U under `testdata/auth/`, in family R under `testdata/route/`, in family W under `testdata/web/`, in family J under `testdata/queue/`, in families O and M under `testdata/app/`, in family SE under `testdata/search/`, in family X under `testdata/appcontext/`, in family Z under `testdata/event/`, in family Y under `testdata/json/`, and in family SD under `testdata/infra/`.

> [!NOTE]
> `relation.go:226-241` is `OrderUnsure`.
> The oracle doesn't run it, so its cases are checked by `analysistest` only.
> The tag triggers for `Cyclic`, `cyclicEmbeds`, `Loop`, `LoopPart`, `EmbedMemberRole`, `PromotedRow`, `NoKeyRow`, and `UnnamedScope` are empty, for the same reason.

## Counts

| Status | Rows |
| --- | --- |
| Lean | 24 |
| Lean + diff | 39 |
| Oracle | 378 |
| Test | 139 |
| Out of scope | 2 |
| Open | 0 |
| Total | 582 |

`scripts/check-invariants.py` recounts them from the tables, skipping the violations table, and fails when a count or the total above is wrong. It holds the Controls table to `scripts/controls.sh` too. `test_all.sh` and CI run it.

## How the links chain

Each link checks one step from the framework to a report.

1. **Lean proves the model.** A theorem shows that a port of the analyzer agrees with a port of the framework. Some prove a property instead, such as strict progress. `proof/verify.sh` builds every file and fails when a theorem in `proof/Axioms.lean` rests on an axiom beyond Lean's standard three.
2. **Diff tests tie the model to Go.** `internal/suggest/lean_test.go`, `internal/model/check/lean_test.go`, `internal/model/schema/lean_column_test.go`, `internal/model/schema/lean_relation_test.go`, `internal/schedule/chain/lean_test.go`, `internal/schedule/tick/lean_test.go`, `internal/route/uri/lean_test.go`, `internal/validation/form/lean_test.go`, and `internal/json/encode/lean_test.go` send thousands of generated inputs to `proof/Main.lean` and to the Go function. Any difference fails the test.
3. **The oracle ties Go to the framework.** `testdata/oracle` runs each fixture case against `go.laravel.com`. A case with want comments must panic with a message one of them matches in full, and each want must be the panic of some case, since a call with several mistakes panics at only one. A case without one must not panic with the framework's own message. A case of a dropped result has no message: `TestADroppedCopyHasNoEffect` compares what the framework does with the call and without it. A query in a transaction may have no message either: `TestAQueryWithAnOuterContextRunsOutside` asks the framework where each query ran. `internal/model/schema/oracle_test.go` does the same for schema reading on random types, `internal/search/declared/oracle_test.go` for searchable models, `internal/model/check/runtime_oracle_test.go` for `Factory.runtime`, the Lean model of the framework's factory methods, on generated calls, and `internal/schedule/chain/runtime_oracle_test.go` for `Schedule.runtime`, the Lean model of the scheduler's `Check`, on generated chains. `internal/schedule/tick/runtime_oracle_test.go` does so for `Tick.runtime`, the Lean model of `checkTicks`, on generated lists of ticks. A schedule case must make `Check` fail with an error a want matches in full, in place of a panic, and a case of ticks must make `laravel.New` fail with every want, and no other error of a tick.
4. **Controls show each check can fail.** `scripts/controls.sh` seeds a known bug, runs the check, and fails if the check still passes.

> [!IMPORTANT]
> A Lean row without a diff test is tied to Go by reading.
> Path, Column, Table, Check, Call, Monotone, the aggregate half of Tag, and the walk in Fix have no diff test.
> Factory's model is tested on both sides: `TestFactoryAgreesWithLean` holds the analyzer to `Factory.analyze`, and `TestLeanRuntimeAgreesWithTheFramework` holds the framework to `Factory.runtime`, on one generator. It compares a call exactly where `Factory.reachesTail` is false. A panic in words the analyzer doesn't give, `.other`, carries the step that panics (`Factory.Other`), and must be the framework's panic at that step, rendered from the framework's format. A call that reaches a model function's tail, which the model leaves open, must do what the oracle predicts from the world, in the scoped silence of P20. Its unread type is a Loop whose tag the framework panics on, which the analyzer's side reads too, so `Schema.unread` is tested on both sides.
> The scheduler's model is tested on both sides too: `TestScheduleAgreesWithLean` holds the analyzer to `Analyze.analyze`, and `TestLeanRuntimeAgreesWithTheFramework` in `internal/schedule/chain` holds `Check` to `Schedule.runtime`, on one generator, exactly on every chain. Every problem of `Check` is this area's, rendered from the framework's format, but for the unregistered command, `.noCommand`, which the analyzer leaves out (T14).
> The model of a route's path is one port for both sides, since the analyzer's parser is the framework's own: `TestTheParserIsTheFrameworks` holds `internal/route/uri` to the framework's source, and `TestProblemAgreesWithLean` holds the model to `internal/route/uri`.
> The model of the walk over a form's type is one port for both sides too, but for where each stops: `TestWalkAgreesWithLean` holds it to `internal/validation/form`, and `TestWalkAgreesWithTheFramework` holds `internal/validation/form` to the framework.
> The model of what JSON can't hold is tied to `encoding/json/v2` in two steps: `TestFindAgreesWithLean` holds `internal/json/encode` to `Json.Encode.find`, and `TestFindAgreesWithJSON` holds it to json/v2. `Json.Encode.Encodes`, which says when a value encodes, is tied to json/v2 by reading.
> No other test runs Lean's model of the framework: every other framework-side definition is tied to go.laravel.com by reading.
> For those, the oracle fixtures named in the row are the only run-time link to the framework.

## S. Global contract

| id | statement | status | evidence |
| --- | --- | --- | --- |
| S0 | Each diagnostic names a check that fails: with the call's other mistakes fixed, every order the framework may take panics with it, in the framework's words. The first diagnostic of a call is the first panic of some run. A later one need not be (`With("a", "b")` with both wrong). When unsure, the analyzer stays silent. A diagnostic of `builderresult` names no failure, since the framework ignores the call without a message. R10 is its contract. Nor does one of `keyvalue`, whose contract is M17. One of a database rule names a failure in our words, since the framework's don't tell what is wrong. K22 is its contract. So does one of an upload rule (K27), a date rule (K40), or a size rule (K35), and one of `rule.Distinct` names a rule that never fails (K26). One of a text or list rule, a comparison of a field with itself, arguments that no value passes, or a rule's unseen method is in our words too (K48 to K52). One of a migration file names a warning, and a migration that never runs (Q29). One of a `SearchNeedsReindex` whose parameter is no struct names a panic of reflect's, in our words (SE6). One of `dbtransaction` names a query outside its transaction, in txbypass's words. Q31 is its contract. | Oracle | `Check.genuine_run`, `Check.head_reports_run`, `Check.stopped_genuine`; `Check.s0_too_strong` refutes "every diagnostic is a first panic". `TestFrameworkPanicsExactlyWhereTheAnalyzersReport`, `TestFrameworkPanicsOnExactlyTheTagsReported`, `TestReaderAgreesWithTheFramework`. |
| S1 | Every panic and fixed error of `model`, `factory`, `schedule`, `task`, `auth`, `validation/rule`, `routing`, `middleware`, the root package `go.laravel.com`, and the `go.laravel.com` packages the first eight import, and of `console`, has one row in `proof/SITES.md`: Reported by analyzers, under rows of this file; Missed, when constants in the user's source can decide it, under issues or items of "Missed reports still open"; Out of scope, when they can't; or Internal, each with its reason. A fixed error includes the words of an error type's `Error` method, and those it builds in a variable that it returns. Each pattern of each want of the fixtures is the words of a row Reported by its analyzer, and a want inside a wrapper's words, such as `the task %s: %s`, counts only when its inner words are too. The wants of the fixture packages `builder`, `database`, `dated`, `distinct`, `upload`, `size`, `untext`, `selfsame`, `bounds`, and `custom` are in our words (R10, K22, K40, K26, K27, K35, K48 to K52), those of `conflict` in the words of `net/http` (R20), those of the packages called `migrations` in the words of a warning (Q29), those of `user`, `registered`, `paired`, `locked`, `unitless`, `delayed`, `clicked`, `routed`, `empty`, `above`, `method`, `listener`, `reindex`, `bound`, `held`, `requested`, and `server` in our words too (U8, M1, M17, SD7, SD9, SD10, Z20, Z21, Z7 to Z11, SE6, Q44, MW1, MW4, MW6), and those of `transaction` in the words of txbypass (Q31), and are left out. The words inside `routing.Matches: %v` are `regexp`'s (R24), and need no row. | Test | `TestEverySiteHasARow` (`internal/sites`) finds the packages and the sites in the framework's source and fails on a site without a row, a row without a site, an id this file doesn't have, a Reported row that no want of its analyzer's fixtures gives the words of, and a want pattern that no Reported row gives the words of. `TestEnumerateFindsRecorders` holds the enumeration to recorders, of its own package and of another, holders, error types, and the shapes it must fail on, `TestReadWantsReadsEveryPattern` to every pattern of a want, and `TestUnreportedPeelsWrappers` to a wrapper's inner words. Controls "a site has no row in SITES.md", "SITES.md has a row for a site that isn't there", "a want is the words of no row of SITES.md", "the site list leaves out the imported packages", "the site list leaves out the root package", "a recorder's call isn't a site", "a recorder of another package isn't found", "a recorder of a format parameter isn't found", "an Error method's words aren't sites", "a message an Error method returns in a variable isn't a site", "a local declaration ends a function's holders", "a var declaration doesn't start a holder", "a variable that starts empty isn't a holder", "a verb with words after it takes words", "a recorder's format doesn't wrap an err", "a recorder's wrapper counts without its inner words", "fmt.Errorf or errors.New as a value is allowed", "a multiple assignment to a recorder's field is allowed", "a composite literal may set a recorder's field", "a want's second pattern isn't read", "a wrapper's inner words aren't checked", "the reports of builderresult need rows in SITES.md", "the words of regexp inside routing.Matches's need a row in SITES.md". |
| S40 | The wants of the fixture packages `stored`, `exposed`, `claimed`, `whole`, `loosens`, `kit`, `inline`, `stripped`, `assigned`, `dropped`, `chosen`, `unheard`, and `notifier` are in our words (U40, U42, M40, SD40), and are left out of S1. | Test | `silent` in `internal/sites/sites_test.go` names each package, and `TestEverySiteHasARow` fails for a want whose package has no entry. |

## A. Columns

| id | statement | status | evidence |
| --- | --- | --- | --- |
| A1 | The Reader's columns equal `db.Fields(t)`'s, in order, when `db.Fields` doesn't panic. | Oracle | `TestReaderAgreesWithTheFramework` compares the columns. `column.go:30` lists User's columns in full. |
| A2 | A field with db tag name `-`, or with any model tag, `model:"join"` included, has no column. | Oracle | The random oracle writes `db:"-"`. `column.go:30` (User's model-tagged fields). `column.go:91` (BoxRole's join field). |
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
| A12 | Reading columns and embeds ends on every type, a struct that reaches itself included. | Test | `models.go:161` Node, built only at `column.go:108`. `tag.go:263-285` Cyclic, cyclicEmbeds, Loop. The framework overflows its stack on these, so the oracle can't run them. |
| A13 | The model has its key when `FieldByName("ID")` finds a field and a kept column has its index. | Oracle | The random oracle's "model: a model's key" outcome. `column.go:99` Diamond, `column.go:100` NoID. |
| A14 | `columnFieldByName` is reflect's `FieldByName`: the one path to the name at the shallowest depth, with paths counted with multiplicity. | Lean + diff | `Fields.fieldByName_spec`, `Fields.diamond_no_key`. `TestFieldByNameAgreesWithLean`. Controls "a struct reached twice keeps its key" and "a struct queued twice at one depth still counts once". |
| A15 | `firstColumnOf(T)` is `db.Fields(T)[0].Column`, or `""` when T has no columns. | Oracle | `column.go:31` (`address_street`), `:95` (`total_amount`), `:111` (Bare, no report). |

## B. Embeds, join rows, tables, read order

| id | statement | status | evidence |
| --- | --- | --- | --- |
| B1 | `embedsOf` lists each `db:",embed"` field, in field order, with column `cmp.Or(tag, Snake(name))`. | Oracle | `column.go:31`, `:32`, `:65`, `:95`. |
| B1b | `embedsOf` recurses through anonymous structs and unexported pointers, and doesn't skip `db:"-"` or model-tagged fields. | Oracle | `column/cover_open.go:19-25` (DeepEmbeds: an embed in an exported embedded struct, in an unexported pointer, tagged `db:"-,embed"`, and on a belongs_to). |
| B2 | `HasEmbed` and `EmbedFirst` take the first embed of a column. | Oracle | `column/cover_open.go:13-16` (TwoTotals: two embeds called total, Money then Coin. The operator message names `total_amount`, and the value message `models.Money`). |
| B3 | The embed operator message suggests `column_first`. | Oracle | `column.go:31`, `:95`. |
| B4 | A type holds a join row iff a field's model tag is exactly `join`. | Oracle | `column.go:84`, `:102`, `:103`. |
| B5 | A join row of two fields, an exported embedded struct and a struct tagged `model:"join"`, is read as a join row. | Oracle | `column.go:91` (BoxRole), `:103` (UserRole). |
| B5b | A join row of another shape gets the framework's shape message. | Oracle | `column/cover_schema.go:13` (BadJoin, a third field). `column/cover_open.go:29` (PtrJoin, an embedded pointer), `:30` (PtrRowJoin, a pointer join row). `:28` is the silent neighbour. |
| B6 | A join row takes the embedded model's name and relationships. Its columns leave out the join field. | Oracle | `column.go:91` (`Box[int]`, columns `id, name, value`). `relation.go:70`. |
| B7 | The default table is `str.Plural(str.Snake(name))`, with reflect's name, the embedded model's for a join row. | Oracle | `column.go:33`, `:36`, `:91` (`box_ints`). `Table.sound` takes `plural` as a parameter. |
| B8 | `TableName` overrides the table iff `*T` has `TableName() string`, with the predeclared `string`. | Oracle | `column.go:37-39` (Land). `column.go:93-94` (Widget's `tableName` result is ignored). Method sets are outside the Lean model. |
| B9 | With an override, the table is the constant the tables fact read, else unknown. It is never a guess. | Lean | `Table.sound`, `Table.known_iff`, `Table.completeWhere`. `column.go:36-39`. |
| B10 | The tables fact records a method whose body is one `return <constant string>`. | Test | Land and Routed in `models.go`, through `column.go:37-39` and `:116-117`. AST rules are outside the Lean model. |
| B11 | The Reader follows `readSchema`'s steps in order. These are pointer, non-struct, join row shape and columns, hooks, embeds, `db.Fields`, key tag, missing key, `RouteKeyName`, and relationships. | Oracle | `TestReaderAgreesWithTheFramework` (first problem). `column.go:98-116`. `tag.go:290-303`. |
| B12 | The kind in the non-struct message is reflect's for `int`, `byte` (`uint8`), and `unsafe.Pointer`. | Oracle | `column.go:101`, `:104`, `:105`. |
| B12b | B12 holds for slices, arrays, maps, chans, funcs, interfaces, and pointers to non-structs. | Oracle | `column/cover_open.go:34-41`. `:33` is the silent neighbour. |
| B13 | Column Issues come before the missing key. | Oracle | `tag.go:290` NoKeyEmbed. |
| B14 | `Read` returns nil for an instance, for a type that holds a type parameter, and for one declared in a generic function, whose name isn't known (G4). | Test | `relation.go:172-188`, `column.go:89`, `tag.go:351`, and `LocalUnsure` in `relation/local.go`, `column/local.go`, and `tag/local.go`. `Table.generic_none` models the nil. Control "a model declared in a generic function is read". |
| B14b | `Read` returns one cached `*Model` per `types.Type` value. A named type is one value however often it is evaluated. An unnamed type written twice, such as `*User`, is two values, and is read twice. | Test | `TestReadReadsEachTypeOnce` (unit test). The cache is keyed by the value, not by `types.Identical`, so the unnamed case costs only a second read: `readModel` gives the same schema. |
| B15 | `HasTypeParam` ends, and finds a type parameter through type arguments, fields, pointers, slices, arrays, and maps. | Test | `relation.go:177` (field `*T`), `tag.go:351`. |
| B16 | No name is checked on a model with a Problem, Issues, or Opaque set. | Test | `column.go:98-116`: no column report follows a model problem. |
| B17 | A join row's `Model` is the embedded struct type. Otherwise `Model` is the type. | Test | `column.go:90-91`, `relation.go:70`. |

## C. Relationship tags and aggregates

| id | statement | status | evidence |
| --- | --- | --- | --- |
| C1 | `relationTagOptions` lists the framework's options per kind, in order. | Lean + diff | `Tag.takes`. `TestRelationTagOptionTablesAgreeWithLean`. Control "has_one loses of_many". `tag.go:84` lists has_many's options. |
| C2 | `aggregateKinds` equals the framework's table. | Test | `TestAggregateKindsAreTheFrameworks` parses the framework's `aggregateKinds` (`relation.go:64`) and requires the same keys and values as `aggregate.go:22`. `Tag.aggregateKinds` in the Lean model is a third copy, which no test compares. |
| C3 | `count` is an aggregate. `fn=target`, with `fn` another `aggregateKinds` key, is an aggregate split at the first dot. Anything else is a relationship. | Lean | `Tag.tagged_same`. `tag.go:122`, `:135`, `:141`, `:147`. |
| C4 | A relationship's first problem is the framework's. The order is related type, each option, a missing name, then through's two parts. | Lean + diff | `Tag.relation_same`, `Tag.relatedType_same`, `Tag.same_problem`. `TestRelationTagOptionsAgreeWithLean` compares the options only; the related type is tied to Go by reading and by `tag.go:64-79`. Control "an option may have an empty value". `tag.go:84-111`. |
| C5 | The related type fits the kind. morph_to takes an interface, one kinds a pointer to a struct, many kinds a slice of structs. Kinds without a join table reject a join row. | Oracle | `tag.go:69`, `:74`, `:79`, `:116`, `:322-346`. |
| C6 | A repeated option keeps its last value. | Lean + diff | `Tag.option_final`, `Tag.option_untaken`. `TestRelationTagOptionsAgreeWithLean`. `tag.go:248`. |
| C7 | A relationship's name is `str.Snake` of the field name. | Oracle | `relation.go:40`, `relation.go:145-146`. |
| C8 | Aggregates are checked after every relationship, in field order, with the framework's checks and words. | Lean | `Tag.aggregate_same`, `Tag.aggregates_same`, `Tag.relationsOf_first`. `tag.go:122`, `:130`, `:135`, `:141`. |
| C9 | count takes an integer other than `uintptr`. sum takes a number, avg a float, exists a bool, min and max anything, after one pointer. | Lean | `Tag.fits_same`. `tag.go:147`, `:153`. |
| C10 | An aggregate of a broken relationship gives no Issue. | Lean | `Tag.broken_skipped`, `Tag.reported_stable`, `Tag.broken_would_be_wrong`. `tag.go:242`. |
| C11 | A lookup by name finds the last relationship of the name, as `relationByName` does. | Oracle | `relation.go:145-146` (Twin), `relation.go:45` (Dup). `Path.find` models it. |
| C12 | A relationship field has at most one Issue, and `Relations` leaves out a field with one. | Test | Each `tag.go` field has one want, and `analysistest` fails on an extra diagnostic. |
| C13 | `OfManyColumn` is the column of `max:` or `min:`, else `""`. | Oracle | `tag.go:237`, `:450`. |

## D. The calls table

| id | statement | status | evidence |
| --- | --- | --- | --- |
| D1 | Each `Arg.Index` is the parameter's index in the framework's signature. | Test | `TestSpecsFitTheFrameworksSignatures` type-checks `go.laravel.com/model` and requires each spec to be of a function the framework has, found through `specOf`, with each Arg a parameter named as its role says (relation, column, operator, and so on), and Operator, Value, NilValue, and Parent parameters of the types the checks read. `TestEveryNameParameterHasASpec` requires every string parameter named like a column or a relationship to have an Arg, or a reason in its `unchecked` list. It found no missing spec. |
| D2 | Each role checks a name as the framework's function does. | Oracle | `relation.go:39-56`, `column.go:28-75`, `column.go:158-163`. |
| D3 | `Shape` matches the parameter type: One on `string`, Variadic on `...string`, List on `[]string`, Keys on `db.Values`, FullText on `db.FullText`. | Test | `TestSpecsFitTheFrameworksSignatures`. |
| D4 | `NotMorphTo` marks the functions that panic on a morph_to relationship. HasCount and HasCountWhere check it after the count operator (`check.go:162`), and `kind` checks it for the WhereRelation family and CreateRelated (`check.go:409-419`). | Oracle | `relation.go:78`, `:142`, `:168`, `:200`, `:204`, `:206`. |
| D5 | `JoinTable` marks the join table writes, and the message names the function. | Oracle | `relation.go:100-102`, `:114`, `:145`. Only AttachTo, DetachFrom, AttachMissingTo, and Sync have fixtures. |
| D6 | WhereBelongsTo and OrWhereBelongsTo use the method message. Associate and Associated use the function message. | Oracle | `relation.go:118-137`, `:146`, `:195-196`. |
| D7 | `SameModel` marks the functions that call `checkRelated`, with `said(name)` in the message. | Oracle | `relation.go:68`, `:72-74`, `:77`, `:167`, `:207`. |
| D8 | `ExactModel` marks Relate, CreateRelated, and CreateManyRelated. | Oracle | `relation.go:82`. Only CreateRelated has a fixture. |
| D9 | `Parent > 0` implies `Want == Parent`. `Operator > 0` is the argument after a WhereColumn or RelatedColumn, and excludes `Compares`. `NilValue > 0` needs a WhereColumn. | Test | `TestParentAndOperatorFitTheirSpecs`. |
| D10 | A spec with RelatedColumn or AggregateColumn has one relation argument, a single string. AggregateColumn appears iff `Aggregate` is sum, avg, min, or max. | Test | `TestRelatedColumnsHaveOneRelationship`. |
| D11 | `calls.Of` finds the origin function, shifts arguments for a method expression, and reads T and R. | Oracle | `column.go:96-97` (method expressions). go/types is outside the Lean model. |
| D12 | Method specs of the model package come only from Builder, UniqueRule, and ExistsRule. | Test | `TestMethodSpecsAreOfBuilderAndRules`: `specOf` gives no other type's method a spec, every `builder` key is a method of Builder, and every `rule` key one of UniqueRule or ExistsRule. |

## E. The call checks

| id | statement | status | evidence |
| --- | --- | --- | --- |
| E1 | The analyzer is silent on an unknown or generic T, a non-constant string, a variadic call with `...`, and a list that isn't a literal. | Test | `relation.go:47-48`, `:165`, `:172-188`. `column.go:35`. |
| E2 | Names are checked only on a Usable T. A function that reads T stops at T's problem. | Oracle | `column.go:98-105`, `:113-116`, `:125-139`. |
| E3 | `modelProblem` gives the framework's words for a join row in Unique and Exists, the Query family, and the writes. | Oracle | `column.go:84`, `:102-103`, `:125-139`. |
| E4 | A dotted path is reported iff the framework panics on it, when every model on the path is readable. | Lean | `Path.sound`, `Path.sound_check`, `Path.complete`, `Path.agree`, `Path.empty_panics`, `Fix.walkFrom_silent_iff`. Completeness also needs the framework to read every model the analyzer finds Usable, which the schema oracle covers. `relation.go:40-46`, `:50`, `:208-209`. |
| E5 | `relation()` returns nil iff it reported, or a hop model is unknown or not Usable. | Test | `relation.go:39-50`. |
| E6 | `kind` and `aggregate` run only for a relationship that was found, so each report names a mistake of its own. | Lean | `Check.genuine`, `Check.guard_needed`, `Check.reportedStrict_reported`. `relation.go:161-171`. |
| E7 | `kind()` gives the framework's words for NotMorphTo, JoinTable, Parent, and Child. | Oracle | `relation.go:78`, `:83-85`, `:100`, `:114`, `:118`, `:123`, `:133`, `:142`, `:146`. |
| E8 | CreateRelated's belongs_to report needs a Usable related model and a known R that matches. | Oracle | `relation.go:83`. `relation.go:235-236` are analysistest only. |
| E9 | `aggregate()` needs a field with the exact function and column. A non-constant column is silent. | Oracle | `relation.go:161-171`. |
| E10 | For SameModel, a morph_to needs `*R` to implement the interface. Otherwise R's model must equal the relation's. An R with Issues is silent. | Oracle | `relation.go:68-77`. `relation.go:237` is analysistest only. Implements is outside the Lean model. |
| E11 | The function form of `parent()` peels one pointer. morph_to needs Implements, belongs_to needs identity. | Oracle | `relation.go:116-122`. |
| E12 | The method form of `parent()` checks the pointer before the kind. | Oracle | `relation.go:130-137`, `:195-197`. |
| E13 | A column is cut at `->`, trimmed, and split at the first `.`. A qualified name is checked only against the known model table. | Lean | `Column.soundName`, `Column.completeName`, `Column.soundWhere`, `Column.completeWhere`, `Column.soundRuleWhere`, `Column.completeRuleWhere`, `Column.soundWrite`, `Column.completeWrite`, `Column.agreeField`, `Table.soundWhere`, `Table.completeWhere`. `column.go:33-41`. |
| E14 | WhereColumn checks the embed. The operator comes from the operator argument, or from `Spec.Compares` for the WhereEq family. A constant operator other than `=`, `""` included, is reported, except on an embed with no columns. On `=`, a value whose static type is known, spellable, not an interface, and not the embed's type or a pointer to it is reported. | Oracle | `Column.soundWhere`, `Column.completeWhere`, `Column.where_value_unknown`, `Column.where_operator_unknown`, `Column.where_empty_operator`. `column.go:31`, `:95`, `:111`. `cover_embed.go:20-57`. `EmbUnsure` is analysistest only. |
| E15 | Write and create columns accept an exact embed. A value of the wrong type for an embed is reported first and stops the call. Increment and Decrement on an embed are reported, since they write a `db.Expr`. | Oracle | `Column.soundWrite`, `Column.completeWrite`, `Column.increment_embed`. `column.go:65-75`, `:141-150`. `cover_embed.go:62-67`. |
| E16 | The column message is the framework's, with the name it looked up. | Oracle | Every column want, matched in full. |
| E17 | A related or aggregate column is checked only on a found, known relationship that isn't morph_to, with a Usable model. An aggregate column also needs the field. | Oracle | `column.go:49-52`, `:162-163`. `relation.go:165`, `:170-171`. |
| E18 | `countOperators` equals the keys of the framework's `counts`. | Test | `TestCountOperatorsAreTheFrameworks` parses the framework's `counts` (`relation.go:948`) and compares its keys with `countOperators`. Fixtures cover `>=`, `!=`, `like`, and `=>` only. |
| E19 | Every reported check fails in the framework. The first report is the framework's panic when the analyzer decides each earlier check. | Lean | `Call.sound`, `Call.each_reported_fails`, `Check.sound`, `Check.genuine`, `Check.first_report`, `Check.head_reports`. The oracle requires each case's panic to match one of its wants. |
| E20 | modelcolumn and modelrelation report disjoint diagnostics. | Test | Each analysistest package runs one analyzer, and an extra diagnostic fails it. |
| E21 | Knowing more never takes a report back. | Lean | `Monotone.analyze_mono`, `Monotone.analyzeWhere_mono`, `Monotone.analyzeWhere_mono_table`. `relation.go:235`. |
| E22 | Adding a column or relationship never adds a "no column" or "no relationship" report. With the embeds unchanged, more columns add no column report of any kind. More relationships add no path report, but its kind can change: a missing segment can become a `morph_to` that isn't last. A "no relationship" report of the larger world is one of the smaller world on the same path, maybe at an earlier segment. A relationship by a name the model already has shadows the old one, so it doesn't count as adding. | Lean | `Monotone.analyzeName_antitone`, `Monotone.analyzeWhere_antitone`, `Monotone.analyzeWrite_antitone`, `Monotone.analyzeField_antitone`, `Monotone.missing_antitone`, `Monotone.analyze_antitone`, `Monotone.check_antitone`, `Monotone.analyze_eq_report_iff`. `Monotone.find_insert`: a relationship with a new name, inserted anywhere, extends the world. Counterexamples: `Monotone.morphTo_appears`, `Monotone.shadow_adds_report`. |
| E23 | Messages name the model by reflect's name, the embedded model's for a join row. | Oracle | `column.go:91` (`Box[int]`), and every `User has no column` want. |
| E24 | A call is reported in the framework's words, before any name in it is checked, when it gives more than one relationship name, more than one column to Latest, Oldest, Unique, or Exists, or more than one route parameter to FromRoute, or when it gives a join table write, or a factory's Attach or AttachWith, keys that aren't models and no relationship name. A call that spreads its names with `...` is silent, and so is any other call without a name (MR34). | Oracle | `relation.go:91-94`, `:107-113`, `:128`, `:141`. `column.go:55`, `:59-60`, `:153-154`. `testdata/factory/relation/relation.go:141`, `:221-222`, `:245`, `:254-255`, `:259`. |
| E25 | A report on a condition on an encrypted column means that no value that the program writes there equals it: `Encrypt` gives another text each time (`crypt/encrypted.go:49`), and the database compares that text. So `=` and `In` match no row, `!=` and `NotIn` every row that holds a value, a comparison orders the stored text, `FirstOrCreate` and `UpdateOrCreate` find none, `Upsert` meets no conflict, `model.Unique` passes every value, and `model.Exists` none. This holds for a `crypt.Encrypted` that was read from the column too, which is encrypted again. It doesn't hold for the stored text itself, read as a string through `db.Table`: that report is wrong, and `docs/models.md` says so. The fix is a keyed hash in a column of its own. For the two rules it is a query, since they compare the field's own value with any column (`model/rule.go:292`), and an order has no fix. There is no report on nil, `""`, a value that may be nil, a raw expression, a subquery, `like`, or a column that isn't written in the call. | Oracle | `TestNoValueEqualsAnEncryptedColumn` runs each case of `encrypted/encrypted.go` on a row with a token. Controls "a nil compares with an encrypted column", "an empty text compares with an encrypted column", "a pointer to an encrypted value isn't read", "a like compares with an encrypted column", "any column is encrypted", "a raw expression is compared as a value", "an order on an encrypted column has the fix of a hash", "a rule on an encrypted column has the fix of a query". |

## F. Suggestions and -fix

| id | statement | status | evidence |
| --- | --- | --- | --- |
| F1 | `suggest`'s `distance` is the OSA distance by rune. It is 0 iff the names are equal, symmetric, bounded by the length difference and the longer length, and a swap costs 1. | Lean + diff | `Name.distance_eq_zero_iff`, `Name.distance_comm`, `Name.distance_ge_diff`, `Name.distance_le_max`, `Name.distance_transpose`. `TestDistanceAgreesWithLean`. Control "a transposition costs 2". |
| F2 | `suggest.Nearest` gives `""` or a name strictly closer than every other, within `max(1, runes/3)`. | Lean + diff | `Name.nearest_mem`, `Name.nearest_ne_empty`, `Name.nearest_close`, `Name.nearest_unique_best`, `Name.nearest_complete`. `TestNearestAgreesWithLean`. Controls "ties pick the first name" and "the Lean model's bound is half the runes". |
| F3 | The suggestion is never the missing name. | Lean | `Name.nearest_not_missing`. |
| F4 | A fix replaces exactly the string literal with the quoted fixed name. | Test | `TestSuggestedFixes` in modelrelation and modelcolumn apply the fixes and compare the files with `fix.go.golden`. They fix a name (`fix/relation/fix.go:16`), a path's segment (`fix/relation/fix.go:18`), and a column (`fix/column/fix.go:16`). The oracle runs these cases too, for their messages, but not their edits. |
| F5 | A path fix changes only the missing segment. The walk then gets past it, and `-fix` ends within as many rounds as the path has segments. | Lean | `Fix.fix_past`, `Fix.fix_prefix`, `Fix.fix_strict`, `Fix.fix_not_morph_to`, `Fix.fix_no_earlier_morphPast`, `Fix.converges`, `Fix.converges_nearest`, `Fix.morphPast_no_fix`. |
| F5b | The fix candidates give each name once, and before the last segment leave out a name whose lookup finds a morph_to. | Lean + diff | `Fix.mem_fixable`, `Fix.fixable_nodup`, `Fix.fixable_morph_to_last_only`. `TestFixableAgreesWithLean`. Control "a fix candidate is judged by its own kind". `relation.go:45`, `:208-209`. |
| F6 | After a column fix, the model has the column. | Lean | `Name.nearest_mem`: the suggestion is one of the columns. |
| F6b | A column fix is offered only when the literal is the name that was checked. | Test | modelcolumn's `TestSuggestedFixes`: a qualified column (`fix/column/fix.go:19`), a JSON path (`:20`), and a named constant (`:22`) get a suggestion but no edit, and `fix.go.golden` keeps them. `fix/relation/fix.go:20` does the same for a constant relationship name. |
| F7 | No candidate reaches `nearest` twice. Columns are deduplicated, and `fixable` gives each name once. | Lean + diff | `Fields.dedupe_nodup`, `Fix.fixable_nodup`. `TestDedupeColumnsAgreesWithLean`, `TestFixableAgreesWithLean`. This replaces the audit's tie quirk. |
| F8 | A hint, such as the suggestion of a near name, follows the framework's words, which stay whole. | Oracle | A want marks the hint as its last group, `(?<hint> …)$`, a literal text in parentheses. `want.Hintless` takes it off, in the oracle and in `internal/sites`, and refuses any other group. The rest is matched in full. `TestHintlessTakesOffAHintOnly`, `TestTheOracleTakesOffHintsTheSameWay`. `TestNoWantLeavesOutAHint` runs every analyzer on every fixture, and fails for a want without the hint of its report. Controls "a hint changes a word of the framework's", "words that aren't known have a hint", "an empty hint has parentheses", "a want has a wrong word of the framework's before a hint", "a want's hint holds a word of the framework's", "a want leaves out a hint", "the hint of a want needs no end", "a hint of a want starts with a word of the framework's", "a hint of a want ends with a word of the framework's", "the oracle takes off hints in another way than the site list", "a near name at the end of a want needs a row in SITES.md". |
| F9 | A hint says what the analyzer knows, and the fix that it names works. | Oracle | Each has a case with the fix, which passes: `schedule/cron/cron.go` (the end of `Cron`), `auth/column/column.go` (a `Username` of `address_city`), `channel/channel.go` (`Welcome`, `ToPointer`, `Copied`), `ondemand/ondemand.go` (a `slack.Route` with a `Webhook`), `hooks/hooks.go` (the last list), `columns/columns.go` (`Latest("code")`, `Latest("created")`), `disk/disk.go` (`Files` of `""`, `MakeDirectory` of a name), `prompted/prompted.go` (a check that parses), `outlived/outlived.go` (the work's `ctx`), `unbound/fine.go` (a transaction's `ctx`), `bare/fine.go` (`App.Context`), `operator/operator.go` (`WhereIn`, `WhereLike`, and the like), `list/list.go` (a slice without `db.In`, `Select`, `Find`, `WhereNe`), `destination/destination.go` (`FirstInto`, `SelectOneInto`), `embedding/embedding.go` (a `[]float32`), `write/write.go` (a `db.Table` with a subquery), `blueprint/blueprint.go` (`Char`), `boot/boot.go` and `arguments/arguments.go` (the lists that boot), `repeated/repeated.go` (names with the index of two loops, and one inbox), `pattern/pattern.go` (`orders.{order}`), `model/relation/hint.go`, `model/column/hint.go`, and `model/tag/hint.go` (each fix beside its hint), and `factory/relation/relation.go` (`Turned`). There is no hint for a type that can't have a method, for work whose innermost context may have the ended transaction too, such as that of `cache.Remember`, for a context whose name stands for another one there, for a goroutine in a transaction, for a field that an index can't hold, since a search may use it, for `in` with a value that is no list, for a value of `WhereNotIn` or `FindMany` that isn't one, for a slice given to `FindInto` or a map given to any destination, for a migration file with two functions to run, for a parent that two relationships fit, for a model that fits both the named relationship and one that the function takes, for a `DetachFrom`, a `Sync`, or a `Toggle` on a relationship without a join table, for a belongs_to relationship whose key the related model has, for a `Has`, a `HasWith`, or a `Relate` whose key the related model has no field for, or none that can hold it, for a slice given to `Attach`, for a path past a morph_to relationship in a `Load`, which would drop what another loaded, or for a field that is there with another column. The hint for a destination that is no pointer says so, and not to take its address, since the value may be a copy. A hint names no type of another module to edit (`hint.Editable`). A report on a method names the type that declares it (`jobtype.Fix`), or tells the user's type to declare one, when that type is an interface or of another module. The same goes for the reports in our words. `searchmodel` tells a document that is no struct from a wrong signature. Controls "a negative value of a cron field has no hint", "a range that runs backward has no hint", "the day of the week goes on to 7", "a range of names goes on to a number", "a range starts again at a number before a name", "a range from the end of a field goes on", "a range to the start of a field starts again", "a range with steps is told to be two", "a range over midnight on some days is told to be two", "Days without a day has no hint", "Days without a day is told as DaysOfMonth", "a comment as a command line has no hint", "an empty command line is told as a comment", "a login by an embedded struct has no hint", "a value whose pointer has the method lacks it", "a slice of a type can have a method", "a pointer with a name can have a method", "a pointer to an interface can have a method", "a method of an embedded type is the notifiable's own", "a type with a field of a method's name can have the method", "a nil has a message to send", "a pointer in a variable has an & to remove", "a text with a type of its own goes in a slack.Route", "the text of any route goes in a slack.Route", "a report on a method names only the event that embeds it", "a pointer declares the methods with a pointer receiver", "a column that a search names is Latest's own", "a search that names a column names none", "any path of a list is the root of a disk", "the path of a file is the root of a disk", "a file is a directory below the root", "any path of a directory is the root's", "a function of another package has paths in the table", "the number of a menu's answer has to be parsed", "a check of any basic type parses a number", "a check of an interface is one of a basic type", "a function without a context has one to use", "the context of work has a name", "model.Query makes each query", "model.Query makes what each panic names", "a function that is called where it is made has a name", "the cache joins a transaction", "a function of db joins no transaction", "a declared function is a transaction's", "a function in a variable is a transaction's", "a function that any other takes is a transaction's", "a function that is called at once is given to one", "a transaction's context without a name can be passed", "a variable of the name of a transaction's context is it", "a context that a function passes on has no transaction", "the cache takes the transaction out of its context", "a transaction in the work lends no context", "a request has an ended transaction", "a work's context has its name anywhere", "a context that is assigned is the one that was given", "a goroutine ends before its transaction", "a message from a channel has an & to remove", "a type of another module can have a method", "an interface without a name can be edited", "an event without a name can declare a method", "a type of any module is the user's", "a module whose name starts with the user's is the user's", "a type that Go declares has a package", "a pass without a module has one", "a duration is a number to parse", "WhereIn takes any value in place of an operator", "a pattern of any type can go to WhereLike", "each method with an operator has the methods of Where", "only an operator in lower case has a method of its own", "bytes are a list for WhereIn", "a subquery in place of a value is no list", "an array in place of a value is no list", "a db.In of one value can lose its db.In", "any function of db with a list is db.In", "any method named In is db.In", "a db.In in a db.In is a list for WhereIn", "a model's query has no column to choose", "FindMany is WhereIn to its user", "WhereNotIn is WhereIn to its user", "a pointer to numbers has none to convert", "a slice of anything has numbers to convert", "the words of reflect show their cause", "a pointer to anything is one row's", "SelectSets has a method for one row", "a db.In of a subquery has no subquery to take", "a list in a pointer is one value", "a pointer to a number isn't one value", "a nil is one value", "a slice of rows is one row's destination", "a slice that a write fills has a method for every row", "bytes are rows", "FindInto has a method for every row", "a map holds one column", "a write to a subquery has no hint", "a column of any type has a String's hint", "a file of two functions has one to list", "a panic names the call that is made", "a context in a transaction has a start to change too", "a method named main is a program's", "each function of a command is main", "a function named main is a program's in any package", "a handler in main has no request to pass", "a context without a variable starts from one", "any context is a test's", "a variable in a context isn't named", "a context that can't be named is used", "a request takes a context without a name", "a document that is no struct has another signature", "a document of another package can be a struct", "Latest has no near column", "an interface is the user's to change", "a callback can declare the Handle method of a job", "a method that the package calls has no purpose of its own", "a job of another module has a method to edit", "a dispatched workflow has another signature than a job", "a started job has another signature than a workflow", "a workflow's Handle method loses its output", "a workflow's Handle method may keep two outputs", "a workflow's error is its output", "a listed workflow has another signature than a job", "a job can have a callback's method", "a callback can have a Handle method", "a callback loses the batch that it takes", "any method of a pointer makes its value a job", "a callback that is listed is dispatched", "a name in a loop is written twice", "an inbox gives one value", "the options that a job embeds are its own", "a channel's parameter with a field may repeat a name", "a channel's parameter with a field may lack its end", "a channel's parameter with a colon names a field", "dots make any path a channel", "a channel starts with a slash's dot", "a channel's parameter with a text after it is known", "a channel's parameter with a text before it is known", "a channel's parameter with a wrong name has something beside it", "a brace of a channel can lack its other one", "a brace of a channel can be in others", "a brace of a channel can close nothing", "a brace of a channel can stay open", "a type of Go is a column", "integer is a column", "number is a column", "a WithRequired is a With", "a path past a morph_to relationship filters by another method", "Has sets a key that the children lack", "a factory attaches a parent", "a factory's model has its key before Create", "a Relate outside a factory has a For", "the first of two relationships with one name takes a parent", "a parent that is no model has a relationship", "the first of two relationships that fit a parent is meant", "Relate sets a key that the child lacks", "Relate links through a join table", "Has takes a model that exists", "a Relate outside a factory has a factory to give", "a function of another model is a type argument", "AttachWith takes no name", "a slice of keys is a key", "any column near created_at holds a time", "any key grows with time", "a join table has a key to set in the related model", "every relationship has the ID as its local key", "a text goes in a column of numbers", "a number goes only in a column of its size", "a text goes only in a column of its type", "a pointer to a column's type can't hold it", "the value in a pointer can't go in a column", "the first of two inverses is meant", "a belongs_to relationship is an inverse", "a relationship named as its column needs a longer column", "a field of another column can be added again", "any field has the column that is missing", "a morph_to relationship takes a foreign_key", "a hook has a parameter without a name beside one with a name", "a factory of a parent is one that exists", "a pointer to a parent is no model", "a column that Latest gives itself is in the call", "an unexported method can be a scope", "a type of another module can have a scope", "a DetachFrom adds a link", "a model of another relationship is attached to this one", "a model that a join table can link is meant for the key", "a column that the model lacks can be updated", "a child that is no model is a parent", "a child of another model is a parent", "a child that Has takes is a parent", "a child that can be a parent is a parent", "the time of the last change is close to that of the creation", "a key in the related model belongs here". |

## G. Type text

| id | statement | status | evidence |
| --- | --- | --- | --- |
| G1 | `TypeString` writes a type as reflect's `String` does. A type it can't spell leaves the model Opaque. In an instance's type arguments, a type of a command has the path `main`, as the go command compiles it. The command's own tests are compiled with its import path, and print that. | Oracle | `tag.go:258`, `:302`, `:322`, `:327`, `:332`, `:337`, `:346`. `column.go:104-105`. reflect is outside the Lean model. `TestTypeStringOfACommandIsReflects` runs a command. Control "a command's types are written with its import path". |
| G2 | Untyped nil prints `<nil>`. | Oracle | `relation.go:137`, `column.go:142`. |
| G3 | `any` prints `interface {}`. | Oracle | `tag.go:258`. `type.go` now writes types itself, so the audit's whole-word rewrite is gone. |
| G4 | A type declared in a function has a bare name, as in `app.row`, in an ordinary function, a method, and a closure, and two of one name in a function share it. In a function with type parameters, of its own or of its receiver, blank ones too, the compiler adds what they stand for, as in `app.row[int]`, also to a type in a closure there and to one that doesn't mention them. In an instance's type arguments, the name also ends in a number that the compiler gives it, as in `app.Box[app.row·1]`. The first is written, and the others leave the type's text unknown. A type of another package isn't one that a function there declares: none can leave it. | Oracle | `TestTypeStringOfALocalTypeIsReflects` runs a command with each. `list/list.go`, `destination/destination.go`, `each/each.go`, `pointer/pointer.go`, and `relation/local.go`, `column/local.go`, and `tag/local.go` (`Locals`) hold the first in the framework's words, and `TestAGenericFunctionsTypeIsNamedWithItsArguments` the second. Controls "a type declared in a generic function is given by its bare name", "the link name of a type declared in a function has no number", "any function around a type is generic", "a function's own type parameters aren't its types'", "a receiver's type parameters aren't its method's types'", "a generic function anywhere holds every type", "a type in a closure isn't in the function around it", "no function holds a type", "no method holds a type", "a join row whose name isn't known is named", "a join row's model whose name isn't known is named", "an embed is given a type whose name isn't known", "a nil parent is given by its type", "a tag's words with a type that isn't known are reported". |

## H. modeltag

| id | statement | status | evidence |
| --- | --- | --- | --- |
| H1 | modeltag checks a non-generic struct with a model or db tag. It reports each Issue once, at the tag, in the declaring type. Every Issue is on a field with one of those tags, so a struct without one has nothing to report, whatever it embeds, `model.Model` included. | Test | modeltag's analysistest over `tag.go` and `models.go`. `tag/cover_base.go` BasedPost embeds `model.Model` and is reported; BasedPlain embeds `*model.Model`, has no tag, and stays silent. The tag oracle runs both. |
| H2 | Relationship checks run only for relationships the type declares, not promoted ones. | Test | modeltag's analysistest: `cover_promoted.go:11` reports PromotedBase's owner once, at PromotedBase, and PromotedRow, the join row it is promoted to, gets no report. Only a join row has promoted relationships: the framework's `relationsOf` reads a type's own fields, and copies the embedded model's for a join row (`model.go:301-312` of go.laravel.com v0.5.0). By reading, the framework's panic for PromotedRow is PromotedBase's word for word, since it names a join row by its model (`model.go:240`, `relation.go:1078-1089`). PromotedRow's trigger is empty, because the oracle fails on a panic at a type without a want. |
| H3 | Relationship checks run only on a Usable model. | Test | `tag.go:431` NoKeyRow. |
| H4 | A belongs_to foreign key, an owner key, and a local key must be columns. | Oracle | `tag.go:163`, `:169`, `:174`. |
| H5 | A through relationship's hops, intermediate model, hop kinds, and final model follow the framework. | Oracle | `tag.go:180`, `:186`, `:192`. `tag.go:34` passes. |
| H6 | An inverse `name` must be a morph_to of the related model that `*Owner` implements. | Oracle | `tag.go:197`, `:202`, `:207`. Implements is outside the Lean model. |
| H7 | Aggregate and of_many columns are checked as `schema.column` does, and the message names the column it looked up. | Oracle | `tag.go:213`, `:237`, `:439`, `:445`, `:450`. |
| H8 | A scope is a method of the related model with one parameter identical to its result, a `*model.Builder` of that model. Unreadable cases are silent. | Oracle | `tag.go:218`, `:223`, `:228`, `:463`, `:468`. `tag.go:476` is analysistest only. |
| H9 | modeltag's `columnOf` and check.go's `column()` decide the same predicate. | Test | One function decides it. Both call `Model.ReadColumn` (`schema.go:87`): `column()` at `check.go:695` and `columnOf` at `modeltag.go:299`, which adds only that an empty tag option names no column. `TestReadColumn` pins its cases to the framework's `schema.column` (`model.go:479`). |
| H10 | A struct type written in parentheses, `type T (struct{ ... })`, declares the same type, so modeltag and the tag oracle's harness read it as a struct. | Oracle | `tag/cover_tag.go` CoverParenKind and CoverParenKey, which the oracle runs, and CoverParenOK, which stays silent. Controls "a struct type in parentheses isn't unwrapped", "the tag oracle skips a struct type in parentheses". |

## I. Cross-cutting

| id | statement | status | evidence |
| --- | --- | --- | --- |
| I1 | A call reads schemas in the framework's order: T, the hop models along the path, then R. | Oracle | `relation.go:207`, `column.go:125-139`. `relation.go:235-239` are analysistest only. |
| I2 | A report assumes the run reaches the check. | Out of scope | It depends on values at run time: `model.Update` returns early on a zero ID. The analyzer reads no value, only the static type of an embed's value (E14, E15). |
| I3 | Analyzers in one pass don't share Readers. | Test | `TestReadersShareNothing` (unit test): two Readers keep their own caches and constants. Each analyzer makes its own in its run (`check.go:41`, `modeltag.go:35`), tied by reading. |
| I4 | No analyzer panics, or loops, on code that compiles. An index into the arguments, the results, or the first statement of a function is within them: one call may give all the arguments, that of a method expression gives the receiver too, and a method that the framework never calls may return anything. Code that doesn't compile reaches none of the analyzers, since none sets `RunDespiteErrors`. A panic ends `laravelgolint`, and in golangci-lint it takes the reports of every linter that runs beside it. | Test | `TestNoAnalyzerPanicsOnTheFixtures` changes every fixture package in 74 ways, such as calls of a call with several results, method expressions, and empty bodies, and `TestDocsExamplesReportWhatTheDocsSay` each example of the docs in one or two. `TestNoAnalyzerPanicsAgain` runs `oddcode/oddcode.go`, which has the smallest code of each panic that was found. `TestNoAnalyzerPanicsUnderGoVet` runs the linter with `go vet -vettool` on `through/used`, which uses the framework through another package only, and compares the reports with the linter's own: there, a package of the framework holds only the names that the other one refers to. Controls "an ai package without SchemaProvider has it", "the parent of a relationship is one of the arguments", "the target of Ignore is one of the arguments", "the request that a client sends is one of the arguments", "a JobOptions of any signature returns the options", "a form with a type parameter has a size", "a model with type arguments has a name". The endless pointer there has none, since its bug never returns. |
| I5 | A line that has no report keeps none when it is written in another form that means the same: with a value that comes through a variable, a channel, a generic function, an alias, or a method value, or that a later line assigns. A form that hides what an analyzer is silent about on purpose is left out, with the reason. | Test | `TestNoAnalyzerReportsAnotherForm` (`internal/correct`) writes the fixtures in such forms at random, runs every analyzer on them, and makes a failing case small. Controls "a variable that is written later keeps its start", "a duration that isn't a constant has no unit". |

## N. Rows from the fixes and proofs

| id | statement | status | evidence |
| --- | --- | --- | --- |
| N1 | The Reader's first problem is the framework's first panic. | Oracle | `TestReaderAgreesWithTheFramework`. |
| N2 | Where the framework's words can't be told, the model is Opaque: not Usable, with no Problem, so nothing is reported. | Test | Node, Cyclic, cyclicEmbeds, Loop, EmbedMemberRole, UnnamedScope. |
| N2b | Two wrong hooks, which the framework checks in map order, and a non-constant `RouteKeyName` leave the model Opaque. | Test | `column/cover_open.go:46` (TwoHooks), `:47` (VarMisrouted). The framework panics on both in words the analysis can't tell, so the cases only build the calls. `column/cover_schema.go:14` (VarRouted) runs in the oracle and stays silent. |
| N3 | The analyzer's table is unknown or the framework's. | Lean | `Table.sound`, `Table.generic_none`. `column.go:89-91` covers the join row of `Box[int]` that `Table.sound` assumes away. |
| N4 | Silence is not evidence that the framework accepts a call. | Lean | `Monotone.silent_not_evidence`, `Monotone.silent_not_evidence_column`. |
| N5 | The WhereEq family, WhereNe, WhereGt and the rest, on an embed, report an operator other than `=`; on `=` a value of another type; Increment and Decrement report an embed column. | Oracle | `column/cover_embed.go`. `Column.completeWhere`, `Column.completeWrite`, `Column.where_empty_operator`, `Column.increment_embed`. |
| N6 | WhereFullText and OrderByRelevance check each constant column of a `db.FullText` literal. | Oracle | `column/cover_calls.go`. |
| N7 | `Unique[T].Ignore` reports a struct other than T and its key type, in the framework's words, which end in "not string" whatever the type, since its `%T` follows an explicit `%[1]s`. | Oracle | `column/cover_calls.go` Rules. |
| N8 | FindMorph reports a type argument that isn't an interface. | Oracle | `relation/cover_calls.go`. |
| N9 | modeltag reports a morph_to without its `_type` or `_id` field, and a has_one or has_many `foreign_key=` the related model has no field for. | Oracle | `tag/cover_keys.go`. |
| N10 | modeltag reports a tag on an embed with several type arguments, and a scope that names a generic method, which reflect doesn't see. A hook, a `TableName`, and a `RouteKeyName` with type parameters are none either. | Oracle | `tag/cover_tag.go` CoverPairEmbed, CoverGenericScope. `column/generic.go`. |
| N11 | Each example in the README and the docs pages reports what the page shows. Where it is a diff, that is so of its old side, and its new side builds and has no report. The README names the framework version both modules require. | Test | `internal/readme`. Controls "the models page shows a report the analyzer doesn't give", "the models page lists a silent example that reports", "the fix that a diff shows still has the report", "the fix that a diff shows doesn't build", "the new side of a diff isn't an example", "a line of a diff without a mark is of both sides", "a diff may change nothing", "a silent example may be a diff", "a report in the preamble of a new side doesn't count", "a diff may take all the code away", "an analyzer that fails is silent", "other tests list the folders of the examples", "the factories page shows a report the analyzer doesn't give", "the README's Overview shows another column", "the README names another framework version", "testdata requires another framework version". |
| N12 | A rule's `Where` with a constant nil value on an embedded struct's name gets the column message, since the framework checks the name as a column (`model/rule.go:242-247`). A nil in a variable is silent. | Oracle | `column/cover_rule.go`, through `Spec.NilValue`. `Column.soundRuleWhere`, `Column.completeRuleWhere`, `Column.ruleWhere_nil_embed`, `Column.ruleWhere_nil_variable`. |

## P. Factories

The factory area, `go.laravel.com/factory`. Its methods that take a relationship name call model functions, so their checks are the model area's, through `calls.Of`. Fixture paths in this family are under `testdata/factory/`. The Lean theorems are in `Factory/Relation.lean`, and `TestFactoryAgreesWithLean` is their diff test: it generates packages of models with every relationship kind, a join row, a model with no ID, the interface that morph_to relationships hold, a type the reader can't read, and calls on them and on a type parameter, and compares the reports of modelrelation and modelcolumn with `Factory.analyze`'s. `TestLeanRuntimeAgreesWithTheFramework` runs the framework on calls from the same generator and compares what it does with `Factory.runtime`. `TestFactoryMessagesAreTheFrameworks` ties the model's words to the framework's.

| id | statement | status | evidence |
| --- | --- | --- | --- |
| P1 | For finds the relationship and checks that it accepts the parent, then calls Associated; Has and HasOne find the relationship, then call Relate; HasWith finds it, then calls Relate, then AttachWith; AttachTo calls AttachTo when Create runs; AttachWith finds the relationship, then calls AttachWith when Create runs; Attach infers the relationship, then calls AttachTo when Create runs. The finding is `hooks.FactoryRelation`, a `factory.` pseudo-call in `calls.go`. No other method of Factory takes a relationship name. | Test | `TestFactoryRowsAreTheFrameworksCalls` parses `factory/factory.go` and compares its calls, `hooks.FactoryRelation` with its method included, with `calls.go`'s `factory` table. Control "HasWith calls only Relate". |
| P2 | A factory call checks only its relationship name, and For's lookup the parent's type, once For's `modelValue` returns: a factory, or a model that P21 doesn't report: the model function's spec, with no Parent, Operator, Value, Compares, Aggregate, or Adds role. A name the method doesn't take, as Attach's, gives the call no name to check. | Test | `TestFactoryCallsCheckOnlyTheName`. `relation/stored.go` Stored. Control "For checks a parent whose ID is zero". |
| P3 | A report on a factory call is the panic that call makes when the program reaches it, in its words, whatever the model functions do past the checks the analyzer makes. In a chain, a method before it may panic first (P17). | Oracle | `Factory.sound`, from `Factory.via_sound`, `Factory.vias_sound`, `Factory.vias_returns`, `Factory.later_sound`, `Factory.analyzeVias_create`, `Factory.checkVia_create`, `Factory.checkFound_sound`, `Factory.lookup_sound`, `Factory.read_known`, `Factory.Method.later_writes`. `Factory.create_sound` is one call at Create. `relation/relation.go:123-266`, `column/column.go:27-29`. `TestFactoryAgreesWithLean` on the analyzer's side, `TestLeanRuntimeAgreesWithTheFramework` on the framework's. |
| P4 | When the analyzer reads what the call reads (`Factory.Reads`: M, and for Relate the relationship's model, or a through relationship's first relationship and its model), and R, for HasWith no `driver.Valuer` decides the local key's null, M isn't a join row where Create comes, and the model functions do nothing past the checks, every panic of a factory method is reported. Types the call doesn't read, such as a type parameter elsewhere, don't matter. | Lean + diff | `Factory.complete`, from `Factory.vias_complete`, `Factory.via_complete`, `Factory.lookup_complete`, `Factory.checkFound_complete`, `Factory.found_returns_complete`, `Factory.returns_complete`, `Factory.analyze_of_later_nil`, `Factory.runtime_of_later_nil`, `Factory.analyzeVias_create`, `Factory.read_known`, `Factory.Keys.run_ne_panic`, `Factory.Keys.run_relates`. `Factory.complete_applies` applies it to a world with an unread type. `Factory.read_of_usable`. `TestFactoryAgreesWithLean` on the analyzer's side, `TestLeanRuntimeAgreesWithTheFramework` on the framework's. |
| P5 | One call of a factory method is checked as `checker.run` checks it: T's Problem, a join-row T in a write, the lookup, then the kind, then for For's lookup the parent's type, and for Relate a through relationship and R. For's lookup and the other methods' check the parent and the kind without the relationship's model, as `hooks.FactoryRelation` reads no schema but M's. | Lean + diff | `Factory.via_sound`, `Factory.via_complete`. `TestFactoryAgreesWithLean`. Control "the factory lookup waits for the relationship's model". |
| P6 | The analyzer goes on to a method's next call only when the framework returns from the last, which only a lookup and Relate can. | Lean + diff | `Factory.returns_sound`, `Factory.checkFound_returns`, `Factory.found_returns_complete`, `Factory.returns_complete`, `Factory.Keys.relates_run`. `TestFactoryAgreesWithLean`. Control "the factory chain goes on past a call that may panic". |
| P7 | HasWith reports whatever Has reports. What it reports beyond is AttachWith's join-table panic, after the lookup and Relate return. | Oracle | `Factory.hasWith_extends_has`, `Factory.hasWith_attach_after`, `Factory.analyzeVias_append`, `Factory.analyzeVias_single`. `relation/relation.go:233-246`. |
| P8 | For reports a missing name, a kind other than belongs_to and morph_to, or a parent the relationship refuses: a belongs_to relationship takes its model's type, and a morph_to one a type whose pointer implements its interface. AttachTo and AttachWith report a missing name or a kind without a join table; Has a missing name, belongs_to or morph_to, a through relationship whose intermediate model reads, or an R that isn't the relationship's model. | Oracle | `Factory.for_iff`, `Factory.attachTo_iff`, `Factory.has_iff`, `Factory.accepts`. `relation/relation.go:123-266`. |
| P9 | The factory's lookup is the model area's: `Path.find`, so the "no relationship" report and panic are the one-segment path's. | Lean | `Factory.find_toPath`, `Factory.lookup_iff_path`, `Factory.noRelation_iff_path`, `Factory.noRelation_runtime_iff_path`, `Factory.checkFound_not_noRelation`. |
| P10 | Reading more types, or R, keeps every report the same report. | Lean | `Factory.analyze_mono`, from `Factory.known_mono`, `Factory.checkFound_mono`, `Factory.checkVia_mono`, `Factory.vias_mono`. |
| P11 | Adding a relationship of another name than the call's and its through relationship's first changes no report. One of the same name after it shadows it. | Lean | `Factory.checkVia_insert`, `Factory.find_insert`, `Factory.shadow_changes`. Adding one doesn't change what a type accepts as a parent. |
| P12 | HasWith goes on to AttachWith only when Relate returns. Relate's `relater` reads the local key on M, a morph relationship's inverse first. When a new M's local key is null, as a nil pointer or interface is, it returns an error, which HasWith drops. Otherwise it reads the foreign key, or a morph relationship's columns, on the related model. The local key is the `local_key` column, or by default the model's key. A local key of a `driver.Valuer` type is silent: its `Value` decides, and the analyzer doesn't run it. `uuid.UUID`'s `Value` returns its string, so its key is not null (`Factory.Null.no`). | Oracle | `Factory.keys_guard_needed` refutes going on without the keys, and `Factory.null_reaches_attachWith` stopping on a null. `Factory.valuer_silent` and `Factory.Keys.valuer_undecided` show the Valuer undecided. `TestFactoryAgreesWithLean` generates the keys, a `local_key` or the default key, of the types string, int64, `*string`, `*int64`, `uuid.UUID`, and a Valuer, and `TestLeanRuntimeAgreesWithTheFramework` runs them. `relation/cover_keys.go:83-89` (analysistest only), `relation/relation.go:238-239`, where Vault's `uuid.UUID` key reaches AttachWith. Controls "HasWith goes on past Relate without its keys", "a null local key stops HasWith at Relate", "a driver.Valuer key is taken as known", "a uuid.UUID key is taken as a driver.Valuer". |
| P13 | AttachTo and AttachWith on a join row are silent at Create: Create panics first, in writeSchema's words, which no analyzer reports either. AttachWith's lookup is checked at the call. | Lean + diff | `Factory.create_guard_needed`, `Factory.checkVia_create`. `relation/cover_keys.go:90` (analysistest only). Control "a factory of a join row is checked at Create". |
| P14 | AttachTo and AttachWith are reported at the call, though the framework panics in their model calls only when Create makes them. | Oracle | The oracle cases call Create: `relation/relation.go:260-265`, `column/column.go:29`. |
| P15 | A factory of a type parameter, or an R of one, is silent where the check needs it. | Lean + diff | `Factory.checkVia` reads only a seen M; `Factory.has_iff` needs R. `relation/relation.go:270-273` (analysistest only). `TestFactoryAgreesWithLean` calls on a `*factory.Factory[P]`. |
| P16 | For, Has, and HasOne on a join row first find the relationship in the model it embeds, then report writeSchema's words, as modelcolumn. A model with no ID reports its Problem, AttachTo included. | Oracle | `column/column.go:28-29`, `relation/relation.go:223-228`. `TestLeanRuntimeAgreesWithTheFramework` reaches writeSchema's words past the lookup. |
| P17 | In a chain such as `ms.AttachTo(...).Has(...)`, each method is checked on its own: a report on For, Has, HasOne, or HasWith is the panic its method makes when the chain reaches it, with no condition on the methods before it. It is the chain's first panic, wherever the chain's AttachTo and AttachWith calls at Create are, only when the calls at the call of the methods before it return: `For(nil, "user").Has(..., "zzz")` is reported twice and panics in For's `modelValue`, and `Has(..., "zzz").Has(..., "yyy")` is reported twice and panics once. AttachTo's report is what Create panics with once Create runs. | Lean | `Factory.chain_call_sound`, `Factory.chain_sound`, `Factory.runtimeAtCall_ok`, `Factory.for_tail_first`, `Factory.has_then_has`, `Factory.attachTo_then_has`. `relation/chain.go` (analysistest only). |
| P18 | Every world is well-formed: a morph_to relationship's target is its interface, which the reader gives a Problem, and a join row has the relationships and name of the model it embeds, which is a model. A through relationship whose first relationship is morph_to is then silent, and the framework panics on the interface's Problem, not in readOnly's words. | Lean + diff | `Factory.World.WellFormed`, `Factory.ofList_wellFormed`, `Factory.ofList_default`, `Factory.find_mem`, `Factory.through_morphTo`, `Factory.modelOf_model`, `Factory.wrongModel_names_model`. `proof/Main.lean` refuses a world that `Factory.wellFormedB` rejects, so `TestFactoryAgreesWithLean` fails on one. |
| P19 | The Lean model's messages, `factoryMessage` in `proof/Main.lean`, are the framework's format strings, filled with the values their arguments take. | Oracle | `TestFactoryMessagesAreTheFrameworks` (build tag `leanmodel`) parses the panics of `writeSchema`, `schema.relation`, `relation.checkParent`, `hooks.FactoryRelation` in the model package's `init`, `Relate`, `readOnly`, and `joinOf`, and the operation names their callers pass, and fills each format from the world and message the Lean model reads, with a kind printed as the framework's `relationKind` constant. Which part of the world each argument expression is, such as `s.name` being M's name, is read from the framework's code by hand. `TestLeanRuntimeAgreesWithTheFramework` compares the words with the framework's panics. Control "the Lean model's factory words differ from the framework's". |
| P20 | `Factory.runtime` is what the framework does on a factory call: the panic, in its words, a panic in other words at the step `Factory.Other` names, or none. It reads a model function's tail only once every check it ports passes, and is otherwise the same whatever the tail. Past the checks, the analyzer is silent on a scoped set of panics, and the framework panics with nothing else: For, given a factory as its parent, panics with exactly one of a belongs_to relationship's model's Problem or unread type's panic or the `keyField` panic of the key column Associated reads (`{name}_id`, or a morph_to relationship's `{name}_type` then `{name}_id`), or returns; HasWith's AttachWith returns `requireID`'s error; AttachTo and AttachWith return `requireID`'s error when M's key is still zero once Create inserts it (`model/attach.go:585`), and otherwise panic with the related model's Problem or unread type's panic from `joinOf` (`:589`), or return. | Oracle | `TestLeanRuntimeAgreesWithTheFramework` (build tag `factoryoracle`) runs generated calls on the framework, AttachTo and AttachWith through Create on SQLite. Where `Factory.reachesTail` is false it compares each with `Factory.runtime`: an other must be the framework's panic at its step (`relater`'s `checkInverse`, `schema.relation` on the inverse, or `keyField` of the local or foreign key, or for an unread type `relationsOf`'s panic on Loop's tag, `model/relation.go:162`), and a Valuer or tail step fails, since no runnable world reaches one. Where it is true, the framework must do what `tailPanic` predicts, as above: Create leaves a zero key out (`model/write.go:262`) and generates only the standard library's `uuid.UUID` or a string tagged `uuid` or `ulid` (`model/model.go:324-364`), so of the worlds' keys only an int64 or `*int64`, which SQLite fills in, is set, and `requireID` returns its error for a `string`, `Ref`, or `github.com/google/uuid` key. Every format is the framework's, read by `frameworkPanics`. Each panic the Lean model words, and each branch of `otherPanic` and of `tailPanic`, must happen at the 3 seeds `controls.sh` runs. `Factory.runtime_tail`, `Factory.not_reachesTail`, `Factory.reachesTail_ok`, `Factory.via_tail`, `Factory.relate_tail`, `Factory.runtimeVia_untailed`, `Factory.vias_untailed`, `Factory.vias_tail`, `Factory.later_tail`, `Factory.runtimeVias_single`. Controls "the Lean model's Associated reads a join row", "the Lean model's read passes a Problem off as unread", "the Lean model's read gives an unread type another reason", "the Lean model's model function gives an unread M another reason", "the Lean model's Create gives an unread M another reason". |
| P21 | For and Recycle report each value they are given that `modelValue` (`factory/factory.go:621-634`) panics on whatever the program did before: one whose type is neither a struct nor a pointer to one, a nil or a converted nil, and a model written out in the call whose ID, found as reflect's `FieldByName` finds it, is left out, a constant zero, a nil, or an empty struct or array literal. Recycle's slices are silent, since it reads their elements. A `*factory.Factory[M]`, or a struct that embeds one, is For's creator, whose ID For doesn't read. | Oracle | `relation/stored.go` Stored. The controls from "For checks a parent whose ID is zero" to "modelcolumn reports a refused parent". No Lean model: the check reads one expression, and its panic comes before anything `Factory.runtime` models. |
| P22 | One call of For gets P21's report or the lookup's reports, never both. `givenParent` gives a call a refused parent or a model, and P21's comes first, as `modelValue` runs before `hooks.FactoryRelation` (`factory/factory.go:160-163`). | Oracle | `relation/stored.go` Stored, whose zero models have a wrong name or a wrong model beside them. |
| P23 | For and Recycle are silent on a value that only a run decides: a variable, a field's or a function's value, an interface, a type parameter, a literal of a type parameter, and a literal whose ID isn't constant or that an `unsafe.Pointer` converts. They are silent too on a nil embedded pointer, which reflect panics on in its own words, and on a type whose spelling in the message isn't known. | Test | `relation/stored.go` StoredUnsure (analysistest only), and the cases of Stored without a want, which the oracle runs. |

## T. Scheduling

The schedule area, `go.laravel.com/schedule`. Its report is the error `Schedule.Check` returns, which stops `laravel.New`, in the framework's words without `schedule: `. Fixture paths in this family are under `testdata/schedule/`. The Lean ports of the framework are `Schedule/Text.lean` (the standard library's text functions), `Schedule/Cron.lean` (`schedule/cron.go`'s parser), `Schedule/Time.lean` (`time.Parse("15:04")`), and `Schedule/Task.lean` (the constructors, every `*Task` method that writes what `check` reads, and `check`). The analyzer's port is `Schedule/Analyze.lean`, mirrored by `internal/schedule/chain` and `internal/schedule/cron`. The theorems are in `Schedule/Field.lean`, `Schedule/Sim.lean`, and `Schedule/Sound.lean`. `TestScheduleAgreesWithLean` holds the analyzer to `Analyze.analyze` on generated chains, and `TestLeanRuntimeAgreesWithTheFramework` (build tag `scheduleoracle`) holds the framework's `Check` to `Schedule.runtime` on chains from the same generator, message for message.

T24 to T31 are of the ticks, `laravel.Tick` of the root package, whose error `laravel.New` returns from `checkTicks` (`ticks.go:129-152`). `Schedule/Tick.lean` holds both ports, the framework's and that of `internal/schedule/tick`, and the theorems. `TestTicksAgreeWithLean` holds the analyzer to `Tick.analyze`, and `TestLeanTicksAgreeWithTheFramework` (build tag `scheduleoracle`) holds `laravel.New` to `Tick.runtime`, on lists from one generator.

T32 to T34 are of the functions of `go.laravel.com/task`, which panic for their arguments. `internal/schedule/task` checks one call at a time against one condition, so it has no order of checks to prove, and no Lean port. The oracle runs each case.

| id | statement | status | evidence |
| --- | --- | --- | --- |
| T1 | A report on a chain is the error `Check` gives its task, `"the task %s: %s"`, for every value of the arguments the analyzer can't read, when `unicode.IsLetter` or `unicode.IsDigit` holds on an ASCII rune just when it is an ASCII letter or digit. A report of a cron field or a time also needs the application to register the task's command; a report of a failed method or of the task's kind and options holds for every registry, since `check` reads the registry after them. | Oracle | `Analyze.sound` (with the registry), `Analyze.sound_task` (any registry, for a problem that isn't the parse's), from `Analyze.sim_replay`, `Analyze.report_sound`, `Analyze.firstKind_read`, `Analyze.kindTests_read`. Witnesses through it: `Analyze.sound_weekday`, `Analyze.sound_partial` (an unread `HourlyAt` overwritten), `Analyze.queue_known_connection`. `TestScheduleAgreesWithLean`, `TestLeanRuntimeAgreesWithTheFramework`, and the oracle on `cron/cron.go`. `TestQuotedClassesAreASCIIs` checks the classes. |
| T2 | When the analyzer reads every argument, and the arguments `Command` and `Exec` quote into the name are ASCII, it reports every problem of this area that `Check` gives: a cron field's, a time's, a failed method's, or one of the task's kind and options. | Lean + diff | `Analyze.complete`, from `Analyze.report_complete` and `Analyze.kindTests_known`. `Analyze.complete_minute` and `Analyze.complete_scheduler` apply it. `Analyze.ascii_needed` shows the name depends on the classes for `é`. `TestScheduleAgreesWithLean`. Control "the Lean model calls a bad step a bad value". |
| T3 | The analyzer stays silent when `Check` panics: an item whose low end plus its step passes the largest int wraps the loop negative, and the shift panics before any later field is read. | Lean + diff | `Analyze.silent_panic`, `Analyze.silent_panic_witness`, `fill_panic_iff`, `fill_witness` (`1/9223372036854775807` panics, `0/9223372036854775807` doesn't). `cron/cron.go:58-59`. Control "a step to the largest int panics". |
| T4 | The analyzer's validator decides each field as the framework's parser does, without building its set: the same error, the same panic, or none, with the day field's `L` items left out. Over five fields, the first field it doesn't accept is `parseExpression`'s problem. | Lean + diff | `checkField_eq`, `checkAt_eq`, `checkAt_two`, `item_agree`, `span_agree`, `value_eq`, `parseExpr_firstBad`, `parseExpr_ok_iff`, `parseExpr_problem_iff`, `parseExpr_panic_iff`. `TestScheduleAgreesWithLean`. Controls "a cron step of zero is taken", "the day field keeps its L", "the Lean model's atoi reads a number past the largest int". |
| T5 | The parser's sets: an ok field sets only values from its min to its max, and at least one; an item adds exactly the values from low to high a whole number of steps from low; a list is the union of its items, and fails at its first failing item; `withoutLast` is idempotent and leaves no `L`; a weekday set with 7 holds 0. | Lean | `parse_bits`, `fill_bits`, `fill_or`, `item_or`, `parse_union`, `parse_first_error`, `fill_ne_error`, `withoutLast_idem`, `parseExpr_sunday`, `fieldAt_good`. |
| T6 | A time is one or two digits of an hour below 24, a colon, and two digits of a minute below 60, and nothing else, so `8:00` is one and `8am`, `24:00`, `8:0`, and ` 8:00` aren't. The minutes are within a day. | Oracle | `parseTime_iff`, `parseTime_lt`, `getnum_fixed`, `getnum_loose`. `cron/cron.go:62-77`. `TestLeanRuntimeAgreesWithTheFramework` generates times. |
| T7 | `strings.Fields` is a normal form, and the fields joined with spaces split back into the ones that aren't empty. So `Cron("0  0 * * 8")` reports `"0 0 * * 8"`, and `Days()` or `DaysOfMonth()` with no arguments gives the five-fields message. | Oracle | `fieldsOf_idem`, `fieldsOf_join`, `fieldsOf_spaceFree`, `Analyze.parseExpr_empty_field`, `Analyze.empty_days`, `itoa_spaceFree`, `list_spaceFree`. `cron/cron.go:44`, `:103-104`. Controls "a field a method left empty is parsed", "the Lean model's spaces leave out U+0085". |
| T8 | The analyzer's table of steps per method writes what the framework's methods write, in their order: `Weekly` is `Daily` then `Sundays`, `MonthlyOn` writes the day before `At`, and so on. Every helper's constants, and every time `At` accepts, parse in their fields, so a chain of only helpers never fails. | Lean + diff | `Analyze.sim_method`, `Analyze.sim_writes`, `Analyze.plain_eq`, `Analyze.daily_eq`, `Analyze.window_eq`, `plainWrites_ok`, `opsConstants_ok`, `atTime_writes_ok`, `Analyze.helpers_parse`. `TestScheduleAgreesWithLean`, `TestLeanRuntimeAgreesWithTheFramework`. Controls "EveryTwoHours writes a step of zero", "YearlyOn swaps its month and day". |
| T9 | The table holds every method of `*schedule.Task` that returns the task, and the constructors every method of `*schedule.Schedule` that makes one. A method it doesn't hold, which a later framework may add, silences the task. | Test | `TestEveryTaskMethodIsInTheTable`, `TestAnalyzeIsSilentPastAMethodTheTableDoesntHold`. Controls "the table drops Blocking", "a method the table doesn't hold writes nothing". |
| T10 | `Check` reports a task's first failed method, else its first kind check that fails, else its first field that doesn't parse, as the last method to write it left it. The analyzer reports the same one: a failed method at its call, `Command`'s line at the constructor, a function's name at the call that last named it, the output at the call that last wrote it, the queue's check at the call that wrote a queue that isn't empty, else the connection's, the scheduler's command at the constructor, and a field at the call that wrote it. | Oracle | `Analyze.chain_first`, `Analyze.report_call`, `Analyze.firstKind_call`, `Analyze.fail_before_kind` (`WithoutOverlappingFor(0)` on a function without a name), `Analyze.kind_before_cron`. `cron/cron.go` (the Chains cases, and the Kinds cases of order and of the call each report is at). Controls "a later fail replaces the first", "a name is reported at the constructor", "an output is reported at the constructor", "a queue is reported at the connection". |
| T11 | A method that may have failed with an argument the analyzer can't read silences the task: it may be the first fail, and the fields it would write may differ, or it may fail before a kind check. | Lean + diff | `Analyze.fail_guard_needed` (`At(?)` then `HourlyAt(60)`: "nine" fails with the time, "09:00" with the minute), `Analyze.fail_guard_kind_needed` (`At(?)` on `Call("", f)`: the time it can't read may fail first, and with "09:00" the missing name does). `cron/unsure.go` (analysistest only). Controls "a time it can't read doesn't silence the task", "a Cron it can't read doesn't silence the task". |
| T12 | A field the analyzer can't read silences a report on the fields. | Lean | `Analyze.unknown_field_needed`. `cron/unsure.go:54-56` (analysistest only). |
| T13 | `check`'s kind checks come after a failed method and before the registry and the fields, in this order: a function needs a name, only commands, programs, and shell scripts send output, only jobs take `OnQueue` and `OnConnection`, and the scheduler's own commands, whose first word starts with `schedule:`, can't be scheduled. The analyzer reports the first that fails when it can tell that every check before it passes. A check it can't tell silences the checks after it: an output, queue, or connection it can't read. A queue it can't read with a connection that isn't empty still fails. | Oracle | `Analyze.kindTests_read`, `Analyze.firstKind_read`, `Analyze.report_unsure`, `Analyze.kind_unsure_needed` (an unread output before a queue), `Analyze.scheduler_unsure_needed`, `Analyze.queue_known_connection`. `cron/cron.go` (the Kinds cases, including a quoted `'schedule:run'`, whose first word the ported `split` reads), `cron/unsure.go` (analysistest only). Controls "a function without a name passes", "a function's or a job's output passes", "OnQueue fails only with OnConnection", "a queue or connection it can't read passes", "a kind check it can't tell doesn't silence the checks after it", "the scheduler's own commands pass the kind checks", "a single quote doesn't quote a command's word". A swap of two kind checks in `Task.check` doesn't build. |
| T14 | The analyzer takes the registry as holding the command of a task whose report is a cron field's or a time's, which it can't see. When it doesn't, `Check` fails first with `the application has no command named`, and the report is the problem `Check` gives once the command is registered. The kind checks and the failed methods come before the registry, so their reports need no such hypothesis. The registry's own problem is out of this analyzer's scope, and it stays silent on it. | Lean | `Analyze.registry_needed`, `Analyze.sound_task`, `Analyze.queue_before_registry`. `cron/unsure.go` (`reports:missing` with a cron field, analysistest only), `cron/cron.go` (an unregistered command, silent, and one that fails its queue's check first, which the oracle runs). |
| T15 | The message names the task, so the analyzer reports only a name it knows: the `Call` or `Name` constant, the trimmed command line with its arguments quoted, the program line, the shell script, or `%T` of a package-level defined type that isn't generic, or a pointer to one. | Oracle | `Analyze.name_needed`, `Analyze.quoted_ascii`, `Analyze.map_quoted_ascii`. `cron/cron.go:109-120` (the Names cases), `cron/unsure.go` (analysistest only). Control "a pointer job's task is named without its star". |
| T16 | The analyzer reads a string only when it is a valid UTF-8 constant, so the Lean model's lists of runes are every string it reads. | Test | `cron/unsure.go` (`"\xff"`, analysistest only). |
| T17 | The analyzer reads a task built in one statement, from a constructor called as a method value, with any of its methods or the constructor in parentheses. A task in a variable, a method expression, or a call whose arguments are one call of several results, as in `Between(times())`, is silent: that call's arguments aren't one expression per parameter. | Test | `cron/cron.go` (the parenthesized Chains cases, which the oracle runs), `cron/unsure.go` (analysistest only, with a call of several results for every constructor and method of more than one parameter, and for `Days` and `DaysOfMonth`). Controls "a method in parentheses isn't unwrapped", "a call of several results is read as the arguments". |
| T18 | The analyzer's words, `Problem.Message`, the report's `"the task %s: %s"`, the task's own problems' words, and the five fields' names, ranges, and names of values, are the framework's. | Test | `TestScheduleMessagesAreTheFrameworks`, `TestTaskFormatIsTheFrameworks`, `TestTaskMessagesAreTheFrameworks`, `TestFieldsAreTheFrameworks` parse the framework's source. Controls "the analyzer's range words differ from the framework's", "the day of the week ends at 6", "the analyzer's words of a function's name differ from the framework's". |
| T19 | `Schedule.runtime` is what `Check` says of a chain of constants: the error in this area's words, the registry's error, a runtime panic on a negative shift, or none. | Oracle | `TestLeanRuntimeAgreesWithTheFramework` renders each from the framework's formats, read from its source, and requires every outcome, every problem in every field it can be in, each of the task's own problems, and the registry's at the 3 seeds `controls.sh` runs, with a function's output before its queue in at least 10 chains a seed on average. Both diff tests generate every rune `unicode.IsSpace` holds, three that look like spaces, leading and trailing runs, a bare sign, and numbers past the largest int, each at least once (`genFloors`), and `TestScheduleAgreesWithLean` requires a report of each of the task's own problems. Controls "the Lean model's spaces leave out U+3000", "the Lean model's Saturday is SAU", "the Lean model gives an overlap lock's lifetime in seconds", "the Lean model calls a bad line an empty one", "the Lean model's runtime drops a registered command". |
| T20 | The oracle runs each case, a schedule function, on a new schedule that registers the fixture's commands, and holds `Check`'s error to the want. It reads the problem after `"the task %s: "` with the task's own name, which may hold `": "`. Every problem is this area's but the registry's, so a case without a want fails on any other, and an unregistered command doesn't. | Oracle | `testdata/oracle/schedule_test.go`, `cron/cron.go` (the task `a: b` in Names, `a: the time b` and the unregistered `reports: missing` in Kinds). Controls "the oracle takes any error of Check as the schedule area's", "the oracle cuts the task's name at its first colon". |
| T21 | The analyzer reads a chain only on the `*schedule.Schedule` parameter of a function or method shaped `func(context.Context, *schedule.Schedule)`, which the function never assigns or takes the address of. `laravel.New` calls the functions `Options.Schedule` and `Registrar.Schedule` take with the schedule it checks (`schedule_commands.go:30-69`, `laravel.go:730`). The analyzer can't see whether a function is registered, and takes the shape as the sign, as T14 takes the registry. A schedule made by `schedule.New`, held in a variable, or received by a function of another shape is silent, since `Check` may never run on it. It reads only the statements whose closest enclosing function is the schedule function, as expression statements and `defer` statements. `buildSchedule` calls each schedule function once and then `Check` once (`schedule_commands.go:58-68`), so `Check` sees the tasks the function adds before it returns, a deferred call's included. A closure may run after `Check`, as a task's run function, a hook, or a goroutine does, and then `Check` never sees its task (`parsed` drops the error, and the task is never due). The analyzer can't tell when a closure runs, so it reads none, also one that runs before `Check`. A function of the schedule shape is still taken as registered when a run function calls it later, so its chains are reported though `Check` never sees them. Skipping nested functions of that shape would miss the usual `laravel.Options{Schedule: func(...) {...}}`, itself a closure in `main`. A parameter whose schedule the function overwrites (`*s = ...`) is treated as assigned. | Test | `cron/receiver.go`: `Schedule` and `Kernel`'s method, which the oracle runs, and `Receivers` (analysistest only: on the oracle's schedule `Check` rejects each, including a schedule function's chain on another schedule). `cron/later.go`: `Later`, which the oracle runs (a run function, a `Before` hook, and a `When` check that `Check` never sees, and a deferred chain it rejects), and `Closures` (analysistest only: a goroutine, and closures called or deferred at once, which `Check` may reject). Every oracle case is a schedule function. Controls "a chain on any schedule is read", "a schedule parameter the function assigns is read", "a schedule the function overwrites through its parameter is read", "a function of any two parameters is a schedule function", "a chain in a closure of the schedule function is read", "a deferred chain isn't read". |
| T22 | `Command` splits its trimmed line as `split` does, and fails at the constructor on an unmatched quote or escape, `the command line %q has an unmatched quote or escape`, or on a line without a word, such as only a comment, `the command line is empty`. The analyzer reports both at the constructor, with the task named by the trimmed line. | Oracle | `Analyze.command_task`, `Analyze.line_needed`. `cron/cron.go` (the Kinds cases of `"unclosed`, `'unclosed`, a trailing backslash, `# a comment`, and spaces). Controls "a command line that doesn't split is silent", "an empty command line is silent". |
| T23 | `WithoutOverlappingFor` fails on a lifetime that isn't longer than zero, `the overlap lock needs a lifetime longer than zero, but it was given %s`, with the lifetime as `time.Duration` prints it. The analyzer reports it at its call when it reads the lifetime. | Oracle | `Analyze.fail_before_kind`, `Analyze.sim_failOurs`. `cron/cron.go` (the Kinds cases of `0`, `-time.Minute`, and `-1`). Control "an overlap lock of zero is silent". |
| T24 | A report on a tick is the error `laravel.New` gives it, `"laravel: the tick %q %s"` without its prefix, for every value the analyzer can't read. A report of a missing name, or of a name given twice in the list, holds whatever the other lists are. The others need T27. | Oracle | `Tick.sound`, `Tick.sound_name`, from `Tick.sound_from`, `Tick.guess_sound`. Witness through it: `Tick.sound_witness`. `TestTicksAgreeWithLean`, `TestLeanTicksAgreeWithTheFramework`, and `TestNewRejectsExactlyTheTicksTheAnalyzerReports`, which holds every error of a case, in order, to its wants (`tick/tick.go`). Control "a tick's want isn't what the framework says". |
| T25 | `checkTicks` gives a tick its first problem: no name, the name of another, a nil `Run`, an `Every` that isn't positive, a `Jitter` below zero or not below `Every`. The analyzer reports it only when it can tell that every check before it passes. A field the literal leaves out has its zero value. A `Run` is known to be a function when it is a function literal, or names a function or a method, and known to be nil when it is left out or `nil`. Anything else, such as a variable, may be nil. | Oracle | `Tick.unread_run_needed`, `Tick.unread_every_needed`. `tick/tick.go`, `tick/unsure.go` (analysistest only). Controls "a tick without a name passes", "a Run that may be nil is read as a function", "a nil Run is one it can't read", "a function literal is a Run it can't read", "a method is a Run it can't read", "an interval it can't read is zero", "an interval of zero passes", "a jitter below zero passes", "a jitter as long as the interval passes", "a tick without keys is read as its first field", "a tick's field is reported at the tick". |
| T26 | A name is taken by every tick before in the list, one with another problem included. A tick whose name the analyzer can't read, one that isn't a literal, or one with an index silences the later ticks' problems but a missing name and a name it has read before: it may have their name. | Oracle | `Tick.unread_name_needed`, `Tick.sound_name`. `tick/tick.go`, `tick/unsure.go` (analysistest only). Controls "a tick with the name of another passes", "a tick with a problem doesn't take its name", "a tick it can't name doesn't silence the ticks after it". |
| T27 | `laravel.New` checks one list, the ticks of every `Registrar.Ticks` call and then `Options.Ticks` (`laravel.go:587-588`). The analyzer reads each on its own, and takes the ticks of the others as having other names, as T14 takes the registry. When one before has the tick's name, `laravel.New` says that first, and the report is what it says once the name is changed. | Lean | `Tick.runtime_append`, `Tick.apart_needed`. A name that two lists share isn't reported (MR42). |
| T28 | When the analyzer reads every value of a list, it reports every problem `checkTicks` finds in it. | Lean + diff | `Tick.complete`. `TestTicksAgreeWithLean`. Control "the Lean model calls a tick without a Run one without an interval". |
| T29 | `Tick.runtime` is what `laravel.New` says of the ticks of an application, whether they are `Options.Ticks` or are given to `Registrar.Ticks`. | Oracle | `TestLeanTicksAgreeWithTheFramework` builds an application of each generated list, and requires every problem. Control "the Lean model's runtime swaps a tick's interval and jitter". |
| T30 | The analyzer reads the ticks of a `laravel.Options` literal only where `laravel.New` gets it as it is written: returned by a function, or given to `laravel.New` or `laravel.Run`. It can't see whether the function's caller changes the options, or builds an application of them, and takes the return as the sign. It reads the ticks given to `Registrar.Ticks` on the parameter of a function shaped `func(*laravel.Registrar) error`, under the rules T21 has for a schedule function. | Test | `tick/tick.go`, whose cases the oracle runs, all but `laravel.Run`'s, which ends the process. `tick/unsure.go` (analysistest only: options in a variable, given to another function, or whose ticks are assigned; a list in a variable or from `append`; a registrar in another variable, one the function assigns, a closure, and functions of other shapes). Controls "the options given to any function are read", "a function of any result is a Register function", "the ticks of any registrar are read", "ticks given to a registrar as a slice aren't read". |
| T31 | The analyzer's words for ticks, and the order and the conditions they are for, are `checkTicks`'s. | Test | `TestTickMessagesAreTheFrameworks` parses the framework's source. Control "the analyzer's words of a tick's Run differ from the framework's". |
| T32 | A report on a call of `task.Map`, `task.Each`, or `task.First` is the panic the call makes each time it runs, whatever its other arguments are: a constant limit below 1, or no functions. The check is the first statement of each function (`task/task.go:183`, `:220`, `:241`), so an empty list of items or a nil context doesn't come before it. As I2 says, a report assumes that the run reaches the call, and it doesn't look for a `recover`. | Oracle | `task/task.go` (`Calls`, one call for each case; `unreached`, a call that never runs and one whose panic is recovered, is analysistest only). `TestMessagesAreTheFrameworks` holds that the check comes first. Controls "a limit of zero passes", "First given a function is reported", "a task call's want isn't what the framework says". |
| T33 | The analyzer reads a call that names the function of `go.laravel.com/task`: with its type arguments or without, in parentheses, or with the package under another name or a dot import. It leaves out a function of the same name in another package named `task`, the package's other functions, and a call through a variable. It is silent on a limit that isn't a constant, on `First` given anything after its context, a slice with `...` included, and on a call whose arguments are one call of several results. | Oracle | `task/imports.go`, `task/task.go`, `task/unsure.go` (analysistest only: the framework panics). Controls "a limit it can't read is zero", "the limit of Map isn't read", "the limit of Each isn't read", "Run is read as First", "the functions of any package named task are read", "a call of several results is read as the arguments of a task call", "a task call through a variable has a callee", "a limit is reported at its call". |
| T34 | The analyzer's words for these calls, the condition each is for, and the place of the limit among the arguments are the framework's. | Test | `TestMessagesAreTheFrameworks` parses the framework's source. Control "the analyzer's words of a limit differ from the framework's". |
| T35 | A report that a task never runs means that `Check` accepts it and that its expression matches no minute of any year. The day of the month and the month must both match, unless both the day of the month and the day of the week are restricted, when either does (`schedule/cron.go:163-170`). Every day of every month, February 29 included, falls on each day of the week in some year, and `L` is a day of every month. So it is so exactly when the day of the week is `*` and no month that the expression names has the first day that it names. The analyzer is silent on a name, a field, or a kind check that it can't tell, on a call that may have failed, and on a parse that panics. The words are ours, since the framework says nothing until `schedule:list`. | Oracle | `TestATaskOfADayThatNoYearHasNeverRuns` lists each case of `testdata/schedule/never/never.go`. Controls "a day with a day of the week never comes", "the last day is a day that no month has", "February never has a day 29", "the first day named is the only one", "only the first month of a range is looked at", "a month's step is ignored", "a stepped month stops at its first value", "a star of months names none", "a task with a name it can't read never runs", "a task that may have failed never runs", "a task whose kind check may fail never runs", "a field it can't read names no day", "a parse that panics is a day that never comes", "a day that never comes is reported at the constructor". |
| T36 | A report on a program of `Schedule.Exec` means that no run of the task starts it: `exec.Command` takes the whole line as the name of one program (`schedule/schedule.go:169-174`, `schedule/run.go:451`). A name may hold a space, such as `My Tool.exe`, and `exec.Command` finds it in `PATH`. So a line of several words is one only when its first word has no path separator, and it starts with an interpreter and its script, with a tool of a short list, such as `git`, or with a variable, or an option follows, or it holds a pipe, a redirect, a `"`, a `*`, or an `&&`. Any other line may be the name or the path of a program. A fix is given only for a line that no shell would read another way, and whose program is certain to be its first word. The words are ours. | Oracle | `TestAProgramThatIsACommandLineNeverStarts` runs each case of `testdata/schedule/commandline/commandline.go`. Controls "a method expression of Exec is read from its receiver", "a method expression of Exec without a program has one", "any program of Exec is a command line", "a first word with a path is a program's", "an interpreter is given any file", "an interpreter's script is a program's name", "an option after a word is part of a name", "a number after a dash is an option", "any word is an option", "a dash alone is an option", "a line with a quote has a fix", "a variable of the environment is a program", "a pipe is an argument", "a pipe with arguments is given to Shell", "the other arguments are left out of the fix", "a program of one word is a command line", "a tool with a command is a program's name", "a pipe is part of a name", "an && is part of a name", "an & makes a command line", "a variable before a program is an argument", "a line with a semicolon has a fix", "a program whose name may hold a space has a fix", "a tool's command has no fix", "a program before an option may hold a space", "a program before a path may hold a space". |
| T37 | A report that a task never runs for its windows means that no minute at which its cron fields are due passes all of them. A window is asked at the due minute only, includes its ends, and crosses midnight when it starts after it ends (`schedule/run.go:356-374`). A repeat within the minute asks nothing more. The fix, `At` of the window's start, is given only for one `Between`. | Oracle | `TestATaskIsDueWhenTheReportSays` runs each case of `testdata/schedule/due/chain.go` for a week. Controls "a window shuts no time out", "a window that crosses midnight is empty". |
| T38 | A report that a frequency method replaces a value means that a method that takes the value from its caller, or whose name it is, wrote it, and that a later `Daily`, `Weekly`, `Monthly`, `Quarterly`, `Yearly`, `Hourly`, or `Every...Hours` wrote another one, which the task has (`schedule/frequencies.go:128-229`). The same value written again, and a value that an earlier call writes over a frequency, have no report. `Cron` is no chooser and no frequency method. The fix, the two calls the other way round, isn't given for the methods of hours, which would then replace a whole time, for `HourlyAt`, which would then run every hour, or for a task whose day of the month and day of the week are both restricted, which runs on both kinds of days in either order. | Oracle | `TestATaskIsDueWhenTheReportSays`. Controls "a method that takes a time replaces one", "the same value set again is a replaced one", "a task of two kinds of days has an order", "a replaced time comes before the days", "HourlyAt has an order with a longer period". |
| T39 | A report that a task runs on days that two methods name means that both the day of the month and the day of the week are restricted, so that a day that matches either is taken (`schedule/cron.go:158-170`), and that the day of the month is that of a method of a period, such as `Monthly`. `Cron` and `DaysOfMonth` say what they pick, so they have no report. | Oracle | `TestATaskIsDueWhenTheReportSays`. Control "a task of a period may pick a day of the week". |
| T40 | A report that a task runs every minute of a day means that no method wrote its minute or its hour, so both are `*` (`schedule/frequencies.go:159-189`), and that the last to write its day of the week is `Days` or names one day. `Weekdays` and `Weekends` read as a limit on a task of each minute, and have no report. A window, a `When`, or a `Skip` may pick the minutes, so a task with one has none. A task that is held and configured later isn't a statement, and isn't read (T21). | Oracle | `TestATaskIsDueWhenTheReportSays`. Controls "Weekdays alone is a task of every minute", "a window says nothing of the minutes". |

## U. Authentication

The auth area, `go.laravel.com/auth`. `modelcolumn` checks the column of a login (U1 to U7), `authuser` the type that the logged-in user is read as (U8 to U11), `authresult` the checks whose result is dropped (U12 to U15), `authlookup` how auth finds its users (U16, U17), and `userpassword` the passwords that are stored as they are and the secrets that a response sends (U40 to U43). `ModelUsers` finds the user of a login with a query of the model area, so the check of its `Username` is modelcolumn's, through `calls.Of`. Fixture paths in this family are under `testdata/auth/`. It has no Lean theorem of its own: once `calls.Of` has read `Username`, the check is Where's, whose theorems are `Column.soundWhere` and `Column.completeWhere` (E13, E14), and reading a literal rests on go/types, which is outside the Lean model. So does `authuser`, which asks go/types whether a type implements an interface.

| id | statement | status | evidence |
| --- | --- | --- | --- |
| U1 | A report on a `Username` is the panic that `ModelUsers.FindForLogin` raises each time it runs on the value, whatever the login is: `Query[U]` and then `Where` come before the query reads the database (`auth/users.go:82`). For a value given to `laravel.Users`, FindForLogin runs when the application checks a login, in `Attempt`, `AttemptThrottled`, or `Validate` (`auth/guard.go:312`), once `Options.Users` lists the provider. As I2 says, a report assumes that the run reaches it. | Oracle | `column/column.go` (`Logins`, which calls FindForLogin, and `Providers`, each of which `testdata/oracle/auth_test.go` puts in an application that checks a login with `auth.Validate`). Controls "a provider's Username isn't read", "a FindForLogin call's Username isn't read", "a provider's want isn't what the framework says". |
| U2 | The analyzer reads a value only as it is written where the framework gets it: the one that FindForLogin is called on, or that `laravel.Users` is given. No other code holds it in between. The analyzer assumes that a provider given as a pointer doesn't change its own `Username` in one of its methods. It is a literal of `auth.ModelUsers`, or of a struct that embeds one at any depth, by value or by pointer, or a pointer to either. `Username` is given with a key or without, in the embedded literal, or by a key that names it as a promoted field. | Oracle | `column/column.go` (`Providers`). `column/unsure.go` (the first cases, analysistest only) has a variable, a function's result, and a method expression. Controls "a pointer to a literal isn't read", "a key that names a promoted field isn't read", "a field of a generic struct isn't its origin's", "a literal without keys gives only its first field". |
| U3 | A value whose FindForLogin isn't ModelUsers's is silent: a struct that embeds one and declares its own, or gets it from another embedded type, one that embeds the `auth.Users` interface, and another package's type named `ModelUsers`. So is a call of another method of ModelUsers. | Oracle | `column/column.go` (Active, Wrapped, ModelUsers, and the last case of `Logins`). `column/unsure.go` (Decorated, analysistest only: the framework panics). Controls "every method of ModelUsers reads Username", "a ModelUsers of any package is auth's", "the FindForLogin of any type of auth is ModelUsers's", "a provider's own FindForLogin reads Username". |
| U4 | `Username` follows Where's rules for a column compared with `=` to a string: E13 for a qualified name, spaces, and a JSON path, and E14 for an embedded struct, which a string never fills. | Oracle | `column/column.go` (`Logins`). Control "a login may name an embedded struct". |
| U5 | The analyzer is silent when `Username` isn't a constant, and when it is empty or left out, which means email. It is silent too on a user type that is a type parameter, an instance of a generic type, a join row, or one the framework can't read: FindForLogin then panics before it reads `Username`, or the reader can't tell. | Test | `column/unsure.go` (Login, Keyless, Joined, Tagged). `column/column.go` (the cases of `handle` and of no `Username`, which the oracle runs). Controls "an empty Username is a column", "the login of a join row is checked". |
| U6 | The analyzer never reports `auth.Session`'s `Username`. Session gives it to ModelUsers only when `Options.Users` has no provider for the user type (`auth/guard.go:275-286`), and the two are most often set in different functions or packages, so telling needs the whole program. With a provider, `Username` is the form field that a failed login is reported on, which needs no column. | Test | `column/unsure.go` (the last two cases, one with a provider beside it). MR52. |
| U7 | FindForLogin's only call is the `Where` that `calls.login` describes, and no other method of ModelUsers reads `Username`. | Test | `TestLoginIsTheFrameworksWhere` parses the framework's source. Control "a login's Where differs from the framework's". |
| U8 | A report of `authuser` means that each run of the function panics, whatever the route. `guard` is the only guard of `auth`, and its user type is an `auth.Authenticatable` (`auth/guard.go:354`). `auth.User` and `Request.User` ask the guard's user for a pointer to exactly their type argument (`auth/auth.go:74`, `web/request.go:604`), so a type that isn't an `Authenticatable` is never the guard's. Without a guard they panic too (`auth/auth.go:164`, `web/request.go:601`). A guest is a nil pointer to the guard's type, which is another type all the same, so nothing returns before the panic. The words are ours, since the framework's differ by the route. | Oracle | `user/user.go` (`Reads`, `Channels`). `TestAReadOfATypeThatNoGuardLogsInPanics` runs each in a request without a guard, in one of a guest, and in one of a logged-in user, and compares the type in the report with the framework's. `TestEveryGuardLogsInAnAuthenticatable` parses the framework's source. Controls "a read that panics has no want", "a read that a guard allows has a want", "a want names another type than the read", "a channel's want names another type than its callback". |
| U9 | The analyzer reads each exported function and method of `auth`, `web`, and `routing` whose user type may be any and that reads the guard: `User`, `Authorize`, `Can`, `Ability.Allowed`, `GuestAbility.Allowed`, `Request.User`, `Channels.Private`, and `Channels.Presence`. `Authorize` and `Can` read the user before the ability runs (`auth/policy.go:127`), and a channel before its callback (`routing/channels.go:67`, `:93`). The type arguments of `Allows`, `AuthorizeFor`, and `Found` may be any too, but these read no guard. The compiler holds the others, such as `Login`, to `Authenticatable`. | Test | `TestReadersAreTheFrameworks` parses the framework's source. `user/user.go`. Controls "a function that reads the user isn't read", "the User of any package is auth's", "the ability of a type isn't auth's", "the last type argument is the user". |
| U10 | A type is an `Authenticatable` when its own method set has the three methods, those of its embedded types included. When only its pointer's has them, the report asks for value receivers. Else the report asks to read the type that the program's guard logs in. The compiler holds that one to `Authenticatable`, so it is another type once the program builds. Before that, it may be this type, so for a type of the user's module, that is no pointer and no interface, the report also names the method that is missing or has another signature, or all three when it lacks more than one. For an ability and a channel, it asks to check what the user may do: whoever changes only the type may compare a user's ID with a team's. It never asks for a second guard, since a session holds no type of its user (`auth/guard.go:663`). Nor does it name `AuthorizeFor`, which checks the subject that it is given, and never shows who the visitor is. | Oracle | `user/user.go` (Pointed, Mixed, Partial, Numbered, Junior, Generic, Named, Held, and pointers to three of the types). The oracle doesn't check the reason. `Texted` has the fix of Numbered, and `edits` is an ability of the type that is logged in, and the oracle runs both. `TestAuthenticatableIsTheFrameworks` compares the three methods with the framework's. Controls "a user type needs no remember token", "a user type has the methods of its pointer", "a user type lacks the methods of its pointer", "an interface that is no user type has no methods", "a pointer that is no user type has no methods", "an auth method of another type only needs a value receiver", "an auth method of another type is missing", "a pointer to a type with an auth method of another type is told to change the method", "an auth method with type parameters is one to change", "a type of another module can have the auth methods", "a type that lacks one auth method is told to have all", "a type that lacks each auth method is told to have one", "a read as a type without the auth methods has no fix", "a user who is read as another type may join each channel". |
| U11 | There is no report on a type that some guard could log in: an `Authenticatable`, a pointer to one or to a type whose pointer is one, or an interface that has its methods. Nor is there one on a type parameter, a type whose text isn't known (G4), or an ability in an interface. | Test | `user/unsure.go`, `user/user.go` (Member). Controls "a type that a guard can log in is reported", "a read whose words aren't known is reported". |
| U12 | A report of `authresult` on a check whose result is dropped means that the check refuses nobody. `Authorize` and `AuthorizeFor` only give what the ability gives, or a denial (`auth/policy.go:126-147`), `Can` and `Allows` a bool (`:113`, `:133`), and `Authenticated`, `Allow`, `CheckPassword`, `HasValidSignature`, and both `Verify` an error or a bool. The functions that make a refusal, such as `web.Fail` (`web/error.go:79`) and `auth.Deny` (`auth/policy.go:89`), do nothing else, and neither do the methods of a response that return it. What an ability does itself, such as writing a log, still happens. | Oracle | `unenforced/unenforced.go`, whose cases `TestADroppedCheckRefusesNobody` runs as a member that the check refuses. Controls "a dropped check isn't reported", "a method of a response takes its refusal away", "each method of a response gives the response", "a check in a var is kept", "a check that stops the user has a want", "the auth page shows a check in words the analyzer doesn't give", "the words of authresult need a row in SITES.md". |
| U13 | The error of `Can`, `Allows`, and `Allowed` is nil for a denial (`allowed`, `auth/policy.go:149`). So code that drops the answer and keeps the error lets in everyone whom the ability denies, and there is a report. Code that keeps the answer has none, whatever it does with the error, since the answer is false when the check fails. `Validate` (`auth/guard.go:201`) and `ValidateResetToken` (`auth/passwords.go:128`) say no by a nil user with a nil error, so there is a report when the user is dropped. The other functions of `auth` that give a user, and `rate.Attempt` and `rate.Check`, say no by an error, so there is none on `_, err := rate.Attempt(…)`. | Oracle | `unenforced/unenforced.go` (`Handlers`), `unenforced/unsure.go`. Controls "the error of auth.Can is a denial", "a user that is nil for a wrong password may be dropped", "the user of a reset token may be dropped", "a case that drops the user follows its report", "the second result of a check is always dropped", "a check whose result has a name is dropped". |
| U14 | Code that does only what a report of `authresult` names lets in whom the check allows, and nobody else. So the fix depends on what the function around the call returns, and there is none where a return doesn't stop the code that the check is for: in a function literal without a result, and after `go` or `defer`. A dropped `Allow` is to be returned only when it isn't nil, since conditions may follow it. The errors of both `Verify` have no status (`urls/signed.go:19`), and `web.Fail` would answer a tampered link with a 500, so the fix gives a 403, as `middleware.ValidateSignature` does. The oracle compares the status. | Oracle | `unenforced/unenforced.go` (each `Kept`, and `NoFix`, which only analysistest runs). Controls "a check that defer runs has a fix", "a check that go runs has a fix", "a return in a function literal stops the function around it", "a case that follows a report lets everyone in", "a link that fails its check gets a 500". |
| U15 | There is no report where a dropped result may be meant: on `auth.Check`, which code calls to see whether there is a guard, on `hash.Check` and `Hasher.CheckLogin`, which take as long for an unknown user as for a known one, in a test, and outside a function. Nor is there one on a check in a variable, or on an error that has a name and is never read. | Test | `unenforced/unsure.go`, `unenforced/unenforced_test.go`. Controls "a call of auth.Check is a check of the user", "a check that a test drops is reported", "a check outside a function is reported". |
| U16 | A report of `authlookup` on a lookup means that a user who no row holds gets the query's 404. `model.Find` and `Builder.First`, `Find`, and `Sole` give a `*db.NotFoundError` then (`model/query.go:626`), whose status is 404 (`db/db.go:974`), and `Session`, the guards of `auth.Via`, `Attempt`, and `SendResetLink` return any error that a lookup gives (`auth/guard.go:312`, `:394`, `auth/middleware.go:176`, `auth/passwords.go:75`), though `auth.Users` asks for nil and nil (`auth/users.go:20`). | Oracle | `lookup/lookup.go`. `TestALookupThatGivesTheNotFoundErrorAnswers404`, `TestAUserWhoIsGoneGetsA404`, and `TestAGuardThatGivesTheNotFoundErrorAnswers404`. Controls "a query of many models finds one", "a lookup with a want gives nil and nil". |
| U17 | A report of `authlookup` is on the return that the function is certain to reach once the query finds no user, and there is none when some code may handle the error or know the user: any statement between the two that names the error or the user, other than a comparison of the error with nil, or that may leave the statements around it, a `defer`, an `&err`, a function literal that uses the error, an error that the function doesn't declare, or a call before the query that takes a context, but for a guard's query of another model. Nor is there one on a query of another model than the user, on a method that the package calls itself or on an interface outside its tests, or in a function that isn't a method of a type that `laravel.Users` is given and isn't given to `auth.Via` or `RequestGuard.Or`. A method whose package doesn't give its type to `laravel.Users` has a fact, and the report is in the package that does, unless that package calls the method too. So the lookup that another package wraps with `auth.Found` has none. Nor has a guard that reads a parameter or the path of its route, the host, or a value of its context, or lets its request or the context out of sight, since its 404 may be meant. The context may go to the framework's functions, such as the query. The fix is `auth.Found` only when the return gives that user already, or gives nil where the error is never nil: `auth.Found` gives the user for a nil error (`auth/users.go:122`), so elsewhere it would log in a user whom the code refuses. | Oracle | `lookup/lookup.go`, `lookup/wrapper/wrapper.go`, `lookup/accounts/accounts.go`, `lookup/enrolled/enrolled.go`, `lookup/adapted/adapted.go`. `TestALookupThatGivesTheNotFoundErrorAnswers404`, `TestAUserWhoIsGoneGetsA404`, `TestTheAdviceKeepsABannedMemberOut`, `TestAGuardOfADomainMeansIts404`. Controls "a lookup with a defer is read", "an error branch may answer otherwise", "auth.Found is asked for where the error may be nil", "a guard that reads the path means no 404", "a guard's helper reads no path", "a function that gets a guard's context reads no path", "a guard that reads the host means no 404", "a lookup that a test calls is the package's", "a lookup is auth's without laravel.Users", "a lookup that another package gives to auth has no fact". |
| U40 | A report of `userpassword` on a stored password means that the database gets the text that the request sent. The framework hashes nothing on a write: a field is written as it is, and only a `Creating` or an `Updating` method of the model, a `db.Valuer`, or an `Encrypted` type changes it. The model has none of the two methods, its password is a `string` or a `*string`, and the value is a field of a form that the function reads and doesn't set, whose methods it doesn't call, given to `model.Create` or `model.Save` in a literal or by the only assignment before the write. The report says to store what `hash.Make` returns only when the framework refuses a request without the password. Otherwise it says to leave the field alone when none was sent, since the hash of an empty text lets in whoever types none. The context that it names is the write's, or the request that the form is from, when it has a name where the password is set. | Oracle | `password/stored/stored.go`, which `testdata/oracle` runs on SQLite: each case with a report stores the text of the request, and each that hashes stores a hash of it. `TestAPasswordThatMayBeMissing` logs in with an empty password. Controls "a stored password has no want", "a Creating hook hashes nothing", "every password that a request leaves out is hashed", "Bind checks the rules of a form", "a report names a context that has no name there", "a pointer from a function literal is one of its own", "an update by another name is of another model". |
| U41 | There is no report when the program may hash the password or replace it before or after the write, or when the input may be a hash already: with a hook, in a function or a method that gets the form, or the model at any time before the write, with a later `model.Update` whose values aren't written out with constant keys that leave out the column of the password, for a password that comes from no form of the function, for a field, a form, or a function that is named for a hash or an import, for a field with a rule that isn't one of a typed password, and when the function asks more of the field than whether it is empty. Nor is there one for a form that `JSON` or `JSONInto` decodes and that has an `UnmarshalJSON`, `UnmarshalJSONFrom`, or `UnmarshalText` method, which may hash. `Bind` and `Validate` decode field by field and call none, so they keep their report. Nor is there one for a form that is a pointer, unless each value that it gets is a pointer to a literal, from `new`, or from the request: code may hash the password through the other name. | Test | `password/stored/stored.go` (`Hashed`), and `internal/auth/credential` for what methods set and the rules. Controls "a pointer that is taken before the password is set hashes nothing", "a pointer to a variable of the function is no alias of it", "a later Update keeps the password", "an Update of another column replaces the password", "an Update with a key that isn't known leaves the password", "an Update with values from elsewhere leaves the password", "a condition on the password asks only whether it is empty", "a function that gets the form reads no password", "a field named for a hash holds a typed password", "a rule that a hash passes says nothing", "rules that are made elsewhere say nothing", "a form has a single name", "a call gives no pointer back", "an alias of a pointer is no pointer", "a method without a fact sets nothing", "each method of the framework has a fact", "a user without the framework has no facts", "a form that reads its own JSON hashes nothing". |
| U42 | A report of `userpassword` on a response means that the JSON holds the field that `AuthPassword` or `AuthRememberToken` returns. Two things are checked. The type writes the field: `web.JSON` and `web.Created` encode with `encoding/json/v2`, which writes every exported field but those tagged `json:"-"` (`web/response.go`), and an Inertia page encodes its props in the same way. And the value holds the secret: the same function gets it from a read of the framework that gives every column, from the logged-in user, or from a literal whose password is what `hash.Make` returned, on every way to the response, and changes nothing of it before. A remember token is empty for a user who never asked to be remembered, and a user that a program's own guard makes may lack either. | Oracle | `password/exposed/exposed.go` (`Sent`), which `testdata/oracle` serves for a user with both secrets: the response of each case with a report holds the hash or the token that it names. Controls "a sent secret has no want", "a user is there when its error is", "a user holds its secret before it is read", "any password of a literal is a hash", "a field of the same name above hides no secret". |
| U43 | There is no report on a response when the secret may be empty or left out: for a value of a parameter, a function of the program, a query with selected columns, a query that a function of the program gets or gives before it is run, or a literal without a password, for a type that writes its own JSON, an interface, a relationship of a model, and for a value whose secret the function, or code that gets the value, may empty. Nor when the function asks whether the secret is empty, in a condition, a comparison, a query, or a method of the user, of a copy of it, or through a variable that keeps the answer, or gives a query a column that isn't known, or for a logged-in user of a type that the package, or one that it imports, gives `auth.Via`, `Or`, or `auth.WithUser` without the certainty that it has the secret. A guard in a package that the response's package doesn't import isn't seen. | Oracle | `password/exposed/exposed.go`: the oracle requires that no response of `Clean` holds either secret, and those of `Unsure` have no report. `password/claims` has the guards, and the oracle serves the users that they log in. Controls "a query with a Select has every column", "a function of the program gives whole users", "a second read of the logged-in user gives another one", "a type that writes its own JSON sends every field", "a literal without a password has one", "an emptied field holds its secret", "a method that empties the secret leaves it", "a function that gets the address of a user leaves its secrets", "a function of the program keeps what it is given", "a condition on a secret says nothing of it", "a condition on a copy of a user says nothing of its secret", "rows without a password have one", "a variable that keeps an answer about a user says nothing", "a flag that is set for an error says nothing", "what a pointer writes is in no variable", "a channel gives nothing of an error", "a range gives nothing of a list", "a method value says nothing of a secret", "a token that a variable keeps from a copy says nothing", "a user that a literal returns is asked nothing", "a user in a literal is asked nothing", "a column that is not known filters no rows", "a query that a function of the program gets stays whole", "a query has one name", "a query of a function of the program holds whole rows", "a scope of the program filters no rows", "a struct whose field hides a method hides no secret", "a login leaves the logged-in user as it was", "every guard logs in whole users", "a function that logs in anyone knows the secrets", "a test logs in the users of the program", "a user that a guard reads whole has no want". |

## K. Validation

The validation area, `go.laravel.com/validation` and its package `rule`. Fixture paths in this family are under `testdata/validation/`. K1 to K3 are of `rule.Regex` and `rule.NotRegex`, which `validationrule` checks one call at a time, against one condition: it gives the pattern to `regexp.MustCompile`, as the framework does. So there is no order of checks to prove, no words to mirror, and no Lean port. K4 to K9 are of `validationform`'s report of a `validation.Sometimes` in a form that isn't the type of a struct's named field, such as `[]validation.Sometimes[string]`. The framework finds it with a walk over the form's type, which `internal/validation/form` mirrors, and `Validation/Walk.lean` is a port of both. K10 to K16 are of `validationrule` again: K10 to K13 of a `rule.Each` on a field that holds no items, such as a string, and of the calls that give rules, and K14 to K16 of the field pointers that `validation.For` refuses. K17 to K21 are of `validationform`'s report of a `Rules` method that validation can't call, which the walk of K5 finds too. K22 to K25 are of `validationrule`'s report of a database rule, such as `rule.Exists`, on a field that it can't compare with a column, such as a list. It fails for every value there, in words that don't tell why. K26 to K29 are of its reports of `rule.Distinct` outside `rule.Each`, which never fails, and of an upload rule, such as `rule.Image`, on a list, which fails for every value. K35 to K37 are of its report of a size rule, such as `rule.Max` or `rule.GT`, on a field without a size, or on two that it can't compare, which fails for every value. K40 to K44 are of its report of a date rule, such as `rule.Date`, on a field without a date that it can read or compare, which fails for every value too. K45 to K47 are of `validationform`'s report of a JSON name that two fields of a struct have, or that has a dot or is `*`, which the walk of K5 finds too. K48 to K53 are of `validationrule`'s reports of a text or list rule on a field that holds neither, of a comparison of a field with itself, of constant arguments that no value passes, and of a rule's method that validation never calls.

| id | statement | status | evidence |
| --- | --- | --- | --- |
| K1 | A report on a call of `rule.Regex` or `rule.NotRegex` is the panic the call makes each time it runs, whole, with its `regexp: ` prefix: `regexp.MustCompile`'s, for a constant pattern that doesn't compile. Each function compiles its pattern before anything else (`validation/rule/format.go:238`, `:244`), so a `rule.When` around the call, whose condition is false, doesn't stop it. As I2 says, a report assumes that the run reaches the call, and it doesn't look for a `recover`. A hint follows it when the first thing that Go refuses is a lookaround, or a backreference outside a class: to check that with a `rule.Func`, which can check anything. | Oracle | `regex/regex.go` (`Patterns`, one mistake for each case; `unreached`, a call that never runs, is analysistest only). Controls "a pattern that compiles is reported", "a pattern is compiled as POSIX", "a pattern is reported at its call", "a pattern's want isn't what the framework says". Controls "a lookbehind isn't one that Go refuses", "a lookahead for what isn't there is no lookaround", "every escape that Go refuses is a backreference", "a number in a class is a backreference". |
| K2 | The analyzer reads a call that names the function of `go.laravel.com/validation/rule`: in parentheses, or with the package under another name or a dot import. It leaves out a function of the same name in another package named `rule`, the package's other functions, and a call through a variable. It is silent on a pattern that isn't a constant. | Oracle | `regex/imports.go`, `regex/regex.go`, `regex/unsure.go` (analysistest only: the framework panics). Controls "the patterns of Regex aren't read", "the patterns of NotRegex aren't read", "the functions of any package named rule are read", "a rule called through a variable has a callee", "a pattern it can't read is one that doesn't compile". |
| K3 | The Go version that built the analyzer, and the one that builds the application, compile the same patterns and give the same words. | Out of scope | The analyzer can't see which Go builds the application. Both are at least 1.27, which each `go.mod` requires. A later Go that accepts more patterns would make a report false until the analyzer is built with it. `docs/validation.md` says so. |
| K4 | A report of a `validation.Sometimes` is the panic of the call that gives the form, without its `validation: ` prefix. It is on the first misplaced one that the framework's walk of the form's type meets, whatever types take the places of type parameters. A call of `web.Request` walks before anything else, so nothing comes before. `validation.Validate` first resolves the field pointers of the rules it is given, so a wrong one of those comes first, and the report is what the call says once they are right. A pointer that is nil when the call runs is refused first too. As I2 says, a report assumes that the run reaches the call. A hint follows it with the type that the field needs, one `Sometimes` around all of it, which the walk takes. There is none when a type of its own is around the `Sometimes`, when the call has it outside any field, or when another module declares the field. | Lean + diff | `Validation.Walk.sound`, whose hypothesis `Doubts` K5's test covers, with `sound_witness`. `Validation.Walk.found_misplaced`. `TestWalkAgreesWithLean`. `sometimes/sometimes.go`, which the oracle runs. Controls "the Lean model walks into a field that reads text", "a misplaced Sometimes's want isn't what the framework says". `Places` has a form with each such type, which the framework takes. Controls "a Sometimes in a type of its own is taken out of it", "a field gets the type that it has", "an embedded Sometimes gets the type that it has", "a Sometimes stays inside a Sometimes", "a pointer to a Sometimes is lost", "a map of Sometimes loses its keys", "an embedded Sometimes has a name", "a Sometimes of another module is the user's to move". |
| K5 | The analyzer's walk is the framework's: the order, the fields that input names, and the places it goes to, in `dot.CheckSometimes` (`internal/dot/struct.go:201`) for a call of `web.Request` and `checkSchema` (`validation/structs.go:446`) for `validation.Validate`, and for a call of `web.Request` that validates, after the first. The two differ on a struct that reads text, and `checkSchema` looks for other problems on its way. Between them, a call of `web.Request` walks with `checkBindSchema` (W9), and one that validates also with `checkAuthorizeSchema` (K45, W4). | Oracle | `TestWalkAgreesWithTheFramework` (build tag `schemaoracle`) gives generated forms to `BindInto`, `ValidateInto`, and `validation.Validate`. `sometimes/sometimes.go`. Controls "a Sometimes in a named field is misplaced", "a Sometimes may hold a Sometimes", "a pointer or a list seen before ends the walk", "a struct seen before ends the walk", "Validate walks into a field that reads text", "Validate takes a form that reads text as a scalar", "a binding call takes a field that reads text as a scalar", "a binding call looks for other problems", "a binding call reads the Rules methods of embedded types", "embedded structs aren't walked", "an embedded Sometimes is a named field", "a map of any keys is walked", "a map of named string keys isn't walked", "pointers aren't walked", "slices aren't walked", "arrays aren't walked", "the Sometimes of any package is validation's", "a field that an outer one hides is the form's", "a struct embedded twice claims its names once", "one of two fields of one name is the form's", "a struct that embeds itself has no fields", "an unexported field has a name", "a field tagged - has a name", "an embedded struct has no name of its own", "an embedded interface has a name", "the options of a json tag are a name", "a type reads text only by value", "generated forms pass with a struct embedded twice claiming its names once". |
| K6 | For a form without a type parameter, a binding call panics on a Sometimes exactly when the walk finds one. When the walk ends without one, no Sometimes in the form is misplaced, at any depth. | Lean + diff | `Validation.Walk.bind_exact`, `Validation.Walk.bind_complete`, `Validation.Walk.sound`. `TestWalkAgreesWithLean`. |
| K7 | The analyzer is silent where another end of the walk may come first: at a type parameter, and in `checkSchema` at a struct that embeds a type whose `Rules` method it can't reach, or at a type that holds itself without a struct between, on which the framework's stack overflows. It doubts more structs than the framework refuses, such as one that embeds an interface with a `Rules` method. | Lean + diff | `Validation.Walk.open_needed`, `Validation.Walk.doubt_needed`, `Validation.Walk.loop_needed` show what each guard is for. `sometimes/sometimes.go` (`Validates`), `sometimes/unsure.go` (analysistest only). Controls "a type parameter holds nothing", "a map keyed by a type parameter holds nothing", "Validate's walk of a tree ends", "the Rules method of a type that reads text is no problem", "an embedded type's Rules method is no problem", "an embedded list may have a Rules method", "an unexported embedded struct may have a Rules method", "an embedded struct tagged - may have a Rules method", "a type with two embedded Rules methods has none". |
| K8 | The calls that the analyzer reads are the exported functions of `web` and `validation` that walk a form's type, but for `(validation.Validator).Validate`. `validation.For` walks none. The form is the function's type argument, or what its argument points to, when the call shows its type. All but `Bind` and `BindInto`, which read no rules, first refuse one that isn't a struct, in other words. | Test | `TestPointsAreTheFrameworks` follows the walks through the framework's source. `sometimes/sometimes.go` (`Calls`), which the oracle runs. `sometimes/unsure.go`. Controls "a function that walks a form isn't read", "a form is another argument", "Validate walks as a binding call does", "a form that isn't a struct is walked by every call", "a binding function through a variable has a callee", "a method of any type with a request's names is read", "the receiver of a method expression is its form", "a call of several results has a form", "a form in an interface is known", "a call that only binds a form reads its Rules methods", "a call that validates a form only binds it". |
| K9 | A mistake gets one report in a package: at the field that is declared with it, when the package declares the field, and otherwise at the first call that meets it. One in a type of another package is a mistake of each field of this package that brings it into a form. When a type argument puts the Sometimes in a generic type's field, the mistake is at the field that gives the argument. When no field does, the form's type itself has the mistake, and the first call that gives that type is reported. The report names the Sometimes as reflection prints it, and there is none when the analyzer can't tell that, as for a type argument declared in a function (G4). | Test | `sometimes/once.go`, `sometimes/sometimes.go`, `sometimes/unsure.go`, `command/command.go`. Controls "a mistake is reported at each call", "a form that is a mistake itself is reported at each call", "a generic type's mistake is reported for each instance", "a mistake is reported in another package", "a mistake in a field is reported at the call", "a type argument's mistake is at the generic type's field", "a generic type's own mistake is at the field around it", "a generic type's well-placed Sometimes has its argument's mistake", "a type parameter hides what a generic type declares after it", "a generic type's map of any string keys holds nothing", "a type whose words aren't known is reported". |
| K10 | A report of a `rule.Each` is the panic of the call that gives the form's rules, without its `validation: ` prefix: `elementType`'s (`validation/for.go:148`), for a field, or an item of one, that is no slice, array, or map with string keys once pointers and `Sometimes` are taken off. An interface may hold items, so it isn't refused. `For` takes the fields, and the rules of each, in order, and panics at the first mistake. So of two reports in one call the second is what the call says once the first is fixed, as is a report after a mistake that the analyzer doesn't read. As I2 says, a report assumes that the run reaches the check. A hint follows it for a map with other keys, which a request can't fill either (`web/bind.go:432`). | Oracle | `each/each.go` (`Fields`, `Rules`), which the oracle runs. `each/unsure.go` (analysistest only: the framework panics on most, and never returns on a type that points to itself). Controls "an Each in an Each is of the field", "a pointer to a list holds no items", "a Sometimes of a list holds no items", "an interface holds no items", "the rules inside an item of an unknown type aren't read", "a type that points to itself holds no items", "a refused Each's want isn't what the framework says". No Lean model: the check is one condition on one type, with no order that another check of ours depends on. Controls "the keys of any field are to change for rule.Each", "a map behind a pointer has no keys". |
| K11 | A `rule.Each` is reported only when `For` is known to take its field's pointer (`validation/for.go:242`, `:365`), since it looks the pointer up before it reads the rules. The pointer is `&f.A.B`, where `f` is the form's variable. The analyzer finds the field by its place, as `walkType` does (`validation/for.go:188`), with the names that `dot.Fields` gives: also in a plain struct field, or in an embedded struct, and there only at the least depth. When `For` refuses the pointer, K14's report takes the place of this one, and of those of the rules inside the `Each`. | Oracle | `each/each.go` (`Calls`, `Fields`), `pointer/pointer.go` (`Taken`, `Rules`), `each/unsure.go`. `TestLookupAgreesWithTheFramework` (build tag `schemaoracle`) gives each generated field a `rule.Each`, whose panic names the field's path and type. Controls "a pointer to another variable's field is the form's", "a pointer to a field of another variable is taken by its place", "a pointer from a channel is a field's", "a field without a size has an address of its own", "a pointer to a field whose name has a dot is taken", "a pointer to a Sometimes's Value is taken", "a pointer into a struct that reads text is taken", "a struct behind a pointer is a part of the form", "a field of an embedded struct has the place it has there", "a field of a struct in the form has no path", "the rules of an Each on a refused field are read". |
| K12 | The rules that the analyzer reads are those the framework gets: each `rule.Each`, and each rule of K16, written in `rule.Field`'s arguments, past `Label` and `Invalid`, and in `rule.Message`, which keeps an `Each` (`validation/rule/rule.go:248`), `rule.When`, and `rule.Each` there. A `When` whose condition is false drops its rules before `For` sees them (`:225`). So a report in a `When` is of the runs where its condition is true, and there is none when the condition is the constant `false`. | Oracle | `each/each.go` (`Rules`; `unmet`, whose condition may be false, is analysistest only), `each/unsure.go`. Controls "a function that builds a rule, through a variable, has a callee", "a When that is false has rules", "a When whose condition isn't known has no rules", "a list of fields is a field", "Message hides an Each", "a field with a Label isn't read", "a field with an Invalid isn't read", "an Each with a Label isn't read", "an Each with an Invalid isn't read", "the Each of any package is the framework's". |
| K13 | The calls that the analyzer reads are the exported functions of `web` and `validation` that take a list of `FieldRules`, and the form is the argument before it, a pointer to a struct, also in a method expression, whose receiver comes first. Each gives them to `forTarget` (`validation/for.go:52`). `validation.For` and `validation.Validate` do so before they read anything else of the form. A call of `web.Request` first checks the form's type and authorizes the request, and reads its input, so it panics on each request that gets past those. The analyzer is silent when it can't tell how reflection prints the form's type or the field's, such as a type parameter's or a type's declared in a generic function (G4). | Test | `TestTargetsAreTheFrameworks` reads the functions from the framework's source. `each/each.go` (`Calls`), which the oracle runs, `each/unsure.go`. Controls "a function that takes rules isn't read", "a form is another argument than the one before its rules", "a call of several results has a form and rules", "a function that takes rules, through a variable, has a callee", "a form given with rules in an interface is known", "a pointer to a pointer is a form", "a part of a variable is the variable", "a form whose name isn't known is named", "a form that is a part of a variable is one of its own", "a field's type whose text isn't known is given". |
| K14 | A report of a field pointer is the panic of the call that gives the form's rules, without its `validation: ` prefix, at the pointer. `For` looks a pointer up by its address and type, and the analyzer gives the first of its refusals that holds, in `For`'s order (`validation/for.go:242`, `:365`): the field's path has a name with path syntax (`:252`), the pointer goes through a field of the form that is a pointer to a struct (`:389`), it leads into a struct that input gives as text, or to the form or an embedded struct that starts with one, which has the same address (`:394`), it leads to any other part of the form (`:398`), or out of it (`:401`). `For` looks up each field, then the pointers in its rules, before the next field. So of two reports in one call the second is what the call says once the first is fixed. A pointer through a nil pointer field panics in Go's words, before the framework gets the rules. Where a struct starts doesn't depend on the platform's sizes, and neither does any report. There is no report when reflection's text of a type in the words isn't known. A hint follows a refusal of a pointer that goes through a field: to give the struct there a `Rules` method, which validation calls when the pointer isn't nil (`validation/structs.go:148`). There is none when the user can't declare that method, when the struct has one, when input gives the struct as text, and when the rules name what the function declares, such as another field of the form. | Oracle | `pointer/pointer.go` (`Refused`, `Outside`), `each/each.go` (`Fields`). `TestLookupAgreesWithTheFramework` (build tag `schemaoracle`) gives generated pointers to `For`, and holds each refusal to the panic, whole. Controls "a name with path syntax hides one further in", "path syntax in a name is no problem of the fields inside", "any pointer field is the one that the source goes through", "a struct behind a hidden pointer is behind the field of its place", "every pointer leads to the form", "every struct around a field reads text", "a value that reads text is always a struct", "a scalar field holds every place before it", "a scalar field holds every place after it", "a place is found from the struct around it alone", "a pointer that leads out of the form is of a hidden field", "a type in the words is spelled as Go does", "a pointer that starts from no variable is looked up", "a refused pointer's want isn't what the framework says". No Lean model: the order is that of the framework's own checks, one after another, and the generated pointers compare the outcome itself, with the values where they are in memory. A port would restate the code. `pointer/pointer.go` (`lent`, and `Taken` with the rules of `payer`). Controls "rules that name a variable of the function can go to another", "no rules can go to another function", "the name of a package is a variable of the function", "a method is a variable of the function", "a variable of the package is one of the function", "a comparison with a field behind a pointer can go to its struct", "a generic struct takes a Rules method for one of its types", "a type that a function declares takes a Rules method", "a struct with a Rules method takes another", "a struct that reads text takes a Rules method", "a struct of another module takes a Rules method", "a struct without a name is always the user's". |
| K15 | A pointer is reported only when its place in memory is known well enough. Two variables share no memory. Two values share some only when one is a part of the other, so a pointer to a value of type A leads to no part of a B unless one type holds the other, or a type that differs from it in its name and tags alone, to which a pointer converts. The analyzer is silent when the types allow that a variable, or a pointer in one, leads to the form or into it, or that an earlier pointer field of the form leads to the same place, since `For` then names that field. Past an embedded pointer, `For` looks into the struct that it points to as well (`:314`), and may find the place there under another name, or twice, which it refuses as ambiguous. So the analyzer, for a `rule.Each` too, is silent when the type of a struct that embedded pointers reach, from one to the next, allows it to hold the place, or when that of a struct that a pointer field of theirs points to does. No other struct is added to what `For` looks into. The analyzer is also silent on a pointer to a field without a size, which may share its address. Package `unsafe` can break this, and isn't considered. | Oracle | `pointer/pointer.go` (`Taken`, `Outside`): the framework takes each of `Taken`. `pointer/unsure.go` (analysistest only: the framework panics on most). `TestLookupAgreesWithTheFramework`, whose pointers lead to parts of the form, of other variables, and of one another. Without its check for an embedded pointer, `indexFields` never ends on a struct that holds itself past one, such as `Taken`'s `looped`, so the control only weakens it. Controls "another value is never a part of the form", "two variables may share memory", "no pointer leads to a variable", "no pointer leads into a form that is a variable", "no other pointer field leads to the same place", "a pointer field may hold the address of anything but a struct's field", "a pointer variable of another value leads to the form", "a value around the place isn't one that a pointer leads to", "a pointer never leads to the start of the place", "the value that a pointer leads to is a part of no other", "a variable may be a part of another value", "an array holds nothing", "a struct holds only its own fields", "a pointer never converts to one of a type with other tags", "an embedded pointer leads to no field", "an embedded pointer may lead to any field", "no pointer field is past an embedded pointer", "a pointer field of the form is past an embedded pointer", "a struct in the form embeds no pointer", "a field past an embedded pointer has an offset in the form", "only the last embedded pointer counts", "generated pointers pass with values that never overlap". |
| K16 | The rules that take a pointer to another field are the 11 functions of package `rule` that make a `Check` with an `otherPtr`, and `For` looks that pointer up as it does a field's (`validation/for.go:105`, `validation/rule/rule.go:128`). It is reported wherever K12's rules are read, past the `Message` method too, and in an `Each` only when `For` is known to take the field, and the `Each` on it. | Test | `TestComparisonsAreTheFrameworks` reads the functions from the framework's source. `pointer/pointer.go` (`Rules`), which the oracle runs. Controls "a rule that takes a field pointer isn't known", "the pointer of a comparison isn't read", "a comparison with a Message isn't read". |
| K17 | A report of a `Rules` method is the panic of the call that gives the form, without its `validation: ` prefix: `checkMethods`'s (`validation/structs.go:588`, `:591`), for the first struct of the walk whose method has a signature that the framework can't call. It takes `Rules() validation.Rules`, and in a call of `web.Request` also `Rules(*web.Request) (validation.Rules, error)` (`web/validate.go:730`). A struct's method comes before the names of its fields and what is in them. The words give the method's type as reflection does, with a pointer to the struct as the first parameter, also for a value receiver. There is no report when a type's text isn't known (G4). A type parameter can change a method's signature, as `func (Page[T]) Rules() T` does. The model gives a struct one answer whatever takes the parameter's place, so this is outside the proof: `Words` is then empty in Go, since the struct's own name has the parameter too. | Lean + diff | `Validation.Walk.sound`, `Validation.Walk.refused_first`. `TestWalkAgreesWithLean`, and `TestWalkAgreesWithTheFramework` for what the model takes as given, that `refusedRules` is the framework's `checkMethods`. `signature/signature.go`, `signature/order/order.go`, `signature/request/request.go`, which the oracle runs. Controls "a Rules method that Validate can't call is no problem", "a Rules method may take a parameter", "a Rules method may give two results", "a Rules method may give anything", "a Rules method that takes the request can't be called", "validation.Validate has a request for a Rules method", "a Rules method may take the request and more", "a Rules method may take anything for the request", "a Rules method that takes the request may give one result", "a Rules method that takes the request may give any second result", "a Rules method with a parameter is ignored for its result", "a Rules method without a result is ignored for it", "a variadic Rules method takes a list", "reflection finds a generic method", "the Lean model calls every Rules method", "a refused Rules method's want isn't what the framework says", "the validation page shows a Rules method in words the analyzer doesn't give". |
| K18 | The method of an embedded struct is the form's too. The framework looks at it where it is declared, when its walk comes to a `Rules` method of any type that the form embeds (`embeddedHasRules`, `validation/structs.go:686`), and otherwise names the form. It tells a form's own method from an embedded struct's by the file of the first instruction (`isAutogenerated`, `:676`). The compiler never takes that instruction from a function that it inlined (`cmd/compile/internal/ssagen/ssa.go:7308`, Go 1.27.3), so a short method makes no difference. | Oracle | `signature/nested/nested.go`, whose embedded methods are all short enough to inline. `TestWalkAgreesWithTheFramework`. Controls "the Rules method of an embedded struct is the form's", "a Rules method that a form has from another type is no problem", "a form's Rules method is that of a struct it embeds", "the structs that an embedded struct embeds have no Rules", "the Rules method of an embedded interface is the form's", "the framework finds an unexported embedded interface", "a field of an interface type is embedded", "an embedded struct with a json tag gives the form its Rules", "generated forms pass with an embedded struct's Rules method as the form's". |
| K19 | A call of `web.Request` that validates looks at the `Rules` methods last: after `dot.CheckSometimes`, `checkBindSchema` (`web/bind.go:157`), and `checkAuthorizeSchema` (`web/validate.go:235`), each over the whole form, and after it authorized the request and read its input. So a misplaced Sometimes anywhere in the form is reported in its place, or two fields of one name (K45), or a field that input can't bind to (W8) or an `Authorize` method that it can't call (W3), which `webform` reports. One whose method the call runs on nil is reported too, by `webform` (W11), and there is no report when the call may run one on nil (W12). As I2 says, a report assumes that the run gets past the request's own checks. | Oracle | `signature/request/request.go`, `signature/order/order.go`. `TestWalkAgreesWithTheFramework` gives the generated forms to `ValidateInto`. No Lean model of the order: each walk has one of its own. Controls "a call of web.Request looks for a Sometimes after the Rules methods", "a call of web.Request reads no other problem before the Rules methods", "a form is read on past a pointer that may be nil". |
| K20 | When a call gives rules for the form, nothing looks at the form's own `Rules` method (`validation/validation.go:481`), but the methods of the structs inside are looked at, also when one is of the form's type. When the call gives them as a list, as in `rules...`, the list may be empty, so a form whose own method is wrong isn't reported. | Lean + diff | `Validation.Walk.given_needed`. `TestWalkAgreesWithLean`. `signature/given/given.go`, which the oracle runs. `signature/unsure/unsure.go` (analysistest only). Controls "a form's own Rules method is read when the call gives rules", "the rules of a call take the place of every Rules method", "a call never gives rules", "the name of an error bag is a rule", "the receiver of a method expression is a rule", "a list of rules isn't empty", "a list of rules is empty". |
| K21 | A `Rules` method gets one report in a package: at its name when the package declares it, and otherwise at the embedded field that gives it to the struct, at the field that holds the struct, or at the first call. So when a type of another package gives its method to two forms, each has a report, which names it. A method that takes the request is right for `web.Request`, so when `validation.Validate` refuses it, the call is the mistake: the first such call for each form is reported, wherever the method is. A method named `Rules` of a type that no call gives to the framework gets none. | Test | `signature/own/own.go`, `signature/nested/nested.go`. Controls "a generic type's Rules method is reported for each instance", "a Rules method is reported at the call", "a Rules method that takes the request is itself the mistake", "a Rules method that an embedded type of another package gives is at the call". |
| K22 | A report of a database rule, `rule.Exists`, `rule.Unique`, `model.Exists`, or `model.Unique`, is of a rule that fails for every value of its field that the framework checks, without a query: `QueryValue` refuses the value (`internal/dbrule/dbrule.go:29`, called at `validation/rule/database.go:206` and `model/rule.go:279`). The framework says what it says of a value that isn't in the table, so the words are ours. The framework skips the rule for a field that is missing or null, and for a nil list or map that is validated without its input, but not for an empty list (`isBlank`, `validation/validation.go:796`). It also skips it when a rule before it stops the field, or when the value or one around it was refused already, and the form is then refused all the same. As K10 says of a report after another mistake, a `model.Unique` that takes a column that isn't there from the field's name panics first (`model/rule.go:327`, MR2), and fails once it names one. | Oracle | `TestADatabaseRuleFailsWithoutAQuery` runs each case of `database/database.go` without a database: one with a want fails, one without asks for the database, and nothing happens to those of `Skipped`. `Inputs` are given the input too. `later` is analysistest only. Controls "rule.Exists and rule.Unique aren't read", "model.Exists and model.Unique aren't read", "a rule that asks for the database has a want", "a rule that fails without a query has no want". No Lean model: the check is one condition on one type. |
| K23 | `form.Compares` is the framework's `isScalar` (`internal/dbrule/dbrule.go:67`) on the field's type, past pointers and `Sometimes`, which `Bound` takes off. `QueryValue` reads `Input.Value` only for an interface, of which the analyzer doesn't know. A type is compared when its kind is a bool, a number, or a string, when it is a `driver.Valuer`, or when it gives a text that its pointer reads, unless its pointer is a `sql.Scanner`. `time.Time` is one of the last. The framework has a value, so the methods of the pointer make it no `driver.Valuer` and give no text. The analyzer is silent all the same on a type with a method called `Value` that doesn't count, by its receiver or its signature. A `uintptr`, which the framework refuses, is taken for a number. | Oracle | `database/database.go` (`Fields`), `database/unsure.go` (analysistest only: the rule fails in most, and the framework never returns on a type that points to itself). Controls "a database rule compares a list", "a database rule doesn't compare a bool", "a database rule doesn't compare an integer", "a database rule doesn't compare a float", "a database rule doesn't compare a string", "a database rule compares a complex number", "a database rule doesn't compare a type with a text form", "a type whose pointer alone gives a text has a text form", "a text form that nothing reads is compared", "a type that reads a column and gives it no value is compared", "a driver.Valuer isn't compared", "a Value method of the pointer is the value's", "a Value method of any signature is driver.Valuer's", "a type with a Value method is known not to be compared", "an interface is known not to be compared", "an unknown type is compared", "a database rule's field whose text isn't known is given". |
| K24 | A report names `rule.Each` only when that is a fix: `For` takes a `rule.Each` on the field (K10), and the rule compares an item (K23). It isn't named for a struct, a list of lists or of structs, or a list of `any`, nor for a list or an array of bytes, such as a `json.RawMessage`, where a lookup of each byte is no fix. For a struct that is the field itself, and has a field that `For` finds and the rule compares, the report says to give the rule to that one. No pointer leads to a field of an element, of a `Sometimes`, or of what a pointer points to. A `model.Unique` without a column then takes it from the item's index or key, and panics, so the report says to name one. | Oracle | `database/database.go` (`Elements`: the fix asks for the database, for each type whose report names it). Controls "the fix of a database rule is always rule.Each", "the fix of a database rule is never given", "the fix of a database rule on bytes is rule.Each", "a model.Unique with a column has to name it", "a model.Exists has to name a column", "the validation page shows a database rule in words the analyzer doesn't give". `Fields` has the field of a struct, which asks for the database. Controls "a database rule on any struct goes to one of its fields", "a database rule on an element goes to one of its fields", "a struct has a compared field whatever its fields are", "a struct in a Sometimes has a field that For finds". |
| K25 | A database rule is read where K12's rules are, and in an `Each` only when `For` is known to take the field, and the `Each` on it. A chain of methods that each return a copy is read as the call that it starts with, for a database rule as for `Label`, `Invalid`, and `Check`'s `Message`. They are all the methods of the five types that return a value of the type, and none changes the value that a rule compares. | Test | `TestCopiesAreTheFrameworks` reads the methods from the framework's source. `database/database.go` (`Rules`), which the oracle runs. `database/unsure.go`. Controls "a chain of a rule's methods isn't read", "a method that returns a copy isn't known", "a database rule on a field that isn't known is read". |
| K26 | A report of `rule.Distinct` outside `rule.Each` is of a rule that never fails. The rule fails when its value is counted more than once among the fields that its pattern names (`validation/field.go:690`), and a pattern names one unless a part of it is a `*` (`validation/paths.go:236`). Only `rule.Each` adds such a part (`validation/for.go:98`), since `For` refuses a field whose name is `*` or has a dot (`:215`). A name such as `a*b` is no pattern. This is so for a field of any type, an interface too. The rules of a nested form are given to each item on its own (`validation/field.go:677`), so a rule there doesn't compare the items with each other. Inside any `rule.Each` the rule compares the fields of its whole pattern, such as the elements of all the lists in a list of lists, so nothing is reported. The framework says nothing, so the words are ours. | Oracle | `TestADistinctOutsideAnEachNeverFails` runs each case of `distinct/distinct.go` with a value that is or holds a repeat: one with a want passes, and one without fails. No Lean model: the check is one condition on one path. Controls "a rule.Distinct isn't read", "a rule.Distinct in a rule.Each is reported", "a rule.Distinct on a field whose name has a * is in a rule.Each", "a rule.Distinct that fails has a want", "a rule.Distinct that never fails has no want", "the validation page shows a rule.Distinct in words the analyzer doesn't give". |
| K27 | A report of an upload rule, `rule.File`, `rule.Image`, `rule.Mimes`, or `rule.Extensions`, is of a rule that fails for every value of its field that the framework checks: the rule takes one `validation.File` (`validation/rule/file.go:55`), and the field is a slice, an array, or a map, past pointers and `Sometimes`. The framework makes a list of the uploads of such a field, even of one (`validation/validation.go:829`), and gives any other input as the bound value (`validation/paths.go:353`), which is no `File`. A type with a method called `ContentType` may be one when it is validated without its input, so it isn't reported. The framework says that the field must be a file or an image, so the words are ours. K22 says which values aren't checked. `rule.Max` and the like count the items of a list, and measure one upload, so they work in both places. | Oracle | `TestAnUploadRuleFailsOnAList` gives each case of `upload/upload.go` a request with images: one with a want fails, and one without passes, but fails for the same request with texts. `upload/unsure.go`, `forms`, and `queried` are analysistest only. No Lean model: the check is one condition on one type. Controls "an upload rule isn't read", "a list may be one upload", "an array may be one upload", "a map may be one upload", "a field that isn't a list never has one upload", "a list with the methods of an upload is none", "an upload rule on a field of an unknown type is read", "an upload rule's field whose text isn't known is given", "an upload rule that passes has a want", "an upload rule that always fails has no want", "the validation page shows an upload rule in words the analyzer doesn't give". |
| K28 | A report of K26 or K27 names `rule.Each` only when that is a fix. For `rule.Distinct`, it is when `For` takes a `rule.Each` on the field and an item is a value that K23 knows, but no byte. It isn't named for a list of structs, of lists, or of `any`, whose elements the rule does compare. For an upload rule, it is when a request can bind uploads to the items: the field is a `[]*web.Upload` itself or a map of them, also in a `Sometimes`. A request with a list of uploads for an array, a named list, or a pointer to a list is refused before any rule runs (`web/bind.go:390`, `:405`, `:461`). It isn't named in the calls of `QueryInto`, which has no uploads, and of `validation.Validate`, where a rule gets the form's `web.Upload`, which is no `validation.File`, nor for a rule that is in a `rule.Each` already. For an array or a named list of uploads that the user can declare another way, the report says to make it a `[]*web.Upload` first. A `rule.Max` keeps the size of an array, which a request may leave slots of empty (`web/bind.go:588`). | Oracle | The `Elements` of `distinct/distinct.go` and `upload/upload.go` are the fix, for each type whose report names it. Controls "the fix of a rule.Distinct is always rule.Each", "the fix of a rule.Distinct is never given", "the fix of an upload rule is always rule.Each", "the fix of an upload rule in a rule.Each is another", "every call gives the rules uploads", "a query string has uploads", "validation.Validate gives the rules uploads", "a Sometimes of uploads holds none", "a request binds uploads to a named list", "a request binds uploads to an array", "a request binds no uploads to a map", "a pointer to any type is an upload", "another name of *web.Upload is no upload". Controls "the user can change the type of any list of uploads", "a list of uploads in a list is a field", "an array of uploads is to change where a rule reads no upload", "an array of anything lists uploads", "a list that a request binds uploads to is to change". |
| K29 | The rules of K26 and K27 are read where K12's and K25's are. `rule.Distinct`, `rule.File`, and `rule.Image` are variables of package `rule`, so they are read by name, also from a dot import, and at the start of a `Message`. The upload rules are all those of the package that ask a field for its `File`. | Test | `TestFileRulesAreTheFrameworks` reads them from the framework's source. `distinct/distinct.go` (`Written`) and `upload/upload.go` (`Rules`), which the oracle runs. `distinct/unsure.go`, `upload/unsure.go`. Controls "a rule that is a variable isn't known", "a rule in parentheses isn't known", "a rule of a package with a name isn't known", "a rule of a dot import isn't known", "a rule that is a variable of any package is the framework's", "a rule that is no variable is one", "an upload rule isn't known", "a rule.Distinct on a field that isn't known is read", "an upload rule on a field that isn't known is read". |
| K30 | A report of the value of `rule.After`, `rule.AfterOrEqual`, `rule.Before`, `rule.BeforeOrEqual`, or `rule.DateEquals` is the panic the call makes each time it runs, without its `validation: ` prefix, for every value that the variables in it may have. `dated` (`validation/rule/date.go:126`) tells the value apart by its type: a `date.Date` must be a day that `datetime.Date` reads (`internal/datetime/parse.go:10`), a `time.Time` must not be zero, and any other must be a pointer that isn't nil. So a value of another type is refused whatever it is, also one of a type made from `date.Date`. One of the right type is reported only when it is written in the call: a `date.Date` literal of constants, `time.Time{}`, whose fields no other package can name, and nil converted to a pointer type. The analyzer is silent on an interface and on a type parameter. As I2 says, a report assumes that the run reaches the call. | Oracle | `moment/moment.go` (`Moments`), which the oracle runs. `moment/unsure.go` (analysistest only: the framework panics). No Lean model: the check is one condition on one value, in the framework's order. Controls "a refused date is reported at its call", "a date that is no day of the calendar is fine", "a date with a part that isn't a constant is no day", "the year 0 is in the calendar", "the parts of a date are read by their place", "a zero time is fine", "a time in a variable is zero", "another name of date.Date is another type", "an interface holds no date", "a pointer that isn't known to be nil is refused", "a nil pointer is taken", "a function given nil returns nil", "a pointer converted to a type is nil", "a refused date's want isn't what the framework says", "the validation page shows a refused date in words the analyzer doesn't give". |
| K31 | The rules of K30 are the functions of package `rule` that give their only parameter to `dated`, under the name that each gives it, which starts the message. | Test | `TestMomentsAreTheFrameworks` reads them from the framework's source. Controls "the name that the framework gives a rule of dates differs", "a rule that compares dates isn't known". |
| K32 | A report of `rule.DateFormat` is of a rule that accepts no text but its layouts. The rule accepts a text that `time.Parse` reads by a layout and that the layout then gives back (`validation/rule/date.go:63`). A layout in which `time` finds no element, such as `2006` or `Jan`, gives itself back for every time, so it accepts itself alone. The analyzer formats one time by the layout. It writes each element as a text that differs from it at a place that both have, so a layout with an element never gives itself: the first one starts at the same place in both. The call is reported only when no layout has an element, since one beside a good layout may be there to accept a word. A layout that isn't a constant, or a call without one, silences it. The framework says only that the field must match the format, so the words are ours. K22 says which values aren't checked, and K3 whose version of Go decides. | Oracle | `TestALayoutWithoutADateAcceptsOnlyItself` gives the rule of each case of `layout/layout.go` texts: one with a want accepts its layouts and none of about 100 dates, and one without accepts two texts or more. `TestTheProbeWritesNoElementAsItself` and `TestALayoutWithoutAnElementReadsItselfAlone` compare the time with `time.Parse` and `Format`. `layout/unsure.go` (analysistest only). No Lean model: Go's own `time` is what the check runs. Controls "a layout isn't read", "a layout with a part of a date is reported", "a layout that isn't a constant is left out", "a call without a layout is reported", "the probe writes a part of a layout as it is", "a layout that accepts dates has a want", "a layout that accepts only itself has no want", "the validation page shows a layout in words the analyzer doesn't give". |
| K33 | A report of a pattern that no text matches is of a `rule.Regex` that fails for every value, or a `rule.NotRegex` that passes every text (`validation/rule/text.go:280`, `validation/rule/format.go:246`). The analyzer follows the syntax tree of the pattern, and the places a match may come to, told apart by whether there is text on each side: `^` holds only without text before it, `$` only without text after it, and a character needs text after it and leaves some before. It leaves out each part that a match may leave out, and takes a repeated part once, since a match without them has less text around each `^` and `$`, which then hold too. It takes the ends of a line and `\b` to hold. So a pattern that ends nowhere has no match. A pattern that doesn't compile gets K1's report alone. The framework says only that the format is invalid, or nothing, so the words are ours. K22 says which values aren't checked. | Oracle | `TestAPatternThatNoTextMatches` runs each case of `delimiter/delimiter.go`: the pattern of one with a want matches none of the texts, and that of one without matches its own. `TestPatternMayMatchAgreesWithRegexp` compares the check with Go's `regexp`, which the framework uses, on 20000 patterns made at random and every text of `a` and `/` up to 5 long, both ways. `delimiter/unsure.go` (analysistest only). No Lean model: that test compares the check with the engine itself, which a model would have to be compared with too. Controls "a pattern that no text matches is fine", "a ^ may come after text", "the end of the text may come before text", "the start of a line is the start of the text", "the end of a line is the end of the text", "a character may come after the end of the text", "a pattern needs its last branch", "a part under a ? is needed", "a part under a * is needed", "a part under a + may be left out", "a pattern with a repeat isn't written out", "regexp matches a pattern that no text should", "NotRegex fails for a pattern that no text matches", "a pattern that a text matches has a want", "a pattern that no text matches has no want", "the validation page shows a pattern in words the analyzer doesn't give". |
| K34 | A report of K33 gives a pattern to write only when the pattern is written as PHP writes one, and a text may match the one inside: it starts and ends with one of `/`, `#`, `~`, `@`, `%`, and `!`, which Go reads as themselves, and what follows is of the flags `i`, `m`, `s`, and `U`, which Go has, and `u`, which it needs no flag for. The pattern must have no part that PHP reads in another way: `\v` and `{,2}`, and under `u`, which also sets PCRE2_UCP, `\w`, `\d`, `\s`, `\b`, their capitals, and the POSIX classes, which then know every script. With `i` and `u`, both fold the case of every script. These differences are left, and `docs/validation.md` gives the first two: PHP's `$` also matches before a last line feed, without `u` PHP reads bytes and folds only ASCII, its `\s` takes a vertical tab, and under `m` its `^` doesn't match after a last line feed. | Oracle | The `Fixes` of `delimiter/delimiter.go`, which the oracle runs, are the patterns that the reports give, and match the text that the user means. Controls "the delimiters of a pattern aren't known", "a pattern with one delimiter has two", "any character is a delimiter", "Go has PHP's flag u", "any text after a pattern is its flags", "Go's classes know every script, as PHP's do under u", "PHP's flag u changes the classes that it doesn't", "an escaped backslash starts another escape", "PHP reads every other part of a pattern as Go does", "the flags of a pattern are dropped", "a pattern to write that no text matches is given". |
| K35 | A report of a size rule, `rule.Min`, `rule.Max`, `rule.Between`, `rule.Size`, `rule.GT`, `rule.GTE`, `rule.LT`, or `rule.LTE`, is of a rule that fails for every value of its field that the framework checks. The first four ask the field for its `Size` (`validation/rule/size.go:241`), which a field without a kind doesn't have (`validation/field.go:360`). The others fail when the kinds of the two fields differ (`validation/rule/size.go:674`), and otherwise ask both for their size, so one field without a kind is enough, whatever the other is. When only the other one has none, the report names it. The framework says that the field must be greater or less, so the words are ours. K22 says which values aren't checked. A comparison isn't either for a default of the form whose other field has no value (`validation/validation.go:713`). When the input of the other field doesn't fit its type, the rule gets that input as it was sent, and may pass (`validation/paths.go:374`): the form is then refused for the other field, or a query string is checked again without it (`web/validate.go:490`). One value does pass: in a query string, a blank for the other field, such as `on=`, is no failure to bind (`web/bind.go:305`) and is read as the text that it is (`validation/paths.go:368`), so a comparison of a text with it may pass, in an application whose middleware doesn't turn a blank into null, as the default `middleware.ConvertEmptyStrings` does (`laravel.go:1071`). A report ends with a fix where one is certain. A rule on a `bool` never does more than fail, so it can go, or be `rule.Accepted` or `rule.Declined`. One on a date can go, or be one of the rules of dates. A comparison with a `bool` needs a field of the measure that the first has instead. One of a text with a date can be the rule of dates, which reads text. Any other field without a size, such as an amount, may stand for another check, so there is no fix. A text beside a number becomes one only if it holds one, which the user knows, so the report says that. | Oracle | `TestASizeRuleFailsWithoutASize` runs each case of `size/size.go` with values of the size 1, 2, and 3: one with a want fails all three, and one without passes one and fails another. `Inputs` are given a request. `size/unsure.go` is analysistest only. No Lean model: the check is one condition on two types. Controls "a size rule isn't read", "the other field of a size rule isn't read", "a size rule on a field that isn't known is read", "a field without a size has one", "a size is compared with a field that has none", "the other field without a size isn't named", "two numbers can't be compared", "a field of an unknown size is compared", "a size is compared with an unknown one", "a size rule's field whose text isn't known is given", "a size rule that measures a field has a want", "a size rule that always fails has no want", "the validation page shows a size rule in words the analyzer doesn't give". Controls "a comparison of a field without a size is to be removed", "a date without a size is a value of any kind", "every field without a size is a bool", "a number is compared with text", "the number of two fields is the text", "a list may hold one number", "the user can make a text of any module a number". |
| K36 | `form.MeasureOf` is the framework's `kindOfType` (`validation/field.go:179`) on the field's type, past pointers and `Sometimes`, or on an item's in a `rule.Each`. The value counts only when the type has no kind (`:93`). A value of a `bool`, or of a struct that reads text, such as a `time.Time`, has none either, since a request that fits the type gives the rule the bound value (`validation/paths.go:378`). It is silent on the types whose value may have one: an interface, a struct that reads no text, which a request gives as a map (`:380`), and a type with a method called `ContentType`, which may be a `validation.File`. It is silent on a `func`, a `chan`, a complex number, and a `uintptr` too, which have none, since a call of `web.Request` panics on a form with one first (`web/bind.go:189`). A type made from `numeric.Decimal` or `big.Int` is another type, and a `uuid.UUID` is a list of 16 bytes. | Oracle | `size/size.go` (`Fields`, `Pairs`, `Elements`, `Inputs`), `size/unsure.go`. Controls "a field of an unknown type is measured", "a numeric.Decimal has no size", "a big.Int has no size", "a slice isn't measured", "an array isn't measured", "a map isn't measured", "a string isn't measured", "an integer isn't measured", "a float isn't measured", "a uintptr is measured", "a bool may have a size", "a complex number has no size", "a struct that reads text may have a size", "every struct has no size", "a type that a request can't bind has no size", "a type with the methods of an upload has no size". |
| K37 | The rules of K35 are the functions of package `rule` that make a `Check` with a `sizeOp`, or that give `compared` a comparison, and are read where K12's and K16's are. A report names the rule of dates that gives `dated` the same comparison, such as `rule.After` for `rule.GT`, only when both fields are a `time.Time`, or both a `date.Date`: a time and a date never compare (`validation/rule/date.go:159`). | Oracle | `TestSizeRulesAreTheFrameworks` reads the rules and their comparisons from the framework's source. The `Dates` of `size/size.go` hold the rule that each report names, which the oracle runs. Controls "a size rule isn't known", "the rule of dates beside GTE is GT's", "every rule checks a size", "the fix of a size rule without another field is a rule of dates", "the fix of a comparison is always a rule of dates", "the fix of a comparison is never given", "a rule compares a time with a date", "a rule of dates compares any two of a type", "no rule compares two times", "no rule compares two dates", "a pointer to a time is no time", "another field's pointer to a time is no time". |
| K40 | A report of a date rule is of a rule that fails for every value of its field that the framework checks. The rules are `rule.Date`, `rule.DateTime`, `rule.DateFormat`, the five of K30, and the four on today's date. Each reads a value by its type (`validation/rule/date.go:58`, `:114`, `:189`, `:201`). The value is the one bound to the field, not the text of the request (`validation/paths.go:385`): one that doesn't bind, which the framework keeps as it was sent (`:374`), has its rules skipped (`validation/validation.go:398`). A `validation.Input` made by hand whose `Data` was never bound to its `Target` would give a rule the text for a nil pointer, against what `Input` asks for. The framework says that the field must be a valid date, or a date after another, so the words are ours. K22 says which values aren't checked. | Oracle | `TestADateRuleFailsOnAnotherKindOfDate` gives each case of `dated/dated.go` a request with a good value for every field: one with a want fails, one without passes, and one of `Today` without a want asks for the application's clock, as only a rule that has read a date does. Nothing happens to those of `Skipped`. `later` and `queried` are analysistest only. No Lean model: the check is one condition on two types. Controls "a date rule isn't read", "a date rule that reads its field is reported", "a date rule that passes has a want", "a date rule that always fails has no want", "the validation page shows a date rule in words the analyzer doesn't give". |
| K41 | `form.DatesIn` gives the type of a field's value, past pointers and `Sometimes`, and the dates that the framework may read in it: `calendar` reads a `date.Date`, `instant` a `time.Time`, and both read text, a value of any string kind, as `rule.DateFormat` does. A type made from one of the two, or that embeds it, is another type, and so is one that reads or writes text without being a string. The analyzer is silent on an interface and on a type parameter. | Oracle | `dated/dated.go` (`Fields`, `Direct`), `dated/unsure.go` (analysistest only: the rule fails in most, and the framework never returns on a type that points to itself). Controls "a time.Time holds no date", "any struct is a time.Time", "a date.Date holds no date", "text holds no date", "a number holds the dates that text does", "an interface holds no date for a date rule", "a date rule is given the pointer in its field", "a date rule on a field of an unknown type is read", "a date rule's field whose text isn't known is given". |
| K42 | A comparison fails for every value when no kind of date is one that both sides may hold, since it needs both to be a day or both to be a moment (`validation/rule/date.go:159`, `:173`). The other side is a field that `For` is known to find by the pointer (K14), or a value whose type is `date.Date` or `time.Time` itself. One of any other type is refused when the rule is built (K30), so nothing is said of it here. A field that is missing, null, or blank when it is compared with fails the rule too. One that doesn't bind is read as it was sent, and the form is then refused for it. In a query string, a default of the field compared with fields without a value isn't refused (`validation/validation.go:698`), but any value that the query gives is. | Oracle | `dated/dated.go` (`Limits`), `dated/unsure.go` (analysistest only). Controls "what a date rule compares its field with isn't read", "a date rule compares its field with no date when it isn't known", "a value that a date rule is given is a field's", "a pointer to a date is a date to compare with", "a value that rule.After refuses is one to compare with". |
| K43 | A report of K40 names a fix only when it is one: `rule.DateTime` for a `rule.Date` on a `time.Time`, `rule.Date` for a `rule.DateTime` on a `date.Date`, and `rule.Each` when `For` takes one on the field (K10) and the rule may pass for an item, compared with what the rule is given. For a comparison of a day with a moment, it says to make both fields one kind, when the user can change both, or to convert the value that the rule is given. `date.Of` gives the day of a moment in the moment's own time zone, and each of the five rules then compares days. A day is compared with a moment by a midnight: the one that starts it for `rule.AfterOrEqual` and `rule.Before`, and the one that ends it for `rule.After`, which becomes `rule.AfterOrEqual`, and `rule.BeforeOrEqual`, which becomes `rule.Before`. `rule.DateEquals` has no fix, since that takes two rules. A `rule.DateFormat` on a date can go, since the framework reads the date before any rule, in one form only (`web/bind.go:479`, `:486`). | Oracle | `dated/dated.go` (`Rules`, `Elements`: the fix passes, for each kind of field whose report names it). Controls "the fix of a date rule is always rule.Each", "the fix of a date rule is never rule.Each", "the fix of a date rule is rule.Each whatever it compares with", "the fix of a date rule on any field is the other rule", "the fix of a date rule is never the other rule". `Limits` has the converted values, on both sides of the edge. Controls "the user can change a field of any module", "a field of a type parameter's type is the user's to change", "a comparison with a number is one of two dates", "the user can change a field with a date of any module", "the user can change the other date of any module", "a time to compare with is a date", "a date is written as a time is", "a rule.DateFormat on any field is one on a date". |
| K44 | The rules of K40 are read where K12's and K29's are. They are all the functions and variables of package `rule` that reach `calendar`, `instant`, or `time.Parse`, with the kinds that those read. | Test | `TestDateRulesAreTheFrameworks` reads them from the framework's source. `dated/dated.go` (`Rules`, `Today`), which the oracle runs. `dated/unsure.go`. Controls "a date rule isn't known", "rule.Date reads a date with a time", "a date rule on a field that isn't known is read". |
| K45 | A report of two fields of one JSON name is the panic of the call that gives the form, without its prefix. `validation.Validate` raises it in `checkSchema` (`validation/structs.go:485`), with the prefix `validation: `, for the first struct of the walk of K5 in which two fields at one depth claim one name: after the struct's `Rules` method, and before the types that it embeds and all that it holds. A call of `web.Request` that validates raises it in `checkAuthorizeSchema` (`web/validate.go:266`), in the same words with the prefix `web: `, before it reads a `Rules` method. That walk goes to more structs: one that reads text, and one that is embedded with the tag `json:"-"`. Before it, the call looks for a misplaced Sometimes and for a field that input can't bind to, each in the whole form, so the first is reported in its place, and `webform` reports the second, or an `Authorize` method that comes first (W3, W8). The names are compared as they are, so `name` and `Name` are two. A field hides those of its name deeper in an embedded struct, and one struct embedded twice at one depth claims each of its names twice. The words name the first such name of the struct, those at the least depth first. | Lean + diff | `Validation.Walk.sound`, `Validation.Walk.twice_first`, and `Validation.Authorize.sound`, `Validation.Authorize.twice_first` for a call of `web.Request`. `TestWalkAgreesWithLean`, `TestAuthorizeWalkAgreesWithLean`, and `TestWalkAgreesWithTheFramework` for what the model takes as given, which structs have such fields. `naming/naming.go` (`Twice`), `signature/order/order.go`, `signature/request/request.go`, which the oracle runs. `naming/unsure.go` (analysistest only). Controls "two fields of one name are no problem", "a call of web.Request takes two fields of one name", "a call of web.Request goes to no embedded struct tagged -", "a call of web.Request goes on past two fields of one name", "a name that two fields have has path syntax", "two fields of one struct never have one name", "a struct that is embedded twice embeds its own once", "the last name that two fields have is reported", "the Lean model gives each field a name of its own", "the want of two fields of one name isn't what the framework says", "the validation page shows a JSON name in words the analyzer doesn't give". |
| K46 | A report of a JSON name that has a dot, or is `*`, is the panic of the call that gives the form, without its `validation: ` prefix: `checkSchema`'s (`validation/structs.go:494`), for the first such name that its walk comes to. The framework looks at the name of a field when it comes to the field, after what the fields before it hold. A call of `web.Request` that validates comes to it last, as to a `Rules` method (K19). One that only binds the form reads no name, and `validation.For` only that of a field it is given (K14). When a rule of the call names the field, `For` panics first, and in the same words when the field is the form's own. | Lean + diff | `Validation.Walk.sound`, `Validation.Walk.syntax_in_order`. `TestWalkAgreesWithLean`, `TestWalkAgreesWithTheFramework`. `naming/naming.go` (`Syntax`), `sometimes/sometimes.go` (`Validates`), which the oracle runs. Controls "path syntax in a name is no problem", "a name may hold a dot", "a name may be an asterisk", "a binding call refuses a name with path syntax", "a name with path syntax is a misplaced Sometimes", "the Lean model reads no name with path syntax", "generated forms pass with path syntax in a name", "the want of a name with path syntax isn't what the framework says". |
| K47 | A name of K45 or K46 gets one report at a place in a package, the closest of its places that the package declares, and else at the first call that meets it. The places are the field that has the name, the embedded structs that lead to it, and the field that holds the struct. Of two fields the last has the mistake. When embedded structs have them, the mistake is at the last of those, since only the struct that embeds both can tell. `go vet`'s structtag reports two fields with one `json` tag too, at the same field. This report stays, since vet says nothing of the panic, and compares no field without a tag. There is no report when reflection's text of the struct isn't known (G4). | Test | `naming/once.go`, `naming/naming.go`, `naming/unsure.go`, `signature/nested/nested.go`. Controls "the first of two fields of one name has the mistake", "the first way to a struct embedded twice leads to the last field", "the last struct that is read has the last field", "the first way to a struct embedded twice leads to the last struct in it", "the last struct that is read has the last struct in it", "a field inside one of two embedded structs has the mistake", "an embedded struct has the mistake of its own fields", "a generic type's name is reported for each instance", "a name with path syntax is reported at the field around its struct". |
| K48 | A report of a text rule is of a rule that fails for every value of its field that the framework checks. `rule.Email` and the like read the value with `stringValue`, which takes a string only (`validation/rule/text.go:311`), and `rule.Alpha` and the like with `textOf`, which takes a number too (`:326`). `rule.Password` asserts a `string` exactly (`validation/rule/password.go:117`). The value is the one bound to the field (`validation/paths.go:352`), so a field that is a bool, a struct, a slice, an array, a map, or, for the first rules, a number, never gives one. A rule that reads a value by its `String` method, such as `rule.UUID` or `rule.IP`, isn't checked, since that reads `MarshalText` too. An interface, a type parameter, a func, a channel, and a complex number silence it. The framework says that the field must be an email address, or a string, so the words are ours. K22 says which values aren't checked. A fix is named for `rule.Password` on a field that the user can change, whose type is made from `string` and has no methods, since a method such as a `String` that redacts would be lost, and for no pointer or Sometimes, and `rule.Each` when the items are what the rule reads. | Oracle | `TestARuleThatNoValuePasses` runs each case of `untext/untext.go` with a fitting value in every field, set or bound from a request: one with a want fails, and one without passes. `untext/unsure.go` is analysistest only. No Lean model: the check is one condition on one type. Controls "a text rule isn't read", "a text rule on text is reported", "a text rule that reads numbers is reported on a number", "a complex number is a value that input binds", "rule.Password on a string is reported", "rule.Password on a field isn't read", "a type with methods can be a string", "a method of a pointer is none of its type's", "a pointer to text can be a string". |
| K49 | A report of a list rule, `rule.Contains`, `rule.DoesntContain`, `rule.AllowedKeys`, `rule.RequiredKeys`, or `rule.List`, is of a rule that fails for every value of its field that the framework checks: it asks whether the value is a list or a map (`validation/rule/size.go:725`), and the field is a bool, a number, a string, a `time.Time`, a `date.Date`, a `numeric.Decimal`, or a `big.Int`. Another struct isn't reported, since a request may give its rule the map that it sent (`validation/paths.go:380`). The framework says that the field must contain a value, or be a list, so the words are ours. | Oracle | `TestARuleThatNoValuePasses` (`Collections`, `Passing`, `Inputs` of `untext/untext.go`). Controls "a collection rule isn't read", "a time.Time may hold a list", "a struct never holds a list". |
| K50 | A report of a comparison of a field with itself is of a rule that fails for every value of the field that the framework checks, or for none, but for a float that is a NaN or an infinity, which no request gives: `rule.Same` fails for a NaN, `rule.Different` passes, and `rule.GTE` and `rule.LTE` fail for both. The analyzer compares the paths of the two fields, so a pointer to a list isn't one to its items inside `rule.Each`. `rule.Different`, `rule.GT`, `rule.LT`, `rule.After`, and `rule.Before` fail. `rule.Same` never does, nor do `rule.GTE` and `rule.LTE` on a field with a size, nor `rule.AfterOrEqual`, `rule.BeforeOrEqual`, and `rule.DateEquals` on a `date.Date` or a `time.Time`. A field that may hold an upload silences `rule.Same` and `rule.Different`, and a field without a size or a date leaves the report to K35 and K40. The framework says that the fields must match, so the words are ours. | Oracle | `TestARuleThatNoValuePasses` runs each case of `selfsame/selfsame.go`: one whose want says that it fails fails, and every other passes. `TestOnlyANumberThatIsntFiniteIsAnExceptionToItself` runs those of a NaN and an infinity, and binds none from a request. `selfsame/unsure.go` is analysistest only. Controls "a comparison of a field with itself isn't read", "a comparison with another field is one with itself", "rule.Same of an upload with itself never fails", "rule.DateEquals of text with itself never fails". |
| K51 | A report of constant arguments is of a rule that no value passes: a minimum above the maximum in `rule.Between`, `rule.DigitsBetween`, and `rule.DecimalBetween`, fewer than one digit (`validation/rule/text.go:302`), fewer than zero places, a `rule.MultipleOf` of zero (`validation/rule/size.go:712`), a UUID version outside 0 to 15, and a `rule.Password` whose last `Max` is above zero and below its last `Min`, which is 8 once `Max` or the like is called without `Min` (`validation/rule/password.go:122`). Only constants are read, as Go rounds them to their type. The call is reported where it is written, but for `rule.Password`, whose chain is read where K12's rules are. The fix for a password is a longer `Max`, never a shorter `Min`, which would let weaker passwords pass. A `rule.Between` or a `rule.DecimalBetween` with a maximum of 0 or less isn't told to swap the two, since a 0 may be meant as no maximum, and the swap would then let in what the minimum keeps out. The words are ours. | Oracle | `TestARuleThatNoValuePasses` runs each case of `bounds/bounds.go`. `bounds/unsure.go` is analysistest only. Controls "the constants of a rule aren't read", "rule.Between of one number fails", "rule.Between is to swap a max of 0", "rule.Between has no max to swap", "rule.Password's limits aren't read", "the first Min of a password decides", "a password's Max is to be its own". |
| K52 | A report of a rule's method is of an `Implicit` that validation never calls, since it asserts it on the rule's dynamic value (`validation/validation.go:784`): the value lacks a method with a pointer receiver, and one with another signature doesn't match. The rule is then skipped on a blank field. Only a method without parameters that gives an error, a bool and an error, or a type made from bool is taken for a mistake in the signature, and not when the package calls it itself. One of the package that does nothing but return false changes nothing, and is silent. A `Bail` that validation doesn't find is never reported: `checkOne` never runs the check of a rule whose `Bail` gives true (`validation/validation.go:683`), so a fix would turn the rule off. A rule with a pointer receiver on both is silent for the same reason. The rules are those written in a call of `rule.Field`, `rule.Each`, `rule.When`, or `rule.Message`, by their static type, so one of an interface type or a type parameter is silent. The framework says nothing, so the words are ours. | Oracle | `TestARuleWhoseMethodIsUnseen` runs each case of `custom/custom.go`, where each rule fails when it runs: an unseen `Implicit` leaves a blank field without an error (`Unseen`), a rule whose `Bail` isn't found fails alone (`Checked`), and the same rule never fails when it is found (`Off`). `custom/unsure.go` is analysistest only, and `testdata/oddcode` holds the interface that `jobtype.Fix` panicked on. Controls "the methods of a rule aren't read", "a pointer receiver is called", "a type made from bool is a bool", "a pointer to a rule with a Bail is a fix", "an unseen Bail is reported", "a rule in an interface has its methods", "an Implicit that the package calls is a mistake", "an Implicit that returns false is missed". |
| K53 | The rules of K48 are all the functions and variables of package `rule` that reach `textOf` or `stringValue`, but for those of dates, and those of K49 are all that reach `isList` outside `everyItem` and `matchesScalar`. The `Implicit` of K52 and `Bail` are the methods that validation asserts on a rule, and its calls those of package `rule` that take rules. `PasswordRule`'s methods return a copy. | Test | `TestTextRulesAreTheFrameworks`, `TestCollectionRulesAreTheFrameworks`, `TestCustomMethodsAreTheFrameworks`, `TestCustomRulesAreTheFrameworks`, `TestCopiesAreTheFrameworks` read the framework's source. Controls "a text rule isn't known", "a collection rule isn't known", "validation asserts no Implicit", "rule.When's rules aren't its rules", "rule.Password's methods aren't copies". |

## Q. Database queries and columns

The `dbquery` analyzer reports a constant operator that the query builder refuses (Q1 to Q5), a value that it can't read as a list (Q6 to Q9), a destination that rows can't be scanned into (Q10 to Q14), a value that it can't read as an embedding (Q15 to Q17), an update or delete on a query that can't take it (Q18 to Q22), a query in the loop of a cursor that holds its transaction (Q37 to Q41), a `db.Rows` that can't be written (Q42, Q43), and a slice that raw SQL binds to `in (?)` (Q44, Q45). The `dbmigrate` analyzer reports a column's default that the framework refuses (Q23 to Q26), and the mistakes in a list of migrations (Q27 to Q30). The `dbtransaction` analyzer reports a query outside the transaction around it (Q31). The `dbmigrate` analyzer also reports the calls that a blueprint refuses on every database (Q32 to Q36), a column that `Create` gives a place, which MySQL and MariaDB refuse (Q46), an index built online in a transaction, which PostgreSQL refuses (Q47), and a seeder that never runs (Q48). `go.laravel.com/db`'s builder keeps the first error of its chain (`db/query.go:217-224`), and each method that compiles the query returns it (`db/read.go:33`, `db/write.go:515`). `model.Builder` passes its operators, lists, and embeddings to a `db.Query`. Fixture paths are under `testdata/database/`. There is no Lean model: one check is a lookup in a list of nine strings, which Q3 holds to the source, three read one type, which Q9, Q14, and Q17 hold to it, the check of updates and deletes keeps six flags along a chain, from a table that Q22 holds to it, that of defaults reads the types of a value and its arguments, which Q26 holds to it, that of migrations walks a list once with the names before each entry, as the loop that Q30 holds it to does, that of a blueprint's calls counts the arguments of a call and looks for one method in a chain, which Q36 holds to it, those of a place, of an index built online, and of a seeder's name look for one method or one name, and Q2 uses the readers of families A and B.

| id | statement | status | evidence |
| --- | --- | --- | --- |
| Q1 | A report on an operator is the error that the call gives its query, `"db: %q isn't an operator: use one of %s"` without its prefix, for every value of the call's other arguments. The builder compares the operator without its case and the spaces around it. A method of `db.Query` checks its operator before anything else, so a column that isn't a constant doesn't silence it. As I2 says, a report assumes that the run reaches the call. | Oracle | `operator/operator.go` (`Queries`, `Builders`: each method with a refused operator, and with `=`). The oracle asks each query for its SQL, which needs no server. `TestTheOperatorComesFirst` reads the order from the source. Controls "an operator in capitals is refused", "an operator with spaces around it is refused", "not like isn't an operator", "an operator is reported at its call", "an operator's want isn't what the framework says". |
| Q2 | A method of `model.Builder` checks its names first, and panics on a wrong one. So a call of it is reported only when each name is a constant that passes: T's schema reads, a relationship path ends at a model whose schema reads, and the column is one that the framework finds or another table's. A column that names an embedded struct doesn't pass, since the framework compares it with `=` only, in other words (E14). So no call gets a report of `modelcolumn` or `modelrelation` and one of `dbquery`. In a method that takes a relationship, a mistake in the relationship's own tag or model, such as a morph that the model doesn't implement, can panic before the operator is read, as an earlier call can (Q5). `Having`, `OrHaving`, and `WhereSub` check no name, so they are reported for any T. | Oracle | `operator/operator.go` (`Builders`, and `Panics`, on which the framework panics in the model's words), `operator/unsure.go` (analysistest only). `TestNoCallGetsTwoReports` runs the three analyzers over these and the model area's fixtures. Controls "an operator is reported past a wrong column", "a method that checks no column waits for one", "a model that can't be read passes", "a column in a variable passes", "a relationship that isn't there passes", "a related model's column is looked up in the first model", "a column that names an embedded struct passes", "a column the model lacks passes", "another table's column doesn't pass", "a column of a table that isn't known passes". |
| Q3 | The operators, how one is compared with them, the words, and the places of the operators among the arguments are the framework's. Each exported method of `db` and `model` that hands a parameter to `checkOperator`, directly or through other functions, has a place, and no other does. `HasCount` and `HasCountWhere` give theirs to `checkCount`, which `modelrelation` mirrors. | Test | `TestCheckIsTheFrameworks`, `TestPlacesAreTheFrameworks` follow the parameter through the framework's source, so a method that an upgrade adds fails the test. Controls "a method that takes an operator has no place", "a relationship's operator is its column", "the analyzer's words of an operator differ from the framework's". |
| Q4 | The analyzer reads a call that names the method: on a builder, on a type that embeds one, in parentheses, or as a method expression. It leaves out a method of the same name on another type, a call through a variable or an interface, an operator that isn't a constant, and a call whose arguments are one call of several results. | Oracle | `operator/operator.go`, `operator/unsure.go` (analysistest only: the framework refuses the operator). Controls "an operator in a variable is read as empty", "a call of several results has an operator", "a query method through a variable has a callee", "a method of any type with the builder's names is read", "the receiver of a method expression is its first argument", "an embedded builder has no model". |
| Q5 | Each call of a chain is reported on its own, as S0 says of a call's mistakes. A query returns its first error, and a chain of a `model.Builder` panics at the first wrong name, so a mistake in an earlier call comes first, and the report is what the framework says once that one is fixed. | Test | `operator/operator.go` (the chain with two refused operators, which the oracle runs, and which returns the first). `operator/unsure.go` (`later`, analysistest only: a `WhereIn` of a number and a wrong column before the operator). |
| Q6 | A report on the value of `WhereIn`, `WhereNotIn`, or `FindMany` is the error that the call gives its query, `"db: WhereIn needs a slice or a subquery, but it was given %T"` without its prefix, whatever the value is at run time. `whereIn` takes a `*db.Query` before anything else, then a value whose kind is slice or array, and checks the column later (`db/query.go:668-685`, `db/expand.go:32`). `Builder.FindMany` gives its keys to `WhereIn` with the model's key, which is one of its columns (`model/query.go:646`). In a method of `model.Builder`, the column comes first, as Q2 says. `model.FindMany` starts with `model.Query[T]`, so it is reported only when T's schema reads and T holds no join row. The calls are read as Q4 says. | Oracle | `list/list.go` (`Queries`, `Builders`, and `Panics`, on which the framework panics in the model's words). `TestNoCallGetsTwoReports`. Controls "a slice isn't a list", "an array isn't a list", "WhereIn refuses a subquery", "a type defined as a *db.Query is a subquery", "a pointer to any type named Query is a subquery", "a pointer to any type of db is a subquery", "a call of several results has a list", "a list is reported at its call", "a list is reported past a wrong column", "FindMany reads any model", "FindMany reads a model without an ID", "FindMany reads a model with its join row", "a list's want isn't what the framework says". |
| Q7 | The type in a report is the one that `%T` prints: the value's static type, which is the dynamic one since it isn't an interface, and `<nil>` for nil. The analyzer is silent on a value whose type is an interface or a type parameter, and on a type that `schema.TypeSpellable` doesn't know (family G), such as one declared in a generic function (G4). | Oracle | `list/list.go` (`Queries`), `list/unsure.go` (`Unsure`, `generic`, analysistest only: the framework refuses the values). Controls "a value of an interface type is refused as a list", "a type that %T prints in a way of its own is named". |
| Q8 | A report on `db.In` is the error that the `db.Expr` it returns holds, `"db: In needs a slice, but it was given %T"` without its prefix, on every run of the call. A query that binds the value to a `?`, or compares with it, returns the error (`db/expand.go:187`, `db/query.go:526`). A report assumes that one does, as I2 says of the call itself: when nothing uses the value, or it has no `?`, nothing returns the error. `db.In` takes no subquery. A call of it that is itself the value of `WhereIn`, `FindMany`, or `db.In` isn't reported, since each refuses a `db.Expr` and drops its error. A subquery that `WhereIn` takes keeps its error, so a list in it is reported. | Oracle | `list/list.go` (`Ins`, and the calls of `db.In` in `Queries`), `list/unsure.go` (`unbound`, analysistest only). Controls "db.In takes a subquery", "db.In gives WhereIn's words", "the error of a db.In that WhereIn refuses is reported", "a subquery that WhereIn takes hides its own list". |
| Q9 | What counts as a list, the words, and the places of the lists among the arguments are the framework's. Each exported function and method of `db` and `model` that hands a parameter of an interface type to `elements`, directly or through others, has a place, and no other does. `go.laravel.com/search`'s `WhereIn` has a check and words of its own (`search/filter.go:51`), which #2 plans. | Test | `TestPlacesAreTheFrameworks`, `TestCheckIsTheFrameworks` (`internal/database/list`). Controls "a function that takes a list has no place", "a method that takes a list has no place", "the analyzer's words of a list differ from the framework's", "the analyzer's words of db.In differ from the framework's". |
| Q10 | A report on the destination of `GetInto`, `SelectInto`, or an element of `SelectSets` is the panic of `scanSet`, `"db: scanning rows needs a pointer to a slice, but it was given %T"` without its prefix (`db/scan.go:616`). It gets rows, so the panic comes when the query has succeeded, and before it reads one, so a query that finds no row panics too. When the query fails, the method returns the query's error, and the report is what the framework does once the query succeeds. A pointer to anything but a slice is refused, such as one to an array, to an interface, or to a pointer. A defined pointer type is a pointer, and a defined slice type a slice. | Oracle | `destination/destination.go` (`Queries`, `Conns`, `Sets`), whose cases run their query on a table of the fixture's own. `destination/unsure.go` (`failing`, analysistest only: a query of a missing table). Controls "a pointer to a slice is refused", "a pointer to anything is a slice", "a destination is reported at its call", "a destination's want isn't what the framework says". |
| Q11 | A report on the destination of `FirstInto`, `FindInto`, `SelectOneInto`, or a write's `InsertReturningInto`, `UpdateReturningInto`, or `DeleteReturningInto` is `reflect`'s panic, `"reflect: call of reflect.Value.Elem on %s Value"` with the value's kind, or `zero` for nil. `scanOne` calls `Elem` without a check, after the query has succeeded and before it looks for a row (`db/scan.go:672`). Any pointer passes, and a pointer to a slice given to `FirstInto` is at worst an error of `database/sql`. A write gives a pointer to a slice to `scanSet`, and anything else to `scanOne` (`db/write.go:756-760`). On a nil it dereferences a nil `reflect.Type`, a crash with no words of the mistake, so the analyzer is silent. A write that fails first, such as an insert of no rows, returns its error, as in Q10. | Oracle | `destination/destination.go` (`Queries`, `Conns`), `destination/unsure.go` (`failing`, and a nil given to `DeleteReturningInto`, analysistest only). Controls "a nil given to a write has reflect's words", "a nil's kind isn't zero". |
| Q12 | A report on the destination of `SoleInto` is the panic `"db: Sole needs a pointer, but it was given %T"` without its prefix (`db/read.go:688`). It comes before the query runs, so on every run that reaches the call. Any pointer passes. | Oracle | `destination/destination.go` (`Queries`, with a query of a missing table). Control "SoleInto gives scanSet's words". |
| Q13 | The type and the kind in a report are the value's static ones, which are the dynamic ones since it isn't an interface, and the type is told as Q7 says. The analyzer is silent on a value whose type is an interface or a type parameter, and, where the words name the type, on one that Q7 leaves out. `reflect`'s words name only the kind, so a type declared in a generic function and `[]T` are reported there. The calls are read as Q4 says, and of `SelectSets` only the elements of a slice literal written in the call, each on its own. The framework panics on the first that it refuses, and reaches a later one when the query gives that many result sets. | Oracle | `destination/destination.go` (`Queries`, `Sets`), `destination/unsure.go` (`Unsure`, `generic`, and a second result set, which SQLite doesn't give, analysistest only). Controls "a destination of an interface type is refused", "a nil destination is given by its type", "a destination that %T prints in a way of its own is named", "a call of several results has a destination", "a slice of destinations in a variable is read", "a destination with an index isn't read". |
| Q14 | What each scan refuses, what it does before it panics, the words, and the functions that take a destination are the framework's. Each exported function and method of `db` and `model` that hands a parameter to `scanSet` or `scanOne`, directly or through others, has a need, and no other does but `SoleInto` and `SelectSets`, whose bodies the test reads. None is `model`'s. | Test | `TestNeedsAreTheFrameworks`, `TestCheckIsTheFrameworks` (`internal/database/destination`). Controls "a method of db.DB that scans has no need", "a method that finds a row by its id has no need", "a write's destination is a row's", "the analyzer's words of a destination differ from the framework's", "the analyzer's words of SoleInto differ from the framework's". |
| Q15 | A report on the embedding of `WhereVectorSimilarTo` or `OrderByVectorDistance` is the error that the call gives its query, `"db: %s expects a string, db.Vector, or []float32, got %T"` without its prefix, whatever the value is at run time. A type switch takes `db.Vector`, `*db.Vector`, `[]float32`, `string`, and the type that `db.Embed` returns, each itself and not a type defined as it (`db/vector.go:144`), before the column is checked. In a method of `model.Builder`, the column comes first, as Q2 says. The calls are read as Q4 says. | Oracle | `embedding/embedding.go` (`Queries`, `Builders`, and `Panics`, on which the framework panics in the model's words). `TestNoCallGetsTwoReports`. Controls "a text isn't an embedding", "a slice of float32 isn't an embedding", "a type defined as a text is an embedding", "a type defined as a slice of float32 is an embedding", "a pointer to a db.Vector isn't an embedding", "a type defined as a *db.Vector is an embedding", "any type named Vector is an embedding", "any type of db is an embedding", "a call of several results has an embedding", "an embedding is reported at its call", "an embedding is reported past a wrong column", "an embedding's want isn't what the framework says". |
| Q16 | The type in a report on an embedding is the one that `%T` prints, as Q7 says of a list. The analyzer is silent on a value whose type is an interface, as that of `db.Embed`'s result is, or a type parameter, and on a type that `schema.TypeSpellable` doesn't know. | Oracle | `embedding/embedding.go` (`Queries`), `embedding/unsure.go` (`Unsure`, `generic`, analysistest only: the framework refuses the values). Controls "a value of an interface type is refused as an embedding", "an embedding that %T prints in a way of its own is named". |
| Q17 | The types of an embedding, the words, and the places of the embeddings among the arguments are the framework's. Each exported method of `db.Query` and `model.Builder` that hands a parameter to `coerceVectorInput`, directly or through others, has a place, and no other does. | Test | `TestPlacesAreTheFrameworks` and `TestCheckIsTheFrameworks` in `internal/database/embedding` read them from the framework's source. Controls "a method that takes an embedding has no place", "the analyzer's words of an embedding differ from the framework's". |
| Q18 | A report on an update or delete is the error that `writeSQL` returns before any statement runs, `"db: an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn(\"id\", subquery)"` without its prefix (`db/write.go:487`). The query then has a join, a group, a condition of `Having`, an order, a limit, or a positive offset on every run: a call adds it whatever its other arguments are, and no later call clears it. `Limit` counts for any number, `Offset` for a positive constant, and `GroupBy` and `InOrderOf` for a value written in the call. `Reorder` clears the orders, `WithoutLimit` the limit, and `Offset` and `ForPage` replace the offset. A mistake in an earlier call or in a value of the update comes first, as Q5 says of a chain. | Oracle | `write/write.go` (`Clauses`: each method that adds a clause; `Kept`: queries that the framework writes with; `Calls`: a chain that fails first). The oracle runs each write on a table of the fixture's own. Controls "a clause stays when a later call clears it", "a clause goes when a later call adds nothing", "an offset in a variable is a clause", "an offset of 0 is a clause", "a positive offset isn't a clause", "an order of no values is a clause", "a slice that may be empty adds a clause", "a method that needs no value reads a slice as empty", "an order's column is one of its values", "a refused write is reported at its query", "a refused write's want isn't what the framework says". |
| Q19 | A report on a write to a query that `db.TableSub` started is the error `"db: the query reads the subquery %s, so it can't insert, update, or delete rows"` without its prefix, with the alias (`db/write.go:519`). `writable` returns it before `writeSQL` reads the clauses, so such a query gets no report of Q18. The analyzer is silent when the alias isn't a constant. | Oracle | `write/write.go` (`Subqueries`), `write/unsure.go` (analysistest only: the framework refuses the writes). Controls "db.TableSub starts no query", "the clauses of a subquery's query come first", "an alias in a variable is given", "a call of several results has an alias". |
| Q20 | An `Update` without values returns no error, and an `UpdateReturning` or `UpdateReturningInto` returns one of its own, before either reads the query (`db/write.go:328`, `:615`). A value with an `OptionalValue() (any, bool)` method, such as a `validation.Sometimes`, is left out when it is absent (`db/write.go:646`). So one of the three is reported only when its values are a literal in the call with a value whose type isn't an interface or a type parameter, and has no such method. `Increment` and `Decrement` always write one value, and a delete takes none. | Oracle | `write/write.go` (`Values`), `write/unsure.go` (analysistest only). Controls "a call of several results has values", "an update without values is refused", "values in a variable are taken for some", "a value of an interface type is taken for kept", "an absent value is taken for kept", "values in parentheses aren't read". |
| Q21 | The query's calls are all in one expression, from `db.Table` or `db.TableSub` to the write, and each is one that Q4 reads. A builder doesn't change its receiver, so nothing else changes the query. The analyzer is silent when the query comes from a variable or another function, and when `When` or `Scope` is in the chain, since a function of the caller's makes the query that they return. The functions given to `WhereGroup`, `JoinOn`, and the like get a query of their own, whose conditions alone are read. | Oracle | `write/write.go` (`Kept`, `Calls`), `write/unsure.go` (analysistest only). Controls "a query that a function of the caller's makes is known", "a query in a variable is read as empty", "db.Table starts no query", "a query in parentheses isn't read", "a method with a type argument has no receiver", "the receiver of a method expression is its type". |
| Q22 | What each method does to the clauses, the methods that write, what an update does without values, and the words are the framework's. Each exported method of `db.Query` that returns a query has an effect, read from the fields that it sets, and no other does but `When` and `Scope`. Each exported one that calls `writeSQL`, directly or through others, is a write, but for `UpdateOrInsert`, which gets there only when it finds a row. | Test | `TestEffectsAreTheFrameworks`, `TestWritesAreTheFrameworks`, `TestCheckIsTheFrameworks` (`internal/database/write`). Controls "a method that joins adds no clause", "a page keeps the offset before it", "a method that may add no clause always does", "a method that keeps the query has no effect listed", "a method that hands its query to a function is listed", "a method that deletes isn't a write", "an update's destination is its values", "the analyzer's words of a refused write differ from the framework's", "the analyzer's words of a write to a subquery differ from the framework's", "an optional value doesn't say whether it is present". |
| Q23 | A report on the type of a column's default is the error that `Default` gives its blueprint, ``"db: the default of `%s` is a %T: use a string, a number, a bool, or db.Raw"`` without its prefix, with the column's name (`db/schema_blueprint.go:785`). A type switch takes nil, `string`, `bool`, the integers but `uintptr`, and the floats, each itself and not a type defined as it, and `db.Expr`. It reads no dialect, and no method of the blueprint or the column takes the error back, so `Create` or `Alter` returns it before any SQL runs, whatever the database is (`db/schema.go:92-101`). The blueprint keeps its first error, so another mistake in an earlier call comes first. The type is the one that `%T` prints, as Q7 says of a list. The analyzer is silent on a value whose type is an interface or a type parameter, and on a type that `schema.TypeSpellable` doesn't know. | Oracle | `defaults/defaults.go` (`Columns`: the oracle creates a table with each column), `defaults/unsure.go` (`Unsure`, `Later`, `generic`, analysistest only: the framework refuses the defaults, or fails first). Controls "any method of a column is given a default", "a default of an interface type is refused", "a default that %T prints in a way of its own is named", "a nil default is refused", "a type defined as a string is a default", "a db.Expr is refused as a default", "any type of db is a db.Expr", "any type named Expr is a db.Expr", "a refused default is reported at its column", "a default's want isn't what the framework says". |
| Q24 | A report on a `db.Raw` given as a default is the error ``"db: the default of `%s` can't have ? placeholders: write its values into the SQL"`` without its prefix (`db/schema_blueprint.go:781`). `Default` returns it for a `db.Expr` with arguments, whether or not a placeholder takes them. `Raw` keeps its arguments unless one is a `db.Expr`. It writes that one into the SQL, and gives no arguments at all when that one holds an error, which `Default` doesn't read. So the call is reported only when it writes an argument, and the type of none is `db.Expr`, an interface, or a type parameter. | Oracle | `defaults/defaults.go` (`Raws`), `defaults/unsure.go` (`Unsure`, `generic`, analysistest only). Controls "a db.Raw without arguments has some", "a slice of arguments that may be empty has some", "an argument of an interface type is kept", "a db.Expr among the arguments is kept", "any function of db keeps its arguments", "any function named Raw is db.Raw", "a db.Raw in parentheses isn't read", "a default with arguments is reported at its column". |
| Q25 | The name in a report is the column's. It is the constant given to the method of `db.Blueprint` that adds the column, in the same expression as `Default`, and each modifier between them returns its own column. The calls are read as Q4 says. The analyzer is silent when the column comes from a variable or another function, when its name isn't a constant, for `ID`, which takes no name, and for `Set` and `Vector`, which fail first on the databases that have no such column. | Oracle | `defaults/defaults.go` (`Columns`), `defaults/unsure.go` (`Unsure`, analysistest only). Controls "a column in parentheses isn't read", "a modifier hides the column before it", "a function of the caller's adds the column it is given", "a column that some databases refuse is checked", "a column without a name is read", "a column's name in a variable is given". |
| Q26 | The types that `Default` takes, the words, what `Raw` keeps, and how a name is read are the framework's. The body of `Default` is the one that Q23 and Q24 describe. Each exported method of `db.Blueprint` that returns a column, but `ID`, takes its name first, and `Set` and `Vector` are those that read the dialect. Each exported method of `db.Column` that returns a column returns its own. | Test | `TestCheckIsTheFrameworks`, `TestRawKeepsItsArguments` (`internal/database/defaults`), `TestColumnsAreTheFrameworks` (`internal/database/call`). Controls "a method that reads the dialect isn't known", "a type that Default writes isn't known", "the analyzer's words of a refused default differ from the framework's", "the analyzer's words of a default with arguments differ from the framework's". |
| Q27 | A report on an entry of a migration list is the error that `Migrator.check` returns for it, `"db: a migration has no name"`, ``"db: the migration `%s` has no Run function"``, or ``"db: two migrations are named `%s`"`` without its prefix (`db/migrate.go:262-276`). `migrate`, `migrate:fresh`, and `migrate:status` return it before they read the database, so no migration of the list runs. An entry gets the first of the three that holds, in that order. The framework stops at the first wrong entry of the list, and the analyzer reports each one that is wrong once the wrong ones before it are gone, so an entry that is refused doesn't take its name. | Oracle | `migration/refused` (the oracle adds the entries one by one, and leaves out the refused ones). Controls "an entry that leaves Name out has an unknown name", "an entry that leaves Run out has a function", "a nil Run is a function", "an entry without a name or a function has no function first", "a refused entry takes its name", "a refused entry frees its name", "Run is the first field of an entry without keys", "the first field of an entry is any field", "an entry without a name is reported at its list", "an entry without a function is reported at its list", "an entry with a taken name is reported at its list", "a refused migration's want isn't what the framework says". |
| Q28 | A list is the package's variable `All`, of type `[]db.Migration`, set to one literal in any of its files, whatever its directory is, since a Laravel package has such a list too. The framework's own commands find the list in the source by the same name (`laravel/migrate.go:605`). The analyzer is silent on a list that has an index, on one that the rest of the package mentions, since an `init` may complete it, and on one in a test. It skips an entry that isn't a literal and one whose name isn't a constant, and leaves a `Run` that isn't written as `nil` alone. It assumes that no other package changes the list. | Oracle | `migration/refused` (`Drafts`, and the entries whose names the analyzer can't read), `migration/completed` (the framework takes the list), `migration/unknown`, `migration/indexed`, `migration/appended`, `migration/pointers`, `migration/tests` (analysistest only: the framework refuses the entries, or never gets the list). Controls "a list of any name is the application's", "an All of any type is a list of migrations", "a list of the package's tests is the application's", "a list with an index is read", "a list that init completes is read as it is written". |
| Q29 | A report on a file is the warning that `migrate:status` prints of it, word for word (`laravel/migrate.go:477`), and the migration in it never runs. The framework warns of each file of `database/migrations` with a migration's name that isn't the `Name` of an entry, whatever it holds. That is no mistake when the file holds a helper, or when its migration runs under another name. So the analyzer reports a file only when it declares a function of `Run`'s type, and nothing of the file is used: it declares no exported name or method, no other file but a test uses anything in it, and neither its `init` nor the value of a variable uses a function of it. It is silent on every file when it can't read each name in the list, and when a build constraint leaves a file out of the package, but for a test, since that file may use the function. The report is at the file's package clause, so it is the same with and without the package's tests. | Oracle | `migration/app` (the oracle runs `migrate:status`, and `unwarned` in `testdata/oracle/migration_test.go` names each file that it warns of and the analyzer doesn't, with the reason), `migration/shared`, `migration/unknown`, `migration/completed` (the framework gives no warning), `migration/tagged`, `migration/elsewhere`, `migration/appended` (analysistest only). Controls "a list with an unknown name leaves files out", "an entry in a variable has a known name", "a name in a variable is known", "a file that another build uses is left out", "a test that another build holds may run a migration", "any function of a file is a migration", "a file of helpers holds a migration", "no other package uses an exported migration", "no other package calls an exported method", "a file whose name is in the list is left out of it", "a migration that runs under another name is left out", "a test file is a migration", "a file of any directory is a migration", "a file of any name is a migration", "a file that isn't in the list is reported at its imports", "a test that calls a migration runs it", "a file that uses itself is used", "a function that init uses is unused", "a method named init runs at the start", "a function that a variable's value calls is unused", "a function that another file uses is unused", "a file of migrations has a want and the framework says nothing", "a file that the framework warns of has no want", "the words of migrate:status need a row in SITES.md". |
| Q30 | What `check` refuses, in which order and in what words, that `Status` and `lock` call it first, the fields that an entry without keys gives, the directory, the names of migration files, which files the framework warns of, and the words of the warning are the framework's. | Test | `TestEntriesAreTheFrameworks`, `TestFilesAreTheFrameworks` (`internal/database/migrations`). Controls "the analyzer's words of an entry without a name differ from the framework's", "the analyzer's words of an entry without a function differ from the framework's", "the analyzer's words of a taken name differ from the framework's", "the places of Name and Run aren't the framework's", "the analyzer's words of a file that isn't in the list differ from the framework's", "the names of migration files aren't the framework's", "the directory of migrations isn't the framework's". |
| Q31 | A query that `dbtransaction` reports runs outside the transaction that is open around it, or the framework refuses it with `db.ErrSavepointOpen` (`db/serial.go:79`), since a nested transaction holds the connection. A query in a function that runs after the transaction, such as one given to `db.AfterCommit`, `laravel.OnFinish`, or `AfterResponse`, or with the context of `db.Outside`, is outside on purpose, and has no report. Nor has one with a request made with the transaction's context, as in `r.WithContext(ctx)`, which is inside. MR278 is a query outside that isn't reported. One report is wrong: `conn.Within(ctx)` with the transaction's context gives the transaction, and is reported after `conn.Begin`. The analyzer is txbypass, whose rules and proofs are in its own repository. | Oracle | `transaction` (`TestAQueryWithAnOuterContextRunsOutside` runs each case, and asks the framework where its query ran). Controls "the analyzer of transactions reports nothing", "a query outside its transaction has no want", "a query inside its transaction has a want", "a request with the outer context has no want", "a missed query runs inside its transaction", "the words of txbypass need a row in SITES.md". No control changes txbypass itself: `go.mod` holds its version, and `TestAnalyzer` fails when a new version reports a case without a want, or no longer reports one with a want. |
| Q32 | A report on an `Enum` without values, or on a `Fixed` of a column that isn't a `Binary` one, is the error that the call gives its blueprint, ``"db: the enum column `%s` needs at least one value"`` or ``"db: Fixed is for Binary columns, but `%s` isn't one"`` without its prefix, with the column's name (`db/schema_blueprint.go:238`, `:951`). Neither reads the dialect or the table, so they are read wherever the blueprint comes from, and `Create` or `Alter` returns the error before any SQL runs, whatever the database is (`db/schema.go:88-97`). The blueprint keeps its first error (`db/schema_blueprint.go:82-86`), so another mistake in an earlier call comes first, here and in Q34 and Q35. An `Enum` is reported only when the call gives nothing but a name, since a slice may hold values. The column of a `Fixed` is read as Q25 says, so one of `Set` or `Vector` is left alone. | Oracle | `blueprint/blueprint.go` (`Columns`, `Helpers`: the oracle creates or alters a table with each), `blueprint/unsure.go` (analysistest only: the framework refuses each call). Controls "an Enum with values has none", "any method named Enum is the blueprint's", "any method of a blueprint with one argument is Enum", "an Enum's name in a variable is given", "a Binary column can't be Fixed", "any method of a column is Fixed", "a Fixed is reported at its column", "a blueprint's want isn't what the framework says". |
| Q33 | What an index, a foreign key, and a `Change` need to know of their blueprint is read from the call of `Create` or `Alter`, in package `schema` or of `db.SchemaBuilder`, that is given the function around them, written in the call. It names the table, and says whether it is new. The function's parameter is the blueprint, and the call must be on it by its name. The analyzer is silent when the function is given by name, since `Alter` may get it too, when it assigns the parameter or takes its address, and in a closure, which may run at another time or never. The function given to `After` is no such closure: `After` calls it once with its own blueprint (`db/schema_blueprint.go:295`). | Oracle | `blueprint/blueprint.go` (`Tables`, `Changes`: a column of an outer `Alter`'s blueprint changes inside a `Create`), `blueprint/unsure.go` (analysistest only). Controls "any function named Create defines a table", "db's schema builder defines no table", "package schema defines no table", "every function of the schema takes a function", "a function in parentheses defines no table", "a blueprint that the function replaces is its own", "a closure in a definition runs once", "the function of After is a closure like others", "one call gives After two arguments", "any blueprint is the function's own", "a blueprint in parentheses isn't read". |
| Q34 | A report on an `Index`, `Unique`, or `Primary` without columns is the error ``"db: an index on `%s` needs at least one column"``, with the table's name, and one on a `Change` in `Create` is ``"db: the column `%s` can't change in Create, which makes a new table: use Alter"``, each without its prefix (`db/schema_blueprint.go:510`, `:1018`). `FullText` and `SpatialIndex` without columns are left alone, since on SQLite they fail in other words first (`db/schema_blueprint.go:467`, `:479`). | Oracle | `blueprint/blueprint.go` (`Tables`, `Changes`), `blueprint/unsure.go` (analysistest only). Controls "a column can't change in Alter", "any method of a new table's column changes it", "a column of another blueprint changes in Create", "an index with columns has none", "any method without arguments adds an index", "the name of an index's table is given from a variable". |
| Q35 | A report on a `Foreign` is the error ``"db: the foreign key `%s` references no table: call References or Constrained"`` without its prefix, which the blueprint gives itself once the function has returned (`db/schema_blueprint.go:685-689`). Only `References` sets a key's table, and only the value that `Foreign` returns leads to the key. So the call is reported when its chain is a statement of its own, which drops that value, and has no `References`. The name is the last constant that `Name` gives in the chain, or the table, the columns, and `foreign`, in lower case, with an underscore for each `-` and `.`, as `indexName` writes it (`db/schema_blueprint.go:520`). | Oracle | `blueprint/blueprint.go` (`Keys`), `blueprint/unsure.go` (analysistest only). Controls "a foreign key that is kept is dropped", "a foreign key in parentheses isn't read", "a foreign key that references a table has none", "a foreign key keeps its conventional name", "any method of a foreign key names it", "a foreign key that isn't read takes a name", "a foreign key's table has a name in a variable", "a foreign key's column has a name in a variable", "a foreign key's name keeps its capitals", "a foreign key's name keeps its dots", "a foreign key's name keeps its hyphens". |
| Q36 | What Q32 to Q35 say of the framework's calls, and the words, are the framework's. The bodies of `Enum`, `Fixed`, `Change`, `index`, `Foreign`, and `indexName` are those that they describe, only `Binary` adds a column that `Fixed` takes, and `Primary`, `Unique`, and `Index` are the methods that do nothing but hand their columns to `index`. The functions that make a blueprint fail are those of Q23, Q24, and Q32 to Q35, and those that MR28 and MR238 leave out. Each exported method of `db.ForeignKey` returns its own key. | Test | `TestCallsAreTheFrameworks`, `TestFailuresAreKnown`, `TestIndexesAreTheFrameworks`, `TestBinaryIsTheFrameworks`, `TestForeignKeysAreTheFrameworks` (`internal/database/blueprint`). Controls "the analyzer's words of an Enum without values differ from the framework's", "the analyzer's words of a Fixed column differ from the framework's", "the analyzer's words of a Change in Create differ from the framework's", "the analyzer's words of an index without columns differ from the framework's", "the analyzer's words of a foreign key without a table differ from the framework's", "a full-text index fails in one way on every database". |
| Q37 | A report on a query in the loop of a cursor is the error `db.ErrCursorOpen`, `"db: a cursor holds the transaction's connection until its loop ends: …"` without its prefix (`db/serial.go:84`). A transaction runs one statement at a time, and a cursor holds it until its loop ends. `level.take` refuses other work of the same context before a driver sees it (`db/serial.go:53`), so the error is that of every database. The cursor holds the transaction only when its query has succeeded, and the loop runs its body for a row only then, so a report says what the query does once the cursor finds a row. A query of the body is one that `ended` (O3, O7) knows to run on the connection of its context, also in a function of the application, which may run it on some paths only. `model.Update` runs none when no value changes (`model/write.go:326`), and is taken to change one. | Oracle | `TestAQueryInTheLoopOfACursorIsRefused` runs each case of `cursor/cursor.go` on a table with two rows. Controls "a nested cursor isn't refused", "the loop of a refused cursor is read", "a query on another connection is refused", "a query with any context is refused", "a query that the cursor refuses has no want", "a query that the cursor lets pass has a want", "a cursor's want isn't what the framework says". |
| Q38 | The context of a report is that of a transaction on every run: the parameter of the function that is given to `db.Transaction` or one of the three like it, of the `Run` of a `laravel.Seeder`, since `db:seed` runs the seeders in one transaction (`laravel/seed.go:168`), or of the `Run` of a `db.Migration` without `NoTransaction` (`db/migrate.go:193`). The function is a literal, or one of the package given by its name, which is read once. `App.Seed` runs a seeder with the context that it is given (`laravel/seed.go:97`), so there it may have no transaction, and pass. A function that only calls such a loop has no report, and neither has a loop outside a transaction, where each query has a connection of its own. | Oracle | The same test, which runs `Seeders` with `db:seed` and `Migrations` with a `db.Migrator`. `cursor/unsure.go` (analysistest only: the framework refuses most of its queries). Controls "db.Transaction runs nothing in a transaction", "any package's Transaction is db's", "a seeder runs outside a transaction", "a migration runs outside a transaction", "a migration with NoTransaction runs in one", "NoTransaction: false takes the transaction away", "a NoTransaction that isn't a constant is false", "a function given by its name isn't read", "a function that two seeders share is read twice", "a context without a name has one to a cursor", "a function literal in a transaction is read as its own". |
| Q39 | The loop is a `for` over `db.Cursor`, or over the `Cursor` of a `db.Query` or a `model.Builder` that starts in the same expression without `On`, given the parameter of Q38 or a variable of it. Another iterator holds nothing: `Chunk`, `ChunkByID`, `LazyByID`, and their like read a page before they give it. A `Cursor` of a type that holds a join row runs no query (`model/clauses.go:225`), and one of a type that is no model panics, so both are left alone. | Oracle | `cursor/cursor.go` (`Transactions`), `cursor/unsure.go`. Controls "the loop of any cursor holds the transaction", "a loop over any iterator holds the transaction", "db.Cursor holds no transaction", "a query's Cursor holds no transaction", "a cursor of another connection holds the transaction", "a model's cursor of another connection holds the transaction", "a model's Cursor holds no transaction", "a cursor of a model that the framework panics on holds the transaction", "a cursor of a join row holds the transaction". |
| Q40 | A cursor whose query fails gives its error to the loop once, and holds nothing (`yieldRows`, `db/read.go:1186`). A query for that case passes, so one in the body of `if err != nil` has no report, where `err` is the loop's. When the loop uses its error in any other way, such as `if err == nil { continue }`, it has none at all, since what comes after may run for an error only. A use in a function literal or a goroutine counts too. One in a `defer` doesn't, since it runs after the loop. A query in a function literal, a goroutine, or a `defer` may run once the loop has ended, and has none. | Oracle | `cursor/cursor.go` (`Transactions`: a cursor that fails, and queries put off), `cursor/unsure.go`. Controls "a loop that assigns its error is read", "a query that runs after the loop is refused", "a query in a goroutine is refused", "a query that a defer puts off is refused", "a loop that uses its error in any way is read", "an assignment to the loop's error is a use of it", "an if of the loop's error hides its start", "an if of the loop's error hides its else", "a query for the error of the cursor is refused", "any comparison of the loop's error is with nil", "err == nil is a failure", "any value that isn't nil is a failure", "a loop without an error uses it", "a use of the loop's error in a function literal isn't seen", "a use of the loop's error in a defer hides a query". |
| Q41 | What Q37 to Q40 say of the framework, and the words, are the framework's: what `take` refuses, that `db.Cursor` and `Query.Cursor` alone hold a level as a cursor, that `Builder.Cursor` hands on to the latter, what `yieldRows` does with an error, the functions called `Transaction…`, and that they, a migration, and `db:seed` give their function the context of a transaction. | Test | `TestTheLoopIsTheFrameworks`, `TestWordsAreTheFrameworks` (`internal/database/cursor`). Controls "the analyzer's words of a cursor differ from the framework's". |
| Q42 | A report on `db.Rows` is the error that the `db.Expr` it returns holds, without its prefix `db: `: `"Rows needs a slice, but it was given %T"`, `"Rows needs at least one row and one column"`, `"Rows was given %s, which has no field for the column %s"`, or `"Rows needs rows that are structs or db.Values, but it was given %s"` (`db/expand.go:81`, `:84`, `:137`, `:146`). As Q8 says of `db.In`, the query that binds the value returns it. The two about a row are the framework's once there is one: a slice without rows and a nil row fail in other words, so each reported call fails on every run. A column is reported when it is the first that the struct has no field for, and each before it is a constant. The columns are those of family A, and the types are told as Q7 says. The analyzer is silent on rows of an interface type or in an array, on maps, and on a struct that `db.Fields` panics on. The near name is the analyzer's own (family F). | Oracle | `rows/rows.go` (`Inserts`), `rows/unsure.go` (analysistest only: the framework refuses the calls). Controls "rows of an interface type are refused", "an array of rows is refused", "db.Rows without a column is right", "a pointer to a struct is no row", "rows that are maps are refused", "rows of an interface type in a slice are refused", "a pointer to a pointer to a row is refused", "a struct whose columns the framework can't read is a row", "a column that isn't a constant is skipped", "each column of db.Rows is missing", "a missing column has no near name", "a near name is given without the words", "a missing column is reported at the rows", "any function named Rows is db's", "a want of db.Rows isn't what the framework says". |
| Q43 | The order in which `db.Rows` checks its rows and columns, where it reads the columns of a struct, and the words are the framework's. | Test | `TestWordsAreTheFrameworks` (`internal/database/rows`). Controls "the analyzer's words of db.Rows differ from the framework's". |
| Q44 | A report on a slice says that raw SQL gives the whole slice to an `in (?)` as one value. The framework writes only a `db.Expr` in place of a `?`, and binds any other argument as one value (`db/expand.go:162`), on every database. What comes then is the driver's, so the report is in our words. Read in their source, the drivers of SQLite and MySQL refuse a slice, and pgx binds a nil one as NULL, which finds nothing. For any other, it or the database refuses the query, or the query finds nothing, unless the parameter's type is an array's or JSON's. So on PostgreSQL, `tags in (?)` with a slice for a column of an array works, as `tags = ?` does, and is reported all the same: this report can be of code that does what it is meant to. The slice isn't bytes, and neither its type nor a pointer to it has a method, so that it can't choose what it binds as. Its items are values that `db.In` can bind each on its own: basic ones, bytes, interfaces, and types with a `Value` or a `MarshalText` method. For any other, `db.In` is no fix, and there is no report. | Oracle | `TestASliceIsBoundAsOneValue` runs each case of `bound/bound.go` on SQLite: its driver must refuse the slice of one with a want, and one without must pass. The oracle has no other database. `bound/unsure.go` (analysistest only). Controls "a value that isn't a slice is a list", "a slice with a method is a list", "bytes are a list", "a list of what no driver binds is reported", "bytes are no item", "a type with a value of its own is no item", "a type with a text of its own is no item", "a method with type parameters gives a value to bind", "a list whose type isn't known is named", "a slice that the driver refuses has no want", "a list that passes has a want". |
| Q45 | The slice is the value of a placeholder that is alone in an `in (?)` of constant SQL. The analyzer finds the placeholders as the framework does: not in quotes, and not as `??`. It is silent when their number isn't that of the values, since then it isn't known which gets the slice, on values given with `...`, and on every other shape, such as `= any(?)`, which is right on PostgreSQL. The functions that take SQL and its values, with their places, and how a placeholder is found are the framework's. | Test | `TestQueriesAreTheFrameworks`, `TestExpandIsTheFrameworks` (`internal/database/bound`), `bound/bound.go`, `bound/unsure.go`. Controls "raw SQL whose arguments one call gives is read", "values given as a slice are read", "SQL with more placeholders than values is read", "a list is reported at the SQL", "a slice is refused wherever it is bound", "a list of two placeholders is in (?)", "a list that starts with a value is in (?)", "IN in capitals is no list", "in (?) has no spaces in it", "a quoted question mark is a placeholder", "the operator ?? is two placeholders", "a function that takes raw SQL has no place", "a method that takes raw SQL has no place", "a call without variadic arguments hands them on". |
| Q46 | A report on `After` or `First` in `Create` says that MySQL and MariaDB refuse the table. The framework writes the place into the column's definition whatever the statement is (`db/schema_grammar.go:425-430`), and their manuals have `FIRST` and `AFTER` in `ALTER TABLE` only, not in `CREATE TABLE`. SQLite and PostgreSQL get no place, so the call does nothing there. The report is in our words. The column is added to the function's own blueprint (Q33) in the same expression, and its place is a constant that isn't empty, since the framework writes none for `""`. An `After` of the blueprint has a report when its function, written in the call, adds a column to its own blueprint with a statement of its own. Without the place, the columns stand in the order of their calls. | Oracle | `placed/placed.go` (`Tables`), `placed.Unsure` (analysistest only). `TestAPlaceInANewTableIsInItsSQL` runs each case on SQLite, where it must pass, and reads the SQL that MySQL and MariaDB get from a driver that only records it. That they refuse it comes from their manuals. Controls "a column has no place in Alter", "one call gives a column and its place", "a column of another blueprint has a place in Create", "columns have no place in Alter", "an After without columns places some", "an empty name is a place", "a place in a variable is known", "a function of After in parentheses adds nothing", "a function given to After by its name is read", "a statement of any kind adds a column", "any call in After adds a column", "any method of a blueprint adds a column", "a column of any blueprint is added in After", "a method without a result adds a column", "what is chained to a column has no start", "a column is told to move without its place", "a column's place in a new table has no want". |
| Q47 | A report on `Online` says that PostgreSQL refuses the migration. The framework writes `create index concurrently` there for every index but a primary key (`db/schema_grammar.go:299`, `:311-343`), and runs a migration in a transaction unless it has `NoTransaction` (`db/migrate.go:185-215`), where PostgreSQL refuses that. The other databases get a plain index. The report is in our words. The migration is a `db.Migration` with keys, whose `Run` is a literal or a function of the package, and whose own context `schema.Create` or `schema.Alter` is given, by its name and unchanged. The analyzer is silent on a function that calls the `Dialect` or the `InTransaction` of `db`, or takes it as a value, on one that gives a context or a connection to a function of the application that gives back more than an error, such as `isMySQL(ctx)`, and in a package that mentions `NoTransaction` outside a literal. The report says to add `NoTransaction` only when the function does nothing but to build this one index and to return the error. Any other statement would lose the transaction, and an index that is built before a build that fails stays, so that the migration can't run again. The index of a new table needs no `Online`: no one else sees the table before the commit. | Oracle | `online/online.go` (`Migrations`), `online/unsure.go`, `online/set` (analysistest only). `TestAnIndexBuiltOnlineIsInATransaction` runs each case with a `db.Migrator` on SQLite, where it must pass, and on the recording driver as PostgreSQL. That PostgreSQL refuses it comes from the framework's docs (`docs/schema.md:458`) and PostgreSQL's. Controls "a list that gets NoTransaction later is read", "a function in parentheses is no migration", "a migration with NoTransaction has a transaction", "a NoTransaction in a variable is known", "a migration's function that is given is declared", "a migration that leaves its context out has one", "a function that two migrations share is read twice", "a function that asks for the database is read", "a function that asks for a transaction is read", "a field called Dialect asks for the database", "a function of the application tells nothing of the database", "a function that gives an error tells of the database", "any function tells of the database", "a function that is given a connection tells nothing", "a function of the framework tells of the database", "a context that a migration replaces is its transaction's", "a closure in a migration runs in its transaction", "the schema builder has the migration's transaction", "every function of the schema defines a table", "another connection has the migration's transaction", "a function that defines a table elsewhere is read", "an index of a new table needs Online", "a migration that does more loses its transaction", "a table that changes in more ways loses its transaction", "a result in parentheses is another one", "any if of a migration checks its table", "an if without a call checks a table", "what runs in an else keeps its transaction", "what runs after a check keeps its transaction", "what runs when an index is built keeps its transaction", "a migration returns nil whatever it returns", "a return without a value returns nil", "two statements build one index", "a loop builds one index", "a call that is given two indexes builds one", "an index of a blueprint that the function replaces is built", "a closure in a table's function builds an index", "any index is built online", "a primary key is built online", "an index of another blueprint is built online", "an index built online in a transaction has no want". |
| Q48 | A report on a seeder says that it never runs. A run of seeders runs each name once (`laravel/seed.go:233-236`), and `CallSeeder`, `App.Seed`, and `db:seed` with a name find the first of the name (`:134`). The framework says nothing, so the report is in ours. The list is a `[]laravel.Seeder` written out as the value of a package's variable that the package itself doesn't use, or as a `Seeders`, or the arguments of one call of `Registrar.Seeders` (`laravel/package.go:229`), and both seeders have a constant name and a `Run`. When both name one function, the report says to remove the later one, since under a name of its own it would run twice. | Oracle | `seeded/seeded.go`, `seeded/unsure.go` (analysistest only). `TestASeederWithTheNameOfAnotherNeverRuns` runs `db:seed` with each list and counts the runs of each function. Controls "any method called Seeders registers seeders", "a package registers its seeders with any method", "a list given to Seeders is a seeder", "a list that the package chooses from is a list of seeders", "a test that reads a list uses it", "an application has no seeders", "a list of seeders in parentheses isn't read", "any list of names is of seeders", "an entry without a function is a seeder", "two functions are one", "two functions without a name are one", "one method of two values is one function", "a function of another package has no name", "a seeder's name in a variable is known", "a seeder without keys has them", "a seeder is reported at its list", "a seeder that never runs has no want". |
| Q49 | A report on a value that no placeholder takes says that SQLite runs the query and drops it, or gives it to a later `?`, and that other databases refuse the query. The SQLite driver's statements don't count the values (`NumInput` is -1), so `database/sql` hands them all on, and the driver binds as many as the statement has parameters. The reported calls are those of Q45, when they have more values than `?` outside quotes. The analyzer is silent when a database may count otherwise, which is when the SQL has a comment, `??`, a numbered or a named parameter, `[`, or a backslash, and when a value may not be one to `database/sql`, such as a slice, a pointer, a `db.Expr`, or an interface. It is silent too on a call with a value that pgx takes from the front of the arguments as an option, a `QueryExecMode` or a value with a `RewriteQuery` method. `TestOptionsArePgxs` reads the options from the source of pgx. | Oracle | `bound/surplus.go` (`Surplus`), with `UnsureSurplus`, `Options`, and `ofType` (analysistest only). `TestSQLiteRunsAQueryWithAValueWithoutAPlaceholder`, `TestAValueWithoutAPlaceholderGoesToALaterOne`. That MySQL and PostgreSQL refuse the query comes from reading their drivers, not from the oracle. Controls "more values than placeholders have no report", "a comment may hold a placeholder", "a comment of two dashes is countable", "a block comment is countable", "a comment of # is countable", "?? is countable", "a numbered placeholder is countable", "a named parameter is countable", "a value of any type is one to a driver", "a complex number is one to a driver", "bytes are no value to a driver", "a time is no value to a driver", "a Value method of any result is a Valuer's", "an option of pgx is a value", "a QueryExecMode is a value", "a query with a surplus value that fails has no want". |
| Q50 | A report of `dbnotfound` means that the comparison is false, or with `!=` true, for a row that the query didn't find: every value that the error can have is nil or the error of a function that returns a `*db.NotFoundError` for a missing row (`db/scan.go:682`, `db/read.go:697`, `model/query.go:674`), whose `Is` method matches `sql.ErrNoRows` for `errors.Is` alone (`db/db.go:977`). An error of another call, of a variable that a function literal shares, of a function of the application, and of one that runs hooks, such as `model.Delete`, has no report, nor has a comparison in a test. | Oracle | `database/missing/missing.go`, whose cases `TestAMissingRowIsNotErrNoRowsExactlyWhereItIsReported` runs on an empty table, with `unsure.go` (analysistest only). Controls "a comparison with any value of database/sql is one with ErrNoRows", "an error that may be of another call is one of a query", "a nil error is one of a query", "any function is a query", "model.Delete, which runs hooks, is a query", "a comparison in a test of ErrNoRows is reported". |
| Q51 | A report on an `Or` method of `model.Builder` means that the query matches rows that the relationship of `model.Related` does not hold: `Related` adds the key as a plain condition (`model/relation.go:1094`), and the `Or` method joins at the same level (`db/query.go:453`). It is reported only after a condition that is always added, and only in a chain that ends in a call that runs it. Each argument of it, and of every later condition of the chain, is a constant, or a function literal that only returns its query with such conditions (`plain`), so none can be the parent's value, whose use may widen on purpose. A variable, a parameter, a field, and the result of a function are never certain, since the ways in which the parent's value gets to one can't all be followed, so none has a report. No constant names a key or a column that may hold a user (`keyed`), or has a name that says that it is an ID: the `Or` may widen on purpose, and a later condition may add the key again, as in "key and a or b and key". Nor is it in a chain with a `JoinOn`. The report says to group only the alternatives, since a filter in the group is passed over by the `or` too. `TestOrsAreTheFrameworks` holds the list of the `Or` methods. | Oracle | `TestAnOrBesideARelationshipKeyReachesOtherParents` asks each case of `widened/widened.go` for the posts of one user of two. `Filtered` has the fix with a filter outside the group, which gives neither another user's post nor one that the filter leaves out, and `Overgrouped` the one with the filter inside, which gives the latter. Controls "an or with nothing before it but the key is reported", "an or that names a key is reported", "an or that uses the parent is reported", "a condition after an or isn't read", "a query that other code gets is whole", "a join leaves other parents' rows", "a having before an or isn't read", "a column of a user is no key", "a value called an ID is no key". |
| Q52 | A report on a loop over a query's iterator means that a query that fails runs the body once more, and ends the loop with no error: a failed query yields its error once and returns (`db/read.go:1189`, `model/query.go:802`), and the loop has no variable for the error. The value is the zero value, or the real page when a relationship of `With` fails to load (`model/query.go:787`). The iterators are those of `db` and `model` that give an `iter.Seq2`, read from their types. | Oracle | `TestAFailedQueryEndsALoopThatDropsItsErrorAsIfItWereDone` runs each case of `iterated/iterated.go` on a database without the table, and `TestAFailedRelationshipGivesItsPageWithTheError` those with `With`. Controls "a loop with a blank error is taken to read it", "a loop without a second variable is not read", "the iterators of any package are a query's", "any value of a query's function is an iterator". |
| Q53 | A report on a write in a loop over `Chunk` means that the next page skips a row: `Chunk` reads each page with `offset += n` (`db/read.go:1137`), and the write takes a row of the page out of what the query matches, by deleting it or by writing a value that a condition of `WhereEq`, `Where` with `=`, `WhereNull`, or `WhereNotNull` refuses. An update counts only for constants of one kind, and text only when it differs without regard to case and spaces at its end. There is none when a loop may stop or be run again, or the query or the page is another's. Both calls must be given one variable that the loop doesn't change, since another context may be of another database, or of a transaction that is rolled back. `model.Update` writes nothing for a value that the row holds (`model/write.go:325`), so there is none when the loop may have set a field of the row first, none for a delete when it may have set the row or its `ID`, as by an address that is given to a function outside of `model` or kept, and none when a later write may put the row back. For a delete, that is one that may create a row of its table, a call of another package than the framework's, a send, or an iterator. For an update, a later call is such a write unless it is seen to write another table or column, or is certain to write none: one of a function of the package, by its body, one of the packages in `quiet` or the functions in `reads`, or one that is given nothing that may hold a context or a connection and returns no error. | Oracle | `TestAChunkWhoseLoopChangesItsMatchSkipsRows` runs each case of `paged/paged.go` on five rows, with pages of two, and `TestAReportedLoopOverChunkDoesNotReadEachRow` those of `paged/seen.go`, with a second database. Controls "a loop around a Chunk doesn't read again", "any method may narrow a paged query", "a loop that may stop reads each page", "a return for an error stops a paged loop", "a page that is given other rows is the query's", "a write in a function literal is in the loop", "a paged query with or passes each condition", "raw SQL of a paged query is a condition", "an Updating hook changes no paged value", "a write of any table takes a row out", "a write of any rows is of one row", "the ID of any value is a row's", "text is compared by its case in a paged query", "a NULL takes a row out of WhereNull", "an order of another column keeps the ChunkByID fix", "a field that is set first is written by Update", "a write with any context is in Chunk's database", "a context that a paged loop changes is Chunk's", "a context that a function changes is Chunk's", "a context of the package is always Chunk's", "a paged row whose address is given keeps its fields", "a method with a pointer receiver leaves a paged row as it is", "a method that is given a copy changes a paged row", "a page that is given to a function keeps its fields", "the length of a page changes it", "a counter of a paged row isn't set", "a paged row that is given another ID is the page's", "a later write leaves a paged row outside", "a later write of a value that is refused puts a row back", "a later write of another model puts a row back", "a paged row that is deleted and created again is gone", "a function value writes nothing in a paged loop", "a function of the package puts no paged row back", "a function of the package may always put a paged row back", "a function of another package puts no paged row back", "a log may put a paged row back", "raw SQL puts no paged row back", "a value that keeps a context puts no paged row back", "a function that is given away puts no paged row back", "a send puts no paged row back", "an iterator in a paged loop puts no row back", "a call around a paged write runs before it", "an increment puts no paged row back", "an increment of any column puts a paged row back", "two models of one table have two tables", "a paged row has one name", "a name that is given another row is the paged one", "a name whose address is given is the paged row", "a paged row that is given by its name keeps its fields", "a paged query with a Select holds each column". |

## R. Routes

The route area, `go.laravel.com/routing`. `laravel.New` compiles the routes with `(*routing.Router).Handler`, which returns an error for each route it rejects, and the application doesn't boot. R1 to R9 are of a route's path, which the `routetable` analyzer checks. R16 to R20 are of two routes that can't stand together, and R21 to R24 of the constraints of a route, both also `routetable`'s. R10 to R12 are of a dropped result, which the `builderresult` analyzer reports, and R36 and R37 of what it says of a function given to a builder and of a variable that nothing reads. It reads the functions of every package. R13 to R15 are of the parameters of a named route's URL, which the `routeurl` analyzer checks in calls of `go.laravel.com/urls` and `web`, and R25 to R30 of those that such a call leaves out, and R31 of the hints of `routetable`. R32 to R35 are of the parameters that a route's handler reads, also `routetable`'s, in our words. Fixture paths in this family are under `testdata/route/`. `internal/route/uri` is the framework's own parser, copied, and `Route/Path.lean` is a port of it. The analyzer runs the parser on less than the framework does, the constant prefixes and the path of one expression, and the theorems say what a report on them means for the whole path. The oracle compiles each case twice, on a new router and on one with the prefix `/area/{zone}`.

| id | statement | status | evidence |
| --- | --- | --- | --- |
| R1 | A report on a path means that the framework rejects the route, whatever prefix the router had before the part that the analyzer reads. | Lean + diff | `Route.Path.sound`, over `Route.Path.runtime_eq`: the path is the segments of its prefixes and of its own text, in order, and a space in any comes first. `TestProblemAgreesWithLean`. `path/path.go`, which the oracle runs under a prefix too. Control "the Lean model calls a wildcard before the end one after an optional parameter". |
| R2 | The words of a report are the framework's when that prefix is fine: it has no space, each of its segments is text or a `{name}`, and no name in it repeats or is in the part that the analyzer reads. Otherwise the framework may give another mistake first, one of the prefix or one that starts in it, and the report is what is left once the prefix is changed. | Lean + diff | `Route.Path.sound_words`, `Route.Path.sound_words_witness`. `Route.Path.other_words` shows why each condition is needed. The oracle's second run, under `/area/{zone}`. |
| R3 | On a router without a prefix before the part that it reads, the analyzer reports the framework's first mistake of the path, and is silent when there is none. A mistake that only the whole path has, such as a parameter that the unread prefix has too, is missed. | Lean + diff | `Route.Path.complete`, `Route.Path.missed`. `path/path.go` (the cases of several mistakes). `path/unsure.go`. |
| R4 | The analyzer's parser is the framework's: the segments, the order of the checks, and the words (`internal/routepattern/routepattern.go:16-61`, `routing/pattern.go:18-66`, `routing/router.go:476-480`). | Oracle | `TestTheParserIsTheFrameworks` compares each declaration with the framework's source. `path/path.go` (`Paths`). Controls "the parser's words differ from the framework's", "a space in a route's path passes", "an empty segment passes", "a brace on one side of a segment is a parameter", "a parameter's name may have a hyphen", "the rest of a path may name a field", "a parameter's field may be empty", "a segment may follow an optional parameter", "a segment may follow the rest of the path", "a parameter may appear twice". |
| R5 | The analyzer reads the path of each method of `*routing.Router` that returns the route it registers: its `uri`, `from`, or `pattern` argument. In `Handle`'s, the path is what follows the first space, without the spaces around it (`routing/router.go:155-157`). A `Fallback`'s path is its router's prefix (`routing/table.go:153`). `Resource` and `Singleton`, which register several routes, aren't read. | Oracle | `path/path.go` (`Methods`, and the fallbacks of `Prefixes`). `TestMethodsAreTheFrameworks`. Controls "a redirect's path is its destination", "Handle's method is a part of its path", "the spaces after Handle's method are a part of its path", "the prefix of a fallback isn't read". |
| R6 | The analyzer reads the constant prefixes at the end of the chain of calls that makes the router, in their order. `Prefix` is the only method that writes a router's prefix, so the others keep it. A prefix that isn't a constant ends the reading, and so does a router in a variable, a parameter, or a field. | Oracle | `path/path.go` (`Prefixes`). `TestWhatSetsARoutesPathNameAndDomain`. `path/unsure.go`. Controls "a prefix and a path keep the slashes between them", "a prefix it can't read is skipped", "a router's other settings drop its prefix", "a prefix is read after the ones before it". |
| R7 | The framework rejects a route without a handler before it reads its path (`routing/table.go:182-186`), so the analyzer is silent when the handler is a literal nil. `Handle` wraps its handler, so its route always has one. A handler in a variable, or a converted nil such as `web.Handler(nil)`, is taken as one: when it is nil, the framework says that first, and the report is what it says once there is a handler. | Oracle | `path/path.go` (`Others`, and `Handle` with nil). Control "the path of a route without a handler is reported". |
| R8 | A report doesn't depend on where the call is: in an `if`, in a helper that is given the router, or on any router. As I2 says, a report assumes that the run reaches the call, and here that the router is compiled after it. A router serves nothing before it is compiled, so a route that a report is wrong about is one that nothing serves. | Oracle | `path/path.go` (`Places`). |
| R9 | A report leaves out the start of the framework's line, which holds the place, the methods, the domain, and the whole path, since the analyzer can't see the prefix of the router that a routes function is given (`router.go:31-50`). It is at the first argument by whose end the path has the mistake: the path, or a prefix. The analyzer is silent on a path that isn't a constant, a method called through a variable, an interface, or a method expression, and the methods of other types. | Test | `path/path.go` (the reports at a line of a chain), `path/unsure.go`. Controls "a wrong prefix is reported at the path", "a path it can't read is empty", "a call of several results has a path", "a method of any type with a router's names is read", "a function in a field is a router's method", "a route's want isn't what the framework says". |
| R10 | A report of `builderresult` is on a call that changes nothing: whatever its arguments are, the framework does afterwards what it does without the call. `db.Outside` returns the context that it is given when that has no transaction, which has no effect either. With the value that the call returns, it does what the call asks for. A function that makes a value is given none that it could change, and its report says so. One that makes a `*web.Response` or an error, such as `web.JSON` or `queue.Release`, does something only when the function around the call returns that. The fix is to return it, where the last result of that function has its type. After `go` or `defer`, or in another function, the report names no fix. A check that may give nil, such as `broadcast.ValidateSocket`, isn't read, since the code after it has to go on. The framework gives no message, so the words are ours: what the function returns, and the fix. As I2 says, a report assumes that the run reaches the call, and here that the receiver isn't a nil pointer, for which each method of a pointer panics, and that neither the context nor the profile of `social.Fake` is nil. A function may refuse a value with a panic, as `db.Connection` does for a name that isn't configured and `model.Builder`'s `Where` for a wrong column, so `_ = db.Connection(ctx, name)` may be a check of that, and has no report. Nor has any `_ =` whose expression holds such a call, before the last one of a chain, in an argument, or in a function that is given. A test may want the panic, or see that the old value stays as it was. So in a `_test.go` file a statement with such a call has no report either, and nor has any `_ =`. The arguments are evaluated all the same. | Oracle | `TestADroppedCopyHasNoEffect` runs each case of `builder/builder.go`, one or more for each function, and compares what the framework answers without the call, after it, and with what it returns. The methods of `*routing.Route` and `*web.Response` in the same file do have an effect, and have no want. `TestADroppedContextHasNoEffect` does the same for `builder/contexts.go`, and compares what the context holds. `TestADroppedCopyOfAiOrLangHasNoEffect` runs `builder/ai.go`, and compares all that the value holds, or the language of the context. `TestADroppedQueryHasNoEffect` and `TestADroppedAnswerSendsNothing` run `builder/queries.go`, and compare the SQL of a query, the group of a `WhereGroup`, the links of a page, a date, a decimal, and what a handler answers. Of the other functions, R11 alone shows it. Controls "a call that has an effect has a want", "a call without an effect has no want", "a case whose fix changes nothing", "a dropped context has no want", "a context that is used changes nothing", "a dropped connection isn't reported", "a dropped query has no want", "a query that is used has nothing new", "a response that is dropped is sent", "a check that a column is there is reported", "a call that may panic before the last one is reported", "a test that wants a panic has a report", "a test that keeps an old value has a report", "a test that gives a query a wrong column has a report", "a deferred answer can be returned", "a function without results returns an answer", "a function that makes a value is given one", "a dropped response is only a value", "a dropped agent has no want". |
| R11 | The functions and methods that `builderresult` reads are those of every package but `aitest` and the internal ones that are exported, change nothing, and return one value: of the type of their receiver or else of their first parameter, a context when they are given one first, an error that is never nil, or a value of a type that has such a method. A function changes nothing when it writes only to memory that it made, follows no function that does more, and calls nothing whose effect isn't known. Those that `authresult` reads (U12), such as `web.Abort` and `auth.Deny`, are left to it. What it can't be shown of is left out. The proof rests on what a person judged: `harmless`, the effects that nothing can see, such as the cache of the schemas, each by the function that has it, and for code outside the framework `quietPackages`, `quietMethods`, and `copying`, the packages, the interfaces' methods, and the functions that are taken to do nothing but what their lists say. An error there could give a wrong entry. A function that may panic for a value that isn't nil, or that calls what it is given, is marked so. | Test | `TestBuildersAreTheFrameworks` derives `table.go` from the SSA form of the framework's source, and `others.golden`, which lists the functions of the same shape that do more, with what they do, but for those without a receiver that return an error, most of which do something that may fail. `TestDeriveReadsEachShape` does so with a small framework, which has each way to change something and each way not to. Controls "a function that returns a changed copy isn't read", "a method that changes its receiver is read", "a function that does more is said to do nothing", "a harmless effect that the framework doesn't have", "a store changes nothing", "a map's new entry changes nothing", "a copy of a struct has maps of its own", "an append after a cut slice changes nothing", "a change by a function that is given one is lost", "a captured variable that changes is nobody's", "a map that may be shared again is a clone", "a global is the function's own", "a refusal is reported by two analyzers", "a goroutine has no effect", "a function of a library that isn't known has no effect", "a sort of a slice changes nothing", "a panic for a value is none", "a panic for nil refuses a value", "a check that may give nil has to be returned", "the builders of ai are not read". |
| R12 | A result is dropped when the call is a statement of its own, is assigned to `_`, or is the call of a `go` or a `defer`, in parentheses or not. The analyzer finds the function by its declaration, so it reads a method expression and a method promoted from an embedded router, and is silent on another type's method of the same name, and on a call through a variable or an interface. It is silent on every other use, such as a variable that is declared with the value and read by `_ = admin` alone. | Oracle | `builder/builder.go` (`Forms`), `builder/unsure.go` (analysistest only). Controls "a statement of its own drops nothing", "go drops nothing", "defer drops nothing", "an assignment to _ drops nothing", "an assignment to a name drops the value", "the first name of an assignment decides for all", "a call in parentheses isn't a call", "a receive is a call", "a builder called through a variable has a callee", "a method of any type with a router's names is a builder". |
| R13 | A report of `routeurl` is the error that the framework returns for the call, for every route and every generator that knows the route's name. From two parameters on, a `string` at the start makes the framework read them as names and values: an odd number of them fails first, and then the first name that isn't of the type `string` itself (`urls/urls.go:252-283`). The analyzer reports only the first. Three mistakes come before: the functions of `urls` panic for a context that doesn't carry the application (`internal/scope/scope.go:54`), and an application that lacks the route, or a signed URL without a key, fails (`urls/urls.go:313`, `urls/signed.go:113`). The report is what is left once they are fixed. As I2 says, a report assumes that the run reaches the call, and for `web.RedirectRoute` that the response is sent, which turns the error into a 500 (`web/response.go:121-128`). | Oracle | `params/params.go` (`Counts`, `Names`): the oracle builds the URL of each of seven routes, of no parameter to three, with a generator that matches models to parameters and with one that doesn't, and each must fail with the want. `TestParametersAreReadAsTheFrameworkDoes` compares the conditions, their order, and the words with the framework's source. Controls "a name without a value passes", "the names are read before the count", "the names after the second aren't read", "a name after one that isn't a string is reported", "a wrong name is reported at its call", "a type defined as a string can be a name", "the analyzer's words of a name without a value differ from the framework's", "the analyzer's words of a name that isn't a string differ from the framework's", "the want of a route's parameter isn't what the framework says". |
| R14 | The analyzer reads each exported function and method of `urls` and `web` that hands its last, variadic parameter to `paramsOf`, by its declaration, so also in a method expression, and a method promoted from an embedded generator. It is silent on a slice given as `params...`, on one call of several results, on a call through a variable or an interface, and on another type's method of the same name. | Oracle | `TestFunctionsAreTheFrameworks`. `params/params.go` (`Counts`), `params/unsure.go` (analysistest only). Controls "a function that takes a named route's parameters isn't read", "a named route's function in a variable has a callee", "any function named Route takes a named route's parameters", "a method expression's parameters start with the route's name". |
| R15 | The analyzer is silent when what the framework says depends on the route: on one value alone, which is the value of a route's only parameter, and on values that start with anything but a `string`, which are models for a route of several parameters. It is silent too when the words hold a value that it can't print as `%v` does: a name of an interface type or a type parameter, one in a variable of another type, a constant whose type has a method, and a float or a complex constant. | Oracle | `params/params.go`: some route must take each case of `Fine`, and for each of `Depends` the errors of the routes must differ. `params/unsure.go` (analysistest only). Controls "a value alone needs a name", "models need names", "a nil name has no text", "a name in a variable has a text", "a name with a String method is printed as its text", "a name of a type defined as a string has no text", "a bool has no text", "a float is printed as a whole number", "parameters that only some routes refuse in these words have a want", "parameters that no route takes are fine". |
| R16 | The routes that `table.Of` puts in one table are registered on one router table, in that order: a run that registers one has registered all those before it. Each function has tables of its own. The walk follows the statements of a function, of a block in it, and of the literal that a `Group` is given, which runs once, where it is (`routing/router.go:346-348`). It reads no other statement, and stops at one that may leave the function. A router is known by the variable or the parameter that holds it, and `Prefix`, `Name`, `Domain`, and the other methods that return a router keep its table (`routing/router.go:350-352`). A variable that a statement outside the walk, a literal, or a pointer may set is unknown at each use, and so is one from outside the function. So is a variable of any type but `*routing.Router`: a struct that embeds a router has its methods, and the field can change while the variable doesn't. In a package that reads or writes a router through its pointer, as in `*route = *route.Prefix("/admin")`, which changes every variable that holds it, no table is read. The analyzer can't see another package do that to a router it is given. What a router is given by a part that isn't a constant makes it a router of a new table, so its routes are compared with each other alone. As I2 says, a report assumes that the run reaches the call. | Oracle | `TestHandlerRejectsExactlyTheRoutesReported` runs each case of `table/table.go` (`Routers`, `Fine`) and `inplace/inplace.go`, and holds the routes that the framework rejects to the wants. `TestWhatSetsARoutesPathNameAndDomain`. `table/unsure.go` (analysistest only). Controls "the literal of a group is read twice", "the routes after a return are certain", "a router set after a return isn't", "a return in a block leaves only the block", "the statements of a block aren't read", "a return in a statement goes on after it", "a goto goes on after it", "a return in a literal leaves the function around it", "a call sets no router", "the value of an assignment sets no router", "the router of a group sets no other", "an assignment that may not run sets no router", "a loop sets no router", "a pointer to a router sets no router", "a router that anything may set is known", "a struct is the router that it embeds", "no router changes in place", "a router from outside the function is known", "each variable of an assignment gets the first router", "a router with middleware has a table of its own", "a router with a prefix it can't read is the same", "a router without its domain has the one it is given", "a router's last prefix is all of it", "a router's last prefix of names is all of it", "the routes of a group aren't read with those around it", "a group's literal is given another router", "a function given to a group is a literal", "a table with two routes is read twice". |
| R17 | A route is in a table only when the framework accepts it by itself, since a route that it rejects holds no name (`routing/table.go:27-42`), and no pattern when it is rejected before a mux sees it. So a route is left out when its handler is a literal nil, its path or its domain can't be read, both have one parameter, its redirect names a parameter that it lacks, or `Where` restricts one that it lacks. A redirect's destination, a `Where`, and the methods of a `Match` that aren't constants leave it out too. A fallback is left out: it is in a mux of its own, and its name is never looked up (`routing/table.go:43-47`). A route whose value is used is left out, since a later call may name it. The parsers of the domain and of the destination are the framework's own. | Oracle | `table/table.go` (`Methods`, `Rejected`). `TestTheParserIsTheFrameworks` compares the parsers. `table/unsure.go` (analysistest only). Controls "a route in a variable is a call", "a fallback holds its name", "a route restricted by a parameter it lacks holds its name", "a route whose path or domain can't be read holds its name", "a redirect to a parameter its route lacks holds its name", "a redirect to anywhere is fine", "an Inertia page's method is its function's name", "a permanent redirect's method is its function's name", "the method in Handle's pattern keeps its case", "Match with nil is unknown", "Match with a list in a variable takes every method", "Match with a method in a variable takes none", "the methods given to Match keep their case", "a route's method is in the case of its function", "a route of every method is printed with none", "a parameter of the domain may be in the path", "a domain's parameters aren't the route's". |
| R18 | A report of a conflict is on a route that `http.ServeMux` refuses beside the routes before it in the table. The analyzer registers the paths that each stands for, with each of its methods, in a mux of the route's domain, up to the first that the mux refuses, as the framework does (`routing/table.go:121-149`, `:204-241`). It does so twice, with a prefix before every path and without one, and reports only a route that is refused both times: `/` is registered as `/{$}` without a prefix, and only then does `/{path...}` match it. A pattern that the mux can't parse isn't reported (MR90). | Oracle | `TestHandlerRejectsExactlyTheRoutesReported` runs `conflict/conflict.go` on a router that adds nothing, and on one with a domain, a prefix, and a prefix of names, and requires a want exactly where both fail. `TestTheParserIsTheFrameworks` compares `register` and what it cleans. Controls "a conflict that a prefix ends is reported", "a pattern that a mux can't parse is a conflict", "every domain has one mux", "a route of every method answers GET alone", "a conflict that a prefix ends has a want". |
| R19 | A report of a name is on a route whose full name, with the constant prefixes of its router, a route before it in the table holds, also in another domain. The first one keeps the name. A route that is refused for a conflict holds none, with a prefix or without one, and the last `Name` of a route counts (`routing/router.go:386-390`). An empty name is none. | Oracle | `table/table.go` (`Names`), `conflict/conflict.go` (`Names`, `Depends`), run as R18's. Controls "a route's first name counts", "a name it can't read is empty", "a name that a prefix frees is reported", "a route that a mux refuses holds its name", "an empty name is a name", "the last route of a name holds it", "a route that the framework rejects has no want". |
| R20 | The words of both are the framework's on a router that adds nothing. As R9 says, a report leaves out the start of the line, and the analyzer can't see what a routes function's router adds: with a prefix, the framework's paths have it too, and so do its names and domains. A report is at the route's path or at its name. Another function may register more routes on the router before these. When one of them holds the name, or conflicts too, the framework names that one, and when it rejects the earlier route of a report, it may say nothing of the later one until that is fixed. The boot fails either way. A route that conflicts with several is reported with one: the one that `http.ServeMux` names, or the first when it names another in each run, which it does for a path of parameters alone. The words of a conflict are those of the `net/http` that the linter was built with. The application's may differ when it is built with another version of Go, whose mux may also tell a conflict in another way. Both need Go 1.27. | Oracle | `TestHandlerRejectsExactlyTheRoutesReported` compares the words on both routers, without what the second one adds. `conflict/conflict.go` (`Methods`, `Varying`). Controls "a conflict with text in its path is settled", "a conflict with the rest of a path is settled", "a conflict is settled on the last route", "the analyzer cleans a mux's words in another way", "a conflict's want isn't what the framework says". |
| R21 | A report on a `Where` means that the framework rejects the route, whatever router the function is given: its name is one that no parameter can have. A parameter of a path or of a domain has letters, digits, and underscores, and doesn't start with a digit (`internal/routepattern/routepattern.go:27-33`, `routing/pattern.go:97-107`), so `{user}`, `post:slug`, `year?`, `path...`, and the empty name are none. The analyzer is silent on any other name that the route doesn't show, since the router may have a prefix or a domain with that parameter, and nothing takes a router's prefix away (`routing/router.go:250-255`). The call must be on a route that the same expression registers: `(*Router).Where`, which skips the routes without the parameter (`routing/constraint.go:98-112`), is never reported, nor is that of a fallback, whose constraints aren't checked (`routing/table.go:151-177`). | Oracle | `constraint/constraint.go` (`Names`, `Fine`): `TestHandlerRejectsExactlyTheConstraintsReported` compiles each case on a router that adds nothing, on one whose prefix has a parameter, and on one whose domain has. `TestSomeRoutersTakeTheConstraintsLeftAlone` holds each case of `Depends` to be right on one of them and wrong on another. `constraint/unsure.go` (analysistest only). Controls "a route's constraint isn't read", "a constraint's name that it can't read is empty", "a route in a variable may not be a fallback", "a fallback's constraint is checked", "a parameter can have any name", "a route has no parameters but those it shows", "a route's other settings hide the call that registers it", "a constraint that a prefix may allow has a want". |
| R22 | A name that a parameter can have is reported when the walk of R16 follows the router from a `routing.New()` in the same function, with only constant prefixes and domains, and neither the path nor the domain has the parameter. An optional parameter, a `{name...}`, and a `{name:field}` count by their name. The framework reads the path, the domain, and the redirect's destination before the constraints (`routing/table.go:121-131`), so the analyzer is silent until they are right. | Oracle | `constraint/constraint.go` (`Whole`), whose routers `TestHandlerRejectsExactlyTheConstraintsReported` compiles. `constraint/unsure.go` (analysistest only). Controls "a parameter that the route has is missing", "a router of routing.New may have a prefix", "a router of any function has no prefix", "a router made through a variable has a callee", "the router that a function is given has no prefix", "a constraint is checked before the route's redirect". |
| R23 | The words of both are the framework's, `it restricts the parameter %q, but the route has no such parameter` (`routing/constraint.go:146`), at the name. As R9 says, they leave out the start of the line. The framework gives one error for a route, the first: of the handler, the path, the domain, the redirect, and then each `Where` in the order of the calls. R21 holds whatever the others are, so each `Where` with such a name is reported, and a later one is what is left once the first is fixed. A route that a constraint stops is never in a mux and holds no name, so R18 and R19 leave it out (R17). | Oracle | `constraint/constraint.go` (`Names`, and `Whole`, where a route takes the name of one that is rejected). `Later` is analysistest only. Controls "a constraint is reported at its call", "a constraint's want isn't what the framework says". |
| R24 | A report on a call of `routing.Matches` is the panic that the call makes each time it runs, whole, for a constant pattern that doesn't compile as Matches compiles it, in a group between `^` and `$` (`routing/constraint.go:89-96`). So `\Q[`, which compiles alone, is reported, and `a)(?:b`, which compiles only there, isn't. The panic comes when the routes are registered, before the framework compiles any. The call is read as K2 says, wherever it is, also in a router's `Where`. The `regexp` that the linter was built with decides which patterns compile, and the words after `routing.Matches: `. The application's may differ when it is built with another version of Go. K3 is the same of `rule.Regex`. | Oracle | `constraint/pattern.go` (`Patterns`), whose cases `TestMatchesPanicsExactlyOnThePatternsReported` runs. `constraint/unsure.go` (analysistest only). Controls "the patterns of Matches aren't read", "any function named Matches compiles a pattern", "a constraint made through a variable has a callee", "a constraint's pattern that it can't read doesn't compile", "a constraint's pattern compiles alone", "a constraint's pattern has a want that isn't what the framework says". |
| R25 | A report of `routeurl` that a route is missing a parameter is the error that the framework returns for the call, without `urls: `, when the application is one that registers a route of the name that the package knows (R26). `fill` and `fillDomain` stop at the first parameter without a value, those of the path first, and take only one that is optional in the path as left out (`urls/urls.go:436-487`). Nothing else fills one: an application has no default for a parameter, and the request's own aren't read. A parameter that the route lacks goes to the query string (`:333-337`). Two routes may have the name in two applications of a module, so a report is of the first parameter of one that all of them need and the call doesn't give. A prefix of the API's routes may have a parameter too, which the framework then gives first. As R13 says, a report assumes that the run reaches the call, and other mistakes may come before: a context without the application, a signed URL without a key, a model without the column that a parameter names (`:375`), and, before a missing parameter of the domain, an optional parameter that is given without one before it (`:452`) and a value of an earlier domain parameter that isn't one host label (`:482`). | Oracle | `named/named.go` (`Missing`, `Fine`), `named/bootstrap`, `named/feature`, `named/twice`, and `named/dynamic`, whose applications the oracle boots. Every case without a want must have a URL. Controls "a parameter that one of two routes needs is missing", "a parameter that is given is missing", "the want of a missing parameter isn't what the framework says", "a URL without a parameter has no want", "the routes page shows a missing parameter that the analyzer doesn't give", "the routes page lists a URL as silent that lacks a parameter", "a URL needs a route's optional parameter", "a URL needs none of a route's parameters", "a URL needs none of the parameters of a domain". |
| R26 | The routes of R25 are those that a function is certain to register (R16, R17) on the router that an application gives it. The application adds no prefix of names to that router (`laravel/router.go:21-55`), so the name is whole. On any other router a prefix may add to the name. The call then names no route, which fails in other words, or another route, which may need nothing: the routes of an admin area may be `admin.` and `home`, and its handlers may link to the site's own `home`. Such a function is one in a `laravel.Routes`, or given to a method of `*laravel.Registrar`. It is also one declared in the shape that those take, `func(*routing.Router, *config.Config)`, as `schedule` takes the shape of a schedule function (T21), unless a package that the analyzer sees calls it or uses it as a value, or R30 finds a prefix. A known route isn't enough: the analyzer is silent when any other route that a package shows may have the name, which is one whose own name, with the prefixes that are known, is the end of it. Such routes are those of any other function, those registered under a condition or in a loop, those of a `Resource` or a `Singleton`, and those whose name isn't a constant, which may have any. A test may build an application of its own, so its routes, and the functions that it gives to one, count only for a call in a test, and its uses of a function say nothing. The framework's own packages aren't read. | Oracle | `named/twice` and `named/dynamic`, each of which has two applications. `named/named_test.go`, `named/shop/shop_test.go`, and `named/unsure.go` (analysistest only). Controls "a test's application is the program's", "a test's named routes count for every call", "a call in a test is one of the program", "a route that may have the name is passed over", "a router that a function is given has no prefix of names", "a route whose name ends another's has that name", "a route's name is whole when its function isn't known", "the names that the framework gives its own routes are read", "a literal given to an application has no router", "a function in parentheses isn't given to an application", "a function given to an application by its name isn't read", "a method or another package's function given to an application isn't read", "the functions of laravel.Routes aren't given a router", "a laravel.Routes without keys isn't read", "the functions of a Registrar aren't given a router", "a call through a variable has a callee that may be a Registrar's", "a route without a name is read as one with a name", "a route that the table has may have any parameters", "the routes of a Resource have no names", "the routes of a Singleton have no names", "a resource's name keeps its slashes", "a router that a call of two results gives is the function's own", "the router that a function is given isn't its parameter", "a function of an application's shape is given no router", "a function that returns an error has the shape", "a function with a router and anything has the shape", "a function that the package calls is given the application's router", "a function that a test uses is used by the program", "a use of a function in one package says nothing". |
| R27 | The analyzer reads the name and the parameters of a call of the functions of R14, not of the methods of `*urls.Generator`: an application doesn't give its generator away, so that of such a call has routes of its own. It reads names and values in pairs whose names are all constants of the type `string`, one `urls.Params` literal whose keys are all constants, and a call that gives none. The last of two values of one name counts. `nil`, and a constant that `fmt.Sprint` prints as `""`, are no value (`urls/urls.go:491-500`). A signed URL that expires has the parameter `expires` by itself, and one that is given `expires` or `signature` fails in other words first (`urls/signed.go:131-140`). | Oracle | `named/named.go`. `named/unsure.go` (analysistest only). Controls "a generator has the application's routes", "one call that gives all the arguments has a name's", "a URL's name is before its context", "every URL reserves the parameters of a signed one", "a signed URL may be given its signature", "a signed URL may be given its time", "a URL that expires has no parameter for it", "every signed URL has a parameter for its time", "a urls.Params in parentheses isn't one", "any map is a urls.Params", "a name in a urls.Params that it can't read is none", "a name without a value is in a pair", "a model of a type defined as a string is a name", "a name in a variable is none", "nil is a parameter's value", "an empty text is a parameter's value", "a number is an empty text", "an empty text with a String method prints nothing", "a call whose parameters aren't read gives none", "one call that gives all the arguments of urls.Has has a name's". |
| R28 | The routes and the calls of a package are a fact of it, which also has those of every package that it imports, directly or not. A driver gives a package only the facts about the packages that it imports itself, as `go vet` does (`internal/facts/facts.go` of `golang.org/x/tools`). The fact is sorted, so it is the same in every run. | Test | `TestFactHasTheRoutesOfIndirectImports`. `named/bootstrap`, `named/feature`, and `named/routes`, whose routes or calls are in other packages. Controls "a package's named routes aren't a fact", "a package has only its own named routes and those of its imports". |
| R29 | A call that doesn't see the route is reported by the package that declares the route, at the route's name, when that package imports the call's. No other package reports it, so one that hands the function over doesn't repeat it, and neither does the package of the route when the call's own reports it, or a package below has. The report has the framework's words of R25, then the call's place: its package's path, its file's name, and its line, which are the same on every machine. One report has all the calls of a route, by the parameter that they lack, in the order of their packages, files, and lines. So a tool that shows one report for each line hides none. A call in a test isn't read. A call outside a test is compared with the routes and calls of the program, which a package that only a test imports is no part of. A call in a test is compared with those of every package that the test is built with. | Oracle | `named/routes`, whose wants `TestTheCallsBelowARouteFail` compares with the framework's errors of each case of `named/handlers` and `named/mail`. `named/mall` (`TestTheCallOfTwoApplicationsFailsInBoth`). Controls "a call below a route isn't reported", "a second route of a name repeats the calls", "a call that its own package reports is reported at the route", "a package's own call is reported at the route too", "a route is given a call of another", "a report has only the calls of the first parameter", "a call's place has no package", "the want of a call below a route has another place", "a call below a route has no want", "the words of a call's place need a row in SITES.md". Controls "what only a test imports names a route" and "a call in a test has only the routes of the program". |
| R30 | A function of the shape of R26 may be given a router with a prefix of names by a package that imports it, as in `admin.Routes(route.Name("admin."), cfg)`, which its own package can't see. The calls tell, and so do those of `urls.Has`. When one names a route that no known route has or may have, and the name ends in that of a route of the function, as `admin.users.index` does in `users.index`, the function doesn't count. The route may also be one that isn't certain on such a router: one of a `Resource`, one under a condition, or one of a helper that the function calls. Any function of the shape may be the one that has it, so none counts. Such a route may have a prefix that a package gives a router, so it says nothing when the start of the name is made of the constant prefixes that the visible packages give, or when one of them gives a prefix that isn't a constant. Neither does a route whose own name isn't a constant, which may have the whole name, nor a route or a prefix in a test. | Oracle | `named/admin` and the four packages below it, whose URLs the oracle builds with the application of `named/mounted`. `named/open`, `named/open/start`, and `named/routes`. `named/shop`. Controls "the calls don't tell of a prefix of names", "a call to a route's own name tells of a prefix", "a test's routes hide a prefix of names", "a call in a test is a fact", "only one prefix may be before a name", "a name that isn't a constant tells of a prefix", "urls.Has doesn't tell of a prefix", "a helper's route tells of a prefix that the program gives", "a prefix that isn't a constant isn't one of a helper's", "a test's prefix is one of the program", "a helper's route tells of no prefix". |
| R31 | A hint of `routetable` says what the call doesn't show, and is true on every router. An optional parameter stands for a second path, so the route conflicts where the code has no such path: without the `?`, that conflict is gone. It is too without the other route, which the hint offers only when that has the same methods and no `?`, so that this route answers all its requests. A redirect answers every method (`routing/router.go:186-187`), so it has more than the other route when `net/http` says so. A router's prefix of names starts each name. A `Where` takes the name alone of a parameter that the path has with a field, a `?`, or a `...`. There is no hint for two routes of other methods, for two that share only some requests, for a redirect in such a conflict, for a name that the call shows whole, and for a parameter of a router's prefix. | Oracle | `conflict/conflict.go` (the cases with a hint, and those of what the hints say), `table/table.go`, `constraint/constraint.go` (`Names`, `Fine`). `Later` is analysistest only. Controls "a name that the call shows whole starts elsewhere", "a path with all its parameters lacks one", "the root has a mux's end in a hint", "any earlier route is the one in conflict", "two routes that share some requests are the same without a ?", "a route answers for one of other methods", "a route with a ? answers no more than the other", "the methods of a redirect are in every conflict of it", "every route of all methods is a redirect", "only the later route of a conflict has a hint", "only the earlier route of a conflict has a hint", "a permanent redirect answers only GET", "a parameter of a path that can't be read has a name", "a constraint's name is in a path that lacks it". |
| R32 | A report of `routetable` on a parameter that a handler reads means that what it reads is always empty. The mux that matches the request sets the parameters of the route's path, `serve` those of its domain (`routing/table.go:311-319`, `:334-337`), and nothing else in the framework sets one but for a fallback and a channel. `PathValue` gives `""`, `PathInt` a 404 (`web/request.go:283-290`), and `FromRoute` and `FromRouteBy` a `*db.NotFoundError`, or a query for an empty key (`model/route.go:57-83`, `:139-146`). `Resource` and `Singleton` name the parameters of their routes (`routing/resource.go:44-63`, `:92-104`). A program that calls `SetPathValue` outside its tests, in any package that the reported one imports, has no report. | Oracle | `handled`, `handled/mounts` (`TestAReportedHandlerGetsNoParameter` sends a request to the route of each case: one with a want must be a 404 though its row is there, and one without a 200). `TestAHandlerSeesOnlyItsRoute`, `TestActionsAreTheFrameworks`, `TestReadersAreTheFrameworks`. `handled/tenants` sets a parameter. Controls "a parameter that no route of the handler has has no want", "a parameter that the handler can do without has a want", "a handler that a middleware gives a parameter has none", "an action of a Resource has another path". |
| R33 | Every route of a reported handler is known, with all its parameters. Each use of the handler outside a test, in the packages that the reported one sees, registers it on a route that surely runs, and the same holds for the functions that give those routes their router: each is given to `laravel.Routes` or a `Registrar`, or called with a router that is known. What the application adds before them is known too: nothing for `Web` and `Bare`, and for `API` the constant `APIPrefix`, or `/api` (`router.go:22-55`). For any other use, for a package's API, whose prefix the application sets, and for a router from elsewhere there is no report. The report is on the package that gives the routes, at the route if it has it. A package that reaches the framework through none of its imports isn't read, since it can't name a router or a request. It still passes on the facts of its imports: `go vet` reads those from export data, which doesn't show that the body of a function uses the framework. A package that only a test imports is no part of the program, so its routes of a handler don't count. | Test | `handled`, `handled/mounts`, `handled/sites`, `handled/unsure.go`. `TestFactHasTheHandlersOfIndirectImports` holds the fact to what `go vet` passes on, and so does `TestFactPassesThroughAPackageWithoutTheFramework`, for a package between two that seems not to reach the framework (`handled/starter`). Controls "a handler that the program uses elsewhere has only the routes it is seen to have", "a function that the program uses elsewhere has only the routers it is seen to get", "one known router of a function is enough", "a router of which nothing is known adds nothing", "the prefix of a function's router is left out", "a package knows the prefix of its API", "a handler has its first route only", "a package that imports the framework through another has no handlers", "a package without the framework passes on no handlers". Control "what only a test imports routes a handler". |
| R34 | There is no report on a parameter that the handler can do without. Of the text that `PathValue` gives, that is when it compares the text, or a value made of it, with `""` or 0, or orders it, gives it to `cmp.Or`, has another value for it, looks at it in a `switch`, or goes on after the error of one. That includes one that asks for a kind of error with `errors.Is`, `errors.As`, or `db.IsNotFound`, unless it answers that kind with a failure, such as `web.Abort(404)`, and leaves for each other error after it. What it does with the error before that failure, such as a log line, counts for nothing. It is also when the text, a value made of it, or the error gets to where the analyzer doesn't follow it: a field, a pointer that is read after the call that gets it, a channel, a loop, a variable outside the function, a comparison of the error in a variable, or a function of the application whose last result is no error and no response. The functions of `need.go`'s `texts`, such as those of `log/slog` and `path`, and the `Sprint` functions of `fmt` have no value of their own for an empty text, but for the `.` of `path.Base`, which counts as `""`. `need.Text` lists what it follows. Of `PathInt`, `FromRoute`, and `FromRouteBy`, it is any use of the error but two: the handler returns it, or gives it to the function whose response it returns, or it leaves right after the call on `err != nil`, and does nothing else there. A `_` and `errors.As` are other uses. A function that the handler gives its request may serve routes with the parameter and without it, as one that marks the open page of a sidebar does. So what `PathValue` reads there never counts, and what the others read does only when each call of the function makes the read and gives the caller its error, or a response. | Test | `handled/handlers.go`, from `compared` to `ofLazy`, which the oracle runs too: each answers with a 200 without the parameter. So does each of `Without` in `handled/without.go`, and each of `Needing` there with a 404, or with the `Body` of its case, which lacks the parameter. Controls "a text in a field is needed", "a variable that gets another value has the text alone", "a variable whose address is taken has the text alone", "a function of the application needs what it is given", "a function writes nothing through a pointer beside the text", "a function writes through a pointer that the handler is given", "what a literal gives goes to no one", "what a literal gives another function is needed", "a result of a literal with a name goes to no one", "a value that is ordered is needed", "a value that is at least one is needed", "a variable of the package is read here alone", "a loop that ends for an error ends the function", "what is made of an error is needed", "an error in the branch that leaves for it is one that goes on", "any operator with an error refuses it", "a function of the framework may have a value in place of the text", "a text that is logged is looked at there", "a text in a path is another", "a text in a URL is another", "a text that is formatted is another", "every function of fmt makes a text", "no input is bound to a pointer", "input is bound to a model that is stored", "a struct that is made for a function is read later", "a pointer that is not read again gets a value", "a variable has one name", "a pointer that a function finds is one of the package", "an element of a map is made for the function", "a pointer of a list is made for the function", "a pointer of the package gets nothing", "a field whose address is given gets nothing", "a text in url.Values is read by nobody", "a function that asks for a kind of error does without the text", "any answer to a kind of error is a failure", "a log line for a kind of error does without the text", "the results that a literal returns at once hold no error", "the last answer to a kind of error is the only one", "a response with any status is a failure", "a failure for one kind of error is one for all", "the error of another call is that of the text", "the cases of a switch are no branches", "a text in the condition of a case is looked at", "a text that a function reads is one that its caller needs", "a function that leaves with nil fails", "a function that looks at the kind of an error fails", "an error that another function gets is the caller's", "a handler without the error of a read needs what it gives", "a function that may read a parameter reads it", "a value that is compared with nothing is needed", "a path that is compared with a dot is needed", "what comes after a return always runs", "a conversion of a pointer gets its address". |
| R35 | A report says what to read only when each route has one parameter that the names say is the one, that the handler doesn't read. `{id}` after `/orders` is the order's, and `{order}` that of `model.FromRoute[Order](r, "id")`. A handler may be on the wrong route: told to read `id`, one of `/teams/{id}` that finds a user would find another one, where it refused everyone. Nor does it say so when the route has another parameter that the handler never reads: on `/teams/{team}/orders/{id}`, the order of the `{id}` alone would be any team's, for everyone. A name that is close counts from six letters, and not for one that `FromRoute` gets from the model. Nor does it say so when the segment may hold another column than the call looks in, or when the read is in a function that other handlers may call. It never says to rename the parameter, which a middleware may read. | Test | `handled/handled.go`, whose wants end in `$`. Each change is a case too, which the oracle runs. Controls "any ID is that of the model", "a segment with a field holds an ID", "a model with a route key is found by its ID", "FromRouteBy looks for the ID", "a function that many handlers call is changed for one", "a parameter that the handler reads is meant by another read", "a parameter that no one reads doesn't matter", "a short name is a typo of another one". |
| R36 | A builder that calls the function that it is given, such as `WhereGroup` or `When`, has a report only when that function is a literal in the call that has no effect of its own: it assigns only to its own variables, calls only builders and conversions, and has no channel, `go`, `defer`, or `range`. The analyzer is silent on a function given by name, and on one call that gives several arguments. | Oracle | `builder/queries.go` (`Queries`, `Models`), `builder/unsure_queries.go` (analysistest only). Controls "a group given by name has no effect", "a group whose function has an effect has none", "a method expression's receiver is its first argument", "several results of a call are one argument", "a group may assign to any variable", "a group may count", "a group may send on a channel", "a group may receive from a channel", "a group may call any function". |
| R37 | A report that nothing uses the new value that a variable is given is on an assignment of a chain of builders that starts from the same variable, when each use of the variable in the package is in such an assignment. It is a local variable, a parameter, or a receiver, so no other function sees it, and no named result, which a `return` reads. | Oracle | `builder/queries.go` (`Queries`), `builder/builder.go` (`Forms`), `builder/contexts.go`, `builder/unsure_queries.go` (analysistest only). Controls "a query that nothing reads isn't reported", "a query that is returned is unread", "a named result is unread", "a copy of another variable is its own", "an unread chain has to be all builders". |
| R38 | A report of `middlewareexclusion` on a function literal means that the call matches no middleware. `sameType` tells two functions apart by their code (`web/web.go:265-282`), and the literal is written in the call, so no stack holds one made of it. A call in a test has no report. The report on `Replace` asks to remove the old middleware and to add the new one, since `Replace` puts what it looks for in the stack, and two functions with other code never match. It promises no place, since `Append` and `Prepend` add at an end. | Oracle | `excluded/literal/literal.go`, run by `TestAFunctionLiteralMatchesNoMiddleware`, with `unsure` (analysistest only). Controls "a function literal in a test is reported", "a function that isn't middleware is matched by code", "a method value of another type is read", "an argument that is no literal is one", "a literal in Replace is fixed as one in Remove". |
| R39 | A report of `middlewareexclusion` on a global middleware means that `Without` takes nothing away in this application: it runs the middleware before it chooses a route (`laravel.go:1064-1072`, `:643-655`), and no route has it in its stack. The report is in package `main` alone, at the call when that package has it, and else at the `main` function: a package with the `laravel.Options` doesn't see that `main` changes them, or gives them the function that moves the middleware. There is none when a package of the program names the type other than in a `Without`, reads `Global` other than to call a method, or gives the application a function for its stacks that isn't known there: one that isn't a literal, a declared function, or nil, or one that is assigned. Nor is there one on a call of another module, whose docs may ask for it. A report at `main` names no fix, since another application may need the call (MR560). A package that only a test imports is no part of the program, so it neither moves a middleware nor leaves one out. | Oracle | `excluded/app`, `moved`, `read`, `changed`, and `given`. `TestAnExclusionOfAGlobalMiddlewareHasNoEffect` runs all but `read`. `TestGlobalsAreTheFrameworks`, `TestOnlyWhatTheApplicationRunsForSure`, `TestOnlyAProgramOfTheUsersHasReports`, `TestThePackagesOfLaravelCount`. Controls "a middleware that the program uses is excluded", "a global stack that is read is kept", "an exclusion in a test is reported", "options in a test build an application", "a package with the options is the program for its routes", "what go test writes is a program for its routes", "a program without an application is one", "empty options run routes", "another module's exclusion is the user's", "a function in a variable is known", "a method of an interface is known", "a package's own function for the stacks is known", "a function that is assigned is known", "a method of the global stack reads it", "an exclusion counts only in its own package", "a package of Laravel in another module moves nothing". Control "what only a test imports moves a middleware". |
| R40 | A report on a `Fallback` means that it answers no request: the walk of R16 has seen a `Fallback` of the same router table with the same domain and prefix before it, and the framework keeps the first of a prefix (`routing/table.go:159-173`). A test has no report. | Oracle | `unanswered/unanswered.go`, whose cases `TestTheReportedRoutesAnswerNothing` sends a request, with `unsure.go` (analysistest only). Controls "the fallbacks of two domains are of one", "the fallbacks of two prefixes are of one", "the first fallback is unanswered too", "a second fallback in a test is reported". |
| R41 | A report on `routing.In` means that each request that the constraint checks gets a 404: it is given no values, so it accepts no parameter (`routing/constraint.go:77-81`), and it is the argument of the `Where` of a route or a router. A test, a spread, and a constraint in a variable have no report. | Oracle | `unanswered/unanswered.go` and `unsure.go`, run as the row above. Controls "routing.In with values is reported", "any constraint without arguments is routing.In", "routing.In in a test is reported". |
| R42 | A report on a route of a group means that the route has none of the domain, the prefix, or the middleware that the report names, of the router that the function of `Group` is called with. `Prefix`, `Middleware`, and `Domain` change a derived router (`routing/router.go:250-291`), and `Group` only calls the function with it (`:346-348`). The registration is a call in that function, not in a literal in it, on a variable that the calls from the group's router lead back to, through variables that nothing sets again. A route that adds a middleware of the type of one of the group's, or of a type that isn't known, has no report, nor has one whose call isn't a statement of its own, since it may get one later. A function that doesn't name the router, a redirect, a fallback, a test, and a package that changes a router through its pointer have no report. | Oracle | `outside/outside.go`, whose cases `TestARouteOutsideItsGroupIsNotGuarded` sends a request, with `unsure.go`, `outside_test.go`, and `outsideinplace` (analysistest only). Controls "a group's function without the router's name is read", "a redirect outside its group is reported", "a prefix of a slash is lost", "a middleware of no one is lost", "a spread of middleware is lost", "an empty domain is lost", "a group that adds nothing is reported", "a literal in a group's function is read", "a group's parameter that is set again is followed", "a variable that is set again is followed", "an outer router that is set again is followed", "a router changed in place is followed to a group", "a route outside its group in a test is reported", "a route with the group's middleware of its own is reported", "any middleware of a route's own is the group's", "a middleware that isn't known is none of the group's", "a route that is kept gets no middleware of its own". |
| R43 | A report on a signed link means that the program has a route of the link's name and nothing that verifies a signature. `SignedRoute` only adds the signature (`urls/signed.go:111-121`), and only `ValidateSignature` (`middleware/signature.go:23-26`), `HasValidSignature` (`web/request.go:727-729`), `urls.Verify`, `auth.VerifyEmail`, and `workflow.Accept` check one, which `TestCheckingIsTheFrameworks` reads from the source. Any mention of one, of a method of an interface of their names, or of the text `signature`, in any package of the program, which a package that only a test imports is no part of, leaves every link unreported, and so does a constant text or a tag that has the word, in the module of the program. A route has no report when a middleware that isn't of `middleware` or `inertia`, such as `auth.Authenticate`, may be on it, on a router that it is derived from, or on one that its function is given. The report is in package `main`. | Oracle | `signed/signedlinks` with the wants of `signed/linker`, whose links `TestAnUncheckedSignedLinkServesAnyone` follows changed, `signed/signer` (analysistest only), and `TestWholePrograms` for programs of many packages. Controls "a signed link with a check in another package is reported", "a check of a signature is missed", "a check by an interface's name is missed", "any Verify of an interface checks a signature", "a method of a type of its own checks a signature", "a signature that is read by itself is missed", "a signed link to a route of another program is reported", "a signed link in a test is reported", "what only a test imports signs a link", "a test binary has a report on signed links", "a package that isn't main has a report on signed links", "a text with the word signature is missed", "a tag with the word signature is missed", "a text with the word signature in another module counts", "a signed link to a route behind a login is reported", "a signed link to a route of a router behind a login is reported", "a function that a guarded one calls is open", "a middleware of the application guards no signed link", "any middleware guards a signed link", "a route that is kept has no guard later", "a router that isn't known has no guard", "a function in a variable is given an open router", "a method of an interface gives no router on". |

## W. Web requests

The web area, `go.laravel.com/web`. The `webform` analyzer checks the forms that a call of `web.Request` binds and validates: W1 and W2 are of the value that the call binds input to, W3 to W7 of the `Authorize` methods of a form that it validates, W8 to W10 of the fields of any form that it is given, W11 to W13 of the `Authorize` methods that it runs on nil, and W19 and W20 of those that a call which only reads the form never runs. The `inertiapage` analyzer checks the Inertia pages that a handler answers with: W14 to W17 are of their props and their titles. W18 is of the hints and the fixes of both. W25 to W28 are of the rules that a call never runs and of the tags that it never reads, W29 and W30 of a failed response in a transaction, and W31 to W33 of the texts of a request that `rawinput` follows into code. The calls are those of K8 but for `validation.Validate`. The walk over a form's type is in `internal/validation/form`, since a call of `web.Request` makes the walks of both areas in one order, and its first panic is the report of one of the two analyzers. Fixture paths in this family are under `testdata/web/`.

| id | statement | status | evidence |
| --- | --- | --- | --- |
| W1 | A report on a destination is the panic of the call, without its `web: ` prefix: that of `BindInto` (`web/bind.go:53`) on anything but a pointer that isn't nil, or that of `structTarget` (`web/validate.go:143`), which the calls that validate make first, on anything but such a pointer to a struct. Its first word is `Validate`, or `Query` in `Query` and `QueryInto`. `Validate`, `ValidateIn`, and `Query` give it a pointer to their type argument, so the argument has to be a struct type, and `Bind` never fails here. Nothing in the call comes before, so the report needs nothing of the form's other mistakes. | Oracle | `target/target.go`, which the oracle runs. Controls "a call that validates takes a pointer to anything", "a call that binds needs a struct", "a call that binds needs a pointer to a struct in the words of Validate", "QueryInto needs a destination in the words of Validate", "validation.Validate needs a destination in the words of web.Request", "a type argument is the destination", "the want of a destination isn't what the framework says". |
| W2 | A destination has a report only when the call shows its type, and that it is nil, for a pointer of the right type. There is none on a value of an interface type or of a type parameter's, on a pointer in a variable, which may be nil, on arguments that are one call of several results, and in words that would name a type whose text isn't known (G4). A nil is one written in the call, also in a conversion, as in `(*Form)(nil)`. | Test | `target/target.go`, `target/unsure.go`. Controls "a conversion of nil is a pointer to a form", "a call with a nil is nil", "a destination in an interface is known", "a destination whose words aren't known is reported", "a call of several results has a form". |
| W3 | A report on an `Authorize` method is the panic of `checkAuthorizeSchema` (`web/validate.go:235`) in the call that gives the form, without its `web: ` prefix, on the same struct or embedded field, whatever types take the places of type parameters. Every such panic is reported, unless the walk stops first (W5). In a struct, two fields of one name come first (K45), then the method that it has, and then what it embeds and holds. | Lean + diff | `Validation.Authorize.sound`, with `sound_witness`, `Validation.Authorize.complete`, `Validation.Authorize.twice_first`, `Validation.Authorize.own_first`. `TestAuthorizeWalkAgreesWithLean`. `authorize/authorize.go`, which the oracle runs. Controls "the Lean model calls every Authorize method", "an Authorize problem has the words of another", "the want of an Authorize method isn't what the framework says", "the web page shows a report the analyzer doesn't give". |
| W4 | The walk is the framework's: which structs it goes to, once at the top level of the form and once inside it, which embedded types it runs a method of, whose method counts as a struct's own, and which signature it calls. It tells a struct's own method from an embedded one's by the file of the compiled method (`web/validate.go:384`), and the analyzer by where it is declared. | Oracle | `TestWalkAgreesWithTheFramework` gives generated forms to `ValidateInto`, a part of them with `Authorize` methods in each place. `Validation.Authorize.key_needed`, `Validation.Authorize.pointer_keeps_level`. `authorize/authorize.go`. Controls "a form's Authorize method may have any signature", "an Authorize method may take anything", "an Authorize method may take nothing", "an Authorize method may give two results", "an Authorize method may give anything", "a struct inside a form may authorize the request", "no form authorizes the request", "an Authorize method that a form has from an embedded struct is its own", "an Authorize method that a form has from another type is no problem", "a struct seen at the top level is seen inside the form", "a list is no part of a form", "a pointer is inside a form", "the walk for Authorize methods goes into a Sometimes as a struct", "an embedded struct with a name in its tag authorizes the request", "an unexported embedded struct authorizes the request", "a field of a struct type is embedded", "an unexported embedded struct has no Authorize method", "every unexported embedded struct has an Authorize method", "a type with two embedded Authorize methods has none", "the Authorize method of a field is the struct's", "an unexported embedded interface is any type", "an unexported embedded type may have an Authorize method", "an embedded list may have an Authorize method", "an embedded list always has an Authorize method", "a list inside an unexported embedded struct has an Authorize method", "an embedded interface's Authorize method may have any signature", "an embedded interface inside a form authorizes the request", "an embedded interface never authorizes the request", "the Authorize method of an embedded interface is the form's", "the framework finds the Authorize method of an unexported interface", "the Authorize method of an interface's field is embedded", "the structs that an embedded struct embeds run no Authorize method", "a call of web.Request looks at no embedded struct", "the Lean model agrees with a struct seen at the top level being seen inside the form", "generated forms pass with an Authorize method of any signature". |
| W5 | There is no report on an `Authorize` method when another end of the call may come first: a misplaced Sometimes, which `validationform` reports, a field that input can't bind to, which is reported in its place (W8), a type parameter, and a type that holds itself without a struct between, on which the framework never ends. | Lean + diff | `Validation.Authorize.open_needed`, `Validation.Authorize.loop_needed` show what the last two guards are for. `TestAuthorizeWalkAgreesWithLean`. `authorize/authorize.go`, `authorize/unsure.go` (analysistest only). Controls "a type parameter has no field of an authorized form", "a call of web.Request walks a tree to its end", "a call of web.Request gets out of a pointer to itself". |
| W6 | `webform` and `validationform` never report one panic twice. Each call that validates a form has one first problem in it, and `webform` reports it when it is a field that input can't bind to or an `Authorize` method, one that runs on nil included, and `validationform` otherwise. A call that only binds the form has one too, of the first two walks. | Test | `authorize/authorize.go`, `validation/signature/request/request.go`. Controls "validationform reports an Authorize method", "webform reports every problem of a form". |
| W7 | A mistake in an `Authorize` method gets one report for each of its places in a package, as K9 says of a Sometimes. A wrong signature is at the method, or, when another package declares it, at the field that embeds or holds its type, so each form that embeds the type has a report, and a method that the framework can't reach at the embedded field. A right method of a struct inside the form is at the field that puts the struct there, past the embedded ones, since the struct may be right as a form of its own. When a type argument gives the struct, that is the field that gives the argument. | Test | `authorize/own.go`, `authorize/authorize.go`. Controls "a nested struct is reported where it is embedded", "a method that an embedded type of another package gives is at the call", "a mistake of another package is reported at one of its places", "a generic type's Authorize method is reported for each instance", "a type argument's Authorize method is at the generic type's field", "a generic type's own Authorize problem is at the field around it", "a type parameter hides the Authorize method that a generic type declares after it". |
| W8 | A report on a field, or on the type that a call gives `Bind` or `BindInto`, is the panic of `checkBindSchema` (`web/bind.go:157`) in the call, without its `web: ` prefix, on the same field and type, whatever types take the places of type parameters. Each call of `web.Request` that is given a form makes this walk after the one for a misplaced Sometimes, over the whole form, and before all others. Every such panic is reported, unless a walk stops first: this or the one before it at a type parameter, and this one at a pointer that points to itself, which the framework never gets out of. The words name a field by the name that input has for it, not by its Go name, and the struct whose field input names, which is the outer one for a field of an embedded struct. There is no report when the text of a type in them isn't known (G4). | Lean + diff | `Validation.Bind.sound`, with `sound_witness`, `Validation.Bind.complete`, `Validation.Bind.tag_first`. `Validation.Bind.open_needed`, `Validation.Bind.open_tag_needed`, `Validation.Bind.loop_needed` show what the guards are for. `TestBindWalkAgreesWithLean`. `binding/binding.go`, which the oracle runs, `binding/unsure.go` (analysistest only). Controls "a field that input can't bind to is a type alone", "a field that input can't bind to has its Go name", "the Lean model knows every transform tag", "the want of a field that input can't bind to isn't what the framework says", "the want of a transform tag isn't what the framework says", "the web page shows a transform tag in words the analyzer doesn't give". |
| W9 | The walk is the framework's: a `transform` tag is `lowercase` or `uppercase`, on a field that holds strings, past pointers, `Sometimes`, slices, arrays, and maps with string keys, and is looked at before the field's type. Input can't bind to a func, a chan, a complex number, a `uintptr`, an `unsafe.Pointer`, or an interface with methods, nor to what holds one. A type that reads text binds, whatever it is or holds, and holds no text for a tag. The walk goes to the fields that input names (`dot.Fields`), so to none that is unexported or tagged `json:"-"`, or that two of one name hide, and to no element of a map whose keys aren't strings. It has no case for `*web.Upload` and `[]*web.Upload`, which the framework skips (`web/bind.go:166`), since their struct has nothing that it refuses. | Oracle | `TestWalkAgreesWithTheFramework` gives generated forms to `BindInto` and `ValidateInto`, a part of them with such fields and tags. `Validation.Bind.tree_ends`. `binding/binding.go`. Controls "input binds to any type", "input binds to no interface", "input binds to any interface", "input binds to a function", "input binds to a complex number", "input binds to a channel", "input binds to a uintptr", "input binds to an unsafe.Pointer", "input binds to the fields of a type that reads text", "a type seen before ends the walk for what input binds to", "input binds to a Sometimes as to a struct", "a type parameter is a type that input binds to", "a transform tag may be on a number", "a transform tag is never refused", "a transform tag may name anything", "a transform tag may be on a field of any type", "a transform tag may be on a field that reads text", "a transform tag may not be on a Sometimes", "a transform tag may not be on a list", "generated forms pass with input binding to any type", "generated forms pass with a transform tag on any type". |
| W10 | Such a mistake gets one report for each of its places in a package, as K9 says of a Sometimes: at the field that has it, and when another package declares that, at the field of this one that brings it into a form, or else at the first call. When a type argument is the mistake, it is that of the field that gives the argument, past the generic types that hand it on, also when one of these has another mistake of its own. | Test | `binding/own.go`, `binding/binding.go`. Controls "a type argument that input can't bind to is the generic type's mistake", "a type parameter hides what input can't bind to after it in a generic type", "the methods of a type parameter are those of an interface", "a type parameter under a transform tag holds no text", "a generic type's own field that input can't bind to is at the call", "a generic type's transform tag is its type argument's mistake", "an embedded struct has the mistake of a type argument that it gets", "a field of another package that input can't bind to is at the call", "another mistake of a generic type is the one of its type argument". |
| W11 | A report on an embedded pointer or interface is the panic of `authorizeStruct` (`web/validate.go:181`) in the call, without its `web: ` prefix, on the same field of the same struct: the first of them that is nil and has an `Authorize` method. A pointer has one when its struct does, with either receiver, or a type that the struct embeds at any depth. The framework goes to the form, and in the order of the fields to each exported struct that it embeds by value, whatever the tag `json:"-"` says. It authorizes the request before it binds any input (`web/validate.go:133`, `:467`), so the panic doesn't depend on what a request sends. It does on what the form's methods answer: one that runs before, and refuses the request, ends the call. As I2 says, a report assumes that the run gets past the request's own checks. The walk comes after W3's, on a form that it accepts, so a report needs none of the form's other mistakes fixed. | Lean + diff | `Validation.Nil.sound`, with `sound_witness`, and `Validation.Nil.complete`. `Validation.Nil.refusal_needed` shows what the exception is for. `TestAuthorizeOnNilAgreesWithLean`, and `TestWalkAgreesWithTheFramework` for what the model takes as given, which types have such a method. Lean's port of the framework is tied to it by reading. `authorize/nil.go`, which the oracle runs. Controls "a call runs no Authorize method on nil", "an embedded interface is never nil", "an embedded pointer is never nil", "every embedded pointer has an Authorize method", "a pointer in an embedded struct is never nil", "an embedded struct ends the walk for what is nil", "generated forms pass with every embedded pointer having an Authorize method", "the Lean model gives every Authorize method a value receiver", "the want of a nil pointer isn't what the framework says", "the web page shows a nil pointer in words the analyzer doesn't give". |
| W12 | There is no report when the pointer or the interface may be set. It may be when the call is given a form that it doesn't show to be a new one: `Validate`, `ValidateIn`, and `Query` make the form, and `&T{}` without values and `new(T)` are new ones. It may be also when an `Authorize` method that the struct around it declares, or one around that, has a pointer receiver, since the method runs first and can set it. A method of a value receiver has a copy, and one of a struct beside the pointer can't reach it. There is then no report of what the call comes to later either (K19). | Lean + diff | `Validation.Nil.agree`, whose hypothesis `Methods.Local` says what a method can't reach. `Validation.Nil.filled_needed` shows what each guard is for. `TestAuthorizeOnNilAgreesWithLean`, on a new form and on any other. `authorize/nil.go`, which the oracle runs, `authorize/unsure.go` (analysistest only). Controls "every form that a call is given is a new one", "a form that the function makes is no new one", "a literal without values is no new form", "a literal with values is a new form", "a variable is a new form", "new gives no new form", "new of a value gives a new form", "any function gives a new form", "a form's Authorize method never sets a pointer", "an Authorize method of a value receiver sets a pointer", "an embedded type's Authorize method runs before it as the form's", "an Authorize method sets no pointer of an embedded struct", "a pointer that may be nil is nil", "a form is read on past a pointer that may be nil", "the Lean model agrees with a method of a value receiver setting a pointer". |
| W13 | Such a mistake gets one report for each of its places in a package, as W7 says: at the embedded pointer or interface, and when another package declares that, at the field of this one that embeds the struct around it, at any depth, or else at the first call. | Test | `authorize/own.go`, `authorize/nil.go`. Controls "a nil pointer of an embedded struct is at the call", "a nil pointer is at the closest embedded struct alone", "a generic form's nil pointer is reported for each instance". |
| W14 | A report on a function means that a page with it fails to render. `asFunc` calls a function only when it has one parameter, of type `context.Context`, and two results, the second of type `error` (`inertia/resolve.go:240`). Any other stays a value, also when it is nil, and `encoding/json/v2` encodes no function (`inertia/page.go:156`, `:168`). A `Scroll` prop fails before that, since a function isn't a page of items (`inertia/resolve.go:215`). The words are ours: json/v2 picks one of its words at random as the program starts, and none says what a prop function takes. A type with methods may encode itself, so it has no report. A later argument of `inertia.Render` with a prop of the same name replaces the function, so then it has no report. A page's own prop in place of a shared one, a dotted key under the function's name, or a later argument over a function in an `Always` and the like may take its place too, and then nothing calls it either. | Oracle | `TestAPropFunctionThatIsntCalledFailsThePage` renders each case of `propfunc/propfunc.go`. One with a report must fail on a value of the type that the report names, and one without must render. Controls "a prop function may have more parameters", "a prop function may take anything", "a prop function may have more results", "a prop function's second result may be anything", "an alias of context.Context is another type to a prop", "a function that encodes itself is reported", "a function whose pointer encodes itself is reported", "a prop function's want names another type than the framework", "a prop function that isn't called has no want", "the web page shows a prop function in words the analyzer doesn't give", "the words of inertiapage on functions need a row in SITES.md", "a later argument of inertia.Render replaces no prop", "an earlier argument of inertia.Render replaces a later one". |
| W15 | The analyzer reads only props that the framework gets as they are written: literals of `inertia.Props` and `map[string]any` given to `inertia.Render`, or returned with a nil error by the `Share` of an `inertia.Middleware` in the same package, the value given to `inertia.Share` or to a function that makes a `*inertia.Prop`, the literals inside any of these, and the fields of the struct given to `inertia.RenderPage`. It reads those fields as `collectStructProps` does (`inertia/page.go:113`), where a later field takes an earlier one's name. It skips a field that `omitzero` or `omitempty` may leave out, and the whole page when it embeds a pointer, which may be nil. A pointer to a page is taken as set, since a nil one has no props. A `Share` function that two middleware have is read once. There is no report on a function whose type's text isn't known (G4). | Oracle | `propfunc/propfunc.go`, `headprop/headprop.go`, which the oracle runs, `propfunc/unsure.go` (analysistest only). Controls "a later argument of inertia.Render isn't read", "the value given to inertia.Share isn't read", "one call that gives the arguments of inertia.Share has three", "the value given to inertia.Scroll isn't read", "any literal with a function shares props", "props returned with an error are shared", "a shared call that gives both results has two", "a function inside Share returns the shared props", "a Share literal isn't read", "a Share function by name isn't read", "a Share method isn't read", "a map[string]any isn't props", "a map of functions is props", "props inside others aren't read", "a pointer to a page isn't read", "a function in a page's field isn't reported", "an omitzero field always gives a prop", "an omitempty field always gives a prop", "a page's earlier field keeps its name", "a page's field that json skips gives a prop", "a page's embedded struct is one prop", "any struct in a page gives its fields", "a page's embedded struct with a name gives its fields", "a page's field that isn't exported gives a prop", "a page's embedded pointer is never nil", "an embedded pointer inside an embedded struct is never nil", "a prop function whose type isn't known is reported", "a Share function of two middleware is read twice". |
| W16 | A report on a prop called `head`, or whose name starts with `head.`, is the framework's error or panic, without its `inertia: ` prefix: that of `guardHead` (`inertia/inertia.go:268`) with `page` for the props of `inertia.Render` and `inertia.RenderPage`, and with `shared` for those that `Share` returns, or the panic of `inertia.Share` (`inertia/page.go:370`). Nothing takes a key out of the props before the check. Only names at the top level count, and only constants are read. With two such names, the framework reports either. | Oracle | `headprop/headprop.go`. Controls "a prop called head is taken", "a prop whose name only starts like head is refused", "head is refused inside another prop", "a computed name of a prop is known", "a page's field called head is taken", "a page's field with omitzero always takes the name head", "the want of a prop called head isn't what the framework says". |
| W17 | A report on a title template is the framework's error, without its `head: ` prefix (`head/render.go:109`), in each full visit of the page. The framework reads the template of the highest layer that has one, so there is a report only where nothing comes over it: in the literal of a `head.Merge` after which the same block returns `inertia.Render` or `inertia.RenderPage`, with no call between that is given the request or a context, or that is of a function in a variable or a literal. An outer middleware can't come over it, since `web.Next` returns a response that has rendered. The assumptions are that nothing merges a head in a way that this doesn't show: a prop function, which runs before the head is read when its name sorts before `head`, a helper that gets the request inside another value, such as a struct that embeds it, a deferred call from before the merge, or a caller of the function, into the response that it returns. A template in `head.Config`, in `WithHead`, or in a middleware may be covered on every page, and a view may never call `head`, so none of these has a report. | Oracle | `title/title.go`, whose `Pages` the oracle renders. Controls "an empty title template is read", "a title template may have two places for the title", "a title template in a case isn't read", "a title template in a select isn't read", "a title template is read whatever comes next", "no call after a merge gives another head", "a call in a prop function may give another head", "a call given the request gives no other head", "a call given a context gives no other head", "a page returned with an error is a handler's", "inertia.RenderPage renders no head", "a view always renders the head", "any function given a head merges it", "one call that gives the arguments of head.Merge has two", "any field of a head is its title template", "a computed title template is known", "the want of a title template isn't what the framework says", "a call of a function in a variable gives no other head", "a call of a literal gives no other head". |
| W18 | A hint of `webform` or a fix of `inertiapage` works, and is there only when the analyzer knows it. The framework says to call an `Authorize` method from the form's own, and panics all the same as long as the type that has it is inside the form, or embedded where the framework can't call it (`web/validate.go:272-321`). So the field needs a type without the method. A hint doesn't say to take the method off the type, which may be a form of its own that everyone could then send. The framework looks for no method of a field with a name whose type isn't a struct, so there the hint starts with the call, which is all that runs the method then. An upload binds to a `*web.Upload` or a `[]*web.Upload` alone (`web/bind.go:289`). `Validate`, `ValidateIn`, and `Query` make the form, so what it embeds is nil, and only the functions that are given a form can have it filled. There is no hint for an embedded struct that isn't exported, since a field with a name would lose its input and its rules, and the framework says to export it. Nor is there one for an embedded pointer, which may be nil when the form calls it, for a type with a `Rules` method, which nothing would run, for a type inside a struct that is itself inside the form, for a type argument of the call, and for a field of another module. A prop function has a fix when it gives one value beside its errors, and, for a scroll prop, one with a `ScrollMetadata` method (`inertia/resolve.go:210`). It has none when the value is a function, which the code may have to call first. A page's field has one when the user can declare it with that type. | Oracle | `authorize/authorize.go` (`shared.Asked`, `shared.Vetted`, `shared.Menu`), `authorize/nil.go` (a filled form), `binding/binding.go` (`*web.Upload`), `target/target.go` (a struct for a query), `propfunc/propfunc.go` (`Loaded`, and a call of `loadLater`), which the oracle runs. `TestNoHintAsksToEditAnotherModule`. Controls "a prop function of several values gives the last", "the error of a prop function is its value", "a prop function gives a function", "a scroll prop takes any value", "a scroll prop's function always gives a value", "a field of a function without a value can be declared", "an embedded function can be declared as a field", "a field of a type argument can be declared", "a field of another module can be declared", "the field to declare is of another type", "a pointer to a pointer to a pointer is one to a form", "the call makes the pointer that it is given", "the call is given the pointer that it makes", "a form without a pointer has another struct to declare", "a nil is a query's destination of another type", "a body needs a struct as a query does", "a form that the call is given has a nil to fill", "any problem of a form is an interface that is nil", "ValidateIn takes a form without its bag", "Query makes a form for ValidateInto", "a call of the method of a type inside the form is enough", "a type argument has a field to give another type", "an interface inside the form has no field to change", "a type that isn't exported has no field to name", "an embedded list has no field to name", "a field for an upload has no other type", "a list of any interface holds uploads", "a map holds uploads in a list", "the file of a multipart form is no upload", "an embedded pointer isn't nil when the form calls it", "the rules of a type run in any field", "a struct inside the form calls an Authorize method", "a type of another package has no package in a hint", "a type has its own package in a hint", "an upload's field of another module can be edited", "an embedded field of another module can be edited", "the field of a nested struct of another module can be edited". |
| W19 | A report of `webform` on a call that only reads a form means that the call never runs the form's `Authorize` method. `BindInto` goes to `check` without `authorize` (`web/bind.go:50`), and `JSONInto` to `encoding/json/v2` (`web/body.go:104`), while `ValidateIntoBag` authorizes first (`web/validate.go:130`). The report is there only when the call that it names would run the method: the form is a struct, and no walk of `Validate` panics on it. | Oracle | `unasked/unasked.go`, whose forms refuse everyone, and `unasked/validated/validated.go`, which follows its reports: `TestAReadFormIsNotAuthorized` counts the runs of their methods. Controls "a form that is only bound is authorized", "a form that is read as JSON is authorized", "a form that Validate panics on is reported as never authorized", "a list that Validate refuses is a form", "a form that is authorized has a want", "the call that a report names authorizes nothing", "the words of a form that is never authorized need a row in SITES.md". |
| W20 | There is no such report when the method may run another way. The package validates the same type anywhere. Or it names a method of the form that is given the request, `Authorize` included, or validates a form that isn't known, as `r.ValidateInto(form)` does for an `any` and `r.Validate[T]()` for a type parameter, or takes `ValidateInto` or one like it as a value. `r.Validate[Post]` as a value validates a `Post` alone. Or it names a type, a function, a field, or a variable that holds an interface with an `Authorize` method that is given the request, for the form may be in it. That is told from the types within four steps, for the whole package, so one such name makes each form of the package silent. Nor is there a report in a middleware, after which the handler may validate the form, or in a test. A method that another package finds in an `any` that it is given isn't seen, so a form that is authorized in that way alone has a report. | Test | `unasked/unsure.go`, the packages of `unasked/through`, one for each way into the interface, and `unasked/unasked_test.go`. Controls "a method that the package calls never runs", "the validation of another form authorizes this one", "a function that takes any value authorizes it", "a form that a middleware reads is never authorized", "a form that a test binds is reported", "a form that the package validates elsewhere is never authorized", "a method of a form that is given no request may authorize it", "a form in an interface is never authorized", "a method that validates later validates nothing", "a method that validates one form later validates any", "a method that validates one form later validates none", "a method that validates a form of any type later validates one", "a function that validates any value validates none", "a function that validates a form of any type validates one", "a function that takes several forms authorizes none", "a function takes no form that it authorizes", "a function gives no form that it authorizes", "a struct holds no form that is authorized". |
| W21 | A report on an assertion or a comparison of a session value means that it never holds, in the request that puts the value and in each later one. `Put`, `Flash`, `Now`, and `FlashInput` keep what `json.Unmarshal` gives an `any` (`jsonCopy`, `session/session.go:228`), and a stored session is read from JSON (`:80`). So the type of the value is `string`, `float64`, `bool`, `[]any`, or `map[string]any`, or it is nil. Go asserts and compares the exact type. There is no report for an interface, since a comparison with one holds when both are nil, or for a list or a map of a type parameter, which may be `any`. The words are ours, since the assertion gives a zero value, or panics without saying why. They name `Value` as the fix only when JSON keeps every part of the type: `Value` decodes the JSON into it (`:161`). A number above 2^53 loses digits, which the page says. A type of which `json.Marshal` refuses each value (Y2), such as a func, a chan, a `time.Duration`, or a struct without exported fields, never gets into a session, since `Put` panics (`:231`). The read is wrong all the same, and its report says that, without a fix. | Oracle | `TestASessionHoldsOnlyWhatJSONGives` puts the value of each case of `remembered/remembered.go` in a session, and reads it there and in the one of the next request. The cases without a want have the fix of each type. Controls "a session value that never holds has no want", "a session value that holds has a want". |
| W22 | The analyzer reads `Get` and the first result of `OldInput`, in place or through a variable that starts with it, that nothing changes, and that has no other assertion and no type switch. With several, the code tries one type after another. | Test | `remembered/remembered.go`, with `unsure` (analysistest only). Controls "the old input of a session isn't read", "a function in a variable reads a session", "a type switch on a session value is an assertion", "only == compares a session value", "a session value is compared on the left alone", "each of several assertions on a session value is reported", "a variable keeps its session value", "a field that is assigned a session value is a variable", "the first of several values that are defined is read", "a session gives back no string", "a session gives back no number", "a session gives back no bool", "a session gives back no nil", "a session gives back any list", "a type parameter is no type that a session gives back", "a session gives back a map with any key", "a session gives back a map of any type", "a session value is never an interface", "Value reads the old input", "a method expression names the session", "Value gives back what only writes itself", "Value gives back a type that JSON refuses", "a read of a type that JSON refuses has no report", "a type that writes itself comes back as its fields", "Value gives back a map with any key", "Value gives back an unexported field", "Value gives back an embedded field", "Value gives back a field that JSON leaves out", "Value gives back each field", "Value gives back no type that holds itself", "a list of bytes comes back as a list", "a type is named with its own package". |
| W23 | A report of `webresponse` means that the response of this `web.Fail` is a 500 whose error is the framework's, `web: Fail needs an error, but it was given nil` (`web/error.go:90-93`), reported without its `web: ` prefix: the argument is nil, or a comparison with nil on every way to the call has found it so. A call in a test, or one that `go` or `defer` makes, has no report. | Oracle | `failnil/failnil.go`, run by `TestFailIsGivenNilExactlyWhereItIsReported`, with `unsure` (analysistest only). Controls "web.Fail of a value that isn't found nil is reported", "a comparison on one of two ways finds nil", "the other side of a comparison finds nil", "a comparison of another value finds nil", "a comparison of two values finds nil", "web.Fail in a test is reported". |
| W24 | A report of `webresponse` on a status means that the response is a 500: the status is a constant outside 400 to 599, which `statusSource` drops (`web/error.go:306-319`). It is the status of `web.Abort`, `web.Abortf`, or `web.Errorf`, or what a `StatusCode` method returns and does nothing before, of an error type without a `Respond` method (`web/error.go:473-480`), in a package that imports `web`. A returned 0, and a call or a method in a test, have no report. The `Errors.Render` of an application runs before the status is read (`:467`) and can answer otherwise, and the analyzer doesn't see it: the page of the docs says so. The report gives a fix for a status that is no 2xx or 3xx, and for `web.Abort` and `web.Abortf` of a 2xx or of a redirect, whose place a `*web.Response` can take. | Oracle | `status/status.go`, whose cases `TestAStatusIsA500ExactlyWhereItIsReported` runs, with `unsure.go` and `client` (analysistest only). Controls "a status of 4xx is reported", "a status of 600 is kept", "a StatusCode of 0 is reported", "an error that renders itself is reported", "a StatusCode of a type that is no error is reported", "a StatusCode of a package without web is reported", "a status in a test is reported", "a redirect isn't told to use web.Redirect", "a redirect of any status is a 302", "a status of 2xx is told to be from 400 to 599", "an error of a status of 2xx or 3xx is told what to use". |
| W25 | A report of `webform` on a `Rules` method means that the call never runs it. `BindInto` goes to `check` with `validate` false, which gathers the values that don't fit their types and calls no validator (`web/bind.go:103`, `web/validate.go:809`), and `JSONInto` to `encoding/json/v2` (`web/body.go:120`). The method is one that validation calls, with either signature, and each walk of `Validate` comes to its end on the form: `Accepted` is false also where a walk stops without a report, as on an embedded struct that isn't exported and has a `Rules` method, which `Validate` panics on (`validation/structs.go:518`). A form with an `Authorize` method gets the report of W19 alone. | Oracle | `unrun/unrun.go`, and `unrun/validated/validated.go`, which has its forms and follows its reports, and the program `unrun/publisher`. Controls "a form with rules that is only bound is validated", "a form without rules is validated", "a form that Validate panics on in words of no analyzer is reported". |
| W26 | There is no such report when the rules may run another way, in the package or in one that it imports, for a type that only the package can use. A type that another package can use, since it is of one or an exported name leads to it, by the exported methods of a type too, is reported in package `main` alone, whose facts hold what all packages of the program do, when one makes an application. What only a test imports is no part of it. The rules may run when a package validates the type, one that it is in, or one in it, gives it to `validation.Validate`, or names its `Rules` method. Or a package may validate any form: it validates one of type `any` or of a type parameter, takes such a method as a value, names a `validation.Validator`, or names a value that holds an interface with a `Rules` method. Or the form leaves the call: it isn't thrown away or in a variable of the function that only its fields are read of. A middleware, a test, and a call of another module are left alone. As I2 says, a report assumes that the run reaches the call, and that no other program validates the form. | Test | `unrun/unrun.go` (`Silent`), `unrun/byhand`, `unrun/publisher`, and `TestWholePrograms` of `internal/web/unasked`, which gives a package the facts of its direct imports alone, as `go vet` does. Controls "a form that is given to a function is never validated", "a form that the package checks by hand is never validated", "a validator checks no form", "a form in an interface with rules is never validated", "a form that the package calls the rules of is never validated", "a form that another package validates is reported", "a form whose part is validated is reported", "a form inside one that is validated is reported", "a package that validates any form counts only for itself", "a type that an exported name leads to is for its package alone", "a form that a method gives is for its package alone", "a package that validates an unnamed form tells nothing", "a program without an application is reported", "a call that two imports know of is two", "a call of another module is reported". |
| W27 | A report of `webform` on a `validate` or `binding` tag means that the call checks nothing that the tag says: the call validates, it is given no rules, and no `Rules` method is in the method set of the form, so validation checks what the input's types say and the rules of the forms inside it. The fix is a `Rules` method, or for a type that is declared in a function, which can't have one, a rule in the call that takes one, or a declaration outside the function. A report on a `form` or `query` tag means that input fills the field by another name than the tag's: the field has no name in its `json` tag, so its own name is the key (`internal/dot/struct.go:17-36`), and the binder looks that key up as it is (`web/bind.go:628`). | Oracle | `untagged/untagged.go`, and `untagged/fixed/fixed.go`. Controls "a validate tag beside rules of the call is reported", "a tag of a form with a Rules method is reported", "a form tag of a field with a json name is reported", "a name in a form tag is never checked", "a type of a function is given a method". |
| W28 | There is no such report when something may read the tag: the package that makes the call, or that of the form, imports `reflect` or a library that validates or binds by tags, or the form isn't thrown away or in a variable of the function that only its fields are read of. An embedded or unexported field, a field tagged `json:"-"`, a tag that asks for nothing, such as `omitempty`, and a test are left alone. As I2 says, a report assumes that the run reaches the call, and that no package that the call's package doesn't import reads the tags of the type. | Test | `untagged/untagged.go` (`Silent`), `untagged/reflected`. Controls "a package that reads tags is reported", "a form that goes to a function has its tags reported", "a tag that asks for nothing is reported". |
| W29 | A report of `webresponse` on a `web.Fail` in a transaction means that the response doesn't roll the transaction back: `complete` rolls back for an error or a panic of the function alone (`db/tx.go:77-92`), and the function returns a nil error there. So `complete` commits. SQLite and MySQL keep what was written. PostgreSQL, without `db.Config.StatementSavepoints`, has aborted the transaction with the failed statement, and `pgx` answers the commit with `commit unexpectedly resulted in rollback` (`tx.go:237`, v5.12.0), which the call returns with a zero value (`db/tx.go:166-179`), so nothing is kept and the response is lost. With `StatementSavepoints`, PostgreSQL commits what was written, as SQLite does (`db/db.go:199-205`). The words are true of each. It wrote before: a statement of the function, one that runs each time, is a write with the function's context, so on the transaction (`db/tx.go:149-163`). | Oracle | `committed/committed.go`, on SQLite. Controls "a failed response without an earlier write is reported", "a write outside the transaction counts", "a query on another connection counts". |
| W30 | There is no such report when the failure may be meant to be recorded, a write may not be in the transaction, or a transaction around it may roll back: it starts with a `*web.Request`, and any other context may be that of one. The response stands for the error of a later write with the context, in `if err != nil` that does nothing else. The context is never assigned or taken by address. A method counts only on a chain from `db.Table` or `model.Query` without `On`. A test is left alone. As I2 says, a report assumes that the run reaches the call. | Test | `committed/committed.go` (`Silent`). Controls "a failure of anything is a failure of a write", "a branch that does more than answer is reported", "a context that is assigned is the transaction's", "a transaction in another one is reported". |
| W31 | A report of `rawinput` means that a visitor's text gets out of its place: the database reads it as SQL, `sh` runs a command in it, a browser gets a script in it as HTML, or `web.File` sends a file outside of the folder. The functions take the text as it is and say nothing, so the words are ours. `takers` names those of raw SQL and of the shell, and a test holds it to the framework's source by the names of their parameters. `web.Redirect`, `inertia.Location`, and the texts of a migration aren't among them. | Oracle | `raw/holes/holes.go`, run by `TestATextOfARequestIsReadAsCode`, which sends each handler a text that works only outside of its place. Controls "a folder that isn't known exists", "a text that is in a query twice has two reports", "a method expression has no receiver among its arguments", "only Shell reads a line", "a program that is no shell reads a line", "a page that the function changes is reported", "a page of a function inside the handler is reported", "a page of another type is reported", "an email with a View sends its HTML", "a folder that has to exist leads out", "a function of raw SQL is missing", "a hole in a query has no want". |
| W32 | There is no report when anything that the function shows may have checked or changed the text, or when the text may be meant to be code. It may have been checked by a comparison but for one with `""`, by any function that is given the text or the request but for those that only send, log, or print it, and `fmt.Fprint` prints only to `os.Stdout` or `os.Stderr`, by a rule of the form but for `rule.Required`, `rule.Max`, and the like, by a method of the form, by the caller of a function that isn't a handler, or by a constraint of the route. It may be meant when the whole query or line is the visitor's, or when the input or the handler has a name such as `sql` or `Preview`. What a middleware checks, or a function that wraps the handler, of the same package too, isn't seen, and the page of the docs says so. | Test | `raw/unsure/unsure.go` (analysistest only), and `raw/safe/safe.go`, in which no text gets out of its place. Controls "a text with a rule such as rule.In is reported", "a text whose rules aren't known is reported", "a text of a form with a method of its own is reported", "a field of a type that reads itself is reported", "a comparison says nothing of a text", "a function that a text is given to says nothing of it", "view.Exists says nothing of a name", "a hash that a text is written to says nothing of it", "a hash in a field called Stdout is the output", "the bytes of a text say nothing of it", "an error that is only logged checks its text", "a text that reaches a call only when it is empty is reported", "a text that ends the function unless it is empty is reported", "a function that the package calls is a handler", "a handler that any function is given is the framework's", "a request that a function may have checked is read", "the parameters of a checked signature are reported", "a method of a request that a variable holds reads nothing", "a query string in a variable is only read by Get", "an input whose name isn't known is another one", "a header that a proxy sets is the visitor's", "a text that isn't the only one of its variable is reported", "any condition is the one of a fallback", "a text that is added before a return is used after it", "a text that a clause adds before it ends the program is used after it", "a text that a select adds before it panics is used after it", "a text of one clause of a switch is used in another", "a query that is the visitor's as a whole is reported", "a query that is explained is reported", "an input that is called sql is reported", "a handler that is called Preview is reported", "a raw text in a test is reported", "a header is a hole in a page", "the path of a signed URL is reported", "a file manager is reported". |
| W33 | The fix that a report of `rawinput` names closes the hole, and gives the same rows as before for an ordinary text. A value without quotes is told to be converted when it is a number, since SQLite orders each text after each number in `count(*) > ?`. A text that is all of a list after `in` is told to go through `db.In`. A `?` is named alone only where a value stands: for a text in quotes after a comparison, a `(`, or a `,`, whose quotes go too, or for one after a comparison that ends there. Anywhere else, and after a part that isn't known, the report names a `switch` as well. `ExecContext` and the methods beside it don't rewrite a `?`, and `Unprepared` and `PrepareContext` take no values, so they have other words, or none. A line has a fix only when it is one program of those in `plain`, which take their arguments for data, with no option for code, whose name and other parts are known, and that sets no variable first. | Oracle | `raw/safe/safe.go`, whose handlers have the fixes, run by `TestATextOfARequestIsReadAsCode`, and by `TestTheFixOfATextAnswersAsBefore`, which compares their rows with those of the cases that they fix. Controls "a part that isn't known opens no quote", "a part that isn't known starts no program", "a text in quotes is given a ? of its own", "a ? takes the place of any text", "an arrow of JSON is a comparison", "a number is told to be a text of its own", "a value that may be a number is told to be a text", "a list isn't told to be given to db.In", "a part of a list is told to be all of it", "ExecContext is told to take db.In", "ExecContext takes a ? on every database", "Unprepared takes a value", "a line that needs a shell is told to use Run", "a line for another shell is told to use Run", "an option that takes code is told to take a text", "an option for code behind another one is told to take a text", "a program that reads code is told to take a text", "a line that sets a variable is told to use Run", "a text in the name of a program is told to be an argument", "StartShell is told to use Run", "the fix of a query is a hole", "the fix of a number compares a text", "the fix of a line is a hole". |

## J. Jobs and workflows

The queue area, `go.laravel.com/queue`. The `queuejob` analyzer reports a job that is dispatched and that the queue can't run (J1 to J3), and an optional method of a job that the queue never calls (J4 to J6), and a listed job that stops the boot (J12, J13), a job that releases itself in its only try (J16, J17), and one that the application knows only in its other form (J18, J19). `define` (`queue/job.go:264`) finds the methods with reflect, in the method set of the exact type that it is given, so a value lacks those with a pointer receiver. `internal/queue/jobtype` reads them from that set too, `internal/queue/dispatch` finds the values, and `internal/queue/handle` and `internal/queue/optional` hold the two checks. The reports on a dispatch and on an optional method are in our words. The `workflow` analyzer does the same for the workflows of `go.laravel.com/workflow`, whose `define` (`workflow/workflow.go:219`) reads a type in the same way: `internal/queue/workflow` holds the check of what can't run (J7 to J10), and `internal/queue/optional` that of the optional methods (J11). `internal/queue/boot` holds the check of the lists of both, and `internal/queue/repeat` that of the names that a run of a workflow reaches twice (J14, J15). `internal/queue/release` holds the check of releases, and `internal/queue/known` that of the forms, for workflows too. The reports on a list, on a name, and on a form are in the framework's words. Fixture paths are under `testdata/queue/`. There is no Lean model: each check of a type is a lookup in its method set, and that of names compares constants in the statements of one block, which the oracle runs.

| id | statement | status | evidence |
| --- | --- | --- | --- |
| J1 | A report on a dispatched value means that every dispatch of its type fails: the type has no method `Handle(ctx context.Context) error`. The framework says one of three things, by what `laravel.Options.Jobs` has. A type that isn't there is unknown to each dispatch (`queue/queue.go:652`), one that is there stops the boot (`queue/job.go:296`, `:335`), and a callback that is there is refused by each dispatch (`queue/queue.go:607`). The words are ours, since no one of these is true of all. They say why the type can't run: a pointer receiver, a wrong signature, a callback, a slice where one job goes, a slice whose type has a name where jobs go, or no such method. The fix of a pointer receiver is a value receiver, or a pointer, but for the job of `laravel.ListenQueued`: the boot reads its methods on a nil pointer (`laravel/listen.go:180`), and panics when one of a value receiver is called (`TestAPointerIsNoFixForAListenersJob`). | Oracle | `TestADispatchWithoutAHandleMethodFails` runs each case of `handle/handle.go` that has a want on an application without the type and on one with it, and both must fail with an error of that type. A case without a want must run. Controls "a dispatch that fails has no want", "a job that runs has a want", "a listener that boots has a want", "a job has the methods of its pointer", "a Handle method with a type parameter makes a job", "a Handle method of any signature makes a job", "an alias of context.Context is another type to a job", "a callback may take a batch without its pointer", "a Handle method with the wrong signature is none", "a Handle method of the pointer is none", "a pointer's Handle method may have any signature", "a dispatched callback is no callback", "a callback has a Then, Catch, or Finally of any signature", "a callback can't take the batch", "a dispatched slice has no words of its own", "a queued listener's job may be a pointer", "a slice of a named type is a job without a Handle method", "a slice of anything holds jobs", "a list of any holds no jobs", "Dispatch takes a slice as the jobs in it". |
| J2 | The analyzer reads each exported function and method of `queue`, `schedule`, and `laravel` that takes a job, but for `(*queue.Queue).Attempt`, which runs one in a test, and takes a slice as the jobs in it where the framework does (`flattenJobs`, `queue/queue.go:436`). It reads the job type of `laravel.ListenQueued`, whose listener dispatches one for each event. The callbacks of a batch and a chain aren't jobs, so the functions that take them aren't read. `(*schedule.Schedule).Job` is read on a parameter only, since a schedule that a test makes may dispatch its jobs in any way. | Oracle | `TestTakersAreTheFrameworks` finds the functions in the framework's source. `handle/handle.go` has a case of each. Controls "a function that takes jobs isn't read", "a slice given to Dispatch is the jobs in it", "a slice given to Bulk is a job", "a slice in a slice given to Bulk is a job", "the jobs of a list of any aren't read", "a job of a list with an index is none", "each job of a slice of one type is reported", "a test's own schedule dispatches to the queue", "a schedule in a variable is a parameter", "a schedule that a call returns is a parameter", "a queued listener's job isn't read", "a queued listener's event is its job", "a method expression's receiver is a job". |
| J3 | There is no report on a value whose type isn't known where it is given, or that isn't meant as a job: one in an interface or of a type parameter, nil, one of a call that gives all the arguments, a chain or a batch, one whose words name a type whose text isn't known (G4), and one given through a variable or to another type's method of the same name. | Test | `handle/unsure.go`. Controls "one call that gives the arguments of a dispatch has several", "a job in an interface is known", "nil is a job that is known", "a chain in a batch is a job", "a batch in a chain is a job", "a dispatch whose words aren't known is reported". |
| J4 | A report on an optional method means that the framework never calls it on a value of that type: `JobOptions`, `Middleware`, `Failed`, `JobName`, `UniqueID`, or `DebounceID`, which only the type's pointer has. `define` and `encode` look each up in the value or in its type, and the framework says nothing when it isn't there. The words are ours: what the framework does without the method, and the fix. A method that the type's pointer gets from a value that the type embeds counts too, and a method of the type itself hides an embedded one. | Oracle | `TestAMethodWithAPointerReceiverIsNeverCalled` runs each case of `optional/optional.go`, whose methods note their calls. The framework must call each optional method that the type or its pointer has, but for those that a want names. Controls "a method that the framework calls has a want", "a method that is never called has no want", "a method that a value has is only its pointer's", "a list of middleware is one middleware", "a job method that gives a string gives anything", "the Failed method isn't an optional one". |
| J5 | There is no report on an optional method when the fix wouldn't make the framework call it: on one with another signature than the framework's, which would stop the boot with a value receiver, or is J20's, and on a `UniqueID` or a `DebounceID` that the job's options are known not to ask for (`queue/queue.go:617-629`): its value has no `JobOptions`, or one that returns a literal without `Unique` and `UniqueFor`, or without `DebounceFor`. Only a method of the same package whose first statement returns a literal, or nothing, is read. With any other, the report still holds that the queue never calls the ID method, but the options may not ask for it. Nor is there on a job that can't run (J1), or on words that aren't known (G4). | Test | `optional/unsure.go`. Controls "an optional method may have any signature", "a job without options has an ID", "options without a field for an ID ask for it", "options with a field for an ID ask for none", "options that aren't a literal ask for no ID", "a method without statements returns something", "options that the framework doesn't call may ask for an ID", "the options of a generic job aren't found", "a return without a value gives unknown options", "a job that can't run has a method that is never called", "a method whose job's words aren't known is reported". |
| J6 | An optional method has one report in a package for each type, at the first value of it. The value may be dispatched, or only listed, in a literal of `laravel.Options.Jobs` or by `(*laravel.Registrar).Jobs`. A listed value that can't run has the reports of J12 instead. | Oracle | `optional/optional.go` (`Lists`), `optional/unsure.go` (analysistest only). Controls "a method that is never called is reported at each job", "any struct with Jobs lists jobs", "any list of laravel.Options lists jobs", "a job of laravel.Options is dispatched", "a package's listed job is dispatched", "a listed job that can't run is reported as a dispatch". |
| J7 | A report on a listed workflow is the error that stops the boot, without its `workflow: ` prefix (`workflow/workflow.go:153`): the first that `define` returns for it. The workflow is nil (`:221`), its type has no method `Handle` (`:237`), or one that doesn't take a `*workflow.Run` alone and return an error, or a value and an error (`:246`), or a method `Failed` with another signature than a job's (`:253`). The methods are those of the exact type, as for a job, so a `Handle` with a pointer receiver isn't there on a value. An empty `WorkflowName` comes before all but the first (`:232`), and no analyzer reports it. The report then isn't the first error, but holds once the name is there, as each does of several mistakes in one call. | Oracle | `queue/listed.Lists` boots an application with each case of `arguments/arguments.go`. Controls "a listed workflow that stops the boot has no want", "a listed workflow that boots has a want", "a nil in a list of workflows has no report", "a nil workflow has a type", "a listed workflow has the words of a start", "a Handle method that isn't a workflow's is none", "a workflow may take anything", "a workflow has no output", "a workflow may have several outputs", "a workflow's last result may be anything", "a workflow's Failed method may have any signature", "a workflow without a Failed method has a wrong one". |
| J8 | A report on a started workflow means that every start of its type fails, for a reason of J7. A type that isn't in `laravel.Options.Workflows` is unknown to each start (`workflow/workflow.go:277`), before the run is saved, faked, or left to a transaction, and one that is there stops the boot. The words are ours, since neither error is true of both. They name a `Handle` with a pointer receiver, whose fix is a value receiver, or a pointer in the list and in each start. | Oracle | `TestAStartOfATypeThatIsNoWorkflowFails` runs each case of `started/started.go` that has a want on an application without the type, and boots one with it. Both must fail with an error of that type. A case without a want must start. Controls "a start that fails has no want", "a start that runs has a want", "a workflow's Handle method of the pointer is none". |
| J9 | The analyzer reads each exported function and method of `workflow` and `laravel` that takes a workflow, but for `(*workflow.Workflows).Save`, which saves a run that a test advances itself, and the list of a `laravel.Options` literal. It doesn't read `workflowtest.Start`, which starts a workflow in a test. | Oracle | `TestStartersAreTheFrameworks` finds the functions in the framework's source. `arguments/arguments.go` and `started/started.go` have a case of each. Controls "a function that starts workflows isn't read", "the key of a start is its workflow", "a package's listed workflow is started", "the jobs of laravel.Options are its workflows". |
| J10 | There is no report on a workflow whose type isn't known where it is given, as J3 says of a job, or on a list that is given with `...`, or in a variable that J13 doesn't read. Nor is there one on a job given to the queue, which is `queuejob`'s to report. A type has one `Handle`, so it is a job or a workflow and never both, and each analyzer reads the optional methods of its own only. | Test | `listed/unsure.go`, `started/unsure.go`, `uncalled/unsure.go`. In `handle/handle.go`, `queuejob` reports a workflow that is dispatched. Controls "a list given with ... is a workflow", "a workflow whose words aren't known is reported". |
| J11 | A report on an optional method of a workflow means what J4 says of a job's: the framework never calls `WorkflowName`, `WorkflowOptions`, or `Failed` on a value of the type, which only its pointer has with the signature that the framework takes. `define` asserts the first two on the value that is listed (`workflow/workflow.go:225`, `:228`), and looks `Failed` up in its type (`:250`). Each has one report in a package, at the first value of the type, listed or started. There is none on a type that can't run for its `Handle` (J7). | Oracle | `TestAMethodWithAPointerReceiverIsNeverCalled` runs each case of `uncalled/uncalled.go`, whose methods note their calls, with a `Handle` that fails so that `Failed` runs. `uncalled/unsure.go` (analysistest only). Controls "a workflow's method that the framework calls has a want", "a workflow's method that is never called has no want", "a workflow that can't run has a method that is never called", "a workflow's Failed method isn't an optional one", "a workflow's options are those of a job". |
| J12 | A report on a listed job is one of the errors that stop the boot, without its `queue: ` prefix (`queue/queue.go:163`). `define` (`queue/job.go:264`) returns every error of a type at once, and each has a report: the job is nil (`:266`), its `Handle`, `Failed`, `Then`, `Catch`, or `Finally` (`:296`), its `Middleware` (`:308`), or its `UniqueID` (`:316`) has another signature than the framework's, or its options make it both unique and debounced (`:199`). When no method has a wrong signature, the type may be no job and no callback (`:335`), or both (`:337`). The methods are those of the exact type, so a `Handle` with a pointer receiver isn't there on a value. A `DebounceID` with another signature stops nothing: the framework doesn't find it (`queue/queue.go:627`). An empty `JobName` and a `queue` tag that is refused, which no analyzer reports, come before the last two errors. Those then aren't among the first, but hold once the other is gone, as J7 says. The options are those of the literal that `JobOptions` returns in the package of the list, and count when they are the constant `true` or above zero. | Oracle | `TestAListedJobStopsTheBoot` boots an application with each case of `boot/boot.go`. The errors must be those that its wants match in full, and no other, and a case without a want must boot. Controls "a listed value whose words aren't known is reported", "a job's method may have any signature", "a job without an optional method has a wrong one", "a job's Middleware may have any signature", "a job's UniqueID may have any signature", "a job's Failed may have any signature", "a callback's Then may have any signature", "a callback's Catch may have any signature", "a callback's Finally may have any signature", "a type with a wrong method is said to be no job", "a listed callback is no callback", "a job may be a callback too", "Unique makes no job unique", "UniqueFor makes no job unique", "a unique job is debounced", "a JobOptions of any type has the options", "an option that is false is set", "an option that is zero is set", "an option that isn't known is set", "a listed job that stops the boot has no want", "a listed job that boots has a want", "a nil workflow has a type". |
| J13 | The lists of J7 and J12 are the elements of a literal in `laravel.Options`, the arguments of a `laravel.Registrar`'s method, and those of a variable of a package that is given as the whole list, such as `jobs.All`, which `make:job` writes. The variable starts as a literal, and its package never assigns it or an element of it, or takes the address of either. What another package does to it isn't read (MR336). `internal/queue/boot` keeps the errors of such a list in a fact, so that another package that gives it has the reports, at the place where it is given. A job of `laravel.ListenQueued` is one of a list too (`laravel/listen.go:180`). It has the report of J1 when its `Handle` can't be called, and those of J12 only when it can, so one mistake has one report there. A type that is listed and dispatched has the report of J12 at the list and that of J1 at each dispatch, since a pointer has to go in both. A mistake in a method other than `Handle` has a report only at the list (MR335). There is none on a pointer that `laravel.ListenQueued` makes, since the boot calls `JobName` and `JobOptions` on a nil one, and may panic first. | Oracle | `boot/boot.go` and `arguments/arguments.go` have a list in a variable of their own package, and of `shared`. `boot/unsure.go`, `listed/unsure.go` (analysistest only). Controls "a list in a variable isn't read", "a list of another package isn't read", "a list that its package changes is the one that it starts as", "an element that is assigned changes no list", "an element whose address is taken changes no list", "a value in an interface in a list has a known type", "the jobs of a list in a variable are its workflows", "the workflows of a list in a variable are its jobs", "a list named with its package isn't read", "the job of a queued listener stops no boot", "a nil pointer of a queued listener has the errors of its type", "a queued listener's job that can't run has two reports". |
| J14 | A report on an operation of a workflow is the error that a run fails with when it gets there, without `the workflow ` and its name before it (`workflow/run.go:858`): `reach` (`:839`) was given the same kind and the same name before in this run. The run fails also when the code drops the error, since `endLocked` keeps it. `Step`, `Do`, and `Go` share one kind, `Sleep` and `SleepUntil` one, `WaitFor` and `WaitWithin` one, and the reads of an inbox one. The names are constants: a step's, that of the last `workflow.Named` of a sleep, a token's, and a token's with ` #1` for a read of an inbox that the same expression opens, which is always its first (`:811`). The first operation comes before the second in the same block, or both are one operation in a `for range` over a constant of 2 or more, or over a literal of two elements or more, that isn't a map. One mistake has one report, so one that repeats another in the same pass of a loop has none for the loop. | Oracle | `queue/repeated.Cases` runs a workflow with each case of `repeated/repeated.go`. The run must fail with the words of the want, or end without such an error. Controls "a step that Go starts has no name", "a SleepUntil has no name", "a WaitWithin waits for no token", "a Next reads no inbox", "the statements of a case aren't read", "the statements of a select aren't read", "a step repeated in a pass of a loop has two reports", "what an if does first isn't read", "the condition of an if isn't read", "a return in a function literal leaves the statements around it", "an error check leaves the statements around it", "a sleep and a step share their names", "a call with its type argument has no run", "a run that reaches a name twice has no want", "a run that completes has a want". |
| J15 | There is no report on an operation that a run may not reach twice. Between the two, or in the loop, nothing returns, breaks, continues, jumps, or panics, but in an error check without an `else`: `if err != nil { ... }` for a value of type `error`. So a second try after a first one that failed has none, nor two in exclusive branches, nor one in a loop that ends early. An operation counts only when its statement always runs it: not in a block or a function literal in the statement, or beside a logical operator. Nor is there a report when the run isn't a variable, or is another one, or when the name isn't a constant. A sleep without a name has a number of its own (`workflow/run.go:617`). | Oracle | The cases of `repeated/repeated.go` without a want. `repeated/unsure.go` (analysistest only). Controls "a step after a return is certain", "a loop that ends early runs twice", "a loop over 1 runs twice", "a loop over a list of one runs twice", "a loop over a map is certain to run twice", "a function literal runs where it is written", "an operand of an and always runs", "an operand of an or always runs", "the else of an error check never leaves", "a return doesn't leave", "a break doesn't leave", "a panic doesn't leave", "err == nil is an error check", "a check for one error is an error check", "a check for any value is an error check", "the first read of any inbox is of a token that is known", "a name that isn't a constant is empty", "two runs share their names", "any option names a sleep", "a sleep whose name is empty has a name". |
| J16 | A report on a release means that the queue never runs the job again: each run is a try, and one that ends in a release counts (`Attempts`, `queue/driver.go:96`). A worker fails a job before it runs when it has had more tries than `max(Tries, 1)` and its `RetryFor` is zero (`queue/worker.go:158`, `queue/job.go:161`), with the words of `:159`, which come only then. It reads both from the job's `JobOptions` (`queue/queue.go:661`), and no other setting changes them. The `sync` connection runs a job once, and drops the release (`queue/worker.go:594`). A job may run again when a person retries it with `queue:retry`, once it has failed. The words are ours, since the framework says nothing where the job asks. They name the job, since the fix is in its `JobOptions`, or is to add one, and not where the report is. The job has no `JobOptions`, or one that only returns a literal of its own package with no `Tries` above 1 and no `RetryFor`. The release is what `Handle` returns, in a job without middleware, or what its first middleware does. A method or a middleware has one report, for the first such job. | Oracle | `TestAReleaseIsTheEnd` runs a worker of a driver of its own on each case of `released/released.go`. One with a want releases itself once, and then fails with the words of `:159`. One without releases itself again. On `sync`, each of the first runs once, without an error. Controls "each job has a single try", "a release that two jobs share has two reports", "a job with three tries has one", "a job whose Tries is 1 has more", "a job with a RetryFor has a single try", "a middleware that is a literal isn't read", "a middleware that a call gives isn't read", "a function that gives a middleware is one", "a second release is the first", "a deferred function changes an error without a name", "an error with a name changes by itself", "a job without a JobOptions method is told to change it", "the fix for a generic job is in its instance", "the fix for a pointer to a generic job names a value", "a job in a variable's list isn't read for its release", "a release that ends the job has no want", "a release that the job survives has a want", "the words of a release need a row in SITES.md". |
| J17 | There is no report on a release when the job may run again, or when its package doesn't show that it can't: when `JobOptions` isn't such a literal, or a field of it isn't a constant, when it has another signature, or when only the pointer has it, which J4 reports. A `RetryFor` below zero sets no limit. A middleware gets the error of what it wraps, and may run it again, so `Handle` has none beside one, nor has a middleware after the first. A `Middleware` with another signature stops the boot (J12). A release in a file of a test has none, since a test may want to see it. Nor is there one when a deferred function may change the error, which needs a name, when no value of the type is given to the queue or listed in the package, or on words that aren't known (G4). | Oracle | The cases of `released/released.go` without a want. `released/unsure.go` (analysistest only). Controls "a type that is no job releases itself", "a release of a job whose words aren't known is reported", "options that only a pointer has are none", "a release in a test is reported", "a Middleware of any type is the framework's", "options that aren't a literal are read", "a JobOptions of any type sets the tries", "a Tries that isn't a constant is one", "a RetryFor below zero is none", "a RetryFor that isn't a constant is none", "a release that a middleware gets is certain", "a middleware that only a pointer has is none", "the last middleware is the first", "a function in a method releases the job", "any error that a function gives is a release", "a deferred function changes no error". |
| J18 | A report on a job or a workflow in the wrong form is the error that each dispatch or start of it returns, without its `queue: ` or `workflow: ` prefix (`queue/queue.go:652`, `workflow/workflow.go:277`): the application finds a type by its `reflect.Type`, a list has its other form, a value for a pointer or the other way round, and no list is known to have it. No list of that application can have it: both forms have one name, and the boot refuses two types of one name (`queue/queue.go:165`, `workflow/workflow.go:157`). So a list that isn't read doesn't matter. The callbacks of a batch or a chain are found in the same way (`queue/queue.go:637`). A list is one of J13, with the types of a list in a variable from a fact. What a package lists and gives is a fact too, with that of all its imports. A package that gives an application a list has the reports: at its own dispatches, and at the list for those of the packages that it imports. A hint in parentheses follows the framework's words, since the type that they say to add stops the boot beside the one that is there: it names the listed form, says to dispatch, start, or give that, and has the places of another package, at most three. A listed value of the wrong form has no report for an optional method (J4, J11), which would be of the same mistake. A package that only a test imports is no part of the program, so what it lists and gives doesn't count. | Oracle | `TestAnApplicationKnowsOneForm` runs each case of `unknown/unknown.go` and `unstarted/unstarted.go`. One with a want must fail with its words, whole but for the hint, and an application that lists both forms must not boot. `TestTheListHasTheDispatchesOfItsImports` does so for the dispatches of `unknown/sender` and `unstarted/starter`, whose wants are in `unknown/listing` and `unstarted/roster`, with their places. `TestFactHasTheDispatchesOfIndirectImports`. Controls "what a package dispatches isn't a fact", "a package has only its own dispatches and those of its imports", "a listed form of a mistake has a report too", "a listed workflow of a mistake has a report too", "a callback that the application doesn't know isn't read", "a callback that is no job is known", "the types of a list in a variable aren't read", "a dispatch beside its list isn't read", "two dispatches of another package have two reports", "two dispatches on a line have two places", "a type and its pointer have one name", "a dispatch in a form that isn't known has no want", "a dispatch in a known form has a want", "a report at a list has another place than the dispatch", "the hint at a report needs a row in SITES.md", "a callback is dispatched", "a list that has a pointer has a value", "a report has each place", "one place is a list of places". Control "what only a test imports lists a job". |
| J19 | There is no report on a value whose form an application may know: when a list of the package or of one that it imports has it, a test's or that of `laravel.ListenQueued` included, since the two may be for two applications, or when only the pointer has a `JobName` or a `WorkflowName`, so that the two have two names. Nor is there one on what a test lists or gives, on a type with type arguments or of a function, or on one that can't run as a value (J1, J8), whose dispatch has a report of its own. The two forms are for one application unless the program has several, one of which isn't seen from the package (MR374). | Test | `unknown/unsure.go`, `unknown/unknown_test.go`, `unknown/sender`, `handle/unsure.go`, `unstarted/unstarted.go`. Controls "a dispatched callback has two reports", "a dispatch that can't run has two reports", "a type whose pointer has another name has one form", "a workflow's name is a job's", "a test lists the application's jobs", "a test dispatches the application's jobs", "the job of a queued listener is in no list", "a form that a list has isn't known", "a form that another package lists isn't known", "a generic type has one name", "a type of a function has a name". |
| J20 | A report on an optional method with another signature means that the framework never calls it, whatever the program does with the type: a job's `JobOptions` (`queue/job.go:273`, `:369`) or `DebounceID` (`queue/queue.go:627`), or a workflow's `WorkflowOptions` (`workflow/workflow.go:228`). Each is asserted to an interface with the framework's signature, and the framework says nothing when that fails. So the report is where the method is declared, in the package that declares a type with a usable `Handle`, and needs no dispatch. A method that several types embed has one. The options have to be those of the framework in the signature: a parameter or a result of `queue.Options` or `workflow.Options`, or a pointer to one or a list of them. A `DebounceID` counts with any signature, when the options may ask for it (J5). The fix is the framework's signature, and a value receiver too when a value of the type can run and lacks the method, since J4 would hold after it. | Oracle | `TestAMethodWithAnotherSignatureIsNeverCalled` runs each job of `jobsignature/jobsignature.go` and each workflow of `flowsignature/flowsignature.go`, whose methods note their calls. Controls "a JobOptions that takes the options has a purpose of its own", "a JobOptions that gives a workflow's options has a purpose of its own", "a pointer to the options is another type", "a DebounceID that gives a number has a purpose of its own", "a method that two jobs embed is reported twice", "a method with two mistakes keeps its pointer receiver", "the job of a pointer needs a value receiver", "another name of a job is another job", "the method of a generic job is another type's", "a workflow's options of another signature have a purpose of their own", "a job's options that are never read have no want", "a workflow's options that are read have a want". |
| J21 | There is no report on such a method when it may be meant for something else: when its package calls it, or the same method of an interface, when it neither takes nor gives the framework's options, when its type is no job and no workflow, or when the method is another package's. A test's call doesn't count, one in another package isn't seen, and a type of a test is no reason to report code outside the tests. A `Middleware`, a `Failed`, or a `UniqueID` stops the boot instead (J12). A `JobName` and a `WorkflowName` are left out, since the word may be the application's (MR268, MR341). | Test | `jobsignature/unsure.go`, `jobsignature/jobsignature_test.go`, `flowsignature/unsure.go`. Controls "a JobOptions that gives anything is meant for the framework", "a test's job names a report outside the tests", "a test's job has no report", "a job's method of another package is read", "an ID of another signature is one that the options ask for", "a job's method that the package calls itself is reported", "a type that is no job has options". |
| J22 | A report on a callback of a chain means that the chain never runs it: its type has no method `Catch`, and `callbackMethod.call` returns nil for one that isn't there (`queue/job.go:356`). The dispatch checks only that the application knows the type (`queue/queue.go:637`), so a job that is given to `Catch` passes. The words are ours. A report on a callback of a batch is the error of each dispatch, without its `queue: ` prefix (`queue/batch.go:258`), or the application doesn't know the type (J18). The fix for a job is a type of its own, since a job with a `Catch` stops the boot (`queue/job.go:337`), for a method of the pointer what J1 says, and for another callback to declare the method. | Oracle | `TestAChainNeverRunsACallbackWithoutACatch` runs each chain of `uncaught/uncaught.go`, whose job fails, and `queue/callback.Cases` each batch of `callback/callback.go`. Controls "a job given to a chain's Catch only lacks the method", "a callback with the method of its place is reported", "a chain fails for a callback that a batch refuses", "a batch says twice that its callback has no method", "a callback isn't told where it is given", "a callback that a chain never runs has no want", "a callback that a chain runs has a want", "a batch that is refused has no want", "the words of a chain's callback need a row in SITES.md". |
| J23 | There is no report on a callback that can't be one or a job, which stops the boot or isn't known, on one whose type isn't known where it is given, on one whose pointer has the method with another signature, which is two mistakes, on one that J18 reports at the same place, whose error comes first, or on words that aren't known (G4). A generic callback, and one of a function, have a report without a fix, since the type that the call names can't declare a method. | Test | `callback/unsure.go`, `uncaught/uncaught.go` (`Boxed`). Controls "a value that is no callback lacks a method", "a callback's pointer has a method of any signature", "a generic callback is told to declare a method", "a chain's callback whose words aren't known is reported", "a batch's callback whose words aren't known is reported", "a callback in the form that isn't listed has two reports". |
| J24 | A report on a sleep or a token of a workflow is the error that a run fails with when it gets there (`workflow/run.go:613`, `:690`): `Go` has raised the count of the outstanding tasks (`:543`), and only `Wait` lowers it. The run fails also when the code drops the error, and for `NewToken`, which gives none, since `endLocked` keeps it. The task starts in a statement before the operation, in the same block or in one around it, and nothing between the two names its variable, so nothing has waited for it. A task without a variable is never waited for. The words begin with the name of the workflow, which is its type's (`workflow/workflow.go:263`), with `main` for the path of a command, or the constant that its `WorkflowName` returns. | Oracle | `queue/concurrent.Cases` runs each workflow of `concurrent/concurrent.go`. `concurrent/worker` (analysistest only). Controls "a sleep beside two tasks has two reports", "a workflow with a name of its own has that of its type", "a workflow of a command has the path of its package", "the statements of a case start no task", "the statements of a select start no task", "a task with its type argument has no run", "a run that sleeps beside a task has no want", "a run that waits for its task has a want". |
| J25 | There is no report when something may have waited for the task: when its variable is named between the two, in a loop around the operation, or in the operation's arguments, or was there before the task, so that a function may hold it. Nor is there one on an operation in a function literal, a `go`, or a `defer`, after a label, which a `goto` may get to, or on a sleep with an option, which may name it, also one from a call that gives all the arguments. Nor is there when the run is another variable, when the name of the workflow isn't known, as for a type that another one of the package embeds, or outside `Handle`, whose helpers don't tell which workflow runs them. | Oracle | The cases of `concurrent/concurrent.go` without a want. `concurrent/unsure.go` (analysistest only). Controls "a sleep with an option has no name", "a task that was waited for is outstanding", "a loop waits for no task in the pass before", "a function that is called at once waits for no task", "a function literal sleeps where it is written", "a deferred sleep runs where it is written", "a goto starts the task that it jumps over", "the time of a sleep waits for no task", "another variable holds the same run", "a workflow has the name that only its pointer gives", "a job sleeps as a workflow does", "any method of a workflow is its Handle", "a variable from before holds no task", "a task beside another value is read", "any operation of a run starts a task", "a call that gives a sleep its arguments gives no name", "a workflow has the name of the type that it embeds". |
| J31 | A report on a `Backoff` or a `MaxErrors` means that the option changes nothing for a job with the options that the method returns there. They have no `Tries` above 1 and no `RetryFor`, as in J16. On the first error, `outOfRetries` (`queue/worker.go:259`) is true whatever `MaxErrors` says, and the worker reads the wait only when it isn't (`:221`). `withinRetryFor` reads it too, but only for a `RetryFor` above zero (`queue/attempt.go:283`). A release has a delay of its own. A worker reads the options once in each run, from the job, so another `return` of the method doesn't matter. A method that a report on a release (J16) says to change has none of its own, since the fix is the same. | Oracle | `TestAJobWithASingleTryIgnoresTheseOptions` runs a worker on each case of `unread/unread.go`, which fails. One with a want runs once, and one without again. Controls "options that a single try ignores have no want", "options that a job reads have a want". |
| J32 | There is no report on a literal that isn't what a `JobOptions` method returns, on one with a `Tries` or a `RetryFor` that isn't constant, on a `Backoff` that is `nil` or empty, on a `MaxErrors` of 1, or on a method that its package calls itself, which may add the tries, as for a type that embeds the job. Nor is there in a test. | Test | `unread/unsure.go` and `unread/unread_test.go`. Controls "the options of a test's job are reported", "options that the package changes itself are reported", "a JobOptions method may have two results", "a JobOptions method may return anything", "a function called JobOptions gives the options of a job", "any method gives the options of a job", "a function in JobOptions returns the options of the job", "each return of JobOptions has a value", "options in parentheses aren't read", "options of several tries are reported", "an empty Backoff is reported", "a nil Backoff is reported", "the literal of an empty Backoff is reported", "a MaxErrors of one is reported", "the options of a job that releases itself have a report of their own", "a MaxErrors that isn't constant is read". |
| J33 | A report on an operation of a run in a `go` statement, or in the function literal of `(*sync.WaitGroup).Go`, means that a run whose operation is to be tried or to end later is completed without it. The operation marks the run as suspended, and ends its goroutine alone (`workflow/run.go:890-898`). The next operation that `Handle` reaches ends `Handle` too (`:841-844`), and so does the `Wait` of a task that suspended (`:575-577`). The run is then taken up again, and is right. A `Handle` that returns completes the run, suspended or not (`workflow/advance.go:138-160`). So there is a report only in the `Handle` of a workflow, when every use of the run, and of its inboxes and tasks, is a call of its method, none of them deferred or in a function that anything may call, and `Handle` has none after the goroutine starts, or in a loop around it. There is none for a step that may have a single try, for a `Handle` with a `goto`, for one that its package calls, or on a method that the goroutine calls. A `Handle` that only another package calls isn't seen. The words are ours, since the framework says nothing. | Oracle | `TestAnOperationOfAGoStatementIsNotTriedAgain` runs each workflow of `testdata/queue/abandoned/abandoned.go`. Controls "a step on another goroutine suspends the run", "a step without a value on another goroutine suspends the run", "a sleep on another goroutine suspends the run", "a sleep until a time on another goroutine suspends the run", "a wait on another goroutine suspends the run", "a wait with a timeout on another goroutine suspends the run", "a read of an inbox on another goroutine suspends the run", "a read of an inbox with a timeout on another goroutine suspends the run", "a wait for a task on another goroutine suspends the run", "a literal in a goroutine runs on it", "an operation that go starts itself runs in Handle", "a WaitGroup runs its function in Handle", "a Handle that goes on with the run leaves an operation", "a loop never comes back to what is before", "a loop of Handle runs on another goroutine", "a deferred operation is reached where it stands", "a goto goes nowhere", "any label is a goto's", "a function that is given the run does nothing with it", "a type argument hides an operation", "a task in a list is dropped", "a task that is dropped may be anywhere", "an inbox beside another value is held alone", "an inbox in a variable of before is dropped", "a dropped task has a variable", "a call that gives a step its arguments has options", "a list of options is a call", "an option of a variable has a name", "a step with a backoff is tried once", "a step with a timeout is tried once", "a step that is tried once suspends the run", "a wait for a task that is tried once suspends the run", "a function that Handle calls runs on another goroutine", "any function starts a goroutine", "a function in a variable has a name", "a function in parentheses is no goroutine's", "a function named Handle is a method", "any method is a Handle", "any Handle is a workflow's", "a Handle that another calls ends the run". |
| J34 | A report on `DebounceFor` means that a dispatch removes the waiting one of the same type, whatever its record: without `DebounceID` the ID is the job's name (`queue/queue.go:626`), and `superseded` (`queue/debounce.go:70`) compares it. It is reported for a job whose one stored field is `ID`, ends in `ID`, or is tagged `queue:"model"`, and whose name has no word of `passing`: one of the dispatch, such as `TraceID`, a version, such as `BuildID`, or who asked, such as `ActorID`, or `UserID` without the tag. One wait for all is right for those. The name doesn't show what a job works on, as `RebuildSitemap{PostID}` may only log its post, so `Handle` must write that record: with `model.Save`, `Update`, `Increment`, `Decrement`, or `Delete` of the field's model or of what `model.Find`, or `First` or `Sole` on `WhereEq("id", j.PostID)`, loads, or with a query on that `WhereEq`. A dispatch that is removed then leaves a record without its write. There is no report when `Handle` calls anything but those, functions of `plain`, and methods that build a query or count its rows, holds a function, or changes the field or the variable of the record. | Oracle | `TestADebouncedJobWithoutItsIDRemovesAnother` runs a database queue with two records for each of seven reported jobs, one with a `DebounceID`, and `RebuildSitemap`, whose one run is for both, of `debounced`. Controls "a job with a DebounceID is reported", "a debounced job with two fields is reported", "a field that says who asked is the record", "a user's ID is the record", "a word in capitals is a part of the next", "the name of a field shows what a job works on", "a job that writes nothing works on its record", "a Handle that calls other code works on its record alone", "a Handle that loads many rows works on one", "a write of another record is one of the field's", "a query on another column finds the record", "a longer query finds the record", "a field that Handle changes is the record", "a record that Handle replaces is the field's". |
| J35 | A report on `auth.ID` or `ai.OwnerFromContext` in a job's `Handle` or `Failed` means that it gives no user: each run's context is made by `Config.Unit`, which takes the guard away (`queues.go:94`), on the sync connection and in `DispatchSync` too. It is silent when the method compares any text or `ai.Owner` with a value that may be empty, takes the length of a text, switches on one, or gives one to `cmp.Or`, since it may then ask whether the read is empty. It is silent too when the method assigns its context, the job has a `Middleware` method, or the package calls the method. | Oracle | `TestAJobHasNoUser` dispatches the jobs of `userless/userless.go` as a user who is logged in. Controls "a job that sets its context again has no user", "a middleware gives a job no user", "any context of a job has no user", "a read that is compared with nothing is reported", "a comparison with a text that isn't empty asks for an empty one", "the length of a text asks nothing", "cmp.Or asks nothing", "a switch asks nothing", "an ai.Owner is no value of a read". |
| J36 | A report on mail, a notification, an SMS, or an increment in a workflow's `Handle` means that a run does it again: each advance calls `Handle` from the top, and only the operations of the run are remembered (`workflow/run.go:42-52`). The call is a statement of `Handle` that every run which gets to a later `run.Sleep` of a positive constant, `run.WaitFor`, or `run.WaitWithin` of a positive constant goes through: before that one, no statement returns but for an error. A deferred call runs on the advance that suspends too, and so does one in a deferred function literal that no `return` comes before. An `if` around an error counts as such only when it returns that error, or what `fmt.Errorf` makes. What the call is given is the same each time: an increment of a query is built in the call and asks for no other column than `id`, with IDs that are constants or fields of the workflow that `Handle` doesn't change, one of a model is given a literal of such values, and the amount of both is such a value and no constant 0. A notification and its notifiables are such values too, or literals of them. An increment has a report only when no call stands between it and the wait, and when it isn't deferred, since a step may delete the row. Mail and an SMS need no more, since without a recipient or a text they return an error (`mail/mail.go:524`, `sms/channel.go:47`). There is no report for a wait in a `Handle` that calls `run.Inbox`, which may have the value, for a `Handle` that the package calls, or for one with a `goto`. | Oracle | `TestWorkOutsideAStepRunsAgain` runs each workflow of `replayed/replayed.go` to its end. Controls "a send before a sleep is once", "a sleep that a Handle returns is none", "a wait for no time suspends", "a wait after an inbox suspends", "a Handle that may end is read on", "a sleep of another value is that of the run", "a deferred send runs once", "a Handle with a goto is in order", "a deferred function sends nothing", "a deferred function that returns is read on", "an increment that asks for its count runs again", "a query of a variable has no condition", "a scope has no condition", "another query has no condition", "a column that a workflow is given is another", "a workflow that sends again has no want", "a workflow that sends once has a want". |
| J26 | A report on a chain or a batch is the error of the queue for it, without its `queue: ` prefix: that of `links` for a chain among the steps of another (`queue/chain.go:146`), also for what a running job adds, that of `build` for a batch that is a member of another, or a step of a chain that is (`queue/batch.go:234`), that of `continueChain` for a batch that a job adds to its own (`queue/worker.go:537`), and that of `definitionOf` for either as a job (`queue/queue.go:652`), which no list can have. `Dispatch` returns it. `Attempt.add` keeps it until `Handle` has returned (`queue/attempt.go:198`, `queue/worker.go:466`), so the job fails after its work is done. | Oracle | `enclosed/enclosed.go`: each of the `Cases` runs in a job of a batch, `Merge` in a batch with its tables, and each of the `Plans` when it is due. Controls "a chain in a batch holds a chain", "a chain that a job adds is a member of a batch", "a batch in a chain is in the batch around that", "a chain that is refused has no want", "a batch that is added to a batch has other words", "a scheduled chain has no want". |
| J27 | There is no report on a batch in a chain unless the chain is written out as a member of a batch, on a batch that a running job adds to its chain, since the job may be in no batch, on a slice, which may be empty, on a value of an interface type, or on one that is listed, which the boot refuses in other words (`queue/job.go:335`). A hint to give the jobs in place of the chain or the batch is there only for a call of `NewChain` or `NewBatch` itself: one that is changed after may have a queue, a delay, or callbacks, which its jobs alone lack. | Test | `enclosed/unsure.go`. Controls "a batch that is added to a chain is in a batch", "a job that adds a batch to its chain is in a batch", "a listed chain is dispatched", "a chain with settings is told to add its first job", "a chain with a queue of its own is its jobs", "a slice of batches holds one", "a chain that is dispatched on a queue is told to dispatch itself". |
| J28 | A report on `workflow.CurrentStep` is its panic (`workflow/run.go:435`): only the context that `attempt` makes for a step holds what it reads (`:338`), and a `*workflow.Run` is the context around it. The hint names the parameter of the function literal that the call is in, when that is the work of a step, and the name stands for the step's context there. | Oracle | `TestCurrentStepNeedsAStep` runs each case of `instep/instep.go`. Controls "the step of a context is a run's", "any function that gets a function runs a step", "the context of a step that is assigned is the step's", "the work of any call has a parameter", "a step that asks the run has no want". |
| J29 | A report on a tag `queue:"model"` of a workflow's field means that the framework never reads it: `modelsOf` (`queue/models.go:92`) is its only reader, and it is given jobs and callbacks. A workflow is stored with `json.Marshal` (Y8), and read back once in each advance, never from its row. | Oracle | `TestAWorkflowStoresTheWholeModel` changes the row of a user that each workflow and a job of `wholemodel/wholemodel.go` hold. Controls "each tag called queue is a model's", "a job with a model is a workflow", "the tag of a job's model does nothing". |

## O. Background work

The application area, `go.laravel.com` and its commands. The `backgroundctx` analyzer reports work that runs a query or an HTTP request with a context that is over by then: that of the request that started it, that of a transaction (O7, O9), or one that the function around it cancels (O10). The kernel cancels a request's context when its handler has answered (`web/kernel.go:173`), in a test client too, and `net/http` cancels it as well. The context of the work keeps the values and drops that end (`web/background.go:77`, `laravel/background.go:140`). `internal/app/work` finds the work and reads it, and `internal/app/ended` finds the functions that need a live context, with a fact for each function of the application. The reports on a request, and on a canceled context, are in our words, since the framework only logs the error. Fixture paths are under `testdata/app/`. There is no Lean model: each check is a lookup of a function's name and of where one argument comes from, and no report depends on another call.

| id | statement | status | evidence |
| --- | --- | --- | --- |
| O1 | A report means that the call fails with `context canceled` when the work runs after the response. It passes when it runs before, so the words say that the work may still run then. They name the framework's function that fails, the function of the application that calls it, and the context to use: that of the innermost function that has one, or the request with it when the call takes a request. | Oracle | `TestWorkWithTheRequestFailsAfterTheResponse` holds the work of each case of `background/background.go` until the response is sent. One with a want must then log that error, and one without must log none. Controls "work that fails after the response has no want", "work that passes after the response has a want", "a method is named without its type", "a report leaves out the application's function", "a context named _ can be used", "a context without a name has one", "a function that takes a request can be given a context", "a function in the work uses the work's context". |
| O2 | The work is a function literal, in the call or in a variable (O11), given to `(*web.Request).Background`, `laravel.Background`, or `cache.Flexible`. The last one runs it in the background only when it refreshes an old value (`cache/cache.go:425`), and at once when the cache has none, where the request is live. O8 adds `(*web.Request).AfterResponse`. `db.AfterCommit` runs its function before the response, so a request in it has no report, unless it is called in work that runs after the response. Nor has one in a function of `laravel.OnFinish`, where the route's timeout decides (MR400). | Oracle | The same test sends the request twice for a case of `Refreshes`, and the first must pass. `background/unsure.go` for the rest. Controls "laravel.Background runs no work", "a request's Background runs no work", "cache.Flexible runs no work", "a cache's Flexible runs no work", "a refresh that fails after the response has no want", "db.AfterCommit runs work after the response", "laravel.OnFinish runs work after the response", "a commit in the work comes before the response", "one call that gives the arguments of background work has several". |
| O3 | A function needs a live context when it is one of `db`, `model`, or `httpclient` that takes a context first and returns an error: `database/sql` and `net/http` refuse a canceled one. So does a function of the application that gives a parameter to such a function outside any function literal, in any package. Those that may run nothing, such as `ToSQL` and `LoadMissing`, don't count. A function has one need for each parameter, however many calls give it, so that the needs don't grow with the depth of the calls. | Oracle | `background/background.go`, with `webhooks` and `shipping`. `TestAFunctionHasOneNeedForEachParameter`. Controls "a function has a need for each call", "a function's need names its last call", "a function of the application isn't followed", "a function of another package isn't followed", "a package that imports no framework package reaches no query", "the framework's own functions are followed", "a function literal of a function that is followed is read", "a function's context is its first parameter", "one call that gives the arguments of a query has several", "every function of db and model runs a query", "a function of db that returns no error runs a query". |
| O4 | There is no report where the configuration decides: the memory store of a cache (`cache/memory.go:41`), the log mailer (`mail/transport.go:24`), and a queue that runs or drops its jobs at once (`queue/queue.go:698`) work with a canceled context. | Test | `background/unsure.go` (`Unsure`). Controls "every cache refuses a canceled context", "every queue refuses a canceled context", "every mailer refuses a canceled context". |
| O5 | The context is the request's when it is a parameter of type `*web.Request` declared around the work, its `Context()`, or a variable that starts as one of these, and nothing assigns it. Such a parameter is taken to have the kernel's context, and the function around the work not to wait for it. A context that the function around the work is given has no report. That of a job or a handler ends before the work may, but a command waits for its work (`laravel/command.go:224`) before it ends its context (`laravel/command.go:182`). | Test | `background/unsure.go` (`Changed`, `Derived`, `Announce`). Controls "a request that a function assigns is the handler's", "a variable of the request's context isn't followed", "a variable of a var declaration isn't followed", "one call that starts several variables has a value for each", "one call that starts several variables of a var has a value for each", "any method of a request gives its context", "a request that the work declares is the handler's", "the work's start is that of an inner function", "a context around the work is the request's", "work outside any function is read". |
| O6 | One mistake has one report. `dbtransaction` doesn't read work that starts in a transaction, but for what `cache.Flexible` is given, which it takes for a part of the transaction, since the cache may run it at once. There it reports the value that opens the transaction, or the call of its `Context` method in the transaction, so those have no report here. It doesn't report a request given to a function that takes one, another value of the same request, such as a `ctx` that `r.Context()` gave before the transaction, or a request in a transaction that another context opens. So those have one here. A context made of a request in the transaction, with `r.Context()` or `context.WithTimeout(r, time.Minute)`, and used in a function of `AfterResponse` has two reports, one of each analyzer (MR390). A context that opens a transaction in the work and is used in it again has two reports, one of each analyzer, since both places need an edit. Work that work starts is read once. | Oracle | `background/background.go` for the transactions in work. `TestOneMistakeHasOneReport` runs both analyzers, and `background/shared.go` holds what `dbtransaction` reports and what it leaves out (analysistest only), so that an upgrade of txbypass can't drop it unseen. Controls "a request in the cache's work is reported in a transaction", "a transaction that a context opens is a request's", "work that starts in a transaction is inside it", "the cache's work in a transaction is outside it", "a function of AfterResponse in a transaction is inside it", "dbtransaction misses what is left to it", "dbtransaction reports a request that a function takes", "dbtransaction takes each context of a request for it", "a context made in the transaction is reported twice", "a context made before the transaction is the request", "any function with a context is a transaction's", "a function that is no argument is a call's", "any call starts work", "a function with a context of its own isn't read", "work that work starts is reported twice", "a request is reported again in the transaction that it opens". |
| O7 | A report in the words of `db/tx.go:270` means that a query of the work fails with that error whenever the work runs. The work is a function literal given to `db.AfterCommit` or `laravel.Background`, whose context is that of a function given to `db.Transaction` or one like it. It then waits for the outermost commit (`db/tx.go:473`, `background.go:57`), and `Commit` ends the transaction before it runs the work (`db/tx.go:326`, `:336`). The query uses the context of that transaction, or of one that it is a savepoint of, which a savepoint shows by being opened with that context as it is. A rollback drops the work. The query runs on the connection of its context, as each function of `db` and `model` does but for `CreateDatabase`, and each query from `db.Table` or `model.Query` without `On` (`db/query.go:187`, `model/query.go:72`). Work that work starts is included. The request's `Background` isn't, since a request has no transaction, so its work starts at once. | Oracle | `TestWorkWithAnEndedTransactionFails` commits the transaction of each case of `outlived/outlived.go`. One with a want must log the framework's words, and one without must log no error. `outlived/unsure.go` (analysistest only). Controls "a query on an ended transaction has no want", "work after a commit that passes has a want", "db.AfterCommit waits for no commit", "laravel.Background waits for no commit", "a refresh of the cache waits for the commit", "a savepoint's work waits for its own commit", "any context is that of an ended transaction", "a call that joins no transaction fails with it", "a query with a connection of its own joins the transaction", "a query in a variable joins the transaction", "any function that gives a query starts it", "a function in no variable has a name", "an HTTP request joins a transaction", "db.CreateDatabase joins a transaction", "a function of model joins no transaction", "a type argument is what a query is called on", "a function of the application joins no transaction", "a function of the application joins one by itself". |
| O8 | In a function literal given to `(*web.Request).AfterResponse`, the request is canceled each time: the kernel cancels it (`web/kernel.go:173`) before it runs the functions (`:174`), and one that is given later runs at once (`web/request.go:762`). Anything that has the request can give it one. The function is given no context, and returns no error. The words name `context.WithoutCancel` of the request, which works there, or the context of a function in it that has one. | Oracle | `TestWorkWithTheRequestFailsAfterTheResponse` runs each case of `Cleanups` in `background/background.go`. Controls "AfterResponse runs no work", "AfterResponse may run before the response", "a function of AfterResponse is given a context", "a cleanup that fails has no want". |
| O9 | A report in the words of `db/tx.go:270` on a function that runs once the handler has returned (O7) means that its query fails with that error each time, since each transaction around the call has ended: `db.Transaction` returns only then. Such a function is given to `laravel.OnFinish` or `laravel.OnFinishFor`, which run it when the unit of work closes (`web/kernel.go:212`, `internal/scope/finish.go:125`, `background.go:62`, `command.go:228`), to `Then` of a `*web.Response`, `inertia.Lazy`, `inertia.Optional`, or `inertia.Defer`, when the response is made (`web/web.go:87`, `inertia/page.go:185`), to `web.Stream`, `web.StreamDownload`, `web.StreamEvents`, `web.StreamJSON`, or `web.Events`, when it is sent (`web/stream.go:149`), or to `AfterResponse`. txbypass has the same list, so `dbtransaction` leaves these functions out. In background work, only a function of `laravel.OnFinish` whose context comes from the work's own is known to run after the transactions of the work: `AfterResponse` runs its function at once when the response is sent (`web/request.go:762`). In a `go` statement, none is. A function literal that isn't known to run where it stands, such as a route's or a listener's, may run while the transactions around it are open, so only those inside it count, and a deadline around it doesn't (O10). One runs there when it is called at once, or is given to `db.Transaction` or `cache.Remember`. One in it with a request of its own is a handler, and any other may be background work. A hint names the function's own context (O13), or the request that opened the outermost transaction, which is live but for a function of `AfterResponse`, where it is `context.WithoutCancel` of it. | Oracle | `TestWorkWithAnEndedTransactionFails` runs each case of `Returned` in `outlived/returned.go`. `Early`, `Served`, and `Announced` there, and `Serve` in `background/canceled.go` (analysistest only). Controls "laravel.OnFinish runs nothing", "laravel.OnFinishFor runs nothing", "Then of a response runs nothing", "web.Stream runs nothing", "web.StreamDownload runs nothing", "web.StreamEvents runs nothing", "web.StreamJSON runs nothing", "web.Events runs nothing", "inertia.Lazy runs nothing", "inertia.Optional runs nothing", "inertia.Defer runs nothing", "what a transaction gives Laravel runs in it", "a goroutine ends before the request", "the response comes after background work", "background work ends with what starts it", "background work ends after the transaction around it", "a request opens only one transaction", "a transaction with a deadline has no opener", "any context is a request to use", "a request has its name anywhere", "a request is live in a function of AfterResponse", "a function of Then is given no request", "the request of a function of Then is a context", "a route keeps no function that uses a transaction", "a route keeps no function that uses a deadline", "a route has the request of the function around it", "work in a variable is a handler", "work runs in another function than enter knows", "a function that is called at once runs later", "the cache keeps its function", "work after the handler that fails has no want". |
| O10 | A report that a context is canceled by a `defer cancel()` means that the call fails with `context canceled` each time, or, in background work, when the work runs after the function around it returns. The context is a variable that a function of `context` gives with its `cancel`, in a block around the call, with `defer cancel()` as the next statement, and nothing else assigns it. The work runs after that `defer` when it runs after the handler (O9), or when it waits for the commit of a transaction whose function has the `defer`. The function around background work is taken not to wait for it (O5). There, a context without a deadline has no report: a function may cancel one to stop the work. Such a context has the transaction of the one that it is made of, and the framework looks at that first (`db/tx.go:273`), so a query on an ended one has those words. The fix is the work's own context (O13), the request that it is made of while that is live, as in `web.Stream` and not in `laravel.OnFinish` (MR400), or `context.WithoutCancel` of the canceled one, which keeps each value. There is none when that one may have the ended transaction. | Oracle | `TestWorkWithTheRequestFailsAfterTheResponse` runs each case of `Canceled` and `Finished` in `background/canceled.go`. `Kept`, `Reused`, and `Unknown` there (analysistest only), and the last cases of `outlived/returned.go`. Controls "what is made after the call is canceled", "a value that no call gives is a new context", "a context without a defer after it is canceled", "a function in a variable cancels a context", "each function that gives two values gives a context", "a context in a field is a variable", "a cancel in a field is a variable", "any defer cancels a context", "a canceled context that a function replaces is kept", "a parameter that holds its new context is assigned", "a parameter that holds its new context has no origin", "a context with a deadline has no transaction", "a context with a deadline doesn't wait for the commit", "a context with a deadline is of no unit of work", "a context lives until background work ends", "a context lives until the request ends", "a context lives until the commit", "the handler returns before the commit", "a canceled context may still be live", "a function never stops the work that it starts", "a context without a deadline lives as long as the request", "an HTTP request fails with the transaction of its context", "a canceled context is reported twice in a transaction", "a canceled context may be replaced by itself", "the context of the work is named where it is another", "a context that may keep the ended transaction is a fix", "an HTTP request needs a context without the transaction", "a context of the request may keep the ended transaction", "each context has a transaction that has ended", "work with a canceled context that fails has no want". |
| O11 | A function in a variable is work when `:=` makes it, alone, and the call that gives it to Laravel is its one use. `dbtransaction` reads the same ones, so that one mistake has one report (O6). It is read once, with that call. | Oracle | The cases with `work`, `clean`, and `rows` in `background/canceled.go`, `background/background.go`, and `outlived/returned.go`. Controls "a function in a variable isn't work", "a function that its own function calls is only work", "a function in a field has a variable", "dbtransaction follows a function beside another value", "work that work starts is reported twice". |
| O12 | A context given to `http.NewRequestWithContext` must be live when the request, in a variable that nothing assigns, is given to `Do` of an `*http.Client`: that call fails with `context canceled`. The report names `Do`, at the context. | Oracle | `TestWorkWithTheRequestFailsAfterTheResponse` runs each case of `Requests` in `background/background.go`. Controls "http.NewRequestWithContext is a function of the application", "no request of net/http is sent", "each request of net/http is sent", "any function that gives a request gives it its context", "a request that gets another context keeps its own", "a request that is no variable is one", "a request of net/http that fails has no want". |
| O13 | A fix names the context of the work in place of another only when both have their values from one parameter, or, in a function of `Then` or `inertia`, when the other has them from a request. A context holds more than a deadline and a transaction: its connection, its user, its tenant, and what `log.With` or `broadcast.ToOthers` adds. `db.Transaction` and the functions of `context` with a deadline add none, and the framework gives work the values of the context that comes with it (`finish.go:63`, `background.go:140`, `db/tx.go:469`). So in the function of `laravel.OnFinish(r, ...)`, a query with a transaction of `db.Connection(r, "reports")` has no hint: with the function's own context it would write to the default database. A canceled context or request of other values gets `context.WithoutCancel`. So does one whose values aren't known, since two such contexts may differ. | Test | `Elsewhere` in `background/canceled.go` and in `outlived/returned.go`, and `background/unknown.go`. Controls "a context of an unknown one has no values", "two contexts whose values aren't known have the same", "a savepoint has another connection", "work has other values than its context", "the props of a page have the values of any context", "the props of a page have values of their own", "the context of work replaces a request of another connection", "a transaction in the work can't be used in it", "a request is live after its cleanup", "a request is live as it finishes", "any parameter is a request that is live", "a live request has its name anywhere", "a request gives its work no values", "a method expression is called on its package". |
| O14 | A report on the context of `Stream` of `go.laravel.com/ai` means that the function cancels it, with a `defer` right after the statement that makes it, and that a `return` gives the stream's `Response`, `Vercel`, or `AGUI`, itself or through methods of `*web.Response`. `WithBody` and the function of `Then` may take the stream away, and a function that is given the response may read it before the return, so there is no report on those. The run starts from `web.EventStream`, after the handler has returned (`ai/stream.go:201`, `:226`, `:415`), so the canceled context ends it before its first event, and the visitor gets no answer. A stream that the function reads itself, or doesn't return, has none. The fix names the request that the canceled context is made of, only when that is a parameter of the function. A parameter that is another context has no such fix: it may be of a transaction, as in `db.TransactionValue`, which has ended when the tools of the stream run. | Oracle | `TestAStreamWithACanceledContextSendsNoAnswer` serves each handler of `streamed/streamed.go`, under `testdata/app/`, and reads what the visitor gets. `TestAStreamWithAnEndedTransactionCantQuery` shows that a transaction is no fix. `Unsure` there. Controls "a stream in a function that doesn't return is answered", "a stream that nothing cancels is over", "any parent of a context is a fix", "the context of a transaction is a fix", "a stream that is set again is its first", "OnFinish ends a chain", "a stream that a function reads in the return is returned", "WithBody keeps the stream". |

## M. Services, prompts, commands, keys and values, and middleware

The application area, `go.laravel.com`, `go.laravel.com/console`, `log`, and `tracing`. The `servicetype` analyzer compares the types of the services that `laravel.BuildServices` keeps with those that `laravel.ServicesOf` asks for (M1 to M5), `consoleprompt` the types of a prompt's options with that of its answer (M6 to M10), `consolecommand` the methods of a command with those that the framework asks for (M11 to M16), `keyvalue` the keys of `log.With` and `tracing.Start` with a string (M17 to M19), and `middlewarestack` the middleware that an application adds with the default ones (M40, M41). `internal/app/services`, `internal/app/prompt`, `internal/app/command`, `internal/app/binding`, `internal/app/pair`, and `internal/app/stack` hold the checks. Fixture paths are under `testdata/app/`. There is no Lean model: each check asks go/types whether two types are one, and no report depends on another.

| id | statement | status | evidence |
| --- | --- | --- | --- |
| M1 | A report of `servicetype` means that `laravel.ServicesOf` panics each time it asks an application with these services for the type that the report names. `laravel.BuildServices` keeps a pointer to what its function returns (`laravel/laravel.go:805-807`), so a function that returns a `*T` gives a `**T`. `ServicesOf` takes the first of the services that a type assertion to its type argument accepts (`:823-827`), and only a `*T` passes one to `*T`. The words are ours, since the framework says to build the services, which the application does. | Oracle | `TestServicesOfAnotherTypeAreNotFound` builds an application with each case of `registered/registered.go`, asks it for the services, and compares the types in the report with the framework's. A pointer to what the report says to return must be of the type asked for. Controls "services that are found have a want", "services that aren't found have no want", "a want names another type than the application holds", "a want names another type than the one asked for", "a want has a fix that doesn't give the type asked for", "a function that has no name is given one", "the name of the function isn't given", "an instantiated function has no name", "a function with several type parameters has no name", "an element of a slice has the slice's name", "a method of any value has a name", "the ServicesOf and BuildServices of any package are laravel's". |
| M2 | An application gets a service in one of four ways: from `(*laravel.Registrar).Services` (`laravel/package.go:442-460`), from `laravel.Builder`, which gives a pointer to its type argument (`:166-183`, `:704-713`), from the function in `laravel.Options.Services` (`laravel/laravel.go:724`), and from the framework, which adds a `*workflow.Workflows`, a `*search.Searcher`, and the social drivers (`:685`). The analyzer reads each. One of a type that it can't name may be of any type: a method value of `Registrar.Services`, a call through an interface with such a method, a function in `Options.Services` that isn't a call of `BuildServices`, and a type parameter. | Test | `registered/registered.go` (`Registered`, `Assigned`, `Listed`, `Unrelated`), whose cases the oracle runs, `registered/unsure/unsure.go`, and the packages of `registered/loose`. Controls "BuildServices registers what its function returns", "what Registrar.Services is given isn't read", "a method expression registers its registrar", "the services of laravel.Builder aren't read", "any call in laravel.Options.Services is of BuildServices", "a function literal in laravel.Options.Services is of BuildServices", "any other function in laravel.Options.Services registers nothing", "BuildServices in a literal of laravel.Options may register anything", "BuildServices assigned to laravel.Options.Services may register anything", "one call that gives several variables has a value for the services", "the Services field of any struct is laravel.Options's", "any field of laravel.Options registers services", "a call of Registrar.Services may register anything", "a method value of Registrar.Services registers nothing", "an interface's Services registers nothing", "the Services of any type registers services", "a function named Services has a receiver", "a Services that is given nothing registers services", "any method of an interface registers services", "services whose type isn't known are none", "an application has no services of the framework's", "services of an interface type are known". |
| M3 | What is asked for and registered is read in the package that builds the services and in those that it imports itself, from a fact of each. A driver gives a package only the facts of its direct imports. A `ServicesOf` further away has no report (MR310). A registration further away isn't seen, so a report assumes that the application whose code asks for the `*T` is the one that keeps the `**T`. An application that keeps one, and that is never asked for it, has no use for its services. | Test | `registered/billing/billing.go`, whose `From` is read for a report in `registered/registered.go`. `TestFactPrintsItsTypes`. Control "what an imported package asks for isn't read". |
| M4 | There is no report when one of those packages registers the `*T`, may register one (M2), or asks for the `**T`. The code that asks for the `*T` may then run in another application, such as a test's. | Test | `registered/unsure/unsure.go` and the packages of `registered/loose`. Controls "services that are also registered as asked for are reported", "what an imported package registers isn't read", "the unknown services of an imported package are none", "services that are asked for as they are held are reported". |
| M5 | Two types are one when they have one name, with the package's path and the type arguments, whatever alias gives it. A type declared in a function has no name here, since two functions may each declare one of that name. | Test | `registered/registered.go` (Binder, Box), `registered/unsure/unsure.go` (Sheet, Box), `registered/loose/local/local.go`, `registered/loose/boxed/boxed.go`. Controls "an alias is a type of its own", "byte is a type of its own", "two functions' types of one name are one", "an instance of a type parameter has a name", "the instances of a generic type are one". |
| M6 | A report of `consoleprompt` is the error that the prompt returns each time, before it asks and before it reads its input, without its `console: ` prefix. Each of a prompt's mistakes fails it without the others, and the framework returns the first: that of the default before that of the check in `Ask` and `Secret` (`console/prompt.go:812-823`), and after it in a menu (`:742-752`). | Oracle | `promptArea` runs each case of `prompted/prompted.go` on a console without input. Controls "a prompt that fails has no want", "a prompt that asks has a want", "the analyzer's words of a prompt's default differ from the framework's", "the analyzer's words of a prompt's check differ from the framework's", "the analyzer's words of a search's default differ from the framework's". |
| M7 | A default is of the answer's type when a type assertion to it passes (`console/prompt.go:827`, `:428`): the two are one type, or the answer's is an interface that the default's implements. The analyzer is silent on any default of an answer of an interface type (MR311). The last `Default` counts (`:31`), so one before another, or before an option that isn't read, has no report. Only `MultiChoice` and `MultiSelect` read `Defaults`, each of its values, and they read `Default` too (`:422-425`). | Oracle | `prompted/prompted.go`, `prompted/unsure.go`. Controls "a default of the answer's type is of another", "an answer of an interface type is of no other", "a default that a later one replaces counts", "an option that isn't read is no default", "any later option replaces a default", "every prompt reads Defaults", "the answer of a menu that picks several is a slice". |
| M8 | A check is a function of exactly the answer's type (`console/prompt.go:861`), so one of an interface that the answer implements fails the prompt too. | Oracle | `prompted/prompted.go`. Control "a check of the answer's type is of another". |
| M9 | A `Search` fails with any `Default` or `Defaults` (`console/prompt.go:546`), of the answer's type or not, and has one report. | Oracle | `prompted/prompted.go`. Controls "a search takes a default", "each default of a search is reported". |
| M10 | The analyzer reads each method of `*console.Console` that takes options. It is silent when the framework's words hold what it can't tell: a question or a default that isn't a constant, one whose type has a method, a float, and a type whose text isn't known. It is silent on an option that isn't written in the call as one of `console`'s. | Test | `TestKindsAreTheFrameworks` reads the methods from the framework's source. `prompted/unsure.go`. Controls "a prompt isn't read", "the Ask of any type is a prompt", "a menu's question comes right before its options", "a question that isn't a constant has a text", "one call that gives the arguments of a prompt has several", "the Default of any package is console's", "an option in a variable function is console's", "a default whose text isn't known is reported", "a default whose words aren't known is reported", "a check whose words aren't known is reported". |
| M11 | A report of `consolecommand` on the signature of a method means that the framework never calls it. It asserts the command to an interface with the method alone (`laravel/command.go:516`, `:421`, `:234`, `:107`, `:655`, `:950`, `:958`), which holds only for the exact signature, where `...string` isn't `[]string`. The assertion fails without a word, and the framework goes on as for a command without the method. A command is a type that has, as a value or as a pointer, the three methods of `laravel.Command`. The report is at the method, once. | Oracle | `ignored/ignored.go`. `TestAnOptionalMethodOfACommandIsNeverCalled` boots an application with each command, runs it from the arguments of the process, and notes what the framework calls. `TestMethodsAreTheFrameworks` holds the list to the framework's source. Controls "a command's method gives another type than the framework asks for", "a report shows another signature than the framework asks for", "a command needs no description", "a type without a Run method is a command", "a method takes any number of values as it takes a slice", "another name of a command is another command", "a method that two commands embed is reported twice", "a command's method that is never called has no want", "a command's method that is called has a want", "the app page shows a command's method in words the analyzer doesn't give", "the words of consolecommand need a row in SITES.md", "a generic command is named with its constraints". |
| M12 | A report on a pointer receiver means that a value of the type is in a `[]laravel.Command` literal, or given to `(*laravel.Registrar).Commands`. Its method set lacks the method, so the assertion of M11 fails. The fix is a pointer in the list, since a value receiver would lose the options of `Flags` (M14). A `LongRunning` or a `WithTicks` that always gives `false`, or that another package declares, has no report. | Oracle | `ignored/ignored.go` (`Pointed`). Controls "a command's method with a pointer receiver has any signature", "an ignored method is reported at each list of its command", "a list of anything lists commands", "the Commands of any type registers commands", "a call of a variable registers commands", "a value's method that asks for nothing is reported". |
| M13 | A `WithTicks` of a command without a `LongRunning` method is never called (`laravel/command.go:214`). There is no report when each of its returns is a constant `false`, since the command then asks for nothing. | Oracle | `ignored/ignored.go` (`Idle`), `ignored/unsure.go`. Controls "a command that isn't long-running may ask for ticks", "a long-running command can't ask for ticks", "a command that asks for no ticks is reported", "a command that computes whether it asks for ticks asks for none", "a method of an interface has a declaration". |
| M14 | A report on an option means that `Run` never sees it. The framework calls `Flags` and then `Run` on one value (`laravel/command.go:516`, `:230`). A `Flags` with a value receiver gets a copy of it, and the flag set writes the option and its default to a field of that copy. This holds for a command that is listed as a pointer too, whose fields `fresh` copies before that (`:429`). | Oracle | `copied/copied.go`. `TestAnOptionOfACopyIsLost` gives each command `--days=7`, and reads what `Run` sees. Controls "an option behind a pointer is lost", "a default is bound to its option", "a report on a lost option is at the last", "an option that is lost has no want", "an option that Run sees has a want", "the receiver to change is the command that embeds it". |
| M15 | There is no report on an option when the method may keep the copy or its options: when it uses the receiver in a function literal, takes the address of the receiver or of a field for anything but a binding of its own flag set, calls a method on a field or on the receiver, or uses the flag set for anything but a call that gives no option. | Oracle | `copied/copied.go` (`Linked` to `Asked`), whose options `Run` sees, and `copied/unsure.go`. Controls "a function literal that reads the copy isn't seen", "a flag set that is kept isn't seen", "a flag that is looked up isn't seen", "a copy whose address is kept is lost", "a field whose address is kept is lost", "a copy whose method is called is lost", "an option of another flag set is the command's", "a value of the application's own keeps no address", "a default keeps the copy", "a field that is a pointer keeps the copy". |
| M16 | There is no report on a method with a purpose of its own: one of a type that is no command, one whose signature has nothing of the framework's, and one that the package calls itself outside its tests, or through an interface. One that another package declares has none either, since that package may call it. A command of a test names no report outside the tests. | Test | `ignored/unsure.go`. Controls "a Flags that takes and gives nothing has a purpose of its own", "a Flags that takes a flag set has a purpose of its own", "a Flags that gives a flag set has a purpose of its own", "an Arguments that gives one argument has a purpose of its own", "an Arguments that takes a query is meant for the framework", "an Isolation of any type is meant for the framework", "a Signals of any type is meant for the framework", "a Signals that gives those of syscall has a purpose of its own", "an Aliases that takes a language is meant for the framework", "a LongRunning that takes and gives nothing has a purpose of its own", "a LongRunning that gives a duration is meant for the framework", "a pointer to a flag set is another type", "a list of arguments is another type", "a command's method of another purpose is meant for the framework", "a command's method that the package calls itself is reported", "a method that the package calls through an interface is reported", "an interface's method of another signature stands for a method", "a method of another type stands for a method", "a method of another package is read", "a test's command names a report outside the tests", "a test's command has no report". |
| M17 | A report of `keyvalue` means that the framework gives the argument the key `!BADKEY`. `log.With` leaves the arguments to `slog.Group` (`log/log.go:42`), and `tracing.Start` reads them in the same way (`tracing/tracing.go:57-78`), but only in an application that exports traces. A `string` takes the argument after it as its value, whatever it is, and a `slog.Attr`, or for `tracing.Start` an `attribute.KeyValue`, stands alone. Any other argument in the place of a key gets `!BADKEY`, one of a type defined as a string included, and so does a `string` that is the last. In the values of `log.With`, a second `!BADKEY` replaces the first (`internal/values/values.go:85`), so that one is lost, and `slog.Group` leaves out an empty `[]slog.Attr`, so none is left. The report is on the first of a call, since the others may be the values of the keys that are missing. | Oracle | `TestAWrongPairHasNoKey` gives each case of `paired/paired.go` to a context, and reads its log values or its span's attributes. `TestWalksAreTheFrameworks` compares the source. Controls "a key without a value has one", "an attribute is no key with its value", "log.With takes an attribute of OpenTelemetry", "a wrong pair has no want", "a fix leaves a !BADKEY", "the framework's reading of pairs has changed". |
| M18 | The report says what to write only when one reading is left. A `string` without a value has no fix: it may be a key that lacks its value, or a value that lacks its key. An `attribute.Key` is a key, and `string(...)` around it gives the key to the argument after it. So the report says that only when this argument is a value for certain, not a constant text, a key, an attribute, a slice, or an interface that may hold one, and when no argument after it is wrong. A `[]any` that is the only argument holds the pairs, unless it is written in the call, where `...` may spread values without keys. | Oracle | `paired/paired.go`, whose cases marked as the fix have no `!BADKEY`. Controls "a key without a value is converted", "a text after a key is its value", "an attribute after a key is its value", "a slice after a key is its value", "an any after a key is its value", "a key is converted before a wrong pair", "a list written in the call is spread", "a slice beside others is spread", "any slice can be spread". |
| M19 | The functions are all those that the framework exports and that hand their last parameter, a `...any`, on to `log/slog` or to `parseAttrs`, but for `(*web.Kernel).Report` (MR428). There is no report after an argument whose value may be a string or an attribute, such as an `any`, a `fmt.Stringer`, or one of a type parameter, on a slice given as `args...`, on one call that gives several arguments, or on a call through a variable. | Test | `TestTakersAreTheFrameworks`. `paired/unsure.go`. Controls "a function that takes pairs isn't read", "an argument in an interface is no key", "an error may hold a key", "a slice that is spread is an argument", "one call that gives a trace's arguments has pairs", "a With in a variable has a callee", "the With of any type takes pairs", "a nil has a type". |
| M20 | A report of `oncevalue` means that the value is computed by every call: `Once` and `OnceFor` make an id for each function that they return (`once.go:34-43`, `:53-58`), and the value is kept under it. One that is called where it is made is called once. The report gives no fix. A package variable can't hold a function that uses a variable of the function around it, and it gives the first value of a unit of work to every later call, whatever user `auth.WithUser` put in its context (`auth/auth.go:198`). A test file has no report. The words are ours. | Oracle | `TestAValueOfOnceCalledWhereItIsMadeIsNotShared` asks twice for the value of each case of `memo/memo.go`. Controls "a test's memo is thrown away", "any function that a call returns is a memo", "a function held in a field is a memo's maker", "OnceFor makes no memo". |
| M21 | A report of `sharedwrite` means that a request changes what every request reads: the one `Config` of the application (`config/config.go:34-35`), or a flag of a package variable, which `Before` and `ForGuests` write (`feature/feature.go:119-132`). A function with a `*web.Request` parameter serves a request. No other code is reported, since it may run before the application starts. The `Config` is that of `config.From` of the request, or of an `App` that a parameter, a field, or a package variable holds, since a handler may make an application of its own. There is no report on a copy, or through a variable that holds the pointer. The report names no fix: the condition around a write, such as that the user is an admin, doesn't hold before the start, so the write would be for everyone. A test file has no report. The words are ours. | Oracle | `TestAWriteOfARequestIsSeenByTheNext` serves a request with each case of `writing/writing.go`. Controls "a write before the application starts is a request's", "a test's write is a request's", "a function literal serves no request", "a request of net/http is web's", "a request under an alias is none", "a counter of the Config is its own", "an element of the Config is a copy", "a Config behind a pointer is a copy", "the application's Config is a request's own", "the context's Config is a request's own", "a call through a variable has a name", "Before of a flag writes nothing", "ForGuests of a flag writes nothing", "a local flag is shared", "an alias of a flag's type is a variable", "any call that gives a flag gives a shared one", "a handler's own application is every request's", "a parameter that changes is what was given", "the parameters around a handler are its own", "a request of a handler that a function gives is another", "a parameter of any function is what a request shares", "a field holds an application of its own", "a package variable holds an application of its own", "a type is a variable that lasts", "the context of a request is another's", "any method of what lasts gives the request's context", "a context that is made of an argument is the request's". |
| M23 | A report of `sharedwrite` on a key of the cache means that each visitor gets what the function returned for the first one: `Remember` and `Flexible` run the function only without a value under the key, and store what it returns (`cache/cache.go:382-397`, `:405-440`). The key is a constant, so nothing of the visitor is in it. The value returned is made of `auth.ID`, `auth.User`, `r.User`, or `r.Session()`, itself or through variables. A comparison with nobody, also of the length of a text, and a check of auth give no user, and a variable gives none that gets it after the call. A struct or a map with the user itself, a part of it, or what a function without a context makes of it, beside a value without one only names who made it. There is none for a call in a branch of an `if`, a `switch`, or a `select`, whose condition may hold what says who the visitor is, for one after an `if` or a `switch` that returns, but for an `if` on whether anyone is signed in or on an error, for a cache that the application made or holds in a variable, or for a lifetime of zero. The words are ours. | Oracle | `TestTheCacheGivesTheSecondUserTheFirstOnesValue` asks for each case of `keyed/keyed.go` as two users. Controls "a method of the cache isn't read", "a cache that the application made is one for all", "a value that lasts no time is stored", "a check of who is signed in is the user", "a call for some visitors has a key for all", "a call after a guard has a key for all", "a value that a variable holds is nobody's", "the session is nobody's", "what a function inside returns is the value", "a value that names its maker is the maker's", "what a function makes of a user names the maker", "a variable holds the user itself", "a value of the user alone names the maker", "a variable that gets the user later holds it", "a length says who the user is". |
| M22 | A report of `consolemarkup` means that `Markup` prints the tag: it takes a tag whose attributes are each `fg`, `bg`, or `options` with a value that it knows, each key once (`console/markup.go:164-197`). A report is on a tag that is meant as one: a style of Laravel's console, or a tag with a key of `Markup`'s and no value in capitals or dots alone, that is closed after a letter or a digit. A `</>` closes the last tag that is open, known or not, as `render` pairs them (`:116-135`), and a closing tag of a tag's own name, such as `</info>`, closes it too. Only a constant text is read. The words are ours. | Oracle | `TestAnUnknownTagIsPrinted` prints each text of `marked/marked.go`, and `TestTheGrammarIsTheFrameworks` compares the names that a tag may hold with the framework's source. Controls "Markup has a style called info", "a style's own closing tag closes nothing", "an empty closing tag closes no style", "an escaped tag is read", "a tag without an end is read", "a tag inside a tag is read", "any tag is meant as a style", "Markup takes no tag", "a key may be given twice", "the attribute that is named is one that Markup knows", "bg and options are no keys", "any color is one", "any option is one", "an ANSI color is none", "a short hex color is none", "a hex color of any length is one", "a hex color may hold any letter", "any family is in the palette", "any shade is in the palette", "a color without a dash has a shade", "Line reads markup", "a </> closes the first tag", "a tag that is closed stays open", "a </> alone closes a tag", "a closing tag of another name opens nothing", "any closing tag is a tag's own", "the last tag is reported", "a tag that Markup knows takes a report back", "a color for the reader to choose is a mistake", "a word without a value is one to choose", "tags around no words are meant as styles", "a digit between tags is no word", "the framework's options differ from the analyzer's". |
| M40 | A report of `middlewarestack` means that the setting changes nothing. `Append` and `Prepend` add a second middleware to the stack, and the default one stays (`web/web.go`, `laravel.go`). Each of the four only refuses, trims, or encrypts, so what the default one does is done whatever the second one leaves alone. `Replace` puts the second one in the default one's place, and takes out each other one of its type, so several that are added at once have one report, which says to join them. | Oracle | `loosened/beside/beside.go`, which `testdata/oracle` serves: each case that `loosened/loosens` reports answers as without the setting, and works as the report says to write it. With a `Replace` for each of two, the first has no effect. Controls "a second middleware has no want", "the API group checks CSRF tokens", "each of two middleware of a type has a fix of its own". |
| M41 | There is no report when the default one may be gone: when the function takes it out, sets a stack, or gives `m` to other code, or when any package of the program takes it out or adds one like it outside a function of an application, reads `laravel.Options.Middleware`, whose function may then run in another one, or calls the function itself. So the report is in package `main`, whose fact has those of all its imports. Nor on a setting that makes the middleware stricter, such as `OriginOnly`, that is empty, or that no single middleware can stand for beside another. Any assignment to a `web.Stack` sets a stack, and so does a call that takes one as another type. Nor is there one on a middleware that is added in a loop or in a function inside, since only the last `Replace` stays. A package that only a test imports says nothing of the program. | Test | `internal/app/stack` runs whole programs as `go vet` does, with the facts of direct imports alone, and `loosened/beside` has the silent options (`Silent`). The oracle serves an application whose function `loosened/bare` wraps, where the setting works. Controls "a default middleware that is removed still runs", "a function that gets m keeps the defaults", "another package removes no middleware", "a package's fact leaves out what its imports do", "a program may read the function of its options", "a function that another calls runs first", "OriginOnly loosens a CSRF check", "an empty Except loosens", "one Replace stands for two under different conditions", "a loop adds a single middleware", "a stack that is set through a pointer stays", "a function that takes any slice leaves a stack", "a method that a variable holds is never called", "a program imports what its tests import", "go vet gives every package the options". |
| M44 | A report on a `middleware.HandleCORS` means that a site other than the ones that the code names may read the responses of its paths. With `AllowCredentials` and no origin or a `*`, the framework allows each origin by name (`middleware/cors.go:212-219`). A pattern is asked whether it matches any part of an origin (`:223`), and the reported origin is one that it matches: a host that goes on after what the pattern is written for, a domain that ends like it, or one with a letter where a dot of the pattern isn't escaped. A site is the last two labels of a host, or three under a country's, such as `co.jp`. The middleware is written in the call that adds it, not under a condition, after a return, or in a test. A declared function that adds it has a report only when the package gives it to `laravel.Options.Middleware`, since it may be called under a condition. Only a pattern that writes out a site has a report: one whose own letters give a domain name, and which matches an origin of it. A pattern that lets in each domain, as `\.com$` does, has none. A private name, such as one under `.test` or `.local`, has a report only for a host that goes on, since no one can register one like it. There is advice for one shape of a pattern alone, that of `written`: one host that is written out, with a `^`, a scheme, a `.*` or subdomains, and a port around it. Each change that is advised only takes origins away: a `$`, a `\` before a dot, or a `([^/]+\.)?` in place of what lets in any name. A host of three or more labels has none when a name may go on before it, since the site may be the whole host, as `example.me.uk` is. Any other pattern has no advice, nor has one of `MustCompilePOSIX`, which has no `\d`. | Oracle | `app/cors/cors.go`, whose cases `TestCORSLetsTheReportedOriginIn` sends a request of the reported origin, with `right.go` and `cors_test.go` (analysistest only). `internal/app/cors/cors_test.go` does what the advice says for many usual patterns, and for random ones, some of which name no site, and compares the result with a list of origins of its own. Controls "a CORS middleware that is only taken out is reported", "a CORS middleware under a condition is reported", "a CORS middleware after a return is reported", "a CORS middleware in a test is reported", "CORS with cookies needs no every origin", "CORS without cookies for every origin is reported", "a CORS pattern beside a star is reported", "a CORS pattern beside an origin that isn't known is reported", "a CORS pattern with a dollar is reported", "a CORS pattern of a port is reported", "a CORS pattern of a subdomain without a caret is reported", "a CORS pattern with a caret is reported without one", "the advice on a CORS pattern drops an origin", "the advice on a CORS pattern drops a subdomain", "the advice on a CORS pattern keeps the other site", "the advice on a CORS pattern is tried with a host that goes on only", "the advice on a CORS pattern is tried without a letter for a dot", "the advice on a CORS pattern lets more origins in", "the advice on a CORS pattern names a site that it made up", "a CORS pattern of a part that isn't listed is left out of the advice", "a CORS pattern's dot that isn't escaped is missed", "a CORS pattern under a country's domain is of two labels", "the last dot of a CORS pattern's host is a letter", "a CORS pattern of domains that nobody lists is reported", "a CORS middleware in a helper is reported", "a CORS middleware in a declared function of the options is missed". |
| M42 | A report of `consolecommand` on a `Many` means that it does nothing: the framework reads it on the last argument alone (`command.go:762`), and rejects more values than arguments without it (`:766`). The list is the literal that a method `Arguments() []laravel.Argument` starts by returning. A list with indexes, a `Many` that isn't a constant, and a command of a test have no report. Neither has a required argument after an optional one: the framework counts the required ones and gives `Run` what the user wrote, as it is, so a `Run` may read it from the end. | Oracle | `arguments/arguments.go`, whose commands `TestArgumentsAreReadOtherwiseExactlyWhereTheyAreReported` runs, `Push` with the optional argument and without it, and `unsure.go` (analysistest only). Controls "Many on the last argument is reported", "a list with indexes is read in order", "a Many that is false is one", "the arguments of a command in a test are reported". |

## X. Application context

The context that a function of any package of the framework is given. The `appcontext` analyzer reports one that is certain to have no application, where the function panics without one. `scope.Get` and `scope.Once` raise the panic (`internal/scope/scope.go:54`), with the name that their caller gives. `internal/appcontext/table` holds the functions and the receivers, `internal/appcontext/root` tells where a context starts, `internal/appcontext/receiver` where a receiver does, and `internal/appcontext/entry` holds the check. Fixture paths are under `testdata/appcontext/`. There is no Lean model: the check is a lookup of the function and a walk back from the argument and from the receiver, and no report depends on another call.

| id | statement | status | evidence |
| --- | --- | --- | --- |
| X1 | A report means that the call panics each time it runs, in the report's words, or for another mistake that the framework finds first (S0), such as a wrong column given to `model.FirstOrCreate` (`model/write.go:634`), or a nil callback given to `laravel.OnFinish` (`internal/scope/finish.go:80`). Each function in the table looks for the application in the context before it can return, whatever else it is given. The name in the panic is that of the function that looked, which isn't always the one called: `date.Today` panics as `date.Now`, and `view.VendorAsset` as `urls.To`. Five functions may return an error first, for another mistake: `model.Save` for a model without an ID, `model.FirstOrCreate` for no attributes, `workflow.Resume` for a value that JSON can't encode, and the two `StartOnce` for an empty key. | Oracle | `TestEachFunctionOfTheTablePanics` calls each function of the table. Controls "the report says less than the framework", "the table has another name than the framework", "a function of the table isn't called". |
| X2 | The table is every exported function and method of the framework that X1 is true of, and that panics in one way. `TestTableIsTheFrameworks` makes it from the source: it walks each function that takes a context, with one that has no value of the framework's, and follows its calls. A function that may return first, or with two names in its panic, isn't in it. So a method isn't when its receiver may have an application of its own, such as those of `cache.Use`, which X6 is of. | Test | `TestTableIsTheFrameworks`. `TestSourceReadsEachShape` runs the walk on a small framework. Controls "the table lacks a function", "a function that may return first always panics", "a panic of another mistake is a way out", "a function with two names in its panic has the last", "a value that the framework adds to a context is none", "a variable that a function literal assigns keeps its value", "a variable that another function may assign by its address keeps its value", "a variable that a loop assigns keeps its value", "an unknown function leaves its arguments as they were", "a method leaves its receiver as it was", "a struct has one variable", "a type assertion that fails gives nil", "a deferred function that recovers leaves the panic", "a receiver that a function makes has unknown fields", "a number that is counted up stays as it was", "a number that is subtracted from is the difference". |
| X3 | A context has no application when it starts with `context.Background`, `context.TODO`, or the `Context` method of a `testing.T`, `B`, or `F`, and passes only through the functions of `context`, `signal.NotifyContext`, and variables that nothing assigns again. The key of the application is a type of `internal/scope`, so no other code can add it. A client of `laraveltest` doesn't change the context of its test. | Oracle | `TestAContextWithoutTheApplicationPanics` runs each case of `bare/bare.go`, with a client. Only `analysistest` checks the case of a fuzz test. Controls "context.TODO isn't a start of a context", "a test's context isn't a start", "context.WithValue isn't followed", "signal.NotifyContext isn't followed", "a context in a var declaration isn't read", "a context in a short declaration isn't read", "a context without the application has no want". |
| X4 | There is no report on a context that may have the application: that of a `testing.TB`, which may be a test of the application's own whose `Context` gives a client's, a parameter, a field, the result of any other call, such as `(*laravel.App).Context`, `(*laraveltest.Client).Context`, or `(*db.DB).Context`, and a variable that is assigned again, whose address is taken, or that is exported by a package. Nor is there on a function that works without one, such as `validation.Validate`. | Oracle | The oracle runs `bare/fine.go`, and `bare/unsure.go` is for `analysistest` only. Controls "the context of a testing.TB has no application", "a wrapper of any context has no application", "a context that is assigned again keeps its first value", "a context in a variable that another package may assign is read", "the package's variable of a context is read in its declaration only", "any argument is the call's context", "a context with the application has a want". |
| X5 | The context is the argument for the parameter of type `context.Context`, also in a method expression, in a method of a generic type, and when it isn't the first. | Oracle | `bare/bare.go` (`Names`, `Attempt`), `bare/unsure.go`. Controls "a call of a variable function names one", "the receiver of a method expression isn't an argument", "each argument has a parameter of its own". |
| X6 | A method of `Unbound` panics as in X1 on each receiver that it is listed for: one that a function of `Starts` made, or of `Named` when it is given strings that aren't empty, and that went only through the methods of `Gives`. `TestTableIsTheFrameworks` makes these tables from the source too. The walk keeps what is known of the fields of the value that a constructor returns, such as that it has no connection. A method that gives another value is in the table when each method that panicked on a value of the constructor still panics on the new one, with the same name, whatever the method is given. A value of another type may be new to the table, such as a lock of `cache.Use`. One that needs nothing itself is there when it gives one that does, as `queue.OnQueue`'s gives a chain. A person read two lists that the walk takes for granted: `stored`, the query of a model's schema (`model/model.go:293`), and `unchanging`, the types that no code outside their package can change. | Oracle | `TestEachReceiverWithoutAnApplicationPanics` calls each constructor, each method that gives another value, and each method that needs the application, on each receiver. `TestSourceReadsEachReceiver` runs the walk on a small framework, and `TestTableIsTheFrameworks` on the whole one. Controls "the receivers' table lacks a constructor", "the receivers' table has another name than the framework", "a method of a receiver isn't called", "an address that a function returns is another function's", "a copy of a struct is the struct", "a function literal can't change the struct that it uses", "what a call changes in one round of a loop isn't so in the next", "a deferred call can't change what is returned", "a function returns what its first return gives", "a function without source leaves its arguments as they were", "a function that gives a struct away leaves it as it was", "a switch on nothing may take any clause", "a number that a function refused may be zero", "a loop without a condition may not run", "a function in a parameter isn't followed", "a method in a parameter has no receiver", "a call that is given nothing known makes nothing", "the length of nil isn't known", "a copy of nil isn't nil", "a receiver that may have an application is one without", "a constructor that needs a name has any", "a constructor of a receiver with fewer needs is in the table", "a function that is given a query may change it", "the query of a model's schema isn't known", "a receiver that needs nothing has no state", "a receiver that gives nothing of use is in the table", "a method gives no receiver of another type", "a random text may be empty". |
| X7 | The receiver of a call is followed back through the methods of `Gives` and through variables that nothing assigns again to its constructor. There is no report on one that may have an application or a connection: a parameter, a field, the result of a function of the application, one bound with `On` or made with `db.From` or `cache.New`, or one of `cache.Use` whose name isn't a constant. | Oracle | `TestAContextWithoutTheApplicationPanics` runs `unbound/unbound.go` and `unbound/fine.go`, and `unbound/unsure.go` is for `analysistest` only. Controls "a receiver in a variable isn't followed", "a constructor with a name that isn't constant has one", "an empty name of a store is one", "any method gives what it was called on", "a query's method with a type argument has no receiver", "a method needs the application on any receiver", "a query without an application has no want", "a query on a connection of its own has a want". |
| X8 | A function that `laravel.Once` or `laravel.OnceFor` returned panics in the words of X1 with the name in `Returned` (`internal/scope/once.go:55`), when it is called where it is returned, or through a variable that nothing assigns again. `TestTableIsTheFrameworks` makes the table: it holds each exported function that returns such a literal. | Oracle | `TestEachReturnedFunctionPanics`, and `unbound/unbound.go` (`Receivers`). Controls "the returned functions' table has another name than the framework", "a returned function that may return first always panics", "a function that laravel.Once returned isn't followed". |

## Z. Events, broadcasting and notifications

The events area. The `notification` analyzer reports the notifications of `go.laravel.com/notification` that panic when they are sent, in the framework's words. `prepare` (`notification/notification.go:301`) looks up the channel of each message, and then the notifiable's route on it, before anything is sent. `internal/event/message` reads what a `Messages` method returns, `internal/event/route` the literals of `notification.Routes`, and `internal/event/channel` holds the channels. Fixture paths are under `testdata/event/`. There is no Lean model: each check is a lookup of one type, and no report depends on another call.

| id | statement | status | evidence |
| --- | --- | --- | --- |
| Z1 | A report on a notifiable means that the framework panics when it has the message to send to one (`notification/channel.go:136`). It asserts the notifiable to the channel's interface, so the method counts only with its exact signature, in the method set of the exact type: a value lacks one with a pointer receiver, and one with a type parameter counts for none. A `notification.Routes` passes, and an interface isn't decided. `Mail` comes before `Channels`, and each later report is the next panic once the ones before are fixed. | Oracle | `channel/channel.go`. Controls "a notifiable in an interface can't receive a channel", "a notification.Routes can't receive a channel", "a method of a notifiable counts with any signature", "a notification that can't be delivered has no want", "a notification that is sent has a want". |
| Z2 | The messages are those that a method `Messages(context.Context, N) (notification.Messages, error)` returns beside a nil error, in a literal or in a variable of its own. A value in the variable counts until a later statement replaces it, and only when a return with a nil error may follow it. An `Email` of an interface type may be nil. | Oracle | `channel/channel.go` (`Chosen` to `Named`, `NoMail` to `Restarted`), `channel/unsure.go` for what isn't followed. Controls "a value in a list with an index isn't read", "a variable's declaration isn't read", "an email that is replaced is sent", "a list that is replaced is sent", "messages that start again keep their first values", "an email that is nil is sent". |
| Z3 | A message in `Channels` whose exact type no channel has panics for each notifiable (`notification/notification.go:319`). That is certain for a nil. A pointer to an `sms.Text` or a `slack.Message` has a channel only when the application makes one for the pointer. The analyzer sees that in the notification's package only, so there a report could be false. Any other type may have a channel, a `string` and a `mail.Message` included. | Oracle | `channel/channel.go` (`Pointed` to `Missing`), `ownchannel/ownchannel.go`. Controls "a nil has a channel", "a pointer to a message has the message's channel", "a channel of the package for a pointer isn't seen", "a channel for one pointer sends another", "any generic function makes a channel". |
| Z4 | A report on a route says what the framework does with it once a notification has a message on its channel: it panics (`notification/channel.go:73`), since the route must be of the channel's exact type. Without such a message the framework never reads the route, so the words, which are of the route alone, are true, and no send panics. | Oracle | `ondemand/ondemand.go`, `TestARouteIsReadForAMessageOfItsChannel`. Controls "a route in an interface has a type", "a route without a constant name is read", "any map holds routes". |
| Z5 | The channels are those that every application has. The notifier adds `mail` itself, and `laravel.New` lists `sms.Channel` and `slack.Channel`. Another channel with one of their names or message types stops the start (`notification/notification.go:134`, `:136`). | Test | `TestChannelsAreTheFrameworks` compares each call of `notification.NewChannel` in the framework, and `TestListedAreRegistered` the list in `laravel.New`. Controls "a channel takes another route than the framework's", "a channel that laravel.New registers isn't listed". |
| Z6 | There is no report on a method that isn't a notification's, on messages that come with an error, on a variable that the method uses in another way, in a function literal, or on a method that the package calls itself outside its tests, as a notification that wraps another does. A call through an interface isn't seen. | Test | `channel/unsure.go`, `channel/channel_test.go`. Controls "a method that takes many notifiables is a notification's", "a function called Messages is a notification's", "a method of another name is a notification's", "a method without a context is a notification's", "a method that returns other messages is a notification's", "a method without an error is a notification's", "messages beside an error are sent", "a function literal's return is the method's", "a variable that another function gets keeps its value", "a function that isn't append appends", "an append to another list keeps the variable's", "a value that is only returned with an error is sent", "a return doesn't end the statements after a value", "a case of a switch has no statements of its own", "a case of a select has no statements of its own", "a list given with ... is a message", "an email in an interface isn't nil", "a method that the package calls is only sent", "a test that calls a method hides its report". |

The `event` and `broadcastchannel` analyzers follow. `event` reports in our words, since the framework says nothing. `internal/event/given` finds the events and the listeners of a package, and `internal/event/optional` and `internal/event/listener` check them. `broadcastchannel` gives the panics of `routing.Channels`, which `internal/event/pattern` mirrors, and has words of its own for an encrypted channel, and for a parameter that a pattern doesn't have, which `internal/event/parameter` finds, and for a channel that comes too late, which `internal/event/shadow` finds. They need no Lean model either: a report is a lookup of one type, or one pass over the parts of one or two constants.

| id | statement | status | evidence |
| --- | --- | --- | --- |
| Z7 | A report on the signature of a method means that the framework never calls it, on any event of the type. It asserts the event to an interface with the method alone (`broadcast/broadcast.go:366` to `:394`, `:519`, `event/event.go:297`), which holds only for the exact signature, where an interface without methods is `any`. The assertion fails without a word, and the framework goes on as for an event without the method. Without `BroadcastWith`, the payload is the event itself (`:378`). When it is a struct that `json/v2` encodes as an object of its fields, every subscriber receives those that the method leaves out, and the report says so. An event of another kind is refused (`:484`, `:487`), or writes its own JSON, so its report says only what the payload is. The report is at the method, once, for a `Broadcast` method of a type that has `BroadcastOn() []broadcast.Channel`, as a value or as a pointer. For `BroadcastOn` and `AtDispatch`, and for a method of an embedded type that isn't an event itself, only a dispatch shows that the type is an event, so it is at the first one in the package. | Oracle | `method/method.go`. `TestAnOptionalMethodOfAnEventIsNeverCalled` dispatches each event in a transaction, where alone the framework asks for `AtDispatch`, and notes what it calls. `TestAnIgnoredBroadcastWithSendsTheWholeEvent` reads the payload, or the error, of each of `Shapes`. Controls "an event that json/v2 refuses shows its fields", "any ignored method sends the whole event", "a struct whose marshal method writes it shows its fields", "a list shows its fields", "a struct without exported fields shows them", "a method of a type that an event embeds isn't checked", "a method that an event declares is reported at its dispatch too", "an event that only a pointer broadcasts is none", "a method of the framework's signature is reported", "the signature of AtDispatch isn't checked", "the signature of a method with a pointer receiver isn't checked", "a pointer has the methods of its value only", "two results have no parentheses", "a report names the pointer to an event", "an interface without methods isn't any", "an interface with methods is any", "an ignored method is reported at each dispatch", "an event's method that is never called has no want", "an event's method that is called has a want", "the subscribers of an event get no more than its BroadcastWith gives". |
| Z8 | A report on a pointer receiver means that a value of the type is given to `event.Dispatch`, to a dispatcher's `Dispatch`, or to a broadcaster's `Event`, whose method set lacks the method, so that the assertion of Z7 fails. A value whose `BroadcastOn` has a pointer receiver isn't broadcast at all, so its other `Broadcast` methods have no report. A broadcaster runs no listener, so it doesn't read `AtDispatch`. The fix is a value receiver, and not a pointer to the event, for which another listener would run. | Oracle | `method/method.go` (`Pointed`, `Hidden`, `Renamed`). Controls "a pointer receiver of AtDispatch isn't reported", "a method has a pointer receiver with any signature", "a type that isn't broadcast has the methods of a broadcast event", "an event that goes to a broadcaster only has listeners", "a call of a variable takes an event", "each call that takes an event has two arguments". |
| Z9 | The job of a `laravel.ListenQueued` is asked for `ShouldQueue() bool` in the same way (`laravel/listen.go:153`). Without it, the listener queues a job for every event. The report is at the listener. | Oracle | `method/method.go` (`Queued`), which `TestAnOptionalMethodOfAnEventIsNeverCalled` runs. Controls "a queued listener has no job", "a pointer receiver of ShouldQueue isn't reported", "the signature of ShouldQueue isn't checked". |
| Z10 | There is no report on a method with a purpose of its own: a `Broadcast` method of a type that isn't broadcast, a `BroadcastOn` that gives no `broadcast.Channel`, an `AtDispatch` that gives no `bool`, unless it takes and gives nothing, and a method with another signature that the package calls itself outside its tests. A call in another package isn't seen. | Test | `method/unsure.go`, `method/method_test.go`. Controls "a method of a type that isn't broadcast is an event's", "a function called BroadcastWith is a method", "a BroadcastOn of any signature is meant for the framework", "an AtDispatch that takes and gives nothing has a purpose of its own", "an AtDispatch that takes a time is meant for the framework", "an AtDispatch that gives a number is meant for the framework", "a method of another purpose is meant for the framework", "a method that the package calls itself is reported", "a call of a generic event's method isn't seen", "a method of a generic event is another than its declaration's", "a test that calls BroadcastWith hides its report". |
| Z11 | A listener runs only for events of exactly its type, unless that is an interface (`event/event.go:107`). The `model` package dispatches `Created[T]`, `Updated[T]`, and `Deleted[T]`, each as a value, where `T` is the model of the write (`model/write.go:56`, `:411`, `:448`, `:671`), and it panics first when `T` isn't a struct (`model/model.go:229`, `:232`). So a listener for the event of a pointer, or for a pointer to the event, never runs, unless the application dispatches such an event itself. So there is no report when the listener's package, or one that it imports at any depth, dispatches one, or makes one, which a helper may dispatch. With a dispatch in any other package the report is false. | Oracle | `listener/listener.go`, which `TestAListenerForAPointersEventNeverRuns` runs, and `TestNoWriteOfAPointerDispatchesAnEvent`. `listener/unsure.go` for the rest. Controls "a literal of an event isn't one that a helper may dispatch", "a pointer to a literal of an event isn't one that a helper may dispatch", "a variable of an event isn't one that a helper may dispatch", "an event that the package dispatches itself has no listener", "a package that dispatches one event dispatches all", "any generic event is the model package's", "any generic function makes a listener", "a listener for a pointer to an event runs", "a pointer to a pointer is no pointer to a model", "an alias of a model's event is another event", "a type parameter is no model", "any type is a model", "a listener for a model's event never runs", "a listener that never runs has no want", "a listener that runs has a want". |
| Z12 | A constant pattern given to a method of `routing.Channels` is read as `add` reads it (`routing/channels.go:144` to `:159`): each part between dots is a `{parameter}` whose name no other has, or the name of a channel (`broadcast/broadcast.go:141`). The first part that is neither gives the panic, which stops the boot. A route's path has another parser, `routepattern.Parse`, and the two share only what a parameter's name is, which `internal/route/uri` holds (R1). | Oracle | `pattern/pattern.go`, `pattern/unsure.go`. Controls "a call of a variable takes a pattern", "the receiver of a method expression is the pattern", "a type argument hides a method expression", "a pattern that isn't constant is read", "a channel name has any character", "a parameter of a channel needs no closing brace", "a parameter of a channel has any name", "a parameter of a channel may repeat", "a part of a channel may be empty", "a channel name may have 201 bytes", "a channel name can't have 200 bytes", "a channel name can't have a semicolon", "a pattern that stops the boot has no want". |
| Z13 | The lists are the framework's: the optional methods and their signatures, the functions that take an event, those that make a listener, the events of the `model` and the `auth` package, and the methods that take a pattern. | Test | `TestMethodsAreTheFrameworks`, `TestTakersAreTheFrameworks`, `TestMakersAreTheFrameworks`, `TestModelEventsAreTheFrameworks`, `TestAuthEventsAreTheFrameworks`, `TestRegistrationsAreTheFrameworks`. Controls "an event's method gives another type than the framework asks for", "a dispatch of an event isn't listed", "a function that makes a listener isn't listed", "the model package dispatches no Deleted", "a method that takes a pattern isn't listed". |
| Z14 | A report on a private channel whose pattern starts with `encrypted-` means that its callback never runs. `(*routing.Channels).authorize` refuses each name that starts with `private-encrypted-` before it looks for a pattern (`routing/channels.go:206`, `:211`), and nothing else reads the patterns. A presence channel's name isn't refused. The words are ours: the log says that only private and presence channels need authorization. A pattern that starts with `private-` or `presence-` isn't reported, since it works when the event and the browser repeat the prefix too. | Oracle | `subscribed/subscribed.go`, whose channels `TestNoOneSubscribesToAReportedChannel` subscribes to. Controls "a private pattern may start with encrypted-", "a presence pattern can't start with encrypted-", "a channel is named encrypted- twice", "a channel is given a name that stops the boot", "a pattern that no one can subscribe to has no want", "a pattern that repeats the prefix has a want". |
| Z15 | A report on a parameter means that what the callback reads is always empty. `authorize` sets only the parameters of the pattern (`routing/channels.go:223`), and the framework serves the channels of an application at `/broadcasting/auth`, which has none (`router.go:52` to `:61`). `PathValue` gives `""`, `PathInt` a 404, and `FromRoute` and `FromRouteBy` a `*db.NotFoundError`, or a query for an empty key (`model/route.go:139`). A 404 becomes a 403 (`routing/channels.go:259`). A `FromRoute` without a name reads that of its model in snake case (`model/route.go:95`), whatever the model's `RouteKeyName` returns. The report is at the read, or, for channels that a function of another package registers, where the application is given that function, and then it gives the file and the line of the read. It names the parameters that the pattern has, tells to read one unless the callback does so already, and offers to add one to the pattern only when a pattern can have it. | Oracle | `subscribed/subscribed.go`, `authorized/authorized.go`, by the same test, and `TestReadersAreTheFrameworks`. Controls "a function that reads a parameter isn't listed", "the channels of a package aren't read", "the channels of laravel.Routes aren't read", "the parameter that FromRoute infers isn't known", "a model's route key hides its parameter", "a report on a function's channels stays in its package", "a pattern's one parameter isn't named", "a name that FromRoute infers is read", "a pattern without parameters has one", "a pattern can have a parameter of any name", "a callback that reads the pattern's parameter means that one", "one of several parameters is renamed", "a report in another package doesn't say where the read is", "a parameter that no pattern has has no want", "a parameter that the pattern has has a want", "a function's channels in another package have no want". |
| Z16 | There is no report when the parameter may be there: when an application may serve the channels on a route with parameters of its own, as at `/{tenant}/broadcasting/auth`, which holds for a function that a package gives channels itself, and for one that no application is seen to get; when the package that gives the application its channels calls `SetPathValue`, or imports one that does, at any depth; and when a function serves two patterns of which one has the parameter, or may be called by another. Nor when the pattern, the name, or the request isn't known, or when the framework panics first. A middleware that this package doesn't import isn't seen, and there the report is false. What a test does with a callback or a parameter counts for nothing, since `go vet` reads a package with its tests. | Test | `subscribed/unsure.go`, `authorized/authorized.go`, `rerouted/rerouted.go`, `tenanted/tenanted.go`, `subscribed/subscribed_test.go`, `authorized/authorized_test.go`. The oracle runs channels on such routes, and behind such a middleware (`TestAMiddlewareGivesAChannelItsParameter`). Controls "a field of any type registers channels", "any field of laravel.Routes registers channels", "a function of another package registers the channels of an application only", "a function of the package registers the channels of an application only", "a package that sets a parameter doesn't", "a package without channels has some", "a package that imports one that sets a parameter doesn't", "a middleware's package isn't read", "a package imports what its tests do", "a test that sets a parameter hides a report", "a test that calls a callback hides its report", "a test serves the channels of the program", "a parameter that is read twice has two reports in another package", "a call gives a package's channels as its first argument", "a call gives a FromRoute its request as its first argument", "a function that no application is seen to get is given to one", "an exported callback has no other caller", "a callback that the package calls has no other caller", "a callback of two patterns has only the first", "a method is a callback of its registrations only", "any channels are the application's", "a callback of a pattern that isn't constant is read", "a callback that never runs reads a parameter", "a changed request or channels is the one given", "another request is the callback's", "a FromRoute with two names reads the first", "a FromRoute of no model reads a parameter", "a type parameter is a model". |
| Z17 | A report on a channel that comes too late means that its callback decides for no name. `match` takes the first channel of the kind whose pattern matches (`routing/channels.go:280`), where a parameter matches each part that isn't empty and a text only itself, so the callback of an earlier channel that matches each of its names decides who may join. The report names that one, and tells to register the narrower pattern first. When a channel that may not be there takes the names before both, the report doesn't say which callback decides, and names no fix. It names none for two patterns with the same names, of which either may be the one that is meant, or when a package registers the earlier one: the channels of `Options.Packages` come first, in their order, and then those of `laravel.Routes` (`router.go:52`, `package.go:754`). Two channels of one kind and one pattern stop the boot (`routing/channels.go:140`), in the framework's words, and a call that registers several again has the report of the first. When one of the two is in another function, the report is at its call, or where the application is given it, with the file and the line. | Oracle | `shadowed/shadowed.go`, where `TestAnEarlierChannelDecides` notes whose callback decides, and `TestAChannelThatIsRegisteredTwiceStopsTheBoot`; `pattern/pattern.go`. `TestCoversIsWhatEachNameShows` compares `covers` with the names of random patterns. Controls "a text of a pattern matches any part", "a parameter of a pattern matches only itself", "a private channel takes the names of a presence channel", "a private and a presence channel of one pattern stop the boot", "a channel that is registered twice only comes too late", "one of two patterns with the same names is the wrong one", "an application can register a channel before its packages", "a channel that comes too late is reported in each caller", "a report on two channels here gives their places", "a channel of another function is here", "a package's channels aren't compared", "a generic package registers no channels", "a block in a function registers no channel for certain", "the channels of another package's function aren't known", "the channels of laravel.Routes come after no package's", "a channel that comes too late has no want", "a channel that comes first has a want", "a channel that is registered twice has other words", "a channel that may be there decides nothing", "a channel that comes later takes the names first", "a call that registers channels again has a report for each", "a channel in an if stops the boot". |
| Z18 | There is no report when the order isn't certain: when the earlier channel is in an `if`, a loop, or a function literal, after a possible `return` of a function that is called, or when the function has a `goto`; when the channels are assigned again, or are of two variables; when a pattern isn't constant; and when a package is in a variable or an interface. Nor when both channels have one callback, which decides all the same, when they are of two kinds, when the later pattern has a name of its own, or in a test. | Test | `shadowed/unsure.go`, `shadowed/shadowed_test.go`, `shadowed/shadowed.go`, `pattern/pattern.go`. Controls "a pattern matches a name with more parts", "a callback for two channels never decides for the second", "two callbacks without a name are one", "a channel in an if is always there", "a channel that a function may not register is always there", "a function that may return registers all its channels", "a package that may register no channel does", "a goto passes no channel", "channels that are set again keep what they had", "two tables of channels are one", "a pattern that isn't constant takes names", "a pattern that stops the boot comes too late", "a test of the order of channels has reports", "another registrar's channels are the package's", "a helper registers channels on another table". |
| Z19 | The `auth` package dispatches each of its events that have a type argument, but `Registered`, as a value whose type argument is the user type of a guard (`auth/guard.go:554`), which is an `auth.Authenticatable`. So a listener for the event of any other type never runs. Neither does one for a pointer to the event, or for the event of a pointer to a user: `auth.ModelUsers` fails for it (`model/model.go:229`). Only a `laravel.Users` of the application's own could find such users. So there is no report when the listener's package uses `auth` or `laravel.Users` with the pointer, when only the pointer has the methods, or when the package, or one that it imports, dispatches or makes the event itself, as in Z11: `auth.Via` dispatches nothing, so an application with tokens may. A guard in another package, or a dispatch in one that the listener's doesn't import, makes the report false. | Oracle | `signedin/signedin.go`, which `TestAListenerForAPointersUserNeverRuns` runs, `signedin/unsure.go` for the rest, and `TestAuthEventsAreTheFrameworks`. Controls "the auth package dispatches no LoggedIn", "an event of a user that the package dispatches itself has no listener", "a type parameter is no user", "any type is a user", "a user whose pointer has the methods never logs in", "a listener for the event of a user never runs", "a guard for a user is one for its pointer", "a pointer that the package logs in never logs in", "a listener for an event is a guard", "an application's own event is a guard", "a laravel.Users is no guard", "a guard for one type is one for all", "a listener for a pointer to a user has no want", "a listener for a user has a want", "a dispatch of an imported package isn't seen", "a dispatch of a package that an imported one imports isn't seen", "an alias of an event is another event in a fact", "a pointer to an event is the event in a fact", "a package that dispatches one event of a type dispatches all". |
| Z20 | A report of `queuedmessage` means that the message is delivered at once, and that the calls named in it have no effect. Only `Queue`, `QueueEmail`, and what a `Notifier` queues with read what `Delay`, `OnQueue`, and `OnConnection` set (`mail/queue.go:112`, `notification/queue.go:94`, `sms/sms.go:307`). The method that the report names takes the same arguments. The calls and the `Send` are one chain. One that is given a constant zero, or an empty name, sets nothing, and isn't named. A file of a test has no report. | Oracle | `TestAMessageWithADelayIsSentAtOnce` runs each case of `delayed/delayed.go` with fakes for the providers. `TestOnlyTheQueueReadsThePlacement` reads the framework's source. Controls "a text message has no queue", "any call before Send places a message", "a delay of zero is lost", "the empty queue is a queue", "the delays of a test are read", "the calls before Send are named from the last", "two calls before Send are one", "the fix for a SendAll is Queue", "OnQueue doesn't place a message", "a delayed email that is sent has no want", "a queued email has a want". |
| Z21 | A report of `slackaction` means that a click runs nothing. `Bot.interaction` looks the action up by the name that Slack sends back (`slack/action.go:337`), and an application has only the actions of `Options.SlackActions` and of `Registrar.SlackActions` (`laravel.go:563`). The name is what `ActionName` returns, or the path and the name of the type, without the `*` of a pointer (`slack/action.go:413`). A fact says what each package uses and lists, with all that it imports. A button of another package is reported at the list, with its file and line, and each action once. The report names no fix when the options are those of another package, which may not be able to import the action. | Oracle | `TestAClickOnAnUnlistedActionDoesNothing` posts each button and menu of `clicked` and clicks it. Then it lists the reported actions, and each must run. `TestCarriersAreTheFrameworks` finds the types with an `Action`. `TestReportsAreInTheirPackage` runs the analyzer with the facts that `go vet` gives. Controls "an unlisted action has no want", "a package without Slack isn't read for its options", "the name of another package's action isn't known", "a pointer to an action has a name of its own", "an ActionName with an argument names an action", "a package lists no actions", "a list of another package isn't found", "a nil list of actions isn't known", "a spread list of actions is one action", "a users menu has no action", "a package passes on nothing of its imports", "a button is reported in another package", "each button of an action has a report", "the fix lists a value for a pointer", "the fix lists an action in a package that can't import it", "the fix names an unexported action", "the fix writes a number as a struct". |
| Z22 | There is no report when the action may be listed: when any list of the application isn't read, as one that a function returns, that code changes, or that has an action whose type or name isn't known. Nor is there one for an action without a known type or name, in a file of a test, or when no package has the options of an application. Options without a list count only when they have `Routes`, since those of a command answer no click. A package that only a test imports is no part of the program: its lists and buttons don't count. | Test | The packages under `clicked/unread` and `clicked/notifications`. Controls "a list of actions that init adds to is whole", "a list that is assigned later is whole", "an action of any type is known", "a listed action without a known name is another", "one unknown list leaves the others certain", "an action of a type without a name has a declaration", "an ActionName without a body returns a name", "a bare return of an ActionName has a value", "a number is a name of an action", "a computed name of an action is a constant", "a button of a test is posted", "the options of a command answer clicks", "a button without an application does nothing". Control "what only a test imports lists an action". |
| Z23 | A report of `mailbody` means that the field's text is in no email. `bodies` sets the HTML from `View` over `HTML` when `View` isn't empty, and renders `TextView` only when `Text` is empty (`mail/mail.go:458-477`). `Render` reads no other field of the message's bodies. There is no report when the winning field may be empty, or when code may change the message before the framework gets it, as any code but a test may that builds a mailable through an interface, or reads one with a type assertion. What a function returns has a report only in a package that gives that email to the framework, which a fact on the function tells of it, since another package may wrap the mailable. | Oracle | `mailbody/mailbody.go`, `mailbody/decorated/decorated.go`, `mailbody/opened/opened.go`, `mailbody/mails/mails.go`, `mailbody/outbox/outbox.go`, `mailbody/plain/plain.go`. `TestABodyThatAnotherReplacesIsNotSent`. Controls "a View that may be empty replaces the HTML", "a Build that the package calls is read", "an email that a test builds is changed", "an email is sent as it is without a call of the framework", "an email that another package sends has no fact". |
| Z24 | A report of `slackaction` on an `ActionName` means that no click runs the action: a button carries the name with a `#` after it (`slack/action.go:399`), and `Bot.interaction` takes what comes before the first `#` for the name (`slack/action.go:333`). The method is one that a type whose value or pointer is a `slack.Action` has, and returns a constant. A test has no report. | Oracle | `hashed/hashed.go`, whose actions `TestAClickOnANameWithAHashRunsNothing` clicks. Controls "an ActionName without a # is reported", "an ActionName of a type that is no action is reported", "an ActionName of the pointer alone names the value", "an ActionName in a test is reported". |

## Y. JSON values

The values that the framework stores as JSON with `encoding/json/v2`, in every area. The `jsontype` analyzer reports one that the package can't encode, one that it encodes and can't decode, and one that loses a field. Today it reads the jobs and callbacks of `go.laravel.com/queue`, and what `go.laravel.com/workflow` stores of a run. `internal/json/encode` and `internal/json/decode` walk the type, and `internal/json/given` the literal in the call. None of the three knows anything of the framework. `internal/json/job` and `internal/json/run` find the values, and `internal/json/stored` writes the reports. A line of `fields.go`, `arshal.go`, or `arshal_*.go` is one of `encoding/json/v2` in Go 1.27.3. Fixture paths are under `testdata/json/`.

| id | statement | status | evidence |
| --- | --- | --- | --- |
| Y1 | A report on a job, or on a callback of a batch or a chain, means that every dispatch with it fails as the queue encodes it (`queue/queue.go:611`, `:643`), before it is stored, run, faked, or left to a transaction, on each connection. The error goes on with words of `encoding/json/v2`, which picks "cannot" or "unable to" at random as the program starts, and which names the place as a JSON pointer. So the words are ours: the path of the field in Go, its type, and what to do, or json/v2's own reason for a struct whose fields it refuses. The suggested `int64` for a `time.Duration` is what json/v2 encodes, and what the public applications store. | Oracle | `TestAJobThatCantEncodeFails` dispatches each case of `encode/encode.go` on an application that lists the job. One with a want must fail with the queue's prefix, at the type and for the reason that the want names. One without must run. Controls "a dispatch that can't be encoded has no want", "a dispatch that is encoded has a want", "a report names another type than the framework fails on", "a callback has the words of a job", "a report names only the last field", "a report on a job tells to take out a field", "an element of a job is a field", "a report on an element tells to take out a field", "the JSON page shows a report the analyzer doesn't give". |
| Y2 | The walk finds a type only where every value has it: in a field of a struct that no value leaves out, and in an array with elements. So no value of a type with a report encodes, whatever takes the place of a type parameter or of another type that the analyzer doesn't know. When the walk finds nothing, and knows each type, some value encodes, so a report would be false. The path of a report leads to the type that it names, which json/v2 refuses. | Lean + diff | `Json.Encode.sound`, `complete`, `place`, with `skip_needed`, `empty_needed`, and `nil_needed` for the guards, and `sound_witness` for the hypotheses. `TestFindAgreesWithLean`, on the types of `internal/json/encode/testdata` and on generated ones. Controls "generated types pass with an array without elements", "generated types pass with each field always there", "the Lean model encodes every type". |
| Y3 | The rules are those of `encoding/json/v2` in Go 1.27.3: which types have no form (`arshal_default.go:1973`, `arshal_time.go:59`), which it lets encode themselves (`arshal_methods.go:34`), which fields of a struct give a member (`fields.go:80`), which one of several with one name stays (`:304`), what it refuses in a struct whatever its value (`arshal_default.go:1133`), which fields it refuses for a `string` option (`:1106`), and what `omitzero` and `omitempty` leave out (`:1157`, `:1178`). The framework gives `json.Marshal` no option (`queue/job.go:410`, `:417`), and json/v2 has none in GODEBUG. A program can't turn the package off: without `GOEXPERIMENT=jsonv2`, which is on by default, the framework doesn't build. | Test | `TestFindAgreesWithJSON` gives a type for each rule, and generated ones, to the json/v2 of the Go that runs the test, with the zero value and with others. A type that `Find` reports must fail with each, at that type and for that reason. The zero value of any other must encode. So the test fails with a Go that changes a rule, such as one that gives a `time.Duration` a form (go.dev/issue/71631). Controls "a string option passes on any field", "a string option comes before omitzero", "a string option fails a type that encodes itself", "a string option passes on a time.Time", "a string option fails a type parameter", "a string option passes on a bool", "a string option passes on a string", "a string option fails a string that is left out", "a string option passes on a struct", "a string option passes on an array with omitempty", "a string option passes on an array without elements", "a string option passes on a list", "a string option passes on a map", "a string option passes on an interface", "a string option fails a list that is left out", "a type that encodes itself never does", "a type has no marshal method of its pointer", "an array without elements has one", "a field that a value may leave out is always there", "a time.Duration is a number", "any int64 is a time.Duration", "a func has a form in JSON", "a chan has a form in JSON", "a complex number has a form in JSON", "an unsafe.Pointer has a form in JSON", "a field tagged - is encoded", "an unexported field may have a json tag", "an unexported field isn't left out", "an embedded field may have any type", "an embedded field may have options", "a struct in an embedded one isn't read", "an embedded pointer to a stored struct is never nil", "a struct in an embedded pointer is always there", "a field of an embedded pointer is always there", "omitzero leaves no field out", "omitempty leaves a field out", "two fields of a struct may have one JSON name", "a field without a name in its tag has none", "a deeper field of one JSON name stays", "two embedded fields of one JSON name stay", "two embedded fields of one JSON name in their tags stay", "a JSON name of a tag gives way to a field's own", "a field hides itself", "an embedded struct's fields come last", "a struct with only unexported fields encodes", "a struct without fields doesn't encode", "a struct whose fields are all tagged - doesn't encode", "a format option passes", "a format option comes before another mistake in the struct", "the last format option is the one that fails", "a format in quotes isn't read", "an option that json/v2 doesn't know isn't read", "a refused struct is the one around it". The report has the reason in parentheses, and then the fix: at the struct that json/v2 refuses, or, when that is of another module, at the last field before it that is the user's (`lastOurs`). `encode/encode.go` has the fixes too (`Mended`). A fix leaves no field that is stored without an error only while it is empty, such as a `*sql.DB` (`given.Keeps`). Controls "a struct of any package has fields to export", "any type can be declared as a struct", "a chan is a complex number", "a func is a complex number", "an unsafe.Pointer is a complex number", "a field in an interface's value is no one's to change", "a field that holds an interface is the user's", "a field of another module's struct can be left out", "a report names no other field to leave out", "the worker reads an interface's value back once its fields are exported", "a name exports an embedded field", "a name gives a time.Duration a form", "a name lets an interface be decoded", "a type that encodes itself can be embedded without a name", "an embed option leaves room for a name", "an unexported type encodes itself under a name", "a want has another reason than json/v2 gives", "a want has another reason than json/v2 gives for a value in a call", "a service can be stored once its field is exported", "a blank field can be exported", "a step has a place to make a service in", "a step has a place to set a field in", "a report names each of many fields", "a service with a tag can be exported", "a service with a JSON name of its own is stored", "a service without its option is stored", "a struct with a service can be embedded", "a field that fails with a report has to go", "every name has an upper case", "a length of time of another module can be another type", "the argument of a generic type is no one's to change", "the value in an interface has the type of its struct", "a service in a struct is stored", "a type that encodes itself is stored with its fields". |
| Y4 | There is no report where json/v2 fails for a reason that `Find` doesn't read, since its words would then be wrong: a tag that json/v2 can't parse, such as `json:"id, omitempty"`, and an embedded type that encodes or decodes itself. The struct is then unknown, and a report may name a later field of the struct around it, which fails too. An unexported embedded struct with a JSON name is read, unless json/v2 would need a method of it: `IsZero` for `omitzero`, or one of the above. | Test | The types called `Missed` in `internal/json/encode/testdata`, which json/v2 must refuse and `Find` must not report. Controls "a tag that isn't read is taken as it is", "an embedded type may encode itself", "an embedded type may decode itself", "an option that looks like one of json/v2's is unknown to it", "an option with a space is unknown to json/v2", "an option may be given twice", "an option may come after a format", "a name in a tag may have quotes", "a tag may have invalid UTF-8", "an embed option passes on any field", "an unexported embedded field with a JSON name may have any type", "an unexported embedded field with a JSON name isn't read", "an unexported embedded field may encode itself", "an unexported embedded field may decode itself", "an unexported embedded field may tell that it is zero", "an IsZero method counts without omitzero". |
| Y5 | A job with a field tagged `queue:"model"` is stored as a struct of its exported fields, with the key of each model (`modelsOf`, `queue/models.go:83`), so neither its `MarshalJSON` nor its unexported fields count. The type of the key isn't read, so nothing is said of the field: a `string` option on it is fine when the key is a number. A job with another `queue` tag, an unexported or embedded model, or an embedded field beside a model stops the boot, and has no report. | Oracle | `Welcome`, `Encoded`, `Keyed`, and `KeyedPointer` of `encode/encode.go`. `encode/unsure.go` for the rest (analysistest only). Controls "a job with a model is encoded as it is", "a job's model is encoded", "the key of a job's model is an interface", "a queue tag may have any words", "a model field may be unexported", "a model field may be embedded", "a job may embed a struct beside a model", "a job with a model keeps its unexported fields". |
| Y6 | The analyzer reads the jobs of J2 that are dispatched, and the callbacks given to a batch's `Then`, `Catch`, and `Finally` and a chain's `Catch`, which don't take a slice as the callbacks in it. Each call has a report of its own, as for a job that can't run (J1), and it names the first field that fails for a reason of Y3. | Oracle | `TestCallersAreTheFrameworks` finds the methods in the framework's source. `encode/encode.go` has a case of each. Controls "a function that takes callbacks isn't read", "a slice of callbacks is the callbacks in it", "callbacks aren't encoded". |
| Y7 | There is no report on a job that isn't encoded: one that is only listed, and one that can't run, or a callback that can't be called, which fail first (`queue/queue.go:602-608`). `queuejob` reports a job that can't run, so one mistake is reported at a time. Nor is there on a pointer that may be nil, which is stored as `null` (`arshal.go:229`): any but one written as `&T{}` in the call. Nor on one that J3 leaves out, or whose type's text isn't known (G4). | Test | `encode/unsure.go`. Controls "a listed job is encoded", "a job that can't run is encoded", "a callback that can't be called is encoded", "a job that can't be encoded and whose words aren't known is reported", "a pointer to a job is never nil", "a pointer that a chan gives is never nil", "a pointer to a job isn't read". |
| Y8 | What `workflow` stores is given to `json.Marshal` as it is, without options, so Y2 and Y3 hold for it: the workflow that is started (`workflow/start.go:268`), the result of a step, once its work is done (`workflow/run.go:400`), the output of a run (`workflow/advance.go:194`), and the value that a run is resumed with (`workflow/start.go:342`, `workflow/url.go:71`). A `queue:"model"` tag does nothing on a workflow. The framework decodes each but the output (`workflow/advance.go:274`, `workflow/run.go:240`, `:748`), so an output has no report on what can't be decoded. A workflow that is only listed isn't stored, and one that can't run fails first, and has the report of `workflow` (J8). A report on a step is at the call, and one on an output at the type that `Handle` returns. | Oracle | `TestAWorkflowThatCantBeStoredFails` runs each start, step, output, and resume of `stepped/stepped.go`. One with a want must fail in the framework's words for that place, at the type that the want names, and each other run must complete. `stepped/unsure.go` for the rest (analysistest only). Controls "no package has workflows", "a listed workflow is encoded", "a workflow that can't run is encoded", "a start through a variable is read", "the step of a task isn't encoded", "the value of a resume URL isn't encoded", "each resume has three arguments", "a step's work is its second parameter", "a function called Handle is a workflow's", "each method of a workflow gives its output", "a workflow that can't run has an output", "what is never read must decode", "a run whose output fails has no want", "a run whose output is stored has a want", "a step that can't be read back has no want". |
| Y9 | A report that a type can't be decoded means that json/v2 encodes each value of it, unless it fails for another reason, and that it decodes none of what it wrote. A type that writes itself with `MarshalText` or `AppendText`, and has no method for JSON, is stored as a string (`arshal_methods.go:176`, `:204`). `json.Unmarshal` gives a string to a type only through a method, or when the type is a string or a list of bytes (`arshal_default.go:281`, `:424`), or a number in a field with a `string` option. The walk to the type is that of Y2, but for fields that `omitempty` may leave out, since the text may be empty. It has no Lean model of its own: with "can't be decoded" for "refused", it is that of `Json/Encode.lean`. | Test | `TestFindAgreesWithJSON` of `internal/json/decode` gives a type for each rule, and generated ones, to the json/v2 of the Go that runs the test. No value of a reported type may decode, and the first must fail at the type that the report names. The zero value of any other must decode. The jobs of `restored/restored.go` too, which the oracle runs. Controls "a type that writes text for itself decodes", "a type with MarshalJSONTo writes text", "a type with MarshalJSON writes text", "a method that writes text has any signature", "AppendText writes no text", "UnmarshalJSONFrom reads no text", "UnmarshalJSON reads no text", "UnmarshalText reads no text", "a type that decodes itself is read for its fields", "a string takes no text", "a slice of bytes takes no text", "an array of bytes takes no text", "any list takes text", "an array without elements has one to decode", "a field that a value may leave out is decoded", "a field with a string option takes no text", "a report on what can't be decoded names only the last field", "omitempty leaves nothing out of what is decoded", "a type that can't be decoded has no report". |
| Y10 | A report on a value in an interface means that this call fails, or that what it stores can't be read back. The literal in the call sets the field, so the interface isn't nil. When json/v2 can't encode the type of the value (Y3), the call fails, for a field of type `any` too. When it can, and the interface has methods, the worker or the run fails, since a nil interface with methods takes no value but `null` (`arshal_default.go:1921`). A value is certain not to be written as `null` unless it is a pointer that may be nil, or has a `MarshalJSON` or a `MarshalJSONTo`. The queue fails such a job for good (`queue/job.go:433`, `queue/worker.go:484`), and logs the error of a callback (`queue/batch.go:327`). A run fails before its workflow is read, so its `Failed` isn't called (`workflow/advance.go:94`). The literal is read in the fields that are always stored, in structs, pointers to literals, slices, and arrays. A model of a `queue:"model"` field isn't stored, and isn't read. One call has one report, in the order in which the framework comes to the failures: the type can't be encoded, the value can't, the type can't be decoded, the value can't, a field is lost. | Oracle | `TestAJobThatCantBeReadBackFails` dispatches each case of `restored/restored.go` on the sync connection, which stores the job and reads it back (`queue/worker.go:594`). `TestAWorkflowThatCantBeStoredFails`. `restored/unsure.go` for the rest (analysistest only). Controls "an element is a field of what holds it", "a value in an interface has a field without a name", "a value has a name before its fields", "a pointer to a struct has no fields on the way", "the key of a job's model holds the model", "a value from a chan is a pointer to a literal", "a pointer in a job isn't read", "a literal of a type that encodes itself is read", "a literal of a type that decodes itself is read", "a slice in a job isn't read", "an array in a job isn't read", "a list with indexes is read", "a field that isn't stored is read", "a field that may be left out is read", "an interface in an interface is a value", "a nil in an interface is a value", "a pointer in an interface is never nil", "a pointer in an interface can't be encoded for what it points to", "a report names the last value that can't be encoded", "a report names the last value that can't be decoded", "an interface without methods can't be decoded", "a value that may write null can't be decoded", "a value that writes text may write null", "an element that can't be decoded is a field", "the elements of a list have one type", "a report tells to declare a type that can't be decoded", "a slice of jobs is a job", "a value that can't be encoded has the report of one that can't be decoded", "a job that can't be read back has no want", "a job that is read back has a want", "a report names another type than the worker fails on", "a job that can't be read back has the words of one that can't be encoded". |
| Y11 | A report that a call loses a value means that the literal in it sets an unexported field, and that the job, the callback, the workflow, or the value of a resume is read back without it. json/v2 skips such a field without a word (`fields.go:427`). There is none when the value is a zero, when the field has the tag `json:"-"`, which says that it isn't stored, or when the type encodes or decodes itself. A dispatch calls `JobOptions`, `UniqueID`, and `DebounceID` on the job before it is stored (`queue/queue.go:613`, `:620`, `:627`), so there is none for a job with one of these whose receiver has a name. A start calls no method of the workflow. | Oracle | The jobs of `restored/restored.go` and the workflows of `stepped/stepped.go` that return `ErrLost` when they run without the field. Controls "a field that the dispatch reads is lost", "a method without a name for its receiver reads the job", "a method with a blank receiver reads the job", "the dispatch doesn't call JobOptions", "the dispatch doesn't call UniqueID", "the dispatch doesn't call DebounceID", "a field tagged - is lost", "a report names the last field that is lost", "a zero is lost", "an empty list is lost", "a list is a zero", "a field that can't be stored should be exported", "a field that holds an interface with methods should be exported", "a type that can't be encoded is read back", "a type that can't be decoded is read back", "a type that only decodes itself is read back", "what a pointer or a list holds is always stored", "a struct of zeros is lost", "a struct is a zero", "an array of zeros is lost", "an array is a zero", "an interface that holds a zero is nil", "a pointer in a list is a zero", "a nil is lost", "a variable is a zero", "an empty string is lost", "a false is lost", "the number zero is lost", "an embedded struct is a field that is lost", "a job with a tag that isn't read loses a field", "a job that runs with its field loses it". |
| Y12 | A run isn't replayed with another value than it first had. `Step` and `Go` give what they decode from the journal's text the first time too (`runStep`, `workflow/run.go:234`), so a result that decodes to something else, such as one with an unexported field, is that from the start. So there is no report on a replay that differs. | Oracle | `TestAStepGivesWhatWasStored` |
| Y13 | A report on a column of a model in a job or a workflow means that it has its zero value there. The field that holds the model has no `queue` tag, so the model is stored as JSON (`queue/job.go:409`), and json/v2 leaves out a field with the tag `json:"-"` and all that is in it. `model.Save` writes every column but the ID and `created_at` (`model/write.go:278`), so it writes the zero over the row's. The methods that are read are those that the framework calls on a value that it has decoded. | Oracle | `TestAHiddenColumnIsLost` runs each case of `hidden/hidden.go` with a user whose row has both columns, and looks at what the case reads and at the row. Controls "a model with a queue tag is stored whole", "a column in a hidden struct is stored", "a job that empties a column has no want", "a report names another column than the job empties", "a job that reads the row has a want". |
| Y14 | There is no report on a model that other code may fill, wherever that is in the method: one whose address is given to any function but `model.Save`, `model.Delete`, and those that load relationships, one that is assigned, one that a pointer in the job shares with other code, and one with a method that has a pointer receiver. Nor on a column that the method sets, on a type that the package neither lists nor dispatches, on one that encodes itself or that Y2 to Y9 report, on a `Save` of a model with an `Updating` method, which may set the column, or on one that only leaves `deleted_at` empty. Nor on a read after a `Save` of the same model, which reads each column of the row back (`update`, `model/write.go:876`), on a model that the job's middleware shares by a pointer, since that runs first, or on a method of a job that is named as a callback's. | Test | `hidden/unsure.go`. Controls "a type that the queue can't run is a job", "a model that another function fills is empty", "a copy of a job has a model of its own", "a column that the method sets is empty", "a hook that runs before a save sets nothing", "Save empties the column of a time", "a saved model is as empty as before", "a copy of a saved model is empty", "a middleware fills nothing", "a job has the methods of a callback". |
| Y15 | The fix `queue:"model"` is named only where the code shows nothing that is lost by it: not beside an embedded field, which `modelsOf` refuses (`queue/models.go:114`), not where any method of the job reads a relationship, or gives the model to other code and it has one, since `restore` reads none (`:299`), not where one uses `db.Connection`, since the row is read from the default database, not beside another field with a model of the same type, since both may be one row at two times, and not for a `Save` in a method that sets no field, which may be there to store what the dispatch changed. A change that the dispatch made and didn't save is lost all the same, and a job whose row is gone is deleted without running (`queue/worker.go:481`). The docs page says both. | Test | `hidden/hidden.go`, `hidden/unsure.go`. Controls "a job that embeds a struct may have the tag", "a job that uses another connection may have the tag", "the tag stores the relationships of a model", "a function that gets the model needs no relationship", "a job that saves its model as it came may have the tag", "two models of one type are two rows", "only the method with the report needs the model". |
| Y16 | A report on a column of a model from the cache means that it has its zero value on a call that finds the model there: every store holds JSON (`cache/cache.go:573`), which leaves out a field with the tag `json:"-"`, and `Get`, `Pull`, `Remember`, and `Flexible` decode it (`cache/cache.go:171`, `:382`, `:405`). Only `Remember` and `Flexible` give a value whole, on the call that makes it. The model is in a variable that the call declares, and is read as that of a job is (Y13 to Y15). A lifetime that isn't positive stores nothing. | Oracle | `TestAModelFromTheCacheLosesItsHiddenColumns` calls each case of `fetched/fetched.go` twice. Controls "a model from Get is read whole", "the cache holds a value that lasts no time", "a method of the cache loses no column", "a copy of a model from the cache is whole", "a model that other code fills is empty". |

## SD. Storage and decimals

The infrastructure area. The `storagepath` analyzer reports a path that every disk of `go.laravel.com/storage` refuses (SD1 to SD4), and `numeric` a text that `go.laravel.com/numeric` can't read (SD5, SD6). `cachelock` reports, in words of ours, work that runs without its lock of `go.laravel.com/cache`, and a lock that is never released (SD9, SD10), `durationunit` a duration without a unit that any package is given (SD7, SD8), and `httpresult` a write over HTTP whose response is dropped (SD40, SD41). `redisclient` reports, in words of ours, a `Close` of a shared Redis client (SD16, SD17). `internal/infra/path`, `internal/infra/decimal`, `internal/infra/lock`, `internal/infra/duration`, `internal/infra/redis`, and `internal/infra/unread` hold six of the checks. Fixture paths are under `testdata/infra/`. There is no Lean model. The first check is the framework's own function, whose source a test compares, and the second calls the framework's function. What is the analyzer's own, the unknown part of a path, is a claim about each text that may stand there, and a test puts many there.
The infrastructure area. The `storagepath` analyzer reports a path that every disk of `go.laravel.com/storage` refuses (SD1 to SD4), and `numeric` a text that `go.laravel.com/numeric` can't read (SD5, SD6), and decimals compared with `==` (SD14, SD15). `internal/infra/path`, `internal/infra/decimal`, and `internal/infra/equality` hold the three checks. Fixture paths are under `testdata/infra/`. There is no Lean model. The first check is the framework's own function, whose source a test compares, and the second calls the framework's function. What is the analyzer's own, the unknown part of a path, is a claim about each text that may stand there, and a test puts many there.

| id | statement | status | evidence |
| --- | --- | --- | --- |
| SD1 | A report on a path is the error that the call returns, or that its list gives, or, for `web.DiskFile` and `web.DiskDownload`, the cause of a 404, or, for an assertion of `laraveltest`, the end of the message that fails the test. It leaves out the start, such as `write /avatars/1.png: `, which has the whole path. `clean` (`storage/storage.go:751`) checks a path before the disk is asked, so no disk takes it, and the call fails each time. What comes first is only the application's own: a context without the application, a disk that isn't configured, an upload that is gone, or a content type that isn't one (`storage/storage.go:581`). The report then holds once that is fixed (S0). | Oracle | `TestADiskRefusesThePath` runs each case of `disk/disk.go` on an application with two local disks, and `TestAnAssertionOnARefusedPathFails` those of `disk/assert.go`. `TestCleanIsTheFrameworks` holds `clean` to the framework's source. Controls "a path may climb", "a refused path's want isn't what the framework says", "a path that a disk refuses has no want", "a path that a disk takes has a want", "a test's assertion that fails has no want", "a test's assertion that passes has a want", "the reasons of a refused path need a row in SITES.md". |
| SD2 | The paths are those of each function of package `storage`, and of each method of `*storage.Disk`, but for `Open` (SD4), the directory and the name of `web.Upload`'s `Store` and `StoreAs`, the path of `web.DiskFile` and `web.DiskDownload`, and that of the three assertions of `laraveltest.Disk`. The directory of a list and the path of `Path` may name no file, which is the root. The last argument of `CopyToDisk` and `MoveToDisk` may be empty, which is the path of the file (`storage/transfer.go:36`, `:45`), but not `.`. A call has one report, on the first path that is refused, as it returns one error. The reason for an upload is that of the directory and the name joined, and is at the directory when it has that reason by itself. | Oracle | `TestArgumentsAreTheFrameworks` reads the functions, the methods, and the places from the framework's source. `disk/disk.go` has a case of each function. Controls "a method of a disk takes no path", "web.DiskFile takes no path", "an upload is stored under no directory", "the name of an upload isn't read", "the destination of a copy isn't a path", "a list of the root of a disk names no file", "the root of a disk is a path to copy a file to", "no path to copy a file to names no file", "a test's assertion takes no path", "the reason of an upload's name is its directory's", "a wrong name of an upload is reported at its directory", "an upload without a directory is under the root's slash". |
| SD3 | A path that is partly constant, by `+` or by the format of `fmt.Sprintf`, is reported only when it is refused whatever the rest is: it starts with a constant slash, or a constant part has a backslash, a control character, a whole `..` segment, or the start of a segment with the kept prefix. The analyzer puts `x` for each unknown part. The directory of an upload is one more case: `StoreAs` drops a slash at its end (`web/upload.go:95`), so `"/" + team` is right when `team` is empty. The reason is the first that the known parts give. When the rest has a mistake of its own, such as a backslash after `../`, the framework may give that one's reason. | Oracle | `disk/disk.go`. `TestAPathWithAnUnknownPartIsRefusedForAnyText` puts each of 64 texts in the place of the rest, between each two of them. Controls "the unknown part of a path is empty", "the slash of a directory that may be empty is certain", "a path is reported that some text makes right", "a sum of paths isn't read", "the verbs of a format are text of the path", "nothing follows the format of a path". |
| SD4 | There is no report on a path in a variable, in a value of another function, such as `path.Join`, or in the arguments of `fmt.Sprintf`, on a call through a variable or by a method expression, or on arguments that are one call of several results. Nor is there on what `fs.ValidPath` refuses, in words that don't say why (`storage/file.go:72`), or on the paths of `mail` and `ai`. | Test | `disk/unsure.go`. In `disk/disk.go`, a call of several results. Controls "any function formats a path", "a function in a variable that makes a path names one", "a function in a variable that takes a path names one", "one call that gives the arguments of a disk has several", "one call that gives the arguments of an upload has several". |
| SD5 | A report on a text is the panic of `numeric.MustParse`, and the error of `numeric.Parse`, without the prefix `numeric: ` (`numeric/numeric.go:113`). The analyzer asks `numeric.Parse` of the version in `go.mod`, which reads nothing but the text, so both say the same. The panic of a package-level variable ends the program as it starts. | Oracle | `decimal/decimal.go`, which the oracle runs. `rate/rate.go` (analysistest only), since a program that imports it ends. Controls "numeric.Parse isn't read", "a report of a decimal keeps its prefix", "a decimal's want isn't what the framework says", "a text that is no decimal has no want". |
| SD6 | There is no report on a text that isn't a constant where it is read, or on another function or method called `MustParse`. | Test | `decimal/decimal.go`, with `unsure` (analysistest only). Controls "any function reads a decimal", "a text that isn't constant is a decimal", "a function in a variable that reads a decimal names one". |
| SD7 | A report of `durationunit` means that a function, a method, or a field of the framework takes the number as a `time.Duration`, which counts nanoseconds. The analyzer reads the parameters, the last of a variadic function included, and the types of the fields, of every package of the framework, so it has no list of them. A lifetime of the cache ends then right after it starts: `MemoryStore` keeps a lock and a value for just that (`cache/memory.go:58`, `:136`), `DatabaseStore` up to the next step of its clock, a microsecond unless the configuration says more (`cache/database.go:234`), and Redis for a millisecond (`redis/cache.go:209`). A `Block` gives up after the first try, or the first few (`cache/lock.go:71`). The report says what the number is, and not what happens then. | Oracle | `TestALockWithoutAUnitKeepsNobodyOut`, `TestAWaitWithoutAUnitFails`, and `TestAValueWithoutAUnitIsGone` run the cases of `unitless/unitless.go` on the `memory` store. `unitless/given.go` has other places (analysistest only). Controls "a function of any package needs a unit", "a field of any package needs a unit", "a method through an interface isn't read", "only the first of the last durations is read", "a list of durations is one", "a duration that is assigned isn't read", "a time that is added isn't read", "a lifetime without a unit has no want", "a lifetime with a unit has a want", "a wait without a unit has no want", "a value without a unit has no want", "a value with a unit has a want". |
| SD8 | There is no report on a duration that isn't a constant, that is made with a unit, such as `time.Nanosecond`, or that may be meant in nanoseconds: one of a millisecond or more that isn't a whole number of days in seconds, up to three years. A constant that the package declares is read there, and one of another package may have a unit unless it has no type. Nor is there one on the number of `*=` and the like, which is a number of times, on the value of a map's key, on a zero or a negative number, on `TimePrecision`, which stops the boot when it is wrong, or on the lifetime of a lock that is only asked about, released, or taken with `RefreshFor`, which don't read it (`cache/lock.go:154`, `:169`, `:203`). A file of a test has no report, of `cachelock` either. | Test | The cases without a want in `unitless`. `TestMethodsAreTheFrameworks` holds the methods of a lock to the source. Controls "a duration of a test has a report", "a lock of a test has a report", "a duration with a unit has none", "a constant hides its unit", "a typed constant of another package has no unit", "each constant has a unit", "a number of times is a duration", "a key of a map is a field", "a zero or less needs a unit", "a month in seconds is meant in nanoseconds", "a million of nanoseconds is a mistake", "ten years of seconds are a mistake", "the precision of a database needs a unit", "a lock that nobody takes needs a lifetime", "no lock needs a lifetime", "a lock of a named store isn't new". |
| SD9 | A report on a `Release` means that it frees nothing. Each `cache.Lock` has a random owner (`cache/lock.go:19`), and `ReleaseLock` deletes the lock only for the owner that holds it (`cache/memory.go:148`, `cache/database.go:179`), so it returns false and no error. The lock is the call's own receiver, or in a variable of a function that starts with the call, and that nothing in the package takes, assigns, or gives to other code. The `discard` store returns true, but it holds no lock. | Oracle | `TestAReleaseByAnotherLockFreesNothing` runs each case of `locked.Releases`, and then asks for the lock. Controls "a release by another lock has no want", "a restored lock is new", "a call that gives two values gives the second alone", "a lock that another function gets is still free", "a method of a lock that a call is given is called", "a lock of the whole package is one function's", "a lock that a function is given is new". |
| SD10 | A report on an `Acquire` or a `Block` means that the code after it runs while another holds the lock: the only result that says so is dropped. It is given only when the lock is in a variable, when no other call takes or refreshes it or asks for its owner, and when the package releases it too, which says that the code between needs it. A mark that ends by itself is never released. A `Block` or an `Acquire` whose results are all assigned to `_` has none, since the code says that it goes on. Nor has a lock that starts as one of `cache.RestoreLock`, whose `Acquire` always fails (`cache/lock.go:55`). | Oracle | `TestWorkRunsWithoutTheLock` runs each case of `locked.Guards` while another holds the lock, and notes whether its work runs. Controls "work without the lock has no want", "work with the lock has a want", "an Acquire on a line of its own is read", "a named result of an Acquire is dropped", "an Acquire whose results are dropped on purpose has a report", "a restored lock is taken by an Acquire", "one Acquire of two is the only one", "Refresh doesn't take a lock", "a mark that is never released guards work", "a Block whose error is dropped on purpose has a report", "the parentheses around a lock hide its use". |
| SD14 | A report on `==`, `!=`, a `case`, a map, or a function of `slices` means that two equal amounts are different there, unless one is a copy of the other. A `Decimal` is a pointer to a `big.Int` and a scale (`numeric/numeric.go:41`), and Go compares both. `Parse`, `New`, `FromInt`, the arithmetic, a scan, and JSON each make a new `big.Int`. A value of another type is different in the same way when a `Decimal` is in it: in a field that has a name, or in an element of an array, at any depth, but not behind a pointer or in an interface. The words are ours, since nothing fails. A fix is there only for two values of the type itself, which have the method `Equal`. `Equal` compares the numbers (`:254`), so the fix also finds 1.5 and 1.50 equal. | Oracle | `TestEqualAmountsAreDifferentForGo` gives each case of `equality/equality.go` two equal amounts, made in each of seven ways, and a copy. Controls "only == compares two decimals", "a switch compares no decimals", "a switch without a value compares decimals", "a map compares no decimals", "a comparison with a decimal's zero value is reported", "the zero value of a decimal is looked for on one side", "a struct is compared with its copy", "the copy of a struct is on the left", "the copy of a struct is on the right", "an amount is compared with its copy", "a variable that starts with any value is a copy", "a field of another variable is a copy", "a copy that is made after the comparison counts", "a copy that another function makes after the comparison is late", "a copy of the round before is late", "the next value of a list is that of the round before", "an element of a list is a copy", "a method knows no copy that another makes", "a method makes a copy for the function that compares first", "the fields of two values are of one", "a switch on a call has its call in each case", "a switch on what a chan gives has its receive in each case", "a variable that gets an amount holds none", "a variable that a method fills holds none", "any method of a variable fills it", "a variable that another package sees holds none", "any variable holds the zero value of a decimal", "a literal with an amount is the zero value", "a decimal isn't compared with an interface", "an interface has the method Equal", "the fix of != is that of ==", "the argument of Equal keeps its parentheses", "what a pointer points to has its method without parentheses", "what a chan gives has its method without parentheses", "a field without a name is compared", "an array without elements holds a decimal", "a type declared as a decimal holds none", "the place of a decimal is a field's alone", "a dot stands before an index", "one call that gives a list and an amount has a fix", "a function of two amounts is given one", "a list of structs has a decimal's method", "any function compares the elements of a list", "a function in a variable that compares a list names one", "a list of a type parameter's type is a slice", "a type of its own is called a numeric.Decimal", "two amounts that == takes for different ones have no want", "two amounts that are found equal have a want". |
| SD15 | There is no report where `==` may be what the code means. One is a comparison with the zero value of the type, a literal without a field or a variable that is declared without a value and never gets one: it asks whether an amount was ever set, and `==` answers that, since each function that makes a `Decimal` sets its pointer, also for zero. A variable may get a value by an assignment, by its address, by a method with a pointer receiver, such as `Scan`, or, when it is exported, in another package. The other is a comparison of a struct with a variable, or a field, that is a copy of it, from its start or by an assignment, which asks whether anything was assigned since. In one function, the assignment has to come before the comparison, or before that of the next round of a loop, for a value that is declared outside of the loop: a loop that keeps the last item of a list compares two items. Of two functions, nobody knows which runs first, so a copy in one, such as `Save`, silences the other, such as `Dirty`. An element of a list is no copy, since its index may have changed. An amount alone that is compared with its copy has a report, since `Equal` answers it better. | Oracle | `Unset`, `Set`, `Snapshots`, `Later`, and `Repeats` of `equality/equality.go`. Controls as for SD14. |
| SD16 | A report of `redisclient` means that the next command on the connection fails. `Connections.Client` keeps one client for each name, and returns it to each caller (`redis/redis.go:127-145`), so `Close` closes its pool for all of them. The analyzer takes a call of `Close` for one on such a client when the receiver is certain to come from `redis.From`, `redis.Connection`, or `Client` of `redis.Manager`, through conversions, type assertions, and local variables that hold nothing else. | Oracle | `closed/closed.go` (`Clients`), `TestAClosedClientFailsEveryLaterCommand`. `daemon/main.go` is for analysistest only. Controls "the close of a shared client has no report", "redis.Connection gives no shared client", "a type assertion hides the client", "a conversion hides the client", "a variable with one shared client is one", "a close that the oracle sees has no want". |
| SD17 | There is no report where the client may be another, or the close does no harm: on a variable that some statement gives another value, that a `range` sets, whose address is taken, that no statement declares, such as a parameter, or that is the package's, on a field, on a client from a function of the code's own, on a registry that `redis.New` makes, on `Close` of the registry or of a subscription, anywhere in a package that uses `Add` or `Remove` of a registry, or that imports one that does, itself or through others, since `Add` leaves the replaced client open for its caller to close (`redis/redis.go:153-175`), on a method value, in a file of a test, and in `main` of a program. A package that only a test imports is no part of the program, so what it replaces or removes doesn't count. | Test | `closed/closed.go` (`Unsure`, `given`, `results`, `failed`), `closed/closed_test.go`, `daemon/main.go`, `replaced/replaced.go`, which `TestAClosedClientFailsEveryLaterCommand` runs, `swapped/freed/freed.go`, which it runs too, `removed/removed.go`, and `TestAFactIsPassedOn`. A package that closes a replaced client, and doesn't import the one that replaces it, still has a wrong report, as the docs page says. Controls "a close in a test has a report", "a close in main has a report", "a method called main is the program's", "a registry of the code's own is the application's", "a second result is a client", "a variable that other code sets is a shared client", "a parameter holds what it is given later", "a package that replaces a connection has a report", "a package that removes a connection has a report", "a package that imports one that replaces a connection has a report", "a package keeps the fact of its import to itself". Control "what only a test imports replaces a connection". |
| SD40 | A report of `httpresult` means that a status such as 500 gives the code a nil error. A client returns an error for a status only after `EnsureSuccessful` or `Retry` (`httpclient/send.go`), and the response, which has the status, is dropped. The client is written whole from the package, and the function reads the error, so it takes the request for one that worked. A client of `httpclient.New` has no options of the application, so its report is at the call. Any other is in package `main`. | Oracle | `response/dropped/dropped.go` and `response/sent/sent.go`, which `testdata/oracle` runs against a server that answers 500: each case with a report, at its place or in `response/unheard`, gives no error, and gives one as the report says to write it. Controls "a refused write has no want", "a refused write of a package has no want". |
| SD41 | There is no report when the request may fail for a status: with `Retry`, `AfterResponse`, `Transport`, or `CheckRedirect`, on a client in a variable, and, for a client of the application, in a program where any package names `laravel.Options.HTTP`, or where none makes a `laravel.Options`. The fact of a package has those of all its imports, so `go vet`, which gives only those of direct imports, reports the same. What only a test imports isn't the program's. | Oracle | `response/dropped/dropped.go` (`Noticed`), and `response/sent/sent.go` with the options of `response/chosen`, where each case gives an error. `internal/infra/unread` runs whole programs as `go vet` does. Controls "Retry fails no refused request", "the application sets no options on its client", "a program knows only the options of its direct imports", "a program without an application has a client of its own", "New gives a client with the options of the application", "a Get writes", "a program imports what its tests import". |
| SD42 | A report on `date.Date.Format` means that it gives the layout itself for every date: it hands the layout to `time.Time.Format` (`date/civil.go:60`), which finds no element in it, as `internal/datelayout` tells for `rule.DateFormat` too. | Oracle | `TestADateInAFormatOfPHPWritesTheFormat` runs each case of `dates/dates.go`. Controls "a layout with a date is reported", "any Format with a plain layout is reported". |
| SD43 | A report on an upload means that a second upload of the same name writes the same file, over the first. `StoreAs` joins its directory and name and writes there, overwriting (`web/upload.go:90-112`), and `Upload.Store` gives it a random name. `Put` and `WriteStream` overwrite too, but they write what the code made, which `Store` can't, so they have no report. The path is the upload's `Name` with nothing but constants, and the disk is one that the configuration names, the same for every visitor. There is no report when the declaration, before the call, reads the name in any other way than in a path, in a new variable, as the result of the declaration, or in a call of `StoreAs` or of a function that only writes text, since it may reach a condition. So a name that a query, a model, or a disk is given, also in a record, may be looked up. There is no report either when it gives what holds the upload to other code, or looks for a file on a disk, nor in a test. A form's rules run before the code has it (`web/validate.go:819`), so there is no report on an upload of a form whose rules may look its name up: one with a `rule.Func` or a rule from outside `validation/rule`, in a `Rules` method or a call, one that the rules or the method read, and any of a method that can't be read or has no fact. An upload that no field shows, such as a parameter, may be of any form that the package or its imports have. An `Authorize` method runs before the input is bound (`web/validate.go:119`), so it sees no name. | Oracle | `infra/uploadname/uploadname.go`, whose cases `TestAnotherUploadOfTheNameOverwritesTheFile` stores twice, with `right.go` and `uploadname_test.go` (analysistest only, but for those that `TestAnUploadThatIsLookedUpKeepsTheFile` runs). Controls "an upload stored in a test is reported", "an upload on any disk is shared", "an upload on a disk of any name is shared", "an upload in any directory is reported", "a name beside anything is the visitor's", "a name in another function is the visitor's", "a name that changes is followed", "a disk that changes is followed", "a name that the code asks about is reported", "a name that other code may change is reported", "a method that is a value changes no upload", "a name whose disk is looked in is reported", "a name that may reach a condition another way is reported", "a name that is set on a field is followed", "a name that the framework looks up is reported", "a name in a record or a list is followed", "a name that a function in the code returns is followed", "what the code makes of an upload has a report", "a rule.Func of an upload looks nothing up", "a rule of the application looks nothing up", "a rule in a rule.When looks nothing up", "a list of rules in a rule.When looks nothing up", "every rule of an upload looks it up", "rules in a call look nothing up", "rules that a variable holds look nothing up", "a form's method that reads an upload looks nothing up", "a form's method that gives itself away looks nothing up", "the rules of another package's form aren't asked", "a form without a fact looks nothing up", "rules that aren't of validation.For look nothing up", "a parameter is of no form that looks it up", "a pointer that doesn't show its field is of no upload". `uploadform/uploadform.go` and `right.go`, whose handlers `TestAFormThatLooksNothingUpOverwritesTheFile` and `TestAFormThatLooksTheNameUpKeepsTheFile` run, with `uploadform/odd.go`, `profileform`, `photoform`, and `pointedform` (analysistest only). |

## SE. Search

The search area, `go.laravel.com/search`. The `searchmodel` analyzer reports what `laravel.New` refuses in `laravel.Options.Searchable` (SE1 to SE8), and a `SearchIndexed` that a search ignores (SE16), and `searchquery` a column that a search can't filter or sort by (SE9 to SE12), and options, terms, and a limit that don't agree (SE13 to SE15, SE17). `internal/search/declared` reads a searchable model as `search.New` does (`declare`, `search/search.go:190`), over the columns that `internal/model/schema` reads. `internal/search/list` finds the lists, and `internal/search/column` the searches. Fixture paths are under `testdata/search/`.

| id | statement | status | evidence |
| --- | --- | --- | --- |
| SE1 | A report on the tags of a listed model is an error that `laravel.New` returns, without its `search: ` prefix, but for the near option that follows it. `search.New` joins the errors of all the tags (`search/tags.go:67`), and each has a report. For each tag it is the first problem in the framework's order: an option that isn't one of the six, a second way to match, the key matched as text, a weight without a match, a text match of a field that is no string behind its pointers, and a type that an index can't hold. A model whose tags are right has one when no field is matched. When reflection's text of a type in the words isn't known (G4), there is no report. | Oracle | `TestTheBootRefusesTheSearchableModelsReported` boots an application with each list of `tags/tags.go`, and holds each line of the error to a want, and each want to a line. Controls "a search tag's option may be anything", "a number is a weight without its name", "a weight that is no int is a weight", "a weight may be 0", "an option with no near one has a hint", "the space around an option is a part of it", "a field may match in two ways", "the key may be matched as text", "the key may have no tag", "a weight needs no match", "a field of any basic type is matched as text", "a pointer to a string isn't matched as text", "an index holds any type", "an index holds no pointer to a number", "an index holds no type whose pointer marshals to text", "an index holds no interface that marshals to text", "an index holds no bool", "an index holds a uintptr", "a model needs no field that a search matches", "a problem whose words aren't known is reported", "a wrong tag's want isn't what the boot says", "a wrong tag has no want", "a near name at the end of a want needs a row in SITES.md". |
| SE2 | The reader and `search.New` find the same problems, in the same order, in the tags of any struct, and `searchquery` and the framework refuse the same columns. The key's column is that of the model's key, in a document too, whatever its field is called. | Oracle | `TestReadAgreesWithTheFramework` (build tag `schemaoracle`) gives generated models to `search.New`, some with a document, and searches those that it takes by each column. Controls "the reader gives the last problem of a tag", "the reader matches the key by its field's name", "the reader sorts by what a filter may use". No Lean model: `parseTag` and the analyzer's reader are one loop and one switch, in the same order, and the analyzer takes no shortcut that a theorem could justify. A port would restate the code, and both sides of the theorem would be the same function. The generated models compare the outcome itself with the framework, which a Lean model does only by reading. |
| SE3 | The tags are those of the fields that reflect's `VisibleFields` gives, embedded ones included. Of two fields of one name, the less deep one hides the other, and two at one depth hide each other. A tag on a field that is no column, and one on a model with a `SearchDocument`, stop the boot too (`search/tags.go:47`, `:62`), but have no report yet. #2 plans it (SEARCH-5). The error of a model without a matched field doesn't come with them, so there is no report of it then. | Oracle | `tags/tags.go`, `tags/unsure.go` (analysistest only), and `TestReadAgreesWithTheFramework`, whose floor asks for embedded structs, pointers, and tags that do nothing. Controls "a struct that embeds itself is read again inside itself", "two fields of one name at one depth are both visible", "a field doesn't hide a deeper one before it", "a field after a deeper one of its name isn't visible", "a field after a less deep one of its name is visible", "the fields of a named field are the struct's", "a struct embedded by a pointer has no fields", "a tag on no column is no problem of the model", "a document may leave tags on the model", "a struct that db.Fields panics on has no columns". |
| SE4 | A model with a `SearchDocument` has the tags of the struct that it returns. A `SearchDocument` that doesn't take a `context.Context` alone, or doesn't return a struct and an error, stops the boot (`search/search.go:203`), and then the tags aren't read. `search.New` looks the method up on a pointer to the model, so either receiver counts, and so does a method that an embedded struct gives the model. | Oracle | `TestTheBootRefusesTheSearchableModelsReported`, with `hooks/hooks.go`. Controls "SearchDocument may take anything", "SearchDocument may return anything after the document", "SearchDocument may return a pointer", "a method with a pointer receiver isn't found", "the model's tags are read in place of a wrong document's". |
| SE5 | A report on `SearchIndexed`, `SearchEmbeddingDimensions`, `SearchEmbeddingInput`, or `SearchNeedsReindex` is an error of `laravel.New` too (`search/search.go:217`, `:222`, `:233`, `:242`). It returns only the first of them, once the tags are right, and a report stays true when the others are fixed (S0). A result type may have a name of its own, since the framework compares its kind. A generic method isn't one that reflect lists. `SearchIndexed` takes and returns the same `*model.Builder` of the model (H9's `scopeOf`), SE16 is about one of a struct that embeds a builder. There is no report on a builder whose model can't be read, which makes the boot panic in other words. | Oracle | `TestTheBootRefusesTheSearchableModelsReported`, with `hooks/hooks.go`. `hooks/later.go` (analysistest only) has models with several mistakes. Controls "a method that isn't there has a wrong signature", "a SearchIndexed without a builder is right", "a SearchIndexed with the builder of any model is right", "a SearchIndexed with the builder of a model that can't be read is wrong", "a builder in an alias is none", "a method of a searchable model may take anything", "a method of a searchable model may return any type", "SearchNeedsReindex may take any event", "SearchNeedsReindex may take the event of any model", "a wrong method's want isn't what the boot says". |
| SE6 | `search.New` looks for the fields of the parameter of `SearchNeedsReindex` before it reads the parameter's kind (`search/search.go:271`), so reflect panics for a pointer, a slice, or an interface, in words that don't name the method. The words of that report are ours. | Oracle | `TestTheBootPanicsOnASearchNeedsReindexWithoutAStruct` boots an application with each list of `reindex/reindex.go`. One with a want must panic in reflect's words, and one without must boot. Controls "a parameter that is no struct is a wrong signature", "a parameter that is a struct makes the boot panic", "a parameter that makes the boot panic has no want", "the words of searchmodel on a parameter need a row in SITES.md". |
| SE7 | A report on a listed value of any type but a struct is the error of `laravel.New` (`search/search.go:193`). Its type is that of the expression, and nil is one too. | Oracle | `TestTheBootRefusesTheSearchableModelsReported`, with `searchable/searchable.go`. Controls "a listed value may be of any type", "a value of a type whose text isn't known is reported", "a value that is no model has one report for its type", "a value that is no model has no want". |
| SE8 | The analyzer reads the values that a literal of `laravel.Options` lists in a literal of its `Searchable`. A model has its reports once in a package, at the first value of its type, whichever package declares it. A value that isn't a model has a report at each place. There is none on a value whose type isn't known, on a list in a variable or of a call, on a struct that no list has, or on a model that package `model` can't read, or whose `RouteKeyName` isn't known. `modelcolumn` reports a model without an `ID` only where a call of package `model` uses it, so one that is only listed and searched has no report (MR17). | Test | `tags/unsure.go`, `searchable/searchable.go` (`Unsure`), `hooks/later.go`. `models.Post` is listed and searched in other packages, with a `RouteKeyName` that a fact gives. Controls "a value in an interface is known", "a model has its reports at each list", "any struct with Searchable lists models", "any list of laravel.Options lists models", "a list in parentheses isn't read", "a value with an index isn't read", "a model with its join row is read", "a model that can't be read is read", "a model that isn't known is read". |
| SE9 | A report on a column is an error that each search with it returns from the method that runs it (`check`, `search/query.go:399`), without its `search: ` prefix, but for the near column that follows it: the column has a field without the tag, or the model, or its document, has no such column. The search has to have the filter or the order: one that drops the method's result succeeds, and a `WhereIn` or `WhereNotIn` of a value that is no list never adds its filter, so the search fails on the value alone (`search/filter.go:51`) until that is fixed. The name is compared as it is, so one with a table's name is no column. An order that SE13 reports has no report here when each search with it ranks by meaning, since the order has to go, whatever its column is. The key needs no tag. Only a column that the search may use is offered as a near one. `Latest` and `Oldest` without a column take `created_at`. | Oracle | `TestASearchFailsOnTheColumnReported` runs each case of `columns/columns.go` on an application that lists its model, with the `discard` engine. The check comes before the engine is asked. `TestReadAgreesWithTheFramework` searches generated models. Controls "a search sorts by what it may filter by", "a search filters by what it may sort by", "a search needs a tag on the key", "a column that a search can't use is near", "the key's column is near twice", "a column with no near one has a hint", "a column that a document lacks is one that the model lacks", "Latest sorts by no column of its own", "a search by a column without its tag has no want", "a search by the key has a want", "the search page shows a report the analyzer doesn't give", "an order that a report removes has another for its column", "an order that may stay has no report for its column", "an order that another search uses has no report for its column". |
| SE10 | `searchquery` doesn't ask whether the program lists the model, since the package with the list imports the one with the search. A search of a model that isn't listed fails first with another error (`search/search.go:306`), and with the reported one once the model is listed, so the report is S0's. A model whose tags stop the boot has no report, and neither has one without a tag, which can't be listed. | Oracle | `TestReadAgreesWithTheFramework` asks for no refusal of a model that `search.New` refuses. `columns/unsure.go` (analysistest only). Controls "a search of a model that stops the boot is reported", "a wrong tag leaves the other fields to a search", "a wrong SearchDocument leaves the model to a search". |
| SE11 | The analyzer reads each exported method of `search.Builder` that takes a column, but for `WhereEqIf`, which adds its filter only when its condition is true, as `modelcolumn` leaves out that of `model.Builder`. | Test | `TestMethodsAreTheFrameworks` finds the methods in the framework's source. Controls "a method that takes a column isn't read", "a method that sorts filters", "a method of any builder searches". |
| SE12 | There is no report on a column that isn't a constant, on two columns given to `Latest` or `Oldest`, which panic, and on a search of a type parameter or of a type that is no model. | Test | `columns/unsure.go`. Controls "Latest sorts by the first of two columns", "a column that isn't a constant is known", "a search of a type that isn't known is read". |
| SE13 | A report on `MinSimilarity`, `Weights`, or an order is an error that the method that runs the search returns (`checkMode`, `search/semantic.go:111`), without its `search: ` prefix, but for the hint that follows it: always, or for one value of the condition of a `When`. The last of `Semantic` and `Hybrid` counts, and the order of the other calls makes no difference. There is no report when it takes two conditions at once to know, as those of two `When` calls. An option outside a `When` that calls `Semantic` fails when the condition is false, and the hint moves it into the function, unless that has the option already. The framework names the column of the first order, so a report is on that one. | Oracle | `TestASearchFailsOnTheRankingReported` runs each case of `ranked/ranked.go` with both values of its condition, on the `discard` engine, which checks a search as each engine does. `ranked/unsure.go` (analysistest only). Controls "a MinSimilarity may be on a text search", "Weights may be on any search", "Weights of a semantic search are those of a text search", "an option is safe with any search by meaning", "an option without its search is wrong in every When", "an option fails with a search that always ranks by meaning", "a search by meaning on two conditions is on one", "the last of two ways to rank is known on a condition", "the first of two ways to rank counts", "a step goes with every other", "a search that ranks by meaning can be sorted", "a search by meaning is sorted by two columns", "a ranking on a model that stops the boot is reported", "a ranking has two reports in one place", "a search with a wrong ranking has no want", "a search with a right ranking has a want", "the hint adds an option that the function has". |
| SE14 | A search that ranks by meaning fails without terms (`search/semantic.go:125`), and has a report when they are a blank constant, or a text of the query string: a field of the struct that `r.Query` gives, when the struct has no `Rules` or `Authorize`, or `r.URL.Query().Get(…)`. `r.Query` leaves a field that the request lacks empty, without an error (`web/validate.go:444`). Nothing before the method that runs the search may look at the text, or use the request in another way, and neither may a `When`. The request is a parameter: a variable may be a copy of one that was looked at. For a search in a function literal, code after the literal counts too, when the variable is declared outside it, since the function may run later. The hint names each option that a text search refuses, since the search is one of text without `Semantic`. | Oracle | `TestASearchOfARequestWithoutTermsFails` answers a request without a query string, and one with terms, with each case of `ranked/request.go`. `ranked/unsure.go` (analysistest only). Controls "blank terms are terms", "terms that say something are blank", "a condition on the terms does not count", "what is done before the search does not count", "a look at the terms in a variable does not count", "a look at the request does not count", "a copy of the request has not been looked at", "a look at another field of the form counts", "a method of the form is another field", "a form with rules may lack its terms", "any function gives the terms of a request", "the hint leaves out the options of a search by meaning", "a search of a request without terms has no want", "a search that asks for terms has a want", "a look after search.Query comes too late", "a function runs where it is written", "a function with the variable in it is around the search", "a form with an Authorize may lack its terms", "a look at the request of a form does not count". |
| SE15 | `Paginate` and `SimplePaginate` don't read the limit (`search/query.go:285`, `:312`), so a report says that it has no effect, in our words. There is none when another method runs the search too, or may, since the builder is in a variable with another use, and none on a limit below 1, which the framework refuses. The report names no fix, since the number may be the size of a page or the most of all pages. | Oracle | `TestAPaginatorIgnoresALimit` runs each case of `limited/limited.go` on five rows. Controls "each method that runs a search ignores the limit", "SimplePaginate keeps the limit", "a limit that another method uses has no effect", "a limit that the framework refuses is ignored", "a limit that a paginator ignores has no want", "a limit that is kept has a want". |
| SE16 | `laravel.New` and each sync take a `SearchIndexed` of a pointer to a struct that embeds the model's `Builder` (`scopeOf`, `model/relation.go:604`), and a search asks for the exact signature (`indexedQuery`, `search/query.go:480`), and says nothing. So a search on the `database` engine finds the rows that the method leaves out. The words are ours. There is no report on a struct that embeds something else too, or a pointer to the builder, on which the boot panics, or a struct that embeds the builder. | Oracle | `TestTheDatabaseEngineDoesNotCallASearchIndexedOfItsOwnBuilder` searches a table with a hidden row, with each case of `filtered/filtered.go`. `filtered/unsure.go` (analysistest only). Controls "a SearchIndexed of a struct with a builder is right", "a struct that embeds two has the methods of the builder", "a SearchIndexed that a search ignores has no want", "a SearchIndexed that a search calls has a want". |
| SE17 | SE13 to SE15 read a search only when each method from `search.Query` to the one that runs it is known: in one chain, in a local variable that gets one value, or in the function of a `When`, as a method expression or a literal of one `return`. | Test | `TestTerminalsAreTheFrameworks` finds the methods that run a search in the framework's source. `limited/unsure.go`. Controls "a method that runs a search is not read", "a When with a constant condition is a choice", "a function that gives another search is read", "a method of a value is one of the builder", "a function of several statements gives its last", "a variable that changes holds its first value", "a variable of the package never changes". |
| SE18 | A report on a filter option means that the request sends the option in the place of the filter built of the search's conditions: the engine copies the options over its parameters (`search/meilisearch/meilisearch.go:136`, `search/typesense/typesense.go:193-195`), so each condition that is there whenever the option is, is never sent. Meilisearch reads `filter` and Typesense `filter_by`, so the report names the engine. The options are read only from a literal with a constant key, and only a constant filter, or nil, and a constant column are reported: a filter that names each column has none. Nor has an option that a later `Options`, given whenever it is, sets again or may set again (`search/query.go:197-206`). The fix is a `Where` method for each condition, which escapes its value, when each is a plain comparison. Otherwise it is to join with AND and put the rest in parentheses. Turbopuffer is left out, since its server can't be replaced in a test. | Oracle | `TestAFilterOptionReplacesTheConditions` sends each case of `replaced/replaced.go` to a server that records it. `TestATextInAFilterStaysAText` sends a hostile text in each way that the docs give, and in the framework's. Controls "a filter that names the columns replaces them", "a filter that the code makes names nothing", "a condition without the option is replaced", "a WhereEqIf that adds nothing is replaced", "an order is a condition", "an option that a later one replaces is sent", "an option for some replaces one for all", "a Where method says an OR", "a text in a filter isn't escaped". |

## AI. Agents and types

The AI area, `go.laravel.com/ai`, whose analyzers `aiagent` and `aischema` report in our words. There is no Lean model: `aiagent` reads one method chain, and the walk of `aischema` is the framework's own, on types. Line numbers are those of go.laravel.com v0.5.0, and fixture paths are under `testdata/ai/`.

| id | statement | status | evidence |
| --- | --- | --- | --- |
| AI1 | A report of `aiagent` on `Timeout` of an `ai.Definition` or an `ai.Pending` means that no provider is given the timeout: the two methods set `runConfig.timeout` (`ai/agent.go:389`, `:754`), nothing reads it, and the request of a step is built without a `Timeout` (`ai/loop.go:845`). It is a bug of the framework, and holds for v0.5.0. A `Timeout` that is a constant of zero or less loses nothing. The fix, to give `Run` a context with a deadline, is only for a chain that goes on to `Run`. | Oracle | `TestATimeoutNeverReachesTheProvider` reads each request that a fake model is given. `TestNothingReadsTheTimeoutOfARun` (`internal/ai/chain`) fails when the framework begins to read the field. Controls "a Timeout of a tool is read by nothing", "a Timeout of zero loses a limit", "a Timeout has one fix whatever ends the chain". |
| AI2 | A report on a `Provider` or a `Failover` means that the other one, later in the chain, takes its place: `Failover(targets...)` is `Provider(Failover(targets...))` (`ai/agent.go:170`, `:528`, `ai/image.go:307`, `ai/audio.go:208`, `ai/transcription.go:135`, `ai/classification.go:450`). A `Provider` before a `Failover` has a report only when it is written as `ai.Provider` of a constant that isn't empty, since an empty one is the default provider (`ai/provider.go:142`), and the list is written out, names a provider each time, and leaves it out. The two calls are on values of one type in one chain, since a prompt may replace its agent's provider. A report on a `Failover` before a `Provider` names both fixes, since the program may mean to ask that provider alone, such as one with a user's own key. | Oracle | `TestALaterCallTakesTheProvidersPlace` overloads every provider, and reads which a fake is asked for. `Unsure` of `settings/provider.go`. Controls "a change of the type keeps the provider", "the same call twice undoes the first", "an empty list asks nobody", "a list that has the first provider loses it", "a target that isn't written names no provider", "a target's methods hide its provider", "the default provider is one without a name". |
| AI3 | A report on `Meta` or `ConversationTitle` means that the prompt stores no conversation, so nothing reads them: only `flushConversation` does, and it returns at once without `remember` (`ai/loop.go:136`), which `Resume`, `ForUser`, `Remember`, `Continue`, and `Conversation` set. The chain goes from `Prompt`, `Messages`, `ContinueWith`, `ai.Prompt`, or `ai.Structured` to `Run` or `Stream`, without any of them. A run that a token resumes, by `ContinueWith` or `Approvals`, makes no conversation (`ai/loop.go:77`), and with `remember` it stores messages with an empty `conversation_id`. So the report on it gives no fix. A prompt from a variable, a parameter, or a function may store already. | Oracle | `TestASettingOfAConversationThatIsntStoredIsLost` reads the tables of conversations, and `TestAResumedRunHasNoConversation` does so after a resumed run, with and without `Remember`. `Elsewhere` of `settings/stored.go`. Controls "a stored prompt keeps no setting", "a prompt from a variable stores nothing", "an ad-hoc prompt may store", "a prompt that ContinueWith resumes has a fix", "a prompt that Approvals resumes has a fix". |
| AI4 | A report on the agent that `ai.AgentTool` is given means that a run of it that calls the tool pauses, and returns a response with no error and an `Output` that is the zero value of its type (`ai/loop.go:618`), of which `AgentTool` gives only the `Output` on (`ai/tool.go:361`). The agent is written in the call, or in an unexported package variable that nothing sets again, from `ai.Agent` or `ai.AgentOf` on, and so is the tool's approval. The last of `NeedsApproval` and `NeedsApprovalWhen` counts. A later tool of one name takes the place of an earlier one (`ai/loop.go:1185`), so each later tool must have a name that is known and another one. There is none on an agent with `PrepareStep`, `OnStepStart`, `Use`, or `ToolChoice`, after which a step may have other tools (`ai/loop.go:393`, `:399`, `:406`). The fix keeps the approval, since a tool without it runs and nobody is asked. | Oracle | `TestASubAgentThatPausesAnswersNothing` has both models call their tools, and `TestTheAgentOfTheHandlerAsksForTheApproval` runs the fix. `Unknown` of `subagent.go`. Controls "a variable that is set again is read", "a PrepareStep keeps the tools", "an OnStepStart keeps the tools", "an agent that isn't known has no tools", "WithOutput drops the tools", "a later tool of one name adds a tool", "a later tool without a known name has another", "a tool's methods hide its name", "a shortened literal is a fix", "NeedsApprovalWhen needs approval", "a variable of another variable is its own tool", "an exported tool never changes". |
| AI5 | A report of `aischema` that every answer that sets a field is refused means that its `enum` holds strings (`ai/schema.go:272`), compared with `reflect.DeepEqual` (`:436`), and the field is a number, a bool, a list, a map, or a struct. The type is the output of `ai.AgentOf`, `ai.Structured`, `ai.WithOutput`, `ai.Output`, or `Output`, or the input of `ai.Function`, which checks the arguments of a call too (`ai/tool.go:105`). There is no fix for a field whose type an instantiation fills in, such as `Item T`, since its tag is there for every instantiation, for a type that a method decodes, such as `numeric.Decimal`, or that holds one, for a `time.Duration`, and for a list whose items aren't numbers, strings, or bools, since the answers would be refused without the enum too. | Oracle | `TestAnEnumThatNoAnswerPasses` and `TestAnEnumOfAToolThatNoArgumentsPass` answer with the values that would set each field. Controls "a slice of bytes is a list", "a time is an object", "a number that is read from text has a fix", "a duration has a fix", "a list of lists has a fix", "a tag on a field of any type has a fix". |
| AI6 | A report that an `enum` allows a value with a space means that `applyAITag` splits the values at each vertical bar and doesn't trim them (`ai/schema.go:272`), though it trims the whole list. | Oracle | `TestAnEnumThatNoAnswerPasses`. Control "a space around a value is trimmed". |
| AI7 | The walk over a type follows `buildSchemaNode` and `collectStructFields` (`ai/schema.go:91`, `:177`): a type that gives its own `Schema`, a method without parameters that returns an `ai.Schema`, isn't read, an unexported field and one that JSON skips aren't in the schema, and an embedded struct without a `json` name is read in place. The last field with a JSON name takes the place of an earlier one in the schema (`ai/schema.go:222`), and so do its reports. When a name is there twice, the report on the last gives no fix, since JSON may decode into the other field. There is no report on a type that the framework panics on when it makes the agent or the tool, on a type parameter, or in a package that replaces a schema with `Schema` or `WithSchema`. | Test | `Passing` and `Panicking` of `typed.go`. Controls "an enum is read where a schema replaces it", "a type that gives its schema is read", "a nil pointer gives its schema", "an unexported field is in the schema", "a field that JSON skips is in the schema", "an embedded struct with a name is flattened", "a tag that panics is skipped", "a type that panics has an enum", "an earlier field of a name keeps its report", "the last field of a name has a fix", "a Schema method of any signature gives the schema". |
| AI8 | A report of `aischema` needs the schema that the maker made of the type to be the one that `ai` holds answers to. Whoever has an agent, a prompt, or a tool may replace it. So the value is followed through its package (`internal/ai/kept`), and there is no report where it starts an exported variable, is returned by an exported function or a method, unless that variable or result has the type `ai.Tool` or `[]ai.Tool`, is returned by a function literal, is what `Spec` is called on, which gives the map of the schema itself, is an argument of a function of another package than `ai`, goes to a place that isn't followed, such as a field or an interface that is asserted, or is given another output. An argument of a function of `ai`, such as a tool that `Tools` is given, keeps its schema. An `ai.Tool` gives no method that replaces its schema, so the analyzer takes it to keep it. It can't see a type assertion or an edit of the map of `Spec` in another package, nor in its own package after a call through an interface. | Oracle | `TestAnEnumThatNoAnswerPasses` runs `Kept` of `leaving/leaving.go` and `Replaced` of `leaving/replacing/replacing.go`, whose answers pass with the other schema, and `TestAToolOfAnotherPackageTakesAnotherSchema` a tool. `TestAToolThatAnExportedNameGivesRefusesItsArguments` has a model call the tools that exported names give, and `TestAnEnumOfAToolThatNoArgumentsPass` runs `Edited` of `leaving.go`. `Lost` of `leaving.go` (analysistest only). Controls "an exported agent keeps its schema", "an agent that an exported function returns keeps its schema", "an agent that a method returns keeps its schema", "an agent in a named result keeps its schema", "an agent that another package is given keeps its schema", "an agent keeps its schema with another output", "an exported tool variable may take another schema", "a tool that an exported function returns may take another schema", "a list of tools may take another schema", "each type of ai keeps its tools", "a type named Tool is that of ai", "the Spec of a tool leaves its schema", "a method of a generic type has no use". |
| AI9 | A report on `StepCountIs(n)` means that the run fails before the condition holds: the step after the limit returns `*ai.TooManyStepsError` (`ai/loop.go:345`), and a condition is read after a step (`:758`). The limit is the last `MaxSteps` of the chain, or 10 (`ai/agent.go:12`), and one more when `RepairUnknownTools(true)` is there without `MaxSteps` (`ai/loop.go:37`). A `MaxSteps` below 1 is 1 (`ai/agent.go:202`, `:559`). The chain goes from `ai.Agent`, `ai.AgentOf`, `ai.Prompt`, or `ai.Structured` to `Run` or `Stream`, and each condition is a `StepCountIs` of a constant, since another one may stop the run first. | Oracle | `TestARunFailsBeforeItsStepCountHolds` has the model call a tool at every step. `Reached` and `Unknown` of `limits/steps.go`. Controls "a limit of MaxSteps isn't read", "a limit below 1 is the default one", "a repair adds no step", "another condition stops nothing", "a count that equals the limit fails". |
| AI10 | A report of a threshold above 1 means that no comparison with it is true: a probability, a confidence, and `Normalized` are at most 1 (`ai/classification.go:120`, `:137`, `:140`, `:143`, `:154`, `:211`, `:750`). That a provider's probability is at most 1 rests on its meaning. The `threshold` of an `ai` tag is read only on a bool field with an `ask` tag (`:969`, `:976`, `:896`). | Oracle | `TestAThresholdAboveOneIsNeverPassed` answers with probability 1. `Possible` of `limits/threshold.go`. Controls "a threshold of 1 is never passed", "a tag of any field is read", "a tag without a question is read", "a field that JSON skips is asked". |

## MW. Writes of models

The model area's writes that go wrong without a message, which the `modelwrite` analyzer reports in our words. `internal/model/held` holds the check of the values of `model.Update` (MW1 to MW3), `internal/model/bound` that of a request that is read into a model (MW4, MW5), `internal/model/trash` that of the deletes (MW6 to MW8), `internal/model/absent` that of the `Value` of a `validation.Sometimes` (MW9, MW10), and `internal/model/unwritten` that of the fields that an `Updating` hook sets (MW11). There is no Lean model: each check compares a few expressions, or two sets of facts, and a port would repeat the code. Fixture paths are under `testdata/model/`.

| id | statement | status | evidence |
| --- | --- | --- | --- |
| MW1 | A report of `modelwrite` on a value of `model.Update` means that the call doesn't write the column. `dirty` (`model/events.go:62`) drops a value that `holds` finds equal to the model's field (`:80`), and `Update` runs no query, hook, or event when none is left (`model/write.go:325`). The value is the field itself, or what the statements right before the call assigned to it, in one block and with nothing else between. As I2 says, a report assumes that the run reaches the call, and here that no value of a float is NaN (MR531). Two pointers to a time are equal only when neither is nil (`model/events.go:95`), so one has a report only when the function gave it an address right before, or when the value is an untyped nil, which `holds` compares first (`:83`). | Oracle | `TestUpdateLeavesAValueThatTheModelHolds` runs each case of `held/held.go`, and compares the model with its row. Controls "a value that is lost has no want", "a value that is written has a want". |
| MW2 | There is no report on a model with an `Updating` hook, which is given the values and may add the column, on an `Encrypted` field, which is written again when a previous key decrypted it, on a `Sometimes`, which is unwrapped, on a deferred call or one in a goroutine, whose values are read before the call, or on one call that gives several arguments. | Test | `Deferred`, `Secrets`, `Hooks`, `Generic`, and `Method` of `held/held.go`. `TestAHookWritesAValueThatTheModelHolds` shows a hook that writes the value. Controls "a deferred Update compares at once", "an Update in a goroutine compares at once", "a model with an Updating hook is compared", "a secret isn't written again", "an optional value is compared as it is", "one call gives the arguments of Update", "any function of three arguments is Update", "a test may not show that Update does nothing". |
| MW3 | The report says what to change only when the function assigns the field, and nothing else reads it once it is assigned: with a variable in its place, or without the assignment, `post.Slug = slug(post.Title)` would read the old title. A function that is given the model may read it too. Two assignments can be replaced by a variable, and not removed. | Test | The wants of `Same` and `Before` that end in `$`. Controls "a fix is given though the slug reads the field", "a fix is given though a function reads the model", "an increment reads nothing", "another value of the call reads nothing", "one of two assignments is removed", "two assignments can't be replaced". |
| MW4 | A report of `modelwrite` on a call that reads a request means that the request can set the ID of the model, and that a function of `model` then uses it: `Create` and `CreateRelated` store an ID that isn't zero (`model/write.go:262`), and `Save`, `Update`, and `Delete` find their row by it (`:278`, `:319`, `:437`). The model is new for the first two, and was loaded for the others. So a request can write another row than the one that was loaded. The fix keeps what a request does that leaves a field out: `Validate` and `Bind` empty the field (`web/bind.go:305`), and `JSONInto` keeps it, so the report asks to fill its struct from the model. It names no fix for a filled or loaded model whose `Rules` or `Authorize` the call runs, since they may read what the model holds. | Oracle | `TestARequestThatLeavesAFieldOut`. `TestARequestChoosesTheIDOfItsModel` sends the ID 7 to each case of `requested/requested.go`, and reads the row 7. Controls "a request whose ID is stored has no want", "a request whose ID is dropped has a want", "JSONInto empties a field that a request leaves out". |
| MW5 | There is no report when the program may keep the ID out, or may want it: when JSON hides it, when it is an embedded struct's, when a `Rules` or an `Authorize` that the call runs names an ID, in any package, when the model decodes itself, when a `Creating` hook may change it, when the function names it or gives the model to `model.Is` before the write, when the read and the write are in branches that never run together, when code of the program is given the model in between, when the model comes from a parameter or a function of the program, or when a new model has a key that isn't a number, or is given to `Save`. | Test | `Safe` and `Unsure` of `requested/requested.go`. Controls "a rule for the ID doesn't count", "a Creating hook changes no ID", "a client may not make a UUID", "a new model is saved by mistake", "a request sets an ID that JSON hides", "a parameter holds a loaded model", "any function loads a model", "a model that decodes itself takes an ID", "Bind runs the rules of a model", "model.Is changes nothing", "two branches of a switch run together", "two branches of an if run together", "what comes after a return runs", "an ID that is set or looked at is the request's", "a method changes no ID", "a function of the program changes no ID". |
| MW6 | A report of `modelwrite` on a delete means that `Delete`, `Destroy`, or the `Delete` of a query removes the rows of a model with a `deleted_at` column (`model/write.go:437`, `:568`, `model/query.go:852`). The framework makes the column (`db/schema_blueprint.go:432`), and no other code of it names it. | Oracle | `TestDeleteRemovesARowThatHasDeletedAt` runs each delete that the command `server` has a report on, and looks for the row. Control "a delete that is reported removes no row". |
| MW7 | The report is only for a program in whose packages no code sets `deleted_at`: none assigns the field `DeletedAt` or takes its address, as a method such as `Scan` does, gives it a value in a literal, by its name or its place, or has the column's name in a place that may write it. Only a name that a function of the framework reads, that is compared, or that is the key for the field's own value, and SQL without `set`, `insert`, and the like, count as reads. There is none on a delete whose function names the column, or has a name such as `ForceDelete`, or on a model with a `Deleting` hook. | Test | `TestCodeThatSetsDeletedAt` runs the analyzer on an application for each. `trashed/handlers`. Controls "a query that filters sets the column", "a text of SQL that reads sets the column", "the JSON of a model sets the column", "Upsert reads the columns that it is given", "the address of a field sets nothing", "a ForceDelete is a mistake", "a Deleting hook keeps nothing". |
| MW8 | What a package deletes and sets is a fact, which holds what its imports delete and set too, since `go vet` gives a package only the facts of its direct imports. The report is in package `main` alone, at the delete when that package has it, and else at the `main` function, with each place: a package with the `laravel.Options` may not import all that the program does. One of these packages has to make an application. The deletes of another module have no report, nor has the program that `go test` writes. A package that only a test imports is no part of the program, so what it sets and deletes doesn't count. | Test | `TestFactHasTheDeletesOfIndirectImports`, `TestOnlyThePackagesOfThePrograms`. `trashed/server`. Controls "a package that sets deleted_at counts only for itself", "a delete that two imports know of is two", "the user can change the code of another module", "each delete of a model is reported", "only the first delete of a model is named", "empty options make an application". Control "what only a test imports sets deleted_at". |
| MW9 | A report of `modelwrite` on the `Value` of a `validation.Sometimes` means that a request that omits the field writes its zero value: the update leaves out a value with an `OptionalValue` method that says that it is absent (`model/write.go:341-364`, `db/write.go:643-664`), and `Value` has no such method. The form is one that binding filled into a new variable, where an omitted `Sometimes` is zero (`web/bind.go:643-657`). | Oracle | `model/absent/absent.go`, and `model/absent/fixed/fixed.go`, which follows its reports. Controls "an update in a branch writes what it must not", "a field whose presence is asked is reported", "a form that is given away is reported". |
| MW10 | There is no such report when the zero value may not be written, or may be meant: the field is read in any other way, the form goes anywhere but to its fields, a method of the form, or of a struct on the way to the field, uses the field or gives its receiver to a function other than `validation.For`, but for a `Rules` method that gives the address of the `Sometimes` to `rule.Field` as its first argument, since an omitted one skips every rule (`validation/sometimes.go`), the form is assigned after it is read or holds a value before, or the update is in a branch, a case, or a loop. The methods are those of any package, since what they use is a fact of the type. Any other use in a `Rules` method counts, as `f.Title.Present`, `&f.Title` in the rules of another field, and `&f.Title.Value` do. A `Sometimes` of a `bool` or a slice, or of a pointer to one, has none, since a browser omits a checkbox that isn't checked, and a group of them without a checked one. A `Create` and a test are left alone. As I2 says, a report assumes that the run reaches the call. | Test | `model/absent/absent.go` (`Silent`). Controls "a form that holds a default is reported", "a method of the form that asks is not asked", "a method of a form of another package is not asked", "a method of a form in the form is not asked", "a method that gives its form away is not asked", "validation.For is given the form away", "an unchecked checkbox is an omitted value", "a rule of a field asks whether it was sent", "a rule.Field of another method asks nothing", "unchecked checkboxes of a list are omitted values". |
| MW11 | A report on a field that an `Updating` hook sets means that `model.Update` and `model.Save` don't write what the hook sets: both write `values`, which the hook is given, and `Save` takes them from the model before the hook runs (`model/write.go:286`, `:421`). It is reported only for a column that is not the key or `updated_at`, which `Update` stamps itself (`model/write.go:329`), that the hook names in no key of `values` and reads nowhere else, in a hook that gives the model and `values` to nothing, and that the package doesn't call. | Oracle | `TestWhatAnUpdatingHookSetsIsNotWritten` runs each hook of `unwritten/unwritten.go` on a row. Controls "any method named Updating is a hook", "a method that is called keeps its report", "a column that values names is lost", "a field that is read is lost", "the key is set for the database", "a model given to a function keeps its report", "a key that isn't a constant names no column", "a field set from itself is read by it", "len of values gives it away", "the time of the framework is lost". |

## LC. Localization

The localization area, `go.laravel.com/lang`, whose analyzer `translation` reports in our words. There is no Lean model: the check reads one call and the language files. Line numbers are those of go.laravel.com v0.5.0, and fixture paths are under `testdata/localization/`.

| id | statement | status | evidence |
| --- | --- | --- | --- |
| LC1 | A report means that the text that `lang.Get` or `lang.Choice` gives shows the placeholder for a language without a translation of the key: a name fills a placeholder only as it is written, with its first letter in capitals, or all in capitals, and any other placeholder stays (`internal/translations/replace.go:49`, `:68`). `Choice` fills `count` itself. There is one only when a name that is given fills nothing and a placeholder that starts with a letter is left, for constant texts with a space and constant names of the type `string`, written out in pairs. | Oracle | `TestAPlaceholderThatNoNameFillsIsShown` writes each case of `shop/pages/pages.go`. Controls "a placeholder that starts with a digit is one", "Choice has no count of its own", "a name fills only as it is written", "a text without a space is checked", "names that are all used are reported". |
| LC2 | There is no report when a translation of the key reads an unused name: the files are those of the `lang` folders from the package's folder up to its module's that are named for a language (`internal/translations/files.go:62`), whose values are strings or objects of plural forms (`:80`). There is none without such a file, or with one that can't be read. A `laravel.Options.Translations` of another folder is not seen. | Test | `TestAnalyzer` of `translation`, on `shop`, `broken`, `garbled`, and `bare`. Controls "a translation that reads the name is ignored", "a broken file is skipped", "a package without files is checked", "a file that starts with a dot is read". |

## Violations found

The independent enumeration found V1 to V25. The proofs found two more.
Commits are on `main`.

| id | what was wrong | fix | checked by |
| --- | --- | --- | --- |
| V1 | `fieldColumns` and `embedsOf` recursed forever on a struct that reaches itself. | ffbc6be: a path of structs in progress. The model is Opaque. | Test: `models.go:161` Node, `tag.go:263-285`. The framework overflows, so the oracle can't run them. |
| V2 | The key search skipped a struct reached twice at one depth, so Diamond had a key. | 9dab77b: count reaches as reflect does. | Lean + diff: `Fields.diamond_no_key`, `Fields.diamond_old_key`, `Fields.fieldByName_spec`, `TestFieldByNameAgreesWithLean`. Oracle: `column.go:99`. |
| V3 | An embed with no columns got a report the framework can't give. Its message indexes past the end. | ffbc6be, aa82da5: `EmbedFirst` is `""`, and no report. | Oracle: `column.go:111`. |
| V4 | Hooks were not mirrored. | ffbc6be: `checkHooks`. | Oracle: `column.go:113-115`. |
| V5 | The missing key was reported before column Issues. | ffbc6be: a Problem only when no Issue comes first. | Oracle: `tag.go:290`. |
| V6 | `keyGeneratorFor` was not mirrored. | ffbc6be: `readKeyIssue`. | Oracle: `tag.go:294-306`. |
| V7 | `routeColumn` was not mirrored. | ffbc6be: `routeColumn`, with RouteKeyName constants in the tables fact. | Oracle: `column.go:116-117`. |
| V8 | A join row's join struct was not read. | ffbc6be: its columns are read with `db.Fields`' rules. | Oracle: `tag.go:310`. Test: `tag.go:315-318`, whose trigger is empty. |
| V9 | `byte`, `rune`, and `unsafe.Pointer` were written as go/types writes them. | ffbc6be: `TypeString` writes reflect's names. | Oracle: `column.go:104-105`, `tag.go:302`, `:322`, `:337`. |
| V10 | A lookup took the first relationship of a name. | ffbc6be: `Model.Relation` takes the last. | Oracle: `relation.go:145-146`. |
| V11 | WhereBelongsTo checked the kind before the parent. | 02618ed: the pointer check first. | Oracle: `relation.go:195-196`. |
| V12 | modelrelation went on past a join-row T in a write. | 02618ed: a join row stops every check. | Oracle: `column.go:125`. Test: `relation.go:230-234`. |
| V13 | Increment, Decrement, CreateRelated, and CreateManyRelated were missing from the writes. | 02618ed. | Oracle: `column.go:126-129`. |
| V14 | Find, FindMany, FromRoute, FromRouteBy, FirstOrCreate, and UpdateOrCreate were missing from the queries. | 02618ed. | Oracle: `column.go:130-139`. |
| V15 | CreateRelated's belongs_to report ignored a related model the framework can't read. | 02618ed. | Test: `relation.go:236`. |
| V16 | CreateRelated's belongs_to report fired with an unknown R. | 02618ed. | Test: `relation.go:235`. |
| V17 | The R check ignored R's tag Issues. | 02618ed. | Test: `relation.go:237`. |
| V18 | A wrong value for an embed wasn't reported, and later columns were. | 02618ed: `embedValue`. | Oracle: `column.go:141-150`. |
| V19 | Unique and Exists checked a column before their arity. | 02618ed. | Oracle: `column.go:153-155`. |
| V20 | The count operator was checked before the path and R. | 02618ed: it waits for `passed`. | Oracle: `relation.go:205`, `:207`. Test: `relation.go:238-239`. |
| V21 | Struct and interface literals and instances were spaced as go/types writes them. | ffbc6be: `TypeString` writes reflect's spacing and link names. | Oracle: `tag.go:258`, `:327`, `:332`, `:346`. |
| V22 | modeltag checked relationships of a type the framework can't read. | 02618ed: only on a Usable model. | Test: `tag.go:431`. |
| V23 | Aggregate and of_many column messages printed the raw tag column. | 02618ed: they print the column looked up. | Oracle: `tag.go:439`, `:450`. |
| V24 | A scope on a generic model was reported. | 02618ed: silent when the related model can't be read. | Oracle: `tag.go:463`. |
| V25 | An unnamed related type and a Builder of a pointer got the scope message. | 02618ed: silent, and the pointer's own problem. | Oracle: `tag.go:468`. Test: `tag.go:476`. |
| L1 | `Table.joinRow_generic_wrong`: a join row that embeds `Box[int]` got the table of `Box`. | 25f266f: `typeName` writes reflect's names, so the table is `box_ints`. | Oracle: `column.go:89-91`. |
| L2 | `Fix.oldFixable_needs_distinct`: of two relationships with one name, `fixable` judged the one it was at, not the one a lookup finds. A fix could stop a path at a morph_to. | 13dc8ca: judge the name by `m.Relation`. | Lean + diff: `Fix.fix_not_morph_to`, `TestFixableAgreesWithLean`. Control "a fix candidate is judged by its own kind". Oracle: `relation.go:45`. |

## Controls

`scripts/controls.sh` seeds each bug in turn and requires the check after it to fail.
CI runs every control and fails when one isn't caught. The script names the check for each.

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
| a hint changes a word of the framework's |
| words that aren't known have a hint |
| an empty hint has parentheses |
| a want has a wrong word of the framework's before a hint |
| a want's hint holds a word of the framework's |
| a want leaves out a hint |
| the hint of a want needs no end |
| a hint of a want starts with a word of the framework's |
| a hint of a want ends with a word of the framework's |
| the oracle takes off hints in another way than the site list |
| a value whose pointer has the method lacks it |
| a slice of a type can have a method |
| a pointer with a name can have a method |
| a pointer to an interface can have a method |
| a method of an embedded type is the notifiable's own |
| a type with a field of a method's name can have the method |
| a nil has a message to send |
| a pointer in a variable has an & to remove |
| a text with a type of its own goes in a slack.Route |
| the text of any route goes in a slack.Route |
| a report on a method names only the event that embeds it |
| a pointer declares the methods with a pointer receiver |
| a column that a search names is Latest's own |
| a search that names a column names none |
| any path of a list is the root of a disk |
| the path of a file is the root of a disk |
| a file is a directory below the root |
| any path of a directory is the root's |
| a function of another package has paths in the table |
| the number of a menu's answer has to be parsed |
| a check of any basic type parses a number |
| a check of an interface is one of a basic type |
| a function without a context has one to use |
| the context of work has a name |
| model.Query makes each query |
| model.Query makes what each panic names |
| a function that is called where it is made has a name |
| the cache joins a transaction |
| a function of db joins no transaction |
| a declared function is a transaction's |
| a function in a variable is a transaction's |
| a function that any other takes is a transaction's |
| a function that is called at once is given to one |
| a transaction's context without a name can be passed |
| a variable of the name of a transaction's context is it |
| a context that a function passes on has no transaction |
| the cache takes the transaction out of its context |
| a transaction in the work lends no context |
| a request has an ended transaction |
| a work's context has its name anywhere |
| a context that is assigned is the one that was given |
| a goroutine ends before its transaction |
| a message from a channel has an & to remove |
| a type of another module can have a method |
| an interface without a name can be edited |
| an event without a name can declare a method |
| a type of any module is the user's |
| a module whose name starts with the user's is the user's |
| a type that Go declares has a package |
| a pass without a module has one |
| a hook may have type parameters |
| a method that names a table may have type parameters |
| a WithRequired is a With |
| a path past a morph_to relationship filters by another method |
| Has sets a key that the children lack |
| a factory attaches a parent |
| a factory's model has its key before Create |
| a Relate outside a factory has a For |
| the first of two relationships with one name takes a parent |
| a parent that is no model has a relationship |
| the first of two relationships that fit a parent is meant |
| Relate sets a key that the child lacks |
| Relate links through a join table |
| Has takes a model that exists |
| a Relate outside a factory has a factory to give |
| a function of another model is a type argument |
| AttachWith takes no name |
| a slice of keys is a key |
| any column near created_at holds a time |
| any key grows with time |
| a join table has a key to set in the related model |
| every relationship has the ID as its local key |
| a text goes in a column of numbers |
| a number goes only in a column of its size |
| a text goes only in a column of its type |
| a pointer to a column's type can't hold it |
| the value in a pointer can't go in a column |
| the first of two inverses is meant |
| a belongs_to relationship is an inverse |
| a relationship named as its column needs a longer column |
| a field of another column can be added again |
| any field has the column that is missing |
| a morph_to relationship takes a foreign_key |
| a hook has a parameter without a name beside one with a name |
| a factory of a parent is one that exists |
| a pointer to a parent is no model |
| a column that Latest gives itself is in the call |
| an unexported method can be a scope |
| a type of another module can have a scope |
| a DetachFrom adds a link |
| a model of another relationship is attached to this one |
| a model that a join table can link is meant for the key |
| a column that the model lacks can be updated |
| a child that is no model is a parent |
| a child of another model is a parent |
| a child that Has takes is a parent |
| a child that can be a parent is a parent |
| the time of the last change is close to that of the creation |
| a nil compares with an encrypted column |
| an empty text compares with an encrypted column |
| a pointer to an encrypted value isn't read |
| a like compares with an encrypted column |
| any column is encrypted |
| a raw expression is compared as a value |
| an order on an encrypted column has the fix of a hash |
| a rule on an encrypted column has the fix of a query |
| a key in the related model belongs here |
| an interface is the user's to change |
| a callback can declare the Handle method of a job |
| a method that the package calls has no purpose of its own |
| a job of another module has a method to edit |
| a dispatched workflow has another signature than a job |
| a started job has another signature than a workflow |
| a workflow's Handle method loses its output |
| a workflow's Handle method may keep two outputs |
| a workflow's error is its output |
| a listed workflow has another signature than a job |
| a job can have a callback's method |
| a callback can have a Handle method |
| a callback loses the batch that it takes |
| any method of a pointer makes its value a job |
| a callback that is listed is dispatched |
| a name in a loop is written twice |
| an inbox gives one value |
| the options that a job embeds are its own |
| a channel's parameter with a field may repeat a name |
| a channel's parameter with a field may lack its end |
| a channel's parameter with a colon names a field |
| dots make any path a channel |
| a channel starts with a slash's dot |
| a channel's parameter with a text after it is known |
| a channel's parameter with a text before it is known |
| a channel's parameter with a wrong name has something beside it |
| a struct of any package has fields to export |
| any type can be declared as a struct |
| a chan is a complex number |
| a func is a complex number |
| an unsafe.Pointer is a complex number |
| a field in an interface's value is no one's to change |
| a field that holds an interface is the user's |
| a field of another module's struct can be left out |
| a report names no other field to leave out |
| the worker reads an interface's value back once its fields are exported |
| a name exports an embedded field |
| a name gives a time.Duration a form |
| a name lets an interface be decoded |
| a type that encodes itself can be embedded without a name |
| an embed option leaves room for a name |
| an unexported type encodes itself under a name |
| a want has another reason than json/v2 gives |
| a want has another reason than json/v2 gives for a value in a call |
| a service can be stored once its field is exported |
| a blank field can be exported |
| a step has a place to make a service in |
| a step has a place to set a field in |
| a report names each of many fields |
| a service with a tag can be exported |
| a service with a JSON name of its own is stored |
| a service without its option is stored |
| a struct with a service can be embedded |
| a field that fails with a report has to go |
| every name has an upper case |
| a length of time of another module can be another type |
| the argument of a generic type is no one's to change |
| the value in an interface has the type of its struct |
| a service in a struct is stored |
| a type that encodes itself is stored with its fields |
| a brace of a channel can lack its other one |
| a brace of a channel can be in others |
| a brace of a channel can close nothing |
| a brace of a channel can stay open |
| a type of Go is a column |
| integer is a column |
| number is a column |
| a duration is a number to parse |
| WhereIn takes any value in place of an operator |
| a pattern of any type can go to WhereLike |
| each method with an operator has the methods of Where |
| only an operator in lower case has a method of its own |
| bytes are a list for WhereIn |
| a subquery in place of a value is no list |
| an array in place of a value is no list |
| a db.In of one value can lose its db.In |
| any function of db with a list is db.In |
| any method named In is db.In |
| a db.In in a db.In is a list for WhereIn |
| a model's query has no column to choose |
| FindMany is WhereIn to its user |
| WhereNotIn is WhereIn to its user |
| a pointer to numbers has none to convert |
| a slice of anything has numbers to convert |
| the words of reflect show their cause |
| a pointer to anything is one row's |
| SelectSets has a method for one row |
| a db.In of a subquery has no subquery to take |
| a list in a pointer is one value |
| a pointer to a number isn't one value |
| a nil is one value |
| a slice of rows is one row's destination |
| a slice that a write fills has a method for every row |
| bytes are rows |
| FindInto has a method for every row |
| a map holds one column |
| a write to a subquery has no hint |
| a column of any type has a String's hint |
| a file of two functions has one to list |
| a panic names the call that is made |
| a context in a transaction has a start to change too |
| a method named main is a program's |
| each function of a command is main |
| a function named main is a program's in any package |
| a handler in main has no request to pass |
| a context without a variable starts from one |
| any context is a test's |
| a variable in a context isn't named |
| a context that can't be named is used |
| a request takes a context without a name |
| a document that is no struct has another signature |
| a document of another package can be a struct |
| Latest has no near column |
| the models page shows a report the analyzer doesn't give |
| the models page lists a silent example that reports |
| the factories page shows a report the analyzer doesn't give |
| the scheduling page shows a report the analyzer doesn't give |
| the scheduling page lists a silent example that reports |
| the scheduling page shows two spaces as one |
| a page writes two spaces that HTML shows as one |
| the fix that a diff shows still has the report |
| the fix that a diff shows doesn't build |
| the new side of a diff isn't an example |
| a line of a diff without a mark is of both sides |
| a diff may change nothing |
| a silent example may be a diff |
| a report in the preamble of a new side doesn't count |
| a diff may take all the code away |
| an analyzer that fails is silent |
| other tests list the folders of the examples |
| the README names another framework version |
| testdata requires another framework version |
| a second want has no case of its own |
| the README's Overview shows another column |
| a role is added without a case in column |
| HasWith goes on past Relate without its keys |
| a factory of a join row is checked at Create |
| HasWith calls only Relate |
| the factory chain goes on past a call that may panic |
| the factory lookup waits for the relationship's model |
| For checks a parent whose ID is zero |
| a struct that embeds a factory is a model to For |
| For reads the first argument of a method expression given one call |
| Recycle checks a spread nil |
| Recycle checks a slice as a model |
| a parent whose type can't be spelled is refused |
| a parent of an interface type isn't a model |
| a nil pointer is a parent |
| a parent without an ID has a zero one |
| a nil embedded pointer holds a zero ID |
| an embedded pointer left out holds a zero ID |
| a parent that is a pointer to a literal isn't read |
| a dereferenced parent isn't read |
| a parent made by new isn't read |
| new of a value isn't read |
| a literal that leaves out its ID is taken |
| an embedded struct's ID isn't read |
| a literal without keys gives its ID first |
| an interface that holds a zero is a zero ID |
| an empty string is an ID |
| a constant zero is an ID |
| an empty slice is a zero ID |
| an array literal with elements is a zero ID |
| a nil isn't a zero ID |
| a converted parent isn't read |
| a type parameter's literal is read as a struct |
| a value behind an unsafe.Pointer is read as the model |
| a zero ID is reported as no model |
| modelcolumn reports a refused parent |
| a null local key stops HasWith at Relate |
| a driver.Valuer key is taken as known |
| a uuid.UUID key is taken as a driver.Valuer |
| the Lean model's factory words differ from the framework's |
| the Lean model's morph_to takes any parent |
| the Lean model's Associated reads a join row |
| the Lean model's read passes a Problem off as unread |
| the Lean model's read gives an unread type another reason |
| the Lean model's model function gives an unread M another reason |
| the Lean model's Create gives an unread M another reason |
| the oracle predicts requireID for an int64 key |
| a struct type in parentheses isn't unwrapped |
| the tag oracle skips a struct type in parentheses |
| an area leaves out a group of cases |
| a declaration whose wants all run is named in unrun |
| a statement no test runs |
| a proof skips the kernel's check |
| a proof file is not imported |
| INVARIANTS.md states another total |
| a form's Authorize method may have any signature |
| a struct inside a form may authorize the request |
| no form authorizes the request |
| an Authorize method that a form has from an embedded struct is its own |
| an Authorize method that a form has from another type is no problem |
| a struct seen at the top level is seen inside the form |
| a list is no part of a form |
| a pointer is inside a form |
| the walk for Authorize methods goes into a Sometimes as a struct |
| a type parameter has no field of an authorized form |
| a type parameter hides the Authorize method that a generic type declares after it |
| a type argument's Authorize method is at the generic type's field |
| a generic type's own Authorize problem is at the field around it |
| a nested struct is reported where it is embedded |
| a generic type's Authorize method is reported for each instance |
| a method that an embedded type of another package gives is at the call |
| a mistake of another package is reported at one of its places |
| an embedded struct with a name in its tag authorizes the request |
| an unexported embedded struct authorizes the request |
| a field of a struct type is embedded |
| an unexported embedded struct has no Authorize method |
| every unexported embedded struct has an Authorize method |
| a type with two embedded Authorize methods has none |
| the Authorize method of a field is the struct's |
| an unexported embedded interface is any type |
| an unexported embedded type may have an Authorize method |
| an embedded list may have an Authorize method |
| an embedded list always has an Authorize method |
| a list inside an unexported embedded struct has an Authorize method |
| an embedded interface's Authorize method may have any signature |
| an embedded interface inside a form authorizes the request |
| an embedded interface never authorizes the request |
| the Authorize method of an embedded interface is the form's |
| the framework finds the Authorize method of an unexported interface |
| the Authorize method of an interface's field is embedded |
| the structs that an embedded struct embeds run no Authorize method |
| a call of web.Request gets out of a pointer to itself |
| an Authorize problem has the words of another |
| validationform reports an Authorize method |
| webform reports every problem of a form |
| a conversion of nil is a pointer to a form |
| a call with a nil is nil |
| a destination in an interface is known |
| a call that validates takes a pointer to anything |
| a call that binds needs a struct |
| a call that binds needs a pointer to a struct in the words of Validate |
| QueryInto needs a destination in the words of Validate |
| validation.Validate needs a destination in the words of web.Request |
| a type argument is the destination |
| a destination whose words aren't known is reported |
| the Lean model calls every Authorize method |
| the Lean model agrees with a struct seen at the top level being seen inside the form |
| generated forms pass with an Authorize method of any signature |
| the want of an Authorize method isn't what the framework says |
| the want of a destination isn't what the framework says |
| the web page shows a report the analyzer doesn't give |
| a call runs no Authorize method on nil |
| every form that a call is given is a new one |
| a form that the function makes is no new one |
| a literal without values is no new form |
| a literal with values is a new form |
| a variable is a new form |
| new gives no new form |
| new of a value gives a new form |
| any function gives a new form |
| an embedded interface is never nil |
| an embedded pointer is never nil |
| every embedded pointer has an Authorize method |
| a pointer in an embedded struct is never nil |
| an embedded struct ends the walk for what is nil |
| a form's Authorize method never sets a pointer |
| an Authorize method of a value receiver sets a pointer |
| an embedded type's Authorize method runs before it as the form's |
| an Authorize method sets no pointer of an embedded struct |
| a pointer that may be nil is nil |
| a form is read on past a pointer that may be nil |
| a nil pointer of an embedded struct is at the call |
| a nil pointer is at the closest embedded struct alone |
| a generic form's nil pointer is reported for each instance |
| the Lean model agrees with a method of a value receiver setting a pointer |
| generated forms pass with every embedded pointer having an Authorize method |
| the Lean model gives every Authorize method a value receiver |
| the want of a nil pointer isn't what the framework says |
| the web page shows a nil pointer in words the analyzer doesn't give |
| input binds to a channel |
| input binds to a uintptr |
| input binds to an unsafe.Pointer |
| input binds to the fields of a type that reads text |
| a type seen before ends the walk for what input binds to |
| input binds to a Sometimes as to a struct |
| a type parameter is a type that input binds to |
| a transform tag may be on a number |
| a field that input can't bind to is a type alone |
| a field that input can't bind to has its Go name |
| the want of a field that input can't bind to isn't what the framework says |
| the want of a transform tag isn't what the framework says |
| the web page shows a transform tag in words the analyzer doesn't give |
| the Lean model knows every transform tag |
| generated forms pass with input binding to any type |
| generated forms pass with a transform tag on any type |
| a type argument that input can't bind to is the generic type's mistake |
| a type parameter hides what input can't bind to after it in a generic type |
| the methods of a type parameter are those of an interface |
| a type parameter under a transform tag holds no text |
| a generic type's own field that input can't bind to is at the call |
| a generic type's transform tag is its type argument's mistake |
| an embedded struct has the mistake of a type argument that it gets |
| a field of another package that input can't bind to is at the call |
| another mistake of a generic type is the one of its type argument |
| a Rules method that an embedded type of another package gives is at the call |
| a job has the methods of its pointer |
| a Handle method with a type parameter makes a job |
| a method that a value has is only its pointer's |
| a Handle method of any signature makes a job |
| an alias of context.Context is another type to a job |
| a callback may take a batch without its pointer |
| a list of middleware is one middleware |
| a job method that gives a string gives anything |
| a function that takes jobs isn't read |
| a slice given to Dispatch is the jobs in it |
| a slice given to Bulk is a job |
| a slice in a slice given to Bulk is a job |
| the jobs of a list of any aren't read |
| a job of a list with an index is none |
| each job of a slice of one type is reported |
| a test's own schedule dispatches to the queue |
| a schedule in a variable is a parameter |
| a schedule that a call returns is a parameter |
| a queued listener's job isn't read |
| a queued listener's event is its job |
| a method expression's receiver is a job |
| one call that gives the arguments of a dispatch has several |
| a job in an interface is known |
| nil is a job that is known |
| a chain in a batch is a job |
| a batch in a chain is a job |
| any struct with Jobs lists jobs |
| any list of laravel.Options lists jobs |
| a job of laravel.Options is dispatched |
| a package's listed job is dispatched |
| a listed job that can't run is reported as a dispatch |
| a Handle method with the wrong signature is none |
| a Handle method of the pointer is none |
| a pointer's Handle method may have any signature |
| a dispatched callback is no callback |
| a callback has a Then, Catch, or Finally of any signature |
| a callback can't take the batch |
| a dispatched slice has no words of its own |
| a dispatch whose words aren't known is reported |
| a job that can't run has a method that is never called |
| a method that is never called is reported at each job |
| an optional method may have any signature |
| a job without options has an ID |
| the Failed method isn't an optional one |
| a method whose job's words aren't known is reported |
| a queued listener's job may be a pointer |
| a slice of a named type is a job without a Handle method |
| a slice of anything holds jobs |
| a list of any holds no jobs |
| Dispatch takes a slice as the jobs in it |
| options without a field for an ID ask for it |
| options with a field for an ID ask for none |
| options that aren't a literal ask for no ID |
| the options of a generic job aren't found |
| a return without a value gives unknown options |
| a dispatch that fails has no want |
| a job that runs has a want |
| a listener that boots has a want |
| a method that the framework calls has a want |
| a method that is never called has no want |
| the queues page shows a report the analyzer doesn't give |
| the words of queuejob need a row in SITES.md |
| a function that starts workflows isn't read |
| the key of a start is its workflow |
| a package's listed workflow is started |
| the jobs of laravel.Options are its workflows |
| a list given with ... is a workflow |
| a nil in a list of workflows has no report |
| a workflow may take anything |
| a workflow has no output |
| a workflow may have several outputs |
| a workflow's last result may be anything |
| a nil workflow has a type |
| a listed workflow has the words of a start |
| a Handle method that isn't a workflow's is none |
| a workflow's Failed method may have any signature |
| a workflow without a Failed method has a wrong one |
| a workflow's Handle method of the pointer is none |
| a workflow whose words aren't known is reported |
| a workflow that can't run has a method that is never called |
| a workflow's Failed method isn't an optional one |
| a workflow's options are those of a job |
| a listed workflow that stops the boot has no want |
| a listed workflow that boots has a want |
| a start that fails has no want |
| a start that runs has a want |
| a workflow's method that the framework calls has a want |
| a workflow's method that is never called has no want |
| the words of workflow's starts need a row in SITES.md |
| a listed value whose words aren't known is reported |
| the job of a queued listener stops no boot |
| a nil pointer of a queued listener has the errors of its type |
| a queued listener's job that can't run has two reports |
| a list in a variable isn't read |
| a list of another package isn't read |
| a list that its package changes is the one that it starts as |
| an element that is assigned changes no list |
| an element whose address is taken changes no list |
| a value in an interface in a list has a known type |
| the jobs of a list in a variable are its workflows |
| the workflows of a list in a variable are its jobs |
| a job's method may have any signature |
| a job without an optional method has a wrong one |
| a job's Middleware may have any signature |
| a job's UniqueID may have any signature |
| a job's Failed may have any signature |
| a callback's Then may have any signature |
| a callback's Catch may have any signature |
| a callback's Finally may have any signature |
| a type with a wrong method is said to be no job |
| a listed callback is no callback |
| a job may be a callback too |
| Unique makes no job unique |
| UniqueFor makes no job unique |
| a unique job is debounced |
| a JobOptions of any type has the options |
| an option that is false is set |
| an option that is zero is set |
| an option that isn't known is set |
| a list named with its package isn't read |
| a listed job that stops the boot has no want |
| a listed job that boots has a want |
| a type that is no job releases itself |
| each job has a single try |
| a release that two jobs share has two reports |
| a release of a job whose words aren't known is reported |
| options that only a pointer has are none |
| options that aren't a literal are read |
| a JobOptions of any type sets the tries |
| a job with three tries has one |
| a job whose Tries is 1 has more |
| a Tries that isn't a constant is one |
| a job with a RetryFor has a single try |
| a RetryFor below zero is none |
| a RetryFor that isn't a constant is none |
| a release that a middleware gets is certain |
| a middleware that only a pointer has is none |
| the last middleware is the first |
| a middleware that is a literal isn't read |
| a middleware that a call gives isn't read |
| a function that gives a middleware is one |
| a function in a method releases the job |
| a second release is the first |
| any error that a function gives is a release |
| a deferred function changes no error |
| a deferred function changes an error without a name |
| an error with a name changes by itself |
| a job without a JobOptions method is told to change it |
| a release in a test is reported |
| a Middleware of any type is the framework's |
| the fix for a generic job is in its instance |
| the fix for a pointer to a generic job names a value |
| a method without statements returns something |
| options that the framework doesn't call may ask for an ID |
| a job in a variable's list isn't read for its release |
| a release that ends the job has no want |
| a release that the job survives has a want |
| the words of a release need a row in SITES.md |
| a JobOptions that gives anything is meant for the framework |
| a JobOptions that takes the options has a purpose of its own |
| a JobOptions that gives a workflow's options has a purpose of its own |
| a pointer to the options is another type |
| a DebounceID that gives a number has a purpose of its own |
| a test's job names a report outside the tests |
| a test's job has no report |
| a job's method of another package is read |
| a method that two jobs embed is reported twice |
| an ID of another signature is one that the options ask for |
| a job's method that the package calls itself is reported |
| a method with two mistakes keeps its pointer receiver |
| the job of a pointer needs a value receiver |
| another name of a job is another job |
| a type that is no job has options |
| the method of a generic job is another type's |
| a workflow's options of another signature have a purpose of their own |
| a job's options that are never read have no want |
| a workflow's options that are read have a want |
| a job given to a chain's Catch only lacks the method |
| a callback with the method of its place is reported |
| a value that is no callback lacks a method |
| a callback's pointer has a method of any signature |
| a chain fails for a callback that a batch refuses |
| a generic callback is told to declare a method |
| a chain's callback whose words aren't known is reported |
| a batch's callback whose words aren't known is reported |
| a batch says twice that its callback has no method |
| a callback isn't told where it is given |
| a callback that a chain never runs has no want |
| a callback that a chain runs has a want |
| a batch that is refused has no want |
| a chain is no group of jobs |
| a batch is no group of jobs |
| a chain in a batch holds a chain |
| a batch that is added to a chain is in a batch |
| a batch in a chain is in the batch around that |
| a chain is written with one call |
| a chain that a job adds is a member of a batch |
| a chain with a queue of its own is its jobs |
| a job that adds a batch to its chain is in a batch |
| a listed chain is dispatched |
| a chain with settings is told to add its first job |
| the work of any call has a parameter |
| a slice of batches holds one |
| a chain that is dispatched on a queue is told to dispatch itself |
| the step of a context is a run's |
| a call of CurrentStep is read twice |
| any function that gets a function runs a step |
| the context of a step that is assigned is the step's |
| each tag called queue is a model's |
| a line of a struct has one field |
| a job with a model is a workflow |
| a chain that is refused has no want |
| a chain that the queue takes has a want |
| a batch that is added to a batch has other words |
| a scheduled chain has no want |
| a step that asks the run has no want |
| a step that asks its context has a want |
| the tag of a job's model does nothing |
| the words of a chain's callback need a row in SITES.md |
| a sleep with an option has no name |
| a task that was waited for is outstanding |
| a loop waits for no task in the pass before |
| a function that is called at once waits for no task |
| a function literal sleeps where it is written |
| a deferred sleep runs where it is written |
| a goto starts the task that it jumps over |
| the time of a sleep waits for no task |
| another variable holds the same run |
| a sleep beside two tasks has two reports |
| a workflow with a name of its own has that of its type |
| a workflow has the name that only its pointer gives |
| a workflow of a command has the path of its package |
| a job sleeps as a workflow does |
| any method of a workflow is its Handle |
| a variable from before holds no task |
| a task beside another value is read |
| any operation of a run starts a task |
| the statements of a case start no task |
| the statements of a select start no task |
| a task with its type argument has no run |
| a run that sleeps beside a task has no want |
| a run that waits for its task has a want |
| a callback in the form that isn't listed has two reports |
| a call that gives a sleep its arguments gives no name |
| a workflow has the name of the type that it embeds |
| what only a test imports lists a job |
| what a package dispatches isn't a fact |
| a package has only its own dispatches and those of its imports |
| a listed form of a mistake has a report too |
| a listed workflow of a mistake has a report too |
| a callback that the application doesn't know isn't read |
| a callback that is no job is known |
| a dispatched callback has two reports |
| a dispatch that can't run has two reports |
| a type whose pointer has another name has one form |
| a workflow's name is a job's |
| a test lists the application's jobs |
| a test dispatches the application's jobs |
| the job of a queued listener is in no list |
| the types of a list in a variable aren't read |
| a form that a list has isn't known |
| a form that another package lists isn't known |
| a dispatch beside its list isn't read |
| two dispatches of another package have two reports |
| two dispatches on a line have two places |
| a type and its pointer have one name |
| a generic type has one name |
| a type of a function has a name |
| a dispatch in a form that isn't known has no want |
| a dispatch in a known form has a want |
| a report at a list has another place than the dispatch |
| the hint at a report needs a row in SITES.md |
| a callback is dispatched |
| a list that has a pointer has a value |
| a report has each place |
| one place is a list of places |
| a step that Go starts has no name |
| a SleepUntil has no name |
| a WaitWithin waits for no token |
| a Next reads no inbox |
| the statements of a case aren't read |
| the statements of a select aren't read |
| a step after a return is certain |
| a loop that ends early runs twice |
| a step repeated in a pass of a loop has two reports |
| a loop over 1 runs twice |
| a loop over a list of one runs twice |
| a loop over a map is certain to run twice |
| what an if does first isn't read |
| the condition of an if isn't read |
| a function literal runs where it is written |
| an operand of an and always runs |
| an operand of an or always runs |
| a return in a function literal leaves the statements around it |
| an error check leaves the statements around it |
| the else of an error check never leaves |
| a return doesn't leave |
| a break doesn't leave |
| a panic doesn't leave |
| err == nil is an error check |
| a check for one error is an error check |
| a check for any value is an error check |
| the first read of any inbox is of a token that is known |
| a name that isn't a constant is empty |
| two runs share their names |
| a sleep and a step share their names |
| a call with its type argument has no run |
| any option names a sleep |
| a sleep whose name is empty has a name |
| a run that reaches a name twice has no want |
| a run that completes has a want |
| a prop function may have more parameters |
| a prop function may take anything |
| a prop function may have more results |
| a prop function's second result may be anything |
| an alias of context.Context is another type to a prop |
| a function that encodes itself is reported |
| a function whose pointer encodes itself is reported |
| a prop function's want names another type than the framework |
| a prop function that isn't called has no want |
| a later argument of inertia.Render isn't read |
| the value given to inertia.Share isn't read |
| one call that gives the arguments of inertia.Share has three |
| the value given to inertia.Scroll isn't read |
| any literal with a function shares props |
| props returned with an error are shared |
| a shared call that gives both results has two |
| a function inside Share returns the shared props |
| a Share literal isn't read |
| a Share function by name isn't read |
| a Share method isn't read |
| a map[string]any isn't props |
| a map of functions is props |
| props inside others aren't read |
| a pointer to a page isn't read |
| a function in a page's field isn't reported |
| an omitzero field always gives a prop |
| an omitempty field always gives a prop |
| a page's earlier field keeps its name |
| a page's field that json skips gives a prop |
| a page's embedded struct is one prop |
| any struct in a page gives its fields |
| a page's embedded struct with a name gives its fields |
| a page's field that isn't exported gives a prop |
| a page's embedded pointer is never nil |
| an embedded pointer inside an embedded struct is never nil |
| a prop function whose type isn't known is reported |
| a prop called head is taken |
| a prop whose name only starts like head is refused |
| head is refused inside another prop |
| a computed name of a prop is known |
| a page's field called head is taken |
| a page's field with omitzero always takes the name head |
| the want of a prop called head isn't what the framework says |
| an empty title template is read |
| a title template may have two places for the title |
| a title template in a case isn't read |
| a title template in a select isn't read |
| a title template is read whatever comes next |
| no call after a merge gives another head |
| a call in a prop function may give another head |
| a call given the request gives no other head |
| a call given a context gives no other head |
| a page returned with an error is a handler's |
| inertia.RenderPage renders no head |
| a view always renders the head |
| any function given a head merges it |
| one call that gives the arguments of head.Merge has two |
| any field of a head is its title template |
| a computed title template is known |
| the want of a title template isn't what the framework says |
| a later argument of inertia.Render replaces no prop |
| an earlier argument of inertia.Render replaces a later one |
| a Share function of two middleware is read twice |
| a call of a function in a variable gives no other head |
| a call of a literal gives no other head |
| a name that the call shows whole starts elsewhere |
| a path with all its parameters lacks one |
| the root has a mux's end in a hint |
| any earlier route is the one in conflict |
| two routes that share some requests are the same without a ? |
| a route answers for one of other methods |
| a route with a ? answers no more than the other |
| the methods of a redirect are in every conflict of it |
| every route of all methods is a redirect |
| only the later route of a conflict has a hint |
| only the earlier route of a conflict has a hint |
| a permanent redirect answers only GET |
| a parameter of a path that can't be read has a name |
| a constraint's name is in a path that lacks it |
| a prop function of several values gives the last |
| the error of a prop function is its value |
| a prop function gives a function |
| a scroll prop takes any value |
| a scroll prop's function always gives a value |
| a field of a function without a value can be declared |
| an embedded function can be declared as a field |
| a field of a type argument can be declared |
| a field of another module can be declared |
| the field to declare is of another type |
| a pointer to a pointer to a pointer is one to a form |
| the call makes the pointer that it is given |
| the call is given the pointer that it makes |
| a form without a pointer has another struct to declare |
| a nil is a query's destination of another type |
| a body needs a struct as a query does |
| a form that the call is given has a nil to fill |
| any problem of a form is an interface that is nil |
| ValidateIn takes a form without its bag |
| Query makes a form for ValidateInto |
| a call of the method of a type inside the form is enough |
| a type argument has a field to give another type |
| an interface inside the form has no field to change |
| a type that isn't exported has no field to name |
| an embedded list has no field to name |
| a field for an upload has no other type |
| a list of any interface holds uploads |
| a map holds uploads in a list |
| the file of a multipart form is no upload |
| an embedded pointer isn't nil when the form calls it |
| the rules of a type run in any field |
| a struct inside the form calls an Authorize method |
| a type of another package has no package in a hint |
| a type has its own package in a hint |
| an upload's field of another module can be edited |
| an embedded field of another module can be edited |
| the field of a nested struct of another module can be edited |
| the web page shows a prop function in words the analyzer doesn't give |
| the words of inertiapage on functions need a row in SITES.md |
| a function that reads the user isn't read |
| a user type needs no remember token |
| the User of any package is auth's |
| the ability of a type isn't auth's |
| a user type has the methods of its pointer |
| a type that a guard can log in is reported |
| a read whose words aren't known is reported |
| the last type argument is the user |
| an interface that is no user type has no methods |
| a pointer that is no user type has no methods |
| a user type lacks the methods of its pointer |
| an auth method of another type only needs a value receiver |
| an auth method of another type is missing |
| a pointer to a type with an auth method of another type is told to change the method |
| an auth method with type parameters is one to change |
| a type of another module can have the auth methods |
| a type that lacks one auth method is told to have all |
| a type that lacks each auth method is told to have one |
| a read as a type without the auth methods has no fix |
| a user who is read as another type may join each channel |
| a read that panics has no want |
| a read that a guard allows has a want |
| a want names another type than the read |
| a channel's want names another type than its callback |
| the auth page shows a read in words the analyzer doesn't give |
| the words of authuser need a row in SITES.md |
| a dropped check isn't reported |
| the error of auth.Can is a denial |
| a user that is nil for a wrong password may be dropped |
| the user of a reset token may be dropped |
| a case that drops the user follows its report |
| a call of auth.Check is a check of the user |
| a check that a test drops is reported |
| a check outside a function is reported |
| a method of a response takes its refusal away |
| each method of a response gives the response |
| a check that defer runs has a fix |
| a check that go runs has a fix |
| a return in a function literal stops the function around it |
| the second result of a check is always dropped |
| a check whose result has a name is dropped |
| a check in a var is kept |
| a check that stops the user has a want |
| a case that follows a report lets everyone in |
| the auth page shows a check in words the analyzer doesn't give |
| the words of authresult need a row in SITES.md |
| a lookup with a defer is read |
| a lookup that asks first whether the row is there is read |
| a guard that finds the user twice is read |
| a method of Users finds another model whose user may be gone |
| an error that other code reads is given back as it is |
| a user that other code reads says nothing |
| a return before the one of the error answers nothing |
| an error branch may answer otherwise |
| an else branch may answer otherwise |
| an error compared with sql.ErrNoRows is compared with nil |
| an error that a function literal changes is given back as it is |
| an error whose address is taken is given back as it is |
| an error that the lookup doesn't declare is given back as it is |
| auth.Found is asked for where the error may be nil |
| auth.Found is asked for in place of a changed user |
| a query of many models finds one |
| a query of another model finds a user |
| a guard that finds a model of its route means no 404 |
| a guard that reads the path means no 404 |
| a guard that reads the URL's path means no 404 |
| a guard that reads the query means a 404 |
| a guard's helper reads no path |
| a guard's function value reads no path |
| a guard that keeps its request reads no path |
| a guard that reads the host means no 404 |
| a guard that reads the hostname means no 404 |
| a guard that reads the host's URL means no 404 |
| a guard that reads the value of a middleware means no 404 |
| a function that gets a guard's context reads no path |
| a guard's context in a variable of its own is out of sight |
| a guard's context in a variable of the package is in sight |
| a guard's request in another variable is in sight |
| a lookup that a test calls is the package's |
| a guard whose result has another name isn't read |
| a guard whose user isn't known finds one |
| a lookup that another package gives to auth has no fact |
| a lookup is auth's without laravel.Users |
| a lookup that the package given it calls too is only auth's |
| a test gives the application its Users |
| a query of another package finds a model |
| a guard given to Or isn't read |
| a lookup that the package calls itself is read |
| a lookup that the package calls on an interface is read |
| a lookup with a want gives nil and nil |
| the advice lets a banned member in |
| a form that is only bound is authorized |
| a form with rules that is only bound is validated |
| a form without rules is validated |
| a form that is given to a function is never validated |
| a form that the package checks by hand is never validated |
| a validator checks no form |
| a form in an interface with rules is never validated |
| a form that the package calls the rules of is never validated |
| a form that Validate panics on in words of no analyzer is reported |
| a form that another package validates is reported |
| a form whose part is validated is reported |
| a form inside one that is validated is reported |
| a package that validates any form counts only for itself |
| a type that an exported name leads to is for its package alone |
| a form that a method gives is for its package alone |
| a package that validates an unnamed form tells nothing |
| a program without an application is reported |
| a call that two imports know of is two |
| a call of another module is reported |
| a type of a function is given a method |
| a tag that asks for nothing is reported |
| a transaction in another one is reported |
| a validate tag beside rules of the call is reported |
| a tag of a form with a Rules method is reported |
| a form tag of a field with a json name is reported |
| a name in a form tag is never checked |
| a package that reads tags is reported |
| a form that goes to a function has its tags reported |
| a failed response without an earlier write is reported |
| a write outside the transaction counts |
| a query on another connection counts |
| a failure of anything is a failure of a write |
| a branch that does more than answer is reported |
| a context that is assigned is the transaction's |
| an update in a branch writes what it must not |
| a field whose presence is asked is reported |
| a form that is given away is reported |
| a form that holds a default is reported |
| a method of the form that asks is not asked |
| a method of a form of another package is not asked |
| a method of a form in the form is not asked |
| a method that gives its form away is not asked |
| validation.For is given the form away |
| an unchecked checkbox is an omitted value |
| a rule of a field asks whether it was sent |
| a rule.Field of another method asks nothing |
| unchecked checkboxes of a list are omitted values |
| a form that is read as JSON is authorized |
| a method that the package calls never runs |
| the validation of another form authorizes this one |
| a function that takes any value authorizes it |
| a form that a middleware reads is never authorized |
| a form that Validate panics on is reported as never authorized |
| a list that Validate refuses is a form |
| a form that a test binds is reported |
| a form that the package validates elsewhere is never authorized |
| a method that validates later validates nothing |
| a method that validates one form later validates any |
| a method that validates one form later validates none |
| a method that validates a form of any type later validates one |
| a function that validates any value validates none |
| a function that validates a form of any type validates one |
| a method of a form that is given no request may authorize it |
| a form in an interface is never authorized |
| a function that takes several forms authorizes none |
| a function takes no form that it authorizes |
| a function gives no form that it authorizes |
| a struct holds no form that is authorized |
| a link that fails its check gets a 500 |
| a form that is authorized has a want |
| the call that a report names authorizes nothing |
| the words of a form that is never authorized need a row in SITES.md |
| a function of the application isn't followed |
| a function of another package isn't followed |
| a package that imports no framework package reaches no query |
| the framework's own functions are followed |
| a function literal of a function that is followed is read |
| a function's context is its first parameter |
| one call that gives the arguments of a query has several |
| every function of db and model runs a query |
| every cache refuses a canceled context |
| every queue refuses a canceled context |
| every mailer refuses a canceled context |
| a function of db that returns no error runs a query |
| a request that a function assigns is the handler's |
| a variable of the request's context isn't followed |
| any method of a request gives its context |
| a method is named without its type |
| laravel.Background runs no work |
| a request's Background runs no work |
| cache.Flexible runs no work |
| a cache's Flexible runs no work |
| db.AfterCommit runs work after the response |
| laravel.OnFinish runs work after the response |
| one call that gives the arguments of background work has several |
| work outside any function is read |
| a request in the cache's work is reported in a transaction |
| a transaction that a context opens is a request's |
| work that starts in a transaction is inside it |
| the cache's work in a transaction is outside it |
| any function with a context is a transaction's |
| a variable of a var declaration isn't followed |
| a function's need names its last call |
| one call that starts several variables has a value for each |
| one call that starts several variables of a var has a value for each |
| a function has a need for each call |
| a function with a context of its own isn't read |
| a function in the work uses the work's context |
| work that work starts is reported twice |
| a request that the work declares is the handler's |
| a context around the work is the request's |
| a request is reported again in the transaction that it opens |
| a report leaves out the application's function |
| a context named _ can be used |
| a context without a name has one |
| a function that takes a request can be given a context |
| work that fails after the response has no want |
| work that passes after the response has a want |
| a refresh that fails after the response has no want |
| db.AfterCommit waits for no commit |
| laravel.Background waits for no commit |
| a refresh of the cache waits for the commit |
| a commit in the work comes before the response |
| the work's start is that of an inner function |
| a savepoint's work waits for its own commit |
| any context is that of an ended transaction |
| a call that joins no transaction fails with it |
| a function that is no argument is a call's |
| any call starts work |
| AfterResponse runs no work |
| AfterResponse may run before the response |
| a function of AfterResponse in a transaction is inside it |
| a function of AfterResponse is given a context |
| dbtransaction misses what is left to it |
| dbtransaction reports a request that a function takes |
| dbtransaction takes each context of a request for it |
| a context made in the transaction is reported twice |
| a context made before the transaction is the request |
| a query with a connection of its own joins the transaction |
| a query in a variable joins the transaction |
| any function that gives a query starts it |
| a function in no variable has a name |
| an HTTP request joins a transaction |
| db.CreateDatabase joins a transaction |
| a function of model joins no transaction |
| a type argument is what a query is called on |
| a function of the application joins no transaction |
| a function of the application joins one by itself |
| a query on an ended transaction has no want |
| work after a commit that passes has a want |
| a cleanup that fails has no want |
| the app page shows a report the analyzer doesn't give |
| laravel.OnFinish runs nothing |
| laravel.OnFinishFor runs nothing |
| Then of a response runs nothing |
| web.Stream runs nothing |
| web.StreamDownload runs nothing |
| web.StreamEvents runs nothing |
| web.StreamJSON runs nothing |
| web.Events runs nothing |
| inertia.Lazy runs nothing |
| inertia.Optional runs nothing |
| inertia.Defer runs nothing |
| what a transaction gives Laravel runs in it |
| a goroutine ends before the request |
| the response comes after background work |
| background work ends with what starts it |
| background work ends after the transaction around it |
| a request opens only one transaction |
| a transaction with a deadline has no opener |
| any context is a request to use |
| a request has its name anywhere |
| a request is live in a function of AfterResponse |
| a function of Then is given no request |
| the request of a function of Then is a context |
| a function in a variable isn't work |
| a function that its own function calls is only work |
| a function in a field has a variable |
| dbtransaction follows a function beside another value |
| what is made after the call is canceled |
| a value that no call gives is a new context |
| a context without a defer after it is canceled |
| a function in a variable cancels a context |
| each function that gives two values gives a context |
| a context in a field is a variable |
| a cancel in a field is a variable |
| any defer cancels a context |
| a canceled context that a function replaces is kept |
| a parameter that holds its new context is assigned |
| a parameter that holds its new context has no origin |
| a context with a deadline has no transaction |
| a context with a deadline doesn't wait for the commit |
| a context with a deadline is of no unit of work |
| a context lives until background work ends |
| a context lives until the request ends |
| a context lives until the commit |
| the handler returns before the commit |
| a canceled context may still be live |
| a function never stops the work that it starts |
| a context without a deadline lives as long as the request |
| a route keeps no function that uses a transaction |
| a route keeps no function that uses a deadline |
| a route has the request of the function around it |
| work in a variable is a handler |
| work runs in another function than enter knows |
| a function that is called at once runs later |
| the cache keeps its function |
| a context of an unknown one has no values |
| two contexts whose values aren't known have the same |
| a savepoint has another connection |
| work has other values than its context |
| the props of a page have the values of any context |
| the props of a page have values of their own |
| the context of work replaces a request of another connection |
| a transaction in the work can't be used in it |
| a request is live after its cleanup |
| a request is live as it finishes |
| any parameter is a request that is live |
| a live request has its name anywhere |
| a request gives its work no values |
| a method expression is called on its package |
| an HTTP request fails with the transaction of its context |
| a canceled context is reported twice in a transaction |
| a canceled context may be replaced by itself |
| the context of the work is named where it is another |
| a dropped agent has no want |
| the builders of ai are not read |
| a placeholder that starts with a digit is one |
| Choice has no count of its own |
| a name fills only as it is written |
| a text without a space is checked |
| names that are all used are reported |
| a translation that reads the name is ignored |
| a broken file is skipped |
| a package without files is checked |
| a file that starts with a dot is read |
| a limit of MaxSteps isn't read |
| a limit below 1 is the default one |
| a repair adds no step |
| another condition stops nothing |
| a count that equals the limit fails |
| a threshold of 1 is never passed |
| a tag of any field is read |
| a tag without a question is read |
| a field that JSON skips is asked |
| a Timeout of a tool is read by nothing |
| a Timeout of zero loses a limit |
| a Timeout has one fix whatever ends the chain |
| a change of the type keeps the provider |
| the same call twice undoes the first |
| an empty list asks nobody |
| a list that has the first provider loses it |
| a target that isn't written names no provider |
| a target's methods hide its provider |
| a stored prompt keeps no setting |
| a prompt from a variable stores nothing |
| an ad-hoc prompt may store |
| a prompt that ContinueWith resumes has a fix |
| a prompt that Approvals resumes has a fix |
| a variable that is set again is read |
| a PrepareStep keeps the tools |
| an OnStepStart keeps the tools |
| an agent that isn't known has no tools |
| WithOutput drops the tools |
| a later tool of one name adds a tool |
| a later tool without a known name has another |
| a tool's methods hide its name |
| a shortened literal is a fix |
| NeedsApprovalWhen needs approval |
| a variable of another variable is its own tool |
| an enum is read where a schema replaces it |
| a type that gives its schema is read |
| a nil pointer gives its schema |
| a slice of bytes is a list |
| a time is an object |
| an unexported field is in the schema |
| a field that JSON skips is in the schema |
| an embedded struct with a name is flattened |
| a tag that panics is skipped |
| a type that panics has an enum |
| an earlier field of a name keeps its report |
| the last field of a name has a fix |
| a number that is read from text has a fix |
| a duration has a fix |
| a list of lists has a fix |
| a space around a value is trimmed |
| a stream in a function that doesn't return is answered |
| a stream that nothing cancels is over |
| any parent of a context is a fix |
| the context of a transaction is a fix |
| a stream that is set again is its first |
| an ai package without SchemaProvider has it |
| a Schema method of any signature gives the schema |
| a tag on a field of any type has a fix |
| an exported agent keeps its schema |
| an agent that an exported function returns keeps its schema |
| an agent that a method returns keeps its schema |
| an agent in a named result keeps its schema |
| an agent that another package is given keeps its schema |
| an agent keeps its schema with another output |
| an exported tool variable may take another schema |
| a tool that an exported function returns may take another schema |
| a list of tools may take another schema |
| each type of ai keeps its tools |
| a type named Tool is that of ai |
| the Spec of a tool leaves its schema |
| a method of a generic type has no use |
| the default provider is one without a name |
| an exported tool never changes |
| a stream that a function reads in the return is returned |
| WithBody keeps the stream |
| OnFinish ends a chain |
| a context that may keep the ended transaction is a fix |
| an HTTP request needs a context without the transaction |
| a context of the request may keep the ended transaction |
| each context has a transaction that has ended |
| http.NewRequestWithContext is a function of the application |
| no request of net/http is sent |
| each request of net/http is sent |
| any function that gives a request gives it its context |
| a request that gets another context keeps its own |
| a request that is no variable is one |
| work after the handler that fails has no want |
| work with a canceled context that fails has no want |
| a request of net/http that fails has no want |
| the words of backgroundctx need a row in SITES.md |
| a Creating hook hashes nothing |
| code with the address of a user hashes nothing |
| a pointer to a variable of the function is no alias of it |
| a later Update keeps the password |
| an Update of another column replaces the password |
| an Update with a key that isn't known leaves the password |
| an Update with values from elsewhere leaves the password |
| a condition on the password asks only whether it is empty |
| a function that gets the form reads no password |
| a field named for a hash holds a typed password |
| a field whose JSON name says it is encrypted holds a typed password |
| a form named for an import holds a typed password |
| a function named for an import stores a typed password |
| a rule that a hash passes says nothing |
| rules that are made elsewhere say nothing |
| every password that a request leaves out is hashed |
| Bind checks the rules of a form |
| a unique rule says nothing of a hash |
| a method that calls another on a field empties nothing |
| a query with a Select has every column |
| a function of the program gives whole users |
| a second read of the logged-in user gives another one |
| a type that writes its own JSON sends every field |
| a literal without a password has one |
| any password of a literal is a hash |
| an emptied field holds its secret |
| a method that empties the secret leaves it |
| a function that gets the address of a user leaves its secrets |
| a function of the program keeps what it is given |
| a user is there when its error is |
| a user holds its secret before it is read |
| a field of the same name above hides no secret |
| a test that sends a user has a report |
| an alias of a pointer is no pointer |
| a method without a fact sets nothing |
| each method of the framework has a fact |
| a user without the framework has no facts |
| a form has a single name |
| a call gives no pointer back |
| a report names a context that has no name there |
| a condition on a secret says nothing of it |
| a condition on a copy of a user says nothing of its secret |
| rows without a password have one |
| a struct whose field hides a method hides no secret |
| a variable that keeps an answer about a user says nothing |
| a flag that is set for an error says nothing |
| what a pointer writes is in no variable |
| a channel gives nothing of an error |
| a range gives nothing of a list |
| a method value says nothing of a secret |
| a token that a variable keeps from a copy says nothing |
| a user that a literal returns is asked nothing |
| a user in a literal is asked nothing |
| a column that is not known filters no rows |
| a query that a function of the program gets stays whole |
| a query has one name |
| a pointer from a function literal is one of its own |
| an update by another name is of another model |
| a query of a function of the program holds whole rows |
| a scope of the program filters no rows |
| a form that reads its own JSON hashes nothing |
| a login leaves the logged-in user as it was |
| every guard logs in whole users |
| a function that logs in anyone knows the secrets |
| a test logs in the users of the program |
| a stored password has no want |
| a sent secret has no want |
| a user that a guard reads whole has no want |
| BuildServices registers what its function returns |
| the ServicesOf and BuildServices of any package are laravel's |
| what Registrar.Services is given isn't read |
| a method expression registers its registrar |
| the services of laravel.Builder aren't read |
| any call in laravel.Options.Services is of BuildServices |
| a function literal in laravel.Options.Services is of BuildServices |
| any other function in laravel.Options.Services registers nothing |
| BuildServices in a literal of laravel.Options may register anything |
| BuildServices assigned to laravel.Options.Services may register anything |
| one call that gives several variables has a value for the services |
| the Services field of any struct is laravel.Options's |
| any field of laravel.Options registers services |
| a call of Registrar.Services may register anything |
| a method value of Registrar.Services registers nothing |
| an interface's Services registers nothing |
| the Services of any type registers services |
| a function named Services has a receiver |
| a Services that is given nothing registers services |
| any method of an interface registers services |
| services whose type isn't known are none |
| the unknown services of an imported package are none |
| what an imported package asks for isn't read |
| what an imported package registers isn't read |
| an application has no services of the framework's |
| services that are asked for as they are held are reported |
| services that are also registered as asked for are reported |
| an alias is a type of its own |
| byte is a type of its own |
| two functions' types of one name are one |
| services of an interface type are known |
| an instance of a type parameter has a name |
| the instances of a generic type are one |
| services that are found have a want |
| services that aren't found have no want |
| a want names another type than the application holds |
| a want names another type than the one asked for |
| a want has a fix that doesn't give the type asked for |
| a function that has no name is given one |
| the name of the function isn't given |
| an instantiated function has no name |
| a function with several type parameters has no name |
| an element of a slice has the slice's name |
| a method of any value has a name |
| the app page shows services in words the analyzer doesn't give |
| the words of servicetype need a row in SITES.md |
| a prompt isn't read |
| the Ask of any type is a prompt |
| a menu's question comes right before its options |
| a question that isn't a constant has a text |
| one call that gives the arguments of a prompt has several |
| the answer of a menu that picks several is a slice |
| a search takes a default |
| each default of a search is reported |
| a default that a later one replaces counts |
| an option that isn't read is no default |
| any later option replaces a default |
| every prompt reads Defaults |
| the Default of any package is console's |
| an option in a variable function is console's |
| a default of the answer's type is of another |
| an answer of an interface type is of no other |
| a default whose text isn't known is reported |
| a default whose words aren't known is reported |
| a check of the answer's type is of another |
| a check whose words aren't known is reported |
| the analyzer's words of a prompt's default differ from the framework's |
| the analyzer's words of a prompt's check differ from the framework's |
| the analyzer's words of a search's default differ from the framework's |
| a prompt that fails has no want |
| a prompt that asks has a want |
| the app page shows a prompt in words the analyzer doesn't give |
| a command's method gives another type than the framework asks for |
| a report shows another signature than the framework asks for |
| a command needs no description |
| a type without a Run method is a command |
| a Flags that takes and gives nothing has a purpose of its own |
| a Flags that takes a flag set has a purpose of its own |
| a Flags that gives a flag set has a purpose of its own |
| an Arguments that gives one argument has a purpose of its own |
| an Arguments that takes a query is meant for the framework |
| an Isolation of any type is meant for the framework |
| a Signals of any type is meant for the framework |
| a Signals that gives those of syscall has a purpose of its own |
| an Aliases that takes a language is meant for the framework |
| a LongRunning that takes and gives nothing has a purpose of its own |
| a LongRunning that gives a duration is meant for the framework |
| a pointer to a flag set is another type |
| a list of arguments is another type |
| a command's method of another purpose is meant for the framework |
| a command's method that the package calls itself is reported |
| a method that the package calls through an interface is reported |
| an interface's method of another signature stands for a method |
| a method of another type stands for a method |
| a method takes any number of values as it takes a slice |
| another name of a command is another command |
| the receiver to change is the command that embeds it |
| a method of another package is read |
| a test's command names a report outside the tests |
| a test's command has no report |
| a generic command is named with its constraints |
| a value's method that asks for nothing is reported |
| a method that two commands embed is reported twice |
| a command that isn't long-running may ask for ticks |
| a long-running command can't ask for ticks |
| a command that asks for no ticks is reported |
| a command that computes whether it asks for ticks asks for none |
| a method of an interface has a declaration |
| a command's method with a pointer receiver has any signature |
| an ignored method is reported at each list of its command |
| a list of anything lists commands |
| the Commands of any type registers commands |
| a call of a variable registers commands |
| a function literal that reads the copy isn't seen |
| a flag set that is kept isn't seen |
| a flag that is looked up isn't seen |
| a report on a lost option is at the last |
| a copy whose address is kept is lost |
| an option behind a pointer is lost |
| a default is bound to its option |
| an option of another flag set is the command's |
| a value of the application's own keeps no address |
| a field whose address is kept is lost |
| a default keeps the copy |
| a field that is a pointer keeps the copy |
| a copy whose method is called is lost |
| a command's method that is never called has no want |
| a command's method that is called has a want |
| an option that is lost has no want |
| an option that Run sees has a want |
| the app page shows a command's method in words the analyzer doesn't give |
| the words of consolecommand need a row in SITES.md |
| the site list leaves out the console package |
| a key without a value has one |
| an attribute is no key with its value |
| log.With takes an attribute of OpenTelemetry |
| a wrong pair has no want |
| a fix leaves a !BADKEY |
| the framework's reading of pairs has changed |
| a key without a value is converted |
| a text after a key is its value |
| an attribute after a key is its value |
| a slice after a key is its value |
| an any after a key is its value |
| a key is converted before a wrong pair |
| a list written in the call is spread |
| a slice beside others is spread |
| any slice can be spread |
| a function that takes pairs isn't read |
| an argument in an interface is no key |
| an error may hold a key |
| a slice that is spread is an argument |
| one call that gives a trace's arguments has pairs |
| a With in a variable has a callee |
| the With of any type takes pairs |
| a nil has a type |
| the app page shows a wrong pair in words the analyzer doesn't give |
| a middleware on the routes page takes a handler as next |
| the words of keyvalue need a row in SITES.md |
| OriginOnly loosens a CSRF check |
| a default middleware that is removed still runs |
| a function that gets m keeps the defaults |
| an empty Except loosens |
| another package removes no middleware |
| a package's fact leaves out what its imports do |
| a program may read the function of its options |
| a program may set a stack |
| an option that is assigned replaces no other |
| a function that another calls runs first |
| each of two middleware of a type has a fix of its own |
| one Replace stands for two under different conditions |
| one Replace stands for a stricter middleware |
| one Replace stands for two stacks |
| a middleware of another module is the user's |
| a stack in a variable is no application's |
| the API group checks CSRF tokens |
| the program that go test writes is the user's |
| a loop adds a single middleware |
| a CORS middleware that is only taken out is reported |
| a CORS middleware under a condition is reported |
| a CORS middleware after a return is reported |
| a CORS middleware in a test is reported |
| CORS with cookies needs no every origin |
| CORS without cookies for every origin is reported |
| a CORS pattern beside a star is reported |
| a CORS pattern beside an origin that isn't known is reported |
| a CORS pattern with a dollar is reported |
| a CORS pattern of a port is reported |
| a CORS pattern of a subdomain without a caret is reported |
| a CORS pattern with a caret is reported without one |
| the advice on a CORS pattern drops an origin |
| the advice on a CORS pattern drops a subdomain |
| the advice on a CORS pattern keeps the other site |
| the advice on a CORS pattern is tried with a host that goes on only |
| the advice on a CORS pattern is tried without a letter for a dot |
| the advice on a CORS pattern lets more origins in |
| the advice on a CORS pattern names a site that it made up |
| a CORS pattern of a part that isn't listed is left out of the advice |
| a CORS pattern's dot that isn't escaped is missed |
| a CORS pattern under a country's domain is of two labels |
| the last dot of a CORS pattern's host is a letter |
| a CORS pattern of domains that nobody lists is reported |
| a CORS middleware in a helper is reported |
| a CORS middleware in a declared function of the options is missed |
| a stack that is set through a pointer stays |
| a function that takes any slice leaves a stack |
| a method that a variable holds is never called |
| a program imports what its tests import |
| go vet gives every package the options |
| a method that Go declares has a package |
| a second middleware has no want |
| any function of three arguments is Update |
| one call gives the arguments of Update |
| a deferred Update compares at once |
| an Update in a goroutine compares at once |
| a test may not show that Update does nothing |
| a model with an Updating hook is compared |
| a secret isn't written again |
| an optional value is compared as it is |
| the field of another model is the model's |
| any field of the model is the column's |
| a column in a variable is known |
| a value that starts with the model stays the same |
| a value that is added to the field is the field's |
| a value stays the same when something else is assigned |
| a call changes no value |
| a loop makes its call first |
| a case that makes the call is one of its statements |
| a case has no statements |
| a fix is given though the slug reads the field |
| a fix is given though a function reads the model |
| the first assignment reads the field once it is assigned |
| an increment reads nothing |
| one of two assignments is removed |
| any method named Updating is a hook |
| a method that is called keeps its report |
| a column that values names is lost |
| a field that is read is lost |
| the key is set for the database |
| a model given to a function keeps its report |
| a key that isn't a constant names no column |
| a field set from itself is read by it |
| len of values gives it away |
| the time of the framework is lost |
| two assignments can't be replaced |
| another value of the call reads nothing |
| a channel gives one value |
| a value that is lost has no want |
| a value that is written has a want |
| a rule for any field is one for the ID |
| a rule for the ID doesn't count |
| a Creating hook changes no ID |
| a test may not send an ID |
| a client may not make a UUID |
| a new model is saved by mistake |
| a request sets an ID that JSON hides |
| an ID without a tag has no name |
| the ID of an embedded struct is the field that holds it |
| one method is several |
| a parameter holds a loaded model |
| a variable holds what it was declared with |
| a variable holds what it gets later |
| new gives a loaded model |
| any function loads a model |
| the framework changes the ID of a model that it is given |
| JSONInto empties a field that a request leaves out |
| the parent of a stored model is stored |
| a model that is stored before the request is read is stored after |
| an ID that is set or looked at is the request's |
| a method changes no ID |
| a function of the program changes no ID |
| one call gives the bag and the model |
| a method expression is given the model first |
| a request whose ID is stored has no want |
| a request whose ID is dropped has a want |
| what only a test imports sets deleted_at |
| the framework is part of the program |
| a package that sets deleted_at counts only for itself |
| a delete that two imports know of is two |
| the user can change the code of another module |
| each delete of a model is reported |
| only the first delete of a model is named |
| a test sets deleted_at |
| empty options make an application |
| a Deleting hook keeps nothing |
| a deleted_at under another name is a soft delete |
| a ForceDelete is a mistake |
| the name of a job doesn't count |
| a function that names the column doesn't know it |
| a function that reads the field doesn't know it |
| a name that is compared sets the column |
| a case sets the column |
| the JSON of a model sets the column |
| a value that is copied into db.Values isn't set |
| Upsert reads the columns that it is given |
| a query that filters sets the column |
| a text of SQL that reads sets the column |
| SQL without set doesn't set the column |
| an insert doesn't set the column |
| the address of a field sets nothing |
| two nil times are equal |
| no time is certain not to be nil |
| new may give a nil |
| an untyped nil is a time |
| two values give each field one |
| an else if runs no condition first |
| the condition of an if is always an else if |
| a model that decodes itself takes an ID |
| Bind runs the rules of a model |
| a loaded model gives its Authorize away |
| model.Is changes nothing |
| two branches of a switch run together |
| two branches of a select run together |
| two branches of an if run together |
| what comes after a return runs |
| a package with the options is the program |
| what go test writes is a program |
| an application counts only in its own package |
| a Scan sets nothing |
| each method takes an address |
| a literal without names sets nothing |
| a literal without names sets each field |
| a sign takes the address of a field |
| an assignment reads the field on its left |
| a copy of the field in a literal sets it |
| a nil in a literal sets the field |
| a part of the field isn't the field's |
| what a field points to isn't the field's |
| a delete that is reported removes no row |
| the models page shows a lost value in words the analyzer doesn't give |
| the words of modelwrite need a row in SITES.md |
| context.TODO isn't a start of a context |
| a test's context isn't a start |
| the context of a testing.TB has no application |
| context.WithValue isn't followed |
| signal.NotifyContext isn't followed |
| a wrapper of any context has no application |
| a context that is assigned again keeps its first value |
| a context in a variable that another package may assign is read |
| the package's variable of a context is read in its declaration only |
| a context in a var declaration isn't read |
| a context in a short declaration isn't read |
| a call of a variable function names one |
| the receiver of a method expression isn't an argument |
| each argument has a parameter of its own |
| any argument is the call's context |
| the report says less than the framework |
| the table lacks a function |
| the table has another name than the framework |
| a function of the table isn't called |
| a function that may return first always panics |
| a panic of another mistake is a way out |
| a function with two names in its panic has the last |
| a value that the framework adds to a context is none |
| a variable that a function literal assigns keeps its value |
| a variable that another function may assign by its address keeps its value |
| a variable that a loop assigns keeps its value |
| an unknown function leaves its arguments as they were |
| a method leaves its receiver as it was |
| a struct has one variable |
| a type assertion that fails gives nil |
| a deferred function that recovers leaves the panic |
| a receiver that a function makes has unknown fields |
| a context without the application has no want |
| a context with the application has a want |
| an address that a function returns is another function's |
| a copy of a struct is the struct |
| a function literal can't change the struct that it uses |
| what a call changes in one round of a loop isn't so in the next |
| a deferred call can't change what is returned |
| a function returns what its first return gives |
| a function without source leaves its arguments as they were |
| a function that gives a struct away leaves it as it was |
| a switch on nothing may take any clause |
| a number that a function refused may be zero |
| a loop without a condition may not run |
| a function in a parameter isn't followed |
| a method in a parameter has no receiver |
| a call that is given nothing known makes nothing |
| the length of nil isn't known |
| a copy of nil isn't nil |
| a receiver that may have an application is one without |
| a constructor that needs a name has any |
| a returned function that may return first always panics |
| a constructor of a receiver with fewer needs is in the table |
| a function that is given a query may change it |
| the query of a model's schema isn't known |
| a receiver that needs nothing has no state |
| a receiver that gives nothing of use is in the table |
| a method gives no receiver of another type |
| a random text may be empty |
| a number that is counted up stays as it was |
| a number that is subtracted from is the difference |
| the receivers' table lacks a constructor |
| the receivers' table has another name than the framework |
| a method of a receiver isn't called |
| the returned functions' table has another name than the framework |
| a receiver in a variable isn't followed |
| a constructor with a name that isn't constant has one |
| an empty name of a store is one |
| any method gives what it was called on |
| a query's method with a type argument has no receiver |
| a function that laravel.Once returned isn't followed |
| a method needs the application on any receiver |
| a query without an application has no want |
| a query on a connection of its own has a want |
| the application context page shows a report the analyzer doesn't give |
| the close of a shared client has no report |
| a close in a test has a report |
| a close in main has a report |
| a method called main is the program's |
| redis.Connection gives no shared client |
| a registry of the code's own is the application's |
| a second result is a client |
| a variable that other code sets is a shared client |
| a parameter holds what it is given later |
| a variable with one shared client is one |
| a type assertion hides the client |
| a conversion hides the client |
| a package that replaces a connection has a report |
| what only a test imports replaces a connection |
| a package that removes a connection has a report |
| a package that imports one that replaces a connection has a report |
| a package keeps the fact of its import to itself |
| a close that the oracle sees has no want |
| a lock of a test has a report |
| Refresh doesn't take a lock |
| a lock of a named store isn't new |
| a duration of a test has a report |
| a function of any package needs a unit |
| a field of any package needs a unit |
| a method through an interface isn't read |
| only the first of the last durations is read |
| a list of durations is one |
| a duration that is assigned isn't read |
| the precision of a database needs a unit |
| a lock that nobody takes needs a lifetime |
| no lock needs a lifetime |
| a duration with a unit has none |
| a constant hides its unit |
| a typed constant of another package has no unit |
| each constant has a unit |
| a number of times is a duration |
| a time that is added isn't read |
| a key of a map is a field |
| a zero or less needs a unit |
| a month in seconds is meant in nanoseconds |
| a million of nanoseconds is a mistake |
| ten years of seconds are a mistake |
| a value without a unit has no want |
| a value with a unit has a want |
| a lock that another function gets is still free |
| a lock of the whole package is one function's |
| a lock that a function is given is new |
| a restored lock is new |
| one Acquire of two is the only one |
| a mark that is never released guards work |
| an Acquire on a line of its own is read |
| a named result of an Acquire is dropped |
| an Acquire whose results are dropped on purpose has a report |
| a restored lock is taken by an Acquire |
| a Block whose error is dropped on purpose has a report |
| the parentheses around a lock hide its use |
| a call that gives two values gives the second alone |
| a method of a lock that a call is given is called |
| a lifetime without a unit has no want |
| a lifetime with a unit has a want |
| a wait without a unit has no want |
| a release by another lock has no want |
| work without the lock has no want |
| work with the lock has a want |
| the storage page shows a duration's report that durationunit doesn't give |
| a text message has no queue |
| any call before Send places a message |
| a delay of zero is lost |
| the empty queue is a queue |
| the delays of a test are read |
| the calls before Send are named from the last |
| two calls before Send are one |
| the fix for a SendAll is Queue |
| OnQueue doesn't place a message |
| a delayed email that is sent has no want |
| a queued email has a want |
| what only a test imports lists an action |
| a package without Slack isn't read for its options |
| the name of another package's action isn't known |
| an ActionName without a body returns a name |
| a bare return of an ActionName has a value |
| a number is a name of an action |
| a computed name of an action is a constant |
| a list of actions that init adds to is whole |
| a button of a test is posted |
| a list that is assigned later is whole |
| a spread list of actions is one action |
| a package lists no actions |
| the options of a command answer clicks |
| an action of any type is known |
| a listed action without a known name is another |
| a nil list of actions isn't known |
| a list of another package isn't found |
| one unknown list leaves the others certain |
| a button without an application does nothing |
| a button is reported in another package |
| each button of an action has a report |
| the fix lists an action in a package that can't import it |
| an action of a type without a name has a declaration |
| a pointer to an action has a name of its own |
| an ActionName with an argument names an action |
| the fix lists a value for a pointer |
| the fix names an unexported action |
| the fix writes a number as a struct |
| a users menu has no action |
| a package passes on nothing of its imports |
| an unlisted action has no want |
| the events page shows an action's report that slackaction doesn't give |
| an empty HTML is a body |
| a View that may be empty replaces the HTML |
| a Sprintf of a verb holds text |
| any call may hold text |
| a sum holds no text |
| a Build that the package calls is read |
| a Build that its package calls has a fact |
| an email that another package sends has no fact |
| an email is sent as it is without a call of the framework |
| an email that a function gives is that of its type |
| each send of an email has a report |
| a test sends the application's emails |
| a function of the application gets the message as it is |
| the Mail of any struct is a notification's |
| a mailable that wraps another changes nothing |
| a mailable that a type assertion reads is sent as it is |
| the Mail of a notification that is read is sent as it is |
| an email that a test builds is changed |
| an email that a test makes and reads is sent as it is |
| a body with a want is sent |
| Retry fails no refused request |
| an error that nobody reads is missed |
| the application sets no options on its client |
| a program knows only the options of its direct imports |
| a program without an application has a client of its own |
| a write that two imports know of has two reports |
| a write of another module is the user's |
| New gives a client with the options of the application |
| a Get writes |
| a refused write has no want |
| a refused write of a package has no want |
| a method of a disk takes no path |
| web.DiskFile takes no path |
| an upload is stored under no directory |
| the destination of a copy isn't a path |
| a list of the root of a disk names no file |
| one call that gives the arguments of a disk has several |
| one call that gives the arguments of an upload has several |
| the name of an upload isn't read |
| the slash of a directory that may be empty is certain |
| a path is reported that some text makes right |
| the unknown part of a path is empty |
| a sum of paths isn't read |
| any function formats a path |
| a function in a variable that makes a path names one |
| a function in a variable that takes a path names one |
| the verbs of a format are text of the path |
| nothing follows the format of a path |
| a path may climb |
| a refused path's want isn't what the framework says |
| a path that a disk refuses has no want |
| a path that a disk takes has a want |
| the root of a disk is a path to copy a file to |
| no path to copy a file to names no file |
| a test's assertion takes no path |
| the reason of an upload's name is its directory's |
| a wrong name of an upload is reported at its directory |
| an upload without a directory is under the root's slash |
| an upload stored in a test is reported |
| an upload on any disk is shared |
| an upload on a disk of any name is shared |
| an upload in any directory is reported |
| a name beside anything is the visitor's |
| a name in another function is the visitor's |
| a name that changes is followed |
| a disk that changes is followed |
| a name that the code asks about is reported |
| a name that other code may change is reported |
| a method that is a value changes no upload |
| a name whose disk is looked in is reported |
| a name that may reach a condition another way is reported |
| a name that is set on a field is followed |
| a name that the framework looks up is reported |
| a name in a record or a list is followed |
| a name that a function in the code returns is followed |
| what the code makes of an upload has a report |
| a rule.Func of an upload looks nothing up |
| a rule of the application looks nothing up |
| a rule in a rule.When looks nothing up |
| a list of rules in a rule.When looks nothing up |
| every rule of an upload looks it up |
| rules in a call look nothing up |
| rules that a variable holds look nothing up |
| a form's method that reads an upload looks nothing up |
| a form's method that gives itself away looks nothing up |
| the rules of another package's form aren't asked |
| a form without a fact looks nothing up |
| rules that aren't of validation.For look nothing up |
| a parameter is of no form that looks it up |
| a pointer that doesn't show its field is of no upload |
| a test's assertion that fails has no want |
| a test's assertion that passes has a want |
| numeric.Parse isn't read |
| any function reads a decimal |
| a text that isn't constant is a decimal |
| a function in a variable that reads a decimal names one |
| a report of a decimal keeps its prefix |
| a decimal's want isn't what the framework says |
| a text that is no decimal has no want |
| only == compares two decimals |
| a switch compares no decimals |
| a switch without a value compares decimals |
| a map compares no decimals |
| a comparison with a decimal's zero value is reported |
| the zero value of a decimal is looked for on one side |
| a struct is compared with its copy |
| the copy of a struct is on the left |
| the copy of a struct is on the right |
| an amount is compared with its copy |
| a variable that starts with any value is a copy |
| a field of another variable is a copy |
| a copy that is made after the comparison counts |
| a copy that another function makes after the comparison is late |
| a copy of the round before is late |
| the next value of a list is that of the round before |
| an element of a list is a copy |
| a method knows no copy that another makes |
| a method makes a copy for the function that compares first |
| the fields of two values are of one |
| a switch on a call has its call in each case |
| a switch on what a chan gives has its receive in each case |
| a variable that gets an amount holds none |
| a variable that a method fills holds none |
| any method of a variable fills it |
| a variable that another package sees holds none |
| any variable holds the zero value of a decimal |
| a literal with an amount is the zero value |
| a decimal isn't compared with an interface |
| an interface has the method Equal |
| the fix of != is that of == |
| the argument of Equal keeps its parentheses |
| what a pointer points to has its method without parentheses |
| what a chan gives has its method without parentheses |
| a field without a name is compared |
| an array without elements holds a decimal |
| a type declared as a decimal holds none |
| the place of a decimal is a field's alone |
| a dot stands before an index |
| one call that gives a list and an amount has a fix |
| a function of two amounts is given one |
| a list of structs has a decimal's method |
| any function compares the elements of a list |
| a function in a variable that compares a list names one |
| a list of a type parameter's type is a slice |
| a type of its own is called a numeric.Decimal |
| two amounts that == takes for different ones have no want |
| two amounts that are found equal have a want |
| the options of a test's job are reported |
| options that the package changes itself are reported |
| a JobOptions method may have two results |
| a JobOptions method may return anything |
| a function called JobOptions gives the options of a job |
| any method gives the options of a job |
| a function in JobOptions returns the options of the job |
| each return of JobOptions has a value |
| options in parentheses aren't read |
| options of several tries are reported |
| an empty Backoff is reported |
| a nil Backoff is reported |
| the literal of an empty Backoff is reported |
| a MaxErrors of one is reported |
| the options of a job that releases itself have a report of their own |
| a MaxErrors that isn't constant is read |
| options that a single try ignores have no want |
| options that a job reads have a want |
| the old input of a session isn't read |
| a function in a variable reads a session |
| a type switch on a session value is an assertion |
| only == compares a session value |
| a session value is compared on the left alone |
| each of several assertions on a session value is reported |
| a variable keeps its session value |
| a field that is assigned a session value is a variable |
| the first of several values that are defined is read |
| a session gives back no string |
| a session gives back no number |
| a session gives back no bool |
| a session gives back no nil |
| a session gives back any list |
| a type parameter is no type that a session gives back |
| a session gives back a map with any key |
| a session gives back a map of any type |
| a session value is never an interface |
| Value reads the old input |
| a method expression names the session |
| Value gives back what only writes itself |
| Value gives back a type that JSON refuses |
| a read of a type that JSON refuses has no report |
| a type that writes itself comes back as its fields |
| Value gives back a map with any key |
| Value gives back an unexported field |
| Value gives back an embedded field |
| Value gives back a field that JSON leaves out |
| Value gives back each field |
| Value gives back no type that holds itself |
| a list of bytes comes back as a list |
| a type is named with its own package |
| a session value that never holds has no want |
| a session value that holds has a want |
| the storage page shows a report the analyzer doesn't give |
| the reasons of a refused path need a row in SITES.md |
| a notifiable in an interface can't receive a channel |
| a notification.Routes can't receive a channel |
| a method of a notifiable counts with any signature |
| a channel takes another route than the framework's |
| a channel that laravel.New registers isn't listed |
| a method that takes many notifiables is a notification's |
| a function called Messages is a notification's |
| a method of another name is a notification's |
| a method without a context is a notification's |
| a method that returns other messages is a notification's |
| a method without an error is a notification's |
| a value in a list with an index isn't read |
| messages beside an error are sent |
| a function literal's return is the method's |
| messages that start again keep their first values |
| an email that is replaced is sent |
| a list that is replaced is sent |
| a function that isn't append appends |
| an append to another list keeps the variable's |
| a variable's declaration isn't read |
| a value that is only returned with an error is sent |
| a return doesn't end the statements after a value |
| a case of a switch has no statements of its own |
| a case of a select has no statements of its own |
| a list given with ... is a message |
| a variable that another function gets keeps its value |
| an email that is nil is sent |
| an email in an interface isn't nil |
| a nil has a channel |
| a pointer to a message has the message's channel |
| a channel of the package for a pointer isn't seen |
| a channel for one pointer sends another |
| any generic function makes a channel |
| a method that the package calls is only sent |
| a test that calls a method hides its report |
| a route in an interface has a type |
| a route without a constant name is read |
| any map holds routes |
| a notification that can't be delivered has no want |
| a notification that is sent has a want |
| the events page shows a report the analyzer doesn't give |
| a type that encodes itself never does |
| a type has no marshal method of its pointer |
| an array without elements has one |
| a field that a value may leave out is always there |
| a time.Duration is a number |
| any int64 is a time.Duration |
| a func has a form in JSON |
| a chan has a form in JSON |
| a complex number has a form in JSON |
| an unsafe.Pointer has a form in JSON |
| a field tagged - is encoded |
| an unexported field may have a json tag |
| an unexported field isn't left out |
| a tag that isn't read is taken as it is |
| an embedded field may have any type |
| an embedded field may have options |
| an embedded type may encode itself |
| an embedded type may decode itself |
| a struct in an embedded one isn't read |
| an embedded pointer to a stored struct is never nil |
| a struct in an embedded pointer is always there |
| a field of an embedded pointer is always there |
| omitzero leaves no field out |
| a string option passes on any field |
| a string option comes before omitzero |
| a string option fails a type that encodes itself |
| a string option passes on a time.Time |
| a string option fails a type parameter |
| a string option passes on a bool |
| a string option passes on a string |
| a string option fails a string that is left out |
| a string option passes on a struct |
| a string option passes on an array with omitempty |
| a string option passes on an array without elements |
| a string option passes on a list |
| a string option passes on a map |
| a string option passes on an interface |
| a string option fails a list that is left out |
| omitempty leaves a field out |
| two fields of a struct may have one JSON name |
| a field without a name in its tag has none |
| a deeper field of one JSON name stays |
| two embedded fields of one JSON name stay |
| two embedded fields of one JSON name in their tags stay |
| a JSON name of a tag gives way to a field's own |
| a field hides itself |
| an embedded struct's fields come last |
| a struct with only unexported fields encodes |
| a struct without fields doesn't encode |
| a struct whose fields are all tagged - doesn't encode |
| a format option passes |
| a format option comes before another mistake in the struct |
| the last format option is the one that fails |
| a format in quotes isn't read |
| an option that json/v2 doesn't know isn't read |
| an option that looks like one of json/v2's is unknown to it |
| an option with a space is unknown to json/v2 |
| an option may be given twice |
| an option may come after a format |
| a name in a tag may have quotes |
| a tag may have invalid UTF-8 |
| an embed option passes on any field |
| an unexported embedded field with a JSON name may have any type |
| an unexported embedded field with a JSON name isn't read |
| an unexported embedded field may encode itself |
| an unexported embedded field may decode itself |
| an unexported embedded field may tell that it is zero |
| an IsZero method counts without omitzero |
| a refused struct is the one around it |
| a report names only the last field |
| a report on a job tells to take out a field |
| an element of a job is a field |
| a report on an element tells to take out a field |
| a listed job is encoded |
| a job that can't run is encoded |
| callbacks aren't encoded |
| a callback that can't be called is encoded |
| a job that can't be encoded and whose words aren't known is reported |
| a pointer to a job is never nil |
| a pointer that a chan gives is never nil |
| a pointer to a job isn't read |
| a job with a model is encoded as it is |
| a job's model is encoded |
| the key of a job's model is an interface |
| a queue tag may have any words |
| a model field may be unexported |
| a model field may be embedded |
| a job may embed a struct beside a model |
| a job with a model keeps its unexported fields |
| a function that takes callbacks isn't read |
| a slice of callbacks is the callbacks in it |
| a dispatch that can't be encoded has no want |
| a dispatch that is encoded has a want |
| a report names another type than the framework fails on |
| a callback has the words of a job |
| the JSON page shows a report the analyzer doesn't give |
| generated types pass with an array without elements |
| generated types pass with each field always there |
| the Lean model encodes every type |
| a type that writes text for itself decodes |
| a type with MarshalJSONTo writes text |
| a type with MarshalJSON writes text |
| a method that writes text has any signature |
| AppendText writes no text |
| UnmarshalJSONFrom reads no text |
| UnmarshalJSON reads no text |
| UnmarshalText reads no text |
| a string takes no text |
| a slice of bytes takes no text |
| an array of bytes takes no text |
| any list takes text |
| an array without elements has one to decode |
| a field that a value may leave out is decoded |
| a field with a string option takes no text |
| omitempty leaves nothing out of what is decoded |
| a report on what can't be decoded names only the last field |
| an element is a field of what holds it |
| a value in an interface has a field without a name |
| a value has a name before its fields |
| a pointer to a struct has no fields on the way |
| the key of a job's model holds the model |
| a value from a chan is a pointer to a literal |
| a pointer in a job isn't read |
| a literal of a type that encodes itself is read |
| a literal of a type that decodes itself is read |
| a slice in a job isn't read |
| an array in a job isn't read |
| a list with indexes is read |
| a job with a tag that isn't read loses a field |
| an embedded struct is a field that is lost |
| a field tagged - is lost |
| a report names the last field that is lost |
| a zero is lost |
| a field that isn't stored is read |
| a field that may be left out is read |
| an interface in an interface is a value |
| a nil in an interface is a value |
| a pointer in an interface is never nil |
| a pointer in an interface can't be encoded for what it points to |
| a report names the last value that can't be encoded |
| a report names the last value that can't be decoded |
| an interface without methods can't be decoded |
| a value that may write null can't be decoded |
| a value that writes text may write null |
| an empty list is lost |
| a list is a zero |
| a nil is lost |
| a variable is a zero |
| an empty string is lost |
| a false is lost |
| the number zero is lost |
| an element that can't be decoded is a field |
| a report tells to declare a type that can't be decoded |
| a type that decodes itself is read for its fields |
| a field that can't be stored should be exported |
| a field that holds an interface with methods should be exported |
| a type that can't be encoded is read back |
| a type that can't be decoded is read back |
| a type that only decodes itself is read back |
| what a pointer or a list holds is always stored |
| a struct of zeros is lost |
| a struct is a zero |
| an array of zeros is lost |
| an array is a zero |
| an interface that holds a zero is nil |
| a pointer in a list is a zero |
| the elements of a list have one type |
| a slice of jobs is a job |
| a value that can't be encoded has the report of one that can't be decoded |
| what is never read must decode |
| a type that can't be decoded has no report |
| a field that the dispatch reads is lost |
| a method without a name for its receiver reads the job |
| a method with a blank receiver reads the job |
| the dispatch doesn't call JobOptions |
| the dispatch doesn't call UniqueID |
| the dispatch doesn't call DebounceID |
| no package has workflows |
| a listed workflow is encoded |
| a workflow that can't run is encoded |
| a start through a variable is read |
| the step of a task isn't encoded |
| the value of a resume URL isn't encoded |
| each resume has three arguments |
| a step's work is its second parameter |
| a function called Handle is a workflow's |
| each method of a workflow gives its output |
| a workflow that can't run has an output |
| a job that can't be read back has no want |
| a job that is read back has a want |
| a job that runs with its field loses it |
| a report names another type than the worker fails on |
| a job that can't be read back has the words of one that can't be encoded |
| a run whose output fails has no want |
| a run whose output is stored has a want |
| a step that can't be read back has no want |
| a type that the queue can't run is a job |
| a job that encodes itself is stored by its fields |
| a job that can't be encoded is read back |
| the Failed method gets the job as it was dispatched |
| a callback isn't read back |
| a job has the methods of a callback |
| a middleware fills nothing |
| a saved model is as empty as before |
| a copy of a saved model is empty |
| two models of one type are two rows |
| only the method with the report needs the model |
| a model with a queue tag is stored whole |
| a field that isn't stored holds a stored model |
| a model that encodes itself is stored by its fields |
| a column in a hidden struct is stored |
| a job that embeds a struct may have the tag |
| a job that uses another connection may have the tag |
| the tag stores the relationships of a model |
| a function that gets the model needs no relationship |
| a model without a relationship loses one |
| a job that saves its model as it came may have the tag |
| a hook that runs before a save sets nothing |
| a model that another function fills is empty |
| a copy that another function fills is empty |
| a copy forgets the columns that were set before it |
| a copy of a model isn't read |
| a method with a pointer receiver sets nothing |
| a copy of a job has a model of its own |
| a method of the model sets nothing |
| a pointer that is kept sets nothing |
| a model that is assigned is empty |
| a call that gets a pointer sets nothing |
| Load fills a model |
| a column that the method sets is empty |
| a method of a column sets nothing |
| an index is what it indexes |
| a column in a struct of the model isn't read |
| a model without an ID is saved |
| Save empties the column of a time |
| a job that empties a column has no want |
| a model from Get is read whole |
| the cache holds a value that lasts no time |
| a method of the cache loses no column |
| a copy of a model from the cache is whole |
| a model that other code fills is empty |
| a report names another column than the job empties |
| a job that reads the row has a want |
| an event that goes to a broadcaster only has listeners |
| a call of a variable takes an event |
| each call that takes an event has two arguments |
| a dispatch of an event isn't listed |
| a function that makes a listener isn't listed |
| any generic function makes a listener |
| a queued listener has no job |
| an event's method gives another type than the framework asks for |
| a BroadcastOn of any signature is meant for the framework |
| an AtDispatch that takes and gives nothing has a purpose of its own |
| an AtDispatch that takes a time is meant for the framework |
| an AtDispatch that gives a number is meant for the framework |
| two results have no parentheses |
| a type that isn't broadcast has the methods of a broadcast event |
| an ignored method is reported at each dispatch |
| a pointer receiver of AtDispatch isn't reported |
| the signature of AtDispatch isn't checked |
| a pointer receiver of ShouldQueue isn't reported |
| the signature of ShouldQueue isn't checked |
| a function called BroadcastWith is a method |
| a method of a type that isn't broadcast is an event's |
| an event that only a pointer broadcasts is none |
| a pointer has the methods of its value only |
| a method has a pointer receiver with any signature |
| the signature of a method with a pointer receiver isn't checked |
| a method of the framework's signature is reported |
| a method of another purpose is meant for the framework |
| a method that the package calls itself is reported |
| a call of a generic event's method isn't seen |
| a method of a generic event is another than its declaration's |
| a test that calls BroadcastWith hides its report |
| a report names the pointer to an event |
| an interface without methods isn't any |
| an interface with methods is any |
| the model package dispatches no Deleted |
| an event that the package dispatches itself has no listener |
| a package that dispatches one event dispatches all |
| any generic event is the model package's |
| a listener for a pointer to an event runs |
| a pointer to a pointer is no pointer to a model |
| an alias of a model's event is another event |
| a type parameter is no model |
| any type is a model |
| a listener for a model's event never runs |
| a method that takes a pattern isn't listed |
| a call of a variable takes a pattern |
| the receiver of a method expression is the pattern |
| a pattern that isn't constant is read |
| a channel name has any character |
| a parameter of a channel needs no closing brace |
| a parameter of a channel has any name |
| a parameter of a channel may repeat |
| a part of a channel may be empty |
| a channel name may have 201 bytes |
| a channel name can't have 200 bytes |
| a channel name can't have a semicolon |
| an event's method that is never called has no want |
| an event's method that is called has a want |
| an event that json/v2 refuses shows its fields |
| any ignored method sends the whole event |
| a struct whose marshal method writes it shows its fields |
| a list shows its fields |
| a struct without exported fields shows them |
| a method of a type that an event embeds isn't checked |
| a method that an event declares is reported at its dispatch too |
| a literal of an event isn't one that a helper may dispatch |
| a pointer to a literal of an event isn't one that a helper may dispatch |
| a variable of an event isn't one that a helper may dispatch |
| a type argument hides a method expression |
| the subscribers of an event get no more than its BroadcastWith gives |
| a listener that never runs has no want |
| a listener that runs has a want |
| a pattern that stops the boot has no want |
| a private pattern may start with encrypted- |
| a presence pattern can't start with encrypted- |
| a pattern that no one can subscribe to has no want |
| a pattern that repeats the prefix has a want |
| a function that reads a parameter isn't listed |
| the channels of a package aren't read |
| the channels of laravel.Routes aren't read |
| the parameter that FromRoute infers isn't known |
| a model's route key hides its parameter |
| a report on a function's channels stays in its package |
| a channel is named encrypted- twice |
| a channel is given a name that stops the boot |
| a pattern's one parameter isn't named |
| a name that FromRoute infers is read |
| a pattern without parameters has one |
| a pattern can have a parameter of any name |
| a callback that reads the pattern's parameter means that one |
| a package imports what its tests do |
| one of several parameters is renamed |
| a report in another package doesn't say where the read is |
| a parameter that no pattern has has no want |
| a parameter that the pattern has has a want |
| a function's channels in another package have no want |
| a field of any type registers channels |
| any field of laravel.Routes registers channels |
| a function of another package registers the channels of an application only |
| a function of the package registers the channels of an application only |
| a package that sets a parameter doesn't |
| a package without channels has some |
| a package that imports one that sets a parameter doesn't |
| a middleware's package isn't read |
| a test that sets a parameter hides a report |
| a test that calls a callback hides its report |
| a test serves the channels of the program |
| a parameter that is read twice has two reports in another package |
| a call gives a package's channels as its first argument |
| a call gives a FromRoute its request as its first argument |
| a function that no application is seen to get is given to one |
| an exported callback has no other caller |
| a callback that the package calls has no other caller |
| a callback of two patterns has only the first |
| a method is a callback of its registrations only |
| any channels are the application's |
| a callback of a pattern that isn't constant is read |
| a callback that never runs reads a parameter |
| a changed request or channels is the one given |
| another request is the callback's |
| a FromRoute with two names reads the first |
| a FromRoute of no model reads a parameter |
| a type parameter is a model |
| the events page shows a report that event doesn't give |
| a text of a pattern matches any part |
| a parameter of a pattern matches only itself |
| a pattern matches a name with more parts |
| a private channel takes the names of a presence channel |
| a private and a presence channel of one pattern stop the boot |
| a channel that is registered twice only comes too late |
| one of two patterns with the same names is the wrong one |
| an application can register a channel before its packages |
| a callback for two channels never decides for the second |
| two callbacks without a name are one |
| a channel that comes too late is reported in each caller |
| a channel in an if is always there |
| a channel that a function may not register is always there |
| a function that may return registers all its channels |
| a package that may register no channel does |
| a goto passes no channel |
| channels that are set again keep what they had |
| two tables of channels are one |
| a pattern that isn't constant takes names |
| a pattern that stops the boot comes too late |
| a test of the order of channels has reports |
| a report on two channels here gives their places |
| a channel of another function is here |
| a package's channels aren't compared |
| another registrar's channels are the package's |
| a helper registers channels on another table |
| a generic package registers no channels |
| a block in a function registers no channel for certain |
| the channels of another package's function aren't known |
| the channels of laravel.Routes come after no package's |
| the auth package dispatches no LoggedIn |
| an event of a user that the package dispatches itself has no listener |
| a type parameter is no user |
| any type is a user |
| a user whose pointer has the methods never logs in |
| a listener for the event of a user never runs |
| a guard for a user is one for its pointer |
| a pointer that the package logs in never logs in |
| a listener for an event is a guard |
| an application's own event is a guard |
| a laravel.Users is no guard |
| a guard for one type is one for all |
| a channel that may be there decides nothing |
| a channel that comes later takes the names first |
| a call that registers channels again has a report for each |
| a channel in an if stops the boot |
| a dispatch of an imported package isn't seen |
| a dispatch of a package that an imported one imports isn't seen |
| an alias of an event is another event in a fact |
| a pointer to an event is the event in a fact |
| a package that dispatches one event of a type dispatches all |
| the events page shows a report that broadcastchannel doesn't give |
| a channel that comes too late has no want |
| a channel that comes first has a want |
| a channel that is registered twice has other words |
| a listener for a pointer to a user has no want |
| a listener for a user has a want |
| a search tag's option may be anything |
| a number is a weight without its name |
| a weight that is no int is a weight |
| a weight may be 0 |
| an option with no near one has a hint |
| the space around an option is a part of it |
| a field may match in two ways |
| the key may be matched as text |
| the key may have no tag |
| a weight needs no match |
| a field of any basic type is matched as text |
| a pointer to a string isn't matched as text |
| an index holds any type |
| an index holds no pointer to a number |
| an index holds no type whose pointer marshals to text |
| an index holds no interface that marshals to text |
| an index holds no bool |
| an index holds a uintptr |
| a model needs no field that a search matches |
| a problem whose words aren't known is reported |
| a wrong tag's want isn't what the boot says |
| a wrong tag has no want |
| a near name at the end of a want needs a row in SITES.md |
| the reader gives the last problem of a tag |
| the reader matches the key by its field's name |
| the reader sorts by what a filter may use |
| a struct that embeds itself is read again inside itself |
| two fields of one name at one depth are both visible |
| a field doesn't hide a deeper one before it |
| a field after a deeper one of its name isn't visible |
| a field after a less deep one of its name is visible |
| the fields of a named field are the struct's |
| a struct embedded by a pointer has no fields |
| a tag on no column is no problem of the model |
| a document may leave tags on the model |
| a struct that db.Fields panics on has no columns |
| SearchDocument may take anything |
| SearchDocument may return anything after the document |
| SearchDocument may return a pointer |
| a method with a pointer receiver isn't found |
| the model's tags are read in place of a wrong document's |
| a method that isn't there has a wrong signature |
| a SearchIndexed without a builder is right |
| a SearchIndexed with the builder of any model is right |
| a SearchIndexed with the builder of a model that can't be read is wrong |
| a builder in an alias is none |
| a method of a searchable model may take anything |
| a method of a searchable model may return any type |
| SearchNeedsReindex may take any event |
| SearchNeedsReindex may take the event of any model |
| a wrong method's want isn't what the boot says |
| a parameter that is no struct is a wrong signature |
| a parameter that is a struct makes the boot panic |
| a parameter that makes the boot panic has no want |
| the words of searchmodel on a parameter need a row in SITES.md |
| a listed value may be of any type |
| a value of a type whose text isn't known is reported |
| a value that is no model has one report for its type |
| a value that is no model has no want |
| a value in an interface is known |
| a model has its reports at each list |
| any struct with Searchable lists models |
| any list of laravel.Options lists models |
| a list in parentheses isn't read |
| a value with an index isn't read |
| a model with its join row is read |
| a model that can't be read is read |
| a model that isn't known is read |
| a search sorts by what it may filter by |
| a search filters by what it may sort by |
| a search needs a tag on the key |
| a column that a search can't use is near |
| the key's column is near twice |
| a column with no near one has a hint |
| a column that a document lacks is one that the model lacks |
| Latest sorts by no column of its own |
| a search by a column without its tag has no want |
| a search by the key has a want |
| the search page shows a report the analyzer doesn't give |
| a search of a model that stops the boot is reported |
| a wrong tag leaves the other fields to a search |
| a wrong SearchDocument leaves the model to a search |
| a method that takes a column isn't read |
| a method that sorts filters |
| a method of any builder searches |
| Latest sorts by the first of two columns |
| a column that isn't a constant is known |
| a search of a type that isn't known is read |
| a MinSimilarity may be on a text search |
| Weights may be on any search |
| Weights of a semantic search are those of a text search |
| an option is safe with any search by meaning |
| an option without its search is wrong in every When |
| an option fails with a search that always ranks by meaning |
| a search by meaning on two conditions is on one |
| the last of two ways to rank is known on a condition |
| the first of two ways to rank counts |
| a step goes with every other |
| a search that ranks by meaning can be sorted |
| a search by meaning is sorted by two columns |
| a ranking on a model that stops the boot is reported |
| a ranking has two reports in one place |
| a search with a wrong ranking has no want |
| a search with a right ranking has a want |
| blank terms are terms |
| terms that say something are blank |
| a condition on the terms does not count |
| what is done before the search does not count |
| a look at the terms in a variable does not count |
| a look at the request does not count |
| a copy of the request has not been looked at |
| a look at another field of the form counts |
| a method of the form is another field |
| a form with rules may lack its terms |
| any function gives the terms of a request |
| the hint leaves out the options of a search by meaning |
| a search of a request without terms has no want |
| a search that asks for terms has a want |
| each method that runs a search ignores the limit |
| SimplePaginate keeps the limit |
| a limit that another method uses has no effect |
| a limit that the framework refuses is ignored |
| a limit that a paginator ignores has no want |
| a filter that names the columns replaces them |
| a filter that the code makes names nothing |
| a condition without the option is replaced |
| a WhereEqIf that adds nothing is replaced |
| an order is a condition |
| an option that a later one replaces is sent |
| an option for some replaces one for all |
| a Where method says an OR |
| a text in a filter isn't escaped |
| a limit that is kept has a want |
| a SearchIndexed of a struct with a builder is right |
| a struct that embeds two has the methods of the builder |
| a SearchIndexed that a search ignores has no want |
| a SearchIndexed that a search calls has a want |
| a method that runs a search is not read |
| a When with a constant condition is a choice |
| a function that gives another search is read |
| a method of a value is one of the builder |
| a function of several statements gives its last |
| a variable that changes holds its first value |
| a variable of the package never changes |
| a look after search.Query comes too late |
| a function runs where it is written |
| a function with the variable in it is around the search |
| a form with an Authorize may lack its terms |
| a look at the request of a form does not count |
| the hint adds an option that the function has |
| an order that a report removes has another for its column |
| an order that may stay has no report for its column |
| an order that another search uses has no report for its column |
| a site has no row in SITES.md |
| SITES.md has a row for a site that isn't there |
| a want is the words of no row of SITES.md |
| the site list leaves out the imported packages |
| the site list leaves out the root package |
| a recorder's call isn't a site |
| a recorder of another package isn't found |
| a recorder of a format parameter isn't found |
| an Error method's words aren't sites |
| a message an Error method returns in a variable isn't a site |
| a local declaration ends a function's holders |
| a var declaration doesn't start a holder |
| a variable that starts empty isn't a holder |
| a verb with words after it takes words |
| a pattern the framework compiles isn't a site |
| a literal pattern of the framework's own is a site |
| a report leaves out the prefix of regexp's panic |
| an Elem that reflect panics in isn't a site |
| a variable that holds a parameter's value isn't followed |
| an Elem behind a check of the kind is a site |
| an Elem behind a check of the type is a site |
| an Elem behind a check of the parameter's type is a site |
| a report leaves out the prefix of reflect's panic |
| a recorder's format doesn't wrap an err |
| a recorder's wrapper counts without its inner words |
| fmt.Errorf or errors.New as a value is allowed |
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
| a function without a name passes |
| a function's or a job's output passes |
| OnQueue fails only with OnConnection |
| a queue or connection it can't read passes |
| a kind check it can't tell doesn't silence the checks after it |
| a queue is reported at the connection |
| a name is reported at the constructor |
| an output is reported at the constructor |
| a command line that doesn't split is silent |
| an empty command line is silent |
| an overlap lock of zero is silent |
| the analyzer's words of a function's name differ from the framework's |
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
| a negative value of a cron field has no hint |
| a range that runs backward has no hint |
| the day of the week goes on to 7 |
| a range of names goes on to a number |
| a range starts again at a number before a name |
| a range from the end of a field goes on |
| a range to the start of a field starts again |
| a range with steps is told to be two |
| a range over midnight on some days is told to be two |
| Days without a day has no hint |
| Days without a day is told as DaysOfMonth |
| a comment as a command line has no hint |
| an empty command line is told as a comment |
| the oracle takes any error of Check as the schedule area's |
| the oracle cuts the task's name at its first colon |
| the Lean model's spaces leave out U+3000 |
| the Lean model's Saturday is SAU |
| the Lean model gives an overlap lock's lifetime in seconds |
| the Lean model calls a bad line an empty one |
| the Lean model's runtime drops a registered command |
| the Lean model calls a bad step a bad value |
| the Lean model's spaces leave out U+0085 |
| the Lean model's atoi reads a number past the largest int |
| a tick without a name passes |
| a tick with the name of another passes |
| a tick with a problem doesn't take its name |
| a tick it can't name doesn't silence the ticks after it |
| a Run that may be nil is read as a function |
| a nil Run is one it can't read |
| a function literal is a Run it can't read |
| a method is a Run it can't read |
| an interval it can't read is zero |
| an interval of zero passes |
| a jitter below zero passes |
| a jitter as long as the interval passes |
| a tick's field is reported at the tick |
| a tick without keys is read as its first field |
| the options given to any function are read |
| a function of any result is a Register function |
| the ticks of any registrar are read |
| what any method of a registrar is given is read as ticks |
| ticks given to a registrar as a slice aren't read |
| the analyzer's words of a tick's Run differ from the framework's |
| a tick's want isn't what the framework says |
| the Lean model calls a tick without a Run one without an interval |
| the Lean model's runtime swaps a tick's interval and jitter |
| a limit of zero passes |
| a limit it can't read is zero |
| the limit of Map isn't read |
| the limit of Each isn't read |
| Run is read as First |
| First given a function is reported |
| the functions of any package named task are read |
| a call of several results is read as the arguments of a task call |
| a task call through a variable has a callee |
| a limit is reported at its call |
| the analyzer's words of a limit differ from the framework's |
| a task call's want isn't what the framework says |
| a provider's Username isn't read |
| a FindForLogin call's Username isn't read |
| every method of ModelUsers reads Username |
| a ModelUsers of any package is auth's |
| the FindForLogin of any type of auth is ModelUsers's |
| a provider's own FindForLogin reads Username |
| an empty Username is a column |
| a pointer to a literal isn't read |
| a key that names a promoted field isn't read |
| a field of a generic struct isn't its origin's |
| a literal without keys gives only its first field |
| the login of a join row is checked |
| a login may name an embedded struct |
| a login by an embedded struct has no hint |
| a login's Where differs from the framework's |
| a provider's want isn't what the framework says |
| the auth page shows a report the analyzer doesn't give |
| the auth page lists a silent example that reports |
| a space in a route's path passes |
| an empty segment passes |
| a brace on one side of a segment is a parameter |
| a parameter's name may have a hyphen |
| the rest of a path may name a field |
| a parameter's field may be empty |
| a segment may follow an optional parameter |
| a segment may follow the rest of the path |
| a parameter may appear twice |
| a prefix and a path keep the slashes between them |
| the parser's words differ from the framework's |
| the Lean model calls a wildcard before the end one after an optional parameter |
| the path of a route without a handler is reported |
| Handle's method is a part of its path |
| the spaces after Handle's method are a part of its path |
| a call of several results has a path |
| the prefix of a fallback isn't read |
| a path it can't read is empty |
| a prefix it can't read is skipped |
| a router's other settings drop its prefix |
| a prefix is read after the ones before it |
| a method of any type with a router's names is read |
| a function in a field is a router's method |
| a wrong prefix is reported at the path |
| a redirect's path is its destination |
| a route's want isn't what the framework says |
| the routes page shows a report the analyzer doesn't give |
| the routes page lists a silent example that reports |
| the literal of a group is read twice |
| the routes after a return are certain |
| a router set after a return isn't |
| a return in a block leaves only the block |
| the statements of a block aren't read |
| a return in a statement goes on after it |
| a goto goes on after it |
| a return in a literal leaves the function around it |
| a call sets no router |
| the value of an assignment sets no router |
| the router of a group sets no other |
| an assignment that may not run sets no router |
| a loop sets no router |
| a pointer to a router sets no router |
| a router that anything may set is known |
| a struct is the router that it embeds |
| no router changes in place |
| a router from outside the function is known |
| each variable of an assignment gets the first router |
| a router with middleware has a table of its own |
| a router with a prefix it can't read is the same |
| a router without its domain has the one it is given |
| a router's last prefix is all of it |
| a router's last prefix of names is all of it |
| the routes of a group aren't read with those around it |
| a group's literal is given another router |
| a function given to a group is a literal |
| a route's first name counts |
| a route in a variable is a call |
| a fallback holds its name |
| a route restricted by a parameter it lacks holds its name |
| a route whose path or domain can't be read holds its name |
| a redirect to a parameter its route lacks holds its name |
| a redirect to anywhere is fine |
| a name it can't read is empty |
| a table with two routes is read twice |
| an Inertia page's method is its function's name |
| a permanent redirect's method is its function's name |
| the method in Handle's pattern keeps its case |
| Match with nil is unknown |
| Match with a list in a variable takes every method |
| Match with a method in a variable takes none |
| the methods given to Match keep their case |
| a route's method is in the case of its function |
| a route of every method is printed with none |
| a parameter of the domain may be in the path |
| a domain's parameters aren't the route's |
| a conflict that a prefix ends is reported |
| a name that a prefix frees is reported |
| a pattern that a mux can't parse is a conflict |
| a route that a mux refuses holds its name |
| an empty name is a name |
| the last route of a name holds it |
| every domain has one mux |
| a route of every method answers GET alone |
| a conflict with text in its path is settled |
| a conflict with the rest of a path is settled |
| a conflict is settled on the last route |
| the analyzer cleans a mux's words in another way |
| a conflict's want isn't what the framework says |
| a route that the framework rejects has no want |
| a conflict that a prefix ends has a want |
| the start of a line of routing's error needs a want |
| the words of net/http need a row in SITES.md |
| a route's constraint isn't read |
| a constraint's name that it can't read is empty |
| a route in a variable may not be a fallback |
| a fallback's constraint is checked |
| a parameter can have any name |
| a route has no parameters but those it shows |
| a parameter that the route has is missing |
| a constraint is reported at its call |
| the patterns of Matches aren't read |
| any function named Matches compiles a pattern |
| a constraint made through a variable has a callee |
| a constraint's pattern that it can't read doesn't compile |
| a constraint's pattern compiles alone |
| a route's other settings hide the call that registers it |
| a router of routing.New may have a prefix |
| a router of any function has no prefix |
| a router made through a variable has a callee |
| the router that a function is given has no prefix |
| a constraint is checked before the route's redirect |
| a constraint's want isn't what the framework says |
| a constraint that a prefix may allow has a want |
| a constraint's pattern has a want that isn't what the framework says |
| the words of regexp inside routing.Matches's need a row in SITES.md |
| a call that has an effect has a want |
| a call without an effect has no want |
| a case whose fix changes nothing |
| a function that returns a changed copy isn't read |
| a method that changes its receiver is read |
| a function that does more is said to do nothing |
| a harmless effect that the framework doesn't have |
| a store changes nothing |
| a map's new entry changes nothing |
| a copy of a struct has maps of its own |
| an append after a cut slice changes nothing |
| a change by a function that is given one is lost |
| a captured variable that changes is nobody's |
| a map that may be shared again is a clone |
| a global is the function's own |
| a refusal is reported by two analyzers |
| a goroutine has no effect |
| a function of a library that isn't known has no effect |
| a sort of a slice changes nothing |
| a panic for a value is none |
| a panic for nil refuses a value |
| a check that may give nil has to be returned |
| a dropped query has no want |
| a query that is used has nothing new |
| a response that is dropped is sent |
| a check that a column is there is reported |
| a call that may panic before the last one is reported |
| a test that wants a panic has a report |
| a test that keeps an old value has a report |
| a test that gives a query a wrong column has a report |
| a deferred answer can be returned |
| a function without results returns an answer |
| a function that makes a value is given one |
| a dropped response is only a value |
| a group given by name has no effect |
| a group whose function has an effect has none |
| a method expression's receiver is its first argument |
| several results of a call are one argument |
| a group may assign to any variable |
| a group may count |
| a group may send on a channel |
| a group may receive from a channel |
| a group may call any function |
| a query that nothing reads isn't reported |
| a query that is returned is unread |
| a named result is unread |
| a copy of another variable is its own |
| an unread chain has to be all builders |
| a dropped context has no want |
| a context that is used changes nothing |
| a dropped connection isn't reported |
| a statement of its own drops nothing |
| go drops nothing |
| defer drops nothing |
| an assignment to _ drops nothing |
| an assignment to a name drops the value |
| the first name of an assignment decides for all |
| a call in parentheses isn't a call |
| a receive is a call |
| a builder called through a variable has a callee |
| a method of any type with a router's names is a builder |
| the reports of builderresult need rows in SITES.md |
| the routes page shows a dropped result the analyzer doesn't report |
| the routes page lists a kept result that is dropped |
| a named route's function in a variable has a callee |
| any function named Route takes a named route's parameters |
| a method expression's parameters start with the route's name |
| a value alone needs a name |
| models need names |
| a name without a value passes |
| the names are read before the count |
| the names after the second aren't read |
| a name after one that isn't a string is reported |
| a wrong name is reported at its call |
| a type defined as a string can be a name |
| a nil name has no text |
| a name in a variable has a text |
| a name with a String method is printed as its text |
| a name of a type defined as a string has no text |
| a bool has no text |
| a float is printed as a whole number |
| a function that takes a named route's parameters isn't read |
| the analyzer's words of a name without a value differ from the framework's |
| the analyzer's words of a name that isn't a string differ from the framework's |
| the want of a route's parameter isn't what the framework says |
| parameters that only some routes refuse in these words have a want |
| parameters that no route takes are fine |
| the routes page shows a report on parameters the analyzer doesn't give |
| the routes page lists parameters as silent that report |
| a package's named routes aren't a fact |
| a package has only its own named routes and those of its imports |
| a test's application is the program's |
| a test's named routes count for every call |
| what only a test imports names a route |
| a call in a test has only the routes of the program |
| a call in a test is one of the program |
| a route that may have the name is passed over |
| a router that a function is given has no prefix of names |
| a route whose name ends another's has that name |
| a route's name is whole when its function isn't known |
| a parameter that one of two routes needs is missing |
| a parameter that is given is missing |
| the names that the framework gives its own routes are read |
| a literal given to an application has no router |
| a function in parentheses isn't given to an application |
| a function given to an application by its name isn't read |
| a method or another package's function given to an application isn't read |
| the functions of laravel.Routes aren't given a router |
| a laravel.Routes without keys isn't read |
| the functions of a Registrar aren't given a router |
| a call through a variable has a callee that may be a Registrar's |
| a route without a name is read as one with a name |
| a route that the table has may have any parameters |
| the routes of a Resource have no names |
| the routes of a Singleton have no names |
| a resource's name keeps its slashes |
| a generator has the application's routes |
| one call that gives all the arguments has a name's |
| a URL's name is before its context |
| every URL reserves the parameters of a signed one |
| a signed URL may be given its signature |
| a signed URL may be given its time |
| a URL that expires has no parameter for it |
| every signed URL has a parameter for its time |
| a urls.Params in parentheses isn't one |
| any map is a urls.Params |
| a name in a urls.Params that it can't read is none |
| a name without a value is in a pair |
| a model of a type defined as a string is a name |
| a name in a variable is none |
| nil is a parameter's value |
| an empty text is a parameter's value |
| a number is an empty text |
| an empty text with a String method prints nothing |
| a URL needs a route's optional parameter |
| a URL needs none of a route's parameters |
| a URL needs none of the parameters of a domain |
| a router that a call of two results gives is the function's own |
| the router that a function is given isn't its parameter |
| a function of an application's shape is given no router |
| a function that returns an error has the shape |
| a function with a router and anything has the shape |
| a function that the package calls is given the application's router |
| a function that a test uses is used by the program |
| a use of a function in one package says nothing |
| the calls don't tell of a prefix of names |
| a call to a route's own name tells of a prefix |
| a helper's route tells of a prefix that the program gives |
| a prefix that isn't a constant isn't one of a helper's |
| a test's prefix is one of the program |
| a helper's route tells of no prefix |
| a test's routes hide a prefix of names |
| only one prefix may be before a name |
| a name that isn't a constant tells of a prefix |
| urls.Has doesn't tell of a prefix |
| one call that gives all the arguments of urls.Has has a name's |
| a call below a route isn't reported |
| a second route of a name repeats the calls |
| a call that its own package reports is reported at the route |
| a package's own call is reported at the route too |
| a route is given a call of another |
| a call whose parameters aren't read gives none |
| a call in a test is a fact |
| a report has only the calls of the first parameter |
| a call's place has no package |
| a signed link with a check in another package is reported |
| a check of a signature is missed |
| a check by an interface's name is missed |
| any Verify of an interface checks a signature |
| a method of a type of its own checks a signature |
| a signature that is read by itself is missed |
| a signed link to a route of another program is reported |
| a signed link in a test is reported |
| a test binary has a report on signed links |
| a package that isn't main has a report on signed links |
| a text with the word signature is missed |
| a tag with the word signature is missed |
| a text with the word signature in another module counts |
| a signed link to a route behind a login is reported |
| a signed link to a route of a router behind a login is reported |
| what only a test imports signs a link |
| a function that a guarded one calls is open |
| a middleware of the application guards no signed link |
| any middleware guards a signed link |
| a route that is kept has no guard later |
| a router that isn't known has no guard |
| a function in a variable is given an open router |
| a method of an interface gives no router on |
| the want of a call below a route has another place |
| a call below a route has no want |
| the words of a call's place need a row in SITES.md |
| the want of a missing parameter isn't what the framework says |
| a URL without a parameter has no want |
| the routes page shows a missing parameter that the analyzer doesn't give |
| the routes page lists a URL as silent that lacks a parameter |
| the patterns of Regex aren't read |
| the patterns of NotRegex aren't read |
| the functions of any package named rule are read |
| a rule called through a variable has a callee |
| a pattern it can't read is one that doesn't compile |
| a pattern that compiles is reported |
| a pattern is reported at its call |
| a pattern is compiled as POSIX |
| a pattern's want isn't what the framework says |
| a command's types are written with its import path |
| a type declared in a generic function is given by its bare name |
| the link name of a type declared in a function has no number |
| any function around a type is generic |
| a function's own type parameters aren't its types' |
| a receiver's type parameters aren't its method's types' |
| a generic function anywhere holds every type |
| a type in a closure isn't in the function around it |
| no function holds a type |
| no method holds a type |
| a model declared in a generic function is read |
| a join row whose name isn't known is named |
| a join row's model whose name isn't known is named |
| an embed is given a type whose name isn't known |
| a nil parent is given by its type |
| a tag's words with a type that isn't known are reported |
| a Sometimes in a named field is misplaced |
| a Sometimes may hold a Sometimes |
| a type parameter holds nothing |
| a map keyed by a type parameter holds nothing |
| Validate's walk of a tree ends |
| a pointer or a list seen before ends the walk |
| a struct seen before ends the walk |
| Validate walks into a field that reads text |
| Validate takes a form that reads text as a scalar |
| a binding call takes a field that reads text as a scalar |
| the Rules method of a type that reads text is no problem |
| two fields of one name are no problem |
| path syntax in a name is no problem |
| a name may hold a dot |
| a name may be an asterisk |
| a Rules method that Validate can't call is no problem |
| a binding call looks for other problems |
| embedded structs aren't walked |
| an embedded Sometimes is a named field |
| a type argument's mistake is at the generic type's field |
| a generic type's own mistake is at the field around it |
| a generic type's well-placed Sometimes has its argument's mistake |
| a type parameter hides what a generic type declares after it |
| a generic type's map of any string keys holds nothing |
| a map of any keys is walked |
| a map of named string keys isn't walked |
| pointers aren't walked |
| slices aren't walked |
| arrays aren't walked |
| the Sometimes of any package is validation's |
| a field that an outer one hides is the form's |
| a struct embedded twice claims its names once |
| one of two fields of one name is the form's |
| a struct that embeds itself has no fields |
| an unexported field has a name |
| a field tagged - has a name |
| an embedded struct has no name of its own |
| an embedded interface has a name |
| the options of a json tag are a name |
| a Rules method may take a parameter |
| a Rules method may give two results |
| a Rules method may give anything |
| an embedded list may have a Rules method |
| an unexported embedded struct may have a Rules method |
| an embedded struct tagged - may have a Rules method |
| a type with two embedded Rules methods has none |
| a type reads text only by value |
| a function that walks a form isn't read |
| a form is another argument |
| Validate walks as a binding call does |
| a form that isn't a struct is walked by every call |
| a binding function through a variable has a callee |
| a method of any type with a request's names is read |
| the receiver of a method expression is its form |
| a call of several results has a form |
| a form in an interface is known |
| a type whose words aren't known is reported |
| a mistake is reported at each call |
| a form that is a mistake itself is reported at each call |
| a generic type's mistake is reported for each instance |
| a mistake is reported in another package |
| a mistake in a field is reported at the call |
| the Lean model walks into a field that reads text |
| generated forms pass with a struct embedded twice claiming its names once |
| a misplaced Sometimes's want isn't what the framework says |
| the validation page shows a report the analyzer doesn't give |
| an embedded type's Rules method is no problem |
| a form's own Rules method is read when the call gives rules |
| the rules of a call take the place of every Rules method |
| the Rules method of an embedded struct is the form's |
| a Rules method that a form has from another type is no problem |
| a form's Rules method is that of a struct it embeds |
| the structs that an embedded struct embeds have no Rules |
| the Rules method of an embedded interface is the form's |
| the framework finds an unexported embedded interface |
| a field of an interface type is embedded |
| an embedded struct with a json tag gives the form its Rules |
| reflection finds a generic method |
| a Rules method that takes the request can't be called |
| validation.Validate has a request for a Rules method |
| a Rules method may take the request and more |
| a Rules method may take anything for the request |
| a Rules method that takes the request may give one result |
| a Rules method that takes the request may give any second result |
| a Rules method with a parameter is ignored for its result |
| a Rules method without a result is ignored for it |
| a variadic Rules method takes a list |
| a call of web.Request looks for a Sometimes after the Rules methods |
| a call of web.Request reads no other problem before the Rules methods |
| an Authorize method may take anything |
| an Authorize method may take nothing |
| an Authorize method may give two results |
| an Authorize method may give anything |
| a call of web.Request walks a tree to its end |
| a call of web.Request takes two fields of one name |
| a call of web.Request looks at no embedded struct |
| input binds to any type |
| input binds to no interface |
| input binds to any interface |
| input binds to a function |
| input binds to a complex number |
| a transform tag is never refused |
| a transform tag may name anything |
| a transform tag may be on a field of any type |
| a transform tag may be on a field that reads text |
| a transform tag may not be on a Sometimes |
| a transform tag may not be on a list |
| a call that only binds a form reads its Rules methods |
| a call that validates a form only binds it |
| a call never gives rules |
| the name of an error bag is a rule |
| the receiver of a method expression is a rule |
| a list of rules isn't empty |
| a list of rules is empty |
| a generic type's Rules method is reported for each instance |
| a Rules method is reported at the call |
| a Rules method that takes the request is itself the mistake |
| the Lean model calls every Rules method |
| generated forms pass with an embedded struct's Rules method as the form's |
| a refused Rules method's want isn't what the framework says |
| the validation page shows a Rules method in words the analyzer doesn't give |
| the validation page lists a silent example that reports |
| a binding call refuses a name with path syntax |
| a binding call reads the Rules methods of embedded types |
| a call of web.Request goes to no embedded struct tagged - |
| a call of web.Request goes on past two fields of one name |
| a name that two fields have has path syntax |
| a name with path syntax is a misplaced Sometimes |
| two fields of one struct never have one name |
| a struct that is embedded twice embeds its own once |
| the last name that two fields have is reported |
| the first of two fields of one name has the mistake |
| the first way to a struct embedded twice leads to the last field |
| the last struct that is read has the last field |
| the first way to a struct embedded twice leads to the last struct in it |
| the last struct that is read has the last struct in it |
| a field inside one of two embedded structs has the mistake |
| an embedded struct has the mistake of its own fields |
| a generic type's name is reported for each instance |
| a name with path syntax is reported at the field around its struct |
| the Lean model gives each field a name of its own |
| the Lean model reads no name with path syntax |
| generated forms pass with path syntax in a name |
| the want of two fields of one name isn't what the framework says |
| the want of a name with path syntax isn't what the framework says |
| the validation page shows a JSON name in words the analyzer doesn't give |
| a function that takes rules isn't read |
| a form is another argument than the one before its rules |
| a call of several results has a form and rules |
| a function that takes rules, through a variable, has a callee |
| a function that builds a rule, through a variable, has a callee |
| a form given with rules in an interface is known |
| a pointer to a pointer is a form |
| a part of a variable is the variable |
| a form whose name isn't known is named |
| a form that is a part of a variable is one of its own |
| a pointer to another variable's field is the form's |
| a pointer from a channel is a field's |
| a field without a size has an address of its own |
| a When that is false has rules |
| a When whose condition isn't known has no rules |
| Message hides an Each |
| an Each in an Each is of the field |
| a field's type whose text isn't known is given |
| a field with a Label isn't read |
| a field with an Invalid isn't read |
| an Each with a Label isn't read |
| an Each with an Invalid isn't read |
| the Each of any package is the framework's |
| a pointer to a field whose name has a dot is taken |
| an embedded pointer leads to no field |
| an embedded pointer may lead to any field |
| no pointer field is past an embedded pointer |
| a pointer field of the form is past an embedded pointer |
| a struct in the form embeds no pointer |
| a field past an embedded pointer has an offset in the form |
| only the last embedded pointer counts |
| a pointer to a Sometimes's Value is taken |
| a pointer into a struct that reads text is taken |
| a struct behind a pointer is a part of the form |
| a field of an embedded struct has the place it has there |
| a field of a struct in the form has no path |
| a pointer to a list holds no items |
| a Sometimes of a list holds no items |
| an interface holds no items |
| a type that points to itself holds no items |
| a refused Each's want isn't what the framework says |
| the validation page shows an Each in words the analyzer doesn't give |
| the rules inside an item of an unknown type aren't read |
| a rule that takes a field pointer isn't known |
| the pointer of a comparison isn't read |
| a comparison with a Message isn't read |
| the rules of an Each on a refused field are read |
| a list of fields is a field |
| a pointer that starts from no variable is looked up |
| a pointer to a field of another variable is taken by its place |
| a name with path syntax hides one further in |
| path syntax in a name is no problem of the fields inside |
| another value is never a part of the form |
| two variables may share memory |
| no pointer leads to a variable |
| no pointer leads into a form that is a variable |
| a pointer field may hold the address of anything but a struct's field |
| any pointer field is the one that the source goes through |
| no other pointer field leads to the same place |
| a pointer that leads out of the form is of a hidden field |
| every struct around a field reads text |
| a value that reads text is always a struct |
| a scalar field holds every place before it |
| a scalar field holds every place after it |
| a place is found from the struct around it alone |
| a type in the words is spelled as Go does |
| a struct behind a hidden pointer is behind the field of its place |
| every pointer leads to the form |
| a pointer variable of another value leads to the form |
| a value around the place isn't one that a pointer leads to |
| a pointer never leads to the start of the place |
| the value that a pointer leads to is a part of no other |
| a variable may be a part of another value |
| an array holds nothing |
| a struct holds only its own fields |
| a pointer never converts to one of a type with other tags |
| generated pointers pass with values that never overlap |
| a refused pointer's want isn't what the framework says |
| the validation page shows a pointer in words the analyzer doesn't give |
| a database rule compares a list |
| a database rule doesn't compare a bool |
| a database rule doesn't compare an integer |
| a database rule doesn't compare a float |
| a database rule doesn't compare a string |
| a database rule compares a complex number |
| a database rule doesn't compare a type with a text form |
| a type whose pointer alone gives a text has a text form |
| a text form that nothing reads is compared |
| a type that reads a column and gives it no value is compared |
| a driver.Valuer isn't compared |
| a Value method of the pointer is the value's |
| a Value method of any signature is driver.Valuer's |
| a type with a Value method is known not to be compared |
| an interface is known not to be compared |
| an unknown type is compared |
| rule.Exists and rule.Unique aren't read |
| model.Exists and model.Unique aren't read |
| a database rule on a field that isn't known is read |
| the fix of a database rule is always rule.Each |
| the fix of a database rule is never given |
| the fix of a database rule on bytes is rule.Each |
| a model.Unique with a column has to name it |
| a model.Exists has to name a column |
| a database rule's field whose text isn't known is given |
| a chain of a rule's methods isn't read |
| a method that returns a copy isn't known |
| a rule that asks for the database has a want |
| a rule that fails without a query has no want |
| the validation page shows a database rule in words the analyzer doesn't give |
| a rule.Distinct isn't read |
| a rule.Distinct in a rule.Each is reported |
| a rule.Distinct on a field whose name has a * is in a rule.Each |
| a rule.Distinct on a field that isn't known is read |
| the fix of a rule.Distinct is always rule.Each |
| the fix of a rule.Distinct is never given |
| a rule that is a variable isn't known |
| a rule in parentheses isn't known |
| a rule of a package with a name isn't known |
| a rule of a dot import isn't known |
| a rule that is a variable of any package is the framework's |
| a rule that is no variable is one |
| an upload rule isn't read |
| an upload rule isn't known |
| an upload rule on a field that isn't known is read |
| the fix of an upload rule is always rule.Each |
| the fix of an upload rule in a rule.Each is another |
| every call gives the rules uploads |
| a query string has uploads |
| validation.Validate gives the rules uploads |
| an upload rule's field whose text isn't known is given |
| a list may be one upload |
| an array may be one upload |
| a map may be one upload |
| a field that isn't a list never has one upload |
| a list with the methods of an upload is none |
| an upload rule on a field of an unknown type is read |
| a Sometimes of uploads holds none |
| a request binds uploads to a named list |
| a request binds uploads to an array |
| a request binds no uploads to a map |
| a pointer to any type is an upload |
| another name of *web.Upload is no upload |
| a rule.Distinct that fails has a want |
| a rule.Distinct that never fails has no want |
| an upload rule that passes has a want |
| an upload rule that always fails has no want |
| the validation page shows a rule.Distinct in words the analyzer doesn't give |
| the validation page shows an upload rule in words the analyzer doesn't give |
| a date rule isn't read |
| a date rule isn't known |
| rule.Date reads a date with a time |
| a date rule on a field that isn't known is read |
| a date rule that reads its field is reported |
| a date rule on a field of an unknown type is read |
| what a date rule compares its field with isn't read |
| a date rule compares its field with no date when it isn't known |
| a value that a date rule is given is a field's |
| a pointer to a date is a date to compare with |
| a value that rule.After refuses is one to compare with |
| the fix of a date rule is always rule.Each |
| the fix of a date rule is never rule.Each |
| the fix of a date rule is rule.Each whatever it compares with |
| the fix of a date rule on any field is the other rule |
| the fix of a date rule is never the other rule |
| a date rule's field whose text isn't known is given |
| a time.Time holds no date |
| any struct is a time.Time |
| a date.Date holds no date |
| text holds no date |
| a number holds the dates that text does |
| an interface holds no date for a date rule |
| a date rule is given the pointer in its field |
| a date rule that passes has a want |
| a date rule that always fails has no want |
| the validation page shows a date rule in words the analyzer doesn't give |
| a size rule isn't read |
| the other field of a size rule isn't read |
| a size rule isn't known |
| the rule of dates beside GTE is GT's |
| every rule checks a size |
| a size rule on a field that isn't known is read |
| a field without a size has one |
| a size is compared with a field that has none |
| the other field without a size isn't named |
| the fix of a size rule without another field is a rule of dates |
| the fix of a comparison is always a rule of dates |
| the fix of a comparison is never given |
| two numbers can't be compared |
| a field of an unknown size is compared |
| a size is compared with an unknown one |
| a size rule's field whose text isn't known is given |
| a field of an unknown type is measured |
| a numeric.Decimal has no size |
| a big.Int has no size |
| a slice isn't measured |
| an array isn't measured |
| a map isn't measured |
| a string isn't measured |
| an integer isn't measured |
| a float isn't measured |
| a uintptr is measured |
| a bool may have a size |
| a complex number has no size |
| a struct that reads text may have a size |
| every struct has no size |
| a type that a request can't bind has no size |
| a type with the methods of an upload has no size |
| a rule compares a time with a date |
| a rule of dates compares any two of a type |
| no rule compares two times |
| no rule compares two dates |
| a pointer to a time is no time |
| another field's pointer to a time is no time |
| a size rule that measures a field has a want |
| a size rule that always fails has no want |
| the validation page shows a size rule in words the analyzer doesn't give |
| a text rule isn't read |
| a collection rule isn't read |
| rule.Password on a field isn't read |
| a text rule on text is reported |
| a text rule that reads numbers is reported on a number |
| the fix of a text rule is never rule.Each |
| an upload's type is named without its pointer |
| rule.Password on a string is reported |
| the fix of rule.Password is never given |
| the fix of rule.Password is given inside rule.Each |
| a type with methods can be a string |
| a method of a pointer is none of its type's |
| a pointer to text can be a string |
| a complex number is a value that input binds |
| a func is a value that input binds |
| a struct is no value that input binds |
| a decimal is no number to a text rule |
| a time.Time may hold a list |
| a struct never holds a list |
| a text rule isn't known |
| a text rule reads no number |
| a collection rule isn't known |
| rule.Password's methods aren't copies |
| a pointer receiver's rule whose text isn't known is given |
| a signature's rule whose text isn't known is given |
| a comparison of a field with itself isn't read |
| a comparison with another field is one with itself |
| a comparison of dates without a date is one with itself |
| a comparison of sizes without a size is one with itself |
| rule.Different of an upload with itself always fails |
| rule.Same of an upload with itself never fails |
| a list of uploads that a request binds is no upload |
| a list type of uploads is no upload |
| a Sometimes of an upload is none |
| rule.GTE of an interface with itself never fails |
| rule.LTE of a bool with itself never fails |
| rule.DateEquals of text with itself never fails |
| the constants of a rule aren't read |
| rule.Between of one number fails |
| rule.Between is to swap a max of 0 |
| rule.Between has no max to swap |
| rule.DigitsBetween of no digit swaps them |
| rule.Between of negative numbers has no places |
| rule.Digits of no digit passes |
| rule.Decimal of no place fails |
| rule.MultipleOf of zero passes |
| a UUID has a version 16 |
| a UUID has a version below 0 |
| rule.Password's limits aren't read |
| a password with no maximum is too short |
| a password of the minimum is too long |
| the first Min of a password decides |
| a password's Max is to be its own |
| rule.Password needs no 8 characters without Min |
| the methods of a rule aren't read |
| a pointer receiver is called |
| a pointer receiver of another signature is reported as one |
| a method that takes a value is meant for validation |
| an error is a result of the framework's |
| a bool and an error is a result of the framework's |
| a type made from bool is a bool |
| a bool is another result |
| a pointer rule's signature names the pointer |
| rule.When's rules aren't its rules |
| validation asserts no Implicit |
| a pointer to a rule with a Bail is a fix |
| an unseen Bail is reported |
| a rule in an interface has its methods |
| a rule in an interface has its methods again |
| an Implicit that the package calls is a mistake |
| an Implicit that returns false is missed |
| an Implicit of another signature that returns false is missed |
| an Implicit that sets no result may return true |
| an Implicit that returns true returns false |
| an error that is a constant is a bool |
| the validation page shows a password's fix that the analyzer doesn't give |
| the validation page shows a rule on itself in words the analyzer doesn't give |
| a database rule on any struct goes to one of its fields |
| a database rule on an element goes to one of its fields |
| a struct has a compared field whatever its fields are |
| a struct in a Sometimes has a field that For finds |
| the user can change the type of any list of uploads |
| a list of uploads in a list is a field |
| an array of uploads is to change where a rule reads no upload |
| an array of anything lists uploads |
| a list that a request binds uploads to is to change |
| the user can change a field of any module |
| a field of a type parameter's type is the user's to change |
| rules that name a variable of the function can go to another |
| no rules can go to another function |
| the name of a package is a variable of the function |
| a method is a variable of the function |
| a variable of the package is one of the function |
| a comparison with a field behind a pointer can go to its struct |
| a generic struct takes a Rules method for one of its types |
| a type that a function declares takes a Rules method |
| a struct with a Rules method takes another |
| a struct that reads text takes a Rules method |
| a struct of another module takes a Rules method |
| a struct without a name is always the user's |
| the keys of any field are to change for rule.Each |
| a map behind a pointer has no keys |
| a comparison with a number is one of two dates |
| the user can change a field with a date of any module |
| the user can change the other date of any module |
| a time to compare with is a date |
| a date is written as a time is |
| a rule.DateFormat on any field is one on a date |
| a comparison of a field without a size is to be removed |
| a date without a size is a value of any kind |
| every field without a size is a bool |
| a number is compared with text |
| the number of two fields is the text |
| a list may hold one number |
| the user can make a text of any module a number |
| a Sometimes in a type of its own is taken out of it |
| a field gets the type that it has |
| an embedded Sometimes gets the type that it has |
| a Sometimes stays inside a Sometimes |
| a pointer to a Sometimes is lost |
| a map of Sometimes loses its keys |
| an embedded Sometimes has a name |
| a Sometimes of another module is the user's to move |
| a lookbehind isn't one that Go refuses |
| a lookahead for what isn't there is no lookaround |
| every escape that Go refuses is a backreference |
| a number in a class is a backreference |
| a day ends at the midnight that starts it |
| the last day of a rule is only its midnight |
| a text beside a date is compared by its length |
| a number beside a date is a date |
| an amount beside a number is a bool |
| an array of uploads loses its size |
| a rule that compares dates isn't known |
| a refused date is reported at its call |
| a date that is no day of the calendar is fine |
| a date with a part that isn't a constant is no day |
| the year 0 is in the calendar |
| the parts of a date are read by their place |
| a zero time is fine |
| a time in a variable is zero |
| another name of date.Date is another type |
| an interface holds no date |
| a pointer that isn't known to be nil is refused |
| a nil pointer is taken |
| a function given nil returns nil |
| a pointer converted to a type is nil |
| a refused date's want isn't what the framework says |
| the name that the framework gives a rule of dates differs |
| the validation page shows a refused date in words the analyzer doesn't give |
| a layout isn't read |
| a layout with a part of a date is reported |
| a layout that isn't a constant is left out |
| a call without a layout is reported |
| the probe writes a part of a layout as it is |
| a layout that accepts dates has a want |
| a layout that accepts only itself has no want |
| the validation page shows a layout in words the analyzer doesn't give |
| a pattern that no text matches is fine |
| a ^ may come after text |
| the end of the text may come before text |
| the start of a line is the start of the text |
| the end of a line is the end of the text |
| a character may come after the end of the text |
| a pattern needs its last branch |
| a part under a ? is needed |
| a part under a * is needed |
| a part under a + may be left out |
| a pattern with a repeat isn't written out |
| regexp matches a pattern that no text should |
| NotRegex fails for a pattern that no text matches |
| the delimiters of a pattern aren't known |
| a pattern with one delimiter has two |
| any character is a delimiter |
| Go has PHP's flag u |
| any text after a pattern is its flags |
| Go's classes know every script, as PHP's do under u |
| PHP's flag u changes the classes that it doesn't |
| an escaped backslash starts another escape |
| PHP reads every other part of a pattern as Go does |
| the flags of a pattern are dropped |
| a pattern to write that no text matches is given |
| a pattern that a text matches has a want |
| a pattern that no text matches has no want |
| the validation page shows a pattern in words the analyzer doesn't give |
| an operator in capitals is refused |
| an operator with spaces around it is refused |
| not like isn't an operator |
| an operator in a variable is read as empty |
| a call of several results has an operator |
| a query method through a variable has a callee |
| a method of any type with the builder's names is read |
| the receiver of a method expression is its first argument |
| an operator is reported at its call |
| an operator is reported past a wrong column |
| a method that checks no column waits for one |
| an embedded builder has no model |
| a model that can't be read passes |
| a column in a variable passes |
| a relationship that isn't there passes |
| a related model's column is looked up in the first model |
| a column that names an embedded struct passes |
| a column the model lacks passes |
| another table's column doesn't pass |
| a column of a table that isn't known passes |
| a method that takes an operator has no place |
| a relationship's operator is its column |
| the analyzer's words of an operator differ from the framework's |
| an operator's want isn't what the framework says |
| a slice isn't a list |
| an array isn't a list |
| a value of an interface type is refused as a list |
| WhereIn refuses a subquery |
| db.In takes a subquery |
| a type defined as a *db.Query is a subquery |
| a pointer to any type named Query is a subquery |
| a pointer to any type of db is a subquery |
| a type that %T prints in a way of its own is named |
| the error of a db.In that WhereIn refuses is reported |
| a subquery that WhereIn takes hides its own list |
| a call of several results has a list |
| db.In gives WhereIn's words |
| a list is reported at its call |
| a list is reported past a wrong column |
| FindMany reads any model |
| FindMany reads a model without an ID |
| FindMany reads a model with its join row |
| a function that takes a list has no place |
| a method that takes a list has no place |
| the analyzer's words of a list differ from the framework's |
| the analyzer's words of db.In differ from the framework's |
| a list's want isn't what the framework says |
| a text isn't an embedding |
| a slice of float32 isn't an embedding |
| a type defined as a text is an embedding |
| a type defined as a slice of float32 is an embedding |
| a pointer to a db.Vector isn't an embedding |
| a type defined as a *db.Vector is an embedding |
| any type named Vector is an embedding |
| any type of db is an embedding |
| a value of an interface type is refused as an embedding |
| an embedding that %T prints in a way of its own is named |
| a call of several results has an embedding |
| an embedding is reported at its call |
| an embedding is reported past a wrong column |
| a method that takes an embedding has no place |
| the analyzer's words of an embedding differ from the framework's |
| an embedding's want isn't what the framework says |
| a pointer to a slice is refused |
| a pointer to anything is a slice |
| a destination of an interface type is refused |
| a nil destination is given by its type |
| a nil given to a write has reflect's words |
| a nil's kind isn't zero |
| SoleInto gives scanSet's words |
| a destination that %T prints in a way of its own is named |
| a call of several results has a destination |
| a slice of destinations in a variable is read |
| a destination with an index isn't read |
| a destination is reported at its call |
| a method of db.DB that scans has no need |
| a method that finds a row by its id has no need |
| a write's destination is a row's |
| the analyzer's words of a destination differ from the framework's |
| the analyzer's words of SoleInto differ from the framework's |
| a destination's want isn't what the framework says |
| a clause stays when a later call clears it |
| a clause goes when a later call adds nothing |
| an offset in a variable is a clause |
| an offset of 0 is a clause |
| a positive offset isn't a clause |
| an order of no values is a clause |
| a slice that may be empty adds a clause |
| a method that needs no value reads a slice as empty |
| an order's column is one of its values |
| a query that a function of the caller's makes is known |
| a query in a variable is read as empty |
| db.Table starts no query |
| db.TableSub starts no query |
| the clauses of a subquery's query come first |
| an alias in a variable is given |
| a call of several results has an alias |
| a call of several results has values |
| an update without values is refused |
| values in a variable are taken for some |
| a value of an interface type is taken for kept |
| an absent value is taken for kept |
| a query in parentheses isn't read |
| values in parentheses aren't read |
| a refused write is reported at its query |
| a method with a type argument has no receiver |
| the receiver of a method expression is its type |
| a method that joins adds no clause |
| a page keeps the offset before it |
| a method that may add no clause always does |
| a method that keeps the query has no effect listed |
| a method that hands its query to a function is listed |
| a method that deletes isn't a write |
| an update's destination is its values |
| the analyzer's words of a refused write differ from the framework's |
| the analyzer's words of a write to a subquery differ from the framework's |
| an optional value doesn't say whether it is present |
| rows of an interface type are refused |
| an array of rows is refused |
| db.Rows without a column is right |
| a pointer to a struct is no row |
| rows that are maps are refused |
| rows of an interface type in a slice are refused |
| a pointer to a pointer to a row is refused |
| a struct whose columns the framework can't read is a row |
| a column that isn't a constant is skipped |
| each column of db.Rows is missing |
| a missing column has no near name |
| a near name is given without the words |
| a missing column is reported at the rows |
| any function named Rows is db's |
| the analyzer's words of db.Rows differ from the framework's |
| a want of db.Rows isn't what the framework says |
| more values than placeholders have no report |
| a comment may hold a placeholder |
| a comment of two dashes is countable |
| a block comment is countable |
| a comment of # is countable |
| ?? is countable |
| a numbered placeholder is countable |
| a named parameter is countable |
| a value of any type is one to a driver |
| a complex number is one to a driver |
| bytes are no value to a driver |
| a time is no value to a driver |
| a Value method of any result is a Valuer's |
| an option of pgx is a value |
| a QueryExecMode is a value |
| a query with a surplus value that fails has no want |
| raw SQL whose arguments one call gives is read |
| values given as a slice are read |
| SQL with more placeholders than values is read |
| a value that isn't a slice is a list |
| a list is reported at the SQL |
| a slice is refused wherever it is bound |
| a list of two placeholders is in (?) |
| a list that starts with a value is in (?) |
| IN in capitals is no list |
| in (?) has no spaces in it |
| a quoted question mark is a placeholder |
| the operator ?? is two placeholders |
| a slice with a method is a list |
| bytes are a list |
| a list of what no driver binds is reported |
| bytes are no item |
| a type with a value of its own is no item |
| a type with a text of its own is no item |
| a method with type parameters gives a value to bind |
| a list whose type isn't known is named |
| a function that takes raw SQL has no place |
| a method that takes raw SQL has no place |
| a call without variadic arguments hands them on |
| a slice that the driver refuses has no want |
| a list that passes has a want |
| db.Transaction runs nothing in a transaction |
| any package's Transaction is db's |
| a seeder runs outside a transaction |
| a migration runs outside a transaction |
| a migration with NoTransaction runs in one |
| NoTransaction: false takes the transaction away |
| a NoTransaction that isn't a constant is false |
| a function given by its name isn't read |
| a function that two seeders share is read twice |
| a context without a name has one to a cursor |
| a function literal in a transaction is read as its own |
| the loop of any cursor holds the transaction |
| a loop over any iterator holds the transaction |
| db.Cursor holds no transaction |
| a query's Cursor holds no transaction |
| a cursor of another connection holds the transaction |
| a model's cursor of another connection holds the transaction |
| a model's Cursor holds no transaction |
| a cursor of a model that the framework panics on holds the transaction |
| a cursor of a join row holds the transaction |
| a loop that assigns its error is read |
| a query that runs after the loop is refused |
| a query in a goroutine is refused |
| a query that a defer puts off is refused |
| a loop that uses its error in any way is read |
| an assignment to the loop's error is a use of it |
| an if of the loop's error hides its start |
| an if of the loop's error hides its else |
| a query for the error of the cursor is refused |
| any comparison of the loop's error is with nil |
| err == nil is a failure |
| any value that isn't nil is a failure |
| a loop without an error uses it |
| a use of the loop's error in a function literal isn't seen |
| a use of the loop's error in a defer hides a query |
| a nested cursor isn't refused |
| the loop of a refused cursor is read |
| a query on another connection is refused |
| a query with any context is refused |
| the analyzer's words of a cursor differ from the framework's |
| a query that the cursor refuses has no want |
| a query that the cursor lets pass has a want |
| a cursor's want isn't what the framework says |
| a refused write's want isn't what the framework says |
| any method of a column is given a default |
| a default of an interface type is refused |
| a default that %T prints in a way of its own is named |
| a nil default is refused |
| a type defined as a string is a default |
| a db.Expr is refused as a default |
| any type of db is a db.Expr |
| any type named Expr is a db.Expr |
| a db.Raw without arguments has some |
| a slice of arguments that may be empty has some |
| an argument of an interface type is kept |
| a db.Expr among the arguments is kept |
| any function of db keeps its arguments |
| any function named Raw is db.Raw |
| a db.Raw in parentheses isn't read |
| a column in parentheses isn't read |
| a modifier hides the column before it |
| a function of the caller's adds the column it is given |
| a column that some databases refuse is checked |
| a column without a name is read |
| a column's name in a variable is given |
| a refused default is reported at its column |
| a default with arguments is reported at its column |
| a method that reads the dialect isn't known |
| a type that Default writes isn't known |
| the analyzer's words of a refused default differ from the framework's |
| the analyzer's words of a default with arguments differ from the framework's |
| a default's want isn't what the framework says |
| an Enum with values has none |
| any method named Enum is the blueprint's |
| any method of a blueprint with one argument is Enum |
| an Enum's name in a variable is given |
| a Binary column can't be Fixed |
| any method of a column is Fixed |
| a Fixed is reported at its column |
| any function named Create defines a table |
| db's schema builder defines no table |
| package schema defines no table |
| every function of the schema takes a function |
| a function in parentheses defines no table |
| a blueprint that the function replaces is its own |
| a closure in a definition runs once |
| the function of After is a closure like others |
| one call gives After two arguments |
| any blueprint is the function's own |
| a blueprint in parentheses isn't read |
| a column can't change in Alter |
| any method of a new table's column changes it |
| a column of another blueprint changes in Create |
| an index with columns has none |
| any method without arguments adds an index |
| the name of an index's table is given from a variable |
| a foreign key that is kept is dropped |
| a foreign key in parentheses isn't read |
| a foreign key that references a table has none |
| a foreign key keeps its conventional name |
| any method of a foreign key names it |
| a foreign key that isn't read takes a name |
| a foreign key's table has a name in a variable |
| a foreign key's column has a name in a variable |
| a foreign key's name keeps its capitals |
| a foreign key's name keeps its dots |
| a foreign key's name keeps its hyphens |
| the analyzer's words of an Enum without values differ from the framework's |
| the analyzer's words of a Fixed column differ from the framework's |
| the analyzer's words of a Change in Create differ from the framework's |
| the analyzer's words of an index without columns differ from the framework's |
| the analyzer's words of a foreign key without a table differ from the framework's |
| a full-text index fails in one way on every database |
| a blueprint's want isn't what the framework says |
| a column has no place in Alter |
| one call gives a column and its place |
| a column of another blueprint has a place in Create |
| columns have no place in Alter |
| an After without columns places some |
| an empty name is a place |
| a place in a variable is known |
| a function of After in parentheses adds nothing |
| a function given to After by its name is read |
| a statement of any kind adds a column |
| any call in After adds a column |
| any method of a blueprint adds a column |
| a column of any blueprint is added in After |
| a method without a result adds a column |
| what is chained to a column has no start |
| a column is told to move without its place |
| a list that gets NoTransaction later is read |
| a function in parentheses is no migration |
| a migration with NoTransaction has a transaction |
| a NoTransaction in a variable is known |
| a migration's function that is given is declared |
| a migration that leaves its context out has one |
| a function that two migrations share is read twice |
| a function that asks for the database is read |
| a field called Dialect asks for the database |
| a function of the application tells nothing of the database |
| a function that gives an error tells of the database |
| any function tells of the database |
| a function that is given a connection tells nothing |
| a function of the framework tells of the database |
| a function that asks for a transaction is read |
| a context that a migration replaces is its transaction's |
| a closure in a migration runs in its transaction |
| the schema builder has the migration's transaction |
| every function of the schema defines a table |
| another connection has the migration's transaction |
| a function that defines a table elsewhere is read |
| an index of a new table needs Online |
| a migration that does more loses its transaction |
| a table that changes in more ways loses its transaction |
| a result in parentheses is another one |
| any if of a migration checks its table |
| an if without a call checks a table |
| what runs in an else keeps its transaction |
| what runs after a check keeps its transaction |
| what runs when an index is built keeps its transaction |
| a migration returns nil whatever it returns |
| a return without a value returns nil |
| two statements build one index |
| a loop builds one index |
| a call that is given two indexes builds one |
| any method called Seeders registers seeders |
| a package registers its seeders with any method |
| a list given to Seeders is a seeder |
| an index of a blueprint that the function replaces is built |
| a closure in a table's function builds an index |
| any index is built online |
| a primary key is built online |
| an index of another blueprint is built online |
| a list that the package chooses from is a list of seeders |
| a test that reads a list uses it |
| an application has no seeders |
| a list of seeders in parentheses isn't read |
| any list of names is of seeders |
| an entry without a function is a seeder |
| two functions are one |
| two functions without a name are one |
| one method of two values is one function |
| a function of another package has no name |
| a seeder's name in a variable is known |
| a seeder without keys has them |
| a seeder is reported at its list |
| a column's place in a new table has no want |
| an index built online in a transaction has no want |
| a seeder that never runs has no want |
| a list of any name is the application's |
| an All of any type is a list of migrations |
| a list of the package's tests is the application's |
| a list with an index is read |
| a list that init completes is read as it is written |
| a list with an unknown name leaves files out |
| an entry in a variable has a known name |
| a name in a variable is known |
| an entry that leaves Name out has an unknown name |
| an entry that leaves Run out has a function |
| a nil Run is a function |
| an entry without a name or a function has no function first |
| a refused entry takes its name |
| a refused entry frees its name |
| Run is the first field of an entry without keys |
| the first field of an entry is any field |
| an entry without a name is reported at its list |
| an entry without a function is reported at its list |
| an entry with a taken name is reported at its list |
| a file that another build uses is left out |
| a test that another build holds may run a migration |
| any function of a file is a migration |
| a file of helpers holds a migration |
| no other package uses an exported migration |
| no other package calls an exported method |
| a file whose name is in the list is left out of it |
| a migration that runs under another name is left out |
| a test file is a migration |
| a file of any directory is a migration |
| a file of any name is a migration |
| a file that isn't in the list is reported at its imports |
| a test that calls a migration runs it |
| a file that uses itself is used |
| a function that init uses is unused |
| a method named init runs at the start |
| a function that a variable's value calls is unused |
| a function that another file uses is unused |
| the analyzer's words of an entry without a name differ from the framework's |
| the analyzer's words of an entry without a function differ from the framework's |
| the analyzer's words of a taken name differ from the framework's |
| the places of Name and Run aren't the framework's |
| the analyzer's words of a file that isn't in the list differ from the framework's |
| the names of migration files aren't the framework's |
| the directory of migrations isn't the framework's |
| a refused migration's want isn't what the framework says |
| a file of migrations has a want and the framework says nothing |
| a file that the framework warns of has no want |
| the words of migrate:status need a row in SITES.md |
| the analyzer of transactions reports nothing |
| a query outside its transaction has no want |
| a query inside its transaction has a want |
| a request with the outer context has no want |
| a missed query runs inside its transaction |
| the words of txbypass need a row in SITES.md |
| a variable that is written later keeps its start |
| a duration that isn't a constant has no unit |
| the parent of a relationship is one of the arguments |
| the target of Ignore is one of the arguments |
| the request that a client sends is one of the arguments |
| a JobOptions of any signature returns the options |
| a form with a type parameter has a size |
| a model with type arguments has a name |
| a call gives PathValue its name as its first argument |
| a handler isn't read with its route |
| the handlers of a Resource aren't read |
| a Resource's parameter keeps its hyphens |
| a Resource always names its parameter after itself |
| a Resource's parameter in a variable has its default name |
| an action of a Resource has another path |
| the functions that are given a router aren't read |
| the function that Group is given isn't read |
| a router that starts in a literal is lost around it |
| what only a test imports routes a handler |
| a handler that a middleware gives a parameter has none |
| a package that imports the framework through another has no handlers |
| a package without the framework passes on no handlers |
| a package has only its own handlers |
| a function that the program uses elsewhere has only the routers it is seen to get |
| a handler that the program uses elsewhere has only the routes it is seen to have |
| the prefix of a function's router is left out |
| the domain of a function's router is left out |
| one known router of a function is enough |
| a router of which nothing is known adds nothing |
| a handler has its first route only |
| a parameter that a handler reads twice has two reports |
| a report on another package's route is there |
| a route that the framework refuses has no parameters |
| a test gives the program its routes |
| a test that uses a function hides a report |
| a route of a test is the program's |
| a router of a test is the program's |
| the routes of an API have no prefix |
| the prefix of an API is always known |
| the prefix that an application gives its API isn't read |
| a package knows the prefix of its API |
| the routes that a package registers aren't read |
| the bare routes of an application aren't read |
| a router from anywhere is the application's |
| a function's router is its first parameter |
| a function that takes a model.Request has no request |
| a function that a handler calls isn't read |
| a function that may read a parameter reads it |
| a branch always runs |
| a loop always runs |
| a loop with a counter always runs |
| a case always runs |
| a case of a select always runs |
| what comes after a return always runs |
| what comes after an error's return may not run |
| a value that is compared with nothing is needed |
| nothing that is compared with a value is needed |
| a value that is compared with 0 is needed |
| a path that is compared with a dot is needed |
| a value without an error is needed |
| a value whose error has a default is needed |
| a value with a case for nothing is needed |
| a value that cmp.Or is given is needed |
| a value that a variable holds is another |
| a text in a field is needed |
| a variable that gets another value has the text alone |
| a variable whose address is taken has the text alone |
| a function of the application needs what it is given |
| a function writes nothing through a pointer beside the text |
| a function writes through a pointer that the handler is given |
| a conversion of a pointer gets its address |
| what a literal gives goes to no one |
| what a literal gives another function is needed |
| a result of a literal with a name goes to no one |
| a value that is ordered is needed |
| a value that is at least one is needed |
| a variable of the package is read here alone |
| a loop that ends for an error ends the function |
| what is made of an error is needed |
| an error in the branch that leaves for it is one that goes on |
| any operator with an error refuses it |
| a function of the framework may have a value in place of the text |
| a text that is logged is looked at there |
| a text in a path is another |
| a text in a URL is another |
| a text that is formatted is another |
| every function of fmt makes a text |
| no input is bound to a pointer |
| input is bound to a model that is stored |
| a struct that is made for a function is read later |
| a pointer that is not read again gets a value |
| a variable has one name |
| a pointer that a function finds is one of the package |
| an element of a map is made for the function |
| a pointer of a list is made for the function |
| a pointer of the package gets nothing |
| a field whose address is given gets nothing |
| a text in url.Values is read by nobody |
| a function that asks for a kind of error does without the text |
| any answer to a kind of error is a failure |
| the last answer to a kind of error is the only one |
| a response with any status is a failure |
| the results that a literal returns at once hold no error |
| a log line for a kind of error does without the text |
| a failure for one kind of error is one for all |
| the error of another call is that of the text |
| the cases of a switch are no branches |
| a text in the condition of a case is looked at |
| a value that a declaration holds is another |
| a changed request is that of the route |
| any request is that of the route |
| a method has no alias for a receiver |
| a function that many handlers call is changed for one |
| a parameter that is read in two ways is changed in one |
| a text that a function reads is one that its caller needs |
| a function that leaves with nil fails |
| a function that looks at the kind of an error fails |
| an error that another function gets is the caller's |
| what a literal returns is what the function returns |
| a handler without the error of a read needs what it gives |
| a short name is a typo of another one |
| the name of a model has a typo |
| a parameter that no one reads doesn't matter |
| a parameter that the handler reads is meant by another read |
| a read means the parameter of the last route |
| a segment with a field holds an ID |
| a field of a segment isn't what a read means |
| FromRouteBy looks for the ID |
| a model with a route key is found by its ID |
| a name without its ID is another |
| any ID is that of the model |
| a handler's package doesn't tell what its ID is of |
| the model of FromRoute doesn't tell what its parameter is |
| a response that refuses a request hides what comes after |
| a value that is found may be nothing |
| a near name isn't meant |
| a read in the literal of the report has a place |
| a parameter that no route of the handler has has no want |
| a parameter that the handler can do without has a want |
| a handler whose route is in another package has no want |
| what only a test imports moves a middleware |
| a function literal in a test is reported |
| a function that isn't middleware is matched by code |
| a method value of another type is read |
| an argument that is no literal is one |
| a middleware that the program uses is excluded |
| a global stack that is read is kept |
| an exclusion in a test is reported |
| a literal in Replace is fixed as one in Remove |
| options in a test build an application |
| a package with the options is the program for its routes |
| what go test writes is a program for its routes |
| a program without an application is one |
| empty options run routes |
| another module's exclusion is the user's |
| a function in a variable is known |
| a method of an interface is known |
| a package's own function for the stacks is known |
| a function that is assigned is known |
| a method of the global stack reads it |
| an exclusion counts only in its own package |
| a package of Laravel in another module moves nothing |
| web.Fail of a value that isn't found nil is reported |
| a comparison on one of two ways finds nil |
| the other side of a comparison finds nil |
| a comparison of another value finds nil |
| a comparison of two values finds nil |
| web.Fail in a test is reported |
| a day with a day of the week never comes |
| the last day is a day that no month has |
| February never has a day 29 |
| the first day named is the only one |
| only the first month of a range is looked at |
| a month's step is ignored |
| a stepped month stops at its first value |
| a star of months names none |
| a task with a name it can't read never runs |
| a task that may have failed never runs |
| a task whose kind check may fail never runs |
| a field it can't read names no day |
| a parse that panics is a day that never comes |
| a day that never comes is reported at the constructor |
| a method expression of Exec is read from its receiver |
| a method expression of Exec without a program has one |
| any program of Exec is a command line |
| a first word with a path is a program's |
| an interpreter is given any file |
| an interpreter's script is a program's name |
| an option after a word is part of a name |
| a number after a dash is an option |
| any word is an option |
| a dash alone is an option |
| a line with a quote has a fix |
| a variable of the environment is a program |
| a pipe is an argument |
| a pipe with arguments is given to Shell |
| the other arguments are left out of the fix |
| a program of one word is a command line |
| a tool with a command is a program's name |
| a pipe is part of a name |
| an && is part of a name |
| an & makes a command line |
| a variable before a program is an argument |
| a line with a semicolon has a fix |
| a program whose name may hold a space has a fix |
| a tool's command has no fix |
| a program before an option may hold a space |
| a program before a path may hold a space |
| a window shuts no time out |
| a window that crosses midnight is empty |
| a method that takes a time replaces one |
| the same value set again is a replaced one |
| a task of a period may pick a day of the week |
| a task of two kinds of days has an order |
| a replaced time comes before the days |
| HourlyAt has an order with a longer period |
| Weekdays alone is a task of every minute |
| a window says nothing of the minutes |
| a step on another goroutine suspends the run |
| a step without a value on another goroutine suspends the run |
| a sleep on another goroutine suspends the run |
| a sleep until a time on another goroutine suspends the run |
| a wait on another goroutine suspends the run |
| a wait with a timeout on another goroutine suspends the run |
| a read of an inbox on another goroutine suspends the run |
| a read of an inbox with a timeout on another goroutine suspends the run |
| a wait for a task on another goroutine suspends the run |
| a literal in a goroutine runs on it |
| an operation that go starts itself runs in Handle |
| a WaitGroup runs its function in Handle |
| a Handle that goes on with the run leaves an operation |
| a loop never comes back to what is before |
| a loop of Handle runs on another goroutine |
| a deferred operation is reached where it stands |
| a goto goes nowhere |
| any label is a goto's |
| a function that is given the run does nothing with it |
| a type argument hides an operation |
| a task in a list is dropped |
| a task that is dropped may be anywhere |
| an inbox beside another value is held alone |
| an inbox in a variable of before is dropped |
| a dropped task has a variable |
| a call that gives a step its arguments has options |
| a list of options is a call |
| an option of a variable has a name |
| a step with a backoff is tried once |
| a step with a timeout is tried once |
| a step that is tried once suspends the run |
| a wait for a task that is tried once suspends the run |
| a function that Handle calls runs on another goroutine |
| any function starts a goroutine |
| a function in a variable has a name |
| a function in parentheses is no goroutine's |
| a function named Handle is a method |
| any method is a Handle |
| any Handle is a workflow's |
| a Handle that another calls ends the run |
| a test's memo is thrown away |
| any function that a call returns is a memo |
| a function held in a field is a memo's maker |
| OnceFor makes no memo |
| a write before the application starts is a request's |
| a test's write is a request's |
| a function literal serves no request |
| a request of net/http is web's |
| a request under an alias is none |
| a counter of the Config is its own |
| an element of the Config is a copy |
| a Config behind a pointer is a copy |
| the application's Config is a request's own |
| the context's Config is a request's own |
| a call through a variable has a name |
| Before of a flag writes nothing |
| ForGuests of a flag writes nothing |
| a local flag is shared |
| an alias of a flag's type is a variable |
| any call that gives a flag gives a shared one |
| a handler's own application is every request's |
| a parameter that changes is what was given |
| the parameters around a handler are its own |
| a request of a handler that a function gives is another |
| a parameter of any function is what a request shares |
| a field holds an application of its own |
| a package variable holds an application of its own |
| a type is a variable that lasts |
| the context of a request is another's |
| a send before a sleep is once |
| a sleep that a Handle returns is none |
| a wait for no time suspends |
| a wait after an inbox suspends |
| a Handle that may end is read on |
| a sleep of another value is that of the run |
| a deferred send runs once |
| a Handle with a goto is in order |
| a deferred function sends nothing |
| a deferred function that returns is read on |
| an increment that asks for its count runs again |
| a query of a variable has no condition |
| a scope has no condition |
| another query has no condition |
| a column that a workflow is given is another |
| a workflow that sends again has no want |
| a workflow that sends once has a want |
| a method of the cache isn't read |
| a cache that the application made is one for all |
| a value that lasts no time is stored |
| a check of who is signed in is the user |
| a call for some visitors has a key for all |
| a call after a guard has a key for all |
| a value that a variable holds is nobody's |
| the session is nobody's |
| what a function inside returns is the value |
| a value that names its maker is the maker's |
| what a function makes of a user names the maker |
| a variable holds the user itself |
| a value of the user alone names the maker |
| a variable that gets the user later holds it |
| a length says who the user is |
| any method of what lasts gives the request's context |
| a context that is made of an argument is the request's |
| Markup has a style called info |
| a style's own closing tag closes nothing |
| an empty closing tag closes no style |
| an escaped tag is read |
| a tag without an end is read |
| a tag inside a tag is read |
| any tag is meant as a style |
| Markup takes no tag |
| a key may be given twice |
| the attribute that is named is one that Markup knows |
| bg and options are no keys |
| any color is one |
| any option is one |
| an ANSI color is none |
| a short hex color is none |
| a hex color of any length is one |
| a hex color may hold any letter |
| any family is in the palette |
| any shade is in the palette |
| a color without a dash has a shade |
| Line reads markup |
| a </> closes the first tag |
| a tag that is closed stays open |
| a </> alone closes a tag |
| a closing tag of another name opens nothing |
| any closing tag is a tag's own |
| the last tag is reported |
| a tag that Markup knows takes a report back |
| a color for the reader to choose is a mistake |
| a word without a value is one to choose |
| tags around no words are meant as styles |
| a digit between tags is no word |
| the framework's options differ from the analyzer's |
| the fallbacks of two domains are of one |
| the fallbacks of two prefixes are of one |
| the first fallback is unanswered too |
| a second fallback in a test is reported |
| routing.In with values is reported |
| any constraint without arguments is routing.In |
| routing.In in a test is reported |
| a group's function without the router's name is read |
| a redirect outside its group is reported |
| a prefix of a slash is lost |
| a middleware of no one is lost |
| a spread of middleware is lost |
| an empty domain is lost |
| a group that adds nothing is reported |
| a literal in a group's function is read |
| a group's parameter that is set again is followed |
| a variable that is set again is followed |
| an outer router that is set again is followed |
| a router changed in place is followed to a group |
| a route outside its group in a test is reported |
| a route with the group's middleware of its own is reported |
| any middleware of a route's own is the group's |
| a middleware that isn't known is none of the group's |
| a route that is kept gets no middleware of its own |
| a status of 4xx is reported |
| a status of 600 is kept |
| a StatusCode of 0 is reported |
| an error that renders itself is reported |
| a StatusCode of a type that is no error is reported |
| a StatusCode of a package without web is reported |
| a status in a test is reported |
| a redirect isn't told to use web.Redirect |
| a redirect of any status is a 302 |
| a status of 2xx is told to be from 400 to 599 |
| an error of a status of 2xx or 3xx is told what to use |
| a text with a rule such as rule.In is reported |
| a text whose rules aren't known is reported |
| a text of a form with a method of its own is reported |
| a field of a type that reads itself is reported |
| a comparison says nothing of a text |
| a function that a text is given to says nothing of it |
| view.Exists says nothing of a name |
| a hash that a text is written to says nothing of it |
| a hash in a field called Stdout is the output |
| the bytes of a text say nothing of it |
| an error that is only logged checks its text |
| a text that reaches a call only when it is empty is reported |
| a text that ends the function unless it is empty is reported |
| a function that the package calls is a handler |
| a handler that any function is given is the framework's |
| a request that a function may have checked is read |
| the parameters of a checked signature are reported |
| a method of a request that a variable holds reads nothing |
| a query string in a variable is only read by Get |
| an input whose name isn't known is another one |
| a header that a proxy sets is the visitor's |
| a text that isn't the only one of its variable is reported |
| any condition is the one of a fallback |
| a text that is added before a return is used after it |
| a text that a clause adds before it ends the program is used after it |
| a text that a select adds before it panics is used after it |
| a text of one clause of a switch is used in another |
| a query that is the visitor's as a whole is reported |
| a part that isn't known opens no quote |
| a part that isn't known starts no program |
| a folder that isn't known exists |
| a query that is explained is reported |
| an input that is called sql is reported |
| a handler that is called Preview is reported |
| a text that is in a query twice has two reports |
| a raw text in a test is reported |
| a method expression has no receiver among its arguments |
| only Shell reads a line |
| a program that is no shell reads a line |
| a text in quotes is given a ? of its own |
| a ? takes the place of any text |
| an arrow of JSON is a comparison |
| a number is told to be a text of its own |
| a value that may be a number is told to be a text |
| a list isn't told to be given to db.In |
| a part of a list is told to be all of it |
| ExecContext is told to take db.In |
| ExecContext takes a ? on every database |
| Unprepared takes a value |
| a line that needs a shell is told to use Run |
| a line for another shell is told to use Run |
| an option that takes code is told to take a text |
| an option for code behind another one is told to take a text |
| a program that reads code is told to take a text |
| a line that sets a variable is told to use Run |
| a text in the name of a program is told to be an argument |
| StartShell is told to use Run |
| a header is a hole in a page |
| a page that the function changes is reported |
| a page of a function inside the handler is reported |
| a page of another type is reported |
| an email with a View sends its HTML |
| the path of a signed URL is reported |
| a file manager is reported |
| a folder that has to exist leads out |
| a function of raw SQL is missing |
| a hole in a query has no want |
| the fix of a query is a hole |
| the fix of a number compares a text |
| the fix of a line is a hole |
| Many on the last argument is reported |
| a list with indexes is read in order |
| a Many that is false is one |
| the arguments of a command in a test are reported |
| an ActionName without a # is reported |
| an ActionName of a type that is no action is reported |
| an ActionName of the pointer alone names the value |
| an ActionName in a test is reported |
| a comparison with any value of database/sql is one with ErrNoRows |
| an error that may be of another call is one of a query |
| a nil error is one of a query |
| any function is a query |
| model.Delete, which runs hooks, is a query |
| a comparison in a test of ErrNoRows is reported |
| an or with nothing before it but the key is reported |
| the last or of a chain has the report |
| a condition that may add nothing counts |
| an or of a column that is not written is reported |
| an or that names a key is reported |
| an or that uses the parent is reported |
| a value from the parent in a variable is reported |
| a value sent to a channel comes from nowhere |
| a column that is not written in a group is reported |
| a group given to a function is reported |
| OrWhereRaw is no or |
| a condition after an or isn't read |
| a query that other code gets is whole |
| a join leaves other parents' rows |
| a having before an or isn't read |
| a column of a user is no key |
| a value called an ID is no key |
| a loop with a blank error is taken to read it |
| a loop without a second variable is not read |
| the iterators of any package are a query's |
| any value of a query's function is an iterator |
| a loop around a Chunk doesn't read again |
| any method may narrow a paged query |
| a loop that may stop reads each page |
| a return for an error stops a paged loop |
| a page that is given other rows is the query's |
| a write in a function literal is in the loop |
| a paged query with or passes each condition |
| raw SQL of a paged query is a condition |
| an Updating hook changes no paged value |
| a write of any table takes a row out |
| a write of any rows is of one row |
| the ID of any value is a row's |
| text is compared by its case in a paged query |
| a NULL takes a row out of WhereNull |
| an order of another column keeps the ChunkByID fix |
| a field that is set first is written by Update |
| a write with any context is in Chunk's database |
| a context that a paged loop changes is Chunk's |
| a context that a function changes is Chunk's |
| a context of the package is always Chunk's |
| a paged row whose address is given keeps its fields |
| a method with a pointer receiver leaves a paged row as it is |
| a method that is given a copy changes a paged row |
| a page that is given to a function keeps its fields |
| the length of a page changes it |
| a counter of a paged row isn't set |
| a paged row that is given another ID is the page's |
| a later write leaves a paged row outside |
| a later write of a value that is refused puts a row back |
| a later write of another model puts a row back |
| a paged row that is deleted and created again is gone |
| a function value writes nothing in a paged loop |
| a function of the package puts no paged row back |
| a function of the package may always put a paged row back |
| a function of another package puts no paged row back |
| a log may put a paged row back |
| raw SQL puts no paged row back |
| a value that keeps a context puts no paged row back |
| a function that is given away puts no paged row back |
| a send puts no paged row back |
| an iterator in a paged loop puts no row back |
| a call around a paged write runs before it |
| an increment puts no paged row back |
| an increment of any column puts a paged row back |
| two models of one table have two tables |
| a paged row has one name |
| a name that is given another row is the paged one |
| a name whose address is given is the paged row |
| a paged row that is given by its name keeps its fields |
| a paged query with a Select holds each column |
| a job with a DebounceID is reported |
| a job that another embeds is reported |
| a debounced job that embeds a struct is reported |
| a field that JSON leaves out is one that a job stores |
| a debounced job with two fields is reported |
| a field that says who asked is the record |
| a wait of zero debounces |
| a type without Handle is a debounced job |
| a JobOptions that the package calls is read |
| a user's ID is the record |
| a word in capitals is a part of the next |
| the name of a field shows what a job works on |
| a job that writes nothing works on its record |
| a Handle that calls other code works on its record alone |
| a Handle that loads many rows works on one |
| a write of another record is one of the field's |
| a query on another column finds the record |
| a longer query finds the record |
| a field that Handle changes is the record |
| a record that Handle replaces is the field's |
| a job that sets its context again has no user |
| a middleware gives a job no user |
| a Handle that the package calls has no user |
| any context of a job has no user |
| a type with JobOptions is no job |
| a read that is compared with nothing is reported |
| a comparison with a text that isn't empty asks for an empty one |
| the length of a text asks nothing |
| cmp.Or asks nothing |
| a switch asks nothing |
| an ai.Owner is no value of a read |
| an empty layout is reported |
| a layout with a date is reported |
| any Format with a plain layout is reported |

## Missed reports still open

These break no report, since each is a mistake the analyzers don't report. A Missed row of `SITES.md` names one of these, or the issue of the area that plans the check.

| id | missed report |
| --- | --- |
| MR1 | A rule's `Where(embed, v)` with a nil pointer in a variable panics in the framework, as a constant nil does (N12), and isn't reported (`Column.ruleWhere_nil_variable`). |
| MR2 | `Unique[T]()` and `Exists[T]()` without a column take the last part of the validated field's path as the column, and panic when the model has no such column (`model/rule.go:333`). The path comes from the form at Validate time, but its last part is a key of a `validation.Rules` literal or a JSON name of the struct being validated, so the common case is in the source. No analyzer reads it. |
| MR3 | A has_one or has_many default foreign key that the related model lacks is read only by Relate and CreateRelated, so modeltag reports only a `foreign_key=` the tag names. |
| MR4 | FindMorph, Has, and Load of a morph_to relationship panic when `laravel.Options.Morphs` lists no model that implements the interface, or two with one morph name (`model/morph.go:92`, `:97`). `HasWhere` with a type argument that Morphs doesn't list panics in the same way (`model/morph.go:164`). The framework reads Morphs at run time, but it is a composite literal in the application's `laravel.Options` in the common case, so it is in the source, as the tables that `internal/model/tables` reads across packages are. No analyzer reads it. |
| MR5 | Factory's Create on a join row panics in writeSchema's words (`model/write.go:245-252`, from `model.Create`), and no analyzer reports it: Factory's Create isn't a call the analyzers check (`Factory.create_guard_needed`). |
| MR6 | HasWith whose local key is a `driver.Valuer` type reaches AttachWith when `Value` returns nil for the zero value, as `sql.NullString`'s does, and isn't reported, since the analyzer doesn't run `Value` (`Factory.valuer_silent`, `relation/cover_keys.go:88`). A `Value` with type parameters is taken for one too, though such a key is never null, and an `OptionalValue` with them for the framework's, so a wrong value for an embedded struct isn't reported. |
| MR7 | For, Has, HasOne, and HasWith whose relationship's model has a Problem panic on it, past the checks the analyzer makes or as Relate reads it, and aren't reported (`Factory.complete` needs the model read, `relation/cover_keys.go:112-113`). A through relationship whose first relationship is morph_to panics on the interface's Problem, and isn't reported (`Factory.through_morphTo`). |
| MR8 | AttachTo and AttachWith whose relationship's model has a Problem panic on it in `joinOf` (`model/attach.go:589`), past the checks the analyzer makes, once Create has inserted M with a key that isn't zero, and aren't reported (`relation/cover_keys.go:114-115`, P20). |
| MR10 | A key whose type can't fill the field it is copied to: `Associate` sets the foreign key to the parent's key (`model/associate.go:56`) or a morph_to relationship's type and key columns (`model/morph.go:275`), and Relate's `relater` sets the related model's foreign key and morph type (`model/write.go:230`, `:234`). Whether `assign` takes the value follows from the two fields' types, and no analyzer compares them. |
| MR11 | `Cursor` on a Builder of a type that holds a join row returns an error (`model/clauses.go:229`), which follows from the type. No analyzer checks `Cursor`. |
| MR12 | A `db.Values` value of a type that can't fill its column's field: a `crypt.Encrypted` or `db.JSON` column in a write (`model/wrap.go:55`), and a column of a model with a `Creating` hook in `FirstOrCreate` or `UpdateOrCreate` (`model/hooks.go:86`). The analyzers check the columns of `db.Values`, not the values' types, except for an embed (E15). |
| MR13 | A command that the application doesn't register fails `Check` with `the application has no command named` (`schedule/task.go:279`). The analyzer takes the registry as holding it, since the commands are registered elsewhere (T14). #11 plans the check (APP-18), so the site's row in `SITES.md` names #11. |
| MR14 | The functions that need a model that exists return an error for one whose ID is zero, in `requireID`'s words (`model/write.go:811`): `Save` and `Update` (`write.go:281`, `:322`), `CreateRelated` and `CreateManyRelated` on their parent (`write.go:174`), the join table writes on their model (`attach.go:585`), and the `Attach`, `AttachMissing`, `Detach`, and `UpdateJoinRow` families on a related model given in place of a key (`attach.go:415`). For such a key that is a nil pointer to the related model, those families return `needs a persisted %s, got nil` (`model/attach.go:405`). A model written as a composite literal without its ID, as in `model.Save(ctx, &User{Name: "a"})`, shows the zero ID in the source, as `(*Role)(nil)` shows the nil, and no analyzer reports either. A model read from a query or a variable has an ID only at run time (I2, P20). |
| MR15 | `Relate` and `CreateRelated` return an error when the parent's local key is null (`model/write.go:215`), which happens only for a nil pointer or interface (P12). A parent written as a composite literal that leaves such a key field out shows the nil in the source, and no analyzer reports it. |
| MR16 | URL generation passes the field that a route parameter names, as `{post:slug}` does, to `model.RouteKey` (`urls/urls.go:373`), which returns `has no %s column` when the model lacks that column (`model/route.go:115`). The route pattern and the model are in the source. No analyzer reads them, and #7 plans `FromRoute`'s column check, which panics at `model/model.go:472`, not this one. |
| MR17 | `model.KeyField`'s errors (`model/reflected.go:19`, `:22`, `:25`) reach the user through the queue's `queue:"model"` fields, which #12 plans, and through search's `declare` for a model that `laravel.Options.Searchable` lists (`search/tags.go:24`). `searchmodel` is silent on a model whose key it can't find (SE8). |
| MR18 | An aggregate (`Sum`, `Avg`, `Min`, `Max`, `CountDistinct`) of a table-qualified column, such as `posts.votes`, that a union (`db/read.go:947`), or a distinct or grouped query (`db/read.go:963`), doesn't select or group by returns an error. The select list, the union, the distinct, and the groups are in the query's chain, and the column is most often a constant, but no analyzer reads `db` query chains. |
| MR19 | `CursorPaginate` or `ChunkByID` with a row type that scans as one value, such as `int64`, `time.Time`, or a `sql.Scanner`, on a query that doesn't read exactly one column returns an error (`db/scan.go:737`). The row type is a type argument, and the select list is in the query's chain, but no analyzer checks these calls of `db`. |
| MR20 | A struct with a `crypt.Encrypted` field that has no `json:"-"` tag fails every JSON encode with `crypt/encrypted.go:88`'s words, which `Encrypted.MarshalJSON` always returns, once a value of it reaches a JSON boundary such as `web.JSON`, `cache.Put`, or a job. The failure follows from the struct type. No analyzer checks the types that reach a JSON boundary, and #15's planned walker stays silent on a type with a `MarshalJSON` method. |
| MR21 | `rule.Field` or a comparison rule given a pointer to a zero-sized field that shares its address and type with another zero-sized JSON field of the `validation.For` target, such as two exported `struct{}` fields in a row, panics as ambiguous (`validation/for.go:378`). Which fields share an address follows from the struct type. `validationrule` leaves every pointer to a field without a size alone (K15). |
| MR22 | Constants given to `crypt` decide its errors: `crypt.ParseCipher` of a name that isn't a supported cipher (`crypt/crypt.go:82`); `crypt.New` of an empty key, a key that isn't valid base64 or has the wrong length, or a previous key that isn't valid (`crypt.go:140`, `:212`, `:218`, `:177`), as APP_KEY and APP_PREVIOUS_KEYS in an Env literal are too (MR29); and a payload given to `Decrypt` or `Encrypted.Decrypt` that isn't a payload, whose MAC matches no key, that doesn't decrypt, or whose value isn't the JSON of T (`crypt.go:131`, `:134`, `:137`, `crypt/encrypted.go:71`). A payload is read at run time in the common case. No analyzer reads `crypt` calls, and no issue plans it. |
| MR23 | A `hash.Hasher` whose `Rounds` is a constant below 4 or above 31 fails every `Make` (`hash/hash.go:149`, `:153`), as a `factory.Faker` with such a `Hasher` panics in `Password` (`factory/faker.go:568`), and `Options.Config` or `Options.Configure` can set `Hashing.Rounds` to one, which BCRYPT_ROUNDS can't, since `config/hashing.go:25` rejects it. `Make` of a constant password longer than 72 bytes returns `hash.ErrTooLong`, whose words its `Error` method gives (`hash/hash.go:59`). No analyzer reads them. #9 lists the faker's case as not planned (R-10). |
| MR24 | `cache.Use` with a constant name that the application has no store for panics with the root package's words (`cache/context.go:35`, from `laravel/caches.go:72`, `:79`, `:96`, `:118`), and the same errors come from CACHE_STORE in an Env literal (MR29). `cache.NewFailoverStore()` with no stores panics (`cache/failover.go:45`). No analyzer reads them, and #3 lists both as not planned. |
| MR25 | `date.Parse` of a constant that isn't a date written as 2026-10-05 returns an error (`date/civil.go:41`), and `pagination.ParseCursor` of a constant that isn't a cursor returns one (`pagination/cursor.go:36`). `Cursor.String` panics on a `pagination.Cursor` literal whose `Values` holds a value that JSON can't encode, such as a `time.Duration` or a func (`pagination/cursor.go:129`). The text and the values are read at run time in the common case. No analyzer reads them, and #3 lists a constant `date.Parse` as not planned. |
| MR26 | Values written as constants decide `db`'s errors: `db.In` of an empty slice literal (`db/expand.go:24`); `db.Rows` of a literal with a nil row, a map row without a column it names, or a row whose embedded pointer is nil (`expand.go:119`, `:128`, `:141`); and `db.ParseDirection` of a constant other than asc or desc, whose `DirectionError` words its `Error` method gives (`db/query.go:1305`). No analyzer reads these calls of `db`, and #10 lists data-dependent failures as not planned (R-4, R-11, R-16, R-17). |
| MR27 | A database URL written as a constant, in a `db.Config` literal given to `db.Open` or `db.CreateDatabase`, or as DATABASE_URL, DB_WRITE_URL, or DB_READ_HOSTS in an Env literal (MR29), decides the errors for a URL that isn't one, a scheme that no driver in `Options.Drivers` opens, a read host without a URL to take the rest from, a URL that names no database to create, a dialect `CreateDatabase` doesn't create, and an in-memory SQLite database that can't be dumped (`db/db.go:359`, `:371`, `:377`, `:550`, `db/replicas.go:28`, `:51`, `:62`, `db/migrate.go:408`, `:412`, `:422`, `db/schema_dump.go:152`, `:253`, `:323`), and the root package wraps them for a named connection (`laravel/laravel.go:927`). No analyzer reads URLs, and #10 lists URL errors as not planned (R-8). |
| MR335 | A dispatch of a job that stops the boot when it is listed, for a method other than `Handle` or for its options (J12), isn't reported. It fails each time, as MR228 says of a type that the application doesn't know, or as the boot does. The list has the report, when J13 reads it. |
| MR336 | A list of jobs or workflows isn't read when it is given with `...`, as in `app.Jobs(jobs.All...)`, when `append` or `slices.Concat` makes it, or when its own package assigns the variable or an element after it starts (J13). When another package does, as in `jobs.All = []any{...}` in an `init` of `bootstrap`, or a function that is given the list changes it, as `copy` does, the reports are those of the list that the variable starts as, and may be wrong. |
| MR337 | A listener whose job is a pointer or an interface isn't reported when it stops the boot (J13): `laravel.ListenQueued` lists a nil one. |
| MR338 | A name that a run reaches twice isn't reported when a statement between the two may leave, though the run fails when it gets to the second, nor when the two are in two functions, such as a helper that is called twice, in two blocks, or beside `&&` (J15). A call of `os.Exit` or `runtime.Goexit` isn't seen as leaving. |
| MR339 | Nor is one in a loop with a counter, as in `for i := 0; i < 3; i++`, over a map, over a variable, or without an end (J14). |
| MR340 | Nor is one whose name isn't a constant, as in two waits for `Decision(w.ID)`, or whose run isn't in a variable, as in `w.run.Do("send", f)`, or the reads of two inboxes of one token that are kept in variables (J14). |
| MR341 | A `JobName` with another signature than the framework's, as MR268 says of a `WorkflowName`. |
| MR407 | A `JobOptions`, a `DebounceID`, or a `WorkflowOptions` with another signature isn't reported (J20, J21) when another package than the job's declares it, when its package calls it, also for the framework's sake (a call from another package isn't seen, and the report stays), or when its options are of a type of the application's own, as in `type Options queue.Options`, or are no options at all, as in `JobOptions() int`. Nor is a `JobOptions` of a workflow, or a `WorkflowOptions` of a job, which have the right signature on the wrong type. |
| MR408 | A callback without the method that its place calls isn't reported (J22, J23) when its type isn't known at the call, as one of an interface, when its pointer has the method with another signature, or when only its pointer has any method of a callback, as with a `func (*Failed) Catch` and a `Failed{}`. Such a type stops the boot when it is listed so. |
| MR409 | A sleep without a name or a `NewToken` while a task is outstanding isn't reported (J24, J25) in a function that `Handle` calls, in a workflow that is generic or whose name isn't a constant, for a task in a slice, a field, a variable from before, or a `var` declaration, for one that a loop starts, or when only one of two branches waits. Nor is a sleep with `workflow.Named("")`, or a deferred one. A `Handle` that a type of another package embeds has a report with the name of its own type. |
| MR369 | A job that releases itself in its last try isn't reported (`queue/worker.go:159`) when its tries aren't known to be one (J17): when `JobOptions` computes them, returns a variable, or is another package's, or when the job is dispatched and listed only in packages other than its own, such as in a `jobs.All` that lists `actions.RegisterDevice{}`. One with two tries or more, which may still ask too often, isn't certain to fail. |
| MR370 | Nor is a release through a function or a variable, such as `return j.wait()` or `err = queue.Release(d)`, one of `Handle` in a job with middleware, though most middleware passes it on, or one of a middleware that isn't the first, is another package's or a method, or is in a list that `Middleware` doesn't return as a literal (J17). |
| MR371 | Nor is an error that the worker takes as a release: a `*rate.TooManyAttemptsError`, or another with the status 429 and a `Retry-After` (`queue/attempt.go:268`). A job with a single try that returns what `rate.Attempt` gives fails after the wait. The code returns any other error in the same way, so it doesn't show that the job is meant to run again. |
| MR372 | A job, a callback, or a workflow in a form that the application doesn't know isn't reported (J18, J19) when its type is generic or of a function, when only its pointer has a `JobName` or a `WorkflowName`, or when no package that gives an application its list sees both: the dispatch is in the package `main`, or the list is made by `append`, or assigned. |
| MR373 | Nor is one of a test, and one that a value of an interface type holds, as MR229 says of every check of a job. |
| MR374 | A program with two applications, one of which knows a value and the other the pointer, has a wrong report when a package with the list of the first imports a dispatch for the second, and doesn't import the list of the second (J19). |
| MR28 | A dialect-only feature on a connection whose URL is a constant naming another dialect (MR27) fails: a JSON contains check on SQLite (`db/json.go:272`), a set, vector, full-text, spatial, or vector index column or index (`db/schema_blueprint.go:331`, `:350`, `:467`, `:479`, `:491`), changing a column to a generated one on PostgreSQL (`db/schema_grammar.go:228`), user-defined types off PostgreSQL (`db/schema_inspect.go:132`), full-text search and its modes (`db/search.go:123`, `:156`), vectors (`db/vector.go:249`), and a returning clause on MySQL or MariaDB (`db/write.go:716`). No analyzer reads the dialect, and #10 lists dialect-only features as not planned (R-1). |
| MR29 | Configuration written as constants decides the errors that the configuration's readers record and that the root package returns for it at startup: an Env built from a constant map, by `config.NewEnv`, `Env.With`, `laraveltest.Env`, or as `Options.Env`, and the fields set on `Options.Config` or in `Options.Configure`. They cover a required variable that is unset (`config/env.go:185`), Laravel Cloud's JSON variables (`config/filesystems.go:188`, `config/queue.go:170`), the MEILISEARCH_ variables (`config/search.go:109`, `:114`, `:118`), a missing encrypter for an encrypted column (`db/values.go:159`), a pool too small for the migration lock (`db/migrate.go:361`), and the root package's errors for broadcast connections, cache, feature, session, and workflow stores, database connections, log channels, mailers, the failover mailer's order, and a mailer without its key (`mail/mail.go:172`, `:180`, `:544`, `mail/transport.go:69`), mail disks, queue connections and queued listeners, and Reverb (`laravel/broadcasting.go`, `caches.go`, `laravel.go`, `listen.go`, `log.go`, `mailers.go`, `queues.go`, `reverb.go`, `workflows.go`, `queue_commands.go`, `schedule_commands.go`). No analyzer reads configuration. #11 plans only a value that a parser rejects (APP-34, `config/env.go:245`), and lists the values of DB_CONNECTION, SESSION_DRIVER, CACHE_STORE, and LOG_CHANNEL, an empty connection URL, and literal log channels as not planned. |
| MR30 | Command-line arguments given as constants to `App.Call` decide the errors of the root package's commands for them: a bad option value or a missing or unexpected argument (`laravel/command.go:163`, `:459`, `:488`, `:676`, `:727`, `:732`, `:744`, `:751`, `:765`, `:767`, `laravel/builtin.go:127`, `:129`, `laravel/queue_commands.go:82`, `laravel/workflows.go:86`, `:96`), arguments that a command's own `Run` rejects with `console.Usagef`, whose words `laravel/command.go:197` prints with the usage (`laravel/migrate.go:284`, `laravel/queue_commands.go:422`, `:424`, `laravel/workflows.go:326`, `:332`, `:334`), a name that `make:command`, `make:job`, or `make:migration` rejects (`laravel/make_command.go:48`, `:53`, `laravel/make_job.go:116`, `:124`, `:128`, `laravel/migrate.go:517`, `:520`), a name that isn't a language's, given to `lang:publish` (`laravel/lang_publish.go:53`), a connection, seeder, view namespace, or view the application doesn't have (`laravel/migrate.go:321`, `:324`, `laravel/queue_commands.go:202`, `:331`, `:432`, `laravel/seed.go:140`, `:143`, `laravel/vendor_publish.go:41`, `:67`), a command that the configuration doesn't support (`laravel/queue_commands.go:357`, `:478`, `laravel/reverb.go:57`, `:61`, `laravel/schedule_commands.go:366`), and `key:generate` without `--force` once a key is set (`laravel/builtin.go:432`). The real command line isn't in the source. No analyzer reads `App.Call`. #11 plans an unknown command name (APP-35) and arguments declared in an order that makes `laravel/command.go:765` or `:767` fail (APP-31), #10 plans the seeder names of `CallSeeder` and `App.Seed` (DATA-14), not `db:seed`'s, and #11 lists the `make:*` and `vendor:publish` name rules as not planned. |
| MR31 | `laravel.Options` and a package's `Register` written as constants decide startup errors that no issue plans: a package's social provider name that another package took (`laravel/package.go:409`), and two packages with one services type, or one package that registers a type twice (`package.go:454`, `:456`), a nil given to `Registrar.Packages` (`package.go:138`), an AI provider or driver that has no name, is nil, or takes the name of another package's (`package.go:364`, `:366`, `:368`, `:383`, `:385`, `:387`), and a nil registrar given to `laravel.Builder`, which panics (`package.go:168`). `package.go:746` wraps these with the rest of a package's problems. No analyzer reads them. #11 lists two packages with one services type as not planned and plans a nil entry only in `Options.Packages` (APP-33), and #6 covers only a missing `User` (AUTH-10, AUTH-11) and a reserved provider name (AUTH-11). |
| MR32 | `validation` panics on nil values that a constant gives: a `FieldRules` type of the user's own whose field reference is a nil interface (`validation/for.go:367`), `rule.Field` or a comparison rule given a typed nil pointer such as `(*string)(nil)` (`for.go:371`), and a validated composite literal whose embedded interface or pointer that defines `Rules` is nil (`validation/structs.go:310`, `:385`). Pointers and values are nil at run time in the common case. No analyzer reads a nil there. #5 plans only a typed nil target of `For` and `Validate` (VALIDATION-22), and lists nil embeds as not planned. |
| MR33 | `Unique().Alphanumeric(n)` and `Unique().Number(min, max)` panic once one faker has given out nearly every value (`factory/faker.go:672`, `:697`). With constant bounds and a constant `Count` that asks for more values than the bounds hold, the panic follows from the source. No analyzer reads it, and #9 lists it as not planned (R-9). |
| MR34 | A function that infers the relationship because the call names none, such as `model.Related[Post](&user)`, `model.Attach(ctx, &post, &tag)`, or `Factory.Has`, panics when no relationship of the model fits the types, or more than one does (`model/relation.go:1118`, `:1122`). The candidates follow from the two types. The analyzers don't mirror the inference and stay silent on a call without a name, except when it writes a join table with keys that aren't models (E24). |
| MR35 | `AttachWith` and `AttachMissingWith` return an error when two keys of the links map are the same related row (`model/attach.go:433`), as two `Role` literals with one ID are, or `1` and `"1"` in a `map[any]db.Values`. The map is a composite literal in the common case, but the IDs of its models are most often read at run time. No analyzer reads the keys. |
| MR36 | `FirstOrCreate` and `UpdateOrCreate` with empty attributes (`model/write.go:628`), and `db`'s `UpdateOrInsert` with empty attributes and no condition (`db/write.go:538`), return an error. An empty `db.Values{}` or a nil in the call decides it. No analyzer counts the attributes, and #10 doesn't list `UpdateOrInsert`. |
| MR37 | A command with an `Isolation` method fails when the method returns a negative `ExpiresAfter` (`laravel/command.go:243`), and stops the application from booting when its `Flags` method declares `isolated`, which Laravel adds (`laravel/command.go:559`). Both are most often constants in the command's methods. No analyzer reads them. #11's APP-7 plans the reserved option names of `laravel/command.go:556`, which don't include `isolated`. |
| MR38 | `Env.String`, `Env.Bool`, and `Env.Int` panic when given more than one fallback (`config/env.go:175`), which follows from the number of arguments. No analyzer checks them, and #11 doesn't list them. |
| MR39 | `laravel.OnFinish` and `laravel.OnFinishFor` panic when given a nil callback (`internal/scope/finish.go:80`), which a constant nil decides. No analyzer checks that. `appcontext` reports only their ctx without the application. |
| MR40 | The faker's `DateBetween` panics when start is after end (`factory/faker.go:402`). `date.Date` is a struct with exported fields, so two literals such as `date.Date{Year: 2026, Month: 2, Day: 1}` decide it. No analyzer reads it, and #9 leaves it out, as if its arguments were `time.Time` values. |
| MR41 | A fake given a context that belongs to no test client panics (`internal/fake/fake.go:110`): the client of `broadcasttest.New`, `eventtest.New`, `httpclienttest.New`, `mailtest.New`, `notificationtest.New`, `processtest.New`, `queuetest.New`, `slacktest.New`, `smstest.New`, `workflowtest.New`, and `workflowtest.Start` is any value with a `Context` method, so `mailtest.New(t)` with a `*testing.T` compiles and always panics. The argument's type decides it. No analyzer reads it, and #14 leaves the fakes out. |
| MR42 | A tick that `laravel.New` rejects in a list, or with options, that aren't literals where it gets them isn't reported: ticks in a variable or from `append`, options in a variable or given to another function, such as `laraveltest.New`, and `o.Ticks = []laravel.Tick{...}` (T30). Neither is a name that two lists share (T27), the ticks that an index leaves out, nor a `Run` that is a nil variable or conversion (T25). |
| MR43 | `task.Map` and `task.Each` given a limit below 1 that isn't a constant, or called through a variable, and `task.First` given a slice that is nil or an empty literal, panic and aren't reported (T33). `task.Timeout` with a constant limit of zero or less gives its function a context that has already ended, so it returns `TimeoutError`'s words (`task/task.go:314`) unless the function returns first without reading the context. No analyzer reads its limit, and #13 doesn't list it. |
| MR44 | `head.Merge`, `head.ErrorPage`, `head.Render`, and `head.Tags` panic when given `context.Background()` or another context that isn't a request's (`head/head.go:337`). #8 leaves it to #14, which doesn't list `head`. A `head.Schema` whose type encodes as JSON that isn't an object, such as a slice type, fails the render (`head/render.go:423`), which follows from the type, and #8 doesn't list it. No analyzer reads either. |
| MR45 | Constants given to `httpclient` decide errors that #3's INFRA-5 doesn't list: a header's value with a control character (`httpclient/client.go:213`), an attachment's name with one (`httpclient/body.go:142`), a method given to `Send` or `Stream` that isn't an HTTP token (`httpclient/send.go:211`), a URL that doesn't parse or has no host (`httpclient/url.go:33`, `:39`), and a URL parameter that is empty, `.`, or `..` (`:80`). A URL whose port is over 65535, such as `http://localhost:80000`, parses, and then no connection to it can be made, so each request fails (`httpclient/response.go:106`). `Response.JSON` and the `*JSON` functions fail for each answer when T is a type that no JSON decodes into, such as a channel (`httpclient/response.go:175`). A test's fake that prevents stray requests, and has no answer for a constant URL, fails the request (`httpclient/client.go:123`). No analyzer reads them. |
| MR46 | `session.FileStore`'s `Read` and `Write` return an error for a constant ID that `session.ValidID` rejects (`session/store.go:274`). The framework gives them only IDs that it made or checked. No analyzer reads it, and no issue plans it. |
| MR47 | Disks written as constants, in `Options.Config` or `Options.Configure`, through an Env literal (MR29), or given to `Disk.Build`, decide the errors of `storage`: an S3 or Laravel Cloud disk without its bucket, endpoint, or keys (`storage/s3.go:79`, `:119`), an endpoint or a URL that isn't HTTP (`:106`), a bucket's name that can't be in a host name (`:82`), two disks with one mount (`storage/storage.go:113`), a default disk that isn't configured (`:124`), a read-through disk that reaches itself or names a disk that isn't there (`:140`, `:144`, `:235`), and a nil disk or a pointer to one (`:187`). `:120`, `:151`, and `:238` wrap them. No analyzer reads configuration. #3's INFRA-8 plans only a local disk's mount and root. |
| MR48 | Constants given to a disk's methods decide errors that #3's INFRA-1 and INFRA-7 don't list: a name that no disk has (`storage/storage.go:210`), a negative limit of `GetWithLimit`, which every file is over (`:51`, `:307`), a content type that isn't a header's value (`:558`, `:581`), a file copied or moved onto itself (`storage/transfer.go:74`), a seek before the start of an S3 file (`storage/s3.go:365`), and an S3 URL's lifetime under a second or over a week (`:649`). `URL`, `TemporaryURL`, and `Path` fail on a disk that the configuration makes private, without a mount, or not local (`storage/storage.go:490`, `:496`, `:622`, `:641`), and the disk's name is most often a constant. No analyzer reads them, and #3 lists an unknown disk, an S3 lifetime, and a copy onto itself as not planned. |
| MR49 | Constants given to `urls` decide errors that #7 doesn't list: a path that doesn't parse, or whose own query doesn't parse or holds `signature` or `expires` (`urls/signed.go:86`, `:90`, `:93`), and models given without names that match no parameter of the route, or the same one twice (`urls/urls.go:290`, `:293`), or a domain parameter that isn't one host label (`:482`), all with a route table that is in the source. `Verify` of a `url.URL` literal without its signature, or with a wrong one, returns `ErrInvalidSignature` (`urls/signed.go:22`), though a URL to verify comes from a request in the common case. No analyzer reads them. |
| MR50 | Constants given to `web` decide errors that #8 doesn't plan: `Request.JSONInto` given a value that isn't a pointer, or a T that no JSON decodes into, which answers each body with a 400 (`web/body.go:121`), a redirect to a location with a line break (`web/response.go:387`), an event's name or ID with one (`web/stream.go:374`, `:378`), a `JSONStream`'s key that isn't valid UTF-8 (`:83`), a cookie over 4,096 bytes (`web/request.go:713`), and a view rendered by a `Kernel` literal without `Views` (`web/view.go:302`). No analyzer reads them, and #8 lists large cookies and line breaks in locations and event names as not planned. |
| MR51 | `Request.Session` panics on a route without the `StartSession` middleware (`web/request.go:584`). The routes and their middleware are in the source, across packages. No analyzer reads them. #7 lists it as not planned, and #6's AUTH-2 plans only `auth.Session`, which gives words of its own. |
| MR52 | A `Username` that names no column, and that the analyzer can't see reach a login: `auth.Session`'s, which panics when `Options.Users` has no provider for the user type (U6), and `auth.ModelUsers`'s in a variable, in a function's result, in a provider that wraps `auth.Users`, or assigned after the literal (U2, U3). #6 plans to read Session's when `Options.Users` is visible, and a missing `email` column. |
| MR53 | Constants given to `auth` decide failures that #6 doesn't plan: `auth.Via` and `RequestGuard.Or` given a nil function (`auth/middleware.go:97`, `:117`), and `auth.User`, `Check`, and the functions that read the user given `context.Background()` (`auth/auth.go:164`, `:173`), where #6 reads only the guards that the program installs. The routes and their middleware, across packages, decide the others: `Attempt`, `Login`, `Logout`, and `UpdatePassword` on a route that `auth.Via` authenticates (`auth/guard.go:723`), which #6 lists as not planned, and `OrSession` on a route without `auth.Session`, or with one of another user type (`auth/guard.go:130`, `:136`). |
| MR54 | Constants given to `mail` decide errors that #4 and #15 don't plan: a mailer's name that the application doesn't have, given to `mail.Use` (`mail/mail.go:300`), which #4 lists as not planned; a view's name that no file provides (`mail/mail.go:511`); a line break in a subject, a name, a header, or an attachment's file name (`mail/message.go:211`); an attachment on a disk that isn't configured (`mail/attachment.go:255`), or read without a mailer (`:184`, which `:195` wraps); `AttachData` given a literal over 25 MiB (`:322`); and a `mail.New` whose Options leave out the views, the disks, or the queue that an email needs (`mail/mail.go:495`, `mail/attachment.go:251`, `mail/queue.go:121`). A `TransportOption` type that encodes but doesn't decode, such as one with a field of an interface type, fails `Email.Option` (`mail/email.go:87`), and #15 plans only its encoding. |
| MR60 | `Factory.For` and `Factory.Recycle` given a model whose ID is zero for a reason outside the call, such as `u := models.User{}` before `For(u)`, or a slice literal given to Recycle that holds a zero model or an ID, panic and aren't reported (P21, P23). |
| MR61 | `Factory.Recycle` given a factory does nothing, though its message says that it takes "a model or a factory": `modelValue` takes the `*Factory` as a struct without an ID, and `pick` never finds it (`factory/factory.go:323`, `:604`). No analyzer reports it. |
| MR70 | A value of `rule.After` and the like that the framework panics on, and the analyzer leaves alone (K30): a zero or invalid date, a zero time, or a nil pointer in a variable, such as `rule.After(f.StartsOn)` for `&f.StartsOn`, or written in another way, such as `*new(time.Time)`; a `date.Date` literal with a part that isn't a constant; one in an interface, such as `any("2026-01-01")`; one whose type is, or is made of, a type parameter; and a call through a variable. |
| MR71 | A rule whose own `Validate` method is called, outside `validation.For`, panics whatever its arguments: `rule.Each(...)` and `rule.When(...)` (`validation/rule/rule.go:218`, `:238`), and a rule given a field pointer, such as `rule.Same(&f.Email)` (`:96`). A custom rule that wraps one does this. No analyzer reads it, and #5 lists it as not planned. |
| MR72 | `rule.Regex` and `rule.NotRegex` given a pattern that doesn't compile and isn't a constant, such as one in a variable that is never assigned again, or called through a variable, panic and aren't reported (K2). |
| MR73 | A form with a misplaced `validation.Sometimes` that the framework panics on, and the analyzer leaves alone: one given to `(validation.Validator).Validate` in an `Input`, or in an interface, a type parameter, or the results of a call; one of a Sometimes whose type argument reflection prints in a way the analyzer can't tell, such as a type declared in a function; and one given to `validation.Validate` past a struct that the analyzer doubts and the framework accepts, such as one that embeds an interface with a `Rules` method (K7 to K9). |
| MR75 | A `rule.Each` on a field without items that the framework panics on, and the analyzer leaves alone: one that isn't written in the call, such as one in a variable or in a list given with `...`; one of a field pointer that isn't written with the form's variable, or of a form that isn't a variable, or is in an interface; one in the `Fields` of a `validation.Input`; one called through a variable; one of a form whose type is generic or declared in a generic function; one of a field that an embedded pointer leads to, or may lead back to (K15); and one of a field without a size that shares its address with no other (K10 to K13). |
| MR76 | A field pointer that the framework refuses, and the analyzer leaves alone: one that isn't written as `&x.A.B` in the call, such as one in a variable, to an element of a list or an array (`&f.Tags[0]`), or with a `*`; one of another variable whose type allows it to be a part of the form or to hold it, such as `&other.Title` where `other` or the form is a pointer and both are one type; one past a pointer field whose struct is of the type of an earlier pointer field's, or of a struct in the form; one to a part of the form that such a field may lead to; one to a hidden part of a form that is itself a part of a variable, as in `validation.For(&x.Form, ...)`; one to a place that a struct past an embedded pointer of the form may hold, also one whose path has path syntax, as `validation/for.go:382` says once such a pointer isn't nil; one of a type whose text isn't known; and those in the calls that K13 leaves out, such as the `Fields` of a `validation.Input` (K14 to K16). |
| MR80 | An operator that the builder refuses isn't reported when it isn't a constant, or in a call through a variable or an interface (Q4). In a `model.Builder` method that checks a name it isn't either when the name isn't a constant, when T is a type parameter or an instance such as `Box[int]`, or when the column may be of a table whose name isn't known (Q2). |
| MR83 | A value that `WhereIn`, `WhereNotIn`, `FindMany`, or `db.In` refuses as a list isn't reported when its type is an interface, a type parameter, or one whose text isn't known (Q7), or in a call that Q2 and Q4 leave out: of a `model.Builder` whose column isn't known to pass, of `model.FindMany` with a T that the analyzer doesn't read, or through a variable or an interface. |
| MR84 | A destination that the framework panics on isn't reported when its type is an interface, a type parameter, or, where the words name it, one whose text isn't known (Q13), when it is a nil pointer, as a `*[]User` variable that nothing sets, when it is a nil given to a write that returns rows (Q11), when it is in a slice given to `SelectSets` that isn't a literal in the call, or in a call through a variable or an interface (Q4). |
| MR90 | A route's path that the analyzer reads as fine, or doesn't read, stops the boot and isn't reported when: `http.ServeMux` refuses it in its own words (`routing/table.go:234`), such as one with a dot segment, `/a/../b`, or a `Handle` pattern whose text before the space isn't a method, such as `/a /b`, or a method given to `Match` that isn't one; the mistake is in a prefix in a variable or around a `Group`, or needs that prefix, as a parameter in both does (R3, R6); or the method is called through a variable, an interface, or a method expression (R9). #7 plans the paths of `Resource` and `Singleton`. |
| MR91 | Constants given to `broadcast` decide errors that #4 and #15 don't plan: a connection's name that the application doesn't have, given to `broadcast.Via` (`broadcast/broadcast.go:508`), and a payload with an `__inertia` field beside Inertia props (`:555`), both of which #4 lists as not planned; Inertia props that aren't a JSON object (`:545`); a `broadcast.Reverb` literal without its ID, key, secret, or a URL that is an origin (`broadcast/connection.go:53`, `:56`, `:60`), as REVERB_ variables in an Env literal are too (MR29); and `Broadcaster.Authorize` on a connection that isn't Reverb's (`:614`), for a presence channel without a member (`:620`), with a member whose `Info` can't encode (`:627`), or with a socket ID of the wrong form (`broadcast/socket.go:63`). So does a name given to `Channel.UnmarshalText` (`:145`). |
| MR92 | A `feature.Definition`, which `feature.Find` or a list of flags gives, has no scope or value type that the compiler checks. A scope of another type than the flag's, given to `Features.ValueOf`, `Scoped.ValueOf`, or `Scoped.Set` (`feature/features.go:98`, `:114`, `:476`), and a constant value that doesn't fit the flag's, given to `Scoped.Set` (`feature/check.go:206`), return an error. No analyzer reads them, and #11 doesn't list them. |
| MR93 | A route without `inertia.Middleware` fails `inertia.Render` and panics in `inertia.Share` and the other functions that change the page (`inertia/inertia.go:104`, `:115`). The routes and their middleware are in the source, across packages, and #7 lists the check as not planned. A prop of a type that can't encode as JSON and isn't a function, such as a channel, fails the render (`inertia/page.go:156`, `:168`), and `inertiapage` reports only the functions. A live prop whose event's `BroadcastOn` returns no channels fails it too (`inertia/props.go:184`), and #8 leaves it out. |
| MR94 | The functions of a view, such as `date`, `round`, and `groupBy`, fail the render when they are given the wrong number or type of arguments, or a field or a feature that isn't there, and those that need the request panic without one (`view/auth.go`, `feature.go`, `format.go`, `lists.go`, `markup.go`, `view.go:232`, and, for `__` and `transChoice`, `internal/translations/replace.go:16`, `:20`, `:119`). A template gives the arguments, from its own text and from the data that Go gives the view. A Go program can also call the functions that `view.Funcs` returns. #7 and #8 leave templates to a linter of their own. |
| MR95 | A `middleware.StartSession` that can't keep a session fails every request through it: one without a `Store` when the session driver isn't `cookie` (`middleware/session.go:109`), one that runs outside `EncryptCookies` when it is (`:111`), and one whose cookie `EncryptCookies.Except` lists (`:113`). The middleware are in the source, in the closure that `laravel.Options.Middleware` holds, and the driver and the cookie's name may be constants of the configuration. #7 plans only the order of `ValidateCSRFToken` and `StartSession` (ROUTES-19), and #8 lists the errors of the session's driver and cookie as not planned. |
| MR96 | A changed copy that nothing uses isn't reported when a variable holds it, as in `admin := route.Prefix("/admin")` followed by `_ = admin`, or in a declaration `var _ = route.Prefix("/admin")`; when the call is through a variable or an interface (R12). |
| MR97 | A mistake that the framework panics on, or returns an error for, isn't reported when its words name a type declared in a generic function or in a method of a generic type, whatever the area, or a type declared in any function as the type argument of an instance (G4). A model declared in a generic function isn't read at all (B14). |
| MR98 | A `Rules` method that the framework panics on, and the analyzer leaves alone: one of a form that K8 leaves out, such as one in a `validation.Input`; the form's own, in a call that gives a list of rules which turns out to be empty (K20); one in a form that `web.Request` may refuse for another reason, and doesn't, such as a form whose embedded pointer to a struct with an `Authorize` method isn't nil (K19); one past a struct that K7 doubts; and one whose words name a type whose text isn't known (G4). #5 plans the `Rules` methods of embedded types that the framework has other words for, such as an embedded interface's. |
| MR99 | `lang.Get` and `lang.Choice` panic when the arguments after the text aren't pairs of a placeholder's name and its value (`lang/lang.go:70`, `:103`, from `internal/translations/replace.go:16`, `:20`), as in `lang.Get(ctx, "Hi, :name!", "name")`. The number of arguments and the type of each name decide it. No analyzer reads calls of `lang`, and no issue plans it. |
| MR100 | Translation files written as constants, such as an `fstest.MapFS` literal given to `laravel.Options.Translations` (`laravel/views.go:69`) or `Registrar.Translations`, stop the boot when one isn't valid (`internal/translations/files.go:46`, `:75`, `:104`, `:112`, `:118`, `:122`) or when there are none (`files.go:51`), as does a nil given to `Registrar.Translations` (`laravel/package.go:294`). The files are most often JSON files that `go:embed` reads. No analyzer reads them, and no issue plans it. |
| MR101 | A text given to `WhereVectorSimilarTo` or `OrderByVectorDistance`, or to `db.Embed` for a write, fails the query when the connection has no embedder (`db/vector.go:40`), and one that `db.Open` returns has none until `WithEmbedder` gives it one. The calls are in the source. No analyzer follows a connection to where it was opened, and no issue plans it. |
| MR102 | A value that `WhereVectorSimilarTo` or `OrderByVectorDistance` refuses as an embedding isn't reported when its type is an interface, a type parameter, or one whose text isn't known (Q16), or in a call that Q2 and Q4 leave out: of a `model.Builder` whose column isn't a constant, through a variable, or with one call of several results. |
| MR103 | Parameters of a named route's URL that the framework refuses aren't reported when its words, or whether it refuses them, depend on the route, or when its words hold a value that the call doesn't show (R15), such as `urls.Route(r, "comments.show", 1, 2)`, whose error is `the parameter name 1 isn't a string` for a route of one parameter or none, and `can't match int to a route parameter; name the parameters explicitly` for one of several. #7 plans the route table, which would tell. The functions that hand their parameters to those of R14 aren't read either: `auth.RedirectIntendedRoute` (`auth/middleware.go:221`); `workflow.Through`, whose parameters `ResumeURL` and `WebhookURL` give to the functions of signed URLs with the run's token added (`workflow/url.go:53`, `:117-122`); the `route` function of a template (`view/view.go:123`); and, in tests, `Route`, `SignedRoute`, `TemporarySignedRoute`, and `GetRoute` of `laraveltest`'s `Client` (`laraveltest/urls.go`), and `AssertRedirectToRoute` and `AssertRedirectToSignedRoute` of `webtest`'s `Response` (`webtest/response.go:462`, `:477`, `:519`). |
| MR113 | An update or delete that the framework refuses for its query's clauses, or for its subquery, isn't reported when the query's calls aren't all in one expression from `db.Table` or `db.TableSub` (Q21), such as `q.OrderBy("id").Delete(ctx)` with `q` in a variable, or when `When` or `Scope` is among them. |
| MR114 | An `Update`, `UpdateReturning`, or `UpdateReturningInto` on such a query isn't reported when its values are in a variable, or each is of an interface type or may be absent (Q20). |
| MR115 | An update or delete of a `model.Builder` with joins, groups, an order, or a limit returns the same error, since `Update`, `Increment`, `Decrement`, and `Delete` end in those of its `db.Query` (`model/query.go:829`, `:853`). No analyzer reads the builder's chain, whose methods are many more than `db.Query`'s, and an update first panics on a wrong column. No issue plans it. |
| MR116 | A clause whose arguments decide it isn't seen when they aren't written in the call (Q18): `Offset(n)`, `GroupBy(columns...)`, and `InOrderOf("status", values...)`. Neither is the offset that `ForPage(3, 10).WithoutLimit()` leaves, whose arguments are constants. |
| MR117 | A write to a query that `db.TableSub` started isn't reported when the alias isn't a constant (Q19), or when the method is another one that `writable` refuses: `Insert`, `InsertOrIgnore`, `InsertGetID`, `InsertUsing`, `InsertReturning`, `InsertReturningInto`, `Upsert`, `UpsertSet`, `Truncate`, and `UpdateOrInsert`. `UpdateOrInsert` also returns Q18's error for a query with clauses, but only when it finds a row to update. |
| MR123 | A database rule that fails for every value of its field, and the analyzer leaves alone: one that isn't written in the call, such as one in a variable, also with a method called on it; one of a field or a form that MR75 leaves out; one on a field whose type has a method called `Value` that doesn't make it a `driver.Valuer`, such as one of the pointer alone; one on an interface that always holds a list; one on a `uintptr`; and one on a type whose text isn't known (K22 to K25). |
| MR133 | A default that the framework refuses isn't reported when the column's name isn't known (Q25): it isn't a constant, the column is in a variable, as in `c := table.String("status")` followed by `c.Default(draft)`, or comes from another function, or `ID` adds it. |
| MR134 | Neither is one whose type is an interface, a type parameter, or one whose text isn't known (Q23). |
| MR135 | Neither is a `db.Expr` with arguments that aren't all written in a call of `db.Raw` (Q24): one in a variable or a literal, what `db.In`, `db.Rows`, or `db.Excluded` returns, `db.Raw(sql, args...)`, and a `db.Raw` with an argument that is, or may be, a `db.Expr`. One that holds an error, as `db.Raw("?", db.In([]int{}))` does, gets no error from the framework: the default has no SQL. |
| MR136 | Neither is a default of a `Set` or `Vector` column (Q25). On the databases that have the column, the framework refuses it in the same words. |
| MR143 | Two routes with one name, or that `http.ServeMux` can't hold together, aren't reported when the analyzer doesn't know that both are registered on one router (R16): one is in an `if`, a loop, or a literal that isn't a `Group`'s, or comes after a statement that may return; they are in two functions, such as the routes for web and for the API, or a package's; a part of one isn't a constant, or its value is used, as that of a route kept in a variable (R17); or the router is in a struct's field, or in a variable that `var admin = route.Prefix("/admin")` declares, whose value isn't read. |
| MR144 | The routes of `Resource` and `Singleton` aren't compared with the others, such as `route.Resource("photos", ...)` beside a route named `photos.index`. #7 plans their paths. |
| MR145 | A fallback that the framework rejects beside another isn't reported, such as those of the prefixes `/{a}/b` and `/c/{d}`, whose patterns conflict (`routing/table.go:159-173`). |
| MR146 | A conflict that only a router without a prefix has isn't reported (R18): `route.Any("/", home)` beside `route.Get("/{path...}", page)` stops the boot in the routes for web, and is fine in those for the API. |
| MR153 | A rule of K26 or K27 that the analyzer leaves alone: one that isn't written in the call, such as one in a variable; one of a field or a form that MR75 leaves out; an upload rule on an interface that always holds a list, on a list with a method called `ContentType` that is no `validation.File`, or on a type whose text isn't known; and an upload rule on a field that is no list and never an upload, such as a `string`, or on the `*web.Upload` of a form given to `validation.Validate` or `QueryInto`. |
| MR163 | A wrong entry of a migration list isn't reported when the list isn't one that Q28 reads, such as one built with `append` or one that a function of its package loops over, when the entry is in a variable, when its name isn't a constant, or when its `Run` is a variable that holds nil. Neither is a name that a Laravel package's list shares with the application's (`laravel/laravel.go:695`). |
| MR164 | A migration file that never runs isn't reported when Q29 leaves it alone: its file declares an exported name or method; its function is a method or a variable; another file, such as a helper's caller, uses anything in it; an entry of the list can't be read; a build constraint leaves a file out of the package, the migration's own included; or the package has no `All`. `migrate:status` warns of it. |
| MR173 | A `rule.DateFormat` that accepts no date isn't reported when a layout isn't a constant, when it is given none, and when the call is through a variable (K32). Neither is a layout without a part of a date beside one that has some, as in `rule.DateFormat("Y-m-d", "2006-01-02")`, nor one of which Go reads only a part, such as `Y-m-d 15:04`. |
| MR174 | A pattern of `rule.Regex` or `rule.NotRegex` that no text matches isn't reported when it isn't a constant, or when that depends on the characters around a place, such as `a\bb`, or `(?m)/^a$/`, or on a class without a character, such as `[^\s\S]`, which is a way to write a pattern that is meant to match nothing (K33). A pattern with the delimiters of PHP that matches a text with them, such as `/[a-z]+/`, isn't reported either. |
| MR183 | A `Where` on a parameter that the route lacks isn't reported when the name is one that a parameter can have and the function is given its router (R21), as most routes functions are: `route.Get("/users/{user}", show).Where("id", routing.Number)` is wrong in an application without an `{id}` in a prefix or a domain, and the function can't tell. This is most of the mistakes of this kind. A literal given straight to `(*laravel.Registrar).Web` or `Bare` is such a function too, though its router adds no parameter (`laravel/router.go:31-52`). |
| MR184 | Neither is one on a router that the function makes when the walk of R16 doesn't follow the route or the router: the route is in an `if`, a loop, or a literal that isn't a `Group`'s, or its value is used; the router is in a struct's field or a `var` declaration; or a part of either isn't a constant. |
| MR185 | A `Where` whose name isn't a constant, or on a route in a variable, as in `added.Where("{id}", routing.Number)`, isn't reported (R21), nor is a `routing.Matches` whose pattern isn't a constant, or that is called through a variable (R24). |
| MR193 | A query with the context of an outer transaction, inside a nested one, isn't reported in the framework's words (`db/serial.go:79`). `dbtransaction` reports it in txbypass's (Q31), which name the context to use. |
| MR278 | A query isn't reported when its request and the transaction's have two contexts, one made from the other before the transaction: `made := r.WithContext(context.WithValue(r.Context(), k, v))`, used in `db.Transaction(r, ...)`, or `r` in `db.Transaction(made, ...)`. It runs outside the transaction (Q31). txbypass doesn't read what a function makes of a context, so a change belongs there. |
| MR194 | A size rule that fails for every value, and the analyzer leaves alone (K35, K36): one that isn't written in the call, such as one in a variable; one of a field or a form that MR75 leaves out; a comparison whose other field isn't known; one on an interface that always holds such a value, on a type with a method called `ContentType` that is no `validation.File`, on a type that a request can't bind, or on one whose text isn't known; one that compares an upload with a number, a text, or a list; and one on a struct that reads no text, in a form that only `validation.Validate` is given. |
| MR195 | A size rule on a type with one size, such as `rule.Max(10)` on a `uuid.UUID`, whose 16 bytes it counts, or on an array, isn't reported when no value can pass it. |
| MR200 | A date rule that fails for every value of its field, and the analyzer leaves alone: one that isn't written in the call, such as one in a variable; one of a field or a form that MR75 leaves out; one on, or compared with, an interface that never holds such a date; one compared with a field that isn't known, such as one whose pointer is in a variable; and one on a type whose text isn't known (K40 to K44). |
| MR201 | A date rule on text whose other rules allow only the other kind of date isn't reported, such as `rule.DateTime` beside `rule.Date`, or `rule.After(&f.StartsAt)` with a `time.Time` beside `rule.Date`, both of which refuse every text. Neither is `rule.Timezone` on a field that isn't text, which reads no date (`validation/rule/date.go:31`). |
| MR600 | A text or list rule that fails for every value, and the analyzer leaves alone (K48, K49): one that isn't written in the call; `rule.Alpha` and the like on a number, though some fail for every number; `rule.UUID`, `rule.IP`, and `rule.MACAddress` on a type that writes no text; `rule.JSON` on a list; and a list rule on a struct in a form that only `validation.Validate` is given. |
| MR601 | A comparison of a field with itself isn't reported when a pointer isn't written in the call, nor `rule.AfterOrEqual` and the like on text, which then only reads a date (K50). |
| MR602 | Arguments that no value passes aren't reported when they aren't constants, nor a `rule.Password` chain that starts at a variable or is given to `laravel.Options` (K51). |
| MR603 | A rule's unseen `Implicit` isn't reported on a rule that is given as an interface, or in a list given as `rules...`, nor on one whose `Bail` has a pointer receiver too, and an unseen `Bail` never is (K52). |
| MR206 | Two fields of one JSON name, or a name with a dot, aren't reported in a form where the framework may panic in other words first (K7, K19): one that embeds a type with a `Rules` method that it may not reach, which no analyzer reports. A name with a dot isn't reported either in one that embeds a pointer or an interface with an `Authorize` method, when that may be nil (W12). |
| MR207 | `Bind` and `BindInto` don't look for two fields of one JSON name. They leave both without a value, and say nothing. No analyzer reports the call. |
| MR212 | A destination that the framework panics on, and `webform` leaves alone (W2): one in an interface or of a type parameter's type, a pointer in a variable that is nil, and one among the results of a call that gives all the arguments. |
| MR213 | An `Authorize` method that the framework panics on, and `webform` leaves alone (W5): one of a form that K8 leaves out, such as one in an interface; one of a form with a type parameter; and one whose words name a type whose text isn't known (G4). |
| MR214 | A form that embeds a `validation.Sometimes` of a struct with an `Authorize` method, tagged `json:"-"`, is accepted, and the method never runs: `checkAuthorizeSchema` looks into the `Sometimes` (`web/validate.go:242`), and `authorizeStruct` doesn't (`web/validate.go:181`). No analyzer reports it. |
| MR220 | A field that input can't bind to, or its `transform` tag, that the framework panics on, and `webform` leaves alone (W8): one of a form that K8 leaves out, such as one in an interface; one of a form that holds a type parameter, at which the walk for a misplaced Sometimes stops, or a map whose keys are of one, also when each type that can take its place is a string; and one whose words name a type whose text isn't known (G4), such as a form declared in a generic function. |
| MR221 | Two fields of one JSON name hide each other, so `Bind` takes a form in which input can't bind to them, and leaves both without a value (MR207). |
| MR222 | A report that a route is missing a parameter (R25, R29) is wrong for a call that only another application runs, when that one has a route of the same name that needs less, and the package that reports can't see it. Three programs are like that. Two applications of one module share a package with the call, and each has its routes in a package of its own. The function of R26's shape is given a router with a prefix of names by another package, a call in or below its package names a route of the site by a name that is also one of the function's, and no call there tells of the prefix (R30): none names one of the function's routes with it, or one does that isn't certain or whose name isn't a constant, in a program that also gives a router a prefix that isn't a constant. Or a function of the shape is one that no application is given. Nothing in the packages that the analyzer sees tells these apart. |
| MR223 | A call that leaves out a parameter that its route needs isn't reported when the route is one that R26 doesn't count: one of a function of another shape, such as `func(*routing.Router)`, that another function calls, one of a function that a package that the analyzer sees calls or uses as a value, as in `options.Routes.Web = routes.Web`, one of a `Resource` or a `Singleton`, and one whose name or path isn't a constant, or that isn't certain to be registered. Nor is it when neither the call's package nor the route's imports the other, as with the packages of two features, or when the call is in a test that doesn't import the route. |
| MR224 | Nor is it when the parameters are ones that R27 doesn't read: one value alone, models without names, a slice, and a `urls.Params` in a variable. |
| MR225 | An optional parameter that is given when one before it isn't, as in `urls.Route(r, "archive", "month", 5)` for `/archive/{year?}/{month?}`, fails with `"month" is given, but "year" before it isn't` (`urls/urls.go:452`), and isn't reported. #7 plans it. |
| MR228 | A dispatch of a type that the application doesn't know (`queue/queue.go:652`), or of a callback (`:607`). `queuejob` reports the type when it can't run, in words of its own (J1). It doesn't report a type that can run and isn't in `laravel.Options.Jobs` in either form, which #12 lists as not planned. One that is there in the other form is J18's. |
| MR229 | A job that `queuejob` doesn't read (J2, J3): one in a variable of an interface type, in a list in a variable, such as `jobs.All`, which J13 reads only for what stops the boot, or in one that `append` gives, in one that is assigned to a field, as in `opts.Jobs = []any{...}`, or in a `laravel.Options` literal without its type, as in `[]*laravel.Options{{...}}`, in `queue.Config.Jobs`, among the results of a call, nil, one given to a schedule that isn't a parameter, and one that a test runs with `queuetest.Attempt`, `laraveltest`'s `Client.Attempt`, or `(*queue.Queue).Attempt`. Nor does it report a chain or a batch given to `queue.Dispatch`, which knows no such job. |
| MR230 | Other methods with a pointer receiver that the framework never calls on a value: a `UniqueID` or a `DebounceID` that the options don't ask for (J5), the `JobName` and the `JobOptions` of a callback, and the `ShouldQueue` of a queued listener's job (`laravel/listen.go:153`), without which every event is queued. |
| MR231 | Constants in the configuration of a queue decide these errors: a connection that isn't configured, as `Config.Default` (`queue/queue.go:176`) or in `OnConnection` and the like (`queue/queue.go:207`, `:346`, `:552`, `:569`, `queue/worker.go:74`), a database connection of a `queue:"model"` tag that isn't there (`queue/models.go:169`, `:172`), and a batch on an application without a database (`queue/batch.go:311`), or that keeps no failed jobs (`:400`). #12 lists the names of connections as not planned. |
| MR232 | `Options` that a `JobOptions` method returns, and that the framework refuses: a negative `UniqueFor` (`queue/job.go:196`), and one that is both unique and debounced (`:199`) where J12 doesn't read it: in a package other than the list's, in anything but a literal with constants, or in a job that is only dispatched. Both are new in v0.5.0, and #12, which plans the like for `MaxWait`, doesn't list them. |
| MR233 | `AttemptOf` panics outside a job's run (`queue/attempt.go:131`), as with `context.Background()`, and `AddToBatch` and `CancelBatch` in a job that isn't in a batch (`:176`, `:186`), which a dispatch of such a job outside a batch decides. #12 and #14 list the first as not planned, and #12 the others. |
| MR238 | A `Set` without values, a `Vector` of less than one dimension, a `FullText` or a `SpatialIndex` without columns, and a `Fixed` or a `Change` of a `Set` or `Vector` column aren't reported (Q32, Q34). They fail on every database, but on some in other words (MR28). |
| MR239 | A call that a blueprint refuses isn't reported when a name in its words isn't known (Q32 to Q35): the column's, as MR133 says, an index's table, or a foreign key's table, columns, or `Name`. A foreign key with a constant `Name` still needs the others. |
| MR240 | Neither is an `Enum` or an index whose values or columns are a slice given with `...`, also when it is always empty (Q32, Q34). |
| MR241 | Neither is an index, a foreign key, or a `Change` in `Create` outside a function written in the call of `Create` or `Alter` (Q33): in a function given by name or called with the blueprint, in a closure other than `After`'s, on the blueprint under another name, such as a variable, a struct that embeds it, or the outer parameter inside `After`'s function, and in a function that assigns its blueprint. |
| MR242 | Neither is a foreign key without a table whose value is kept, such as in a variable, also when nothing completes it, nor one in a `defer`, as in `defer table.Foreign("user_id")`, which drops the key, nor one whose `References` gives an empty table (Q35). |
| MR244 | A form that embeds a pointer or an interface with an `Authorize` method, and has a method of its own with a pointer receiver, isn't reported (W12). The method may set the pointer, and the analyzer doesn't read what it does. When it doesn't set it, the framework panics on each request that it lets through. |
| MR245 | Such a form in a variable, or in a literal with any value, isn't reported in `ValidateInto`, `ValidateIntoBag`, and `QueryInto`, also when nothing sets the pointer, as in `var form StorePost`, `r.ValidateInto(&form)` (W12). |
| MR254 | Background work that uses a context around it, not a request, isn't reported (O5), also in a job, whose context ends when `Handle` returns (`queue/worker.go:440`). |
| MR256 | Neither is a cache, a queue, a mailer, or an event given the request in background work (O4), nor a function of the standard library but `http.NewRequestWithContext` (O12), such as `(*sql.DB).QueryContext`. |
| MR257 | Neither is work that is a declared function, or in a variable with a second use (O11), nor a use of the request through an interface, a function in a variable, or a context derived from it, such as that of `log.With(r, ...)` (O3, O5). |
| MR258 | Neither is a read of the request's body or uploads in background work, which are gone when the handler returns. |
| MR287 | A transaction's context isn't reported in work that may run while the transaction is open (O7): that of `r.Background` or of `laravel.Background(r, ...)`, which starts at once, and that of `cache.Flexible` in the transaction. It fails when it is slower than the commit. |
| MR288 | Nor is it in a query that isn't written in the call, such as one in a variable or one that a function of the application gives, which may have a connection from `On` (O7). |
| MR289 | Nor is it in an HTTP request, a cache, a queue, or a mailer in work after the commit. When a request opened the transaction, that fails only when it is slower than the response. |
| MR290 | Nor is it in a function of `AfterResponse` that background work registers in its own transaction, or in one of `laravel.OnFinish` whose context isn't that of the work, since either may run in the transaction (O9). |
| MR291 | Nor is that of a transaction that a function of the application opens, as `withTx(r, func(ctx context.Context) error { ... })`, or of one that `Begin` starts. |
| MR292 | A request in a function of `AfterResponse` isn't reported where O4 and MR256 say so of background work, nor in one that is a declared function, as in `r.AfterResponse(done)` (O8, O11). |
| MR390 | One mistake has two reports, one of each analyzer: `ctx := r.Context()` in the function of a transaction that `r` opens, with `ctx` used only in a function of `AfterResponse` (O6). So has a context with a `defer cancel()` that is made of `r` there, as with `context.WithTimeout(r, time.Minute)` (O10). `dbtransaction` reads the call where it stands, and tells to use the transaction's context, which is over in that function. Only the report of `backgroundctx` names the cause. A change belongs in txbypass. |
| MR391 | A query with the context of an ended transaction isn't reported in a function that is a prop by itself, as `inertia.Props{"count": func(ctx context.Context) (int, error) { ... }}`, or in a field of a `web.EventStream` or a `web.JSONStream`, though both run after the handler (O9). |
| MR397 | Nor is an iterator that keeps the context, as `web.StreamJSON(model.Query[Order]().LazyByID(tx, 500))` in the function of a transaction, though each of its queries fails while the response is sent. |
| MR398 | A context that its function cancels isn't reported when the `defer` isn't the next statement or calls `cancel` in a function literal, when `signal.NotifyContext` or a function of the application gives it, when it is used through another variable or `log.With`, or when `cancel()` is called without a `defer` (O10). |
| MR399 | A request of `net/http` isn't reported when another function sends it, when it is sent in another way than `Do` of an `*http.Client`, or in a package that imports none of the framework and none that needs a live context (O12). |
| MR400 | The request in a function of `laravel.OnFinish` isn't reported, though a query with it fails there with `context canceled` for most routes: a route with a timeout gives its handler a request of its own, and cancels it as the handler answers, unless with a stream (`web/web.go:181`), before the kernel runs these functions (`web/kernel.go:212`). Each route has a timeout by default (`routing/limits.go:83`), and `Timeout(0)` takes it away. The function's own context is live. The package of the handler can't tell which it is. The route, or a router above it, has the timeout, and is mostly in a package that imports the handler's. The response may come from any function, which may make a stream. The routes that `routetable` joins with a handler (R33) could give the timeout of some, and not the kind of the response. |
| MR427 | A dropped `lang.WithLocale(ctx, "es")` is reported by `builderresult` (R11). Of the texts of `lang`, only a placeholder is checked while a name that is given fills nothing (LC1): a `lang.Get(r, "Welcome, :name!")` with no name at all shows `:name`, and has no report, since code may fill the text afterwards. |
| MR428 | Keys and values given to `(*web.Kernel).Report` aren't reported when they are wrong. It adds pairs of its own after them (`web/error.go:424-426`), so a key without a value takes the next key as its value. |
| MR429 | A wrong pair after an argument whose type isn't known isn't reported, such as `log.With(ctx, key, id, "plan")` with an `any` called `key`, nor is one in a slice, as in `log.With(ctx, pairs...)` (M19). |
| MR430 | An `Once` or an `OnceFor` that calls itself with the same key panics at its first call, with a clear text (`internal/scope/once.go:71`). No analyzer reports it. |
| MR431 | A `Register` of a package that appends to its receiver adds everything twice when `laravel.Migrations` runs it before `laravel.New` (`laravel/laravel.go:942`, `:475`), which only `laraveltest.RefreshDatabase` does. No analyzer reports it. |
| MR432 | A `PreferredLocale` of a recipient with another signature than `() string` isn't reported, though `lang` never calls it (`internal/translations/replace.go:124`), and the email is in the sender's language unless other code chooses one. The method may have a purpose of its own: a middleware, a notification, or an email may give it to `lang.WithLocale`, and a view may read it, as in `<html lang="{{.User.PreferredLocale}}">`. A view is an `html/template` file that `laravel.Options.Views` names (`laravel.go:137`), and calls a method with any parameters by its name. So not even package `main`, which has the calls of all Go code below it, can tell that nothing calls the method. |
| MR480 | A lifetime that isn't positive panics at the first call (`cache/lock.go:16`, `:156`), and a restored lock that is acquired fails on every run (`:55`). Both are seen at once, so `cachelock` leaves them to #3. |
| MR481 | A lock that is released inside a transaction, as one taken with its `tx` is, is free before the commit, so another may read the rows as they were (`docs/cache.md:378`). It isn't reported: on SQLite the lock joins the transaction (`cache/database.go:249`), and the database is configuration. |
| MR483 | A lock in a field, one that a function gets, or one in two variables isn't followed (SD9, SD10). |
| MR484 | A `Delay` whose mailer, notifier, or texter is in a variable isn't reported when that sends (Z20). |
| MR485 | An action is reported wrongly when only another package than those that import the options lists it, as a `main` that appends to what `bootstrap.Options` returns does, or when no message with its button is ever sent, as in a second application that imports the package only for a plain message (Z21). The events page says so. |
| MR486 | An action whose `ActionName` has a `#` isn't reported when the method does more than return a constant (Z24), though each click on it does nothing. |
| MR520 | A duration without a unit isn't reported in a variable, in the result of a function, as that of a command's `LongRunning`, or in a function of another package that hands it to the framework (SD8). |
| MR521 | A duration that is given to the standard library, such as `time.Sleep(60)`, or to a field of the application's own isn't reported. |
| MR522 | Nor is one that is assigned to an element of a list, as in `o.Backoff[0] = 10`, that a literal without the names of its fields has, that a function in a variable is given, or in a typed constant of another package (SD8). |
| MR523 | A `laravel.Tick` whose `Jitter` isn't below its `Every` has the report of `schedule`, and one of `durationunit` for each of the two that has no unit. Both are true: with the units, the order of the two may still be wrong. |
| MR266 | A start of a type that the application doesn't know (`workflow/workflow.go:277`), when the type can run (J8): one that isn't in `laravel.Options.Workflows` in either form, which #12 lists as not planned. One that is there in the other form is J18's. |
| MR267 | A workflow that the `workflow` analyzer doesn't read (J9, J10): one in a variable of an interface type, in a list in a variable, such as `workflows.All`, which J13 reads only for what stops the boot, or given with `...`, in one that is assigned to a field, as in `opts.Workflows = []any{...}`, or in a `laravel.Options` literal without its type, as in `[]*laravel.Options{{...}}`, in `workflow.Config.Workflows`, among the results of a call, of a type with a type parameter, a nil given to a start, and one that a test runs with `workflowtest.Start` or saves with `(*workflow.Workflows).Save`. |
| MR268 | A `WorkflowName` with another signature than the framework's, with either receiver. The framework never calls it, and says nothing. |
| MR269 | Constants decide two errors of workflows that #12 lists as not planned: a queue connection that isn't configured, in `workflow.OnConnection` (`workflow/start.go:281`), and a name that is no status, in `workflow.ParseStatus` (`workflow/workflow.go:79`). |
| MR270 | A run that reads one inbox more than 1,000 times fails (`workflow/run.go:824`). A loop with a constant count may do it, and #12 doesn't list it. |
| MR260 | A read of the logged-in user as a type that a guard can log in, on a route whose guard logs in another type (`auth/auth.go:76`, `web/request.go:606`), or that has no guard (`auth/auth.go:164`, `web/request.go:601`), such as `r.User[models.Admin]()` or `r.User[*models.User]()` beside `auth.Session[models.User]`. #6 plans both, since they need the guards of the whole program. `authuser` reports only the types that no guard can log in, in words of its own (U8). |
| MR261 | A read as a type that no guard can log in, and that `authuser` can't see (U11): one in a generic function, by its type parameter, one of a type whose text isn't known, and an ability in an interface, such as one that a view gives to `can`. Nor does it read `middleware.RequireFeature`, which without `For` takes the logged-in user as the scope of its flag, and panics when that is another type (`middleware/feature.go:96`, `:103`). #7 plans the check of a scope that is no pointer. |
| MR262 | A listener for an event of a type that no guard can log in, such as `auth.LoggedIn[models.Team]`. The guards never dispatch it, so the listener runs only when the application dispatches the event itself. |
| MR272 | A prop function that Laravel doesn't call fails the render (`inertia/page.go:156`, `:168`), and `inertiapage` reports it in words of its own (W14), but only where W15 reads it. It misses one in a map in a variable, in `props["total"] = count`, in a literal given to another function, such as a helper of the application, in a value of an interface type, in a `Share` of another package or one kept in a variable, and in a page that embeds a pointer. |
| MR273 | A field of a page with `omitzero` or `omitempty` isn't read, also when the literal given to `inertia.RenderPage` sets it to such a function, or to any value under the name `head` (W15). |
| MR274 | A prop called `head` in any of the places of MR272 isn't reported (`inertia/inertia.go:268`), nor one whose name isn't a constant (W16). |
| MR275 | A title template without one `%s` isn't reported in `head.Config`, in a route's `WithHead`, in a middleware, or in `head.Render` (W17). Each page that has no template of its own fails there, but the source of one package doesn't show whether any page is such. |
| MR276 | Nor is one merged before `web.View`, whose template may not call `head`, or in a head that is kept in a variable, or before a call that is given the request (W17). |
| MR250 | Nor is one of a function whose panic has one name or another, by its other arguments or its type: `workflow.ResumeURL`, `workflow.WebhookURL`, and most functions of `model`, such as `model.Create`, which panics as `db.Transaction` when the model has a `Creating` method. Nor is one that may do nothing instead, such as `model.InsertMany`, which returns first for an empty slice (X2). |
| MR251 | A context without the application isn't seen in a variable that is assigned again, though each value has none, as in `ctx, cancel := context.WithTimeout(ctx, d)` after `ctx := context.Background()`, in one that is declared without a value, in a parameter, or in the result of a function, such as `auth.WithUser(context.Background(), u)` (X4). |
| MR252 | The context of a `testing.TB` isn't reported, though it has no application when the test is a plain `*testing.T`, as in a helper `func setUp(t testing.TB)` that calls `config.From(t.Context())` (X4). |
| MR281 | A receiver without an application isn't followed through each method (X6). `LockForUpdate`, `SharedLock`, `SkipLocked`, and `NoWait` of a model's query change the name in the panic to `db.Writer`. `WithCount` and the like, and `Has`, `WhereRelation`, and the like, whose code the walk doesn't read to its end, may change it or the connection. `Union` changes what `Value` and `Pluck` read. `When` and `Scope` run a function of the application, which may call `On`. `model.Related` isn't followed either, since a scope of the relationship may. |
| MR282 | A method that gives an iterator, such as `Chunk`, `LazyByID`, and `Cursor` of a query, isn't reported (X6): the panic comes when the loop starts, and the call alone does nothing. |
| MR283 | Nor is a method that may return first, or whose panic has one name or another (X6): `Update` of a model's query, which returns for no values, `Find` of one, which returns for a key that it can't parse, and `Upsert` of `db.Table`, which returns for no rows. |
| MR284 | A receiver without an application isn't seen in a parameter, a field, the result of a function of the application, a variable that is assigned again or that another package may assign, or a method expression (X7). Nor is one that the application makes itself, such as `new(mail.Mailer)`, one of `cache.Use(name)` whose name isn't a constant, or a lock of `RestoreLock`, whose methods do less for an empty owner. |
| MR285 | A function that `laravel.Once` or `laravel.OnceFor` returned isn't seen in an exported variable of a package, where most are, or in one of another package (X8): any package may assign it. |
| MR286 | In a transaction, a query that is given the context that opened it, such as `ctx := context.Background()` outside the callback, has a report of `appcontext` and one of `dbtransaction`. `db.Transaction` has one too, and panics first. The callback's context settles the query's. The words of `appcontext`, which are the framework's, name the request, with which the query would run outside the transaction, and `dbtransaction` reports that. |
| MR293 | A message that the framework can't deliver isn't reported (Z2) in a list that is a variable, in the result of a function, such as a helper that builds the messages, in a variable that the method gives to a function or reads, as in `len(messages.Channels)`, after a named result's bare `return`, or in an email of an interface type. Nor is one in messages that the method returns only with an error in a variable, as in `return messages, err`, also when the error is nil, an email that a branch later in the source replaces, though it is sent when that branch doesn't run, or one that is returned early and then replaced. |
| MR294 | Neither is one for a notifiable of an interface type or of a type parameter (Z1), such as a `Notification[any]` sent to a `*models.User` without an address. The send names the type, and the analyzer doesn't read it. |
| MR295 | A message of any other type that no channel sends isn't reported (Z3), such as a `mail.Message` or a `string` in `Channels`, or a type of the application's own. The application may list a channel for it, most often in another package. |
| MR296 | A route of the wrong type isn't reported (Z4) in `routes["mail"] = "ops@example.com"`, under a name that isn't a constant, in an interface, or on a channel of the application's own. |
| MR297 | A notifier, a texter, or a bot that a program makes or calls itself has errors that #4 doesn't plan: a `notification.New` without a mailer (`notification/mail.go:21`), with two channels of one name or message type in `Channels`, or with a zero `Channel` (`notification/notification.go:132`, `:134`, `:136`), one or an `sms.New` without a queue (`notification/queue.go:99`, `sms/sms.go:316`), and `Deliver` or `Run` given a name that isn't registered, or data that doesn't decode (`notification/queue.go:87`, `sms/sms.go:335`, `:339`, `slack/action.go:190`, `:205`). |
| MR298 | Constants given to `sms` decide errors that #4 doesn't plan: a sender's name that the application doesn't have (`sms/sms.go:249`), which #4 lists as not planned, a control character in `From` (`sms/channel.go:50`), a text that isn't UTF-8, which can't be queued (`sms/sms.go:320`), and an endpoint of Telnyx's that is no URL, which no request reaches (`sms/telnyx.go:76`). So does configuration written as constants, as MR29 says of other packages: an SMS_SENDER that is no sender stops the start (`sms/sms.go:138`), and a Telnyx sender without a key, or without a number or a profile, fails each send (`sms/telnyx.go:57`, `:66`). |
| MR299 | Constants given to `slack` decide errors that #4 doesn't plan: a nil in `laravel.Options.SlackActions` (`slack/bot.go:105`), an action whose `JobOptions` make it unique (`:116`), a `Reply` or an `Update` of an `Interaction` that a program makes itself (`slack/action.go:147`), and a webhook that is no URL, which no request reaches (`slack/route.go:138`). So does configuration written as constants, as MR29 says of other packages: without a SLACK_CLIENT_ID, `AuthorizeURL` panics (`slack/install.go:55`) and `Install` fails, as it does without a SLACK_CLIENT_SECRET (`:71`), and without a SLACK_BOT_TOKEN each post to a channel fails (`slack/route.go:99`). |
| MR300 | A channel of the application's own whose route or message encodes as JSON but doesn't decode, such as one with a field of an interface type, fails each queued delivery (`notification/channel.go:95`). #15 plans only the encoding. |
| MR301 | A job, a callback, or what a workflow stores fails to encode for its value, and `jsontype` reports only one that fails for its type (Y2, Y3), or for what an interface in the call's literal holds (Y10): not one with a func, a `time.Duration`, or another such type behind a pointer, in a slice or a map, or in a field with `omitzero`, also when the literal sets it. So does one with a NaN, with text that isn't UTF-8, or whose `MarshalJSON` fails. |
| MR302 | Neither is one that json/v2 refuses for a tag that it can't parse, or for an embedded type that encodes or decodes itself (Y4), or for a `string` option on a `queue:"model"` field whose key isn't a number, or that is a slice of models (Y5). `go vet` reports some of these tags. |
| MR303 | Nor is one that `jsontype` doesn't read (Y7): a job or a callback in any of the places of MR229, one that is a pointer in a variable, in a slice of pointers, or from the function of `laravel.ListenQueued`, though such a pointer is rarely nil, and one of a type parameter's. |
| MR377 | A value in an interface, or in an unexported field, is reported only where the literal is written in the call (Y10, Y11): not in a variable, as in `job := Notify{Sender: s}`, in a slice that `Bulk` or a chain takes the jobs from, in a constructor's result, in an embedded struct, in a map, in a list with indexes, or in a field with `omitzero` or `omitempty`. |
| MR378 | A value of an interface type, such as an `err` or a parameter, isn't known not to be nil (Y10), also under `if err != nil`, and neither is a pointer that isn't written as `&T{}`, such as the result of `smtp.New()`, though such a value is rarely nil. |
| MR379 | These are encoded and can't be decoded, and aren't reported (Y9): a type with a `MarshalJSON` and no `UnmarshalJSON`, when it writes what its type doesn't take, a type that writes text in a field with `omitempty` whose text isn't empty, or with a `string` option whose text isn't a number, a type with an `UnmarshalText` and no marshal method, which is written as its fields or its number and takes only a string, and an embedded pointer to an unexported struct that isn't nil (`arshal_default.go:1394`). A `MarshalJSON`, an `UnmarshalJSON`, or the like with type parameters is taken for one that json/v2 calls, though reflect finds none, so what goes wrong with such a type isn't reported. |
| MR380 | A value in an `any` is read back as a `map[string]any`, a `[]any`, a `float64`, a string, or a bool, without an error. A `Handle` that asserts its field to another type, as in `j.Data.(Address)`, then fails or skips it in the worker. The call isn't a mistake for certain, and the assertion isn't read. |
| MR381 | Only the type of a step's result is read (Y8). A step that returns a value in an interface with methods, or that sets an unexported field of its result, has no report. |
| MR382 | A type that a run waits for and nothing resumes in the program, as with `workflow.WebhookURL` and `workflow.Accept`, isn't read (Y8), nor is `(*workflow.Workflows).Save`, a value of an interface type given to `Resume`, a start through a variable, or a constant in the raw JSON that `workflowtest` replaces a step with. |
| MR383 | A field that is lost isn't reported in a job whose `JobOptions`, `UniqueID`, or `DebounceID` has a named receiver (Y11), also when the method doesn't read the field. |
| MR309 | A type that `laravel.ServicesOf` asks for and that nothing registers, such as that of a package that isn't in `laravel.Options.Packages`, isn't reported (`laravel/laravel.go:828`). #11 plans it (APP-3), but it isn't certain: a package that asks may be imported for something else, and two applications of one module, or a test's options, may register other services. |
| MR310 | `servicetype` reports only `laravel.BuildServices` of a function that returns a pointer. It misses services registered with `Registrar.Services` as a value and asked for as a pointer, or the other way round, a `ServicesOf[T]` of what `BuildServices` keeps as a `*T`, a function in `laravel.Options.Services` that returns a value, a `New` that returns an interface, and a `ServicesOf` in a package that the one that builds the services doesn't import itself. It misses all of a package that has, or imports a package with, a registration of a type that it can't name (M2). |
| MR311 | `consoleprompt` misses a default or a check of another type when the default or the question isn't a constant, when the default is a float or its type has a method, when the answer is of an interface type that the default doesn't implement, as in `Select[fmt.Stringer]` with `console.Default("a")`, and when the option isn't written in the call, as in `validate := console.Validate(positive)` (M10). |
| MR312 | An answer that a test gives a prompt as a constant, with `laraveltest.Answer`, fails the prompt when it doesn't accept it: a text other than yes or no for `Confirm`, one that names none of a menu's constant choices, or an empty one for a prompt with `console.Required`. No analyzer reads them. |
| MR313 | A nil function given to `Search` fails each call (`console/prompt.go:543`). No analyzer reports it. |
| MR314 | `Ask`, `Secret`, `Choice`, and `Select` ignore `console.Defaults` without a message, so the prompt has no default, and fails when the command runs unattended (`console/prompt.go:854`). No analyzer reports it. |
| MR343 | An optional method that the framework never calls isn't reported when it has another signature and the type has it from an embedded type that isn't broadcast itself, unless a package dispatches the event under its own type (Z7). Nor is a method called `BroadcastWith` with a type parameter of its own. |
| MR344 | A pointer receiver isn't reported where the event is in an interface or of a type parameter, as in a helper `func emit(ctx context.Context, e any) error`, or where `event.Dispatch` is called through a variable (Z8). A `BroadcastOn` or an `AtDispatch` with another signature isn't either (Z7). The events of `inertia.Live`, whose `BroadcastAs` names what the browser listens for (`inertia/props.go:177`), aren't read. |
| MR345 | An `AtDispatch` isn't reported when it gives anything but a `bool`, such as an error, since its name could be that of another thing, nor is a `BroadcastOn` that gives no `broadcast.Channel`, such as one of `[]string` (Z10). |
| MR347 | A pattern of a broadcast channel isn't reported when it isn't a constant, as in `prefix + ".{order}"`, or when a function of the application's own gives it to `routing.Channels` (Z12). |
| MR353 | An optional method of a command isn't reported when its signature has nothing of the framework's, such as an `Isolation` that gives a `bool`, when it has a type parameter of its own, or when the package calls it, though the framework ignores it (M16). When only another package calls it, the report stays. A method that another package declares, on a type that the command embeds, isn't reported, nor is one that only the commands of a test have. |
| MR354 | A pointer receiver isn't reported when the value is added by `append`, is in a variable, or is given to the application by a function of its own (M12). |
| MR355 | A `WithTicks` isn't reported when `LongRunning` always gives `false`, or when another package declares it (M13). A `LongRunning` that is never called has a report, and its `WithTicks` has none of its own. In turn, a command that is only embedded in others, which add the `LongRunning`, has a report on its `WithTicks`. |
| MR356 | An option isn't reported when it is bound by a helper, by `flags.Var` or `flags.TextVar`, or to an element of an array, though it is lost (M15). Nor is `p.days = flags.Int("days", 30, "")` with a value receiver, whose nil pointer panics in `Run`. |
| MR357 | A default that is a field of a named type, such as a `time.Duration`, silences the options of its method, since a method of the type may keep the field (M15). |
| MR361 | A pattern or a name that repeats its prefix, as in `broadcast.Private("private-orders.42")`, isn't reported (Z14). #4 plans it (EVENTS-10), but it isn't certain: `private-private-orders.42` is a channel like any other, and works when the pattern, the event, and the browser all have it. The browser's name isn't in Go. |
| MR362 | A `broadcast.Private` of a name that starts with `encrypted-` isn't reported, though no pattern can let anyone subscribe (Z14). An application may grant the subscription itself, with `(*broadcast.Broadcaster).Authorize`. |
| MR363 | A callback that reads a parameter that its pattern doesn't have isn't reported when it is a method, exported, of another package, or in a variable, when it is called by another function, or when it hands the request to a function that reads the parameter (Z16). |
| MR364 | Nor is one of channels that another function registers for the one that the application is given, or of a function that is assigned, as in `options.Routes.Channels = routes.Channels` (Z16). |
| MR530 | A field that a program sets and doesn't give to `model.Update` isn't reported, as `post.Title = t` before an `Update` of `votes` alone, though Laravel for PHP saves both. Nor is a value that the model holds when the values are in a variable, when a call or a branch is between the assignment and the `Update`, or when the value is a conversion of what was assigned (MW1). |
| MR531 | A float field that holds NaN has a wrong report: `reflect.DeepEqual` finds it different from itself, so `Update` writes it (MW1). A `*time.Time` that isn't known to be nil or not has none, though `Update` leaves it out when it isn't. |
| MR532 | A request that is read into a model is reported for its ID alone (MW4). The other columns that it can set, such as `is_admin` and `user_id`, aren't, nor is an ID that is no number, or an embedded struct's, a list of models given to `model.CreateMany`, a request read with `Query`, one that a function of the program reads or writes, or a map of input given to a query's `Update`. |
| MR533 | An import whose clients are meant to choose the number of an ID has a wrong report, and so has a request whose ID a middleware refuses or drops (MW4). |
| MR534 | A delete isn't reported when the application sets the `deleted_at` of any other model, since the analyzer doesn't tell whose column a text names. Nor is one of a model whose field for the column isn't called `DeletedAt`, one without a type that is known, one of an application whose options aren't a literal of `laravel.Options`, or one that no program of the checked packages imports (MW7, MW8). A read that doesn't leave out the deleted rows isn't reported either. |
| MR535 | A delete has a wrong report when something outside the Go code of the program sets `deleted_at`, as another command of the same module, another application, or a trigger in a `.sql` file, when the column is left over from another application and the rows are to go, or when a listener for `model.Deleted` keeps a copy (MW7). |
| MR536 | A relationship that nothing loaded isn't reported, as `for _, c := range post.Comments` after `model.Find[Post](r, id)`, which runs zero times. Laravel for PHP loads it on the read. It belongs to `modelrelation`. |
| MR437 | A handler that reads a parameter that its route doesn't have isn't reported when it is in a variable, made by a call, as `orders.Show(services)` is, or given to a function first, when its route is a fallback, is given to `Handle`, or has a path that isn't a constant, or when the route is registered under a condition, in a loop, or in an expression, as in `page := route.Get("/", show)` (R33). |
| MR438 | Nor is any handler of a program that calls `SetPathValue`, though it may set another parameter (R32). |
| MR439 | Nor is one of a package's API routes, or of a function that is assigned, as in `options.Routes.Web = routes.Web`, or that no application is seen to get (R33). |
| MR440 | Nor is a read whose name isn't a constant, one of `PathValue` in a function that is given the request, one of another kind there whose error the function doesn't give back at once, or a read of a parameter that the handler compares with `""`, though no route has it (R34). |
| MR441 | A route such as `/posts/{post:slug}` whose handler finds a model without the column `slug` isn't reported, though `FromRoute` panics on each request (`model/model.go:467-473`). |
| MR442 | A route named `password.reset` or `verification.verify` that lacks a parameter that its emails fill isn't reported (`internal/authguard/pages.go:27-39`). It stops the boot, and the message says what to write. |
| MR560 | Two programs of one module may share a route that leaves a global middleware out, when only one of them moves the middleware to the `web` group. The report on the other is right for its application (R39), but the call must stay for the first. So it names no fix. |
| MR561 | A `Without` of a global middleware isn't reported in a program that names the middleware elsewhere, as in `m.Replace(middleware.TrimStrings{Except: ...})`, though it stays global, or that assigns `Middleware`, even with a function that moves nothing (R39). |
| MR317 | A path that every disk refuses isn't reported in a variable, such as `path := "/avatars/" + name`, in a value of another function, such as `path.Join("/avatars", name)`, or as an argument of `fmt.Sprintf`, whose verb may change it, nor in a call through a variable, or by a method expression, as in `(*storage.Disk).Put(disk, r, "/icon.png", data)` (`storage/storage.go:753`, SD4). |
| MR318 | Nor is a name that `fs.ValidPath` refuses, such as `/logo.png`, given to a disk's `Open`, to a function of `io/fs` with a disk, or to `mail.AttachDisk` (`storage/file.go:72`). The framework says only `invalid argument`. |
| MR319 | Nor is a path with `..` or a backslash that the images and the audio of `ai` are stored under, whose slashes at the start the framework drops (`ai/media.go:58`), or one given to `ai.FromStorage`, which fails once the prompt is sent (`ai/message.go:312`). |
| MR320 | A text that is no decimal isn't reported in a variable, or given to `Decimal`'s `UnmarshalText`, `UnmarshalJSON`, or `Scan` (SD6). |
| MR540 | `cache.Increment` on a key that nobody added gives `0, false, nil` (`cache/memory.go:93`), so a counter whose `bool` is dropped never starts. It isn't reported, since a package that this one doesn't import may add the key. The public code has it only with a negative amount, where a missing key is right. |
| MR541 | Decimals that a generic function compares aren't reported, nor are those behind a pointer, in `maps.Equal`, or in a function of another module that takes a `comparable` (SD14). |
| MR542 | A comparison of a `time.Time` with `==` isn't reported. It is false for one instant in two zones, as for a column, which is in UTC, and `date.Now`, which is in the server's. But whether the two have one zone isn't known from the types. |
| MR543 | A report on a struct that holds a decimal may be on code that compares one with a copy of it that the same function makes only after the comparison, or that is an element of a list (SD15). In turn, a loop that reads each item into a variable declared before the loop has no report when it compares that variable with the item before. `==` is right for that, unless an equal amount was assigned. A comparison with the zero value has no report, though the code may mean an amount of zero, for which `IsZero` is right. |
| MR544 | Options that do nothing aren't reported in a literal that `JobOptions` changes or keeps in a variable, or that a job carries in a field (J32). |
| MR545 | A session value isn't followed from `All`, into a function or a field, or to the cases of a `switch` (W22). |
| MR325 | The errors that depend on the search engine, which `SEARCH_ENGINE` names, aren't reported: `Raw` and `Options` on the `database` engine (`search/query.go:246`, `:363`), a document's field that is no column there (`:373`, `:393`), a semantic search of a model or on a database that can't have one there (`search/semantic.go:143`, `:150`), and an engine that doesn't exist (`search/search.go:163`). #2 lists them under "Not planned". |
| MR326 | A model's name that `search:import` and the commands like it don't know (`search/search.go:318`, `:325`) isn't reported when `App.Call` gets it as a constant. |
| MR327 | `Latest` and `Oldest` of a `search.Builder` with two columns or more aren't reported, though they panic (`internal/queryarg/queryarg.go:17`), as those of `model.Builder` are (E24). |
| MR328 | A wrong column of `search.Builder`'s `WhereEqIf` isn't reported, though each search whose condition is true fails (SE11). |
| MR329 | A model isn't checked when it is listed in a variable, by `append`, by an assignment to `Searchable`, in a `search.Config`, or in a `laravel.Options` whose literal leaves out its pointer type, as in `[]*laravel.Options{{Searchable: models}}` (SE8). |
| MR385 | A query in the loop of a cursor isn't reported when the cursor, its query, or the function of the transaction is in a variable, when the query's context is made from the transaction's, when it is in a function literal, or when it is of `schema`, a factory, `laravel.CallSeeder`, or a second iterator, such as `LazyByID`. Nor is it when the loop uses its error in another way than `if err != nil` (Q38 to Q40). |
| MR386 | Nor is it when the loop is in a function that a transaction calls. The loop works without one, so the function is right on its own, and fails for that caller. A seeder that `App.Call` or a test runs is one of these too (Q38). |
| MR387 | Nor is it outside a transaction on a pool with one connection, such as that of `sqlite::memory:` or of `MaxOpenConns: 1`, where the query waits for the cursor until its context ends. The configuration decides it. A query with `db.Concurrent(ctx)` in the loop waits in the same way in every transaction. |
| MR388 | A slice that raw SQL binds isn't reported in `in (?, ?)`, in `in (0, ?)`, or after `=`, where PostgreSQL may take it for an array, in SQL that isn't a constant, as a pointer or an array, of items that no driver binds, or in the values of `ExecContext`, `QueryContext`, and `QueryRowContext`, whose placeholders are the driver's (Q45). |
| MR389 | The rows of `db.Rows` aren't reported when they are in an array, in an interface, or behind two pointers, and nor is a column that isn't a constant, or comes after one (Q42). |
| MR417 | A listener isn't reported for a pointer to an event without a type argument, such as `*auth.AttemptingLogin`, for an event of another package of the framework, or for `*events.OrderPlaced` when every dispatch gives a value (Z11, Z19). #4 lists the last as not planned. |
| MR418 | A listener for `auth.LoggedIn[*models.User]` has a wrong report when only another package logs in such pointers, with a `laravel.Users` of the application's own, or when a package that the listener's doesn't import dispatches the event itself, as a login by token may (Z19). Following the report then ends a listener that ran. |
| MR419 | A channel that comes too late isn't reported when the earlier one is registered under a condition, by a sub-package of `Registrar.Packages`, or by `Options.Register`, when the packages are in a variable or are the results of functions that give a `laravel.Package`, or when the functions are assigned, as in `options.Routes.Channels = routes.Channels` (Z18). |
| MR420 | Nor is one that shares only some of its names with an earlier one, as `orders.{order}` after `{table}.latest`, though another callback than its own decides for `orders.latest` (Z18). A report on a third channel after the two names one of them, though the other decides for some of its names, and so may one whose pattern isn't constant. |
| MR421 | Nor is one with the callback of the earlier one, though the callback may read a parameter that the two patterns have in other places (Z18). |
| MR450 | The options, the terms, and the limit of a search aren't reported when its builder is a parameter, or in a variable or a field that gets more than one value, as in `q = q.Latest()`, or when a function outside the chain adds to it (SE17). |
| MR451 | The terms of a search that ranks by meaning aren't reported when they come from the body of a request, from `r.QueryInto`, `r.FormValue`, or a variable that holds `r.URL.Query()`, or through a function, such as `strings.TrimSpace`, or when the handler uses its request for anything else before the search, as in `auth.User(r)` (SE14). |
| MR452 | A search by meaning of the query string's terms has a wrong report when a middleware refuses a request without them (SE14). |
| MR453 | A `SearchIndexed` of a struct that embeds a builder through another struct, or beside one, isn't reported, though a search ignores it (SE16). Nor is the panic of the boot on one that embeds a pointer. |
| MR454 | A `SearchIndex` with another signature isn't reported. The framework ignores it, and names the index after the table. |
| MR460 | A check whose error has a name and is lost before anyone reads it isn't reported (U15), as in `err := auth.Authorize(…)` before `err = save(…)`. `staticcheck` (SA4006) and `ineffassign` report it. Nor is code that reads the error and goes on, as one that only logs it, since that may be meant. |
| MR461 | A user whom a social login finds by `profile.Email`, which may be unverified, in place of `profile.VerifiedEmail()` isn't reported (`auth/social/social.go:101`). Anyone who can set that address at a provider then logs in as the user. To tell it from a lookup that refuses a login needs the way from the query to `auth.Login`. |
| MR462 | An ability whose user is compared with nil isn't reported (AUTH-13 of #6). A guest is denied before it runs (`auth/policy.go:142`), so nobody gets in by it, and whether it should be an `auth.GuestAbility` depends on who may do it. |
| MR470 | A column's place in `Create` isn't reported (Q46) when it is in a variable, when the column is, when the function of the blueprint's `After` is given by its name, or when that adds its columns only under a condition, in a variable, or with a method that returns none, such as `Timestamps` and `Morphs`. |
| MR471 | An index built online in a transaction isn't reported (Q47) in a function that the migration calls, in a closure, on `db.SchemaBuilder`, on a context derived from the migration's, when the index is in a variable, in the function of `After`, or in a `db.Migration` without keys. |
| MR472 | Nor is one in the function of a `db.Transaction` or a `WithoutForeignKeyConstraints`, where PostgreSQL refuses it too. `NoTransaction` doesn't help there. |
| MR473 | A seeder with the name of an earlier one isn't reported (Q48) in a list that `append` makes, in one that its package uses, in a list in a function, in two calls of `Registrar.Seeders`, or without keys. An application's seeder with the name of a package's replaces it on purpose (`laravel/seed.go:123`). A `CallSeeder` or an `App.Seed` of an unknown name returns an error (`laravel/seed.go:140`, `:143`), which #10 lists. |
| MR474 | An index, a primary key, or a foreign key on a column that `Create` doesn't add isn't reported. #10 lists it. Every database refuses it, SQLite too, since the framework's driver turns off its reading of an unknown `"column"` as text (`db/sqlite/sqlite.go:66`), so a test that migrates shows it at once (`TestAnIndexOnAMissingColumnFailsOnSQLite`). |
| MR475 | An index on a `Text`, `Binary`, or `JSON` column isn't reported. MySQL refuses it without a length, and SQLite and PostgreSQL take it, but the analyzer doesn't know the database, and nothing in the code speaks of MySQL. |
| MR500 | A batch in a chain isn't reported when the chain is in a variable or comes from a function, or when a running job adds it with `PrependToChain` or `AppendToChain`, which fails only for a job in a batch (`queue/worker.go:544`) (J27). |
| MR501 | `workflow.CurrentStep` isn't reported for a context that isn't the run itself, such as one that `context.WithTimeout(run, d)` gives, or the parameter of a function that `Handle` gives the run (J28). |
| MR502 | A hidden column isn't reported in a function that the job calls, in a model in a slice or a struct of the job, in a job that no list and no dispatch of its own package shows, or where `model.Update` compares a value with the empty column and writes nothing (`model/write.go:319`) (Y13, Y14). |
| MR503 | A model that a step returns loses its hidden columns too, since the result is stored as JSON (`workflow/run.go:400`), and isn't reported (Y13). |
| MR504 | What a queued message holds isn't checked. A route or a message of a `notification.NewChannel` that JSON can encode and can't decode fails in the worker (`notification/channel.go:94`), and so does a `mail.TransportOption` (`mail/email.go:86`). One that can't be encoded fails in the call of `Queue`. |
| MR505 | A debounced job without a `DebounceID` isn't reported when its `Handle` works on the record in a way that J34 doesn't read: in a function or a method of the application, with `search.Sync`, in the function of a `db.Transaction`, with another client, or on a field that it puts in a variable first. Such a job may have the record as the mere cause of a run for all. |
| MR510 | A dropped `WhereGroup`, `When`, `Scope`, or `JoinOn` isn't reported when its function is given by name, or has a `range`, a `defer`, or a call of anything but a builder (R36). The dropped calls inside the function have their own reports. |
| MR511 | A dropped call of a function that `derive` can't show to change nothing isn't reported (R11): `(*factory.Faker).With`, which makes the faker's source on its first use, `cache.Cache`'s `Resolve`, which panics for a store that isn't configured, `rule.In`, `rule.NotIn`, and `rule.Contains`, `pagination.New`, and the others in `internal/route/builder/others.golden`. Nor is one of a function of another shape, such as `str.Contains`, `broadcast.ValidateSocket`, or `(*model.Builder).ToSQL`. |
| MR512 | A changed copy whose variable is read before the assignment and never after it isn't reported, as in `rows, err := q.Get(ctx)` followed by `q = q.Limit(5)` (R37). |
| MR620 | An `ai` tag that can't be read, or a type that no schema can be made of, panics when the agent or the function tool is made (`ai/schema.go:47`, `ai/tool.go:243`), and isn't reported. The words are clear (#156). |
| MR621 | A `ClassifyAs` type with a field that a question can't be made of, such as a choice without `options`, fails when it runs (`ai/classification.go:941`), and isn't reported. |
| MR622 | A `Failover` without targets, or nested too deep, and `ChooseFrom` or `Classify` without items or questions, fail when they run (`ai/provider.go:520`, `ai/classification.go:727`, `:1067`), and aren't reported. |
| MR623 | A provider that isn't configured, that is nil, or that lacks a capability, such as `ai.ElevenLabs` for a prompt and `Failover` for embeddings, fails when it runs (`ai/provider.go:533`, `:643`, `:677`, `:806`), and isn't reported. |
| MR624 | Options and attachments that one provider refuses, such as a transparency mask for xAI, fail when the request is made (`ai/provider_openai_media.go:54`), and aren't reported. |
| MR625 | An attachment of a kind that doesn't exist, without its file, or with data that isn't base64 fails when it is sent (`ai/message.go:345`), and isn't reported. |
| MR626 | A `Resume` without a token or a conversation fails when it runs (`ai/loop.go:90`), and isn't reported. |
| MR627 | A classification's answer that is read by a key that no question has fails (`ai/classification.go:229`), and isn't reported. |
| MR628 | Bounds that no value can meet, such as `ai:"min=2,max=1"`, or a bad pattern in a schema of one's own, refuse answers (`ai/schema.go:456`, `:464`), and aren't reported. |
| MR629 | A tool's result that JSON can't encode, such as one with a func field, fails each call (`ai/tool.go:272`, `:318`), and `jsontype` doesn't check it. |
| MR630 | A stream that is read twice, as with `Finish` after `Events`, gives an error the second time (`ai/stream.go:109`), and isn't reported. |
| MR631 | A sub-agent that pauses isn't reported when it, its tools, or its hooks aren't written in the call or in an unexported package variable, or when a later tool has a name that isn't known (AI4). An exported variable has no report, since another package may change it. |
| MR632 | A stream that is given the context of a transaction, as in the function of `db.TransactionValue`, isn't reported when nothing cancels it. Its tools run after the commit, and each of their queries fails. |
| MR640 | A report on a condition on an encrypted column may be wrong for a value that is the stored text itself, read with `Value[string]` or `Pluck[string]`, or from `db.Table`: that text equals the column (E25). The analyzer knows only that the value is a string. |

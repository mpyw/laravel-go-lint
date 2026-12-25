---
name: mirror-framework-rule
description: "Add or change a check in laravel-go-lint: a new model function or Builder method, a new tag option, a changed framework message, or a framework upgrade. Read before editing internal/model/schema, internal/model/calls, internal/model/check or modeltag, and before acting on a false report."
---

# Mirroring a framework rule

The analyzers promise one thing: a report is a panic that the framework raises, or a fixed error that it returns, in its words. A silent no-op, or a query outside its transaction, has no words of the framework's, and [area-delivery](../area-delivery/SKILL.md) says what its report needs. Everything below serves that promise. Where the code goes is in [AGENTS.md](../../../AGENTS.md).

## Read the framework first

Open the framework function that panics, in the module cache at the version `go.mod` pins, before you write anything. Copy three things from it:

- **The order of its checks.** The framework panics at the first that fails. The analyzer may report several, but only as [Dependent checks](#dependent-checks) allows.
- **The message, as a format string.** Copy it with its arguments, and trust the oracle over your reading: an explicit index such as `%[1]s` moves the later verbs too, so `Ignore`'s `%T` prints `string` for any value. Don't retype it. `%T` of a nil interface prints `<nil>`, `any` prints `interface {}`, and a type prints as `pkg.Name` with the package name, not its path.
- **What it reads the value from.** The framework reads reflect types, and the analyzer reads go/types. Where the two differ, reflect wins.

## Where reflect and go/types differ

Each of these has caused a wrong report here. A fixture now holds each one, but a new rule can meet the same difference again.

| reflect | go/types | Do |
| --- | --- | --- |
| Names an instance `Box[int]`, with its type arguments, also as the model a join row embeds | `Obj().Name()` gives `Box` | Name types with `TypeString`, and leave the model unknown where reflect's name can't be written |
| Adds a generic function's type arguments to the name of a type declared in it, as in `row[int]` | `Obj().Name()` gives `row` | Write a message with `TypeWords`, which gives none when a type's text isn't known |
| Prints `byte` as `uint8`, `rune` as `int32`, and literals with its own spacing, such as `struct { X int }` | Keeps the alias and its own spacing | Print types with `TypeString` |
| `FieldByName` counts how often a struct is reached at one depth, and tells structs apart by type | `LookupFieldOrMethod` finds methods too | Use `columnFieldByName` |
| `TableName` counts only as `interface{ TableName() string }` | A method of any signature is found | Check the signature |
| Sees the type a generic function was called with | Sees `T` | Leave anything that mentions a type parameter unknown, in a local type's fields too |
| A method expression's receiver is an argument | `Args[0]` is the receiver | `calls.Of` shifts the arguments |
| A repeated tag option keeps its last value | | Read options from the end |
| A map keyed by name keeps the last relationship of a snake-case name | A loop that returns the first match finds the other | Look a name up the way the framework fills its map. Then judge anything you offer by what that lookup finds, as `fixable` does |
| Has no generic methods, so `MethodByName` doesn't find one | Lists a generic method like any other | Treat a generic method as absent |
| | Parses an embed with two or more type arguments as `IndexListExpr`, one as `IndexExpr` | Handle both |
| Recurses through an embed that reaches itself until the stack overflows | A walk without a path set loops forever | Track the path, and leave the model unknown on a cycle |

## Report, or stay silent

Stay silent unless you can show that the framework panics. A missed mistake costs one run. A false report teaches users to ignore the tool.

- An unknown model, table, or type argument means silence, never a guess.
- A constant is the only string you may read. Skip any other expression.
- Read the schema in the framework's order. When an earlier step panics, the later steps' problems are never seen, so drop them.
- When the framework's message would itself crash, as one that indexes an empty list does, stay silent. The panic is then a runtime error, not its words.
- When the framework's behavior depends on something the analyzer can't see, such as a hook, a database, or a value computed at run time, stay silent.

## Dependent checks

A check that presupposes another is reported only when that other passes. A count field presupposes its relationship. An aggregate's column presupposes the aggregate's field. A column of a relationship's model presupposes the relationship. Without the guard, the report vanishes once the user fixes the first mistake, and so it was false. `proof/LaravelGoLint/Core/Check.lean` shows why the guard is needed.

## Upgrade the framework

1. Read the whole diff of the packages the analyzers check, and follow each rule that changed.
2. Require the new version in `go.mod` and `testdata/go.mod`, and run `go mod tidy` in both.
3. Run `python3 -I scripts/move-sites.py <old> <new>` once, on the rows of the old version. It moves the rows of `proof/SITES.md` whose site only moved, and prints the rows that a person must read.
4. Run `TestEverySiteHasARow` in the sandbox. It gives the row of each new site. Read each site before you classify it.
5. Update the other places that cite the framework by file and line, such as `proof/INVARIANTS.md`, the Lean files, comments, and the prose and details of `proof/SITES.md` itself. No command does this.

## Tests that can fail

`coverage.sh` shows that a test ran a branch. It doesn't show that a test fails when the branch is wrong.

- For each branch you add, add a control to `scripts/controls.sh` that deletes or flips it, and name the test that must then fail. A fixture added only to reach 100% coverage often passes with its branch removed. Write the command as a `go test` of one package, as the others are. CI [can't tell what another command reads](../../../AGENTS.md#the-controls-in-ci), so it would run that control in every pull request.
- Put a fixture that confirms a report in a case function that the area's oracle lists in `groups`, such as `column.Columns` in `testdata/oracle/model_test.go`. The oracle fails on a want that no case runs, unless `unrun` in `testdata/oracle/wants_test.go` names its declaration with a reason. Only `analysistest` checks those, which holds the analyzer to its own wants.
- Moving a fixture to another package changes the package path in the framework's messages, such as `example.com/app/model/tag.Post`. Update the wants, and run the oracle, which compares them with the framework.

## A change is done when

1. A case in `testdata` has a `// want` with the framework's whole message, or ours for a silent no-op, quoted for regexp, and a case beside it that must stay silent.
2. The oracle passes. It runs each case against the framework.
3. If the change reads schemas, the schema oracle passes: `go test -tags schemaoracle ./internal/model/schema`.
4. If the change alters an algorithm that `proof/` ports, update the port, and pass both the proofs and the differential test. The [lean-proofs](../lean-proofs/SKILL.md) skill covers this.

5. Each new branch has a control in `scripts/controls.sh`, and the control is caught. A pull request runs only the controls that it can affect, and each shard ends with "all N controls caught".

The oracles and the analyzer tests run the framework's code. Run them only in the sandbox that [AGENTS.md](../../../AGENTS.md) names.

---
name: lean-proofs
description: "Write or change the Lean proofs in laravel-go-lint's proof/ directory, or port a Go algorithm to Lean. Read before adding a theorem, changing a definition that Main.lean exposes, reviewing a PR that changes proof/, or answering whether the proofs are enough."
---

# Proofs that carry weight

`proof/verify.sh` checks the mechanics: every file is imported and built, no escape hatch such as `sorry`, `axiom`, or `implemented_by` is used, and every theorem rests on the standard axioms only. This skill covers what no script can judge, which is whether a theorem says anything.

## Prove only what has no largest input

A theorem is for a claim about a path, a list, or a graph of any length. When both sides are one switch over a few cases, or the same code twice, a theorem says nothing: compare the Go code with the framework on random inputs instead, as `TestRelationsAgreeWithTheFramework` does for the tags of relationships and aggregates. A counterexample beside a guard may be one fixed world.

## Do not hide the risk in a hypothesis

A theorem is only as good as its hypotheses. Column soundness once assumed that the analyzer knew the right table, and two real bugs sat inside that assumption. When a hypothesis states something about the Go code, such as "the table is right" or "the names are distinct", prove it in a theorem of its own (`Table.lean` does this), or make sure a differential test or the oracle covers it. Name the one that does in the doc comment.

## Model what the framework does in order

A check whose outcome is fixed in advance makes soundness trivial. `Call.lean` did that, and it could not see a report that becomes false once an earlier mistake is fixed. Model the order and the dependencies, as `Check.lean` does. A theorem that a report survives every repair is worth more than one that says a report implies a panic.

## Pair a guard with its counterexample

When the analyzer has a guard, such as staying silent until a dependency passes, also prove that the guard is needed, with a concrete world where the unguarded version is wrong (`Check.guard_needed`, `Monotone.silent_not_evidence`). Without the counterexample, a reader can't tell whether the guard matters.

## When the plain statement is false, find out why

When a theorem as first stated is false, find the counterexample, prove the strongest true statement, and record the counterexample in the doc comment. `Name.nearest_unique_best` needs non-empty names because of Go's `""` sentinel. `Fix.fix_strict` first needed distinct relationship names. The counterexample (`Fix.oldFixable_needs_distinct`) was a real bug: `fixable` judged a name by its own relationship, while the lookup takes the last of two by one name. Commit 13dc8ca fixed the Go code, and the theorem dropped the hypothesis. Each was a real fact about the Go code.

## Port the framework apart from the analyzer

A theorem compares two definitions: what the analyzer reports, and what the framework does. Port the second from the framework's source, with its `file:line` in each doc comment. Never define it from the analyzer's model, its tables, or its helpers. A runtime built from the analyzer agrees with the analyzer by construction, so soundness proves nothing.

## Scope each hypothesis to what the call reads

A completeness hypothesis over every type in the world holds for no real program, so the theorem applies to none. State the hypothesis over the types the call reads, such as T, the models along the path, and R. Then prove a witness: a concrete world that meets the hypotheses, passed through the theorem itself, so that the theorem's conclusion holds for it. A separate example that never calls the theorem doesn't show the hypotheses can be met.

A predicate that a generated world must meet, such as well-formedness, is the same risk. Make it decidable, have the generator check each world with it, and prove that the check implies the predicate. A theorem may not assume what no check enforces.

## Say whether a theorem is per call or per chain

The analyzer reports each call on its own. "The report is the panic this call makes when the program reaches it" needs no hypothesis about the calls before it. "The report is the program's first panic" needs one: each earlier call returns. State the per-call theorem without that hypothesis, state the chain theorem with it, and prove a chain where the chain theorem's conclusion is false without it. Add fixtures that chain: one where an earlier call panics first, and one with two reports where only the first is reached.

## Name a free continuation

When the runtime takes what happens after the call as a parameter, such as `tail`, the doc comment says that it is free. It also names the theorems that fix it, or that show the result doesn't read it. A differential test compares only the inputs where the result doesn't read the free parameter, and counts the rest.

## Make the model's cases match its words

Each doc comment uses the model's own cases. When a constructor says "known not null", every type the doc comment lists under it must be known not null. `uuid.UUID` is a `driver.Valuer` whose `Value` the analyzer knows, so it belongs with the known cases, not with the undecided Valuers.

A case for "maybe" or "can't tell" must make the analyzer silent, and a theorem must say so. Without the theorem, a later change can report on a guess.

## Test both sides of every theorem

A soundness or completeness theorem rests on two ports. Each port needs a differential test on generated inputs:

| Port | Compared with | Test |
| --- | --- | --- |
| The analyzer's model | The Go analyzer | A `leanmodel` test in the Go package, through `proof/Main.lean` |
| The framework's model | The framework, run on the same inputs | An oracle test that runs the framework and holds its panic, or none, to the Lean runtime. It runs the framework's code, so run it in the sandbox |

Expose both in `Main.lean`. Seed a bug by hand that each test must catch, and keep at most one for a theorem in `mutants`. A change of any file in `proof/` but a `.md` makes the next weekly run of the controls run each one that asks the Lean model again. Don't change a ported definition to make a proof easier. Prove a lemma about it instead.

A generator must vary every input the code branches on: key types, relationship kinds, repeated and shadowed names, join rows, and types the reader can't read. Give it a floor that fails the test when a shape is never generated, as `TestReaderAgreesWithTheFramework` does. Without the floor, a branch no input reaches passes every run.

## What Lean can't reach

Lean proves facts about the model. Whether the model matches the code is settled by the `leanmodel` tests. Whether the code and the framework's model match the framework is settled by the oracles that run the framework. When someone asks whether the proofs are enough, answer for all three links, and say which link covers each claim.

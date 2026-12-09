---
name: lean-proofs
description: "Write or change the Lean proofs in laravel-go-lint's proof/ directory, or port a Go algorithm to Lean. Read before adding a theorem, changing a definition that Main.lean exposes, or answering whether the proofs are enough."
---

# Proofs that carry weight

`proof/verify.sh` checks the mechanics: the build, no `sorry`, and the standard axioms only. This skill covers what no script can judge, which is whether a theorem says anything.

## Do not hide the risk in a hypothesis

A theorem is only as good as its hypotheses. Column soundness once assumed that the analyzer knew the right table, and two real bugs sat inside that assumption. When a hypothesis states something about the Go code, such as "the table is right" or "the names are distinct", prove it in a theorem of its own (`Table.lean` does this), or make sure a differential test or the oracle covers it. Name the one that does in the doc comment.

## Model what the framework does in order

A check whose outcome is fixed in advance makes soundness trivial. `Call.lean` did that, and it could not see a report that becomes false once an earlier mistake is fixed. Model the order and the dependencies, as `Check.lean` does. A theorem that a report survives every repair is worth more than one that says a report implies a panic.

## Pair a guard with its counterexample

When the analyzer has a guard, such as staying silent until a dependency passes, also prove that the guard is needed, with a concrete world where the unguarded version is wrong (`Check.guard_needed`, `Monotone.silent_not_evidence`). Without the counterexample, a reader can't tell whether the guard matters.

## When the plain statement is false, find out why

When a theorem as first stated is false, find the counterexample, prove the strongest true statement, and record the counterexample in the doc comment. `Name.nearest_unique_best` needs non-empty names because of Go's `""` sentinel. `Fix.fix_strict` first needed distinct relationship names. The counterexample (`Fix.oldFixable_needs_distinct`) was a real bug: `fixable` judged a name by its own relationship, while the lookup takes the last of two by one name. Commit 13dc8ca fixed the Go code, and the theorem dropped the hypothesis. Each was a real fact about the Go code.

## Ports are tested against Go

A definition that ports Go code must compute what the Go code computes. Expose it in `Main.lean`, and add a test with the `leanmodel` tag in the Go package that compares the two on generated inputs. Seed a bug in `scripts/controls.sh` that the test must catch. Don't change a ported definition to make a proof easier. Prove a lemma about it instead.

## What Lean can't reach

Lean proves facts about the model. Whether the model matches the code is settled by the differential tests. Whether the code matches the framework is settled by the oracle and the schema oracle. When someone asks whether the proofs are enough, answer for all three links, and say which link covers each claim.

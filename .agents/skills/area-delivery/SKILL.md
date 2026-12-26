---
name: area-delivery
description: "Plan and deliver an area of Laravel Go in laravel-go-lint: survey the framework's source, verify the candidates, file the area's issue, and ship it in PRs. Read before surveying a go.laravel.com package, before writing or editing an area issue (one linked from #1's table), and before choosing the words of a new kind of report."
---

# Delivering an area

Issue #1 lists the areas and their issues. [AGENTS.md](../../../AGENTS.md) says where an area's code goes. This skill covers the work before the code, and the mistakes each step tends to make.

## The steps

1. **Survey.** Read the area's packages in the module cache, at the version `testdata/go.mod` requires. Read the source only. Running it is covered in AGENTS.md. List each call that compiles and then panics, fails with a fixed error, or does nothing.
2. **Verify.** A second agent, not the surveyor, checks every high and medium candidate against the same source. It records the result in the candidate's `Review:` line: `verified`, `corrected:` with what changed, or a move to "Dropped after review".
3. **File the issue.** One issue per area, in the shape below. Link it from #1's table.
4. **Deliver.** One PR per slice of the issue's checks. Each PR follows [mirror-framework-rule](../mirror-framework-rule/SKILL.md) and, when it adds a proof, [lean-proofs](../lean-proofs/SKILL.md).

## Mistakes the survey makes

The verifier checks each of these on every candidate.

| Mistake | What to check |
| --- | --- |
| The message is in a helper, and the table is keyed by the helper | Key the check by the function the user calls. Follow each user-facing function to the message, since another caller may never reach it |
| A guard decides whether the message is reached, such as a receiver that is bound or unbound | Read every condition on the path to the panic. A match on the message alone gives false reports |
| The trigger doesn't compile, for example because of an initialization cycle | Type-check each trigger in a scratch package before the issue lists it |
| A `file:line` is off by 1 to 3 lines | Open each cited line again at the pinned version |
| The example fails earlier than the survey says | Run the framework's order by hand. In #13, `DaysOfMonth()` with no arguments fails at boot with the five-fields message, so it moved from SCHEDULE-6 to SCHEDULE-1 |
| A "Not planned" reason that the source contradicts | Verify the reasons as you verify the checks |

## The area issue

Copy the shape of #13. The sections come in this order:

1. `## Why`: what compiles and then fails, and why a linter should catch it. End with `Part of #1`.
2. `## Desired state`: one bullet per rule the area's code should keep. Then the report policy for the area, and `Proposed analyzer:` with the reason for the split.
3. `## Checks`: ordered by value. Paths are relative to `go.laravel.com@<version>`. Each check is a checkbox:

   ```markdown
   - [ ] **AREA-1: What the user wrote wrong** (high) (SURVEY-ID)
     - Trigger: code that compiles, such as `s.Command("x").Cron("* * *")`
     - Framework: what happens, with each message copied exactly and its `file:line`
     - Decided from: what the analyzer reads, and which framework functions it ports
     - Silent when: the cases the analyzer can't decide
     - Evidence: the framework's own test or doc that shows the behavior
     - Review: verified, or corrected with what changed
   ```

4. `## Depends on`: #14 for calls that need the application in their `ctx`, #15 for values that cross a JSON boundary, and other areas by issue number.
5. `## Not planned`: a table of each idea and why not.
6. `## Dropped after review`: a table of each candidate the verifier removed and why.

## The words of a report

Issue #1 sets these rules for every area:

| What the framework does | The report |
| --- | --- |
| Panics | The framework's message, word for word |
| Returns a fixed error | The framework's message, word for word. The oracle checks it as it checks a panic |
| Does nothing, with no message | Our words: what the framework does instead, and the fix. Each such check needs an oracle case that shows the framework skipping the code |
| Fails the input, with a message that doesn't tell what is wrong with the code | Our words: what always happens, and the fix where one is certain. Each such check needs an oracle case that shows the failure |
| Opens a security hole that no request fails for, such as a password stored unhashed | Our words: what the database or the response gets, since what, and the fix. Each such check needs an oracle case that reads it. Report only code that has no ordinary right reading |
| Runs a query outside the transaction around it, with no message | txbypass's words, since `dbtransaction` is txbypass. Change them in its repository. The oracle shows where the query ran |

Our words have one shape: what fails, since what, and the fix after a colon. "Writing a report and its example" in [`AGENTS.md`](../../../AGENTS.md) gives it.

In each case, report only what the framework does on every run, and stay silent when unsure.

## The area's page

`docs/<area>.md` keeps the coming-soon shape until the first check ships. `.github/scripts/check-docs-links.py` enforces that shape and the page's links.

When the first check ships, the page takes the shape of `docs/models.md` and `docs/factories.md`: a `Code`/`Report` table and a `Code`/`Why it isn't checked` table. Write each example of a report as a ` ```diff ` block, as `docs/console.md` does and "Writing a report and its example" in `AGENTS.md` says: the old side must give the report, and the new side must build and give none. `internal/readme` runs every row and both sides, so add the page's source to `settings` in `internal/readme/readme_test.go`. The area's reports go on its page, not in the README. An area with several topics has a page for each. In the README, add the page to a table in "What it checks".

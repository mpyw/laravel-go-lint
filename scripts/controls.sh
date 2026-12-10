#!/usr/bin/env bash
# Seeds known bugs one at a time and requires a check to catch each one.
# A check that still passes with its bug seeded proves nothing, so this
# fails when one does, or when a bug no longer applies to the code.
#
# It runs the framework's code, through the tests. Run it where that is
# allowed. It needs the Lean model built: cd proof && lake build.

set -uo pipefail
cd "$(dirname "$0")/.."

export LGL_LEAN_MODEL="$PWD/proof/.lake/build/bin/lglmodel"
export LGL_ORACLE_SEEDS=3
failed=0

# LGL_CONTROLS_SHARD=k/n runs only the controls whose place in this file
# is k modulo n, counting from 1, so n runs, one per k, run each control
# once. Each control edits a file in place, so shards run in parallel
# only in checkouts of their own, as CI's jobs are. Unset, all run.
shard=${LGL_CONTROLS_SHARD:-1/1}
if ! [[ $shard =~ ^([1-9][0-9]*)/([1-9][0-9]*)$ ]] || [ "${BASH_REMATCH[1]}" -gt "${BASH_REMATCH[2]}" ]; then
    echo "LGL_CONTROLS_SHARD is $shard, not k/n with 1 <= k <= n, such as 2/4" >&2
    exit 2
fi
shard_k=${BASH_REMATCH[1]} shard_n=${BASH_REMATCH[2]}
place=0 ran=0

# control [--lean] <name> <file> <perl substitution> <command that must fail>
#
# With --lean, the bug is in the Lean model. lglmodel is built with it,
# and the bug must still build, so that the command catches it, not lake
# build. Then lglmodel is built again from the restored file, so that
# later controls run the real model.
control() {
    place=$((place + 1))
    if [ $(((place - 1) % shard_n + 1)) -ne "$shard_k" ]; then
        return
    fi
    ran=$((ran + 1))
    local lean=false
    if [ "$1" = --lean ]; then
        lean=true
        shift
    fi
    local name="$1" file="$2" subst="$3"
    shift 3
    if [ ! -f "$file" ]; then
        echo "BROKEN $name: no file $file"
        failed=1
        return
    fi
    local backup
    backup=$(mktemp)
    cp "$file" "$backup"
    perl -0pi -e "$subst" "$file"
    if cmp -s "$file" "$backup"; then
        echo "INCONCLUSIVE $name: the bug no longer applies to $file"
        failed=1
    elif $lean && ! rebuild_lean; then
        echo "BROKEN $name: the Lean model doesn't build with the bug, so lake build catches it, not the check"
        failed=1
    elif "$@" >/dev/null 2>&1; then
        echo "MISSED $name: the check passed with the bug seeded"
        failed=1
    else
        echo "caught $name"
    fi
    cp "$backup" "$file"
    rm -f "$backup"
    if $lean && ! rebuild_lean; then
        echo "BROKEN $name: the Lean model doesn't build once $file is restored"
        failed=1
    fi
}

rebuild_lean() { (cd proof && lake build lglmodel >/dev/null 2>&1); }

control "dedupe keeps the deeper column" internal/model/schema/column.go \
    's/case c\.depth < kept\[i\]\.depth:/case c.depth > kept[i].depth:/' \
    go test -tags schemaoracle -count=1 -run TestReaderAgreesWithTheFramework ./internal/model/schema
control "embed columns lose their prefix" internal/model/schema/column.go \
    's/column\{name \+ "_" \+ c\.name, c\.index, depth\}/column{c.name, c.index, depth}/' \
    go test -tags schemaoracle -count=1 -run TestReaderAgreesWithTheFramework ./internal/model/schema
control "a struct reached twice keeps its key" internal/model/schema/column.go \
    's/if count\[at\] > 1 \|\| ok \{/if ok {/' \
    go test -count=1 ./modelcolumn
control "a transposition costs 2" internal/suggest/suggest.go \
    's/d\[i-2\]\[j-2\]\+1\)/d[i-2][j-2]+2)/' \
    go test -tags leanmodel -count=1 -run Lean ./internal/suggest
control "ties pick the first name" internal/suggest/suggest.go \
    's/case d == bestDistance:\n\t\t\ttie = true/case d == bestDistance:\n\t\t\ttie = false/' \
    go test -tags leanmodel -count=1 -run Lean ./internal/suggest
# The proofs pin osa, so a bug in it fails lake build. The proofs hold
# for any bound, so only the differential test sees it.
control --lean "the Lean model's bound is half the runes" proof/LaravelGoLint/Core/Name.lean \
    's/max 1 \(name\.length \/ 3\)/max 1 (name.length \/ 2)/' \
    go test -tags leanmodel -count=1 -run Lean ./internal/suggest
control "an option may have an empty value" internal/model/schema/relation.go \
    's/if !slices\.Contains\(takes, key\) \|\| value == "" \{/if !slices.Contains(takes, key) {/' \
    go test -tags leanmodel -count=1 -run Lean ./internal/model/schema
control "has_one loses of_many" internal/model/schema/relation.go \
    's/HasOne:         \{"foreign_key", "local_key", "of_many", "scope"\}/HasOne:         {"foreign_key", "local_key", "scope"}/' \
    go test -tags leanmodel -count=1 -run Lean ./internal/model/schema
control "a struct queued twice at one depth still counts once" internal/model/schema/column.go \
    's/nextCount\[k\] = 2\n/nextCount[k] = 1\n/' \
    go test -tags leanmodel -count=1 -run TestFieldByNameAgreesWithLean ./internal/model/schema
control "dedupe keeps a later column as deep" internal/model/schema/column.go \
    's/case c\.depth < kept\[i\]\.depth:/case c.depth <= kept[i].depth:/' \
    go test -tags leanmodel -count=1 -run TestDedupeColumnsAgreesWithLean ./internal/model/schema
control "a fix candidate is judged by its own kind" internal/model/check/check.go \
    's/found := m\.Relation\(r\.Name\); \(last \|\| found\.Kind != schema\.MorphTo\)/found := r; (last || found.Kind != schema.MorphTo)/' \
    go test -tags leanmodel -count=1 -run TestFixableAgreesWithLean ./internal/model/check
control "the models page shows a report the analyzer doesn't give" docs/models.md \
    's/its relationships are user, comments \(did you mean "comments"\?\)<\/code>/its relationships are user, comments<\/code>/' \
    go test -count=1 ./internal/readme
control "the models page lists a silent example that reports" docs/models.md \
    's/model\.Query\[User\]\(\)\.With\(name\)/model.Query[User]().With("nope")/' \
    go test -count=1 ./internal/readme
control "the factories page shows a report the analyzer doesn't give" docs/factories.md \
    's/but Relate was given a models\.Comment<\/code>/but Relate was given a models.Post<\/code>/' \
    go test -count=1 ./internal/readme
control "the scheduling page shows a report the analyzer doesn't give" docs/scheduling.md \
    's/the day of the week "8" isn.t from 0 to 7<\/code>/the day of the week "8" isn\x27t from 0 to 6<\/code>/' \
    go test -count=1 ./internal/readme
control "the scheduling page lists a silent example that reports" docs/scheduling.md \
    's/s\.Call\("report", run\)\.Cron\(expr\)/s.Call("report", run).Cron("* * *")/' \
    go test -count=1 ./internal/readme
control "the scheduling page shows two spaces as one" docs/scheduling.md \
    's/"0 0 &nbsp;\* \*" needs five fields/"0 0 * *" needs five fields/' \
    go test -count=1 ./internal/readme
control "a page writes two spaces that HTML shows as one" docs/scheduling.md \
    's/"0 0 &nbsp;\* \*" needs five fields/"0 0  * *" needs five fields/' \
    go test -count=1 ./internal/readme
control "the README names another framework version" README.md \
    's/mirror `go\.laravel\.com` `v0\.3\.0`/mirror `go.laravel.com` `v0.2.0`/' \
    go test -count=1 -run Version ./internal/readme
control "testdata requires another framework version" testdata/go.mod \
    's/go\.laravel\.com v0\.3\.0/go.laravel.com v0.2.0/' \
    go test -count=1 -run Version ./internal/readme
control "a second want has no case of its own" testdata/model/column/column.go \
    's/"name", "nme"\) \}, (\s*\/\/ want `User has no column "emal"[^`]*`) `User has no column "nme"/"name", "nmz") }, $1 `User has no column "nmz"/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control "the README's Overview shows another column" README.md \
    's/app\/app\.go:27:8:/app\/app.go:27:9:/' \
    go test -count=1 -run Overview ./internal/readme
control "a role is added without a case in column" internal/model/calls/calls.go \
    's/\tCountOperator\n\)/\tCountOperator\n\tLaterRole\n)/' \
    go test -count=1 -run TestEveryRoleIsKnown ./internal/model/check
control "HasWith goes on past Relate without its keys" internal/model/check/check.go \
    's/return passed && c\.Name == "Relate" && ch\.relates\(m, first\)/return passed \&\& c.Name == "Relate"/' \
    go test -tags leanmodel -count=1 -run TestFactoryAgreesWithLean ./internal/model/check
control "a factory of a join row is checked at Create" internal/model/check/check.go \
    's/ \|\| c\.AtCreate && m\.JoinRow \{/ {/' \
    go test -tags leanmodel -count=1 -run TestFactoryAgreesWithLean ./internal/model/check
control "HasWith calls only Relate" internal/model/calls/calls.go \
    's/"HasWith":    \{calls: \[\]string\{"Relate", "AttachWith"\}\}/"HasWith":    {calls: []string{"Relate"}}/' \
    go test -count=1 -run TestFactoryRowsAreTheFrameworksCalls ./internal/model/calls
control "the factory chain goes on past a call that may panic" internal/model/check/check.go \
    's/(if !ch\.run\(\) \{\n\t+)break/${1}continue/' \
    go test -tags leanmodel -count=1 -run TestFactoryAgreesWithLean ./internal/model/check
control "a null local key stops HasWith at Relate" internal/model/check/check.go \
    's/case nullKey:\n\t\treturn true/case nullKey:\n\t\treturn false/' \
    go test -tags leanmodel -count=1 -run TestFactoryAgreesWithLean ./internal/model/check
control "a driver.Valuer key is taken as known" internal/model/check/check.go \
    's/case unknownKey:\n\t\treturn false/case unknownKey:\n\t\treturn true/' \
    go test -tags leanmodel -count=1 -run TestFactoryAgreesWithLean ./internal/model/check
control "a uuid.UUID key is taken as a driver.Valuer" internal/model/check/check.go \
    's/n\.Obj\(\)\.Name\(\) == "UUID" \{/n.Obj().Name() == "UUID" \&\& false {/' \
    go test -count=1 -run TestAnalyzer ./modelrelation
control --lean "the Lean model's factory words differ from the framework's" proof/Main.lean \
    's/but a through relationship only reads/but a through relationship reads/' \
    go test -tags leanmodel -count=1 -run TestFactoryMessagesAreTheFrameworks ./internal/model/check
control --lean "the Lean model's Associated reads a join row" proof/LaravelGoLint/Factory/Relation.lean \
    's/  \| \.associated \| \.relate => true/  | .relate => true/' \
    go test -tags factoryoracle -count=1 -run TestLeanRuntimeAgreesWithTheFramework ./internal/model/check
# Every proof still builds with this bug: only the runtime oracle, which
# holds an other to the framework's words at its step, catches it.
control --lean "the Lean model's read passes a Problem off as unread" proof/LaravelGoLint/Factory/Relation.lean \
    's/  \| \.problem _ => \.panic \(\.problem t\)/  | .problem _ => .other (.unread t)/' \
    go test -tags factoryoracle -count=1 -run TestLeanRuntimeAgreesWithTheFramework ./internal/model/check
# Each of the three steps that read a type as unread, given another
# reason. The proofs build, and the runtime oracle holds an unread to the
# framework's panic on Loop's tag.
control --lean "the Lean model's read gives an unread type another reason" proof/LaravelGoLint/Factory/Relation.lean \
    's/  \| \.unread => \.other \(\.unread t\)/  | .unread => .other .localKey/' \
    go test -tags factoryoracle -count=1 -run TestLeanRuntimeAgreesWithTheFramework ./internal/model/check
control --lean "the Lean model's model function gives an unread M another reason" proof/LaravelGoLint/Factory/Relation.lean \
    's/  \| \.unread => \.other \(\.unread m\)\n  \| s =>/  | .unread => .other .localKey\n  | s =>/' \
    go test -tags factoryoracle -count=1 -run TestLeanRuntimeAgreesWithTheFramework ./internal/model/check
control --lean "the Lean model's Create gives an unread M another reason" proof/LaravelGoLint/Factory/Relation.lean \
    's/  \| \.unread => \.other \(\.unread m\)\n  \| \.joinRow _ => \.panic \(\.takesModel \.create m\)/  | .unread => .other .localKey\n  | .joinRow _ => .panic (.takesModel .create m)/' \
    go test -tags factoryoracle -count=1 -run TestLeanRuntimeAgreesWithTheFramework ./internal/model/check
control "the oracle predicts requireID for an int64 key" internal/model/check/runtime_oracle_test.go \
    's/key != "int64" && key != "\*int64"/key != "*int64"/' \
    go test -tags factoryoracle -count=1 -run TestLeanRuntimeAgreesWithTheFramework ./internal/model/check
# The schedule area. The analyzer's fixtures catch a bug that changes a
# report a case shows; the diff with the Lean
# model catches one that only generated chains reach.
control "a cron step of zero is taken" internal/schedule/cron/cron.go \
    's/if err != nil \|\| n < 1 \{/if err != nil || n < 0 {/' \
    go test -count=1 ./schedule
control "a step to the largest int panics" internal/schedule/cron/cron.go \
    's/if step > math\.MaxInt-l \{/if step >= math.MaxInt-l {/' \
    go test -count=1 ./schedule
control "the day field keeps its L" internal/schedule/cron/cron.go \
    's/if !strings\.EqualFold\(item, "L"\) \{/if true {/' \
    go test -tags leanmodel -count=1 -run TestScheduleAgreesWithLean ./internal/schedule/chain
control "a field a method left empty is parsed" internal/schedule/cron/cron.go \
    's/\t\tif text == "" \{/\t\tif text == "" \&\& false {/' \
    go test -count=1 ./schedule
control "a time it can't read doesn't silence the task" internal/schedule/chain/chain.go \
    's/(func \(st \*state\) time\(call int, s maybe\[string\], writes bool\) \{\n\tif !s\.known \{\n)\t\tst\.failWith\(silentFail, cron\.Problem\{\}, 0\)\n/$1/' \
    go test -tags leanmodel -count=1 -run TestScheduleAgreesWithLean ./internal/schedule/chain
control "a Cron it can't read doesn't silence the task" internal/schedule/chain/chain.go \
    's/(case cronOp:\n\t\tif !o\.s\.known \{\n)\t\t\tst\.failWith\(silentFail, cron\.Problem\{\}, 0\)\n/$1/' \
    go test -count=1 ./schedule
control "a later fail replaces the first" internal/schedule/chain/chain.go \
    's/if st\.fail == noFail \{/if st.fail != silentFail {/' \
    go test -count=1 ./schedule
control "the scheduler's own commands pass the kind checks" internal/schedule/chain/chain.go \
    's/return st\.kind != runCommand \|\| !strings\.HasPrefix\(st\.command\.v, "schedule:"\)/return true/' \
    go test -count=1 ./schedule
control "a pointer job's task is named without its star" internal/schedule/chain/chain.go \
    's/star, t = "\*", p\.Elem\(\)/t = p.Elem()/' \
    go test -count=1 ./schedule
control "a single quote doesn't quote a command's word" internal/schedule/chain/chain.go \
    "s/case r == '\\\\'' \\|\\| r == '\"':/case r == '\"':/" \
    go test -count=1 ./schedule
control "EveryTwoHours writes a step of zero" internal/schedule/chain/chain.go \
    's/"EveryTwoHours":      \{\{"0", "0"\}, \{"1", "\*\/2"\}\}/"EveryTwoHours":      {{"0", "0"}, {"1", "*\/0"}}/' \
    go test -tags leanmodel -count=1 -run TestScheduleAgreesWithLean ./internal/schedule/chain
control "YearlyOn swaps its month and day" internal/schedule/chain/chain.go \
    's/set\(2, a\.itoa\(x\[1\]\)\), timeOf\(x\[2\]\), set\(3, a\.itoa\(x\[0\]\)\)/set(2, a.itoa(x[0])), timeOf(x[2]), set(3, a.itoa(x[1]))/' \
    go test -tags leanmodel -count=1 -run TestScheduleAgreesWithLean ./internal/schedule/chain
control "a method in parentheses isn't unwrapped" internal/schedule/chain/chain.go \
    's/return ast\.Unparen\(call\.Fun\)\.\(\*ast\.SelectorExpr\)\n\}/return call.Fun.(*ast.SelectorExpr)\n}/' \
    go test -count=1 ./schedule
control "a call of several results is read as the arguments" internal/schedule/chain/chain.go \
    's/if !ok \|\| spread\(info, call\) \{/if !ok {/' \
    go test -count=1 ./schedule
control "a method the table doesn't hold writes nothing" internal/schedule/chain/chain.go \
    's/steps, ok := opsOf\(a, call\)\n\t\tif !ok \{/steps, ok := opsOf(a, call)\n\t\tif !ok \&\& false {/' \
    go test -count=1 -run TestAnalyzeIsSilentPastAMethodTheTableDoesntHold ./internal/schedule/chain
control "a chain on any schedule is read" internal/schedule/chain/chain.go \
    's/if !ok \|\| receiver\(pass\.TypesInfo, calls\[0\]\) != s \{/if !ok {/' \
    go test -count=1 ./schedule
control "a chain in a closure of the schedule function is read" internal/schedule/chain/chain.go \
    's/\t\t\tcase \*ast\.FuncLit:\n\t\t\t\treturn false\n//' \
    go test -count=1 ./schedule
control "a deferred chain isn't read" internal/schedule/chain/chain.go \
    's/\t\t\tcase \*ast\.DeferStmt:\n\t\t\t\tcall = n\.Call\n//' \
    go test -count=1 ./schedule
control "a schedule parameter the function assigns is read" internal/schedule/chain/chain.go \
    's/\n\treturn found\n\}/\n\treturn false\n}/' \
    go test -count=1 ./schedule
control "a schedule the function overwrites through its parameter is read" internal/schedule/chain/chain.go \
    's/if star, ok := ast\.Unparen\(e\)\.\(\*ast\.StarExpr\); ok \{/if star, ok := ast.Unparen(e).(*ast.StarExpr); ok \&\& false {/' \
    go test -count=1 ./schedule
control "a function of any two parameters is a schedule function" internal/schedule/chain/chain.go \
    's/if !ok \|\| !isNamed\(info\.TypeOf\(typ\.Params\.List\[0\]\.Type\), "context", "Context"\) \{/if !ok {/' \
    go test -count=1 ./schedule
control "the table drops Blocking" internal/schedule/chain/chain.go \
    's/"Blocking":           nil, //' \
    go test -count=1 -run TestEveryTaskMethodIsInTheTable ./internal/schedule/chain
control "the analyzer's range words differ from the framework's" internal/schedule/cron/cron.go \
    "s/valueFormat    = \"the %s %q isn't from %d to %d\"/valueFormat    = \"the %s %q is not from %d to %d\"/" \
    go test -count=1 -run TestScheduleMessagesAreTheFrameworks ./internal/schedule/cron
control "the day of the week ends at 6" internal/schedule/cron/cron.go \
    's/\{name: "day of the week", min: 0, max: 7,/{name: "day of the week", min: 0, max: 6,/' \
    go test -count=1 -run TestFieldsAreTheFrameworks ./internal/schedule/cron
control "the oracle takes any error of Check as the schedule area's" testdata/oracle/schedule_test.go \
    's/return got, strings\.HasPrefix\(problem, "the cron expression "\) \|\| strings\.HasPrefix\(problem, "the time "\)/return got, len(problem) >= 0/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control "the oracle cuts the task's name at its first colon" testdata/oracle/schedule_test.go \
    's/problem, ok := strings\.CutPrefix\(got, "the task "\+tasks\[0\]\.Name\+": "\)/_, problem, ok := strings.Cut(strings.TrimPrefix(got, "the task "), ": ")/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
# The Lean model of the scheduler. Each bug builds: the proofs hold for
# any space table, name list, check order, or registry, since both sides
# share them. Only the runtime oracle, which runs the framework, sees it.
control --lean "the Lean model's spaces leave out U+3000" proof/LaravelGoLint/Schedule/Text.lean \
    's/  \| 0x1680 \| 0x2028 \| 0x2029 \| 0x202F \| 0x205F \| 0x3000 => true/  | 0x1680 | 0x2028 | 0x2029 | 0x202F | 0x205F => true/' \
    go test -tags scheduleoracle -count=1 -run TestLeanRuntimeAgreesWithTheFramework ./internal/schedule/chain
control --lean "the Lean model's Saturday is SAU" proof/LaravelGoLint/Schedule/Cron.lean \
    's/"FRI", "SAT"\]/"FRI", "SAU"]/' \
    go test -tags scheduleoracle -count=1 -run TestLeanRuntimeAgreesWithTheFramework ./internal/schedule/chain
control --lean "the Lean model's check reads the queue before the output" proof/LaravelGoLint/Schedule/Task.lean \
    's/    else if \(t\.kind = \.func ∨ t\.kind = \.job\) ∧ t\.output ≠ \[\] then \.other t\.name \.output\n    else if t\.kind ≠ \.job ∧ \(t\.queue ≠ \[\] ∨ t\.connection ≠ \[\]\) then \.other t\.name \.queue\n/    else if t.kind ≠ .job ∧ (t.queue ≠ [] ∨ t.connection ≠ []) then .other t.name .queue\n    else if (t.kind = .func ∨ t.kind = .job) ∧ t.output ≠ [] then .other t.name .output\n/' \
    go test -tags scheduleoracle -count=1 -run TestLeanRuntimeAgreesWithTheFramework ./internal/schedule/chain
control --lean "the Lean model's runtime drops a registered command" proof/Main.lean \
    's/\(commands\.map schedStr\)/((commands.drop 1).map schedStr)/' \
    go test -tags scheduleoracle -count=1 -run TestLeanRuntimeAgreesWithTheFramework ./internal/schedule/chain
control --lean "the Lean model calls a bad step a bad value" proof/Main.lean \
    's/      \| \.step t => \("step", t\)/      | .step t => ("value", t)/' \
    go test -tags leanmodel -count=1 -run TestScheduleAgreesWithLean ./internal/schedule/chain
control --lean "the Lean model's spaces leave out U+0085" proof/LaravelGoLint/Schedule/Text.lean \
    's/\| 0x20 \| 0x85 \| 0xA0/| 0x20 | 0xA0/' \
    go test -tags leanmodel -count=1 -run TestScheduleAgreesWithLean ./internal/schedule/chain
control --lean "the Lean model's atoi reads a number past the largest int" proof/LaravelGoLint/Schedule/Text.lean \
    's/    if -\(2 \^ 63\) ≤ v ∧ v ≤ maxInt then some v else none/    some v/' \
    go test -tags leanmodel -count=1 -run TestScheduleAgreesWithLean ./internal/schedule/chain
control "a struct type in parentheses isn't unwrapped" modeltag/modeltag.go \
    's/ast\.Unparen\(spec\.Type\)\.\(\*ast\.StructType\)/spec.Type.(*ast.StructType)/' \
    go test -count=1 ./modeltag
control "the tag oracle skips a struct type in parentheses" testdata/oracle/model_tag_test.go \
    's/ast\.Unparen\(spec\.Type\)\.\(\*ast\.StructType\)/spec.Type.(*ast.StructType)/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsOnExactlyTheTagsReported ./oracle'
control "a statement no test runs" internal/model/check/check.go \
    's/func \(ch \*checker\) findMorph\(\) \{\n/func (ch *checker) findMorph() {\n\tif ch == nil {\n\t\treturn\n\t}\n/' \
    ./coverage.sh
control "a proof skips the kernel's check" proof/LaravelGoLint/Core/Outcome.lean \
    's/\nnamespace LaravelGoLint\n/\nset_option debug.skipKernelTC true\n\nnamespace LaravelGoLint\n/' \
    ./proof/verify.sh
control "a proof file is not imported" proof/LaravelGoLint.lean \
    's/import LaravelGoLint\.Model\.Fields\n//' \
    ./proof/verify.sh
control "INVARIANTS.md states another total" proof/INVARIANTS.md \
    's/\| Total \| (\d+) \|/"| Total | ".($1+1)." |"/e' \
    python3 -I scripts/check-invariants.py
# The SITES.md controls also fix its Counts table, so that only the check
# of the sites can catch them.
control "a site has no row in SITES.md" proof/SITES.md \
    's/^\| `model\/relation\.go:952` .*\n//m; s/^(\| `model` \| )(\d+)( \| \d+ \| \d+ \| \d+ \| )(\d+)/$1.($2-1).$3.($4-1)/me; s/^(\| total \| )(\d+)( \| \d+ \| \d+ \| \d+ \| )(\d+)/$1.($2-1).$3.($4-1)/me' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
control "SITES.md has a row for a site that isn't there" proof/SITES.md \
    's/^(\| `model\/relation\.go:952` .*\n)/$1| `model\/relation.go:953` | panic | `"x"` | Internal | none |\n/m; s/^(\| `model` \| \d+ \| \d+ \| \d+ \| )(\d+)( \| )(\d+)/$1.($2+1).$3.($4+1)/me; s/^(\| total \| \d+ \| \d+ \| \d+ \| )(\d+)( \| )(\d+)/$1.($2+1).$3.($4+1)/me' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
control "a want is the words of no row of SITES.md" proof/SITES.md \
    's/^(\| `db\/scan\.go:114` .*\| )Reported \| modeltag: A6 \|$/$1Missed | MR9 |/m; s/^(\| `db` \| )(\d+)( \| )(\d+)/$1.($2-1).$3.($4+1)/me; s/^(\| total \| )(\d+)( \| )(\d+)/$1.($2-1).$3.($4+1)/me' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
control "the site list leaves out the imported packages" internal/sites/sites_test.go \
    's/\n\tfor _, p := range checked \{\n\t\tvisit\(p\)\n\t\}//' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
control "the site list leaves out the root package" internal/sites/sites_test.go \
    's/deps := \[\]\*packages\.Package\{root\}/deps := []*packages.Package{}/' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
control "a recorder's call isn't a site" internal/sites/sites_test.go \
    's/case recorder && i < len\(n\.Args\):/case false \&\& recorder \&\& i < len(n.Args):/' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
control "a recorder of a format parameter isn't found" internal/sites/sites_test.go \
    's/formatters = \[\]string\{[^}]*\}/formatters = []string{}/' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
control "a recorder through fmt.Sprint isn't found" internal/sites/sites_test.go \
    's/, "fmt\.Sprint", "fmt\.Sprintln"//' \
    go test -count=1 -run TestEnumerateFindsRecorders ./internal/sites
control "an Error method's words aren't sites" internal/sites/sites_test.go \
    's/if errorMethod && message\(r\)/if false \&\& errorMethod \&\& message(r)/' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
control "a local declaration ends a function's holders" internal/sites/sites_test.go \
    's/(\t+)case \*ast\.ValueSpec:\n/$1case *ast.DeclStmt:\n$1\tholders = nil\n$1case *ast.ValueSpec:\n/' \
    go test -count=1 -run TestEnumerateFindsRecorders ./internal/sites
control "a var declaration doesn't start a holder" internal/sites/sites_test.go \
    's/assign\(n, id, n\.Values\[i\]\)/_ = id/' \
    go test -count=1 -run TestEnumerateFindsRecorders ./internal/sites
control "a multiple assignment to a recorder's field is allowed" internal/sites/sites_test.go \
    's/(\t+)(case \*ast\.AssignStmt:\n)/$1$2$1\tif len(n.Lhs) != 1 {\n$1\t\tbreak\n$1\t}\n/' \
    go test -count=1 -run TestEnumerateFindsRecorders ./internal/sites
control "a composite literal may set a recorder's field" internal/sites/sites_test.go \
    's/case fields\[key\] && !inRecorder:/case false \&\& fields[key] \&\& !inRecorder:/' \
    go test -count=1 -run TestEnumerateFindsRecorders ./internal/sites
control "a want's second pattern isn't read" testdata/model/column/column.go \
    's/(\/\/ want `User has no column "emal"[^`]*` )`User has no column "nme"[^`]*`/$1`Unlisted words`/' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
control "a wrapper's inner words aren't checked" testdata/schedule/cron/receiver.go \
    's/(\/\/ want `the task emails:send: )the cron expression[^`]*`/$1unlisted words`/' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
# The verify.sh controls build the proofs with their bug. Leave lglmodel
# built from the real files.
rebuild_lean

echo "ran $ran of $place controls (shard $shard)"
exit $failed

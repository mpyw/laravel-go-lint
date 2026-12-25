#!/usr/bin/env bash
# Seeds known bugs one at a time and requires a check to catch each one.
# A check that still passes with its bug seeded proves nothing, so this
# fails when one does, or when a bug no longer applies to the code.
# It prints a line as each control finishes, with its time, then the
# outcomes in file order. A check that times out is INCONCLUSIVE, not caught.
#
# It runs the framework's code, through the tests. Run it where that is
# allowed. It needs the Lean model built: cd proof && lake build.

set -uo pipefail
cd "$(dirname "$0")/.."

export LGL_LEAN_MODEL="$PWD/proof/.lake/build/bin/lglmodel"
export LGL_ORACLE_SEEDS=3
# A control asks only whether a test fails, so none makes its case smaller.
export RAPID_SHRINKTIME=0s
# Nor does one need the tests after the first that fails.
export GOFLAGS="${GOFLAGS:+$GOFLAGS }-failfast"

# LGL_CONTROLS_PLACES, such as "12 7 40", runs only the controls at these places
# in this file, counting from 1, and starts them in this order. CI's plan,
# scripts/plan-controls.py, gives each shard its own, and names the shard in
# LGL_CONTROLS_SHARD. Some controls edit a file in place, so shards run in
# parallel only in checkouts of their own, as CI's jobs are. Unset, all run.
places=${LGL_CONTROLS_PLACES:-}
if ! [[ $places =~ ^([1-9][0-9]*( |$))*$ ]]; then
    echo "LGL_CONTROLS_PLACES is $places, not a list of places, such as 12 7 40" >&2
    exit 2
fi
shard=${LGL_CONTROLS_SHARD:-1/1}
# LGL_CONTROLS_FILTER, a bash regex, runs only those of these controls whose
# name, file, bug or command it matches, such as suggest\.go|Name\.lean.
filter=${LGL_CONTROLS_FILTER:-}
# LGL_CONTROLS_JOBS is how many controls on Go files run at once. The
# default is the number of CPUs.
jobs_max=${LGL_CONTROLS_JOBS:-$(getconf _NPROCESSORS_ONLN 2>/dev/null || echo 2)}
if ! [[ $jobs_max =~ ^[1-9][0-9]*$ ]]; then
    echo "LGL_CONTROLS_JOBS is $jobs_max, not a positive number" >&2
    exit 2
fi

# Colors on a terminal and in GitHub Actions, unless NO_COLOR is set.
c_green= c_red= c_yellow= c_dim= c_off=
if [ -z "${NO_COLOR:-}" ] && { [ -t 1 ] || [ "${GITHUB_ACTIONS:-}" = true ]; }; then
    c_green=$'\033[32m' c_red=$'\033[1;31m' c_yellow=$'\033[33m' c_dim=$'\033[2m' c_off=$'\033[0m'
fi

# Each control writes its outcome to $work/<place>, then the seconds it took to
# $work/<place>.secs. A line is printed as each finishes, and the outcomes in
# the order of this file once all have.
work=$(mktemp -d)
place=0 finished=0 start=$SECONDS
running=()

# heavy <command> says whether the command takes 5 to 7 GB of memory, since it
# loads every fixture or every example. A CI runner has 16, and dies when a step
# needs more, so only one of them runs at a time. The others take up to 2.7, as
# internal/model/schema and internal/search/declared do with schemaoracle, so
# three of them fit beside a heavy one. /usr/bin/time -l, or -v on Linux, gives
# the largest process of a command.
heavy() {
    [[ $* =~ TestDocsExamplesReport|TestNoWantLeavesOutAHint|TestNoAnalyzerPanicsOnTheFixtures|TestNoAnalyzerReportsAnotherForm|coverage\.sh ]] ||
        [[ $* != *" -run "* && $* =~ \./(\.\.\.|analyzers|internal/(readme|oddcode|correct))/?$ ]]
}

# control [--lean | --in-place] <name> <file> <perl substitution> <command that must fail>
#
# This only notes the control, by its place in this file. The loops at the end
# run it.
#
# A bug in a Go file is never written to the checkout. The edited copy reaches
# the go command through -overlay, set in GOFLAGS so that the go commands the
# tests start build it too. So controls on Go files run in parallel: they are
# of the kind light, or heavy, of which one runs at a time.
#
# A bug in any other file is written in place, so its kind is alone: it runs
# when nothing else does. So does a bug in a Go file marked --in-place, whose
# check reads the file from disk rather than building it, which -overlay
# doesn't reach: a fixture whose want comments the analyzers and the oracle
# read, a file a test parses, or a file coverage.sh measures.
#
# With --lean, the bug is in the Lean model. lglmodel is built with it,
# and the bug must still build, so that the command catches it, not lake
# build. Then lglmodel is built again from the restored file, so that
# later controls run the real model.
kinds=() calls=()
control() {
    place=$((place + 1))
    if [ -n "$filter" ] && ! [[ "$*" =~ $filter ]]; then
        return
    fi
    local kind=alone lean=false call
    if [ "$1" = --lean ]; then
        lean=true
    elif [ "$1" != --in-place ] && [[ $2 == *.go ]]; then
        kind=light
        if heavy "${@:4}"; then
            kind=heavy
        fi
    fi
    if [ -n "${LGL_CONTROLS_LIST:-}" ]; then
        printf '%s\037' "$kind" "$@"
        printf '\036'
        return
    fi
    if [[ $1 == --* ]]; then
        shift
    fi
    if [ "$kind" = alone ]; then
        printf -v call '%q ' in_place_control "$lean" "$@"
    else
        printf -v call '%q ' overlay_control "$@"
    fi
    kinds[place]=$kind calls[place]=$call
}

# begin <place> runs the control at a place, which timed reads.
begin() {
    place=$1
    eval "timed ${calls[place]}"
}

# timed <function> <args> runs a control, writing its outcome and the seconds
# it took.
timed() {
    local t0=$SECONDS
    "$@" >"$work/$place" 2>&1
    echo $((SECONDS - t0)) >"$work/$place.secs"
}

# print_finished prints a line for each running control that has finished.
print_finished() {
    local p line still=()
    for p in ${running[@]+"${running[@]}"}; do
        if [ ! -f "$work/$p.secs" ]; then
            still+=("$p")
            continue
        fi
        finished=$((finished + 1))
        if [ ! -s "$work/$p" ]; then
            echo "BROKEN control $p: it wrote no outcome" >"$work/$p"
        fi
        while IFS= read -r line; do
            progress "$(colored "${line%% *}")" "${line#* }  ${c_dim}$(cat "$work/$p.secs")s${c_off}"
        done <"$work/$p"
    done
    running=(${still[@]+"${still[@]}"})
}

# progress <kind> <text> prints a line with the count of finished controls and
# the time since the start.
progress() {
    local secs=$((SECONDS - start))
    printf '%s%*d/%d  %d:%02d%s  %-12s  %s\n' "$c_dim" "${#total}" "$finished" "$total" \
        $((secs / 60)) $((secs % 60)) "$c_off" "$1" "$2"
}

colored() {
    case $1 in
    caught) printf '%s%-12s%s' "$c_green" "$1" "$c_off" ;;
    MISSED) printf '%s%-12s%s' "$c_red" "$1" "$c_off" ;;
    *) printf '%s%-12s%s' "$c_yellow" "$1" "$c_off" ;;
    esac
}

# seed <name> <file> <perl substitution> <copy> writes the file with the bug to
# copy. It prints why the control proves nothing when the bug does not apply.
seed() {
    local name="$1" file="$2" subst="$3" copy="$4"
    if [ ! -f "$file" ]; then
        echo "BROKEN $name: no file $file"
        return 1
    fi
    cp "$file" "$copy"
    perl -0pi -e "$subst" "$copy"
    if cmp -s "$file" "$copy"; then
        echo "INCONCLUSIVE $name: the bug no longer applies to $file"
        return 1
    fi
}

# check <name> <log> <command> runs the command that must fail. A test that
# times out also fails, but proves nothing about the bug. Neither does one that
# the bug keeps from building.
check() {
    local name="$1" log="$2"
    shift 2
    if "$@" >"$log" 2>&1; then
        echo "MISSED $name: the check passed with the bug seeded"
    elif grep -q 'test timed out after' "$log"; then
        echo "INCONCLUSIVE $name: the check timed out, so it proves nothing"
    elif grep -qE '\[(build|setup) failed\]' "$log"; then
        echo "BROKEN $name: the code doesn't build with the bug, so the compiler catches it, not the check"
    else
        echo "caught $name"
    fi
}

overlay_control() {
    local name="$1" file="$2" subst="$3"
    shift 3
    local dir copy
    dir=$(mktemp -d "$work/overlay.XXXXXX")
    copy="$dir/$(basename "$file")"
    seed "$name" "$file" "$subst" "$copy" || return
    printf '{"Replace":{"%s":"%s"}}\n' "$PWD/$file" "$copy" >"$dir/overlay.json"
    export GOFLAGS="${GOFLAGS:+$GOFLAGS }-overlay=$dir/overlay.json"
    check "$name" "$dir/log" "$@"
}

in_place_control() {
    local lean="$1" name="$2" file="$3" subst="$4"
    shift 4
    local seeded
    seeded=$(mktemp "$work/seeded.XXXXXX")
    seed "$name" "$file" "$subst" "$seeded" || return
    pending_file=$file pending_backup=$(mktemp "$work/backup.XXXXXX")
    cp "$file" "$pending_backup"
    cp "$seeded" "$file"
    if $lean && ! rebuild_lean; then
        echo "BROKEN $name: the Lean model doesn't build with the bug, so lake build catches it, not the check"
    else
        check "$name" "$seeded.log" "$@"
    fi
    restore_pending
    if $lean && ! rebuild_lean; then
        echo "BROKEN $name: the Lean model doesn't build once $file is restored"
    fi
}

rebuild_lean() { (cd proof && lake build lglmodel >/dev/null 2>&1); }

# restore_pending puts back the file a control edits in place. The trap runs it
# when the script stops, so an interrupted run leaves no bug seeded.
pending_file= pending_backup=
restore_pending() {
    if [ -n "$pending_file" ]; then
        cp "$pending_backup" "$pending_file"
        pending_file= pending_backup=
    fi
}
cleanup() {
    restore_pending
    if [ -n "$work" ] && [ -d "$work" ]; then
        rm -r -- "$work"
    fi
}
trap cleanup EXIT
trap 'kill $(jobs -p) 2>/dev/null; wait; cleanup; exit 130' INT TERM

controls() {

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
# The hints after the framework's words.
control "a hint changes a word of the framework's" internal/hint/hint.go \
    's/words \+= " \(" \+ hint/words = words[:len(words)-1] + " (" + hint/' \
    go test -count=1 ./notification
control "words that aren't known have a hint" internal/hint/hint.go \
    's/if words == "" \{/if false {/' \
    go test -count=1 ./internal/hint
control "an empty hint has parentheses" internal/hint/hint.go \
    's/if hint != "" \{/if true {/' \
    go test -count=1 ./internal/hint
control --in-place "a want has a wrong word of the framework's before a hint" testdata/event/channel/channel.go \
    's/(sends \\\*sms\\\.Text: register )the( channel[^\n]*\(\?<hint> \\\(remove)/$1a$2/' \
    sh -c 'cd testdata && go test -count=1 -run TestANotificationThatCantBeDeliveredPanics ./oracle'
control --in-place "a want's hint holds a word of the framework's" testdata/event/channel/channel.go \
    's/(sends \\\*sms\\\.Text: [^\n]* channel to) Options\\\.NotificationChannels\(\?<hint>( \\\(remove)/$1(?<hint> Options\\.NotificationChannels$2/' \
    sh -c 'cd testdata && go test -count=1 -run TestANotificationThatCantBeDeliveredPanics ./oracle'
control --in-place "a want leaves out a hint" testdata/event/channel/channel.go \
    's/\(\?<hint> \\\(remove the &: a channel sends sms\\\.Text\\\)\)\$`/`/' \
    go test -count=1 -run TestNoWantLeavesOutAHint ./analyzers
control "the hint of a want needs no end" internal/want/want.go \
    's/ \|\| !anchored \{/ || !anchored \&\& false {/' \
    go test -count=1 -run TestHintlessTakesOffAHintOnly ./internal/want
control "a hint of a want starts with a word of the framework's" internal/want/want.go \
    's/!strings\.HasPrefix\(text, " \("\) \|\| //' \
    go test -count=1 -run TestHintlessTakesOffAHintOnly ./internal/want
control "a hint of a want ends with a word of the framework's" internal/want/want.go \
    's/ \|\| !strings\.HasSuffix\(text, "\)"\)//' \
    go test -count=1 -run TestHintlessTakesOffAHintOnly ./internal/want
control --in-place "the oracle takes off hints in another way than the site list" testdata/oracle/hint_test.go \
    's/ \|\| !anchored \{/ || !anchored \&\& false {/' \
    go test -count=1 -run TestTheOracleTakesOffHintsTheSameWay ./internal/want
control "a value whose pointer has the method lacks it" internal/event/channel/channel.go \
    's/(PointerSignature\(t, c\.Method\) == "\(\) "\+c\.Route) \{/$1 \&\& false {/' \
    go test -count=1 ./notification
control "a slice of a type can have a method" internal/event/channel/channel.go \
    's/(named, ok := [^\n]*\n\t)if !ok \{/$1if !ok \&\& false {/' \
    go test -count=1 ./notification
control "a pointer with a name can have a method" internal/event/channel/channel.go \
    's/case \*types\.Pointer, \*types\.Interface:/case *types.Interface:/' \
    go test -count=1 ./notification
control "a pointer to an interface can have a method" internal/event/channel/channel.go \
    's/case \*types\.Pointer, \*types\.Interface:/case *types.Pointer:/' \
    go test -count=1 ./notification
control "a method of an embedded type is the notifiable's own" internal/event/channel/channel.go \
    's/if len\(index\) != 1 \{/if len(index) == 0 {/' \
    go test -count=1 ./notification
control "a type with a field of a method's name can have the method" internal/event/channel/channel.go \
    's/if _, ok := obj\.\(\*types\.Func\); !ok \{/if obj == nil {/' \
    go test -count=1 ./notification
control "a nil has a message to send" internal/event/message/message.go \
    's/(func unsent[^\n]*\n\t)if message\.IsNil\(\) \{/$1if false {/' \
    go test -count=1 ./notification
control "a pointer in a variable has an & to remove" internal/event/message/message.go \
    's/if address, ok := [^\n]* \{/if fix != "" {/' \
    go test -count=1 ./notification
control "a text with a type of its own goes in a slack.Route" internal/event/route/route.go \
    's/ && jobtype\.Spell\(t\) == "string"//' \
    go test -count=1 ./notification
control "the text of any route goes in a slack.Route" internal/event/route/route.go \
    's/c\.Name == "slack" && //' \
    go test -count=1 ./notification
control "a report on a method names only the event that embeds it" internal/queue/jobtype/jobtype.go \
    's/case sameName\(declarer, t\) &&/case declarer != nil \&\&/' \
    go test -count=1 ./event
control "a pointer declares the methods with a pointer receiver" internal/queue/jobtype/jobtype.go \
    's/(func Declarer[^\n]*\n[^\n]*\n[^\n]*; ok) \{/$1 \&\& false {/' \
    go test -count=1 ./event
control "a column that a search names is Latest's own" internal/search/declared/declared.go \
    's/if unnamed != "" \{/if unnamed != "" || true {/' \
    go test -count=1 ./searchquery
control "a search that names a column names none" internal/search/column/column.go \
    's/if len\(c\.Args\) == 0 \{\n\t\t\tunnamed/if true {\n\t\t\tunnamed/' \
    go test -count=1 ./searchquery
control "any path of a list is the root of a disk" internal/infra/path/path.go \
    's/takes == orRoot && strings\.Trim\(path, "\/"\) == ""/takes == orRoot/' \
    go test -count=1 ./storagepath
control "the path of a file is the root of a disk" internal/infra/path/path.go \
    's/paths\[0\]\.takes == orRoot && strings/strings/' \
    go test -count=1 ./storagepath
control "a file is a directory below the root" internal/infra/path/path.go \
    's/strings\.Contains\(own\(name\), "Directory"\) && //' \
    go test -count=1 ./storagepath
control "any path of a directory is the root's" internal/infra/path/path.go \
    's/ && strings\.Trim\(path, "\.\/"\) == ""//' \
    go test -count=1 ./storagepath
control "a function of another package has paths in the table" internal/infra/path/path.go \
    's/\tcase len\(paths\) == 0:\n//' \
    go test -count=1 ./storagepath
control "the number of a menu's answer has to be parsed" internal/app/prompt/prompt.go \
    's/ && types\.Identical\(p\.answer, types\.Typ\[types\.String\]\)//' \
    go test -count=1 ./consoleprompt
control "a check of any basic type parses a number" internal/app/prompt/prompt.go \
    's/ && basic\.Info\(\)&types\.IsNumeric != 0/ \&\& basic != nil/' \
    go test -count=1 ./consoleprompt
control "a check of an interface is one of a basic type" internal/app/prompt/prompt.go \
    's/if ok && basic\.Info/if (ok || true) \&\& basic.Info/' \
    go test -count=1 ./consoleprompt
control "a function without a context has one to use" internal/app/work/work.go \
    's/case own == nil:\n(\t+return c\.request)/case false:\n$1/' \
    go test -count=1 ./backgroundctx
control "the context of work has a name" internal/app/work/work.go \
    's/case unnamed\(own\):/case false:/' \
    go test -count=1 ./backgroundctx
control "model.Query makes each query" internal/appcontext/receiver/receiver.go \
    's/state == "go\.laravel\.com\/model\.Query" && //' \
    go test -count=1 ./appcontext
control "model.Query makes what each panic names" internal/appcontext/receiver/receiver.go \
    's/ && name == table\.Query \{/ {/' \
    go test -count=1 ./appcontext
control "a function that is called where it is made has a name" internal/appcontext/receiver/receiver.go \
    's/; isVariable \{/; isVariable || true {/' \
    go test -count=1 ./appcontext
control "the cache joins a transaction" internal/appcontext/entry/entry.go \
    's/if name != table\.Query && [^\n]* \{/if false {/' \
    go test -count=1 ./appcontext
control "a function of db joins no transaction" internal/appcontext/entry/entry.go \
    's/ && !strings\.HasPrefix\(name, "db\."\)//' \
    go test -count=1 ./appcontext
control "a declared function is a transaction's" internal/appcontext/entry/entry.go \
    's/(work, ok := [^\n]*\n\t)if !ok \{/$1if false {/' \
    go test -count=1 ./appcontext
control "a function in a variable is a transaction's" internal/appcontext/entry/entry.go \
    's/(opener, ok := [^\n]*\n\t)if !ok \{/$1if false {/' \
    go test -count=1 ./appcontext
control "a function that any other takes is a transaction's" internal/appcontext/entry/entry.go \
    's/ \|\| !strings\.HasPrefix\(fn\.FullName\(\), "go\.laravel\.com\/db\.Transaction"\)//' \
    go test -count=1 ./appcontext
control "a function that is called at once is given to one" internal/appcontext/entry/entry.go \
    's/if fn == nil \|\| !strings/if !strings/' \
    go test -count=1 ./appcontext
control "a transaction's context without a name can be passed" internal/appcontext/entry/entry.go \
    's/if len\(own\) == 0 \|\| /if /' \
    go test -count=1 ./appcontext
control "a variable of the name of a transaction's context is it" internal/variable/variable.go \
    's/return seen == v\n/return seen != nil\n/' \
    go test -count=1 ./appcontext
control "a context that a function passes on has no transaction" internal/app/work/work.go \
    's/case !c\.replaces\(own, arg\):/case false:/' \
    go test -count=1 ./backgroundctx
control "the cache takes the transaction out of its context" internal/app/work/work.go \
    's/if from == nil \|\| slices\.Contains\(c\.over, from\) \{/if from == nil {/' \
    go test -count=1 ./backgroundctx
control "a transaction in the work lends no context" internal/app/work/work.go \
    's/; opens \|\| to\.inside \{/; to.inside {/' \
    go test -count=1 ./backgroundctx
control "a request has an ended transaction" internal/app/work/work.go \
    's/; !ok && !ended\.Is\(from\.Type\(\), ended\.Request\) \{/; !ok {/' \
    go test -count=1 ./backgroundctx
control "a work's context has its name anywhere" internal/app/work/work.go \
    's/case (!variable\.Names\([^\n]*):/case $1 \&\& false:/' \
    go test -count=1 ./backgroundctx
control "a context that is assigned is the one that was given" internal/variable/variable.go \
    's/ && !Changed\(pass\.TypesInfo, code, v\)\n\}\n$/\n}\n/' \
    go test -count=1 ./backgroundctx
control "a goroutine ends before its transaction" internal/appcontext/entry/entry.go \
    's/(\.\(\*ast\.GoStmt\); ok) \{/$1 \&\& false {/' \
    go test -count=1 ./appcontext
control "a message from a channel has an & to remove" internal/event/message/message.go \
    's/ && address\.Op == token\.AND \{/ \&\& address != nil {/' \
    go test -count=1 ./notification
control "a type of another module can have a method" internal/event/channel/channel.go \
    's/if !hint\.Editable\(pass, named\) \{/if false {/' \
    go test -count=1 ./notification
control "an interface without a name can be edited" internal/queue/jobtype/jobtype.go \
    's/case hint\.Editable\(pass, declarer\) && [^\n]*:/case true:/' \
    go test -count=1 ./event
control "an event without a name can declare a method" internal/queue/jobtype/jobtype.go \
    's/(\n\t)case hint\.Editable\(pass, t\) && /$1case /' \
    go test -count=1 ./event
control "a type of any module is the user's" internal/hint/hint.go \
    's/return path == module \|\| strings\.HasPrefix\(path, module\+"\/"\)/return path != "" || strings.HasPrefix(path, module)/' \
    go test -count=1 ./internal/hint
control "a module whose name starts with the user's is the user's" internal/hint/hint.go \
    's/module\+"\/"/module/' \
    go test -count=1 ./internal/hint
control "a type that Go declares has a package" internal/hint/hint.go \
    's/if pkg == nil \{/if false {/' \
    go test -count=1 ./internal/hint
control "a pass without a module has one" internal/hint/hint.go \
    's/if pass\.Module != nil && /if /' \
    go test -count=1 ./internal/hint
control "a hook may have type parameters" internal/model/schema/hook.go \
    's/sig\.TypeParams\(\)\.Len\(\) > 0 \|\| //' \
    go test -count=1 ./modelcolumn
control "a method that names a table may have type parameters" internal/model/schema/read.go \
    's/sig\.TypeParams\(\)\.Len\(\) > 0 \|\| //' \
    go test -count=1 ./modelcolumn
# What the reports on models and factories say to change.
control "a WithRequired is a With" internal/model/fix/fix.go \
    's/s\.Call\.Name == "With"/strings.HasPrefix(s.Call.Name, "With")/' \
    go test -count=1 ./modelrelation
control "a path past a morph_to relationship filters by another method" internal/model/fix/fix.go \
    's/"OrDoesntHave": "OrDoesntHaveWhere"/"OrDoesntHave": "DoesntHaveWhere"/' \
    go test -count=1 ./modelrelation
control "Has sets a key that the children lack" internal/model/fix/fix.go \
    's/if !s\.settable\(r\) \{\n\t\t\treturn ""/if false {\n\t\t\treturn ""/' \
    go test -count=1 ./modelrelation
control "a factory attaches a parent" internal/model/fix/fix.go \
    's/case s\.Call\.Factory != "" && own:/case false \&\& own:/' \
    go test -count=1 ./modelrelation
control "a factory's model has its key before Create" internal/model/fix/fix.go \
    's/if s\.Call\.Factory != "" \{\n\t\t\/\/ The factory/if false {\n\t\t\/\/ The factory/' \
    go test -count=1 ./modelrelation
control "a Relate outside a factory has a For" internal/model/fix/fix.go \
    's/if s\.Call\.Factory == "" \|\| !s\.usable\(given\) \|\| /if !s.usable(given) || /' \
    go test -count=1 ./modelrelation
control "the first of two relationships with one name takes a parent" internal/model/fix/fix.go \
    's/fits && m\.Relation\(r\.Name\) == r/fits/' \
    go test -count=1 ./modelrelation
control "a parent that is no model has a relationship" internal/model/fix/fix.go \
    's/case !s\.usable\(given\) \|\| /case /' \
    go test -count=1 ./modelrelation
control "the first of two relationships that fit a parent is meant" internal/model/fix/fix.go \
    's/ \|\| len\(parents\) > 1:/:/' \
    go test -count=1 ./modelrelation
control "Relate sets a key that the child lacks" internal/model/fix/fix.go \
    's/case !s\.settable\(r\):/case false:/' \
    go test -count=1 ./modelrelation
control "Relate links through a join table" internal/model/fix/fix.go \
    's/ && !r\.Kind\.Joined\(\):/:/' \
    go test -count=1 ./modelrelation
control "Has takes a model that exists" internal/model/fix/fix.go \
    's/case byFactory:/default:/; s/(For creates a parent"\n\t\}\n)\n\treturn ""/$1/' \
    go test -count=1 ./modelrelation
control "a Relate outside a factory has a factory to give" internal/model/fix/fix.go \
    's/(func \(s Site\) Children[^\n]*\n)\tif s\.Call\.Factory == ""/$1\tif false/' \
    go test -count=1 ./modelrelation
control "a function of another model is a type argument" internal/model/fix/fix.go \
    's/if s\.Call\.Name != "Related" \{/if false {/' \
    go test -count=1 ./modelrelation
control "AttachWith takes no name" internal/model/fix/fix.go \
    's/if named == cmp\.Or\(s\.Call\.Factory, s\.Call\.Name\) \{/if false {/' \
    go test -count=1 ./modelrelation
control "a slice of keys is a key" internal/model/fix/fix.go \
    's/case \*types\.Basic, \*types\.Array:/case *types.Basic, *types.Array, *types.Slice:/' \
    go test -count=1 ./modelrelation
control "any column near created_at holds a time" internal/model/fix/fix.go \
    's/case s\.columnIs\(near, isTime\):/case near != "":/' \
    go test -count=1 ./modelcolumn
control "any key grows with time" internal/model/fix/fix.go \
    's/case s\.columnIs\("id", isInteger\):/default:/; s/(such as "id"`\n\t\}\n)\n\treturn hint/$1/' \
    go test -count=1 ./modelcolumn
control "a join table has a key to set in the related model" internal/model/fix/fix.go \
    's/if r\.Kind\.Joined\(\) \{\n\t\treturn true/if false {\n\t\treturn true/' \
    go test -count=1 ./modelrelation
control "every relationship has the ID as its local key" internal/model/fix/fix.go \
    's/if key := r\.Option\("local_key"\); key != "" \{/if key := ""; key != "" {/' \
    go test -count=1 ./modelrelation
control "a text goes in a column of numbers" internal/model/fix/fix.go \
    's/if !ok \|\| !takes\(/if !ok || false \&\& !takes(/' \
    go test -count=1 ./modelrelation
control "a number goes only in a column of its size" internal/model/fix/fix.go \
    's/ \|\| isNumber\(field\) && isNumber\(value\)//' \
    go test -count=1 ./modelrelation
control "a text goes only in a column of its type" internal/model/fix/fix.go \
    's/ \|\| isText\(field\) && isText\(value\)//' \
    go test -count=1 ./modelrelation
control "a pointer to a column's type can't hold it" internal/model/fix/fix.go \
    's/takes\(pointee\(field\), /takes(field, /' \
    go test -count=1 ./modelrelation
control "the value in a pointer can't go in a column" internal/model/fix/fix.go \
    's/, pointee\(value\)\)/, value)/' \
    go test -count=1 ./modelrelation
control "the first of two inverses is meant" internal/model/fix/fix.go \
    's/if len\(fits\) != 1 \{/if len(fits) == 0 {/' \
    go test -count=1 ./modeltag
control "a belongs_to relationship is an inverse" internal/model/fix/fix.go \
    's/return r\.Kind != schema\.MorphTo \}/return false }/' \
    go test -count=1 ./modeltag
control "a relationship named as its column needs a longer column" internal/model/fix/fix.go \
    's/if strings\.HasSuffix\(r\.Name, "_id"\) \{/if false {/' \
    go test -count=1 ./modeltag
control "a field of another column can be added again" internal/model/fix/fix.go \
    's/if field != nil \|\| /if false \&\& field != nil || /' \
    go test -count=1 ./modeltag
control "any field has the column that is missing" internal/model/fix/fix.go \
    's/ \|\| lstr\.Snake\(name\) != column//' \
    go test -count=1 ./internal/model/fix
control "a morph_to relationship takes a foreign_key" internal/model/fix/fix.go \
    's/if r\.Kind == schema\.BelongsTo \{\n\t\t\/\/ A morph_to/if true {\n\t\t\/\/ A morph_to/' \
    go test -count=1 ./modeltag
control "a hook has a parameter without a name beside one with a name" internal/model/fix/fix.go \
    's/context\.Context, values db\.Values/context.Context, db.Values/' \
    go test -count=1 ./modelcolumn
control "a factory of a parent is one that exists" internal/model/check/check.go \
    's/c\.Related, !types\.Identical\(given, c\.Related\)\)/c.Related, false)/' \
    go test -count=1 ./modelrelation
control "a pointer to a parent is no model" internal/model/check/check.go \
    's/(\tgiven := [^\n]*\n\tif p, ok := given\.Underlying\(\)\.\(\*types\.Pointer\); ok) \{/$1 \&\& p == nil {/' \
    go test -count=1 ./modelrelation
control "a column that Latest gives itself is in the call" internal/model/check/check.go \
    's/if s\.expr == ast\.Expr\(ch\.call\.Expr\) \{/if false {/' \
    go test -count=1 ./modelcolumn
control "an unexported method can be a scope" modeltag/modeltag.go \
    's/if !ast\.IsExported\(name\) \{/if false {/' \
    go test -count=1 ./modeltag
control "a type of another module can have a scope" modeltag/modeltag.go \
    's/if hint\.Editable\(pass, related\) \{/if true {/' \
    go test -count=1 ./modeltag
control "a DetachFrom adds a link" internal/model/fix/fix.go \
    's/case !slices\.Contains\(attaches, s\.Call\.Name\) \|\| /case /' \
    go test -count=1 ./modelrelation
control "a model of another relationship is attached to this one" internal/model/fix/fix.go \
    's/return !s\.holds\(r, key\) \|\| /return /' \
    go test -count=1 ./modelrelation
control "a model that a join table can link is meant for the key" internal/model/fix/fix.go \
    's/return other\.Kind\.Joined\(\) && s\.holds\(other, key\)/return false/' \
    go test -count=1 ./modelrelation
control "a column that the model lacks can be updated" internal/model/fix/fix.go \
    's/if owner == nil \|\| !hasColumns\(owner, columns\) \{/if owner == nil {/' \
    go test -count=1 ./modelrelation
control "a child that is no model is a parent" internal/model/fix/fix.go \
    's/ \|\| !s\.usable\(given\) \|\| !s\.holds\(r, given\)/ || !s.holds(r, given)/' \
    go test -count=1 ./modelrelation
control "a child of another model is a parent" internal/model/fix/fix.go \
    's/ \|\| !s\.holds\(r, given\) \|\| slices/ || slices/' \
    go test -count=1 ./modelrelation
control "a child that Has takes is a parent" internal/model/fix/fix.go \
    's/return other\.Kind != schema\.BelongsTo && other\.Kind != schema\.MorphTo && s\.holds\(other, given\)/return false/' \
    go test -count=1 ./modelrelation
control "a child that can be a parent is a parent" internal/model/fix/fix.go \
    's/held == \(len\(parents\) > 0\)/!held \&\& len(parents) == 0/; s/case !held:/case len(parents) > 0:/' \
    go test -count=1 ./modelrelation
control "the time of the last change is close to that of the creation" internal/model/fix/fix.go \
    's/return c == "updated_at"/return false/' \
    go test -count=1 ./modelcolumn
control "a nil compares with an encrypted column" internal/model/encrypted/encrypted.go \
    's/return t\.Kind\(\) != types\.UntypedNil/return t.Kind() != types.Invalid/' \
    go test -count=1 ./modelcolumn
control "an empty text compares with an encrypted column" internal/model/encrypted/encrypted.go \
    's/return constant\.StringVal\(tv\.Value\) != ""/return true/' \
    go test -count=1 ./modelcolumn
control "a pointer to an encrypted value isn't read" internal/model/encrypted/encrypted.go \
    's/if p, ok := types\.Unalias\(t\)\.\(\*types\.Pointer\); ok \{/if p, ok := types.Unalias(t).(*types.Pointer); ok \&\& false {/' \
    go test -count=1 ./modelcolumn
control "a like compares with an encrypted column" internal/model/encrypted/encrypted.go \
    's/spec\.report, ok = operators\[operator\]/spec.report = operators[operator]/' \
    go test -count=1 ./modelcolumn
control "any column is encrypted" internal/model/encrypted/encrypted.go \
    's/if c\.Column == name && isEncrypted\(t\) \{/if c.Column == name \&\& t != nil {/' \
    go test -count=1 ./modelcolumn
control "a raw expression is compared as a value" internal/model/encrypted/encrypted.go \
    's/\n\treturn isEncrypted\(tv\.Type\)\n/\n\treturn tv.Type != nil\n/' \
    go test -count=1 ./modelcolumn
control "an order on an encrypted column has the fix of a hash" internal/model/encrypted/encrypted.go \
    's/not its value, since it" \+ cause\n/not its value, since it" + cause + hash\n/' \
    go test -count=1 ./modelcolumn
control "a rule on an encrypted column has the fix of a query" internal/model/encrypted/encrypted.go \
    's/since %s" \+ cause \+ query/since %s" + cause + hash/g' \
    go test -count=1 ./modelcolumn
control "a key in the related model belongs here" internal/model/fix/fix.go \
    's/if related != nil && related\.HasColumn\([^\n]*\{/if false {/' \
    go test -count=1 ./modeltag
# What the reports on jobs, workflows, channels, and JSON say to change.
control "an interface is the user's to change" internal/queue/jobtype/jobtype.go \
    's/ && !types\.IsInterface\(declarer\)//' \
    go test -count=1 ./queuejob
control "a job with a DebounceID is reported" internal/queue/debounce/debounce.go \
    's/methods\.Lookup\(nil, "DebounceID"\) != nil/false \&\& methods.Lookup(nil, "DebounceID") != nil/' \
    go test -count=1 ./queuejob
control "a job that another embeds is reported" internal/queue/debounce/debounce.go \
    's/ \|\| embedded\(pass, job\)//' \
    go test -count=1 ./queuejob
control "a debounced job that embeds a struct is reported" internal/queue/debounce/debounce.go \
    's/if field\.Embedded\(\) \{/if false \&\& field.Embedded() {/' \
    go test -count=1 ./queuejob
control "a field that JSON leaves out is one that a job stores" internal/queue/debounce/debounce.go \
    's/ && reflect\.StructTag\(s\.Tag\(i\)\)\.Get\("json"\) != "-"//' \
    go test -count=1 ./queuejob
control "a debounced job with two fields is reported" internal/queue/debounce/debounce.go \
    's/if len\(stored\) != 1 \{/if len(stored) == 0 {/' \
    go test -count=1 ./queuejob
control "a field that says who asked is the record" internal/queue/debounce/debounce.go \
    's/passes\(record, model\) \|\|/false \&\& passes(record, model) ||/' \
    go test -count=1 ./queuejob
control "a wait of zero debounces" internal/queue/debounce/debounce.go \
    's/constant\.Sign\(value\) > 0/constant.Sign(value) >= 0/' \
    go test -count=1 ./queuejob
control "a type without Handle is a debounced job" internal/queue/debounce/debounce.go \
    's/ \|\| !jobtype\.IsJob\(types\.NewPointer\(job\)\)//' \
    go test -count=1 ./queuejob
control "a JobOptions that the package calls is read" internal/queue/debounce/debounce.go \
    's/ \|\| jobtype\.Called\(pass, fn\) \{/ {/' \
    go test -count=1 ./queuejob
control "a user's ID is the record" internal/queue/debounce/debounce.go \
    's/ \|\| word == "user" && !model \{/ {/' \
    go test -count=1 ./queuejob
control "a word in capitals is a part of the next" internal/queue/debounce/debounce.go \
    's/ && \(i\+2 == len\(runes\) \|\| !unicode\.IsLower\(runes\[i\+2\]\)\)//' \
    go test -count=1 ./queuejob
control "the name of a field shows what a job works on" internal/queue/debounce/debounce.go \
    's/ \|\| !worksOn\(pass, job, name, model\) \{/ || !worksOn(pass, job, name, model) \&\& false {/' \
    go test -count=1 ./queuejob
control "a job that writes nothing works on its record" internal/queue/debounce/debounce.go \
    's/return written && !more/return written || !more/' \
    go test -count=1 ./queuejob
control "a Handle that calls other code works on its record alone" internal/queue/debounce/debounce.go \
    's/case !h\.loads\(n\) && !h\.harmless\(n\):/case false:/' \
    go test -count=1 ./queuejob
control "a Handle that loads many rows works on one" internal/queue/debounce/debounce.go \
    's/builder \+ "Exists"\}/builder + "Exists", builder + "Get"}/' \
    go test -count=1 ./queuejob
control "a write of another record is one of the field's" internal/queue/debounce/debounce.go \
    's/ && h\.holds\(call\.Args\[1\]\)//' \
    go test -count=1 ./queuejob
control "a query on another column finds the record" internal/queue/debounce/debounce.go \
    's/ && constant\.StringVal\(column\) == "id"/ \&\& constant.StringVal(column) != ""/' \
    go test -count=1 ./queuejob
control "a longer query finds the record" internal/queue/debounce/debounce.go \
    's/ && h\.name\(query\) == models\+"Query"//' \
    go test -count=1 ./queuejob
control "a field that Handle changes is the record" internal/queue/debounce/debounce.go \
    's/return h\.holds\(e\) \|\| h\.isField\(e\)/return h.holds(e)/' \
    go test -count=1 ./queuejob
control "a record that Handle replaces is the field's" internal/queue/debounce/debounce.go \
    's/return h\.holds\(e\) \|\| h\.isField\(e\)/return h.isField(e)/' \
    go test -count=1 ./queuejob
control "a read that is compared with nothing is reported" internal/queue/userless/userless.go \
    's/if asks\(pass\.TypesInfo, /if false \&\& asks(pass.TypesInfo, /' \
    go test -count=1 ./queuejob
control "a comparison with a text that isn't empty asks for an empty one" internal/queue/userless/userless.go \
    's/ && !filled\(info, n\.X\) && !filled\(info, n\.Y\)//' \
    go test -count=1 ./queuejob
control "the length of a text asks nothing" internal/queue/userless/userless.go \
    's/fn\.Name\(\) == "len"/fn.Name() == "none"/' \
    go test -count=1 ./queuejob
control "cmp.Or asks nothing" internal/queue/userless/userless.go \
    's/fn\.FullName\(\) == "cmp\.Or"/fn.FullName() == "cmp.None"/' \
    go test -count=1 ./queuejob
control "a switch asks nothing" internal/queue/userless/userless.go \
    's/n\.Tag != nil && given\(info, n\.Tag\)/false \&\& given(info, n.Tag)/' \
    go test -count=1 ./queuejob
control "an ai.Owner is no value of a read" internal/queue/userless/userless.go \
    's/ \|\| jobtype\.Spell\(t\) == "go\.laravel\.com\/ai\.Owner"//' \
    go test -count=1 ./queuejob
control "a job that sets its context again has no user" internal/queue/userless/userless.go \
    's/variable\.Changed\(pass\.TypesInfo, method\.Body, ctx\)/false \&\& variable.Changed(pass.TypesInfo, method.Body, ctx)/' \
    go test -count=1 ./queuejob
control "a middleware gives a job no user" internal/queue/userless/userless.go \
    's/if jobtype\.Method\(every, "Middleware"\) != nil \{/if false {/' \
    go test -count=1 ./queuejob
control "a Handle that the package calls has no user" internal/queue/userless/userless.go \
    's/ \|\| jobtype\.Called\(pass, fn\.Origin\(\)\) \{/ {/' \
    go test -count=1 ./queuejob
control "any context of a job has no user" internal/queue/userless/userless.go \
    's/isName && pass\.TypesInfo\.Uses\[id\] == ctx \{/isName \&\& id != nil {/' \
    go test -count=1 ./queuejob
control "a type with JobOptions is no job" internal/queue/userless/userless.go \
    's/\t\t\t\tadd\(object\.Type\(\)\)\n/\t\t\t\t_ = object\n/' \
    go test -count=1 ./queuejob
control "a callback can declare the Handle method of a job" internal/queue/jobtype/jobtype.go \
    's/ && source != ""//' \
    go test -count=1 ./queuejob
control "a method that the package calls has no purpose of its own" internal/queue/jobtype/jobtype.go \
    's/if Called\(pass, Method\(t, name\)\.Origin\(\)\) \{/if false {/' \
    go test -count=1 ./queuejob
control "a job of another module has a method to edit" internal/queue/jobtype/jobtype.go \
    's/if fix == "" \|\| other == "" \{/if false {/' \
    go test -count=1 -run TestAPointerIsTheFixForATypeOfAnotherModule ./internal/queue/dispatch
control "a dispatched workflow has another signature than a job" internal/queue/handle/handle.go \
    's/case jobtype\.IsWorkflow\(t\):/case false:/' \
    go test -count=1 ./queuejob
control "a started job has another signature than a workflow" internal/queue/workflow/workflow.go \
    's/if jobtype\.IsJob\(t\) \{/if false {/' \
    go test -count=1 ./workflow
control "a workflow's Handle method loses its output" internal/queue/workflow/workflow.go \
    's/n > 0 && n < 3/n < 0/' \
    go test -count=1 ./workflow
control "a workflow's Handle method may keep two outputs" internal/queue/workflow/workflow.go \
    's/n > 0 && n < 3/n > 0/' \
    go test -count=1 ./workflow
control "a workflow's error is its output" internal/queue/workflow/workflow.go \
    's/ && jobtype\.Spell\(results\.At\(0\)\.Type\(\)\) != "error"//' \
    go test -count=1 ./workflow
control "a listed workflow has another signature than a job" internal/queue/boot/boot.go \
    's/case name == jobtype\.Handle && jobtype\.IsWorkflow\(t\):/case false:/' \
    go test -count=1 ./queuejob
control "a job can have a callback's method" internal/queue/boot/boot.go \
    's/, ends && jobtype\.Method\(t, jobtype\.Handle\) != nil:/:/' \
    go test -count=1 ./queuejob
control "a callback can have a Handle method" internal/queue/boot/boot.go \
    's/case name == jobtype\.Handle && handle\.IsCallback\(t\), /case /' \
    go test -count=1 ./queuejob
control "a callback loses the batch that it takes" internal/queue/boot/boot.go \
    's/if ends && strings/if false \&\& strings/' \
    go test -count=1 ./queuejob
control "any method of a pointer makes its value a job" internal/queue/boot/boot.go \
    's/if method\.name != jobtype\.Handle && !ends \|\| /if /' \
    go test -count=1 ./queuejob
control "a callback that is listed is dispatched" internal/queue/boot/boot.go \
    's/if ends \{/if false {/' \
    go test -count=1 ./queuejob
control "a name in a loop is written twice" internal/queue/repeat/repeat.go \
    's/report\(o, loops\[o\.format\]\)/report(o, "")/' \
    go test -count=1 ./workflow
control "an inbox gives one value" internal/queue/repeat/repeat.go \
    's/if o\.format == read \{/if false {/' \
    go test -count=1 ./workflow
control "the options that a job embeds are its own" internal/queue/release/release.go \
    's/why, change = low, jobtype\.Declarer\(method\)/_ = method\n\t\t\twhy = low/' \
    go test -count=1 ./queuejob
control "a channel's parameter with a field may repeat a name" internal/event/pattern/pattern.go \
    's/ && !seen\[field\] \{/ {/' \
    go test -count=1 ./broadcastchannel
control "a channel's parameter with a field may lack its end" internal/event/pattern/pattern.go \
    's/ok && closed && uri/ok \&\& uri/' \
    go test -count=1 ./broadcastchannel
control "a channel's parameter with a colon names a field" internal/event/pattern/pattern.go \
    's/ && uri\.Nameable\(by\)//' \
    go test -count=1 ./broadcastchannel
control "dots make any path a channel" internal/event/pattern/pattern.go \
    's/ && problem\(dotted\) == ""//' \
    go test -count=1 ./broadcastchannel
control "a channel starts with a slash's dot" internal/event/pattern/pattern.go \
    's/strings\.Trim\(pattern, "\/"\)/pattern/' \
    go test -count=1 ./broadcastchannel
control "a channel's parameter with a text after it is known" internal/event/pattern/pattern.go \
    's/case ok && strings\.Contains\(strings\.TrimSuffix\(rest, "\}"\), "\}"\), /case /' \
    go test -count=1 ./broadcastchannel
control "a channel's parameter with a text before it is known" internal/event/pattern/pattern.go \
    's/, ok && !strings\.HasPrefix\(part, "\{"\) && strings\.Contains\(rest, "\}"\):/:/' \
    go test -count=1 ./broadcastchannel
control "a channel's parameter with a wrong name has something beside it" internal/event/pattern/pattern.go \
    's/ok && !strings\.HasPrefix\(part, "\{"\) && strings/ok \&\& strings/' \
    go test -count=1 ./broadcastchannel
control "a struct of any package has fields to export" internal/json/encode/encode.go \
    's/ && hint\.Ours\(pass, f\.pkg\)//' \
    go test -count=1 ./jsontype
control "any type can be declared as a struct" internal/json/encode/encode.go \
    's/if hint\.Editable\(pass, root\) \{/if true {/' \
    go test -count=1 ./jsontype
control "a chan is a complex number" internal/json/encode/encode.go \
    's/\tcase \*types\.Chan:\n\t\treturn "a chan"\n//' \
    go test -count=1 ./jsontype
control "a func is a complex number" internal/json/encode/encode.go \
    's/\tcase \*types\.Signature:\n\t\treturn "a func"\n//' \
    go test -count=1 ./jsontype
control "an unsafe.Pointer is a complex number" internal/json/encode/encode.go \
    's/if u\.Kind\(\) == types\.UnsafePointer \{\n/if u.Kind() == types.UnsafePointer \&\& false {\n/' \
    go test -count=1 ./jsontype
control "a field in an interface's value is no one's to change" internal/json/encode/encode.go \
    's/last = Join\(f\.at, last\)/last = f.at/' \
    go test -count=1 ./jsontype
control "a field that holds an interface is the user's" internal/json/encode/encode.go \
    's/if last == "" \|\| last == f\.at \{/if false {/' \
    go test -count=1 ./jsontype
control "a field of another module's struct can be left out" internal/json/encode/encode.go \
    's/if t = v\.Type\(\); hint\.Ours\(pass, v\.Pkg\(\)\) \{/if t = v.Type(); true {/' \
    go test -count=1 ./jsontype
control "a report names no other field to leave out" internal/json/encode/encode.go \
    's/case strings\.Contains\(rest, "\."\):/case strings.Contains(rest, "\/"):/' \
    go test -count=1 ./jsontype
control "the worker reads an interface's value back once its fields are exported" internal/json/encode/encode.go \
    's/if f\.reason == noExported \{/if false {/' \
    go test -count=1 ./jsontype
control "a name exports an embedded field" internal/json/encode/encode.go \
    's/case !v\.Exported\(\):/case false:/' \
    go test -count=1 ./jsontype
control "a name gives a time.Duration a form" internal/json/encode/encode.go \
    's/case isDuration\(indirect\(v\.Type\(\)\)\):/case false:/' \
    go test -count=1 ./jsontype
control "a name lets an interface be decoded" internal/json/encode/encode.go \
    's/case !s\.Keeps\(v\.Type\(\)\):/case false:/' \
    go test -count=1 ./jsontype
control "a type that encodes itself can be embedded without a name" internal/json/encode/encode.go \
    's/\t\tcase itself:/\t\tcase false:/' \
    go test -count=1 ./jsontype
control "an embed option leaves room for a name" internal/json/encode/encode.go \
    's/itself && \(embed \|\| !v\.Exported\(\)\)/itself \&\& !v.Exported()/' \
    go test -count=1 ./jsontype
control "an unexported type encodes itself under a name" internal/json/encode/encode.go \
    's/itself && \(embed \|\| !v\.Exported\(\)\)/itself \&\& embed/' \
    go test -count=1 ./jsontype
control --in-place "a want has another reason than json/v2 gives" testdata/json/encode/encode.go \
    's/\\\(Go struct has no exported fields\\\)/\\(Go struct has no fields\\)/' \
    sh -c 'cd testdata && go test -count=1 -run TestAJobThatCantEncodeFails ./oracle'
control --in-place "a want has another reason than json/v2 gives for a value in a call" testdata/json/restored/restored.go \
    's/\\\(Go struct has no exported fields\\\)/\\(Go struct has no fields\\)/' \
    sh -c 'cd testdata && go test -count=1 -run TestAJobThatCantBeReadBackFails ./oracle'
control "a service can be stored once its field is exported" internal/json/encode/encode.go \
    's/case storage\.Keeps\(v\.Type\(\)\):/case true:/' \
    go test -count=1 ./jsontype
control "a blank field can be exported" internal/json/encode/encode.go \
    's/case v\.Name\(\) == "_":/case false:/' \
    go test -count=1 ./jsontype
control "a step has a place to make a service in" internal/json/encode/encode.go \
    's/case len\(stored\) == 0 && storage\.In == "":/case false:/' \
    go test -count=1 ./jsontype
control "a step has a place to set a field in" internal/json/encode/encode.go \
    's/case len\(others\) == 0 \|\| storage\.In == "":/case len(others) == 0:/' \
    go test -count=1 ./jsontype
control "a report names each of many fields" internal/json/encode/encode.go \
    's/case last > 2:/case false:/' \
    go test -count=1 ./jsontype
control "a service with a tag can be exported" internal/json/encode/encode.go \
    's/(func untagged.*?if )s\.Keeps\(v\.Type\(\)\) \{/$1true {/s' \
    go test -count=1 ./jsontype
control "a service with a JSON name of its own is stored" internal/json/encode/encode.go \
    's/if s\.hides\(v\.Type\(\)\) \{/if false {/' \
    go test -count=1 ./jsontype
control "a service without its option is stored" internal/json/encode/encode.go \
    's/if s\.hides\(t\) \{/if false {/' \
    go test -count=1 ./jsontype
control "a struct with a service can be embedded" internal/json/encode/encode.go \
    's/case s\.hides\(v\.Type\(\)\), itself/case itself/' \
    go test -count=1 ./jsontype
control "a field that fails with a report has to go" internal/json/encode/encode.go \
    's/return find\(t, ""\) == nil && /return /' \
    go test -count=1 ./jsontype
control "every name has an upper case" internal/json/encode/encode.go \
    's/if !token\.IsExported\(name\) \{/if !token.IsExported(name) \&\& false {/' \
    go test -count=1 ./jsontype
control "a length of time of another module can be another type" internal/json/encode/encode.go \
    's/ \|\| f\.typed\(pass, root\)\)/ || true)/' \
    go test -count=1 ./jsontype
control "the argument of a generic type is no one's to change" internal/json/encode/encode.go \
    's/return given \|\| last != ""/return given \&\& false || last != ""/' \
    go test -count=1 ./jsontype
control "the value in an interface has the type of its struct" internal/json/encode/encode.go \
    's/return outer, given \|\| last != ""/return outer, given/' \
    go test -count=1 ./jsontype
control "a service in a struct is stored" internal/json/given/given.go \
    's/return !slices\.ContainsFunc\(encode\.Fields\(t\), [^\n]*/return true/' \
    go test -count=1 ./jsontype
control "a type that encodes itself is stored with its fields" internal/json/given/given.go \
    's/if encode\.Itself\(t\) \{\n\t\treturn true/if false {\n\t\treturn true/' \
    go test -count=1 ./jsontype
control "a brace of a channel can lack its other one" internal/event/pattern/pattern.go \
    's/case !paired\(pattern\):/case false:/' \
    go test -count=1 ./broadcastchannel
control "a brace of a channel can be in others" internal/event/pattern/pattern.go \
    's/r == \x27\{\x27 && open \|\| //' \
    go test -count=1 ./broadcastchannel
control "a brace of a channel can close nothing" internal/event/pattern/pattern.go \
    's/ \|\| r == \x27\}\x27 && !open \{/ {/' \
    go test -count=1 ./broadcastchannel
control "a brace of a channel can stay open" internal/event/pattern/pattern.go \
    's/return !open\n/return true\n/' \
    go test -count=1 ./broadcastchannel
control "a type of Go is a column" internal/event/pattern/pattern.go \
    's/types\.Universe\.Lookup\(by\) == nil && //' \
    go test -count=1 ./broadcastchannel
control "integer is a column" internal/event/pattern/pattern.go \
    's/ && by != "integer"//' \
    go test -count=1 ./broadcastchannel
control "number is a column" internal/event/pattern/pattern.go \
    's/ && by != "number"//' \
    go test -count=1 ./broadcastchannel
control "a duration is a number to parse" internal/app/prompt/prompt.go \
    's/types\.Unalias\(checked\)\.\(\*types\.Basic\)/checked.Underlying().(*types.Basic)/' \
    go test -count=1 ./consoleprompt
control "WhereIn takes any value in place of an operator" internal/database/operator/operator.go \
    's/if list\.Holds\(value\) \{/if list.Holds(value) || true {/' \
    go test -count=1 ./dbquery
control "a pattern of any type can go to WhereLike" internal/database/operator/operator.go \
    's/case types\.Identical\(value, types\.Typ\[types\.String\]\):/case value != nil:/' \
    go test -count=1 ./dbquery
control "each method with an operator has the methods of Where" internal/database/operator/operator.go \
    's/methods\[method\]\[operator\]/methods["Where"][operator]/' \
    go test -count=1 ./dbquery
control "only an operator in lower case has a method of its own" internal/database/operator/operator.go \
    's/\toperator = normal\(operator\)\n//' \
    go test -count=1 ./dbquery
control "bytes are a list for WhereIn" internal/database/list/list.go \
    's/return ok && b\.Kind\(\) == types\.Uint8/return false \&\& ok \&\& b.Kind() == types.Uint8/' \
    go test -count=1 ./dbquery
control "a subquery in place of a value is no list" internal/database/list/list.go \
    's/return isQuery\(t\)\n\}\n\nfunc isByte/return false\n}\n\nfunc isByte/' \
    go test -count=1 ./dbquery
control "an array in place of a value is no list" internal/database/list/list.go \
    's/(case \*types\.Array:\n\t\treturn )!isByte/$1false \&\& !isByte/' \
    go test -count=1 ./dbquery
control "a db.In of one value can lose its db.In" internal/database/list/list.go \
    's/; !wrong \{/; !wrong || wrong {/' \
    go test -count=1 ./dbquery
control "any function of db with a list is db.In" internal/database/list/list.go \
    's/in\.Owner == call\.DB && in\.Name == "In"/in.Owner == call.DB/' \
    go test -count=1 ./dbquery
control "any method named In is db.In" internal/database/list/list.go \
    's/in\.Owner == call\.DB && in\.Name == "In"/in.Name == "In"/' \
    go test -count=1 ./dbquery
control "a db.In in a db.In is a list for WhereIn" internal/database/list/list.go \
    's/if c\.Owner == call\.DB \{\n\t\treturn ""/if c.Owner == "" {\n\t\treturn ""/' \
    go test -count=1 ./dbquery
control "a model's query has no column to choose" internal/database/list/list.go \
    's/case isPointerTo\(info\.TypeOf\(value\), call\.Model, "Builder"\):/case value == nil:/' \
    go test -count=1 ./dbquery
control "FindMany is WhereIn to its user" internal/database/list/list.go \
    's/case c\.Name == "FindMany":/case c.Name == "":/' \
    go test -count=1 ./dbquery
control "WhereNotIn is WhereIn to its user" internal/database/list/list.go \
    's/case c\.Name == "WhereNotIn":/case c.Name == "":/' \
    go test -count=1 ./dbquery
control "a pointer to numbers has none to convert" internal/database/embedding/embedding.go \
    's/\t\tt = p\.Elem\(\)\n\t\}\n\ts, ok/\t\t_ = p\n\t}\n\ts, ok/' \
    go test -count=1 ./dbquery
control "a slice of anything has numbers to convert" internal/database/embedding/embedding.go \
    's/!types\.Identical\(s\.Elem\(\)\.Underlying\(\), types\.Typ\[types\.Float64\]\)/s == nil/' \
    go test -count=1 ./dbquery
control "the words of reflect show their cause" internal/database/destination/destination.go \
    's/if formats\[needed\] == elemFormat \{/if needed == sets {/' \
    go test -count=1 ./dbquery
control "a condition after an or isn't read" internal/database/widened/widened.go \
    's/\(or != nil \|\| every\) && filters/(or == \&links[i] || every) \&\& filters/' \
    go test -count=1 ./dbquery
control "a query that other code gets is whole" internal/database/widened/widened.go \
    's/if !ok \|\| queries\(pass\.TypesInfo\.TypeOf\(last\)\) \{/if !ok {/' \
    go test -count=1 ./dbquery
control "a join leaves other parents' rows" internal/database/widened/widened.go \
    's/case strings\.HasSuffix\(link\.Name, "JoinOn"\):/case false:/' \
    go test -count=1 ./dbquery
control "a having before an or isn't read" internal/database/widened/widened.go \
    's/\(or != nil \|\| every\) && filters/(or != nil || every \&\& false) \&\& filters/' \
    go test -count=1 ./dbquery
control "a column of a user is no key" internal/database/widened/widened.go \
    's/ \|\| slices\.Contains\(holders, lower\)/ || lower == ""/' \
    go test -count=1 ./dbquery
control "a value called an ID is no key" internal/database/widened/widened.go \
    's/found = found \|\| identifies\(n\.Name\)/_ = n/' \
    go test -count=1 ./dbquery
control "a loop with a blank error is taken to read it" internal/database/iterated/iterated.go \
    's/blank\.Name != "_"/blank.Name != ""/' \
    go test -count=1 ./dbquery
control "a loop without a second variable is not read" internal/database/iterated/iterated.go \
    's/loop\.Value != nil && \(/loop.Value == nil || (/' \
    go test -count=1 ./dbquery
control "the iterators of any package are a query's" internal/database/iterated/iterated.go \
    's/fn\.Pkg\(\)\.Path\(\) != call\.DB && fn\.Pkg\(\)\.Path\(\) != call\.Model/false \&\& call.DB != call.Model/' \
    go test -count=1 ./dbquery
control "any value of a query's function is an iterator" internal/database/iterated/iterated.go \
    's/!strings\.HasPrefix\(types/strings.Count("", "") < 0 \&\& !strings.HasPrefix(types/' \
    go test -count=1 ./dbquery
control "a loop around a Chunk doesn't read again" internal/database/paged/paged.go \
    's/!slices\.ContainsFunc\(stack\[:len\(stack\)-1\], isLoop\)/!slices.ContainsFunc(stack[:0], isLoop)/' \
    go test -count=1 ./dbquery
control "any method may narrow a paged query" internal/database/paged/paged.go \
    's/return !kept\(l\.Name\)/return !kept(l.Name) \&\& l.Name == ""/' \
    go test -count=1 ./dbquery
control "a loop that may stop reads each page" internal/database/paged/paged.go \
    's/r\.leaves\(loop\.Body\) \{/r.leaves(loop.Body) \&\& false {/' \
    go test -count=1 ./dbquery
control "a return for an error stops a paged loop" internal/database/paged/paged.go \
    's/return b\.Pos\(\) <= n\.Pos\(\) && n\.End\(\) <= b\.End\(\)/return b == nil/' \
    go test -count=1 ./dbquery
control "a page that is given other rows is the query's" internal/database/paged/paged.go \
    's/len\(r\.values\[b\.page\]\) > 0/len(r.values[b.page]) < 0/' \
    go test -count=1 ./dbquery
control "a write in a function literal is in the loop" internal/database/paged/paged.go \
    's/case \*ast\.FuncLit, \*ast\.GoStmt, \*ast\.DeferStmt:/case *ast.GoStmt:/' \
    go test -count=1 ./dbquery
control "a paged query with or passes each condition" internal/database/paged/paged.go \
    's/return strings\.HasPrefix\(l\.Name, "OrWhere"\) \|\|/return false \&\& strings.HasPrefix(l.Name, "OrWhere") ||/' \
    go test -count=1 ./dbquery
control "raw SQL of a paged query is a condition" internal/database/paged/paged.go \
    's/ \|\| l\.Name == "WhereRaw"//' \
    go test -count=1 ./dbquery
control "an Updating hook changes no paged value" internal/database/paged/paged.go \
    's/updating != nil \{/updating != nil \&\& false {/' \
    go test -count=1 ./dbquery
control "a write of any table takes a row out" internal/database/paged/paged.go \
    's/q\.table != b\.query\.table \|\| //' \
    go test -count=1 ./dbquery
control "a write of any rows is of one row" internal/database/paged/paged.go \
    's/len\(q\.links\) != 1 \|\| !b\.byID\(q\.links\[0\]\)/len(q.links) == 0/' \
    go test -count=1 ./dbquery
control "the ID of any value is a row's" internal/database/paged/paged.go \
    's/"ID" && b\.row\(field\.X\)/"ID" \&\& field.X != nil/' \
    go test -count=1 ./dbquery
control "text is compared by its case in a paged query" internal/database/paged/paged.go \
    's/!strings\.EqualFold\(strings\.TrimRight\(constant\.StringVal\(a\), " "\), strings\.TrimRight\(constant\.StringVal\(b\), " "\)\)/constant.StringVal(a) != constant.StringVal(b)/' \
    go test -count=1 ./dbquery
control "a NULL takes a row out of WhereNull" internal/database/paged/paged.go \
    's/return b\.notNull\(value\)/return true/' \
    go test -count=1 ./dbquery
control "an order of another column keeps the ChunkByID fix" internal/database/paged/paged.go \
    's/return l\.Name != "OrderBy" \|\| !ok \|\| column != "id"/return l.Name != "OrderBy" \&\& ok \&\& column != "id"/' \
    go test -count=1 ./dbquery
control "a field that is set first is written by Update" internal/database/paged/paged.go \
    's/if before\(b\.touched, expr\) \{/if before(b.touched, expr) \&\& false {/' \
    go test -count=1 ./dbquery
control "a write with any context is in Chunk's database" internal/database/paged/paged.go \
    's/!ok \|\| b\.info\.Uses\[name\] != b\.ctx/!ok || b.info.Uses[name] == nil/' \
    go test -count=1 ./dbquery
control "a context that a paged loop changes is Chunk's" internal/database/paged/paged.go \
    's/changed := variable\.Changed\(r\.info, stack\[len\(stack\)-1\], v\)/changed := variable.Changed(r.info, stack[len(stack)-1], v) \&\& false/' \
    go test -count=1 ./dbquery
control "a context that a function changes is Chunk's" internal/database/paged/paged.go \
    's/changed = changed \|\| variable\.Changed\(r\.info, literal, v\)/changed = changed || literal == nil/' \
    go test -count=1 ./dbquery
control "a context of the package is always Chunk's" internal/database/paged/paged.go \
    's/if v\.Exported\(\) \|\| /if v.Name() == "" \&\& /' \
    go test -count=1 ./dbquery
control "a paged row whose address is given keeps its fields" internal/database/paged/paged.go \
    's/b\.within\(n\.X\) && !harmless\[n\]/b.within(n.X) \&\& !harmless[n] \&\& false/' \
    go test -count=1 ./dbquery
control "a method with a pointer receiver leaves a paged row as it is" internal/database/paged/paged.go \
    's/isPointer\(method\.Signature\(\)\.Recv\(\)\.Type\(\)\)/isPointer(method.Signature().Recv().Type()) \&\& false/' \
    go test -count=1 ./dbquery
control "a method that is given a copy changes a paged row" internal/database/paged/paged.go \
    's/ && isPointer\(method\.Signature\(\)\.Recv\(\)\.Type\(\)\)/ \&\& method.Signature() != nil/' \
    go test -count=1 ./dbquery
control "a page that is given to a function keeps its fields" internal/database/paged/paged.go \
    's/\(b\.is\(n\) \|\| b\.pointer\(n\)\) && !harmless\[n\]/b.pointer(n) \&\& !harmless[n]/' \
    go test -count=1 ./dbquery
control "the length of a page changes it" internal/database/paged/paged.go \
    's/b\.info\.Uses\[name\] == types\.Universe\.Lookup\("len"\)/b.info.Uses[name] == nil/' \
    go test -count=1 ./dbquery
control "a counter of a paged row isn't set" internal/database/paged/paged.go \
    's/case \*ast\.IncDecStmt:\n\t\t\tset\(n\.X\)/case *ast.IncDecStmt:/' \
    go test -count=1 ./dbquery
control "a paged row that is given another ID is the page's" internal/database/paged/paged.go \
    's/ \|\| before\(b\.moved, expr\)//' \
    go test -count=1 ./dbquery
control "a later write leaves a paged row outside" internal/database/paged/paged.go \
    's/return b\.refuses\(l, written\) && !slices/return b.refuses(l, written) \&\& len(later) >= 0 || false \&\& !slices/' \
    go test -count=1 ./dbquery
control "a later write of a value that is refused puts a row back" internal/database/paged/paged.go \
    's/ && \(name != column \|\| !b\.refuses\(l, columns\)\)//' \
    go test -count=1 ./dbquery
control "a later write of another model puts a row back" internal/database/paged/paged.go \
    's/written != queried\n/false\n/' \
    go test -count=1 ./dbquery
control "a paged row that is deleted and created again is gone" internal/database/paged/paged.go \
    's/return !w\.living && b\.stores\(w\)/return false/' \
    go test -count=1 ./dbquery
control "a function value writes nothing in a paged loop" internal/database/paged/paged.go \
    's/return w\.Owner == ""/return w.Owner == "" \&\& false/' \
    go test -count=1 ./dbquery
control "a function of the package puts no paged row back" internal/database/paged/paged.go \
    's/writes := r\.writesIn\(code, seen\)/writes := r.writesIn(code, seen)[:0]/' \
    go test -count=1 ./dbquery
control "a function of the package may always put a paged row back" internal/database/paged/paged.go \
    's/code := r\.bodies\[fn\.Origin\(\)\]; code != nil \{/code := r.bodies[fn.Origin()]; code != nil \&\& false {/' \
    go test -count=1 ./dbquery
control "a function of another package puts no paged row back" internal/database/paged/paged.go \
    's/if r\.quiet\(fn, c, expr\) \{/if r.quiet(fn, c, expr) || expr != nil {/' \
    go test -count=1 ./dbquery
control "a log may put a paged row back" internal/database/paged/paged.go \
    's/ \|\| slices\.Contains\(quiet, fn\.Pkg\(\)\.Path\(\)\) \{/ {/' \
    go test -count=1 ./dbquery
control "raw SQL puts no paged row back" internal/database/paged/paged.go \
    's/return !takes \|\| slices\.Contains\(reads, fn\.Name\(\)\)/return !takes || fn.Name() != ""/' \
    go test -count=1 ./dbquery
control "a value that keeps a context puts no paged row back" internal/database/paged/paged.go \
    's/return holds\(r\.info\.TypeOf\(e\), map\[types\.Type\]bool\{\}\)/return holds(r.info.TypeOf(e), map[types.Type]bool{}) \&\& false/' \
    go test -count=1 ./dbquery
control "a function that is given away puts no paged row back" internal/database/paged/paged.go \
    's/return !literal && isFunc\(r\.info\.TypeOf\(e\)\)/return !literal \&\& e == nil/' \
    go test -count=1 ./dbquery
control "a send puts no paged row back" internal/database/paged/paged.go \
    's/case \*ast\.SendStmt:\n(.*)\n.*\n/case *ast.SendStmt:\n$1\n/' \
    go test -count=1 ./dbquery
control "an iterator in a paged loop puts no row back" internal/database/paged/paged.go \
    's/if _, called := (.*); !called && isFunc/if _, called := $1; called \&\& isFunc/' \
    go test -count=1 ./dbquery
control "a call around a paged write runs before it" internal/database/paged/paged.go \
    's/return w\.at <= expr\.End\(\) \}/return w.at <= expr.End()+3 }/' \
    go test -count=1 ./dbquery
control "an increment puts no paged row back" internal/database/paged/paged.go \
    's/return !b\.other\(w\) && \(!ok \|\| bare\(stepped\) == bare\(column\)\)/return !b.other(w) \&\& (!ok || stepped+column == "")/' \
    go test -count=1 ./dbquery
control "an increment of any column puts a paged row back" internal/database/paged/paged.go \
    's/\(!ok \|\| bare\(stepped\) == bare\(column\)\)/(!ok || stepped+column != "")/' \
    go test -count=1 ./dbquery
control "two models of one table have two tables" internal/database/paged/paged.go \
    's/written != queried\n/!types.Identical(b.updated(w), b.query.model)\n/' \
    go test -count=1 ./dbquery
control "a paged row has one name" internal/database/paged/paged.go \
    's/	b\.rows\[v\] = true\n\tif isPointer/\tif isPointer/' \
    go test -count=1 ./dbquery
control "a name that is given another row is the paged one" internal/database/paged/paged.go \
    's/ \|\| len\(b\.values\[v\]\) != 1 \|\| / || /' \
    go test -count=1 ./dbquery
control "a name whose address is given is the paged row" internal/database/paged/paged.go \
    's/if n\.Op == token\.AND && b\.pointer\(n\.X\) \{/if n.Op == token.AND \&\& b.pointer(n.X) \&\& false {/' \
    go test -count=1 ./dbquery
control "a paged row that is given by its name keeps its fields" internal/database/paged/paged.go \
    's/ \|\| b\.pointer\(n\)\) && !harmless/) \&\& !harmless/' \
    go test -count=1 ./dbquery
control "a paged query with a Select holds each column" internal/database/paged/paged.go \
    's/ \|\| name == "Oldest"\n/ || name == "Oldest" || name == "Select"\n/' \
    go test -count=1 ./dbquery
control "an or with nothing before it but the key is reported" internal/database/widened/widened.go \
    's/if or == nil && conditioned && ors/if or == nil \&\& ors/' \
    go test -count=1 ./dbquery
control "the last or of a chain has the report" internal/database/widened/widened.go \
    's/if or == nil && conditioned && ors/if conditioned \&\& ors/' \
    go test -count=1 ./dbquery
control "a condition that may add nothing counts" internal/database/widened/widened.go \
    's/&&\n\t\t!slices\.Contains\(conditional, name\)/\&\&\n\t\t(true || slices.Contains(conditional, name))/' \
    go test -count=1 ./dbquery
control "an or of a column that is not written is reported" internal/database/widened/widened.go \
    's/return !written\(f\.info, c\.Args\[0\]\) \|\| /return /' \
    go test -count=1 ./dbquery
control "an or that names a key is reported" internal/database/widened/widened.go \
    's/found = found \|\| keyed\(constant\.StringVal\(v\)\)/_ = v/' \
    go test -count=1 ./dbquery
control "an or that uses the parent is reported" internal/database/widened/widened.go \
    's/found = found \|\| types\.Identical\(pointed\(t\), parent\)/_ = t/' \
    go test -count=1 ./dbquery
control "a value from the parent in a variable is reported" internal/database/widened/widened.go \
    's/return f\.deliberate\(value, parent, seen\)/return value == nil/' \
    go test -count=1 ./dbquery
control "a value sent to a channel comes from nowhere" internal/database/widened/widened.go \
    's/add\(n\.Chan, n\.Value\)/_ = n/' \
    go test -count=1 ./dbquery
control "a column that is not written in a group is reported" internal/database/widened/widened.go \
    's/ \|\| len\(c\.Args\) > 0 && !written\(f\.info, c\.Args\[0\]\)//' \
    go test -count=1 ./dbquery
control "a group given to a function is reported" internal/database/widened/widened.go \
    's/case queries\(f\.info\.TypeOf\(n\)\):/case false \&\& queries(f.info.TypeOf(n)):/' \
    go test -count=1 ./dbquery
control "OrWhereRaw is no or" internal/database/widened/widened.go \
    's/"OrWhereRaw": true,//' \
    go test -count=1 ./internal/database/widened
control "a pointer to anything is one row's" internal/database/destination/destination.go \
    's/if _, ok := p\.Elem\(\)\.Underlying\(\)\.\(\*types\.Struct\); !ok \{/if p == nil {/' \
    go test -count=1 ./dbquery
control "SelectSets has a method for one row" internal/database/destination/destination.go \
    's/ \|\| single\[name\] == "" \{/ {/' \
    go test -count=1 ./dbquery
control "a db.In of a subquery has no subquery to take" internal/database/list/list.go \
    's/\t\t\tif isQuery\(t\) \{/\t\t\tif false {/' \
    go test -count=1 ./dbquery
control "a list in a pointer is one value" internal/database/list/list.go \
    's/case !isOne\(t\):/case false:/' \
    go test -count=1 ./dbquery
control "a pointer to a number isn't one value" internal/database/list/list.go \
    's/\t\tt = p\.Elem\(\)\n\t\}\n\tb, ok/\t\t_ = p\n\t}\n\tb, ok/' \
    go test -count=1 ./dbquery
control "a nil is one value" internal/database/list/list.go \
    's/return ok && b\.Info\(\)&types\.IsConstType != 0/return ok \&\& b != nil/' \
    go test -count=1 ./dbquery
control "a slice of rows is one row's destination" internal/database/destination/destination.go \
    's/if needed == row && /if needed == sets \&\& /' \
    go test -count=1 ./dbquery
control "a slice that a write fills has a method for every row" internal/database/destination/destination.go \
    's/if needed == row && /if /' \
    go test -count=1 ./dbquery
control "bytes are rows" internal/database/destination/destination.go \
    's/ && !types\.Identical\(u\.Elem\(\)\.Underlying\(\), types\.Typ\[types\.Uint8\]\) \{/ \&\& u != nil {/' \
    go test -count=1 ./dbquery
control "FindInto has a method for every row" internal/database/destination/destination.go \
    's/if every\[name\] == "" \{/if name == "" {/' \
    go test -count=1 ./dbquery
control "a map holds one column" internal/database/destination/destination.go \
    's/(case \*types\.Struct, \*types\.Basic:\n\t\t)default:\n\t\t\treturn ""/$1default:/' \
    go test -count=1 ./dbquery
control "a write to a subquery has no hint" internal/database/write/write.go \
    's/, tableHint\)\)/, \"\"))/' \
    go test -count=1 ./dbquery
control "a column of any type has a String's hint" internal/database/blueprint/blueprint.go \
    's/fixedHints\[add\.Name\]/fixedHints["String"]/' \
    go test -count=1 ./dbmigrate
control "a file of two functions has one to list" internal/database/migrations/migrations.go \
    's/if len\(functions\) != 1 \{/if len(functions) == 0 {/' \
    go test -count=1 ./dbmigrate
control "a panic names the call that is made" internal/appcontext/entry/entry.go \
    's/; ok && name\[strings\.LastIndex\(name, "\."\)\+1:\] != fn\.Name\(\) \{/; ok \&\& strings.LastIndex(name, "\\n") < 0 {/' \
    go test -count=1 ./appcontext
control "a context in a transaction has a start to change too" internal/appcontext/entry/entry.go \
    's/\} else if inMain\(pass, cur\) \{/}\n\t\t\tif inMain(pass, cur) {/' \
    go test -count=1 ./appcontext
control "a method named main is a program's" internal/appcontext/entry/entry.go \
    's/ok && decl\.Recv == nil && /ok \&\& /' \
    go test -count=1 ./appcontext
control "each function of a command is main" internal/appcontext/entry/entry.go \
    's/ && decl\.Name\.Name == "main"//' \
    go test -count=1 ./appcontext
control "a function named main is a program's in any package" internal/appcontext/entry/entry.go \
    's/ && pass\.Pkg\.Name\(\) == "main"//' \
    go test -count=1 ./appcontext
control "a handler in main has no request to pass" internal/appcontext/entry/entry.go \
    's/\(\*ast\.FuncDecl\)\(nil\), \(\*ast\.FuncLit\)\(nil\)\)/(*ast.FuncDecl)(nil))/' \
    go test -count=1 ./appcontext
control "a context without a variable starts from one" internal/appcontext/entry/entry.go \
    's/if holder != "" \{/if start != nil {/' \
    go test -count=1 ./appcontext
control "any context is a test's" internal/appcontext/entry/entry.go \
    's/if roots\.OfTest\(start\) \{/if start != nil {/' \
    go test -count=1 ./appcontext
control "a variable in a context isn't named" internal/appcontext/root/root.go \
    's/\t\t\treturn r\.Bare\(e\.Args\[0\]\)/\t\t\tstart, _ = r.Bare(e.Args[0])\n\n\t\t\treturn start, ""/' \
    go test -count=1 ./appcontext
control "a context that can't be named is used" internal/app/work/work.go \
    's/(case own == nil:\n\tcase )unnamed\(own\):/$1own == nil:/' \
    go test -count=1 ./backgroundctx
control "a request takes a context without a name" internal/app/work/work.go \
    's/if name != "" \{/if name == "none" {/' \
    go test -count=1 ./backgroundctx
control "a document that is no struct has another signature" internal/search/declared/method.go \
    's/fix = schema\.TypeWords\("make %s a struct", doc\)/_ = doc/' \
    go test -count=1 ./searchmodel
control "a document of another package can be a struct" internal/search/declared/method.go \
    's/ok && doc\.Obj\(\)\.Pkg\(\) == sig\.Recv\(\)\.Pkg\(\) \{/ok {/' \
    go test -count=1 ./searchmodel
control "Latest has no near column" internal/search/declared/declared.go \
    's/cmp\.Or\(near, m\.key\)/cmp.Or(m.key, near)/' \
    go test -count=1 ./searchquery
control "the models page shows a report the analyzer doesn't give" docs/models.md \
    's/its relationships are user, comments \(did you mean "comments"\?\)<\/code>/its relationships are user, comments<\/code>/' \
    go test -count=1 ./internal/readme
control "the models page lists a silent example that reports" docs/models.md \
    's/model\.Query\[User\]\(\)\.With\(name\)/model.Query[User]().With("nope")/' \
    go test -count=1 ./internal/readme
control "the factories page shows a report the analyzer doesn't give" docs/factories.md \
    's/but Relate was given a models\.Comment \(/but Relate was given a models.Post (/' \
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
control "the fix that a diff shows still has the report" docs/app.md \
    's/(\+\t_, err := httpclient\.EnsureSuccessful\(\)\.Post\()ctx,/$1r.Context(),/' \
    go test -count=1 -run TestDocsExamplesReportWhatTheDocsSay ./internal/readme
control "the fix that a diff shows doesn't build" docs/app.md \
    's/\+\treturn Services\{\}/+\treturn \&Services{}/' \
    go test -count=1 -run TestDocsExamplesReportWhatTheDocsSay ./internal/readme
control "the new side of a diff isn't an example" internal/readme/readme_test.go \
    's/, example\{page, newSide, after, ""\}\)/)\n\t\t\t\t_ = after/' \
    go test -count=1 -run TestExamplesOfAPage ./internal/readme
control "a line of a diff without a mark is of both sides" internal/readme/readme_test.go \
    's/\t\tcase \x27 \x27:/\t\tcase \x27 \x27, \x27\\t\x27:/' \
    go test -count=1 -run TestExamplesOfAPage ./internal/readme
control "a diff may change nothing" internal/readme/readme_test.go \
    's/if before == after \{/if false {/' \
    go test -count=1 -run TestExamplesOfAPage ./internal/readme
control "a silent example may be a diff" internal/readme/readme_test.go \
    's/if language != "go" \{/if false {/' \
    go test -count=1 -run TestExamplesOfAPage ./internal/readme
control "a report in the preamble of a new side doesn't count" internal/readme/readme_test.go \
    's/return inExample \|\| side == newSide \&\& /return inExample || false \&\& /' \
    go test -count=1 -run TestCounts ./internal/readme
control "a diff may take all the code away" internal/readme/readme_test.go \
    's/if strings\.TrimSpace\(after\) == "" \{/if false {/' \
    go test -count=1 -run TestExamplesOfAPage ./internal/readme
control "an analyzer that fails is silent" internal/readme/readme_test.go \
    's/if act\.Err != nil \{/if false {/' \
    go test -count=1 -run TestAnalyzeGivesTheErrorOfAnAnalyzer ./internal/readme
control "other tests list the folders of the examples" internal/readme/readme_test.go \
    's/"_"\+name/name/' \
    go test -count=1 -run TestOtherTestsDoNotList ./internal/readme
control "the README names another framework version" README.md \
    's/mirror `go\.laravel\.com` `v0\.5\.0`/mirror `go.laravel.com` `v0.3.0`/' \
    go test -count=1 -run Version ./internal/readme
control "testdata requires another framework version" testdata/go.mod \
    's/go\.laravel\.com v0\.5\.0/go.laravel.com v0.3.0/' \
    go test -count=1 -run Version ./internal/readme
control --in-place "a second want has no case of its own" testdata/model/column/column.go \
    's/"name", "nme"\) \}, (\s*\/\/ want `User has no column "emal"[^`]*`) `User has no column "nme"/"name", "nmz") }, $1 `User has no column "nmz"/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control "the README's Overview shows another column" README.md \
    's/app\/app\.go:27:8:/app\/app.go:27:9:/' \
    go test -count=1 -run Overview ./internal/readme
control --in-place "a role is added without a case in column" internal/model/calls/calls.go \
    's/\tCountOperator\n\)/\tCountOperator\n\tLaterRole\n)/' \
    go test -count=1 -run TestEveryRoleIsKnown ./internal/model/check
control "HasWith goes on past Relate without its keys" internal/model/check/check.go \
    's/return passed && ch\.relates\(m, first\)/return passed/' \
    go test -tags leanmodel -count=1 -run TestFactoryAgreesWithLean ./internal/model/check
control "a factory of a join row is checked at Create" internal/model/check/check.go \
    's/\(c\.AtCreate \|\| c\.Name == "FindForLogin"\) && m\.JoinRow/c.Name == "FindForLogin" \&\& m.JoinRow/' \
    go test -tags leanmodel -count=1 -run TestFactoryAgreesWithLean ./internal/model/check
control "HasWith calls only Relate" internal/model/calls/calls.go \
    's/"HasWith": \{name: last\(3\), calls: \[\]string\{"factory\.HasWith", "Relate", "AttachWith"\}\}/"HasWith": {name: last(3), calls: []string{"factory.HasWith", "Relate"}}/' \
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
control "the factory lookup waits for the relationship's model" internal/model/check/check.go \
    's/if !known && !strings\.HasPrefix\(c\.Name, "factory\."\) \{/if !known {/' \
    go test -tags leanmodel -count=1 -run TestFactoryAgreesWithLean ./internal/model/check
# For's and Recycle's check of the parents they are given.
control "For checks a parent whose ID is zero" internal/model/calls/parent.go \
    's/if id == parentIDSet \{/if id != parentNotModel {/' \
    go test -count=1 -run TestAnalyzer ./modelrelation
control "a struct that embeds a factory is a model to For" internal/model/calls/parent.go \
    's/(return n\.TypeArgs\(\)\.At\(0\), nil\n\t\t\}\n)\t\treturn nil, nil\n/$1/' \
    go test -count=1 -run TestAnalyzer ./modelrelation
control "For reads the first argument of a method expression given one call" internal/model/calls/parent.go \
    's/if len\(call\.Args\) == 0 \{/if false {/' \
    go test -count=1 -run TestAnalyzer ./modelrelation
control "Recycle checks a spread nil" internal/model/calls/parent.go \
    's/if call\.Ellipsis\.IsValid\(\) \{/if false {/' \
    go test -count=1 -run TestAnalyzer ./modelrelation
control "Recycle checks a slice as a model" internal/model/calls/parent.go \
    's/\.\(\*types\.Slice\); slice \{/.(*types.Slice); slice \&\& false {/' \
    go test -count=1 -run TestAnalyzer ./modelrelation
control "a parent whose type can't be spelled is refused" internal/model/check/check.go \
    's/TypeWords\(format, args\.\.\.\), change\); words != "" \{/TypeWords(format, args...), change); true {/' \
    go test -count=1 -run TestAnalyzer ./modelrelation
control "a parent of an interface type isn't a model" internal/model/calls/parent.go \
    's/\tif types\.IsInterface\(t\) \{\n\t\treturn nil, parentIDUnknown/\tif false {\n\t\treturn nil, parentIDUnknown/' \
    go test -count=1 -run TestAnalyzer ./modelrelation
control "a nil pointer is a parent" internal/model/calls/parent.go \
    's/; !ok \|\| parentNil\(info, parentOperand\(info, arg\)\) \{/; !ok {/' \
    go test -count=1 -run TestAnalyzer ./modelrelation
control "a parent without an ID has a zero one" internal/model/calls/parent.go \
    's/return model, parentIDSet/return model, parentIDZero/' \
    go test -count=1 -run TestAnalyzer ./modelrelation
control "a nil embedded pointer holds a zero ID" internal/model/calls/parent.go \
    's/(if parentNil\(info, e\) \{\n\t+)return parentIDUnknown/$1return parentIDZero/' \
    go test -count=1 -run TestAnalyzer ./modelrelation
control "an embedded pointer left out holds a zero ID" internal/model/calls/parent.go \
    's/(if !ok \{\n\t+)return parentIDUnknown/$1return parentIDZero/' \
    go test -count=1 -run TestAnalyzer ./modelrelation
control "a parent that is a pointer to a literal isn't read" internal/model/calls/parent.go \
    's/if e\.Op == token\.AND \{/if e.Op == token.ARROW {/' \
    go test -count=1 -run TestAnalyzer ./modelrelation
control "a dereferenced parent isn't read" internal/model/calls/parent.go \
    's/case \*ast\.StarExpr:\n\t\treturn parentIDAt\(info, e\.X, index\)/case *ast.StarExpr:\n\t\treturn parentIDSet/' \
    go test -count=1 -run TestAnalyzer ./modelrelation
control "a parent made by new isn't read" internal/model/calls/parent.go \
    's/b\.Name\(\) != "new" \{/b.Name() == "new" {/' \
    go test -count=1 -run TestAnalyzer ./modelrelation
control "new of a value isn't read" internal/model/calls/parent.go \
    's/return parentIDAt\(info, e\.Args\[0\], index\)/return parentIDSet/' \
    go test -count=1 -run TestAnalyzer ./modelrelation
control "a literal that leaves out its ID is taken" internal/model/calls/parent.go \
    's/case value == nil:\n\t\t\treturn parentZeroAt\(info\.TypeOf\(e\), index\)/case value == nil:\n\t\t\treturn parentIDSet/' \
    go test -count=1 -run TestAnalyzer ./modelrelation
control "an embedded struct's ID isn't read" internal/model/calls/parent.go \
    's/return parentIDAt\(info, value, index\[1:\]\)/return parentIDSet/' \
    go test -count=1 -run TestAnalyzer ./modelrelation
control "a literal without keys gives its ID first" internal/model/calls/parent.go \
    's/if at == i \{/if at == 0 {/' \
    go test -count=1 -run TestAnalyzer ./modelrelation
control "an interface that holds a zero is a zero ID" internal/model/calls/parent.go \
    's/if types\.IsInterface\(t\) \{\n\t\treturn parentNil/if false {\n\t\treturn parentNil/' \
    go test -count=1 -run TestAnalyzer ./modelrelation
control "an empty string is an ID" internal/model/calls/parent.go \
    's/return constant\.StringVal\(v\) == ""/return false/' \
    go test -count=1 -run TestAnalyzer ./modelrelation
control "a constant zero is an ID" internal/model/calls/parent.go \
    's/return constant\.Sign\(constant\.ToComplex\(v\)\) == 0/return false/' \
    go test -count=1 -run TestAnalyzer ./modelrelation
control "an empty slice is a zero ID" internal/model/calls/parent.go \
    's/case \*types\.Struct, \*types\.Array:/case *types.Struct, *types.Array, *types.Slice:/' \
    go test -count=1 -run TestAnalyzer ./modelrelation
control "an array literal with elements is a zero ID" internal/model/calls/parent.go \
    's/return len\(lit\.Elts\) == 0/return true/' \
    go test -count=1 -run TestAnalyzer ./modelrelation
control "a nil isn't a zero ID" internal/model/calls/parent.go \
    's/\treturn parentNil\(info, e\)\n\}/\treturn false\n}/' \
    go test -count=1 -run TestAnalyzer ./modelrelation
control "a converted parent isn't read" internal/model/calls/parent.go \
    's/if !ok \|\| !info\.Types\[call\.Fun\]\.IsType\(\) \{/if true || !ok || !info.Types[call.Fun].IsType() {/' \
    go test -count=1 -run TestAnalyzer ./modelrelation
control "a type parameter's literal is read as a struct" internal/model/calls/parent.go \
    's/if !ok \{(\n\t\t\t\/\/ A type parameter)/if false \&\& !ok {$1/' \
    go test -count=1 -run TestAnalyzer ./modelrelation
control "a value behind an unsafe.Pointer is read as the model" internal/model/calls/parent.go \
    's/ok && b\.Kind\(\) == types\.UnsafePointer/ok \&\& b == nil/' \
    go test -count=1 -run TestAnalyzer ./modelrelation
control "a zero ID is reported as no model" internal/model/check/check.go \
    's/if p\.ZeroID \{/if !p.ZeroID {/' \
    go test -count=1 -run TestAnalyzer ./modelrelation
control "modelcolumn reports a refused parent" internal/model/check/check.go \
    's/ch\.reportRelations\(p\.Expr, "%s takes a model or/ch.report(p.Expr, "%s takes a model or/' \
    go test -count=1 -run TestAnalyzer ./modelcolumn
# The proofs build with this bug, since both sides read accepts: only the
# diff test, which holds the Lean model to the analyzer, catches it.
control --lean "the Lean model's morph_to takes any parent" proof/LaravelGoLint/Factory/Relation.lean \
    's/else \(w\.model r\)\.owns/else true/' \
    go test -tags leanmodel -count=1 -run TestFactoryAgreesWithLean ./internal/model/check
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
    's/(func \(st \*state\) time\(call int, s maybe\[string\], writes bool\) \{\n\tif !s\.known \{\n)\t\tst\.failWith\(silentFail, problem\{\}, 0\)\n/$1/' \
    go test -tags leanmodel -count=1 -run TestScheduleAgreesWithLean ./internal/schedule/chain
control "a Cron it can't read doesn't silence the task" internal/schedule/chain/chain.go \
    's/(case cronOp:\n\t\tif !o\.s\.known \{\n)\t\t\tst\.failWith\(silentFail, problem\{\}, 0\)\n/$1/' \
    go test -count=1 ./schedule
control "a later fail replaces the first" internal/schedule/chain/chain.go \
    's/if st\.fail == noFail \{/if st.fail != silentFail {/' \
    go test -count=1 ./schedule
control "the scheduler's own commands pass the kind checks" internal/schedule/chain/chain.go \
    's/maybe\[bool\]\{strings\.HasPrefix\(st\.command\.v, "schedule:"\), st\.command\.known\}/known(false)/' \
    go test -count=1 ./schedule
control "a function without a name passes" internal/schedule/chain/chain.go \
    's/known\(st\.kind == runFunc && st\.name\.v == ""\)\}/known(false)}/' \
    go test -count=1 ./schedule
control "a function's or a job's output passes" internal/schedule/chain/chain.go \
    's/\t\ttests\[1\]\.fails = nonEmpty\(st\.output\)\n//' \
    go test -count=1 ./schedule
control "OnQueue fails only with OnConnection" internal/schedule/chain/chain.go \
    's/case q == known\(true\) \|\| c == known\(true\):/case q == known(true) \&\& c == known(true):/' \
    go test -count=1 ./schedule
control "a queue or connection it can't read passes" internal/schedule/chain/chain.go \
    's/\t\tcase !q\.known \|\| !c\.known:\n\t\t\ttests\[2\]\.fails = maybe\[bool\]\{\}\n//' \
    go test -count=1 ./schedule
control "a kind check it can't tell doesn't silence the checks after it" internal/schedule/chain/chain.go \
    's/case !t\.fails\.known:\n\t\t\treturn 0, "", problem\{\}, false\n/case !t.fails.known:\n\t\t\tcontinue\n/' \
    go test -count=1 ./schedule
control "a queue is reported at the connection" internal/schedule/chain/chain.go \
    's/\t\ttests\[2\]\.call = st\.queueAt\n//' \
    go test -count=1 ./schedule
control "a name is reported at the constructor" internal/schedule/chain/chain.go \
    's/st\.name, st\.nameAt = o\.s, call/st.name = o.s/' \
    go test -count=1 ./schedule
control "an output is reported at the constructor" internal/schedule/chain/chain.go \
    's/st\.output, st\.outputAt = o\.s, call/st.output = o.s/' \
    go test -count=1 ./schedule
control "a command line that doesn't split is silent" internal/schedule/chain/chain.go \
    's/st\.fail, st\.problem = oursFail, problem\{kind: lineProblem, line: l\}/st.fail = silentFail/' \
    go test -count=1 ./schedule
control "an empty command line is silent" internal/schedule/chain/chain.go \
    's/st\.fail, st\.problem = oursFail, problem\{kind: emptyLineProblem, line: l\}/st.fail = silentFail/' \
    go test -count=1 ./schedule
control "an overlap lock of zero is silent" internal/schedule/chain/chain.go \
    's/st\.failWith\(oursFail, problem\{kind: overlapProblem, d: o\.d\.v\}, call\)/st.failWith(silentFail, problem{}, 0)/' \
    go test -count=1 ./schedule
control "the analyzer's words of a function's name differ from the framework's" internal/schedule/chain/chain.go \
    's/needsNameProblem: "a function needs a name"/needsNameProblem: "a function needs a Name"/' \
    go test -count=1 -run TestTaskMessagesAreTheFrameworks ./internal/schedule/chain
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
    's/if !ok \|\| boot\.Spread\(info, call\) \{/if !ok {/' \
    go test -count=1 ./schedule
control "a method the table doesn't hold writes nothing" internal/schedule/chain/chain.go \
    's/steps, ok := opsOf\(a, call\)\n\t\tif !ok \{/steps, ok := opsOf(a, call)\n\t\tif !ok \&\& false {/' \
    go test -count=1 -run TestAnalyzeIsSilentPastAMethodTheTableDoesntHold ./internal/schedule/chain
control "a chain on any schedule is read" internal/schedule/chain/chain.go \
    's/if !ok \|\| receiver\(pass\.TypesInfo, calls\[0\]\) != s \{/if !ok {/' \
    go test -count=1 ./schedule
control "a chain in a closure of the schedule function is read" internal/schedule/boot/boot.go \
    's/\t\t\tcase \*ast\.FuncLit:\n\t\t\t\treturn false\n//' \
    go test -count=1 ./schedule
control "a deferred chain isn't read" internal/schedule/boot/boot.go \
    's/\t\t\tcase \*ast\.DeferStmt:\n\t\t\t\tcall = n\.Call\n//' \
    go test -count=1 ./schedule
control "a schedule parameter the function assigns is read" internal/variable/variable.go \
    's/\n\treturn found\n\}/\n\treturn false\n}/' \
    go test -count=1 ./schedule
control "a schedule the function overwrites through its parameter is read" internal/variable/variable.go \
    's/if star, ok := ast\.Unparen\(e\)\.\(\*ast\.StarExpr\); ok \{/if star, ok := ast.Unparen(e).(*ast.StarExpr); ok \&\& false {/' \
    go test -count=1 ./schedule
control "a function of any two parameters is a schedule function" internal/schedule/chain/chain.go \
    's/\t\t!boot\.IsNamed\(params\.At\(0\)\.Type\(\), "context", "Context"\) \|\|\n//' \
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
control "a negative value of a cron field has no hint" internal/schedule/cron/cron.go \
    's/Problem\{Kind: Value, Hint: [^\n]*\}/Problem{Kind: Value}/' \
    go test -count=1 ./schedule
control "a range that runs backward has no hint" internal/schedule/cron/cron.go \
    's/, Hint: f\.wrapped\(from, to, l, h\)\}/}/' \
    go test -count=1 ./schedule
control "the day of the week goes on to 7" internal/schedule/cron/cron.go \
    's/end = f\.min \+ len\(f\.names\) - 1/end = f.max/' \
    go test -count=1 ./schedule
control "a range of names goes on to a number" internal/schedule/cron/cron.go \
    's/last = f\.names\[len\(f\.names\)-1\]/last = strconv.Itoa(end)/' \
    go test -count=1 ./schedule
control "a range starts again at a number before a name" internal/schedule/cron/cron.go \
    's/first = f\.names\[0\]/first = strconv.Itoa(f.min)/' \
    go test -count=1 ./schedule
control "a range from the end of a field goes on" internal/schedule/cron/cron.go \
    's/if l < end \{/if l <= f.max {/' \
    go test -count=1 ./schedule
control "a range to the start of a field starts again" internal/schedule/cron/cron.go \
    's/if h > f\.min \{/if h >= f.min {/' \
    go test -count=1 ./schedule
control "a range with steps is told to be two" internal/schedule/cron/cron.go \
    's/if stepped && p\.Kind == Backward \{/if stepped \&\& p.Kind == Step {/' \
    go test -count=1 ./schedule
control "a range over midnight on some days is told to be two" internal/schedule/cron/cron.go \
    's/p\.Kind == Backward && i < 3 && /p.Kind == Backward \&\& i < 0 \&\& /' \
    go test -count=1 ./schedule
control "Days without a day has no hint" internal/schedule/chain/chain.go \
    's/\tp\.Hint = emptied\[at\]\n/\tp.Hint = ""\n/' \
    go test -count=1 ./schedule
control "Days without a day is told as DaysOfMonth" internal/schedule/chain/chain.go \
    's/emptied\[at\]/emptied[2]/' \
    go test -count=1 ./schedule
control "a comment as a command line has no hint" internal/schedule/chain/chain.go \
    's/problem\{kind: emptyLineProblem, line: l\}/problem{kind: emptyLineProblem}/' \
    go test -count=1 ./schedule
control "an empty command line is told as a comment" internal/schedule/chain/chain.go \
    's/p\.kind == emptyLineProblem && p\.line != ""/p.kind == emptyLineProblem/' \
    go test -count=1 ./schedule
control "the oracle takes any error of Check as the schedule area's" testdata/oracle/schedule_test.go \
    's/return got, !strings\.HasPrefix\(problem, "the application has no command named "\)/return got, len(problem) >= 0/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control "the oracle cuts the task's name at its first colon" testdata/oracle/schedule_test.go \
    's/problem, ok := strings\.CutPrefix\(got, "the task "\+tasks\[0\]\.Name\+": "\)/_, problem, ok := strings.Cut(strings.TrimPrefix(got, "the task "), ": ")/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
# The Lean model of the scheduler. Each bug builds: the proofs hold for
# any space table, name list, or registry, since both sides share them,
# and say nothing of the JSON lglmodel gives. Only the runtime oracle,
# which runs the framework, sees it. A bug in check's order doesn't
# build: Analyze.sound reads the kind checks in check's order.
control --lean "the Lean model's spaces leave out U+3000" proof/LaravelGoLint/Schedule/Text.lean \
    's/  \| 0x1680 \| 0x2028 \| 0x2029 \| 0x202F \| 0x205F \| 0x3000 => true/  | 0x1680 | 0x2028 | 0x2029 | 0x202F | 0x205F => true/' \
    go test -tags scheduleoracle -count=1 -run TestLeanRuntimeAgreesWithTheFramework ./internal/schedule/chain
control --lean "the Lean model's Saturday is SAU" proof/LaravelGoLint/Schedule/Cron.lean \
    's/"FRI", "SAT"\]/"FRI", "SAU"]/' \
    go test -tags scheduleoracle -count=1 -run TestLeanRuntimeAgreesWithTheFramework ./internal/schedule/chain
control --lean "the Lean model gives an overlap lock's lifetime in seconds" proof/Main.lean \
    's/\("kind", "overlap"\), \("d", toJson d\)/("kind", "overlap"), ("d", toJson (d \/ 1000000000))/' \
    go test -tags scheduleoracle -count=1 -run TestLeanRuntimeAgreesWithTheFramework ./internal/schedule/chain
control --lean "the Lean model calls a bad line an empty one" proof/Main.lean \
    's/  \| \.line l => Json\.mkObj \[\("kind", "line"\), \("text", schedText l\)\]/  | .line _ => Json.mkObj [("kind", "emptyLine")]/' \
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
# Ticks, the schedule analyzer's other check.
control "a tick without a name passes" internal/schedule/tick/tick.go \
    's/case name == "":/case name == "" \&\& false:/' \
    go test -count=1 ./schedule
control "a tick with the name of another passes" internal/schedule/tick/tick.go \
    's/case before\.seen\[name\]:/case before.seen[name] \&\& false:/' \
    go test -count=1 ./schedule
control "a tick with a problem doesn't take its name" internal/schedule/tick/tick.go \
    's/(\t\t\tpass\.ReportRangef\(at, format, name, problem\)\n)/$1\t\t\tcontinue\n/' \
    go test -count=1 ./schedule
control "a tick it can't name doesn't silence the ticks after it" internal/schedule/tick/tick.go \
    's/case before\.unread:/case before.unread \&\& false:/' \
    go test -count=1 ./schedule
control "a Run that may be nil is read as a function" internal/schedule/tick/tick.go \
    's/return fn, fn\n/return fn == fn, true\n/' \
    go test -count=1 ./schedule
control "a nil Run is one it can't read" internal/schedule/tick/tick.go \
    's/if info\.Types\[e\]\.IsNil\(\) \{/if info.Types[e].IsNil() \&\& false {/' \
    go test -count=1 ./schedule
control "a function literal is a Run it can't read" internal/schedule/tick/tick.go \
    's/if _, ok := e\.\(\*ast\.FuncLit\); ok \{/if _, ok := e.(*ast.FuncLit); ok \&\& false {/' \
    go test -count=1 ./schedule
control "a method is a Run it can't read" internal/schedule/tick/tick.go \
    's/if sel, ok := e\.\(\*ast\.SelectorExpr\); ok \{/if sel, ok := e.(*ast.SelectorExpr); ok \&\& false {/' \
    go test -count=1 ./schedule
control "an interval it can't read is zero" internal/schedule/tick/tick.go \
    's/(every, ok := value\(t, "Every", boot\.Int\)\n\tif !ok) \{/$1 \&\& false {/' \
    go test -tags leanmodel -count=1 -run TestTicksAgreeWithLean ./internal/schedule/tick
control "an interval of zero passes" internal/schedule/tick/tick.go \
    's/if every <= 0 \{/if every < 0 {/' \
    go test -count=1 ./schedule
control "a jitter below zero passes" internal/schedule/tick/tick.go \
    's/0 <= jitter && jitter < every/jitter < every/' \
    go test -tags leanmodel -count=1 -run TestTicksAgreeWithLean ./internal/schedule/tick
control "a jitter as long as the interval passes" internal/schedule/tick/tick.go \
    's/jitter < every/jitter <= every/' \
    go test -count=1 ./schedule
control "a tick's field is reported at the tick" internal/schedule/tick/tick.go \
    's/\t\t\t\tat = v\n/\t\t\t\t_ = v\n/' \
    go test -count=1 ./schedule
control "a tick without keys is read as its first field" internal/schedule/tick/tick.go \
    's/Field\(i\)/Field(i * 0)/' \
    go test -count=1 ./schedule
control "the options given to any function are read" internal/schedule/tick/tick.go \
    's/fn != nil && \(fn\.FullName\(\) == pkgPath\+"\.New" \|\| fn\.FullName\(\) == pkgPath\+"\.Run"\)/fn != nil/' \
    go test -count=1 ./schedule
control "a function of any result is a Register function" internal/schedule/tick/tick.go \
    's/!types\.Identical\(results\.At\(0\)\.Type\(\), types\.Universe\.Lookup\("error"\)\.Type\(\)\)/false/' \
    go test -count=1 ./schedule
control "the ticks of any registrar are read" internal/schedule/tick/tick.go \
    's/pass\.TypesInfo\.Uses\[id\] != r \{/id == nil {/' \
    go test -count=1 ./schedule
control "what any method of a registrar is given is read as ticks" internal/schedule/tick/tick.go \
    's/ \|\| sel\.Sel\.Name != "Ticks"//' \
    go test -count=1 ./schedule
control "ticks given to a registrar as a slice aren't read" internal/schedule/tick/tick.go \
    's/check\(pass, elements\(call\.Args\[0\]\)\)\n/_ = 0\n/' \
    go test -count=1 ./schedule
control "the analyzer's words of a tick's Run differ from the framework's" internal/schedule/tick/tick.go \
    's/"has no Run function"/"has no Run"/' \
    go test -count=1 -run TestTickMessagesAreTheFrameworks ./internal/schedule/tick
control --in-place "a tick's want isn't what the framework says" testdata/schedule/tick/tick.go \
    's/has a jitter of 1m30s/has a jitter of 1m31s/' \
    sh -c 'cd testdata && go test -count=1 -run TestNewRejectsExactlyTheTicksTheAnalyzerReports ./oracle'
control --lean "the Lean model calls a tick without a Run one without an interval" proof/Main.lean \
    's/\| \.noRun => \("noRun", 0, 0\)/| .noRun => ("noEvery", 0, 0)/' \
    go test -tags leanmodel -count=1 -run TestTicksAgreeWithLean ./internal/schedule/tick
control --lean "the Lean model's runtime swaps a tick's interval and jitter" proof/Main.lean \
    's/every := ← schedKnown t\.every, jitter := ← schedKnown t\.jitter/every := ← schedKnown t.jitter, jitter := ← schedKnown t.every/' \
    go test -tags scheduleoracle -count=1 -run TestLeanTicksAgreeWithTheFramework ./internal/schedule/tick
# Calls of package task, the schedule analyzer's last check.
control "a limit of zero passes" internal/schedule/task/task.go \
    's/limit < 1 \{/limit < 0 {/' \
    go test -count=1 ./schedule
control "a limit it can't read is zero" internal/schedule/task/task.go \
    's/; ok && limit < 1/; (ok || true) \&\& limit < 1/' \
    go test -count=1 ./schedule
control "the limit of Map isn't read" internal/schedule/task/task.go \
    's/case pkgPath \+ "\.Map", /case /' \
    go test -count=1 ./schedule
control "the limit of Each isn't read" internal/schedule/task/task.go \
    's/"\.Map", pkgPath \+ "\.Each":/"\.Map":/' \
    go test -count=1 ./schedule
control "Run is read as First" internal/schedule/task/task.go \
    's/case pkgPath \+ "\.First":/case pkgPath + ".First", pkgPath + ".Run":/' \
    go test -count=1 ./schedule
control "First given a function is reported" internal/schedule/task/task.go \
    's/len\(call\.Args\) == 1/len(call.Args) >= 1/' \
    go test -count=1 ./schedule
# Tasks that never run or start.
control "a day with a day of the week never comes" internal/schedule/cron/cron.go \
    's/if texts\[4\] != "\*" \{/if false {/' \
    go test -count=1 ./schedule
control "the last day is a day that no month has" internal/schedule/cron/cron.go \
    's/if strings\.EqualFold\(item, "L"\) \{\n\t+return 0, false\n\t+\}\n\t+span/span/' \
    go test -count=1 ./schedule
control "February never has a day 29" internal/schedule/cron/cron.go \
    's/31, 29, 31/31, 28, 31/' \
    go test -count=1 ./schedule
control "the first day named is the only one" internal/schedule/cron/cron.go \
    's/ \|\| l < first//' \
    go test -count=1 ./schedule
control "only the first month of a range is looked at" internal/schedule/cron/cron.go \
    's/m \+= step/m += step + 100/' \
    go test -count=1 ./schedule
control "a month's step is ignored" internal/schedule/cron/cron.go \
    's/step, _ = strconv\.Atoi\(stepText\)/_, _ = strconv.Atoi(stepText)/' \
    go test -count=1 ./schedule
control "a stepped month stops at its first value" internal/schedule/cron/cron.go \
    's/if !stepped \{\n\t+high = low\n\t+\}\n\t+\}\n\n\treturn low, high, step/high = low\n\t}\n\n\treturn low, high, step/' \
    go test -count=1 ./schedule
control "a star of months names none" internal/schedule/cron/cron.go \
    's/case span == "\*":\n\tcase ranged:\n\t\tlow, _/case ranged:\n\t\tlow, _/' \
    go test -count=1 ./schedule
control "a task with a name it can't read never runs" internal/schedule/chain/chain.go \
    's/!st\.name\.known \|\| st\.fail != noFail/st.fail != noFail/' \
    go test -count=1 ./schedule
control "a task that may have failed never runs" internal/schedule/chain/chain.go \
    's/!st\.name\.known \|\| st\.fail != noFail/!st.name.known/' \
    go test -count=1 ./schedule
control "a task whose kind check may fail never runs" internal/schedule/chain/chain.go \
    's/if !t\.fails\.known \{/if false \&\& !t.fails.known {/' \
    go test -count=1 ./schedule
control "a field it can't read names no day" internal/schedule/chain/chain.go \
    's/ok && p == nil$/ok \&\& (p == nil || ok)/m' \
    go test -count=1 ./schedule
control "a parse that panics is a day that never comes" internal/schedule/chain/chain.go \
    's/ok && p == nil$/p == nil \&\& (ok || true)/m' \
    go test -count=1 ./schedule
control "a day that never comes is reported at the constructor" internal/schedule/chain/chain.go \
    's/return st\.fields\[2\]\.call,/return 0,/' \
    go test -count=1 ./schedule
control "a method expression of Exec is read from its receiver" internal/schedule/program/program.go \
    's/args = args\[1:\]/args = args/' \
    go test -count=1 ./schedule
control "a method expression of Exec without a program has one" internal/schedule/program/program.go \
    's/len\(args\) == 0/false/' \
    go test -count=1 ./schedule
control "any program of Exec is a command line" internal/schedule/program/program.go \
    's/ \|\| !isLine\(line\)//' \
    go test -count=1 ./schedule
control "a first word with a path is a program's" internal/schedule/program/program.go \
    's/ \|\| strings\.ContainsAny\(words\[0\], `\/\\`\)//' \
    go test -count=1 ./schedule
control "an interpreter is given any file" internal/schedule/program/program.go \
    's/slices\.Contains\(scripts\[words\[0\]\], path\.Ext\(words\[1\]\)\)/(scripts[words[0]] != nil \&\& path.Ext(words[1]) != "")/' \
    go test -count=1 ./schedule
control "an interpreter's script is a program's name" internal/schedule/program/program.go \
    's/return slices\.Contains\(scripts\[words\[0\]\], path\.Ext\(words\[1\]\)\) \|\| /return path.Ext("") != "" || /' \
    go test -count=1 ./schedule
control "an option after a word is part of a name" internal/schedule/program/program.go \
    's/ \|\| slices\.ContainsFunc\(words\[1:\], isOption\)//' \
    go test -count=1 ./schedule
control "a number after a dash is an option" internal/schedule/program/program.go \
    's/unicode\.IsLetter\(\[\]rune\(name\)\[0\]\)/(unicode.IsLetter([]rune(name)[0]) || true)/' \
    go test -count=1 ./schedule
control "any word is an option" internal/schedule/program/program.go \
    's/name != word && //' \
    go test -count=1 ./schedule
control "a dash alone is an option" internal/schedule/program/program.go \
    's/name != "" && //' \
    go test -count=1 ./schedule
control "a line with a quote has a fix" internal/schedule/program/program.go \
    's/case strings\.ContainsAny\(line, "[^\n]*~"\) \|\| /case /' \
    go test -count=1 ./schedule
control "a variable of the environment is a program" internal/schedule/program/program.go \
    's/isShell\(s\) \|\| variable\.MatchString\(words\[0\]\)/isShell(s)/' \
    go test -count=1 ./schedule
control "a pipe is an argument" internal/schedule/program/program.go \
    's/case isShell\(line\):/case false:/' \
    go test -count=1 ./schedule
control "a pipe with arguments is given to Shell" internal/schedule/program/program.go \
    's/if more \{\n\t+return ""\n\t+\}\n\n\t+return ": call/return ": call/' \
    go test -count=1 ./schedule
control "the other arguments are left out of the fix" internal/schedule/program/program.go \
    's/words = append\(words, "\.\.\."\)/words = append(words)/' \
    go test -count=1 ./schedule
control "a program of one word is a command line" internal/schedule/program/program.go \
    's/len\(words\) < 2 \|\| //' \
    go test -count=1 ./schedule
control "a tool with a command is a program's name" internal/schedule/program/program.go \
    's/ \|\| slices\.Contains\(tools, words\[0\]\)//' \
    go test -count=1 ./schedule
control "a pipe is part of a name" internal/schedule/program/program.go \
    's/isKnown\(words\) \|\| isShell\(s\) \|\| /isKnown(words) || /' \
    go test -count=1 ./schedule
control "an && is part of a name" internal/schedule/program/program.go \
    's/ \|\| strings\.Contains\(s, "&&"\)//' \
    go test -count=1 ./schedule
control "an & makes a command line" internal/schedule/program/program.go \
    's/strings\.Contains\(s, "&&"\)/strings.Contains(s, "\&")/' \
    go test -count=1 ./schedule
control "a variable before a program is an argument" internal/schedule/program/program.go \
    's/~"\) \|\| variable\.MatchString\(words\[0\]\):/~"):/' \
    go test -count=1 ./schedule
control "a line with a semicolon has a fix" internal/schedule/program/program.go \
    's/case strings\.ContainsAny\(line, "&;"\) \|\| /case /' \
    go test -count=1 ./schedule
control "a program whose name may hold a space has a fix" internal/schedule/program/program.go \
    's/ \|\| !isKnown\(words\) && [^\n]*:\n/:\n/' \
    go test -count=1 ./schedule
control "a tool's command has no fix" internal/schedule/program/program.go \
    's/!isKnown\(words\) && !isOption/!isOption/' \
    go test -count=1 ./schedule
control "a program before an option may hold a space" internal/schedule/program/program.go \
    's/ && !isOption\(words\[1\]\)//' \
    go test -count=1 ./schedule
control "a program before a path may hold a space" internal/schedule/program/program.go \
    's/ && words\[1\]\[0\] != [^:]*:/:/' \
    go test -count=1 ./schedule
control "a window shuts no time out" internal/schedule/chain/chain.go \
    's/return within != w\.inside/return within != w.inside \&\& false/' \
    go test -count=1 ./schedule
control "a window that crosses midnight is empty" internal/schedule/chain/chain.go \
    's/at >= w\.start \|\| at <= w\.end/false/' \
    go test -count=1 ./schedule
control "a method that takes a time replaces one" internal/schedule/chain/chain.go \
    's/!frequency \|\| was == 0/(!frequency \&\& false) || was == 0/' \
    go test -count=1 ./schedule
control "the same value set again is a replaced one" internal/schedule/chain/chain.go \
    's/before\.value == w\.value \|\|/(before.value == w.value \&\& false) ||/' \
    go test -count=1 ./schedule
control "a task of a period may pick a day of the week" internal/schedule/chain/chain.go \
    's/!slices\.Contains\(duePeriods, period\) \|\| !/!/' \
    go test -count=1 ./schedule
control "a task of two kinds of days has an order" internal/schedule/chain/chain.go \
    's/ && \(texts\[2\] == "\*" \|\| texts\[4\] == "\*"\)//' \
    go test -count=1 ./schedule
control "a replaced time comes before the days" internal/schedule/chain/chain.go \
    's/dueNever, dueEither, dueReplaced,/dueNever, dueReplaced, dueEither,/' \
    go test -count=1 ./schedule
control "HourlyAt has an order with a longer period" internal/schedule/chain/chain.go \
    's/ && chosen != "HourlyAt"//' \
    go test -count=1 ./schedule
control "Weekdays alone is a task of every minute" internal/schedule/chain/chain.go \
    's/"Sundays", "Days",\n\}/"Sundays", "Days", "Weekdays",\n}/' \
    go test -count=1 ./schedule
control "a window says nothing of the minutes" internal/schedule/chain/chain.go \
    's/\[\]string\{"Between", "UnlessBetween", "When", "Skip"\}/[]string{}/' \
    go test -count=1 ./schedule
control "the functions of any package named task are read" internal/schedule/task/task.go \
    's/switch fn\.FullName\(\) \{/switch pkgPath + "." + fn.Name() {/' \
    go test -count=1 ./schedule
control "a call of several results is read as the arguments of a task call" internal/schedule/task/task.go \
    's/ \|\| boot\.Spread\(pass\.TypesInfo, call\)//' \
    go test -count=1 ./schedule
control "a task call through a variable has a callee" internal/schedule/task/task.go \
    's/fn == nil \|\| //' \
    go test -count=1 ./schedule
control "a limit is reported at its call" internal/schedule/task/task.go \
    's/ReportRangef\(call\.Args\[limitArg\], /ReportRangef(call, /' \
    go test -count=1 ./schedule
control "the analyzer's words of a limit differ from the framework's" internal/schedule/task/task.go \
    's/it must be at least 1/it has to be at least 1/' \
    go test -count=1 -run TestMessagesAreTheFrameworks ./internal/schedule/task
control --in-place "a task call's want isn't what the framework says" testdata/schedule/task/task.go \
    's/the limit is -4/the limit is -5/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
# The Username of auth.ModelUsers, which modelcolumn checks.
control "a provider's Username isn't read" internal/model/calls/calls.go \
    's/case fn\.FullName\(\) == rootPath\+"\.Users":/case false:/' \
    go test -count=1 -run TestAnalyzer ./modelcolumn
control "a FindForLogin call's Username isn't read" internal/model/calls/calls.go \
    's/case findsForLogin\(fn\):/case false:/' \
    go test -count=1 -run TestAnalyzer ./modelcolumn
control "every method of ModelUsers reads Username" internal/model/calls/calls.go \
    's/fn\.Name\(\) != "FindForLogin" \|\| //' \
    go test -count=1 -run TestAnalyzer ./modelcolumn
control "a ModelUsers of any package is auth's" internal/model/calls/calls.go \
    's/ \|\| fn\.Pkg\(\)\.Path\(\) != authPath \{/ {/' \
    go test -count=1 -run TestAnalyzer ./modelcolumn
control "the FindForLogin of any type of auth is ModelUsers's" internal/model/calls/calls.go \
    's/return ok && n\.Obj\(\)\.Name\(\) == "ModelUsers"/return ok \&\& n.Obj().Name() != ""/' \
    go test -count=1 -run TestAnalyzer ./modelcolumn
control "a provider's own FindForLogin reads Username" internal/model/calls/calls.go \
    's/if !findsForLogin\(method\) \{/if method == nil {/' \
    go test -count=1 -run TestAnalyzer ./modelcolumn
control "an empty Username is a column" internal/model/calls/calls.go \
    's/ \|\| value\.ExactString\(\) == `""`//' \
    go test -count=1 -run TestAnalyzer ./modelcolumn
control "a pointer to a literal isn't read" internal/model/calls/calls.go \
    's/ok && u\.Op == token\.AND \{\n\t\te = /ok \&\& u.Op == token.MUL {\n\t\te = /' \
    go test -count=1 -run TestAnalyzer ./modelcolumn
control "a key that names a promoted field isn't read" internal/model/calls/calls.go \
    's/at := slices\.Index\(path, field\.Origin\(\)\); at >= 0/at := slices.Index(path, field.Origin()); at == 0/' \
    go test -count=1 -run TestAnalyzer ./modelcolumn
control "a field of a generic struct isn't its origin's" internal/model/calls/calls.go \
    's/slices\.Index\(path, field\.Origin\(\)\)/slices.Index(path, field)/' \
    go test -count=1 -run TestAnalyzer ./modelcolumn
control "a literal without keys gives only its first field" internal/model/calls/calls.go \
    's/structOf\(info\.TypeOf\(lit\)\)\.Field\(i\)/structOf(info.TypeOf(lit)).Field(0 * i)/' \
    go test -count=1 -run TestAnalyzer ./modelcolumn
control "the login of a join row is checked" internal/model/check/check.go \
    's/\(c\.AtCreate \|\| c\.Name == "FindForLogin"\) && m\.JoinRow/c.AtCreate \&\& m.JoinRow/' \
    go test -count=1 -run TestAnalyzer ./modelcolumn
control "a login may name an embedded struct" internal/model/calls/calls.go \
    's/Compares: "=", Gives: "string"\}/Compares: "="}/' \
    go test -count=1 -run TestAnalyzer ./modelcolumn
control "a login by an embedded struct has no hint" internal/model/check/check.go \
    's/, c\.Spec\.Gives, "the string is the login: [^"]*"\)/, c.Spec.Gives)/' \
    go test -count=1 -run TestAnalyzer ./modelcolumn
control "a login's Where differs from the framework's" internal/model/calls/calls.go \
    's/Compares: "=", Gives: "string"\}/Compares: "!=", Gives: "string"}/' \
    go test -count=1 -run TestLoginIsTheFrameworksWhere ./internal/model/calls
control --in-place "a provider's want isn't what the framework says" testdata/auth/column/column.go \
    's/(Members\{Username: \("login"\)\}\) \/\/ want `Member has no column )"login"/$1"logon"/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control "the auth page shows a report the analyzer doesn't give" docs/auth.md \
    's/Member has no column "login"/Member has no column "logon"/' \
    go test -count=1 ./internal/readme
control "the auth page lists a silent example that reports" docs/auth.md \
    's/auth\.ModelUsers\[Member\]\{Username: column\}/auth.ModelUsers[Member]{Username: "login"}/' \
    go test -count=1 ./internal/readme
# Constant patterns, the validationrule analyzer's first check.
control "the patterns of Regex aren't read" validationrule/validationrule.go \
    's/case rulePath \+ "\.Regex", /case /' \
    go test -count=1 ./validationrule
control "the patterns of NotRegex aren't read" validationrule/validationrule.go \
    's/"\.Regex", rulePath \+ "\.NotRegex":/".Regex":/' \
    go test -count=1 ./validationrule
control "the functions of any package named rule are read" validationrule/validationrule.go \
    's/switch fn\.FullName\(\) \{/switch rulePath + "." + fn.Name() {/' \
    go test -count=1 ./validationrule
control "a rule called through a variable has a callee" validationrule/validationrule.go \
    's/if fn == nil \{/if false {/' \
    go test -count=1 ./validationrule
control "a pattern it can't read is one that doesn't compile" validationrule/validationrule.go \
    's/if pattern == nil \{\n\t+return/if pattern == nil {\n\t\t\t\t\tpattern = constant.MakeString("(")/' \
    go test -count=1 ./validationrule
control "a pattern that compiles is reported" validationrule/validationrule.go \
    's/; message != "" \{/; message != "" || true {/' \
    go test -count=1 ./validationrule
control "a pattern is reported at its call" validationrule/validationrule.go \
    's/ReportRangef\(call\.Args\[0\], /ReportRangef(call, /' \
    go test -count=1 ./validationrule
control "a pattern is compiled as POSIX" validationrule/validationrule.go \
    's/regexp\.MustCompile\(pattern\)/regexp.MustCompilePOSIX(pattern)/' \
    go test -count=1 ./validationrule
control --in-place "a pattern's want isn't what the framework says" testdata/validation/regex/regex.go \
    's/missing argument to repetition operator/missing argument for repetition operator/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
# The misplaced Sometimes of a form.
control "a command's types are written with its import path" internal/model/schema/type.go \
    's/if pkg\.Name\(\) == "main" \{/if false {/' \
    go test -count=1 -run TestTypeStringOfACommandIsReflects ./internal/model/schema
# The name of a type declared in a function.
control "a type declared in a generic function is given by its bare name" internal/model/schema/type.go \
    's/\(w\.link \|\| typeInGeneric\(obj\)\)/w.link/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "the link name of a type declared in a function has no number" internal/model/schema/type.go \
    's/\(w\.link \|\| typeInGeneric\(obj\)\)/typeInGeneric(obj)/' \
    go test -count=1 -run TestTypeStringIsReflects ./internal/model/schema
control "any function around a type is generic" internal/model/schema/type.go \
    's/sig\.RecvTypeParams\(\)\.Len\(\) == 0/sig.RecvTypeParams().Len() < 0/' \
    go test -count=1 -run TestTypeStringOfALocalTypeIsReflects ./internal/model/schema
control "a function's own type parameters aren't its types'" internal/model/schema/type.go \
    's/if sig\.TypeParams\(\)\.Len\(\) == 0 && /if /' \
    go test -count=1 -run TestTypeStringOfALocalTypeIsReflects ./internal/model/schema
control "a receiver's type parameters aren't its method's types'" internal/model/schema/type.go \
    's/ && sig\.RecvTypeParams\(\)\.Len\(\) == 0 \{/ {/' \
    go test -count=1 -run TestTypeStringOfALocalTypeIsReflects ./internal/model/schema
control "a generic function anywhere holds every type" internal/model/schema/type.go \
    's/if s == fn\.Scope\(\) \{/if true {/' \
    go test -count=1 -run TestTypeStringOfALocalTypeIsReflects ./internal/model/schema
control "a type in a closure isn't in the function around it" internal/model/schema/type.go \
    's/s != nil; s = s\.Parent\(\)/s == obj.Parent(); s = s.Parent()/' \
    go test -count=1 -run TestTypeStringOfALocalTypeIsReflects ./internal/model/schema
control "no function holds a type" internal/model/schema/type.go \
    's/if holds\(o\) \{/if holds(o) \&\& false {/' \
    go test -count=1 -run TestTypeStringOfALocalTypeIsReflects ./internal/model/schema
control "no method holds a type" internal/model/schema/type.go \
    's/; ok && slices\.ContainsFunc\(/; ok \&\& false \&\& slices.ContainsFunc(/' \
    go test -count=1 -run TestTypeStringOfALocalTypeIsReflects ./internal/model/schema
control "a model declared in a generic function is read" internal/model/schema/read.go \
    's/ \|\| !TypeSpellable\(n\)\)/)/' \
    go test -count=1 -run TestAnalyzer ./modelrelation
control "a join row whose name isn't known is named" internal/model/schema/read.go \
    's/if !TypeSpellable\(t\) \|\| /if /' \
    go test -count=1 -run TestAnalyzer ./modelcolumn
control "a join row's model whose name isn't known is named" internal/model/schema/read.go \
    's/ \|\| !TypeSpellable\(embedded\.Type\(\)\) \{/ {/' \
    go test -count=1 -run TestAnalyzer ./modelcolumn
control "an embed is given a type whose name isn't known" internal/model/check/check.go \
    's/return schema\.TypeString\(t\), schema\.TypeSpellable\(t\)/return schema.TypeString(t), true/' \
    go test -count=1 -run TestAnalyzer ./modelcolumn
control "a nil parent is given by its type" internal/model/schema/type.go \
    's/case types\.UntypedNil:/case types.UntypedRune:/' \
    go test -count=1 -run TestAnalyzer ./modelrelation
control "a tag's words with a type that isn't known are reported" modeltag/modeltag.go \
    's/if !ok \|\| words == "" \{/if !ok {/' \
    go test -count=1 -run TestAnalyzer ./modeltag
control "a Sometimes in a named field is misplaced" internal/validation/form/form.go \
    's/if !direct \{/if true {/' \
    go test -count=1 ./validationform
control "a Sometimes may hold a Sometimes" internal/validation/form/form.go \
    's/w\.visit\(value, false, /w.visit(value, true, /' \
    go test -count=1 ./validationform
control "a type parameter holds nothing" internal/validation/form/form.go \
    's/if isOpen\(t\) && !w\.declared \{/if false {/' \
    go test -count=1 ./validationform
control "a map keyed by a type parameter holds nothing" internal/validation/form/form.go \
    's/t = m\.Key\(\)/_ = m/' \
    go test -count=1 ./validationform
control "Validate's walk of a tree ends" internal/validation/form/form.go \
    's/if contains\(wraps, t\) \{\n\t\t\treturn true/if contains(wraps, t) {\n\t\t\treturn false/' \
    go test -count=1 ./validationform
control "a pointer or a list seen before ends the walk" internal/validation/form/form.go \
    's/if contains\(w\.seen, t\) \{\n\t\t\treturn false/if contains(w.seen, t) {\n\t\t\treturn true/' \
    go test -count=1 ./validationform
control "a struct seen before ends the walk" internal/validation/form/form.go \
    's/if contains\(w\.seen, t\) \{\n\t\treturn false/if contains(w.seen, t) {\n\t\treturn true/' \
    go test -count=1 ./validationform
control "Validate walks into a field that reads text" internal/validation/form/form.go \
    's/ && readsText\(t\) \{/ \&\& false \&\& readsText(t) {/' \
    go test -count=1 ./validationform
control "Validate takes a form that reads text as a scalar" internal/validation/form/form.go \
    's/w\.schema && len\(w\.seen\) > 0 && /w.schema \&\& /' \
    go test -count=1 ./validationform
control "a binding call takes a field that reads text as a scalar" internal/validation/form/form.go \
    's/w\.schema && len\(w\.seen\) > 0 && /len(w.seen) > 0 \&\& /' \
    go test -count=1 ./validationform
control "the Rules method of a type that reads text is no problem" internal/validation/form/form.go \
    's/return mayHaveMethod\(t, "Rules"\)/return false/' \
    go test -count=1 ./validationform
control "two fields of one name are no problem" internal/validation/form/form.go \
    's/if twice != nil && w\.schema \{/if false {/' \
    go test -count=1 ./validationform
control "path syntax in a name is no problem" internal/validation/form/form.go \
    's/if w\.schema && f\.hasPathSyntax\(\) \{/if false {/' \
    go test -count=1 ./validationform
control "a name may hold a dot" internal/validation/form/form.go \
    's/strings\.Contains\(f\.name, "\."\) \|\| //' \
    go test -count=1 ./validationform
control "a name may be an asterisk" internal/validation/form/form.go \
    's/ \|\| f\.name == "\*"//' \
    go test -count=1 ./validationform
control "a Rules method that Validate can't call is no problem" internal/validation/form/form.go \
    's/ rules != nil \{/ false \&\& rules != nil {/' \
    go test -count=1 ./validationform
control "a binding call looks for other problems" internal/validation/form/form.go \
    's/if twice != nil && w\.schema \{/if twice != nil {/' \
    go test -count=1 ./validationform
control "embedded structs aren't walked" internal/validation/form/form.go \
    's/name == "" && w\.visit\(/name == "" \&\& false \&\& w.visit(/' \
    go test -count=1 ./validationform
control "an embedded Sometimes is a named field" internal/validation/form/form.go \
    's/w\.visit\(f\.Type\(\), false, /w.visit(f.Type(), true, /' \
    go test -count=1 ./validationform
control "a type argument's mistake is at the generic type's field" internal/validation/form/form.go \
    's/if w\.declared \|\| f\.Origin\(\) == f \{/if true {/' \
    go test -count=1 ./validationform
control "a generic type's own mistake is at the field around it" internal/validation/form/form.go \
    's/if d\.found != nil \{/if false {/' \
    go test -count=1 ./validationform
control "a generic type's well-placed Sometimes has its argument's mistake" internal/validation/form/form.go \
    's/d\.visit\(f\.Origin\(\)\.Type\(\), direct, /d.visit(f.Origin().Type(), false, /' \
    go test -count=1 ./validationform
control "a type parameter hides what a generic type declares after it" internal/validation/form/form.go \
    's/if isOpen\(t\) && !w\.declared \{/if isOpen(t) {/' \
    go test -count=1 ./validationform
control "a generic type's map of any string keys holds nothing" internal/validation/form/form.go \
    's/isOpen\(u\) \|\| ok/ok/' \
    go test -count=1 ./validationform
control "a map of any keys is walked" internal/validation/form/form.go \
    's/ok && key\.Kind\(\) == types\.String/ok \&\& key != nil/' \
    go test -count=1 ./validationform
control "a map of named string keys isn't walked" internal/validation/form/form.go \
    's/u\.Key\(\)\.Underlying\(\)\.\(\*types\.Basic\)/types.Unalias(u.Key()).(*types.Basic)/' \
    go test -count=1 ./validationform
control "pointers aren't walked" internal/validation/form/form.go \
    's/case \*types\.Pointer:\n\t\treturn u\.Elem\(\)/case *types.Pointer:\n\t\treturn nil/' \
    go test -count=1 ./validationform
control "slices aren't walked" internal/validation/form/form.go \
    's/case \*types\.Slice:\n\t\treturn u\.Elem\(\)/case *types.Slice:\n\t\treturn nil/' \
    go test -count=1 ./validationform
control "arrays aren't walked" internal/validation/form/form.go \
    's/case \*types\.Array:\n\t\treturn u\.Elem\(\)/case *types.Array:\n\t\treturn nil/' \
    go test -count=1 ./validationform
control "the Sometimes of any package is validation's" internal/validation/form/form.go \
    's/ && n\.Obj\(\)\.Pkg\(\)\.Path\(\) == path//' \
    go test -count=1 ./validationform
control "a field that an outer one hides is the form's" internal/validation/form/form.go \
    's/case !hidden\[name\]:/default:/' \
    go test -count=1 ./validationform
control "a struct embedded twice claims its names once" internal/validation/form/form.go \
    's/next\[j\]\.again = lastWay\(.*\)/next[j].again = nil/' \
    go test -count=1 ./validationform
control "one of two fields of one name is the form's" internal/validation/form/form.go \
    's/if again\[f\.name\] == nil \{/if true {/' \
    go test -count=1 ./validationform
control "a struct that embeds itself has no fields" internal/validation/form/form.go \
    's/(if contains\(visited, at\.t\) \{\n\t+)continue/$1return nil, nil/' \
    go test -count=1 ./validationform
control "an unexported field has a name" internal/validation/form/form.go \
    's/if !f\.Exported\(\) \|\| name == "-"/if name == "-"/' \
    go test -count=1 ./validationform
control "a field tagged - has a name" internal/validation/form/form.go \
    's/if !f\.Exported\(\) \|\| name == "-"/if !f.Exported()/' \
    go test -count=1 ./validationform
control "an embedded struct has no name of its own" internal/validation/form/form.go \
    's/if name != "" \{/if name != "" \&\& !f.Embedded() {/' \
    go test -count=1 ./validationform
control "an embedded interface has a name" internal/validation/form/form.go \
    's/\t\tcase \*types\.Interface:\n\t\t\treturn "", false\n//' \
    go test -count=1 ./validationform
control "the options of a json tag are a name" internal/validation/form/form.go \
    's/Get\("json"\), ","\)/Get("json"), ";")/' \
    go test -count=1 ./validationform
control "a Rules method may take a parameter" internal/validation/form/form.go \
    's/if params\.Len\(\) == 0 \{/if true {/' \
    go test -count=1 ./validationform
control "a Rules method may give two results" internal/validation/form/form.go \
    's/return results\.Len\(\) == 1/return true/' \
    go test -count=1 ./validationform
control "a Rules method may give anything" internal/validation/form/form.go \
    's/ \|\| !isDeclared\(results\.At\(0\)\.Type\(\), validationPath, "Rules"\)//' \
    go test -count=1 ./validationform
control "an embedded list may have a Rules method" internal/validation/form/form.go \
    's/if !isStruct \|\| /if false \&\& !isStruct || /' \
    go test -count=1 ./validationform
control "an unexported embedded struct may have a Rules method" internal/validation/form/form.go \
    's/!isStruct \|\| !f\.Exported\(\) \|\| /!isStruct || /' \
    go test -count=1 ./validationform
control "an embedded struct tagged - may have a Rules method" internal/validation/form/form.go \
    's/ \|\| jsonName\(st\.Tag\(i\)\) == "-"//' \
    go test -count=1 ./validationform
control "a type with two embedded Rules methods has none" internal/validation/form/form.go \
    's/_, index, _ := (.*)\n\n\treturn index != nil/obj, _, _ := $1\n\n\treturn obj != nil/' \
    go test -count=1 ./validationform
control "a type reads text only by value" internal/validation/form/form.go \
    's/types\.Implements\(types\.NewPointer\(t\), /types.Implements(t, /' \
    go test -count=1 ./validationform
control "a function that walks a form isn't read" internal/validation/entry/entry.go \
    's/\n\trequest \+ "Query": [^\n]*//' \
    go test -count=1 -run TestPointsAreTheFrameworks ./internal/validation/entry
control "a form is another argument" internal/validation/entry/entry.go \
    's/\{1, requests\}/{0, requests}/' \
    go test -count=1 ./validationform
control "Validate walks as a binding call does" internal/validation/entry/entry.go \
    's/\{1, validates\}/{1, binds}/' \
    go test -count=1 ./validationform
control "a form that isn't a struct is walked by every call" internal/validation/entry/entry.go \
    's/g\.point\.walk != binds && !ok/false \&\& !ok/' \
    go test -count=1 ./validationform
control "a binding function through a variable has a callee" internal/validation/entry/entry.go \
    's/if fn == nil \{/if false {/' \
    go test -count=1 ./validationform
control "a method of any type with a request's names is read" internal/validation/entry/entry.go \
    's/name := fn\.Origin\(\)\.FullName\(\)/name := request + fn.Name()/' \
    go test -count=1 ./validationform
control "the receiver of a method expression is its form" internal/validation/entry/entry.go \
    's/== types\.MethodExpr/== types.FieldVal/' \
    go test -count=1 ./validationform
control "a call of several results has a form" internal/validation/entry/entry.go \
    's/; several \{/; false \&\& several {/' \
    go test -count=1 ./validationform
control "a form in an interface is known" internal/validation/entry/entry.go \
    's/if !ok \{\n\t\t\treturn nil\n\t\t\}\n\t\tt = /if false \&\& !ok {\n\t\t\treturn nil\n\t\t}\n\t\tt = /' \
    go test -count=1 ./validationform
control "a type whose words aren't known is reported" internal/validation/entry/entry.go \
    's/if words == "" \{/if false {/' \
    go test -count=1 ./validationform
control "a mistake is reported at each call" internal/validation/entry/entry.go \
    's/reported\[mistake\] = mistake != nil/reported[mistake] = false/' \
    go test -count=1 ./validationform
control "a form that is a mistake itself is reported at each call" internal/validation/entry/entry.go \
    's/forms\.Set\(t, true\) != nil/forms.Set(t, true) == false/' \
    go test -count=1 ./validationform
control "a generic type's mistake is reported for each instance" internal/validation/form/form.go \
    's/append\(inner, field\.Origin\(\)\)/append(inner, field)/' \
    go test -count=1 ./validationform
control "a mistake is reported in another package" internal/validation/entry/entry.go \
    's/o\.Pkg\(\) == pass\.Pkg/o.Pkg() != nil/' \
    go test -count=1 ./validationform
control "a mistake in a field is reported at the call" internal/validation/form/form.go \
    's/if field == nil \{/if true {/' \
    go test -count=1 ./validationform
control --lean "the Lean model walks into a field that reads text" proof/Main.lean \
    's/text := ← j\.getObjValAs\? Bool "text", refuses/text := (← j.getObjValAs? Bool "text") \&\& false, refuses/' \
    go test -tags leanmodel -count=1 -run TestWalkAgreesWithLean ./internal/validation/form
control "generated forms pass with a struct embedded twice claiming its names once" internal/validation/form/form.go \
    's/next\[j\]\.again = lastWay\(.*\)/next[j].again = nil/' \
    go test -tags schemaoracle -count=1 -run TestWalkAgreesWithTheFramework ./internal/validation/form
control --in-place "a misplaced Sometimes's want isn't what the framework says" testdata/validation/sometimes/sometimes.go \
    's/Sometimes\\\[bool\\\] can only be used/Sometimes\\[bool\\] may only be used/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control "the validation page shows a report the analyzer doesn't give" docs/validation.md \
    's/validation\.Sometimes\[string\] can only be used/validation.Sometimes[int] can only be used/' \
    go test -count=1 ./internal/readme
control "an embedded type's Rules method is no problem" internal/validation/form/form.go \
    's/if w\.schema && mayRefuseEmbeds\(st\) \{/if false {/' \
    go test -count=1 ./validationform
control "a form's own Rules method is read when the call gives rules" internal/validation/form/form.go \
    's/\(len\(w\.seen\) > 0 \|\| !w\.given\)/true/' \
    go test -count=1 ./validationform
control "the rules of a call take the place of every Rules method" internal/validation/form/form.go \
    's/\(len\(w\.seen\) > 0 \|\| !w\.given\)/!w.given/' \
    go test -count=1 ./validationform
control "the Rules method of an embedded struct is the form's" internal/validation/form/form.go \
    's/!own && embedsRules\(t, nil\)/(own \&\& false)/' \
    go test -count=1 ./validationform
control "a Rules method that a form has from another type is no problem" internal/validation/form/form.go \
    's/!own && embedsRules\(t, nil\)/!own/' \
    go test -count=1 ./validationform
control "a form's Rules method is that of a struct it embeds" internal/validation/form/form.go \
    's/!own && embedsRules\(t, nil\)/(own || true) \&\& embedsRules(t, nil)/' \
    go test -count=1 ./validationform
control "the structs that an embedded struct embeds have no Rules" internal/validation/form/form.go \
    's/ \|\| !types\.IsInterface\(inner\) && embedsRules\(inner, seen\)//' \
    go test -count=1 ./validationform
control "the Rules method of an embedded interface is the form's" internal/validation/form/form.go \
    's/ruler := /ruler := false \&\& /' \
    go test -count=1 ./validationform
control "the framework finds an unexported embedded interface" internal/validation/form/form.go \
    's/f\.Embedded\(\) && f\.Exported\(\) && types\.IsInterface/f.Embedded() \&\& types.IsInterface/' \
    go test -count=1 ./validationform
control "a field of an interface type is embedded" internal/validation/form/form.go \
    's/f\.Embedded\(\) && f\.Exported\(\) && types\.IsInterface/f.Exported() \&\& types.IsInterface/' \
    go test -count=1 ./validationform
control "an embedded struct with a json tag gives the form its Rules" internal/validation/form/form.go \
    's/direct := ok && name == ""/direct := ok \&\& name != "-"/' \
    go test -count=1 ./validationform
control "reflection finds a generic method" internal/validation/form/form.go \
    's/ \|\| method\.Signature\(\)\.TypeParams\(\)\.Len\(\) > 0//' \
    go test -count=1 ./validationform
control "a Rules method that takes the request can't be called" internal/validation/form/form.go \
    's/return w\.request && /return false \&\& w.request \&\& /' \
    go test -count=1 ./validationform
control "validation.Validate has a request for a Rules method" internal/validation/form/form.go \
    's/return w\.request && /return /' \
    go test -count=1 ./validationform
control "a Rules method may take the request and more" internal/validation/form/form.go \
    's/params\.Len\(\) == 1 && isRequest/isRequest/' \
    go test -count=1 ./validationform
control "a Rules method may take anything for the request" internal/validation/form/form.go \
    's/ && isRequest\(params\.At\(0\)\.Type\(\)\)//' \
    go test -count=1 ./validationform
control "a Rules method that takes the request may give one result" internal/validation/form/form.go \
    's/ && results\.Len\(\) == 2 && isError/ \&\& isError/' \
    go test -count=1 ./validationform
control "a Rules method that takes the request may give any second result" internal/validation/form/form.go \
    's/ && isError\(results\.At\(1\)\.Type\(\)\)//' \
    go test -count=1 ./validationform
control "a Rules method with a parameter is ignored for its result" internal/validation/form/form.go \
    's/if sig\.Params\(\)\.Len\(\) == 0 && sig/if sig/' \
    go test -count=1 ./validationform
control "a Rules method without a result is ignored for it" internal/validation/form/form.go \
    's/ && sig\.Results\(\)\.Len\(\) == 1 \{/ {/' \
    go test -count=1 ./validationform
control "a variadic Rules method takes a list" internal/validation/form/form.go \
    's/sig\.Variadic\(\)\)/false)/' \
    go test -count=1 ./validationform
control "a call of web.Request looks for a Sometimes after the Rules methods" internal/validation/form/request.go \
    's/if w\.visit\(t, false, nil, nil\) \{/if false {/' \
    go test -count=1 ./validationform
control "a call of web.Request reads no other problem before the Rules methods" internal/validation/form/request.go \
    's/ended = b\.visit\(t, bindField\{\}\)/b.visit(t, bindField{})/' \
    go test -count=1 ./validationform
control "an Authorize method may take anything" internal/validation/form/authorize.go \
    's/ && isRequest\(params\.At\(0\)\.Type\(\)\)//' \
    go test -count=1 ./webform
control "an Authorize method may take nothing" internal/validation/form/authorize.go \
    's/params\.Len\(\) == 1 && isRequest/isRequest/' \
    go test -count=1 ./webform
control "an Authorize method may give two results" internal/validation/form/authorize.go \
    's/ && results\.Len\(\) == 1//' \
    go test -count=1 ./webform
control "an Authorize method may give anything" internal/validation/form/authorize.go \
    's/ && isError\(results\.At\(0\)\.Type\(\)\)//' \
    go test -count=1 ./webform
control "a call of web.Request walks a tree to its end" internal/validation/form/authorize.go \
    's/return contains\(wraps, t\) \|\| w\.visit/return !contains(wraps, t) \&\& w.visit/' \
    go test -count=1 ./webform
control "a call of web.Request takes two fields of one name" internal/validation/form/authorize.go \
    's/if twice != nil \{/if false {/' \
    go test -count=1 ./validationform
control "a call of web.Request looks at no embedded struct" internal/validation/form/authorize.go \
    's/if f\.Embedded\(\) && w\.visitEmbed/if false \&\& w.visitEmbed/' \
    go test -count=1 ./validationform
control "input binds to any type" internal/validation/form/bind.go \
    's/case inField == "":/case true:/' \
    go test -count=1 ./webform
control "input binds to no interface" internal/validation/form/bind.go \
    's/if !u\.Empty\(\) \{/if true {/' \
    go test -count=1 ./webform
control "input binds to any interface" internal/validation/form/bind.go \
    's/if !u\.Empty\(\) \{/if false {/' \
    go test -count=1 ./webform
control "input binds to a function" internal/validation/form/bind.go \
    's/case \*types\.Signature, \*types\.Chan:/case *types.Chan:/' \
    go test -count=1 ./webform
control "input binds to a complex number" internal/validation/form/bind.go \
    's/u\.Info\(\)&types\.IsComplex != 0 \|\| //' \
    go test -count=1 ./webform
control "a transform tag is never refused" internal/validation/form/bind.go \
    's/; tag != "" \{/; tag != "" \&\& false {/' \
    go test -count=1 ./webform
control "a transform tag may name anything" internal/validation/form/bind.go \
    's/case tag != "lowercase" && tag != "uppercase":/case false:/' \
    go test -count=1 ./webform
control "a transform tag may be on a field of any type" internal/validation/form/bind.go \
    's/case !mayHoldText\(t\):/case false:/' \
    go test -count=1 ./webform
control "a transform tag may be on a field that reads text" internal/validation/form/bind.go \
    's/if readsText\(t\) \{/if false {/' \
    go test -count=1 ./webform
control "a transform tag may not be on a Sometimes" internal/validation/form/bind.go \
    's/inner := sometimesValue\(t\)/inner := types.Type(nil)/' \
    go test -count=1 ./webform
control "a transform tag may not be on a list" internal/validation/form/bind.go \
    's/\t\t\tinner = element\(t\)/\t\t\t_ = element(t)/' \
    go test -count=1 ./webform
control "a call that only binds a form reads its Rules methods" internal/validation/entry/entry.go \
    's/\{0, binds\}/{0, requests}/' \
    go test -count=1 ./validationform
control "a call that validates a form only binds it" internal/validation/entry/entry.go \
    's/\{-1, requests\}/{-1, binds}/' \
    go test -count=1 -run TestPointsAreTheFrameworks ./internal/validation/entry
control "a call never gives rules" internal/validation/entry/entry.go \
    's/given := /given := false \&\& /' \
    go test -count=1 ./validationform
control "the name of an error bag is a rule" internal/validation/entry/entry.go \
    's/given := g\.Pointer && /given := /' \
    go test -count=1 ./validationform
control "the receiver of a method expression is a rule" internal/validation/entry/entry.go \
    's/len\(Args\(info, g\.call\)\)/len(g.call.Args)/' \
    go test -count=1 ./validationform
control "a list of rules isn't empty" internal/validation/entry/entry.go \
    's/g\.point\.target\+1 && !unsure/g.point.target+1/' \
    go test -count=1 ./validationform
control "a list of rules is empty" internal/validation/entry/entry.go \
    's/if unsure && /if false \&\& unsure \&\& /' \
    go test -count=1 ./validationform
control "a generic type's Rules method is reported for each instance" internal/validation/form/form.go \
    's/\{method\.Origin\(\)\}, along/{method}, along/' \
    go test -count=1 ./validationform
control "a Rules method is reported at the call" internal/validation/form/form.go \
    's/places\(field, methodPlaces\(t, rules\)\.\.\.\)/places(field)/' \
    go test -count=1 ./validationform
control "a Rules method that takes the request is itself the mistake" internal/validation/form/form.go \
    's/if !\(&walk\{request: true\}\)\.calls/if true || !(\&walk{request: true}).calls/' \
    go test -count=1 ./validationform
control --lean "the Lean model calls every Rules method" proof/Main.lean \
    's/refuses := ← j\.getObjValAs\? Bool "refuses"/refuses := (← j.getObjValAs? Bool "refuses") \&\& false/' \
    go test -tags leanmodel -count=1 -run TestWalkAgreesWithLean ./internal/validation/form
control "generated forms pass with an embedded struct's Rules method as the form's" internal/validation/form/form.go \
    's/!own && embedsRules\(t, nil\)/(own \&\& false)/' \
    go test -tags schemaoracle -count=1 -run TestWalkAgreesWithTheFramework ./internal/validation/form
control --in-place "a refused Rules method's want isn't what the framework says" testdata/validation/signature/signature.go \
    's/so Laravel would ignore it/so Laravel may ignore it/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control "the validation page shows a Rules method in words the analyzer doesn't give" docs/validation.md \
    's/returns \[\]validation\.Rule, so/returns []validation.Rules, so/' \
    go test -count=1 ./internal/readme
control "the validation page lists a silent example that reports" docs/validation.md \
    's/(\n\tBio )validation\.Sometimes\[\*string\]/$1*validation.Sometimes[string]/' \
    go test -count=1 ./internal/readme
control "a binding call refuses a name with path syntax" internal/validation/form/form.go \
    's/if w\.schema && f\.hasPathSyntax/if f.hasPathSyntax/' \
    go test -count=1 ./validationform
control "a binding call reads the Rules methods of embedded types" internal/validation/form/form.go \
    's/if w\.schema && mayRefuseEmbeds/if mayRefuseEmbeds/' \
    go test -count=1 ./validationform
control "a call of web.Request goes to no embedded struct tagged -" internal/validation/form/authorize.go \
    's/\(name == "" \|\| name == "-"\)/name == ""/' \
    go test -count=1 ./validationform
control "a call of web.Request goes on past two fields of one name" internal/validation/form/request.go \
    's/if a\.visit\(t, nil, authorizeAt\{\}\) \{/if a.visit(t, nil, authorizeAt{}) \&\& false {/' \
    go test -count=1 ./validationform
control "a name that two fields have has path syntax" internal/validation/form/form.go \
    's/case p\.twice:/case false:/' \
    go test -count=1 ./validationform
control "a name with path syntax is a misplaced Sometimes" internal/validation/form/form.go \
    's/case p\.name != "":/case false:/' \
    go test -count=1 ./validationform
control "two fields of one struct never have one name" internal/validation/form/form.go \
    's/if _, ok := again\[name\]; ok \{/if false {/' \
    go test -count=1 ./validationform
control "a struct that is embedded twice embeds its own once" internal/validation/form/form.go \
    's/if at\.again != nil \{/if false {/' \
    go test -count=1 ./validationform
control "the last name that two fields have is reported" internal/validation/form/form.go \
    's/\} else if twice == nil \{/} else {/' \
    go test -count=1 ./validationform
control "the first of two fields of one name has the mistake" internal/validation/form/form.go \
    's/along\(t, n\.last\[:depth\+1\]\)/along(t, n.first[:depth+1])/' \
    go test -count=1 ./validationform
control "the first way to a struct embedded twice leads to the last field" internal/validation/form/form.go \
    's/again\[name\] = lastWay\(again\[name\], index, second\)/again[name] = lastWay(again[name], index)/' \
    go test -count=1 ./validationform
control "the last struct that is read has the last field" internal/validation/form/form.go \
    's/again\[name\] = lastWay\(again\[name\], index, second\)/again[name] = lastWay(index, second)/' \
    go test -count=1 ./validationform
control "the first way to a struct embedded twice leads to the last struct in it" internal/validation/form/form.go \
    's/next\[j\]\.again = lastWay\(next\[j\]\.again, index, second\)/next[j].again = lastWay(next[j].again, index)/' \
    go test -count=1 ./validationform
control "the last struct that is read has the last struct in it" internal/validation/form/form.go \
    's/next\[j\]\.again = lastWay\(next\[j\]\.again, index, second\)/next[j].again = lastWay(index, second)/' \
    go test -count=1 ./validationform
control "a field inside one of two embedded structs has the mistake" internal/validation/form/form.go \
    's/along\(t, n\.last\[:depth\+1\]\)/along(t, n.last)/' \
    go test -count=1 ./validationform
control "an embedded struct has the mistake of its own fields" internal/validation/form/form.go \
    's/\tslices\.Reverse\(way\)\n//' \
    go test -count=1 ./validationform
control "a generic type's name is reported for each instance" internal/validation/form/form.go \
    's/append\(way, f\.Origin\(\)\)/append(way, f)/' \
    go test -count=1 ./validationform
control "a name with path syntax is reported at the field around its struct" internal/validation/form/form.go \
    's/places\(field, along\(t, f\.index\)\.\.\.\)/places(field)/' \
    go test -count=1 ./validationform
control --lean "the Lean model gives each field a name of its own" proof/Main.lean \
    's/twice := ← j\.getObjValAs\? Bool "twice"/twice := (← j.getObjValAs? Bool "twice") \&\& false/' \
    go test -tags leanmodel -count=1 -run TestWalkAgreesWithLean ./internal/validation/form
control --lean "the Lean model reads no name with path syntax" proof/Main.lean \
    's/fields := ← (j\.getObjValAs\? \(List \(Nat × Bool\)\) "fields")/fields := (← $1).map fun f => (f.1, false)/' \
    go test -tags leanmodel -count=1 -run TestWalkAgreesWithLean ./internal/validation/form
control "generated forms pass with path syntax in a name" internal/validation/form/form.go \
    's/if w\.schema && f\.hasPathSyntax\(\) \{/if false {/' \
    go test -tags schemaoracle -count=1 -run TestWalkAgreesWithTheFramework ./internal/validation/form
control --in-place "the want of two fields of one name isn't what the framework says" testdata/validation/naming/naming.go \
    's/rename one or tag it/rename one or drop it/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control --in-place "the want of a name with path syntax isn't what the framework says" testdata/validation/naming/naming.go \
    's/contains validation path syntax/contains path syntax/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control "the validation page shows a JSON name in words the analyzer doesn't give" docs/validation.md \
    's/has multiple fields with JSON name/has two fields with JSON name/' \
    go test -count=1 ./internal/readme
# The rules given with a form: rule.Each on a field without items, and the
# field pointers that validation.For refuses.
control "a function that takes rules isn't read" internal/validation/rules/rules.go \
    's/\n\trequest \+ "QueryInto": [^\n]*//' \
    go test -count=1 -run TestTargetsAreTheFrameworks ./internal/validation/rules
control "a form is another argument than the one before its rules" internal/validation/rules/rules.go \
    's/\.Validate": 1/.Validate": 0/' \
    go test -count=1 ./validationrule
control "a call of several results has a form and rules" internal/validation/rules/rules.go \
    's/!ok \|\| at >= len\(args\)/!ok/' \
    go test -count=1 ./validationrule
control "a function that takes rules, through a variable, has a callee" internal/validation/rules/rules.go \
    's/if fn == nil \{\n\t\t\treturn\n/if false {\n\t\t\treturn\n/' \
    go test -count=1 ./validationrule
control "a function that builds a rule, through a variable, has a callee" internal/validation/rules/rules.go \
    's/if fn == nil \{\n\t\treturn "", nil/if false {\n\t\treturn "", nil/' \
    go test -count=1 ./validationrule
control "a form given with rules in an interface is known" internal/validation/rules/rules.go \
    's/if !ok \{\n\t\treturn false/if false \&\& !ok {\n\t\treturn false/' \
    go test -count=1 ./validationrule
control "a pointer to a pointer is a form" internal/validation/rules/rules.go \
    's/return isStruct/return isStruct || true/' \
    go test -count=1 ./validationrule
control "a part of a variable is the variable" internal/validation/rules/rules.go \
    's/if len\(index\) > 0 \{/if len(index) > 99 {/' \
    go test -count=1 ./validationrule
control "a form whose name isn't known is named" internal/validation/form/pointer.go \
    's/if !schema\.TypeSpellable\(at\.around\[0\]\) \|\| /if /' \
    go test -count=1 ./validationrule
control "a form that is a part of a variable is one of its own" internal/validation/rules/rules.go \
    's/Value: root != nil && x != nil/Value: x != nil/' \
    go test -count=1 ./validationrule
control "a pointer to another variable's field is the form's" internal/validation/form/pointer.go \
    's/inForm: v == t\.Var && t\.Value/inForm: t.Value/' \
    go test -count=1 ./validationrule
control "a pointer from a channel is a field's" internal/validation/rules/rules.go \
    's/u\.Op == token\.AND/u.Op != token.ILLEGAL/' \
    go test -count=1 ./validationrule
control "a field without a size has an address of its own" internal/validation/form/pointer.go \
    's/ \|\| sizes\.Sizeof\(at\.last\(\)\) == 0//' \
    go test -count=1 ./validationrule
control "a When that is false has rules" internal/validation/rules/rules.go \
    's/cond == nil \|\| constant/true || cond == nil || constant/' \
    go test -count=1 ./validationrule
control "a When whose condition isn't known has no rules" internal/validation/rules/rules.go \
    's/cond == nil \|\| constant/cond != nil \&\& constant/' \
    go test -count=1 ./validationrule
control "Message hides an Each" internal/validation/rules/rules.go \
    's/c\.rules\(call\.Args\[:1\], field\)/_ = call/' \
    go test -count=1 ./validationrule
control "an Each in an Each is of the field" internal/validation/rules/rules.go \
    's/c\.rules\(call\.Args, &form\.Field\{[^}]*\}\)/_ = item\n\t\t\t\tc.rules(call.Args, field)/' \
    go test -count=1 ./validationrule
control "a field's type whose text isn't known is given" internal/validation/rules/rules.go \
    's/field\.Type\); words != "" \{/field.Type); true {/' \
    go test -count=1 ./validationrule
control "a field with a Label isn't read" internal/validation/rules/rules.go \
    's/\t"\(" \+ rulePath \+ "\.FieldRules\)\.Label": [^\n]*\n//' \
    go test -count=1 ./validationrule
control "a field with an Invalid isn't read" internal/validation/rules/rules.go \
    's/\t"\(" \+ rulePath \+ "\.FieldRules\)\.Invalid": [^\n]*\n//' \
    go test -count=1 ./validationrule
control "an Each with a Label isn't read" internal/validation/rules/rules.go \
    's/\t"\(" \+ rulePath \+ "\.EachRule\)\.Label": [^\n]*\n//' \
    go test -count=1 ./validationrule
control "an Each with an Invalid isn't read" internal/validation/rules/rules.go \
    's/\t"\(" \+ rulePath \+ "\.EachRule\)\.Invalid": [^\n]*\n//' \
    go test -count=1 ./validationrule
control "the Each of any package is the framework's" internal/validation/rules/rules.go \
    's/strings\.CutPrefix\(full, /strings.CutPrefix(rulePath+"."+fn.Name(), /' \
    go test -count=1 ./validationrule
control "a pointer to a field whose name has a dot is taken" internal/validation/form/pointer.go \
    's/if found >= 0 && fields\[found\]\.syntax == "" \{/if found >= 0 {/' \
    go test -count=1 ./validationrule
control "an embedded pointer leads to no field" internal/validation/form/pointer.go \
    's/if slices\.ContainsFunc\(slices\.Concat\(past\.structs, past\.pointed\), at\.mayBeIn\) \{/if false {/' \
    go test -count=1 ./validationrule
control "an embedded pointer may lead to any field" internal/validation/form/pointer.go \
    's/if slices\.ContainsFunc\(slices\.Concat\(past\.structs, past\.pointed\), at\.mayBeIn\) \{/if len(past.structs) > 0 {/' \
    go test -count=1 ./validationrule
control "no pointer field is past an embedded pointer" internal/validation/form/pointer.go \
    's/slices\.Concat\(past\.structs, past\.pointed\)/past.structs/' \
    go test -count=1 ./validationrule
control "a pointer field of the form is past an embedded pointer" internal/validation/form/pointer.go \
    's/name != "" && past:/name != "":/' \
    go test -count=1 ./validationrule
control "a struct in the form embeds no pointer" internal/validation/form/pointer.go \
    's/\t\t\te\.walk\(inner, past\)/\t\t\t_ = past/' \
    go test -count=1 ./validationrule
control "a field past an embedded pointer has an offset in the form" internal/validation/form/pointer.go \
    's/if f\.pointer \{/if f.pointer \&\& len(around.index) > 9 {/' \
    go test -count=1 ./validationrule
control "only the last embedded pointer counts" internal/validation/form/form.go \
    's/at\.pointer \|\| //' \
    go test -count=1 ./validationrule
control "a pointer to a Sometimes's Value is taken" internal/validation/form/pointer.go \
    's/(return isStruct\(t\)) && sometimesValue\(t\) == nil/$1/' \
    go test -count=1 ./validationrule
control "a pointer into a struct that reads text is taken" internal/validation/form/pointer.go \
    's/(sometimesValue\(t\) == nil) && !readsText\(t\)/$1/' \
    go test -count=1 ./validationrule
control "a struct behind a pointer is a part of the form" internal/validation/form/pointer.go \
    's/inForm: atForm\}/inForm: atForm || at.inForm}/' \
    go test -count=1 ./validationrule
control "a field of an embedded struct has the place it has there" internal/validation/form/form.go \
    's/append\(slices\.Clip\(at\.index\), i\)/[]int{i}/' \
    go test -count=1 ./validationrule
control "a field of a struct in the form has no path" internal/validation/form/pointer.go \
    's/at\.path = around\.path \+ "\." \+ f\.name/at.path = f.name/' \
    go test -count=1 ./validationrule
control "a pointer to a list holds no items" internal/validation/form/form.go \
    's/\t\tt = p\.Elem\(\)\n/\t\t_ = p\n\t\tt = types.Typ[types.Int]\n/' \
    go test -count=1 ./validationrule
control "a Sometimes of a list holds no items" internal/validation/form/form.go \
    's/t = value\n\t\t\tcontinue/t = types.Typ[types.Int]\n\t\t\tcontinue/' \
    go test -count=1 ./validationrule
control "an interface holds no items" internal/validation/form/form.go \
    's/if t == nil \|\| types\.IsInterface\(t\) \{\n\t\treturn nil, false/if t == nil {\n\t\treturn nil, false/' \
    go test -count=1 ./validationrule
control "a type that points to itself holds no items" internal/validation/form/form.go \
    's/\t\tt = p\.Elem\(\)\n\t\}\n\n\treturn nil/\t\tt = p.Elem()\n\t}\n\tif t != nil {\n\t\treturn types.Typ[types.Int]\n\t}\n\n\treturn nil/' \
    go test -count=1 ./validationrule
control --in-place "a refused Each's want isn't what the framework says" testdata/validation/each/each.go \
    's/requires a slice, array, or map field, not map/needs a slice, array, or map field, not map/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control "the validation page shows an Each in words the analyzer doesn't give" docs/validation.md \
    's/\.Title requires a slice/.Title needs a slice/' \
    go test -count=1 ./internal/readme
control "the rules inside an item of an unknown type aren't read" internal/validation/form/form.go \
    's/(\tt = unwrap\(t\)\n)(\tif t == nil \|\| types\.IsInterface\(t\) \{\n\t\treturn nil, false)/$1\tif t == nil {\n\t\treturn nil, true\n\t}\n$2/' \
    go test -count=1 ./validationrule
control "a rule that takes a field pointer isn't known" internal/validation/rules/rules.go \
    's/\n\t"Same": [^\n]*//' \
    go test -count=1 -run TestComparisonsAreTheFrameworks ./internal/validation/rules
control "the pointer of a comparison isn't read" internal/validation/rules/rules.go \
    's/if comparisons\[name\] \{/if false {/' \
    go test -count=1 ./validationrule
control "a comparison with a Message isn't read" internal/validation/rules/rules.go \
    's/\t"\(" \+ rulePath \+ "\.Check\)\.Message": [^\n]*\n//' \
    go test -count=1 ./validationrule
control "the rules of an Each on a refused field are read" internal/validation/rules/rules.go \
    's/if field == nil \{/if false {/' \
    go test -count=1 ./validationrule
control "a list of fields is a field" internal/validation/rules/rules.go \
    's/; name == "Field" \{/; name != "Each" {/' \
    go test -count=1 ./validationrule
control "a pointer that starts from no variable is looked up" internal/validation/rules/rules.go \
    's/if root == nil \{/if false {/' \
    go test -count=1 ./validationrule
control "a pointer to a field of another variable is taken by its place" internal/validation/form/pointer.go \
    's/return at\.inForm && slices/return slices/' \
    go test -count=1 ./validationrule
control "a name with path syntax hides one further in" internal/validation/form/pointer.go \
    's/if f\.hasPathSyntax\(\) \{\n\t\t\tat/if at.syntax == "" \&\& f.hasPathSyntax() {\n\t\t\tat/' \
    go test -count=1 ./validationrule
control "path syntax in a name is no problem of the fields inside" internal/validation/form/pointer.go \
    's/, around\.syntax\}/, ""}/' \
    go test -count=1 ./validationrule
control "another value is never a part of the form" internal/validation/form/pointer.go \
    's/if !at\.inForm && !apart/if false \&\& !apart/' \
    go test -count=1 ./validationrule
control "two variables may share memory" internal/validation/form/pointer.go \
    's/apart := at\.declared && t\.Value/apart := false/' \
    go test -count=1 ./validationrule
control "no pointer leads to a variable" internal/validation/form/pointer.go \
    's/apart := at\.declared && t\.Value/apart := at.declared/' \
    go test -count=1 ./validationrule
control "no pointer leads into a form that is a variable" internal/validation/form/pointer.go \
    's/apart := at\.declared && t\.Value/apart := t.Value/' \
    go test -count=1 ./validationrule
control "a pointer field may hold the address of anything but a struct's field" internal/validation/form/pointer.go \
    's/ \|\| !isStruct\(p\.Elem\(\)\)//' \
    go test -count=1 ./validationrule
control "any pointer field is the one that the source goes through" internal/validation/form/pointer.go \
    's/if slices\.Equal\(f\.index, at\.through\) \{/if at.through != nil {/' \
    go test -count=1 ./validationrule
control "no other pointer field leads to the same place" internal/validation/form/pointer.go \
    's/if at\.mayBeIn\(p\.Elem\(\)\) \{/if false {/' \
    go test -count=1 ./validationrule
control "a pointer that leads out of the form is of a hidden field" internal/validation/form/pointer.go \
    's/(NewPointer\(at\.last\(\)\)\n\tif )!at\.inForm/$1false/' \
    go test -count=1 ./validationrule
control "every struct around a field reads text" internal/validation/form/pointer.go \
    's/isStruct\(ft\) && readsText\(ft\)/isStruct(ft)/' \
    go test -count=1 ./validationrule
control "a value that reads text is always a struct" internal/validation/form/pointer.go \
    's/isStruct\(ft\) && readsText/readsText/' \
    go test -count=1 ./validationrule
control "a scalar field holds every place before it" internal/validation/form/pointer.go \
    's/start <= offset && //' \
    go test -count=1 ./validationrule
control "a scalar field holds every place after it" internal/validation/form/pointer.go \
    's/ && offset < start\+sizes\.Sizeof\(ft\)//' \
    go test -count=1 ./validationrule
control "a place is found from the struct around it alone" internal/validation/form/pointer.go \
    's/offset \+= sizes/offset = sizes/' \
    go test -count=1 ./validationrule
control "a type in the words is spelled as Go does" internal/model/schema/type.go \
    's/s, ok := typeSpell\(t\)\n\t\t\tif !ok \{/s, _ := typeSpell(t)\n\t\t\tif false {/' \
    go test -count=1 ./validationrule
control "a struct behind a hidden pointer is behind the field of its place" internal/validation/form/pointer.go \
    's/if at\.inForm \{\n\t\t\t\tnext/if true {\n\t\t\t\tnext/' \
    go test -count=1 ./validationrule
control "every pointer leads to the form" internal/validation/form/pointer.go \
    's/\t\tatForm = false\n//' \
    go test -count=1 ./validationrule
control "a pointer variable of another value leads to the form" internal/validation/form/pointer.go \
    's/atForm := v == t\.Var/atForm := true/' \
    go test -count=1 ./validationrule
control "a value around the place isn't one that a pointer leads to" internal/validation/form/pointer.go \
    's/return slices\.ContainsFunc\(p\.around, [^\n]*\|\|\n\t\t/return /' \
    go test -count=1 ./validationrule
control "a pointer never leads to the start of the place" internal/validation/form/pointer.go \
    's/holds\(p\.last\(\), t\) \|\| //' \
    go test -count=1 ./validationrule
control "the value that a pointer leads to is a part of no other" internal/validation/form/pointer.go \
    's/ \|\| !p\.declared && holds\(t, p\.around\[0\]\)//' \
    go test -count=1 ./validationrule
control "a variable may be a part of another value" internal/validation/form/pointer.go \
    's/!p\.declared && holds/holds/' \
    go test -count=1 ./validationrule
control "an array holds nothing" internal/validation/form/pointer.go \
    's/\tcase \*types\.Array:\n\t\treturn holds\(u\.Elem\(\), inner\)\n//' \
    go test -count=1 ./validationrule
control "a struct holds only its own fields" internal/validation/form/pointer.go \
    's/if holds\(u\.Field\(i\)\.Type\(\), inner\)/if sameMemory(u.Field(i).Type(), inner)/' \
    go test -count=1 ./validationrule
control "a pointer never converts to one of a type with other tags" internal/validation/form/pointer.go \
    's/types\.IdenticalIgnoreTags\(/types.Identical(/' \
    go test -count=1 ./validationrule
control "generated pointers pass with values that never overlap" internal/validation/form/pointer.go \
    's/return slices\.ContainsFunc\(p\.around, /return false \&\& slices.ContainsFunc(p.around, /; s/holds\(p\.last\(\), t\) \|\| !p/false \&\& !p/' \
    go test -tags schemaoracle -count=1 -run TestLookupAgreesWithTheFramework ./internal/validation/form
control --in-place "a refused pointer's want isn't what the framework says" testdata/validation/pointer/pointer.go \
    's/place\\\.map; define rules on/place\\.map; give rules to/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control "the validation page shows a pointer in words the analyzer doesn't give" docs/validation.md \
    's/refers to an unexported or/refers to a hidden or/' \
    go test -count=1 ./internal/readme

# The database rules, such as rule.Exists, on fields that they can't compare.
control "a database rule compares a list" internal/validation/form/form.go \
    's/return ok && b\.Info/return true || ok \&\& b.Info/' \
    go test -count=1 ./validationrule
control "a database rule doesn't compare a bool" internal/validation/form/form.go \
    's/types\.IsBoolean\|types\.IsInteger/types.IsInteger/' \
    go test -count=1 ./validationrule
control "a database rule doesn't compare an integer" internal/validation/form/form.go \
    's/types\.IsBoolean\|types\.IsInteger/types.IsBoolean/' \
    go test -count=1 ./validationrule
control "a database rule doesn't compare a float" internal/validation/form/form.go \
    's/types\.IsInteger\|types\.IsFloat/types.IsInteger/' \
    go test -count=1 ./validationrule
control "a database rule doesn't compare a string" internal/validation/form/form.go \
    's/types\.IsFloat\|types\.IsString/types.IsFloat/' \
    go test -count=1 ./validationrule
control "a database rule compares a complex number" internal/validation/form/form.go \
    's/types\.IsFloat\|types\.IsString/types.IsFloat|types.IsString|types.IsComplex/' \
    go test -count=1 ./validationrule
control "a database rule doesn't compare a type with a text form" internal/validation/form/form.go \
    's/if types\.Implements\(t, textMarshaler\)/if false \&\& types.Implements(t, textMarshaler)/' \
    go test -count=1 ./validationrule
control "a type whose pointer alone gives a text has a text form" internal/validation/form/form.go \
    's/types\.Implements\(t, textMarshaler\) && //' \
    go test -count=1 ./validationrule
control "a text form that nothing reads is compared" internal/validation/form/form.go \
    's/types\.Implements\(pointer, textUnmarshaler\) && //' \
    go test -count=1 ./validationrule
control "a type that reads a column and gives it no value is compared" internal/validation/form/form.go \
    's/ && !types\.Implements\(pointer, scanner\)//' \
    go test -count=1 ./validationrule
control "a driver.Valuer isn't compared" internal/validation/form/form.go \
    's/; value != nil \{\n\t\t\/\/ The framework has a value/; false \&\& value != nil {\n\t\t\/\/ The framework has a value/' \
    go test -count=1 ./validationrule
control "a Value method of the pointer is the value's" internal/validation/form/form.go \
    's/ && types\.NewMethodSet\(t\)\.Lookup\(nil, "Value"\) != nil//' \
    go test -count=1 ./validationrule
control "a Value method of any signature is driver.Valuer's" internal/validation/form/form.go \
    's/isValuer\(value\.Signature\(\)\) && //' \
    go test -count=1 ./validationrule
control "a type with a Value method is known not to be compared" internal/validation/form/form.go \
    's/return ok, ok/return ok, true/' \
    go test -count=1 ./validationrule
control "an interface is known not to be compared" internal/validation/form/form.go \
    's/if t == nil \|\| types\.IsInterface\(t\) \{\n\t\treturn false, false/if t == nil {\n\t\treturn false, false/' \
    go test -count=1 ./validationrule
control "an unknown type is compared" internal/validation/form/form.go \
    's/if t == nil \|\| types\.IsInterface\(t\) \{\n\t\treturn false, false/if types.IsInterface(t) {\n\t\treturn false, false/' \
    go test -count=1 ./validationrule
control "rule.Exists and rule.Unique aren't read" internal/validation/rules/rules.go \
    's/case "Exists", "Unique":/case "exists":/' \
    go test -count=1 ./validationrule
control "model.Exists and model.Unique aren't read" internal/validation/rules/rules.go \
    's/case "model\.Exists", "model\.Unique":/case "exists":/' \
    go test -count=1 ./validationrule
control "a database rule on a field that isn't known is read" internal/validation/rules/rules.go \
    's/if field == nil \{\n\t\treturn\n/if false {\n\t\treturn\n/' \
    go test -count=1 ./validationrule
control "the fix of a database rule is always rule.Each" internal/validation/rules/rules.go \
    's/if holdsValues\(field\.Type\) \{/if true {/' \
    go test -count=1 ./validationrule
control "the fix of a database rule is never given" internal/validation/rules/rules.go \
    's/if holdsValues\(field\.Type\) \{/if false {/' \
    go test -count=1 ./validationrule
control "the fix of a database rule on bytes is rule.Each" internal/validation/rules/rules.go \
    's/ && !isByte\(item\)//' \
    go test -count=1 ./validationrule
control "a model.Unique with a column has to name it" internal/validation/rules/rules.go \
    's/ && len\(call\.Args\) == 0//' \
    go test -count=1 ./validationrule
control "a model.Exists has to name a column" internal/validation/rules/rules.go \
    's/name == "model\.Unique" && //' \
    go test -count=1 ./validationrule
control "a database rule's field whose text isn't known is given" internal/validation/rules/rules.go \
    's/(format, name, c\.form\.Type, field\.Path, field\.Type\)); words != ""/$1; true/' \
    go test -count=1 ./validationrule
control "a chain of a rule's methods isn't read" internal/validation/rules/rules.go \
    's/if copies\[full\] \{/if false {/' \
    go test -count=1 ./validationrule
control "a method that returns a copy isn't known" internal/validation/rules/rules.go \
    's/\t"\(" \+ modelPath \+ "\.UniqueRule\[T\]\)\.IgnoreCase": [^\n]*\n//' \
    go test -count=1 -run TestCopiesAreTheFrameworks ./internal/validation/rules
control --in-place "a rule that asks for the database has a want" testdata/validation/database/database.go \
    's/(&f\.Codes, rule\.Each\([^\n]*)/$1 \/\/ want `fails`/' \
    sh -c 'cd testdata && go test -count=1 -run TestADatabaseRuleFailsWithoutAQuery ./oracle'
control --in-place "a rule that fails without a query has no want" testdata/validation/database/database.go \
    's/(&f\.Codes, rule\.Exists\([^\n]*?) \/\/ want [^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestADatabaseRuleFailsWithoutAQuery ./oracle'
control "the validation page shows a database rule in words the analyzer doesn't give" docs/validation.md \
    's/fails for every value, without a query: it/fails for each value, without a query: it/' \
    go test -count=1 ./internal/readme

# The rules that need a rule.Each: rule.Distinct, and those of an upload.
control "a rule.Distinct isn't read" internal/validation/rules/rules.go \
    's/case "Distinct":/case "distinct":/' \
    go test -count=1 ./validationrule
control "a rule.Distinct in a rule.Each is reported" internal/validation/rules/rules.go \
    's/if field == nil \|\| inEach\(field\) \{/if field == nil {/' \
    go test -count=1 ./validationrule
control "a rule.Distinct on a field whose name has a * is in a rule.Each" internal/validation/rules/rules.go \
    's/slices\.Contains\(strings\.Split\(field\.Path, "\."\), "\*"\)/strings.Contains(field.Path, "*")/' \
    go test -count=1 ./validationrule
control "a rule.Distinct on a field that isn't known is read" internal/validation/rules/rules.go \
    's/if field == nil \|\| inEach/if inEach/' \
    go test -count=1 ./validationrule
control "the fix of a rule.Distinct is always rule.Each" internal/validation/rules/rules.go \
    's/(here no rule\.Each does"\n\tif )holdsValues\(field\.Type\)/$1true/' \
    go test -count=1 ./validationrule
control "the fix of a rule.Distinct is never given" internal/validation/rules/rules.go \
    's/(here no rule\.Each does"\n\tif )holdsValues\(field\.Type\)/$1false/' \
    go test -count=1 ./validationrule
control "a rule that is a variable isn't known" internal/validation/rules/rules.go \
    's/return c\.ready\(ast\.Unparen\(e\)\), nil/return "", nil/' \
    go test -count=1 ./validationrule
control "a rule in parentheses isn't known" internal/validation/rules/rules.go \
    's/c\.ready\(ast\.Unparen\(e\)\)/c.ready(e)/' \
    go test -count=1 ./validationrule
control "a rule of a package with a name isn't known" internal/validation/rules/rules.go \
    's/e = sel\.Sel/_ = sel/' \
    go test -count=1 ./validationrule
control "a rule of a dot import isn't known" internal/validation/rules/rules.go \
    's/if sel, ok := e\.\(\*ast\.SelectorExpr\); ok \{\n\t\te = sel\.Sel\n\t\}/sel, isSel := e.(*ast.SelectorExpr)\n\tif !isSel {\n\t\treturn ""\n\t}\n\te = sel.Sel/' \
    go test -count=1 ./validationrule
control "a rule that is a variable of any package is the framework's" internal/validation/rules/rules.go \
    's/if !ok \|\| v\.Pkg\(\)\.Path\(\) != rulePath/if !ok/' \
    go test -count=1 ./validationrule
control "a rule that is no variable is one" internal/validation/rules/rules.go \
    's/if !ok \|\| v\.Pkg/if _ = ok; v.Pkg/' \
    go test -count=1 ./validationrule
control "an upload rule isn't read" internal/validation/rules/rules.go \
    's/if fileRules\[name\] \{/if false {/' \
    go test -count=1 ./validationrule
control "an upload rule isn't known" internal/validation/rules/rules.go \
    's/\n\t"Mimes": [^\n]*//' \
    go test -count=1 -run TestFileRulesAreTheFrameworks ./internal/validation/rules
control "an upload rule on a field that isn't known is read" internal/validation/rules/rules.go \
    's/if field == nil \|\| !form\.NeverUpload/if !form.NeverUpload/' \
    go test -count=1 ./validationrule
control "the fix of an upload rule is always rule.Each" internal/validation/rules/rules.go \
    's/ && form\.HoldsUploads\(field\.Type\)//' \
    go test -count=1 ./validationrule
control "the fix of an upload rule in a rule.Each is another" internal/validation/rules/rules.go \
    's/ && !inEach\(field\) && form/ \&\& form/' \
    go test -count=1 ./validationrule
control "every call gives the rules uploads" internal/validation/rules/rules.go \
    's/if c\.uploads && /if /' \
    go test -count=1 ./validationrule
control "a query string has uploads" internal/validation/rules/rules.go \
    's/uploads: target != request\+"QueryInto" && /uploads: /' \
    go test -count=1 ./validationrule
control "validation.Validate gives the rules uploads" internal/validation/rules/rules.go \
    's/ && target != "go\.laravel\.com\/validation\.Validate"//' \
    go test -count=1 ./validationrule
control "an upload rule's field whose text isn't known is given" internal/validation/rules/rules.go \
    's/words != "" (\{\n\t\tc\.pass\.ReportRangef\(e,)/true $1/' \
    go test -count=1 ./validationrule
control "a list may be one upload" internal/validation/form/form.go \
    's/case \*types\.Slice, \*types\.Array, \*types\.Map:/case *types.Array, *types.Map:/' \
    go test -count=1 ./validationrule
control "an array may be one upload" internal/validation/form/form.go \
    's/case \*types\.Slice, \*types\.Array, \*types\.Map:/case *types.Slice, *types.Map:/' \
    go test -count=1 ./validationrule
control "a map may be one upload" internal/validation/form/form.go \
    's/case \*types\.Slice, \*types\.Array, \*types\.Map:/case *types.Slice, *types.Array:/' \
    go test -count=1 ./validationrule
control "a field that isn't a list never has one upload" internal/validation/form/form.go \
    's/return false(\n\}\n\n\/\/ HoldsUploads)/return true$1/' \
    go test -count=1 ./validationrule
control "a list with the methods of an upload is none" internal/validation/form/form.go \
    's/ \|\| mayHaveMethod\(t, "ContentType"\)//' \
    go test -count=1 ./validationrule
control "an upload rule on a field of an unknown type is read" internal/validation/form/form.go \
    's/if t == nil \|\| mayHaveMethod/if mayHaveMethod/' \
    go test -count=1 ./validationrule
control "a Sometimes of uploads holds none" internal/validation/form/form.go \
    's/if value := sometimesValue\(t\); value != nil \{\n\t\tt = value\n\t\}\n\t_, isList/_, isList/' \
    go test -count=1 ./validationrule
control "a request binds uploads to a named list" internal/validation/form/form.go \
    's/types\.Unalias\(t\)\.\(\*types\.Slice\)/t.Underlying().(*types.Slice)/' \
    go test -count=1 ./validationrule
control "a request binds uploads to an array" internal/validation/form/form.go \
    's/if !isList && !isMap \{/if false \&\& !isList \&\& !isMap {/' \
    go test -count=1 ./validationrule
control "a request binds no uploads to a map" internal/validation/form/form.go \
    's/if !isList && !isMap \{/if _ = isMap; !isList {/' \
    go test -count=1 ./validationrule
control "a pointer to any type is an upload" internal/validation/form/form.go \
    's/return ok && isDeclared\(p\.Elem\(\), webPath, "Upload"\)/_ = p\n\n\treturn ok/' \
    go test -count=1 ./validationrule
control "another name of *web.Upload is no upload" internal/validation/form/form.go \
    's/types\.Unalias\(t\)\.\(\*types\.Pointer\)/t.(*types.Pointer)/' \
    go test -count=1 ./validationrule
control --in-place "a rule.Distinct that fails has a want" testdata/validation/distinct/distinct.go \
    's/(&f\.Meta, rule\.Each\([^\n]*)/$1 \/\/ want `passes`/' \
    sh -c 'cd testdata && go test -count=1 -run TestADistinctOutsideAnEachNeverFails ./oracle'
control --in-place "a rule.Distinct that never fails has no want" testdata/validation/distinct/distinct.go \
    's/(&f\.Meta, rule\.Distinct[^\n]*?) \/\/ want [^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestADistinctOutsideAnEachNeverFails ./oracle'
control --in-place "an upload rule that passes has a want" testdata/validation/upload/upload.go \
    's/(&f\.Docs, rule\.Each\([^\n]*)/$1 \/\/ want `fails`/' \
    sh -c 'cd testdata && go test -count=1 -run TestAnUploadRuleFailsOnAList ./oracle'
control --in-place "an upload rule that always fails has no want" testdata/validation/upload/upload.go \
    's/(&f\.Docs, rule\.Image[^\n]*?) \/\/ want [^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAnUploadRuleFailsOnAList ./oracle'
control "the validation page shows a rule.Distinct in words the analyzer doesn't give" docs/validation.md \
    's/never fails: outside/always passes: outside/' \
    go test -count=1 ./internal/readme
control "the validation page shows an upload rule in words the analyzer doesn't give" docs/validation.md \
    's/it checks one upload, not/it takes one upload, not/' \
    go test -count=1 ./internal/readme

# The rules that read a date, on a field without one that they can read.
control "a date rule isn't read" internal/validation/rules/rules.go \
    's/c\.date\(name, e, field, limit\)/_ = limit/' \
    go test -count=1 ./validationrule
control "a date rule isn't known" internal/validation/rules/date.go \
    's/\n\t\t"BeforeToday": [^\n]*//' \
    go test -count=1 -run TestDateRulesAreTheFrameworks ./internal/validation/rules
control "rule.Date reads a date with a time" internal/validation/rules/date.go \
    's/\{reads: form\.Calendar,/{reads: form.Calendar | form.Instant,/' \
    go test -count=1 -run TestDateRulesAreTheFrameworks ./internal/validation/rules
control "a date rule on a field that isn't known is read" internal/validation/rules/date.go \
    's/if !ok \|\| field == nil \{/if !ok {/' \
    go test -count=1 ./validationrule
control "a date rule that reads its field is reported" internal/validation/rules/date.go \
    's/ \|\| read&want != 0 \{/ {/' \
    go test -count=1 ./validationrule
control "a date rule on a field of an unknown type is read" internal/validation/rules/date.go \
    's/if value == nil \|\| read/if read/' \
    go test -count=1 ./validationrule
control "what a date rule compares its field with isn't read" internal/validation/rules/rules.go \
    's/limit = c\.dateLimit/_ = c.dateLimit/' \
    go test -count=1 ./validationrule
control "a date rule compares its field with no date when it isn't known" internal/validation/rules/date.go \
    's/; limited != nil \{/; true {/' \
    go test -count=1 ./validationrule
control "a value that a date rule is given is a field's" internal/validation/rules/date.go \
    's/if limit\.Path != "" \{/if true {/' \
    go test -count=1 ./validationrule
control "a pointer to a date is a date to compare with" internal/validation/rules/date.go \
    's/types\.Identical\(value, t\)/value != nil/' \
    go test -count=1 ./validationrule
control "a value that rule.After refuses is one to compare with" internal/validation/rules/date.go \
    's/held != 0 && types/held >= 0 \&\& types/' \
    go test -count=1 ./validationrule
control "the fix of a date rule is always rule.Each" internal/validation/rules/date.go \
    's/held&want != 0/held|want != 0/' \
    go test -count=1 ./validationrule
control "the fix of a date rule is never rule.Each" internal/validation/rules/date.go \
    's/held&want != 0/held\&want\&0 != 0/' \
    go test -count=1 ./validationrule
control "the fix of a date rule is rule.Each whatever it compares with" internal/validation/rules/date.go \
    's/held&want != 0/held\&rule.reads != 0/' \
    go test -count=1 ./validationrule
control "the fix of a date rule on any field is the other rule" internal/validation/rules/date.go \
    's/if read != 0 \{/if true {/' \
    go test -count=1 ./validationrule
control "the fix of a date rule is never the other rule" internal/validation/rules/date.go \
    's/if read != 0 \{/if false {/' \
    go test -count=1 ./validationrule
control "a date rule's field whose text isn't known is given" internal/validation/rules/date.go \
    's/; words != "" \{/; true {/' \
    go test -count=1 ./validationrule
control "a time.Time holds no date" internal/validation/form/date.go \
    's/case isDeclared\(value, "time", "Time"\):/case false:/' \
    go test -count=1 ./validationrule
control "any struct is a time.Time" internal/validation/form/date.go \
    's/case isDeclared\(value, "time", "Time"\):/case isStruct(value):/' \
    go test -count=1 ./validationrule
control "a date.Date holds no date" internal/validation/form/date.go \
    's/case isDeclared\(value, "go\.laravel\.com\/date", "Date"\):/case false:/' \
    go test -count=1 ./validationrule
control "text holds no date" internal/validation/form/date.go \
    's/return value, Calendar \| Instant \| Text/return value, 0/' \
    go test -count=1 ./validationrule
control "a number holds the dates that text does" internal/validation/form/date.go \
    's/b\.Info\(\)&types\.IsString != 0/b != nil/' \
    go test -count=1 ./validationrule
control "an interface holds no date for a date rule" internal/validation/form/date.go \
    's/ \|\| types\.IsInterface\(value\)//' \
    go test -count=1 ./validationrule
control "a date rule is given the pointer in its field" internal/validation/form/date.go \
    's/value = unwrap\(t\)/value = t/' \
    go test -count=1 ./validationrule
control --in-place "a date rule that passes has a want" testdata/validation/dated/dated.go \
    's/(&f\.Rooms, rule\.Required[^\n]*)/$1 \/\/ want `fails`/' \
    sh -c 'cd testdata && go test -count=1 -run TestADateRuleFailsOnAnotherKindOfDate ./oracle'
control --in-place "a date rule that always fails has no want" testdata/validation/dated/dated.go \
    's/(&f\.Rooms, rule\.Date[^\n]*?) \/\/ want [^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestADateRuleFailsOnAnotherKindOfDate ./oracle'
control "the validation page shows a date rule in words the analyzer doesn't give" docs/validation.md \
    's/it checks a date\.Date or text, not/it takes a date.Date or text, not/' \
    go test -count=1 ./internal/readme

# The rules of a size, on a field without one or on two that can't be compared.
control "a size rule isn't read" internal/validation/rules/rules.go \
    's/c\.size\(name, e, field, other\)/_ = other/' \
    go test -count=1 ./validationrule
control "the other field of a size rule isn't read" internal/validation/rules/rules.go \
    's/other = c\.pointer\(call\.Args\[0\], false\)/_ = other; c.pointer(call.Args[0], false)/' \
    go test -count=1 ./validationrule
control "a size rule isn't known" internal/validation/rules/size.go \
    's/\t"Between": [^\n]*\n//' \
    go test -count=1 -run TestSizeRulesAreTheFrameworks ./internal/validation/rules
control "the rule of dates beside GTE is GT's" internal/validation/rules/size.go \
    's/("GTE": +)"AfterOrEqual"/$1"After"/' \
    go test -count=1 -run TestSizeRulesAreTheFrameworks ./internal/validation/rules
control "every rule checks a size" internal/validation/rules/size.go \
    's/if !ok \|\| field == nil \{/if _ = ok; field == nil {/' \
    go test -count=1 ./validationrule
control "a size rule on a field that isn't known is read" internal/validation/rules/size.go \
    's/if !ok \|\| field == nil \{/if !ok {/' \
    go test -count=1 ./validationrule
control "a field without a size has one" internal/validation/rules/size.go \
    's/case measure == form\.Sizeless:/case false:/' \
    go test -count=1 ./validationrule
control "a size is compared with a field that has none" internal/validation/rules/size.go \
    's/case against == form\.Sizeless:/case false:/' \
    go test -count=1 ./validationrule
control "the other field without a size isn't named" internal/validation/rules/size.go \
    's/, the type of %s\.%s, has none"/, has none"/; s/(args = append\(args, other\.Type), c\.form\.Type, other\.Path\)/$1)/' \
    go test -count=1 ./validationrule
control "the fix of a size rule without another field is a rule of dates" internal/validation/rules/size.go \
    's/other != nil && form\.AreDates/form.AreDates/' \
    go test -count=1 ./validationrule
control "the fix of a comparison is always a rule of dates" internal/validation/rules/size.go \
    's/ && form\.AreDates\(field\.Type, other\.Type\)//' \
    go test -count=1 ./validationrule
control "the fix of a comparison is never given" internal/validation/rules/size.go \
    's/if other != nil && form\.AreDates/if false \&\& form.AreDates/' \
    go test -count=1 ./validationrule
control "two numbers can't be compared" internal/validation/rules/size.go \
    's/case measure == against \|\| /case /' \
    go test -count=1 ./validationrule
control "a field of an unknown size is compared" internal/validation/rules/size.go \
    's/ \|\| measure == form\.Unmeasured//' \
    go test -count=1 ./validationrule
control "a size is compared with an unknown one" internal/validation/rules/size.go \
    's/ \|\| against == form\.Unmeasured//' \
    go test -count=1 ./validationrule
control "a size rule's field whose text isn't known is given" internal/validation/rules/size.go \
    's/words != ""/true/' \
    go test -count=1 ./validationrule
control "a field of an unknown type is measured" internal/validation/form/measure.go \
    's/\tif t == nil \{\n\t\treturn Unmeasured\n\t\}\n//' \
    go test -count=1 ./validationrule
control "a numeric.Decimal has no size" internal/validation/form/measure.go \
    's/isDeclared\(t, "go\.laravel\.com\/numeric", "Decimal"\) \|\| //' \
    go test -count=1 ./validationrule
control "a big.Int has no size" internal/validation/form/measure.go \
    's/ \|\| isDeclared\(t, "math\/big", "Int"\)//' \
    go test -count=1 ./validationrule
control "a slice isn't measured" internal/validation/form/measure.go \
    's/case \*types\.Slice, \*types\.Array, \*types\.Map:/case *types.Array, *types.Map:/' \
    go test -count=1 ./validationrule
control "an array isn't measured" internal/validation/form/measure.go \
    's/case \*types\.Slice, \*types\.Array, \*types\.Map:/case *types.Slice, *types.Map:/' \
    go test -count=1 ./validationrule
control "a map isn't measured" internal/validation/form/measure.go \
    's/case \*types\.Slice, \*types\.Array, \*types\.Map:/case *types.Slice, *types.Array:/' \
    go test -count=1 ./validationrule
control "a string isn't measured" internal/validation/form/measure.go \
    's/return Length/return Unmeasured/' \
    go test -count=1 ./validationrule
control "an integer isn't measured" internal/validation/form/measure.go \
    's/types\.IsInteger\|types\.IsFloat/types.IsFloat/' \
    go test -count=1 ./validationrule
control "a float isn't measured" internal/validation/form/measure.go \
    's/types\.IsInteger\|types\.IsFloat/types.IsInteger/' \
    go test -count=1 ./validationrule
control "a uintptr is measured" internal/validation/form/measure.go \
    's/ && u\.Kind\(\) != types\.Uintptr//' \
    go test -count=1 ./validationrule
control "a bool may have a size" internal/validation/form/measure.go \
    's/sizeless = u\.Kind\(\) == types\.Bool/sizeless = false/' \
    go test -count=1 ./validationrule
control "a complex number has no size" internal/validation/form/measure.go \
    's/sizeless = u\.Kind\(\) == types\.Bool/sizeless = true/' \
    go test -count=1 ./validationrule
control "a struct that reads text may have a size" internal/validation/form/measure.go \
    's/sizeless = readsText\(t\)/sizeless = false/' \
    go test -count=1 ./validationrule
control "every struct has no size" internal/validation/form/measure.go \
    's/sizeless = readsText\(t\)/sizeless = true/' \
    go test -count=1 ./validationrule
control "a type that a request can't bind has no size" internal/validation/form/measure.go \
    's/if !sizeless \|\| mayHaveMethod/if _ = sizeless; mayHaveMethod/' \
    go test -count=1 ./validationrule
control "a type with the methods of an upload has no size" internal/validation/form/measure.go \
    's/ \|\| mayHaveMethod\(t, "ContentType"\)//' \
    go test -count=1 ./validationrule
control "a rule compares a time with a date" internal/validation/form/measure.go \
    's/types\.Identical\(t, unwrap\(u\)\) && //' \
    go test -count=1 ./validationrule
control "a rule of dates compares any two of a type" internal/validation/form/measure.go \
    's/ && \(isDeclared\(t, "time", "Time"\)[^\n]*//' \
    go test -count=1 ./validationrule
control "no rule compares two times" internal/validation/form/measure.go \
    's/isDeclared\(t, "time", "Time"\) \|\| //' \
    go test -count=1 ./validationrule
control "no rule compares two dates" internal/validation/form/measure.go \
    's/ \|\| isDeclared\(t, "go\.laravel\.com\/date", "Date"\)//' \
    go test -count=1 ./validationrule
control "a pointer to a time is no time" internal/validation/form/measure.go \
    's/\tt = unwrap\(t\)\n\n\treturn types/\treturn types/' \
    go test -count=1 ./validationrule
control "another field's pointer to a time is no time" internal/validation/form/measure.go \
    's/Identical\(t, unwrap\(u\)\)/Identical(t, u)/' \
    go test -count=1 ./validationrule
control --in-place "a size rule that measures a field has a want" testdata/validation/size/size.go \
    's/(&f\.Count, rule\.Max\([^\n]*)/$1 \/\/ want `fails`/' \
    sh -c 'cd testdata && go test -count=1 -run TestASizeRuleFailsWithoutASize ./oracle'
control --in-place "a size rule that always fails has no want" testdata/validation/size/size.go \
    's/(&f\.Flag, rule\.Max[^\n]*?) \/\/ want [^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestASizeRuleFailsWithoutASize ./oracle'
control "the validation page shows a size rule in words the analyzer doesn't give" docs/validation.md \
    's/it needs a size, and/it takes a size, and/' \
    go test -count=1 ./internal/readme

# The rules that read text or a list, on a field that holds neither.
control "a text rule isn't read" internal/validation/rules/rules.go \
    's/c\.text\(name, e, field\)/_ = name/' \
    go test -count=1 ./validationrule
control "a collection rule isn't read" internal/validation/rules/rules.go \
    's/c\.collection\(name, e, field\)/_ = name/' \
    go test -count=1 ./validationrule
control "rule.Password on a field isn't read" internal/validation/rules/rules.go \
    's/c\.password\(e, field\)/_ = field/' \
    go test -count=1 ./validationrule
control "a text rule on text is reported" internal/validation/rules/text.go \
    's/ \|\| form\.IsText\(value\) \|\|/ ||/' \
    go test -count=1 ./validationrule
control "a text rule that reads numbers is reported on a number" internal/validation/rules/text.go \
    's/ \|\| rule == writtenRule && form\.IsNumber\(value\) \{/ {/' \
    go test -count=1 ./validationrule
control "the fix of a text rule is never rule.Each" internal/validation/rules/text.go \
    's/(held != nil[^\n]*\{\n\t\t)format \+= eachFix/$1_ = held/' \
    go test -count=1 ./validationrule
control "an upload's type is named without its pointer" internal/validation/rules/text.go \
    's/named = field\.Type/named = value/' \
    go test -count=1 ./validationrule
control "rule.Password on a string is reported" internal/validation/rules/text.go \
    's/ \|\| types\.Identical\(value, types\.Typ\[types\.String\]\)//' \
    go test -count=1 ./validationrule
control "the fix of rule.Password is never given" internal/validation/rules/text.go \
    's/fix = "declare " \+ field\.Var\.Name\(\) \+ " as string"/fix = ""/' \
    go test -count=1 ./validationrule
control "the fix of rule.Password is given inside rule.Each" internal/validation/rules/text.go \
    's/ && !inEach\(field\) && isBare/ \&\& isBare/' \
    go test -count=1 ./validationrule
control "a type with methods can be a string" internal/validation/rules/text.go \
    's/ && types\.NewMethodSet\(types\.NewPointer\(named\)\)\.Len\(\) == 0//' \
    go test -count=1 ./validationrule
control "a method of a pointer is none of its type's" internal/validation/rules/text.go \
    's/NewMethodSet\(types\.NewPointer\(named\)\)/NewMethodSet(named)/' \
    go test -count=1 ./validationrule
control "a pointer to text can be a string" internal/validation/rules/text.go \
    's/isBare\(field\.Type\)/isBare(value)/' \
    go test -count=1 ./validationrule
control "a complex number is a value that input binds" internal/validation/form/text.go \
    's/types\.IsFloat\|types\.IsString\) != 0\n\t\}/types.IsFloat|types.IsString|types.IsComplex) != 0\n\t}/' \
    go test -count=1 ./validationrule
control "a func is a value that input binds" internal/validation/form/text.go \
    's/\n\treturn false\n\}\n\n\/\/ IsScalar/\n\treturn true\n}\n\n\/\/ IsScalar/' \
    go test -count=1 ./validationrule
control "a struct is no value that input binds" internal/validation/form/text.go \
    's/\*types\.Map, \*types\.Struct:/*types.Map:/' \
    go test -count=1 ./validationrule
control "a decimal is no number to a text rule" internal/validation/form/text.go \
    's/isDeclared\(t, "go\.laravel\.com\/numeric", "Decimal"\) \|\| isDeclared\(t, "math\/big", "Int"\) \{\n\t\treturn true/false {\n\t\treturn true/' \
    go test -count=1 ./validationrule
control "a time.Time may hold a list" internal/validation/form/text.go \
    's/isDeclared\(t, "time", "Time"\) \|\| //' \
    go test -count=1 ./validationrule
control "a struct never holds a list" internal/validation/form/text.go \
    's/return ok && b\.Info\(\)&\(types\.IsBoolean\|types\.IsInteger\|types\.IsFloat\|types\.IsString\) != 0\n\}\n$/return !ok || b.Info() != 0\n}\n/' \
    go test -count=1 ./validationrule
control "a text rule isn't known" internal/validation/rules/text.go \
    's/\t"Email": +stringRule,\n//' \
    go test -count=1 -run TestTextRulesAreTheFrameworks ./internal/validation/rules
control "a text rule reads no number" internal/validation/rules/text.go \
    's/("Regex": +)writtenRule/$1stringRule/' \
    go test -count=1 -run TestTextRulesAreTheFrameworks ./internal/validation/rules
control "a collection rule isn't known" internal/validation/rules/text.go \
    's/\t"List": +true,\n//' \
    go test -count=1 -run TestCollectionRulesAreTheFrameworks ./internal/validation/rules
control "rule.Password's methods aren't copies" internal/validation/rules/rules.go \
    's/\t"\(" \+ rulePath \+ "\.PasswordRule\)\.Max": +true,\n//' \
    go test -count=1 -run TestCopiesAreTheFrameworks ./internal/validation/rules

# The comparisons of a field with itself.
control "a comparison of a field with itself isn't read" internal/validation/rules/rules.go \
    's/c\.itself\(name, e, field, other\)/false/' \
    go test -count=1 ./validationrule
control "a comparison with another field is one with itself" internal/validation/rules/text.go \
    's/ \|\| field\.Path != other\.Path//' \
    go test -count=1 ./validationrule
control "a comparison of dates without a date is one with itself" internal/validation/rules/text.go \
    's/value != nil && read == 0/value == nil && read != 0/' \
    go test -count=1 ./validationrule
control "a comparison of sizes without a size is one with itself" internal/validation/rules/text.go \
    's/form\.MeasureOf\(field\.Type\) == form\.Sizeless \{/false {/' \
    go test -count=1 ./validationrule
control "rule.Different of an upload with itself always fails" internal/validation/rules/text.go \
    's/case "Different":\n\t\tif !noUpload/case "Different":\n\t\tif false && !noUpload/' \
    go test -count=1 ./validationrule
control "rule.Same of an upload with itself never fails" internal/validation/rules/text.go \
    's/case "Same":\n\t\tif !noUpload/case "Same":\n\t\tif false && !noUpload/' \
    go test -count=1 ./validationrule
control "a list of uploads that a request binds is no upload" internal/validation/rules/text.go \
    's/!form\.HoldsUploads\(t\) && //' \
    go test -count=1 ./validationrule
control "a list type of uploads is no upload" internal/validation/rules/text.go \
    's/!form\.ListsUploads\(t\) && //' \
    go test -count=1 ./validationrule
control "a Sometimes of an upload is none" internal/validation/form/form.go \
    's/(func IsUpload\(t types\.Type\) bool \{\n\tif value := sometimesValue\(t\); value != nil)/$1 && false/' \
    go test -count=1 ./validationrule
control "rule.GTE of an interface with itself never fails" internal/validation/rules/text.go \
    's/measure == form\.Unmeasured \|\| //' \
    go test -count=1 ./validationrule
control "rule.LTE of a bool with itself never fails" internal/validation/rules/text.go \
    's/ \|\| measure == form\.Sizeless//' \
    go test -count=1 ./validationrule
control "rule.DateEquals of text with itself never fails" internal/validation/rules/text.go \
    's/read != form\.Calendar && read != form\.Instant/read == 0/' \
    go test -count=1 ./validationrule

# Constants that no value passes.
control "the constants of a rule aren't read" validationrule/validationrule.go \
    's/argument\.Bounds\(pass\.TypesInfo, fn\.FullName\(\), call\)/""/' \
    go test -count=1 ./validationrule
control "rule.Between of one number fails" internal/validation/argument/bounds.go \
    's/token\.GTR, high\)/token.GEQ, high)/' \
    go test -count=1 ./validationrule
control "rule.Between is to swap a max of 0" internal/validation/argument/bounds.go \
    's/if constant\.Sign\(high\) > 0 \{/if true {/' \
    go test -count=1 ./validationrule
control "rule.Between has no max to swap" internal/validation/argument/bounds.go \
    's/if constant\.Sign\(high\) > 0 \{/if false {/' \
    go test -count=1 ./validationrule
control "rule.DigitsBetween of no digit swaps them" internal/validation/argument/bounds.go \
    's/below\(high, 1\):/below(high, 0):/' \
    go test -count=1 ./validationrule
control "rule.Between of negative numbers has no places" internal/validation/argument/bounds.go \
    's/function != boundsRules\+"Between" && below/below/' \
    go test -count=1 ./validationrule
control "rule.Digits of no digit passes" internal/validation/argument/bounds.go \
    's/below\(values\[0\], 1\)/below(values[0], 0)/' \
    go test -count=1 ./validationrule
control "rule.Decimal of no place fails" internal/validation/argument/bounds.go \
    's/if below\(values\[0\], 0\) \{\n\t\t\tname, reason = "Decimal"/if below(values[0], 1) {\n\t\t\tname, reason = "Decimal"/' \
    go test -count=1 ./validationrule
control "rule.MultipleOf of zero passes" internal/validation/argument/bounds.go \
    's/constant\.Sign\(values\[0\]\) == 0/constant.Sign(values[0]) < 0/' \
    go test -count=1 ./validationrule
control "a UUID has a version 16" internal/validation/argument/bounds.go \
    's/MakeInt64\(15\)/MakeInt64(16)/' \
    go test -count=1 ./validationrule
control "a UUID has a version below 0" internal/validation/argument/bounds.go \
    's/below\(values\[0\], 0\) \|\| //' \
    go test -count=1 ./validationrule
control "rule.Password's limits aren't read" internal/validation/argument/bounds.go \
    's/case maximum <= 0 \|\| maximum >= minimum:/case true:/' \
    go test -count=1 ./validationrule
control "a password with no maximum is too short" internal/validation/argument/bounds.go \
    's/maximum <= 0 \|\| //' \
    go test -count=1 ./validationrule
control "a password of the minimum is too long" internal/validation/argument/bounds.go \
    's/maximum >= minimum/maximum > minimum/' \
    go test -count=1 ./validationrule
control "the first Min of a password decides" internal/validation/argument/bounds.go \
    's/; !decided \{/; !decided || name == "Min" {/' \
    go test -count=1 ./validationrule
control "a password's Max is to be its own" internal/validation/argument/bounds.go \
    's/call Max with %d or more", minimum, maximum, minimum\)/call Max with %d or more", minimum, maximum, maximum)/' \
    go test -count=1 ./validationrule
control "rule.Password needs no 8 characters without Min" internal/validation/argument/bounds.go \
    's/minimum = 8/minimum = 1/' \
    go test -count=1 ./validationrule

# A rule's Implicit method that validation never calls.
control "the methods of a rule aren't read" validationrule/validationrule.go \
    's/argument\.CustomUnseen\(pass, fn\.Name\(\), call\)/_ = call/' \
    go test -count=1 ./validationrule
control "a pointer receiver is called" internal/validation/argument/custom.go \
    's/jobtype\.PointerSignature\(t, customImplicit\) != "\(\) bool"/true/' \
    go test -count=1 ./validationrule
control "a pointer receiver of another signature is reported as one" internal/validation/argument/custom.go \
    's/(PointerSignature\(t, customImplicit\)) != "\(\) bool"/$1 == ""/' \
    go test -count=1 ./validationrule
control "a method that takes a value is meant for validation" internal/validation/argument/custom.go \
    's/if sig\.Params\(\)\.Len\(\) != 0 \{/if false {/' \
    go test -count=1 ./validationrule
control "an error is a result of the framework's" internal/validation/argument/custom.go \
    's/slices\.Equal\(results, \[\]string\{"error"\}\) \|\| //' \
    go test -count=1 ./validationrule
control "a bool and an error is a result of the framework's" internal/validation/argument/custom.go \
    's/ \|\| slices\.Equal\(results, \[\]string\{"bool", "error"\}\)//' \
    go test -count=1 ./validationrule
control "a type made from bool is a bool" internal/validation/argument/custom.go \
    's/ \|\| slices\.Equal\(results, \[\]string\{"named"\}\)//' \
    go test -count=1 ./validationrule
control "a bool is another result" internal/validation/argument/custom.go \
    's/results = append\(results, "bool"\)/results = append(results, "named")/' \
    go test -count=1 ./validationrule
control "a pointer rule's signature names the pointer" internal/validation/argument/custom.go \
    's/t = pointer\.Elem\(\)/t = pointer/' \
    go test -count=1 ./validationrule
control "rule.When's rules aren't its rules" internal/validation/argument/custom.go \
    's/"When": 1/"When": 2/' \
    go test -count=1 -run TestCustomRulesAreTheFrameworks ./internal/validation/argument
control "validation asserts no Implicit" internal/validation/argument/custom.go \
    's/const customImplicit = "Implicit"/const customImplicit = "Implied"/' \
    go test -count=1 -run TestCustomMethodsAreTheFrameworks ./internal/validation/argument
control "a pointer to a rule with a Bail is a fix" internal/validation/argument/custom.go \
    's/ \|\| jobtype\.PointerSignature\(t, "Bail"\) == "\(\) bool"//' \
    go test -count=1 ./validationrule
control "an unseen Bail is reported" internal/validation/argument/custom.go \
    's/const customImplicit = "Implicit"/const customImplicit = "Bail"/; s/jobtype\.PointerSignature\(t, "Bail"\)/""/' \
    go test -count=1 ./validationrule
control "a rule in an interface has its methods" internal/validation/argument/custom.go \
    's/if types\.IsInterface\(t\) \{/if false {/' \
    go test -count=1 ./validationrule
control "a rule in an interface has its methods again" internal/validation/argument/custom.go \
    's/if types\.IsInterface\(t\) \{/if false {/' \
    go test -count=1 -run TestNoAnalyzerPanicsAgain ./internal/oddcode
control "an Implicit that the package calls is a mistake" internal/validation/argument/custom.go \
    's/ \|\| jobtype\.Called\(pass, found\.Origin\(\)\)//' \
    go test -count=1 ./validationrule
control "an Implicit that returns false is missed" internal/validation/argument/custom.go \
    's/if customRefuses\(pass, jobtype\.Method/if false \&\& customRefuses(pass, jobtype.Method/' \
    go test -count=1 ./validationrule
control "an Implicit of another signature that returns false is missed" internal/validation/argument/custom.go \
    's/ \|\| customRefuses\(pass, found\)//' \
    go test -count=1 ./validationrule
control "an Implicit that sets no result may return true" internal/validation/argument/custom.go \
    's/(result\.Results\) == 0 \{\n\t\t)return true/$1return false/' \
    go test -count=1 ./validationrule
control "an Implicit that returns true returns false" internal/validation/argument/custom.go \
    's/ && !constant\.BoolVal\(value\)//' \
    go test -count=1 ./validationrule
control "an error that is a constant is a bool" internal/validation/argument/custom.go \
    's/ && value\.Kind\(\) == constant\.Bool//' \
    go test -count=1 ./validationrule
control "a pointer receiver's rule whose text isn't known is given" internal/validation/argument/custom.go \
    's/(rule is a value, so [^\n]*, t\)\n\t\t)if words == ""/$1if words == "-"/' \
    go test -count=1 ./validationrule
control "a signature's rule whose text isn't known is given" internal/validation/argument/custom.go \
    's/(another signature, so [^\n]*, t\)\n\t)if words == ""/$1if words == "-"/' \
    go test -count=1 ./validationrule

# The page of the rules above.
control "the validation page shows a password's fix that the analyzer doesn't give" docs/validation.md \
    's/call Max with 8 or more/call Min with 6 or less/' \
    go test -count=1 ./internal/readme
control "the validation page shows a rule on itself in words the analyzer doesn't give" docs/validation.md \
    's/never fails, since it compares/never fails as it compares/' \
    go test -count=1 ./internal/readme

# The fixes and the hints that the reports of the validation area end with.
control "a database rule on any struct goes to one of its fields" internal/validation/rules/rules.go \
    's/ && form\.HasComparedField\(field\.Type\)//' \
    go test -count=1 ./validationrule
control "a database rule on an element goes to one of its fields" internal/validation/rules/rules.go \
    's/if !inEach\(field\) && form\.HasComparedField/if form.HasComparedField/' \
    go test -count=1 ./validationrule
control "a struct has a compared field whatever its fields are" internal/validation/form/pointer.go \
    's/return ok\n\t\}\)\n\}\n\n\/\/ TakesRules/_ = ok\n\n\t\treturn true\n\t})\n}\n\n\/\/ TakesRules/' \
    go test -count=1 ./validationrule
control "a struct in a Sometimes has a field that For finds" internal/validation/form/pointer.go \
    's/return isPlain\(t\) && slices\.ContainsFunc\(indexFields\(t,/return slices.ContainsFunc(indexFields(unwrap(t),/' \
    go test -count=1 ./validationrule
control "the user can change the type of any list of uploads" internal/validation/rules/rules.go \
    's/form\.ListsUploads\(field\.Type\) && c\.declares\(field\)/form.ListsUploads(field.Type)/' \
    go test -count=1 ./validationrule
control "a list of uploads in a list is a field" internal/validation/rules/rules.go \
    's/ && !inEach\(field\) && form\.ListsUploads/ \&\& form.ListsUploads/' \
    go test -count=1 ./validationrule
control "an array of uploads is to change where a rule reads no upload" internal/validation/rules/rules.go \
    's/if c\.uploads && !inEach\(field\) && form\.ListsUploads/if !inEach(field) \&\& form.ListsUploads/' \
    go test -count=1 ./validationrule
control "an array of anything lists uploads" internal/validation/form/form.go \
    's/return isUpload\(element\(t\)\) && !HoldsUploads\(t\)/return !HoldsUploads(t)/' \
    go test -count=1 ./validationrule
control "a list that a request binds uploads to is to change" internal/validation/form/form.go \
    's/return isUpload\(element\(t\)\) && !HoldsUploads\(t\)/return isUpload(element(t))/' \
    go test -count=1 ./validationrule
control "the user can change a field of any module" internal/validation/rules/rules.go \
    's/return hint\.Ours\(c\.pass, field\.Var\.Pkg\(\)\) && types/return types/' \
    go test -count=1 ./validationrule
control "a field of a type parameter's type is the user's to change" internal/validation/rules/rules.go \
    's/ && types\.Identical\(field\.Var\.Type\(\), field\.Var\.Origin\(\)\.Type\(\)\)//' \
    go test -count=1 ./validationrule
control "rules that name a variable of the function can go to another" internal/validation/rules/rules.go \
    's/\t\t\t\talone = false/\t\t\t\talone = true/' \
    go test -count=1 ./validationrule
control "no rules can go to another function" internal/validation/rules/rules.go \
    's/\talone := true/\talone := false/' \
    go test -count=1 ./validationrule
control "the name of a package is a variable of the function" internal/validation/rules/rules.go \
    's/obj != nil && !imported && obj/obj != nil \&\& (true || imported) \&\& obj/' \
    go test -count=1 ./validationrule
control "a method is a variable of the function" internal/validation/rules/rules.go \
    's/ && obj\.Parent\(\) != nil && / \&\& /' \
    go test -count=1 ./validationrule
control "a variable of the package is one of the function" internal/validation/rules/rules.go \
    's/ && obj\.Parent\(\) != obj\.Pkg\(\)\.Scope\(\)//' \
    go test -count=1 ./validationrule
control "a comparison with a field behind a pointer can go to its struct" internal/validation/rules/rules.go \
    's/c\.pointer\(call\.Args\[0\], false\)/c.pointer(call.Args[0], true)/' \
    go test -count=1 ./validationrule
control "a generic struct takes a Rules method for one of its types" internal/validation/form/pointer.go \
    's/named\.TypeArgs\(\) != nil \|\| //' \
    go test -count=1 ./validationrule
control "a type that a function declares takes a Rules method" internal/validation/form/pointer.go \
    's/ \|\| named\.Obj\(\)\.Parent\(\) != named\.Obj\(\)\.Pkg\(\)\.Scope\(\)//' \
    go test -count=1 ./validationrule
control "a struct with a Rules method takes another" internal/validation/form/pointer.go \
    's/return rules == nil && isPlain/_ = rules\n\n\treturn isPlain/' \
    go test -count=1 ./validationrule
control "a struct that reads text takes a Rules method" internal/validation/form/pointer.go \
    's/return rules == nil && isPlain\(t\)/return rules == nil/' \
    go test -count=1 ./validationrule
control "a struct of another module takes a Rules method" internal/validation/rules/rules.go \
    's/if hint\.Editable\(pass, t\) \{/if true {/' \
    go test -count=1 ./validationrule
control "a struct without a name is always the user's" internal/validation/rules/rules.go \
    's/; ok && hint\.Ours\(pass, st\.Field\(0\)\.Pkg\(\)\) \{/; ok || st != nil {/' \
    go test -count=1 ./internal/validation/rules
control "the keys of any field are to change for rule.Each" internal/validation/rules/rules.go \
    's/if keyed == nil \{/if false {/' \
    go test -count=1 ./validationrule
control "a map behind a pointer has no keys" internal/validation/form/form.go \
    's/unwrap\(t\)\.Underlying\(\)\.\(\*types\.Map\)/t.Underlying().(*types.Map)/' \
    go test -count=1 ./validationrule
control "a comparison with a number is one of two dates" internal/validation/rules/date.go \
    's/\(held == 0 \|\| /(/' \
    go test -count=1 ./validationrule
control "the user can change a field with a date of any module" internal/validation/rules/date.go \
    's/ \|\| !c\.declares\(field\)//' \
    go test -count=1 ./validationrule
control "the user can change the other date of any module" internal/validation/rules/date.go \
    's/ \|\| !c\.declares\(limit\)//' \
    go test -count=1 ./validationrule
control "a time to compare with is a date" internal/validation/rules/date.go \
    's/case held == form\.Instant:/case false:/' \
    go test -count=1 ./validationrule
control "a date is written as a time is" internal/validation/rules/date.go \
    's/"as 2006-01-02"/"in RFC 3339"/' \
    go test -count=1 ./validationrule
control "a rule.DateFormat on any field is one on a date" internal/validation/rules/date.go \
    's/case name == "DateFormat" && read != 0:/case name == "DateFormat":/' \
    go test -count=1 ./validationrule
control "a comparison of a field without a size is to be removed" internal/validation/rules/size.go \
    's/if dated == "" \{/if true {/' \
    go test -count=1 ./validationrule
control "a date without a size is a value of any kind" internal/validation/rules/size.go \
    's/if dates != 0 \{/if dates > 99 {/' \
    go test -count=1 ./validationrule
control "every field without a size is a bool" internal/validation/rules/size.go \
    's/; ok \{(\n\t\treturn "remove the rule, or use rule\.Accepted)/; ok || value != nil {$1/' \
    go test -count=1 ./validationrule
control "a number is compared with text" internal/validation/rules/size.go \
    's/form\.Value: +"holds a number"/form.Value: "holds text"/' \
    go test -count=1 ./validationrule
control "the number of two fields is the text" internal/validation/rules/size.go \
    's/if against == form\.Length \{/if false {/' \
    go test -count=1 ./validationrule
control "a list may hold one number" internal/validation/rules/size.go \
    's/if measure != form\.ItemCount && against != form\.ItemCount && /if /' \
    go test -count=1 ./validationrule
control "the user can make a text of any module a number" internal/validation/rules/size.go \
    's/ && c\.declares\(text\)//' \
    go test -count=1 ./validationrule
control "a Sometimes in a type of its own is taken out of it" internal/validation/form/form.go \
    's/if !found \|\| !f\.Embedded/if !f.Embedded/; s/inner, found := bare\(f\.Type\(\)\)/inner, _ := bare(f.Type())/' \
    go test -count=1 ./validationform
control "a field gets the type that it has" internal/validation/form/form.go \
    's/ \|\| !f\.Embedded\(\) && types\.Identical\(whole, f\.Type\(\)\)//' \
    go test -count=1 ./validationform
control "an embedded Sometimes gets the type that it has" internal/validation/form/form.go \
    's/!found \|\| !f\.Embedded\(\) && types/!found || types/' \
    go test -count=1 ./validationform
control "a Sometimes stays inside a Sometimes" internal/validation/form/form.go \
    's/inner, _ := bare\(value\)\n\t\treturn inner, true/return value, true/' \
    go test -count=1 ./validationform
control "a pointer to a Sometimes is lost" internal/validation/form/form.go \
    's/return types\.NewPointer\(elem\), found/return elem, found/' \
    go test -count=1 ./validationform
control "a map of Sometimes loses its keys" internal/validation/form/form.go \
    's/types\.NewMap\(u\.Key\(\), elem\)/types.NewMap(types.Typ[types.String], elem)/' \
    go test -count=1 ./validationform
control "an embedded Sometimes has a name" internal/validation/entry/entry.go \
    's/if field\.Embedded\(\) \{/if false {/' \
    go test -count=1 ./validationform
control "a Sometimes of another module is the user's to move" internal/validation/entry/entry.go \
    's/if field == nil \|\| !hint\.Ours\(pass, field\.Pkg\(\)\) \{/if field == nil {/' \
    go test -count=1 ./internal/validation/entry
control "a lookbehind isn't one that Go refuses" internal/validation/argument/pattern.go \
    's/, "\(\?<=", "\(\?<!"\}/}/' \
    go test -count=1 ./validationrule
control "a lookahead for what isn't there is no lookaround" internal/validation/argument/pattern.go \
    's/ "\(\?!",//' \
    go test -count=1 ./validationrule
control "every escape that Go refuses is a backreference" internal/validation/argument/pattern.go \
    's/\^\\\\\[1-9\]\$/^\\\\.\$/' \
    go test -count=1 ./validationrule
control "a number in a class is a backreference" internal/validation/argument/pattern.go \
    's/ && !strings\.Contains\(pattern, "\["\)//' \
    go test -count=1 ./validationrule
control "a day ends at the midnight that starts it" internal/validation/rules/date.go \
    's/"After": +"[^"]*"/"After": "convert the date.Date with its In method, which gives the midnight that starts the day"/' \
    go test -count=1 ./validationrule
control "the last day of a rule is only its midnight" internal/validation/rules/date.go \
    's/"BeforeOrEqual": +"use[^"]*"/"BeforeOrEqual": "convert the date.Date with its In method, which gives the midnight that starts the day"/' \
    go test -count=1 ./validationrule
control "a text beside a date is compared by its length" internal/validation/rules/size.go \
    's/if dates != 0 && measure == form\.Length \{/if dates > 99 {/' \
    go test -count=1 ./validationrule
control "a number beside a date is a date" internal/validation/rules/size.go \
    's/ && measure == form\.Length \{/ {/' \
    go test -count=1 ./validationrule
control "an amount beside a number is a bool" internal/validation/rules/size.go \
    's/; ok \{(\n\t\treturn "give it)/; ok || dates == 0 {$1/' \
    go test -count=1 ./validationrule
control "an array of uploads loses its size" internal/validation/rules/rules.go \
    's/if array, ok := field\.Type\.Underlying\(\)\.\(\*types\.Array\); ok \{/if array, ok := field.Type.Underlying().(*types.Array); ok \&\& array.Len() < 0 {/' \
    go test -count=1 ./validationrule

# The arguments that a rule is built with: the dates of rule.After and the like.
control "a rule that compares dates isn't known" internal/validation/argument/moment.go \
    's/\tmomentRules \+ "DateEquals":[^\n]*\n//' \
    go test -count=1 ./validationrule
control "a refused date is reported at its call" validationrule/validationrule.go \
    's/(argument\.Moment\([^\n]*\n\t+pass\.ReportRangef\()call\.Args\[0\]/$1call/' \
    go test -count=1 ./validationrule
control "a date that is no day of the calendar is fine" internal/validation/argument/moment.go \
    's/ok && momentIsNoDay\(info, lit\)/ok \&\& momentIsNoDay(info, lit) \&\& false/' \
    go test -count=1 ./validationrule
control "a date with a part that isn't a constant is no day" internal/validation/argument/moment.go \
    's/if value == nil \{\n\t+return false/if value == nil {\n\t\t\treturn true/' \
    go test -count=1 ./validationrule
control "the year 0 is in the calendar" internal/validation/argument/moment.go \
    's/ \|\| fields\["Year"\] == 0//' \
    go test -count=1 ./validationrule
control "the parts of a date are read by their place" internal/validation/argument/moment.go \
    's/name, elt = kv\.Key\.\(\*ast\.Ident\)\.Name, kv\.Value/elt = kv.Value/' \
    go test -count=1 ./validationrule
control "a zero time is fine" internal/validation/argument/moment.go \
    's/if _, ok := e\.\(\*ast\.CompositeLit\); ok \{/if false {/' \
    go test -count=1 ./validationrule
control "a time in a variable is zero" internal/validation/argument/moment.go \
    's/if _, ok := e\.\(\*ast\.CompositeLit\); ok \{/if true {/' \
    go test -count=1 ./validationrule
control "another name of date.Date is another type" internal/validation/argument/moment.go \
    's/types\.TypeString\(types\.Unalias\(t\), nil\)/types.TypeString(t, nil)/' \
    go test -count=1 ./validationrule
control "an interface holds no date" internal/validation/argument/moment.go \
    's/case \*types\.Interface:/case *types.Chan:/' \
    go test -count=1 ./validationrule
control "a pointer that isn't known to be nil is refused" internal/validation/argument/moment.go \
    's/if !momentIsNilPointer\(info, e\) \{/if false \&\& !momentIsNilPointer(info, e) {/' \
    go test -count=1 ./validationrule
control "a nil pointer is taken" internal/validation/argument/moment.go \
    's/if !momentIsNilPointer\(info, e\) \{/if true || !momentIsNilPointer(info, e) {/' \
    go test -count=1 ./validationrule
control "a function given nil returns nil" internal/validation/argument/moment.go \
    's/return ok && info\.Types\[call\.Fun\]\.IsType\(\)/return ok/' \
    go test -count=1 ./validationrule
control "a pointer converted to a type is nil" internal/validation/argument/moment.go \
    's/ && info\.Types\[call\.Args\[0\]\]\.IsNil\(\)//' \
    go test -count=1 ./validationrule
control --in-place "a refused date's want isn't what the framework says" testdata/validation/moment/moment.go \
    's/not int64`/not int`/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control "the name that the framework gives a rule of dates differs" internal/validation/argument/moment.go \
    's/"before_or_equal"/"before_or_equals"/' \
    go test -count=1 -run TestMomentsAreTheFrameworks ./internal/validation/argument
control "the validation page shows a refused date in words the analyzer doesn't give" docs/validation.md \
    's/rule\.after takes a field pointer/rule.After takes a field pointer/' \
    go test -count=1 ./internal/readme

# The layouts of rule.DateFormat.
control "a layout isn't read" validationrule/validationrule.go \
    's/case rulePath \+ "\.DateFormat":/case rulePath + ".dateFormat":/' \
    go test -count=1 ./validationrule
control "a layout with a part of a date is reported" internal/validation/argument/layout.go \
    's/if !datelayout\.Plain\(layout\) \{/if false \&\& !datelayout.Plain(layout) {/' \
    go test -count=1 ./validationrule
control "a layout that isn't a constant is left out" internal/validation/argument/layout.go \
    's/if value == nil \{\n\t+return ""/if value == nil {\n\t\t\tcontinue/' \
    go test -count=1 ./validationrule
control "a call without a layout is reported" internal/validation/argument/layout.go \
    's/if len\(call\.Args\) == 0 \{/if false {/' \
    go test -count=1 ./validationrule
control "the probe writes a part of a layout as it is" internal/datelayout/datelayout.go \
    's/time\.FixedZone\("XXX", 60\*60\)/time.UTC/' \
    go test -count=1 ./internal/datelayout
control "an empty layout is reported" dateformat/dateformat.go \
    's/layout == "" \|\| //' \
    go test -count=1 ./dateformat
control "a layout with a date is reported" dateformat/dateformat.go \
    's/!datelayout\.Plain\(layout\) \{/false \&\& !datelayout.Plain(layout) {/' \
    go test -count=1 ./dateformat
control "any Format with a plain layout is reported" dateformat/dateformat.go \
    's/ \|\| fn\.FullName\(\) != "\(go\.laravel\.com\/date\.Date\)\.Format" \{/ || fn.Name() != "Format" {/' \
    go test -count=1 ./dateformat
control --in-place "a layout that accepts dates has a want" testdata/validation/layout/layout.go \
    's/(rule\.DateFormat\(iso\), [^\n]*)/$1 \/\/ want `accepts`/' \
    sh -c 'cd testdata && go test -count=1 -run TestALayoutWithoutADateAcceptsOnlyItself ./oracle'
control --in-place "a layout that accepts only itself has no want" testdata/validation/layout/layout.go \
    's/(rule\.DateFormat\("%Y-%m-%d"\), [^\n]*?) \/\/ want [^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestALayoutWithoutADateAcceptsOnlyItself ./oracle'
control "the validation page shows a layout in words the analyzer doesn't give" docs/validation.md \
    's/accepts only the text `Y-m-d`: write/takes only the text `Y-m-d`: write/' \
    go test -count=1 ./internal/readme

# The patterns that no text matches.
control "a pattern that no text matches is fine" internal/validation/argument/pattern.go \
    's/if patternMayMatch\(pattern\) \{/if true || patternMayMatch(pattern) {/' \
    go test -count=1 ./validationrule
control "a ^ may come after text" internal/validation/argument/pattern.go \
    's/case syntax\.OpBeginText:/case syntax.OpBeginLine:/' \
    go test -count=1 ./validationrule
control "the end of the text may come before text" internal/validation/argument/pattern.go \
    's/case syntax\.OpEndText:/case syntax.OpEndLine:/' \
    go test -count=1 ./validationrule
control "the start of a line is the start of the text" internal/validation/argument/pattern.go \
    's/case syntax\.OpBeginText:/case syntax.OpBeginText, syntax.OpBeginLine:/' \
    go test -count=1 ./validationrule
control "the end of a line is the end of the text" internal/validation/argument/pattern.go \
    's/case syntax\.OpEndText:/case syntax.OpEndText, syntax.OpEndLine:/' \
    go test -count=1 ./validationrule
control "a character may come after the end of the text" internal/validation/argument/pattern.go \
    's/if from&\(patternStart\|patternInside\) == 0 \{/if from == 0 {/' \
    go test -count=1 ./validationrule
control "a pattern needs its last branch" internal/validation/argument/pattern.go \
    's/ends \|= patternEnds\(sub, from\)/ends = patternEnds(sub, from)/' \
    go test -count=1 ./validationrule
control "a part under a ? is needed" internal/validation/argument/pattern.go \
    's/case syntax\.OpCapture, syntax\.OpPlus:/case syntax.OpCapture, syntax.OpPlus, syntax.OpQuest:/' \
    go test -count=1 ./validationrule
control "a part under a * is needed" internal/validation/argument/pattern.go \
    's/case syntax\.OpCapture, syntax\.OpPlus:/case syntax.OpCapture, syntax.OpPlus, syntax.OpStar:/' \
    go test -count=1 ./validationrule
control "a part under a + may be left out" internal/validation/argument/pattern.go \
    's/case syntax\.OpCapture, syntax\.OpPlus:/case syntax.OpCapture:/' \
    go test -count=1 ./validationrule
control "a pattern with a repeat isn't written out" internal/validation/argument/pattern.go \
    's/re\.Simplify\(\)/re/' \
    go test -count=1 -run TestPatternMayMatchReadsRepeats ./internal/validation/argument
control "regexp matches a pattern that no text should" internal/validation/argument/pattern.go \
    's/case syntax\.OpBeginText:/case syntax.OpBeginText, syntax.OpBeginLine, syntax.OpEndLine:/' \
    go test -count=1 -run TestPatternMayMatchAgreesWithRegexp ./internal/validation/argument
control "NotRegex fails for a pattern that no text matches" internal/validation/argument/pattern.go \
    's/if name == "NotRegex" \{/if false {/' \
    go test -count=1 ./validationrule
control "the delimiters of a pattern aren't known" internal/validation/argument/pattern.go \
    's/if end == 0 \|\| /if true || end == 0 || /' \
    go test -count=1 ./validationrule
control "a pattern with one delimiter has two" internal/validation/argument/pattern.go \
    's/if end == 0 \|\| /if /' \
    go test -count=1 ./validationrule
control "any character is a delimiter" internal/validation/argument/pattern.go \
    's/ \|\| !strings\.Contains\("[^"]*", pattern\[:1\]\)//' \
    go test -count=1 ./validationrule
control "Go has PHP's flag u" internal/validation/argument/pattern.go \
    's/strings\.ReplaceAll\(flags, "u", ""\), true/strings.ReplaceAll(flags, "u", "u"), true/' \
    go test -count=1 ./validationrule
control "any text after a pattern is its flags" internal/validation/argument/pattern.go \
    's/if strings\.Trim\(flags, "imsU"\) != "" \|\| /if /' \
    go test -count=1 ./validationrule
control "Go's classes know every script, as PHP's do under u" internal/validation/argument/pattern.go \
    's/ \|\| unicode && patternDiffersInUnicode/ || false \&\& unicode \&\& patternDiffersInUnicode/' \
    go test -count=1 ./validationrule
control "PHP's flag u changes the classes that it doesn't" internal/validation/argument/pattern.go \
    's/unicode && patternDiffersInUnicode/(unicode || true) \&\& patternDiffersInUnicode/' \
    go test -count=1 ./validationrule
control "an escaped backslash starts another escape" internal/validation/argument/pattern.go \
    's/\^\(\?:\[\^\\\\\]\|\\\\\.\)\*\(\?:\\\\\[bB/(?:\\\\[bB/' \
    go test -count=1 ./validationrule
control "PHP reads every other part of a pattern as Go does" internal/validation/argument/pattern.go \
    's/ \|\| patternDiffers\.MatchString\(inner\)/ || false \&\& patternDiffers.MatchString(inner)/' \
    go test -count=1 ./validationrule
control "the flags of a pattern are dropped" internal/validation/argument/pattern.go \
    's/if flags != "" \{/if false {/' \
    go test -count=1 ./validationrule
control "a pattern to write that no text matches is given" internal/validation/argument/pattern.go \
    's/if !patternMayMatch\(inner\) \{/if false {/' \
    go test -count=1 ./validationrule
control --in-place "a pattern that a text matches has a want" testdata/validation/delimiter/delimiter.go \
    's/("\/\[a-z\]\+\/"\), "\/abc\/" \},)/$1 \/\/ want `fails`/' \
    sh -c 'cd testdata && go test -count=1 -run TestAPatternThatNoTextMatches ./oracle'
control --in-place "a pattern that no text matches has no want" testdata/validation/delimiter/delimiter.go \
    's/("\/\^\[a-z\]\+\$\/"\), "abc") \/\/ want [^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAPatternThatNoTextMatches ./oracle'
control "the validation page shows a pattern in words the analyzer doesn't give" docs/validation.md \
    's/whose delimiters Go reads as characters/whose delimiters Go takes as characters/' \
    go test -count=1 ./internal/readme

# The operators of queries, the dbquery analyzer's check.
control "an operator in capitals is refused" internal/database/operator/operator.go \
    's/strings\.ToLower\(strings\.TrimSpace\(operator\)\)/strings.TrimSpace(operator)/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "an operator with spaces around it is refused" internal/database/operator/operator.go \
    's/strings\.ToLower\(strings\.TrimSpace\(operator\)\)/strings.ToLower(operator)/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "not like isn't an operator" internal/database/operator/operator.go \
    's/, "like", "not like"\}/, "like"}/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "an operator in a variable is read as empty" internal/database/operator/operator.go \
    's/if value == nil \|\| !refused/if value == nil {\n\t\t\tvalue = constant.MakeString("")\n\t\t}\n\t\tif !refused/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a call of several results has an operator" internal/database/operator/operator.go \
    's/ \|\| place >= len\(c\.Args\)//' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a query method through a variable has a callee" internal/database/call/call.go \
    's/if fn == nil \{/if false \&\& fn == nil {/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a method of any type with the builder's names is read" internal/database/call/call.go \
    's/Owner: strings\.TrimSuffix\(.*\),\n/Owner: strings.TrimSpace(Query),\n/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "the receiver of a method expression is its first argument" internal/database/call/call.go \
    's/method\.Kind\(\) == types\.MethodExpr/method.Kind() == types.FieldVal/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "an operator is reported at its call" internal/database/operator/operator.go \
    's/ReportRangef\(c\.Args\[place\], /ReportRangef(n, /' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "an operator is reported past a wrong column" internal/database/operator/operator.go \
    's/!c\.ReachesQuery\(pass, reader\)/!c.ReachesQuery(pass, reader) \&\& false/' \
    go test -count=1 -run TestNoCallGetsTwoReports ./dbquery
control "a method that checks no column waits for one" internal/database/call/call.go \
    's/(OrHaving, and WhereSub check no name\.\n\t\t\treturn )true/$1false/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "an embedded builder has no model" internal/database/call/call.go \
    's/\n\t\tm\.Model = [^\n]*\n/\n\t\tif m.Model == nil {\n\t\t\treturn false\n\t\t}\n/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a model that can't be read passes" internal/model/check/check.go \
    's/m == nil \|\| !m\.Usable\(\) \|\| len\(ss\) == 0/m == nil || len(ss) == 0/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a column in a variable passes" internal/model/check/check.go \
    's/if m == nil \|\| !m\.Usable\(\) \|\| len\(ss\) == 0 \{/if len(ss) == 0 {\n\t\t\tcontinue\n\t\t}\n\t\tif m == nil || !m.Usable() {/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a relationship that isn't there passes" internal/model/check/check.go \
    's/(r, _, _ := ch\.relation\(m, ss\[0\], true\)\n\t\t\tif r == nil \{\n\t\t\t\treturn )false/$1true/' \
    go test -count=1 -run TestNoCallGetsTwoReports ./dbquery
control "a related model's column is looked up in the first model" internal/model/check/check.go \
    's/m = reader\.Read\(r\.Related\)\n\t\t\tcontinue/_ = r\n\t\t\tcontinue/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a column that names an embedded struct passes" internal/model/check/check.go \
    's/if m\.HasEmbed\(column\) \|\| read/if read/' \
    go test -count=1 -run TestNoCallGetsTwoReports ./dbquery
control "a column the model lacks passes" internal/model/check/check.go \
    's/ \|\| read && !m\.HasColumn\(name\) \|\|/ || name == "-" ||/' \
    go test -count=1 -run TestNoCallGetsTwoReports ./dbquery
control "another table's column doesn't pass" internal/model/check/check.go \
    's/ \|\| !read && m\.Table\(\) == ""/ || !read/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a column of a table that isn't known passes" internal/model/check/check.go \
    's/ \|\| !read && m\.Table\(\) == ""//' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a method that takes an operator has no place" internal/database/operator/operator.go \
    's/"JoinSub": 3, //' \
    go test -count=1 -run TestPlacesAreTheFrameworks ./internal/database/operator
control "a relationship's operator is its column" internal/database/operator/operator.go \
    's/"WhereRelation": 2/"WhereRelation": 1/' \
    go test -count=1 -run TestPlacesAreTheFrameworks ./internal/database/operator
control "the analyzer's words of an operator differ from the framework's" internal/database/operator/operator.go \
    's/%q isn.t an operator/%q is no operator/' \
    go test -count=1 -run TestCheckIsTheFrameworks ./internal/database/operator
control --in-place "an operator's want isn't what the framework says" testdata/database/operator/operator.go \
    's/want `"ILIKE"/want `"ilike"/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
# The lists of queries, dbquery's second check.
control "a slice isn't a list" internal/database/list/list.go \
    's/case \*types\.Slice, /case /' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "an array isn't a list" internal/database/list/list.go \
    's/\*types\.Array, //' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a value of an interface type is refused as a list" internal/database/list/list.go \
    's/, \*types\.Interface:/:/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "WhereIn refuses a subquery" internal/database/list/list.go \
    's/if subquery && isQuery/if false \&\& subquery \&\& isQuery/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "db.In takes a subquery" internal/database/list/list.go \
    's/if subquery && isQuery/if isQuery/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a type defined as a *db.Query is a subquery" internal/database/list/list.go \
    's/types\.Unalias\(t\)\.\(\*types\.Pointer\)/t.Underlying().(*types.Pointer)/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a pointer to any type named Query is a subquery" internal/database/list/list.go \
    's/ && n\.Obj\(\)\.Pkg\(\)\.Path\(\) == pkg/ \&\& pkg != ""/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a pointer to any type of db is a subquery" internal/database/list/list.go \
    's/n\.Obj\(\)\.Name\(\) == name && /name != "" \&\& /' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a type that %T prints in a way of its own is named" internal/database/list/list.go \
    's/, schema\.TypeSpellable\(value\.Type\)/, true/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "the error of a db.In that WhereIn refuses is reported" internal/database/list/list.go \
    's/given\[expr\] \|\| //' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a subquery that WhereIn takes hides its own list" internal/database/list/list.go \
    's/\t\tname, ok := refused\(/\t\tgiven[ast.Unparen(value)] = true\n\t\tname, ok := refused(/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a call of several results has a list" internal/database/list/list.go \
    's/ \|\| place >= len\(c\.Args\)//' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "db.In gives WhereIn's words" internal/database/list/list.go \
    's/if c\.Owner != call\.DB \{/if true {/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a list is reported at its call" internal/database/list/list.go \
    's/ReportRangef\(value, /ReportRangef(expr, /' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a list is reported past a wrong column" internal/database/list/list.go \
    's/!c\.ReachesQuery\(pass, reader\)/!c.ReachesQuery(pass, reader) \&\& false/' \
    go test -count=1 -run TestNoCallGetsTwoReports ./dbquery
control "FindMany reads any model" internal/database/call/call.go \
    's/return m != nil && m\.Usable\(\) && /return m == nil || m.Usable() \&\& /' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "FindMany reads a model without an ID" internal/database/call/call.go \
    's/ && m\.Usable\(\) && !m\.JoinRow/ \&\& !m.JoinRow/' \
    go test -count=1 -run TestNoCallGetsTwoReports ./dbquery
control "FindMany reads a model with its join row" internal/database/call/call.go \
    's/ && !m\.JoinRow//' \
    go test -count=1 -run TestNoCallGetsTwoReports ./dbquery
control "a function that takes a list has no place" internal/database/list/list.go \
    's/\n\tcall\.Model: [^\n]*//' \
    go test -count=1 -run TestPlacesAreTheFrameworks ./internal/database/list
control "a method that takes a list has no place" internal/database/list/list.go \
    's/, "FindMany": 1\}/}/' \
    go test -count=1 -run TestPlacesAreTheFrameworks ./internal/database/list
control "the analyzer's words of a list differ from the framework's" internal/database/list/list.go \
    's/a slice or a subquery/a slice or subquery/' \
    go test -count=1 -run TestCheckIsTheFrameworks ./internal/database/list
control "the analyzer's words of db.In differ from the framework's" internal/database/list/list.go \
    's/"In needs a slice,/"In takes a slice,/' \
    go test -count=1 -run TestCheckIsTheFrameworks ./internal/database/list
control --in-place "a list's want isn't what the framework says" testdata/database/list/list.go \
    's/it was given int32`/it was given rune`/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
# The embeddings of queries, dbquery's third check.
control "a text isn't an embedding" internal/database/embedding/embedding.go \
    's/types\.Identical\(t, types\.Typ\[types\.String\]\) \|\| //' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a slice of float32 isn't an embedding" internal/database/embedding/embedding.go \
    's/ \|\| types\.Identical\(t, types\.NewSlice\(types\.Typ\[types\.Float32\]\)\)//' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a type defined as a text is an embedding" internal/database/embedding/embedding.go \
    's/types\.Identical\(t, types\.Typ/types.Identical(t.Underlying(), types.Typ/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a type defined as a slice of float32 is an embedding" internal/database/embedding/embedding.go \
    's/types\.Identical\(t, types\.NewSlice/types.Identical(t.Underlying(), types.NewSlice/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a pointer to a db.Vector isn't an embedding" internal/database/embedding/embedding.go \
    's/t = p\.Elem\(\)/_ = p/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a type defined as a *db.Vector is an embedding" internal/database/embedding/embedding.go \
    's/types\.Unalias\(t\)\.\(\*types\.Pointer\)/t.Underlying().(*types.Pointer)/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "any type named Vector is an embedding" internal/database/embedding/embedding.go \
    's/ && n\.Obj\(\)\.Pkg\(\)\.Path\(\) == call\.DB//' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "any type of db is an embedding" internal/database/embedding/embedding.go \
    's/n\.Obj\(\)\.Name\(\) == "Vector" && //' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a value of an interface type is refused as an embedding" internal/database/embedding/embedding.go \
    's/types\.IsInterface\(t\) \|\| //' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "an embedding that %T prints in a way of its own is named" internal/database/embedding/embedding.go \
    's/!schema\.TypeSpellable\(t\) \|\| //' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a call of several results has an embedding" internal/database/embedding/embedding.go \
    's/ \|\| place >= len\(c\.Args\)//' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "an embedding is reported at its call" internal/database/embedding/embedding.go \
    's/ReportRangef\(c\.Args\[place\], /ReportRangef(n, /' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "an embedding is reported past a wrong column" internal/database/embedding/embedding.go \
    's/!c\.ReachesQuery\(pass, reader\)/!c.ReachesQuery(pass, reader) \&\& false/' \
    go test -count=1 -run TestNoCallGetsTwoReports ./dbquery
control "a method that takes an embedding has no place" internal/database/embedding/embedding.go \
    's/, "OrderByVectorDistance": 1\},\n\tcall/},\n\tcall/' \
    go test -count=1 -run TestPlacesAreTheFrameworks ./internal/database/embedding
control "the analyzer's words of an embedding differ from the framework's" internal/database/embedding/embedding.go \
    's/expects a string/takes a string/' \
    go test -count=1 -run TestCheckIsTheFrameworks ./internal/database/embedding
control --in-place "an embedding's want isn't what the framework says" testdata/database/embedding/embedding.go \
    's/got embedding\\\.text`/got embedding\.words`/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
# The destinations of rows, dbquery's fourth check.
control "a pointer to a slice is refused" internal/database/destination/destination.go \
    's/; ok \|\| needed != rows \{/; ok \&\& needed != rows {/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a pointer to anything is a slice" internal/database/destination/destination.go \
    's/ok \|\| needed != rows \{/ok || true {/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a destination of an interface type is refused" internal/database/destination/destination.go \
    's/\tcase \*types\.Interface:\n\t\treturn ""\n//' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a nil destination is given by its type" internal/database/destination/destination.go \
    's/if value\.IsNil\(\) \{/if false \&\& value.IsNil() {/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a nil given to a write has reflect's words" internal/database/destination/destination.go \
    's/case returned:\n[^\n]*\n\t\t\treturn ""\n\t\tcase row:/case row, returned:/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a nil's kind isn't zero" internal/database/destination/destination.go \
    's/Sprintf\(elemFormat, "zero"\)/Sprintf(elemFormat, "invalid")/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "SoleInto gives scanSet's words" internal/database/destination/destination.go \
    's/sole: soleFormat/sole: rowsFormat/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a destination that %T prints in a way of its own is named" internal/database/destination/destination.go \
    's/schema\.TypeWords\(formats\[needed\], value\.Type\)/fmt.Sprintf(formats[needed], schema.TypeString(value.Type))/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a call of several results has a destination" internal/database/destination/destination.go \
    's/ \|\| place >= len\(c\.Args\)//' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a slice of destinations in a variable is read" internal/database/destination/destination.go \
    's/if !ok \{\n\t\treturn nil/if !ok \&\& false {\n\t\treturn nil/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a destination with an index isn't read" internal/database/destination/destination.go \
    's/elt = kv\.Value/_ = kv.Value/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a destination is reported at its call" internal/database/destination/destination.go \
    's/ReportRangef\(value, /ReportRangef(n, /' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a method of db.DB that scans has no need" internal/database/destination/destination.go \
    's/\n\tcall\.Conn: [^\n]*//' \
    go test -count=1 -run TestNeedsAreTheFrameworks ./internal/database/destination
control "a method that finds a row by its id has no need" internal/database/destination/destination.go \
    's/, "FindInto": row//' \
    go test -count=1 -run TestNeedsAreTheFrameworks ./internal/database/destination
control "a write's destination is a row's" internal/database/destination/destination.go \
    's/"DeleteReturningInto": returned/"DeleteReturningInto": row/' \
    go test -count=1 -run TestNeedsAreTheFrameworks ./internal/database/destination
control "the analyzer's words of a destination differ from the framework's" internal/database/destination/destination.go \
    's/a pointer to a slice, but/a slice pointer, but/' \
    go test -count=1 -run TestCheckIsTheFrameworks ./internal/database/destination
control "the analyzer's words of SoleInto differ from the framework's" internal/database/destination/destination.go \
    's/"Sole needs a pointer,/"Sole takes a pointer,/' \
    go test -count=1 -run TestCheckIsTheFrameworks ./internal/database/destination
control --in-place "a destination's want isn't what the framework says" testdata/database/destination/destination.go \
    's/on uint8 Value\(/on byte Value(/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
# The updates and deletes of queries, dbquery's fifth check.
control "a clause stays when a later call clears it" internal/database/write/write.go \
    's/q\.clauses&\^does\.clears/q.clauses/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a clause goes when a later call adds nothing" internal/database/write/write.go \
    's/q\.clauses&\^does\.clears \| //' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "an offset in a variable is a clause" internal/database/write/write.go \
    's/v != nil && constant\.Sign/v == nil || constant.Sign/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "an offset of 0 is a clause" internal/database/write/write.go \
    's/constant\.Sign\(v\) > 0/constant.Sign(v) >= 0/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a positive offset isn't a clause" internal/database/write/write.go \
    's/\t\t\treturn offset\n/\t\t\treturn 0\n/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "an order of no values is a clause" internal/database/write/write.go \
    's/len\(c\.Args\) < e\.least \|\| //' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a slice that may be empty adds a clause" internal/database/write/write.go \
    's/ \|\| c\.Spread\(\)//' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a method that needs no value reads a slice as empty" internal/database/write/write.go \
    's/e\.least > 0 && \(/e.least >= 0 \&\& (/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "an order's column is one of its values" internal/database/write/write.go \
    's/least: 2/least: 1/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a query that a function of the caller's makes is known" internal/database/write/write.go \
    's/!known \|\| !ok/!known \&\& !ok/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a query in a variable is read as empty" internal/database/write/write.go \
    's/!known \|\| !ok/!known || !ok \&\& false/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "db.Table starts no query" internal/database/write/write.go \
    's/q\.subquery \|\| c\.Name == "Table"/q.subquery/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "db.TableSub starts no query" internal/database/write/write.go \
    's/subquery: c\.Name == "TableSub"/subquery: false/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "the clauses of a subquery's query come first" internal/database/write/write.go \
    's/if q\.subquery \{/if q.subquery \&\& q.clauses == 0 {/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "an alias in a variable is given" internal/database/write/write.go \
    's/if q\.alias != nil \{/if true {/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a call of several results has an alias" internal/database/write/write.go \
    's/ && len\(c\.Args\) == 2//' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a call of several results has values" internal/database/write/write.go \
    's/values >= len\(c\.Args\) \|\| //' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "an update without values is refused" internal/database/write/write.go \
    's/\(values >= len\(c\.Args\) \|\| [^\n]*\) \{/values >= len(c.Args) {/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "values in a variable are taken for some" internal/database/write/write.go \
    's/return ok && slices/return !ok || slices/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a value of an interface type is taken for kept" internal/database/write/write.go \
    's/!types\.IsInterface\(t\) && //' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "an absent value is taken for kept" internal/database/write/write.go \
    's/ && !types\.Implements\(t, optional\)//' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a query in parentheses isn't read" internal/database/write/write.go \
    's/ast\.Unparen\(e\)\.\(\*ast\.CallExpr\)/e.(*ast.CallExpr)/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "values in parentheses aren't read" internal/database/write/write.go \
    's/ast\.Unparen\(e\)\.\(\*ast\.CompositeLit\)/e.(*ast.CompositeLit)/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a refused write is reported at its query" internal/database/write/write.go \
    's/ReportRangef\(c\.Selector, clausesWords/ReportRangef(n, clausesWords/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a method with a type argument has no receiver" internal/database/call/call.go \
    's/\(\*ast\.IndexExpr\); ok \{/(*ast.IndexExpr); ok \&\& false {/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "the receiver of a method expression is its type" internal/database/call/call.go \
    's/c\.Receiver, c\.Args = c\.Args\[0\], /c.Args = /' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a method that joins adds no clause" internal/database/write/write.go \
    's/"CrossJoin": \{adds: joins\}/"CrossJoin": {}/' \
    go test -count=1 -run TestEffectsAreTheFrameworks ./internal/database/write
control "a page keeps the offset before it" internal/database/write/write.go \
    's/\{adds: limit, clears: offset\}/{adds: limit}/' \
    go test -count=1 -run TestEffectsAreTheFrameworks ./internal/database/write
control "a method that may add no clause always does" internal/database/write/write.go \
    's/\{adds: groups, least: 1\}/{adds: groups}/' \
    go test -count=1 -run TestEffectsAreTheFrameworks ./internal/database/write
control "a method that keeps the query has no effect listed" internal/database/write/write.go \
    's/, "Distinct": \{\}//' \
    go test -count=1 -run TestEffectsAreTheFrameworks ./internal/database/write
control "a method that hands its query to a function is listed" internal/database/write/write.go \
    's/"On": \{\}/"On": {}, "Scope": {}/' \
    go test -count=1 -run TestEffectsAreTheFrameworks ./internal/database/write
control "a method that deletes isn't a write" internal/database/write/write.go \
    's/"DeleteReturning": none, //' \
    go test -count=1 -run TestWritesAreTheFrameworks ./internal/database/write
control "an update's destination is its values" internal/database/write/write.go \
    's/"UpdateReturningInto": 2/"UpdateReturningInto": 1/' \
    go test -count=1 -run TestWritesAreTheFrameworks ./internal/database/write
control "the analyzer's words of a refused write differ from the framework's" internal/database/write/write.go \
    's/`an update or delete can/`a write can/' \
    go test -count=1 -run TestCheckIsTheFrameworks ./internal/database/write
control "the analyzer's words of a write to a subquery differ from the framework's" internal/database/write/write.go \
    's/"the query reads the subquery/"the query reads/' \
    go test -count=1 -run TestCheckIsTheFrameworks ./internal/database/write
control "an optional value doesn't say whether it is present" internal/database/write/write.go \
    's/\n[^\n]*types\.Typ\[types\.Bool\]\),//' \
    go test -count=1 -run TestCheckIsTheFrameworks ./internal/database/write
control --in-place "a refused write's want isn't what the framework says" testdata/database/write/write.go \
    's/subquery js, so/subquery j, so/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
# The rows of db.Rows, dbquery's check of what an insert writes.
control "rows of an interface type are refused" internal/database/rows/rows.go \
    's/case \*types\.Array, \*types\.Interface:/case *types.Array:/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "an array of rows is refused" internal/database/rows/rows.go \
    's/case \*types\.Array, \*types\.Interface/case *types.Interface/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "db.Rows without a column is right" internal/database/rows/rows.go \
    's/if len\(columns\) == 0 \{/if len(columns) == 0 \&\& false {/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a pointer to a struct is no row" internal/database/rows/rows.go \
    's/row = p\.Elem\(\)/_ = p/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "rows that are maps are refused" internal/database/rows/rows.go \
    's/case \*types\.Map, \*types\.Interface/case *types.Interface/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "rows of an interface type in a slice are refused" internal/database/rows/rows.go \
    's/case \*types\.Map, \*types\.Interface/case *types.Map/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a pointer to a pointer to a row is refused" internal/database/rows/rows.go \
    's/\*types\.Interface, \*types\.Pointer:/*types.Interface:/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a struct whose columns the framework can't read is a row" internal/database/rows/rows.go \
    's/fields, ok := schema\.ColumnFields\(row\)\n\tif !ok/fields, ok := schema.ColumnFields(row)\n\tif !ok \&\& false/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a column that isn't a constant is skipped" internal/database/rows/rows.go \
    's/if !ok \{\n\t\t\treturn nil, ""\n\t\t\}\n\t\tif names/if !ok {\n\t\t\tcontinue\n\t\t}\n\t\tif names/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "each column of db.Rows is missing" internal/database/rows/rows.go \
    's/if names\[name\] \{/if names[name] \&\& false {/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a missing column has no near name" internal/database/rows/rows.go \
    's/suggest\.Nearest\(name, known\)/suggest.Nearest(name, known[:0])/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a near name is given without the words" internal/hint/hint.go \
    's/if words == "" \{/if words == "-" {/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a missing column is reported at the rows" internal/database/rows/rows.go \
    's/return column, message/return columns[0], message/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "any function named Rows is db's" internal/database/rows/rows.go \
    's/c\.Owner != call\.DB \|\| //' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "the analyzer's words of db.Rows differ from the framework's" internal/database/rows/rows.go \
    's/which has no field for/without a field for/' \
    go test -count=1 -run TestWordsAreTheFrameworks ./internal/database/rows
control --in-place "a want of db.Rows isn't what the framework says" testdata/database/rows/rows.go \
    's/given int64`/given int32`/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
# The values that no placeholder of raw SQL takes, dbquery's too.
control "more values than placeholders have no report" internal/database/bound/bound.go \
    's/len\(args\) > len\(lists\) && /false \&\& /' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a comment may hold a placeholder" internal/database/bound/bound.go \
    's/countable\(sql\) && /(true || countable(sql)) \&\& /' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a comment of two dashes is countable" internal/database/bound/bound.go \
    's/`--\|/`/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a block comment is countable" internal/database/bound/bound.go \
    's/\|\/\\\*\|#/|#/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a comment of # is countable" internal/database/bound/bound.go \
    's/\|#\|/|/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "?? is countable" internal/database/bound/bound.go \
    's/\|\\\?\\\?\|/|/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a numbered placeholder is countable" internal/database/bound/bound.go \
    's/\|\\\?\[0-9\]//' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a named parameter is countable" internal/database/bound/bound.go \
    's/\[:@\$\\\[\\\\\]`/[\$\\[\\\\]`/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a value of any type is one to a driver" internal/database/bound/bound.go \
    's/bindable\(pass\.TypesInfo, args\) \{/(true || bindable(pass.TypesInfo, args)) {/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a complex number is one to a driver" internal/database/bound/bound.go \
    's/\|types\.IsString\) != 0/|types.IsString|types.IsComplex) != 0/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "bytes are no value to a driver" internal/database/bound/bound.go \
    's/return isBytes\(t\) \|\| types\.TypeString/return types.TypeString/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a time is no value to a driver" internal/database/bound/bound.go \
    's/"time\.Time"/"time.Month"/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a Value method of any result is a Valuer's" internal/database/bound/bound.go \
    's/ &&\n\t\ttypes\.TypeString\(signature\.Results\(\)\.At\(0\)\.Type\(\), nil\) == "database\/sql\/driver\.Value"//' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "an option of pgx is a value" internal/database/bound/bound.go \
    's/ \|\| jobtype\.Method\(t, "RewriteQuery"\) != nil//' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a QueryExecMode is a value" internal/database/bound/bound.go \
    's/pgx\/v5\.QueryExecMode"/pgx\/v5.QueryMode"/' \
    go test -count=1 -run TestOptionsArePgxs ./internal/database/bound
control --in-place "a query with a surplus value that fails has no want" testdata/database/bound/surplus.go \
    's/byName, name\)\) \},/byName)) },/' \
    sh -c 'cd testdata && go test -count=1 -run TestSQLiteRunsAQueryWithAValueWithoutAPlaceholder ./oracle'
# The slices that raw SQL binds to in (?), dbquery's too.
control "raw SQL whose arguments one call gives is read" internal/database/bound/bound.go \
    's/ \|\| place >= len\(c\.Args\)//' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "values given as a slice are read" internal/database/bound/bound.go \
    's/ \|\| c\.Spread\(\)//' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "SQL with more placeholders than values is read" internal/database/bound/bound.go \
    's/if len\(args\) != len\(lists\) \{/if len(args) > len(lists) {/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a value that isn't a slice is a list" internal/database/bound/bound.go \
    's/if !ok \|\| types\.NewMethodSet/if !ok \&\& false || types.NewMethodSet/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a list is reported at the SQL" internal/database/bound/bound.go \
    's/ReportRangef\(arg, /ReportRangef(c.Args[place], /' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a slice is refused wherever it is bound" internal/database/bound/bound.go \
    's/if !lists\[i\] \|\| /if i < 0 || /' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a list of two placeholders is in (?)" internal/database/bound/bound.go \
    's/ && closes\.MatchString\(sql\[i\+1:\]\)//' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a list that starts with a value is in (?)" internal/database/bound/bound.go \
    's/opens\.MatchString\(sql\[:i\]\) && //' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "IN in capitals is no list" internal/database/bound/bound.go \
    's/\(\?i\)//' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "in (?) has no spaces in it" internal/database/bound/bound.go \
    's/\\s\*\\\(\\s\*\$/\\s*\\(\$/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a quoted question mark is a placeholder" internal/database/bound/bound.go \
    's/case quote != 0:/case false:/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "the operator ?? is two placeholders" internal/database/bound/bound.go \
    's/sql\[i\+1\] == '\''\?'\''/sql[i+1] == 0/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a slice with a method is a list" internal/database/bound/bound.go \
    's/ \|\| types\.NewMethodSet\(types\.NewPointer\(t\)\)\.Len\(\) > 0//' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "bytes are a list" internal/database/bound/bound.go \
    's/!isBytes\(t\) && isItem/isItem/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a list of what no driver binds is reported" internal/database/bound/bound.go \
    's/ && isItem\(slice\.Elem\(\)\)/ \&\& (true || isItem(slice.Elem()))/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "bytes are no item" internal/database/bound/bound.go \
    's/return isBytes\(t\) \|\| jobtype/return jobtype/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a type with a value of its own is no item" internal/database/bound/bound.go \
    's/jobtype\.Method\(t, "Value"\) != nil \|\| //' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a type with a text of its own is no item" internal/database/bound/bound.go \
    's/ \|\| jobtype\.Method\(t, "MarshalText"\) != nil//' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a method with type parameters gives a value to bind" internal/database/bound/bound.go \
    's/jobtype\.Method\(t, "Value"\)/types.NewMethodSet(t).Lookup(nil, "Value")/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a list whose type isn't known is named" internal/database/bound/bound.go \
    's/schema\.TypeWords\(format, (types\.ExprString\(ast\.Unparen\(arg\)\)), t\)/fmt.Sprintf(format, $1, schema.TypeString(t))/; s/import \(\n/import (\n\t"fmt"\n/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a function that takes raw SQL has no place" internal/database/bound/bound.go \
    's/\"Cursor\": 1,//' \
    go test -count=1 -run TestQueriesAreTheFrameworks ./internal/database/bound
control "a method that takes raw SQL has no place" internal/database/bound/bound.go \
    's/, \"OrWhereRaw\": 0, \"HavingRaw\": 0, \"OrderByRaw\": 0\},\n\}/},\n}/' \
    go test -count=1 -run TestQueriesAreTheFrameworks ./internal/database/bound
control "a call without variadic arguments hands them on" internal/framework/framework.go \
    's/if place >= len\(call\.Args\) \{/if false {/' \
    go test -count=1 -run TestQueriesAreTheFrameworks ./internal/database/bound
control --in-place "a slice that the driver refuses has no want" testdata/database/bound/bound.go \
    's/(byID, ids\)\) \},) +\/\/ want [^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestASliceIsBoundAsOneValue ./oracle'
control --in-place "a list that passes has a want" testdata/database/bound/bound.go \
    's/(byID, id\)\) \},)/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestASliceIsBoundAsOneValue ./oracle'
# The queries in the loop of a cursor, dbquery's too.
control "db.Transaction runs nothing in a transaction" internal/database/cursor/cursor.go \
    's/strings\.HasPrefix\(c\.Name, "Transaction"\)/strings.HasPrefix(c.Name, "TransactionW")/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "any package's Transaction is db's" internal/database/cursor/cursor.go \
    's/c\.Owner == call\.DB && strings/strings/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a seeder runs outside a transaction" internal/database/cursor/cursor.go \
    's/case "go\.laravel\.com\.Seeder":/case "Seeder":/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a migration runs outside a transaction" internal/database/cursor/cursor.go \
    's/case "go\.laravel\.com\/db\.Migration":/case "Migration":/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a migration with NoTransaction runs in one" internal/database/cursor/cursor.go \
    's/without == nil \|\| isFalse\(info, without\)/without == nil || true/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "NoTransaction: false takes the transaction away" internal/database/cursor/cursor.go \
    's/without == nil \|\| isFalse\(info, without\)/without == nil/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a NoTransaction that isn't a constant is false" internal/database/cursor/cursor.go \
    's/return value != nil && !constant/return value == nil || !constant/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a function given by its name isn't read" internal/database/cursor/cursor.go \
    's/if decl := r\.decls\[r\.pass\.TypesInfo\.Uses\[e\]\]; decl != nil/if decl := r.decls[nil]; decl != nil/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a function that two seeders share is read twice" internal/database/cursor/cursor.go \
    's/ \|\| r\.seen\[body\]//' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a context without a name has one to a cursor" internal/database/cursor/cursor.go \
    's/ \|\| len\(typ\.Params\.List\[0\]\.Names\) == 0//' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a function literal in a transaction is read as its own" internal/database/cursor/cursor.go \
    's/return !literal/return !literal || true/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "the loop of any cursor holds the transaction" internal/database/cursor/cursor.go \
    's/r\.functions\.Source\(in\.body, c\.Args\[0\]\) != in\.tx/false/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a loop over any iterator holds the transaction" internal/database/cursor/cursor.go \
    's/c\.Name != "Cursor" \|\| //' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "db.Cursor holds no transaction" internal/database/cursor/cursor.go \
    's/case call\.DB:\n\t\treturn true/case call.DB:\n\t\treturn false/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a query's Cursor holds no transaction" internal/database/cursor/cursor.go \
    's/case call\.Query:\n\t\treturn /case call.Query:\n\t\treturn false \&\& /' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a cursor of another connection holds the transaction" internal/database/cursor/cursor.go \
    's/case call\.Query:\n\t\treturn r\.functions\.Unbound\(c\.Receiver\)/case call.Query:\n\t\treturn true/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a model's cursor of another connection holds the transaction" internal/database/cursor/cursor.go \
    's/ && r\.functions\.Unbound\(c\.Receiver\)//' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a model's Cursor holds no transaction" internal/database/cursor/cursor.go \
    's/return m != nil && m\.Usable\(\)/return m == nil \&\& m.Usable()/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a cursor of a model that the framework panics on holds the transaction" internal/database/cursor/cursor.go \
    's/m\.Usable\(\) && //' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a cursor of a join row holds the transaction" internal/database/cursor/cursor.go \
    's/ && !m\.JoinRow//' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a loop that assigns its error is read" internal/database/cursor/cursor.go \
    's/unsure := loop\.Tok == token\.ASSIGN/unsure := false/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a query that runs after the loop is refused" internal/database/cursor/cursor.go \
    's/case \*ast\.FuncLit, \*ast\.GoStmt:/case *ast.GoStmt:/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a query in a goroutine is refused" internal/database/cursor/cursor.go \
    's/case \*ast\.FuncLit, \*ast\.GoStmt:/case *ast.FuncLit:/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a query that a defer puts off is refused" internal/database/cursor/cursor.go \
    's/case \*ast\.DeferStmt:/case *ast.BadStmt:/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a loop that uses its error in any way is read" internal/database/cursor/cursor.go \
    's/unsure = unsure \|\| r/unsure = unsure \&\& r/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "an assignment to the loop's error is a use of it" internal/database/cursor/cursor.go \
    's/for _, value := range n\.Rhs/for _, value := range append(n.Lhs, n.Rhs...)/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "an if of the loop's error hides its start" internal/database/cursor/cursor.go \
    's/ast\.Inspect\(n\.Init, visit\)/_ = n.Init/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "an if of the loop's error hides its else" internal/database/cursor/cursor.go \
    's/ast\.Inspect\(n\.Else, visit\)/_ = n.Else/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a query for the error of the cursor is refused" internal/database/cursor/cursor.go \
    's/if !r\.isFailure\(n\.Cond, failure\) \{/if true {/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "any comparison of the loop's error is with nil" internal/database/cursor/cursor.go \
    's/ \|\| !r\.pass\.TypesInfo\.Types\[c\.Y\]\.IsNil\(\)//' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "err == nil is a failure" internal/database/cursor/cursor.go \
    's/ \|\| c\.Op != token\.NEQ//' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "any value that isn't nil is a failure" internal/database/cursor/cursor.go \
    's/return ok && r\.pass\.TypesInfo\.Uses\[id\] == failure/return ok \&\& id != nil/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a loop without an error uses it" internal/database/cursor/cursor.go \
    's/ok && failure != nil && /ok \&\& /' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a use of the loop's error in a function literal isn't seen" internal/database/cursor/cursor.go \
    's/unsure = r\.uses\(n, failure\) \|\| unsure/_ = r.uses/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a use of the loop's error in a defer hides a query" internal/database/cursor/cursor.go \
    's/case \*ast\.DeferStmt:\n[^\n]*\n\t\t\treturn false\n\t\tcase \*ast\.FuncLit, \*ast\.GoStmt:/case *ast.DeferStmt, *ast.FuncLit, *ast.GoStmt:/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a nested cursor isn't refused" internal/database/cursor/cursor.go \
    's/queries = append\(queries, n\.X\)//' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "the loop of a refused cursor is read" internal/database/cursor/cursor.go \
    's/queries = append\(queries, n\.X\)\n\n\t\t\t\treturn false/queries = append(queries, n.X)/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a query on another connection is refused" internal/database/cursor/cursor.go \
    's/if given\.Joins && r/if r/' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "a query with any context is refused" internal/database/cursor/cursor.go \
    's/ && r\.functions\.Source\(in\.body, given\.Arg\) == in\.tx//' \
    go test -count=1 -run TestAnalyzer ./dbquery
control "the analyzer's words of a cursor differ from the framework's" internal/database/cursor/cursor.go \
    's/until its loop ends:/until the loop ends:/' \
    go test -count=1 -run TestWordsAreTheFrameworks ./internal/database/cursor
control --in-place "a query that the cursor refuses has no want" testdata/database/cursor/cursor.go \
    's/(rename\(tx, m\.ID\); err != nil \{) \/\/ want [^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAQueryInTheLoopOfACursorIsRefused ./oracle'
control --in-place "a query that the cursor lets pass has a want" testdata/database/cursor/cursor.go \
    's/(return rename\(tx, 2\))/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestAQueryInTheLoopOfACursorIsRefused ./oracle'
control --in-place "a cursor's want isn't what the framework says" testdata/database/cursor/cursor.go \
    's/with Select or Get first when/with Get first when/' \
    sh -c 'cd testdata && go test -count=1 -run TestAQueryInTheLoopOfACursorIsRefused ./oracle'
# The defaults of columns, the dbmigrate analyzer's check.
control "any method of a column is given a default" internal/database/defaults/defaults.go \
    's/c\.Name != "Default"/false/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a default of an interface type is refused" internal/database/defaults/defaults.go \
    's/!types\.IsInterface\(t\) && !literal/!literal/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a default that %T prints in a way of its own is named" internal/database/defaults/defaults.go \
    's/ && schema\.TypeSpellable\(t\)//' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a nil default is refused" internal/database/defaults/defaults.go \
    's/types\.UntypedNil, //' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a type defined as a string is a default" internal/database/defaults/defaults.go \
    's/types\.Unalias\(t\)\.\(\*types\.Basic\)/t.Underlying().(*types.Basic)/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a db.Expr is refused as a default" internal/database/defaults/defaults.go \
    's/case isExpr\(t\):/case false:/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "any type of db is a db.Expr" internal/database/defaults/defaults.go \
    's/n\.Obj\(\)\.Name\(\) == "Expr" && //' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "any type named Expr is a db.Expr" internal/database/defaults/defaults.go \
    's/ && n\.Obj\(\)\.Pkg\(\)\.Path\(\) == call\.DB//' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a db.Raw without arguments has some" internal/database/defaults/defaults.go \
    's/len\(c\.Args\) < 2/len(c.Args) < 1/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a slice of arguments that may be empty has some" internal/database/defaults/defaults.go \
    's/c\.Spread\(\) \|\| //' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "an argument of an interface type is kept" internal/database/defaults/defaults.go \
    's/types\.IsInterface\(t\) \|\| isExpr/isExpr/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a db.Expr among the arguments is kept" internal/database/defaults/defaults.go \
    's/ \|\| isExpr\(t\)//' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "any function of db keeps its arguments" internal/database/defaults/defaults.go \
    's/ \|\| c\.Name != "Raw"//' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "any function named Raw is db.Raw" internal/database/defaults/defaults.go \
    's/c\.Owner != call\.DB \|\| //' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a db.Raw in parentheses isn't read" internal/database/defaults/defaults.go \
    's/ast\.Unparen\(value\)\.\(/value.(/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a column in parentheses isn't read" internal/database/call/call.go \
    's/ast\.Unparen\(e\)\.\(/e.(/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a modifier hides the column before it" internal/database/call/call.go \
    's/return ColumnOf\(info, c\.Receiver\)/return Call{}, "", false/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a function of the caller's adds the column it is given" internal/database/call/call.go \
    's/c\.Owner != Blueprint \|\| //' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a column that some databases refuse is checked" internal/database/call/call.go \
    's/ \|\| dialectal\[c\.Name\]//' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a column without a name is read" internal/database/call/call.go \
    's/ \|\| len\(c\.Args\) == 0//' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a column's name in a variable is given" internal/database/call/call.go \
    's/if value == nil \{/if false {/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a refused default is reported at its column" internal/database/defaults/defaults.go \
    's/ReportRangef\(value, typeFormat/ReportRangef(n, typeFormat/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a default with arguments is reported at its column" internal/database/defaults/defaults.go \
    's/ReportRangef\(value, argsFormat/ReportRangef(n, argsFormat/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a method that reads the dialect isn't known" internal/database/call/call.go \
    's/, "Vector": true//' \
    go test -count=1 -run TestColumnsAreTheFrameworks ./internal/database/call
control "a type that Default writes isn't known" internal/database/defaults/defaults.go \
    's/types\.Int8, //' \
    go test -count=1 -run TestCheckIsTheFrameworks ./internal/database/defaults
control "the analyzer's words of a refused default differ from the framework's" internal/database/defaults/defaults.go \
    's/: use a string, a number/: use a string, number/' \
    go test -count=1 -run TestCheckIsTheFrameworks ./internal/database/defaults
control "the analyzer's words of a default with arguments differ from the framework's" internal/database/defaults/defaults.go \
    's/: write its values/: put its values/' \
    go test -count=1 -run TestCheckIsTheFrameworks ./internal/database/defaults
control --in-place "a default's want isn't what the framework says" testdata/database/defaults/defaults.go \
    's/is a uintptr:/is a uint:/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
# The list of migrations, the dbmigrate analyzer's second check.
control "a list of any name is the application's" internal/database/migrations/migrations.go \
    's/v\.Name\(\) == "All" && //' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "an All of any type is a list of migrations" internal/database/migrations/migrations.go \
    's/nil\) == "\[\]"\+call\.DB/nil) != "x"+call.DB/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a list of the package's tests is the application's" internal/database/migrations/migrations.go \
    's/ && !test\(fileAt\(pass, v\.Pos\(\)\)\)//' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a list with an index is read" internal/database/migrations/migrations.go \
    's/ \|\| slices\.ContainsFunc\(list\.Elts, keyed\)//' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a list that init completes is read as it is written" internal/database/migrations/migrations.go \
    's/if changed \{/if changed \&\& false {/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a list with an unknown name leaves files out" internal/database/migrations/migrations.go \
    's/!known \|\| /!known \&\& false || /' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "an entry in a variable has a known name" internal/database/migrations/migrations.go \
    's/(!ok \{\n\t+)known = false/$1known = true/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a name in a variable is known" internal/database/migrations/migrations.go \
    's/(value == nil \{\n\t+)known = false/$1known = true/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "an entry that leaves Name out has an unknown name" internal/database/migrations/migrations.go \
    's/value := constant\.MakeString\(""\)/var value constant.Value/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "an entry that leaves Run out has a function" internal/database/migrations/migrations.go \
    's/run != nil && !pass/!pass/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a nil Run is a function" internal/database/migrations/migrations.go \
    's/ && !pass\.TypesInfo\.Types\[run\]\.IsNil\(\)//' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "an entry without a name or a function has no function first" internal/database/migrations/migrations.go \
    's/case name == "":/case name == "" && runs:/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a refused entry takes its name" internal/database/migrations/migrations.go \
    's/names\[name\] \|\| runs/true/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a refused entry frees its name" internal/database/migrations/migrations.go \
    's/names\[name\] \|\| runs/runs/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "Run is the first field of an entry without keys" internal/database/migrations/migrations.go \
    's/!ok && i == place/!ok && i == 0/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "the first field of an entry is any field" internal/database/migrations/migrations.go \
    's/ && kv\.Key\.\(\*ast\.Ident\)\.Name == name//' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "an entry without a name is reported at its list" internal/database/migrations/migrations.go \
    's/ReportRangef\(entry, nameless/ReportRangef(list, nameless/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "an entry without a function is reported at its list" internal/database/migrations/migrations.go \
    's/ReportRangef\(entry, runless/ReportRangef(list, runless/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "an entry with a taken name is reported at its list" internal/database/migrations/migrations.go \
    's/ReportRangef\(entry, repeated/ReportRangef(list, repeated/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a file that another build uses is left out" internal/database/migrations/migrations.go \
    's/ \|\| slices\.ContainsFunc\(pass\.IgnoredFiles, .*\) \{/ {/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a test that another build holds may run a migration" internal/database/migrations/migrations.go \
    's/return !test\(name\) \}/return true }/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "any function of a file is a migration" internal/database/migrations/migrations.go \
    's/types\.Identical\(fn\.Type\(\), run\)/fn != nil \&\& run != nil/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a file of helpers holds a migration" internal/database/migrations/migrations.go \
    's/len\(holds\[at\]\) == 0 \|\| //' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "no other package uses an exported migration" internal/database/migrations/migrations.go \
    's/if obj\.Exported\(\) \{/if false {/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "no other package calls an exported method" internal/database/migrations/migrations.go \
    's/fn\.Name\.IsExported\(\)/false/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a file whose name is in the list is left out of it" internal/database/migrations/migrations.go \
    's/listed \|\| len\(holds/listed \&\& false || len(holds/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a migration that runs under another name is left out" internal/database/migrations/migrations.go \
    's/used\[at\] \|\| test/test/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a test file is a migration" internal/database/migrations/migrations.go \
    's/ \|\| test\(at\) \{/ {/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a file of any directory is a migration" internal/database/migrations/migrations.go \
    's/strings\.HasSuffix\(dir, "\/"\+directory\+"\/"\)/dir != ""/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a file of any name is a migration" internal/database/migrations/migrations.go \
    's/ && file\.MatchString\(base\)//' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a file that isn't in the list is reported at its imports" internal/database/migrations/migrations.go \
    's/ReportRangef\(f\.Name, /ReportRangef(f.Decls[0], /' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a test that calls a migration runs it" internal/database/migrations/migrations.go \
    's/if test\(own\) \{/if false {/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a file that uses itself is used" internal/database/migrations/migrations.go \
    's/_, function := obj\.\(\*types\.Func\)/function := true/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a function that init uses is unused" internal/database/migrations/migrations.go \
    's/fn\.Name\.Name == "init"/fn == nil/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a method named init runs at the start" internal/database/migrations/migrations.go \
    's/fn\.Recv == nil && //' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a function that a variable's value calls is unused" internal/database/migrations/migrations.go \
    's/starts := !ok \|\|/starts := ok \&\&/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a function that another file uses is unused" internal/database/migrations/migrations.go \
    's/at != own \|\| //' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "the analyzer's words of an entry without a name differ from the framework's" internal/database/migrations/migrations.go \
    's/a migration has no name/the migration has no name/' \
    go test -count=1 -run TestEntriesAreTheFrameworks ./internal/database/migrations
control "the analyzer's words of an entry without a function differ from the framework's" internal/database/migrations/migrations.go \
    's/has no Run function"/has no Run"/' \
    go test -count=1 -run TestEntriesAreTheFrameworks ./internal/database/migrations
control "the analyzer's words of a taken name differ from the framework's" internal/database/migrations/migrations.go \
    's/two migrations are named/two migrations have the name/' \
    go test -count=1 -run TestEntriesAreTheFrameworks ./internal/database/migrations
control "the places of Name and Run aren't the framework's" internal/database/migrations/migrations.go \
    's/nameField = iota\n\trunField/runField = iota\n\tnameField/' \
    go test -count=1 -run TestEntriesAreTheFrameworks ./internal/database/migrations
control "the analyzer's words of a file that isn't in the list differ from the framework's" internal/database/migrations/migrations.go \
    's/isn'\''t in `All`, so/isn'\''t in All, so/' \
    go test -count=1 -run TestFilesAreTheFrameworks ./internal/database/migrations
control "the names of migration files aren't the framework's" internal/database/migrations/migrations.go \
    's/_\\d\{6\}_/_\\d{4}_/' \
    go test -count=1 -run TestFilesAreTheFrameworks ./internal/database/migrations
control "the directory of migrations isn't the framework's" internal/database/migrations/migrations.go \
    's/= "database\/migrations"/= "migrations"/' \
    go test -count=1 -run TestFilesAreTheFrameworks ./internal/database/migrations
control --in-place "a refused migration's want isn't what the framework says" testdata/database/migration/refused/refused.go \
    's/create_likes_table` has no Run function/create_likes_table` has no function/' \
    sh -c 'cd testdata && go test -count=1 -run TestMigratorRefusesExactlyTheEntriesReported ./oracle'
control --in-place "a file of migrations has a want and the framework says nothing" testdata/database/migration/app/database/migrations/2026_11_10_120000_create_users_table.go \
    's/package migrations/package migrations \/\/ want "x"/' \
    sh -c 'cd testdata && go test -count=1 -run TestStatusWarnsOfTheFilesReported ./oracle'
control --in-place "a file that the framework warns of has no want" testdata/database/migration/app/database/migrations/2026_11_11_080000_create_tags_table.go \
    's/ \/\/ want .*//' \
    sh -c 'cd testdata && go test -count=1 -run TestStatusWarnsOfTheFilesReported ./oracle'
control "the words of migrate:status need a row in SITES.md" internal/sites/sites_test.go \
    's/(var silent = .*)"migrations", /$1/' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
# The calls of a blueprint, the dbmigrate analyzer's third check.
control "an Enum with values has none" internal/database/blueprint/blueprint.go \
    's/len\(c\.Args\) == 1:/len(c.Args) >= 1:/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "any method named Enum is the blueprint's" internal/database/blueprint/blueprint.go \
    's/c\.Owner == call\.Blueprint && c\.Name == "Enum"/c.Name == "Enum"/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "any method of a blueprint with one argument is Enum" internal/database/blueprint/blueprint.go \
    's/ && c\.Name == "Enum"//' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "an Enum's name in a variable is given" internal/database/blueprint/blueprint.go \
    's/c\.Args\[0\]\); ok \{\n\t+pass/c.Args[0]); ok || true {\npass/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a Binary column can't be Fixed" internal/database/blueprint/blueprint.go \
    's/add\.Name != "Binary"/add.Name != ""/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "any method of a column is Fixed" internal/database/blueprint/blueprint.go \
    's/case c\.Name == "Fixed":/case c.Owner == call.Column:/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a Fixed is reported at its column" internal/database/blueprint/blueprint.go \
    's/ReportRangef\(c\.Selector, ("%s", hint)/ReportRangef(n, $1/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "any function named Create defines a table" internal/database/blueprint/blueprint.go \
    's/\(c\.Owner == call\.Schema \|\| c\.Owner == call\.SchemaBuilder\) && //' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "db's schema builder defines no table" internal/database/blueprint/blueprint.go \
    's/c\.Owner == call\.SchemaBuilder/false/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "package schema defines no table" internal/database/blueprint/blueprint.go \
    's/c\.Owner == call\.Schema \|\|/false ||/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "every function of the schema takes a function" internal/database/blueprint/blueprint.go \
    's/ && len\(c\.Args\) == 3:/:/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a function in parentheses defines no table" internal/database/blueprint/blueprint.go \
    's/ast\.Unparen\(define\)\.\(/define.(/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a blueprint that the function replaces is its own" internal/database/blueprint/blueprint.go \
    's/(lit\.Body, d\.blueprint\)) \{/$1 \&\& false {/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a closure in a definition runs once" internal/database/blueprint/blueprint.go \
    's/(case \*ast\.FuncLit:\n\t+return) false/$1 true/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "the function of After is a closure like others" internal/database/blueprint/blueprint.go \
    's/case c\.Name == "After" && len/case false \&\& len/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "one call gives After two arguments" internal/database/blueprint/blueprint.go \
    's/"After" && len\(c\.Args\) == 2/"After"/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "any blueprint is the function's own" internal/database/blueprint/blueprint.go \
    's/ok && d\.pass\.TypesInfo\.Uses\[id\] == d\.blueprint/ok \&\& id != nil/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a blueprint in parentheses isn't read" internal/database/blueprint/blueprint.go \
    's/ast\.Unparen\(c\.Receiver\)\.\(/c.Receiver.(/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a column can't change in Alter" internal/database/blueprint/blueprint.go \
    's/creating: c\.Name == "Create"/creating: true/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "any method of a new table's column changes it" internal/database/blueprint/blueprint.go \
    's/c\.Name == "Change" && d\.creating/d.creating/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a column of another blueprint changes in Create" internal/database/blueprint/blueprint.go \
    's/ok && d\.owns\(add\)/ok \&\& add.Name != ""/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "an index with columns has none" internal/database/blueprint/blueprint.go \
    's/indexes\[c\.Name\] && len\(c\.Args\) == 0/indexes[c.Name]/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "any method without arguments adds an index" internal/database/blueprint/blueprint.go \
    's/indexes\[c\.Name\] && len/len/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "the name of an index's table is given from a variable" internal/database/blueprint/blueprint.go \
    's/d\.table\); ok \{/d.table); ok || true {/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a foreign key that is kept is dropped" internal/database/blueprint/blueprint.go \
    's/(case \*ast\.CallExpr:\n)/$1if add, name, ok := d.unreferenced(n); ok {\nd.pass.ReportRangef(add.Selector, foreignFormat, name)\n}\n/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a foreign key in parentheses isn't read" internal/database/blueprint/blueprint.go \
    's/ast\.Unparen\(e\)\.\(/e.(/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a foreign key that references a table has none" internal/database/blueprint/blueprint.go \
    's/case c\.Name == "References":/case false:/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a foreign key keeps its conventional name" internal/database/blueprint/blueprint.go \
    's/if ok && c\.Name == "Name" \{/if false {/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "any method of a foreign key names it" internal/database/blueprint/blueprint.go \
    's/if ok && c\.Name == "Name" \{/if ok {/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a foreign key that isn't read takes a name" internal/database/blueprint/blueprint.go \
    's/if ok && c\.Name == "Name" \{/if c.Name == "Name" {/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a foreign key's table has a name in a variable" internal/database/blueprint/blueprint.go \
    's/(d\.table\)\n\tif )!ok/$1false \&\& !ok/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a foreign key's column has a name in a variable" internal/database/blueprint/blueprint.go \
    's/column\); !ok \{/column); false {/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a foreign key's name keeps its capitals" internal/database/blueprint/blueprint.go \
    's/strings\.ToLower\((table.*"_foreign")\)/$1/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a foreign key's name keeps its dots" internal/database/blueprint/blueprint.go \
    's/, "\.", "_"\)/)/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a foreign key's name keeps its hyphens" internal/database/blueprint/blueprint.go \
    's/NewReplacer\("-", "_", /NewReplacer(/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "the analyzer's words of an Enum without values differ from the framework's" internal/database/blueprint/blueprint.go \
    's/at least one value"/at least a value"/' \
    go test -count=1 -run TestCallsAreTheFrameworks ./internal/database/blueprint
control "the analyzer's words of a Fixed column differ from the framework's" internal/database/blueprint/blueprint.go \
    's/Fixed is for Binary/Fixed is only for Binary/' \
    go test -count=1 -run TestCallsAreTheFrameworks ./internal/database/blueprint
control "the analyzer's words of a Change in Create differ from the framework's" internal/database/blueprint/blueprint.go \
    's/which makes a new table: use Alter"/which makes a table: use Alter"/' \
    go test -count=1 -run TestCallsAreTheFrameworks ./internal/database/blueprint
control "the analyzer's words of an index without columns differ from the framework's" internal/database/blueprint/blueprint.go \
    's/at least one column"/at least a column"/' \
    go test -count=1 -run TestCallsAreTheFrameworks ./internal/database/blueprint
control "the analyzer's words of a foreign key without a table differ from the framework's" internal/database/blueprint/blueprint.go \
    's/: call References or Constrained"/: call References"/' \
    go test -count=1 -run TestCallsAreTheFrameworks ./internal/database/blueprint
control "a full-text index fails in one way on every database" internal/database/blueprint/blueprint.go \
    's/"Index": true\}/"Index": true, "FullText": true}/' \
    go test -count=1 -run TestIndexesAreTheFrameworks ./internal/database/blueprint
control --in-place "a blueprint's want isn't what the framework says" testdata/database/blueprint/blueprint.go \
    's/`users_team_id_foreign`/`users_team_foreign`/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
# What passes on SQLite and fails in production, and the seeders that never run, of the
# dbmigrate analyzer.
control "a column has no place in Alter" internal/database/blueprint/blueprint.go \
    's/case d\.creating && \(c\.Name == "First"/case (c.Name == "First"/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "one call gives a column and its place" internal/database/blueprint/blueprint.go \
    's/"After" && len\(c\.Args\) == 1 && /"After" \&\& /' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a column of another blueprint has a place in Create" internal/database/blueprint/blueprint.go \
    's/c\.Receiver\); d\.owns\(add\) \{/c.Receiver); add.Name != "" {/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "columns have no place in Alter" internal/database/blueprint/blueprint.go \
    's/if d\.creating && d\.names/if d.names/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "an After without columns places some" internal/database/blueprint/blueprint.go \
    's/ && d\.adds\(c\.Args\[1\]\)//' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "an empty name is a place" internal/database/blueprint/blueprint.go \
    's/ok && name != ""/ok \&\& name != "x"/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a place in a variable is known" internal/database/blueprint/blueprint.go \
    's/name, ok := (call\.Text\(d\.pass\.TypesInfo, e\))\n\n\treturn ok && name != ""/name, ok := $1\n\n\treturn !ok || name != ""/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a function of After in parentheses adds nothing" internal/database/blueprint/blueprint.go \
    's/(adds\(define ast\.Expr\) bool \{\n\tlit, ok := )ast\.Unparen\(define\)/$1define/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a function given to After by its name is read" internal/database/blueprint/blueprint.go \
    's/(\tif !ok)( \{\n\t\treturn false\n\t\}\n\town)/$1 \&\& false$2/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a statement of any kind adds a column" internal/database/blueprint/blueprint.go \
    's/(if !ok)( \{\n\t\t\treturn false\n\t\t\}\n\t\tc, ok := call\.Start)/$1 \&\& false$2/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "any call in After adds a column" internal/database/blueprint/blueprint.go \
    's/return ok && c\.Adds\(\)/return (ok || true) \&\& c.Adds()/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "any method of a blueprint adds a column" internal/database/blueprint/blueprint.go \
    's/ok && c\.Adds\(\) &&/ok \&\&/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a column of any blueprint is added in After" internal/database/blueprint/blueprint.go \
    's/ && own\.owns\(c\)/ \&\& own.pass != nil/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a method without a result adds a column" internal/database/call/call.go \
    's/results\.Len\(\) == 1 && //' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "what is chained to a column has no start" internal/database/call/call.go \
    's/return Start\(info, c\.Receiver\)/return Call{}, false/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a column is told to move without its place" internal/database/blueprint/blueprint.go \
    's/, and add the column where it belongs among the others"\)/")/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a list that gets NoTransaction later is read" internal/database/online/online.go \
    's/if set \{/if set \&\& false {/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a function in parentheses is no migration" internal/database/online/online.go \
    's/= ast\.Unparen\(kv\.Value\)/= kv.Value/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a migration with NoTransaction has a transaction" internal/database/online/online.go \
    's/value == nil \|\| constant\.BoolVal\(value\)/value == nil || constant.BoolVal(value) \&\& false/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a NoTransaction in a variable is known" internal/database/online/online.go \
    's/value == nil \|\| constant\.BoolVal\(value\)/value != nil \&\& constant.BoolVal(value)/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a migration's function that is given is declared" internal/database/online/online.go \
    's/; decl != nil \{/; decl != nil || true {/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a migration that leaves its context out has one" internal/database/online/online.go \
    's/len\(names\) == 0 \|\| //' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a function that two migrations share is read twice" internal/database/online/online.go \
    's/r\.seen\[body\] \|\| //' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a function that asks for the database is read" internal/database/online/online.go \
    's/found = found \|\| fn\.Name\(\) == "Dialect" \|\| /found = found || /' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a function that asks for a transaction is read" internal/database/online/online.go \
    's/ \|\| fn\.Name\(\) == "InTransaction"//' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a field called Dialect asks for the database" internal/database/online/online.go \
    's/if fn, ok := r\.pass\.TypesInfo\.Uses\[n\]\.\(\*types\.Func\); ok && fn\.Pkg\(\) != nil && fn\.Pkg\(\)\.Path\(\) == call\.DB \{/if fn := r.pass.TypesInfo.Uses[n]; fn != nil {/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a function of the application tells nothing of the database" internal/database/online/online.go \
    's/found = found \|\| r\.tells\(n\)/_ = r.tells/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a function that gives an error tells of the database" internal/database/online/online.go \
    's/ \|\| sig\.Results\(\)\.At\(0\)\.Type\(\)\.String\(\) == "error"//' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "any function tells of the database" internal/database/online/online.go \
    's/return t == "context\.Context" \|\| /return t != "" || /' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a function that is given a connection tells nothing" internal/database/online/online.go \
    's/ \|\| t == "\*"\+call\.DB\+"\.DB"//' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a function of the framework tells of the database" internal/database/online/online.go \
    's/if strings\.HasPrefix\(call\.Of/if false \&\& strings.HasPrefix(call.Of/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a context that a migration replaces is its transaction's" internal/database/online/online.go \
    's/body, tx\) \{/body, tx) \&\& false {/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a closure in a migration runs in its transaction" internal/database/online/online.go \
    's/(or never\.\n\t+return) false/$1 true/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "the schema builder has the migration's transaction" internal/database/online/online.go \
    's/c\.Owner != call\.Schema \|\| //' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "every function of the schema defines a table" internal/database/online/online.go \
    's/len\(c\.Args\) != 3 \|\| //' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "another connection has the migration's transaction" internal/database/online/online.go \
    's/ \|\| !r\.is\(c\.Args\[0\], tx\)//' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a function that defines a table elsewhere is read" internal/database/online/online.go \
    's/if !ok \{(\n\t+return true\n\t+\}\n\t+fix)/if !ok \&\& false {$1/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "an index of a new table needs Online" internal/database/online/online.go \
    's/case c\.Name == "Create":/case c.Name == "":/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a migration that does more loses its transaction" internal/database/online/online.go \
    's/r\.only\(body, n\) && //' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a table that changes in more ways loses its transaction" internal/database/online/online.go \
    's/ && r\.one\(define\):/:/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a result in parentheses is another one" internal/database/online/online.go \
    's/return ast\.Unparen\(e\) == alter/return e == alter/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "any if of a migration checks its table" internal/database/online/online.go \
    's/!is\(set\.Rhs\[0\]\)/set == nil/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "an if without a call checks a table" internal/database/online/online.go \
    's/if !ok \|\| !is\(set/if !is(set/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "what runs in an else keeps its transaction" internal/database/online/online.go \
    's/ \|\| first\.Else != nil//' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "what runs after a check keeps its transaction" internal/database/online/online.go \
    's/return ok && len\(last\.Results\) == 1 && null\(last\.Results\[0\]\)/return last == nil || len(last.Results) == 1 \&\& null(last.Results[0])/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "what runs when an index is built keeps its transaction" internal/database/online/online.go \
    's/cond\.Op != token\.NEQ/cond.Op == token.ILLEGAL/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a migration returns nil whatever it returns" internal/database/online/online.go \
    's/ && null\(last\.Results\[0\]\)//' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a return without a value returns nil" internal/database/online/online.go \
    's/len\(last\.Results\) == 1 && //' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "two statements build one index" internal/database/online/online.go \
    's/if len\(define\.Body\.List\) != 1 \{/if len(define.Body.List) == 0 {/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a loop builds one index" internal/database/online/online.go \
    's/(define\.Body\.List\[0\]\.\(\*ast\.ExprStmt\)\n\tif !ok \{\n\t\treturn) false/$1 true/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a call that is given two indexes builds one" internal/database/online/online.go \
    's/(call\.Start\(r\.pass\.TypesInfo, stmt\.X\)\n\n\treturn) ok/$1 ok || true/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "any method called Seeders registers seeders" internal/database/seeders/seeders.go \
    's/c\.Owner != registrar \|\| //' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a package registers its seeders with any method" internal/database/seeders/seeders.go \
    's/"\(\*go\.laravel\.com\.Registrar\)"/"(*go.laravel.com.App)"/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a list given to Seeders is a seeder" internal/database/seeders/seeders.go \
    's/case c\.Spread\(\):/case c.Spread() \&\& false:/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "an index of a blueprint that the function replaces is built" internal/database/online/online.go \
    's/define\.Body, blueprint\) \{/define.Body, blueprint) \&\& false {/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a closure in a table's function builds an index" internal/database/online/online.go \
    's/(\*ast\.FuncLit\); ok \{\n\t+return) false/$1 true/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "any index is built online" internal/database/online/online.go \
    's/if c\.Name != "Online" \{/if c.Name == "" {/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a primary key is built online" internal/database/online/online.go \
    's/add\.Name != "Primary" && //' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "an index of another blueprint is built online" internal/database/online/online.go \
    's/ && r\.is\(add\.Receiver, blueprint\)/ \&\& add.Name != ""/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a list that the package chooses from is a list of seeders" internal/database/seeders/seeders.go \
    's/if !used\[set\.Lhs\[0\]\] \{/if set.Lhs[0] != nil || used[nil] {/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a test that reads a list uses it" internal/database/seeders/seeders.go \
    's/if !strings\.HasSuffix\((.*?), "_test\.go"\) \{/if strings.HasSuffix($1, ".go") {/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "an application has no seeders" internal/database/seeders/seeders.go \
    's/id\.Name == "Seeders"/id.Name == "Seeder"/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a list of seeders in parentheses isn't read" internal/database/seeders/seeders.go \
    's/ast\.Unparen\(e\)\.\(\*ast\.CompositeLit\)/e.(*ast.CompositeLit)/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "any list of names is of seeders" internal/database/seeders/seeders.go \
    's/!= "\[\]go\.laravel\.com\.Seeder"/== ""/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "an entry without a function is a seeder" internal/database/seeders/seeders.go \
    's/if run == nil \{/if run == nil \&\& name == "" {/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "two functions are one" internal/database/seeders/seeders.go \
    's/fn != nil && fn == function\(pass, earlier\)/fn != nil/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "two functions without a name are one" internal/database/seeders/seeders.go \
    's/fn != nil && fn ==/fn ==/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "one method of two values is one function" internal/database/seeders/seeders.go \
    's/!ok \|\| fn\.Signature\(\)\.Recv\(\) != nil/!ok/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a function of another package has no name" internal/database/seeders/seeders.go \
    's/e = sel\.Sel/e = sel.X/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a seeder's name in a variable is known" internal/database/seeders/seeders.go \
    's/if !named \{/if !named \&\& name != "" {/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a seeder without keys has them" internal/database/seeders/seeders.go \
    's/if !ok \{\n\t\t\treturn "", nil/if !ok \&\& len(lit.Elts) == 0 {\n\t\t\treturn "", nil/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control "a seeder is reported at its list" internal/database/seeders/seeders.go \
    's/ReportRangef\(entry,/ReportRangef(elts[0],/' \
    go test -count=1 -run TestAnalyzer ./dbmigrate
control --in-place "a column's place in a new table has no want" testdata/database/placed/placed.go \
    's/(t\.Text\("a"\)\.After\("id"\) \}\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAPlaceInANewTableIsInItsSQL ./oracle'
control --in-place "an index built online in a transaction has no want" testdata/database/online/online.go \
    's/(t\.Index\("body"\)\.Online\(\) \}\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAnIndexBuiltOnlineIsInATransaction ./oracle'
control --in-place "a seeder that never runs has no want" testdata/database/seeded/seeded.go \
    's/(\{Name: "users", Run: teams\},) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestASeederWithTheNameOfAnotherNeverRuns ./oracle'
# The queries outside their transaction, the dbtransaction analyzer.
control "the analyzer of transactions reports nothing" dbtransaction/dbtransaction.go \
    's/Run:        bypass\.Run,/Run:        func(*analysis.Pass) (any, error) { return nil, nil },/' \
    go test -count=1 -run TestAnalyzer ./dbtransaction
control --in-place "a query outside its transaction has no want" testdata/database/transaction/transaction.go \
    's/(return query\(ctx\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAQueryWithAnOuterContextRunsOutside ./oracle'
control --in-place "a query inside its transaction has a want" testdata/database/transaction/transaction.go \
    's/(return query\(tx\))\n/$1 \/\/ want `x`\n/' \
    sh -c 'cd testdata && go test -count=1 -run TestAQueryWithAnOuterContextRunsOutside ./oracle'
control --in-place "a request with the outer context has no want" testdata/database/transaction/transaction.go \
    's/(\tr := r\.WithContext\()ctx\)/$1r)/' \
    sh -c 'cd testdata && go test -count=1 -run TestAQueryWithAnOuterContextRunsOutside ./oracle'
control --in-place "a missed query runs inside its transaction" testdata/database/transaction/transaction.go \
    's/query\(made\)/query(made.WithContext(ctx))/' \
    sh -c 'cd testdata && go test -count=1 -run TestAQueryWithAnOuterContextRunsOutside ./oracle'
control "the words of txbypass need a row in SITES.md" internal/sites/sites_test.go \
    's/(var silent = .*)"transaction", /$1/' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
# Handlers that read a parameter that none of their routes has.
control "a handler isn't read with its route" internal/route/table/table.go \
    's/if r\.Handler != nil \{/if r.Handler != nil \&\& false {/' \
    go test -count=1 ./routetable
control "the handlers of a Resource aren't read" internal/route/table/table.go \
    's/\t\t\t\tw\.resource\(call\)\n//' \
    go test -count=1 ./routetable
control "a Resource's parameter keeps its hyphens" internal/route/table/table.go \
    's/(str\.Singular\(name\), "-"), "_"\)/$1, "-")/' \
    go test -count=1 ./routetable
control "a Resource always names its parameter after itself" internal/route/table/table.go \
    's/if e := given\["Parameter"\]; e != nil \{/if e := given["Parameter"]; e != nil \&\& false {/' \
    go test -count=1 ./routetable
control "a Resource's parameter in a variable has its default name" internal/route/table/table.go \
    's/(parameter, ok = registration\.Text\(w\.info, e\)); !ok \{/$1; !ok \&\& false {/' \
    go test -count=1 ./routetable
control "an action of a Resource has another path" internal/route/table/table.go \
    's/(http\.MethodPatch\}, )"\/\*"\}/$1""}/' \
    go test -count=1 -run TestActionsAreTheFrameworks ./internal/route/table
control "the functions that are given a router aren't read" internal/route/table/table.go \
    's/\t\t\t\tw\.pass\(call\)\n//' \
    go test -count=1 ./routetable
control "the function that Group is given isn't read" internal/route/table/table.go \
    's/; name == "Group" \{\n\t\tif fn/; name == "group" {\n\t\tif fn/' \
    go test -count=1 ./routetable
control "a router that starts in a literal is lost around it" internal/route/table/table.go \
    's/; !ok \|\| w\.info\.Defs\[id\] == nil \{/; !ok || id != nil {/' \
    go test -count=1 ./routetable
control "what only a test imports routes a handler" internal/route/handler/handler.go \
    's/whole\.Facts\(pass\)/append(whole.Facts(pass)[:0], pass.AllPackageFacts()...)/' \
    go test -count=1 ./routetable
control "a handler that a middleware gives a parameter has none" internal/route/handler/handler.go \
    's/if pass\.ResultOf\[pathvalue\.Analyzer\]\.\(bool\) \|\| /if /' \
    go test -count=1 ./routetable
control "a package that imports the framework through another has no handlers" internal/route/pathvalue/pathvalue.go \
    's/return ofFramework\(p\) \|\| slices\.ContainsFunc\(p\.Imports\(\), reaches\)/return slices.ContainsFunc(p.Imports(), ofFramework)/' \
    go test -count=1 ./routetable
control "a package without the framework passes on no handlers" internal/route/handler/handler.go \
    's/\tif pathvalue\.Reaches\(pass\.Pkg\) \{/\tif !pathvalue.Reaches(pass.Pkg) {\n\t\treturn nil\n\t}\n\t{/' \
    go test -count=1 -run TestFactPassesThroughAPackageWithoutTheFramework ./internal/route/handler
control "a package has only its own handlers" internal/route/handler/handler.go \
    's/p := packages\[path\]\n/p := packages[path]\n\t\tif path != own.Path {\n\t\t\tcontinue\n\t\t}\n/' \
    go test -count=1 -run TestFactHasTheHandlersOfIndirectImports ./internal/route/handler
control "a function that the program uses elsewhere has only the routers it is seen to get" internal/route/handler/handler.go \
    's/if (p\.loose\[slot\[[^\n]*\]\]) \{/if $1 \&\& false {/' \
    go test -count=1 ./routetable
control "a handler that the program uses elsewhere has only the routes it is seen to have" internal/route/handler/handler.go \
    's/if p\.loose\[handler\] \{/if p.loose[handler] \&\& false {/' \
    go test -count=1 ./routetable
control "the prefix of a function's router is left out" internal/route/handler/handler.go \
    's/uri\.Joined\(up\.path, m\.Path\)/m.Path/' \
    go test -count=1 ./routetable
control "the domain of a function's router is left out" internal/route/handler/handler.go \
    's/cmp\.Or\(m\.Domain, up\.domain\)/m.Domain/' \
    go test -count=1 ./routetable
control "one known router of a function is enough" internal/route/handler/handler.go \
    's/if len\(more\) == 0 \|\| len\(all\) > most \{/if len(all) > most {/' \
    go test -count=1 ./routetable
control "a router of which nothing is known adds nothing" internal/route/handler/handler.go \
    's/case m\.Unknown:/case m.Unknown \&\& false:/' \
    go test -count=1 ./routetable
control "a handler has its first route only" internal/route/handler/handler.go \
    's/ContainsFunc\(routes, func\(s serving\) bool \{ return slices\.Contains\(s\.params, read/ContainsFunc(routes[:1], func(s serving) bool { return slices.Contains(s.params, read/' \
    go test -count=1 ./routetable
control "a parameter that a handler reads twice has two reports" internal/route/handler/handler.go \
    's/if said\[read\.Name\] \|\| /if /' \
    go test -count=1 ./routetable
control "a report on another package's route is there" internal/route/handler/handler.go \
    's/if s\.Package == own\.Path \{/if s.at != nil {/' \
    go test -count=1 -run TestReportsAreInTheirPackage ./internal/route/handler
control "a route that the framework refuses has no parameters" internal/route/handler/handler.go \
    's/uri\.Paths\(m\.domain, m\.path\)\n\t\t\tif !ok \{/uri.Paths(m.domain, m.path)\n\t\t\tif !ok \&\& false {/' \
    go test -count=1 ./routetable
control "a test gives the program its routes" internal/route/handler/handler.go \
    's/if pathvalue\.InTest\(r\.pass, n\) \{/if pathvalue.InTest(r.pass, n) \&\& false {/' \
    go test -count=1 ./routetable
control "a test that uses a function hides a report" internal/route/handler/handler.go \
    's/ && !pathvalue\.InTest\(r\.pass, id\) && \(/ \&\& (/' \
    go test -count=1 ./routetable
control "a route of a test is the program's" internal/route/handler/handler.go \
    's/if name == "" \|\| pathvalue\.InTest\(r\.pass, s\.Handler\) \{/if name == "" {/' \
    go test -count=1 ./routetable
control "a router of a test is the program's" internal/route/handler/handler.go \
    's/if !pathvalue\.InTest\(r\.pass, m\.Name\) \{/if m.Name != nil {/' \
    go test -count=1 ./routetable
control "the routes of an API have no prefix" internal/route/handler/handler.go \
    's/cmp\.Or\(prefix, "\/api"\)/cmp.Or(prefix, "\/")/' \
    go test -count=1 ./routetable
control "the prefix of an API is always known" internal/route/handler/handler.go \
    's/(cmp\.Or\(prefix, "\/api"\)), !ok\)/$1, !ok \&\& false)/' \
    go test -count=1 ./routetable
control "the prefix that an application gives its API isn't read" internal/route/handler/handler.go \
    's/fields\["APIPrefix"\]; e != nil/fields["Prefix"]; e != nil/' \
    go test -count=1 ./routetable
control "a package knows the prefix of its API" internal/route/handler/handler.go \
    's/give\(n\.Args\[0\], "", true\)/give(n.Args[0], "", false)/' \
    go test -count=1 ./routetable
control "the routes that a package registers aren't read" internal/route/handler/handler.go \
    's/case registrar \+ "Web", /case /' \
    go test -count=1 ./routetable
control "the bare routes of an application aren't read" internal/route/handler/handler.go \
    's/\[\]string\{"Web", "Bare"\}/[]string{"Web"}/' \
    go test -count=1 ./routetable
control "a router from anywhere is the application's" internal/route/handler/handler.go \
    's/m\.Unknown = m\.From == ""/m.Unknown = false/' \
    go test -count=1 ./routetable
control "a function's router is its first parameter" internal/route/handler/handler.go \
    's/slot\(name, i\)\n\t\t\ti\+\+/slot(name, i)/' \
    go test -count=1 ./routetable
control "a function that takes a model.Request has no request" internal/route/reads/reads.go \
    's/name == Request \|\| name == laravel\+"\/model\.Request"/name == Request/' \
    go test -count=1 ./routetable
control "a function that a handler calls isn't read" internal/route/reads/reads.go \
    's/w\.sources = append\(w\.sources, source\{call, reads, certain\}\)/_ = reads/' \
    go test -count=1 ./routetable
control "a function that may read a parameter reads it" internal/route/reads/reads.go \
    's/\.Carried = carried && s\.certain/.Carried = carried/' \
    go test -count=1 ./routetable
control "a branch always runs" internal/route/reads/reads.go \
    's/w\.some\(false, n\.Body, n\.Else\)/w.some(certain, n.Body, n.Else)/' \
    go test -count=1 ./routetable
control "a loop always runs" internal/route/reads/reads.go \
    's/w\.some\(certain, n\.X\)\n\t\t\tw\.some\(false, n\.Body\)/w.some(certain, n.X, n.Body)/' \
    go test -count=1 ./routetable
control "a loop with a counter always runs" internal/route/reads/reads.go \
    's/w\.some\(false, n\.Post, n\.Body\)/w.some(certain, n.Post, n.Body)/' \
    go test -count=1 ./routetable
control "a case always runs" internal/route/reads/reads.go \
    's/w\.node\(e, false\)\n\t\t\t\}\n\t\t\tw\.block\(n\.Body, false\)/w.node(e, false)\n\t\t\t}\n\t\t\tw.block(n.Body, certain)/' \
    go test -count=1 ./routetable
control "a case of a select always runs" internal/route/reads/reads.go \
    's/w\.some\(false, n\.Comm\)\n\t\t\tw\.block\(n\.Body, false\)/w.some(false, n.Comm)\n\t\t\tw.block(n.Body, certain)/' \
    go test -count=1 ./routetable
control "what comes after a return always runs" internal/route/reads/reads.go \
    's/certain = certain && !w\.leaves\(stmt\)/_ = w.leaves/' \
    go test -count=1 ./routetable
control "what comes after an error's return may not run" internal/route/reads/reads.go \
    's/value != nil && need\.Fault\(w/value != nil \&\& !need.Fault(w/' \
    go test -count=1 ./routetable
control "a value that is compared with nothing is needed" internal/route/need/need.go \
    's/ && !t\.nothing\(up\.Y\)//' \
    go test -count=1 ./routetable
control "nothing that is compared with a value is needed" internal/route/need/need.go \
    's/!t\.nothing\(up\.X\) && //' \
    go test -count=1 ./routetable
control "a value that is compared with 0 is needed" internal/route/need/need.go \
    's/ \|\| constant\.Compare\(constant\.ToFloat/ \&\& constant.Compare(constant.ToFloat/' \
    go test -count=1 ./routetable
control "a path that is compared with a dot is needed" internal/route/need/need.go \
    's/ \|\| value\.ExactString\(\) == `"\."`//' \
    go test -count=1 ./routetable
control "a value without an error is needed" internal/route/need/need.go \
    's/return up\.Op == token\.NEQ && /return /' \
    go test -count=1 ./routetable
control "a value whose error has a default is needed" internal/route/need/need.go \
    's/return at != nil && at\.leaves\(\)/return at != nil/' \
    go test -count=1 ./routetable
control "a value with a case for nothing is needed" internal/route/need/need.go \
    's/case \*ast\.IfStmt:\n\t\treturn true/case *ast.IfStmt, *ast.SwitchStmt:\n\t\treturn true/' \
    go test -count=1 ./routetable
control "a value that cmp.Or is given is needed" internal/route/need/need.go \
    's/texts = \[\]string\{/texts = []string{"cmp", /' \
    go test -count=1 ./routetable
control "a value that a variable holds is another" internal/route/need/need.go \
    's/ && t\.assigned\(up\.Lhs, up\.Rhs, e\)//' \
    go test -count=1 ./routetable
control "a value that a declaration holds is another" internal/route/need/need.go \
    's/return t\.assigned\(expressions\(up\.Names\), up\.Values, e\)/return len(up.Names) > 0/' \
    go test -count=1 ./routetable
control "a text in a field is needed" internal/route/need/need.go \
    's/return !ok \|\| id\.Name/return ok \&\& id.Name/' \
    go test -count=1 ./routetable
control "a variable that gets another value has the text alone" internal/route/need/need.go \
    's/return err \|\| t\.made\([^\n]*/return err || t.made != nil/' \
    go test -count=1 ./routetable
control "a variable whose address is taken has the text alone" internal/route/need/need.go \
    's/up\.Op != token\.AND \|\| argument \|\| literal\(up\)/up.Op != token.AND || argument || up != nil/' \
    go test -count=1 ./routetable
control "a function of the application needs what it is given" internal/route/need/need.go \
    's/return fails && !/return (fails || true) \&\& !/' \
    go test -count=1 ./routetable
control "a function writes nothing through a pointer beside the text" internal/route/need/need.go \
    's/return fails && [^\n]*/return fails/' \
    go test -count=1 ./routetable
control "a function writes through a pointer that the handler is given" internal/route/need/need.go \
    's/return ok \|\| v\.Parent\(\) == v\.Pkg\(\)\.Scope\(\)/return true/' \
    go test -count=1 ./routetable
control "a conversion of a pointer gets its address" internal/route/need/need.go \
    's/\.IsType\(\)\n/.IsNil()\n/' \
    go test -count=1 ./routetable
control "what a literal gives goes to no one" internal/route/need/need.go \
    's/return t\.follow\(call\)\n/return call != nil\n/' \
    go test -count=1 ./routetable
control "what a literal gives another function is needed" internal/route/need/need.go \
    's/return Fault\(given\)/return true/' \
    go test -count=1 ./routetable
control "a result of a literal with a name goes to no one" internal/route/need/need.go \
    's/return result\n/return result \&\& false\n/' \
    go test -count=1 ./routetable
control "a value that is ordered is needed" internal/route/need/need.go \
    's/case token\.LSS, token\.LEQ, token\.GTR, token\.GEQ:/case token.ILLEGAL:/' \
    go test -count=1 ./routetable
control "a value that is at least one is needed" internal/route/need/need.go \
    's/id\.Name != "min" && id\.Name != "max"/id.Name != ""/' \
    go test -count=1 ./routetable
control "a variable of the package is read here alone" internal/route/need/need.go \
    's/if v == nil \|\| !t\.inside\(v\)/if v == nil/' \
    go test -count=1 ./routetable
control "a loop that ends for an error ends the function" internal/route/need/need.go \
    's/_, ok := stmt\.\(\*ast\.ReturnStmt\)\n/_, ok := stmt.(*ast.ReturnStmt)\n\t\t_, left := stmt.(*ast.BranchStmt)\n\t\tok = ok || left\n/' \
    go test -count=1 ./routetable
control "what is made of an error is needed" internal/route/need/need.go \
    's/return !err && t\.follow\(up\.\(ast\.Expr\)\)/return t.follow(up.(ast.Expr))/' \
    go test -count=1 ./routetable
control "an error in the branch that leaves for it is one that goes on" internal/route/need/need.go \
    's/ && !t\.refusal\(id\)//' \
    go test -count=1 ./routetable
control "any operator with an error refuses it" internal/route/need/need.go \
    's/if up\.Op == token\.LOR \{/if true {/' \
    go test -count=1 ./routetable
control "a function of the framework may have a value in place of the text" internal/route/need/need.go \
    's/if strings\.HasPrefix\(path\+"\/", framework\+"\/"\) \{/if false {/' \
    go test -count=1 ./routetable
control "a text that is logged is looked at there" internal/route/need/need.go \
    's/"log\/slog", //' \
    go test -count=1 ./routetable
control "a text in a path is another" internal/route/need/need.go \
    's/"path", "path\/filepath", //' \
    go test -count=1 ./routetable
control "a text in a URL is another" internal/route/need/need.go \
    's/"net\/url", //' \
    go test -count=1 ./routetable
control "a text that is formatted is another" internal/route/need/need.go \
    's/ \|\| path == "fmt" && strings\.HasPrefix\(fn\.Name\(\), "Sprint"\)//' \
    go test -count=1 ./routetable
control "every function of fmt makes a text" internal/route/need/need.go \
    's/path == "fmt" && strings\.HasPrefix\(fn\.Name\(\), "Sprint"\)/path == "fmt"/' \
    go test -count=1 ./routetable
control "no input is bound to a pointer" internal/route/need/need.go \
    's/path == framework\+"\/model" \|\| !t\.writes\(e\)/true/' \
    go test -count=1 ./routetable
control "input is bound to a model that is stored" internal/route/need/need.go \
    's/path == framework\+"\/model" \|\| !t\.writes/!t.writes/' \
    go test -count=1 ./routetable
control "a struct that is made for a function is read later" internal/route/need/need.go \
    's/if literal\(address\) \{\n\t\t\treturn false/if literal(address) {\n\t\t\treturn true/' \
    go test -count=1 ./routetable
control "a pointer that is not read again gets a value" internal/route/need/need.go \
    's/later\.Pos\(\) > id\.Pos\(\) && //' \
    go test -count=1 ./routetable
control "a variable has one name" internal/route/need/need.go \
    's/return !ok && !t\.own\(v\) \|\| /return /' \
    go test -count=1 ./routetable
control "a pointer that a function finds is one of the package" internal/route/need/need.go \
    's/return !call\n/return call || !call\n/' \
    go test -count=1 ./routetable
control "an element of a map is made for the function" internal/route/need/need.go \
    's/return !call\n/return call \&\& !call\n/' \
    go test -count=1 ./routetable
control "a pointer of a list is made for the function" internal/route/need/need.go \
    's/case \*ast\.RangeStmt, \*ast\.Field:\n\t\t\treturn true/case *ast.RangeStmt, *ast.Field:\n\t\t\treturn false/' \
    go test -count=1 ./routetable
control "a pointer of the package gets nothing" internal/route/need/need.go \
    's/return ok \|\| v\.Parent\(\) == v\.Pkg\(\)\.Scope\(\)/return ok/' \
    go test -count=1 ./routetable
control "a field whose address is given gets nothing" internal/route/need/need.go \
    's/if !isName \{\n\t\treturn true/if !isName {\n\t\treturn false/' \
    go test -count=1 ./routetable
control "a text in url.Values is read by nobody" internal/route/need/need.go \
    's/!ok \|\| !t\.of\(call, "net\/url"\)/!ok || t.of(call, "net\/url") || !ok/' \
    go test -count=1 ./routetable
control "a function that asks for a kind of error does without the text" internal/route/need/need.go \
    's/if err && t\.asks\(up\) \{/if false {/' \
    go test -count=1 ./routetable
control "any answer to a kind of error is a failure" internal/route/need/need.go \
    's/at == nil \|\| !ok \|\| !t\.denied\(at\.body\)/at == nil || !ok/' \
    go test -count=1 ./routetable
control "the last answer to a kind of error is the only one" internal/route/need/need.go \
    's/if returns != 1 \{/if returns < 1 {/' \
    go test -count=1 ./routetable
control "a response with any status is a failure" internal/route/need/need.go \
    's/constant\.MakeInt64\(http\.StatusBadRequest\)/constant.MakeInt64(http.StatusBadRequest - 400)/' \
    go test -count=1 ./routetable
control "the results that a literal returns at once hold no error" internal/route/need/need.go \
    's/given = results\.At\(results\.Len\(\) - 1\)\.Type\(\)/_ = results/' \
    go test -count=1 ./routetable
control "a log line for a kind of error does without the text" internal/route/need/need.go \
    's/ \&\& t\.denied\(at\.body\)\n\t\}\) \|\|/ \&\& false\n\t}) ||/' \
    go test -count=1 ./routetable
control "a failure for one kind of error is one for all" internal/route/need/need.go \
    's/return b\.from > at\.to && /return b.from > 0 || /' \
    go test -count=1 ./routetable
control "the error of another call is that of the text" internal/route/need/need.go \
    's/return ok && at\.to < id\.Pos\(\)/return ok \&\& false \&\& at.to < id.Pos()/' \
    go test -count=1 ./routetable
control "the cases of a switch are no branches" internal/route/need/need.go \
    's/ok && up\.Tag == nil \{/ok \&\& up.Tag == nil \&\& false {/' \
    go test -count=1 ./routetable
control "a text in the condition of a case is looked at" internal/route/need/need.go \
    's/(case \*ast\.CaseClause:\n\t\treturn )slices[^\n]*/$1false/' \
    go test -count=1 ./routetable
control "a changed request is that of the route" internal/route/reads/reads.go \
    's/if variable\.Changed\(f\.pass\.TypesInfo, body, v\) \{/if variable.Changed(f.pass.TypesInfo, body, v) \&\& false {/' \
    go test -count=1 ./routetable
control "any request is that of the route" internal/route/reads/reads.go \
    's/if is\(read\.From\) \{/if read.From != nil {/' \
    go test -count=1 ./routetable
control "a method has no alias for a receiver" internal/route/reads/reads.go \
    's/types\.Unalias\(p\.Elem\(\)\)/p.Elem()/' \
    go test -count=1 ./routetable
control "a function that many handlers call is changed for one" internal/route/handler/handler.go \
    's/\(r\.Below \|\| r\.Func != read\.Func\)/r.Func != read.Func/' \
    go test -count=1 ./routetable
control "a parameter that is read in two ways is changed in one" internal/route/handler/handler.go \
    's/\(r\.Below \|\| r\.Func != read\.Func\)/r.Below/' \
    go test -count=1 ./routetable
control "a text that a function reads is one that its caller needs" internal/route/reads/reads.go \
    's/bool \{ return !r\.Carried \}/bool { return false }/' \
    go test -count=1 ./routetable
control "a function that leaves with nil fails" internal/route/reads/reads.go \
    's/return need\.Fault\(info\.TypeOf\(last\.Results\[len\(last\.Results\)-1\]\)\)/return true/' \
    go test -count=1 ./routetable
control "a function that looks at the kind of an error fails" internal/route/reads/reads.go \
    's/if _, ok := stmt\.\(\*ast\.ExprStmt\); !ok \{/if _, ok := stmt.(*ast.ExprStmt); !ok \&\& false {/' \
    go test -count=1 ./routetable
control "an error that another function gets is the caller's" internal/route/reads/reads.go \
    's/carried = carried \|\| is\(result\.Results\[0\]\)/carried = carried || ok || is(result.Results[0])/' \
    go test -count=1 ./routetable
control "what a literal returns is what the function returns" internal/route/reads/reads.go \
    's/case \*ast\.FuncLit:\n\t\t\treturn false\n\t\tcase \*ast\.BlockStmt/case *ast.FuncLit:\n\t\t\treturn true\n\t\tcase *ast.BlockStmt/' \
    go test -count=1 ./routetable
control "a handler without the error of a read needs what it gives" internal/route/reads/reads.go \
    's/needed, carried := f\.fails\(body, s\.call\)/_, carried := f.fails(body, s.call)\n\t\tneeded := true/' \
    go test -count=1 ./routetable
control "a short name is a typo of another one" internal/route/handler/handler.go \
    's/const short = 6/const short = 4/' \
    go test -count=1 ./routetable
control "the name of a model has a typo" internal/route/handler/handler.go \
    's/return !read\.Inferred && /return /' \
    go test -count=1 ./routetable
control "a parameter that no one reads doesn't matter" internal/route/handler/handler.go \
    's/if len\(left\) != 1 \|\|/if len(left) == 0 ||/' \
    go test -count=1 ./routetable
control "a parameter that the handler reads is meant by another read" internal/route/handler/handler.go \
    's/return slices\.ContainsFunc\(reader\.Reads, func\(r reads\.Read\) bool \{ return r\.Name == param \}\)\n/return false\n/' \
    go test -count=1 ./routetable
control "a read means the parameter of the last route" internal/route/handler/handler.go \
    's/ \|\| i > 0 && left\[0\] != name \|\|/ ||/; s/for i, s := range routes \{\n\t\tleft/for _, s := range routes {\n\t\tleft/' \
    go test -count=1 ./routetable
control "a segment with a field holds an ID" internal/route/handler/handler.go \
    's/case field != "":/case field != "" \&\& plain(field) == plain(read.Name):/' \
    go test -count=1 ./routetable
control "a field of a segment isn't what a read means" internal/route/handler/handler.go \
    's/return plain\(field\) == plain\(read\.Name\)/return false/' \
    go test -count=1 ./routetable
control "FromRouteBy looks for the ID" internal/route/handler/handler.go \
    's/case read\.Func == "FromRouteBy", /case /' \
    go test -count=1 ./routetable
control "a model with a route key is found by its ID" internal/route/handler/handler.go \
    's/, strings\.HasSuffix\(plain\(param\), "id"\) && finds && !read\.ByID:/:/' \
    go test -count=1 ./routetable
control "a name without its ID is another" internal/route/handler/handler.go \
    's/case plain\(param\) == plain\(read\.Name\)\+"id", /case /' \
    go test -count=1 ./routetable
control "any ID is that of the model" internal/route/handler/handler.go \
    's/return plain\(str\.Singular\(after\)\) == plain\(read\.Name\)/return after != \"\"/' \
    go test -count=1 ./routetable
control "a handler's package doesn't tell what its ID is of" internal/route/handler/handler.go \
    's/return plain\(str\.Singular\(reader\.Package\)\) == plain\(param\)/return false/' \
    go test -count=1 ./routetable
control "the model of FromRoute doesn't tell what its parameter is" internal/route/handler/handler.go \
    's/case finds && param == read\.Model:/case false:/' \
    go test -count=1 ./routetable
control "a response that refuses a request hides what comes after" internal/route/need/need.go \
    's/ \|\| types\.TypeString\(types\.Unalias\(t\), nil\) == [^\n]*//' \
    go test -count=1 ./routetable
control "a value that is found may be nothing" internal/route/need/need.go \
    's/names = names\[len\(names\)-1:\]/_ = last/' \
    go test -count=1 ./routetable
control "a near name isn't meant" internal/route/handler/handler.go \
    's/, near\(read, param\):/:/' \
    go test -count=1 ./routetable
control "a read in the literal of the report has a place" internal/route/handler/handler.go \
    's/if reader\.Literal && /if reader.Literal \&\& false \&\& /' \
    go test -count=1 ./routetable
control --in-place "a parameter that no route of the handler has has no want" testdata/route/handled/handled.go \
    's/(route\.Get\("\/orders\/\{id\}", byModel\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAReportedHandlerGetsNoParameter ./oracle'
control --in-place "a parameter that the handler can do without has a want" testdata/route/handled/handled.go \
    's/(route\.Get\("\/orders", compared\) \}\})/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestAReportedHandlerGetsNoParameter ./oracle'
control --in-place "a handler whose route is in another package has no want" testdata/route/handled/mounts/mounts.go \
    's/(Bare: sites\.Lines\} \}\},) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAReportedHandlerGetsNoParameter ./oracle'
# No analyzer panics on code that compiles, however odd.
control "the parent of a relationship is one of the arguments" internal/model/check/check.go \
    's/if at >= len\(c\.Expr\.Args\) \{/if false {/' \
    go test -count=1 -run TestNoAnalyzerPanicsOnTheFixtures ./internal/oddcode
control "the target of Ignore is one of the arguments" internal/model/check/check.go \
    's/ \|\| len\(c\.Expr\.Args\) == 0 \{/ {/' \
    go test -count=1 -run TestNoAnalyzerPanicsAgain ./internal/oddcode
control "the request that a client sends is one of the arguments" internal/app/ended/ended.go \
    's/if len\(args\) == 0 \|\| !f\.calls/if !f.calls/' \
    go test -count=1 -run TestNoAnalyzerPanicsAgain ./internal/oddcode
control "a JobOptions of any signature returns the options" internal/queue/optional/optional.go \
    's/if jobtype\.Signature\(t, options\) != methods\[0\]\.signature \{/if false {/' \
    go test -count=1 -run TestNoAnalyzerPanicsAgain ./internal/oddcode
control "a form with a type parameter has a size" internal/validation/form/pointer.go \
    's/ \|\| schema\.HasTypeParam\(at\.around\[0\]\)//' \
    go test -count=1 -run TestNoAnalyzerPanicsAgain ./internal/oddcode
control "a call gives PathValue its name as its first argument" internal/route/pathvalue/pathvalue.go \
    's/if !ok \|\| len\(args\) == 0 \{/if !ok || at > len(args) {/' \
    go test -count=1 -run TestNoAnalyzerPanicsAgain ./internal/oddcode
control "a model with type arguments has a name" internal/route/pathvalue/pathvalue.go \
    's/if m == nil \|\| /if /' \
    go test -count=1 -run TestNoAnalyzerPanicsAgain ./internal/oddcode
# Code that is right has no report, however it is written.
control "a variable that is written later keeps its start" internal/variable/variable.go \
    's/\treturn found\n/\treturn found \&\& false\n/' \
    go test -count=1 -run TestNoAnalyzerReportsAnotherForm ./internal/correct
control "a duration that isn't a constant has no unit" internal/infra/duration/duration.go \
    's/if value == nil \{\n\t\treturn 0/if value == nil {\n\t\treturn 1/' \
    go test -count=1 -run TestNoAnalyzerReportsAnotherForm ./internal/correct
# The paths of routes, the routetable analyzer's first check.
control "a space in a route's path passes" internal/route/uri/uri.go \
    's/ContainsAny\(uri, " \\t"\)/ContainsAny(uri, "\\t")/' \
    go test -count=1 ./routetable
control "an empty segment passes" internal/route/uri/uri.go \
    's/if part == "" \{/if part == "-" {/' \
    go test -count=1 ./routetable
control "a brace on one side of a segment is a parameter" internal/route/uri/uri.go \
    's/if (!strings\.HasPrefix\(part, "\{"\)) \|\| /if $1 \&\& /' \
    go test -count=1 ./routetable
control "a parameter's name may have a hyphen" internal/route/uri/uri.go \
    's/\[A-Za-z0-9_\]\*\$/[A-Za-z0-9_-]*\$/' \
    go test -count=1 ./routetable
control "the rest of a path may name a field" internal/route/uri/uri.go \
    's/hasField && \(kind == wildcard \|\| !isName\(field\)\)/hasField \&\& !isName(field)/' \
    go test -count=1 ./routetable
control "a parameter's field may be empty" internal/route/uri/uri.go \
    's/hasField && \(kind == wildcard \|\| !isName\(field\)\)/hasField \&\& kind == wildcard/' \
    go test -count=1 ./routetable
control "a segment may follow an optional parameter" internal/route/uri/uri.go \
    's/case required < len\(segments\):/case required < 0:/' \
    go test -count=1 ./routetable
control "a segment may follow the rest of the path" internal/route/uri/uri.go \
    's/i < len\(segments\)-1:/i > len(segments):/' \
    go test -count=1 ./routetable
control "a parameter may appear twice" internal/route/uri/uri.go \
    's/if slices\.Contains\(params, name\) \{/if false \&\& slices.Contains(params, name) {/' \
    go test -count=1 ./routetable
control "a prefix and a path keep the slashes between them" internal/route/uri/uri.go \
    's/ \+ "\/" \+ strings\.Trim\(uri, "\/"\)/ + "\/" + uri/' \
    go test -count=1 ./routetable
control --in-place "the parser's words differ from the framework's" internal/route/uri/uri.go \
    's/so it must come last/so it has to come last/' \
    go test -count=1 -run TestTheParserIsTheFrameworks ./internal/route/uri
control --lean "the Lean model calls a wildcard before the end one after an optional parameter" proof/Main.lean \
    's/\.notLast s\) => of "notLast" s/.notLast s) => of "followsOptional" s/' \
    go test -tags leanmodel -count=1 -run TestProblemAgreesWithLean ./internal/route/uri
control "the path of a route without a handler is reported" internal/route/registration/registration.go \
    's/ \|\| m\.handler && /  || false \&\& m.handler \&\& /' \
    go test -count=1 ./routetable
control "Handle's method is a part of its path" internal/route/registration/registration.go \
    's/if name == "Handle" \{/if name == "handle" {/' \
    go test -count=1 ./routetable
control "the spaces after Handle's method are a part of its path" internal/route/registration/registration.go \
    's/return strings\.TrimSpace\(path\)/return path/' \
    go test -count=1 ./routetable
control "a call of several results has a path" internal/route/registration/registration.go \
    's/if m\.path >= len\(call\.Args\) \{/if false \&\& m.path >= len(call.Args) {/' \
    go test -count=1 ./routetable
control "the prefix of a fallback isn't read" internal/route/registration/registration.go \
    's/\n\t"Fallback": [^\n]*//' \
    go test -count=1 ./routetable
control "a path it can't read is empty" internal/route/registration/registration.go \
    's/(value == nil \{\n\t\treturn "", )false/$1true/' \
    go test -count=1 ./routetable
control "a prefix it can't read is skipped" internal/route/registration/registration.go \
    's/(prefix, ok := [^\n]*\n\t+if !ok \{\n\t+)break/$1router = on\n\t\t\t\tcontinue/' \
    go test -count=1 ./routetable
control "a router's other settings drop its prefix" internal/route/registration/registration.go \
    's/if name == "" \{\n\t\t\tbreak/if name != "Prefix" {\n\t\t\tbreak/' \
    go test -count=1 ./routetable
control "a prefix is read after the ones before it" internal/route/registration/registration.go \
    's/\n\tslices\.Reverse\(args\)\n\tslices\.Reverse\(parts\)//; s/\n\t"slices"//' \
    go test -count=1 ./routetable
control "a method of any type with a router's names is read" internal/route/registration/registration.go \
    's/name, ok = strings\.CutPrefix\(fn\.FullName\(\), receiver\)/name, ok = fn.Name(), true/' \
    go test -count=1 ./routetable
control "a function in a field is a router's method" internal/route/registration/registration.go \
    's/(\.\(\*types\.Func\)\n\tif )!ok \{/$1false \&\& !ok {/' \
    go test -count=1 ./routetable
control "a wrong prefix is reported at the path" internal/route/registration/registration.go \
    's/at := 0\n[^}]*\}/at := len(args) - 1/' \
    go test -count=1 ./routetable
control "a redirect's path is its destination" internal/route/registration/registration.go \
    's/"Redirect": +\{0, false\}/"Redirect": {1, false}/' \
    go test -count=1 -run TestMethodsAreTheFrameworks ./internal/route/registration
control --in-place "a route's want isn't what the framework says" testdata/route/path/path.go \
    's/a route.s path can.t contain spaces/a path can'"'"'t contain spaces/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control "the routes page shows a report the analyzer doesn't give" docs/routes.md \
    's/the parameter "team" appears twice/the parameter "team" is there twice/' \
    go test -count=1 ./internal/readme
control "the routes page lists a silent example that reports" docs/routes.md \
    's/route\.Get\(path, show\)/route.Get("\/a\/\/b", show)/' \
    go test -count=1 ./internal/readme
# Two routes that can't stand together: the routes of one router table, and
# their conflicts and names.
control "the literal of a group is read twice" internal/route/table/table.go \
    's/if !w\.inlined\[n\] \{/if true {/' \
    go test -count=1 ./routetable
control "the routes after a return are certain" internal/route/table/table.go \
    's/if !w\.statement\(stmt\) \{/if !w.statement(stmt) \&\& i < 0 {/' \
    go test -count=1 ./routetable
control "a router set after a return isn't" internal/route/table/table.go \
    's/w\.skip\(rest\)/_ = rest/' \
    go test -count=1 ./routetable
control "a return in a block leaves only the block" internal/route/table/table.go \
    's/return w\.block\(stmt\)/return w.block(stmt) || true/' \
    go test -count=1 ./routetable
control "the statements of a block aren't read" internal/route/table/table.go \
    's/return w\.block\(stmt\)/return w.skip(stmt)/' \
    go test -count=1 ./routetable
control "a return in a statement goes on after it" internal/route/table/table.go \
    's/goesOn = false/goesOn = goesOn || false/' \
    go test -count=1 ./routetable
control "a goto goes on after it" internal/route/table/table.go \
    's/n\.Tok != token\.GOTO/n.Tok != token.BREAK/' \
    go test -count=1 ./routetable
control "a return in a literal leaves the function around it" internal/route/table/table.go \
    's/(w\.skip\(n\.Body\)\n\n\t+return )false/$1true/' \
    go test -count=1 ./routetable
control "a call sets no router" internal/route/table/table.go \
    's/w\.skip\(call\)/_ = call/' \
    go test -count=1 ./routetable
control "the value of an assignment sets no router" internal/route/table/table.go \
    's/w\.skip\(e\)/_ = e/' \
    go test -count=1 ./routetable
control "the router of a group sets no other" internal/route/table/table.go \
    's/w\.skip\(on\)/_ = on/' \
    go test -count=1 ./routetable
control "an assignment that may not run sets no router" internal/route/table/table.go \
    's/\tw\.lose\(e\)\n/\t_ = e\n/' \
    go test -count=1 ./routetable
control "a loop sets no router" internal/route/table/table.go \
    's/w\.lose\(n\.Key, n\.Value\)/_ = n.Key/' \
    go test -count=1 ./routetable
control "a pointer to a router sets no router" internal/route/table/table.go \
    's/w\.lose\(n\.X\)/_ = n.X/' \
    go test -count=1 ./routetable
control "a router that anything may set is known" internal/route/table/table.go \
    's/ \|\| w\.lost\[v\]//' \
    go test -count=1 ./routetable
control "a struct is the router that it embeds" internal/route/table/table.go \
    's/ \|\| types\.TypeString\(types\.Unalias\(v\.Type\(\)\), nil\) != "\*"\+routerType//' \
    go test -count=1 ./routetable
control "no router changes in place" internal/route/table/table.go \
    's/if inPlace \{/if inPlace \&\& false {/' \
    go test -count=1 ./routetable
control "a router from outside the function is known" internal/route/table/table.go \
    's/ \|\| v\.Pos\(\) < w\.function\.Pos\(\) \|\| v\.Pos\(\) >= w\.function\.End\(\)//' \
    go test -count=1 ./routetable
control "each variable of an assignment gets the first router" internal/route/table/table.go \
    's/= values\[i\]\n/= values[i*0]\n/' \
    go test -count=1 ./routetable
control "a router with middleware has a table of its own" internal/route/table/table.go \
    's/return &scoped(\n\t\}\n\tvalue)/return unknown$1/' \
    go test -count=1 ./routetable
control "a router with a prefix it can't read is the same" internal/route/table/table.go \
    's/case !ok:\n\t+return unknown\n\t//' \
    go test -count=1 ./routetable
control "a router without its domain has the one it is given" internal/route/table/table.go \
    's/case value == "":/case value == "-":/' \
    go test -count=1 ./routetable
control "a router's last prefix is all of it" internal/route/table/table.go \
    's/uri\.Joined\(scoped\.prefix, value\)/uri.Joined(value)/' \
    go test -count=1 ./routetable
control "a router's last prefix of names is all of it" internal/route/table/table.go \
    's/scoped\.names \+= value/scoped.names = value/' \
    go test -count=1 ./routetable
control "the routes of a group aren't read with those around it" internal/route/table/table.go \
    's/if !w\.group\(call\) \{/if true {/' \
    go test -count=1 ./routetable
control "a group's literal is given another router" internal/route/table/table.go \
    's/w\.routers\[w\.variable\(parameter\)\] = w\.router\(on\)/_ = parameter/' \
    go test -count=1 ./routetable
control "a function given to a group is a literal" internal/route/table/table.go \
    's/(\.\(\*ast\.FuncLit\)\n\tif )!ok \{/$1false \&\& !ok {/' \
    go test -count=1 ./routetable
control "a route's first name counts" internal/route/table/table.go \
    's/name == "Name" && named == nil/name == "Name"/' \
    go test -count=1 ./routetable
control "a route in a variable is a call" internal/route/table/table.go \
    's/(ast\.Unparen\(on\)\.\(\*ast\.CallExpr\); )!ok/$1false \&\& !ok/' \
    go test -count=1 ./routetable
control "a fallback holds its name" internal/route/table/table.go \
    's/if r\.Method == "Fallback" \{/if false {/' \
    go test -count=1 ./routetable
control "a route restricted by a parameter it lacks holds its name" internal/route/table/table.go \
    's/return !slices\.Contains\(params, name\)/return !slices.Contains(append(params, name), name)/' \
    go test -count=1 ./routetable
control "a route whose path or domain can't be read holds its name" internal/route/table/table.go \
    's/(uri\.Paths\([^\n]*\n\tif )!ok/$1false \&\& !ok/' \
    go test -count=1 ./routetable
control "a redirect to a parameter its route lacks holds its name" internal/route/table/table.go \
    's/!uri\.Fills\(to, params\)/!uri.Fills("", params) || to == "-"/' \
    go test -count=1 ./routetable
control "a redirect to anywhere is fine" internal/route/table/table.go \
    's/!ok \|\| !uri\.Fills/!ok \&\& !uri.Fills/' \
    go test -count=1 ./routetable
control "a name it can't read is empty" internal/route/table/table.go \
    's/(registration\.Text\(w\.info, named\); )ok/$1ok || true/' \
    go test -count=1 ./routetable
control "a table with two routes is read twice" internal/route/table/table.go \
    's/if len\(on\.table\.Routes\) == 0 \{/if true {/' \
    go test -count=1 ./routetable
control "an Inertia page's method is its function's name" internal/route/table/table.go \
    's/"View", "Inertia":/"View":/' \
    go test -count=1 ./routetable
control "a permanent redirect's method is its function's name" internal/route/table/table.go \
    's/"Redirect", "PermanentRedirect":/"Redirect":/' \
    go test -count=1 ./routetable
control "the method in Handle's pattern keeps its case" internal/route/table/table.go \
    's/strings\.ToUpper\(method\)\}, true/method}, true/' \
    go test -count=1 ./routetable
control "Match with nil is unknown" internal/route/table/table.go \
    's/return nil, w\.info\.Types\[call\.Args\[0\]\]\.IsNil\(\)/return nil, false/' \
    go test -count=1 ./routetable
control "Match with a list in a variable takes every method" internal/route/table/table.go \
    's/return nil, w\.info\.Types\[call\.Args\[0\]\]\.IsNil\(\)/return nil, true/' \
    go test -count=1 ./routetable
control "Match with a method in a variable takes none" internal/route/table/table.go \
    's/(registration\.Text\(w\.info, e\)\n\t+if )!ok/$1false \&\& !ok/' \
    go test -count=1 ./routetable
control "the methods given to Match keep their case" internal/route/table/table.go \
    's/append\(methods, strings\.ToUpper\(method\)\)/append(methods, method)/' \
    go test -count=1 ./routetable
control "a route's method is in the case of its function" internal/route/table/table.go \
    's/\[\]string\{strings\.ToUpper\(name\)\}/[]string{name}/' \
    go test -count=1 ./routetable
control "a route of every method is printed with none" internal/route/table/table.go \
    's/methods := "ANY"/methods := ""/' \
    go test -count=1 ./routetable
control "a parameter of the domain may be in the path" internal/route/uri/uri.go \
    's/return slices\.Contains\(params, name\) \}\)/return slices.Contains(params, "-"+name) })/' \
    go test -count=1 ./routetable
control "a domain's parameters aren't the route's" internal/route/uri/uri.go \
    's/append\(params, host\.params\.\.\.\)/params/' \
    go test -count=1 ./routetable
control "a conflict that a prefix ends is reported" internal/route/clash/clash.go \
    's/ && prefixed\[i\]\.conflict != ""//' \
    go test -count=1 ./routetable
control "a name that a prefix frees is reported" internal/route/clash/clash.go \
    's/ && prefixed\[i\]\.taken != ""//' \
    go test -count=1 ./routetable
control "a pattern that a mux can't parse is a conflict" internal/route/clash/clash.go \
    's/if strings\.HasPrefix\(refused, "pattern "\) \{/if true {/' \
    go test -count=1 ./routetable
control "a route that a mux refuses holds its name" internal/route/clash/clash.go \
    's/(problems\[i\]\.conflict = refused\n\t+\}\n)\n\t+continue\n/$1/' \
    go test -count=1 ./routetable
control "an empty name is a name" internal/route/clash/clash.go \
    's/if r\.Name == "" \{/if r.Name == "-" {/' \
    go test -count=1 ./routetable
control "the last route of a name holds it" internal/route/clash/clash.go \
    's/(already belongs to %s", r\.Name, other\)\n)\n\t+continue\n/$1/' \
    go test -count=1 ./routetable
control "every domain has one mux" internal/route/clash/clash.go \
    's/hosts\[r\.Domain\]/hosts[r.Domain[:0]]/g' \
    go test -count=1 ./routetable
control "a route of every method answers GET alone" internal/route/clash/clash.go \
    's/methods = \[\]string\{""\}/methods = []string{"GET"}/' \
    go test -count=1 ./routetable
control "a conflict with text in its path is settled" internal/route/clash/clash.go \
    's/if text \|\| /if text \&\& path == "" || /' \
    go test -count=1 ./routetable
control "a conflict with the rest of a path is settled" internal/route/clash/clash.go \
    's/text \|\| strings\.Contains\([^\n]*\) \{/text {/' \
    go test -count=1 ./routetable
control "a conflict is settled on the last route" internal/route/clash/clash.go \
    's/(refused = words\n)\n\t+break\n/$1/' \
    go test -count=1 ./routetable
control --in-place "the analyzer cleans a mux's words in another way" internal/route/uri/uri.go \
    's/\(registered at/(registered by/' \
    go test -count=1 -run TestTheParserIsTheFrameworks ./internal/route/uri
control --in-place "a conflict's want isn't what the framework says" testdata/route/conflict/conflict.go \
    's/fewer methods than/less methods than/g' \
    sh -c 'cd testdata && go test -count=1 -run TestHandlerRejectsExactlyTheRoutesReported ./oracle'
control --in-place "a route that the framework rejects has no want" testdata/route/table/table.go \
    's/(Name\("users\.show"\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestHandlerRejectsExactlyTheRoutesReported ./oracle'
control --in-place "a conflict that a prefix ends has a want" testdata/route/conflict/conflict.go \
    's/(route\.Any\("\/", home\)\n\t+route\.Get\("\/\{path\.\.\.\}", home\))\n/$1 \/\/ want `pattern "GET \/{path\\.\\.\\.}" conflicts with pattern "\/{\\\$}": .*`\n/' \
    sh -c 'cd testdata && go test -count=1 -run TestHandlerRejectsExactlyTheRoutesReported ./oracle'
control "the start of a line of routing's error needs a want" internal/sites/sites_test.go \
    's/\|%s: %s\): /): /' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
control "the words of net/http need a row in SITES.md" internal/sites/sites_test.go \
    's/ "conflict",//' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
# The constraints of a route, and the patterns of routing.Matches.
control "a route's constraint isn't read" internal/route/constraint/constraint.go \
    's/name == "Where"/name == "Wheres"/' \
    go test -count=1 ./routetable
control "a constraint's name that it can't read is empty" internal/route/constraint/constraint.go \
    's/(TypesInfo, name\)\n\tif )!ok/$1false \&\& !ok/' \
    go test -count=1 ./routetable
control "a route in a variable may not be a fallback" internal/route/constraint/constraint.go \
    's/if method == "" \|\| /if /' \
    go test -count=1 ./routetable
control "a fallback's constraint is checked" internal/route/constraint/constraint.go \
    's/ \|\| method == "Fallback"//' \
    go test -count=1 ./routetable
control "a parameter can have any name" internal/route/constraint/constraint.go \
    's/uri\.Nameable\(parameter\)/(uri.Nameable(parameter) || true)/' \
    go test -count=1 ./routetable
control "a route has no parameters but those it shows" internal/route/constraint/constraint.go \
    's/!known \|\| /!known \&\& false || /' \
    go test -count=1 ./routetable
control "a parameter that the route has is missing" internal/route/constraint/constraint.go \
    's/slices\.Contains\(params, parameter\)/slices.Contains(params, "-"+parameter)/' \
    go test -count=1 ./routetable
control "a constraint is reported at its call" internal/route/constraint/constraint.go \
    's/ReportRangef\(call\.Args\[0\], /ReportRangef(call, /' \
    go test -count=1 ./routetable
control "the patterns of Matches aren't read" internal/route/constraint/constraint.go \
    's/routing\.Matches" \{/routing.Match" {/' \
    go test -count=1 ./routetable
control "any function named Matches compiles a pattern" internal/route/constraint/constraint.go \
    's/fn\.FullName\(\) == "go\.laravel\.com\/routing\.Matches"/fn.Name() == "Matches"/' \
    go test -count=1 ./routetable
control "a constraint made through a variable has a callee" internal/route/constraint/constraint.go \
    's/fn != nil && fn/fn/' \
    go test -count=1 ./routetable
control "a constraint's pattern that it can't read doesn't compile" internal/route/constraint/constraint.go \
    's/(TypesInfo, pattern\)\n\tif !ok \{\n\t\treturn )""/$1"x"/' \
    go test -count=1 ./routetable
control "a constraint's pattern compiles alone" internal/route/constraint/constraint.go \
    's/`\^\(\?:` \+ text \+ `\)\$`/text/' \
    go test -count=1 ./routetable
control "a route's other settings hide the call that registers it" internal/route/registration/registration.go \
    's/(if _, e = RouteMethod\(info, call\); )e == nil/$1true/' \
    go test -count=1 ./routetable
control "a router of routing.New may have a prefix" internal/route/table/table.go \
    's/== newRouter/== routerType/' \
    go test -count=1 ./routetable
control "a router of any function has no prefix" internal/route/table/table.go \
    's/fn\.FullName\(\) == newRouter/fn.FullName() != ""/' \
    go test -count=1 ./routetable
control "a router made through a variable has a callee" internal/route/table/table.go \
    's/fn != nil && fn/fn/' \
    go test -count=1 ./routetable
control "the router that a function is given has no prefix" internal/route/table/table.go \
    's/if on\.whole \{/if true {/' \
    go test -count=1 ./routetable
control "a constraint is checked before the route's redirect" internal/route/table/table.go \
    's/(\tif added\.Redirect )/\tif on.whole {\n\t\tw.Whole[call] = params\n\t}\n$1/' \
    go test -count=1 ./routetable
control --in-place "a constraint's want isn't what the framework says" testdata/route/constraint/constraint.go \
    's/but the route has no such parameter/but it has no such parameter/' \
    sh -c 'cd testdata && go test -count=1 -run TestHandlerRejectsExactlyTheConstraintsReported ./oracle'
control --in-place "a constraint that a prefix may allow has a want" testdata/route/constraint/constraint.go \
    's/(\/users\/\{user\}", home\)\.Where\("zone", routing\.Alpha\))/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestSomeRoutersTakeTheConstraintsLeftAlone ./oracle'
control --in-place "a constraint's pattern has a want that isn't what the framework says" testdata/route/constraint/pattern.go \
    's/missing argument to repetition/missing argument for repetition/' \
    sh -c 'cd testdata && go test -count=1 -run TestMatchesPanicsExactlyOnThePatternsReported ./oracle'
control "the words of regexp inside routing.Matches's need a row in SITES.md" internal/sites/sites_test.go \
    's/ && r\.site\.format != matches//' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
# The dropped results of builders, the builderresult analyzer.
control --in-place "a call that has an effect has a want" testdata/route/builder/builder.go \
    's/(func\(route \*routing\.Route\) \{ route\.Precognitive\(\) \},)/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestADroppedCopyHasNoEffect ./oracle'
control --in-place "a call without an effect has no want" testdata/route/builder/builder.go \
    's/(route\.JSON\(\) \},) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestADroppedCopyHasNoEffect ./oracle'
control --in-place "a case whose fix changes nothing" testdata/route/builder/builder.go \
    's/return route\.Domain\("tenant\.test"\)/return route/' \
    sh -c 'cd testdata && go test -count=1 -run TestADroppedCopyHasNoEffect ./oracle'
control "a function that returns a changed copy isn't read" internal/route/builder/table.go \
    's/\n\t"\(\*go\.laravel\.com\/db\.Query\)\.Where": [^\n]*//' \
    go test -count=1 -run TestBuildersAreTheFrameworks ./internal/route/builder
control --in-place "a dropped agent has no want" testdata/route/builder/ai.go \
    's/(a\.Tools\(Search\) \},) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestADroppedCopyOfAiOrLangHasNoEffect ./oracle'
control "the builders of ai are not read" internal/route/builder/derive_test.go \
    's/parts\[0\] == "aitest"/parts[0] == "aitest" || parts[0] == "ai"/' \
    go test -count=1 -run TestBuildersAreTheFrameworks ./internal/route/builder
control "a method that changes its receiver is read" internal/route/builder/table.go \
    's/var Builders = map\[string\]Builder\{\n/$&\t"(*go.laravel.com\/schedule.Task).Daily": {Returns: "task"},\n/' \
    go test -count=1 -run TestBuildersAreTheFrameworks ./internal/route/builder
control "a function that does more is said to do nothing" internal/route/builder/others.golden \
    's/go\.laravel\.com\/db\.ReadFromWriter: [^\n]*\n//' \
    go test -count=1 -run TestBuildersAreTheFrameworks ./internal/route/builder
control "a harmless effect that the framework doesn't have" internal/route/builder/derive_test.go \
    's/"calls \(\*sync\.Once\)\.Do"|"calls \(\*sync\.Map\)\.Load": /"calls nothing": /' \
    go test -count=1 -run TestBuildersAreTheFrameworks ./internal/route/builder
control "a store changes nothing" internal/route/builder/effects_test.go \
    's/s\.change\(s\.object\(in\.Addr\)\)/_ = in/' \
    go test -count=1 -run TestDeriveReadsEachShape ./internal/route/builder
control "a map's new entry changes nothing" internal/route/builder/effects_test.go \
    's/s\.change\(s\.refers\(in\.Map\)\)/_ = in/' \
    go test -count=1 -run TestDeriveReadsEachShape ./internal/route/builder
control "a copy of a struct has maps of its own" internal/route/builder/effects_test.go \
    's/return s\.part\(load\.X, i\), true/return nil, true/' \
    go test -count=1 -run TestDeriveReadsEachShape ./internal/route/builder
control "an append after a cut slice changes nothing" internal/route/builder/effects_test.go \
    's/sl\.High != nil && sl\.Max == nil/false/' \
    go test -count=1 -run TestDeriveReadsEachShape ./internal/route/builder
control "a change by a function that is given one is lost" internal/route/builder/effects_test.go \
    's/s\.value\(c\.Args\[i\], then\)/_ = then/' \
    go test -count=1 -run TestDeriveReadsEachShape ./internal/route/builder
control "a captured variable that changes is nobody's" internal/route/builder/effects_test.go \
    's/s\.change\(s\.content\(bindings\[i\]\)\)/_ = i/' \
    go test -count=1 -run TestDeriveReadsEachShape ./internal/route/builder
control "a map that may be shared again is a clone" internal/route/builder/effects_test.go \
    's/st\.Addr == obj \|\| len\(s\.refers\(st\.Val\)\) > 0/false/' \
    go test -count=1 -run TestDeriveReadsEachShape ./internal/route/builder
control "a global is the function's own" internal/route/builder/effects_test.go \
    's/s\.do\("changes shared memory"\)/_ = m/' \
    go test -count=1 -run TestDeriveReadsEachShape ./internal/route/builder
control "a refusal is reported by two analyzers" internal/auth/enforce/enforce.go \
    's/\n\treturn ok\n\}\n\n\/\/ Run reports/\n\treturn false \&\& ok\n}\n\n\/\/ Run reports/' \
    go test -count=1 -run TestBuildersAreTheFrameworks ./internal/route/builder
control "a goroutine has no effect" internal/route/builder/effects_test.go \
    's/s\.do\("starts a goroutine"\)//' \
    go test -count=1 -run TestDeriveReadsEachShape ./internal/route/builder
control "a function of a library that isn't known has no effect" internal/route/builder/effects_test.go \
    's/(case !slices\.Contains\(quietPackages[^\n]*\n\t\t)s\.do\("calls " \+ name\)/$1/' \
    go test -count=1 -run TestDeriveReadsEachShape ./internal/route/builder
control "a sort of a slice changes nothing" internal/route/builder/effects_test.go \
    's/"Insert", "Replace", "Reverse", "Sort"/"Insert", "Replace", "Reverse"/' \
    go test -count=1 -run TestDeriveReadsEachShape ./internal/route/builder
control "a panic for a value is none" internal/route/builder/effects_test.go \
    's/if !forNil\(b\) \{/if false {/' \
    go test -count=1 -run TestDeriveReadsEachShape ./internal/route/builder
control "a panic for nil refuses a value" internal/route/builder/effects_test.go \
    's/if !forNil\(b\) \{/if true {/' \
    go test -count=1 -run TestDeriveReadsEachShape ./internal/route/builder
control "a check that may give nil has to be returned" internal/route/builder/derive_test.go \
    's/ok && c\.IsNil\(\)/ok \&\& false \&\& c.IsNil()/' \
    go test -count=1 -run TestDeriveReadsEachShape ./internal/route/builder
control --in-place "a dropped query has no want" testdata/route/builder/queries.go \
    's/(func\(q \*db\.Query\) \{ q\.Where\("status", "=", "live"\) \},) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestADroppedQueryHasNoEffect ./oracle'
control --in-place "a query that is used has nothing new" testdata/route/builder/queries.go \
    's/return q\.WhereEqIf\(true, "status", "live"\)/return q/' \
    sh -c 'cd testdata && go test -count=1 -run TestADroppedQueryHasNoEffect ./oracle'
control --in-place "a response that is dropped is sent" testdata/route/builder/queries.go \
    's/web\.NoContent\(\) (\/\/ want[^\n]*)\n\n\t\t\treturn web\.Text\("the secret"\)/return web.NoContent() $1/' \
    sh -c 'cd testdata && go test -count=1 -run TestADroppedAnswerSendsNothing ./oracle'
control "a check that a column is there is reported" internal/route/builder/builder.go \
    's/\(test \|\| assigned\) && refuses/test \&\& refuses/' \
    go test -count=1 ./builderresult
control "a call that may panic before the last one is reported" internal/route/builder/builder.go \
    's/may = may \|\| b\.Refuses/may = may || n == e \&\& b.Refuses/' \
    go test -count=1 ./builderresult
control "a test that wants a panic has a report" internal/route/builder/builder.go \
    's/\(test \|\| assigned\)/assigned/' \
    go test -count=1 ./builderresult
control "a test that keeps an old value has a report" internal/route/builder/builder.go \
    's/test && assigned \|\| //' \
    go test -count=1 ./builderresult
control "a test that gives a query a wrong column has a report" internal/route/builder/unread.go \
    's/if meant\(pass, call, false\)/if false/' \
    go test -count=1 ./builderresult
control "a deferred answer can be returned" internal/route/builder/builder.go \
    's/case \*ast\.GoStmt, \*ast\.DeferStmt:\n\t\treturn false/case *ast.GoStmt:\n\t\treturn false/' \
    go test -count=1 ./builderresult
control "a function without results returns an answer" internal/route/builder/builder.go \
    's/if returned\(pass, call, stack\)/if returned(pass, call, stack) || true/' \
    go test -count=1 ./builderresult
control "a function that makes a value is given one" internal/route/builder/builder.go \
    's/case b\.Makes:/case false:/' \
    go test -count=1 ./builderresult
control "a dropped response is only a value" internal/route/builder/builder.go \
    's/case b\.Answers:/case false:/' \
    go test -count=1 ./builderresult
control "a group given by name has no effect" internal/route/builder/builder.go \
    's/!ok \|\| !harmlessly\(pass, lit\)/ok \&\& !harmlessly(pass, lit)/' \
    go test -count=1 ./builderresult
control "a group whose function has an effect has none" internal/route/builder/builder.go \
    's/!harmlessly\(pass, lit\)/false \&\& $&/' \
    go test -count=1 ./builderresult
control "a method expression's receiver is its first argument" internal/route/builder/builder.go \
    's/first = 1/first = 0/' \
    go test -count=1 ./builderresult
control "several results of a call are one argument" internal/route/builder/builder.go \
    's/_, several := [^\n]*; several \{/several := false; several {/' \
    go test -count=1 ./builderresult
control "a group may assign to any variable" internal/route/builder/builder.go \
    's/return obj == nil \|\| [^\n]*/return true || obj == nil/' \
    go test -count=1 ./builderresult
control "a group may count" internal/route/builder/builder.go \
    's/case \*ast\.IncDecStmt:\n\t\t\tok = ok && own\(n\.X\)/case *ast.IncDecStmt:/' \
    go test -count=1 ./builderresult
control "a group may send on a channel" internal/route/builder/builder.go \
    's/case \*ast\.SendStmt, /case /' \
    go test -count=1 ./builderresult
control "a group may receive from a channel" internal/route/builder/builder.go \
    's/n\.Op != token\.ARROW/n.Op != token.NOT/' \
    go test -count=1 ./builderresult
control "a group may call any function" internal/route/builder/builder.go \
    's/ok && known && quiet\(pass, n, fn, b\)/ok \&\& (!known || quiet(pass, n, fn, b))/' \
    go test -count=1 ./builderresult
control "a query that nothing reads isn't reported" internal/route/builder/builder.go \
    's/\trunUnread\(pass\)\n//' \
    go test -count=1 ./builderresult
control "a query that is returned is unread" internal/route/builder/unread.go \
    's/ok && !own\[id\]/false \&\& ok \&\& !own[id]/' \
    go test -count=1 ./builderresult
control "a named result is unread" internal/route/builder/unread.go \
    's/if !ok \|\| v\.Kind\(\) != types\.LocalVar[^\n]*/if !ok {/' \
    go test -count=1 ./builderresult
control "a copy of another variable is its own" internal/route/builder/unread.go \
    's/from != nil && pass\.TypesInfo\.Uses\[from\] == v/from != nil/' \
    go test -count=1 ./builderresult
control "an unread chain has to be all builders" internal/route/builder/unread.go \
    's/if !ok \|\| b\.Makes \|\| !quiet\(pass, call, fn, b\) \{/if !ok || b.Makes {/' \
    go test -count=1 ./builderresult
control --in-place "a dropped context has no want" testdata/route/builder/contexts.go \
    's/(log\.Without\(ctx, "plan"\) \},) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestADroppedContextHasNoEffect ./oracle'
control --in-place "a context that is used changes nothing" testdata/route/builder/contexts.go \
    's/return event\.Muted\(ctx\)/return ctx/' \
    sh -c 'cd testdata && go test -count=1 -run TestADroppedContextHasNoEffect ./oracle'
control "a dropped connection isn't reported" internal/route/builder/builder.go \
    's/\(test \|\| assigned\) && refuses/refuses/' \
    go test -count=1 ./builderresult
control "a statement of its own drops nothing" internal/route/builder/builder.go \
    's/\(\*ast\.ExprStmt\)\(nil\), //' \
    go test -count=1 ./builderresult
control "go drops nothing" internal/route/builder/builder.go \
    's/\(\*ast\.GoStmt\)\(nil\), //' \
    go test -count=1 ./builderresult
control "defer drops nothing" internal/route/builder/builder.go \
    's/, \(\*ast\.DeferStmt\)\(nil\)//' \
    go test -count=1 ./builderresult
control "an assignment to _ drops nothing" internal/route/builder/builder.go \
    's/\(\*ast\.AssignStmt\)\(nil\), //' \
    go test -count=1 ./builderresult
control "an assignment to a name drops the value" internal/route/builder/builder.go \
    's/ok && id\.Name == "_"/ok \&\& id.Name != ""/' \
    go test -count=1 ./builderresult
control "the first name of an assignment decides for all" internal/route/builder/builder.go \
    's/assign\.Lhs\[i\]/assign.Lhs[i*0]/' \
    go test -count=1 ./builderresult
control "a call in parentheses isn't a call" internal/route/builder/builder.go \
    's/ast\.Unparen\(e\)\./e./' \
    go test -count=1 ./builderresult
control "a receive is a call" internal/route/builder/builder.go \
    's/(\(\*ast\.CallExpr\)\n\t+if )!ok/$1false \&\& !ok/' \
    go test -count=1 ./builderresult
control "a builder called through a variable has a callee" internal/route/builder/builder.go \
    's/if fn == nil \|\| /if /' \
    go test -count=1 ./builderresult
control "a method of any type with a router's names is a builder" internal/route/builder/builder.go \
    's/Builders\[fn\.Origin\(\)\.FullName\(\)\]/Builders["(*go.laravel.com\/routing.Router)."+fn.Name()]/; s/ \|\| !strings\.HasPrefix\(fn\.Pkg\(\)\.Path\(\), "go\.laravel\.com"\)/ || strings.HasPrefix(fn.Pkg().Path(), "none")/' \
    go test -count=1 ./builderresult
control "the reports of builderresult need rows in SITES.md" internal/sites/sites_test.go \
    's/var silent = \[\]string\{[^}]*\}/var silent = []string{}/' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
control "the routes page shows a dropped result the analyzer doesn't report" docs/routes.md \
    's/WithKey returns a new throttle/WithKey gives a new throttle/' \
    go test -count=1 ./internal/readme
control "the routes page lists a kept result that is dropped" docs/routes.md \
    's/admin := route\.Prefix\("\/admin"\)\n_ = admin/route.Prefix("\/admin")/' \
    go test -count=1 ./internal/readme
# Exclusions of middleware that match none, the middlewareexclusion analyzer.
control "what only a test imports moves a middleware" internal/route/exclusion/exclusion.go \
    's/program\.Facts\(pass\)/append(program.Facts(pass)[:0], pass.AllPackageFacts()...)/' \
    go test -count=1 ./middlewareexclusion
control "a function literal in a test is reported" internal/route/exclusion/exclusion.go \
    's/ \|\| inTest\(pass, call\.Pos\(\)\)//' \
    go test -count=1 ./middlewareexclusion
control "a function that isn't middleware is matched by code" internal/route/exclusion/exclusion.go \
    's/== laravel\+"\/web\.MiddlewareFunc"/!= ""/' \
    go test -count=1 ./middlewareexclusion
control "a method value of another type is read" internal/route/exclusion/exclusion.go \
    's/ \|\| info\.Selections\[sel\]\.Kind\(\) != types\.MethodVal//' \
    go test -count=1 ./middlewareexclusion
control "an argument that is no literal is one" internal/route/exclusion/exclusion.go \
    's/ast\.Unparen\(call\.Args\[0\]\)\.\(\*ast\.FuncLit\); !ok/ast.Unparen(call.Args[0]).(*ast.FuncLit); !ok \&\& false/' \
    go test -count=1 ./middlewareexclusion
control "a middleware that the program uses is excluded" internal/route/exclusion/exclusion.go \
    's/if used\[e\.Name\] \{/if false {/' \
    go test -count=1 ./middlewareexclusion
control "a global stack that is read is kept" internal/route/exclusion/exclusion.go \
    's/if p\.Unsure \{/if false {/' \
    go test -count=1 ./middlewareexclusion
control "an exclusion in a test is reported" internal/route/exclusion/exclusion.go \
    's/if !inTest\(pass, n\.Pos\(\)\) \{/if true {/' \
    go test -count=1 ./middlewareexclusion
control "a literal in Replace is fixed as one in Remove" internal/route/exclusion/exclusion.go \
    's/: take the old middleware out with Remove, and add this one where its order is right/: give it the function that you add as middleware/' \
    go test -count=1 ./middlewareexclusion
control "options in a test build an application" internal/route/exclusion/exclusion.go \
    's/options \&\& !inTest\(pass, n\.Pos\(\)\)/options/' \
    go test -count=1 ./middlewareexclusion
control "a package with the options is the program for its routes" internal/route/exclusion/exclusion.go \
    's/pkg\.Name\(\) != "main" \|\| //' \
    go test -count=1 ./internal/route/exclusion
control "what go test writes is a program for its routes" internal/route/exclusion/exclusion.go \
    's/ \|\| strings\.HasSuffix\(pkg\.Path\(\), "\.test"\)//' \
    go test -count=1 ./internal/route/exclusion
control "a program without an application is one" internal/route/exclusion/exclusion.go \
    's/if !application \{/if false {/' \
    go test -count=1 ./internal/route/exclusion
control "empty options run routes" internal/route/exclusion/exclusion.go \
    's/(\t\t\toptions := [^\n]*\n)/$1\t\t\tp.Application = p.Application || options\n/' \
    go test -count=1 ./internal/route/exclusion
control "another module's exclusion is the user's" internal/route/exclusion/exclusion.go \
    's/if !hint\.Ours\(pass, types\.NewPackage\(e\.Package, ""\)\) \{/if hint.Ours(nil, nil) {/' \
    go test -count=1 ./internal/route/exclusion
control "a function in a variable is known" internal/route/exclusion/exclusion.go \
    's/(case \*types\.Nil:\n\t\treturn true\n)/$1\tcase *types.Var:\n\t\treturn true\n/' \
    go test -count=1 ./internal/route/exclusion
control "a method of an interface is known" internal/route/exclusion/exclusion.go \
    's/return recv == nil \|\| !types\.IsInterface\(recv\.Type\(\)\)/return recv == nil || true/' \
    go test -count=1 ./internal/route/exclusion
control "a package's own function for the stacks is known" internal/route/exclusion/exclusion.go \
    's/return object\.FullName\(\) == .*/return false/' \
    go test -count=1 ./internal/route/exclusion
control "a function that is assigned is known" internal/route/exclusion/exclusion.go \
    's/ \|\| object\.Name\(\) == "Middleware"\)/)/' \
    go test -count=1 ./internal/route/exclusion
control "a method of the global stack reads it" internal/route/exclusion/exclusion.go \
    's/said\[stack\.Sel\] = true/_ = stack/' \
    go test -count=1 ./internal/route/exclusion
control "an exclusion counts only in its own package" internal/route/exclusion/exclusion.go \
    's/ExportPackageFact\(fact\)/ExportPackageFact(\&Fact{Packages: []Package{own}})/' \
    go test -count=1 ./internal/route/exclusion
control "a package of Laravel in another module moves nothing" internal/route/exclusion/exclusion.go \
    's/path == laravel \|\| path == laravel\+"\/middleware"/path == laravel || strings.HasPrefix(path, laravel+"\/")/' \
    go test -count=1 ./internal/route/exclusion
# The parameters of a named route's URL, the routeurl analyzer.
control "a named route's function in a variable has a callee" internal/route/params/params.go \
    's/fn == nil \|\| //' \
    go test -count=1 ./routeurl
control "any function named Route takes a named route's parameters" internal/route/params/params.go \
    's/functions\[fn\.FullName\(\)\]/functions[generator+fn.Name()]/' \
    go test -count=1 ./routeurl
control "a method expression's parameters start with the route's name" internal/route/params/params.go \
    's/pass\.TypesInfo\.TypeOf\(call\.Fun\)\.\(\*types\.Signature\)/fn.Signature()/' \
    go test -count=1 ./routeurl
control "a value alone needs a name" internal/route/params/params.go \
    's/< first\+2/< first+1/' \
    go test -count=1 ./routeurl
control "models need names" internal/route/params/params.go \
    's/ \|\| !isString\(pass\.TypesInfo, call\.Args\[first\]\)//' \
    go test -count=1 ./routeurl
control "a name without a value passes" internal/route/params/params.go \
    's/len\(params\)%2 != 0/len(params) == 0/' \
    go test -count=1 ./routeurl
control "the names are read before the count" internal/route/params/params.go \
    's/len\(params\)%2 != 0/$& \&\& isString(pass.TypesInfo, params[len(params)-1])/' \
    go test -count=1 ./routeurl
control "the names after the second aren't read" internal/route/params/params.go \
    's/\n\t\t\t\tcontinue\n/\n\t\t\t\treturn\n/' \
    go test -count=1 ./routeurl
control "a name after one that isn't a string is reported" internal/route/params/params.go \
    's/\}\n\n\t\t\treturn\n/}\n/' \
    go test -count=1 ./routeurl
control "a wrong name is reported at its call" internal/route/params/params.go \
    's/ReportRangef\(params\[i\]/ReportRangef(call/' \
    go test -count=1 ./routeurl
control "a type defined as a string can be a name" internal/route/params/params.go \
    's/info\.TypeOf\(e\), types/info.TypeOf(e).Underlying(), types/' \
    go test -count=1 ./routeurl
control "a nil name has no text" internal/printed/printed.go \
    's/if tv\.IsNil\(\)/if false \&\& tv.IsNil()/' \
    go test -count=1 ./routeurl
control "a name in a variable has a text" internal/printed/printed.go \
    's/tv\.Value == nil \|\| //' \
    go test -count=1 ./routeurl
control "a name with a String method is printed as its text" internal/printed/printed.go \
    's/ \|\| types\.NewMethodSet\(tv\.Type\)\.Len\(\) > 0//' \
    go test -count=1 ./routeurl
control "a name of a type defined as a string has no text" internal/printed/printed.go \
    's/constant\.StringVal\(tv\.Value\), true/constant.StringVal(tv.Value), false/' \
    go test -count=1 ./routeurl
control "a bool has no text" internal/printed/printed.go \
    's/types\.IsInteger\|types\.IsBoolean/types.IsInteger/' \
    go test -count=1 ./routeurl
control "a float is printed as a whole number" internal/printed/printed.go \
    's/types\.IsInteger\|types\.IsBoolean/types.IsNumeric|types.IsBoolean/' \
    go test -count=1 ./routeurl
control "a function that takes a named route's parameters isn't read" internal/route/params/params.go \
    's/\n\t"go\.laravel\.com\/web\.RedirectRoute": [^\n]*//' \
    go test -count=1 -run TestFunctionsAreTheFrameworks ./internal/route/params
control "the analyzer's words of a name without a value differ from the framework's" internal/route/params/params.go \
    's/give the parameters as names and values in pairs/give the parameters in pairs/' \
    go test -count=1 -run TestParametersAreReadAsTheFrameworkDoes ./internal/route/params
control "the analyzer's words of a name that isn't a string differ from the framework's" internal/route/params/params.go \
    's/the parameter name %v/the name %v/' \
    go test -count=1 -run TestParametersAreReadAsTheFrameworkDoes ./internal/route/params
control --in-place "the want of a route's parameter isn't what the framework says" testdata/route/params/params.go \
    's/the parameter name 97 isn/the parameter name a isn/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control --in-place "parameters that only some routes refuse in these words have a want" testdata/route/params/params.go \
    's/urls\.Route\(ctx, name, 1, 2\)/$& \/\/ want `the parameter name 1 isn.t a string`/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control --in-place "parameters that no route takes are fine" testdata/route/params/params.go \
    's/urls\.Route\(ctx, name, id\)/urls.Route(ctx, name, 1, 2)/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control "the routes page shows a report on parameters the analyzer doesn't give" docs/routes.md \
    's/the parameter name 2 isn/the parameter 2 isn/' \
    go test -count=1 ./internal/readme
control "the routes page lists parameters as silent that report" docs/routes.md \
    's/urls\.Route\(r, "posts\.show", params\.\.\.\)/urls.Route(r, "posts.show", "post", 1, "tab")/' \
    go test -count=1 ./internal/readme
# A named route's URL without a parameter that the route needs, routeurl too.
control "a package's named routes aren't a fact" internal/route/named/named.go \
    's/\tpass\.ExportPackageFact\(fact\)\n//' \
    go test -count=1 ./routeurl
control "a package has only its own named routes and those of its imports" internal/route/named/named.go \
    's/packages\[p\.Path\] = p\n/if p.Path == f.Package.Path() {\n\t\t\t\tpackages[p.Path] = p\n\t\t\t}\n/' \
    go test -count=1 -run TestFactHasTheRoutesOfIndirectImports ./internal/route/named
control "a test's application is the program's" internal/route/named/named.go \
    's/ \|\| test \|\| !g\.Test/ || true/' \
    go test -count=1 ./routeurl
control "a test's named routes count for every call" internal/route/named/named.go \
    's/r\.Test && !test \|\| //' \
    go test -count=1 ./routeurl
control "what only a test imports names a route" internal/route/named/named.go \
    's/gather\(program\.Facts\(pass\), own\)/gather(append(program.Facts(pass)[:0], pass.AllPackageFacts()...), own)/' \
    go test -count=1 ./routeurl
control "a call in a test has only the routes of the program" internal/route/named/named.go \
    's/gather\(pass\.AllPackageFacts\(\), own\)/gather(program.Facts(pass), own)/' \
    go test -count=1 ./routeurl
control "a call in a test is one of the program" internal/route/named/named.go \
    's/certain\[c\.test\], c\.test/certain[false], false/' \
    go test -count=1 ./routeurl
control "a route that may have the name is passed over" internal/route/named/named.go \
    's/(if !certain\[r\.Function\] \{\n\t+)return ""/$1continue/' \
    go test -count=1 ./routeurl
control "a router that a function is given has no prefix of names" internal/route/named/named.go \
    's/!certain\[r\.Function\]/r.Function == ""/' \
    go test -count=1 ./routeurl
control "a route whose name ends another's has that name" internal/route/named/named.go \
    's/r\.Name != c\.Name/false/' \
    go test -count=1 ./routeurl
control "a route's name is whole when its function isn't known" internal/route/named/named.go \
    's/!strings\.HasSuffix\(c\.Name, r\.Name\)/c.Name != r.Name/' \
    go test -count=1 ./routeurl
control "a parameter that one of two routes needs is missing" internal/route/named/named.go \
    's/ \|\| !slices\.Contains\(r\.Needs, param\)//' \
    go test -count=1 ./routeurl
control "a parameter that is given is missing" internal/route/named/named.go \
    's/slices\.Contains\(given, param\)/len(given) == 0/' \
    go test -count=1 ./routeurl
control "the names that the framework gives its own routes are read" internal/route/named/named.go \
    's/if p\.Path == laravel \|\| [^!\n]*!/if !/' \
    go test -count=1 ./routeurl
control "a literal given to an application has no router" internal/route/named/named.go \
    's/\t\t\town\(e\.Type, name\)\n//' \
    go test -count=1 ./routeurl
control "a function in parentheses isn't given to an application" internal/route/named/named.go \
    's/ast\.Unparen\(e\)\.\(type\)/e.(type)/' \
    go test -count=1 ./routeurl
control "a function given to an application by its name isn't read" internal/route/named/named.go \
    's/\t\t\tid = e\n/\t\t\t_ = e\n/' \
    go test -count=1 ./routeurl
control "a method or another package's function given to an application isn't read" internal/route/named/named.go \
    's/\t\t\tid = e\.Sel\n/\t\t\t_ = e\n/' \
    go test -count=1 ./routeurl
control "the functions of laravel.Routes aren't given a router" internal/route/named/named.go \
    's/laravel\+"\.Routes"/laravel+".Router"/' \
    go test -count=1 ./routeurl
control "a laravel.Routes without keys isn't read" internal/route/named/named.go \
    's/(\t+)e = pair\.Value\n\t+\}\n\t+hand\(e\)\n/$1hand(pair.Value)\n\t\t\t\t}\n/' \
    go test -count=1 ./routeurl
control "the functions of a Registrar aren't given a router" internal/route/named/named.go \
    's/, registrar\)/, "?")/' \
    go test -count=1 ./routeurl
control "a call through a variable has a callee that may be a Registrar's" internal/route/named/named.go \
    's/fn != nil && strings/strings/' \
    go test -count=1 ./routeurl
control "a route without a name is read as one with a name" internal/route/named/named.go \
    's/r\.Name != ""/true/' \
    go test -count=1 ./routeurl
control "a route that the table has may have any parameters" internal/route/named/named.go \
    's/if known\[n\.at\]/if false/' \
    go test -count=1 ./routeurl
control "the routes of a Resource have no names" internal/route/named/named.go \
    's/method != "Resource" && //' \
    go test -count=1 ./routeurl
control "the routes of a Singleton have no names" internal/route/named/named.go \
    's/ && method != "Singleton"//' \
    go test -count=1 ./routeurl
control "a resource's name keeps its slashes" internal/route/named/named.go \
    's/strings\.Trim\(resource, "\/"\)/resource/' \
    go test -count=1 ./routeurl
control "a generator has the application's routes" internal/route/params/params.go \
    's/ \|\| fn\.Signature\(\)\.Recv\(\) != nil//' \
    go test -count=1 ./routeurl
control "one call that gives all the arguments has a name's" internal/route/params/params.go \
    's/len\(call\.Args\) < first \{/false {/' \
    go test -count=1 ./routeurl
control "a URL's name is before its context" internal/route/params/params.go \
    's/min\(1, first-1\)/0/' \
    go test -count=1 ./routeurl
control "every URL reserves the parameters of a signed one" internal/route/params/params.go \
    's/ \|\| !strings\.Contains\(fn\.Name\(\), "Signed"\)//' \
    go test -count=1 ./routeurl
control "a signed URL may be given its signature" internal/route/params/params.go \
    's/\{"signature", "expires"\}/{"expires"}/' \
    go test -count=1 ./routeurl
control "a signed URL may be given its time" internal/route/params/params.go \
    's/\{"signature", "expires"\}/{"signature"}/' \
    go test -count=1 ./routeurl
control "a URL that expires has no parameter for it" internal/route/params/params.go \
    's/strings\.HasPrefix\(fn\.Name\(\), "Temporary"\)/false/' \
    go test -count=1 ./routeurl
control "every signed URL has a parameter for its time" internal/route/params/params.go \
    's/strings\.HasPrefix\(fn\.Name\(\), "Temporary"\)/true/' \
    go test -count=1 ./routeurl
control "a urls.Params in parentheses isn't one" internal/route/params/params.go \
    's/ast\.Unparen\(params\[0\]\)/params[0]/' \
    go test -count=1 ./routeurl
control "any map is a urls.Params" internal/route/params/params.go \
    's/!ok \|\| types\.TypeString[^{]*\{/!ok {/' \
    go test -count=1 ./routeurl
control "a name in a urls.Params that it can't read is none" internal/route/params/params.go \
    's/(pair\.Key\)\n\t+if )!ok/$1false \&\& !ok/' \
    go test -count=1 ./routeurl
control "a name without a value is in a pair" internal/route/params/params.go \
    's/\tif len\(params\)%2 != 0 \{\n\t\treturn nil, false\n\t\}\n//' \
    go test -count=1 ./routeurl
control "a model of a type defined as a string is a name" internal/route/params/params.go \
    's/\t\tif !isString\(info, params\[i\]\) \{\n\t\t\treturn nil, false\n\t\t\}\n//' \
    go test -count=1 ./routeurl
control "a name in a variable is none" internal/route/params/params.go \
    's/(Text\(info, params\[i\]\)\n\t+if )!ok/$1false \&\& !ok/' \
    go test -count=1 ./routeurl
control "nil is a parameter's value" internal/route/params/params.go \
    's/return tv\.IsNil\(\)/return false/' \
    go test -count=1 ./routeurl
control "an empty text is a parameter's value" internal/route/params/params.go \
    's/constant\.StringVal\(tv\.Value\) == ""/false/' \
    go test -count=1 ./routeurl
control "a number is an empty text" internal/route/params/params.go \
    's/tv\.Value\.Kind\(\) == constant\.String && //' \
    go test -count=1 ./routeurl
control "an empty text with a String method prints nothing" internal/route/params/params.go \
    's/ && types\.NewMethodSet\(tv\.Type\)\.Len\(\) == 0//' \
    go test -count=1 ./routeurl
control "a URL needs a route's optional parameter" internal/route/table/table.go \
    's/return strings\.Contains\(paths\[0\]/return false \&\& strings.Contains(paths[0]/' \
    go test -count=1 ./routeurl
control "a URL needs none of a route's parameters" internal/route/table/table.go \
    's/ && !strings\.Contains\(paths\[len\(paths\)-1\]\+"\/", segment\)//' \
    go test -count=1 ./routeurl
control "a URL needs none of the parameters of a domain" internal/route/table/table.go \
    's/strings\.Contains\(paths\[0\]\+"\/", segment\) && //' \
    go test -count=1 ./routeurl
control "a router that a call of two results gives is the function's own" internal/route/table/table.go \
    's/\tfor i := range values \{\n[^\n]*\n\t\}\n//' \
    go test -count=1 ./routeurl
control "the router that a function is given isn't its parameter" internal/route/table/table.go \
    's/\t\t\tunknown\.from = v\n//' \
    go test -count=1 ./routeurl
control "a function of an application's shape is given no router" internal/route/named/named.go \
    's/takesRouter\(fn\) \{\n/false \&\& $&/' \
    go test -count=1 ./routeurl
control "a function that returns an error has the shape" internal/route/named/named.go \
    's/fn\.Signature\(\)\.Results\(\)\.Len\(\) == 0 && //' \
    go test -count=1 ./routeurl
control "a function with a router and anything has the shape" internal/route/named/named.go \
    's/ && types\.TypeString\(params\.At\(1\)[^\n]*//' \
    go test -count=1 ./routeurl
control "a function that the package calls is given the application's router" internal/route/named/named.go \
    's/\t\t\t\tp\.Used = append\(p\.Used, fn\.FullName\(\)\)\n//' \
    go test -count=1 ./routeurl
control "a function that a test uses is used by the program" internal/route/named/named.go \
    's/ && !inTest\(pass, n\.Pos\(\)\) \{\n(\t+p\.Used)/ {\n$1/' \
    go test -count=1 ./routeurl
control "a use of a function in one package says nothing" internal/route/named/named.go \
    's/delete\(shaped, function\)/_ = function/' \
    go test -count=1 ./routeurl
control "the calls don't tell of a prefix of names" internal/route/named/named.go \
    's/ \|\| !prefixed\[function\]/ || true/' \
    go test -count=1 ./routeurl
control "a call to a route's own name tells of a prefix" internal/route/named/named.go \
    's/start == "" \|\| r\.Open/r.Open/' \
    go test -count=1 ./routeurl
control "a helper's route tells of a prefix that the program gives" internal/route/named/named.go \
    's/ \|\| joins\(start, prefixes\)//' \
    go test -count=1 ./routeurl
control "a prefix that isn't a constant isn't one of a helper's" internal/route/named/named.go \
    's/slices\.Contains\(prefixes, ""\) \|\| //' \
    go test -count=1 ./routeurl
control "a test's prefix is one of the program" internal/route/named/named.go \
    's/ && !inTest\(pass, n\.Pos\(\)\) \{\n(\t+prefix, _)/ {\n$1/' \
    go test -count=1 ./routeurl
control "a helper's route tells of no prefix" internal/route/named/named.go \
    's/functions = slices\.AppendSeq\(functions, maps\.Keys\(shaped\)\)/return nil/' \
    go test -count=1 ./routeurl
control "a test's routes hide a prefix of names" internal/route/named/named.go \
    's/case r\.Test \|\| !ends/case !ends/' \
    go test -count=1 ./routeurl
control "only one prefix may be before a name" internal/route/named/named.go \
    's/joins\(rest, parts\)$/rest == \"\"/m' \
    go test -count=1 ./routeurl
control "a name that isn't a constant tells of a prefix" internal/route/named/named.go \
    's/ \|\| r\.Open:/:/' \
    go test -count=1 ./routeurl
control "urls.Has doesn't tell of a prefix" internal/route/params/params.go \
    's/== "go\.laravel\.com\/urls\.Has"/== "?"/' \
    go test -count=1 ./routeurl
control "one call that gives all the arguments of urls.Has has a name's" internal/route/params/params.go \
    's/ && len\(call\.Args\) == 2//' \
    go test -count=1 ./routeurl
control "a call below a route isn't reported" internal/route/named/named.go \
    's/if len\(below\) > 0 \{/if false {/' \
    go test -count=1 ./routeurl
control "a second route of a name repeats the calls" internal/route/named/named.go \
    's/r\.Test \|\| named\[r\.Name\]/r.Test/' \
    go test -count=1 ./routeurl
control "a call that its own package reports is reported at the route" internal/route/named/named.go \
    's/ \|\| slices\.Contains\(reported, c\)//' \
    go test -count=1 ./routeurl
control "a package's own call is reported at the route too" internal/route/named/named.go \
    's/\t\t\tif !c\.test \{\n[^\n]*\n\t\t\t\}\n//; s/p\.Path == path \|\| //' \
    go test -count=1 ./routeurl
control "a route is given a call of another" internal/route/named/named.go \
    's/ \|\| c\.Name != r\.Name//' \
    go test -count=1 ./routeurl
control "a call whose parameters aren't read gives none" internal/route/named/named.go \
    's/if !c\.Read \{/if false {/' \
    go test -count=1 ./routeurl
control "a call in a test is a fact" internal/route/named/named.go \
    's/if !c\.test \{\n(\t+p\.Calls)/{\n$1/' \
    go test -count=1 ./routeurl
control "a report has only the calls of the first parameter" internal/route/named/named.go \
    's/range r\.Needs \{\n(\t+if at)/range r.Needs[:1] {\n$1/' \
    go test -count=1 ./routeurl
control "a call's place has no package" internal/route/named/named.go \
    's/, c\.Package, c\.File/, "", c.File/' \
    go test -count=1 ./routeurl
# A signed link in a program that never verifies a signature.
control "a signed link with a check in another package is reported" internal/route/signature/signature.go \
    's/fact\.Checked = fact\.Checked \|\| imported\.Checked/_ = imported.Checked/' \
    go test -count=1 ./internal/route/signature
control "a check of a signature is missed" internal/route/signature/signature.go \
    's/ \|\| checks\(pass\.TypesInfo\.Uses\[n\]\)//' \
    go test -count=1 ./internal/route/signature
control "a check by an interface's name is missed" internal/route/signature/signature.go \
    's/return obj\.Name\(\) == "HasValidSignature" \|\|/return obj.Name() == "Nothing" ||/' \
    go test -count=1 ./internal/route/signature
control "any Verify of an interface checks a signature" internal/route/signature/signature.go \
    's/ && signature\.Params\(\)\.At\(0\)\.Type\(\)\.String\(\) == "\*net\/url\.URL"//' \
    go test -count=1 ./internal/route/signature
control "a method of a type of its own checks a signature" internal/route/signature/signature.go \
    's/ \|\| !types\.IsInterface\(signature\.Recv\(\)\.Type\(\)\)//' \
    go test -count=1 ./internal/route/signature
control "a signature that is read by itself is missed" internal/route/signature/signature.go \
    's/== "signature"\n/== "no signature"\n/' \
    go test -count=1 ./internal/route/signature
control "a signed link to a route of another program is reported" internal/route/signature/signature.go \
    's/\treturn found\n\}\n\n\/\/ guarded/\treturn true || found\n}\n\n\/\/ guarded/' \
    go test -count=1 ./internal/route/signature
control "a signed link in a test is reported" internal/route/signature/signature.go \
    's/if inTest\(pass, n\.Pos\(\)\) \{\n\t\t\t\treturn true\n\t\t\t\}/_ = inTest(pass, n.Pos())/' \
    go test -count=1 ./routeurl
control "a test binary has a report on signed links" internal/route/signature/signature.go \
    's/ \|\| strings\.HasSuffix\(pass\.Pkg\.Path\(\), "\.test"\)//' \
    go test -count=1 ./routeurl
control "a package that isn't main has a report on signed links" internal/route/signature/signature.go \
    's/ \|\| pass\.Pkg\.Name\(\) != "main"//' \
    go test -count=1 ./internal/route/signature
control "a text with the word signature is missed" internal/route/signature/signature.go \
    's/path != "" && strings\.Contains\(text, "signature"\)/path != "" \&\& text == ""/' \
    go test -count=1 ./internal/route/signature
control "a tag with the word signature is missed" internal/route/signature/signature.go \
    's/if n\.Tag != nil \{/if false {/' \
    go test -count=1 ./internal/route/signature
control "a text with the word signature in another module counts" internal/route/signature/signature.go \
    's/slices\.Contains\(fact\.Reading, module\(pass\)\)/len(fact.Reading) > 0/' \
    go test -count=1 ./routeurl
control "a signed link to a route behind a login is reported" internal/route/signature/signature.go \
    's/r\.Guarded \|\| //' \
    go test -count=1 ./internal/route/signature
control "a signed link to a route of a router behind a login is reported" internal/route/signature/signature.go \
    's/ \|\| f\.guarded\(r\.Function, map\[string\]bool\{\}\)//' \
    go test -count=1 ./internal/route/signature
control "what only a test imports signs a link" internal/route/signature/signature.go \
    's/program\.Facts\(pass\)/append(program.Facts(pass)[:0], pass.AllPackageFacts()...)/' \
    go test -count=1 ./routeurl
control "a function that a guarded one calls is open" internal/route/signature/signature.go \
    's/ \|\| f\.guarded\(g\.From, seen\)\)/)/' \
    go test -count=1 ./internal/route/signature
control "a middleware of the application guards no signed link" internal/route/guard/guard.go \
    's/return !ok \|\| [^\n]*/return ok \&\& named.Obj().Pkg().Path() == "go.laravel.com\/auth"/' \
    go test -count=1 ./internal/route/signature
control "any middleware guards a signed link" internal/route/guard/guard.go \
    's/return !ok \|\| [^\n]*/return !ok || named != nil/' \
    go test -count=1 ./internal/route/signature
control "a route that is kept has no guard later" internal/route/signature/signature.go \
    's/g\.Around\(stack, true\)/g.Around(stack, false)/' \
    go test -count=1 ./internal/route/signature
control "a router that isn't known has no guard" internal/route/guard/guard.go \
    's/if !ok \{\n\t\treturn true\n\t\}\n\tv, ok/if !ok {\n\t\treturn false\n\t}\n\tv, ok/' \
    go test -count=1 ./internal/route/signature
control "a function in a variable is given an open router" internal/route/guard/guard.go \
    's/case \*ast\.AssignStmt, \*ast\.ValueSpec:\n\t\t\t\treturn true/case *ast.AssignStmt, *ast.ValueSpec:/' \
    go test -count=1 ./internal/route/signature
control "a method of an interface gives no router on" internal/route/guard/guard.go \
    's/return "\)\." \+ fn\.Name\(\)/return fn.FullName()/' \
    go test -count=1 ./internal/route/signature
control --in-place "the want of a call below a route has another place" testdata/route/named/routes/routes.go \
    's/handlers\\\.go:25/handlers\\.go:26/' \
    sh -c 'cd testdata && go test -count=1 -run TestTheCallsBelowARouteFail ./oracle'
control --in-place "a call below a route has no want" testdata/route/named/handlers/handlers.go \
    's/"orders\.show", "order", 1\)/"orders.show")/' \
    sh -c 'cd testdata && go test -count=1 -run TestTheCallsBelowARouteFail ./oracle'
control "the words of a call's place need a row in SITES.md" internal/sites/sites_test.go \
    's/ "routes",//' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
control --in-place "the want of a missing parameter isn't what the framework says" testdata/route/named/named.go \
    's/missing the "year" parameter/missing the "month" parameter/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control --in-place "a URL without a parameter has no want" testdata/route/named/named.go \
    's/urls\.Route\(ctx, "archive", "year", 2026\)/urls.Route(ctx, "archive")/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control "the routes page shows a missing parameter that the analyzer doesn't give" docs/routes.md \
    's/missing the "comment" parameter/missing the "post" parameter/' \
    go test -count=1 ./internal/readme
control "the routes page lists a URL as silent that lacks a parameter" docs/routes.md \
    's/func Admin\(route \*routing\.Router\) \{/func Admin(route *routing.Router, _ *config.Config) {/' \
    go test -count=1 ./internal/readme
control "a struct type in parentheses isn't unwrapped" modeltag/modeltag.go \
    's/ast\.Unparen\(spec\.Type\)\.\(\*ast\.StructType\)/spec.Type.(*ast.StructType)/' \
    go test -count=1 ./modeltag
control "the tag oracle skips a struct type in parentheses" testdata/oracle/model_tag_test.go \
    's/ast\.Unparen\(spec\.Type\)\.\(\*ast\.StructType\)/spec.Type.(*ast.StructType)/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsOnExactlyTheTagsReported ./oracle'
control "an area leaves out a group of cases" testdata/oracle/database_test.go \
    's/"database\/list\.Ins": .*\n//' \
    sh -c 'cd testdata && go test -count=1 ./oracle'
control "a declaration whose wants all run is named in unrun" testdata/oracle/wants_test.go \
    's/"database\/list\.later"/$&, "database\/list.Ins"/' \
    sh -c 'cd testdata && go test -count=1 ./oracle'
control --in-place "a statement no test runs" internal/model/check/check.go \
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
# The forms that web.Request is given: their Authorize methods, and the
# destinations of BindInto and the like.
control "a form's Authorize method may have any signature" internal/validation/form/authorize.go \
    's/if !authorizes\(method\) \{/if false {/' \
    go test -count=1 ./webform
control "a struct inside a form may authorize the request" internal/validation/form/authorize.go \
    's/\t\tif at\.nested \{/\t\tif false {/' \
    go test -count=1 ./webform
control "no form authorizes the request" internal/validation/form/authorize.go \
    's/\t\tif at\.nested \{/\t\tif true {/' \
    go test -count=1 ./webform
control "an Authorize method that a form has from an embedded struct is its own" internal/validation/form/authorize.go \
    's/\(own \|\| !runsAuthorize\(t, nil\)\)/(own || true)/' \
    go test -count=1 ./webform
control "an Authorize method that a form has from another type is no problem" internal/validation/form/authorize.go \
    's/\(own \|\| !runsAuthorize\(t, nil\)\)/own/' \
    go test -count=1 ./webform
control "a struct seen at the top level is seen inside the form" internal/validation/form/authorize.go \
    's/s\.nested == at\.nested && //' \
    go test -count=1 ./webform
control "a list is no part of a form" internal/validation/form/authorize.go \
    's/ && !at\.nested \{/ \&\& false {/' \
    go test -count=1 ./webform
control "a pointer is inside a form" internal/validation/form/authorize.go \
    's/; !ok && !at\.nested \{/; (true || ok) \&\& !at.nested {/' \
    go test -count=1 ./webform
control "the walk for Authorize methods goes into a Sometimes as a struct" internal/validation/form/authorize.go \
    's/value := sometimesValue\(t\); value != nil/value := sometimesValue(t); false \&\& value != nil/' \
    go test -count=1 ./webform
control "a type parameter has no field of an authorized form" internal/validation/form/authorize.go \
    's/if isOpen\(t\) && !w\.declared \{/if false {/' \
    go test -count=1 ./webform
control "a type parameter hides the Authorize method that a generic type declares after it" internal/validation/form/authorize.go \
    's/if isOpen\(t\) && !w\.declared \{/if isOpen(t) {/' \
    go test -count=1 ./webform
control "a type argument's Authorize method is at the generic type's field" internal/validation/form/authorize.go \
    's/if w\.declared \|\| f\.Origin\(\) == f \{/if true {/' \
    go test -count=1 ./webform
control "a generic type's own Authorize problem is at the field around it" internal/validation/form/authorize.go \
    's/if d\.found != nil \{/if false {/' \
    go test -count=1 ./webform
control "a nested struct is reported where it is embedded" internal/validation/form/authorize.go \
    's/Web: nestedMethod, Places: places\(at\.named\)/Web: nestedMethod, Places: places(at.field)/' \
    go test -count=1 ./webform
control "a generic type's Authorize method is reported for each instance" internal/validation/form/form.go \
    's/\{method\.Origin\(\)\}, along/{method}, along/' \
    go test -count=1 ./webform
control "a method that an embedded type of another package gives is at the call" internal/validation/form/form.go \
    's/along\(t, index\[:len\(index\)-1\]\)/along(t, index[:0])/' \
    go test -count=1 ./webform
control "a mistake of another package is reported at one of its places" internal/validation/entry/entry.go \
    's/at = name\{mistake\}/at, mistake = name{mistake}, found.Places[0]/' \
    go test -count=1 ./webform
control "an embedded struct with a name in its tag authorizes the request" internal/validation/form/authorize.go \
    's/isStruct && \(name == "" \|\| name == "-"\)/isStruct \&\& name != "no"/' \
    go test -count=1 ./webform
control "an unexported embedded struct authorizes the request" internal/validation/form/authorize.go \
    's/f\.Embedded\(\) && f\.Exported\(\) && isStruct/f.Embedded() \&\& isStruct/' \
    go test -count=1 ./webform
control "a field of a struct type is embedded" internal/validation/form/authorize.go \
    's/return f\.Embedded\(\) && f\.Exported\(\) && isStruct/return f.Exported() \&\& isStruct/' \
    go test -count=1 ./webform
control "an unexported embedded struct has no Authorize method" internal/validation/form/authorize.go \
    's/if f\.Exported\(\) \|\| !holdsAuthorize\(inner, nil\) \{/if true {/' \
    go test -count=1 ./webform
control "every unexported embedded struct has an Authorize method" internal/validation/form/authorize.go \
    's/if f\.Exported\(\) \|\| !holdsAuthorize\(inner, nil\) \{/if f.Exported() {/' \
    go test -count=1 ./webform
control "a type with two embedded Authorize methods has none" internal/validation/form/authorize.go \
    's/if f\.Embedded\(\) && holdsAuthorize/if false \&\& holdsAuthorize/' \
    go test -count=1 ./webform
control "the Authorize method of a field is the struct's" internal/validation/form/authorize.go \
    's/if f\.Embedded\(\) && holdsAuthorize/if holdsAuthorize/' \
    go test -count=1 ./webform
control "an unexported embedded interface is any type" internal/validation/form/authorize.go \
    's/case !f\.Exported\(\) && isInterface:/case false:/' \
    go test -count=1 ./webform
control "an unexported embedded type may have an Authorize method" internal/validation/form/authorize.go \
    's/case !f\.Exported\(\):/case false:/' \
    go test -count=1 ./webform
control "an embedded list may have an Authorize method" internal/validation/form/authorize.go \
    's/case !isInterface:/case false:/' \
    go test -count=1 ./webform
control "an embedded list always has an Authorize method" internal/validation/form/authorize.go \
    's/case method == nil:/case false:/' \
    go test -count=1 ./webform
control "a list inside an unexported embedded struct has an Authorize method" internal/validation/form/authorize.go \
    's/if !ok \{\n\t\treturn false/if !ok {\n\t\treturn true/' \
    go test -count=1 ./webform
control "an embedded interface's Authorize method may have any signature" internal/validation/form/authorize.go \
    's/case !authorizes\(method\):/case false:/' \
    go test -count=1 ./webform
control "an embedded interface inside a form authorizes the request" internal/validation/form/authorize.go \
    's/case at\.nested:/case false:/' \
    go test -count=1 ./webform
control "an embedded interface never authorizes the request" internal/validation/form/authorize.go \
    's/case at\.nested:/case true:/' \
    go test -count=1 ./webform
control "the Authorize method of an embedded interface is the form's" internal/validation/form/authorize.go \
    's/, seen\) \|\| runsInterface\(f\) \{/, seen) {/' \
    go test -count=1 ./webform
control "the framework finds the Authorize method of an unexported interface" internal/validation/form/authorize.go \
    's/if !f\.Embedded\(\) \|\| !f\.Exported\(\) \|\| !types/if !f.Embedded() || !types/' \
    go test -count=1 ./webform
control "the Authorize method of an interface's field is embedded" internal/validation/form/authorize.go \
    's/if !f\.Embedded\(\) \|\| !f\.Exported\(\) \|\| !types/if !f.Exported() || !types/' \
    go test -count=1 ./webform
control "the structs that an embedded struct embeds run no Authorize method" internal/validation/form/authorize.go \
    's/ && runsAuthorize\(deref/ \&\& false \&\& runsAuthorize(deref/' \
    go test -count=1 ./webform
control "a call of web.Request gets out of a pointer to itself" internal/validation/form/bind.go \
    's/if contains\(pointers, t\) \{\n\t\t\treturn true/if contains(pointers, t) {\n\t\t\treturn false/' \
    go test -count=1 ./webform
control "an Authorize problem has the words of another" internal/validation/form/form.go \
    's/case p\.Web != "":/case false:/' \
    go test -count=1 ./webform
control "validationform reports an Authorize method" validationform/validationform.go \
    's/return p\.Web == ""/return true/' \
    go test -count=1 ./validationform
control "webform reports every problem of a form" webform/webform.go \
    's/return p\.Web != ""/return true/' \
    go test -count=1 ./webform
control "a conversion of nil is a pointer to a form" internal/web/destination/destination.go \
    's/null = isNil\(.*\)/null = false/' \
    go test -count=1 ./webform
control "a call with a nil is nil" internal/web/destination/destination.go \
    's/if ok && info\.Types\[call\.Fun\]\.IsType\(\) \{/if ok \&\& len(call.Args) > 0 {/' \
    go test -count=1 ./webform
control "a destination in an interface is known" internal/web/destination/destination.go \
    's/case \*types\.Interface:\n\t\treturn ""/case *types.Interface:/' \
    go test -count=1 ./webform
control "a call that validates takes a pointer to anything" internal/web/destination/destination.go \
    's/!null && \(ok \|\| binds\)/!null \&\& (true || ok)/' \
    go test -count=1 ./webform
control "a call that binds needs a struct" internal/web/destination/destination.go \
    's/!null && \(ok \|\| binds\)/!null \&\& ok/' \
    go test -count=1 ./webform
control "a call that binds needs a pointer to a struct in the words of Validate" internal/web/destination/destination.go \
    's/\tif binds \{\n/\tif false {\n/' \
    go test -count=1 ./webform
control "QueryInto needs a destination in the words of Validate" internal/web/destination/destination.go \
    's/op = "Query"/op = "Validate"/' \
    go test -count=1 ./webform
control "validation.Validate needs a destination in the words of web.Request" internal/web/destination/destination.go \
    's/(CutPrefix\(g\.Function, request\)\n\t\tif) !ok \{/$1 false \&\& !ok {/' \
    go test -count=1 ./webform
control "a type argument is the destination" internal/web/destination/destination.go \
    's/t = types\.NewPointer\(t\)/_ = types.NewPointer(t)/' \
    go test -count=1 ./webform
control "a destination whose words aren't known is reported" internal/web/destination/destination.go \
    's/; words != "" \{/; words != "?" {/' \
    go test -count=1 ./webform
control --lean "the Lean model calls every Authorize method" proof/Main.lean \
    's/method := ← (j\.getObjValAs\? \(Option Bool\) "method")/method := (← $1).map fun _ => true/' \
    go test -tags leanmodel -count=1 -run TestAuthorizeWalkAgreesWithLean ./internal/validation/form
control "the Lean model agrees with a struct seen at the top level being seen inside the form" internal/validation/form/authorize.go \
    's/s\.nested == at\.nested && //' \
    go test -tags leanmodel -count=1 -run TestAuthorizeWalkAgreesWithLean ./internal/validation/form
control "generated forms pass with an Authorize method of any signature" internal/validation/form/authorize.go \
    's/if !authorizes\(method\) \{/if false {/' \
    go test -tags schemaoracle -count=1 -run TestWalkAgreesWithTheFramework ./internal/validation/form
control --in-place "the want of an Authorize method isn't what the framework says" testdata/web/authorize/authorize.go \
    's/so Laravel would ignore it/so Laravel may ignore it/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control --in-place "the want of a destination isn't what the framework says" testdata/web/target/target.go \
    's/Validate needs a non-nil pointer/Validate wants a non-nil pointer/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control "the web page shows a report the analyzer doesn't give" docs/web.md \
    's/so Laravel would ignore it/so Laravel may ignore it/' \
    go test -count=1 ./internal/readme
# The Authorize methods that web.Request runs on nil.
control "a call runs no Authorize method on nil" internal/validation/form/request.go \
    's/(authorizeOnNil\(t, !fresh\)); ended \{/$1; false {/' \
    go test -count=1 ./webform
control "every form that a call is given is a new one" internal/validation/form/request.go \
    's/authorizeOnNil\(t, !fresh\)/authorizeOnNil(t, false)/' \
    go test -count=1 ./webform
control "a form that the function makes is no new one" internal/validation/entry/entry.go \
    's/\treturn !g\.Pointer\n/\treturn false\n/' \
    go test -count=1 ./webform
control "a literal without values is no new form" internal/validation/entry/entry.go \
    's/len\(form\.Elts\) == 0/len(form.Elts) < 0/' \
    go test -count=1 ./webform
control "a literal with values is a new form" internal/validation/entry/entry.go \
    's/len\(form\.Elts\) == 0/len(form.Elts) >= 0/' \
    go test -count=1 ./webform
control "a variable is a new form" internal/validation/entry/entry.go \
    's/return ok && len/return !ok || len/' \
    go test -count=1 ./webform
control "new gives no new form" internal/validation/entry/entry.go \
    's/\.IsBuiltin\(\) &&/.IsBuiltin() \&\& false \&\&/' \
    go test -count=1 ./webform
control "new of a value gives a new form" internal/validation/entry/entry.go \
    's/ && info\.Types\[arg\.Args\[0\]\]\.IsType\(\)//' \
    go test -count=1 ./webform
control "any function gives a new form" internal/validation/entry/entry.go \
    's/return info\.Types\[arg\.Fun\].*/return true/' \
    go test -count=1 ./webform
control "an embedded interface is never nil" internal/validation/form/authorize.go \
    's/case runsInterface\(f\):/case false:/' \
    go test -count=1 ./webform
control "an embedded pointer is never nil" internal/validation/form/authorize.go \
    's/case !holdsAuthorize\(inner, nil\):/case true:/' \
    go test -count=1 ./webform
control "every embedded pointer has an Authorize method" internal/validation/form/authorize.go \
    's/case !holdsAuthorize\(inner, nil\):/case false:/' \
    go test -count=1 ./webform
control "a pointer in an embedded struct is never nil" internal/validation/form/authorize.go \
    's/(authorizeOnNil\(inner, filled, way\.\.\.\)); ended \{/$1; false {/' \
    go test -count=1 ./webform
control "an embedded struct ends the walk for what is nil" internal/validation/form/authorize.go \
    's/(authorizeOnNil\(inner, filled, way\.\.\.\)); ended \{/$1; true {/' \
    go test -count=1 ./webform
control "a form's Authorize method never sets a pointer" internal/validation/form/authorize.go \
    's/filled = filled \|\| deref\(receiver\) != receiver/_ = receiver/' \
    go test -count=1 ./webform
control "an Authorize method of a value receiver sets a pointer" internal/validation/form/authorize.go \
    's/deref\(receiver\) != receiver/receiver != nil/' \
    go test -count=1 ./webform
control "an embedded type's Authorize method runs before it as the form's" internal/validation/form/authorize.go \
    's/(method, own := methodNamed\(t, "Authorize"\)); own \{/$1; own || method != nil {/' \
    go test -count=1 ./webform
control "an Authorize method sets no pointer of an embedded struct" internal/validation/form/authorize.go \
    's/authorizeOnNil\(inner, filled, /authorizeOnNil(inner, false, /' \
    go test -count=1 ./webform
control "a pointer that may be nil is nil" internal/validation/form/authorize.go \
    's/if filled \{\n\t\t\treturn nil, true/if filled \&\& false {\n\t\t\treturn nil, true/' \
    go test -count=1 ./webform
control "a form is read on past a pointer that may be nil" internal/validation/form/authorize.go \
    's/if filled \{\n\t\t\treturn nil, true/if filled {\n\t\t\treturn nil, false/' \
    go test -count=1 ./validationform
control "a nil pointer of an embedded struct is at the call" internal/validation/form/authorize.go \
    's/, around\.\.\.\)/, around[:0]...)/' \
    go test -count=1 ./webform
control "a nil pointer is at the closest embedded struct alone" internal/validation/form/authorize.go \
    's/authorizeOnNil\(inner, filled, way\.\.\.\)/authorizeOnNil(inner, filled, f.Origin())/' \
    go test -count=1 ./webform
control "a generic form's nil pointer is reported for each instance" internal/validation/form/authorize.go \
    's/way := append\(\[\]types\.Object\{f\.Origin\(\)\}/way := append([]types.Object{f}/' \
    go test -count=1 ./webform
control "the Lean model agrees with a method of a value receiver setting a pointer" internal/validation/form/authorize.go \
    's/deref\(receiver\) != receiver/receiver != nil/' \
    go test -tags leanmodel -count=1 -run TestAuthorizeOnNilAgreesWithLean ./internal/validation/form
control "generated forms pass with every embedded pointer having an Authorize method" internal/validation/form/authorize.go \
    's/case !holdsAuthorize\(inner, nil\):/case false:/' \
    go test -tags schemaoracle -count=1 -run TestWalkAgreesWithTheFramework ./internal/validation/form
control --lean "the Lean model gives every Authorize method a value receiver" proof/Main.lean \
    's/if pointer then \.pointer else \.value/if pointer then .value else .value/' \
    go test -tags leanmodel -count=1 -run TestAuthorizeOnNilAgreesWithLean ./internal/validation/form
control --in-place "the want of a nil pointer isn't what the framework says" testdata/web/authorize/nil.go \
    's/which cannot run on a nil pointer/which may not run on a nil pointer/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control "the web page shows a nil pointer in words the analyzer doesn't give" docs/web.md \
    's/which cannot run on a nil pointer/which may not run on a nil pointer/' \
    go test -count=1 ./internal/readme
# The fields that input can't bind to, and their transform tags. Last, the place of
# a Rules method that an embedded type gives.
control "input binds to a channel" internal/validation/form/bind.go \
    's/case \*types\.Signature, \*types\.Chan:/case *types.Signature:/' \
    go test -count=1 ./webform
control "input binds to a uintptr" internal/validation/form/bind.go \
    's/u\.Kind\(\) == types\.Uintptr \|\| //' \
    go test -count=1 ./webform
control "input binds to an unsafe.Pointer" internal/validation/form/bind.go \
    's/ \|\| u\.Kind\(\) == types\.UnsafePointer//' \
    go test -count=1 ./webform
control "input binds to the fields of a type that reads text" internal/validation/form/bind.go \
    's/if readsText\(t\) \|\| contains/if contains/' \
    go test -count=1 ./webform
control "a type seen before ends the walk for what input binds to" internal/validation/form/bind.go \
    's/if readsText\(t\) \|\| contains\(w\.seen, t\) \{\n/if contains(w.seen, t) {\n\t\treturn true\n\t}\n\tif readsText(t) {\n/' \
    go test -count=1 ./webform
control "input binds to a Sometimes as to a struct" internal/validation/form/bind.go \
    's/if value := sometimesValue\(t\); value != nil \{/if value := sometimesValue(t); value != nil \&\& false {/' \
    go test -count=1 ./webform
control "a type parameter is a type that input binds to" internal/validation/form/bind.go \
    's/return !w\.declared/return false/' \
    go test -tags leanmodel -count=1 -run TestBindWalkAgreesWithLean ./internal/validation/form
control "a transform tag may be on a number" internal/validation/form/bind.go \
    's/ && basic\.Kind\(\) == types\.String/ \&\& basic != nil/' \
    go test -count=1 ./webform
control "a field that input can't bind to is a type alone" internal/validation/form/bind.go \
    's/case at\.owner == nil:/case true:/' \
    go test -count=1 ./webform
control "a field that input can't bind to has its Go name" internal/validation/form/bind.go \
    's/bindField\{t, f\.name, /bindField{t, f.v.Name(), /' \
    go test -count=1 ./webform
control --in-place "the want of a field that input can't bind to isn't what the framework says" testdata/web/binding/binding.go \
    's/or use a supported type/or use another type/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control --in-place "the want of a transform tag isn't what the framework says" testdata/web/binding/binding.go \
    's/which only supports string fields/which only takes string fields/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control "the web page shows a transform tag in words the analyzer doesn't give" docs/web.md \
    's/has unknown transform/has another transform/' \
    go test -count=1 ./internal/readme
control --lean "the Lean model knows every transform tag" proof/Main.lean \
    's/\| "unknown" => return \.unknown/| "unknown" => return .casing/' \
    go test -tags leanmodel -count=1 -run TestBindWalkAgreesWithLean ./internal/validation/form
control "generated forms pass with input binding to any type" internal/validation/form/bind.go \
    's/case inField == "":/case true:/' \
    go test -tags schemaoracle -count=1 -run TestWalkAgreesWithTheFramework ./internal/validation/form
control "generated forms pass with a transform tag on any type" internal/validation/form/bind.go \
    's/case !mayHoldText\(t\):/case false:/' \
    go test -tags schemaoracle -count=1 -run TestWalkAgreesWithTheFramework ./internal/validation/form
control "a type argument that input can't bind to is the generic type's mistake" internal/validation/form/bind.go \
    's/if !w\.declared \{/if false {/' \
    go test -count=1 ./webform
control "a type parameter hides what input can't bind to after it in a generic type" internal/validation/form/bind.go \
    's/return !w\.declared/return true/' \
    go test -count=1 ./webform
control "the methods of a type parameter are those of an interface" internal/validation/form/bind.go \
    's/ \|\| types\.IsInterface\(t\)\) \{/) {/' \
    go test -count=1 ./webform
control "a type parameter under a transform tag holds no text" internal/validation/form/bind.go \
    's/if isOpen\(t\) \{\n\t\t\treturn true/if isOpen(t) {\n\t\t\treturn false/' \
    go test -count=1 ./webform
control "a generic type's own field that input can't bind to is at the call" internal/validation/form/bind.go \
    's/return d\.found != nil && /return false \&\& /' \
    go test -count=1 ./webform
control "a generic type's transform tag is its type argument's mistake" internal/validation/form/bind.go \
    's/, tag: at\.tag\}/}/' \
    go test -count=1 ./webform
control "an embedded struct has the mistake of a type argument that it gets" internal/validation/form/bind.go \
    's/\t\td\.visit\(o\.Type\(\), bindField\{\}\)/\t\treturn true/' \
    go test -count=1 ./webform
control "a field of another package that input can't bind to is at the call" internal/validation/form/bind.go \
    's/append\(along\(t, f\.index\), at\.way\.\.\.\)/along(t, f.index)/' \
    go test -count=1 ./webform
control "another mistake of a generic type is the one of its type argument" internal/validation/form/bind.go \
    's/ && slices\.Contains\(d\.found\.Places, at\.way\[0\]\)//' \
    go test -count=1 ./webform
control "a Rules method that an embedded type of another package gives is at the call" internal/validation/form/form.go \
    's/along\(t, index\[:len\(index\)-1\]\)/along(t, index[:0])/' \
    go test -count=1 ./validationform
# The jobs that the queue is given: their Handle and optional methods, the queuejob
# analyzer.
control "a job has the methods of its pointer" internal/queue/jobtype/jobtype.go \
    's/types\.NewMethodSet\(t\)/types.NewMethodSet(types.NewPointer(t))/' \
    go test -count=1 ./queuejob
control "a Handle method with a type parameter makes a job" internal/queue/jobtype/jobtype.go \
    's/if method\.Signature\(\)\.TypeParams\(\)\.Len\(\) > 0/if false/' \
    go test -count=1 ./queuejob
control "a method that a value has is only its pointer's" internal/queue/jobtype/jobtype.go \
    's/if Signature\(t, name\) != "" \{/if false {/' \
    go test -count=1 ./queuejob
control "a Handle method of any signature makes a job" internal/queue/jobtype/jobtype.go \
    's/return Signature\(t, Handle\) == HandleSignature/return Signature(t, Handle) != ""/' \
    go test -count=1 ./queuejob
control "an alias of context.Context is another type to a job" internal/queue/jobtype/jobtype.go \
    's/types\.Unalias\(t\)\.\(type\)/t.(type)/' \
    go test -count=1 ./queuejob
control "a callback may take a batch without its pointer" internal/queue/jobtype/jobtype.go \
    's/return "\*" \+ Spell/return Spell/' \
    go test -count=1 ./queuejob
control "a list of middleware is one middleware" internal/queue/jobtype/jobtype.go \
    's/return "\[\]" \+ Spell/return Spell/' \
    go test -count=1 ./queuejob
control "a job method that gives a string gives anything" internal/queue/jobtype/jobtype.go \
    's/return t\.Name\(\)/return "?"/' \
    go test -count=1 ./queuejob
control "a function that takes jobs isn't read" internal/queue/dispatch/dispatch.go \
    's/\tclient \+ "Bulk": [^\n]*\n//' \
    go test -count=1 ./internal/queue/dispatch
control "a slice given to Dispatch is the jobs in it" internal/queue/dispatch/dispatch.go \
    's/case Several:/case Several, One:/' \
    go test -count=1 ./queuejob
control "a slice given to Bulk is a job" internal/queue/dispatch/dispatch.go \
    's/if !ok \{\n\t\t\tbreak/if true || !ok {\n\t\t\tbreak/' \
    go test -count=1 ./queuejob
control "a slice in a slice given to Bulk is a job" internal/queue/dispatch/dispatch.go \
    's/\tfor \{\n/\tfor range 1 {\n/' \
    go test -count=1 ./queuejob
control "the jobs of a list of any aren't read" internal/queue/dispatch/dispatch.go \
    's/elements != nil \{/elements != nil \&\& false {/' \
    go test -count=1 ./queuejob
control "a job of a list with an index is none" internal/queue/dispatch/dispatch.go \
    's/element = indexed\.Value/_ = indexed/' \
    go test -count=1 ./queuejob
control "each job of a slice of one type is reported" internal/queue/dispatch/dispatch.go \
    's/!types\.IsInterface\(slice\.Elem\(\)\)/slice == nil/' \
    go test -count=1 ./queuejob
control "a test's own schedule dispatches to the queue" internal/queue/dispatch/dispatch.go \
    's/ \|\| name == schedule\+"Job" && !onParameter\(f\.info, call\)//' \
    go test -count=1 ./queuejob
control "a schedule in a variable is a parameter" internal/queue/dispatch/dispatch.go \
    's/ok && v\.Kind\(\) == types\.ParamVar/ok \&\& v != nil/' \
    go test -count=1 ./queuejob
control "a schedule that a call returns is a parameter" internal/queue/dispatch/dispatch.go \
    's/if !ok \{\n\t\treturn false\n\t\}\n\tv, ok/if !ok {\n\t\treturn true\n\t}\n\tv, ok/' \
    go test -count=1 ./queuejob
control "a queued listener's job isn't read" internal/queue/dispatch/dispatch.go \
    's/\tlistener: [^\n]*\n//' \
    go test -count=1 ./queuejob
control "a queued listener's event is its job" internal/queue/dispatch/dispatch.go \
    's/TypeArgs\(\)\.At\(1\)/TypeArgs().At(0)/' \
    go test -count=1 ./queuejob
control "a method expression's receiver is a job" internal/queue/dispatch/dispatch.go \
    's/(args := entry\.Args\(f\.info, call\))/$1\n\targs = call.Args/' \
    go test -count=1 ./queuejob
control "one call that gives the arguments of a dispatch has several" internal/queue/dispatch/dispatch.go \
    's/ \|\| taker\.first >= len\(args\)//' \
    go test -count=1 ./queuejob
control "a job in an interface is known" internal/queue/dispatch/dispatch.go \
    's/types\.IsInterface\(t\) \|\| //' \
    go test -count=1 ./queuejob
control "nil is a job that is known" internal/queue/dispatch/dispatch.go \
    's/t == types\.Typ\[types\.UntypedNil\] && how != Listed \|\| //' \
    go test -count=1 ./queuejob
control "a chain in a batch is a job" internal/queue/dispatch/dispatch.go \
    's/IsChain\(t\) \|\| IsBatch\(t\)/IsBatch(t)/' \
    go test -count=1 ./queuejob
control "a batch in a chain is a job" internal/queue/dispatch/dispatch.go \
    's/IsChain\(t\) \|\| IsBatch\(t\)/IsChain(t)/' \
    go test -count=1 ./queuejob
control "any struct with Jobs lists jobs" internal/queue/dispatch/dispatch.go \
    's/if jobtype\.Spell\(info\.TypeOf\(lit\)\) != "go\.laravel\.com\.Options" \{/if _, ok := info.TypeOf(lit).Underlying().(*types.Struct); !ok {/' \
    go test -count=1 ./queuejob
control "any list of laravel.Options lists jobs" internal/queue/dispatch/dispatch.go \
    's/ && field\.Key\.\(\*ast\.Ident\)\.Name == list//' \
    go test -count=1 ./queuejob
control "a job of laravel.Options is dispatched" internal/queue/dispatch/dispatch.go \
    's/f\.add\(f\.info\.TypeOf\(element\), Listed, element\)/f.add(f.info.TypeOf(element), One, element)/' \
    go test -count=1 ./queuejob
control "a package's listed job is dispatched" internal/queue/dispatch/dispatch.go \
    's/taker\.how, arg/One, arg/' \
    go test -count=1 ./queuejob
control "a listed job that can't run is reported as a dispatch" internal/queue/handle/handle.go \
    's/job\.How == dispatch\.Listed \|\| //' \
    go test -count=1 ./queuejob
control "a Handle method with the wrong signature is none" internal/queue/handle/handle.go \
    's/case jobtype\.Signature\(t, jobtype\.Handle\) != "":/case false:/' \
    go test -count=1 ./queuejob
control "a Handle method of the pointer is none" internal/queue/handle/handle.go \
    's/case jobtype\.PointerSignature\(t, jobtype\.Handle\) == jobtype\.HandleSignature:/case false:/' \
    go test -count=1 ./queuejob
control "a pointer's Handle method may have any signature" internal/queue/handle/handle.go \
    's/(PointerSignature\(t, jobtype\.Handle\)) == jobtype\.HandleSignature/$1 != ""/' \
    go test -count=1 ./queuejob
control "a dispatched callback is no callback" internal/queue/handle/handle.go \
    's/case IsCallback\(t\):/case false:/' \
    go test -count=1 ./queuejob
control "a callback has a Then, Catch, or Finally of any signature" internal/queue/handle/handle.go \
    's/(jobtype\.Signature\(t, name\)) == signature/$1 != "" \&\& signature != ""/' \
    go test -count=1 ./queuejob
control "a callback can't take the batch" internal/queue/handle/handle.go \
    's/, "\(context\.Context, \*go\.laravel\.com\/queue\.Batch\) error"\}/}/' \
    go test -count=1 ./queuejob
control "a dispatched slice has no words of its own" internal/queue/handle/handle.go \
    's/case !unnamed && /case true || !unnamed \&\& /' \
    go test -count=1 ./queuejob
control "a dispatch whose words aren't known is reported" internal/queue/handle/handle.go \
    's/; words != "" \{/; words != "" || true {/' \
    go test -count=1 ./queuejob
control "a job that can't run has a method that is never called" internal/queue/optional/optional.go \
    's/jobs, jobtype\.IsJob,/jobs, func(types.Type) bool { return true },/' \
    go test -count=1 ./queuejob
control "a method that is never called is reported at each job" internal/queue/optional/optional.go \
    's/seen\.Set\(value\.Type, true\) != nil/seen.Set(value.Type, true) == 1/' \
    go test -count=1 ./queuejob
control "an optional method may have any signature" internal/queue/optional/optional.go \
    's/ != m\.signature \|\|/ == "" ||/' \
    go test -count=1 ./queuejob
control "a job without options has an ID" internal/queue/optional/optional.go \
    's/if method == nil \{\n\t\treturn true/if method == nil {\n\t\treturn false/' \
    go test -count=1 ./queuejob
control "the Failed method isn't an optional one" internal/queue/optional/optional.go \
    's/\t\{jobtype\.Failed, jobtype\.FailedSignature, "nothing runs [^\n]*\n//' \
    go test -count=1 ./queuejob
control "a method whose job's words aren't known is reported" internal/queue/optional/optional.go \
    's/if words != "" \{/if words != "" || true {/' \
    go test -count=1 ./queuejob
control "a queued listener's job may be a pointer" internal/queue/dispatch/dispatch.go \
    's/if v\.How == Heard \{/if false {/' \
    go test -count=1 ./queuejob
control "a slice of a named type is a job without a Handle method" internal/queue/handle/handle.go \
    's/!unnamed && !holdsJobs\(t\)/!unnamed/' \
    go test -count=1 ./queuejob
control "a slice of anything holds jobs" internal/queue/handle/handle.go \
    's/return ok && \(types\.IsInterface\(slice\.Elem\(\)\) \|\| jobtype\.IsJob\(slice\.Elem\(\)\)\)/return ok \&\& slice != nil/' \
    go test -count=1 ./queuejob
control "a list of any holds no jobs" internal/queue/handle/handle.go \
    's/types\.IsInterface\(slice\.Elem\(\)\) \|\| //' \
    go test -count=1 ./queuejob
control "Dispatch takes a slice as the jobs in it" internal/queue/handle/handle.go \
    's/case job\.How == dispatch\.Several:/case true:/' \
    go test -count=1 ./queuejob
control "options without a field for an ID ask for it" internal/queue/optional/optional.go \
    's/!ok \|\| slices/!ok || true || slices/' \
    go test -count=1 ./queuejob
control "options with a field for an ID ask for none" internal/queue/optional/optional.go \
    's/!ok \|\| slices/!ok || false \&\& slices/' \
    go test -count=1 ./queuejob
control "options that aren't a literal ask for no ID" internal/queue/optional/optional.go \
    's/if literal == nil \{\n\t\treturn false/if literal == nil {\n\t\treturn true/' \
    go test -count=1 ./queuejob
control "the options of a generic job aren't found" internal/queue/optional/optional.go \
    's/, method\.Origin\(\)\)/, method)/' \
    go test -count=1 ./queuejob
control "a return without a value gives unknown options" internal/queue/optional/optional.go \
    's/return &ast\.CompositeLit\{\}/return nil/' \
    go test -count=1 ./queuejob
control --in-place "a dispatch that fails has no want" testdata/queue/handle/handle.go \
    's/(Dispatch\(ctx, Bare\{\}\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestADispatchWithoutAHandleMethodFails ./oracle'
control --in-place "a job that runs has a want" testdata/queue/handle/handle.go \
    's/\{\[\]any\{Linked\{\}\}, nil, (func[^\n]*\n[^\n]*Linked\{\}\))/{nil, Linked{}, $1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestADispatchWithoutAHandleMethodFails ./oracle'
control --in-place "a listener that boots has a want" testdata/queue/handle/handle.go \
    's/(laravel\.ListenQueued\(toSend\))/$1 \/* the job *\/ }, \/\/ want `x`\n\tfunc() laravel.Listener { return $1/' \
    sh -c 'cd testdata && go test -count=1 -run TestADispatchWithoutAHandleMethodFails ./oracle'
control --in-place "a method that the framework calls has a want" testdata/queue/optional/optional.go \
    's/(queue\.Dispatch\(ctx, Kept\{ID: "a"\}\))/$1 \/\/ want `never calls the Failed method`/' \
    sh -c 'cd testdata && go test -count=1 -run TestAMethodWithAPointerReceiverIsNeverCalled ./oracle'
control --in-place "a method that is never called has no want" testdata/queue/optional/optional.go \
    's/(queue\.Dispatch\(ctx, Retried\{ID: 1\}\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAMethodWithAPointerReceiverIsNeverCalled ./oracle'
control "the queues page shows a report the analyzer doesn't give" docs/queues.md \
    's/a slice isn\x27t a job/a list isn\x27t a job/' \
    go test -count=1 -run TestDocsExamplesReportWhatTheDocsSay ./internal/readme
control "the words of queuejob need a row in SITES.md" internal/sites/sites_test.go \
    's/"handle", "optional", //' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
# The workflows that the framework is given, the workflow analyzer.
control "a function that starts workflows isn't read" internal/queue/dispatch/dispatch.go \
    's/\tworkflow \+ "StartOnce": [^\n]*\n//' \
    go test -count=1 ./internal/queue/dispatch
control "the key of a start is its workflow" internal/queue/dispatch/dispatch.go \
    's/(workflow \+ "StartOnce": +)\{2,/$1\{1,/' \
    go test -count=1 ./workflow
control "a package's listed workflow is started" internal/queue/dispatch/dispatch.go \
    's/(\.Workflows": )\{0, Listed\}/$1\{0, One\}/' \
    go test -count=1 ./workflow
control "the jobs of laravel.Options are its workflows" internal/queue/dispatch/dispatch.go \
    's/starters, "Workflows"/starters, "Jobs"/' \
    go test -count=1 ./workflow
control "a list given with ... is a workflow" internal/queue/dispatch/dispatch.go \
    's/if taker\.how == Listed && call\.Ellipsis\.IsValid\(\) \{/if false {/' \
    go test -count=1 ./workflow
control "a nil in a list of workflows has no report" internal/queue/dispatch/dispatch.go \
    's/ && how != Listed \|\|/ ||/' \
    go test -count=1 ./workflow
control "a workflow may take anything" internal/queue/jobtype/jobtype.go \
    's/list\(sig\.Params\(\)\) == "\*go\.laravel\.com\/workflow\.Run" && //' \
    go test -count=1 ./workflow
control "a workflow has no output" internal/queue/jobtype/jobtype.go \
    's/\(last == 0 \|\| last == 1\)/last == 0/' \
    go test -count=1 ./workflow
control "a workflow may have several outputs" internal/queue/jobtype/jobtype.go \
    's/\(last == 0 \|\| last == 1\)/last >= 0/' \
    go test -count=1 ./workflow
control "a workflow's last result may be anything" internal/queue/jobtype/jobtype.go \
    's/ && Spell\(sig\.Results\(\)\.At\(last\)\.Type\(\)\) == "error"//' \
    go test -count=1 ./workflow
control "a nil workflow has a type" internal/queue/boot/boot.go \
    's/if t == types\.Typ\[types\.UntypedNil\] \{/if false {/' \
    go test -count=1 ./workflow
control "a listed workflow has the words of a start" internal/queue/workflow/workflow.go \
    's/workflow\.How == dispatch\.Listed \|\| //' \
    go test -count=1 ./workflow
control "a Handle method that isn't a workflow's is none" internal/queue/workflow/workflow.go \
    's/case jobtype\.Method\(t, jobtype\.Handle\) != nil:/case false:/' \
    go test -count=1 ./workflow
control "a workflow's Failed method may have any signature" internal/queue/workflow/workflow.go \
    's/failed == jobtype\.FailedSignature\)/failed != "none")/' \
    go test -count=1 ./workflow
control "a workflow without a Failed method has a wrong one" internal/queue/workflow/workflow.go \
    's/failed == "" \|\| //' \
    go test -count=1 ./workflow
control "a workflow's Handle method of the pointer is none" internal/queue/workflow/workflow.go \
    's/case jobtype\.IsWorkflow\(types\.NewPointer\(t\)\):/case false:/' \
    go test -count=1 ./workflow
control "a workflow whose words aren't known is reported" internal/queue/workflow/workflow.go \
    's/; words != "" \{/; words != "" || true {/' \
    go test -count=1 ./workflow
control "a workflow that can't run has a method that is never called" internal/queue/optional/optional.go \
    's/workflows, jobtype\.IsWorkflow,/workflows, func(types.Type) bool { return true },/' \
    go test -count=1 ./workflow
control "a workflow's Failed method isn't an optional one" internal/queue/optional/optional.go \
    's/\t\{jobtype\.Failed, jobtype\.FailedSignature, "nothing of its own [^\n]*\n//' \
    go test -count=1 ./workflow
control "a workflow's options are those of a job" internal/queue/optional/optional.go \
    's/"\(\) go\.laravel\.com\/workflow\.Options"/"() go.laravel.com\/queue.Options"/' \
    go test -count=1 ./workflow
control --in-place "a listed workflow that stops the boot has no want" testdata/queue/listed/listed.go \
    's/(\[\]any\{Bare\{\}\}\}) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control --in-place "a listed workflow that boots has a want" testdata/queue/listed/listed.go \
    's/(\[\]any\{&Onboard\{\}\}\} \},)/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control --in-place "a start that fails has no want" testdata/queue/started/started.go \
    's/(Start\(ctx, Bare\{\}\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAStartOfATypeThatIsNoWorkflowFails ./oracle'
control --in-place "a start that runs has a want" testdata/queue/started/started.go \
    's/\{\[\]any\{Undone\{\}\}, nil, (func[^\n]*\n[^\n]*Undone\{\}\))/{nil, Undone{}, $1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestAStartOfATypeThatIsNoWorkflowFails ./oracle'
control --in-place "a workflow's method that the framework calls has a want" testdata/queue/uncalled/uncalled.go \
    's/(workflow\.Start\(ctx, Kept\{ID: 1\}\))/$1 \/\/ want `never calls the Failed method`/' \
    sh -c 'cd testdata && go test -count=1 -run TestAMethodWithAPointerReceiverIsNeverCalled ./oracle'
control --in-place "a workflow's method that is never called has no want" testdata/queue/uncalled/uncalled.go \
    's/("mixed\.1", Mixed\{\}\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAMethodWithAPointerReceiverIsNeverCalled ./oracle'
control "the words of workflow's starts need a row in SITES.md" internal/sites/sites_test.go \
    's/"started", "uncalled", //' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
# The listed jobs that stop the boot, the queuejob analyzer.
control "a listed value whose words aren't known is reported" internal/queue/boot/boot.go \
    's/; words != "" \{/; words != "" || true {/' \
    go test -count=1 ./queuejob
control "the job of a queued listener stops no boot" internal/queue/boot/boot.go \
    's/ && !hears\(value\)//' \
    go test -count=1 ./queuejob
control "a nil pointer of a queued listener has the errors of its type" internal/queue/boot/boot.go \
    's/!pointer/(!pointer || pointer)/' \
    go test -count=1 ./queuejob
control "a queued listener's job that can't run has two reports" internal/queue/boot/boot.go \
    's/ && jobtype\.IsJob\(value\.Type\)//' \
    go test -count=1 ./queuejob
control "a list in a variable isn't read" internal/queue/boot/boot.go \
    's/lists\[v\] = fact/_ = fact/' \
    go test -count=1 ./queuejob
control "a list of another package isn't read" internal/queue/boot/boot.go \
    's/lists\[fact\.Object[^\n]*/_ = fact/' \
    go test -count=1 ./queuejob
control "a list that its package changes is the one that it starts as" internal/queue/boot/boot.go \
    's/return variable\.Changed\(pass\.TypesInfo, file, v\) \|\| /_ = variable.Changed\n\t\t\treturn /' \
    go test -count=1 ./queuejob
control "an element that is assigned changes no list" internal/queue/boot/boot.go \
    's/found = found \|\| slices\.ContainsFunc\(n\.Lhs, element\)/_ = n/' \
    go test -count=1 ./queuejob
control "an element whose address is taken changes no list" internal/queue/boot/boot.go \
    's/n\.Op == token\.AND && element\(n\.X\)/n.Op == token.AND \&\& false/' \
    go test -count=1 ./queuejob
control "a value in an interface in a list has a known type" internal/queue/boot/boot.go \
    's/if types\.IsInterface\(t\) \{/if false {/' \
    go test -count=1 ./queuejob
control "the jobs of a list in a variable are its workflows" internal/queue/boot/boot.go \
    's/return fact\.Jobs \}/return fact.Workflows }/' \
    go test -count=1 ./queuejob
control "the workflows of a list in a variable are its jobs" internal/queue/boot/boot.go \
    's/return fact\.Workflows \}/return fact.Jobs }/' \
    go test -count=1 ./workflow
control "a job's method may have any signature" internal/queue/boot/boot.go \
    's/ && !slices\.Contains\(method\.allowed, signature\)/ \&\& method.allowed == nil/' \
    go test -count=1 ./queuejob
control "a job without an optional method has a wrong one" internal/queue/boot/boot.go \
    's/signature != "" && //' \
    go test -count=1 ./queuejob
control "a job's Middleware may have any signature" internal/queue/boot/boot.go \
    's/\t\{"Middleware", [^\n]*\n//' \
    go test -count=1 ./queuejob
control "a job's UniqueID may have any signature" internal/queue/boot/boot.go \
    's/\t\{"UniqueID", [^\n]*\n//' \
    go test -count=1 ./queuejob
control "a job's Failed may have any signature" internal/queue/boot/boot.go \
    's/\t\{jobtype\.Failed, [^\n]*\n//' \
    go test -count=1 ./queuejob
control "a callback's Then may have any signature" internal/queue/boot/boot.go \
    's/\t\{"Then", [^\n]*\n//' \
    go test -count=1 ./queuejob
control "a callback's Catch may have any signature" internal/queue/boot/boot.go \
    's/\t\{"Catch", [^\n]*\n//' \
    go test -count=1 ./queuejob
control "a callback's Finally may have any signature" internal/queue/boot/boot.go \
    's/\t\{"Finally", [^\n]*\n//' \
    go test -count=1 ./queuejob
control "a type with a wrong method is said to be no job" internal/queue/boot/boot.go \
    's/case len\(all\) > 0:/case false:/' \
    go test -count=1 ./queuejob
control "a listed callback is no callback" internal/queue/boot/boot.go \
    's/!job && !callback/!job/' \
    go test -count=1 ./queuejob
control "a job may be a callback too" internal/queue/boot/boot.go \
    's/case job && callback:/case false:/' \
    go test -count=1 ./queuejob
control "Unique makes no job unique" internal/queue/boot/boot.go \
    's/set\["Unique"\] \|\| //' \
    go test -count=1 ./queuejob
control "UniqueFor makes no job unique" internal/queue/boot/boot.go \
    's/ \|\| set\["UniqueFor"\]//' \
    go test -count=1 ./queuejob
control "a unique job is debounced" internal/queue/boot/boot.go \
    's/ && set\["DebounceFor"\]//' \
    go test -count=1 ./queuejob
control "a JobOptions of any type has the options" internal/queue/boot/boot.go \
    's/if jobtype\.Signature\(t, "JobOptions"\) != [^\n]*\{/if jobtype.Method(t, "JobOptions") == nil {/' \
    go test -count=1 ./queuejob
control "an option that is false is set" internal/queue/boot/boot.go \
    's/return constant\.BoolVal\(value\)/return true/' \
    go test -count=1 ./queuejob
control "an option that is zero is set" internal/queue/boot/boot.go \
    's/ && constant\.Sign\(value\) > 0//' \
    go test -count=1 ./queuejob
control "an option that isn't known is set" internal/queue/boot/boot.go \
    's/case value == nil:\n\t\treturn false/case value == nil:\n\t\treturn true/' \
    go test -count=1 ./queuejob
control "a list named with its package isn't read" internal/queue/dispatch/dispatch.go \
    's/id = selector\.Sel/_ = selector/' \
    go test -count=1 ./queuejob
control --in-place "a listed job that stops the boot has no want" testdata/queue/boot/boot.go \
    's/(\[\]any\{Bare\{\}\}\}) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAListedJobStopsTheBoot ./oracle'
control --in-place "a listed job that boots has a want" testdata/queue/boot/boot.go \
    's/(laravel\.Options\{Jobs: Known\} \},)/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestAListedJobStopsTheBoot ./oracle'
# A job that releases itself and never runs again, the queuejob analyzer.
control "a type that is no job releases itself" internal/queue/release/release.go \
    's/!jobtype\.IsJob\(job\.Type\) \|\| //' \
    go test -count=1 ./queuejob
control "each job has a single try" internal/queue/release/release.go \
    's/ \|\| !once\(pass, job\.Type\)//' \
    go test -count=1 ./queuejob
control "a release that two jobs share has two reports" internal/queue/release/release.go \
    's/ \|\| seen\[at\.Pos\(\)\]//' \
    go test -count=1 ./queuejob
control "a release of a job whose words aren't known is reported" internal/queue/release/release.go \
    's/; words != "" \{/; words != "" || true {/' \
    go test -count=1 ./queuejob
control "options that only a pointer has are none" internal/queue/release/release.go \
    's/return jobtype\.PointerSignature\(t, options\) == ""/return true/' \
    go test -count=1 ./queuejob
control "options that aren't a literal are read" internal/queue/release/release.go \
    's/if literal == nil \{\n\t\treturn false/if literal == nil {\n\t\treturn true/' \
    go test -count=1 ./queuejob
control "a JobOptions of any type sets the tries" internal/queue/release/release.go \
    's/if jobtype\.Signature\(t, options\) != [^\n]*\{/if false {/' \
    go test -count=1 ./queuejob
control "a job with three tries has one" internal/queue/release/release.go \
    's/constant\.Compare\(value, token\.LEQ, constant\.MakeInt64\(1\)\)/true/' \
    go test -count=1 ./queuejob
control "a job whose Tries is 1 has more" internal/queue/release/release.go \
    's/token\.LEQ/token.LSS/' \
    go test -count=1 ./queuejob
control "a Tries that isn't a constant is one" internal/queue/release/release.go \
    's/return value != nil && constant\.Compare/return value == nil || constant.Compare/' \
    go test -count=1 ./queuejob
control "a job with a RetryFor has a single try" internal/queue/release/release.go \
    's/constant\.Sign\(value\) == 0/constant.Sign(value) >= 0/' \
    go test -count=1 ./queuejob
control "a RetryFor below zero is none" internal/queue/release/release.go \
    's/constant\.Sign\(value\) == 0/constant.Sign(value) <= 0/' \
    go test -count=1 ./queuejob
control "a RetryFor that isn't a constant is none" internal/queue/release/release.go \
    's/return value != nil && constant\.Sign/return value == nil || constant.Sign/' \
    go test -count=1 ./queuejob
control "a release that a middleware gets is certain" internal/queue/release/release.go \
    's/\t\t\treturn nil, ""\n\t\t\}\n\n\t\treturn literal\.Elts\[0\], ([^\n]*)\n\t\}/\t\t\t_ = literal\n\t\t} else {\n\t\t\treturn literal.Elts[0], $1\n\t\t}\n\t}/' \
    go test -count=1 ./queuejob
control "a middleware that only a pointer has is none" internal/queue/release/release.go \
    's/ \|\| jobtype\.PointerSignature\(t, middleware\) != ""//' \
    go test -count=1 ./queuejob
control "the last middleware is the first" internal/queue/release/release.go \
    's/functionOf\(pass, literal\.Elts\[0\]\)/functionOf(pass, literal.Elts[len(literal.Elts)-1])/' \
    go test -count=1 ./queuejob
control "a middleware that is a literal isn't read" internal/queue/release/release.go \
    's/(case \*ast\.FuncLit:\n\t\treturn )e\n/$1nil\n/' \
    go test -count=1 ./queuejob
control "a middleware that a call gives isn't read" internal/queue/release/release.go \
    's/\t\t\treturn literal\n/\t\t\t_ = literal\n/' \
    go test -count=1 ./queuejob
control "a function that gives a middleware is one" internal/queue/release/release.go \
    's/if !called \{/if !called || true {/' \
    go test -count=1 ./queuejob
control "a function in a method releases the job" internal/queue/release/release.go \
    's/(case \*ast\.FuncLit:\n\t\t\treturn )false/$1true/' \
    go test -count=1 ./queuejob
control "a second release is the first" internal/queue/release/release.go \
    's/release != nil \|\| len/len/' \
    go test -count=1 ./queuejob
control "any error that a function gives is a release" internal/queue/release/release.go \
    's/ && fn\.FullName\(\) == "go\.laravel\.com\/queue\.Release"//' \
    go test -count=1 ./queuejob
control "a deferred function changes no error" internal/queue/release/release.go \
    's/if deferred && /if false \&\& deferred \&\& /' \
    go test -count=1 ./queuejob
control "a deferred function changes an error without a name" internal/queue/release/release.go \
    's/ && function\.Type\.Results\.List\[0\]\.Names != nil//' \
    go test -count=1 ./queuejob
control "an error with a name changes by itself" internal/queue/release/release.go \
    's/if deferred && /if (deferred || true) \&\& /' \
    go test -count=1 ./queuejob
control "a job without a JobOptions method is told to change it" internal/queue/release/release.go \
    's/why, change := none, job\.Type/_ = none\n\t\twhy, change := low, job.Type/' \
    go test -count=1 ./queuejob
control "a release in a test is reported" internal/queue/release/release.go \
    's/ \|\| dispatch\.InTest\(pass, at\.Pos\(\)\)//' \
    go test -count=1 ./queuejob
control "a Middleware of any type is the framework's" internal/queue/release/release.go \
    's/if jobtype\.Signature\(t, middleware\) != [^\n]*\{/if false {/' \
    go test -count=1 ./queuejob
control "the fix for a generic job is in its instance" internal/queue/release/release.go \
    's/named\.TypeArgs\(\)\.Len\(\) == 0/named != nil/' \
    go test -count=1 ./queuejob
control "the fix for a pointer to a generic job names a value" internal/queue/release/release.go \
    's/star, elem = "\*", types/elem = types/' \
    go test -count=1 ./queuejob
control "a method without statements returns something" internal/queue/optional/optional.go \
    's/ \|\| len\(fd\.Body\.List\) == 0//' \
    go test -count=1 ./queuejob
control "options that the framework doesn't call may ask for an ID" internal/queue/optional/optional.go \
    's/if jobtype\.Signature\(t, options\) != methods\[0\]\.signature \{/if false {/' \
    go test -count=1 ./queuejob
control "a job in a variable's list isn't read for its release" queuejob/queuejob.go \
    's/append\(jobs, dispatch\.Variables\(pass\)\.\.\.\)/jobs/' \
    go test -count=1 ./queuejob
control --in-place "a release that ends the job has no want" testdata/queue/released/released.go \
    's/(\) Handle\(context\.Context\) \(err error\) \{\n[^\n]*soon\(\)\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAReleaseIsTheEnd ./oracle'
control --in-place "a release that the job survives has a want" testdata/queue/released/released.go \
    's/(func \(Retried\) Handle[^\n]*)/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestAReleaseIsTheEnd ./oracle'
control "the words of a release need a row in SITES.md" internal/sites/sites_test.go \
    's/"released", //' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
# Options of a job or a workflow with another signature, callbacks without the method of
# their place, and what a workflow does while a task is outstanding, both analyzers.
control "a JobOptions that gives anything is meant for the framework" internal/queue/optional/optional.go \
    's/return false\n\}\n\n\/\/ anySignature/return true\n}\n\n\/\/ anySignature/' \
    go test -count=1 ./queuejob
control "a JobOptions that takes the options has a purpose of its own" internal/queue/optional/optional.go \
    's/\{sig\.Params\(\), sig\.Results\(\)\}/{sig.Results()}/' \
    go test -count=1 ./queuejob
control "a JobOptions that gives a workflow's options has a purpose of its own" internal/queue/optional/optional.go \
    's/, \"go\.laravel\.com\/workflow\.Options\":/:/' \
    go test -count=1 ./queuejob
control "a pointer to the options is another type" internal/queue/optional/optional.go \
    's/\"\*\[\]\"\)/\"\")/' \
    go test -count=1 ./queuejob
control "a DebounceID that gives a number has a purpose of its own" internal/queue/optional/optional.go \
    's/\{\"DebounceFor\"\}, anySignature/{\"DebounceFor\"}, nil/' \
    go test -count=1 ./queuejob
control "a test's job names a report outside the tests" internal/queue/optional/optional.go \
    's/dispatch\.InTest\(pass, typ\.Pos\(\)\) && !dispatch\.InTest\(pass, fn\.Pos\(\)\)/false/' \
    go test -count=1 ./queuejob
control "a test's job has no report" internal/queue/optional/optional.go \
    's/ && !dispatch\.InTest\(pass, fn\.Pos\(\)\)//' \
    go test -count=1 ./queuejob
control "a job's method of another package is read" internal/queue/optional/optional.go \
    's/fn\.Pkg\(\) != pass\.Pkg \|\| //' \
    go test -count=1 ./queuejob
control "a method that two jobs embed is reported twice" internal/queue/optional/optional.go \
    's/ \|\| reported\[fn\] \{/ {/' \
    go test -count=1 ./queuejob
control "an ID of another signature is one that the options ask for" internal/queue/optional/optional.go \
    's/m\.fields != nil && lacks\(pass, t, m\.fields\) \|\| jobtype/jobtype/' \
    go test -count=1 ./queuejob
control "a job's method that the package calls itself is reported" internal/queue/optional/optional.go \
    's/ \|\| jobtype\.Called\(pass, fn\) \{/ {/' \
    go test -count=1 ./queuejob
control "a method with two mistakes keeps its pointer receiver" internal/queue/optional/optional.go \
    's/if runs\(typ\.Type\(\)\) && /if false \&\& /' \
    go test -count=1 ./queuejob
control "the job of a pointer needs a value receiver" internal/queue/optional/optional.go \
    's/if runs\(typ\.Type\(\)\) && /if /' \
    go test -count=1 ./queuejob
control "another name of a job is another job" internal/queue/optional/optional.go \
    's/ \|\| typ\.IsAlias\(\)//' \
    go test -count=1 ./queuejob
control "a type that is no job has options" internal/queue/optional/optional.go \
    's/ \|\| !runs\(types\.NewPointer\(typ\.Type\(\)\)\)//' \
    go test -count=1 ./queuejob
control "the method of a generic job is another type's" internal/queue/jobtype/jobtype.go \
    's/named\.Obj\(\) == other\.Obj\(\)/named == other/' \
    go test -count=1 ./queuejob
control "a workflow's options of another signature have a purpose of their own" internal/queue/optional/optional.go \
    's/(without a queue of its own\", nil), givesOptions/$1, nil/' \
    go test -count=1 ./workflow
control --in-place "a job's options that are never read have no want" testdata/queue/jobsignature/jobsignature.go \
    's/(func \(Retried\) JobOptions[^\n]*\{) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAMethodWithAnotherSignatureIsNeverCalled ./oracle'
control --in-place "a workflow's options that are read have a want" testdata/queue/flowsignature/flowsignature.go \
    's/(func \(Kept\) WorkflowOptions[^\n]*\{)/$1 \/\/ want `the WorkflowOptions method of flowsignature.Kept`/' \
    sh -c 'cd testdata && go test -count=1 -run TestAMethodWithAnotherSignatureIsNeverCalled ./oracle'
control "a job given to a chain's Catch only lacks the method" internal/queue/callback/callback.go \
    's/case job:/case false:/' \
    go test -count=1 ./queuejob
control "a callback with the method of its place is reported" internal/queue/callback/callback.go \
    's/ \|\| jobtype\.Signature\(value\.Type, method\) != \"\"//' \
    go test -count=1 ./queuejob
control "a value that is no callback lacks a method" internal/queue/callback/callback.go \
    's/!job && !handle\.IsCallback\(value\.Type\) \|\| //' \
    go test -count=1 ./queuejob
control "a callback's pointer has a method of any signature" internal/queue/callback/callback.go \
    's/case slices\.Contains\(signatures, pointer\):/case pointer != \"\" || slices.Contains(signatures, pointer):/' \
    go test -count=1 ./queuejob
control "a chain fails for a callback that a batch refuses" internal/queue/callback/callback.go \
    's/owner == \"Chain\"/owner == \"PendingBatch\"/' \
    go test -count=1 ./queuejob
control "a generic callback is told to declare a method" internal/queue/callback/callback.go \
    's/ && jobtype\.Name\(t\) != \"\"//' \
    go test -count=1 ./queuejob
control "a chain's callback whose words aren't known is reported" internal/queue/callback/callback.go \
    's/if words != \"\" \{\n\t\t\t\twords/if true {\n\t\t\t\twords/' \
    go test -count=1 ./queuejob
control "a batch's callback whose words aren't known is reported" internal/queue/callback/callback.go \
    's/if words != \"\" \{\n\t\t\tpass/if true {\n\t\t\tpass/' \
    go test -count=1 ./queuejob
control "a batch says twice that its callback has no method" internal/queue/callback/callback.go \
    's/if strings\.HasPrefix\(why, none\) \{/if false {/' \
    go test -count=1 ./queuejob
control "a callback isn't told where it is given" internal/queue/dispatch/dispatch.go \
    's/f\.found\[before\+i\]\.Taker, f\.found\[before\+i\]\.Call = name, call/f.found[before+i].Call = call/' \
    go test -count=1 ./queuejob
control --in-place "a callback that a chain never runs has no want" testdata/queue/uncaught/uncaught.go \
    's/(Catch\(Notify\{\}\)\.Dispatch\(ctx\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAChainNeverRunsACallbackWithoutACatch ./oracle'
control --in-place "a callback that a chain runs has a want" testdata/queue/uncaught/uncaught.go \
    's/(Catch\(Failed\{\}\)\.Dispatch\(ctx\))/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestAChainNeverRunsACallbackWithoutACatch ./oracle'
control --in-place "a batch that is refused has no want" testdata/queue/callback/callback.go \
    's/(Finally\(Finished\{\}\)\.Dispatch\(ctx\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control "a chain is no group of jobs" internal/queue/dispatch/dispatch.go \
    's/return jobtype\.Spell\(t\) == "\*"\+queue\+"Chain"/return false/' \
    go test -count=1 ./queuejob
control "a batch is no group of jobs" internal/queue/dispatch/dispatch.go \
    's/return jobtype\.Spell\(t\) == "\*"\+queue\+"PendingBatch"/return false/' \
    go test -count=1 ./queuejob
control "a chain in a batch holds a chain" internal/queue/nested/nested.go \
    's/case "NewBatch", "Batch":\n\tcase "NewChain", "Chain", "Then":/case "NewBatch", "Batch", "NewChain", "Chain", "Then":/' \
    go test -count=1 ./queuejob
control "a batch that is added to a chain is in a batch" internal/queue/nested/nested.go \
    's/if inMember\(group, groups\) \{/if inMember(group, groups) || true {/' \
    go test -count=1 ./queuejob
control "a batch in a chain is in the batch around that" internal/queue/nested/nested.go \
    's/if call == batch\.Call \{/if false {/' \
    go test -count=1 ./queuejob
control "a chain is written with one call" internal/queue/nested/nested.go \
    's/call, ok = ast\.Unparen\(method\.X\)\.\(\*ast\.CallExpr\)/ok = method == nil/' \
    go test -count=1 ./queuejob
control "a chain that a job adds is a member of a batch" internal/queue/nested/nested.go \
    's/method != "NewBatch" && method != "Batch"/method != "NewBatch" \&\& method != "Batch" \&\& method != "PrependToChain"/; s/, "chain"\)\)\n/, "batch"))\n/' \
    go test -count=1 ./queuejob
control "a chain with a queue of its own is its jobs" internal/queue/nested/nested.go \
    's/\(fn\.FullName\(\) == "[^"]*NewChain" \|\| fn\.FullName\(\) == "[^"]*NewBatch"\)/true/' \
    go test -count=1 ./queuejob
control "a job that adds a batch to its chain is in a batch" internal/queue/nested/nested.go \
    's/(case "PrependToChain", "AppendToChain":)\n\t\t\/\/ The job may run in no batch\.\n/$1\n\t\treport(pass, group, batchInMember, "")\n/' \
    go test -count=1 ./queuejob
control "a listed chain is dispatched" internal/queue/nested/nested.go \
    's/if group\.How == dispatch\.Listed \{/if false {/' \
    go test -count=1 ./queuejob
control "a chain with settings is told to add its first job" internal/queue/nested/nested.go \
    's/if plain\(pass, group\) \{/if plain(pass, group) || true {/' \
    go test -count=1 ./queuejob
control "the work of any call has a parameter" internal/queue/step/step.go \
    's/\t\tswitch fn\.Origin/\t\t_ = work.Type.Params.List[0]\n\t\tswitch fn.Origin/' \
    go test -count=1 -run TestNoAnalyzerPanicsAgain ./internal/oddcode
control "a slice of batches holds one" internal/queue/nested/nested.go \
    's/t := pass\.TypesInfo\.TypeOf\(group\.At\.\(ast\.Expr\)\)/t := group.Type/' \
    go test -count=1 ./queuejob
control "a chain that is dispatched on a queue is told to dispatch itself" internal/queue/nested/nested.go \
    's/case "go\.laravel\.com\/queue\.Dispatch":/case "go.laravel.com\/queue.Dispatch", "(*go.laravel.com\/queue.PendingDispatch).Dispatch":/' \
    go test -count=1 ./queuejob
control "the step of a context is a run's" internal/queue/step/step.go \
    's/if ctx := call\.Args\[0\]; jobtype[^{]*\{/if ctx := call.Args[0]; jobtype.Spell(pass.TypesInfo.TypeOf(ctx)) != "" {/' \
    go test -count=1 ./workflow
control "a call of CurrentStep is read twice" internal/queue/step/step.go \
    's/if !push \|\| fn == nil/if fn == nil/' \
    go test -count=1 ./workflow
control "any function that gets a function runs a step" internal/queue/step/step.go \
    's/case run \+ "Step", run \+ "Do", run \+ "Go":/default:/' \
    go test -count=1 ./workflow
control "the context of a step that is assigned is the step's" internal/queue/step/step.go \
    's/ && variable\.Names\(pass, work\.Body, names\[0\], call\.Pos\(\)\)/ \&\& variable.Seen(pass, pass.TypesInfo.Defs[names[0]].(*types.Var), call.Pos())/; s/"go\/ast"\n/"go\/ast"\n\t"go\/types"\n/' \
    go test -count=1 ./workflow
control "each tag called queue is a model's" internal/queue/wholemodel/wholemodel.go \
    's/!tagged \|\| what != "model"/!tagged || what == ""/' \
    go test -count=1 ./workflow
control "a line of a struct has one field" internal/queue/wholemodel/wholemodel.go \
    's/i \+= max\(1, len\(field\.Names\)\)/i++/' \
    go test -count=1 ./workflow
control "a job with a model is a workflow" internal/queue/wholemodel/wholemodel.go \
    's/if !jobtype\.IsWorkflow\(types\.NewPointer\(t\)\) \{/if jobtype.Method(types.NewPointer(t), "Handle") == nil {/' \
    go test -count=1 ./workflow
control --in-place "a chain that is refused has no want" testdata/queue/enclosed/enclosed.go \
    's/(queue\.NewChain\(Import\{\}, queue\.NewChain\(Index\{\}\)\)\.Dispatch\(ctx\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control --in-place "a chain that the queue takes has a want" testdata/queue/enclosed/enclosed.go \
    's/(NewChain\(Import\{\}\)\.Then\(Index\{\}\)\.Dispatch\(ctx\))/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control --in-place "a batch that is added to a batch has other words" testdata/queue/enclosed/enclosed.go \
    's/(AddToBatch\(queue\.NewBatch\(Index\{\}\)\) \/\/ want `a) batch/$1 chain/' \
    sh -c 'cd testdata && go test -count=1 -run TestABatchAddedToItsOwnFails ./oracle'
control --in-place "a scheduled chain has no want" testdata/queue/enclosed/enclosed.go \
    's/(s\.Job\(queue\.NewChain\(Import\{\}, Index\{\}\)\)\.EveryMinute\(\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAScheduledChainFails ./oracle'
control --in-place "a step that asks the run has no want" testdata/queue/instep/instep.go \
    's/(return pay\(run, workflow\.CurrentStep\(run\)\.Key\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestCurrentStepNeedsAStep ./oracle'
control --in-place "a step that asks its context has a want" testdata/queue/instep/instep.go \
    's/(return pay\(ctx, workflow\.CurrentStep\(ctx\)\.Key\))/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestCurrentStepNeedsAStep ./oracle'
control --in-place "the tag of a job's model does nothing" testdata/queue/wholemodel/wholemodel.go \
    's/(return Greet\{User: u\} \}, )false/$1true/' \
    sh -c 'cd testdata && go test -count=1 -run TestAWorkflowStoresTheWholeModel ./oracle'
control "the words of a chain's callback need a row in SITES.md" internal/sites/sites_test.go \
    's/\"flowsignature\", \"uncaught\", //' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
control "a sleep with an option has no name" internal/queue/outstanding/outstanding.go \
    's/ && !r\.optioned\(n\)//' \
    go test -count=1 ./workflow
control "a task that was waited for is outstanding" internal/queue/outstanding/outstanding.go \
    's/case \*ast\.Ident:\n\t\t\t\tover = r\.mentions\(n, t\)/case *ast.Ident:\n\t\t\t\tover = false/' \
    go test -count=1 ./workflow
control "a loop waits for no task in the pass before" internal/queue/outstanding/outstanding.go \
    's/(case \*ast\.ForStmt, \*ast\.RangeStmt:\n\t\t\t\tover = )r\.mentions\(n, t\)/$1false/' \
    go test -count=1 ./workflow
control "a function that is called at once waits for no task" internal/queue/outstanding/outstanding.go \
    's/(at another time\.\n\t\t\t\tover = )r\.mentions\(n, t\)/$1false/' \
    go test -count=1 ./workflow
control "a function literal sleeps where it is written" internal/queue/outstanding/outstanding.go \
    's/case \*ast\.FuncLit, \*ast\.GoStmt/case *ast.GoStmt/' \
    go test -count=1 ./workflow
control "a deferred sleep runs where it is written" internal/queue/outstanding/outstanding.go \
    's/, \*ast\.GoStmt, \*ast\.DeferStmt//' \
    go test -count=1 ./workflow
control "a goto starts the task that it jumps over" internal/queue/outstanding/outstanding.go \
    's/(case \*ast\.LabeledStmt:\n\t\t\t\tover = )true/$1false/' \
    go test -count=1 ./workflow
control "the time of a sleep waits for no task" internal/queue/outstanding/outstanding.go \
    's/over = r\.mentions\(n, t\)\n\t\t\t\tif !over/over = false\n\t\t\t\tif !over/' \
    go test -count=1 ./workflow
control "another variable holds the same run" internal/queue/outstanding/outstanding.go \
    's/ \|\| on != t\.run/ || on == nil/' \
    go test -count=1 ./workflow
control "a sleep beside two tasks has two reports" internal/queue/outstanding/outstanding.go \
    's/!over && !r\.reported\[n\]/!over/' \
    go test -count=1 ./workflow
control "a workflow with a name of its own has that of its type" internal/queue/outstanding/outstanding.go \
    's/if own == nil \{/if own == nil || true {/' \
    go test -count=1 ./workflow
control "a workflow has the name that only its pointer gives" internal/queue/outstanding/outstanding.go \
    's/fd == nil \|\| jobtype\.Signature\(t, method\) != \"\(\) string\"/fd == nil/' \
    go test -count=1 ./workflow
control "a workflow of a command has the path of its package" internal/queue/outstanding/outstanding.go \
    's/if pass\.Pkg\.Name\(\) == \"main\" \{/if false {/' \
    go test -count=1 ./workflow
control "a job sleeps as a workflow does" internal/queue/outstanding/outstanding.go \
    's/if !jobtype\.IsWorkflow\(t\) \|\| /if /' \
    go test -count=1 ./workflow
control "any method of a workflow is its Handle" internal/queue/outstanding/outstanding.go \
    's/ \|\| fd\.Name\.Name != jobtype\.Handle//' \
    go test -count=1 ./workflow
control "a variable from before holds no task" internal/queue/outstanding/outstanding.go \
    's/if v == nil && id\.Name != \"_\" \{/if false {/' \
    go test -count=1 ./workflow
control "a task beside another value is read" internal/queue/outstanding/outstanding.go \
    's/ \|\| len\(statement\.Lhs\) != 1//' \
    go test -count=1 ./workflow
control "any operation of a run starts a task" internal/queue/outstanding/outstanding.go \
    's/return task\{on, v\}, name == start/return task{on, v}, name != ""/' \
    go test -count=1 ./workflow
control "the statements of a case start no task" internal/queue/outstanding/outstanding.go \
    's/\tcase \*ast\.CaseClause:\n\t\tstatements = n\.Body\n//' \
    go test -count=1 ./workflow
control "the statements of a select start no task" internal/queue/outstanding/outstanding.go \
    's/\tcase \*ast\.CommClause:\n\t\tstatements = n\.Body\n//' \
    go test -count=1 ./workflow
control "a task with its type argument has no run" internal/queue/outstanding/outstanding.go \
    's/fun = ast\.Unparen\(instance\.X\)/_ = instance/' \
    go test -count=1 ./workflow
control --in-place "a run that sleeps beside a task has no want" testdata/queue/concurrent/concurrent.go \
    's/(func \(Dropped\) Handle[^}]*Sleep\(0\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control --in-place "a run that waits for its task has a want" testdata/queue/concurrent/concurrent.go \
    's/(func \(Waited\) Handle[^}]*\}[^}]*Sleep\(0\))/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control "a callback in the form that isn't listed has two reports" queuejob/queuejob.go \
    's/known\.Apart\(pass, dispatch\.Callbacks\(pass\)\)/dispatch.Callbacks(pass)/' \
    go test -count=1 ./queuejob
control "a call that gives a sleep its arguments gives no name" internal/queue/outstanding/outstanding.go \
    's/\treturn several\n/\treturn several \&\& false\n/' \
    go test -count=1 ./workflow
control "a workflow has the name of the type that it embeds" internal/queue/outstanding/outstanding.go \
    's/ \|\| embedded\(pass, jobtype\.Declarer\(handle\)\)//' \
    go test -count=1 ./workflow
# Operations of a run on another goroutine.
control "a step on another goroutine suspends the run" internal/queue/bare/bare.go \
    's/\trun \+ "Step": +\w+,\n//' \
    go test -count=1 ./workflow
control "a step without a value on another goroutine suspends the run" internal/queue/bare/bare.go \
    's/\trun \+ "Do": +\w+,\n//' \
    go test -count=1 ./workflow
control "a sleep on another goroutine suspends the run" internal/queue/bare/bare.go \
    's/\trun \+ "Sleep": +\w+,\n//' \
    go test -count=1 ./workflow
control "a sleep until a time on another goroutine suspends the run" internal/queue/bare/bare.go \
    's/\trun \+ "SleepUntil": +\w+,\n//' \
    go test -count=1 ./workflow
control "a wait on another goroutine suspends the run" internal/queue/bare/bare.go \
    's/\trun \+ "WaitFor": +\w+,\n//' \
    go test -count=1 ./workflow
control "a wait with a timeout on another goroutine suspends the run" internal/queue/bare/bare.go \
    's/\trun \+ "WaitWithin": +\w+,\n//' \
    go test -count=1 ./workflow
control "a read of an inbox on another goroutine suspends the run" internal/queue/bare/bare.go \
    's/\t"\(\*" \+ workflow \+ "\.Inbox\[T\]\)\.Next": +\w+,\n//' \
    go test -count=1 ./workflow
control "a read of an inbox with a timeout on another goroutine suspends the run" internal/queue/bare/bare.go \
    's/\t"\(\*" \+ workflow \+ "\.Inbox\[T\]\)\.NextWithin": +\w+,\n//' \
    go test -count=1 ./workflow
control "a wait for a task on another goroutine suspends the run" internal/queue/bare/bare.go \
    's/\twait: +call,\n//' \
    go test -count=1 ./workflow
control "a literal in a goroutine runs on it" internal/queue/bare/bare.go \
    's/if !started\(info, c\) \{/if false {/' \
    go test -count=1 ./workflow
control "an operation that go starts itself runs in Handle" internal/queue/bare/bare.go \
    's/if c\.ParentEdgeKind\(\) == edge\.GoStmt_Call \{/if false {/' \
    go test -count=1 ./workflow
control "a WaitGroup runs its function in Handle" internal/queue/bare/bare.go \
    's/"\(\*sync\.WaitGroup\)\.Go"/""/' \
    go test -count=1 ./workflow
control "a Handle that goes on with the run leaves an operation" internal/queue/bare/bare.go \
    's/last > op\.from/last > op.from \&\& false/' \
    go test -count=1 ./workflow
control "a loop never comes back to what is before" internal/queue/bare/bare.go \
    's/if from != token\.NoPos \{/if false {/' \
    go test -count=1 ./workflow
control "a loop of Handle runs on another goroutine" internal/queue/bare/bare.go \
    's/if from != token\.NoPos \{/if true {/' \
    go test -count=1 ./workflow
control "a deferred operation is reached where it stands" internal/queue/bare/bare.go \
    's/case \*ast\.DeferStmt:\n\t+return token\.NoPos, false\n//' \
    go test -count=1 ./workflow
control "a goto goes nowhere" internal/queue/bare/bare.go \
    's/branch\.Tok == token\.GOTO/branch.Tok == token.FALLTHROUGH/' \
    go test -count=1 ./workflow
control "any label is a goto's" internal/queue/bare/bare.go \
    's/branch\.Tok == token\.GOTO/branch.Tok != token.FALLTHROUGH/' \
    go test -count=1 ./workflow
control "a function that is given the run does nothing with it" internal/queue/bare/bare.go \
    's/(calledOn\(c\)\n\t+if !ok \{\n\t+)return nil/${1}continue/' \
    go test -count=1 ./workflow
control "a type argument hides an operation" internal/queue/bare/bare.go \
    's/c\.ParentEdgeKind\(\) == edge\.IndexExpr_X/false/' \
    go test -count=1 ./workflow
control "a task in a list is dropped" internal/queue/bare/bare.go \
    's/(held\(info, made\)\n\t+)if !ok \{/${1}if !ok \&\& false {/' \
    go test -count=1 ./workflow
control "a task that is dropped may be anywhere" internal/queue/bare/bare.go \
    's/case \*ast\.ExprStmt:\n\t+return nil, true\n//' \
    go test -count=1 ./workflow
control "an inbox beside another value is held alone" internal/queue/bare/bare.go \
    's/ && len\(parent\.Lhs\) == 1//' \
    go test -count=1 ./workflow
control "an inbox in a variable of before is dropped" internal/queue/bare/bare.go \
    's/info\.Defs\[id\] != nil && //' \
    go test -count=1 ./workflow
control "a dropped task has a variable" internal/queue/bare/bare.go \
    's/if v != nil \{/if true {/' \
    go test -count=1 ./workflow
control "a call that gives a step its arguments has options" internal/queue/bare/bare.go \
    's/len\(call\.Args\) < 2/false/' \
    go test -count=1 ./workflow
control "a list of options is a call" internal/queue/bare/bare.go \
    's/(option\)\.\(\*ast\.CallExpr\)\n\t+)if !ok \{\n\t+return true\n\t+\}\n/${1}_ = ok\n/' \
    go test -count=1 ./workflow
control "an option of a variable has a name" internal/queue/bare/bare.go \
    's/fn == nil \|\| fn\.FullName\(\) != workflow\+"\.Backoff"/fn.FullName() != workflow+".Backoff"/' \
    go test -count=1 ./workflow
control "a step with a backoff is tried once" internal/queue/bare/bare.go \
    's/fn\.FullName\(\) != workflow\+"\.Backoff" && //' \
    go test -count=1 ./workflow
control "a step with a timeout is tried once" internal/queue/bare/bare.go \
    's/ && fn\.FullName\(\) != workflow\+"\.Timeout"//' \
    go test -count=1 ./workflow
control "a step that is tried once suspends the run" internal/queue/bare/bare.go \
    's/suspending\[name\] == step && !triedAgain\(info, call\), //' \
    go test -count=1 ./workflow
control "a wait for a task that is tried once suspends the run" internal/queue/bare/bare.go \
    's/name == wait && !again:/name == wait \&\& !again \&\& false:/' \
    go test -count=1 ./workflow
control "a function that Handle calls runs on another goroutine" internal/queue/bare/bare.go \
    's/return c\.Parent\(\)\.ParentEdgeKind\(\) == edge\.GoStmt_Call/return true/' \
    go test -count=1 ./workflow
control "any function starts a goroutine" internal/queue/bare/bare.go \
    's/return fn != nil && fn\.FullName\(\) == "\(\*sync\.WaitGroup\)\.Go"/return fn != nil/' \
    go test -count=1 ./workflow
control "a function in a variable has a name" internal/queue/bare/bare.go \
    's/return fn != nil && fn\.FullName/return fn.FullName/' \
    go test -count=1 ./workflow
control "a function in parentheses is no goroutine's" internal/queue/bare/bare.go \
    's/c = c\.UnparenEnclosing\(\)\n\tswitch/switch/' \
    go test -count=1 ./workflow
control "a function named Handle is a method" internal/queue/bare/bare.go \
    's/fd\.Recv == nil \|\| //' \
    go test -count=1 ./workflow
control "any method is a Handle" internal/queue/bare/bare.go \
    's/fd\.Recv == nil \|\| fd\.Name\.Name != jobtype\.Handle/fd.Recv == nil/' \
    go test -count=1 ./workflow
control "any Handle is a workflow's" internal/queue/bare/bare.go \
    's/!jobtype\.IsWorkflow\(handle\.Signature\(\)\.Recv\(\)\.Type\(\)\) \|\| //' \
    go test -count=1 ./workflow
control "a send before a sleep is once" internal/queue/replayed/replayed.go \
    's/add\(framework\+"mail\.", "mail\.", "Send", "Queue"\)/add(framework+"mail.", "mail.", "Queue")/' \
    go test -count=1 ./workflow
control "a sleep that a Handle returns is none" internal/queue/replayed/replayed.go \
    's/case \*ast\.ReturnStmt:\n\t\tif len\(s\.Results\) == 1 \{/case *ast.ReturnStmt:\n\t\tif len(s.Results) == 2 {/' \
    go test -count=1 ./workflow
control "a wait for no time suspends" internal/queue/replayed/replayed.go \
    's/constant\.Sign\(value\) > 0/constant.Sign(value) >= 0/' \
    go test -count=1 ./workflow
control "a wait after an inbox suspends" internal/queue/replayed/replayed.go \
    's/\(until == "run\.Sleep" \|\| !claimed\)/(until != "" || !claimed)/' \
    go test -count=1 ./workflow
control "a Handle that may end is read on" internal/queue/replayed/replayed.go \
    's/if !goesOn\(info, statement\) \{/if !goesOn(info, statement) \&\& false {/' \
    go test -count=1 ./workflow
control "a sleep of another value is that of the run" internal/queue/replayed/replayed.go \
    's/info\.Uses\[id\] != r \{/info.Uses[id] != r \&\& false {/' \
    go test -count=1 ./workflow
control "a deferred send runs once" internal/queue/replayed/replayed.go \
    's/if d, ok := statement\.\(\*ast\.DeferStmt\); ok \{/if d, ok := statement.(*ast.DeferStmt); ok \&\& false {\n\t\t\t_ = d/' \
    go test -count=1 ./workflow
control "a Handle with a goto is in order" internal/queue/replayed/replayed.go \
    's/return ok \&\& b\.Tok == token\.GOTO/return ok \&\& b.Tok == token.GOTO \&\& false/' \
    go test -count=1 ./workflow
control "a deferred function sends nothing" internal/queue/replayed/replayed.go \
    's/writes = append\(writes, write\{call, name, true\}\)/_ = name/' \
    go test -count=1 ./workflow
control "a deferred function that returns is read on" internal/queue/replayed/replayed.go \
    's/if !goesOn\(info, statement\) \{\n\t\t\tbreak/if false {\n\t\t\tbreak/' \
    go test -count=1 ./workflow
control "an increment that asks for its count runs again" internal/queue/replayed/replayed.go \
    's/ && strings\.Contains\(constant\.StringVal\(t\.Value\), column\)/ \&\& false/' \
    go test -count=1 ./workflow
control "a query of a variable has no condition" internal/queue/replayed/replayed.go \
    's/if !builtHere\(info, query\) \{/if false {/' \
    go test -count=1 ./workflow
control "a scope has no condition" internal/queue/replayed/replayed.go \
    's/return !literal\n\t\t\tcase/return !literal \&\& false\n\t\t\tcase/' \
    go test -count=1 ./workflow
control "another query has no condition" internal/queue/replayed/replayed.go \
    's/return !builtHere\(info, arg\)/return false/' \
    go test -count=1 ./workflow
control "a column that a workflow is given is another" internal/queue/replayed/replayed.go \
    's/return arg == c\.Args\[0\] && /return false \&\& /' \
    go test -count=1 ./workflow
control --in-place "a workflow that sends again has no want" testdata/queue/replayed/replayed.go \
    's/(defer mail\.Send\(run, welcome\(\)\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestWorkOutsideAStepRunsAgain ./oracle'
control --in-place "a workflow that sends once has a want" testdata/queue/replayed/replayed.go \
    's/(return mail\.Send\(run, welcome\(\)\)\n)/return mail.Send(run, welcome()) \/\/ want `x`\n/' \
    sh -c 'cd testdata && go test -count=1 -run TestWorkOutsideAStepRunsAgain ./oracle'
control "a Handle that another calls ends the run" internal/queue/bare/bare.go \
    's/ \|\| jobtype\.Called\(pass, handle\)//' \
    go test -count=1 ./workflow
# A job or a workflow in a form that the application doesn't know, both analyzers.
control "what only a test imports lists a job" internal/queue/known/known.go \
    's/program\.Facts\(pass\)/append(program.Facts(pass)[:0], pass.AllPackageFacts()...)/' \
    go test -count=1 ./queuejob
control "what a package dispatches isn't a fact" internal/queue/known/known.go \
    's/\t\tpass\.ExportPackageFact\(&Fact\{imported\}\)\n//' \
    go test -count=1 ./queuejob
control "a package has only its own dispatches and those of its imports" internal/queue/known/known.go \
    's/packages\[p\.Path\] = p\n/if p.Path == f.Package.Path() {\n\t\t\t\tpackages[p.Path] = p\n\t\t\t}\n/' \
    go test -count=1 ./internal/queue/known
control "a listed form of a mistake has a report too" internal/queue/known/known.go \
    's/return slices\.Contains\(found\.Listed, jobtype\.Name\(value\.Type\)\)/return false/' \
    go test -count=1 ./queuejob
control "a listed workflow of a mistake has a report too" workflow/workflow.go \
    's/pass, known\.Workflows\(pass, workflows\)\)/pass, workflows)\n\t\tknown.Workflows(pass, workflows)/' \
    go test -count=1 ./workflow
control "a callback that the application doesn't know isn't read" internal/queue/known/known.go \
    's/slices\.Concat\(dispatch\.Jobs\(pass\), dispatch\.Callbacks\(pass\)\)/dispatch.Jobs(pass)/' \
    go test -count=1 ./queuejob
control "a callback that is no job is known" internal/queue/known/known.go \
    's/ \|\| how == dispatch\.Called && handle\.IsCallback\(t\)//; s/\t"[^"\n]*queue\/handle"\n//' \
    go test -count=1 ./queuejob
control "a dispatched callback has two reports" internal/queue/known/known.go \
    's/how == dispatch\.Called && //' \
    go test -count=1 ./queuejob
control "a dispatch that can't run has two reports" internal/queue/known/known.go \
    's/!k\.runs\(t, value\.How\) \|\| //' \
    go test -count=1 ./queuejob
control "a type whose pointer has another name has one form" internal/queue/known/known.go \
    's/ \|\| jobtype\.PointerSignature\(t, k\.name\) != ""//' \
    go test -count=1 ./queuejob
control "a workflow's name is a job's" internal/queue/known/known.go \
    's/"WorkflowName"/"JobName"/' \
    go test -count=1 ./workflow
control "a test lists the application's jobs" internal/queue/known/known.go \
    's/; !ok && !dispatch\.InTest\(pass, place\.Pos\(\)\)/; !ok/' \
    go test -count=1 ./queuejob
control "a test dispatches the application's jobs" internal/queue/known/known.go \
    's/; ok && !dispatch\.InTest\(pass, value\.At\.Pos\(\)\)/; ok/' \
    go test -count=1 ./queuejob
control "the job of a queued listener is in no list" internal/queue/known/known.go \
    's/(case dispatch\.Heard:\n)[^\n]*\n/$1/' \
    go test -count=1 ./queuejob
control "the types of a list in a variable aren't read" internal/queue/known/known.go \
    's/; fact != nil \{/; fact != nil \&\& false {/' \
    go test -count=1 ./queuejob
control "a form that a list has isn't known" internal/queue/known/known.go \
    's/if known\[given\.Type\] \{/if known[given.Type] \&\& false {/' \
    go test -count=1 ./queuejob
control "a form that another package lists isn't known" internal/queue/known/known.go \
    's/append\(slices\.Clone\(imported\), \*own\)/[]Package{*own}/' \
    go test -count=1 ./queuejob
control "a dispatch beside its list isn't read" internal/queue/known/known.go \
    's/range side\.Given \{/range side.Given[:0] {/' \
    go test -count=1 ./queuejob
control "two dispatches of another package have two reports" internal/queue/known/known.go \
    's/if places\[given\.Type\] == nil \{/if true {/' \
    go test -count=1 ./queuejob
control "two dispatches on a line have two places" internal/queue/known/known.go \
    's/slices\.Compact\(places\[given\.Type\]\)/places[given.Type]/' \
    go test -count=1 ./queuejob
control "a type and its pointer have one name" internal/queue/jobtype/jobtype.go \
    's/star, t = "\*", pointer\.Elem\(\)/t = pointer.Elem()/' \
    go test -count=1 ./queuejob
control "a generic type has one name" internal/queue/jobtype/jobtype.go \
    's/named\.TypeArgs\(\)\.Len\(\) > 0 \|\| //' \
    go test -count=1 ./queuejob
control "a type of a function has a name" internal/queue/jobtype/jobtype.go \
    's/ \|\| named\.Obj\(\)\.Parent\(\) != named\.Obj\(\)\.Pkg\(\)\.Scope\(\)//' \
    go test -count=1 ./queuejob
control --in-place "a dispatch in a form that isn't known has no want" testdata/queue/unknown/unknown.go \
    's/(DispatchSync\(ctx, Letter\{\}\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAnApplicationKnowsOneForm ./oracle'
control --in-place "a dispatch in a known form has a want" testdata/queue/unknown/unknown.go \
    's/(queue\.Dispatch\(ctx, Import\{ID: 1\}\))/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestAnApplicationKnowsOneForm ./oracle'
control --in-place "a report at a list has another place than the dispatch" testdata/queue/unknown/listing/listing.go \
    's/sender\\\.go:46/sender\\.go:47/' \
    sh -c 'cd testdata && go test -count=1 -run TestTheListHasTheDispatchesOfItsImports ./oracle'
control --in-place "the hint at a report needs a row in SITES.md" testdata/queue/unknown/unknown.go \
    's/\(\?<hint>( \\\(the list has [^\n`]*)\)\$`/$1`/' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
control "a callback is dispatched" internal/queue/known/known.go \
    's/\t\tdo = "give"\n//' \
    go test -count=1 ./queuejob
control "a list that has a pointer has a value" internal/queue/known/known.go \
    's/other, address := "\*"\+name, "&"/other, address := "*"+name, ""/' \
    go test -count=1 ./queuejob
control "a report has each place" internal/queue/known/known.go \
    's/more > 0 \{/more > 99 {/' \
    go test -count=1 ./queuejob
control "one place is a list of places" internal/queue/known/known.go \
    's/if last == 0 \{/if last < 0 {/' \
    go test -count=1 ./queuejob
# The names that a run of a workflow reaches twice, the workflow analyzer.
control "a step that Go starts has no name" internal/queue/repeat/repeat.go \
    's/\trun \+ "Go": [^\n]*\n//' \
    go test -count=1 ./workflow
control "a SleepUntil has no name" internal/queue/repeat/repeat.go \
    's/\trun \+ "SleepUntil": [^\n]*\n//' \
    go test -count=1 ./workflow
control "a WaitWithin waits for no token" internal/queue/repeat/repeat.go \
    's/\trun \+ "WaitWithin": [^\n]*\n//' \
    go test -count=1 ./workflow
control "a Next reads no inbox" internal/queue/repeat/repeat.go \
    's/\tinbox \+ "Next": [^\n]*\n//' \
    go test -count=1 ./workflow
control "the statements of a case aren't read" internal/queue/repeat/repeat.go \
    's/r\.sequence\(n\.Body, report\)(\n\t\tcase \*ast\.CommClause)/_ = n$1/' \
    go test -count=1 ./workflow
control "the statements of a select aren't read" internal/queue/repeat/repeat.go \
    's/(case \*ast\.CommClause:\n\t\t\t)r\.sequence\(n\.Body, report\)/$1_ = n/' \
    go test -count=1 ./workflow
control "a step after a return is certain" internal/queue/repeat/repeat.go \
    's/if r\.leaves\(statement\) \{/if false {/' \
    go test -count=1 ./workflow
control "a loop that ends early runs twice" internal/queue/repeat/repeat.go \
    's/ \|\| slices\.ContainsFunc\(loop\.Body\.List, r\.leaves\)//' \
    go test -count=1 ./workflow
control "a step repeated in a pass of a loop has two reports" internal/queue/repeat/repeat.go \
    's/if times\[o\.reached\] == 1 \{/if times[o.reached] > 0 {/' \
    go test -count=1 ./workflow
control "a loop over 1 runs twice" internal/queue/repeat/repeat.go \
    's/MakeInt64\(2\)/MakeInt64(1)/' \
    go test -count=1 ./workflow
control "a loop over a list of one runs twice" internal/queue/repeat/repeat.go \
    's/len\(literal\.Elts\) < 2/len(literal.Elts) < 1/' \
    go test -count=1 ./workflow
control "a loop over a map is certain to run twice" internal/queue/repeat/repeat.go \
    's/return !keyed/return !keyed || keyed/' \
    go test -count=1 ./workflow
control "what an if does first isn't read" internal/queue/repeat/repeat.go \
    's/ast\.Inspect\(statement\.Init, collect\)/_ = collect/' \
    go test -count=1 ./workflow
control "the condition of an if isn't read" internal/queue/repeat/repeat.go \
    's/ast\.Inspect\(statement\.Cond, collect\)/_ = collect/' \
    go test -count=1 ./workflow
control "a function literal runs where it is written" internal/queue/repeat/repeat.go \
    's/(case \*ast\.FuncLit:\n\t\t\treturn) false(\n\t\tcase \*ast\.BinaryExpr)/$1 true$2/' \
    go test -count=1 ./workflow
control "an operand of an and always runs" internal/queue/repeat/repeat.go \
    's/n\.Op != token\.LAND && //' \
    go test -count=1 ./workflow
control "an operand of an or always runs" internal/queue/repeat/repeat.go \
    's/ && n\.Op != token\.LOR//' \
    go test -count=1 ./workflow
control "a return in a function literal leaves the statements around it" internal/queue/repeat/repeat.go \
    's/(case \*ast\.FuncLit:\n\t\t\treturn) false(\n\t\tcase \*ast\.IfStmt)/$1 true$2/' \
    go test -count=1 ./workflow
control "an error check leaves the statements around it" internal/queue/repeat/repeat.go \
    's/if n\.Else == nil && r\.failed\(n\.Cond\) \{/if false {/' \
    go test -count=1 ./workflow
control "the else of an error check never leaves" internal/queue/repeat/repeat.go \
    's/n\.Else == nil && //' \
    go test -count=1 ./workflow
control "a return doesn't leave" internal/queue/repeat/repeat.go \
    's/\*ast\.ReturnStmt, \*ast\.BranchStmt/*ast.BranchStmt/' \
    go test -count=1 ./workflow
control "a break doesn't leave" internal/queue/repeat/repeat.go \
    's/case \*ast\.ReturnStmt, \*ast\.BranchStmt/case *ast.ReturnStmt/' \
    go test -count=1 ./workflow
control "a panic doesn't leave" internal/queue/repeat/repeat.go \
    's/found = found \|\| ok && [^\n]*/_, _ = id, ok/' \
    go test -count=1 ./workflow
control "err == nil is an error check" internal/queue/repeat/repeat.go \
    's/binary\.Op == token\.NEQ && //' \
    go test -count=1 ./workflow
control "a check for one error is an error check" internal/queue/repeat/repeat.go \
    's/r\.info\.Types\[binary\.Y\]\.IsNil\(\) &&/true \&\&/' \
    go test -count=1 ./workflow
control "a check for any value is an error check" internal/queue/repeat/repeat.go \
    's/types\.Identical\(r\.info\.TypeOf\(binary\.X\)[^\n]*/binary.X != nil/' \
    go test -count=1 ./workflow
control "the first read of any inbox is of a token that is known" internal/queue/repeat/repeat.go \
    's/ && r\.calls\(opened, run\+"Inbox"\)//' \
    go test -count=1 ./workflow
control "a name that isn't a constant is empty" internal/queue/repeat/repeat.go \
    's/if value == nil \{\n\t\treturn "", false/if value == nil {\n\t\treturn "", true/' \
    go test -count=1 ./workflow
control "two runs share their names" internal/queue/repeat/repeat.go \
    's/(\treturn operation\{reached\{)v, /\t_ = v\n\n$1nil, /' \
    go test -count=1 ./workflow
control "a sleep and a step share their names" internal/queue/repeat/repeat.go \
    's/reached\{v, format, name\}/reached{v, step, name}/' \
    go test -count=1 ./workflow
control "a call with its type argument has no run" internal/queue/repeat/repeat.go \
    's/fun = instance\.X/_ = instance/' \
    go test -count=1 ./workflow
control "any option names a sleep" internal/queue/repeat/repeat.go \
    's/ \|\| !r\.calls\(option, workflow\+"\.Named"\)//' \
    go test -count=1 ./workflow
control "a sleep whose name is empty has a name" internal/queue/repeat/repeat.go \
    's/return name, ok && name != ""/return name, ok/' \
    go test -count=1 ./workflow
control --in-place "a run that reaches a name twice has no want" testdata/queue/repeated/repeated.go \
    's/(SleepUntil\(time\.Time\{\}, workflow\.Named\("grace"\)\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control --in-place "a run that completes has a want" testdata/queue/repeated/repeated.go \
    's/(_ = run\.Do\("send again", work\))/$1 \/\/ want "x"/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
# What an Inertia page can't render: its prop functions, a prop called head, and its
# title template, the inertiapage analyzer.
control "a prop function may have more parameters" internal/web/prop/prop.go \
    's/sig\.Params\(\)\.Len\(\) != 1/sig.Params().Len() < 1/' \
    go test -count=1 ./inertiapage
control "a prop function may take anything" internal/web/prop/prop.go \
    's/ \|\| !is\(sig\.Params\(\)\.At\(0\)\.Type\(\), "context\.Context"\)//' \
    go test -count=1 ./inertiapage
control "a prop function may have more results" internal/web/prop/prop.go \
    's/sig\.Results\(\)\.Len\(\) != 2/sig.Results().Len() < 2/' \
    go test -count=1 ./inertiapage
control "a prop function's second result may be anything" internal/web/prop/prop.go \
    's/ \|\| !is\(sig\.Results\(\)\.At\(1\)\.Type\(\), "error"\)//' \
    go test -count=1 ./inertiapage
control "an alias of context.Context is another type to a prop" internal/web/prop/prop.go \
    's/types\.TypeString\(types\.Unalias\(t\), nil\)/types.TypeString(t, nil)/' \
    go test -count=1 ./inertiapage
control "a function that encodes itself is reported" internal/web/prop/prop.go \
    's/ \|\| types\.NewMethodSet\(types\.NewPointer\(t\)\)\.Len\(\) > 0//' \
    go test -count=1 ./inertiapage
control "a function whose pointer encodes itself is reported" internal/web/prop/prop.go \
    's/types\.NewMethodSet\(types\.NewPointer\(t\)\)/types.NewMethodSet(t)/' \
    go test -count=1 ./inertiapage
control --in-place "a prop function's want names another type than the framework" testdata/web/propfunc/propfunc.go \
    's/this is a func\\\(\\\*web\\\.Request\\\)/this is a func\\(\\*web\\.Response\\)/' \
    sh -c 'cd testdata && go test -count=1 -run TestAPropFunctionThatIsntCalledFailsThePage ./oracle'
control --in-place "a prop function that isn't called has no want" testdata/web/propfunc/propfunc.go \
    's/"total": count\(\)\}/"total": count}/' \
    sh -c 'cd testdata && go test -count=1 -run TestAPropFunctionThatIsntCalledFailsThePage ./oracle'
control "a later argument of inertia.Render isn't read" internal/web/prop/prop.go \
    's/call\.Args\[1:\]/call.Args[1:min(2, len(call.Args))]/' \
    go test -count=1 ./inertiapage
control "the value given to inertia.Share isn't read" internal/web/prop/prop.go \
    's/\t\t\tc\.value\(call\.Args\[2\]\)\n//' \
    go test -count=1 ./inertiapage
control "one call that gives the arguments of inertia.Share has three" internal/web/prop/prop.go \
    's/if len\(call\.Args\) == 3 \{/if true {/' \
    go test -count=1 ./inertiapage
control "the value given to inertia.Scroll isn't read" internal/web/prop/prop.go \
    's/\tcase "Scroll":\n[^\n]*\n//' \
    go test -count=1 ./inertiapage
control "any literal with a function shares props" internal/web/prop/prop.go \
    's/if !is\(c\.TypesInfo\.TypeOf\(lit\), inertia\+"Middleware"\) \{/if false {/' \
    go test -count=1 ./inertiapage
control "props returned with an error are shared" internal/web/prop/prop.go \
    's/ && c\.TypesInfo\.Types\[result\.Results\[1\]\]\.IsNil\(\)//' \
    go test -count=1 ./inertiapage
control "a shared call that gives both results has two" internal/web/prop/prop.go \
    's/if ok && len\(result\.Results\) == 2 && /if ok \&\& /' \
    go test -count=1 ./inertiapage
control "a function inside Share returns the shared props" internal/web/prop/prop.go \
    's/return !nested/return !nested || true/' \
    go test -count=1 ./inertiapage
control "a Share literal isn't read" internal/web/prop/prop.go \
    's/return e\.Body/return nil/' \
    go test -count=1 ./inertiapage
control "a Share function by name isn't read" internal/web/prop/prop.go \
    's/\t\tname = e\n//' \
    go test -count=1 ./inertiapage
control "a Share method isn't read" internal/web/prop/prop.go \
    's/name = e\.Sel/_ = e.Sel/' \
    go test -count=1 ./inertiapage
control "a map[string]any isn't props" internal/web/prop/prop.go \
    's/ && !types\.Identical\(t, anyMap\)//' \
    go test -count=1 ./inertiapage
control "a map of functions is props" internal/web/prop/prop.go \
    's/!ok \|\| !is\(t, inertia\+"Props"\) && !types\.Identical\(t, anyMap\)/!ok || t == nil/' \
    go test -count=1 ./inertiapage
control "props inside others aren't read" internal/web/prop/prop.go \
    's/\tc\.props\(e, "", map\[string\]bool\{\}\)\n//' \
    go test -count=1 ./inertiapage
control "a pointer to a page isn't read" internal/web/prop/prop.go \
    's/\t\tt = pointer\.Elem\(\)/\t\t_ = pointer/' \
    go test -count=1 ./inertiapage
control "a function in a page's field isn't reported" internal/web/prop/prop.go \
    's/if neverCalled\(f\.of\.Type\(\)\) \{/if false {/' \
    go test -count=1 ./inertiapage
control "an omitzero field always gives a prop" internal/web/prop/prop.go \
    's/strings\.Contains\(options, "omitzero"\) \|\| //' \
    go test -count=1 ./inertiapage
control "an omitempty field always gives a prop" internal/web/prop/prop.go \
    's/ \|\| strings\.Contains\(options, "omitempty"\)//' \
    go test -count=1 ./inertiapage
control "a page's earlier field keeps its name" internal/web/prop/prop.go \
    's/(\t\tfields\[cmp\.Or)/\t\tif _, ok := fields[cmp.Or(name, f.Name())]; ok {\n\t\t\tcontinue\n\t\t}\n$1/' \
    go test -count=1 ./inertiapage
control "a page's field that json skips gives a prop" internal/web/prop/prop.go \
    's/if tag == "-" \{/if false {/' \
    go test -count=1 ./inertiapage
control "a page's embedded struct is one prop" internal/web/prop/prop.go \
    's/if inlined && isStruct \{/if inlined \&\& isStruct \&\& false {/' \
    go test -count=1 ./inertiapage
control "any struct in a page gives its fields" internal/web/prop/prop.go \
    's/f\.Embedded\(\) && name == ""/name == ""/' \
    go test -count=1 ./inertiapage
control "a page's embedded struct with a name gives its fields" internal/web/prop/prop.go \
    's/f\.Embedded\(\) && name == ""/f.Embedded()/' \
    go test -count=1 ./inertiapage
control "a page's field that isn't exported gives a prop" internal/web/prop/prop.go \
    's/if !f\.Exported\(\) \{/if false {/' \
    go test -count=1 ./inertiapage
control "a page's embedded pointer is never nil" internal/web/prop/prop.go \
    's/; ok && inlined \{/; ok \&\& inlined \&\& false {/' \
    go test -count=1 ./inertiapage
control "an embedded pointer inside an embedded struct is never nil" internal/web/prop/prop.go \
    's/if !collect\(fields, f\.Type\(\)\) \{/if !collect(fields, f.Type()) \&\& false {/' \
    go test -count=1 ./inertiapage
control "a prop function whose type isn't known is reported" internal/web/prop/prop.go \
    's/words := schema\.TypeWords\(format, args\.\.\.\); words != ""/words := schema.TypeWords(format, args...); true/' \
    go test -count=1 ./inertiapage
control "a prop called head is taken" internal/web/prop/prop.go \
    's/name == "head" \|\| //' \
    go test -count=1 ./inertiapage
control "a prop whose name only starts like head is refused" internal/web/prop/prop.go \
    's/HasPrefix\(name, "head\."\)/HasPrefix(name, "head")/' \
    go test -count=1 ./inertiapage
control "head is refused inside another prop" internal/web/prop/prop.go \
    's/if kind != "" && /if /' \
    go test -count=1 ./inertiapage
control "a computed name of a prop is known" internal/web/prop/prop.go \
    's/if value == nil \{/if false {/' \
    go test -count=1 ./inertiapage
control "a page's field called head is taken" internal/web/prop/prop.go \
    's/\t\tif isHead\(name\) \{/\t\tif false {/' \
    go test -count=1 ./inertiapage
control "a page's field with omitzero always takes the name head" internal/web/prop/prop.go \
    's/if f\.omitted \{/if false {/' \
    go test -count=1 ./inertiapage
control --in-place "the want of a prop called head isn't what the framework says" testdata/web/headprop/headprop.go \
    's/Props\{key: nil\}\) \/\/ want `the page prop/Props{key: nil}) \/\/ want `the shared prop/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control "an empty title template is read" internal/web/title/title.go \
    's/text != "" && //' \
    go test -count=1 ./inertiapage
control "a title template may have two places for the title" internal/web/title/title.go \
    's/strings\.Count\(text, "%s"\) != 1/strings.Count(text, "%s") < 1/' \
    go test -count=1 ./inertiapage
control "a title template in a case isn't read" internal/web/title/title.go \
    's/(case \*ast\.CaseClause:\n)\t\t\tlist = n\.Body\n/$1/' \
    go test -count=1 ./inertiapage
control "a title template in a select isn't read" internal/web/title/title.go \
    's/(case \*ast\.CommClause:\n)\t\t\tlist = n\.Body\n/$1/' \
    go test -count=1 ./inertiapage
control "a title template is read whatever comes next" internal/web/title/title.go \
    's/ && rendersNext\(pass\.TypesInfo, list\[i\+1:\]\)/ \&\& i >= 0/' \
    go test -count=1 ./inertiapage
control "no call after a merge gives another head" internal/web/title/title.go \
    's/if mayMerge\(info, stmt\) \{/if false {/' \
    go test -count=1 ./inertiapage
control "a call in a prop function may give another head" internal/web/title/title.go \
    's/case \*ast\.FuncLit:\n\t\t\treturn false\n//' \
    go test -count=1 ./inertiapage
control "a call given the request gives no other head" internal/web/title/title.go \
    's/case "\*go\.laravel\.com\/web\.Request", /case /' \
    go test -count=1 ./inertiapage
control "a call given a context gives no other head" internal/web/title/title.go \
    's/web\.Request", "context\.Context":/web.Request":/' \
    go test -count=1 ./inertiapage
control "a page returned with an error is a handler's" internal/web/title/title.go \
    's/if len\(result\.Results\) != 1 \{/if len(result.Results) < 1 {/' \
    go test -count=1 ./inertiapage
control "inertia.RenderPage renders no head" internal/web/title/title.go \
    's/, "go\.laravel\.com\/inertia\.RenderPage"//' \
    go test -count=1 ./inertiapage
control "a view always renders the head" internal/web/title/title.go \
    's/"go\.laravel\.com\/inertia\.RenderPage"/"go.laravel.com\/inertia.RenderPage", "go.laravel.com\/web.View"/' \
    go test -count=1 ./inertiapage
control "any function given a head merges it" internal/web/title/title.go \
    's/!ok \|\| !calls\(info, call, "go\.laravel\.com\/head\.Merge"\) \|\| /!ok || /' \
    go test -count=1 ./inertiapage
control "one call that gives the arguments of head.Merge has two" internal/web/title/title.go \
    's/ \|\| len\(call\.Args\) != 2//' \
    go test -count=1 ./inertiapage
control "any field of a head is its title template" internal/web/title/title.go \
    's/ && field\.Key\.\(\*ast\.Ident\)\.Name == "TitleTemplate"//' \
    go test -count=1 ./inertiapage
control "a computed title template is known" internal/web/title/title.go \
    's/ && info\.Types\[field\.Value\]\.Value != nil//' \
    go test -count=1 ./inertiapage
control --in-place "the want of a title template isn't what the framework says" testdata/web/title/title.go \
    's/want `the title template "Get" must hold/want `the title template "Got" must hold/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control "a later argument of inertia.Render replaces no prop" internal/web/prop/prop.go \
    's/if known && later\[name\] \{/if false {/' \
    go test -count=1 ./inertiapage
control "an earlier argument of inertia.Render replaces a later one" internal/web/prop/prop.go \
    's/slices\.Backward\(call\.Args\[1:\]\)/slices.All(call.Args[1:])/' \
    go test -count=1 ./inertiapage
control "a Share function of two middleware is read twice" internal/web/prop/prop.go \
    's/ \|\| c\.read\[body\]//' \
    go test -count=1 ./inertiapage
control "a call of a function in a variable gives no other head" internal/web/title/title.go \
    's/found \|\| variable \|\| literal/found || variable \&\& false || literal/' \
    go test -count=1 ./inertiapage
control "a call of a literal gives no other head" internal/web/title/title.go \
    's/found \|\| variable \|\| literal/found || variable || literal \&\& false/' \
    go test -count=1 ./inertiapage
# The hints and the fixes of the route area's and the web area's reports.
control "a name that the call shows whole starts elsewhere" internal/route/clash/clash.go \
    's/if start == "" \{/if false {/' \
    go test -count=1 ./routetable
control "a path with all its parameters lacks one" internal/route/clash/clash.go \
    's/if i > 0 \{/if i >= 0 {/' \
    go test -count=1 ./routetable
control "the root has a mux's end in a hint" internal/route/clash/clash.go \
    's/strings\.TrimSuffix\(path, "\{\$\}"\)/path/' \
    go test -count=1 ./routetable
control "any earlier route is the one in conflict" internal/route/clash/clash.go \
    's/if !strings\.Contains\(refused, " conflicts[^\n]*\{/if false {/' \
    go test -count=1 ./routetable
control "two routes that share some requests are the same without a ?" internal/route/clash/clash.go \
    's/case same && /case (same || true) \&\& /' \
    go test -count=1 ./routetable
control "a route answers for one of other methods" internal/route/clash/clash.go \
    's/ && slices\.Equal\(added\.of\.Methods, earlier\.of\.Methods\)//' \
    go test -count=1 ./routetable
control "a route with a ? answers no more than the other" internal/route/clash/clash.go \
    's/if other := (.*); !strings\.Contains\(other\.of\.URI, "\?\}"\) \{/if other := $1; other.text != "" {/' \
    go test -count=1 ./routetable
control "the methods of a redirect are in every conflict of it" internal/route/clash/clash.go \
    's/case methods && /case (methods || true) \&\& /' \
    go test -count=1 ./routetable
control "every route of all methods is a redirect" internal/route/clash/clash.go \
    's/methods && p\.of\.Redirect/methods/' \
    go test -count=1 ./routetable
control "only the later route of a conflict has a hint" internal/route/clash/clash.go \
    's/range \[\]pattern\{added, earlier\} \{/range []pattern{added} {/' \
    go test -count=1 ./routetable
control "only the earlier route of a conflict has a hint" internal/route/clash/clash.go \
    's/range \[\]pattern\{added, earlier\} \{\n\t\t\tswitch/range []pattern{added, earlier} {\n\t\t\tif i == 0 {\n\t\t\t\tcontinue\n\t\t\t}\n\t\t\tswitch/' \
    go test -count=1 ./routetable
control "a permanent redirect answers only GET" internal/route/table/table.go \
    's/ \|\| r\.Method == "PermanentRedirect"/ || r.Method == "-"/' \
    go test -count=1 ./routetable
control "a parameter of a path that can't be read has a name" internal/route/constraint/constraint.go \
    's/if uri\.Problem\(r\.Path\) != "" \|\| /if /' \
    go test -count=1 ./routetable
control "a constraint's name is in a path that lacks it" internal/route/constraint/constraint.go \
    's/ \|\| !slices\.Contains\(strings\.Split[^\n]*\{/ {/' \
    go test -count=1 ./routetable
control "a prop function of several values gives the last" internal/web/prop/prop.go \
    's/if value != nil \{\n\t\t\treturn nil/if false {\n\t\t\treturn nil/' \
    go test -count=1 ./inertiapage
control "the error of a prop function is its value" internal/web/prop/prop.go \
    's/if types\.Implements\(result\.Type\(\), errorType\) \{/if false {/' \
    go test -count=1 ./inertiapage
control "a prop function gives a function" internal/web/prop/prop.go \
    's/value\.Underlying\(\)\.\(\*types\.Signature\); ok \{/value.Underlying().(*types.Signature); ok \&\& false {/' \
    go test -count=1 ./inertiapage
control "a scroll prop takes any value" internal/web/prop/prop.go \
    's/Lookup\(nil, "ScrollMetadata"\) == nil/Lookup(nil, "ScrollMetadata") == nil \&\& false/' \
    go test -count=1 ./inertiapage
control "a scroll prop's function always gives a value" internal/web/prop/prop.go \
    's/if value != nil && types\.NewMethodSet/if types.NewMethodSet/' \
    go test -count=1 ./inertiapage
control "a field of a function without a value can be declared" internal/web/prop/prop.go \
    's/if value == nil \|\| f\.of\.Embedded/if f.of.Embedded/' \
    go test -count=1 ./inertiapage
control "an embedded function can be declared as a field" internal/web/prop/prop.go \
    's/ \|\| f\.of\.Embedded\(\)//' \
    go test -count=1 ./inertiapage
control "a field of a type argument can be declared" internal/web/prop/prop.go \
    's/ \|\| f\.of\.Origin\(\) != f\.of//' \
    go test -count=1 ./inertiapage
control "a field of another module can be declared" internal/web/prop/prop.go \
    's/ \|\| !hint\.Ours\(c\.Pass, f\.of\.Pkg\(\)\)/ || !hint.Ours(c.Pass, f.of.Pkg()) \&\& false/' \
    go test -count=1 ./inertiapage
control "the field to declare is of another type" internal/web/prop/prop.go \
    's/(\t+)value := loaded\(f\.of/$1f.in = types.Typ[types.Int]\n$1value := loaded(f.of/' \
    go test -count=1 ./inertiapage
# The routes that answer nothing: a second fallback, and routing.In without values.
control "the fallbacks of two domains are of one" internal/route/table/table.go \
    's/\[2\]string\{on\.domain, on\.prefix\}/[2]string{"", on.prefix}/' \
    go test -count=1 ./routetable
control "the fallbacks of two prefixes are of one" internal/route/table/table.go \
    's/\[2\]string\{on\.domain, on\.prefix\}/[2]string{on.domain, ""}/' \
    go test -count=1 ./routetable
control "the first fallback is unanswered too" internal/route/table/table.go \
    's/if on\.table\.fallbacks\[at\] \{/if true {/' \
    go test -count=1 ./routetable
control "a second fallback in a test is reported" internal/route/clash/clash.go \
    's/"_test\.go"/"_nothing"/' \
    go test -count=1 ./routetable
control "routing.In with values is reported" internal/route/constraint/constraint.go \
    's/ \|\| len\(given\.Args\) != 0//' \
    go test -count=1 ./routetable
control "any constraint without arguments is routing.In" internal/route/constraint/constraint.go \
    's/ \|\| fn\.FullName\(\) != "go\.laravel\.com\/routing\.In"//' \
    go test -count=1 ./routetable
control "routing.In in a test is reported" internal/route/constraint/constraint.go \
    's/"_test\.go"/"_nothing"/' \
    go test -count=1 ./routetable
# A route of a group that is registered on the router outside it.
control "a group's function without the router's name is read" internal/route/outside/outside.go \
    's/ \|\| names\[0\]\.Name == "_"//' \
    go test -count=1 ./routetable
control "a redirect outside its group is reported" internal/route/outside/outside.go \
    's/"Resource": true, "Singleton": true,/"Resource": true, "Singleton": true, "Redirect": true,/' \
    go test -count=1 ./routetable
control "a prefix of a slash is lost" internal/route/outside/outside.go \
    's/ok && strings\.Trim\(prefix, "\/"\) != ""/ok && prefix != ""/' \
    go test -count=1 ./routetable
control "a middleware of no one is lost" internal/route/outside/outside.go \
    's/len\(e\.Args\) > 0 && //' \
    go test -count=1 ./routetable
control "a spread of middleware is lost" internal/route/outside/outside.go \
    's/ && !e\.Ellipsis\.IsValid\(\)//' \
    go test -count=1 ./routetable
control "an empty domain is lost" internal/route/outside/outside.go \
    's/domain != ""/domain != "-"/' \
    go test -count=1 ./routetable
control "a group that adds nothing is reported" internal/route/outside/outside.go \
    's/ \|\| len\(lost\) == 0//' \
    go test -count=1 ./routetable
control "a literal in a group's function is read" internal/route/outside/outside.go \
    's/(case \*ast\.FuncLit:\n\t\t\treturn )false/$1true/' \
    go test -count=1 ./routetable
control "a group's parameter that is set again is followed" internal/route/outside/outside.go \
    's/len\(f\.assigned\[g\.parameter\]\) > 0 \|\| //' \
    go test -count=1 ./routetable
control "a variable that is set again is followed" internal/route/outside/outside.go \
    's/if len\(f\.assigned\[v\]\) > 0 \{/if false {/' \
    go test -count=1 ./routetable
control "an outer router that is set again is followed" internal/route/outside/outside.go \
    's/if at >= first \{/if at >= first && false {/' \
    go test -count=1 ./routetable
control "a router changed in place is followed to a group" internal/route/outside/outside.go \
    's/if inPlace \{/if false && inPlace {/' \
    go test -count=1 ./routetable
control "a route outside its group in a test is reported" internal/route/outside/outside.go \
    's/"_test\.go"/"_nothing"/' \
    go test -count=1 ./routetable
control "a route with the group's middleware of its own is reported" internal/route/outside/outside.go \
    's/ \|\| f\.shares\(middleware/ || false \&\& f.shares(middleware/' \
    go test -count=1 ./routetable
control "any middleware of a route's own is the group's" internal/route/outside/outside.go \
    's/return spread \|\| /return true || spread || /' \
    go test -count=1 ./routetable
control "a middleware that isn't known is none of the group's" internal/route/outside/outside.go \
    's/return spread \|\| types\.IsInterface\(t\) \|\| /return spread \&\& types.IsInterface(t) || /' \
    go test -count=1 ./routetable
control "a route that is kept gets no middleware of its own" internal/route/outside/outside.go \
    's/ \|\| !f\.whole\[call\]//' \
    go test -count=1 ./routetable
# web.Fail of a nil error, the webresponse analyzer.
control "web.Fail of a value that isn't found nil is reported" internal/web/nilfail/nilfail.go \
    's/!checked\(instr\.Block\(\), arg\)/false/' \
    go test -count=1 ./webresponse
control "a comparison on one of two ways finds nil" internal/web/nilfail/nilfail.go \
    's/ \|\| len\(block\.Preds\) != 1//' \
    go test -count=1 ./webresponse
control "the other side of a comparison finds nil" internal/web/nilfail/nilfail.go \
    's/compare\.Op == token\.EQL \&\& block == above\.Succs\[0\] \|\| compare\.Op == token\.NEQ \&\& block == above\.Succs\[1\]/compare.Op == token.EQL || compare.Op == token.NEQ/' \
    go test -count=1 ./webresponse
control "a comparison of another value finds nil" internal/web/nilfail/nilfail.go \
    's/ \|\| compare\.X != v \&\& compare\.Y != v//' \
    go test -count=1 ./webresponse
control "a comparison of two values finds nil" internal/web/nilfail/nilfail.go \
    's/!isNil\(compare\.X\) \&\& !isNil\(compare\.Y\) \|\| //' \
    go test -count=1 ./webresponse
control "web.Fail in a test is reported" internal/web/nilfail/nilfail.go \
    's/if strings\.HasSuffix\(pass\.Fset\.Position\(instr\.Pos\(\)\)\.Filename, "_test\.go"\) \{/if strings.HasSuffix("", "_test.go") {/' \
    go test -count=1 ./webresponse
# The statuses that answer with a 500, the webresponse analyzer.
control "a status of 4xx is reported" internal/web/status/status.go \
    's/status < 400 \|\| status >= 600/status != 500/' \
    go test -count=1 ./webresponse
control "a status of 600 is kept" internal/web/status/status.go \
    's/status >= 600/status > 600/' \
    go test -count=1 ./webresponse
control "a StatusCode of 0 is reported" internal/web/status/status.go \
    's/ \|\| status == 0//' \
    go test -count=1 ./webresponse
control "an error that renders itself is reported" internal/web/status/status.go \
    's/ \|\|\n\t+jobtype\.Signature\(pointer, "Respond"\)[^\n]*\{/ {/' \
    go test -count=1 ./webresponse
control "a StatusCode of a type that is no error is reported" internal/web/status/status.go \
    's/jobtype\.Signature\(pointer, "Error"\) != "\(\) string" \|\|/false ||/' \
    go test -count=1 ./webresponse
control "a StatusCode of a package without web is reported" internal/web/status/status.go \
    's/!slices\.ContainsFunc\(pass\.Pkg\.Imports\(\), func\(p \*types\.Package\) bool \{ return p\.Path\(\) == "go\.laravel\.com\/web" \}\)/!slices.ContainsFunc(pass.Pkg.Imports(), func(p *types.Package) bool { return true }) \&\& false/' \
    go test -count=1 ./webresponse
control "a status in a test is reported" internal/web/status/status.go \
    's/"_test\.go"/"_nothing"/' \
    go test -count=1 ./webresponse
control "a redirect isn't told to use web.Redirect" internal/web/status/status.go \
    's/case status == http\.StatusFound:/case false:/' \
    go test -count=1 ./webresponse
control "a redirect of any status is a 302" internal/web/status/status.go \
    's/case status == http\.StatusFound:/case true:/' \
    go test -count=1 ./webresponse
control "a status of 2xx is told to be from 400 to 599" internal/web/status/status.go \
    's/if status >= 200 \&\& status < 400 \{/if status >= 300 \&\& status < 400 {/' \
    go test -count=1 ./webresponse
control "an error of a status of 2xx or 3xx is told what to use" internal/web/status/status.go \
    's/case name == "Errorf":/case false:/' \
    go test -count=1 ./webresponse
# The text of a request that is read as code, the rawinput analyzer.
control "a text with a rule such as rule.In is reported" internal/web/input/input.go \
    's/ \|\| slices\.Contains\(rules\.Odd, sel\.Sel\.Name\)//' \
    go test -count=1 ./rawinput
control "a text whose rules aren't known is reported" internal/web/input/input.go \
    's/rules\.Unknown \|\| //' \
    go test -count=1 ./rawinput
control "a text of a form with a method of its own is reported" internal/web/input/input.go \
    's/ \|\| acts\(form\.Type\(\)\)//' \
    go test -count=1 ./rawinput
control "a field of a type that reads itself is reported" internal/web/input/input.go \
    's/ \|\| types\.Unalias\(selection\.Type\(\)\) != types\.Typ\[types\.String\]//' \
    go test -count=1 ./rawinput
control "a comparison says nothing of a text" internal/web/input/input.go \
    's/return f\.asksEmpty\(up, use\)/return true/' \
    go test -count=1 ./rawinput
control "a function that a text is given to says nothing of it" internal/web/input/input.go \
    's/return f\.shows\(up, fn\)/return true/' \
    go test -count=1 ./rawinput
control "view.Exists says nothing of a name" internal/web/input/input.go \
    's/case \*types\.Basic, \*types\.Slice:/case *types.Slice:/' \
    go test -count=1 ./rawinput
control "a hash that a text is written to says nothing of it" internal/web/input/input.go \
    's/ \&\& f\.standard\(call\.Args\[0\]\)//' \
    go test -count=1 ./rawinput
control "a hash in a field called Stdout is the output" internal/web/input/input.go \
    's/v\.Pkg\(\) != nil \&\& v\.Pkg\(\)\.Path\(\) == "os" \&\& //' \
    go test -count=1 ./rawinput
control "the bytes of a text say nothing of it" internal/web/input/input.go \
    's/strings\.HasPrefix\(fn\.Name\(\), "Print"\)/!strings.HasPrefix(fn.Name(), "S") \&\& !strings.HasPrefix(fn.Name(), "F")/' \
    go test -count=1 ./rawinput
control "an error that is only logged checks its text" internal/web/input/input.go \
    's/ \|\| fn\.FullName\(\) == "fmt\.Errorf"//' \
    go test -count=1 ./rawinput
control "a text that reaches a call only when it is empty is reported" internal/web/input/input.go \
    's/if empty != nil \&\& contains\(empty, use\) \{/if false {/' \
    go test -count=1 ./rawinput
control "a text that ends the function unless it is empty is reported" internal/web/input/input.go \
    's/ \|\| !f\.stops\(filled\)$/ || true/m' \
    go test -count=1 ./rawinput
control "a function that the package calls is a handler" internal/web/input/input.go \
    's/ \&\& !f\.called\(fn\)//' \
    go test -count=1 ./rawinput
control "a handler that any function is given is the framework's" internal/web/input/input.go \
    's/return fn != nil \&\& program\.Framework\(fn\.Pkg\(\)\)/return fn != nil || true/' \
    go test -count=1 ./rawinput
control "a request that a function may have checked is read" internal/web/input/input.go \
    's/ \|\| !f\.untouched\(r\)//' \
    go test -count=1 ./rawinput
control "the parameters of a checked signature are reported" internal/web/input/input.go \
    's/"HasValidSignature", //' \
    go test -count=1 ./rawinput
control "a method of a request that a variable holds reads nothing" internal/web/input/input.go \
    's/\(!ok \|\| ast\.Unparen\(call\.Fun\) != up\)/false \&\& (!ok || call.Fun != up)/' \
    go test -count=1 ./rawinput
control "a query string in a variable is only read by Get" internal/web/input/input.go \
    's/return v != nil \&\& !slices/return v != nil || !slices/' \
    go test -count=1 ./rawinput
control "an input whose name isn't known is another one" internal/web/input/input.go \
    's/(case name == "":\n\t+known = )false/$1true/' \
    go test -count=1 ./rawinput
control "a header that a proxy sets is the visitor's" internal/web/input/input.go \
    's/key == "" \|\| slices\.Contains\(headers, key\)/true/' \
    go test -count=1 ./rawinput
control "a text that isn't the only one of its variable is reported" internal/web/input/input.go \
    's/i > 0 \&\& !s\.adds/i < 0 \&\& !s.adds/' \
    go test -count=1 ./rawinput
control "any condition is the one of a fallback" internal/web/input/input.go \
    's/if !ok \|\| test\.Op != token\.EQL \{\n\t+return false/if !ok || test.Op != token.EQL || f.root != nil {\n\t\treturn true/' \
    go test -count=1 ./rawinput
control "a text that is added before a return is used after it" internal/web/input/input.go \
    's/if f\.leaves\(n\.List, from\) \{/if false \&\& f.leaves(n.List, from) {/' \
    go test -count=1 ./rawinput
control "a text that a clause adds before it ends the program is used after it" internal/web/input/input.go \
    's/(case \*ast\.CaseClause:\n\t+if )f\.leaves/$1false \&\& f.leaves/' \
    go test -count=1 ./rawinput
control "a text that a select adds before it panics is used after it" internal/web/input/input.go \
    's/(case \*ast\.CommClause:\n\t+if )f\.leaves/$1false \&\& f.leaves/' \
    go test -count=1 ./rawinput
control "a text of one clause of a switch is used in another" internal/web/input/input.go \
    's/(case \*ast\.CaseClause, \*ast\.CommClause:\n\t+return )false/$1true/' \
    go test -count=1 ./rawinput
control "a query that is the visitor's as a whole is reported" internal/web/raw/raw.go \
    's/strings\.TrimSpace\(before\) == "" \|\| explained/explained/' \
    go test -count=1 ./rawinput
control "a part that isn't known opens no quote" internal/web/raw/raw.go \
    's/case !known:/case false:/' \
    go test -count=1 ./rawinput
control "a part that isn't known starts no program" internal/web/raw/raw.go \
    's/line \+= "\|"/line += ""/' \
    go test -count=1 ./rawinput
control "a folder that isn't known exists" internal/web/raw/raw.go \
    's/\(!known \|\| (strings\.HasPrefix\(before, \"\/\"\))\)/$1/' \
    go test -count=1 ./rawinput
control "a query that is explained is reported" internal/web/raw/raw.go \
    's/ \|\| explained\.MatchString\(before\)//' \
    go test -count=1 ./rawinput
control "an input that is called sql is reported" internal/web/raw/raw.go \
    's/ \|\| meant\[t\.in\] != nil \&\& meant\[t\.in\]\.MatchString\(piece\.Input\.Name\)//' \
    go test -count=1 ./rawinput
control "a handler that is called Preview is reported" internal/web/raw/raw.go \
    's/MatchString\(decl\.Name\.Name\)/MatchString(decl.Name.Name[:0])/' \
    go test -count=1 ./rawinput
control "a text that is in a query twice has two reports" internal/web/raw/raw.go \
    's/ \&\& !c\.reported\[piece\.Expr\]//' \
    go test -count=1 ./rawinput
control "a raw text in a test is reported" internal/web/raw/raw.go \
    's/"_test\.go"/"_nothing"/' \
    go test -count=1 ./rawinput
control "a method expression has no receiver among its arguments" internal/web/raw/raw.go \
    's/shift = 1/shift = 0/' \
    go test -count=1 ./rawinput
control "only Shell reads a line" internal/web/raw/raw.go \
    's/"-c" \{/"-nothing" {/' \
    go test -count=1 ./rawinput
control "a program that is no shell reads a line" internal/web/raw/raw.go \
    's/shells\.MatchString\(c\.constant\(call\.Args\[shift\+1\]\)\) \&\& //' \
    go test -count=1 ./rawinput
control "a text in quotes is given a ? of its own" internal/web/raw/raw.go \
    's/strings\.Count\(before, "'\''"\)%2 == 1 \&\& opened/false \&\& opened/' \
    go test -count=1 ./rawinput
control "a ? takes the place of any text" internal/web/raw/raw.go \
    's/compared\.MatchString\(before\) \&\& ended\.MatchString\(after\)/true/' \
    go test -count=1 ./rawinput
control "an arrow of JSON is a comparison" internal/web/raw/raw.go \
    's/compared = regexp\.MustCompile\(`\(\?i\)\(=\|<\|\(\^\|\[\^->\]\)>/compared = regexp.MustCompile(`(?i)(=|<|>/' \
    go test -count=1 ./rawinput
control "a number is told to be a text of its own" internal/web/raw/raw.go \
    's/(and give it as an argument), converted with strconv when it is a number/$1/' \
    go test -count=1 ./rawinput
control "a value that may be a number is told to be a text" internal/web/raw/raw.go \
    's/(as the argument of a %s), converted with strconv when it is a number/$1/' \
    go test -count=1 ./rawinput
control "a list isn't told to be given to db.In" internal/web/raw/raw.go \
    's/listing\.MatchString\(before\)/false/' \
    go test -count=1 ./rawinput
control "a part of a list is told to be all of it" internal/web/raw/raw.go \
    's/ \&\& listed\.MatchString\(after\)//' \
    go test -count=1 ./rawinput
control "ExecContext is told to take db.In" internal/web/raw/raw.go \
    's/ \&\& t\.binds != native//' \
    go test -count=1 ./rawinput
control "ExecContext takes a ? on every database" internal/web/raw/raw.go \
    's/case native:\n\t+placeholder = "[^"]*"/case native:/' \
    go test -count=1 ./rawinput
control "Unprepared takes a value" internal/web/raw/raw.go \
    's/case none:\n\t+return ""/case none:/' \
    go test -count=1 ./rawinput
control "a line that needs a shell is told to use Run" internal/web/raw/raw.go \
    's/ \|\| joined\.MatchString\(line\)//' \
    go test -count=1 ./rawinput
control "a line for another shell is told to use Run" internal/web/raw/raw.go \
    's/nested\.MatchString\(line\) \|\| //' \
    go test -count=1 ./rawinput
control "an option that takes code is told to take a text" internal/web/raw/raw.go \
    's/\(execute\|/(/' \
    go test -count=1 ./rawinput
control "an option for code behind another one is told to take a text" internal/web/raw/raw.go \
    's/-\[a-z\]\{0,2\}\[cer\]/-[cer]/' \
    go test -count=1 ./rawinput
control "a program that reads code is told to take a text" internal/web/raw/raw.go \
    's/python\[\\d\.\]\*\|//' \
    go test -count=1 ./rawinput
control "a line that sets a variable is told to use Run" internal/web/raw/raw.go \
    's/\^\\\\s\*\\\\w\+=\|//' \
    go test -count=1 ./rawinput
control "a text in the name of a program is told to be an argument" internal/web/raw/raw.go \
    's/ \|\| !strings\.Contains\(strings\.TrimLeft\(before, " "\), " "\)//' \
    go test -count=1 ./rawinput
control "StartShell is told to use Run" internal/web/raw/raw.go \
    's/strings\.Contains\(name, "Start"\)/false/' \
    go test -count=1 ./rawinput
control "a header is a hole in a page" internal/web/raw/raw.go \
    's/if origin == input\.Header \{/if false {/' \
    go test -count=1 ./rawinput
control "a page that the function changes is reported" internal/web/raw/raw.go \
    's/if !c\.answered\(f, use\) \{/if false {/' \
    go test -count=1 ./rawinput
control "a page of a function inside the handler is reported" internal/web/raw/raw.go \
    's/return ok \&\& f\.Answers\(stmt\)/return ok \&\& (stmt != nil || f.Answers(stmt))/' \
    go test -count=1 ./rawinput
control "a page of another type is reported" internal/web/raw/raw.go \
    's/ \|\| strings\.HasPrefix\(key, "Content-"\)//' \
    go test -count=1 ./rawinput
control "an email with a View sends its HTML" internal/web/raw/raw.go \
    's/case "View":\n\t+return/case "View":/' \
    go test -count=1 ./rawinput
control "the path of a signed URL is reported" internal/web/raw/raw.go \
    's/origin != input\.Body \|\| //' \
    go test -count=1 ./rawinput
control "a file manager is reported" internal/web/raw/raw.go \
    's/before == "" \|\| \(!known/(!known/' \
    go test -count=1 ./rawinput
control "a folder that has to exist leads out" internal/web/raw/raw.go \
    's/ \|\| \(!known \|\| strings\.HasPrefix\(before, "\/"\)\) \&\& !strings\.HasSuffix\(before, "\/"\)//' \
    go test -count=1 ./rawinput
control "a function of raw SQL is missing" internal/web/raw/raw.go \
    's/\tqueryType \+ "HavingRaw":   \{\},\n//' \
    go test -count=1 -run TestTakersAreTheFrameworks ./internal/web/raw
control --in-place "a hole in a query has no want" testdata/web/raw/holes/holes.go \
    's/ \/\/ want `\^r\\\.FormValue\\\(\"name\"\\\) comes from the request, and the database reads it as SQL, since WhereRaw[^\n]*//' \
    sh -c 'cd testdata && go test -count=1 -run TestATextOfARequestIsReadAsCode ./oracle'
control --in-place "the fix of a query is a hole" testdata/web/raw/safe/safe.go \
    's/WhereRaw\("name = \?", r\.FormValue\("name"\)\)/WhereRaw("name = " + r.FormValue("name"))/' \
    sh -c 'cd testdata && go test -count=1 -run TestATextOfARequestIsReadAsCode ./oracle'
control --in-place "the fix of a number compares a text" testdata/web/raw/safe/safe.go \
    's/"count\(\*\) > \?", least/"count(*) > ?", strconv.Itoa(least)/' \
    sh -c 'cd testdata && go test -count=1 -run TestTheFixOfATextAnswersAsBefore ./oracle'
control --in-place "the fix of a line is a hole" testdata/web/raw/safe/safe.go \
    's/process\.Run\(r, "echo", name, "out\.png"\)/process.Shell(r, "echo "+name)/' \
    sh -c 'cd testdata && go test -count=1 -run TestATextOfARequestIsReadAsCode ./oracle'
control "a pointer to a pointer to a pointer is one to a form" internal/web/destination/destination.go \
    's/(u\.Elem\(\)\.Underlying\(\)\.\(\*types\.Struct\)); !ok \{/$1; !ok \&\& false {/' \
    go test -count=1 ./webform
control "the call makes the pointer that it is given" internal/web/destination/destination.go \
    's/if given \{/if false {/' \
    go test -count=1 ./webform
control "the call is given the pointer that it makes" internal/web/destination/destination.go \
    's/if given \{/if true {/' \
    go test -count=1 ./webform
control "a form without a pointer has another struct to declare" internal/web/destination/destination.go \
    's/\tcase \*types\.Struct:\n\t\treturn ""\n//' \
    go test -count=1 ./webform
control "a nil is a query's destination of another type" internal/web/destination/destination.go \
    's/if null \|\| !strings/if !strings/' \
    go test -count=1 ./webform
control "a body needs a struct as a query does" internal/web/destination/destination.go \
    's/if null \|\| !strings\.HasPrefix\(name, "Query"\) \{/if null {/' \
    go test -count=1 ./webform
control "a form that the call is given has a nil to fill" internal/validation/entry/entry.go \
    's/if name == "" \|\| g\.Pointer \{/if name == "" {/' \
    go test -count=1 ./webform
control "any problem of a form is an interface that is nil" internal/validation/entry/entry.go \
    's/if name == "" \|\| g\.Pointer \{/if g.Pointer {/' \
    go test -count=1 ./webform
control "ValidateIn takes a form without its bag" internal/validation/entry/entry.go \
    's/"ValidateIntoBag",/"ValidateInto",/' \
    go test -count=1 ./webform
control "Query makes a form for ValidateInto" internal/validation/entry/entry.go \
    's/"QueryInto",\n\}/"ValidateInto",\n}/' \
    go test -count=1 ./webform
control "a call of the method of a type inside the form is enough" internal/validation/form/hint.go \
    's/\tcase nestedMethod, nestedInterface:\n[^\n]*\n//' \
    go test -count=1 ./webform
control "a type argument has a field to give another type" internal/validation/form/hint.go \
    's/if len\(p\.Places\) == 0 \|\| /if /' \
    go test -count=1 ./webform
control "an interface inside the form has no field to change" internal/validation/form/hint.go \
    's/case nestedMethod, nestedInterface:/case nestedMethod:/' \
    go test -count=1 ./webform
control "a type that isn't exported has no field to name" internal/validation/form/hint.go \
    's/case hiddenType, embedded/case embedded/' \
    go test -count=1 ./webform
control "an embedded list has no field to name" internal/validation/form/hint.go \
    's/, embeddedNonStruct:/:/' \
    go test -count=1 ./webform
control "a field for an upload has no other type" internal/validation/form/hint.go \
    's/case isUploadHint\(t\):/case false:/' \
    go test -count=1 ./webform
control "a list of any interface holds uploads" internal/validation/form/hint.go \
    's/case isList && isUploadHint\(list\.Elem\(\)\):/case isList \&\& list != nil:/' \
    go test -count=1 ./webform
control "a map holds uploads in a list" internal/validation/form/hint.go \
    's/case isList && isUploadHint\(list\.Elem\(\)\):/case !isList || isUploadHint(list.Elem()):/' \
    go test -count=1 ./webform
control "the file of a multipart form is no upload" internal/validation/form/hint.go \
    's/ \|\| isDeclared\(t, "mime\/multipart", "File"\)//' \
    go test -count=1 ./webform
control "an embedded pointer isn't nil when the form calls it" internal/validation/form/hint.go \
    's/if isPointer \|\| /if isPointer \&\& false || /' \
    go test -count=1 ./webform
control "the rules of a type run in any field" internal/validation/form/hint.go \
    's/ \|\| mayHaveMethod\(declared\.Type\(\), "Rules"\)//' \
    go test -count=1 ./webform
control "a struct inside the form calls an Authorize method" internal/validation/form/hint.go \
    's/ \|\| p\.nested//' \
    go test -count=1 ./webform
control "a type of another package has no package in a hint" internal/validation/form/hint.go \
    's/return pkg\.Name\(\)/return ""/' \
    go test -count=1 ./webform
control "a type has its own package in a hint" internal/validation/form/hint.go \
    's/if pkg == declared\.Pkg\(\) \{/if false {/' \
    go test -count=1 ./webform
control "an upload's field of another module can be edited" internal/validation/form/hint.go \
    's/case !hint\.Ours\(pass, p\.unbound\.Pkg\(\)\):/case false:/' \
    go test -count=1 -run TestNoHintAsksToEditAnotherModule ./internal/validation/form
control "an embedded field of another module can be edited" internal/validation/form/hint.go \
    's/ \|\| !hint\.Ours\(pass, declared\.Pkg\(\)\)//' \
    go test -count=1 -run TestNoHintAsksToEditAnotherModule ./internal/validation/form
control "the field of a nested struct of another module can be edited" internal/validation/form/hint.go \
    's/ \|\| !hint\.Ours\(pass, p\.Places\[0\]\.Pkg\(\)\)//' \
    go test -count=1 -run TestNoHintAsksToEditAnotherModule ./internal/validation/form
control "the web page shows a prop function in words the analyzer doesn't give" docs/web.md \
    's/and this is a func\(\) int: use/and this is func() int: use/' \
    go test -count=1 -run TestDocsExamplesReportWhatTheDocsSay ./internal/readme
control "the words of inertiapage on functions need a row in SITES.md" internal/sites/sites_test.go \
    's/"builder", "propfunc", /"builder", /' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
# The type that the logged-in user is read as, the authuser analyzer.
control "a function that reads the user isn't read" internal/auth/usertype/usertype.go \
    's/\t"\(\*go\.laravel\.com\/routing\.Channels\)\.Presence": [^\n]*\n//' \
    go test -count=1 -run TestReadersAreTheFrameworks ./internal/auth/usertype
control "a user type needs no remember token" internal/auth/usertype/usertype.go \
    's/, "AuthRememberToken"\}/}/' \
    go test -count=1 -run TestAuthenticatableIsTheFrameworks ./internal/auth/usertype
control "the User of any package is auth's" internal/auth/usertype/usertype.go \
    's/readers\[fn\.Origin\(\)\.FullName\(\)\]/readers["go.laravel.com\/auth."+fn.Name()]/' \
    go test -count=1 ./authuser
control "the ability of a type isn't auth's" internal/auth/usertype/usertype.go \
    's/fn\.Origin\(\)\.FullName/fn.FullName/' \
    go test -count=1 ./authuser
control "a user type has the methods of its pointer" internal/auth/usertype/usertype.go \
    's/types\.Implements\(user, /types.Implements(types.NewPointer(user), /' \
    go test -count=1 ./authuser
control "a type that a guard can log in is reported" internal/auth/usertype/usertype.go \
    's/if user == nil \|\| types\.Implements\(user, authenticatable\) \{/if user == nil {/' \
    go test -count=1 ./authuser
control "a read whose words aren't known is reported" internal/auth/usertype/usertype.go \
    's/; words != "" \{/; words != "" || true {/' \
    go test -count=1 ./authuser
control "the last type argument is the user" internal/auth/usertype/usertype.go \
    's/inst\.TypeArgs\.At\(0\)/inst.TypeArgs.At(inst.TypeArgs.Len() - 1)/' \
    go test -count=1 ./authuser
control "an interface that is no user type has no methods" internal/auth/usertype/usertype.go \
    's/case \*types\.Interface, \*types\.Pointer:/case *types.Pointer:/' \
    go test -count=1 ./authuser
control "a pointer that is no user type has no methods" internal/auth/usertype/usertype.go \
    's/case \*types\.Interface, \*types\.Pointer:/case *types.Interface:/' \
    go test -count=1 ./authuser
control "a user type lacks the methods of its pointer" internal/auth/usertype/usertype.go \
    's/default:\n\t\tholder = types\.NewPointer\(user\)/default:/' \
    go test -count=1 ./authuser
control "an auth method of another type only needs a value receiver" internal/auth/usertype/usertype.go \
    's/if method == nil \{/if method == nil || wrong {/' \
    go test -count=1 ./authuser
control "an auth method of another type is missing" internal/auth/usertype/usertype.go \
    's/case wrong && jobtype\.Method/case wrong \&\& false \&\& jobtype.Method/' \
    go test -count=1 ./authuser
control "a pointer to a type with an auth method of another type is told to change the method" internal/auth/usertype/usertype.go \
    's/if holder != user \{/if holder != nil {/' \
    go test -count=1 ./authuser
control "an auth method with type parameters is one to change" internal/auth/usertype/usertype.go \
    's/case wrong && jobtype\.Method\(holder, name\) != nil:/case wrong:/' \
    go test -count=1 ./authuser
control "a type of another module can have the auth methods" internal/auth/usertype/usertype.go \
    's/case !hint\.Editable\(pass, user\):/case false \&\& !hint.Editable(pass, user):/' \
    go test -count=1 ./authuser
control "a type that lacks one auth method is told to have all" internal/auth/usertype/usertype.go \
    's/case !wrong && lacks == 1:/case !wrong \&\& lacks == 0:/' \
    go test -count=1 ./authuser
control "a type that lacks each auth method is told to have one" internal/auth/usertype/usertype.go \
    's/case !wrong && lacks == 1:/case !wrong:/' \
    go test -count=1 ./authuser
control "a read as a type without the auth methods has no fix" internal/auth/usertype/usertype.go \
    's/r\.fix \+ loggedIn \+/r.fix +/' \
    go test -count=1 ./authuser
control "a user who is read as another type may join each channel" internal/auth/usertype/usertype.go \
    's/loggedIn \+ r\.then/loggedIn/' \
    go test -count=1 ./authuser
control --in-place "a read that panics has no want" testdata/auth/user/user.go \
    's/(\tauth\.User\[Team\]\(r\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAReadOfATypeThatNoGuardLogsInPanics ./oracle'
control --in-place "a read that a guard allows has a want" testdata/auth/user/user.go \
    's/(\tauth\.User\[Member\]\(r\))/$1 \/\/ want `auth\\.User\\[user\\.Member\\] panics on every call`/' \
    sh -c 'cd testdata && go test -count=1 -run TestAReadOfATypeThatNoGuardLogsInPanics ./oracle'
control --in-place "a want names another type than the read" testdata/auth/user/user.go \
    's/(\/\/ want `auth\\\.User\\\[user\\\.Box\\\[)int/$1string/' \
    sh -c 'cd testdata && go test -count=1 -run TestAReadOfATypeThatNoGuardLogsInPanics ./oracle'
control --in-place "a channel's want names another type than its callback" testdata/auth/user/user.go \
    's/(Presence\\\[user\\\.)Pointed/$1Team/' \
    sh -c 'cd testdata && go test -count=1 -run TestAReadOfATypeThatNoGuardLogsInPanics ./oracle'
control "the auth page shows a read in words the analyzer doesn't give" docs/auth.md \
    's/Request\.User\[requests\.Customer\]/Request.User[requests.Client]/' \
    go test -count=1 -run TestDocsExamplesReportWhatTheDocsSay ./internal/readme
control "the words of authuser need a row in SITES.md" internal/sites/sites_test.go \
    's/"user", //' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
control "a dropped check isn't reported" internal/auth/enforce/enforce.go \
    's/case d\.whole:/case d.whole \&\& false:/' \
    go test -count=1 ./authresult
control "the error of auth.Can is a denial" internal/auth/enforce/enforce.go \
    's/case c\.outcome == answers:/case false:/' \
    go test -count=1 ./authresult
control "a user that is nil for a wrong password may be dropped" internal/auth/enforce/enforce.go \
    's/case c\.outcome == finds:/case false:/' \
    go test -count=1 ./authresult
control "the user of a reset token may be dropped" internal/auth/enforce/enforce.go \
    's/\t"go\.laravel\.com\/auth\.ValidateResetToken"[^\n]*\n//' \
    go test -count=1 ./authresult
control --in-place "a case that drops the user follows its report" testdata/auth/unenforced/unenforced.go \
    's/if member == nil \{/if member == nil \&\& false {/' \
    sh -c 'cd testdata && go test -count=1 -run TestADroppedCheckRefusesNobody ./oracle'
control "a call of auth.Check is a check of the user" internal/auth/enforce/enforce.go \
    's/\t"go\.laravel\.com\/auth\.CheckPassword"/\t"go.laravel.com\/auth.Check": {"auth.Check", holds, ""},\n$&/' \
    go test -count=1 ./authresult
control "a check that a test drops is reported" internal/auth/enforce/enforce.go \
    's/"_test\.go"/"_tests.go"/' \
    go test -count=1 ./authresult
control "a check outside a function is reported" internal/auth/enforce/enforce.go \
    's/if at == nowhere \{/if false {/' \
    go test -count=1 ./authresult
control "a method of a response takes its refusal away" internal/auth/enforce/enforce.go \
    's/return checkOf\(info, inner\)/return check{}, inner == nil/' \
    go test -count=1 ./authresult
control "each method of a response gives the response" internal/auth/enforce/enforce.go \
    's/ \|\| info\.TypeOf\(call\)\.String\(\) != response//' \
    go test -count=1 ./authresult
control "a check that defer runs has a fix" internal/auth/enforce/enforce.go \
    's/case \*ast\.GoStmt, \*ast\.DeferStmt:/case *ast.GoStmt:/' \
    go test -count=1 ./authresult
control "a check that go runs has a fix" internal/auth/enforce/enforce.go \
    's/case \*ast\.GoStmt, \*ast\.DeferStmt:/case *ast.DeferStmt:/' \
    go test -count=1 ./authresult
control "a return in a function literal stops the function around it" internal/auth/enforce/enforce.go \
    's/\(\*types\.Signature\), inner\)/(*types.Signature), plain)/' \
    go test -count=1 ./authresult
control "the second result of a check is always dropped" internal/auth/enforce/enforce.go \
    's/isBlank\(names\[1\]\)/true/' \
    go test -count=1 ./authresult
control "a check whose result has a name is dropped" internal/auth/enforce/enforce.go \
    's/if !isBlank\(names\[i\]\) \{/if !isBlank(names[i]) \&\& false {/' \
    go test -count=1 ./authresult
control "a check in a var is kept" internal/auth/enforce/enforce.go \
    's/values = n\.Values/values = nil/' \
    go test -count=1 ./authresult
control --in-place "a check that stops the user has a want" testdata/auth/unenforced/unenforced.go \
    's/(auth\.Authorize\(r, Owner\(\)\) \/\/ want [^\n]*\n\t\t\treturn )done\(\)/$1web.Abort(403)/' \
    sh -c 'cd testdata && go test -count=1 -run TestADroppedCheckRefusesNobody ./oracle'
control --in-place "a case that follows a report lets everyone in" testdata/auth/unenforced/unenforced.go \
    's/\t\t\t\treturn web\.Fail\(err\)\n/\t\t\t\t_ = err\n/' \
    sh -c 'cd testdata && go test -count=1 -run TestADroppedCheckRefusesNobody ./oracle'
control "the auth page shows a check in words the analyzer doesn't give" docs/auth.md \
    's/its error is dropped: return web/its answer is dropped: return web/' \
    go test -count=1 -run TestDocsExamplesReportWhatTheDocsSay ./internal/readme
control "the words of authresult need a row in SITES.md" internal/sites/sites_test.go \
    's/"unenforced", //' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
control "a lookup with a defer is read" internal/auth/lookup/lookup.go \
    's/case \*ast\.DeferStmt:\n\t\t\tcertain = false/case *ast.DeferStmt:/' \
    go test -count=1 ./authlookup
control "a lookup that asks first whether the row is there is read" internal/auth/lookup/lookup.go \
    's/n\.End\(\) > query\.Pos\(\)/n != nil/' \
    go test -count=1 ./authlookup
control "a guard that finds the user twice is read" internal/auth/lookup/lookup.go \
    's/ \|\| types\.Identical\(other, found\.user\)//' \
    go test -count=1 ./authlookup
control "a method of Users finds another model whose user may be gone" internal/auth/lookup/lookup.go \
    's/found\.kind != "" \|\| other == nil/other == nil/' \
    go test -count=1 ./authlookup
control "an error that other code reads is given back as it is" internal/auth/lookup/lookup.go \
    's/ \|\| m\.uses\(stmt, m\.failure\)//' \
    go test -count=1 ./authlookup
control "a user that other code reads says nothing" internal/auth/lookup/lookup.go \
    's/m\.uses\(stmt, m\.user\) \|\| //' \
    go test -count=1 ./authlookup
control "a return before the one of the error answers nothing" internal/auth/lookup/lookup.go \
    's/(case \*ast\.ReturnStmt, \*ast\.BranchStmt, \*ast\.LabeledStmt:)\n\t\t\tmay = true/$1/' \
    go test -count=1 ./authlookup
control "an error branch may answer otherwise" internal/auth/lookup/lookup.go \
    's/return at, true/if at != nil {\n\t\t\t\t\treturn at, true\n\t\t\t\t}\n\n\t\t\t\tcontinue/' \
    go test -count=1 ./authlookup
control "an else branch may answer otherwise" internal/auth/lookup/lookup.go \
    's/if !ok \{\n\t\t\t\t\t\treturn nil, false/if !ok {\n\t\t\t\t\t\tcontinue/' \
    go test -count=1 ./authlookup
control "an error compared with sql.ErrNoRows is compared with nil" internal/auth/lookup/lookup.go \
    's/ \|\| !m\.info\.Types\[binary\.Y\]\.IsNil\(\)//' \
    go test -count=1 ./authlookup
control "an error that a function literal changes is given back as it is" internal/auth/lookup/lookup.go \
    's/certain = certain && !m\.uses\(n, m\.failure\)/_ = n/' \
    go test -count=1 ./authlookup
control "an error whose address is taken is given back as it is" internal/auth/lookup/lookup.go \
    's/n\.Op == token\.AND && m\.is\(n\.X, m\.failure\)/$&\x20\&\& false/' \
    go test -count=1 ./authlookup
control "an error that the lookup doesn't declare is given back as it is" internal/auth/lookup/lookup.go \
    's/certain := m\.failure\.Pos\(\) >= found\.start && m\.failure\.Pos\(\) < found\.body\.End\(\)/certain := true/' \
    go test -count=1 ./authlookup
control "auth.Found is asked for where the error may be nil" internal/auth/lookup/lookup.go \
    's/failed = failed \|\| returns\(stmt\.Body\)/failed = true/' \
    go test -count=1 ./authlookup
control "auth.Found is asked for in place of a changed user" internal/auth/lookup/lookup.go \
    's/failed && info\.Types\[at\.Results\[0\]\]\.IsNil\(\)/failed/' \
    go test -count=1 ./authlookup
control "a query of many models finds one" internal/auth/lookup/lookup.go \
    's/"Sole":/"Sole", "Get":/; s/return info\.TypeOf\(call\)\.\(\*types\.Tuple\)\.At\(0\)\.Type\(\)/found := info.TypeOf(call).(*types.Tuple).At(0).Type()\n\t\tif many, ok := found.(*types.Slice); ok {\n\t\t\treturn many.Elem()\n\t\t}\n\n\t\treturn found/' \
    go test -count=1 ./authlookup
control "a query of another model finds a user" internal/auth/lookup/lookup.go \
    's/one == nil \|\| !types\.Identical\(one, found\.user\)/one == nil/' \
    go test -count=1 ./authlookup
control "a guard that finds a model of its route means no 404" internal/auth/lookup/lookup.go \
    's/read\.Func != ""/read.Func == "-"/' \
    go test -count=1 ./authlookup
control "a guard that reads the path means no 404" internal/auth/lookup/lookup.go \
    's/ofRoute = \[\]string\{"PathValue", /ofRoute = []string{/' \
    go test -count=1 ./authlookup
control "a guard that reads the URL's path means no 404" internal/auth/lookup/lookup.go \
    's/ \|\| parent\.Sel\.Name == "URL" && !readsQuery\(stack\)/; _ = readsQuery/' \
    go test -count=1 ./authlookup
control "a guard that reads the query means a 404" internal/auth/lookup/lookup.go \
    's/ && !readsQuery\(stack\)/; _ = readsQuery/' \
    go test -count=1 ./authlookup
control "a guard's helper reads no path" internal/auth/lookup/lookup.go \
    's/ \|\| !strings\.HasPrefix\(fn\.Pkg\(\)\.Path\(\)\+"\/", framework\+"\/"\)$//m' \
    go test -count=1 ./authlookup
control "a guard's function value reads no path" internal/auth/lookup/lookup.go \
    's/fn == nil \|\| !strings\.HasPrefix\(fn\.Pkg/fn != nil \&\& !strings.HasPrefix(fn.Pkg/' \
    go test -count=1 ./authlookup
control "a guard that keeps its request reads no path" internal/auth/lookup/lookup.go \
    's/(default:\n\t\t\tmay = )true/$1may/' \
    go test -count=1 ./authlookup
control "a guard that reads the host means no 404" internal/auth/lookup/lookup.go \
    's/"Host"(, |\})/$1 eq "}" ? "}" : ""/e' \
    go test -count=1 ./authlookup
control "a guard that reads the hostname means no 404" internal/auth/lookup/lookup.go \
    's/"Hostname"(, |\})/$1 eq "}" ? "}" : ""/e' \
    go test -count=1 ./authlookup
control "a guard that reads the host's URL means no 404" internal/auth/lookup/lookup.go \
    's/"Root"(, |\})/$1 eq "}" ? "}" : ""/e' \
    go test -count=1 ./authlookup
control "a guard that reads the value of a middleware means no 404" internal/auth/lookup/lookup.go \
    's/"Value"(, |\})/$1 eq "}" ? "}" : ""/e' \
    go test -count=1 ./authlookup
control "a function that gets a guard's context reads no path" internal/auth/lookup/lookup.go \
    's/!request && !isContext\(info\.Types\[expr\]\)/!request/' \
    go test -count=1 ./authlookup
control "a guard's context in a variable of its own is out of sight" internal/auth/lookup/lookup.go \
    's/request \|\| parent\.Tok != token\.DEFINE/true/' \
    go test -count=1 ./authlookup
control "a guard's context in a variable of the package is in sight" internal/auth/lookup/lookup.go \
    's/ \|\| parent\.Tok != token\.DEFINE/ || parent == nil/' \
    go test -count=1 ./authlookup
control "a guard's request in another variable is in sight" internal/auth/lookup/lookup.go \
    's/may \|\| request \|\| parent\.Tok/may || parent.Tok/' \
    go test -count=1 ./authlookup
control "a lookup that a test calls is the package's" internal/auth/lookup/lookup.go \
    's/!ok \|\| dispatch\.InTest\(pass, n\.Pos\(\)\)/!ok/' \
    go test -count=1 ./authlookup
control "a guard whose result has another name isn't read" internal/auth/lookup/lookup.go \
    's/types\.Unalias\(results\.At\(0\)\.Type\(\)\)/results.At(0).Type()/' \
    go test -count=1 ./authlookup
control "a guard whose user isn't known finds one" internal/auth/lookup/lookup.go \
    's/types\.Unalias\(results\.At\(0\)\.Type\(\)\)/results.At(0).Type()/; s/one == nil \|\| //' \
    go test -count=1 -run TestNoAnalyzerPanicsAgain ./internal/oddcode
control "a lookup that another package gives to auth has no fact" internal/auth/lookup/lookup.go \
    's/pass\.ExportObjectFact\(found\.method, &Fact\{faults\[0\]\.fix\}\)/_ = faults/' \
    go test -count=1 ./authlookup
control "a lookup is auth's without laravel.Users" internal/auth/lookup/lookup.go \
    's/if found\.method != nil && !slices/if false \&\& !slices/' \
    go test -count=1 ./authlookup
control "a lookup that the package given it calls too is only auth's" internal/auth/lookup/lookup.go \
    's/ && !called\(g\.method\)//' \
    go test -count=1 ./authlookup
control "a test gives the application its Users" internal/auth/lookup/lookup.go \
    's/ \|\| dispatch\.InTest\(pass, call\.Pos\(\)\)/ || false \&\& dispatch.InTest(pass, call.Pos())/' \
    go test -count=1 ./authlookup
control "a query of another package finds a model" internal/auth/lookup/lookup.go \
    's/ \|\| fn\.Pkg\(\)\.Path\(\) != modelPath//' \
    go test -count=1 ./authlookup
control "a guard given to Or isn't read" internal/auth/lookup/lookup.go \
    's/ \|\| fn\.Name\(\) == "Or"//' \
    go test -count=1 ./authlookup
control "a lookup that the package calls itself is read" internal/auth/lookup/lookup.go \
    's/return methods\[method\] \|\| /return /' \
    go test -count=1 ./authlookup
control "a lookup that the package calls on an interface is read" internal/auth/lookup/lookup.go \
    's/ \|\| names\[method\.Name\(\)\]//' \
    go test -count=1 ./authlookup
control "a lookup with a want gives nil and nil" testdata/auth/lookup/lookup.go \
    's/return &member, err (\/\/ want `a session)/return auth.Found(&member, err) $1/' \
    sh -c 'cd testdata && go test -count=1 -run TestALookupThatGivesTheNotFoundErrorAnswers404 ./oracle'
control "the advice lets a banned member in" testdata/auth/lookup/lookup.go \
    's/if errors\.Is\(err, sql\.ErrNoRows\) \{\n\t\treturn nil, nil\n\t\}\n\n\treturn nil, err/return auth.Found(&member, err)/' \
    sh -c 'cd testdata && go test -count=1 -run TestTheAdviceKeepsABannedMemberOut ./oracle'
control "a form that is only bound is authorized" internal/web/unasked/unasked.go \
    's/case hasAuthorize\(t\):/case !hasAuthorize(t):/' \
    go test -count=1 ./webform
control "a form that is read as JSON is authorized" internal/web/unasked/unasked.go \
    's/"JSON":     "Validate"/"JSON":     ""/' \
    go test -count=1 ./webform
control "a method that the package calls never runs" internal/web/unasked/unasked.go \
    's/if used\[method\] \&\& /if used[nil] \&\& /' \
    go test -count=1 ./webform
control "the validation of another form authorizes this one" internal/web/unasked/unasked.go \
    's/validated\.At\(f\.form\) == nil/validated.Len() == 0/' \
    go test -count=1 ./webform
control "a function that takes any value authorizes it" internal/web/unasked/unasked.go \
    's/asker != nil \&\& \(name == "Rules" \|\| takesRequest\(asker\.Obj\(\)\.\(\*types\.Func\)\)\)/asker == nil || true/' \
    go test -count=1 ./webform
control "a form that a middleware reads is never authorized" internal/web/unasked/unasked.go \
    's/web\.Next"/web.Handler"/' \
    go test -count=1 ./webform
control "a form that Validate panics on is reported as never authorized" internal/web/unasked/unasked.go \
    's/ \|\| !form\.Accepted\(f\.form\)/ || !form.Accepted(f.form) \&\& false/' \
    go test -count=1 ./webform
control "a list that Validate refuses is a form" internal/web/unasked/unasked.go \
    's/(func hasAuthorize.*?)t\.Underlying\(\)\.\(\*types\.Struct\)\n/$1t.(*types.Named)\n/s' \
    go test -count=1 ./webform
control "a form that a test binds is reported" internal/web/unasked/unasked.go \
    's/"_test\.go"/"_tests.go"/' \
    go test -count=1 ./webform
control "a form that the package validates elsewhere is never authorized" internal/web/unasked/unasked.go \
    's/ \&\& validated\.At\(f\.form\) == nil//' \
    go test -count=1 ./webform
control "a method of a form that is given no request may authorize it" internal/web/unasked/unasked.go \
    's/used\[method\] \&\& takesRequest\(method\)/used[method]/' \
    go test -count=1 ./webform
control "a form in an interface is never authorized" internal/web/unasked/unasked.go \
    's/\&\& !held \&\&/\&\& (held || !held) \&\&/' \
    go test -count=1 ./webform
control "a method that validates later validates nothing" internal/web/unasked/unasked.go \
    's/any = validatesLater\(pass\.TypesInfo, in, &validated\) \|\| any/any = validatesLater == nil || any/' \
    go test -count=1 ./webform
control "a method that validates one form later validates any" internal/web/unasked/unasked.go \
    's/found = found \|\| schema\.HasTypeParam\(t\)/found = true/' \
    go test -count=1 ./webform
control "a method that validates one form later validates none" internal/web/unasked/unasked.go \
    's/validated\.Set\(t, true\)\n\t\t\tfound/found/' \
    go test -count=1 ./webform
control "a method that validates a form of any type later validates one" internal/web/unasked/unasked.go \
    's/found = found \|\| schema\.HasTypeParam\(t\)/_ = found/' \
    go test -count=1 ./webform
control "a function that validates any value validates none" internal/web/unasked/unasked.go \
    's/\(t == nil \|\| schema/(schema/; s/validated\.Set\(t, true\)\n\t\tcase t == nil/if t != nil {\n\t\t\t\tvalidated.Set(t, true)\n\t\t\t}\n\t\tcase t == nil/' \
    go test -count=1 ./webform
control "a function that validates a form of any type validates one" internal/web/unasked/unasked.go \
    's/ && \(t == nil \|\| schema\.HasTypeParam\(t\)\):/ \&\& t == nil:/' \
    go test -count=1 ./webform
control "a function that takes several forms authorizes none" internal/web/unasked/unasked.go \
    's/return holdsAsker\(t\.Elem\(\), name, depth-1\)/return false/' \
    go test -count=1 ./webform
control "a function takes no form that it authorizes" internal/web/unasked/unasked.go \
    's/holdsAsker\(t\.Params\(\), name, depth\) \|\| //' \
    go test -count=1 ./webform
control "a function gives no form that it authorizes" internal/web/unasked/unasked.go \
    's/ \|\| holdsAsker\(t\.Results\(\), name, depth\)//' \
    go test -count=1 ./webform
control "a struct holds no form that is authorized" internal/web/unasked/unasked.go \
    's/range t\.Fields\(\)/range (\&types.Struct{}).Fields()/' \
    go test -count=1 ./webform
control --in-place "a link that fails its check gets a 500" testdata/auth/unenforced/unenforced.go \
    's/(urls\.Verify\(r, r\.URL\); err != nil \{\n\t+return web)\.Abort\(403\)/$1.Fail(err)/' \
    sh -c 'cd testdata && go test -count=1 -run TestADroppedCheckRefusesNobody ./oracle'
control "a form with rules that is only bound is validated" internal/web/unasked/unasked.go \
    's/case hasRules\(t\):/case !hasRules(t):/' \
    go test -count=1 ./webform
control "a form without rules is validated" internal/web/unasked/unasked.go \
    's/return ok \&\& (jobtype\.Method\(types\.NewPointer\(t\), "Rules"\) != nil)/return ok \&\& (true || $1)/' \
    go test -count=1 ./webform
control "a form that is given to a function is never validated" internal/formvar/formvar.go \
    's/return !v\.given\[obj\] && /return /' \
    go test -count=1 ./webform
control "a form that the package checks by hand is never validated" internal/web/unasked/unasked.go \
    's/ checked\.Keys\(\),/ checked.Keys()[:0],/' \
    go test -count=1 ./webform
control "a validator checks no form" internal/web/unasked/unasked.go \
    's/obj\.Name\(\) == "Validator"/obj.Name() == "Validators"/' \
    go test -count=1 ./webform
control "a form in an interface with rules is never validated" internal/web/unasked/unasked.go \
    's/anyChecked \|\| ruled/anyChecked || ruled \&\& false/' \
    go test -count=1 ./webform
control "a form that the package calls the rules of is never validated" internal/web/unasked/unasked.go \
    's/, handRuled\(used\)\)/, handRuled(nil))/' \
    go test -count=1 ./webform
control "a form that Validate panics on in words of no analyzer is reported" internal/validation/form/request.go \
    's/_, ended := requestWalks\(t, false, true\)\n\n\treturn !ended/return Requested(t, false, true) == nil/' \
    go test -count=1 ./webform
control "a form that another package validates is reported" internal/web/unasked/unasked.go \
    's/\t\tfact\.Inside = append\(fact\.Inside, below\.Inside\.\.\.\)\n//' \
    go test -count=1 ./internal/web/unasked
control "a form whose part is validated is reported" internal/web/unasked/unasked.go \
    's/ \|\| slices\.ContainsFunc\(r\.Inside, func\(key string\) bool \{ return slices\.Contains\(f\.Validated, key\) \}\)//' \
    go test -count=1 ./internal/web/unasked
control "a form inside one that is validated is reported" internal/web/unasked/unasked.go \
    's/slices\.Contains\(f\.Inside, r\.Inside\[0\]\) \|\| //' \
    go test -count=1 ./internal/web/unasked
control "a package that validates any form counts only for itself" internal/web/unasked/unasked.go \
    's/\t\tfact\.Any = fact\.Any \|\| below\.Any\n//' \
    go test -count=1 ./internal/web/unasked
control "a type that an exported name leads to is for its package alone" internal/web/unasked/unasked.go \
    's/return exported\[key\] \|\| /return /' \
    go test -count=1 ./internal/web/unasked
control "a form that a method gives is for its package alone" internal/web/unasked/unasked.go \
    's/if methods \{/if methods \&\& false {/' \
    go test -count=1 ./internal/web/unasked
control "a package that validates an unnamed form tells nothing" internal/web/unasked/unasked.go \
    's/len\(fact\.Inside\)\+len/len(fact.Validated)+len/' \
    go test -count=1 ./internal/web/unasked
control "a program without an application is reported" internal/web/unasked/unasked.go \
    's/ \|\| !fact\.Application \{/ {/' \
    go test -count=1 ./internal/web/unasked
control "a call that two imports know of is two" internal/web/unasked/unasked.go \
    's/return a\.Place == b\.Place \}/return false }/' \
    go test -count=1 ./internal/web/unasked
control "a call of another module is reported" internal/web/unasked/unasked.go \
    's/case hint\.Ours\(pass, types\.NewPackage\(r\.Package, ""\)\):/case hint.Ours(pass, types.NewPackage(r.Package, "")) || true:/' \
    go test -count=1 ./internal/web/unasked
control "a type of a function is given a method" internal/web/untagged/untagged.go \
    's/local := ok \&\& /local := !ok \&\& ok \&\& /' \
    go test -count=1 ./webform
control "a tag that asks for nothing is reported" internal/web/untagged/untagged.go \
    's/"omitempty", "omitnil"/"omitnil"/' \
    go test -count=1 ./webform
control "a transaction in another one is reported" internal/web/committed/committed.go \
    's/ \|\| !isRequest\((pass\.TypesInfo\.TypeOf\(call\.Args\[0\]\))\)/ || $1 == nil \&\& isRequest(nil)/' \
    go test -count=1 ./webresponse
control "a validate tag beside rules of the call is reported" internal/web/untagged/untagged.go \
    's/return !r\.given \&\& /return /' \
    go test -count=1 ./webform
control "a tag of a form with a Rules method is reported" internal/web/untagged/untagged.go \
    's/ \&\& jobtype\.Method\(types\.NewPointer\(r\.form\), "Rules"\) == nil//; s/^\t"github\.com\/mpyw\/laravel-go-lint\/internal\/queue\/jobtype"\n//m' \
    go test -count=1 ./webform
control "a form tag of a field with a json name is reported" internal/web/untagged/untagged.go \
    's/named != "" \{\n\t\t\tcontinue/named == "-" {\n\t\t\tcontinue/' \
    go test -count=1 ./webform
control "a name in a form tag is never checked" internal/web/untagged/untagged.go \
    's/value != field\.Name\(\)/value == field.Name()/' \
    go test -count=1 ./webform
control "a package that reads tags is reported" internal/web/untagged/untagged.go \
    's/"reflect",\n/"reflects",\n/' \
    go test -count=1 ./webform
control "a form that goes to a function has its tags reported" internal/web/untagged/untagged.go \
    's/if !vars\.Kept\(stack\) \{/if !vars.Kept(stack) \&\& false {/' \
    go test -count=1 ./webform
control "a failed response without an earlier write is reported" internal/web/committed/committed.go \
    's/if !slices\.ContainsFunc\(earlier, tx\.writes\) \{/if !slices.ContainsFunc(earlier, tx.writes) \&\& false {/' \
    go test -count=1 ./webresponse
control "a write outside the transaction counts" internal/web/committed/committed.go \
    's/ \|\| !t\.is\(call\.Args\[0\], t\.ctx\)//' \
    go test -count=1 ./webresponse
control "a query on another connection counts" internal/web/committed/committed.go \
    's/fn == nil \|\| fn\.Name\(\) == "On":/fn == nil:/' \
    go test -count=1 ./webresponse
control "a failure of anything is a failure of a write" internal/web/committed/committed.go \
    's/ \|\| !t\.write\(assignment\.Rhs\[0\]\) \{/ \{/' \
    go test -count=1 ./webresponse
control "a branch that does more than answer is reported" internal/web/committed/committed.go \
    's/len\(body\) == 0 \|\| len\(body\) > 2 \{/len(body) == 0 {/; s/case len\(body\) == 1 && len\(last\.Results\) == 2:/case len(last.Results) == 2:/' \
    go test -count=1 ./webresponse
control "a context that is assigned is the transaction's" internal/web/committed/committed.go \
    's/ \|\| tx\.assigns\(tx\.ctx\)//' \
    go test -count=1 ./webresponse
control "an update in a branch writes what it must not" internal/model/absent/absent.go \
    's/if update == "" \|\| conditional\(stack\) \{/if update == "" \|\| conditional(stack) \&\& false {/' \
    go test -count=1 ./modelwrite
control "a field whose presence is asked is reported" internal/model/absent/absent.go \
    's/return u\.touches\(g\.path\) && !values\[u\.value\]/return u.touches(g.path) \&\& !values[u.value] \&\& false/' \
    go test -count=1 ./modelwrite
control "a form that is given away is reported" internal/model/absent/absent.go \
    's/vars\.Given\(g\.root\)/vars.Given(nil)/' \
    go test -count=1 ./modelwrite
control "a form that holds a default is reported" internal/model/absent/absent.go \
    's/ \&\& blank\[root\]//' \
    go test -count=1 ./modelwrite
control "a method of the form that asks is not asked" internal/model/absent/absent.go \
    's/ \|\| usedByMethod\(pass, g\)//' \
    go test -count=1 ./modelwrite
control "a method of a form of another package is not asked" internal/model/absent/absent.go \
    's/named, ok := t\.\(\*types\.Named\); ok \&\& pass/named, ok := t.(*types.Named); ok \&\& named.Obj().Pkg() == pass.Pkg \&\& pass/' \
    go test -count=1 ./modelwrite
control "a method of a form in the form is not asked" internal/model/absent/absent.go \
    's/if slices\.ContainsFunc\(fact\.Paths/if i == 0 \&\& slices.ContainsFunc(fact.Paths/' \
    go test -count=1 ./modelwrite
control "a method that gives its form away is not asked" internal/model/absent/absent.go \
    's/if givesAway\(/if false \&\& givesAway(/' \
    go test -count=1 ./modelwrite
control "validation.For is given the form away" internal/model/absent/absent.go \
    's/validation\.For"/validation.Fors"/' \
    go test -count=1 ./modelwrite
control "an unchecked checkbox is an omitted value" internal/model/absent/absent.go \
    's/ \|\| mayBeLeftOut\(info\.TypeOf\(value\)\) \{/ || mayBeLeftOut(types.Typ[types.Int]) {/' \
    go test -count=1 ./modelwrite
control "a rule of a field asks whether it was sent" internal/model/absent/absent.go \
    's/if !u\.ruled \|\| /if true || /' \
    go test -count=1 ./modelwrite
control "a rule.Field of another method asks nothing" internal/model/absent/absent.go \
    's/ \|\| method\.Name\.Name != "Rules"//' \
    go test -count=1 ./modelwrite
control "unchecked checkboxes of a list are omitted values" internal/model/absent/absent.go \
    's/Underlying\(\)\.\(\*types\.Slice\)/Underlying().(*types.Array)/' \
    go test -count=1 ./modelwrite
control --in-place "a form that is authorized has a want" testdata/web/unasked/unasked.go \
    's/r\.Bind(\[UpdatePost\]\(\) \/\/ want)/r.Validate$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAReadFormIsNotAuthorized ./oracle'
control --in-place "the call that a report names authorizes nothing" testdata/web/unasked/validated/validated.go \
    's/r\.Validate\[unasked\.UpdatePost\]/r.Bind[unasked.UpdatePost]/' \
    sh -c 'cd testdata && go test -count=1 -run TestAReadFormIsNotAuthorized ./oracle'
control "the words of a form that is never authorized need a row in SITES.md" internal/sites/sites_test.go \
    's/"unasked", //' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
control "a function of the application isn't followed" internal/app/ended/ended.go \
    's/if decl == nil \{/if true || decl == nil {/' \
    go test -count=1 ./backgroundctx
control "a function of another package isn't followed" internal/app/ended/ended.go \
    's/f\.needs\[fact\.Object\.\(\*types\.Func\)\] = /_ = /' \
    go test -count=1 ./backgroundctx
control "a package that imports no framework package reaches no query" internal/app/ended/ended.go \
    's/len\(f\.needs\) > 0 \|\| //' \
    go test -count=1 ./backgroundctx
control "the framework's own functions are followed" internal/app/ended/ended.go \
    's/!reaches \|\| ofFramework\(pass\.Pkg\)/!reaches/' \
    go test -count=1 ./backgroundctx
control "a function literal of a function that is followed is read" internal/app/ended/ended.go \
    's/return !literal\n/return !literal || n != nil\n/' \
    go test -count=1 ./backgroundctx
control "a function's context is its first parameter" internal/app/ended/ended.go \
    's/Need\{i, call, /Need{i - i, call, /' \
    go test -count=1 ./backgroundctx
control "one call that gives the arguments of a query has several" internal/app/ended/ended.go \
    's/if need\.Param < len\(args\) \{/if true {/' \
    go test -count=1 ./backgroundctx
control "every function of db and model runs a query" internal/app/ended/ended.go \
    's/!slices\.Contains\(unsure, fn\.Name\(\)\)/(true || !slices.Contains(unsure, fn.Name()))/' \
    go test -count=1 ./backgroundctx
control "every cache refuses a canceled context" internal/app/ended/ended.go \
    's/case "go\.laravel\.com\/db", /case "go.laravel.com\/cache", "go.laravel.com\/db", /' \
    go test -count=1 ./backgroundctx
control "every queue refuses a canceled context" internal/app/ended/ended.go \
    's/case "go\.laravel\.com\/db", /case "go.laravel.com\/queue", "go.laravel.com\/db", /' \
    go test -count=1 ./backgroundctx
control "every mailer refuses a canceled context" internal/app/ended/ended.go \
    's/case "go\.laravel\.com\/db", /case "go.laravel.com\/mail", "go.laravel.com\/db", /' \
    go test -count=1 ./backgroundctx
control "a function of db that returns no error runs a query" internal/app/ended/ended.go \
    's/Is\(results\.At\(results\.Len\(\)-1\)\.Type\(\), "error"\)/true/' \
    go test -count=1 ./backgroundctx
control "a request that a function assigns is the handler's" internal/app/ended/ended.go \
    's/!ok \|\| variable\.Changed\(/!ok || false \&\& variable.Changed(/' \
    go test -count=1 ./backgroundctx
control "a variable of the request's context isn't followed" internal/app/ended/ended.go \
    's/; start != nil \{/; false \&\& start != nil {/' \
    go test -count=1 ./backgroundctx
control "any method of a request gives its context" internal/app/ended/ended.go \
    's/fn\.FullName\(\) == "[^"]*"/fn.FullName() != ""/' \
    go test -count=1 ./backgroundctx
control "a method is named without its type" internal/app/ended/ended.go \
    's/name \+= t\.\(\*types\.Named\)\.Obj\(\)\.Name\(\) \+ "\."/_ = t/' \
    go test -count=1 ./backgroundctx
control "laravel.Background runs no work" internal/app/work/work.go \
    's/\t"go\.laravel\.com\.Background": [^\n]*\n//' \
    go test -count=1 ./backgroundctx
control "a request's Background runs no work" internal/app/work/work.go \
    's/\t"\(\*go\.laravel\.com\/web\.Request\)\.Background": [^\n]*\n//' \
    go test -count=1 ./backgroundctx
control "cache.Flexible runs no work" internal/app/work/work.go \
    's/\t"go\.laravel\.com\/cache\.Flexible": [^\n]*\n//' \
    go test -count=1 ./backgroundctx
control "a cache's Flexible runs no work" internal/app/work/work.go \
    's/\t"\(\*go\.laravel\.com\/cache\.Cache\)\.Flexible": [^\n]*\n//' \
    go test -count=1 ./backgroundctx
control "db.AfterCommit runs work after the response" internal/app/work/work.go \
    's/(db\.AfterCommit": +\{place: 1), /$1, runs: later, /' \
    go test -count=1 ./backgroundctx
control "laravel.OnFinish runs work after the response" internal/app/work/work.go \
    's/(laravel\.com\.OnFinish": +\{place: 1), /$1, runs: later, /' \
    go test -count=1 ./backgroundctx
control "one call that gives the arguments of background work has several" internal/app/work/work.go \
    's/!ok \|\| to\.place >= len\(args\)/!ok/' \
    go test -count=1 ./backgroundctx
control "work outside any function is read" internal/app/work/work.go \
    's/if c\.body != nil \{/if c.body != nil || true {/' \
    go test -count=1 ./backgroundctx
control "a request in the cache's work is reported in a transaction" internal/app/work/work.go \
    's/case !takesRequest\(given\) && slices/case false \&\& slices/' \
    go test -count=1 ./backgroundctx
control "a transaction that a context opens is a request's" internal/app/work/work.go \
    's/return o\.bypasses\(from\)/return true/' \
    go test -count=1 ./backgroundctx
control "work that starts in a transaction is inside it" internal/app/work/work.go \
    's/if !to\.inside \{/if false \&\& !to.inside {/' \
    go test -count=1 ./backgroundctx
control "the cache's work in a transaction is outside it" internal/app/work/work.go \
    's/if !to\.inside \{/if !to.inside || true {/' \
    go test -count=1 ./backgroundctx
control "any function with a context is a transaction's" internal/app/work/work.go \
    's/return fn != nil && strings\.HasPrefix\(fn\.FullName\(\), "[^"]*"\)/return fn != nil \&\& !strings.HasPrefix(fn.FullName(), "-") \&\& len(call.Args) > 1/' \
    go test -count=1 ./backgroundctx
control "a variable of a var declaration isn't followed" internal/app/ended/ended.go \
    's/start = n\.Values\[i\]/_ = i/' \
    go test -count=1 ./backgroundctx
control "a function's need names its last call" internal/app/ended/ended.go \
    's/cmp\.Or\(calls\[i\], given\.Call\)/cmp.Or(given.Call, calls[i])/' \
    go test -count=1 ./internal/app/ended
control "one call that starts several variables has a value for each" internal/app/ended/ended.go \
    's/ && len\(n\.Lhs\) == len\(n\.Rhs\)//' \
    go test -count=1 ./backgroundctx
control "one call that starts several variables of a var has a value for each" internal/app/ended/ended.go \
    's/ && len\(n\.Names\) == len\(n\.Values\)//' \
    go test -count=1 ./backgroundctx
control "a function has a need for each call" internal/app/ended/ended.go \
    's/(\t+calls\[i\] = cmp\.Or[^\n]*\n)/$1\t\t\tf.needs[fn] = append(f.needs[fn], Need{i, given.Call, true})\n/' \
    go test -count=1 ./internal/app/ended
control "a function with a context of its own isn't read" internal/app/work/work.go \
    's/c\.run\(n, inner\)\n/_ = inner\n/' \
    go test -count=1 ./backgroundctx
control "a function in the work uses the work's context" internal/app/work/work.go \
    's/c\.run\(n, inner\)/c.run(n, own)/' \
    go test -count=1 ./backgroundctx
control "work that work starts is reported twice" internal/app/work/work.go \
    's/if c\.works\.apart\[n\] \{/if false {/' \
    go test -count=1 ./backgroundctx
control "a request that the work declares is the handler's" internal/app/work/work.go \
    's/ \|\| v\.Pos\(\) > c\.start//' \
    go test -count=1 ./backgroundctx
control "a context around the work is the request's" internal/app/work/work.go \
    's/case !ended\.Is\(v\.Type\(\), ended\.Request\) \|\| /case /' \
    go test -count=1 ./backgroundctx
control "a request is reported again in the transaction that it opens" internal/app/work/work.go \
    's/(opened with it\.\n\t+)return false/$1continue/' \
    go test -count=1 ./backgroundctx
control "a report leaves out the application's function" internal/app/work/work.go \
    's/; name != given\.Call && /; false \&\& name != given.Call \&\& /' \
    go test -count=1 ./backgroundctx
control "a context named _ can be used" internal/app/work/work.go \
    's/len\(own\.Names\) == 0 \|\| own\.Names\[0\]\.Name == "_"/len(own.Names) == 0/' \
    go test -count=1 ./backgroundctx
control "a context without a name has one" internal/app/work/work.go \
    's/len\(own\.Names\) == 0 \|\| //' \
    go test -count=1 ./backgroundctx
control "a function that takes a request can be given a context" internal/app/work/work.go \
    's/if takesRequest\(given\) \{/if false {/' \
    go test -count=1 ./backgroundctx
control --in-place "work that fails after the response has no want" testdata/app/background/background.go \
    's/(return model\.Create\(r, &Order\{\}\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestWorkWithTheRequestFailsAfterTheResponse ./oracle'
control --in-place "work that passes after the response has a want" testdata/app/background/background.go \
    's/(return model\.Create\(ctx, &Order\{\}\))\n/$1 \/\/ want `x`\n/' \
    sh -c 'cd testdata && go test -count=1 -run TestWorkWithTheRequestFailsAfterTheResponse ./oracle'
control --in-place "a refresh that fails after the response has no want" testdata/app/background/background.go \
    's/(\n\t\t\treturn model\.Query\[Order\]\(\)\.Count\(r\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestWorkWithTheRequestFailsAfterTheResponse ./oracle'
control "db.AfterCommit waits for no commit" internal/app/work/work.go \
    's/\t"go\.laravel\.com\/db\.AfterCommit": [^\n]*\n//' \
    go test -count=1 ./backgroundctx
control "laravel.Background waits for no commit" internal/app/work/work.go \
    's/runs: later, waits: true/runs: later/' \
    go test -count=1 ./backgroundctx
control "a refresh of the cache waits for the commit" internal/app/work/work.go \
    's/("go\.laravel\.com\/cache\.Flexible": +\{place: 4, runs: later)/$1, waits: true/' \
    go test -count=1 ./backgroundctx
control "a commit in the work comes before the response" internal/app/work/work.go \
    's/case "":\n/case "never":\n/' \
    go test -count=1 ./backgroundctx
control "the work's start is that of an inner function" internal/app/work/work.go \
    's/(\t+)switch to\.runs \{/$1c.start = work.Pos()\n$1switch to.runs {/' \
    go test -count=1 ./backgroundctx
control "a savepoint's work waits for its own commit" internal/app/work/work.go \
    's/\t\ttx = opener\n/\t\ttx, _ = nil, opener\n/' \
    go test -count=1 ./backgroundctx
control "any context is that of an ended transaction" internal/app/work/work.go \
    's/given\.Joins && slices\.Contains\(c\.over, v\)/given.Joins \&\& len(c.over) > 0/' \
    go test -count=1 ./backgroundctx
control "a call that joins no transaction fails with it" internal/app/work/work.go \
    's/case given\.Joins && /case /' \
    go test -count=1 ./backgroundctx
control "a function that is no argument is a call's" internal/app/work/work.go \
    's/call, _ := stack\[i-1\]\.\(\*ast\.CallExpr\)/call, _ := stack[max(i-3, 0)].(*ast.CallExpr)/' \
    go test -count=1 ./backgroundctx
control "any call starts work" internal/app/work/work.go \
    's/if work == nil \{\n(\t+continue)/if false {\n$1/' \
    go test -count=1 ./backgroundctx
control "AfterResponse runs no work" internal/app/work/work.go \
    's/\t"\(\*go\.laravel\.com\/web\.Request\)\.AfterResponse": [^\n]*\n//' \
    go test -count=1 ./backgroundctx
control "AfterResponse may run before the response" internal/app/work/work.go \
    's/runs: cleanup, /runs: later, /' \
    go test -count=1 ./backgroundctx
control "a function of AfterResponse in a transaction is inside it" internal/app/work/work.go \
    's/runs: cleanup, /runs: cleanup, inside: true, /' \
    go test -count=1 ./backgroundctx
control "a function of AfterResponse is given a context" internal/app/work/work.go \
    's/case own == nil:\n(\tcase )/case false:\n$1/' \
    go test -count=1 ./backgroundctx
control "dbtransaction reports a request that a function takes" internal/app/work/work.go \
    's/case !takesRequest\(given\) && /case /' \
    go test -count=1 ./backgroundctx
control "dbtransaction takes each context of a request for it" internal/app/work/work.go \
    's/return use == o\.Origin \|\| [^\n]*/return use.Param == o.Param/' \
    go test -count=1 ./backgroundctx
control "a context made in the transaction is reported twice" internal/app/work/work.go \
    's/(return use == o\.Origin) \|\| [^\n]*/$1/' \
    go test -count=1 ./backgroundctx
control "a context made before the transaction is the request" internal/app/work/work.go \
    's/ && use\.Call\.Pos\(\) > o\.callback//' \
    go test -count=1 ./backgroundctx
control "dbtransaction misses what is left to it" dbtransaction/dbtransaction.go \
    's/txbypass\.Config\{\}/txbypass.Config{Rules: map[string]bool{"outer-context": false}}/' \
    go test -count=1 ./backgroundctx
control "a query with a connection of its own joins the transaction" internal/app/ended/ended.go \
    's/ \|\| fn\.Name\(\) == "On"//' \
    go test -count=1 ./backgroundctx
control "a query in a variable joins the transaction" internal/app/ended/ended.go \
    's/(call, ok := ast\.Unparen\(e\)\.\(\*ast\.CallExpr\)\n\tif !ok \{\n\t\treturn )false/$1true/' \
    go test -count=1 ./backgroundctx
control "any function that gives a query starts it" internal/app/ended/ended.go \
    's/return slices\.Contains\(starts, fn\.FullName\(\)\)/return true/' \
    go test -count=1 ./backgroundctx
control "a function in no variable has a name" internal/app/ended/ended.go \
    's/case fn == nil \|\| fn\.Name\(\) == "On":/case fn.Name() == "On":/' \
    go test -count=1 ./backgroundctx
control "an HTTP request joins a transaction" internal/app/ended/ended.go \
    's/case fn\.Pkg\(\)\.Path\(\) == "go\.laravel\.com\/httpclient" \|\| /case /' \
    go test -count=1 ./backgroundctx
control "db.CreateDatabase joins a transaction" internal/app/ended/ended.go \
    's/ \|\| fn\.Name\(\) == "CreateDatabase"//' \
    go test -count=1 ./backgroundctx
control "a function of model joins no transaction" internal/app/ended/ended.go \
    's/(case fn\.Signature\(\)\.Recv\(\) == nil:\n\t\treturn )true/$1false/' \
    go test -count=1 ./backgroundctx
control "a type argument is what a query is called on" internal/app/ended/ended.go \
    's/; ok && on == nil \{/; ok {/' \
    go test -count=1 ./backgroundctx
control "a function of the application joins no transaction" internal/app/ended/ended.go \
    's/joins\[i\] = joins\[i\] \|\| given\.Joins/_ = joins/' \
    go test -count=1 ./backgroundctx
control "a function of the application joins one by itself" internal/app/ended/ended.go \
    's/ \|\| runs\(fn\) && / || /' \
    go test -count=1 ./backgroundctx
control "laravel.OnFinish runs nothing" internal/app/work/work.go \
    's/\t[^\n]*laravel\.com\.OnFinish": [^\n]*\n//' \
    go test -count=1 ./backgroundctx
control "laravel.OnFinishFor runs nothing" internal/app/work/work.go \
    's/\t[^\n]*laravel\.com\.OnFinishFor": [^\n]*\n//' \
    go test -count=1 ./backgroundctx
control "Then of a response runs nothing" internal/app/work/work.go \
    's/\t[^\n]*web\.Response\)\.Then": [^\n]*\n//' \
    go test -count=1 ./backgroundctx
control "web.Stream runs nothing" internal/app/work/work.go \
    's/\t[^\n]*web\.Stream": [^\n]*\n//' \
    go test -count=1 ./backgroundctx
control "web.StreamDownload runs nothing" internal/app/work/work.go \
    's/\t[^\n]*web\.StreamDownload": [^\n]*\n//' \
    go test -count=1 ./backgroundctx
control "web.StreamEvents runs nothing" internal/app/work/work.go \
    's/\t[^\n]*web\.StreamEvents": [^\n]*\n//' \
    go test -count=1 ./backgroundctx
control "web.StreamJSON runs nothing" internal/app/work/work.go \
    's/\t[^\n]*web\.StreamJSON": [^\n]*\n//' \
    go test -count=1 ./backgroundctx
control "web.Events runs nothing" internal/app/work/work.go \
    's/\t[^\n]*web\.Events": [^\n]*\n//' \
    go test -count=1 ./backgroundctx
control "inertia.Lazy runs nothing" internal/app/work/work.go \
    's/\t[^\n]*inertia\.Lazy": [^\n]*\n//' \
    go test -count=1 ./backgroundctx
control "inertia.Optional runs nothing" internal/app/work/work.go \
    's/\t[^\n]*inertia\.Optional": [^\n]*\n//' \
    go test -count=1 ./backgroundctx
control "inertia.Defer runs nothing" internal/app/work/work.go \
    's/\t[^\n]*inertia\.Defer": [^\n]*\n//' \
    go test -count=1 ./backgroundctx
control "what a transaction gives Laravel runs in it" internal/app/work/work.go \
    's/\tc\.over = append\(c\.over, c\.around\.\.\.\)\n//' \
    go test -count=1 ./backgroundctx
control "a goroutine ends before the request" internal/app/work/work.go \
    's/if !to\.after \|\| c\.alone \{/if !to.after {/' \
    go test -count=1 ./backgroundctx
control "the response comes after background work" internal/app/work/work.go \
    's/if from == nil \|\| from != c\.background \{/if from != c.background {/' \
    go test -count=1 ./backgroundctx
control "background work ends with what starts it" internal/app/work/work.go \
    's/if from == nil \|\| from != c\.background \{/if from == nil {/' \
    go test -count=1 ./backgroundctx
control "background work ends after the transaction around it" internal/app/work/work.go \
    's/c\.apart, c\.background, c\.around = true, nil, nil/c.apart, c.background = true, nil/' \
    go test -count=1 ./backgroundctx
control "a request opens only one transaction" internal/app/work/work.go \
    's/(opener, ok := c\.opened\[v\]\n\t+)if !ok \{/$1if !ok || true {/' \
    go test -count=1 ./backgroundctx
control "a transaction with a deadline has no opener" internal/app/work/work.go \
    's/c\.opened\[tx\] = c\.source\(call\.Args\[0\]\)/c.opened[tx] = c.functions.Source(c.body, call.Args[0])/' \
    go test -count=1 ./backgroundctx
control "any context is a request to use" internal/app/work/work.go \
    's/r == nil \|\| !ended\.Is\(r\.Type\(\), ended\.Request\) \|\| /r == nil || /' \
    go test -count=1 ./backgroundctx
control "a request has its name anywhere" internal/app/work/work.go \
    's/ \|\| !variable\.Seen\(c\.pass, r, arg\.Pos\(\)\) \{/ {/' \
    go test -count=1 ./backgroundctx
control "a request is live in a function of AfterResponse" internal/app/work/work.go \
    's/\t\tname = "context\.WithoutCancel\(" \+ name \+ "\)"\n//' \
    go test -count=1 ./backgroundctx
control "a function of Then is given no request" internal/app/work/work.go \
    's/ \|\| ended\.Is\(t, ended\.Request\) \{/ {/' \
    go test -count=1 ./backgroundctx
control "the request of a function of Then is a context" internal/app/work/work.go \
    's/what = "request"/_ = what/' \
    go test -count=1 ./backgroundctx
control "a function in a variable isn't work" internal/app/work/work.go \
    's/work = w\.kept\[info\.Uses\[id\]\]/_ = id/' \
    go test -count=1 ./backgroundctx
control "a function that its own function calls is only work" internal/app/work/work.go \
    's/if n > 1 \{/if n > 9 {/' \
    go test -count=1 ./backgroundctx
control "a function in a field has a variable" internal/app/work/work.go \
    's/; ok && start\.Tok == token\.DEFINE && /; ok \&\& /' \
    go test -count=1 ./backgroundctx
control "dbtransaction follows a function beside another value" internal/app/work/work.go \
    's/ && len\(start\.Lhs\) == 1 \{/ {/' \
    go test -count=1 ./backgroundctx
control "what is made after the call is canceled" internal/app/work/work.go \
    's/if stmt == next \{/if stmt == next \&\& i == len(block.List)-1 {/' \
    go test -count=1 ./backgroundctx
control "a value that no call gives is a new context" internal/app/work/work.go \
    's/(from, ok := [^\n]*\n\t+)if !ok \{/$1if false {/' \
    go test -count=1 ./backgroundctx
control "a context without a defer after it is canceled" internal/app/work/work.go \
    's/if !ok \|\| fn == nil \|\| /if fn == nil || /' \
    go test -count=1 ./backgroundctx
control "a function in a variable cancels a context" internal/app/work/work.go \
    's/if !ok \|\| fn == nil \|\| /if !ok || /' \
    go test -count=1 ./backgroundctx
control "each function that gives two values gives a context" internal/app/work/work.go \
    's/ \|\| !slices\.Contains\(cancels, fn\.FullName\(\)\) \{/ {/' \
    go test -count=1 ./backgroundctx
control "a context in a field is a variable" internal/app/work/work.go \
    's/if ctx == nil \|\| cancel == nil/if cancel == nil/' \
    go test -count=1 ./backgroundctx
control "a cancel in a field is a variable" internal/app/work/work.go \
    's/if ctx == nil \|\| cancel == nil/if ctx == nil/' \
    go test -count=1 ./backgroundctx
control "any defer cancels a context" internal/app/work/work.go \
    's/ \|\| variableOf\(info, deferred\.Call\.Fun\) != cancel / /' \
    go test -count=1 ./backgroundctx
control "a canceled context that a function replaces is kept" internal/app/work/work.go \
    's/ \|\| variable\.Changed\(info, c\.body, ctx, made\) \{/ {/' \
    go test -count=1 ./backgroundctx
control "a parameter that holds its new context is assigned" internal/app/work/work.go \
    's/variable\.Changed\(info, c\.body, ctx, made\)/variable.Changed(info, c.body, ctx)/' \
    go test -count=1 ./backgroundctx
control "a parameter that holds its new context has no origin" internal/app/work/work.go \
    's/if v\.Kind\(\) == types\.ParamVar && /if false \&\& /' \
    go test -count=1 ./backgroundctx
control "a context with a deadline has no transaction" internal/app/work/work.go \
    's/(l, ok := c\.made\[v\]\n\t+)if !ok \{/$1if !ok || true {/' \
    go test -count=1 ./backgroundctx
control "a context with a deadline doesn't wait for the commit" internal/app/work/work.go \
    's/tx := c\.source\(ctx\)/tx := c.functions.Source(c.body, ctx)/' \
    go test -count=1 ./backgroundctx
control "a context with a deadline is of no unit of work" internal/app/work/work.go \
    's/from := c\.root\(c\.source\(first\)\)/from := c.root(c.functions.Source(c.body, first))/' \
    go test -count=1 ./backgroundctx
control "a context lives until background work ends" internal/app/work/work.go \
    's/\t+c\.cancel\(token\.NoPos, during\)\n//' \
    go test -count=1 ./backgroundctx
control "a context lives until the request ends" internal/app/work/work.go \
    's/\tc\.cancel\(token\.NoPos, before\)\n//' \
    go test -count=1 ./backgroundctx
control "a context lives until the commit" internal/app/work/work.go \
    's/\t+c\.cancel\(tx\.Pos\(\), before\)\n//' \
    go test -count=1 ./backgroundctx
control "the handler returns before the commit" internal/app/work/work.go \
    's/!ok && l\.pos > start && /!ok \&\& /' \
    go test -count=1 ./backgroundctx
control "a canceled context may still be live" internal/app/work/work.go \
    's/if _, ok := c\.lapsed\[ctx\]; !ok && /if _, ok := c.lapsed[ctx]; (ok || true) \&\& /' \
    go test -count=1 ./backgroundctx
control "a function never stops the work that it starts" internal/app/work/work.go \
    's/ && \(when != during \|\| !l\.stops\) \{/ {/' \
    go test -count=1 ./backgroundctx
control "a context without a deadline lives as long as the request" internal/app/work/work.go \
    's/\(when != during \|\| !l\.stops\)/!l.stops/' \
    go test -count=1 ./backgroundctx
control "a route keeps no function that uses a transaction" internal/app/work/work.go \
    's/c\.background, c\.around, c\.made = nil, nil, /c.background, c.made = nil, /' \
    go test -count=1 ./backgroundctx
control "a route keeps no function that uses a deadline" internal/app/work/work.go \
    's/c\.background, c\.around, c\.made = nil, nil, [^\n]*/c.background, c.around = nil, nil/' \
    go test -count=1 ./backgroundctx
control "a route has the request of the function around it" internal/app/work/work.go \
    's/c\.apart = own == nil \|\| [^\n]*/_, c.apart = own, true/' \
    go test -count=1 ./backgroundctx
control "work in a variable is a handler" internal/app/work/work.go \
    's/c\.apart = own == nil \|\| [^\n]*/_, c.apart = own, false/' \
    go test -count=1 ./backgroundctx
control "work runs in another function than enter knows" internal/app/work/work.go \
    's/; work == lit \|\| /; work == lit \&\& false || /' \
    go test -count=1 ./backgroundctx
control "a function that is called at once runs later" internal/app/work/work.go \
    's/ \|\| ast\.Unparen\(call\.Fun\) == lit / /' \
    go test -count=1 ./backgroundctx
control "the cache keeps its function" internal/app/work/work.go \
    's/fn != nil && slices\.Contains\(\[\]string\{[^\n]*/false \&\& fn != nil/' \
    go test -count=1 ./backgroundctx
control "a context of an unknown one has no values" internal/app/work/work.go \
    's/; c\.made\[v\]\.from == nil \{/; false {/' \
    go test -count=1 ./backgroundctx
control "two contexts whose values aren't known have the same" internal/app/work/work.go \
    's/; c\.made\[v\]\.from == nil \{/; true {/; s/return from != nil && to != nil && \(to == from [^\n]*/return to == from/' \
    go test -count=1 ./backgroundctx
control "a savepoint has another connection" internal/app/work/work.go \
    's/for c\.opened\[v\] != nil \{/for false {/' \
    go test -count=1 ./backgroundctx
control "work has other values than its context" internal/app/work/work.go \
    's/; from != nil \{\n(\t+return from)/; false {\n$1/' \
    go test -count=1 ./backgroundctx
control "the props of a page have the values of any context" internal/app/work/work.go \
    's/to == visit && ended\.Is\(from\.Type\(\), ended\.Request\)/to == visit/' \
    go test -count=1 ./backgroundctx
control "the props of a page have values of their own" internal/app/work/work.go \
    's/\(to == from \|\| [^\n]*/to == from/' \
    go test -count=1 ./backgroundctx
control "the context of work replaces a request of another connection" internal/app/work/work.go \
    's/; ok && !c\.replaces\(own, given\.Arg\) \{/; false \&\& ok {/' \
    go test -count=1 ./backgroundctx
control "a transaction in the work can't be used in it" internal/app/work/work.go \
    's/; ok && !c\.replaces\(own, given\.Arg\) \{/; !c.replaces(own, given.Arg) \&\& (ok || true) {/' \
    go test -count=1 ./backgroundctx
control "a request is live after its cleanup" internal/app/work/work.go \
    's/case from != nil && c\.serves\(\) && /case from != nil \&\& /' \
    go test -count=1 ./backgroundctx
control "a request is live as it finishes" internal/app/work/work.go \
    's/return c\.start == token\.NoPos && !c\.finish/return c.start == token.NoPos/' \
    go test -count=1 ./backgroundctx
control "any parameter is a request that is live" internal/app/work/work.go \
    's/ && ended\.Is\(from\.Type\(\), ended\.Request\) && variable\.Seen/ \&\& variable.Seen/' \
    go test -count=1 ./backgroundctx
control "a live request has its name anywhere" internal/app/work/work.go \
    's/ && variable\.Seen\(c\.pass, from, given\.Arg\.Pos\(\)\):/:/' \
    go test -count=1 ./backgroundctx
control "a request gives its work no values" internal/app/work/work.go \
    's/\t\treturn on\.X\n/\t\t_ = on\n/' \
    go test -count=1 ./backgroundctx
control "a method expression is called on its package" internal/app/work/work.go \
    's/ && len\(args\) == len\(call\.Args\) \{/ \&\& len(args) > 0 {/' \
    go test -count=1 ./backgroundctx
control "an HTTP request fails with the transaction of its context" internal/app/work/work.go \
    's/; given\.Joins && slices\.Contains\(c\.over, tx\) \{/; slices.Contains(c.over, tx) {/' \
    go test -count=1 ./backgroundctx
control "a canceled context is reported twice in a transaction" internal/app/work/work.go \
    's/if !ok \|\| len\(c\.openers\) > 0 \{/if !ok {/' \
    go test -count=1 ./backgroundctx
control "a canceled context may be replaced by itself" internal/app/work/work.go \
    's/if own != nil && c\.replaces\(own, given\.Arg\) && /if own != nil \&\& /' \
    go test -count=1 ./backgroundctx
control "the context of the work is named where it is another" internal/app/work/work.go \
    's/\(unnamed\(own\) \|\| variable\.Names\([^\n]*\)\) \{/true {/' \
    go test -count=1 ./backgroundctx
control "a context that may keep the ended transaction is a fix" internal/app/work/work.go \
    's/case from == nil && given\.Joins && len\(c\.over\) > 0:/case false:/' \
    go test -count=1 ./backgroundctx
control "an HTTP request needs a context without the transaction" internal/app/work/work.go \
    's/case from == nil && given\.Joins && /case from == nil \&\& /' \
    go test -count=1 ./backgroundctx
control "a context of the request may keep the ended transaction" internal/app/work/work.go \
    's/case from == nil && given\.Joins && /case given.Joins \&\& /' \
    go test -count=1 ./backgroundctx
control "each context has a transaction that has ended" internal/app/work/work.go \
    's/given\.Joins && len\(c\.over\) > 0:/given.Joins:/' \
    go test -count=1 ./backgroundctx
control "http.NewRequestWithContext is a function of the application" internal/app/work/work.go \
    's/ && name != "http\.NewRequestWithContext" \{/ {/' \
    go test -count=1 ./backgroundctx
control "no request of net/http is sent" internal/app/ended/ended.go \
    's/f\.sent\[call\] = true/_ = call/' \
    go test -count=1 ./backgroundctx
control "each request of net/http is sent" internal/app/ended/ended.go \
    's/(if v := [^\n]* && f\.calls\(call, "net\/http\.NewRequestWithContext"\) \{\n)/$1\t\t\t\tf.sent[call] = true\n/' \
    go test -count=1 ./backgroundctx
control "any function that gives a request gives it its context" internal/app/ended/ended.go \
    's/ && ok && f\.calls\(call, "net\/http\.NewRequestWithContext"\) \{/ \&\& ok {/' \
    go test -count=1 ./backgroundctx
control "a request that gets another context keeps its own" internal/app/ended/ended.go \
    's/; call != nil && !variable\.Changed\([^\n]*\) \{/; call != nil {/' \
    go test -count=1 ./backgroundctx
control "a request that is no variable is one" internal/app/ended/ended.go \
    's/; v != nil && ok && f\.calls/; ok \&\& f.calls/' \
    go test -count=1 ./backgroundctx
control --in-place "work after the handler that fails has no want" testdata/app/outlived/returned.go \
    's/(Cleaned\(model\.Create\(tx, &Order\{\}\)\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestWorkWithAnEndedTransactionFails ./oracle'
control --in-place "work with a canceled context that fails has no want" testdata/app/background/canceled.go \
    's/(return webhooks\.Send\(ctx, URL\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestWorkWithTheRequestFailsAfterTheResponse ./oracle'
control --in-place "a request of net/http that fails has no want" testdata/app/background/background.go \
    's/(return webhooks\.Ping\(r, URL\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestWorkWithTheRequestFailsAfterTheResponse ./oracle'
control --in-place "a query on an ended transaction has no want" testdata/app/outlived/outlived.go \
    's/(return model\.Create\(tx, &Order\{\}\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestWorkWithAnEndedTransactionFails ./oracle'
control --in-place "work after a commit that passes has a want" testdata/app/outlived/outlived.go \
    's/(return model\.Create\(ctx, &Order\{\}\))\n/$1 \/\/ want `x`\n/' \
    sh -c 'cd testdata && go test -count=1 -run TestWorkWithAnEndedTransactionFails ./oracle'
control --in-place "a cleanup that fails has no want" testdata/app/background/background.go \
    's/(Cleaned\(model\.Create\(r, &Order\{\}\)\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestWorkWithTheRequestFailsAfterTheResponse ./oracle'
control "the app page shows a report the analyzer doesn't give" docs/app.md \
    's/model\.Create fails: use tx instead/model.Create fails: use ctx instead/' \
    go test -count=1 -run TestDocsExamplesReportWhatTheDocsSay ./internal/readme
control "the words of backgroundctx need a row in SITES.md" internal/sites/sites_test.go \
    's/"routes", "background", /"routes", /' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
# The passwords that are stored unhashed, and the secrets that a response sends: the
# userpassword analyzer.
control "a Creating hook hashes nothing" internal/auth/stored/stored.go \
    's/"Creating", "Updating"/"Updating"/' \
    go test -count=1 ./userpassword
control "code with the address of a user hashes nothing" internal/auth/stored/stored.go \
    's/return parent\.Op == token\.AND/return false/' \
    go test -count=1 ./userpassword
control "a pointer to a variable of the function is no alias of it" internal/auth/stored/stored.go \
    's/return f\.alias\(v, r\.value\)/return false/' \
    go test -count=1 ./userpassword
control "a later Update keeps the password" internal/auth/stored/stored.go \
    's/call\.Pos\(\) > write \&\& /false \&\& /' \
    go test -count=1 ./userpassword
control "an Update of another column replaces the password" internal/auth/stored/stored.go \
    's/ \&\&\n\t\t\t!f\.leavesOut\([^\n]*//' \
    go test -count=1 ./userpassword
control "an Update with a key that isn't known leaves the password" internal/auth/stored/stored.go \
    's/return key == nil \|\| /return key != nil \&\& /' \
    go test -count=1 ./userpassword
control "an Update with values from elsewhere leaves the password" internal/auth/stored/stored.go \
    's/(\(\*ast\.CompositeLit\)\n\tif !ok \{\n\t\treturn )false\n\t\}\n\tall/$1true\n\t}\n\tall/' \
    go test -count=1 ./userpassword
control "a condition on the password asks only whether it is empty" internal/auth/stored/stored.go \
    's/typed = typed \&\& f\.asksEmpty\(sel, stack\[:len\(stack\)-1\]\)/typed = typed \&\& (f.asksEmpty(sel, stack[:len(stack)-1]) || true)/' \
    go test -count=1 ./userpassword
control "a function that gets the form reads no password" internal/auth/stored/stored.go \
    's/typed = false\n\n\t\t\treturn/return/' \
    go test -count=1 ./userpassword
control "a field named for a hash holds a typed password" internal/auth/stored/stored.go \
    's/hashed\.MatchString\(field\.Name\(\)\) \|\| //' \
    go test -count=1 ./userpassword
control "a field whose JSON name says it is encrypted holds a typed password" internal/auth/stored/stored.go \
    's/hashed\.MatchString\(tag\)/tag == "-"/' \
    go test -count=1 ./userpassword
control "a form named for an import holds a typed password" internal/auth/stored/stored.go \
    's/imported\.MatchString\(name\)/name == "-"/' \
    go test -count=1 ./userpassword
control "a function named for an import stores a typed password" internal/auth/stored/stored.go \
    's/ \&\& !imported\.MatchString\(decl\.Name\.Name\)//' \
    go test -count=1 ./userpassword
control "a rule that a hash passes says nothing" internal/auth/stored/stored.go \
    's/ \|\| slices\.Contains\(rules\.Odd, field\.Name\(\)\)//' \
    go test -count=1 ./userpassword
control "rules that are made elsewhere say nothing" internal/auth/stored/stored.go \
    's/rules\.Unknown \|\| //' \
    go test -count=1 ./userpassword
control "every password that a request leaves out is hashed" internal/auth/stored/stored.go \
    's/return f\.forms\[form\]\.checks \&\& slices\.Contains\(f\.rules\(form, t\)\.Required, field\)/return true/' \
    go test -count=1 ./userpassword
control "Bind checks the rules of a form" internal/auth/stored/stored.go \
    's/checked = \[\]string\{/checked = []string{"Bind", "JSON", /' \
    go test -count=1 ./userpassword
control "a unique rule says nothing of a hash" internal/auth/credential/credential.go \
    's/if !slices\.Contains\(typed, name\) \{/if name != "" \&\& !slices.Contains(typed, name) {/' \
    go test -count=1 ./internal/auth/credential
control "a method that calls another on a field empties nothing" internal/auth/credential/credential.go \
    's/(isRecv\(n\.X\)\n\t\t\t\t)written\(n\.X\)/$1/' \
    go test -count=1 ./internal/auth/credential
control "a query with a Select has every column" internal/auth/origin/origin.go \
    's/(modelPath \+ "\.Find": +true,)/$1 "(*go.laravel.com\/db.Query).Get": true,/' \
    go test -count=1 ./userpassword
control "a function of the program gives whole users" internal/auth/origin/origin.go \
    's/case !reads\[fn\.FullName\(\)\]:\n\t\treturn nil/case false:/' \
    go test -count=1 ./userpassword
control "a second read of the logged-in user gives another one" internal/auth/origin/origin.go \
    's/f\.logins\(\) > 1/f.logins() > 9/' \
    go test -count=1 ./userpassword
control "a type that writes its own JSON sends every field" internal/auth/origin/origin.go \
    's/if marshals\(t\) \|\| !credential/if !credential/' \
    go test -count=1 ./userpassword
control "a literal without a password has one" internal/auth/origin/origin.go \
    's/if value == nil \{\n\t\t\tcontinue\n\t\t\}/if value == nil {\n\t\t\tsecrets = append(secrets, Secret{t, field.Path, kind.words})\n\t\t\tcontinue\n\t\t}/' \
    go test -count=1 ./userpassword
control "any password of a literal is a hash" internal/auth/origin/origin.go \
    's/len\(field\.Path\) == 1 \&\& f\.hash\(value\)/len(field.Path) == 1/' \
    go test -count=1 ./userpassword
control "an emptied field holds its secret" internal/auth/origin/origin.go \
    's/(\/\/ An address\.)/$1/; s/(switch at := p\.\(type\) \{\n\tcase \*ast\.AssignStmt:\n\t\tif slices\.Contains\(at\.Lhs, x\) \{\n\t\t\treturn )true/$1false/' \
    go test -count=1 ./userpassword
control "a method that empties the secret leaves it" internal/auth/origin/origin.go \
    's/return f\.Facts\.SetsField\(fn, v\.Name\(\)\)/return false/' \
    go test -count=1 ./userpassword
control "a function that gets the address of a user leaves its secrets" internal/auth/origin/origin.go \
    's/return !ok \|\| !f\.keeps\(call\)/return false \&\& (!ok || !f.keeps(call))/' \
    go test -count=1 ./userpassword
control "a function of the program keeps what it is given" internal/auth/origin/origin.go \
    's/ \|\| !program\.Framework\(fn\.Pkg\(\)\) \{/ {/' \
    go test -count=1 ./userpassword
control "a user is there when its error is" internal/auth/origin/origin.go \
    's/there = !there/there = there/' \
    go test -count=1 ./userpassword
control "a user holds its secret before it is read" internal/auth/origin/origin.go \
    's/if a\.at\.End\(\) > use\.Pos\(\) \{\n\t\treturn false/if false {\n\t\treturn false/' \
    go test -count=1 ./userpassword
control "a field of the same name above hides no secret" internal/auth/origin/origin.go \
    's/if shadowed\(current/if false \&\& shadowed(current/' \
    go test -count=1 ./userpassword
control "a test that sends a user has a report" internal/auth/exposed/exposed.go \
    's/_test\.go/_none.go/' \
    go test -count=1 ./userpassword
control "an alias of a pointer is no pointer" internal/auth/credential/credential.go \
    's/types\.Unalias\((fn\.Signature\(\)\.Recv\(\)\.Type\(\))\)/$1/' \
    go test -count=1 ./userpassword
control "a method without a fact sets nothing" internal/auth/credential/credential.go \
    's/return fact == nil \|\| fact\.All \|\| /return fact != nil \&\& /' \
    go test -count=1 ./internal/auth/credential
control "each method of the framework has a fact" internal/auth/credential/credential.go \
    's/if program\.Framework\(pass\.Pkg\) \{\n\t\treturn false/if program.Framework(pass.Pkg) {\n\t\treturn true/' \
    go test -count=1 ./internal/auth/credential
control "a user without the framework has no facts" internal/auth/credential/credential.go \
    's/(id\.Name == Token) \{\n\t\t\treturn true/$1 {\n\t\t\treturn false/' \
    go test -count=1 ./internal/auth/credential
control "a form has a single name" internal/auth/stored/stored.go \
    's/if !f\.own\(form\) \|\| /if /' \
    go test -count=1 ./userpassword
control "a call gives no pointer back" internal/auth/stored/stored.go \
    's/IsBuiltin\(\) \|\| slices\.ContainsFunc\(call\.Args/IsBuiltin() || false \&\& slices.ContainsFunc(call.Args/' \
    go test -count=1 ./userpassword
control "a report names a context that has no name there" internal/auth/stored/stored.go \
    's/seen != f\.pass\.TypesInfo\.Uses\[id\]/seen == nil \&\& false/' \
    go test -count=1 ./userpassword
control "a condition on a secret says nothing of it" internal/auth/origin/origin.go \
    's/ \|\| f\.asks\(v, s\)//' \
    go test -count=1 ./userpassword
control "a condition on a copy of a user says nothing of its secret" internal/auth/origin/origin.go \
    's/range f\.copies\(v, s\)/range map[*types.Var]bool{v: true}/' \
    go test -count=1 ./userpassword
control "rows without a password have one" internal/auth/origin/origin.go \
    's/f\.Row\(held\(t\)\), f\.filtered\)/f.Row(held(t)), func(Secret) bool { return false })/' \
    go test -count=1 ./userpassword
control "a variable that keeps an answer about a user says nothing" internal/auth/origin/origin.go \
    's/func\(\*types\.Var\) bool \{ return true \}/func(*types.Var) bool { return false }/' \
    go test -count=1 ./userpassword
control "a flag that is set for an error says nothing" internal/auth/origin/origin.go \
    's/give\(target, n\.Cond\)/_ = target/' \
    go test -count=1 ./userpassword
control "what a pointer writes is in no variable" internal/auth/origin/origin.go \
    's/give\(address\.X, target\)/_ = address/' \
    go test -count=1 ./userpassword
control "a channel gives nothing of an error" internal/auth/origin/origin.go \
    's/give\(n\.Chan, n\.Value\)/_ = n/' \
    go test -count=1 ./userpassword
control "a range gives nothing of a list" internal/auth/origin/origin.go \
    's/give\(n\.Key, n\.X\)/_ = n/' \
    go test -count=1 ./userpassword
control "a method value says nothing of a secret" internal/auth/origin/origin.go \
    's/(func answer.*?)return true/$1return false/s' \
    go test -count=1 ./userpassword
control "a token that a variable keeps from a copy says nothing" internal/auth/origin/origin.go \
    's/(func answer.*?)t = pointer\.Elem\(\)/$1_ = pointer/s' \
    go test -count=1 ./userpassword
control "a user that a literal returns is asked nothing" internal/auth/origin/origin.go \
    's/ \|\| isStruct\n/ || false \&\& isStruct\n/' \
    go test -count=1 ./userpassword
control "a user in a literal is asked nothing" internal/auth/origin/origin.go \
    's/\t\t\tplain = false\n/\t\t\t_ = plain\n/' \
    go test -count=1 ./userpassword
control "a column that is not known filters no rows" internal/auth/origin/origin.go \
    's/found \|\| value == nil \&\& strings/found || false \&\& strings/' \
    go test -count=1 ./userpassword
control "a query that a function of the program gets stays whole" internal/auth/origin/origin.go \
    's/return fn == nil \|\| !program\.Framework\(fn\.Pkg\(\)\)/return fn == nil/' \
    go test -count=1 ./userpassword
control "a query has one name" internal/auth/origin/origin.go \
    's/(fn == nil \|\| !program\.Framework\(fn\.Pkg\(\)\)\n\t\t\}\n\n\t\treturn )true/$1false/' \
    go test -count=1 ./userpassword
control "a pointer from a function literal is one of its own" internal/auth/stored/stored.go \
    's/f\.callee\(call\) == nil \&\& !f/false \&\& !f/' \
    go test -count=1 ./userpassword
control "an update by another name is of another model" internal/auth/stored/stored.go \
    's/types\.Identical\(modelOf\(f\.pass\.TypesInfo\.TypeOf\(call\.Args\[1\]\)\), modelOf\(v\.Type\(\)\)\)/f.addressed(call.Args[1]) == v/' \
    go test -count=1 ./userpassword
control "a query of a function of the program holds whole rows" internal/auth/origin/origin.go \
    's/ \&\& !f\.plainQuery\(method\.X\)/ \&\& false \&\& !f.plainQuery(method.X)/' \
    go test -count=1 ./userpassword
control "a scope of the program filters no rows" internal/auth/origin/origin.go \
    's/return !slices\.ContainsFunc\(e\.Args, f\.scopes\)/return true/' \
    go test -count=1 ./userpassword
control "a form that reads its own JSON hashes nothing" internal/auth/stored/stored.go \
    's/ \|\| f\.forms\[form\]\.unmarshals \&\& unmarshals\(t\)//' \
    go test -count=1 ./userpassword
control "a struct whose field hides a method hides no secret" internal/auth/origin/origin.go \
    's/\(user \|\| credential\.Authenticatable\(field\.Type\(\)\)\)/user/' \
    go test -count=1 ./userpassword
control "a login leaves the logged-in user as it was" internal/auth/origin/origin.go \
    's/\(f\.calls\(call, logins\) \|\| [^\n]*\) \{/f.calls(call, logins) {/' \
    go test -count=1 ./userpassword
control "every guard logs in whole users" internal/auth/origin/origin.go \
    's/return f\.Lacks\[Any\] \|\| f\.Lacks\[s\.Name\(\)\]/return false/' \
    go test -count=1 ./userpassword
control "a function that logs in anyone knows the secrets" internal/auth/login/login.go \
    's/return \[\]string\{origin\.Any\}/return nil/' \
    go test -count=1 ./userpassword
control "a test logs in the users of the program" internal/auth/login/login.go \
    's/_test\.go/_none.go/' \
    go test -count=1 ./userpassword
control --in-place "a stored password has no want" testdata/auth/password/stored/stored.go \
    's/ \/\/ want `[^\n]*//' \
    sh -c 'cd testdata && go test -count=1 -run TestAPasswordIsStoredAsItIsGiven ./oracle'
control --in-place "a sent secret has no want" testdata/auth/password/exposed/exposed.go \
    's/ \/\/ want `[^\n]*//' \
    sh -c 'cd testdata && go test -count=1 -run TestAResponseSendsTheSecretsOfAUser ./oracle'
control --in-place "a user that a guard reads whole has no want" testdata/auth/password/claims/whole/whole.go \
    's/ \/\/ want `[^\n]*//' \
    sh -c 'cd testdata && go test -count=1 -run TestAGuardLogsInAUserWithoutSecrets ./oracle'
# The types of services, the servicetype analyzer.
control "BuildServices registers what its function returns" internal/app/services/services.go \
    's/fact\.register\(types\.NewPointer\(returned\)\)/fact.register(returned)/' \
    go test -count=1 ./servicetype
control "the ServicesOf and BuildServices of any package are laravel's" internal/app/services/services.go \
    's/switch name := obj\.FullName\(\); \{/switch name := laravel + "." + obj.Name(); {/' \
    go test -count=1 ./servicetype
control "what Registrar.Services is given isn't read" internal/app/services/services.go \
    's/\t\t\tfact\.register\(pass\.TypesInfo\.TypeOf\([^\n]*\n//' \
    go test -count=1 ./servicetype
control "a method expression registers its registrar" internal/app/services/services.go \
    's/n\.Args\[len\(n\.Args\)-1\]/n.Args[0]/' \
    go test -count=1 ./servicetype
control "the services of laravel.Builder aren't read" internal/app/services/services.go \
    's/laravel\+"\.Builder"/laravel+".Builders"/' \
    go test -count=1 ./servicetype
control "any call in laravel.Options.Services is of BuildServices" internal/app/services/services.go \
    's/return fn != nil \&\& fn\.FullName/return fn != nil || fn.FullName/' \
    go test -count=1 ./servicetype
control "a function literal in laravel.Options.Services is of BuildServices" internal/app/services/services.go \
    's/if !ok \{\n\t\treturn false\n/if !ok {\n\t\treturn true\n/' \
    go test -count=1 ./servicetype
control "any other function in laravel.Options.Services registers nothing" internal/app/services/services.go \
    's/if obj\.Name\(\) == "Services" \&\& /if false \&\& obj.Name() == "Services" \&\& /' \
    go test -count=1 ./servicetype
control "BuildServices in a literal of laravel.Options may register anything" internal/app/services/services.go \
    's/known\[id\] = true/known[id] = false/' \
    go test -count=1 ./servicetype
control "BuildServices assigned to laravel.Options.Services may register anything" internal/app/services/services.go \
    's/known\[field\.Sel\] = true/known[field.Sel] = false/' \
    go test -count=1 ./servicetype
control "one call that gives several variables has a value for the services" internal/app/services/services.go \
    's/ok \&\& len\(n\.Lhs\) == len\(n\.Rhs\) \&\& /ok \&\& /' \
    go test -count=1 ./servicetype
control "the Services field of any struct is laravel.Options's" internal/app/services/services.go \
    's/ \&\& obj\.Pkg\(\)\.Path\(\) == laravel \{/ \&\& obj.Pkg() != nil {/' \
    go test -count=1 ./servicetype
control "any field of laravel.Options registers services" internal/app/services/services.go \
    's/if obj\.Name\(\) == "Services" \&\& /if /' \
    go test -count=1 ./servicetype
control "a call of Registrar.Services may register anything" internal/app/services/services.go \
    's/\t\t\tknown\[ast\.Unparen[^\n]*\n//' \
    go test -count=1 ./servicetype
control "a method value of Registrar.Services registers nothing" internal/app/services/services.go \
    's/name == registrar \|\| //' \
    go test -count=1 ./servicetype
control "an interface's Services registers nothing" internal/app/services/services.go \
    's/ \|\| mayBeRegistrars\(obj\)//' \
    go test -count=1 ./servicetype
control "the Services of any type registers services" internal/app/services/services.go \
    's/ \&\& types\.IsInterface\(signature\.Recv\(\)\.Type\(\)\)//' \
    go test -count=1 ./servicetype
control "a function named Services has a receiver" internal/app/services/services.go \
    's/signature\.Recv\(\) != nil \&\& //' \
    go test -count=1 ./servicetype
control "a Services that is given nothing registers services" internal/app/services/services.go \
    's/ \&\& signature\.Params\(\)\.Len\(\) == 1//' \
    go test -count=1 ./servicetype
control "any method of an interface registers services" internal/app/services/services.go \
    's/return fn\.Name\(\) == "Services" \&\& /return /' \
    go test -count=1 ./servicetype
control "services whose type isn't known are none" internal/app/services/services.go \
    's/if !ok \{\n\t\tf\.Unknown = true\n/if !ok {\n/' \
    go test -count=1 ./servicetype
control "the unknown services of an imported package are none" internal/app/services/services.go \
    's/f\.Unknown \|\| other\.Unknown/f.Unknown/' \
    go test -count=1 ./servicetype
control "what an imported package asks for isn't read" internal/app/services/services.go \
    's/\tf\.Asked = append\(f\.Asked, other\.Asked\.\.\.\)\n//' \
    go test -count=1 ./servicetype
control "what an imported package registers isn't read" internal/app/services/services.go \
    's/\tf\.Registered = append\(f\.Registered, other\.Registered\.\.\.\)\n\tf\.Unknown/\tf.Unknown/' \
    go test -count=1 ./servicetype
control "an application has no services of the framework's" internal/app/services/services.go \
    's/\tfact\.add\(Fact\{Registered: own\}\)\n//' \
    go test -count=1 ./servicetype
control "services that are asked for as they are held are reported" internal/app/services/services.go \
    's/ \&\& !slices\.Contains\(fact\.Asked, "\*"\+name\)//' \
    go test -count=1 ./servicetype
control "services that are also registered as asked for are reported" internal/app/services/services.go \
    's/ \&\& !slices\.Contains\(fact\.Registered, name\)//' \
    go test -count=1 ./servicetype
control "an alias is a type of its own" internal/app/services/services.go \
    's/switch t := types\.Unalias\(t\)\.\(type\)/switch t := t.(type)/' \
    go test -count=1 ./servicetype
control "byte is a type of its own" internal/app/services/services.go \
    's/types\.Typ\[t\.Kind\(\)\]\.Name\(\)/t.Name()/' \
    go test -count=1 ./servicetype
control "two functions' types of one name are one" internal/app/services/services.go \
    's/ \|\| obj\.Parent\(\) != obj\.Pkg\(\)\.Scope\(\)//' \
    go test -count=1 ./servicetype
control "services of an interface type are known" internal/app/services/services.go \
    's/if types\.IsInterface\(t\) \|\| /if /' \
    go test -count=1 ./servicetype
control "an instance of a type parameter has a name" internal/app/services/services.go \
    's/\t\t\tif !ok \{\n\t\t\t\treturn "", false\n\t\t\t\}\n/\t\t\t_ = ok\n/' \
    go test -count=1 ./servicetype
control "the instances of a generic type are one" internal/app/services/services.go \
    's/name \+= "\[" \+ text \+ "\]"/name += text[:0]/' \
    go test -count=1 ./servicetype
control --in-place "services that are found have a want" testdata/app/registered/registered.go \
    's/(return laravel\.BuildServices\(newShelf\))/$1 \/\/ want `laravel\\.ServicesOf\\[\\*registered\\.Shelf\\] panics, since newShelf returns a pointer and laravel\\.BuildServices adds another, which makes a \\*registered\\.Shelf: declare newShelf to return registered\\.Shelf, not \\*registered\\.Shelf\$`/' \
    sh -c 'cd testdata && go test -count=1 -run TestServicesOfAnotherTypeAreNotFound ./oracle'
control --in-place "services that aren't found have no want" testdata/app/registered/registered.go \
    's/(return laravel\.BuildServices\(newBooks\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestServicesOfAnotherTypeAreNotFound ./oracle'
control --in-place "a want names another type than the application holds" testdata/app/registered/registered.go \
    's/makes a \\\*\\\*registered\\\.Books/makes a \\*registered\\.Books/' \
    sh -c 'cd testdata && go test -count=1 -run TestServicesOfAnotherTypeAreNotFound ./oracle'
control --in-place "a want names another type than the one asked for" testdata/app/registered/registered.go \
    's/(ServicesOf\\\[)\\\*registered\\\.Books/$1registered\\.Books/' \
    sh -c 'cd testdata && go test -count=1 -run TestServicesOfAnotherTypeAreNotFound ./oracle'
control --in-place "a want has a fix that doesn't give the type asked for" testdata/app/registered/registered.go \
    's/to return registered\\\.Books/to return \\*registered\\.Books/' \
    sh -c 'cd testdata && go test -count=1 -run TestServicesOfAnotherTypeAreNotFound ./oracle'
control "a function that has no name is given one" internal/app/services/services.go \
    's/return "the function"/return "New"/' \
    go test -count=1 ./servicetype
control "the name of the function isn't given" internal/app/services/services.go \
    's/given\[id\] = n\.Args\[0\]/given[id] = nil/' \
    go test -count=1 ./servicetype
control "an instantiated function has no name" internal/app/services/services.go \
    's/\t\t\tgiven = index\.X\n/\t\t\tgiven = nil\n/' \
    go test -count=1 ./servicetype
control "a function with several type parameters has no name" internal/app/services/services.go \
    's/(IndexListExpr:\n\t\tgiven = )index\.X/$1nil/' \
    go test -count=1 ./servicetype
control "an element of a slice has the slice's name" internal/app/services/services.go \
    's/if info\.Types\[index\.Index\]\.IsType\(\) \{/if true {/' \
    go test -count=1 ./servicetype
control "a method of any value has a name" internal/app/services/services.go \
    's/if base, ok := given\.X\.\(\*ast\.Ident\); ok \{\n\t\t\treturn base\.Name/if true {\n\t\t\treturn types.ExprString(given.X)/' \
    go test -count=1 ./servicetype
control "the app page shows services in words the analyzer doesn't give" docs/app.md \
    's/declare New to return requests\.Services/declare New to return *requests.Services/' \
    go test -count=1 -run TestDocsExamplesReportWhatTheDocsSay ./internal/readme
control "the words of servicetype need a row in SITES.md" internal/sites/sites_test.go \
    's/"background", "registered", /"background", /' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
# The prompts of a command, the consoleprompt analyzer.
control "a prompt isn't read" internal/app/prompt/prompt.go \
    's/\t"Secret": +\{\},\n//' \
    go test -count=1 ./internal/app/prompt
control "the Ask of any type is a prompt" internal/app/prompt/prompt.go \
    's/if !ok \|\| fn\.FullName\(\) != [^\n]* \{/if !ok {/' \
    go test -count=1 ./consoleprompt
control "a menu's question comes right before its options" internal/app/prompt/prompt.go \
    's/if k\.choices \{/if k.choices \&\& false {/' \
    go test -count=1 ./consoleprompt
control "a question that isn't a constant has a text" internal/app/prompt/prompt.go \
    's/(call\.Args\[at\]\)\n\t\tif !ok) \{/$1 \&\& false {/' \
    go test -count=1 ./consoleprompt
control "one call that gives the arguments of a prompt has several" internal/app/prompt/prompt.go \
    's/if len\(call\.Args\) < first \{/if false {/' \
    go test -count=1 ./consoleprompt
control "the answer of a menu that picks several is a slice" internal/app/prompt/prompt.go \
    's/(answer\.\(\*types\.Slice\); ok) \{/$1 \&\& false {/' \
    go test -count=1 ./consoleprompt
control "a search takes a default" internal/app/prompt/prompt.go \
    's/case k\.search \&\& /case false \&\& k.search \&\& /' \
    go test -count=1 ./consoleprompt
control "each default of a search is reported" internal/app/prompt/prompt.go \
    's/if !refused \{/if !refused || true {/' \
    go test -count=1 ./consoleprompt
control "a default that a later one replaces counts" internal/app/prompt/prompt.go \
    's/!p\.replaced\(options\[i\+1:\]\)/(!p.replaced(options[i+1:]) || true)/' \
    go test -count=1 ./consoleprompt
control "an option that isn't read is no default" internal/app/prompt/prompt.go \
    's/return name == "" \|\| name == "Default"/return name == "Default"/' \
    go test -count=1 ./consoleprompt
control "any later option replaces a default" internal/app/prompt/prompt.go \
    's/return name == "" \|\| name == "Default"/return name != "-"/' \
    go test -count=1 ./consoleprompt
control "every prompt reads Defaults" internal/app/prompt/prompt.go \
    's/name == "Defaults" \&\& k\.many/name == "Defaults"/' \
    go test -count=1 ./consoleprompt
control "the Default of any package is console's" internal/app/prompt/prompt.go \
    's/ \|\| fn\.FullName\(\) != console\+fn\.Name\(\)//' \
    go test -count=1 ./consoleprompt
control "an option in a variable function is console's" internal/app/prompt/prompt.go \
    's/if fn == nil \|\| fn\.FullName\(\) != console/if fn.FullName() != console/' \
    go test -count=1 ./consoleprompt
control "a default of the answer's type is of another" internal/app/prompt/prompt.go \
    's/ \|\| types\.Identical\(t, p\.answer\)//' \
    go test -count=1 ./consoleprompt
control "an answer of an interface type is of no other" internal/app/prompt/prompt.go \
    's/types\.IsInterface\(p\.answer\) \|\| //' \
    go test -count=1 ./consoleprompt
control "a default whose text isn't known is reported" internal/app/prompt/prompt.go \
    's/if !ok \|\| types\.IsInterface/if !ok \&\& false || types.IsInterface/' \
    go test -count=1 ./consoleprompt
control "a default whose words aren't known is reported" internal/app/prompt/prompt.go \
    's/(mistyped, [^\n]*); words != "" \{/$1; words != "" || true {/' \
    go test -count=1 ./consoleprompt
control "a check of the answer's type is of another" internal/app/prompt/prompt.go \
    's/if types\.Identical\(checked, p\.answer\) \{/if false {/' \
    go test -count=1 ./consoleprompt
control "a check whose words aren't known is reported" internal/app/prompt/prompt.go \
    's/(misvalidate, [^\n]*); words != "" \{/$1; words != "" || true {/' \
    go test -count=1 ./consoleprompt
control "the analyzer's words of a prompt's default differ from the framework's" internal/app/prompt/prompt.go \
    's/, but its answers are %v/, but the answers are %v/' \
    go test -count=1 ./consoleprompt
control "the analyzer's words of a prompt's check differ from the framework's" internal/app/prompt/prompt.go \
    's/, but they'\''re %v/, but they are %v/' \
    go test -count=1 ./consoleprompt
control "the analyzer's words of a search's default differ from the framework's" internal/app/prompt/prompt.go \
    's/doesn'\''t accept a default/takes no default/' \
    go test -count=1 ./consoleprompt
control --in-place "a prompt that fails has no want" testdata/app/prompted/prompted.go \
    's/(console\.Default\(int64\(80\)\)\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control --in-place "a prompt that asks has a want" testdata/app/prompted/prompted.go \
    's/(console\.Default\(Env\("production"\)\)\))/$1 \/\/ want `the default production of the prompt "Where\\?" is a string, but its answers are prompted\\.Env`/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control "the app page shows a prompt in words the analyzer doesn't give" docs/app.md \
    's/is a int, but its answers are string/is an int, but its answers are string/' \
    go test -count=1 -run TestDocsExamplesReportWhatTheDocsSay ./internal/readme
# The optional methods of a command and the options that its Flags method binds, the
# consolecommand analyzer.
control "a command's method gives another type than the framework asks for" internal/app/command/command.go \
    's/"\(\) \[\]os\.Signal"/"() os.Signal"/' \
    go test -count=1 -run TestMethodsAreTheFrameworks ./internal/app/command
control "a report shows another signature than the framework asks for" internal/app/command/command.go \
    's/"Isolation\(args \[\]string\) console/"Isolation() console/' \
    go test -count=1 -run TestMethodsAreTheFrameworks ./internal/app/command
control "a command needs no description" internal/app/command/command.go \
    's/\t"Description": [^\n]*\n//' \
    go test -count=1 -run TestMethodsAreTheFrameworks ./internal/app/command
control "a type without a Run method is a command" internal/app/command/command.go \
    's/(!= signature \{\n\t\t\t)return false/$1continue/' \
    go test -count=1 ./consolecommand
control "a Flags that takes and gives nothing has a purpose of its own" internal/app/command/command.go \
    's/isEmpty\(sig\) \|\| names\(sig\.Params/names(sig.Params/' \
    go test -count=1 ./consolecommand
control "a Flags that takes a flag set has a purpose of its own" internal/app/command/command.go \
    's/names\(sig\.Params\(\), "flag\.FlagSet"\) \|\| //' \
    go test -count=1 ./consolecommand
control "a Flags that gives a flag set has a purpose of its own" internal/app/command/command.go \
    's/ \|\| names\(sig\.Results\(\), "flag\.FlagSet"\)//' \
    go test -count=1 ./consolecommand
control "an Arguments that gives one argument has a purpose of its own" internal/app/command/command.go \
    's/names\(sig\.Results\(\), "go\.laravel\.com\.Argument"\) \|\| //' \
    go test -count=1 ./consolecommand
control "an Arguments that takes a query is meant for the framework" internal/app/command/command.go \
    's/\|\| sig\.Params\(\)\.Len\(\) == 0 && names/|| names/' \
    go test -count=1 ./consolecommand
control "an Isolation of any type is meant for the framework" internal/app/command/command.go \
    's/return names\(sig\.Results\(\), "go\.laravel\.com\/console\.Isolation"\)/return true/' \
    go test -count=1 ./consolecommand
control "a Signals of any type is meant for the framework" internal/app/command/command.go \
    's/return names\(sig\.Results\(\), "os\.Signal", "syscall\.Signal"\)/return true/' \
    go test -count=1 ./consolecommand
control "a Signals that gives those of syscall has a purpose of its own" internal/app/command/command.go \
    's/"os\.Signal", "syscall\.Signal"/"os.Signal"/' \
    go test -count=1 ./consolecommand
control "an Aliases that takes a language is meant for the framework" internal/app/command/command.go \
    's/return sig\.Params\(\)\.Len\(\) == 0 && names/return names/' \
    go test -count=1 ./consolecommand
control "a LongRunning that takes and gives nothing has a purpose of its own" internal/app/command/command.go \
    's/return isEmpty\(sig\) \|\| names\(sig\.Results/return names(sig.Results/' \
    go test -count=1 ./consolecommand
control "a LongRunning that gives a duration is meant for the framework" internal/app/command/command.go \
    's/return isEmpty\(sig\) \|\| names\(sig\.Results\(\), "bool"\)/return true/' \
    go test -count=1 ./consolecommand
control "a pointer to a flag set is another type" internal/app/command/command.go \
    's/"\*\[\]"\)/"[]")/' \
    go test -count=1 ./consolecommand
control "a list of arguments is another type" internal/app/command/command.go \
    's/"\*\[\]"\)/"*")/' \
    go test -count=1 ./consolecommand
control "a command's method of another purpose is meant for the framework" internal/app/command/command.go \
    's/if m\.mistaken\(fn\.Signature\(\)\) && /if /' \
    go test -count=1 ./consolecommand
control "a command's method that the package calls itself is reported" internal/app/command/command.go \
    's/ && !jobtype\.Called\(c\.Pass, fn\.Origin\(\)\)//' \
    go test -count=1 ./consolecommand
control "a method that the package calls through an interface is reported" internal/queue/jobtype/jobtype.go \
    's/ \|\| stands\(used, method\)//' \
    go test -count=1 ./consolecommand
control "an interface's method of another signature stands for a method" internal/queue/jobtype/jobtype.go \
    's/ && types\.Identical\(fn\.Signature\(\), method\.Signature\(\)\)//' \
    go test -count=1 ./consolecommand
control "a method of another type stands for a method" internal/queue/jobtype/jobtype.go \
    's/types\.IsInterface\(recv\.Type\(\)\) && fn/fn/' \
    go test -count=1 ./consolecommand
control "a method takes any number of values as it takes a slice" internal/queue/jobtype/jobtype.go \
    's/if sig\.Variadic\(\) \{/if false {/' \
    go test -count=1 ./consolecommand
control "another name of a command is another command" internal/app/command/command.go \
    's/!declared\.IsAlias\(\) && //' \
    go test -count=1 ./consolecommand
control "the receiver to change is the command that embeds it" internal/app/command/command.go \
    's/jobtype\.Text\(fn\.Origin\(\)\.Signature\(\)\.Recv\(\)\.Type\(\)\)/name/' \
    go test -count=1 ./consolecommand
control "a method of another package is read" internal/app/command/command.go \
    's/ \|\| fn\.Pkg\(\) != c\.Pkg//' \
    go test -count=1 ./consolecommand
control "a test's command names a report outside the tests" internal/app/command/command.go \
    's/ \|\| c\.inTest\(declared\) && !c\.inTest\(fn\)//' \
    go test -count=1 ./consolecommand
control "a test's command has no report" internal/app/command/command.go \
    's/c\.inTest\(declared\) && !c\.inTest\(fn\)/c.inTest(declared)/' \
    go test -count=1 ./consolecommand
control "a generic command is named with its constraints" internal/queue/jobtype/jobtype.go \
    's/named\.TypeParams\(\)\.Len\(\) > 0/named.TypeParams().Len() > 9/' \
    go test -count=1 ./consolecommand
control "a value's method that asks for nothing is reported" internal/app/command/command.go \
    's/m\.signature != "\(\) bool" \|\| c\.asks\([^\n]* \{/true {/' \
    go test -count=1 ./consolecommand
control "a method that two commands embed is reported twice" internal/app/command/command.go \
    's/if !c\.reported\[at\.Pos\(\)\] \{/if true {/' \
    go test -count=1 ./consolecommand
control "a command that isn't long-running may ask for ticks" internal/app/command/command.go \
    's/if jobtype\.Method\(t, longRunning\) == nil && c/if false \&\& c/' \
    go test -count=1 ./consolecommand
control "a long-running command can't ask for ticks" internal/app/command/command.go \
    's/if jobtype\.Method\(t, longRunning\) == nil && c/if c/' \
    go test -count=1 ./consolecommand
control "a command that asks for no ticks is reported" internal/app/command/command.go \
    's/ && c\.asks\(fn\)//' \
    go test -count=1 ./consolecommand
control "a command that computes whether it asks for ticks asks for none" internal/app/command/command.go \
    's/value == nil \|\| value\.ExactString/value != nil \&\& value.ExactString/' \
    go test -count=1 ./consolecommand
control "a method of an interface has a declaration" internal/app/command/command.go \
    's/_, ok = decl\.Node\(\)\.\(\*ast\.FuncDecl\)/_, ok = decl.Node().(ast.Node)/' \
    go test -count=1 ./consolecommand
control "a command's method with a pointer receiver has any signature" internal/app/command/command.go \
    's/(jobtype\.PointerSignature\(t, m\.name\)) != m\.signature/$1 == ""/' \
    go test -count=1 ./consolecommand
control "an ignored method is reported at each list of its command" internal/app/command/command.go \
    's/if read\.Set\(t, true\) != nil \{/if read.Set(t, true) != nil \&\& false {/' \
    go test -count=1 ./consolecommand
control "a list of anything lists commands" internal/app/command/command.go \
    's/ != "\[\]go\.laravel\.com\.Command" \{/ == "" {/' \
    go test -count=1 ./consolecommand
control "the Commands of any type registers commands" internal/app/command/command.go \
    's/fn == nil \|\| fn\.FullName\(\) != "\(\*go\.laravel\.com\.Registrar\)\.Commands"/fn == nil/' \
    go test -count=1 ./consolecommand
control "a call of a variable registers commands" internal/app/command/command.go \
    's/if (fn := typeutil[^\n]*; )fn == nil \|\| fn/if $1fn/' \
    go test -count=1 ./consolecommand
control "a function literal that reads the copy isn't seen" internal/app/binding/binding.go \
    's/if m\.usedIn\(cur\) \{/if m.usedIn(cur) \&\& false {/' \
    go test -count=1 ./consolecommand
control "a flag set that is kept isn't seen" internal/app/binding/binding.go \
    's/return !ok \|\| slices/return ok \&\& slices/' \
    go test -count=1 ./consolecommand
control "a flag that is looked up isn't seen" internal/app/binding/binding.go \
    's/"Lookup", "Visit"/"Visit"/' \
    go test -count=1 ./consolecommand
control "a report on a lost option is at the last" internal/app/binding/binding.go \
    's/if lost == nil \{/if true {/' \
    go test -count=1 ./consolecommand
control "a copy whose address is kept is lost" internal/app/binding/binding.go \
    's/case !m\.isRead\(field\):/case !m.isRead(field) \&\& false:/' \
    go test -count=1 ./consolecommand
control "an option behind a pointer is lost" internal/app/binding/binding.go \
    's/(if m\.info\.Selections\[sel\]\.Indirect\(\)) \{/$1 \&\& false {/' \
    go test -count=1 ./consolecommand
control "a default is bound to its option" internal/app/binding/binding.go \
    's/return ok && unary\.Op == token\.AND/return ok \&\& unary.Op != token.ARROW/' \
    go test -count=1 ./consolecommand
control "an option of another flag set is the command's" internal/app/binding/binding.go \
    's/ && m\.info\.Uses\[set\] == m\.flags/ \&\& m.info.Uses[set] != nil/' \
    go test -count=1 ./consolecommand
control "a value of the application's own keeps no address" internal/app/binding/binding.go \
    's/ && !types\.IsInterface\([^\n]*//' \
    go test -count=1 ./consolecommand
control "a field whose address is kept is lost" internal/app/binding/binding.go \
    's/if isAddress\(cur\.Parent\(\)\) \{/if false {/' \
    go test -count=1 ./consolecommand
control "a default keeps the copy" internal/app/binding/binding.go \
    's/case \*types\.Basic, \*types\.Pointer:/case *types.Pointer:/' \
    go test -count=1 ./consolecommand
control "a field that is a pointer keeps the copy" internal/app/binding/binding.go \
    's/case \*types\.Basic, \*types\.Pointer:/case *types.Basic:/' \
    go test -count=1 ./consolecommand
control "a copy whose method is called is lost" internal/app/binding/binding.go \
    's/(return true\n\t\}\n\n\treturn) false\n\}\n$/$1 true\n}\n/' \
    go test -count=1 ./consolecommand
control --in-place "a command's method that is never called has no want" testdata/app/ignored/ignored.go \
    's/(func \(\*Wrong\) Arguments\(\) \[\]string \{) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAnOptionalMethodOfACommandIsNeverCalled ./oracle'
control --in-place "a command's method that is called has a want" testdata/app/ignored/ignored.go \
    's/(func \(\*Pointed\) Aliases\(\) \[\]string \{)/$1 \/\/ want `the Aliases method of ignored\\.Kept, x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestAnOptionalMethodOfACommandIsNeverCalled ./oracle'
control --in-place "an option that is lost has no want" testdata/app/copied/copied.go \
    's/(flags\.IntVar\(&d\.opts\.days, "days", 30, ""\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAnOptionOfACopyIsLost ./oracle'
control --in-place "an option that Run sees has a want" testdata/app/copied/copied.go \
    's/(func \(r \*Right\) Flags[^\n]*)/$1 \/\/ want `the Flags method of copied\\.Right x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestAnOptionOfACopyIsLost ./oracle'
control "the app page shows a command's method in words the analyzer doesn't give" docs/app.md \
    's/so the command accepts no arguments/so the command takes no arguments/' \
    go test -count=1 -run TestDocsExamplesReportWhatTheDocsSay ./internal/readme
control "the words of consolecommand need a row in SITES.md" internal/sites/sites_test.go \
    's/"ignored", "copied", //' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
control "the site list leaves out the console package" internal/sites/sites_test.go \
    's/"slack", "console", /"slack", /' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
# A Many that isn't on the last argument of a command.
control "Many on the last argument is reported" internal/app/command/command.go \
    's/i < len\(list\.Elts\)-1/i < len(list.Elts)/' \
    go test -count=1 ./consolecommand
control "a list with indexes is read in order" internal/app/command/command.go \
    's/ \|\| slices\.ContainsFunc\(list\.Elts, isIndexed\)//' \
    go test -count=1 ./consolecommand
control "a Many that is false is one" internal/app/command/command.go \
    's/field == \"Many\" \&\& constant\.BoolVal\(given\)/field == \"Many\"/' \
    go test -count=1 ./consolecommand
control "the arguments of a command in a test are reported" internal/app/command/command.go \
    's/ \|\| c\.inTest\(fn\)//' \
    go test -count=1 ./consolecommand
# The keys and values of a log and a trace, the keyvalue analyzer.
control "a key without a value has one" internal/app/pair/pair.go \
    's/return args\[i\], "no value/return nil, "no value/' \
    go test -count=1 ./keyvalue
control "an attribute is no key with its value" internal/app/pair/pair.go \
    's/slogAttr, otelAttr/slogAttr/' \
    go test -count=1 ./keyvalue
control "log.With takes an attribute of OpenTelemetry" internal/app/pair/pair.go \
    's/1, \[\]string\{slogAttr\}/1, []string{slogAttr, otelAttr}/' \
    go test -count=1 ./keyvalue
control --in-place "a wrong pair has no want" testdata/app/paired/paired.go \
    's/("tenant"\) \}, "tenant"\},\s*)\/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAWrongPairHasNoKey ./oracle'
control --in-place "a fix leaves a !BADKEY" testdata/app/paired/paired.go \
    's/log\.With\(ctx, "tenant", Acme\.Slug\) \}, nil/log.With(ctx, "tenant") }, nil/' \
    sh -c 'cd testdata && go test -count=1 -run TestAWrongPairHasNoKey ./oracle'
control "the framework's reading of pairs has changed" internal/app/pair/pair_test.go \
    's/if i\+1 == len\(args\)/if i == len(args)/' \
    go test -count=1 -run TestWalksAreTheFrameworks ./internal/app/pair
control "a key without a value is converted" internal/app/pair/pair.go \
    's/len\(after\) == 0 \|\| (info[^\n]*)\{\n\t\treturn false/len(after) == 0 {\n\t\treturn true\n\t}\n\tif $1\{\n\t\treturn false/' \
    go test -count=1 ./keyvalue
control "a text after a key is its value" internal/app/pair/pair.go \
    's/len\(after\) == 0 \|\| info[^\n]* \{/len(after) == 0 || constant.String == constant.Unknown {/' \
    go test -count=1 ./keyvalue
control "an attribute after a key is its value" internal/app/pair/pair.go \
    's/(case slogAttr, otelAttr, otelKey:\n\t\t)return false/$1/' \
    go test -count=1 ./keyvalue
control "a slice after a key is its value" internal/app/pair/pair.go \
    's/_, ok := t\.Underlying\(\)\.\(\*types\.Slice\); ok \|\| mayBeKey\(t\)/mayBeKey(t)/' \
    go test -count=1 ./keyvalue
control "an any after a key is its value" internal/app/pair/pair.go \
    's/ok \|\| mayBeKey\(t\)/ok/' \
    go test -count=1 ./keyvalue
control "a key is converted before a wrong pair" internal/app/pair/pair.go \
    's/return arg == nil/return arg == nil || true/' \
    go test -count=1 ./keyvalue
control "a list written in the call is spread" internal/app/pair/pair.go \
    's/ && !isLiteral\(args\[i\]\)//' \
    go test -count=1 ./keyvalue
control "a slice beside others is spread" internal/app/pair/pair.go \
    's/case len\(args\) == 1 && isAnys/case isAnys/' \
    go test -count=1 ./keyvalue
control "any slice can be spread" internal/app/pair/pair.go \
    's/ && isAnys\(t\)//' \
    go test -count=1 ./keyvalue
control "a function that takes pairs isn't read" internal/app/pair/pair.go \
    's/\n\t"go\.laravel\.com\/tracing\.Start":[^\n]*//' \
    go test -count=1 -run TestTakersAreTheFrameworks ./internal/app/pair
control "an argument in an interface is no key" internal/app/pair/pair.go \
    's/\t\tcase mayBeKey\(t\):\n\t\t\treturn nil, ""\n//' \
    go test -count=1 ./keyvalue
control "an error may hold a key" internal/app/pair/pair.go \
    's/(default:\n\t\t\t)return false/$1return true/' \
    go test -count=1 ./keyvalue
control "a slice that is spread is an argument" internal/app/pair/pair.go \
    's/ \|\| call\.Ellipsis\.IsValid\(\)//' \
    go test -count=1 ./keyvalue
control "one call that gives a trace's arguments has pairs" internal/app/pair/pair.go \
    's/ \|\| len\(call\.Args\) <= to\.skip//' \
    go test -count=1 ./keyvalue
control "a With in a variable has a callee" internal/app/pair/pair.go \
    's/fn == nil \|\| //' \
    go test -count=1 ./keyvalue
control "the With of any type takes pairs" internal/app/pair/pair.go \
    's/takers\[fn\.FullName\(\)\]/takers["go.laravel.com\/log." + fn.Name()]/' \
    go test -count=1 ./keyvalue
control "a nil has a type" internal/app/pair/pair.go \
    's/t == types\.Typ\[types\.UntypedNil\]/false/' \
    go test -count=1 ./keyvalue
control "the app page shows a wrong pair in words the analyzer doesn't give" docs/app.md \
    's/since no value follows it/since it has no value/' \
    go test -count=1 -run TestDocsExamplesReportWhatTheDocsSay ./internal/readme
control "a middleware on the routes page takes a handler as next" docs/routes.md \
    's/(func share\(r \*web\.Request, next )web\.Next/$1web.Handler/' \
    go test -count=1 -run TestDocsExamplesReportWhatTheDocsSay ./internal/readme
control "the words of keyvalue need a row in SITES.md" internal/sites/sites_test.go \
    's/"bound", "paired", /"bound", /' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
# Values that nothing shares, writes to what every request shares, and tags that are
# printed: the oncevalue, sharedwrite, and consolemarkup analyzers.
control "a test's memo is thrown away" internal/app/once/once.go \
    's/ \|\| strings\.HasSuffix\(pass[^\n]*"_test\.go"\)/ || strings.HasSuffix("", "_")/' \
    go test -count=1 ./oncevalue
control "any function that a call returns is a memo" internal/app/once/once.go \
    's/name := makers\[fn\.FullName\(\)\]; name != ""/name := makers["go.laravel.com.Once"]; fn != nil/' \
    go test -count=1 ./oncevalue
control "a function held in a field is a memo's maker" internal/app/once/once.go \
    's/if fn == nil \{\n\t+return\n\t+\}\n//' \
    go test -count=1 ./oncevalue
control "OnceFor makes no memo" internal/app/once/once.go \
    's/\t"go\.laravel\.com\.OnceFor": "OnceFor",\n//' \
    go test -count=1 ./oncevalue
control "a write before the application starts is a request's" internal/app/shared/shared.go \
    's/!serving\(pass\.TypesInfo, stack\) \|\| //' \
    go test -count=1 ./sharedwrite
control "a test's write is a request's" internal/app/shared/shared.go \
    's/ \|\| strings\.HasSuffix\(pass[^\n]*"_test\.go"\)/ || strings.HasSuffix("", "_")/' \
    go test -count=1 ./sharedwrite
control "a function literal serves no request" internal/app/shared/shared.go \
    's/case \*ast\.FuncLit:\n\t+t = info\.TypeOf\(f\)\n//' \
    go test -count=1 ./sharedwrite
control "a request of net/http is web's" internal/app/shared/shared.go \
    's/ && named\.Obj\(\)\.Pkg\(\)\.Path\(\) == "go\.laravel\.com\/web"//' \
    go test -count=1 ./sharedwrite
control "a request under an alias is none" internal/app/shared/shared.go \
    's/types\.Unalias\(p\.Elem\(\)\)\.\(/p.Elem().(/' \
    go test -count=1 ./sharedwrite
control "a counter of the Config is its own" internal/app/shared/shared.go \
    's/write\(pass, stack, n\.X\)/_ = n/' \
    go test -count=1 ./sharedwrite
control "an element of the Config is a copy" internal/app/shared/shared.go \
    's/case \*ast\.IndexExpr:\n\t+e = x\.X\n//' \
    go test -count=1 ./sharedwrite
control "a Config behind a pointer is a copy" internal/app/shared/shared.go \
    's/case \*ast\.StarExpr:\n\t+e = x\.X\n//' \
    go test -count=1 ./sharedwrite
control "the application's Config is a request's own" internal/app/shared/shared.go \
    's/case appConfig:/case "":/' \
    go test -count=1 ./sharedwrite
control "the context's Config is a request's own" internal/app/shared/shared.go \
    's/case configFrom:/case "":/' \
    go test -count=1 ./sharedwrite
control "a call through a variable has a name" internal/app/shared/shared.go \
    's/if fn == nil \{\n\t+return ""\n\t+\}\n//' \
    go test -count=1 ./sharedwrite
control "Before of a flag writes nothing" internal/app/shared/shared.go \
    's/if name != before && name != guests \{\n\t+return\n/if name != guests {\n\t\treturn\n/' \
    go test -count=1 ./sharedwrite
control "ForGuests of a flag writes nothing" internal/app/shared/shared.go \
    's/if name != before && name != guests \{\n\t+return\n/if name != before {\n\t\treturn\n/' \
    go test -count=1 ./sharedwrite
control "a local flag is shared" internal/app/shared/shared.go \
    's/ \|\| v\.Parent\(\) != v\.Pkg\(\)\.Scope\(\)//' \
    go test -count=1 ./sharedwrite
control "an alias of a flag's type is a variable" internal/app/shared/shared.go \
    's/v == nil \|\| v\.Parent/v.Parent/' \
    go test -count=1 ./sharedwrite
control "any call that gives a flag gives a shared one" internal/app/shared/shared.go \
    's/if name := nameOf\(info, x\); name != before && name != guests \{\n\t+return nil\n\t+\}\n//' \
    go test -count=1 ./sharedwrite
control "a handler's own application is every request's" internal/app/shared/shared.go \
    's/(case appConfig:\n[^\n]*\n\t+)return lasts\([^\n]*/${1}return true/' \
    go test -count=1 ./sharedwrite
control "a parameter that changes is what was given" internal/app/shared/shared.go \
    's/return !variable\.Changed\(info, n, v\)/return !variable.Changed(info, n, v) || true/' \
    go test -count=1 ./sharedwrite
control "the parameters around a handler are its own" internal/app/shared/shared.go \
    's/\(outermost \|\| serves/(outermost \&\& false || serves/' \
    go test -count=1 ./sharedwrite
control "a request of a handler that a function gives is another" internal/app/shared/shared.go \
    's/ \|\| serves\(info, n\)\) && /) \&\& /' \
    go test -count=1 ./sharedwrite
control "a parameter of any function is what a request shares" internal/app/shared/shared.go \
    's/\(outermost \|\| serves\(info, n\)\)/(outermost || true)/' \
    go test -count=1 ./sharedwrite
control "a field holds an application of its own" internal/app/shared/shared.go \
    's/if info\.Selections\[x\] != nil \{/if false {/' \
    go test -count=1 ./sharedwrite
control "a package variable holds an application of its own" internal/app/shared/shared.go \
    's/if v\.Parent\(\) == v\.Pkg\(\)\.Scope\(\) \{/if false {/' \
    go test -count=1 ./sharedwrite
control "a type is a variable that lasts" internal/app/shared/shared.go \
    's/if v == nil \{\n\t+return false\n\t+\}\n//' \
    go test -count=1 ./sharedwrite
control "the context of a request is another's" internal/app/shared/shared.go \
    's/sel\.Sel\.Name == "Context"/false/' \
    go test -count=1 ./sharedwrite
control "any method of what lasts gives the request's context" internal/app/shared/shared.go \
    's/ && sel\.Sel\.Name == "Context"//' \
    go test -count=1 ./sharedwrite
control "a context that is made of an argument is the request's" internal/app/shared/shared.go \
    's/ok && len\(c\.Args\) == 0/ok/' \
    go test -count=1 ./sharedwrite
control "a method of the cache isn't read" internal/app/shared/shared.go \
    's/\t"\(\*" \+ cachedPackage \+ "\.Cache\)\.Remember": true,\n//' \
    go test -count=1 ./sharedwrite
control "a cache that the application made is one for all" internal/app/shared/shared.go \
    's/default:\n\t\t\treturn false\n\t\t\}/default:\n\t\t\treturn true\n\t\t}/' \
    go test -count=1 ./sharedwrite
control "a value that lasts no time is stored" internal/app/shared/shared.go \
    's/constant\.Sign\(ttl\) <= 0/constant.Sign(ttl) < 0/' \
    go test -count=1 ./sharedwrite
control "a check of who is signed in is the user" internal/app/shared/shared.go \
    's/return !r\.asksForAnyone\(n\)/return true/' \
    go test -count=1 ./sharedwrite
control "a call after a guard has a key for all" internal/app/shared/shared.go \
    's/reads\.guarded\(cachedOutermost\(stack\), call\.Pos\(\)\)/false/' \
    go test -count=1 ./sharedwrite
control "a call for some visitors has a key for all" internal/app/shared/shared.go \
    's/cachedConditional\(stack\) \|\|/cachedConditional(stack) \&\& false ||/' \
    go test -count=1 ./sharedwrite
control "a value that a variable holds is nobody's" internal/app/shared/shared.go \
    's/read = r\.tainted\[r\.info\.Uses\[n\]\]/read = ""/' \
    go test -count=1 ./sharedwrite
control "the session is nobody's" internal/app/shared/shared.go \
    's/name == cachedRequest\+"Session":/name == cachedRequest+"Sessionz":/' \
    go test -count=1 ./sharedwrite
control "what a function inside returns is the value" internal/app/shared/shared.go \
    's/(ast\.Inspect\(fill\.Body, func\(n ast\.Node\) bool \{\n\t\tif _, ok := n\.\(\*ast\.FuncLit\); ok \{\n\t\t\treturn )false/$1true/' \
    go test -count=1 ./sharedwrite
control "a value that names its maker is the maker's" internal/app/shared/shared.go \
    's/return !r\.namesMaker\(n\)/return true/' \
    go test -count=1 ./sharedwrite
control "what a function makes of a user names the maker" internal/app/shared/shared.go \
    's/\} else if !r\.isUser\(element\) \{/} else if false {/' \
    go test -count=1 ./sharedwrite
control "a variable holds the user itself" internal/app/shared/shared.go \
    's/return r\.computed\[r\.info\.Uses\[n\]\]/return false/' \
    go test -count=1 ./sharedwrite
control "a value of the user alone names the maker" internal/app/shared/shared.go \
    's/shared := false/shared := true/' \
    go test -count=1 ./sharedwrite
control "a variable that gets the user later holds it" internal/app/shared/shared.go \
    's/n != nil && n\.Pos\(\) > end/false/' \
    go test -count=1 ./sharedwrite
control "a length says who the user is" internal/app/shared/shared.go \
    's/types\.Universe\.Lookup\("len"\)/types.Universe.Lookup("cap")/' \
    go test -count=1 ./sharedwrite
control "Markup has a style called info" internal/app/markup/markup.go \
    's/\t"info": +"<fg=green>",\n//' \
    go test -count=1 ./consolemarkup
control "a style's own closing tag closes nothing" internal/app/markup/markup.go \
    's/if t\.name == "\/"\+o\.name \{/if false {/' \
    go test -count=1 ./consolemarkup
control "an empty closing tag closes no style" internal/app/markup/markup.go \
    's/closed\(open\[len\(open\)-1\], t\.at\)\n//' \
    go test -count=1 ./consolemarkup
control "an escaped tag is read" internal/app/markup/markup.go \
    's/i\+\+\n\n\t+continue/continue/' \
    go test -count=1 ./consolemarkup
control "a tag without an end is read" internal/app/markup/markup.go \
    's/if end < 0 \{\n\t+break\n\t+\}\n//' \
    go test -count=1 ./consolemarkup
control "a tag inside a tag is read" internal/app/markup/markup.go \
    's/\t\ti \+= end\n//' \
    go test -count=1 ./consolemarkup
control "any tag is meant as a style" internal/app/markup/markup.go \
    's/!slices\.ContainsFunc\(attributes, isStyle\) \|\| //' \
    go test -count=1 ./consolemarkup
control "Markup takes no tag" internal/app/markup/markup.go \
    's/ \|\| taken\(attributes\)//' \
    go test -count=1 ./consolemarkup
control "a key may be given twice" internal/app/markup/markup.go \
    's/seen\[key\] \|\| !known/!known/' \
    go test -count=1 ./consolemarkup
control "the attribute that is named is one that Markup knows" internal/app/markup/markup.go \
    's/return !known\(a\)/return known(a)/' \
    go test -count=1 ./consolemarkup
control "bg and options are no keys" internal/app/markup/markup.go \
    's/key == "fg" \|\| key == "bg" \|\| key == "options"\)/key == "fg")/' \
    go test -count=1 ./consolemarkup
control "any color is one" internal/app/markup/markup.go \
    's/return isColor\(value\)/return true/' \
    go test -count=1 ./consolemarkup
control "any option is one" internal/app/markup/markup.go \
    's/if !slices\.Contains\(options, option\) \{/if option == "" {/' \
    go test -count=1 ./consolemarkup
control "an ANSI color is none" internal/app/markup/markup.go \
    's/if slices\.Contains\(ansiNames, value\) \{/if false {/' \
    go test -count=1 ./consolemarkup
control "a short hex color is none" internal/app/markup/markup.go \
    's/if len\(hex\) == 3 \{/if false {/' \
    go test -count=1 ./consolemarkup
control "a hex color of any length is one" internal/app/markup/markup.go \
    's/len\(hex\) == 6 && err == nil/err == nil/' \
    go test -count=1 ./consolemarkup
control "a hex color may hold any letter" internal/app/markup/markup.go \
    's/len\(hex\) == 6 && err == nil/len(hex) == 6 \&\& (err == nil || true)/' \
    go test -count=1 ./consolemarkup
control "any family is in the palette" internal/app/markup/markup.go \
    's/slices\.Contains\(families, family\)/(slices.Contains(families, family) || true)/' \
    go test -count=1 ./consolemarkup
control "any shade is in the palette" internal/app/markup/markup.go \
    's/slices\.Contains\(shades, shade\)/(slices.Contains(shades, shade) || true)/' \
    go test -count=1 ./consolemarkup
control "a color without a dash has a shade" internal/app/markup/markup.go \
    's/if at < 0 \{/if false {/' \
    go test -count=1 ./consolemarkup
control "Line reads markup" internal/app/markup/markup.go \
    's/fn == nil \|\| fn\.FullName\(\) != markup/fn == nil/' \
    go test -count=1 ./consolemarkup
control "a </> closes the first tag" internal/app/markup/markup.go \
    's/closed\(open\[len\(open\)-1\], t\.at\)/closed(open[0], t.at)/' \
    go test -count=1 ./consolemarkup
control "a tag that is closed stays open" internal/app/markup/markup.go \
    's/\t+open = open\[:len\(open\)-1\]\n//' \
    go test -count=1 ./consolemarkup
control "a </> alone closes a tag" internal/app/markup/markup.go \
    's/if len\(open\) > 0 \{/if true {/' \
    go test -count=1 ./consolemarkup
control "a closing tag of another name opens nothing" internal/app/markup/markup.go \
    's/\t\topen = append\(open, t\)/\t\tif !strings.HasPrefix(t.name, "\/") {\n\t\t\topen = append(open, t)\n\t\t}/' \
    go test -count=1 ./consolemarkup
control "any closing tag is a tag's own" internal/app/markup/markup.go \
    's/if t\.name == "\/"\+o\.name \{/if strings.HasPrefix(t.name, "\/") {/' \
    go test -count=1 ./consolemarkup
control "the last tag is reported" internal/app/markup/markup.go \
    's/t\.at < first/(t.at < first || true)/' \
    go test -count=1 ./consolemarkup
control "a tag that Markup knows takes a report back" internal/app/markup/markup.go \
    's/w != "" && t\.at < first/t.at < first/' \
    go test -count=1 ./consolemarkup
control "a color for the reader to choose is a mistake" internal/app/markup/markup.go \
    's/ \|\| slices\.ContainsFunc\(attributes, isPlaceholder\)//' \
    go test -count=1 ./consolemarkup
control "a word without a value is one to choose" internal/app/markup/markup.go \
    's/return ok && !strings/return (ok || true) \&\& !strings/' \
    go test -count=1 ./consolemarkup
control "tags around no words are meant as styles" internal/app/markup/markup.go \
    's/ && strings\.ContainsFunc\(text\[t\.end:end\], isWord\)//' \
    go test -count=1 ./consolemarkup
control "a digit between tags is no word" internal/app/markup/markup.go \
    's/ \|\| unicode\.IsDigit\(r\)//' \
    go test -count=1 ./consolemarkup
control "the framework's options differ from the analyzer's" internal/app/markup/markup.go \
    's/"blink", "reverse"/"reverse"/' \
    go test -count=1 ./internal/app/markup
# The middleware beside a default one, the middlewarestack analyzer.
control "OriginOnly loosens a CSRF check" internal/app/stack/stack.go \
    's/"Except", "AllowSameSite"\}/"Except", "AllowSameSite", "OriginOnly"}/' \
    go test -count=1 ./middlewarestack
control "a default middleware that is removed still runs" internal/app/stack/stack.go \
    's/ \|\| slices\.Contains\(own\.Types, first\.kind\)//' \
    go test -count=1 ./middlewarestack
control "a function that gets m keeps the defaults" internal/app/stack/stack.go \
    's/\|\| used\[n\]\)/|| used[n] || true)/' \
    go test -count=1 ./middlewarestack
control "an empty Except loosens" internal/app/stack/stack.go \
    's/return !ok \|\| len\(lit\.Elts\) > 0/return !ok || len(lit.Elts) >= 0/' \
    go test -count=1 ./middlewarestack
control "another package removes no middleware" internal/app/stack/stack.go \
    's/case slices\.Contains\(others, l\.Kind\), /case /' \
    go test -count=1 ./internal/app/stack
control "a package's fact leaves out what its imports do" internal/app/stack/stack.go \
    's/pass\.ExportPackageFact\(fact\)/pass.ExportPackageFact(\&Fact{[]Package{packages[pass.Pkg.Path()]}})/' \
    go test -count=1 ./internal/app/stack
control "a program may read the function of its options" internal/app/stack/stack.go \
    's/if p\.Read \|\| /if /' \
    go test -count=1 ./internal/app/stack
control "a program may set a stack" internal/app/stack/stack.go \
    's/if p\.Read \|\| p\.Others\.All \{/if p.Read {/' \
    go test -count=1 ./internal/app/stack
control "an option that is assigned replaces no other" internal/app/stack/stack.go \
    's/if assigned \&\& given > 1 \{/if false {/' \
    go test -count=1 ./internal/app/stack
control "a function that another calls runs first" internal/app/stack/stack.go \
    's/, slices\.Contains\(calls, l\.Func\):/:/' \
    go test -count=1 ./internal/app/stack
control "each of two middleware of a type has a fix of its own" internal/app/stack/stack.go \
    's/seen\[first\.kind\] = true/seen[first.kind] = false/' \
    go test -count=1 ./middlewarestack
control "one Replace stands for two under different conditions" internal/app/stack/stack.go \
    's/ \&\& other\.in == first\.in//' \
    go test -count=1 ./middlewarestack
control "one Replace stands for a stricter middleware" internal/app/stack/stack.go \
    's/other\.settings != nil \&\& //' \
    go test -count=1 ./middlewarestack
control "one Replace stands for two stacks" internal/app/stack/stack.go \
    's/other\.stack == first\.stack \&\& //' \
    go test -count=1 ./middlewarestack
control "a middleware of another module is the user's" internal/app/stack/stack.go \
    's/case hint\.Ours\(/case true || hint.Ours(/' \
    go test -count=1 ./internal/app/stack
control "a stack in a variable is no application's" internal/app/removed/removed.go \
    's/(!= "Middleware" \{\n\t\treturn )fn\.Name\(\), "", sel\.X/$1"", "", nil/' \
    go test -count=1 ./internal/app/stack
control "the API group checks CSRF tokens" internal/app/stack/stack.go \
    's/(\[\]string\{"Except", "AllowSameSite"[^}]*\}, \[\]string\{"Web")/$1, "API"/' \
    go test -count=1 ./middlewarestack
control "the program that go test writes is the user's" internal/program/program.go \
    's/pkg\.Name\(\) != "main" \|\| strings\.HasSuffix\(pkg\.Path\(\), "\.test"\)/pkg.Name() != "main"/' \
    go test -count=1 ./internal/program
control "a loop adds a single middleware" internal/app/stack/stack.go \
    's/if !repeats\(stack\) \{/if true {/' \
    go test -count=1 ./middlewarestack
# middleware.HandleCORS that lets other sites in.
control "a CORS middleware that is only taken out is reported" internal/app/cors/cors.go \
    's/"Replace": true, /"Replace": true, "Remove": true, /' \
    go test -count=1 ./middlewarestack
control "a CORS middleware under a condition is reported" internal/app/cors/cors.go \
    's/ \|\| conditional\(stack\)//' \
    go test -count=1 ./middlewarestack
control "a CORS middleware after a return is reported" internal/app/cors/cors.go \
    's/if returns\(stmt\) \{/if false && returns(stmt) {/' \
    go test -count=1 ./middlewarestack
control "a CORS middleware in a test is reported" internal/app/cors/cors.go \
    's/"_test\.go"/"_nothing"/' \
    go test -count=1 ./middlewarestack
control "CORS with cookies needs no every origin" internal/app/cors/cors.go \
    's/ && \(star \|\| none\) \{/ \&\& (star || none || true) {/' \
    go test -count=1 ./middlewarestack
control "CORS without cookies for every origin is reported" internal/app/cors/cors.go \
    's/ && truth\(pass\.TypesInfo, credentials\.Value\)//' \
    go test -count=1 ./middlewarestack
control "a CORS pattern beside a star is reported" internal/app/cors/cors.go \
    's/if star \|\| unknown \{/if unknown {/' \
    go test -count=1 ./middlewarestack
control "a CORS pattern beside an origin that isn't known is reported" internal/app/cors/cors.go \
    's/if star \|\| unknown \{/if star || unknown \&\& false {/' \
    go test -count=1 ./middlewarestack
control "a CORS pattern with a dollar is reported" internal/app/cors/cors.go \
    's/!s\.ends && //' \
    go test -count=1 ./middlewarestack
control "a CORS pattern of a port is reported" internal/app/cors/cors.go \
    's/found = append\(found, scheme\+other\+port\)/found = append(found, scheme+other+port, scheme+host+port+".evil.test")/' \
    go test -count=1 ./middlewarestack
control "a CORS pattern of a subdomain without a caret is reported" internal/app/cors/cors.go \
    's/ \|\| site\(s\.text\) != s\.text//' \
    go test -count=1 ./middlewarestack
control "a CORS pattern with a caret is reported without one" internal/app/cors/cors.go \
    's/if s\.starts \|\| !named/if !named/' \
    go test -count=1 ./middlewarestack
control "the advice on a CORS pattern drops an origin" internal/app/cors/cors.go \
    's/return r\.compiled\.MatchString\(o\) != fixed\.compiled\.MatchString\(o\)/return !r.compiled.MatchString(o) \&\& fixed.compiled.MatchString(o)/' \
    go test -count=1 ./middlewarestack
control "the advice on a CORS pattern drops a subdomain" internal/app/cors/cors.go \
    's/befores = append\(befores, "https:\/\/www"\)/_ = host/' \
    go test -count=1 ./middlewarestack
control "the advice on a CORS pattern keeps the other site" internal/app/cors/cors.go \
    's/ \|\| len\(fixed\.holes\) > 0 \|\| slices\.ContainsFunc\(r\.others\(\), fixed\.compiled\.MatchString\)//' \
    go test -count=1 ./middlewarestack
control "the advice on a CORS pattern is tried with a host that goes on only" internal/app/cors/cors.go \
    's/hosts = append\(hosts, "evil-"\+site\(host\)\)/_ = host/' \
    go test -count=1 ./middlewarestack
control "the advice on a CORS pattern is tried without a letter for a dot" internal/app/cors/cors.go \
    's/if host\[i\] == \x27\.\x27 \{/if false {/' \
    go test -count=1 ./middlewarestack
control "the advice on a CORS pattern lets more origins in" internal/app/cors/cors.go \
    's/return r\.compiled\.MatchString\(o\) != fixed\.compiled\.MatchString\(o\)/return r.compiled.MatchString(o) \&\& !fixed.compiled.MatchString(o)/' \
    go test -count=1 ./internal/app/cors
control "the advice on a CORS pattern names a site that it made up" internal/app/cors/cors.go \
    's/case !r\.open && ended/case ended/' \
    go test -count=1 ./internal/app/cors
control "a CORS pattern of a part that isn't listed is left out of the advice" internal/app/cors/cors.go \
    's/if !slices\.ContainsFunc\(listed, /if r.open \&\& !slices.ContainsFunc(listed, /' \
    go test -count=1 ./internal/app/cors
control "a CORS pattern's dot that isn't escaped is missed" internal/app/cors/cors.go \
    's/case r\.takes\(r\.escaped, true\):/case false:/' \
    go test -count=1 ./middlewarestack
control "a CORS pattern under a country's domain is of two labels" internal/app/cors/cors.go \
    's/\t\tn = 3\n/\t\t_ = n\n/' \
    go test -count=1 ./middlewarestack
control "the last dot of a CORS pattern's host is a letter" internal/app/cors/cors.go \
    's/range strings\.LastIndex\(host, "\."\) \{/range len(host) {/' \
    go test -count=1 ./middlewarestack
control "a CORS pattern of domains that nobody lists is reported" internal/app/cors/cors.go \
    's/if strings\.Contains\(s\.open, "o"\) \{/if false {/' \
    go test -count=1 ./middlewarestack
control "a CORS middleware in a helper is reported" internal/app/cors/cors.go \
    's/ \|\| helps\(stack, given\)//' \
    go test -count=1 ./middlewarestack
control "a CORS middleware in a declared function of the options is missed" internal/app/cors/cors.go \
    's/helper = !given\[n\.Body\]/helper = !given[n.Body] || true/' \
    go test -count=1 ./middlewarestack
control "a stack that is set through a pointer stays" internal/app/removed/removed.go \
    's/return target != nil \&\& stacks\([^\n]*/return false/' \
    go test -count=1 ./internal/app/stack
control "a function that takes any slice leaves a stack" internal/app/removed/removed.go \
    's/set\.All = set\.All \|\| lends\(pass, n\)\n//' \
    go test -count=1 ./internal/app/stack
control "a method that a variable holds is never called" internal/app/removed/removed.go \
    's/ok \&\& !called\[n\] \&\& /false \&\& ok \&\& /' \
    go test -count=1 ./internal/app/stack
control "a program imports what its tests import" internal/program/program.go \
    's/_test\.go/_none.go/' \
    go test -count=1 ./middlewarestack
control "go vet gives every package the options" internal/program/program.go \
    's/if options == nil \{/if false {/' \
    go test -count=1 ./internal/program
control "a method that Go declares has a package" internal/program/program.go \
    's/return pkg != nil \&\& \(/return (/' \
    go test -count=1 ./internal/program
control --in-place "a second middleware has no want" testdata/app/loosened/loosens/loosens.go \
    's/ \/\/ want `[^\n]*//' \
    sh -c 'cd testdata && go test -count=1 -run TestAMiddlewareBesideADefaultOneLoosensNothing ./oracle'
# The writes of models, the modelwrite analyzer.
control "any function of three arguments is Update" internal/model/held/held.go \
    's/fn\.FullName\(\) != "go\.laravel\.com\/model\.Update" \|\| //' \
    go test -count=1 ./modelwrite
control "one call gives the arguments of Update" internal/model/held/held.go \
    's/ \|\| len\(call\.Args\) != 3//' \
    go test -count=1 ./modelwrite
control "a deferred Update compares at once" internal/model/held/held.go \
    's/case \*ast\.DeferStmt, \*ast\.GoStmt:/case *ast.GoStmt:/' \
    go test -count=1 ./modelwrite
control "an Update in a goroutine compares at once" internal/model/held/held.go \
    's/case \*ast\.DeferStmt, \*ast\.GoStmt:/case *ast.DeferStmt:/' \
    go test -count=1 ./modelwrite
control "a test may not show that Update does nothing" internal/model/held/held.go \
    's/push \&\& !dispatch\.InTest\(pass, n\.Pos\(\)\)/push || dispatch.InTest(pass, n.Pos())/' \
    go test -count=1 ./modelwrite
control "a model with an Updating hook is compared" internal/model/held/held.go \
    's/ \|\| has\(pointer\.Elem\(\), "Updating"\)//' \
    go test -count=1 ./modelwrite
control "a secret isn't written again" internal/model/held/held.go \
    's/has\(t, "UsesPreviousKey"\) \|\| //' \
    go test -count=1 ./modelwrite
control "an optional value is compared as it is" internal/model/held/held.go \
    's/ \|\| has\(t, "OptionalValue"\)//' \
    go test -count=1 ./modelwrite
control "the field of another model is the model's" internal/model/held/held.go \
    's/ \&\& same\(f\.info, selector\.X, f\.model\)//' \
    go test -count=1 ./modelwrite
control "any field of the model is the column's" internal/model/held/held.go \
    's/ok \&\& f\.info\.Uses\[selector\.Sel\] == f\.of/ok/' \
    go test -count=1 ./modelwrite
control "a column in a variable is known" internal/model/held/held.go \
    's/key != nil \&\& //' \
    go test -count=1 ./modelwrite
control "a value that starts with the model stays the same" internal/model/held/held.go \
    's/ \|\| rootOf\(pass\.TypesInfo, value\) == root//' \
    go test -count=1 ./modelwrite
control "a value that is added to the field is the field's" internal/model/held/held.go \
    's/ \|\| assignment\.Tok != token\.ASSIGN//' \
    go test -count=1 ./modelwrite
control "a value stays the same when something else is assigned" internal/model/held/held.go \
    's/case !ok \|\| !same\(f\.info, selector\.X, f\.model\) \|\| !same/case !ok || !same/' \
    go test -count=1 ./modelwrite
control "a call changes no value" internal/model/held/held.go \
    's/ \|\| !same\(f\.info, assignment\.Rhs\[i\], assignment\.Rhs\[i\]\)//' \
    go test -count=1 ./modelwrite
control "a loop makes its call first" internal/model/held/held.go \
    's/case \*ast\.ForStmt, \*ast\.SwitchStmt/case *ast.SwitchStmt/' \
    go test -count=1 ./modelwrite
control "a case that makes the call is one of its statements" internal/model/held/held.go \
    's/max\(0, (slices\.IndexFunc\(.*?\}\))\)\]/$1]/' \
    go test -count=1 ./modelwrite
control "a case has no statements" internal/model/held/held.go \
    's/\t\t\tstatements = n\.Body\n/\t\t\tstatements = n.Body[:0]\n/' \
    go test -count=1 ./modelwrite
control "a fix is given though the slug reads the field" internal/model/held/held.go \
    's/read = read \|\| assignments > 0 \&\& f\.is\(n\)/read = read || false/' \
    go test -count=1 ./modelwrite
control "a fix is given though a function reads the model" internal/model/held/held.go \
    's/read = read \|\| assignments > 0 \&\& f\.info\.Uses\[n\] == f\.root/read = read || false/' \
    go test -count=1 ./modelwrite
control "the first assignment reads the field once it is assigned" internal/model/held/held.go \
    's/skipped\[e\] = true/skipped[e] = false/' \
    go test -count=1 ./modelwrite
control "an increment reads nothing" internal/model/held/held.go \
    's/read = read \|\| tok != token\.ASSIGN/read = read || tok == token.ILLEGAL/' \
    go test -count=1 ./modelwrite
control "one of two assignments is removed" internal/model/held/held.go \
    's/assignments > 1 \&\& fix == variable/assignments > 1/' \
    go test -count=1 ./modelwrite
control "any method named Updating is a hook" internal/model/unwritten/unwritten.go \
    's/!hook\(method\.Signature\(\)\) \|\|\n/method == nil ||\n/' \
    go test -count=1 ./modelwrite
control "a method that is called keeps its report" internal/model/unwritten/unwritten.go \
    's/f\.Origin\(\) == method \{/f.Origin() == method \&\& false {/' \
    go test -count=1 ./modelwrite
control "a column that values names is lost" internal/model/unwritten/unwritten.go \
    's/ && !h\.keys\[c\.Column\]//' \
    go test -count=1 ./modelwrite
control "a field that is read is lost" internal/model/unwritten/unwritten.go \
    's/ && !h\.read\[c\.Field\]//' \
    go test -count=1 ./modelwrite
control "the key is set for the database" internal/model/unwritten/unwritten.go \
    's/ && !slices\.Equal\(c\.Index, key\)/ \&\& key != nil/' \
    go test -count=1 ./modelwrite
control "a model given to a function keeps its report" internal/model/unwritten/unwritten.go \
    's/\tif h\.given \{/\tif h.given \&\& false {/' \
    go test -count=1 ./modelwrite
control "a key that isn't a constant names no column" internal/model/unwritten/unwritten.go \
    's/if value == nil \{\n\t\th\.given = true/if value == nil {\n\t\th.given = false/' \
    go test -count=1 ./modelwrite
control "a field set from itself is read by it" internal/model/unwritten/unwritten.go \
    's/if !slices\.Contains\(set, field\) \{/if !slices.Contains(set, field) || true {/' \
    go test -count=1 ./modelwrite
control "len of values gives it away" internal/model/unwritten/unwritten.go \
    's/case "len":\n\t\t\treturn false/case "len":/' \
    go test -count=1 ./modelwrite
control "the time of the framework is lost" internal/model/unwritten/unwritten.go \
    's/if c\.Column == "updated_at" \{/if c.Column == "" {/' \
    go test -count=1 ./modelwrite
control "two assignments can't be replaced" internal/model/held/held.go \
    's/ \|\| assignments > 1 \&\& fix == variable//' \
    go test -count=1 ./modelwrite
control "another value of the call reads nothing" internal/model/held/held.go \
    's/n\.Pos\(\) >= call\.End\(\)/n.Pos() >= call.Pos()/' \
    go test -count=1 ./modelwrite
control "a channel gives one value" internal/model/held/held.go \
    's/ \&\& a\.Op != token\.ARROW//' \
    go test -count=1 ./modelwrite
control --in-place "a value that is lost has no want" testdata/model/held/held.go \
    's/ \/\/ want `leaves votes as it is`//' \
    sh -c 'cd testdata && go test -count=1 -run TestUpdateLeavesAValueThatTheModelHolds ./oracle'
control --in-place "a value that is written has a want" testdata/model/held/held.go \
    's/(\n\t\ttitle := form\.Title\n\n\t\treturn model\.Update\(ctx, post, db\.Values\{"title": title\}\))/$1 \/\/ want `leaves`/' \
    sh -c 'cd testdata && go test -count=1 -run TestUpdateLeavesAValueThatTheModelHolds ./oracle'
control "a rule for any field is one for the ID" internal/model/bound/bound.go \
    's/ \&\& names\(decl, "ID"\)//' \
    go test -count=1 ./modelwrite
control "a rule for the ID doesn't count" internal/model/bound/bound.go \
    's/if pass\.ImportObjectFact\(method, \&Ruled\{\}\) \{/if pass.ImportObjectFact(method, \&Ruled{}) \&\& false {/' \
    go test -count=1 ./modelwrite
control "a Creating hook changes no ID" internal/model/bound/bound.go \
    's/\{"Creating", "UnmarshalJSON"/{"UnmarshalJSON"/' \
    go test -count=1 ./modelwrite
control "a test may not send an ID" internal/model/bound/bound.go \
    's/push \&\& !dispatch\.InTest\(pass, n\.Pos\(\)\)/push || dispatch.InTest(pass, n.Pos())/' \
    go test -count=1 ./modelwrite
control "a client may not make a UUID" internal/model/bound/bound.go \
    's/ \|\| fresh \&\& !key\.numbered//' \
    go test -count=1 ./modelwrite
control "a new model is saved by mistake" internal/model/bound/bound.go \
    's/ \|\| \(writers\[writer\]\.does == ""\) != fresh//' \
    go test -count=1 ./modelwrite
control "a request sets an ID that JSON hides" internal/model/bound/bound.go \
    's/if tag == "-"/if tag == "?"/' \
    go test -count=1 ./modelwrite
control "an ID without a tag has no name" internal/model/bound/bound.go \
    's/k\.name = field\.Name\(\)/k.name = ""/' \
    go test -count=1 ./modelwrite
control "the ID of an embedded struct is the field that holds it" internal/model/bound/bound.go \
    's/ \|\| len\(index\) != 1//' \
    go test -count=1 ./modelwrite
control "one method is several" internal/model/bound/bound.go \
    's/if len\(k\.methods\) > 1/if len(k.methods) > 0/' \
    go test -count=1 ./modelwrite
control "a parameter holds a loaded model" internal/model/bound/bound.go \
    's/fresh, ok := origin\((.*?)\n\tif !ok \{/fresh, ok := origin($1\n\tif !ok \&\& false {/' \
    go test -count=1 ./modelwrite
control "a variable holds what it was declared with" internal/model/bound/bound.go \
    's/isName \&\& info\.ObjectOf\(id\) == v/isName \&\& info.Defs[id] == v/' \
    go test -count=1 ./modelwrite
control "a variable holds what it gets later" internal/model/bound/bound.go \
    's/n == nil \|\| n\.Pos\(\) >= call\.Pos\(\)/n == nil/' \
    go test -count=1 ./modelwrite
control "new gives a loaded model" internal/model/bound/bound.go \
    's/if info\.Types\[e\.Fun\]\.IsBuiltin\(\)/if info.Types[e.Fun].IsBuiltin() \&\& false/' \
    go test -count=1 ./modelwrite
control "any function loads a model" internal/model/bound/bound.go \
    's/return false, ours\(info, e\)/return false, ours(info, e) || true/' \
    go test -count=1 ./modelwrite
control "the framework changes the ID of a model that it is given" internal/model/bound/bound.go \
    's/skipped\[argument\] = true/skipped[argument] = false/' \
    go test -count=1 ./modelwrite
control "JSONInto empties a field that a request leaves out" internal/model/bound/bound.go \
    's/case fn\.Name\(\) == "JSONInto":/case fn.Name() == "":/' \
    go test -count=1 ./modelwrite
control "the parent of a stored model is stored" internal/model/bound/bound.go \
    's/ \&\& at\.model == i/ \&\& (at.model == i || i >= 0)/' \
    go test -count=1 ./modelwrite
control "a model that is stored before the request is read is stored after" internal/model/bound/bound.go \
    's/ok \&\& after \&\& at\.model/ok \&\& at.model/' \
    go test -count=1 ./modelwrite
control "an ID that is set or looked at is the request's" internal/model/bound/bound.go \
    's/unsure = n\.Sel\.Name == "ID" \|\| /unsure = /' \
    go test -count=1 ./modelwrite
control "a method changes no ID" internal/model/bound/bound.go \
    's/after \&\& selection\.Kind\(\) != types\.FieldVal/after \&\& selection == nil/' \
    go test -count=1 ./modelwrite
control "a function of the program changes no ID" internal/model/bound/bound.go \
    's/unsure = after \&\& info\.Uses\[n\] == v/unsure = after \&\& n == nil/' \
    go test -count=1 ./modelwrite
control "one call gives the bag and the model" internal/model/bound/bound.go \
    's/if len\(arguments\) <= at/if len(arguments) < 0/' \
    go test -count=1 ./modelwrite
control "a method expression is given the model first" internal/model/bound/bound.go \
    's/arguments := entry\.Args\(info, call\)/arguments := append(entry.Args(info, call)[:0:0], call.Args...)/' \
    go test -count=1 ./modelwrite
control --in-place "a request whose ID is stored has no want" testdata/model/requested/requested.go \
    's/ \/\/ want `since JSON reads "id"`//' \
    sh -c 'cd testdata && go test -count=1 -run TestARequestChoosesTheIDOfItsModel ./oracle'
control --in-place "a request whose ID is dropped has a want" testdata/model/requested/requested.go \
    's/(r\.Validate\[StorePost\]\(\))(\n\t\tif err != nil \{\n\t\t\treturn err\n\t\t\}\n\t\tpost := )/$1 \/\/ want `reads`$2/' \
    sh -c 'cd testdata && go test -count=1 -run TestARequestChoosesTheIDOfItsModel ./oracle'
control "what only a test imports sets deleted_at" internal/model/trash/trash.go \
    's/program\.Facts\(pass\)/append(program.Facts(pass)[:0], pass.AllPackageFacts()...)/' \
    go test -count=1 ./modelwrite
control "the framework is part of the program" internal/model/trash/trash.go \
    's/if path := pass\.Pkg\.Path\(\); path == framework \|\| [^{]*\{/if path := pass.Pkg.Path(); path == "" {/' \
    go test -count=1 ./internal/model/trash
control "a package that sets deleted_at counts only for itself" internal/model/trash/trash.go \
    's/fact\.Sets = fact\.Sets \|\| imported\.Sets/_ = imported.Sets/' \
    go test -count=1 ./internal/model/trash
control "a delete that two imports know of is two" internal/model/trash/trash.go \
    's/if !seen\[d\.Place\] \{/if !seen[d.Place] || true {/' \
    go test -count=1 ./internal/model/trash
control "the user can change the code of another module" internal/model/trash/trash.go \
    's/(!hint\.Ours\(pass, types\.NewPackage\(d\.Package, ""\)\)) \|\| /$1 \&\& false || /' \
    go test -count=1 ./internal/model/trash
control "each delete of a model is reported" internal/model/trash/trash.go \
    's/ \|\| slices\.ContainsFunc\(below\[:i\], same\)//' \
    go test -count=1 ./modelwrite
control "only the first delete of a model is named" internal/model/trash/trash.go \
    's/place \+= ", " \+ other\.Place/place += ""/' \
    go test -count=1 ./modelwrite
control "a test sets deleted_at" internal/model/trash/trash.go \
    's/if !push \|\| dispatch\.InTest\(pass, n\.Pos\(\)\)/if !push || dispatch.InTest(pass, n.Pos()) \&\& false/' \
    go test -count=1 ./modelwrite
control "empty options make an application" internal/model/trash/trash.go \
    's/application \|\| len\(n\.Elts\) > 0 \&\& nameOf/application || nameOf/' \
    go test -count=1 ./internal/model/trash
control "a Deleting hook keeps nothing" internal/model/trash/trash.go \
    's/; hook != nil \{/; hook != nil \&\& false {/' \
    go test -count=1 ./modelwrite
control "a deleted_at under another name is a soft delete" internal/model/trash/trash.go \
    's/ \&\& c\.Field\.Name\(\) == field//' \
    go test -count=1 ./modelwrite
control "a ForceDelete is a mistake" internal/model/trash/trash.go \
    's/if forGood\.MatchString\(name\)/if forGood.MatchString(name) \&\& false/' \
    go test -count=1 ./modelwrite
control "the name of a job doesn't count" internal/model/trash/trash.go \
    's/name \+= types\.ExprString\(/_ = types.ExprString(/' \
    go test -count=1 ./modelwrite
control "a function that names the column doesn't know it" internal/model/trash/trash.go \
    's/found = found \|\| strings\.Contains\(n\.Value, column\)/found = found || n == nil/' \
    go test -count=1 ./modelwrite
control "a function that reads the field doesn't know it" internal/model/trash/trash.go \
    's/found = found \|\| n\.Name == field/found = found || n == nil/' \
    go test -count=1 ./modelwrite
control "a name that is compared sets the column" internal/model/trash/trash.go \
    's/if parent\.Op == token\.EQL \|\| parent\.Op == token\.NEQ/if parent.Op == token.EQL/' \
    go test -count=1 ./internal/model/trash
control "a case sets the column" internal/model/trash/trash.go \
    's/\tcase \*ast\.CaseClause:\n\t\treturn false\n//' \
    go test -count=1 ./internal/model/trash
control "the JSON of a model sets the column" internal/model/trash/trash.go \
    's/if parent\.Key == literal \&\& isField\(parent\.Value\) \&\& /if parent.Key == literal \&\& !isField(parent.Value) \&\& /' \
    go test -count=1 ./internal/model/trash
control "a value that is copied into db.Values isn't set" internal/model/trash/trash.go \
    's/isField\(parent\.Value\) \&\& nameOf\(.*?db\.Values"/isField(parent.Value)/' \
    go test -count=1 ./internal/model/trash
control "Upsert reads the columns that it is given" internal/model/trash/trash.go \
    's/ \&\& !slices\.Contains\(writers, fn\.Name\(\)\)//' \
    go test -count=1 ./internal/model/trash
control "a query that filters sets the column" internal/model/trash/trash.go \
    's/if fn != nil \&\& fn\.Pkg\(\) != nil \&\& strings/if fn != nil \&\& fn.Pkg() == nil \&\& strings/' \
    go test -count=1 ./internal/model/trash
control "a text of SQL that reads sets the column" internal/model/trash/trash.go \
    's/return !strings\.Contains\(text, " "\) \|\| /return strings.Contains(text, " ") || /' \
    go test -count=1 ./internal/model/trash
control "SQL without set doesn't set the column" internal/model/trash/trash.go \
    's/\|deleted_at\\W\{0,2\}\\s\*=//' \
    go test -count=1 ./internal/model/trash
control "an insert doesn't set the column" internal/model/trash/trash.go \
    's/set\|insert\|into\|/set|/' \
    go test -count=1 ./internal/model/trash
control "the address of a field sets nothing" internal/model/trash/trash.go \
    's/return n\.Op == token\.AND/return n.Op == token.OR/' \
    go test -count=1 ./internal/model/trash
control "two nil times are equal" internal/model/held/held.go \
    's/if isTimePointer\(columns\[i\]\.Field\.Type\(\)\) \&\& /if false \&\& /' \
    go test -count=1 ./modelwrite
control "no time is certain not to be nil" internal/model/held/held.go \
    's/ \&\& !pointsTo\(pass\.TypesInfo, assigned\)//' \
    go test -count=1 ./modelwrite
control "new may give a nil" internal/model/held/held.go \
    's/return info\.Types\[e\.Fun\]\.IsBuiltin\(\)/return false/' \
    go test -count=1 ./modelwrite
control "an untyped nil is a time" internal/model/held/held.go \
    's/ \&\& !pass\.TypesInfo\.Types\[value\]\.IsNil\(\)//' \
    go test -count=1 ./modelwrite
control "two values give each field one" internal/model/held/held.go \
    's/ \|\| len\(assignment\.Lhs\) != len\(assignment\.Rhs\)//' \
    go test -count=1 ./modelwrite
control "an else if runs no condition first" internal/model/held/held.go \
    's/if stack\[i\+2\] != statement\.Init \&\& [^{]*\{/if statement == nil {/' \
    go test -count=1 ./modelwrite
control "the condition of an if is always an else if" internal/model/held/held.go \
    's/ \|\| stack\[i\+2\] != statement\.Cond\)/)/' \
    go test -count=1 ./modelwrite
control "a model that decodes itself takes an ID" internal/model/bound/bound.go \
    's/"UnmarshalJSON", //' \
    go test -count=1 ./modelwrite
control "Bind runs the rules of a model" internal/model/bound/bound.go \
    's/method == nil \|\| !validates/method == nil/' \
    go test -count=1 ./modelwrite
control "a loaded model gives its Authorize away" internal/model/bound/bound.go \
    's/case at >= 0 \&\& len\(key\.methods\) > 0:/case at < -1:/' \
    go test -count=1 ./modelwrite
control "model.Is changes nothing" internal/model/bound/bound.go \
    's/unsure = unsure \|\| after \&\& name == "go\.laravel\.com\/model\.Is"/_ = name/' \
    go test -count=1 ./modelwrite
control "two branches of a switch run together" internal/model/bound/bound.go \
    's/!inside \&\& n\.End\(\) <= stack\[i-1\]\.End\(\)/!inside \&\& i < 0/' \
    go test -count=1 ./modelwrite
control "two branches of a select run together" internal/model/bound/bound.go \
    's/case \*ast\.CaseClause, \*ast\.CommClause:/case *ast.CaseClause:/' \
    go test -count=1 ./modelwrite
control "two branches of an if run together" internal/model/bound/bound.go \
    's/if inside \&\& stack\[i\+1\] == around\.Body/if inside \&\& i < 0/' \
    go test -count=1 ./modelwrite
control "what comes after a return runs" internal/model/bound/bound.go \
    's/if !inside \&\& leaves\(around\.List\)/if !inside \&\& leaves(around.List) \&\& i < 0/' \
    go test -count=1 ./modelwrite
control "a package with the options is the program" internal/model/trash/trash.go \
    's/pkg\.Name\(\) != "main" \|\| //' \
    go test -count=1 ./internal/model/trash
control "what go test writes is a program" internal/model/trash/trash.go \
    's/ \|\| strings\.HasSuffix\(pkg\.Path\(\), "\.test"\)//' \
    go test -count=1 ./internal/model/trash
control "an application counts only in its own package" internal/model/trash/trash.go \
    's/fact\.Application = fact\.Application \|\| imported\.Application/_ = imported.Application/' \
    go test -count=1 ./internal/model/trash
control "a Scan sets nothing" internal/model/trash/trash.go \
    's/ok \&\& takesAddress\(info, selector\)/ok \&\& takesAddress(info, selector) \&\& at < 0/' \
    go test -count=1 ./internal/model/trash
control "each method takes an address" internal/model/trash/trash.go \
    's/\treturn pointer\n/\treturn pointer || true\n/' \
    go test -count=1 ./internal/model/trash
control "a literal without names sets nothing" internal/model/trash/trash.go \
    's/if f\.Name\(\) == field \{/if f.Name() == "" {/' \
    go test -count=1 ./internal/model/trash
control "a literal without names sets each field" internal/model/trash/trash.go \
    's/if f\.Name\(\) == field \{/if f.Name() != "" {/' \
    go test -count=1 ./internal/model/trash
control "a sign takes the address of a field" internal/model/trash/trash.go \
    's/return n\.Op == token\.AND/return n.Op != token.OR/' \
    go test -count=1 ./internal/model/trash
control "an assignment reads the field on its left" internal/model/trash/trash.go \
    's/return slices\.ContainsFunc\(n\.Lhs/return !slices.ContainsFunc(n.Lhs/' \
    go test -count=1 ./internal/model/trash
control "a copy of the field in a literal sets it" internal/model/trash/trash.go \
    's/ \&\& !isField\(n\.Value\) \&\& !info/ \&\& !info/' \
    go test -count=1 ./internal/model/trash
control "a nil in a literal sets the field" internal/model/trash/trash.go \
    's/ \&\& !info\.Types\[n\.Value\]\.IsNil\(\)//' \
    go test -count=1 ./internal/model/trash
control "a part of the field isn't the field's" internal/model/trash/trash.go \
    's/case \*ast\.SelectorExpr, \*ast\.StarExpr:/case *ast.StarExpr:/' \
    go test -count=1 ./internal/model/trash
control "what a field points to isn't the field's" internal/model/trash/trash.go \
    's/case \*ast\.SelectorExpr, \*ast\.StarExpr:/case *ast.SelectorExpr:/' \
    go test -count=1 ./internal/model/trash
control --in-place "a delete that is reported removes no row" testdata/model/trashed/handlers/handlers.go \
    's/func Clear\((.*?)\n\treturn model\.Destroy\[models\.Comment\]\(ctx, ids\.\.\.\)/func Clear($1\n\treturn model.Destroy[models.Comment](ctx, ids[:0]...)/' \
    sh -c 'cd testdata && go test -count=1 -run TestDeleteRemovesARowThatHasDeletedAt ./oracle'
control "the models page shows a lost value in words the analyzer doesn't give" docs/models.md \
    's/since it compares p\.Title with itself/since it compares p.Name with itself/' \
    go test -count=1 -run TestDocsExamplesReportWhatTheDocsSay ./internal/readme
control "the words of modelwrite need a row in SITES.md" internal/sites/sites_test.go \
    's/"held", "requested", "server", //' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
# The application context.
control "context.TODO isn't a start of a context" internal/appcontext/root/root.go \
    's/\t\"context\.TODO\": +true,\n//' \
    go test -count=1 ./appcontext
control "a test's context isn't a start" internal/appcontext/root/root.go \
    's/\ttestContext: +true,\n//' \
    go test -count=1 ./appcontext
control "the context of a testing.TB has no application" internal/appcontext/root/root.go \
    's/(\t"context\.TODO": +true,\n)/$1\t"(testing.TB).Context": true,\n/; s/fn := typeutil\.StaticCallee\(r\.pass\.TypesInfo, e\)/fn, _ := typeutil.Callee(r.pass.TypesInfo, e).(*types.Func)/' \
    go test -count=1 ./appcontext
control "context.WithValue isn't followed" internal/appcontext/root/root.go \
    's/\t\"context\.WithValue\": +true,\n//' \
    go test -count=1 ./appcontext
control "signal.NotifyContext isn't followed" internal/appcontext/root/root.go \
    's/\t\"os\/signal\.NotifyContext\": +true,\n//' \
    go test -count=1 ./appcontext
control "a wrapper of any context has no application" internal/appcontext/root/root.go \
    's/return r\.Bare\(e\.Args\[0\]\)/return e, ""/' \
    go test -count=1 ./appcontext
control "a context that is assigned again keeps its first value" internal/appcontext/root/root.go \
    's/ && !changed\(r\.pass\.TypesInfo, where, v\)//' \
    go test -count=1 ./appcontext
control "a context in a variable that another package may assign is read" internal/appcontext/root/root.go \
    's/if shared && v\.Exported\(\) \{/if shared \&\& v.Exported() \&\& false {/' \
    go test -count=1 ./appcontext
control "the package's variable of a context is read in its declaration only" internal/appcontext/root/root.go \
    's/if shared \|\| decl\.Pos\(\)/if decl.Pos()/' \
    go test -count=1 ./appcontext
control "a context in a var declaration isn't read" internal/appcontext/root/root.go \
    's/declare\(id, i, n\.Values\)/declare(id, i, nil)/' \
    go test -count=1 ./appcontext
control "a context in a short declaration isn't read" internal/appcontext/root/root.go \
    's/declare\(id, i, n\.Rhs\)/declare(id, i, nil)/' \
    go test -count=1 ./appcontext
control "a call of a variable function names one" internal/appcontext/entry/entry.go \
    's/call\); fn != nil \{\n\t\t\tif name/call); true {\n\t\t\tif name/' \
    go test -count=1 ./appcontext
control "the receiver of a method expression isn't an argument" internal/appcontext/entry/entry.go \
    's/params := pass\.TypesInfo\.TypeOf[^\n]*\n/$&\t\tif fn := typeutil.StaticCallee(pass.TypesInfo, call); fn != nil {\n\t\t\tparams = fn.Signature().Params()\n\t\t}\n/' \
    go test -count=1 ./appcontext
control "each argument has a parameter of its own" internal/appcontext/entry/entry.go \
    's/i >= params\.Len\(\) \|\| types/types/' \
    go test -count=1 ./appcontext
control "any argument is the call's context" internal/appcontext/entry/entry.go \
    's/ \|\| types\.TypeString\(params\.At\(i\)\.Type\(\), nil\) != "context\.Context"//' \
    go test -count=1 ./appcontext
control "the report says less than the framework" internal/appcontext/table/words.go \
    's/, not context\.Background\(\) or t\.Context\(\)\"/\"/' \
    go test -count=1 ./appcontext
control --in-place "the table lacks a function" internal/appcontext/table/table.go \
    's/\t"go\.laravel\.com\/config\.From": +"config\.From",\n//' \
    go test -count=1 ./internal/appcontext/table
control --in-place "the table has another name than the framework" internal/appcontext/table/table.go \
    's/("go\.laravel\.com\/view\.VendorAsset": +)"urls\.To"/$1"view.VendorAsset"/' \
    sh -c 'cd testdata && go test -count=1 -run TestEachFunctionOfTheTablePanics ./oracle'
control --in-place "a function of the table isn't called" testdata/oracle/appcontext_table_test.go \
    's/\t\t"go\.laravel\.com\/cache\.Has":[^\n]*\n//' \
    sh -c 'cd testdata && go test -count=1 -run TestEachFunctionOfTheTablePanics ./oracle'
control "a function that may return first always panics" internal/appcontext/table/source_test.go \
    's/(case r\.ended:\n\t+w\.left = )true/$1false/' \
    go test -count=1 ./internal/appcontext/table
control "a panic of another mistake is a way out" internal/appcontext/table/source_test.go \
    's/(case r\.panics != "" && !ofContext\(r\.panics\):\n)/$1\t\t\tw.left = true\n/' \
    go test -count=1 ./internal/appcontext/table
control "a function with two names in its panic has the last" internal/appcontext/table/derive_test.go \
    's/\} else if len\(maybe\) > 0 \{/} else if len(maybe) > 0 \&\& got == \"\" {/' \
    go test -count=1 ./internal/appcontext/table
control "a value that the framework adds to a context is none" internal/appcontext/table/source_test.go \
    's/return \[\]value\{\{kind: derived\}\}, result\{\}/return args[:1], result{}/' \
    go test -count=1 ./internal/appcontext/table
control "a variable that a function literal assigns keeps its value" internal/appcontext/table/source_test.go \
    's/for _, e := range assigned\(n\.Body\) \{/for _, e := range assigned(n.Type) {/' \
    go test -count=1 ./internal/appcontext/table
control "a variable that another function may assign by its address keeps its value" internal/appcontext/table/source_test.go \
    's/if n\.Op == token\.AND && !returned/if n.Op == token.SUB \&\& !returned/' \
    go test -count=1 ./internal/appcontext/table
control "a variable that a loop assigns keeps its value" internal/appcontext/table/source_test.go \
    's/for _, e := range assigned\(stmt\) \{\n\t\tw\.set\(e, value\{\}\)/for range assigned(stmt) {/' \
    go test -count=1 ./internal/appcontext/table
control "an unknown function leaves its arguments as they were" internal/appcontext/table/source_test.go \
    's/\t\tif slices\.ContainsFunc\(args, value\.reaches\) \{\n\t\t\tw\.forget\(\)\n\t\t\}\n//' \
    go test -count=1 ./internal/appcontext/table
control "a method leaves its receiver as it was" internal/appcontext/table/source_test.go \
    's/for name := range in\.spoiled \{/for name := range map[string]bool{} {/' \
    go test -count=1 ./internal/appcontext/table
control "a struct has one variable" internal/appcontext/table/source_test.go \
    's/; !own \{/; !own \&\& false {/' \
    go test -count=1 ./internal/appcontext/table
control "a type assertion that fails gives nil" internal/appcontext/table/source_test.go \
    's/\{zero\(w\.info\.TypeOf\(e\.Type\)\), \{kind: no\}\}/{{kind: null}, {kind: no}}/' \
    go test -count=1 ./internal/appcontext/table
control "a deferred function that recovers leaves the panic" internal/appcontext/table/source_test.go \
    's/ && recovers\(w\.s\.decls\[fn\.Origin\(\)\]\.Body\) \{\n\t\t\tw\.left = true/ \&\& w.left {\n\t\t\tw.left = true/' \
    go test -count=1 ./internal/appcontext/table
control "a receiver that a function makes has unknown fields" internal/appcontext/table/value_test.go \
    's/return zero\(t\)\n/return value{}\n/' \
    go test -count=1 ./internal/appcontext/table
control --in-place "a context without the application has no want" testdata/appcontext/bare/bare.go \
    's/(config\.From\(context\.Background\(\)\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAContextWithoutTheApplicationPanics ./oracle'
control --in-place "a context with the application has a want" testdata/appcontext/bare/fine.go \
    's/(func\(\) \{ _ = config\.From\(Request\) \},)/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestAContextWithoutTheApplicationPanics ./oracle'
control "an address that a function returns is another function's" internal/appcontext/table/source_test.go \
    's/token\.AND && !returned\[n\] \{/token.AND {\n\t\t\t\t_ = returned/' \
    go test -count=1 ./internal/appcontext/table
control "a copy of a struct is the struct" internal/appcontext/table/source_test.go \
    's/; !own \{/; !own || true {/' \
    go test -count=1 ./internal/appcontext/table
control "a function literal can't change the struct that it uses" internal/appcontext/table/source_test.go \
    's/in: w, holds: holds\}/in: w, holds: holds \&\& false}/' \
    go test -count=1 ./internal/appcontext/table
control "what a call changes in one round of a loop isn't so in the next" internal/appcontext/table/source_test.go \
    's/if len\(w\.spoiled\) == spoiled && w\.all == all \{/if len(w.spoiled) >= spoiled || w.all == all {/' \
    go test -count=1 ./internal/appcontext/table
control "a deferred call can't change what is returned" internal/appcontext/table/source_test.go \
    's/(which may give what it changes\.\n)\t\tw\.forget\(\)\n/$1/' \
    go test -count=1 ./internal/appcontext/table
control "a function returns what its first return gives" internal/appcontext/table/source_test.go \
    's/range w\.gave\[1:\]/range w.gave[len(w.gave):]/' \
    go test -count=1 ./internal/appcontext/table
control "a function without source leaves its arguments as they were" internal/appcontext/table/source_test.go \
    's/case in == nil && \(recv/case in == nil \&\& false \&\& (recv/' \
    go test -count=1 ./internal/appcontext/table
control "a function that gives a struct away leaves it as it was" internal/appcontext/table/source_test.go \
    's/in != nil && in\.all:/in != nil \&\& in.all \&\& false:/' \
    go test -count=1 ./internal/appcontext/table
control "a switch on nothing may take any clause" internal/appcontext/table/source_test.go \
    's/stmt\.Tag == nil && !branches\(stmt\)/stmt.Tag == nil \&\& !branches(stmt) \&\& false/' \
    go test -count=1 ./internal/appcontext/table
control "a number that a function refused may be zero" internal/appcontext/table/source_test.go \
    's/cond\.Op != token\.LEQ/cond.Op != token.LSS/' \
    go test -count=1 ./internal/appcontext/table
control "a loop without a condition may not run" internal/appcontext/table/source_test.go \
    's/ok && loop\.Cond == nil/ok \&\& loop.Cond == nil \&\& false/' \
    go test -count=1 ./internal/appcontext/table
control "a function in a parameter isn't followed" internal/appcontext/table/source_test.go \
    's/if fn = held\.fn; held\.recv != nil/if held.recv != nil/' \
    go test -count=1 ./internal/appcontext/table
control "a method in a parameter has no receiver" internal/appcontext/table/source_test.go \
    's/recv = \*held\.recv/_ = *held.recv/' \
    go test -count=1 ./internal/appcontext/table
control "a call that is given nothing known makes nothing" internal/appcontext/table/source_test.go \
    's/ && !makes\(fn\) \{/ {/' \
    go test -count=1 ./internal/appcontext/table
control "the length of nil isn't known" internal/appcontext/table/source_test.go \
    's/(case \"len\":\n\t\tif args\[0\]\.kind == )null/$1some/' \
    go test -count=1 ./internal/appcontext/table
control "a copy of nil isn't nil" internal/appcontext/table/source_test.go \
    's/\"Clip\", \"Clone\", \"Concat\"/\"Clip\"/' \
    go test -count=1 ./internal/appcontext/table
control "a receiver that may have an application is one without" internal/appcontext/table/unbound_test.go \
    's/both\.kind == built && s\.holds\(st, methods\[of\], both\)/both.kind == built/' \
    go test -count=1 ./internal/appcontext/table
control "a constructor that needs a name has any" internal/appcontext/table/unbound_test.go \
    's/gives\(fn, nil, some\)/gives(fn, nil, unknown)/' \
    go test -count=1 ./internal/appcontext/table
control "a returned function that may return first always panics" internal/appcontext/table/unbound_test.go \
    's/ok && !w\.left && len\(w\.maybe\) == 0/ok/' \
    go test -count=1 ./internal/appcontext/table
control "a constructor of a receiver with fewer needs is in the table" internal/appcontext/table/unbound_test.go \
    's/other\.of == of && within/other.of == of \&\& false \&\& within/' \
    go test -count=1 ./internal/appcontext/table
control "a function that is given a query may change it" internal/appcontext/table/unbound_test.go \
    's/\t\"go\.laravel\.com\/db\.Query\": +\"a method gives a new query\",\n//' \
    go test -count=1 ./internal/appcontext/table
control "the query of a model's schema isn't known" internal/appcontext/table/unbound_test.go \
    's/\ts\.kept\[field\] = is\n/\t_ = field\n/' \
    go test -count=1 ./internal/appcontext/table
control "a receiver that needs nothing has no state" internal/appcontext/table/unbound_test.go \
    's/idle = true/idle = false/' \
    go test -count=1 ./internal/appcontext/table
control "a receiver that gives nothing of use is in the table" internal/appcontext/table/unbound_test.go \
    's/!useful\[st\] && \(len/!useful[st] \&\& (true || len/' \
    go test -count=1 ./internal/appcontext/table
control "a method gives no receiver of another type" internal/appcontext/table/unbound_test.go \
    's/if nameOf\(results\.At\(0\)\.Type\(\)\) == on\.of \{/if true {/' \
    go test -count=1 ./internal/appcontext/table
control "a random text may be empty" internal/appcontext/table/source_test.go \
    's/\"crypto\/rand\.Text\"/\"crypto\/rand.Read\"/' \
    go test -count=1 ./internal/appcontext/table
control "a number that is counted up stays as it was" internal/appcontext/table/source_test.go \
    's/\t\tw\.set\(stmt\.X, value\{\}\)\n//' \
    go test -count=1 ./internal/appcontext/table
control "a number that is subtracted from is the difference" internal/appcontext/table/source_test.go \
    's/if stmt\.Tok != token\.ASSIGN && stmt/if stmt.Tok == token.ASSIGN \&\& stmt/' \
    go test -count=1 ./internal/appcontext/table
control --in-place "the receivers' table lacks a constructor" internal/appcontext/table/unbound.go \
    's/\t\"go\.laravel\.com\/db\.TableSub\":[^\n]*\n//' \
    go test -count=1 ./internal/appcontext/table
control --in-place "the receivers' table has another name than the framework" internal/appcontext/table/unbound.go \
    's/(Cache\)\.Has\": +)\"cache\.Memo\"/$1\"cache.Has\"/' \
    sh -c 'cd testdata && go test -count=1 -run TestEachReceiverWithoutAnApplicationPanics ./oracle'
control --in-place "a method of a receiver isn't called" testdata/oracle/appcontext_unbound_test.go \
    's/\t\"\(\*go\.laravel\.com\/db\.Query\)\.Distinct\":[^\n]*\n//' \
    sh -c 'cd testdata && go test -count=1 -run TestEachReceiverWithoutAnApplicationPanics ./oracle'
control --in-place "the returned functions' table has another name than the framework" internal/appcontext/table/unbound.go \
    's/\"laravel\.OnceFor\"/\"laravel.Once\"/' \
    sh -c 'cd testdata && go test -count=1 -run TestEachReturnedFunctionPanics ./oracle'
control "a receiver in a variable isn't followed" internal/appcontext/receiver/receiver.go \
    's/return ast\.Unparen\(r\.roots\.Kept\(v\)\)/_ = v\n\n\treturn e/' \
    go test -count=1 ./appcontext
control "a constructor with a name that isn't constant has one" internal/appcontext/receiver/receiver.go \
    's/; ok && r\.named\(call\) \{/; ok {/' \
    go test -count=1 ./appcontext
control "an empty name of a store is one" internal/appcontext/receiver/receiver.go \
    's/constant\.StringVal\(value\) == \"\"/constant.StringVal(value) == \"-\"/' \
    go test -count=1 ./appcontext
control "any method gives what it was called on" internal/appcontext/receiver/receiver.go \
    's/return table\.Unbound\[(r\.state\(calledOn\(call\)\))\]\.Gives\[fn\.FullName\(\)\]/return $1/' \
    go test -count=1 ./appcontext
control "a query's method with a type argument has no receiver" internal/appcontext/receiver/receiver.go \
    's/\t\tfun = index\.X\n/\t\t_ = index.X\n/' \
    go test -count=1 ./appcontext
control "a function that laravel.Once returned isn't followed" internal/appcontext/receiver/receiver.go \
    's/\t\treturn name, why, ok\n\t\}/\t\treturn name, why, false\n\t}/' \
    go test -count=1 ./appcontext
control "a method needs the application on any receiver" internal/appcontext/receiver/receiver.go \
    's/state := r\.state\(calledOn\(call\)\)/state := "go.laravel.com\/db.Table"/' \
    go test -count=1 ./appcontext
control --in-place "a query without an application has no want" testdata/appcontext/unbound/unbound.go \
    's/(First\(context\.Background\(\)\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAContextWithoutTheApplicationPanics ./oracle'
control --in-place "a query on a connection of its own has a want" testdata/appcontext/unbound/fine.go \
    's/(On\(Conn\)\.Count\(context\.Background\(\)\) \},)/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestAContextWithoutTheApplicationPanics ./oracle'
control "the application context page shows a report the analyzer doesn't give" docs/app-context.md \
    's/<code>date\.Now needs/<code>date.Today needs/' \
    go test -count=1 -run TestDocsExamplesReportWhatTheDocsSay ./internal/readme
control "a notifiable in an interface can't receive a channel" internal/event/channel/channel.go \
    's/types\.IsInterface\(t\) \|\| //' \
    go test -count=1 ./notification
control "a notification.Routes can't receive a channel" internal/event/channel/channel.go \
    's/jobtype\.Spell\(t\) == Notification\+"\.Routes" \|\| //' \
    go test -count=1 ./notification
control "a method of a notifiable counts with any signature" internal/event/channel/channel.go \
    's/jobtype\.Signature\(t, c\.Method\) == "\(\) "\+c\.Route/jobtype.Signature(t, c.Method) != ""/' \
    go test -count=1 ./notification
control "a channel takes another route than the framework's" internal/event/channel/channel.go \
    's/Method: "SMSNumber", Route: "string"/Method: "SMSNumber", Route: "int"/' \
    go test -count=1 -run TestChannelsAreTheFrameworks ./internal/event/channel
control "a channel that laravel.New registers isn't listed" internal/event/channel/channel.go \
    's/\t\{Name: "slack"[^\n]*\n//' \
    go test -count=1 -run TestListedAreRegistered ./internal/event/channel
control "a method that takes many notifiables is a notification's" internal/event/message/message.go \
    's/!sig\.Variadic\(\) && //' \
    go test -count=1 ./notification
control "a function called Messages is a notification's" internal/event/message/message.go \
    's/sig\.Recv\(\) != nil && //' \
    go test -count=1 ./notification
control "a method of another name is a notification's" internal/event/message/message.go \
    's/fn\.Name\(\) == "Messages" && //' \
    go test -count=1 ./notification
control "a method without a context is a notification's" internal/event/message/message.go \
    's/jobtype\.Spell\(params\.At\(0\)\.Type\(\)\) == "context\.Context" &&/true \&\&/' \
    go test -count=1 ./notification
control "a method that returns other messages is a notification's" internal/event/message/message.go \
    's/jobtype\.Spell\(results\.At\(0\)\.Type\(\)\) == channel\.Notification\+"\.Messages" && //' \
    go test -count=1 ./notification
control "a method without an error is a notification's" internal/event/message/message.go \
    's/ && jobtype\.Spell\(results\.At\(1\)\.Type\(\)\) == "error"//' \
    go test -count=1 ./notification
control "a value in a list with an index isn't read" internal/event/message/message.go \
    's/elt = entry\.Value\n/_ = entry\n/' \
    go test -count=1 ./notification
control "messages beside an error are sent" internal/event/message/message.go \
    's/ \|\| !c\.pass\.TypesInfo\.Types\[ret\.Results\[1\]\]\.IsNil\(\)//' \
    go test -count=1 ./notification
control "a function literal's return is the method's" internal/event/message/message.go \
    's/(_, ok := n\.\(\*ast\.FuncLit\); ok) \{/$1 \&\& false {/' \
    go test -count=1 ./notification
control "messages that start again keep their first values" internal/event/message/message.go \
    's/\t\t\tb = read\(value\)\n/\t\t\tif b.mail == nil {\n\t\t\t\tb = read(value)\n\t\t\t}\n/' \
    go test -count=1 ./notification
control "an email that is replaced is sent" internal/event/message/message.go \
    's/\t\t\tb\.mail = value\n/\t\t\tif b.mail == nil {\n\t\t\t\tb.mail = value\n\t\t\t}\n/' \
    go test -count=1 ./notification
control "a list that is replaced is sent" internal/event/message/message.go \
    's/b\.channels = elements\(value\)/b.channels = append(b.channels, elements(value)...)/' \
    go test -count=1 ./notification
control "a function that isn't append appends" internal/event/message/message.go \
    's/info\.Types\[call\.Fun\]\.IsBuiltin\(\) && //' \
    go test -count=1 ./notification
control "an append to another list keeps the variable's" internal/event/message/message.go \
    's/ && field\(call\.Args\[0\], "Channels"\) \{/ {/' \
    go test -count=1 ./notification
control "a variable's declaration isn't read" internal/event/message/message.go \
    's/assign\(n\.Names\[i\], value\)/_, _ = i, value/' \
    go test -count=1 ./notification
control "a value that is only returned with an error is sent" internal/event/message/message.go \
    's/if !c\.reaches\(body, n, v\) \{/if !c.reaches(body, n, v) \&\& false {/' \
    go test -count=1 ./notification
control "a return doesn't end the statements after a value" internal/event/message/message.go \
    's/found \|\| ends \{/found || ends \&\& false {/' \
    go test -count=1 ./notification
control "a case of a switch has no statements of its own" internal/event/message/message.go \
    's/case \*ast\.CaseClause:\n\t\t\tlists = append\(lists, around\.Body\)/case *ast.CaseClause:/' \
    go test -count=1 ./notification
control "a case of a select has no statements of its own" internal/event/message/message.go \
    's/case \*ast\.CommClause:\n\t\t\tlists = append\(lists, around\.Body\)/case *ast.CommClause:/' \
    go test -count=1 ./notification
control "a list given with ... is a message" internal/event/message/message.go \
    's/if call\.Ellipsis == token\.NoPos \{/if call.Ellipsis >= token.NoPos {/' \
    go test -count=1 ./notification
control "a variable that another function gets keeps its value" internal/event/message/message.go \
    's/obj == v && !followed\[id\]/obj == v \&\& !followed[id] \&\& false/' \
    go test -count=1 ./notification
control "an email that is nil is sent" internal/event/message/message.go \
    's/!info\.Types\[b\.mail\]\.IsNil\(\) && //' \
    go test -count=1 ./notification
control "an email in an interface isn't nil" internal/event/message/message.go \
    's/ && !types\.IsInterface\(info\.TypeOf\(b\.mail\)\)//' \
    go test -count=1 ./notification
control "a nil has a channel" internal/event/message/message.go \
    's/message\.IsNil\(\) \|\| //' \
    go test -count=1 ./notification
control "a pointer to a message has the message's channel" internal/event/message/message.go \
    's/spelled == "\*"\+ch\.Message && /false \&\& /' \
    go test -count=1 ./notification
control "a channel of the package for a pointer isn't seen" internal/event/message/message.go \
    's/ && !c\.hasChannel\(spelled\)//' \
    go test -count=1 ./notification
control "a channel for one pointer sends another" internal/event/message/message.go \
    's/jobtype\.Spell\(instance\.TypeArgs\.At\(2\)\) == spelled/jobtype.Spell(instance.TypeArgs.At(2)) != ""/' \
    go test -count=1 ./notification
control "any generic function makes a channel" internal/event/message/message.go \
    's/fn\.FullName\(\) == channel\.Notification\+"\.NewChannel" && /fn != nil \&\& /' \
    go test -count=1 ./notification
control "a method that the package calls is only sent" internal/event/message/message.go \
    's/fn\.Origin\(\) == c\.method/fn == c.method/' \
    go test -count=1 ./notification
control "a test that calls a method hides its report" internal/event/message/message.go \
    's/"_test\.go"/"_none.go"/' \
    go test -count=1 ./notification
control "a route in an interface has a type" internal/event/route/route.go \
    's/types\.IsInterface\(t\) \|\| //' \
    go test -count=1 ./notification
control "a route without a constant name is read" internal/event/route/route.go \
    's/if key == nil \{/if key == nil \&\& false {/' \
    go test -count=1 ./notification
control "any map holds routes" internal/event/route/route.go \
    's/!= channel\.Notification\+"\.Routes"/== ""/' \
    go test -count=1 ./notification
control --in-place "a notification that can't be delivered has no want" testdata/event/channel/channel.go \
    's/(sms\.Text\{Body: n\.Body\}\}\}, nil) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestANotificationThatCantBeDeliveredPanics ./oracle'
control --in-place "a notification that is sent has a want" testdata/event/channel/channel.go \
    's/(func \(ToPointer\) Messages[^\n]*)/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestANotificationThatCantBeDeliveredPanics ./oracle'
control "the events page shows a report the analyzer doesn't give" docs/events.md \
    's/<code>no channel sends \*sms\.Text/<code>no channel sends sms.Text/' \
    go test -count=1 -run TestDocsExamplesReportWhatTheDocsSay ./internal/readme
# The jobs and callbacks that the queue stores as JSON.
control "a type that encodes itself never does" internal/json/encode/encode.go \
    's/if has\(t, marshalMethods\) \{/if false {/' \
    go test -count=1 ./internal/json/encode
control "a type has no marshal method of its pointer" internal/json/encode/encode.go \
    's/types\.NewMethodSet\(types\.NewPointer\(t\)\)/types.NewMethodSet(t)/' \
    go test -count=1 ./internal/json/encode
control "an array without elements has one" internal/json/encode/encode.go \
    's/if u\.Len\(\) > 0 \{/if u.Len() >= 0 {/' \
    go test -count=1 ./internal/json/encode
control "a field that a value may leave out is always there" internal/json/encode/encode.go \
    's/if f\.optional \{/if false {/' \
    go test -count=1 ./internal/json/encode
control "a time.Duration is a number" internal/json/encode/encode.go \
    's/if isDuration\(t\) \|\| hasNoForm\(t\) \{/if hasNoForm(t) {/' \
    go test -count=1 ./internal/json/encode
control "any int64 is a time.Duration" internal/json/encode/encode.go \
    's/return types\.TypeString\(types\.Unalias\(t\), nil\) == "time\.Duration"/return types.Identical(t.Underlying(), types.Typ[types.Int64])/' \
    go test -count=1 ./internal/json/encode
control "a func has a form in JSON" internal/json/encode/encode.go \
    's/case \*types\.Chan, \*types\.Signature:/case *types.Chan:/' \
    go test -count=1 ./internal/json/encode
control "a chan has a form in JSON" internal/json/encode/encode.go \
    's/case \*types\.Chan, \*types\.Signature:/case *types.Signature:/' \
    go test -count=1 ./internal/json/encode
control "a complex number has a form in JSON" internal/json/encode/encode.go \
    's/u\.Info\(\)&types\.IsComplex != 0 \|\| //' \
    go test -count=1 ./internal/json/encode
control "an unsafe.Pointer has a form in JSON" internal/json/encode/encode.go \
    's/ \|\| u\.Kind\(\) == types\.UnsafePointer//' \
    go test -count=1 ./internal/json/encode
control "a field tagged - is encoded" internal/json/encode/encode.go \
    's/if tag == "-" \{/if false {/' \
    go test -count=1 ./internal/json/encode
control "an unexported field may have a json tag" internal/json/encode/encode.go \
    's/\t\t\t\tif hasTag \{/\t\t\t\tif false \&\& hasTag {/' \
    go test -count=1 ./internal/json/encode
control "an unexported field isn't left out" internal/json/encode/encode.go \
    's/if !v\.Exported\(\) && !v\.Embedded\(\) \{/if false {/' \
    go test -count=1 ./internal/json/encode
control "a tag that isn't read is taken as it is" internal/json/encode/encode.go \
    's/if !ok \{\n(\t+)return nil, nil/if false \&\& !ok {\n$1return nil, nil/' \
    go test -count=1 ./internal/json/encode
control "an embedded field may have any type" internal/json/encode/encode.go \
    's/return nil, refuse\(nameless\(v\), "embedded Go struct field[^\n]*/return nil, nil/' \
    go test -count=1 ./internal/json/encode
control "an embedded field may have options" internal/json/encode/encode.go \
    's/if o\.set \{/if false {/' \
    go test -count=1 ./internal/json/encode
control "an embedded type may encode itself" internal/json/encode/encode.go \
    's/if has\(inner, marshalMethods\) \|\| /if /' \
    go test -count=1 ./internal/json/encode
control "an embedded type may decode itself" internal/json/encode/encode.go \
    's/ \|\| has\(inner, unmarshalMethods\) \{/ {/' \
    go test -count=1 ./internal/json/encode
control "a struct in an embedded one isn't read" internal/json/encode/encode.go \
    's/again := seen\.Set\(inner, true\) != nil/_, again := seen.Set(inner, true), true/' \
    go test -count=1 ./internal/json/encode
control "an embedded pointer to a stored struct is never nil" internal/json/encode/encode.go \
    's/e\.optional \|\| inner != f\.typ/e.optional/' \
    go test -count=1 ./internal/json/encode
control "a struct in an embedded pointer is always there" internal/json/encode/encode.go \
    's/e\.optional \|\| inner != f\.typ/inner != f.typ/' \
    go test -count=1 ./internal/json/encode
control "a field of an embedded pointer is always there" internal/json/encode/encode.go \
    's/e\.optional \|\| o\.omitzero/o.omitzero/' \
    go test -count=1 ./internal/json/encode
control "omitzero leaves no field out" internal/json/encode/encode.go \
    's/e\.optional \|\| o\.omitzero/e.optional/' \
    go test -count=1 ./internal/json/encode
control "a string option passes on any field" internal/json/encode/encode.go \
    's/if f\.misquoted \{/if false {/' \
    go test -count=1 ./internal/json/encode
control "a string option comes before omitzero" internal/json/encode/encode.go \
    's/if f\.optional \{\n/if f.optional \&\& !f.misquoted {\n/' \
    go test -count=1 ./internal/json/encode
control "a string option fails a type that encodes itself" internal/json/encode/encode.go \
    's/if has\(t, marshalMethods\) \{\n\t\treturn true/if false {\n\t\treturn true/' \
    go test -count=1 ./internal/json/encode
control "a string option passes on a time.Time" internal/json/encode/encode.go \
    's/ == "time\.Time"/ == "time.Tim"/' \
    go test -count=1 ./internal/json/encode
control "a string option fails a type parameter" internal/json/encode/encode.go \
    's/\(\*types\.TypeParam\); ok \{/(*types.TypeParam); ok \&\& false {/' \
    go test -count=1 ./internal/json/encode
control "a string option passes on a bool" internal/json/encode/encode.go \
    's/u\.Info\(\)&types\.IsBoolean == 0 && //' \
    go test -count=1 ./internal/json/encode
control "a string option passes on a string" internal/json/encode/encode.go \
    's/ && \(u\.Info\(\)&types\.IsString == 0 \|\| omitempty\)//' \
    go test -count=1 ./internal/json/encode
control "a string option fails a string that is left out" internal/json/encode/encode.go \
    's/types\.IsString == 0 \|\| omitempty/types.IsString == 0/' \
    go test -count=1 ./internal/json/encode
control "a string option passes on a struct" internal/json/encode/encode.go \
    's/case \*types\.Struct:\n\t\treturn false/case *types.Struct:\n\t\treturn true/' \
    go test -count=1 ./internal/json/encode
control "a string option passes on an array with omitempty" internal/json/encode/encode.go \
    's/return omitempty && u\.Len\(\) == 0/return omitempty/' \
    go test -count=1 ./internal/json/encode
control "a string option passes on an array without elements" internal/json/encode/encode.go \
    's/return omitempty && u\.Len\(\) == 0/return u.Len() == 0/' \
    go test -count=1 ./internal/json/encode
control "a string option passes on a list" internal/json/encode/encode.go \
    's/case \*types\.Slice, \*types\.Map, /case *types.Map, /' \
    go test -count=1 ./internal/json/encode
control "a string option passes on a map" internal/json/encode/encode.go \
    's/case \*types\.Slice, \*types\.Map, /case *types.Slice, /' \
    go test -count=1 ./internal/json/encode
control "a string option passes on an interface" internal/json/encode/encode.go \
    's/(\*types\.Map), \*types\.Interface:/$1:/' \
    go test -count=1 ./internal/json/encode
control "a string option fails a list that is left out" internal/json/encode/encode.go \
    's/(\*types\.Interface:\n\t\treturn )omitempty/$1false/' \
    go test -count=1 ./internal/json/encode
control "omitempty leaves a field out" internal/json/encode/encode.go \
    's/case "omitzero":/case "omitzero", "omitempty":/; s/case "omitempty":/case "omitted":/' \
    go test -count=1 ./internal/json/encode
control "two fields of a struct may have one JSON name" internal/json/encode/encode.go \
    's/if other, ok := names\[f\.name\]; ok \{/if other, ok := names[f.name]; ok \&\& false {/' \
    go test -count=1 ./internal/json/encode
control "a field without a name in its tag has none" internal/json/encode/encode.go \
    's/\t\t\t\tf\.name = v\.Name\(\)/\t\t\t\t_ = f.name/' \
    go test -count=1 ./internal/json/encode
control "a deeper field of one JSON name stays" internal/json/encode/encode.go \
    's/return len\(f\.index\) < len\(g\.index\)/return false/' \
    go test -count=1 ./internal/json/encode
control "two embedded fields of one JSON name stay" internal/json/encode/encode.go \
    's/return f\.named \|\| !g\.named/return f.named/' \
    go test -count=1 ./internal/json/encode
control "two embedded fields of one JSON name in their tags stay" internal/json/encode/encode.go \
    's/return f\.named \|\| !g\.named/return !g.named/' \
    go test -count=1 ./internal/json/encode
control "a JSON name of a tag gives way to a field's own" internal/json/encode/encode.go \
    's/return f\.named \|\| !g\.named/return true/' \
    go test -count=1 ./internal/json/encode
control "a field hides itself" internal/json/encode/encode.go \
    's/ && !slices\.Equal\(g\.index, f\.index\)//' \
    go test -count=1 ./internal/json/encode
control "an embedded struct's fields come last" internal/json/encode/encode.go \
    's/return slices\.Compare\(f\.index, g\.index\)/return len(f.index) - len(g.index)/' \
    go test -count=1 ./internal/json/encode
control "a struct with only unexported fields encodes" internal/json/encode/encode.go \
    's/if s\.NumFields\(\) > 0 && !tagged/if false \&\& !tagged/' \
    go test -count=1 ./internal/json/encode
control "a struct without fields doesn't encode" internal/json/encode/encode.go \
    's/if s\.NumFields\(\) > 0 && !tagged/if !tagged/' \
    go test -count=1 ./internal/json/encode
control "a struct whose fields are all tagged - doesn't encode" internal/json/encode/encode.go \
    's/ && !tagged && !encodes/ \&\& !encodes/' \
    go test -count=1 ./internal/json/encode
control "a format option passes" internal/json/encode/encode.go \
    's/if unsupported != nil \{/if false {/' \
    go test -count=1 ./internal/json/encode
control "a format option comes before another mistake in the struct" internal/json/encode/encode.go \
    's/unsupported = refuse\(/return nil, refuse(/' \
    go test -count=1 ./internal/json/encode
control "the last format option is the one that fails" internal/json/encode/encode.go \
    's/if o\.format && unsupported == nil \{/if o.format {/' \
    go test -count=1 ./internal/json/encode
control "a format in quotes isn't read" internal/json/encode/encode.go \
    's/\|\x27\[\^\x27\\\\\\n\]\+\x27\)/)/' \
    go test -count=1 ./internal/json/encode
control "an option that json/v2 doesn't know isn't read" internal/json/encode/encode.go \
    's/if !identifierRE\.MatchString\(option\) \|\| /if true || /' \
    go test -count=1 ./internal/json/encode
control "an option that looks like one of json/v2's is unknown to it" internal/json/encode/encode.go \
    's/known := \[\]string\{[^\n]*\}/known := []string{}/' \
    go test -count=1 ./internal/json/encode
control "an option with a space is unknown to json/v2" internal/json/encode/encode.go \
    's/if !identifierRE\.MatchString\(option\) \|\| /if /' \
    go test -count=1 ./internal/json/encode
control "an option may be given twice" internal/json/encode/encode.go \
    's/if given\[key\] \|\| o\.format \{/if o.format {/' \
    go test -count=1 ./internal/json/encode
control "an option may come after a format" internal/json/encode/encode.go \
    's/if given\[key\] \|\| o\.format \{/if given[key] {/' \
    go test -count=1 ./internal/json/encode
control "a name in a tag may have quotes" internal/json/encode/encode.go \
    's/strings\.ContainsAny\(name, [^\n]*?\) \|\| !utf8/!utf8/' \
    go test -count=1 ./internal/json/encode
control "a tag may have invalid UTF-8" internal/json/encode/encode.go \
    's/!utf8\.ValidString\(tag\)/!utf8.ValidString("")/' \
    go test -count=1 ./internal/json/encode
control "an embed option passes on any field" internal/json/encode/encode.go \
    's/if o\.embed \{/if false {/' \
    go test -count=1 ./internal/json/encode
control "an unexported embedded field with a JSON name may have any type" internal/json/encode/encode.go \
    's/return nil, refuse\(nameless\(v\), "Go struct field %s is not exported", v\.Name\(\)\)/return nil, nil/' \
    go test -count=1 ./internal/json/encode
control "an unexported embedded field with a JSON name isn't read" internal/json/encode/encode.go \
    's/if has\(inner, marshalMethods\) (\|\| has\(inner, unmarshalMethods\) \|\| o)/if true || has(inner, marshalMethods) $1/' \
    go test -count=1 ./internal/json/encode
control "an unexported embedded field may encode itself" internal/json/encode/encode.go \
    's/if has\(inner, marshalMethods\) (\|\| has\(inner, unmarshalMethods\) \|\| o)/if false $1/' \
    go test -count=1 ./internal/json/encode
control "an unexported embedded field may decode itself" internal/json/encode/encode.go \
    's/ \|\| has\(inner, unmarshalMethods\) \|\| o/ || o/' \
    go test -count=1 ./internal/json/encode
control "an unexported embedded field may tell that it is zero" internal/json/encode/encode.go \
    's/ \|\| o\.omitzero && has\(inner, \[\]string\{"IsZero"\}\)//' \
    go test -count=1 ./internal/json/encode
control "an IsZero method counts without omitzero" internal/json/encode/encode.go \
    's/o\.omitzero && has\(inner, \[\]string/has(inner, []string/' \
    go test -count=1 ./internal/json/encode
control "a refused struct is the one around it" internal/json/encode/encode.go \
    's/return &Failure\{e\.path, e\.typ, /return \&Failure{e.path, t, /' \
    go test -count=1 ./internal/json/encode
control "a report names only the last field" internal/json/encode/encode.go \
    's/strings\.TrimPrefix\(e\.path\+"\."\+v\.Name\(\), "\."\)/v.Name()/' \
    go test -count=1 ./jsontype
control "a report on a job tells to take out a field" internal/json/encode/encode.go \
    's/case f\.path == "" \|\| isElement\(f\.path\):/case isElement(f.path):/' \
    go test -count=1 ./jsontype
control "an element of a job is a field" internal/json/encode/encode.go \
    's/if isElement\(path\) \{/if false {/' \
    go test -count=1 ./jsontype
control "a report on an element tells to take out a field" internal/json/encode/encode.go \
    's/case f\.path == "" \|\| isElement\(f\.path\):/case f.path == "":/' \
    go test -count=1 ./jsontype
control "a listed job is encoded" internal/json/job/job.go \
    's/job\.How != dispatch\.Listed && //' \
    go test -count=1 ./jsontype
control "a job that can't run is encoded" internal/json/job/job.go \
    's/jobtype\.IsJob\(job\.Type\)/(true || jobtype.IsJob(job.Type))/' \
    go test -count=1 ./jsontype
control "callbacks aren't encoded" internal/json/job/job.go \
    's/range dispatch\.Callbacks\(pass\)/range dispatch.Callbacks(pass)[:0]/' \
    go test -count=1 ./jsontype
control "a callback that can't be called is encoded" internal/json/job/job.go \
    's/if handle\.IsCallback\(callback\.Type\) \{/if true || handle.IsCallback(callback.Type) {/' \
    go test -count=1 ./jsontype
control "a job that can't be encoded and whose words aren't known is reported" internal/json/stored/stored.go \
    's/words != ""/words != "" || true/' \
    go test -count=1 ./jsontype
control "a pointer to a job is never nil" internal/json/stored/stored.go \
    's/!ok \|\| address\.Op/false \&\& !ok || false \&\& address.Op/' \
    go test -count=1 ./jsontype
control "a pointer that a chan gives is never nil" internal/json/stored/stored.go \
    's/address\.Op != token\.AND/address.Op != token.AND \&\& false/' \
    go test -count=1 ./jsontype
control "a pointer to a job isn't read" internal/json/stored/stored.go \
    's/return pointer\.Elem\(\)/_ = pointer\n\n\treturn t/' \
    go test -count=1 ./jsontype
control "a job with a model is encoded as it is" internal/json/job/job.go \
    's/case !models:/case true || !models:/' \
    go test -count=1 ./jsontype
control "a job's model is encoded" internal/json/job/job.go \
    's/f\.Name\(\), unknown, false/f.Name(), f.Type(), false/' \
    go test -count=1 ./jsontype
control "the key of a job's model is an interface" internal/json/job/job.go \
    's/unknown := types\.NewTypeParam\([^\n]*/_ = token.NoPos\n\tunknown := types.NewInterfaceType(nil, nil)/' \
    go test -count=1 ./jsontype
control "a queue tag may have any words" internal/json/job/job.go \
    's/what != "model" \|\|/what == "" ||/' \
    go test -count=1 ./jsontype
control "a model field may be unexported" internal/json/job/job.go \
    's/ \|\| !f\.Exported\(\) \|\| f\.Embedded\(\)/ || f.Embedded()/' \
    go test -count=1 ./jsontype
control "a model field may be embedded" internal/json/job/job.go \
    's/ \|\| !f\.Exported\(\) \|\| f\.Embedded\(\)/ || !f.Exported()/' \
    go test -count=1 ./jsontype
control "a job may embed a struct beside a model" internal/json/job/job.go \
    's/case embeds:/case false \&\& embeds:/' \
    go test -count=1 ./jsontype
control "a job with a model keeps its unexported fields" internal/json/job/job.go \
    's/case !f\.Exported\(\):/case false \&\& !f.Exported():/' \
    go test -count=1 ./jsontype
control "a function that takes callbacks isn't read" internal/queue/dispatch/dispatch.go \
    's/\tbatch \+ "Catch": [^\n]*\n//' \
    go test -count=1 ./internal/queue/dispatch
control "a slice of callbacks is the callbacks in it" internal/queue/dispatch/dispatch.go \
    's/(batch \+ "Then": +)\{0, Called\}/$1\{0, Several}/' \
    go test -count=1 ./jsontype
control --in-place "a dispatch that can't be encoded has no want" testdata/json/encode/encode.go \
    's/(Dispatch\(ctx, Retry\{\}\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAJobThatCantEncodeFails ./oracle'
control --in-place "a dispatch that is encoded has a want" testdata/json/encode/encode.go \
    's/(Dispatch\(ctx, Empty\{\}\))/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestAJobThatCantEncodeFails ./oracle'
control --in-place "a report names another type than the framework fails on" testdata/json/encode/encode.go \
    's/field Lock of type sync\\\.Mutex/field Lock of type sync\\.RWMutex/' \
    sh -c 'cd testdata && go test -count=1 -run TestAJobThatCantEncodeFails ./oracle'
control --in-place "a callback has the words of a job" testdata/json/encode/encode.go \
    's/with the callback (encode\\\.Report)/of $1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAJobThatCantEncodeFails ./oracle'
control "the JSON page shows a report the analyzer doesn't give" docs/json.md \
    's/use an int64 instead/use an int instead/' \
    go test -count=1 -run TestDocsExamplesReportWhatTheDocsSay ./internal/readme
control "generated types pass with an array without elements" internal/json/encode/encode.go \
    's/if u\.Len\(\) > 0 \{/if u.Len() >= 0 {/' \
    go test -tags leanmodel -count=1 -run TestFindAgreesWithLean ./internal/json/encode
control "generated types pass with each field always there" internal/json/encode/encode.go \
    's/if f\.optional \{/if false {/' \
    go test -tags leanmodel -count=1 -run TestFindAgreesWithLean ./internal/json/encode
control --lean "the Lean model encodes every type" proof/Main.lean \
    's/\| "refused" => return \.refused\n  \| "wraps"/| "refused" => return .leaf\n  | "wraps"/' \
    go test -tags leanmodel -count=1 -run TestFindAgreesWithLean ./internal/json/encode
# What a job is read back from, and what a workflow stores.
control "a type that writes text for itself decodes" internal/json/decode/decode.go \
    's/if encode\.Itself\(t\) \{/if false {/' \
    go test -count=1 ./internal/json/decode
control "a type with MarshalJSONTo writes text" internal/json/decode/decode.go \
    's/methods\.Lookup\(nil, "MarshalJSONTo"\) != nil \|\| //' \
    go test -count=1 ./internal/json/decode
control "a type with MarshalJSON writes text" internal/json/decode/decode.go \
    's/ \|\| methods\.Lookup\(nil, "MarshalJSON"\) != nil//' \
    go test -count=1 ./internal/json/decode
control "a method that writes text has any signature" internal/json/decode/decode.go \
    's/types\.Identical\(method\.Type\(\), signature\)/signature != nil/' \
    go test -count=1 ./internal/json/decode
control "AppendText writes no text" internal/json/decode/decode.go \
    's/\t\t"AppendText":[^\n]*\n//' \
    go test -count=1 ./internal/json/decode
control "UnmarshalJSONFrom reads no text" internal/json/decode/decode.go \
    's/"UnmarshalJSONFrom", //' \
    go test -count=1 ./internal/json/decode
control "UnmarshalJSON reads no text" internal/json/decode/decode.go \
    's/"UnmarshalJSON", //' \
    go test -count=1 ./internal/json/decode
control "UnmarshalText reads no text" internal/json/decode/decode.go \
    's/, "UnmarshalText"\}/}/' \
    go test -count=1 ./internal/json/decode
control "a string takes no text" internal/json/decode/decode.go \
    's/u\.Info\(\)&types\.IsString != 0/false/' \
    go test -count=1 ./internal/json/decode
control "a slice of bytes takes no text" internal/json/decode/decode.go \
    's/case \*types\.Slice:\n\t\telem = u\.Elem\(\)/case *types.Slice:\n\t\treturn false/' \
    go test -count=1 ./internal/json/decode
control "an array of bytes takes no text" internal/json/decode/decode.go \
    's/case \*types\.Array:\n\t\telem = u\.Elem\(\)/case *types.Array:\n\t\treturn false/' \
    go test -count=1 ./internal/json/decode
control "any list takes text" internal/json/decode/decode.go \
    's/basic\.Kind\(\) == types\.Uint8/basic != nil/' \
    go test -count=1 ./internal/json/decode
control "an array without elements has one to decode" internal/json/decode/decode.go \
    's/if u\.Len\(\) > 0 \{/if u.Len() >= 0 {/' \
    go test -count=1 ./internal/json/decode
control "a field that a value may leave out is decoded" internal/json/decode/decode.go \
    's/f\.Optional \|\| //' \
    go test -count=1 ./internal/json/decode
control "a field with a string option takes no text" internal/json/decode/decode.go \
    's/ \|\| f\.Quoted//' \
    go test -count=1 ./internal/json/decode
control "omitempty leaves nothing out of what is decoded" internal/json/encode/encode.go \
    's/f\.optional \|\| f\.omitempty/f.optional/' \
    go test -count=1 ./internal/json/decode
control "a report on what can't be decoded names only the last field" internal/json/decode/decode.go \
    's/encode\.Join\(path, f\.Path\)/f.Path/' \
    go test -count=1 ./jsontype
control "an element is a field of what holds it" internal/json/encode/encode.go \
    's/ \|\| strings\.HasPrefix\(inner, "\["\)//' \
    go test -count=1 ./jsontype
control "a value in an interface has a field without a name" internal/json/encode/encode.go \
    's/path == "" \|\| inner == "" \|\|/path == "" ||/' \
    go test -count=1 ./jsontype
control "a value has a name before its fields" internal/json/encode/encode.go \
    's/if path == "" \|\| inner/if inner/' \
    go test -count=1 ./jsontype
control "a pointer to a struct has no fields on the way" internal/json/encode/encode.go \
    's/\t\tt = pointer\.Elem\(\)/\t\t_ = pointer/' \
    go test -count=1 ./jsontype
control "the key of a job's model holds the model" internal/json/given/given.go \
    's/\(\*types\.TypeParam\); !ok \{/(*types.TypeParam); ok || !ok {/' \
    go test -count=1 ./jsontype
control "a value from a chan is a pointer to a literal" internal/json/given/given.go \
    's/ok && address\.Op == token\.AND/ok \&\& address.Op != token.NOT/' \
    go test -count=1 ./jsontype
control "a pointer in a job isn't read" internal/json/given/given.go \
    's/t = pointer\.Elem\(\)\n\t\}\n\tliteral/_ = pointer\n\t}\n\tliteral/' \
    go test -count=1 ./jsontype
control "a literal of a type that encodes itself is read" internal/json/given/given.go \
    's/ \|\| encode\.Itself\(t\) \|\| decode/ || decode/' \
    go test -count=1 ./jsontype
control "a literal of a type that decodes itself is read" internal/json/given/given.go \
    's/ \|\| decode\.Itself\(t\)//' \
    go test -count=1 ./jsontype
control "a slice in a job isn't read" internal/json/given/given.go \
    's/case \*types\.Slice:\n[^\n]*/case *types.Slice:/' \
    go test -count=1 ./jsontype
control "an array in a job isn't read" internal/json/given/given.go \
    's/case \*types\.Array:\n[^\n]*/case *types.Array:/' \
    go test -count=1 ./jsontype
control "a list with indexes is read" internal/json/given/given.go \
    's/\(\*ast\.KeyValueExpr\); ok \{\n\t\t\treturn/(*ast.KeyValueExpr); false \&\& ok {\n\t\t\treturn/' \
    go test -count=1 ./jsontype
control "a job with a tag that isn't read loses a field" internal/json/given/given.go \
    's/if len\(stored\) == 0 \{/if false {/' \
    go test -count=1 ./jsontype
control "an embedded struct is a field that is lost" internal/json/given/given.go \
    's/case field\.Embedded\(\):/case false:/' \
    go test -count=1 ./jsontype
control "a field tagged - is lost" internal/json/given/given.go \
    's/!= "-" && r\.found/!= "x" \&\& r.found/' \
    go test -count=1 ./jsontype
control "a report names the last field that is lost" internal/json/given/given.go \
    's/r\.found\.Lost == nil && //' \
    go test -count=1 ./jsontype
control "a zero is lost" internal/json/given/given.go \
    's/ && !r\.zero\(field\.Type\(\), value\)//' \
    go test -count=1 ./jsontype
control "a field that isn't stored is read" internal/json/given/given.go \
    's/case k >= 0 && /case /' \
    go test -count=1 ./jsontype
control "a field that may be left out is read" internal/json/given/given.go \
    's/ && !stored\[k\]\.Optional//' \
    go test -count=1 ./jsontype
control "an interface in an interface is a value" internal/json/given/given.go \
    's/types\.IsInterface\(concrete\) \|\| //' \
    go test -count=1 ./jsontype
control "a nil in an interface is a value" internal/json/given/given.go \
    's/ \|\| r\.info\.Types\[e\]\.IsNil\(\)//' \
    go test -count=1 ./jsontype
control "a pointer in an interface is never nil" internal/json/given/given.go \
    's/:= pointed\(e\); !ok \{/:= pointed(e); false \&\& !ok {/' \
    go test -count=1 ./jsontype
control "a pointer in an interface can't be encoded for what it points to" internal/json/given/given.go \
    's/concrete = pointer\.Elem\(\)/_ = pointer/' \
    go test -count=1 ./jsontype
control "a report names the last value that can't be encoded" internal/json/given/given.go \
    's/if r\.found\.Encode == nil \{/if true {/' \
    go test -count=1 ./jsontype
control "a report names the last value that can't be decoded" internal/json/given/given.go \
    's/r\.found\.Decode != nil \|\| //' \
    go test -count=1 ./jsontype
control "an interface without methods can't be decoded" internal/json/given/given.go \
    's/t\.Underlying\(\)\.\(\*types\.Interface\)\.Empty\(\) \|\| //' \
    go test -count=1 ./jsontype
control "a value that may write null can't be decoded" internal/json/given/given.go \
    's/ \|\| encode\.Itself\(concrete\) && !decode\.WritesText\(concrete\)//' \
    go test -count=1 ./jsontype
control "a value that writes text may write null" internal/json/given/given.go \
    's/ && !decode\.WritesText\(concrete\)//' \
    go test -count=1 ./jsontype
control "an empty list is lost" internal/json/given/given.go \
    's/return len\(literal\.Elts\) == 0/return len(literal.Elts) < 0/' \
    go test -count=1 ./jsontype
control "a list is a zero" internal/json/given/given.go \
    's/return len\(literal\.Elts\) == 0/return len(literal.Elts) >= 0/' \
    go test -count=1 ./jsontype
control "a nil is lost" internal/json/given/given.go \
    's/return tv\.IsNil\(\)/return false/' \
    go test -count=1 ./jsontype
control "a variable is a zero" internal/json/given/given.go \
    's/return tv\.IsNil\(\)/return true/' \
    go test -count=1 ./jsontype
control "an empty string is lost" internal/json/given/given.go \
    's/constant\.StringVal\(tv\.Value\) == ""/false/' \
    go test -count=1 ./jsontype
control "a false is lost" internal/json/given/given.go \
    's/return !constant\.BoolVal\(tv\.Value\)/return false/' \
    go test -count=1 ./jsontype
control "the number zero is lost" internal/json/given/given.go \
    's/constant\.Sign\(tv\.Value\) == 0/false/' \
    go test -count=1 ./jsontype
control "an element that can't be decoded is a field" internal/json/given/given.go \
    's/if strings\.HasSuffix\(path, "\]"\) \{/if strings.HasSuffix(path, "}") {/' \
    go test -count=1 ./jsontype
control "a report tells to declare a type that can't be decoded" internal/json/given/given.go \
    's/if alike && returns\(concrete\) \{/if alike {/' \
    go test -count=1 ./jsontype
control "a type that decodes itself is read for its fields" internal/json/decode/decode.go \
    's/if Itself\(t\) \{/if false {/' \
    go test -count=1 ./internal/json/decode
control "a field that can't be stored should be exported" internal/json/given/given.go \
    's/if Keeps\(field\.Type\(\)\) \{/if true {/' \
    go test -count=1 ./jsontype
control "a field that holds an interface with methods should be exported" internal/json/given/given.go \
    's/return i\.Empty\(\)/return i != nil/' \
    go test -count=1 ./jsontype
control "a type that can't be encoded is read back" internal/json/given/given.go \
    's/return encode\.Find\(t\) == nil && /return /' \
    go test -count=1 ./jsontype
control "a type that can't be decoded is read back" internal/json/given/given.go \
    's/ && decode\.Find\(t\) == nil//' \
    go test -count=1 ./jsontype
control "a type that only decodes itself is read back" internal/json/given/given.go \
    's/ && encode\.Itself\(t\) == decode\.Itself\(t\)//' \
    go test -count=1 ./jsontype
control "what a pointer or a list holds is always stored" internal/json/given/given.go \
    's/return keeps\(holder\.Elem\(\), seen\)/_ = holder\n\n\t\treturn true/' \
    go test -count=1 ./jsontype
control "a struct of zeros is lost" internal/json/given/given.go \
    's/if !r\.zero\(field\.Type\(\), element\) \{/if !r.zero(field.Type(), element) || true {/' \
    go test -count=1 ./jsontype
control "a struct is a zero" internal/json/given/given.go \
    's/if !r\.zero\(field\.Type\(\), element\) \{/if !r.zero(field.Type(), element) \&\& false {/' \
    go test -count=1 ./jsontype
control "an array of zeros is lost" internal/json/given/given.go \
    's/if !r\.zero\(u\.Elem\(\), element\) \{/if !r.zero(u.Elem(), element) || true {/' \
    go test -count=1 ./jsontype
control "an array is a zero" internal/json/given/given.go \
    's/if !r\.zero\(u\.Elem\(\), element\) \{/if !r.zero(u.Elem(), element) \&\& false {/' \
    go test -count=1 ./jsontype
control "an interface that holds a zero is nil" internal/json/given/given.go \
    's/if types\.IsInterface\(t\) \{\n\t\treturn r/if false {\n\t\treturn r/' \
    go test -count=1 ./jsontype
control "a pointer in a list is a zero" internal/json/given/given.go \
    's/leaves out the &\.\n\t\treturn false/leaves out the \&.\n\t\treturn true/' \
    go test -count=1 ./jsontype
control "the elements of a list have one type" internal/json/given/given.go \
    's/what, alike = "elements", r\.alike/what = "elements"/' \
    go test -count=1 ./jsontype
control "a slice of jobs is a job" internal/json/stored/stored.go \
    's/types\.Identical\(pass\.TypesInfo\.TypeOf\(v\.Expr\), v\.Type\)/true/' \
    go test -count=1 ./jsontype
control "a value that can't be encoded has the report of one that can't be decoded" internal/json/stored/stored.go \
    's/if found\.Encode != nil \{/if false {/' \
    go test -count=1 ./jsontype
control "what is never read must decode" internal/json/stored/stored.go \
    's/if v\.Back == "" \{/if false {/' \
    go test -count=1 ./jsontype
control "a type that can't be decoded has no report" internal/json/stored/stored.go \
    's/if failure == nil \{/if true {/' \
    go test -count=1 ./jsontype
control "a field that the dispatch reads is lost" internal/json/stored/stored.go \
    's/ && !v\.Kept//' \
    go test -count=1 ./jsontype
control "a method without a name for its receiver reads the job" internal/json/job/job.go \
    's/\[\]string\{"", "_"\}/[]string{"_"}/' \
    go test -count=1 ./jsontype
control "a method with a blank receiver reads the job" internal/json/job/job.go \
    's/\[\]string\{"", "_"\}/[]string{""}/' \
    go test -count=1 ./jsontype
control "the dispatch doesn't call JobOptions" internal/json/job/job.go \
    's/"JobOptions", //' \
    go test -count=1 ./jsontype
control "the dispatch doesn't call UniqueID" internal/json/job/job.go \
    's/"UniqueID", //' \
    go test -count=1 ./jsontype
control "the dispatch doesn't call DebounceID" internal/json/job/job.go \
    's/, "DebounceID"\}/}/' \
    go test -count=1 ./jsontype
control "no package has workflows" internal/json/run/run.go \
    's/pkg\.Path\(\) == path/pkg.Path() == ""/' \
    go test -count=1 ./jsontype
control "a listed workflow is encoded" internal/json/run/run.go \
    's/flow\.How == dispatch\.Listed \|\| //' \
    go test -count=1 ./jsontype
control "a workflow that can't run is encoded" internal/json/run/run.go \
    's/ \|\| !workflow\.Runs\(flow\.Type\)//' \
    go test -count=1 ./jsontype
control "a start through a variable is read" internal/json/run/run.go \
    's/if fn == nil \{/if false {/' \
    go test -count=1 ./jsontype
control "the step of a task isn't encoded" internal/json/run/run.go \
    's/, "\(\*" \+ path \+ "\.Run\)\.Go"//' \
    go test -count=1 ./jsontype
control "the value of a resume URL isn't encoded" internal/json/run/run.go \
    's/, path \+ "\.ResumeURL"//' \
    go test -count=1 ./jsontype
control "each resume has three arguments" internal/json/run/run.go \
    's/if len\(args\) < 3 \{/if false {/' \
    go test -count=1 ./jsontype
control "a step's work is its second parameter" internal/json/run/run.go \
    's/params\.Len\(\) - 2/1/' \
    go test -count=1 ./jsontype
control "a function called Handle is a workflow's" internal/json/run/run.go \
    's/decl\.Recv == nil \|\| //' \
    go test -count=1 ./jsontype
control "each method of a workflow gives its output" internal/json/run/run.go \
    's/decl\.Name\.Name != jobtype\.Handle/decl.Name.Name == "" \&\& jobtype.Handle == ""/' \
    go test -count=1 ./jsontype
control "a workflow that can't run has an output" internal/json/run/run.go \
    's/!workflow\.Runs\(sig\.Recv\(\)\.Type\(\)\)/false/' \
    go test -count=1 ./jsontype
control --in-place "a job that can't be read back has no want" testdata/json/restored/restored.go \
    's/(DispatchSync\(ctx, Notify\{Sender: port\}\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAJobThatCantBeReadBackFails ./oracle'
control --in-place "a job that is read back has a want" testdata/json/restored/restored.go \
    's/(Dispatch\(ctx, Notify\{ID: 1, Sender: nil\}\))/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestAJobThatCantBeReadBackFails ./oracle'
control --in-place "a job that runs with its field loses it" testdata/json/restored/restored.go \
    's/(Dispatch\(ctx, Sealed\{OrderID: 1, key: "a"\}\))/$1 \/\/ want `loses a value`/' \
    sh -c 'cd testdata && go test -count=1 -run TestAJobThatCantBeReadBackFails ./oracle'
control --in-place "a report names another type than the worker fails on" testdata/json/restored/restored.go \
    's/(field Stop\\\.At of type restored\\\.)Place/$1Level/' \
    sh -c 'cd testdata && go test -count=1 -run TestAJobThatCantBeReadBackFails ./oracle'
control --in-place "a job that can't be read back has the words of one that can't be encoded" testdata/json/restored/restored.go \
    's/(Urgent back, since encoding\/json\/v2 can).t decode/$1.t encode/' \
    sh -c 'cd testdata && go test -count=1 -run TestAJobThatCantBeReadBackFails ./oracle'
control --in-place "a run whose output fails has no want" testdata/json/stepped/stepped.go \
    's/(func \(Timed\) Handle[^\n]*?) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAWorkflowThatCantBeStoredFails ./oracle'
control --in-place "a run whose output is stored has a want" testdata/json/stepped/stepped.go \
    's/(func \(Leveled\) Handle[^\n]*)/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestAWorkflowThatCantBeStoredFails ./oracle'
control --in-place "a step that can't be read back has no want" testdata/json/stepped/stepped.go \
    's/(run\.Step\("rank", rank\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAWorkflowThatCantBeStoredFails ./oracle'
control "a type that the queue can't run is a job" internal/json/hidden/hidden.go \
    's/ \|\| !jobtype\.IsJob\(value\.Type\) && !jobtype\.IsWorkflow\(value\.Type\) && !handle\.IsCallback\(value\.Type\)/ || handle.IsCallback(value.Type) \&\& false/' \
    go test -count=1 ./jsontype
control "a job that encodes itself is stored by its fields" internal/json/hidden/hidden.go \
    's/if !ok \|\| encode\.Itself\(named\) \|\| decode\.Itself\(named\) \|\|/if !ok ||/' \
    go test -count=1 ./jsontype
control "a job that can't be encoded is read back" internal/json/hidden/hidden.go \
    's/ \|\| encode\.Find\(named\) != nil//' \
    go test -count=1 ./jsontype
control "the Failed method gets the job as it was dispatched" internal/json/hidden/hidden.go \
    's/\{jobtype\.Handle, jobtype\.Failed\}/{jobtype.Handle}/' \
    go test -count=1 ./jsontype
control "a callback isn't read back" internal/json/hidden/hidden.go \
    's/"Catch", "Finally"\}/"Catch"}/' \
    go test -count=1 ./jsontype
control "a job has the methods of a callback" internal/json/hidden/hidden.go \
    's/\{jobtype\.Handle, jobtype\.Failed\}/{jobtype.Handle, jobtype.Failed, "Finally"}/' \
    go test -count=1 ./jsontype
control "a middleware fills nothing" internal/json/hidden/hidden.go \
    's/!wrapped \|\| !pointer && !shared/!wrapped || pointer || shared || true/' \
    go test -count=1 ./jsontype
control "a saved model is as empty as before" internal/json/hidden/hidden.go \
    's/if saved\.IsValid\(\) && saved < u\.at\.Pos\(\) \{/if false \&\& saved.IsValid() {/' \
    go test -count=1 ./jsontype
control "a copy of a saved model is empty" internal/json/hidden/hidden.go \
    's/if saved\.IsValid\(\) && saved < v\.Pos\(\) \{/if false \&\& saved.IsValid() {/' \
    go test -count=1 ./jsontype
control "two models of one type are two rows" internal/json/hidden/hidden.go \
    's/case u\.carries \|\| b\.paired\(\):/case u.carries:/' \
    go test -count=1 ./jsontype
control "only the method with the report needs the model" internal/json/hidden/hidden.go \
    's/if !ok \|\| declarer\.Obj\(\) != b\.owner\.Obj\(\) \{/if !ok || declarer.Obj() != b.owner.Obj() || decl != b.decl {/' \
    go test -count=1 ./jsontype
control "a model with a queue tag is stored whole" internal/json/hidden/hidden.go \
    's/if _, tagged := tag\.Lookup\("queue"\); tagged \|\| /if /' \
    go test -count=1 ./jsontype
control "a field that isn't stored holds a stored model" internal/json/hidden/hidden.go \
    's/ \|\| tag\.Get\("json"\) == "-" \{/ {/' \
    go test -count=1 ./jsontype
control "a model that encodes itself is stored by its fields" internal/json/hidden/hidden.go \
    's/!ok \|\| encode\.Itself\(t\) \|\| decode\.Itself\(t\) \{/!ok {/' \
    go test -count=1 ./jsontype
control "a column in a hidden struct is stored" internal/json/hidden/hidden.go \
    's/if c\.tagged == "" && reflect/if len(f.Index) == 1 \&\& reflect/' \
    go test -count=1 ./jsontype
control "a job that embeds a struct may have the tag" internal/json/hidden/hidden.go \
    's/if f\.Embedded\(\) \{/if f.Embedded() \&\& false {/' \
    go test -count=1 ./jsontype
control "a job that uses another connection may have the tag" internal/json/hidden/hidden.go \
    's/ \|\| b\.connects\(decl\)//' \
    go test -count=1 ./jsontype
control "the tag stores the relationships of a model" internal/json/hidden/hidden.go \
    's/if r\.related \|\| /if /' \
    go test -count=1 ./jsontype
control "a function that gets the model needs no relationship" internal/json/hidden/hidden.go \
    's/\(r\.whole \|\| r\.unsure\) && len\(b\.model\.Relations\) > 0 \|\| //' \
    go test -count=1 ./jsontype
control "a model without a relationship loses one" internal/json/hidden/hidden.go \
    's/ && len\(b\.model\.Relations\) > 0//' \
    go test -count=1 ./jsontype
control "a job that saves its model as it came may have the tag" internal/json/hidden/hidden.go \
    's/if found != nil && found\.saves && !r\.changed \{/if found != nil \&\& !r.changed \&\& false {/' \
    go test -count=1 ./jsontype
control "a hook that runs before a save sets nothing" internal/json/hidden/hidden.go \
    's/if u\.saves && jobtype\.Method\([^{]*\{/if false {/' \
    go test -count=1 ./jsontype
control "a model that another function fills is empty" internal/json/hidden/hidden.go \
    's/if r\.unsure \{\n\t\treturn r, nil/if false {\n\t\treturn r, nil/' \
    go test -count=1 ./jsontype
control "a copy that another function fills is empty" internal/json/hidden/hidden.go \
    's/if !c\.unsure \{/if true {/' \
    go test -count=1 ./jsontype
control "a copy forgets the columns that were set before it" internal/json/hidden/hidden.go \
    's/, filled: slices\.Clone\(r\.filled\)\}/}/' \
    go test -count=1 ./jsontype
control "a copy of a model isn't read" internal/json/hidden/hidden.go \
    's/r\.copies = append\(r\.copies, v\)/_ = v/' \
    go test -count=1 ./jsontype
control "a method with a pointer receiver sets nothing" internal/json/hidden/hidden.go \
    's/(r\.unsure = r\.unsure \|\| pointed) \|\| shares\(selection\.Obj\(\)\)/$1/' \
    go test -count=1 ./jsontype
control "a copy of a job has a model of its own" internal/json/hidden/hidden.go \
    's/r\.unsure = r\.unsure \|\| pointed \|\| shares/r.unsure = r.unsure || shares/' \
    go test -count=1 ./jsontype
control "a method of the model sets nothing" internal/json/hidden/hidden.go \
    's/\t\tr\.unsure = r\.unsure \|\| shares\(selection\.Obj\(\)\)\n//' \
    go test -count=1 ./jsontype
control "a pointer that is kept sets nothing" internal/json/hidden/hidden.go \
    's/\t\t\treturn\n\t\t\}\n\t\tr\.unsure = true\n\tcase/\t\t\treturn\n\t\t}\n\tcase/' \
    go test -count=1 ./jsontype
control "a model that is assigned is empty" internal/json/hidden/hidden.go \
    's/r\.unsure \|\| pointer \|\| set\(e, parent\)/r.unsure || pointer/' \
    go test -count=1 ./jsontype
control "a call that gets a pointer sets nothing" internal/json/hidden/hidden.go \
    's/r\.unsure = r\.unsure \|\| !ok \|\| !slices\.Contains\(kept, function\)/_, _ = ok, function/' \
    go test -count=1 ./jsontype
control "Load fills a model" internal/json/hidden/hidden.go \
    's/kept = \[\]string\{"Load", /kept = []string{/' \
    go test -count=1 ./jsontype
control "a column that the method sets is empty" internal/json/hidden/hidden.go \
    's/if r\.fills\(selector\) \{/if false {/' \
    go test -count=1 ./jsontype
control "a method of a column sets nothing" internal/json/hidden/hidden.go \
    's/return !r\.isPointer\(inner\) && shares\(selection\.Obj\(\)\)/return false/' \
    go test -count=1 ./jsontype
control "an index is what it indexes" internal/json/hidden/hidden.go \
    's/if parent\.X != inner \{\n\t\t\t\treturn false/if parent.X != inner {\n\t\t\t\treturn true/' \
    go test -count=1 ./jsontype
control "a column in a struct of the model isn't read" internal/json/hidden/hidden.go \
    's/r\.member\(inner, encode\.Join\(path, /_ = inner; _ = (encode.Join(path, /' \
    go test -count=1 ./jsontype
control "a model without an ID is saved" internal/json/hidden/hidden.go \
    's/if slices\.ContainsFunc\(columns, func\(c column\) bool \{ return last\(c\) == "ID" \}\) \{/if false {/' \
    go test -count=1 ./jsontype
control "Save empties the column of a time" internal/json/hidden/hidden.go \
    's/"CreatedAt", "UpdatedAt", "DeletedAt"/"CreatedAt", "UpdatedAt"/' \
    go test -count=1 ./jsontype
control "a model from Get is read whole" internal/json/hidden/hidden.go \
    's/for _, name := range \[\]string\{"Get", /for _, name := range []string{/' \
    go test -count=1 ./jsontype
control "the cache holds a value that lasts no time" internal/json/hidden/hidden.go \
    's/constant\.Sign\(value\) <= 0/constant.Sign(value) < 0/' \
    go test -count=1 ./jsontype
control "a method of the cache loses no column" internal/json/hidden/hidden.go \
    's/\t\tcachedReads\["\(\*"\+cache\+"\.Cache\)\."\+name\] = "cache\." \+ name\n//' \
    go test -count=1 ./jsontype
control "a copy of a model from the cache is whole" internal/json/hidden/hidden.go \
    's/uses = append\(uses, c\.kept\(\)\.\.\.\)/uses = append(uses, c.kept()[:0]...)/' \
    go test -count=1 ./jsontype
control "a model that other code fills is empty" internal/json/hidden/hidden.go \
    's/if r\.unsure \{\n\t\treturn nil/if r.unsure \&\& false {\n\t\treturn nil/' \
    go test -count=1 ./jsontype
control --in-place "a job that empties a column has no want" testdata/json/hidden/hidden.go \
    's/(return model\.Save\(ctx, &j\.User\)) \/\/ want `\^model\\\.Save empties password and token in the row, since the queue stores the User of hidden\\\.Rename[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAHiddenColumnIsLost ./oracle'
control --in-place "a report names another column than the job empties" testdata/json/hidden/hidden.go \
    's/Save empties token in the row/Save empties password in the row/' \
    sh -c 'cd testdata && go test -count=1 -run TestAHiddenColumnIsLost ./oracle'
control --in-place "a job that reads the row has a want" testdata/json/hidden/hidden.go \
    's/(\tuser, err := model\.Find\[User\]\(ctx, j\.UserID\))/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestAHiddenColumnIsLost ./oracle'
control "an event that goes to a broadcaster only has listeners" internal/event/given/given.go \
    's/fn\.FullName\(\) != broadcaster,/true,/' \
    go test -count=1 ./event
control "a call of a variable takes an event" internal/event/given/given.go \
    's/if fn == nil \|\| !takers/if !takers/' \
    go test -count=1 ./event
control "each call that takes an event has two arguments" internal/event/given/given.go \
    's/if len\(args\) < 2 \{/if len(args) < 1 {/' \
    go test -count=1 ./event
control "a dispatch of an event isn't listed" internal/event/given/given.go \
    's/\t"go\.laravel\.com\/event\.Dispatch": [^\n]*\n//' \
    go test -count=1 -run TestTakersAreTheFrameworks ./internal/event/given
control "a function that makes a listener isn't listed" internal/event/given/given.go \
    's/\t"go\.laravel\.com\/event\.ListenAtDispatch": [^\n]*\n//' \
    go test -count=1 -run TestMakersAreTheFrameworks ./internal/event/given
control "any generic function makes a listener" internal/event/given/given.go \
    's/!makers\[fn\.FullName\(\)\] \{/!makers[fn.FullName()] \&\& false {/' \
    go test -count=1 ./event
control "a queued listener has no job" internal/event/given/given.go \
    's/instance\.TypeArgs\.Len\(\) > 1/instance.TypeArgs.Len() > 2/' \
    go test -count=1 ./event
control "an event's method gives another type than the framework asks for" internal/event/optional/optional.go \
    's/\{"BroadcastProps", "any",/{"BroadcastProps", "string",/' \
    go test -count=1 -run TestMethodsAreTheFrameworks ./internal/event/optional
control "a BroadcastOn of any signature is meant for the framework" internal/event/optional/optional.go \
    's/strings\.HasSuffix\(jobtype\.Spell\(t\), channel\)/jobtype.Spell(t) != ""/' \
    go test -count=1 ./event
control "an AtDispatch that takes and gives nothing has a purpose of its own" internal/event/optional/optional.go \
    's/sig\.Params\(\)\.Len\(\)\+sig\.Results\(\)\.Len\(\) == 0 \|\| //' \
    go test -count=1 ./event
control "an AtDispatch that takes a time is meant for the framework" internal/event/optional/optional.go \
    's/sig\.Params\(\)\.Len\(\)\+sig\.Results/sig.Results/' \
    go test -count=1 ./event
control "an AtDispatch that gives a number is meant for the framework" internal/event/optional/optional.go \
    's/return ok && basic\.Info\(\) == types\.IsBoolean/return ok \&\& basic != nil/' \
    go test -count=1 ./event
control "two results have no parentheses" internal/event/optional/optional.go \
    's/if strings\.Contains\(results, ","\) \{/if strings.Contains(results, ",") \&\& false {/' \
    go test -count=1 ./event
control "a type that isn't broadcast has the methods of a broadcast event" internal/event/optional/optional.go \
    's/if isBroadcast\(e\.Type\) && first/if first/' \
    go test -count=1 ./event
control "an ignored method is reported at each dispatch" internal/event/optional/optional.go \
    's/return !seen/return !seen || true/' \
    go test -count=1 ./event
control "a pointer receiver of AtDispatch isn't reported" internal/event/optional/optional.go \
    's/(first\(e\.Type, m\) \{\n)\t\t\t\treportReceiver\([^\n]*\n(\t\t\t\treportSignature)/$1$2/' \
    go test -count=1 ./event
control "the signature of AtDispatch isn't checked" internal/event/optional/optional.go \
    's/\t\t\t\treportSignature\(pass, e\.Type, m, e\.At\)\n//' \
    go test -count=1 ./event
control "a pointer receiver of ShouldQueue isn't reported" internal/event/optional/optional.go \
    's/\t\t\treportReceiver\(pass, l\.Job, [^\n]*\n//' \
    go test -count=1 ./event
control "the signature of ShouldQueue isn't checked" internal/event/optional/optional.go \
    's/\t\t\treportSignature\(pass, l\.Job, [^\n]*\n//' \
    go test -count=1 ./event
control "a function called BroadcastWith is a method" internal/event/optional/optional.go \
    's/if decl\.Recv == nil \{/if decl.Recv == nil \&\& false {/' \
    go test -count=1 ./event
control "a method of a type that isn't broadcast is an event's" internal/event/optional/optional.go \
    's/if isBroadcast\(jobtype\.Addressed\(t\)\) \{/if jobtype.Addressed(t) != nil {/' \
    go test -count=1 ./event
control "an event that only a pointer broadcasts is none" internal/event/optional/optional.go \
    's/if isBroadcast\(jobtype\.Addressed\(t\)\) \{/if isBroadcast(t) {/' \
    go test -count=1 ./event
control "a pointer has the methods of its value only" internal/queue/jobtype/jobtype.go \
    's/(func Addressed[^\n]*\n[^\n]*; ok) \{/$1 \&\& false {/' \
    go test -count=1 ./event
control "a method has a pointer receiver with any signature" internal/event/optional/optional.go \
    's/jobtype\.PointerSignature\(t, m\.name\) == m\.signature\(\)/jobtype.PointerSignature(t, m.name) != ""/' \
    go test -count=1 ./event
control "the signature of a method with a pointer receiver isn't checked" internal/event/optional/optional.go \
    's/fn := jobtype\.Method\(jobtype\.Addressed\(t\), m\.name\)/fn := jobtype.Method(t, m.name)/' \
    go test -count=1 ./event
control "a method of the framework's signature is reported" internal/event/optional/optional.go \
    's/ \|\| jobtype\.Signature\(jobtype\.Addressed\(t\), m\.name\) == m\.signature\(\)//' \
    go test -count=1 ./event
control "a method of another purpose is meant for the framework" internal/event/optional/optional.go \
    's/ \|\| !m\.mistaken\(fn\.Signature\(\)\)//' \
    go test -count=1 ./event
control "a method that the package calls itself is reported" internal/event/optional/optional.go \
    's/ \|\| jobtype\.Called\(pass, fn\.Origin\(\)\)//' \
    go test -count=1 ./event
control "a call of a generic event's method isn't seen" internal/queue/jobtype/jobtype.go \
    's/used\.Origin\(\) == method/used == method/' \
    go test -count=1 ./event
control "a method of a generic event is another than its declaration's" internal/event/optional/optional.go \
    's/jobtype\.Called\(pass, fn\.Origin\(\)\)/jobtype.Called(pass, fn)/' \
    go test -count=1 ./event
control "a test that calls BroadcastWith hides its report" internal/queue/jobtype/jobtype.go \
    's/"_test\.go"/"_none.go"/' \
    go test -count=1 ./event
control "a report names the pointer to an event" internal/event/optional/optional.go \
    's/(pointer, ok := types\.Unalias\(t\)\.\(\*types\.Pointer\); ok) \{/$1 \&\& false {/' \
    go test -count=1 ./event
control "an interface without methods isn't any" internal/queue/jobtype/jobtype.go \
    's/if t\.Empty\(\) \{/if t.Empty() \&\& false {/' \
    go test -count=1 ./event
control "an interface with methods is any" internal/queue/jobtype/jobtype.go \
    's/if t\.Empty\(\) \{/if t != nil {/' \
    go test -count=1 ./event
control "the model package dispatches no Deleted" internal/event/listener/listener.go \
    's/\t"go\.laravel\.com\/model\.Deleted": [^\n]*\n//' \
    go test -count=1 -run TestModelEventsAreTheFrameworks ./internal/event/listener
control "an event that the package dispatches itself has no listener" internal/event/listener/listener.go \
    's/\t\tcase own\.At\(l\.Event\) != nil:\n//' \
    go test -count=1 ./event
control "a package that dispatches one event dispatches all" internal/event/listener/listener.go \
    's/case own\.At\(l\.Event\) != nil:/case own.Len() > 0:/' \
    go test -count=1 ./event
control "any generic event is the model package's" internal/event/listener/listener.go \
    's/!modelEvents\[jobtype\.Spell\(event\)\]/!modelEvents[jobtype.Spell(event)] \&\& false/' \
    go test -count=1 ./event
control "a listener for a pointer to an event runs" internal/event/listener/listener.go \
    's/pointee\(l\.Event\)\.\(\*types\.Named\)/types.Unalias(l.Event).(*types.Named)/' \
    go test -count=1 ./event
control "a pointer to a pointer is no pointer to a model" internal/event/listener/listener.go \
    's/t = pointer\.Elem\(\)/return pointer.Elem()/' \
    go test -count=1 ./event
control "an alias of a model's event is another event" internal/event/listener/listener.go \
    's/return types\.Unalias\(t\)/return t/' \
    go test -count=1 ./event
control "a type parameter is no model" internal/event/listener/listener.go \
    's/(t\.\(\*types\.TypeParam\); ok) \{/$1 \&\& false {/' \
    go test -count=1 ./event
control "any type is a model" internal/event/listener/listener.go \
    's/case !mayBeModel\(model\):/case !mayBeModel(model) \&\& false:/' \
    go test -count=1 ./event
control "a listener for a model's event never runs" internal/event/listener/listener.go \
    's/case !types\.Identical\(right, l\.Event\):/case right != nil:/' \
    go test -count=1 ./event
control "a method that takes a pattern isn't listed" internal/event/pattern/pattern.go \
    's/\t"\(\*go\.laravel\.com\/routing\.Channels\)\.PresenceRequest": [^\n]*\n//' \
    go test -count=1 -run TestRegistrationsAreTheFrameworks ./internal/event/pattern
control "a call of a variable takes a pattern" internal/event/pattern/pattern.go \
    's/if fn == nil \|\| !registrations/if !registrations/' \
    go test -count=1 ./broadcastchannel
control "the receiver of a method expression is the pattern" internal/event/pattern/pattern.go \
    's/args := entry\.Args\(info, call\)/_ = entry.Args\n\targs := call.Args/' \
    go test -count=1 ./broadcastchannel
control "a pattern that isn't constant is read" internal/event/pattern/pattern.go \
    's/value != nil \{/value != nil || value == nil {/' \
    go test -count=1 ./broadcastchannel
control "a channel name has any character" internal/event/pattern/pattern.go \
    's/if !isChannelName\(part\) \{/if !isChannelName(part) \&\& part == "" {/' \
    go test -count=1 ./broadcastchannel
control "a parameter of a channel needs no closing brace" internal/event/pattern/pattern.go \
    's/if !closed \|\| /if closed == !closed || /' \
    go test -count=1 ./broadcastchannel
control "a parameter of a channel has any name" internal/event/pattern/pattern.go \
    's/ \|\| !uri\.Nameable\(name\)/ || !uri.Nameable("a")/' \
    go test -count=1 ./broadcastchannel
control "a parameter of a channel may repeat" internal/event/pattern/pattern.go \
    's/ \|\| seen\[name\] \{/ {/' \
    go test -count=1 ./broadcastchannel
control "a part of a channel may be empty" internal/event/pattern/pattern.go \
    's/return name != "" && len/return len/' \
    go test -count=1 ./broadcastchannel
control "a channel name may have 201 bytes" internal/event/pattern/pattern.go \
    's/len\(name\) <= 200/len(name) <= 201/' \
    go test -count=1 ./broadcastchannel
control "a channel name can't have 200 bytes" internal/event/pattern/pattern.go \
    's/len\(name\) <= 200/len(name) < 200/' \
    go test -count=1 ./broadcastchannel
control "a channel name can't have a semicolon" internal/event/pattern/pattern.go \
    's/"_-=@,\.;"/"_-=@,."/' \
    go test -count=1 ./broadcastchannel
control --in-place "an event's method that is never called has no want" testdata/event/method/method.go \
    's/(func \(e Shipped\) BroadcastWith\(\) map\[string\]any \{) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAnOptionalMethodOfAnEventIsNeverCalled ./oracle'
control --in-place "an event's method that is called has a want" testdata/event/method/method.go \
    's/(func \(e Kept\) BroadcastWith\(\) any [^\n]*)/$1 \/\/ want `the BroadcastWith method of method\\.Kept, x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestAnOptionalMethodOfAnEventIsNeverCalled ./oracle'
control "an event that json/v2 refuses shows its fields" internal/event/optional/optional.go \
    's/m\.name == payload && encode\.Shows\(t\)/m.name == payload \&\& (encode.Shows(t) || true)/' \
    go test -count=1 ./event
control "any ignored method sends the whole event" internal/event/optional/optional.go \
    's/m\.name == payload && encode/encode/' \
    go test -count=1 ./event
control "a struct whose marshal method writes it shows its fields" internal/json/encode/encode.go \
    's/!ok \|\| has\(t, marshalMethods\) \|\| Find/!ok || Find/' \
    go test -count=1 ./event
control "a list shows its fields" internal/json/encode/encode.go \
    's/(t\.Underlying\(\)\.\(\*types\.Struct\); )!ok \|\| has/$1!ok \&\& false || has/' \
    go test -count=1 ./event
control "a struct without exported fields shows them" internal/json/encode/encode.go \
    's/has\(t, marshalMethods\) \|\| Find\(t\) != nil \{/has(t, marshalMethods) {/; s/fields, _ := fieldsOf\(t, ""\)\n\n\treturn len\(fields\) > 0/return true/' \
    go test -count=1 ./event
control "a method of a type that an event embeds isn't checked" internal/event/optional/optional.go \
    's/if !declaredByEvent\(e\.Type, m\) \{/if !declaredByEvent(e.Type, m) \&\& false {/' \
    go test -count=1 ./event
control "a method that an event declares is reported at its dispatch too" internal/event/optional/optional.go \
    's/if !declaredByEvent\(e\.Type, m\) \{/if !declaredByEvent(e.Type, m) || true {/' \
    go test -count=1 ./event
control "a literal of an event isn't one that a helper may dispatch" internal/event/listener/listener.go \
    's/(case \*ast\.CompositeLit:\n)\t\t\town\.Set[^\n]*\n/$1/' \
    go test -count=1 ./event
control "a pointer to a literal of an event isn't one that a helper may dispatch" internal/event/listener/listener.go \
    's/if n\.Op == token\.AND \{/if n.Op == token.AND \&\& false {/' \
    go test -count=1 ./event
control "a variable of an event isn't one that a helper may dispatch" internal/event/listener/listener.go \
    's/(case \*ast\.ValueSpec:\n)\t\t\town\.Set[^\n]*\n/$1/' \
    go test -count=1 ./event
control "a type argument hides a method expression" internal/validation/entry/entry.go \
    's/fun = index\.X\n/_ = index\n/' \
    go test -count=1 ./broadcastchannel
control "the subscribers of an event get no more than its BroadcastWith gives" testdata/event/method/method.go \
    's/func \(e Shipped\) BroadcastWith\(\) map\[string\]any \{/func (e Shipped) BroadcastWith() any {/' \
    sh -c 'cd testdata && go test -count=1 -run TestAnIgnoredBroadcastWithSendsTheWholeEvent ./oracle'
control --in-place "a listener that never runs has no want" testdata/event/listener/listener.go \
    's/(return laravel\.Listen\(renamed\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAListenerForAPointersEventNeverRuns ./oracle'
control --in-place "a listener that runs has a want" testdata/event/listener/listener.go \
    's/(return laravel\.Listen\(run\[UserCreated\]\) \},)/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestAListenerForAPointersEventNeverRuns ./oracle'
control --in-place "a pattern that stops the boot has no want" testdata/event/pattern/pattern.go \
    's/(channel\.PrivateRequest\("", allow\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control "a private pattern may start with encrypted-" internal/event/pattern/pattern.go \
    's/if r\.Private && strings/if r.Private \&\& false \&\& strings/' \
    go test -count=1 ./broadcastchannel
control "a presence pattern can't start with encrypted-" internal/event/pattern/pattern.go \
    's/if r\.Private && /if /' \
    go test -count=1 ./broadcastchannel
control --in-place "a pattern that no one can subscribe to has no want" testdata/event/subscribed/subscribed.go \
    's/(channel\.PrivateRequest\("encrypted-orders[^\n]*\}\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestNoOneSubscribesToAReportedChannel ./oracle'
control --in-place "a pattern that repeats the prefix has a want" testdata/event/subscribed/subscribed.go \
    's/(channel\.PrivateRequest\("private-orders[^\n]*\}\))/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestNoOneSubscribesToAReportedChannel ./oracle'
control "a function that reads a parameter isn't listed" internal/route/pathvalue/pathvalue.go \
    's/\t"\(\*go\.laravel\.com\/web\.Request\)\.PathInt": [^\n]*\n//' \
    go test -count=1 -run TestReadersAreTheFrameworks ./internal/route/pathvalue
control "the channels of a package aren't read" internal/event/parameter/parameter.go \
    's/\.Registrar\)\.Channels"/.Registrar).Channel"/' \
    go test -count=1 ./broadcastchannel
control "the channels of laravel.Routes aren't read" internal/event/parameter/parameter.go \
    's/== "Channels" \{/== "Channel" {/' \
    go test -count=1 ./broadcastchannel
control "the parameter that FromRoute infers isn't known" internal/route/pathvalue/pathvalue.go \
    's/return str\.Snake\(m\.Name\)/return str.Snake("")/' \
    go test -count=1 ./broadcastchannel
control "a model's route key hides its parameter" internal/route/pathvalue/pathvalue.go \
    's/return "id", true/return "", false/' \
    go test -count=1 ./broadcastchannel
control "a report on a function's channels stays in its package" internal/event/parameter/parameter.go \
    's/pass\.ExportObjectFact\(fn, fact\)/_ = fn/' \
    go test -count=1 ./broadcastchannel
control "a channel is named encrypted- twice" internal/event/pattern/pattern.go \
    's/for strings\.HasPrefix\(name, encrypted\) \{/if strings.HasPrefix(name, encrypted) {/' \
    go test -count=1 ./broadcastchannel
control "a channel is given a name that stops the boot" internal/event/pattern/pattern.go \
    's/if problem\(name\) != "" \{/if problem(name) != "" \&\& false {/' \
    go test -count=1 ./broadcastchannel
control "a pattern's one parameter isn't named" internal/event/parameter/parameter.go \
    's/braced, quoted = append\(braced, "\{"\+name\+"\}"\), /braced, quoted = append(braced, name), /' \
    go test -count=1 ./broadcastchannel
control "a name that FromRoute infers is read" internal/event/parameter/parameter.go \
    's/if l\.inferred \{/if l.inferred \&\& false {/' \
    go test -count=1 ./broadcastchannel
control "a pattern without parameters has one" internal/event/parameter/parameter.go \
    's/has = "no parameters"/_ = has/' \
    go test -count=1 ./broadcastchannel
control "a pattern can have a parameter of any name" internal/event/parameter/parameter.go \
    's/case !uri\.Nameable\(l\.name\):/case !uri.Nameable(l.name) \&\& false:/' \
    go test -count=1 ./broadcastchannel
control "a callback that reads the pattern's parameter means that one" internal/event/parameter/parameter.go \
    's/\t\t\treads = true\n/\t\t\t_ = reads\n/' \
    go test -count=1 ./broadcastchannel
control "a package imports what its tests do" internal/route/pathvalue/pathvalue.go \
    's/if InTest\(pass, file\) \{/if InTest(pass, file) \&\& false {/' \
    go test -count=1 ./broadcastchannel
control "one of several parameters is renamed" internal/event/parameter/parameter.go \
    's/case len\(quoted\) == 1 && /case len(quoted) > 0 \&\& /' \
    go test -count=1 ./broadcastchannel
control "a report in another package doesn't say where the read is" internal/event/parameter/parameter.go \
    's/l\.words\(fmt\.Sprintf\("([^"]*)", ([^\n]*)\)\)\)\n/l.words(fmt.Sprintf("$1", $2)[:0]))\n/' \
    go test -count=1 ./broadcastchannel
control --in-place "a parameter that no pattern has has no want" testdata/event/subscribed/subscribed.go \
    's/(channel\.Private\("orders[^\n]*\}\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestNoOneSubscribesToAReportedChannel ./oracle'
control --in-place "a parameter that the pattern has has a want" testdata/event/subscribed/subscribed.go \
    's/(channel\.PrivateRequest\("orders\.\{slug\}"[^\n]*\}\))/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestNoOneSubscribesToAReportedChannel ./oracle'
control --in-place "a function's channels in another package have no want" testdata/event/authorized/authorized.go \
    's/(Channels: subscribed\.Orders\}\} \}\},) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestNoOneSubscribesToAReportedChannel ./oracle'
control "a field of any type registers channels" internal/event/parameter/parameter.go \
    's/if types\.TypeString\((types\.Unalias\([^\n]*), nil\) != laravel\+"\.Routes" \{/if types.TypeString($1, nil) == "" {/' \
    go test -count=1 ./broadcastchannel
control "any field of laravel.Routes registers channels" internal/event/parameter/parameter.go \
    's/; ok && pair\.Key\.\(\*ast\.Ident\)\.Name == "Channels" \{/; ok {/' \
    go test -count=1 ./broadcastchannel
control "a function of another package registers the channels of an application only" internal/event/parameter/parameter.go \
    's/ \|\| len\(places\) != c\.uses\[fn\] \{/ {/' \
    go test -count=1 ./broadcastchannel
control "a function of the package registers the channels of an application only" internal/event/parameter/parameter.go \
    's/decl\.Body == nil \|\| len\(served\[fn\]\) != c\.uses\[fn\]/decl.Body == nil/' \
    go test -count=1 ./broadcastchannel
control "a package that sets a parameter doesn't" internal/route/pathvalue/pathvalue.go \
    's/Request\)\.SetPathValue"/Request).SetPathValues"/' \
    go test -count=1 ./broadcastchannel
control "a package without channels has some" internal/event/parameter/parameter.go \
    's/ \|\| !pathvalue\.Imports\(/ || pathvalue.Imports(/' \
    go test -count=1 ./broadcastchannel
control "a package that imports one that sets a parameter doesn't" internal/route/pathvalue/pathvalue.go \
    's/if slices\.ContainsFunc\(packages, (func\(p \*types\.Package\) bool \{ return pass[^\n]*)\) \{/if slices.ContainsFunc(packages, $1) \&\& false {/' \
    go test -count=1 ./broadcastchannel
control "a middleware's package isn't read" internal/route/pathvalue/pathvalue.go \
    's/laravel\+"\/web"\) \{/laravel+"\/webs") {/' \
    go test -count=1 ./broadcastchannel
control "a test that sets a parameter hides a report" internal/route/pathvalue/pathvalue.go \
    's/SetPathValue" && !InTest\(pass, id\)/SetPathValue" \&\& id != nil/' \
    go test -count=1 ./broadcastchannel
control "a test that calls a callback hides its report" internal/event/parameter/parameter.go \
    's/ok && !pathvalue\.InTest\(pass, id\) \{\n\t\t\tc\.uses/ok \&\& id != nil {\n\t\t\tc.uses/' \
    go test -count=1 ./broadcastchannel
control "a test serves the channels of the program" internal/event/parameter/parameter.go \
    's/if pathvalue\.InTest\(pass, n\) \{/if pathvalue.InTest(pass, n) \&\& false {/' \
    go test -count=1 ./broadcastchannel
control "a parameter that is read twice has two reports in another package" internal/event/parameter/parameter.go \
    's/if said\[\[2\]string\{l\.pattern, l\.name\}\] \{/if said[[2]string{l.pattern, l.name}] \&\& false {/' \
    go test -count=1 ./broadcastchannel
control "a call gives a package's channels as its first argument" internal/event/parameter/parameter.go \
    's/; len\(args\) > 0 \{/; len(args) >= 0 {/' \
    go test -count=1 ./broadcastchannel
control "a call gives a FromRoute its request as its first argument" internal/route/pathvalue/pathvalue.go \
    's/if !ok \|\| len\(args\) == 0 \{/if !ok {/' \
    go test -count=1 ./broadcastchannel
control "a function that no application is seen to get is given to one" internal/event/parameter/parameter.go \
    's/\} else if len\(own\) > 0 \{/} else if reports = append(reports, here(own)...); len(own) > 0 {/' \
    go test -count=1 ./broadcastchannel
control "an exported callback has no other caller" internal/event/parameter/parameter.go \
    's/ && !fn\.Exported\(\)//' \
    go test -count=1 ./broadcastchannel
control "a callback that the package calls has no other caller" internal/event/parameter/parameter.go \
    's/ && len\(shared\[fn\]\) == c\.uses\[fn\] \{/ {/' \
    go test -count=1 ./broadcastchannel
control "a callback of two patterns has only the first" internal/event/parameter/parameter.go \
    's/slices\.ContainsFunc\(patterns, func/slices.ContainsFunc(patterns[:1], func/' \
    go test -count=1 ./broadcastchannel
control "a method is a callback of its registrations only" internal/event/parameter/parameter.go \
    's/ \|\| fn\.Signature\(\)\.Recv\(\) != nil \{/ {/' \
    go test -count=1 ./broadcastchannel
control "any channels are the application's" internal/event/parameter/parameter.go \
    's/ \|\| !c\.is\(pathvalue\.Receiver\(call\), channel\) \{/ {/' \
    go test -count=1 ./broadcastchannel
control "a callback of a pattern that isn't constant is read" internal/event/parameter/parameter.go \
    's/!r\.Constant \|\| //' \
    go test -count=1 ./broadcastchannel
control "a callback that never runs reads a parameter" internal/event/parameter/parameter.go \
    's/r\.Problem\(\) != "" \|\| //' \
    go test -count=1 ./broadcastchannel
control "a changed request or channels is the one given" internal/event/parameter/parameter.go \
    's/if variable\.Changed\(c\.info, body, v\) \{/if variable.Changed(c.info, body, v) \&\& false {/' \
    go test -count=1 ./broadcastchannel
control "another request is the callback's" internal/event/parameter/parameter.go \
    's/case !ok \|\| !c\.is\(read\.From, request\):/case !ok:/' \
    go test -count=1 ./broadcastchannel
control "a FromRoute with two names reads the first" internal/route/pathvalue/pathvalue.go \
    's/case r\.Func == "FromRoute" && /case r.Func == "" \&\& /' \
    go test -count=1 ./broadcastchannel
control "a FromRoute of no model reads a parameter" internal/route/pathvalue/pathvalue.go \
    's/!m\.Usable\(\) \{/!m.Usable() \&\& false {/' \
    go test -count=1 ./broadcastchannel
control "a type parameter is a model" internal/route/pathvalue/pathvalue.go \
    's/if m == nil \|\| /if /' \
    go test -count=1 ./broadcastchannel
control "the events page shows a report that event doesn't give" docs/events.md \
    's/<code>the listener for model\.Deleted\[any\]/<code>the listener for model.Deleted[User]/' \
    go test -count=1 -run TestDocsExamplesReportWhatTheDocsSay ./internal/readme
# The channels that come too late, and the listeners for a user's events.
control "a text of a pattern matches any part" internal/event/shadow/shadow.go \
    's/!strings\.HasPrefix\(part, "\{"\) && part != other/!strings.HasPrefix(part, "{") \&\& part == "" \&\& other == ""/' \
    go test -count=1 ./broadcastchannel
control "a parameter of a pattern matches only itself" internal/event/shadow/shadow.go \
    's/!strings\.HasPrefix\(part, "\{"\) && part/part/' \
    go test -count=1 ./broadcastchannel
control "a pattern matches a name with more parts" internal/event/shadow/shadow.go \
    's/return len\(as\) == len\(bs\) &&/return len(as) <= len(bs) \&\&/' \
    go test -count=1 ./broadcastchannel
control "a private channel takes the names of a presence channel" internal/event/shadow/shadow.go \
    's/return e\.Private == later\.Private && covers/return covers/' \
    go test -count=1 ./broadcastchannel
control "a private and a presence channel of one pattern stop the boot" internal/event/shadow/shadow.go \
    's/return e\.Sure && e\.Private == later\.Private && e\.Pattern/return e.Sure \&\& e.Pattern/' \
    go test -count=1 ./broadcastchannel
control "a channel that is registered twice only comes too late" internal/event/shadow/shadow.go \
    's/if slices\.ContainsFunc\(earlier, same\) \{/if slices.ContainsFunc(earlier, same) \&\& false {/' \
    go test -count=1 ./broadcastchannel
control "one of two patterns with the same names is the wrong one" internal/event/shadow/shadow.go \
    's/if movable && !covers\(later\.Pattern, e\.Pattern\) \{/if movable {/' \
    go test -count=1 ./broadcastchannel
control "an application can register a channel before its packages" internal/event/shadow/shadow.go \
    's/if movable && /if /' \
    go test -count=1 ./broadcastchannel
control "a callback for two channels never decides for the second" internal/event/shadow/shadow.go \
    's/if e\.Callback != "" && e\.Callback == later\.Callback \{/if false {/' \
    go test -count=1 ./broadcastchannel
control "two callbacks without a name are one" internal/event/shadow/shadow.go \
    's/if e\.Callback != "" && /if /' \
    go test -count=1 ./broadcastchannel
control "a channel that comes too late is reported in each caller" internal/event/shadow/shadow.go \
    's/if place < 0 \|\| later\.Dead \{/if place < 0 {/' \
    go test -count=1 ./broadcastchannel
control "a channel in an if is always there" internal/event/shadow/shadow.go \
    's/ch\.Sure = ch\.Sure && certain\n/ch.Sure = ch.Sure || certain\n/' \
    go test -count=1 ./broadcastchannel
control "a channel that a function may not register is always there" internal/event/shadow/shadow.go \
    's/ch\.Sure = ch\.Sure && certain\n/ch.Sure = certain\n/' \
    go test -count=1 ./broadcastchannel
control "a function that may return registers all its channels" internal/event/shadow/shadow.go \
    's/ch\.Sure && !w\.left/ch.Sure/' \
    go test -count=1 ./broadcastchannel
control "a package that may register no channel does" internal/event/shadow/shadow.go \
    's/return e\.Sure && takes\(e\)/return takes(e)/' \
    go test -count=1 ./broadcastchannel
control "a goto passes no channel" internal/event/shadow/shadow.go \
    's/if jumps \{/if jumps \&\& false {/' \
    go test -count=1 ./broadcastchannel
control "channels that are set again keep what they had" internal/event/shadow/shadow.go \
    's/ \|\| variable\.Changed\(c\.pass\.TypesInfo, body, v\) \{/ || variable.Changed(c.pass.TypesInfo, body, v) \&\& false {/' \
    go test -count=1 ./broadcastchannel
control "two tables of channels are one" internal/event/shadow/shadow.go \
    's/if !w\.is\(pathvalue\.Receiver\(call\)\) \|\| /if /' \
    go test -count=1 ./broadcastchannel
control "a pattern that isn't constant takes names" internal/event/shadow/shadow.go \
    's/!r\.Constant \|\| r\.Problem/r.Problem/' \
    go test -count=1 ./broadcastchannel
control "a pattern that stops the boot comes too late" internal/event/shadow/shadow.go \
    's/ \|\| r\.Problem\(\) != "" \{/ {/' \
    go test -count=1 ./broadcastchannel
control "a test of the order of channels has reports" internal/event/shadow/shadow.go \
    's/"_test\.go"/"_none.go"/' \
    go test -count=1 ./broadcastchannel
control "a report on two channels here gives their places" internal/event/shadow/shadow.go \
    's/if ch\.here \{/if ch.here \&\& false {/' \
    go test -count=1 ./broadcastchannel
control "a channel of another function is here" internal/event/shadow/shadow.go \
    's/channels\[i\]\.here = false/_ = i/' \
    go test -count=1 ./broadcastchannel
control "a package's channels aren't compared" internal/event/shadow/shadow.go \
    's/\+registrar\+"\)\.Channels"/+registrar+").Channel"/' \
    go test -count=1 ./broadcastchannel
control "another registrar's channels are the package's" internal/event/shadow/shadow.go \
    's/\)\.Channels" && w\.is\(pathvalue\.Receiver\(call\)\) \{/).Channels" {/' \
    go test -count=1 ./broadcastchannel
control "a helper registers channels on another table" internal/event/shadow/shadow.go \
    's/if w\.is\(args\[0\]\) \{/if true {/' \
    go test -count=1 ./broadcastchannel
control "a generic package registers no channels" internal/event/shadow/shadow.go \
    's/\tfn = fn\.Origin\(\)\n//' \
    go test -count=1 ./broadcastchannel
control "a block in a function registers no channel for certain" internal/event/shadow/shadow.go \
    's/\t\t\tw\.block\(stmt\)\n\n\t\t\tcontinue\n/\t\t\t_ = stmt\n/' \
    go test -count=1 ./broadcastchannel
control "the channels of another package's function aren't known" internal/event/shadow/shadow.go \
    's/pass\.ExportObjectFact\(fn, &Fact\{own\}\)/_, _ = fn, own/' \
    go test -count=1 ./broadcastchannel
control "the channels of laravel.Routes come after no package's" internal/event/shadow/shadow.go \
    's/add\(given, c\.given\(given\)\)/_ = given/' \
    go test -count=1 ./broadcastchannel
control "the auth package dispatches no LoggedIn" internal/event/listener/listener.go \
    's/\t"go\.laravel\.com\/auth\.LoggedIn": [^\n]*\n//' \
    go test -count=1 -run TestAuthEventsAreTheFrameworks ./internal/event/listener
control "an event of a user that the package dispatches itself has no listener" internal/event/listener/listener.go \
    's/ && own\.At\(l\.Event\) == nil \{/ {/' \
    go test -count=1 ./event
control "a type parameter is no user" internal/event/listener/listener.go \
    's/if _, ok := account\.\(\*types\.TypeParam\); ok \{/if _, ok := account.(*types.TypeParam); ok \&\& false {/' \
    go test -count=1 ./event
control "any type is a user" internal/event/listener/listener.go \
    's/if !usertype\.Authenticatable\(account\) \{/if false {/' \
    go test -count=1 ./event
control "a user whose pointer has the methods never logs in" internal/event/listener/listener.go \
    's/if usertype\.Authenticatable\(argument\) \{/if false {/' \
    go test -count=1 ./event
control "a listener for the event of a user never runs" internal/event/listener/listener.go \
    's/if types\.Identical\(right, listened\) \|\| /if /' \
    go test -count=1 ./event
control "a guard for a user is one for its pointer" internal/event/listener/listener.go \
    's/argument != account && guards/guards/' \
    go test -count=1 ./event
control "a pointer that the package logs in never logs in" internal/event/listener/listener.go \
    's/ \|\| argument != account && guards\(pass, argument\) \{/ {/' \
    go test -count=1 ./event
control "a listener for an event is a guard" internal/event/listener/listener.go \
    's/ && !authEvents\[name\] && / \&\& /' \
    go test -count=1 ./event
control "an application's own event is a guard" internal/event/listener/listener.go \
    's/ && obj\.Name\(\) != "Registered"//' \
    go test -count=1 ./event
control "a laravel.Users is no guard" internal/event/listener/listener.go \
    's/ \|\| name == "go\.laravel\.com\.Users"\)/)/' \
    go test -count=1 ./event
control "a guard for one type is one for all" internal/event/listener/listener.go \
    's/types\.Identical\(instance\.TypeArgs\.At\(0\), t\)/instance.TypeArgs != nil \&\& t != nil/' \
    go test -count=1 ./event
control "a channel that may be there decides nothing" internal/event/shadow/shadow.go \
    's/if !slices\.ContainsFunc\(earlier\[:place\], takes\) \{/if true {/' \
    go test -count=1 ./broadcastchannel
control "a channel that comes later takes the names first" internal/event/shadow/shadow.go \
    's/earlier\[:place\], takes/earlier[place+1:], takes/' \
    go test -count=1 ./broadcastchannel
control "a call that registers channels again has a report for each" internal/event/shadow/shadow.go \
    's/if !twice \{/if !twice || true {/' \
    go test -count=1 ./broadcastchannel
control "a channel in an if stops the boot" internal/event/shadow/shadow.go \
    's/return e\.Sure && e\.Private/return e.Private/' \
    go test -count=1 ./broadcastchannel
control "a dispatch of an imported package isn't seen" internal/event/listener/listener.go \
    's/\t\tif imported\[key\(l\.Event\)\] \{/\t\tif imported[key(l.Event)] \&\& false {/' \
    go test -count=1 ./event
control "a dispatch of a package that an imported one imports isn't seen" internal/event/listener/listener.go \
    's/all := maps\.Clone\(imported\)/all := Dispatched{}/' \
    go test -count=1 ./event
control "an alias of an event is another event in a fact" internal/event/listener/listener.go \
    's/switch t := types\.Unalias\(t\)\.\(type\)/switch t := t.(type)/' \
    go test -count=1 ./event
control "a pointer to an event is the event in a fact" internal/event/listener/listener.go \
    's/return "\*" \+ key/return key/' \
    go test -count=1 ./event
control "a package that dispatches one event of a type dispatches all" internal/event/listener/listener.go \
    's/ \+ "\[" \+ key\(t\.TypeArgs\(\)\.At\(0\)\) \+ "\]"//' \
    go test -count=1 ./event
control "the events page shows a report that broadcastchannel doesn't give" docs/events.md \
    's/<code>the callback of the private channel orders\.latest/<code>the callback of the private channel orders.first/' \
    go test -count=1 -run TestDocsExamplesReportWhatTheDocsSay ./internal/readme
control --in-place "a channel that comes too late has no want" testdata/event/shadowed/shadowed.go \
    's/(channel\.PrivateRequest\("orders\.latest", billing\.Asks\("orders\.latest"\)\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAnEarlierChannelDecides ./oracle'
control --in-place "a channel that comes first has a want" testdata/event/shadowed/shadowed.go \
    's/(channel\.PrivateRequest\("orders\.latest", either\))/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestAnEarlierChannelDecides ./oracle'
control --in-place "a channel that is registered twice has other words" testdata/event/shadowed/shadowed.go \
    's/is registered twice\$`/is registered again\$`/' \
    sh -c 'cd testdata && go test -count=1 -run TestAChannelThatIsRegisteredTwiceStopsTheBoot ./oracle'
control --in-place "a listener for a pointer to a user has no want" testdata/event/signedin/signedin.go \
    's/(return laravel\.Listen\(greet\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAListenerForAPointersUserNeverRuns ./oracle'
control --in-place "a listener for a user has a want" testdata/event/signedin/signedin.go \
    's/(return laravel\.Listen\(run\[LoggedIn\]\) \},)/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestAListenerForAPointersUserNeverRuns ./oracle'
# The closes of shared Redis clients, redisclient's.
control "the close of a shared client has no report" internal/infra/redis/redis.go \
    's/selector\.Sel\.Name == "Close"/selector.Sel.Name == "Shut"/' \
    go test -count=1 ./redisclient
control "a close in a test has a report" internal/infra/redis/redis.go \
    's/ && !dispatch\.InTest\(pass, call\.Pos\(\)\)/ \&\& (true || !dispatch.InTest(pass, call.Pos()))/' \
    go test -count=1 ./redisclient
control "a close in main has a report" internal/infra/redis/redis.go \
    's/!inMain\(pass, stack\) &&/(true || !inMain(pass, stack)) \&\&/' \
    go test -count=1 ./redisclient
control "a method called main is the program's" internal/infra/redis/redis.go \
    's/decl\.Recv == nil && //' \
    go test -count=1 ./redisclient
control "redis.Connection gives no shared client" internal/infra/redis/redis.go \
    's/, redis \+ "Connection"\}/}/' \
    go test -count=1 ./redisclient
control "a registry of the code's own is the application's" internal/infra/redis/redis.go \
    's/name == lookup && c\.isRegistry\(selector\.X, seen\)/name == lookup \&\& (true || c.isRegistry(selector.X, seen))/' \
    go test -count=1 ./redisclient
control "a second result is a client" internal/infra/redis/redis.go \
    's/if at != 0 \{/if false \&\& at != 0 {/' \
    go test -count=1 ./redisclient
control "a variable that other code sets is a shared client" internal/infra/redis/redis.go \
    's/ \|\| c\.unknown\[v\] \{/ {/' \
    go test -count=1 ./redisclient
control "a parameter holds what it is given later" internal/infra/redis/redis.go \
    's/if c\.given\[v\] == nil \{\n\t\treturn nil\n\t\}/if false {\n\t\treturn nil\n\t}/' \
    go test -count=1 ./redisclient
control "a variable with one shared client is one" internal/infra/redis/redis.go \
    's/!slices\.ContainsFunc\(c\.given\[v\]/slices.ContainsFunc(c.given[v]/' \
    go test -count=1 ./redisclient
control "a type assertion hides the client" internal/infra/redis/redis.go \
    's/return at == 0 && c\.holds\(e\.X, 0, seen, wanted\)/return false/' \
    go test -count=1 ./redisclient
control "a conversion hides the client" internal/infra/redis/redis.go \
    's/return at == 0 && c\.holds\(e\.Args\[0\], 0, seen, wanted\)/return false/' \
    go test -count=1 ./redisclient
control "a package that replaces a connection has a report" internal/infra/redis/redis.go \
    's/methods \+ "Add", //' \
    go test -count=1 ./redisclient
control "a package that imports one that replaces a connection has a report" internal/infra/redis/redis.go \
    's/len\(program\.Facts\(pass\)\) > 0 \|\|/len(program.Facts(pass)) > 99 ||/' \
    go test -count=1 ./redisclient
control "a package keeps the fact of its import to itself" internal/infra/redis/redis.go \
    's/if changes \{/if changes \&\& len(pass.AllPackageFacts()) == 0 {/' \
    go test -count=1 ./internal/infra/redis
control "what only a test imports replaces a connection" internal/infra/redis/redis.go \
    's/program\.Facts\(pass\)/append(program.Facts(pass)[:0], pass.AllPackageFacts()...)/' \
    go test -count=1 ./redisclient
control "a package that removes a connection has a report" internal/infra/redis/redis.go \
    's/, methods \+ "Remove"\}/}/' \
    go test -count=1 ./redisclient
control --in-place "a close that the oracle sees has no want" testdata/infra/closed/closed.go \
    's/(redis\.From\(ctx\)\.Close\(\) \},) +\/\/ want [^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAClosedClientFailsEveryLaterCommand ./oracle'

# The translation analyzer.
control "a placeholder that starts with a digit is one" internal/localization/placeholder/placeholder.go \
    's/\(first\|0x20\) < '\''a'\''/false/' \
    go test -count=1 ./translation
control "Choice has no count of its own" internal/localization/placeholder/placeholder.go \
    's/own: "count"/own: ""/' \
    go test -count=1 ./translation
control "a name fills only as it is written" internal/localization/placeholder/placeholder.go \
    's/ \|\| placeholder == strings\.ToUpper\(name\)//' \
    go test -count=1 ./translation
control "a text without a space is checked" internal/localization/placeholder/placeholder.go \
    's/if !strings\.Contains\(key, " "\) \{/if key == "" {/' \
    go test -count=1 ./translation
control "names that are all used are reported" internal/localization/placeholder/placeholder.go \
    's/len\(unused\) == 0 \|\| len\(left\) == 0/len(left) == 0/; s/if len\(unused\) > 1 \{/if len(unused) != 1 {/' \
    go test -count=1 ./translation
control "a translation that reads the name is ignored" internal/localization/placeholder/placeholder.go \
    's/ \|\| read\.fills\(key, unused\)//' \
    go test -count=1 ./translation
control "a broken file is skipped" internal/localization/placeholder/placeholder.go \
    's/err != nil \|\| !t\.add\(data\) \{\n\t\t\treturn false/err != nil || !t.add(data) {\n\t\t\tcontinue/' \
    go test -count=1 ./translation
control "a package without files is checked" internal/localization/placeholder/placeholder.go \
    's/!read\.readable \|\| //' \
    go test -count=1 ./translation
control "a file that starts with a dot is read" internal/localization/placeholder/placeholder.go \
    's/ \|\| name\[0\] == '\''\.'\''//' \
    go test -count=1 ./translation
# The aiagent and aischema analyzers, and the streams of backgroundctx.
control "a limit of MaxSteps isn't read" internal/ai/chain/chain.go \
    's/case c\.name\(\) == "MaxSteps" && limit == nil:/case c.name() == "MaxStepz" \&\& limit == nil:/' \
    go test -count=1 ./aiagent
control "a limit below 1 is the default one" internal/ai/chain/chain.go \
    's/most = max\(n, 1\)/if n >= 1 {\n\t\t\tmost = n\n\t\t}/' \
    go test -count=1 ./aiagent
control "a repair adds no step" internal/ai/chain/chain.go \
    's/\n\t\t\tmost\+\+/\n\t\t\tmost += 0/' \
    go test -count=1 ./aiagent
control "another condition stops nothing" internal/ai/chain/chain.go \
    's/(n, ok := counted\(info, condition\)\n\t\tif !ok \{\n\t\t\t)return/$1continue/' \
    go test -count=1 ./aiagent
control "a count that equals the limit fails" internal/ai/chain/chain.go \
    's/least <= most/least < most/' \
    go test -count=1 ./aiagent
control "a threshold of 1 is never passed" internal/ai/threshold/threshold.go \
    's/token\.GTR, constant\.MakeInt64\(1\)/token.GEQ, constant.MakeInt64(1)/' \
    go test -count=1 ./aiagent
control "a tag of any field is read" internal/ai/threshold/threshold.go \
    's/; !ok \|\| basic\.Info\(\)&types\.IsBoolean == 0 \{/; !ok \&\& basic != nil {/' \
    go test -count=1 ./aiagent
control "a tag without a question is read" internal/ai/threshold/threshold.go \
    's/ \|\| strings\.TrimSpace\(tag\.Get\("ask"\)\) == ""//' \
    go test -count=1 ./aiagent
control "a field that JSON skips is asked" internal/ai/threshold/threshold.go \
    's/name == "-" \{/name == "none" {/' \
    go test -count=1 ./aiagent
control "a Timeout of a tool is read by nothing" internal/ai/chain/chain.go \
    's/if c\.of != "Definition" && c\.of != "Pending" \{/if false {/' \
    go test -count=1 ./aiagent
control "a Timeout of zero loses a limit" internal/ai/chain/chain.go \
    's/constant\.Sign\(v\) <= 0/constant.Sign(v) < -1000000000000/' \
    go test -count=1 ./aiagent
control "a Timeout has one fix whatever ends the chain" internal/ai/chain/chain.go \
    's/if runs\(pass\.TypesInfo, stack\) \{/if true {/' \
    go test -count=1 ./aiagent
control "a change of the type keeps the provider" internal/ai/chain/chain.go \
    's/ok \|\| !types\.Identical\(info\.TypeOf\(before\.expr\)[^\n]*\{/ok {/' \
    go test -count=1 ./aiagent
control "the same call twice undoes the first" internal/ai/chain/chain.go \
    's/case before\.name\(\) == c\.name\(\):/case false:/' \
    go test -count=1 ./aiagent
control "an empty list asks nobody" internal/ai/chain/chain.go \
    's/ \|\| len\(list\.expr\.Args\) == 0 \{/ {/' \
    go test -count=1 ./aiagent
control "a list that has the first provider loses it" internal/ai/chain/chain.go \
    's/return !ok \|\| other == name/return !ok || other == ""/' \
    go test -count=1 ./aiagent
control "a target that isn't written names no provider" internal/ai/chain/chain.go \
    's/return !ok \|\| other == name/return ok \&\& other == name/' \
    go test -count=1 ./aiagent
control "a target's methods hide its provider" internal/ai/chain/chain.go \
    's/c\.of == "ProviderTarget"/false/' \
    go test -count=1 ./aiagent
control "a stored prompt keeps no setting" internal/ai/chain/chain.go \
    's/!slices\.Contains\(stores, c\.name\(\)\)/true/' \
    go test -count=1 ./aiagent
control "a prompt from a variable stores nothing" internal/ai/chain/chain.go \
    's/if !adHoc\(info, e\) \{/if false {/' \
    go test -count=1 ./aiagent
control "an ad-hoc prompt may store" internal/ai/chain/chain.go \
    's/fn != nil && fn\.Pkg\(\) != nil && fn\.Pkg\(\)\.Path\(\) == pkg && fn\.Signature\(\)\.Recv\(\) == nil && \(fn\.Name\(\) == "Prompt" \|\| fn\.Name\(\) == "Structured"\)/fn != nil \&\& false/' \
    go test -count=1 ./aiagent
control "a prompt that ContinueWith resumes has a fix" internal/ai/chain/chain.go \
    's/resumes = resumes \|\| c\.name\(\) == "ContinueWith"/_ = resumes/' \
    go test -count=1 ./aiagent
control "a prompt that Approvals resumes has a fix" internal/ai/chain/chain.go \
    's/resumes = resumes \|\| c\.name\(\) == "Approvals"/_ = resumes/' \
    go test -count=1 ./aiagent
control "a variable that is set again is read" internal/ai/subagent/subagent.go \
    's/if variable\.Changed\(info, file, v\) \{/if false \&\& variable.Changed(info, file, v) {/' \
    go test -count=1 ./aiagent
control "a PrepareStep keeps the tools" internal/ai/subagent/subagent.go \
    's/if slices\.Contains\(rebuilds, name\) \{/if false {/' \
    go test -count=1 ./aiagent
control "an OnStepStart keeps the tools" internal/ai/subagent/subagent.go \
    's/"OnStepStart", //' \
    go test -count=1 ./aiagent
control "an agent that isn't known has no tools" internal/ai/subagent/subagent.go \
    's/return nil, false\n\}\n\n\/\/ function/return nil, true\n}\n\n\/\/ function/' \
    go test -count=1 ./aiagent
control "WithOutput drops the tools" internal/ai/subagent/subagent.go \
    's/return r\.tools\(call\.Args\[0\]\)/return nil, call != nil/' \
    go test -count=1 ./aiagent
control "a later tool of one name adds a tool" internal/ai/subagent/subagent.go \
    's/ \&\& r\.stays\(tool, tools\[i\+1:\]\) \{/ \&\& (i >= 0 || r.stays(tool, tools[i+1:])) {/' \
    go test -count=1 ./aiagent
control "a later tool without a known name has another" internal/ai/subagent/subagent.go \
    's/name == "" \|\| other == "" \|\| other == name/other != "" \&\& other == name/' \
    go test -count=1 ./aiagent
control "a tool's methods hide its name" internal/ai/subagent/subagent.go \
    's/return r\.name\(on\)/return r.name(on)[:0]/' \
    go test -count=1 ./aiagent
control "a shortened literal is a fix" internal/ai/subagent/subagent.go \
    's/!strings\.Contains\(written, "literal\)"\) && !strings\.Contains\(written, "…"\)/!strings.Contains(written, "?")/' \
    go test -count=1 ./aiagent
control "NeedsApprovalWhen needs approval" internal/ai/subagent/subagent.go \
    's/case "NeedsApprovalWhen":\n\t\t\treturn false/case "NeedsApprovalWhen":\n\t\t\treturn true/' \
    go test -count=1 ./aiagent
control "a variable of another variable is its own tool" internal/ai/subagent/subagent.go \
    's/(\t\tr\.seen = append\(r\.seen, v\)\n\t\te = value\n)/\t\tr.seen = append(r.seen, v)\n\t\treturn base\n/' \
    go test -count=1 ./aiagent
control "an enum is read where a schema replaces it" internal/ai/enum/enum.go \
    's/ok \|\| replaced\[m\.override\]/!ok || false/; s/!ok \|\| !ok \|\| false/!ok/' \
    go test -count=1 ./aischema
control "a type that gives its schema is read" internal/ai/enum/enum.go \
    's/if gives\(kind\) \{/if false \&\& gives(kind) {/' \
    go test -count=1 ./aischema
control "a nil pointer gives its schema" internal/ai/enum/enum.go \
    's/return nil, !ok \|\| !provides\(p\.Elem\(\)\)/return nil, true || ok \&\& p != nil/' \
    go test -count=1 ./aischema
control "a slice of bytes is a list" internal/ai/enum/enum.go \
    's/return isByte\(u\.Elem\(\)\)/return false/' \
    go test -count=1 ./aischema
control "a time is an object" internal/ai/enum/enum.go \
    's/return isTime\(t\)\n/return false\n/' \
    go test -count=1 ./aischema
control "an unexported field is in the schema" internal/ai/enum/enum.go \
    's/if !f\.Exported\(\) \{\n\t\t\tcontinue/if false {\n\t\t\tcontinue/' \
    go test -count=1 ./aischema
control "a field that JSON skips is in the schema" internal/ai/enum/enum.go \
    's/if json == "-" \{/if false {/' \
    go test -count=1 ./aischema
control "an embedded struct with a name is flattened" internal/ai/enum/enum.go \
    's/ok && json == "" \{/ok {/' \
    go test -count=1 ./aischema
control "a tag that panics is skipped" internal/ai/enum/enum.go \
    's/values, ok := parse\(tag\.Get\("ai"\)\)\n\t\tif !ok \{/values, ok := parse(tag.Get("ai"))\n\t\tif !ok \&\& false {/' \
    go test -count=1 ./aischema
control "a type that panics has an enum" internal/ai/enum/enum.go \
    's/reports, ok := w\.node\(t\)\n\t\tif !ok \{/reports, ok := w.node(t)\n\t\tif !ok \&\& false {/' \
    go test -count=1 ./aischema
control "an earlier field of a name keeps its report" internal/ai/enum/enum.go \
    's/\*props = slices\.Delete\(\*props, i, i\+1\)/_ = i/' \
    go test -count=1 ./aischema
control "the last field of a name has a fix" internal/ai/enum/enum.go \
    's/p\.reports\[j\]\.fix = ""/_ = j/' \
    go test -count=1 ./aischema
control "a number that is read from text has a fix" internal/ai/enum/enum.go \
    's/w\.special\(t, map\[string\]bool\{\}\) \|\| //' \
    go test -count=1 ./aischema
control "a duration has a fix" internal/ai/enum/enum.go \
    's/ \|\| encode\.Find\(t\) != nil \{/ || encode.Find(t) != nil \&\& false {/' \
    go test -count=1 ./aischema
control "a list of lists has a fix" internal/ai/enum/enum.go \
    's/if _, ok := item\.Underlying\(\)\.\(\*types\.Basic\); !ok \{/if _, ok := item.Underlying().(*types.Basic); !ok \&\& false {/' \
    go test -count=1 ./aischema
control "a space around a value is trimmed" internal/ai/enum/enum.go \
    's/if strings\.TrimSpace\(v\) != v \{/if false {/' \
    go test -count=1 ./aischema
control "a stream in a function that doesn't return is answered" internal/app/work/work.go \
    's/if !returned\(info, stack\) \{/if !returned(info, stack) \&\& stack == nil {/' \
    go test -count=1 ./backgroundctx
control "a stream that nothing cancels is over" internal/app/work/work.go \
    's/l, ok := c\.made\[variableOf\(info, ast\.Unparen\(arg\)\)\]\n\tif !ok \{/l, ok := c.made[variableOf(info, ast.Unparen(arg))]\n\tif !ok \&\& l.from != nil {/' \
    go test -count=1 ./backgroundctx
control "any parent of a context is a fix" internal/app/work/work.go \
    's/&& parameter\(info, params, from\)/\&\& (true || parameter(info, params, from))/' \
    go test -count=1 ./backgroundctx
control "the context of a transaction is a fix" internal/app/work/work.go \
    's/ && ended\.Is\(from\.Type\(\), ended\.Request\)\s*\{/ {/' \
    go test -count=1 ./backgroundctx
control "a stream that is set again is its first" internal/app/work/work.go \
    's/ && !variable\.Changed\(c\.pass\.TypesInfo, c\.body, v, s\) \{/ {/' \
    go test -count=1 ./backgroundctx
control "an ai package without SchemaProvider has it" internal/ai/enum/enum.go \
    's/(w := walker\{pass: pass, [^\n]*\n)/$1\t\t_ = fn.Pkg().Scope().Lookup("SchemaProvider").Type()\n/' \
    go test -count=1 -run TestNoAnalyzerPanicsUnderGoVet ./internal/oddcode
control "a Schema method of any signature gives the schema" internal/ai/enum/enum.go \
    's/if signature\.Params\(\)\.Len\(\) != 0 \|\| /if /' \
    go test -count=1 ./aischema
control "a tag on a field of any type has a fix" internal/ai/enum/enum.go \
    's/ && types\.Identical\(f\.Type\(\), f\.Origin\(\)\.Type\(\)\)//' \
    go test -count=1 ./aischema
control "an exported agent keeps its schema" internal/ai/kept/kept.go \
    's/ \|\| v\.Kind\(\) == types\.PackageVar && v\.Exported\(\) && !sealed\(v\.Type\(\)\) \{/ {/' \
    go test -count=1 ./aischema
control "an agent that an exported function returns keeps its schema" internal/ai/kept/kept.go \
    's/\(fn\.Exported\(\) \|\| /(/' \
    go test -count=1 ./aischema
control "an agent that a method returns keeps its schema" internal/ai/kept/kept.go \
    's/ \|\| fn\.Signature\(\)\.Recv\(\) != nil//' \
    go test -count=1 ./aischema
control "an agent in a named result keeps its schema" internal/ai/kept/kept.go \
    's/ \|\| v\.Kind\(\) == types\.ResultVar//' \
    go test -count=1 ./aischema
control "an agent that another package is given keeps its schema" internal/ai/kept/kept.go \
    's/if fn\.Pkg\(\) != w\.pass\.Pkg \|\| /if /' \
    go test -count=1 ./aischema
control "an agent keeps its schema with another output" internal/ai/kept/kept.go \
    's/return !replaces\(fn\)/return true/' \
    go test -count=1 ./aischema
control "an exported tool variable may take another schema" internal/ai/kept/kept.go \
    's/ && !sealed\(v\.Type\(\)\)//' \
    go test -count=1 ./aischema
control "a tool that an exported function returns may take another schema" internal/ai/kept/kept.go \
    's/ && !sealed\(results\.At\(0\)\.Type\(\)\)//' \
    go test -count=1 ./aischema
control "a list of tools may take another schema" internal/ai/kept/kept.go \
    's/t = list\.Elem\(\)/_ = list/' \
    go test -count=1 ./aischema
control "each type of ai keeps its tools" internal/ai/kept/kept.go \
    's/ \&\& named\.Obj\(\)\.Name\(\) == "Tool"//' \
    go test -count=1 ./aischema
control "a type named Tool is that of ai" internal/ai/kept/kept.go \
    's/ofAI\(named\.Obj\(\)\) \&\& named/named/' \
    go test -count=1 ./aischema
control "the Spec of a tool leaves its schema" internal/ai/kept/kept.go \
    's/s\.Obj\(\)\.Name\(\) == "Spec"/false/' \
    go test -count=1 ./aischema
control "a method of a generic type has no use" internal/ai/kept/kept.go \
    's/obj = fn\.Origin\(\)/_ = fn/' \
    go test -count=1 ./aischema
control "the default provider is one without a name" internal/ai/chain/chain.go \
    's/v == nil \|\| constant\.StringVal\(v\) == ""/v == nil/' \
    go test -count=1 ./aiagent
control "an exported tool never changes" internal/ai/subagent/subagent.go \
    's/!ok \|\| v\.Exported\(\) \|\| /!ok || /' \
    go test -count=1 ./aiagent
control "a stream that a function reads in the return is returned" internal/app/work/work.go \
    's/(\t\tdefault:\n\t\t\treturn false\n\t\t\}\n\t\}\n\}\n\n\/\/ parameter)/\t\tcase *ast.CallExpr:\n$1/' \
    go test -count=1 ./backgroundctx
control "WithBody keeps the stream" internal/app/work/work.go \
    's/"Then", "WithBody"/"Then"/' \
    go test -count=1 ./backgroundctx
control "OnFinish ends a chain" internal/app/work/work.go \
    's/e = on\.Fun\n/return nil\n/' \
    go test -count=1 ./backgroundctx

# The locks, the messages that are sent at once, and the Slack actions: the cachelock,
# queuedmessage, and slackaction analyzers.
control "a lock of a test has a report" internal/infra/lock/lock.go \
    's/if !dispatch\.InTest\(c\.pass, n\.Pos\(\)\) \{/if !dispatch.InTest(c.pass, n.Pos()) || true {/' \
    go test -count=1 ./cachelock
control "Refresh doesn't take a lock" internal/infra/lock/lock.go \
    's/"BlockRun", "Refresh", /"BlockRun", /' \
    go test -count=1 ./internal/infra/lock
control "a lock of a named store isn't new" internal/infra/lock/lock.go \
    's/== cache\+"Lock" \|\| fn\.FullName\(\) == "[^"]*"/== cache+"Lock"/' \
    go test -count=1 ./cachelock
control "a duration of a test has a report" internal/infra/duration/duration.go \
    's/if dispatch\.InTest\(pass, n\.Pos\(\)\) \{/if dispatch.InTest(pass, n.Pos()) \&\& false {/' \
    go test -count=1 ./durationunit
control "a function of any package needs a unit" internal/infra/duration/duration.go \
    's/if !ok \|\| !ours\(fn\) \{/if !ok || fn.Pkg() == nil {/' \
    go test -count=1 ./durationunit
control "a field of any package needs a unit" internal/infra/duration/duration.go \
    's/v\.IsField\(\) && ours\(v\) && /v.IsField() \&\& /' \
    go test -count=1 ./durationunit
control "a method through an interface isn't read" internal/infra/duration/duration.go \
    's/if !ok \|\| !ours\(fn\) \{/if !ok || !ours(fn) || typeutil.StaticCallee(r.pass.TypesInfo, call) == nil {/' \
    go test -count=1 ./durationunit
control "only the first of the last durations is read" internal/infra/duration/duration.go \
    's/params\.At\(min\(i, params\.Len\(\)-1\)\)/params.At(i)/' \
    go test -count=1 ./durationunit
control "a list of durations is one" internal/infra/duration/duration.go \
    's/ \|\| spelled == "\[\]"\+typeName//' \
    go test -count=1 ./durationunit
control "a duration that is assigned isn't read" internal/infra/duration/duration.go \
    's/n\.Tok == token\.ASSIGN \|\| //' \
    go test -count=1 ./durationunit
control "the precision of a database needs a unit" internal/infra/duration/duration.go \
    's/ && v\.Name\(\) != "TimePrecision"//' \
    go test -count=1 ./durationunit
control "a lock that nobody takes needs a lifetime" internal/infra/duration/duration.go \
    's/return r\.idle\[call\]/return false/' \
    go test -count=1 ./durationunit
control "no lock needs a lifetime" internal/infra/lock/lock.go \
    's/out\[l\.made\] = !slices/out[l.made] = true || !slices/' \
    go test -count=1 ./durationunit
control "a duration with a unit has none" internal/infra/duration/duration.go \
    's/ \|\| r\.hasUnit\(e\) \{/ {/' \
    go test -count=1 ./durationunit
control "a constant hides its unit" internal/infra/duration/duration.go \
    's/found = found \|\| r\.hasUnit\(value\)/_ = value/' \
    go test -count=1 ./durationunit
control "a typed constant of another package has no unit" internal/infra/duration/duration.go \
    's/\t\t\t\tfound = true\n/\t\t\t\tfound = false\n/' \
    go test -count=1 ./durationunit
control "each constant has a unit" internal/infra/duration/duration.go \
    's/!ok \|\| basic\.Info\(\)&types\.IsUntyped == 0/basic != nil || !ok/' \
    go test -count=1 ./durationunit
control "a number of times is a duration" internal/infra/duration/duration.go \
    's/ && \(n\.Tok == token\.ASSIGN \|\| .*?token\.SUB_ASSIGN\) \{/ \&\& n.Tok != token.DEFINE {/' \
    go test -count=1 ./durationunit
control "a time that is added isn't read" internal/infra/duration/duration.go \
    's/ \|\| n\.Tok == token\.ADD_ASSIGN//' \
    go test -count=1 ./durationunit
control "a key of a map is a field" internal/infra/duration/duration.go \
    's/if key, ok := entry\.Key\.\(\*ast\.Ident\); ok \{\n/if selector, ok := entry.Key.(*ast.SelectorExpr); ok {\n\t\t\t\t\t\tr.field(selector.Sel, entry.Value)\n\t\t\t\t\t} else if key, ok := entry.Key.(*ast.Ident); ok {\n/' \
    go test -count=1 ./durationunit
control "a zero or less needs a unit" internal/infra/duration/duration.go \
    's/if n <= 0 \|\| /if n == 0 || /; s/d > 0 \{/d != 0 {/' \
    go test -count=1 ./durationunit
control "a month in seconds is meant in nanoseconds" internal/infra/duration/duration.go \
    's/ && \(n > years \|\| n%day != 0\)//' \
    go test -count=1 ./durationunit
control "a million of nanoseconds is a mistake" internal/infra/duration/duration.go \
    's/n > years \|\| n%day != 0/n > years/' \
    go test -count=1 ./durationunit
control "ten years of seconds are a mistake" internal/infra/duration/duration.go \
    's/n > years \|\| n%day != 0/n%day != 0/' \
    go test -count=1 ./durationunit
control --in-place "a value without a unit has no want" testdata/infra/unitless/unitless.go \
    's/(cache\.Put\(ctx, Name, 1, 60\) \},) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAValueWithoutAUnitIsGone ./oracle'
control --in-place "a value with a unit has a want" testdata/infra/unitless/unitless.go \
    's/(cache\.Put\(ctx, Name, 1, 60\*time\.Second\) \},)/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestAValueWithoutAUnitIsGone ./oracle'
control "a lock that another function gets is still free" internal/infra/lock/lock.go \
    's/(u\.method != "ForceRelease":\n\t+)return/$1continue/' \
    go test -count=1 ./cachelock
control "a lock of the whole package is one function's" internal/infra/lock/lock.go \
    's/ && v\.Parent\(\) != c\.pass\.Pkg\.Scope\(\)//' \
    go test -count=1 ./cachelock
control "a lock that a function is given is new" internal/infra/lock/lock.go \
    's/ && c\.made\[v\] != nil//' \
    go test -count=1 ./cachelock
control "a restored lock is new" internal/infra/lock/lock.go \
    's/call != nil && IsNew\(pass, call\)/call != nil/' \
    go test -count=1 ./cachelock
control "one Acquire of two is the only one" internal/infra/lock/lock.go \
    's/if len\(took\) != 1 \|\|/if len(took) == 0 ||/' \
    go test -count=1 ./cachelock
control "a mark that is never released guards work" internal/infra/lock/lock.go \
    's/ \|\| len\(released\) == 0 \|\| / || /' \
    go test -count=1 ./cachelock
control "an Acquire on a line of its own is read" internal/infra/lock/lock.go \
    's/\(alone \|\| dropsFirst\(took\[0\]\.around\)\)/dropsFirst(took[0].around)/' \
    go test -count=1 ./cachelock
control "a named result of an Acquire is dropped" internal/infra/lock/lock.go \
    's/return ok && id\.Name == "_"/return ok \&\& id != nil/' \
    go test -count=1 ./cachelock
control "an Acquire whose results are dropped on purpose has a report" internal/infra/lock/lock.go \
    's/ && !blank\(assign\.Lhs\[1\]\)//' \
    go test -count=1 ./cachelock
control "a restored lock is taken by an Acquire" internal/infra/lock/lock.go \
    's/ \|\| c\.restored\[v\] \{/ {/' \
    go test -count=1 ./cachelock
control "a Block whose error is dropped on purpose has a report" internal/infra/lock/lock.go \
    's/case took\[0\]\.method == "Block" && alone:/case took[0].method == "Block":/' \
    go test -count=1 ./cachelock
control "the parentheses around a lock hide its use" internal/infra/lock/lock.go \
    's/if _, ok := stack\[i-1\]\.\(\*ast\.ParenExpr\); !ok \{/if _, ok := stack[i-1].(*ast.ParenExpr); !ok || true {/' \
    go test -count=1 ./cachelock
control "a call that gives two values gives the second alone" internal/infra/lock/lock.go \
    's/if i < 0 \|\| len\(names\) != len\(values\) \{/if i < 0 {/' \
    go test -count=1 ./cachelock
control "a method of a lock that a call is given is called" internal/infra/lock/lock.go \
    's/if !ok \|\| call\.Fun != stack\[i\] \{/if !ok {/' \
    go test -count=1 ./cachelock
control --in-place "a lifetime without a unit has no want" testdata/infra/unitless/unitless.go \
    's/(Lock\(Name, 1\)\.Block\(ctx, time\.Second\) \},) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestALockWithoutAUnitKeepsNobodyOut ./oracle'
control --in-place "a lifetime with a unit has a want" testdata/infra/unitless/unitless.go \
    's/(Lock\(Name, brief\)\.Block\(ctx, time\.Second\) \},)/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestALockWithoutAUnitKeepsNobodyOut ./oracle'
control --in-place "a wait without a unit has no want" testdata/infra/unitless/unitless.go \
    's/(Block\(ctx, 5\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAWaitWithoutAUnitFails ./oracle'
control --in-place "a release by another lock has no want" testdata/infra/locked/locked.go \
    's/(defer cache\.Lock\(Name, time\.Minute\)\.Release\(ctx\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAReleaseByAnotherLockFreesNothing ./oracle'
control --in-place "work without the lock has no want" testdata/infra/locked/locked.go \
    's/(_, err := lock\.Acquire\(ctx\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestWorkRunsWithoutTheLock ./oracle'
control --in-place "work with the lock has a want" testdata/infra/locked/locked.go \
    's/(ok, err := lock\.Acquire\(ctx\))/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestWorkRunsWithoutTheLock ./oracle'
control "the storage page shows a duration's report that durationunit doesn't give" docs/infra.md \
    's/<code>cache\.Put gets a duration of 60ns/<code>cache.Put gets a duration of 61ns/' \
    go test -count=1 -run TestDocsExamplesReportWhatTheDocsSay ./internal/readme
control "a text message has no queue" internal/event/placement/placement.go \
    's/\t"go\.laravel\.com\/sms": [^\n]*\n//' \
    go test -count=1 ./queuedmessage
control "any call before Send places a message" internal/event/placement/placement.go \
    's/if slices\.Contains\(setters, fn\.Name\(\)\) && /if /' \
    go test -count=1 ./queuedmessage
control "a delay of zero is lost" internal/event/placement/placement.go \
    's/ && !zero\(info\.Types\[call\.Args\[0\]\]\.Value\)//' \
    go test -count=1 ./queuedmessage
control "the empty queue is a queue" internal/event/placement/placement.go \
    's/return constant\.StringVal\(value\) == ""/return false/' \
    go test -count=1 ./queuedmessage
control "the delays of a test are read" internal/event/placement/placement.go \
    's/ \|\| dispatch\.InTest\(pass, call\.Pos\(\)\)/ || dispatch.InTest(pass, call.Pos()) \&\& false/' \
    go test -count=1 ./queuedmessage
control "the calls before Send are named from the last" internal/event/placement/placement.go \
    's/\tslices\.Reverse\(names\)\n//' \
    go test -count=1 ./queuedmessage
control "two calls before Send are one" internal/event/placement/placement.go \
    's/if len\(names\) == 1 \{/if true {/' \
    go test -count=1 ./queuedmessage
control "the fix for a SendAll is Queue" internal/event/placement/placement.go \
    's/"Queue" \+ strings\.TrimPrefix\(fn\.Name\(\), "Send"\)/"Queue"/' \
    go test -count=1 ./queuedmessage
control "OnQueue doesn't place a message" internal/event/placement/placement.go \
    's/"OnConnection", "OnQueue"\}/"OnConnection"}/' \
    go test -count=1 ./internal/event/placement
control --in-place "a delayed email that is sent has no want" testdata/event/delayed/delayed.go \
    's/(Delay\(10 ?\* ?time\.Minute\)\.Send\(ctx, welcome\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAMessageWithADelayIsSentAtOnce ./oracle'
control --in-place "a queued email has a want" testdata/event/delayed/delayed.go \
    's/(Delay\(soon\)\.Queue\(ctx, welcome\) \},)/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestAMessageWithADelayIsSentAtOnce ./oracle'
control "what only a test imports lists an action" internal/event/action/action.go \
    's/program\.Facts\(pass\)/append(program.Facts(pass)[:0], pass.AllPackageFacts()...)/' \
    go test -count=1 ./slackaction
control "a package without Slack isn't read for its options" internal/event/action/action.go \
    's/return p\.Path\(\) == "go\.laravel\.com" \|\| /return /' \
    go test -count=1 ./slackaction
control "the name of another package's action isn't known" internal/event/action/action.go \
    's/r\.names\[name\.Method\] = name\.Returns/_ = name/' \
    go test -count=1 ./slackaction
control "an ActionName without a body returns a name" internal/event/action/action.go \
    's/if fd\.Body == nil \|\| len\(fd\.Body\.List\) == 0 \{/if fd.Body == nil {/' \
    go test -count=1 ./slackaction
control "a bare return of an ActionName has a value" internal/event/action/action.go \
    's/if !ok \|\| len\(result\.Results\) != 1 \{/if !ok {/' \
    go test -count=1 ./slackaction
control "a number is a name of an action" internal/event/action/action.go \
    's/ \|\| value\.Kind\(\) != constant\.String//' \
    go test -count=1 ./slackaction
control "a computed name of an action is a constant" internal/event/action/action.go \
    's/if value == nil \|\| value/if value != nil \&\& value/' \
    go test -count=1 ./slackaction
control "a list of actions that init adds to is whole" internal/event/action/action.go \
    's/variable\.Changed\(r\.pass\.TypesInfo, f, v\)/variable.Changed(r.pass.TypesInfo, f, v) \&\& false/' \
    go test -count=1 ./slackaction
control "a button of a test is posted" internal/event/action/action.go \
    's/if dispatch\.InTest\(r\.pass, n\.Pos\(\)\) \{/if dispatch.InTest(r.pass, n.Pos()) \&\& false {/' \
    go test -count=1 ./slackaction
control "a list that is assigned later is whole" internal/event/action/action.go \
    's/selector\.Sel\.Name == field && isList/selector.Sel.Name == "" \&\& isList/' \
    go test -count=1 ./slackaction
control "a spread list of actions is one action" internal/event/action/action.go \
    's/if call\.Ellipsis != token\.NoPos \{/if call.Ellipsis == token.NoPos {/' \
    go test -count=1 ./slackaction
control "a package lists no actions" internal/event/action/action.go \
    's/"\(\*go\.laravel\.com\.Registrar\)\."\+field/"(*go.laravel.com.Registrar)."/' \
    go test -count=1 ./slackaction
control "the options of a command answer clicks" internal/event/action/action.go \
    's/\} else if value\(lit, "Routes"\) != nil \{/} else {/' \
    go test -count=1 ./slackaction
control "an action of any type is known" internal/event/action/action.go \
    's/if types\.IsInterface\(t\) \|\| r\.name\(t\) == "" \{\n(\t+return names)/if r.name(t) == "" {\n$1/' \
    go test -count=1 ./slackaction
control "a listed action without a known name is another" internal/event/action/action.go \
    's/if types\.IsInterface\(t\) \|\| r\.name\(t\) == "" \{\n(\t+return names)/if types.IsInterface(t) {\n$1/' \
    go test -count=1 ./slackaction
control "a nil list of actions isn't known" internal/event/action/action.go \
    's/if r\.pass\.TypesInfo\.Types\[e\]\.IsNil\(\) \{/if false {/' \
    go test -count=1 ./slackaction
control "a list of another package isn't found" internal/event/action/action.go \
    's/\t\tid = selector\.Sel\n/\t\t_ = selector\n/' \
    go test -count=1 ./slackaction
control "one unknown list leaves the others certain" internal/event/action/action.go \
    's/\t\tif p\.Unknown \{\n/\t\tif false {\n/' \
    go test -count=1 ./slackaction
control "a button without an application does nothing" internal/event/action/action.go \
    's/case listed\[used\.Name\] \|\| !app:/case listed[used.Name]:/' \
    go test -count=1 ./slackaction
control "a button is reported in another package" internal/event/action/action.go \
    's/case p\.Path == r\.own\.Path:/case used.at != nil:/' \
    go test -count=1 ./internal/event/action
control "each button of an action has a report" internal/event/action/action.go \
    's/\t\tlisted\[used\.Name\] = true\n//' \
    go test -count=1 ./slackaction
control "the fix lists an action in a package that can't import it" internal/event/action/action.go \
    's/if r\.at != nil \{\n\t+words/if true {\n\t\t\twords/' \
    go test -count=1 ./slackaction
control "an action of a type without a name has a declaration" internal/event/action/action.go \
    's/\tif !ok \{\n\t\treturn\n\t\}\n\tfix := /\t_ = ok\n\tfix := /' \
    go test -count=1 -run TestNoAnalyzerPanicsAgain ./internal/oddcode
control "a pointer to an action has a name of its own" internal/event/action/action.go \
    's/return strings\.TrimPrefix\(jobtype\.Name\(t\), "\*"\)/return strings.TrimPrefix(jobtype.Name(t), "")/' \
    go test -count=1 ./slackaction
control "an ActionName with an argument names an action" internal/event/action/action.go \
    's/jobtype\.Signature\(t, naming\) == "\(\) string"/jobtype.Signature(t, naming) != ""/' \
    go test -count=1 ./slackaction
control "the fix lists a value for a pointer" internal/event/action/action.go \
    's/star, elem = "&", pointer\.Elem\(\)/star, elem = "", pointer.Elem()/' \
    go test -count=1 ./slackaction
control "the fix names an unexported action" internal/event/action/action.go \
    's/ && named\.Obj\(\)\.Exported\(\)/ \&\& named != nil/' \
    go test -count=1 ./slackaction
control "the fix writes a number as a struct" internal/event/action/action.go \
    's/if _, ok := elem\.Underlying\(\)\.\(\*types\.Struct\); ok && /if /' \
    go test -count=1 ./slackaction
control "a users menu has no action" internal/event/action/action.go \
    's/, slack \+ "UsersSelect"\}/}/' \
    go test -count=1 ./internal/event/action
control "a package passes on nothing of its imports" internal/event/action/action.go \
    's/pass\.ExportPackageFact\(&Fact\{all\}\)/pass.ExportPackageFact(\&Fact{[]Package{r.own}})/' \
    go test -count=1 ./internal/event/action
control --in-place "an unlisted action has no want" testdata/event/clicked/routed/routed.go \
    's/return laravel\.Options\{ \/\/ want[^\n]*/return laravel.Options{ \/\/ want `^the application has actions.Approve`/' \
    sh -c 'cd testdata && go test -count=1 -run TestAClickOnAnUnlistedActionDoesNothing ./oracle'
control "the events page shows an action's report that slackaction doesn't give" docs/events.md \
    's/has requests\.Refund: add/has requests.Approve: add/' \
    go test -count=1 -run TestDocsExamplesReportWhatTheDocsSay ./internal/readme
control "an empty HTML is a body" internal/event/body/body.go \
    's/return constantValue == nil \|\| constant\.StringVal\(constantValue\) != ""/return constantValue == nil || true/' \
    go test -count=1 ./mailbody
control "a View that may be empty replaces the HTML" internal/event/body/body.go \
    's/constantText\(pass, view\) != ""/view != nil/' \
    go test -count=1 ./mailbody
control "a Sprintf of a verb holds text" internal/event/body/body.go \
    's/ && !strings\.HasPrefix\(format, "%"\)/ \&\& !strings.HasPrefix(format, "\\x00")/' \
    go test -count=1 ./mailbody
control "any call may hold text" internal/event/body/body.go \
    's/\n\t\}\n\n\treturn false\n\}\n\n\/\/ handed/\n\t}\n\n\treturn true\n}\n\n\/\/ handed/' \
    go test -count=1 ./mailbody
control "a sum holds no text" internal/event/body/body.go \
    's/value\.Op == token\.ADD && \(nonEmpty/value.Op == token.SUB \&\& (nonEmpty/' \
    go test -count=1 ./mailbody
control "a Build that the package calls is read" internal/event/body/body.go \
    's/return anyOf \|\| used\[method\]/return anyOf/' \
    go test -count=1 ./mailbody
control "a Build that its package calls has a fact" internal/event/body/body.go \
    's/\(fn == nil \|\| again\(fn\)\)/fn == nil/' \
    go test -count=1 ./mailbody
control "an email that another package sends has no fact" internal/event/body/body.go \
    's/pass\.ExportObjectFact\(fn, &fact\)/_, _ = fn, fact/' \
    go test -count=1 ./mailbody
control "an email is sent as it is without a call of the framework" internal/event/body/body.go \
    's/return s\.fn == fn \}\)\n/return s.fn == fn || true })\n/; s/fn != nil && slices/fn != nil || slices/' \
    go test -count=1 ./mailbody
control "an email that a function gives is that of its type" internal/event/body/body.go \
    's/ok && types\.IsInterface\(pass\.TypesInfo\.TypeOf\(e\)\)/ok \&\& call == nil/' \
    go test -count=1 ./mailbody
control "each send of an email has a report" internal/event/body/body.go \
    's/return other\.fn == s\.fn \}/return false \&\& other.fn == s.fn }/' \
    go test -count=1 ./mailbody
control "a test sends the application's emails" internal/event/body/body.go \
    's/ \|\| dispatch\.InTest\(pass, e\.Pos\(\)\)/ || false \&\& dispatch.InTest(pass, e.Pos())/' \
    go test -count=1 ./mailbody
control "a function of the application gets the message as it is" internal/event/body/body.go \
    's/ \|\| !strings\.HasPrefix\(fn\.Pkg\(\)\.Path\(\), framework\)//' \
    go test -count=1 ./mailbody
control "the Mail of any struct is a notification's" internal/event/body/body.go \
    's/!rebuilt\(nil\) && isNamed\(pass\.TypesInfo\.TypeOf\(cur\.Parent\(\)\.Parent\(\)\.Node\(\)\.\(ast\.Expr\)\), notificationPath, "Messages"\)/!rebuilt(nil)/' \
    go test -count=1 ./mailbody
control "a mailable that wraps another changes nothing" internal/event/body/body.go \
    's/anyOf = anyOf \|\| types\.IsInterface/anyOf = anyOf || false \&\& types.IsInterface/' \
    go test -count=1 ./mailbody
control "a mailable that a type assertion reads is sent as it is" internal/event/body/body.go \
    's/anyOf = anyOf \|\| isNamed/anyOf = anyOf || false \&\& isNamed/' \
    go test -count=1 ./mailbody
control "the Mail of a notification that is read is sent as it is" internal/event/body/body.go \
    's/!rebuilt\(nil\) && //' \
    go test -count=1 ./mailbody
control "an email that a test builds is changed" internal/event/body/body.go \
    's/!inTests && dispatch\.InTest\(pass, n\.Pos\(\)\)/!inTests \&\& false/' \
    go test -count=1 ./mailbody
control "an email that a test makes and reads is sent as it is" internal/event/body/body.go \
    's/again = rebuiltInTests/_ = rebuiltInTests/' \
    go test -count=1 ./mailbody
control "a body with a want is sent" testdata/event/mailbody/mailbody.go \
    's/View: view, HTML: draft/View: "", HTML: draft/' \
    sh -c 'cd testdata && go test -count=1 -run TestABodyThatAnotherReplacesIsNotSent ./oracle'
# A name with a "#" of a Slack action.
control "an ActionName without a # is reported" internal/event/action/action.go \
    's/!strings\.Contains\(name, "#"\) \|\| //' \
    go test -count=1 ./slackaction
control "an ActionName of a type that is no action is reported" internal/event/action/action.go \
    's/jobtype\.Signature\(action, "Handle"\) != handle \|\| jobtype/jobtype/' \
    go test -count=1 ./slackaction
control "an ActionName of the pointer alone names the value" internal/event/action/action.go \
    's/action := t\n/action := types.NewPointer(t)\n/' \
    go test -count=1 ./slackaction
control "an ActionName in a test is reported" internal/event/action/action.go \
    's/ \|\| dispatch\.InTest\(r\.pass, fd\.Pos\(\)\)//' \
    go test -count=1 ./slackaction
# End of the locks and the messages.
# The HTTP writes whose response is dropped, the httpresult analyzer.
control "Retry fails no refused request" internal/infra/unread/unread.go \
    's/"EnsureSuccessful", "Retry", /"EnsureSuccessful", /' \
    go test -count=1 ./httpresult
control "an error that nobody reads is missed" internal/infra/unread/unread.go \
    's/!read\(pass, body, result, lhs\[1\]\)/!read(pass, body, result, lhs[1]) \&\& false/' \
    go test -count=1 ./httpresult
control "the application sets no options on its client" internal/infra/unread/unread.go \
    's/== "HTTP"/== "http"/' \
    go test -count=1 ./httpresult
control "a program knows only the options of its direct imports" internal/infra/unread/unread.go \
    's/pass\.ExportPackageFact\(\&fact\)/pass.ExportPackageFact(\&Fact{customized, application, shared})/' \
    go test -count=1 ./internal/infra/unread
control "a program without an application has a client of its own" internal/infra/unread/unread.go \
    's/main == nil \|\| !fact\.Application/main == nil/' \
    go test -count=1 ./httpresult
control "a write that two imports know of has two reports" internal/infra/unread/unread.go \
    's/return a\.Place == b\.Place/return false/' \
    go test -count=1 ./internal/infra/unread
control "a write of another module is the user's" internal/infra/unread/unread.go \
    's/else if hint\.Ours\(/else if true || hint.Ours(/' \
    go test -count=1 ./internal/infra/unread
control "New gives a client with the options of the application" internal/infra/unread/unread.go \
    's/return fn\.Name\(\) != "New", true/return true, true/' \
    go test -count=1 ./httpresult
control "a Get writes" internal/infra/unread/unread.go \
    's/"Post", "Put", "Patch"\}/"Post", "Put", "Patch", "Get"}/' \
    go test -count=1 ./httpresult
control --in-place "a refused write has no want" testdata/infra/response/dropped/dropped.go \
    's/ \/\/ want `[^\n]*//' \
    sh -c 'cd testdata && go test -count=1 -run TestARefusedWriteGivesNoError ./oracle'
control --in-place "a refused write of a package has no want" testdata/infra/response/unheard/unheard.go \
    's/ \/\/ want `[^\n]*//' \
    sh -c 'cd testdata && go test -count=1 -run TestARefusedWriteGivesNoError ./oracle'
# The paths that a disk is given, and the texts that are read as a decimal: the
# storagepath and numeric analyzers.
control "a method of a disk takes no path" internal/infra/path/path.go \
    's/name, _ = strings\.CutPrefix\(name, method\)/name = method/' \
    go test -count=1 ./storagepath
control "web.DiskFile takes no path" internal/infra/path/path.go \
    's/case "go\.laravel\.com\/web\.DiskFile", /case /' \
    go test -count=1 ./storagepath
control "an upload is stored under no directory" internal/infra/path/path.go \
    's/case "\(\*go\.laravel\.com\/web\.Upload\)\.Store", /case /' \
    go test -count=1 ./storagepath
control "the destination of a copy isn't a path" internal/infra/path/path.go \
    's/("Copy": +\{\{1, file\}), \{2, file\}/$1/' \
    go test -count=1 ./internal/infra/path
control "a list of the root of a disk names no file" internal/infra/path/path.go \
    's/("Files": +\{\{1, )orRoot/$1file/' \
    go test -count=1 ./storagepath
control "one call that gives the arguments of a disk has several" internal/infra/path/path.go \
    's/if path\.at >= len\(args\) \{/if false {/' \
    go test -count=1 ./storagepath
control "one call that gives the arguments of an upload has several" internal/infra/path/path.go \
    's/if len\(args\) < 3 \{/if false {/' \
    go test -count=1 ./storagepath
control "the name of an upload isn't read" internal/infra/path/path.go \
    's/if len\(args\) > 3 \{/if false {/' \
    go test -count=1 ./storagepath
control "the slash of a directory that may be empty is certain" internal/infra/path/path.go \
    's/ \|\| shortest == "\/" \{/ \&\& shortest == "" {/' \
    go test -count=1 ./storagepath
control "a path is reported that some text makes right" internal/infra/path/path.go \
    's/ \|\| shortest == "\/" \{/ \&\& shortest == "" {/' \
    go test -count=1 ./internal/infra/path
control "the unknown part of a path is empty" internal/infra/path/path.go \
    's/const unknown = "x"/const unknown = ""/' \
    go test -count=1 ./storagepath
control "a sum of paths isn't read" internal/infra/path/path.go \
    's/\t\treturn text\(info, e\.X, rest\) \+ text\(info, e\.Y, rest\)\n//' \
    go test -count=1 ./storagepath
control "any function formats a path" internal/infra/path/path.go \
    's/fn == nil \|\| fn\.FullName\(\) != "fmt\.Sprintf" \{/fn == nil {/' \
    go test -count=1 ./storagepath
control "a function in a variable that makes a path names one" internal/infra/path/path.go \
    's/fn == nil \|\| fn\.FullName\(\) != /fn.FullName() != /' \
    go test -count=1 ./storagepath
control "a function in a variable that takes a path names one" internal/infra/path/path.go \
    's/if fn == nil \{/if false {/' \
    go test -count=1 ./storagepath
control "the verbs of a format are text of the path" internal/infra/path/path.go \
    's/verb\.ReplaceAllLiteralString\((text\(info, e\.Args\[0\], rest\)), rest\)/$1/' \
    go test -count=1 ./storagepath
control "nothing follows the format of a path" internal/infra/path/path.go \
    's/(rest\), rest\)) \+ rest\n/$1\n/' \
    go test -count=1 ./storagepath
control --in-place "a path may climb" internal/infra/path/path.go \
    's/case segment == "\.\.":/case false:/' \
    go test -count=1 ./internal/infra/path
control --in-place "a refused path's want isn't what the framework says" testdata/infra/disk/disk.go \
    's/(\/\/ want `invalid argument: the path names no )file\$`/$1directory\$`/' \
    sh -c 'cd testdata && go test -count=1 -run TestADiskRefusesThePath ./oracle'
control --in-place "a path that a disk refuses has no want" testdata/infra/disk/disk.go \
    's/(storage\.Put\(r, "\.\.\/secret\.txt", data\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestADiskRefusesThePath ./oracle'
control --in-place "a path that a disk takes has a want" testdata/infra/disk/disk.go \
    's/(func\(r \*web\.Request\) error \{ return storage\.Put\(r, "avatars\/1\.png", data\) \},)/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestADiskRefusesThePath ./oracle'
control "the root of a disk is a path to copy a file to" internal/infra/path/path.go \
    's/path\.takes == orRoot\)/path.takes != file)/' \
    go test -count=1 ./storagepath
control "no path to copy a file to names no file" internal/infra/path/path.go \
    's/if path\.takes == orSame && written == "" \{/if false {/' \
    go test -count=1 ./storagepath
control "a test's assertion takes no path" internal/infra/path/path.go \
    's/case "\(\*go\.laravel\.com\/laraveltest\.Disk\)\.AssertExists", /case /' \
    go test -count=1 ./storagepath
control "the reason of an upload's name is its directory's" internal/infra/path/path.go \
    's/return args\[3\], why/return args[3], own/' \
    go test -count=1 ./storagepath
control "a wrong name of an upload is reported at its directory" internal/infra/path/path.go \
    's/return args\[3\], why/return args[2], why/' \
    go test -count=1 ./storagepath
control "an upload without a directory is under the root's slash" internal/infra/path/path.go \
    's/if directory == "" \|\| /if /' \
    go test -count=1 ./storagepath
# An upload that is stored under the name that its visitor sends.
control "an upload stored in a test is reported" internal/infra/upload/upload.go \
    's/"_test\.go"/"_nothing"/' \
    go test -count=1 ./storagepath
control "an upload on any disk is shared" internal/infra/upload/upload.go \
    's/\treturn false\n\}\n\n\/\/ check reports/\treturn true\n}\n\n\/\/ check reports/' \
    go test -count=1 ./storagepath
control "an upload on a disk of any name is shared" internal/infra/upload/upload.go \
    's/return f\.info\.Types\[e\.Args\[0\]\]\.Value != nil\n/return true\n/' \
    go test -count=1 ./storagepath
control "an upload in any directory is reported" internal/infra/upload/upload.go \
    's/f\.info\.Types\[directory\]\.Value == nil/directory == nil/' \
    go test -count=1 ./storagepath
control "a name beside anything is the visitor's" internal/infra/upload/upload.go \
    's/found = true\n\t\tdefault:\n\t\t\treturn false/found = true\n\t\tdefault:\n\t\t\tfound = true/' \
    go test -count=1 ./storagepath
control "a name in another function is the visitor's" internal/infra/upload/upload.go \
    's/ \|\| !joins\(fn\) && fn\.FullName\(\) != "fmt\.Sprintf"//' \
    go test -count=1 ./storagepath
control "a name that changes is followed" internal/infra/upload/upload.go \
    's/for e := range set \{/for e := range map[ast.Expr]bool{} {\n\t\t_ = set/' \
    go test -count=1 ./storagepath
control "a disk that changes is followed" internal/infra/upload/upload.go \
    's/set\[ast\.Unparen\(e\)\] = true/_ = e/' \
    go test -count=1 ./storagepath
control "a name that the code asks about is reported" internal/infra/upload/upload.go \
    's/return at < call\.Pos\(\)/return at < 0/' \
    go test -count=1 ./storagepath
control "a name that other code may change is reported" internal/infra/upload/upload.go \
    's/ \|\| holds\(f\.info\.TypeOf\(arg\), false\)//' \
    go test -count=1 ./storagepath
control "a method that is a value changes no upload" internal/infra/upload/upload.go \
    's/case \*ast\.SelectorExpr:\n\t\t\tf\.method\(n\)\n//' \
    go test -count=1 ./storagepath
control "a name whose disk is looked in is reported" internal/infra/upload/upload.go \
    's/f\.looked = true\n/f.looked = false\n/' \
    go test -count=1 ./storagepath
control "a name that may reach a condition another way is reported" internal/infra/upload/upload.go \
    's/default:\n\t\t\treturn false\n\t\t\}\n\t\te = /default:\n\t\t\treturn true\n\t\t}\n\t\te = /' \
    go test -count=1 ./storagepath
control "a name that is set on a field is followed" internal/infra/upload/upload.go \
    's/return parent\.Tok == token\.DEFINE && /return parent.Tok != token.DEFINE || /' \
    go test -count=1 ./storagepath
control "a name that the framework looks up is reported" internal/infra/upload/upload.go \
    's/return f\.named\(arg, 0\) \}\) \{/return f.named(arg, 0) \&\& false }) {/' \
    go test -count=1 ./storagepath
control "a name in a record or a list is followed" internal/infra/upload/upload.go \
    's/case \*ast\.CallExpr:\n\t\t\treturn true\n\t\tcase/case *ast.CallExpr, *ast.CompositeLit, *ast.KeyValueExpr:\n\t\t\treturn true\n\t\tcase/' \
    go test -count=1 ./storagepath
control "a name that a function in the code returns is followed" internal/infra/upload/upload.go \
    's/return !slices\.ContainsFunc\(stack\[:i\], /return true || !slices.ContainsFunc(stack[:i], /' \
    go test -count=1 ./storagepath
control "what the code makes of an upload has a report" internal/infra/upload/upload.go \
    's/(func \(f \*function\) check\([^\n]*\n[^\n]*\n)/$1\tif fn != nil \&\& fn.FullName() == "go.laravel.com\/storage.Put" \&\& f.named(call.Args[1], 0) {\n\t\tpass.Reportf(call.Pos(), "written")\n\t}\n/' \
    go test -count=1 ./storagepath
control "a rule.Func of an upload looks nothing up" internal/infra/upload/forms.go \
    's/(!= rulePath \|\| e\.Ellipsis\.IsValid\(\) \{\n\t\t\treturn) false/$1 fn == nil/' \
    go test -count=1 ./storagepath
control "a rule of the application looks nothing up" internal/infra/upload/forms.go \
    's/return ok && v\.Pkg\(\)\.Path\(\) == rulePath\n/return !ok || v.Pkg().Path() == rulePath\n/' \
    go test -count=1 ./storagepath
control "a rule in a rule.When looks nothing up" internal/infra/upload/forms.go \
    's/return !slices\.ContainsFunc\(e\.Args, [^\n]*/return true/' \
    go test -count=1 ./storagepath
control "a list of rules in a rule.When looks nothing up" internal/infra/upload/forms.go \
    's/ \|\| e\.Ellipsis\.IsValid\(\) \{/ {/' \
    go test -count=1 ./storagepath
control "every rule of an upload looks it up" internal/infra/upload/forms.go \
    's/return !builtin\(info, e\) \}\) \{/return !builtin(info, e) || true }) {/' \
    go test -count=1 ./storagepath
control "rules in a call look nothing up" internal/infra/upload/forms.go \
    's/found\.unsure = lookups\([^\n]*/_ = file/' \
    go test -count=1 ./storagepath
control "rules that a variable holds look nothing up" internal/infra/upload/forms.go \
    's/return !fieldRules\(info, e\) \}/return !fieldRules(info, e) \&\& false }/' \
    go test -count=1 ./storagepath
control "a form's method that reads an upload looks nothing up" internal/infra/upload/forms.go \
    's/\n\t\treads\(n, shown\)\n/\n/' \
    go test -count=1 ./storagepath
control "a form's method that gives itself away looks nothing up" internal/infra/upload/forms.go \
    's/if info\.Uses\[n\] == recv && /if false \&\& /' \
    go test -count=1 ./storagepath
control "the rules of another package's form aren't asked" internal/infra/upload/forms.go \
    's/holders = append\(holders, t\)\n/_ = holders\n/' \
    go test -count=1 ./storagepath
control "a form without a fact looks nothing up" internal/infra/upload/forms.go \
    's/return holds\(method\.Signature\(\)\.Recv\(\)\.Type\(\), true\)/return false/' \
    go test -count=1 ./internal/infra/upload
control "rules that aren't of validation.For look nothing up" internal/infra/upload/forms.go \
    's/ && !readable\(info, e\) \{/ \&\& !readable(info, e) \&\& false {/' \
    go test -count=1 ./storagepath
control "a parameter is of no form that looks it up" internal/infra/upload/forms.go \
    's/return f\.forms\.some\n/return false\n/' \
    go test -count=1 ./storagepath
control "a pointer that doesn't show its field is of no upload" internal/infra/upload/forms.go \
    's/unsure = true/unsure = false/' \
    go test -count=1 ./storagepath
control --in-place "a test's assertion that fails has no want" testdata/infra/disk/assert.go \
    's/(files\.AssertMissing\("\/avatars\/1\.png"\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAnAssertionOnARefusedPathFails ./oracle'
control --in-place "a test's assertion that passes has a want" testdata/infra/disk/assert.go \
    's/(\{ files\.AssertExists\("avatars\/1\.png"\) \},)/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestAnAssertionOnARefusedPathFails ./oracle'
control "numeric.Parse isn't read" internal/infra/decimal/decimal.go \
    's/ && name != "go\.laravel\.com\/numeric\.Parse"//' \
    go test -count=1 ./numeric
control "any function reads a decimal" internal/infra/decimal/decimal.go \
    's/if name := fn\.FullName\(\); name != /if name := fn.FullName(); false \&\& name != /' \
    go test -count=1 ./numeric
control "a text that isn't constant is a decimal" internal/infra/decimal/decimal.go \
    's/if value == nil \{/if false {/' \
    go test -count=1 ./numeric
control "a function in a variable that reads a decimal names one" internal/infra/decimal/decimal.go \
    's/if fn == nil \{/if false {/' \
    go test -count=1 ./numeric
control "a report of a decimal keeps its prefix" internal/infra/decimal/decimal.go \
    's/"numeric: "\)/"number: ")/' \
    go test -count=1 -run TestDocsExamplesReportWhatTheDocsSay ./internal/readme
control --in-place "a decimal's want isn't what the framework says" testdata/infra/decimal/decimal.go \
    's/such as 19\\\.99`/such as 20`/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
control --in-place "a text that is no decimal has no want" testdata/infra/decimal/decimal.go \
    's/(numeric\.MustParse\("1_000"\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestFrameworkPanicsExactlyWhereTheAnalyzersReport ./oracle'
# Values that Go takes for others than PHP does: decimals compared with ==, the options
# of a job with a single try, and the types of session values.
control "only == compares two decimals" internal/infra/equality/equality.go \
    's/n\.Op == token\.EQL \|\| n\.Op == token\.NEQ/n.Op == token.EQL/' \
    go test -count=1 ./numeric
control "a switch compares no decimals" internal/infra/equality/equality.go \
    's/if n\.Tag == nil \{/if true {/' \
    go test -count=1 ./numeric
control "a switch without a value compares decimals" internal/infra/equality/equality.go \
    's/if n\.Tag == nil \{/if false {/' \
    go test -count=1 ./numeric
control "a map compares no decimals" internal/infra/equality/equality.go \
    's/c\.report\(n, "this map"[^\n]*/_ = n/' \
    go test -count=1 ./numeric
control "a comparison with a decimal's zero value is reported" internal/infra/equality/equality.go \
    's/if c\.zero\(x\) \|\| c\.zero\(y\) \{/if false {/' \
    go test -count=1 ./numeric
control "the zero value of a decimal is looked for on one side" internal/infra/equality/equality.go \
    's/if c\.zero\(x\) \|\| /if /' \
    go test -count=1 ./numeric
control "a struct is compared with its copy" internal/infra/equality/equality.go \
    's/ && \(c\.copyOf\(at, x, y\) \|\| c\.copyOf\(at, y, x\)\) \{/ \&\& false {/' \
    go test -count=1 ./numeric
control "the copy of a struct is on the left" internal/infra/equality/equality.go \
    's/ \|\| c\.copyOf\(at, y, x\)\) \{/) {/' \
    go test -count=1 ./numeric
control "the copy of a struct is on the right" internal/infra/equality/equality.go \
    's/\(c\.copyOf\(at, x, y\) \|\| /(/' \
    go test -count=1 ./numeric
control "an amount is compared with its copy" internal/infra/equality/equality.go \
    's/path != "" && \(c\.copyOf/(path != "" || true) \&\& (c.copyOf/' \
    go test -count=1 ./numeric
control "a variable that starts with any value is a copy" internal/infra/equality/equality.go \
    's/, types\.ExprString\(ast\.Unparen\(from\)\)\}/, ""}/' \
    go test -count=1 ./numeric
control "a field of another variable is a copy" internal/infra/equality/equality.go \
    's/return copied\{c\.root\(to\), /return copied{nil, /' \
    go test -count=1 ./numeric
control "a copy that is made after the comparison counts" internal/infra/equality/equality.go \
    's/if assign\.End\(\) <= at\.Pos\(\) \|\| /if at != nil || /' \
    go test -count=1 ./numeric
control "a copy that another function makes after the comparison is late" internal/infra/equality/equality.go \
    's/ \|\| c\.function\(assign\) != c\.function\(at\) \{/ {/' \
    go test -count=1 ./numeric
control "a copy of the round before is late" internal/infra/equality/equality.go \
    's/if of != nil && /if false \&\& of != nil \&\& /' \
    go test -count=1 ./numeric
control "the next value of a list is that of the round before" internal/infra/equality/equality.go \
    's/ && !within\(loop, of\.Pos\(\)\)//' \
    go test -count=1 ./numeric
control "an element of a list is a copy" internal/infra/equality/equality.go \
    's/if made\.of == nil \{/if false {/' \
    go test -count=1 ./numeric
control "a method knows no copy that another makes" internal/infra/equality/equality.go \
    's/return ok && len\(c\.copies/return false \&\& ok \&\& len(c.copies/' \
    go test -count=1 ./numeric
control "a method makes a copy for the function that compares first" internal/infra/equality/equality.go \
    's/return ok && len\([^\n]*== 0 && /return ok \&\& /' \
    go test -count=1 ./numeric
control "the fields of two values are of one" internal/infra/equality/equality.go \
    's/return fields, of != nil && of == c\.root\(y\)/return fields, of != nil/' \
    go test -count=1 ./numeric
control "a switch on a call has its call in each case" internal/infra/equality/equality.go \
    's/case \*ast\.CallExpr:\n\t\t\tfound = true/case *ast.CallExpr:/' \
    go test -count=1 ./numeric
control "a switch on what a chan gives has its receive in each case" internal/infra/equality/equality.go \
    's/n\.Op == token\.ARROW/n.Op == token.AND/' \
    go test -count=1 ./numeric
control "a variable that gets an amount holds none" internal/infra/equality/equality.go \
    's/if (variable\.Changed\(c\.pass\.TypesInfo, file, v\)) \|\|/if $1 \&\& false ||/' \
    go test -count=1 ./numeric
control "a variable that a method fills holds none" internal/infra/equality/equality.go \
    's/ \|\| c\.pointed\(file, v\)//' \
    go test -count=1 ./numeric
control "any method of a variable fills it" internal/infra/equality/equality.go \
    's/found = found \|\| pointer/found = pointer || true/' \
    go test -count=1 ./numeric
control "a variable that another package sees holds none" internal/infra/equality/equality.go \
    's/if v\.Exported\(\) && [^\n]*\{/if false {/' \
    go test -count=1 ./numeric
control "any variable holds the zero value of a decimal" internal/infra/equality/equality.go \
    's/return ok && start == nil && /return ok \&\& (start == nil || true) \&\& /' \
    go test -count=1 ./numeric
control "a literal with an amount is the zero value" internal/infra/equality/equality.go \
    's/return len\(e\.Elts\) == 0/return true/' \
    go test -count=1 ./numeric
control "a decimal isn't compared with an interface" internal/infra/equality/equality.go \
    's/\t\tt = other/\t\t_ = other/' \
    go test -count=1 ./numeric
control "an interface has the method Equal" internal/infra/equality/equality.go \
    's/ && isDecimal\(other\)//' \
    go test -count=1 ./numeric
control "the fix of != is that of ==" internal/infra/equality/equality.go \
    's/"write !" \+ call/"write " + call/' \
    go test -count=1 ./numeric
control "the argument of Equal keeps its parentheses" internal/infra/equality/equality.go \
    's/types\.ExprString\(ast\.Unparen\(y\)\)/types.ExprString(y)/' \
    go test -count=1 ./numeric
control "what a pointer points to has its method without parentheses" internal/infra/equality/equality.go \
    's/case \*ast\.StarExpr, \*ast\.UnaryExpr:/case *ast.UnaryExpr:/' \
    go test -count=1 ./numeric
control "what a chan gives has its method without parentheses" internal/infra/equality/equality.go \
    's/case \*ast\.StarExpr, \*ast\.UnaryExpr:/case *ast.StarExpr:/' \
    go test -count=1 ./numeric
control "a field without a name is compared" internal/infra/equality/equality.go \
    's/field\.Name\(\) == "_"/false/' \
    go test -count=1 ./numeric
control "an array without elements holds a decimal" internal/infra/equality/equality.go \
    's/u\.Len\(\) > 0/true/' \
    go test -count=1 ./numeric
control "a type declared as a decimal holds none" internal/infra/equality/equality.go \
    's/== "go\.laravel\.com\/numeric" \{/== "" {/' \
    go test -count=1 ./numeric
control "the place of a decimal is a field's alone" internal/infra/equality/equality.go \
    's/return field\.Name\(\) \+ dotted\(path\)/return field.Name()/' \
    go test -count=1 ./numeric
control "a dot stands before an index" internal/infra/equality/equality.go \
    's/ \|\| path\[0\] == .\[.//' \
    go test -count=1 ./numeric
control "one call that gives a list and an amount has a fix" internal/infra/equality/equality.go \
    's/case len\(call\.Args\) == 2:/default:/' \
    go test -count=1 ./numeric
control "a function of two amounts is given one" internal/infra/equality/equality.go \
    's/case !to\.one:/case false:/' \
    go test -count=1 ./numeric
control "a list of structs has a decimal's method" internal/infra/equality/equality.go \
    's/case !isDecimal\(slice\.Elem\(\)\):/case false:/' \
    go test -count=1 ./numeric
control "any function compares the elements of a list" internal/infra/equality/equality.go \
    's/(to, ok := comparers\[fn\.FullName\(\)\]\n\tif )!ok/$1false/' \
    go test -count=1 ./numeric
control "a function in a variable that compares a list names one" internal/infra/equality/equality.go \
    's/if fn == nil \{/if false {/' \
    go test -count=1 ./numeric
control "a list of a type parameter's type is a slice" internal/infra/equality/equality.go \
    's/(slice, ok := [^\n]*\n\tif )!ok/$1false/' \
    go test -count=1 ./numeric
control "a type of its own is called a numeric.Decimal" internal/infra/equality/equality.go \
    's/\} else if !isDecimal\(t\) \{/} else if false {/' \
    go test -count=1 ./numeric
control --in-place "two amounts that == takes for different ones have no want" testdata/infra/equality/equality.go \
    's/(return a == b) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestEqualAmountsAreDifferentForGo ./oracle'
control --in-place "two amounts that are found equal have a want" testdata/infra/equality/equality.go \
    's/(return a\.Cmp\(b\) == 0 \},)/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestEqualAmountsAreDifferentForGo ./oracle'
control "the options of a test's job are reported" internal/queue/unread/unread.go \
    's/\|\| dispatch\.InTest\(/|| false \&\& dispatch.InTest(/' \
    go test -count=1 ./queuejob
control "options that the package changes itself are reported" internal/queue/unread/unread.go \
    's/ \|\| jobtype\.Called\(pass, fn\)//' \
    go test -count=1 ./queuejob
control "a JobOptions method may have two results" internal/queue/unread/unread.go \
    's/results\.Len\(\) != 1 \|\| //' \
    go test -count=1 ./queuejob
control "a JobOptions method may return anything" internal/queue/unread/unread.go \
    's/jobtype\.Spell\(results\.At\(0\)\.Type\(\)\) != "go\.laravel\.com\/queue\.Options"/false/' \
    go test -count=1 ./queuejob
control "a function called JobOptions gives the options of a job" internal/queue/unread/unread.go \
    's/method\.Recv == nil \|\| //' \
    go test -count=1 ./queuejob
control "any method gives the options of a job" internal/queue/unread/unread.go \
    's/method\.Name\.Name != "JobOptions" \|\| //' \
    go test -count=1 ./queuejob
control "a function in JobOptions returns the options of the job" internal/queue/unread/unread.go \
    's/return !nested/return !nested || true/' \
    go test -count=1 ./queuejob
control "each return of JobOptions has a value" internal/queue/unread/unread.go \
    's/ok && len\(result\.Results\) == 1 \{/ok {/' \
    go test -count=1 ./queuejob
control "options in parentheses aren't read" internal/queue/unread/unread.go \
    's/ast\.Unparen\(result\.Results\[0\]\)/result.Results[0]/' \
    go test -count=1 ./queuejob
control "options of several tries are reported" internal/queue/unread/unread.go \
    's/if !ok \|\| !release\.Single/if !ok || false \&\& !release.Single/' \
    go test -count=1 ./queuejob
control "an empty Backoff is reported" internal/queue/unread/unread.go \
    's/ && !isEmpty\(pass\.TypesInfo, field\.Value\)//' \
    go test -count=1 ./queuejob
control "a nil Backoff is reported" internal/queue/unread/unread.go \
    's/ \|\| info\.Types\[e\]\.IsNil\(\)//' \
    go test -count=1 ./queuejob
control "the literal of an empty Backoff is reported" internal/queue/unread/unread.go \
    's/len\(literal\.Elts\) == 0/len(literal.Elts) < 0/' \
    go test -count=1 ./queuejob
control "a MaxErrors of one is reported" internal/queue/unread/unread.go \
    's/MakeInt64\(1\)\)/MakeInt64(0))/' \
    go test -count=1 ./queuejob
control "the options of a job that releases itself have a report of their own" internal/queue/unread/unread.go \
    's/told\[fn\] \|\| //' \
    go test -count=1 ./queuejob
control "a MaxErrors that isn't constant is read" internal/queue/unread/unread.go \
    's/value != nil && //' \
    go test -count=1 ./queuejob
control --in-place "options that a single try ignores have no want" testdata/queue/unread/unread.go \
    's/(Backoff: \[\]time\.Duration\{10 \* time\.Second\}\}) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAJobWithASingleTryIgnoresTheseOptions ./oracle'
control --in-place "options that a job reads have a want" testdata/queue/unread/unread.go \
    's/(queue\.Options\{Tries: 3, MaxErrors: 3, [^\n]*)/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestAJobWithASingleTryIgnoresTheseOptions ./oracle'
control "the old input of a session isn't read" internal/web/held/held.go \
    's/session \+ "Get", session \+ "OldInput"/session + "Get"/' \
    go test -count=1 ./sessionvalue
control "a function in a variable reads a session" internal/web/held/held.go \
    's/; fn != nil \{/; true {/' \
    go test -count=1 ./sessionvalue
control "a type switch on a session value is an assertion" internal/web/held/held.go \
    's/if n\.Type != nil \{/if true {/' \
    go test -count=1 ./sessionvalue
control "only == compares a session value" internal/web/held/held.go \
    's/case token\.NEQ:/case token.LSS:/' \
    go test -count=1 ./sessionvalue
control "a session value is compared on the left alone" internal/web/held/held.go \
    's/\tr\.check\(n, n\.Y[^\n]*\n//' \
    go test -count=1 ./sessionvalue
control "each of several assertions on a session value is reported" internal/web/held/held.go \
    's/r\.asserted\[v\] > 1 \|\| //' \
    go test -count=1 ./sessionvalue
control "a variable keeps its session value" internal/web/held/held.go \
    's/return (variable\.Changed\(r\.pass\.TypesInfo, file, v\)) \}/return $1 \&\& false }/' \
    go test -count=1 ./sessionvalue
control "a field that is assigned a session value is a variable" internal/web/held/held.go \
    's/assign\.Tok != token\.DEFINE \|\| //' \
    go test -count=1 ./sessionvalue
control "the first of several values that are defined is read" internal/web/held/held.go \
    's/ \|\| len\(assign\.Rhs\) != 1 \{/ {/' \
    go test -count=1 ./sessionvalue
control "a session gives back no string" internal/web/held/held.go \
    's/case types\.String, types\.Float64/case types.Float64/' \
    go test -count=1 ./sessionvalue
control "a session gives back no number" internal/web/held/held.go \
    's/case types\.String, types\.Float64, types\.Bool/case types.String, types.Bool/' \
    go test -count=1 ./sessionvalue
control "a session gives back no bool" internal/web/held/held.go \
    's/types\.Float64, types\.Bool, /types.Float64, /' \
    go test -count=1 ./sessionvalue
control "a session gives back no nil" internal/web/held/held.go \
    's/, types\.UntypedNil//' \
    go test -count=1 ./sessionvalue
control "a session gives back any list" internal/web/held/held.go \
    's/(case \*types\.Slice:\n\t\t)return mayBe[^\n]*/$1return true/' \
    go test -count=1 ./sessionvalue
control "a type parameter is no type that a session gives back" internal/web/held/held.go \
    's/return param \|\| /_ = param\n\treturn /' \
    go test -count=1 ./sessionvalue
control "a session gives back a map with any key" internal/web/held/held.go \
    's/mayBe\(u\.Key\(\), types\.Typ\[types\.String\]\) && mayBe/mayBe/' \
    go test -count=1 ./sessionvalue
control "a session gives back a map of any type" internal/web/held/held.go \
    's/(String\]\)) && mayBe\([^\n]*/$1/' \
    go test -count=1 ./sessionvalue
control "a session value is never an interface" internal/web/held/held.go \
    's/return types\.IsInterface\(t\)/return false/' \
    go test -count=1 ./sessionvalue
control "Value reads the old input" internal/web/held/held.go \
    's/get\.Sel\.Name == "Get" && //' \
    go test -count=1 ./sessionvalue
control "a method expression names the session" internal/web/held/held.go \
    's/r\.pass\.TypesInfo\.Types\[get\.X\]\.IsValue\(\) && //' \
    go test -count=1 ./sessionvalue
control "Value gives back what only writes itself" internal/web/held/held.go \
    's/return encode\.Itself\(t\) && decode\.Itself\(t\)/return true/' \
    go test -count=1 ./sessionvalue
control "Value gives back a type that JSON refuses" internal/web/held/held.go \
    's/(seen\[t\] = true\n\tif )encode\.Find\(t\) != nil/$1false/' \
    go test -count=1 ./sessionvalue
control "a read of a type that JSON refuses has no report" internal/web/held/held.go \
    's/r\.pass\.ReportRangef\(at, "%s", words\+"Put panics on each "\+name\)//' \
    go test -count=1 ./sessionvalue
control "a type that writes itself comes back as its fields" internal/web/held/held.go \
    's/(isn.t certain\.\nfunc form\(t types\.Type\) string \{\n\tif )encode\.Itself\(t\)/$1false/' \
    go test -count=1 ./sessionvalue
control "Value gives back a map with any key" internal/web/held/held.go \
    's/types\.Identical\(u\.Key\(\), types\.Typ\[types\.String\]\) && returns/returns/' \
    go test -count=1 ./sessionvalue
control "Value gives back an unexported field" internal/web/held/held.go \
    's/!field\.Exported\(\) \|\| //' \
    go test -count=1 ./sessionvalue
control "Value gives back an embedded field" internal/web/held/held.go \
    's/field\.Embedded\(\) \|\| //' \
    go test -count=1 ./sessionvalue
control "Value gives back a field that JSON leaves out" internal/web/held/held.go \
    's/== "-"/== "x"/' \
    go test -count=1 ./sessionvalue
control "Value gives back each field" internal/web/held/held.go \
    's/ \|\| !returns\(field\.Type\(\), seen\)//' \
    go test -count=1 ./sessionvalue
control "Value gives back no type that holds itself" internal/web/held/held.go \
    's/(if seen\[t\] \{\n\t\t)return true/$1return false/' \
    go test -count=1 ./sessionvalue
control "a list of bytes comes back as a list" internal/web/held/held.go \
    's/types\.Uint8/types.Uint16/' \
    go test -count=1 ./sessionvalue
control "a type is named with its own package" internal/web/held/held.go \
    's/if pkg == r\.pass\.Pkg \{/if false {/' \
    go test -count=1 ./sessionvalue
control --in-place "a session value that never holds has no want" testdata/web/remembered/remembered.go \
    's/(s\.Get\("v"\)\.\(int64\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestASessionHoldsOnlyWhatJSONGives ./oracle'
control --in-place "a session value that holds has a want" testdata/web/remembered/remembered.go \
    's/(return ok\(s\.Value\[int64\]\("v"\)\) \}\},)/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestASessionHoldsOnlyWhatJSONGives ./oracle'
control "the storage page shows a report the analyzer doesn't give" docs/infra.md \
    's/<code>invalid argument: storage paths can'\''t climb/<code>invalid argument: storage paths may not climb/' \
    go test -count=1 -run TestDocsExamplesReportWhatTheDocsSay ./internal/readme
control "the reasons of a refused path need a row in SITES.md" internal/sites/sites_test.go \
    's/r\.site\.format != refusedPath && //' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
# A comparison of the error of a query with sql.ErrNoRows, the dbnotfound analyzer.
control "a comparison with any value of database/sql is one with ErrNoRows" internal/database/notfound/notfound.go \
    's/o\.Name\(\) == "ErrNoRows"/true/' \
    go test -count=1 ./dbnotfound
control "an error that may be of another call is one of a query" internal/database/notfound/notfound.go \
    's/(source\(edge, seen\)\n\t+if !ok \{\n\t+)return "", false/$1continue/' \
    go test -count=1 ./dbnotfound
control "a nil error is one of a query" internal/database/notfound/notfound.go \
    's/ \|\| query == ""//' \
    go test -count=1 ./dbnotfound
control "any function is a query" internal/database/notfound/notfound.go \
    's/ \|\| !queries\[fn\.Origin\(\)\.FullName\(\)\]//' \
    go test -count=1 ./dbnotfound
control "model.Delete, which runs hooks, is a query" internal/database/notfound/notfound.go \
    's/(\t"go\.laravel\.com\/model\.Find": )/\t"go.laravel.com\/model.Delete": true,\n$1/' \
    go test -count=1 ./dbnotfound
control "a comparison in a test of ErrNoRows is reported" internal/database/notfound/notfound.go \
    's/"_test\.go"/"_nothing"/' \
    go test -count=1 ./dbnotfound
# The search area.
control "a search tag's option may be anything" internal/search/declared/tag.go \
    's/if n, err := strconv\.Atoi\(weight\); !ok \|\| err != nil \|\| n < 1 \{/if _, err := strconv.Atoi(weight); false \&\& ok \&\& err == nil {/' \
    go test -count=1 ./searchmodel
control "a number is a weight without its name" internal/search/declared/tag.go \
    's/!ok \|\| err != nil/!ok \&\& err != nil/' \
    go test -count=1 ./searchmodel
control "a weight that is no int is a weight" internal/search/declared/tag.go \
    's/!ok \|\| err != nil \|\|/!ok || err != nil \&\& false ||/' \
    go test -count=1 ./searchmodel
control "a weight may be 0" internal/search/declared/tag.go \
    's/n < 1 \{/n < 0 {/' \
    go test -count=1 ./searchmodel
control "an option with no near one has a hint" internal/suggest/suggest.go \
    's/if near == "" \{/if false {/' \
    go test -count=1 ./searchmodel
control "the space around an option is a part of it" internal/search/declared/tag.go \
    's/option = strings\.TrimSpace\(option\)/_ = option/' \
    go test -count=1 ./searchmodel
control "a field may match in two ways" internal/search/declared/tag.go \
    's/if read\.text \{/if false {/' \
    go test -count=1 ./searchmodel
control "the key may be matched as text" internal/search/declared/tag.go \
    's/case key && read\.text:/case false:/' \
    go test -count=1 ./searchmodel
control "the key may have no tag" internal/search/declared/tag.go \
    's/case key && read\.text:/case key:/' \
    go test -count=1 ./searchmodel
control "a weight needs no match" internal/search/declared/tag.go \
    's/case weighted && !read\.text:/case weighted \&\& false:/' \
    go test -count=1 ./searchmodel
control "a field of any basic type is matched as text" internal/search/declared/tag.go \
    's/\(!ok \|\| basic\.Kind\(\) != types\.String\)/(!ok || basic == nil)/' \
    go test -count=1 ./searchmodel
control "a pointer to a string isn't matched as text" internal/search/declared/tag.go \
    's/tagValue\(f\.Type\(\)\)\.Underlying/f.Type().Underlying/' \
    go test -count=1 ./searchmodel
control "an index holds any type" internal/search/declared/tag.go \
    's/case !tagIndexable\(f\.Type\(\)\):/case false:/' \
    go test -count=1 ./searchmodel
control "an index holds no pointer to a number" internal/search/declared/tag.go \
    's/\tt = tagValue\(t\)\n//' \
    go test -count=1 ./searchmodel
control "an index holds no type whose pointer marshals to text" internal/search/declared/tag.go \
    's/ \|\| types\.Implements\(types\.NewPointer\(t\), tagMarshaler\)//' \
    go test -count=1 ./searchmodel
control "an index holds no interface that marshals to text" internal/search/declared/tag.go \
    's/types\.Implements\(t, tagMarshaler\) \|\| //' \
    go test -count=1 ./searchmodel
control "an index holds no bool" internal/search/declared/tag.go \
    's/\|types\.IsBoolean//' \
    go test -count=1 ./searchmodel
control "an index holds a uintptr" internal/search/declared/tag.go \
    's/ && basic\.Kind\(\) != types\.Uintptr//' \
    go test -count=1 ./searchmodel
control "a model needs no field that a search matches" internal/search/declared/declared.go \
    's/if !m\.unread && !searched \{/if false {/' \
    go test -count=1 ./searchmodel
control "a problem whose words aren't known is reported" internal/search/declared/declared.go \
    's/words := schema\.TypeWords\(format, args\.\.\.\); words != ""/words := schema.TypeWords(format, args...); true/' \
    go test -count=1 ./searchmodel
control --in-place "a wrong tag's want isn't what the boot says" testdata/search/tags/tags.go \
    's/(\/\/ want `tags\.Post\.Votes is tagged to match text, but it'\''s a int64: tag a )string field`/$1text field`/' \
    sh -c 'cd testdata && go test -count=1 -run TestTheBootRefusesTheSearchableModelsReported ./oracle'
control --in-place "a wrong tag has no want" testdata/search/tags/tags.go \
    's/ \/\/ want `tags\.Post\.Wave [^\n]*//' \
    sh -c 'cd testdata && go test -count=1 -run TestTheBootRefusesTheSearchableModelsReported ./oracle'
control "a near name at the end of a want needs a row in SITES.md" internal/sites/sites_test.go \
    's/pattern, err := want\.Hintless\(pattern\)/_, err := want.Hintless(pattern)/' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
control "the reader gives the last problem of a tag" internal/search/declared/tag.go \
    's/case key && read\.text:\n([^\n]*\n)\tcase weighted && !read\.text:\n([^\n]*\n)/case weighted \&\& !read.text:\n$2\tcase key \&\& read.text \&\& false:\n$1/' \
    go test -tags schemaoracle -count=1 -run TestReadAgreesWithTheFramework ./internal/search/declared
control "the reader matches the key by its field's name" internal/search/declared/declared.go \
    's/columns\[at\]\.Column == m\.key\)/f.field.Name() == \"ID\")/' \
    go test -tags schemaoracle -count=1 -run TestReadAgreesWithTheFramework ./internal/search/declared
control "the reader sorts by what a filter may use" internal/search/declared/declared.go \
    's/use == Sort && field\.sorts/use == Sort \&\& field.filters/' \
    go test -tags schemaoracle -count=1 -run TestReadAgreesWithTheFramework ./internal/search/declared
control "a struct that embeds itself is read again inside itself" internal/search/declared/visible.go \
    's/(types\.Identical\(p, t\) \}\) \{\n\t\t)return/$1panic(t)/' \
    go test -count=1 ./searchmodel
control "two fields of one name at one depth are both visible" internal/search/declared/visible.go \
    's/len\(at\) <= len/len(at) < len/' \
    go test -count=1 ./searchmodel
control "a field doesn't hide a deeper one before it" internal/search/declared/visible.go \
    's/w\.fields\[old\]\.hidden = true/_ = old/' \
    go test -count=1 ./searchmodel
control "a field after a deeper one of its name isn't visible" internal/search/declared/visible.go \
    's/!seen \|\| len\(at\) < len\(w\.fields\[old\]\.index\)/!seen/' \
    go test -count=1 ./searchmodel
control "a field after a less deep one of its name is visible" internal/search/declared/visible.go \
    's/!seen \|\| len\(at\) < len\(w\.fields\[old\]\.index\)/!seen || true/' \
    go test -count=1 ./searchmodel
control "the fields of a named field are the struct's" internal/search/declared/visible.go \
    's/if !f\.Embedded\(\) \{/if false {/' \
    go test -count=1 ./searchmodel
control "a struct embedded by a pointer has no fields" internal/search/declared/visible.go \
    's/inner = p\.Elem\(\)/_ = p/' \
    go test -count=1 ./searchmodel
control "a tag on no column is no problem of the model" internal/search/declared/declared.go \
    's/if at < 0 \{\n\t\t\tm\.unread = true\n/if at < 0 {\n/' \
    go test -count=1 ./searchmodel
control "a document may leave tags on the model" internal/search/declared/declared.go \
    's/if m\.document && slices/if false \&\& slices/' \
    go test -count=1 ./searchmodel
control "a struct that db.Fields panics on has no columns" internal/model/schema/column.go \
    's/len\(issues\) > 0 \{/len(issues) < 0 {/' \
    go test -count=1 ./searchmodel
control "SearchDocument may take anything" internal/search/declared/method.go \
    's/jobtype\.Spell\(sig\.Params\(\)\.At\(0\)\.Type\(\)\) == "context\.Context"/jobtype.Spell(sig.Params().At(0).Type()) != ""/' \
    go test -count=1 ./searchmodel
control "SearchDocument may return anything after the document" internal/search/declared/method.go \
    's/jobtype\.Spell\(sig\.Results\(\)\.At\(1\)\.Type\(\)\) == "error"/jobtype.Spell(sig.Results().At(1).Type()) != ""/' \
    go test -count=1 ./searchmodel
control "SearchDocument may return a pointer" internal/search/declared/method.go \
    's/; methodStruct\(doc\) \{/; methodStruct(tagValue(doc)) {\n\t\t\tdoc = tagValue(doc)/' \
    go test -count=1 ./searchmodel
control "a method with a pointer receiver isn't found" internal/search/declared/method.go \
    's/jobtype\.Method\(types\.NewPointer\(m\.typ\), name\)/jobtype.Method(m.typ, name)/' \
    go test -count=1 ./searchmodel
control "the model's tags are read in place of a wrong document's" internal/search/declared/declared.go \
    's/if !m\.unread \{\n\t\tm\.readFields/if true {\n\t\tm.readFields/' \
    go test -count=1 ./searchmodel
control "a method that isn't there has a wrong signature" internal/search/declared/method.go \
    's/if sig == nil \{\n\t\treturn true/if sig == nil {\n\t\treturn false/' \
    go test -count=1 ./searchmodel
control "a SearchIndexed without a builder is right" internal/search/declared/method.go \
    's/if !found \|\| builder/if !found \&\& false || builder/' \
    go test -count=1 ./searchmodel
control "a SearchIndexed with the builder of any model is right" internal/search/declared/method.go \
    's/!types\.Identical\(builder\.Model, s\.Model\)/false/' \
    go test -count=1 ./searchmodel
control "a SearchIndexed with the builder of a model that can't be read is wrong" internal/search/declared/method.go \
    's/builder\.Usable\(\) && //' \
    go test -count=1 ./searchmodel
control "a builder in an alias is none" internal/model/schema/scope.go \
    's/in\.Underlying\(\)\.\(\*types\.Pointer\)/in.(*types.Pointer)/' \
    go test -count=1 ./searchmodel
control "a method of a searchable model may take anything" internal/search/declared/method.go \
    's/sig\.Params\(\)\.Len\(\) != params \|\| //' \
    go test -count=1 ./searchmodel
control "a method of a searchable model may return any type" internal/search/declared/method.go \
    's/return ok && basic\.Kind\(\) == kind/return ok \&\& basic.Kind() != types.Invalid || true/' \
    go test -count=1 ./searchmodel
control "SearchNeedsReindex may take any event" internal/search/declared/method.go \
    's/jobtype\.Spell\(n\) == "go\.laravel\.com\/model\.Updated"/n.TypeArgs().Len() > 0/' \
    go test -count=1 ./searchmodel
control "SearchNeedsReindex may take the event of any model" internal/search/declared/method.go \
    's/ && types\.Identical\(n\.TypeArgs\(\)\.At\(0\), m\.typ\)//' \
    go test -count=1 ./searchmodel
control --in-place "a wrong method's want isn't what the boot says" testdata/search/hooks/hooks.go \
    's/(\/\/ want `hooks\.NoStruct'\''s SearchDocument has )the wrong/$1another/' \
    sh -c 'cd testdata && go test -count=1 -run TestTheBootRefusesTheSearchableModelsReported ./oracle'
control "a parameter that is no struct is a wrong signature" internal/search/declared/method.go \
    's/case methodStruct\(sig\.Params\(\)\.At\(0\)\.Type\(\)\):/case true:/' \
    go test -count=1 ./searchmodel
control "a parameter that is a struct makes the boot panic" internal/search/declared/method.go \
    's/case methodStruct\(sig\.Params\(\)\.At\(0\)\.Type\(\)\):/case false:/' \
    go test -count=1 ./searchmodel
control --in-place "a parameter that makes the boot panic has no want" testdata/search/reindex/reindex.go \
    's/ \/\/ want `laravel\.New panics on reindex\.Any'\''s[^\n]*//' \
    sh -c 'cd testdata && go test -count=1 -run TestTheBootPanicsOnASearchNeedsReindexWithoutAStruct ./oracle'
control "the words of searchmodel on a parameter need a row in SITES.md" internal/sites/sites_test.go \
    's/"reindex", //' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
control "a listed value may be of any type" internal/search/list/list.go \
    's/(func problems\([^\n]*\n\tif _, ok := t\.Underlying\(\)\.\(\*types\.Struct\); )!ok/$1!ok \&\& reader == nil/' \
    go test -count=1 ./searchmodel
control "a value of a type whose text isn't known is reported" internal/search/list/list.go \
    's/if words == "" \{/if false {/' \
    go test -count=1 ./searchmodel
control "a value that is no model has one report for its type" internal/search/list/list.go \
    's/\n\t\t\tif _, ok := t\.Underlying\(\)\.\(\*types\.Struct\); ok \{/\n\t\t\tif true {/' \
    go test -count=1 ./searchmodel
control --in-place "a value that is no model has no want" testdata/search/searchable/searchable.go \
    's/ \/\/ want `laravel\.Options\.Searchable lists string[^\n]*//' \
    sh -c 'cd testdata && go test -count=1 -run TestTheBootRefusesTheSearchableModelsReported ./oracle'
control "a value in an interface is known" internal/search/list/list.go \
    's/types\.IsInterface\(t\) \|\| //' \
    go test -count=1 ./searchmodel
control "a model has its reports at each list" internal/search/list/list.go \
    's/ \|\| seen\.At\(t\) != nil//' \
    go test -count=1 ./searchmodel
control "any struct with Searchable lists models" internal/search/list/list.go \
    's/if jobtype\.Spell\(info\.TypeOf\(lit\)\) != "go\.laravel\.com\.Options" \{/if _, ok := info.TypeOf(lit).Underlying().(*types.Struct); !ok || jobtype.Spell(info.TypeOf(lit)) == "" {/' \
    go test -count=1 ./searchmodel
control "any list of laravel.Options lists models" internal/search/list/list.go \
    's/ \|\| field\.Key\.\(\*ast\.Ident\)\.Name != "Searchable"//' \
    go test -count=1 ./searchmodel
control "a list in parentheses isn't read" internal/search/list/list.go \
    's/ast\.Unparen\(field\.Value\)\.\(/field.Value.(/' \
    go test -count=1 ./searchmodel
control "a value with an index isn't read" internal/search/list/list.go \
    's/value = indexed\.Value/_ = indexed\n\t\t\t\tcontinue/' \
    go test -count=1 ./searchmodel
control "a model with its join row is read" internal/search/declared/declared.go \
    's/ \|\| s\.JoinRow//' \
    go test -count=1 ./searchmodel
control "a model that can't be read is read" internal/search/declared/declared.go \
    's/ \|\| !s\.Usable\(\)//' \
    go test -count=1 ./searchmodel
control "a model that isn't known is read" internal/search/declared/declared.go \
    's/s == nil \|\| //' \
    go test -count=1 ./searchmodel
control "a search sorts by what it may filter by" internal/search/declared/declared.go \
    's/use == Filter && field\.filters/field.filters/' \
    go test -count=1 ./searchquery
control "a search filters by what it may sort by" internal/search/declared/declared.go \
    's/use == Sort && field\.sorts/field.sorts/' \
    go test -count=1 ./searchquery
control "a search needs a tag on the key" internal/search/declared/declared.go \
    's/column == m\.key \|\| //' \
    go test -count=1 ./searchquery
control "a column that a search can't use is near" internal/search/declared/declared.go \
    's/if c\.Column != m\.key && m\.allows\(c\.Column, use\) \{/if c.Column != m.key {/' \
    go test -count=1 ./searchquery
control "the key's column is near twice" internal/search/declared/declared.go \
    's/if c\.Column != m\.key && m\.allows/if m.allows/; s/\tcolumns, ok := schema\.ColumnFields\(m\.tagged\)/\tcolumns, ok := schema.ColumnFields(m.tagged)\n\tm.fields[m.key] = tagField{}/' \
    go test -count=1 ./searchquery
control "a column with no near one has a hint" internal/suggest/suggest.go \
    's/if near == "" \{/if near == "-" {/' \
    go test -count=1 ./searchquery
control "a column that a document lacks is one that the model lacks" internal/search/declared/declared.go \
    's/\tif m\.document \{/\tif false {/' \
    go test -count=1 ./searchquery
control "Latest sorts by no column of its own" internal/search/column/column.go \
    's/return m\.fallback, c\.Selector/return \"\", c.Selector/' \
    go test -count=1 ./searchquery
control --in-place "a search by a column without its tag has no want" testdata/search/columns/columns.go \
    's/(WhereGe\("address_city", "a"\)\.Get\(ctx\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestASearchFailsOnTheColumnReported ./oracle'
control --in-place "a search by the key has a want" testdata/search/columns/columns.go \
    's/(WhereEq\("code", "a"\)\.OrderBy\("code"\)\.Get\(ctx\))/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestASearchFailsOnTheColumnReported ./oracle'
control "the search page shows a report the analyzer doesn't give" docs/search.md \
    's/can'\''t filter on `views`/can'\''t sort on `views`/' \
    go test -count=1 -run TestDocsExamplesReportWhatTheDocsSay ./internal/readme
control "a search of a model that stops the boot is reported" internal/search/declared/declared.go \
    's/if m\.unread \|\| m\.allows/if m.allows/' \
    go test -count=1 ./searchquery
control "a wrong tag leaves the other fields to a search" internal/search/declared/declared.go \
    's/if !ok \{\n\t\t\tm\.unread = true\n\t\t\tcontinue/if !ok {\n\t\t\tcontinue/' \
    go test -count=1 ./searchquery
control "a wrong SearchDocument leaves the model to a search" internal/search/declared/method.go \
    's/\tm\.unread = true\n//' \
    go test -count=1 ./searchquery
control "a method that takes a column isn't read" internal/search/column/column.go \
    's/\t"WhereNotIn": +\{declared\.Filter, ""\},\n//' \
    go test -count=1 -run TestMethodsAreTheFrameworks ./internal/search/column
control "a method that sorts filters" internal/search/column/column.go \
    's/("OrderByDesc": +\{declared\.)Sort/$1Filter/' \
    go test -count=1 -run TestMethodsAreTheFrameworks ./internal/search/column
control "a method of any builder searches" internal/search/column/column.go \
    's/!ok \|\| c\.Owner != builder/!ok || c.Receiver == nil/' \
    go test -count=1 ./searchquery
control "Latest sorts by the first of two columns" internal/search/column/column.go \
    's/case m\.fallback != "" && len\(c\.Args\) > 1:/case false:/' \
    go test -count=1 ./searchquery
control "a column that isn't a constant is known" internal/search/column/column.go \
    's/if !ok \{\n\t\treturn \"\", nil/if !ok \&\& info == nil {\n\t\treturn \"\", nil/' \
    go test -count=1 ./searchquery
control "a search of a type that isn't known is read" internal/search/column/column.go \
    's/if model == nil \{/if false {/' \
    go test -count=1 ./searchquery
control "a MinSimilarity may be on a text search" internal/search/rank/rank.go \
    's/if step\.Name != "MinSimilarity" && step/if step/' \
    go test -count=1 ./searchquery
control "Weights may be on any search" internal/search/rank/rank.go \
    's/ && step\.Name != "Weights" \{/ {/' \
    go test -count=1 ./searchquery
control "Weights of a semantic search are those of a text search" internal/search/rank/rank.go \
    's/s\.mode\(step\) == "semantic"/false/' \
    go test -count=1 ./searchquery
control "an option is safe with any search by meaning" internal/search/rank/rank.go \
    's/if step\.When != nil \|\| when == nil \|\|/if when != nil || step.When != nil || when == nil ||/' \
    go test -count=1 ./searchquery
control "an option without its search is wrong in every When" internal/search/rank/rank.go \
    's/if step\.When != nil \|\| when == nil/if when == nil/' \
    go test -count=1 ./searchquery
control "an option fails with a search that always ranks by meaning" internal/search/rank/rank.go \
    's/step\.When != nil \|\| when == nil \|\| /step.When != nil || /' \
    go test -count=1 ./searchquery
control "a search by meaning on two conditions is on one" internal/search/rank/rank.go \
    's/return r\.When != when \}/return r.When == nil }/' \
    go test -count=1 ./searchquery
control "the last of two ways to rank is known on a condition" internal/search/rank/rank.go \
    's/if last\.When != nil && slices/if false \&\& slices/' \
    go test -count=1 ./searchquery
control "the first of two ways to rank counts" internal/search/rank/rank.go \
    's/last := s\.ranked\[len\(s\.ranked\)-1\]\n/last := s.ranked[0]\n/' \
    go test -count=1 ./searchquery
control "a step goes with every other" internal/search/chain/chain.go \
    's/return s\.When == nil \|\| s\.When == other\.When/return true || other.When == nil/' \
    go test -count=1 ./searchquery
control "a search that ranks by meaning can be sorted" internal/search/rank/rank.go \
    's/if mode == "" \|\| column == nil/if true || mode == "" || column == nil/' \
    go test -count=1 ./searchquery
control "a search by meaning is sorted by two columns" internal/search/rank/rank.go \
    's/ \|\| len\(step\.Args\) > 1 \{/ {/' \
    go test -count=1 ./searchquery
control "a ranking on a model that stops the boot is reported" internal/search/rank/rank.go \
    's/model == nil \|\| !model\.Runs\(\)/model == nil/' \
    go test -count=1 ./searchquery
control "a ranking has two reports in one place" internal/search/rank/rank.go \
    's/ && !reported\[at\.Pos\(\)\] / /' \
    go test -count=1 ./searchquery
control --in-place "a search with a wrong ranking has no want" testdata/search/ranked/ranked.go \
    's/(Semantic\(\)\.Latest\(\)\.Get\(ctx\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestASearchFailsOnTheRankingReported ./oracle'
control --in-place "a search with a right ranking has a want" testdata/search/ranked/ranked.go \
    's/(Semantic\(\)\.MinSimilarity\(0\.5\)\.Get\(ctx\))/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestASearchFailsOnTheRankingReported ./oracle'
control "blank terms are terms" internal/search/rank/rank.go \
    's/strings\.TrimSpace\(constant\.StringVal\(terms\)\)/constant.StringVal(terms)/' \
    go test -count=1 ./searchquery
control "terms that say something are blank" internal/search/rank/rank.go \
    's/constant\.StringVal\(terms\)\) != ""/constant.StringVal(terms)) == "-"/' \
    go test -count=1 ./searchquery
control "a condition on the terms does not count" internal/search/rank/rank.go \
    's/slices\.ContainsFunc\(s\.ranked, func\(r chain\.Step\) bool \{ return r\.When != nil \}\) \|\| !s\.optional/!s.optional/' \
    go test -count=1 ./searchquery
control "what is done before the search does not count" internal/search/rank/rank.go \
    's/found \|\| use\.Pos\(\) < run/found || use.Pos() < 0/' \
    go test -count=1 ./searchquery
control "a look at the terms in a variable does not count" internal/search/rank/rank.go \
    's/value != nil && !s\.seen\(e, ""\) && /value != nil \&\& /' \
    go test -count=1 ./searchquery
control "a look at the request does not count" internal/search/rank/rank.go \
    's/return ok && s\.parameter\(request\) && !s\.seen\(request, ""\)/return ok \&\& request != nil/' \
    go test -count=1 ./searchquery
control "a copy of the request has not been looked at" internal/search/rank/rank.go \
    's/found = found \|\| slices\.ContainsFunc/found = true || slices.ContainsFunc/' \
    go test -count=1 ./searchquery
control "a look at another field of the form counts" internal/search/rank/rank.go \
    's/ok && field != "" && sel/ok \&\& field == "-" \&\& sel/' \
    go test -count=1 ./searchquery
control "a method of the form is another field" internal/search/rank/rank.go \
    's/if _, ok := s\.info\.Uses\[sel\.Sel\]\.\(\*types\.Var\); ok \{/if true {/' \
    go test -count=1 ./searchquery
control "a form with rules may lack its terms" internal/search/rank/rank.go \
    's/has\(v, "Rules"\)/has(v, "Rule")/' \
    go test -count=1 ./searchquery
control "any function gives the terms of a request" internal/search/rank/rank.go \
    's/fn\.Origin\(\)\.FullName\(\) == name/name != ""/' \
    go test -count=1 ./searchquery
control "the hint leaves out the options of a search by meaning" internal/search/rank/rank.go \
    's/\(modes\[step\.Name\] != "" \|\| step\.Name == "MinSimilarity" \|\| step\.Name == "Weights"\)/modes[step.Name] != ""/' \
    go test -count=1 ./searchquery
control --in-place "a search of a request without terms has no want" testdata/search/ranked/request.go \
    's/(Get\("q"\)\)\.Semantic\(\)\.Get\(r\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestASearchOfARequestWithoutTermsFails ./oracle'
control --in-place "a search that asks for terms has a want" testdata/search/ranked/request.go \
    's/(When\(params\.Q != "", \(\*search\.Builder\[models\.Post\]\)\.Semantic\)\.Get\(r\))/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestASearchOfARequestWithoutTermsFails ./oracle'
control "each method that runs a search ignores the limit" internal/search/limit/limit.go \
    's/if !strings\.HasSuffix\(c\.Run\.Name, "Paginate"\)/if strings.HasSuffix(c.Run.Name, "-")/' \
    go test -count=1 ./searchquery
control "SimplePaginate keeps the limit" internal/search/limit/limit.go \
    's/!strings\.HasSuffix\(c\.Run\.Name, "Paginate"\)/!strings.HasPrefix(c.Run.Name, "Paginate")/' \
    go test -count=1 ./searchquery
control "a limit that another method uses has no effect" internal/search/limit/limit.go \
    's/step\.Name != "Limit" \|\| step\.Shared/step.Name != "Limit"/' \
    go test -count=1 ./searchquery
control "a limit that the framework refuses is ignored" internal/search/limit/limit.go \
    's/constant\.Sign\(n\) < 1/constant.Sign(n) < 0/' \
    go test -count=1 ./searchquery
control "a filter that names the columns replaces them" internal/search/replaced/replaced.go \
    's/!strings\.Contains\(filter, column\)/(!strings.Contains(filter, column) || true)/' \
    go test -count=1 ./searchquery
control "a filter that the code makes names nothing" internal/search/replaced/replaced.go \
    's/if !constantFilter \&\& !pass/if !constantFilter \&\& false \&\& !pass/' \
    go test -count=1 ./searchquery
control "a condition without the option is replaced" internal/search/replaced/replaced.go \
    's/!option\.With\(where\)/(!option.With(where) \&\& false)/' \
    go test -count=1 ./searchquery
control "a WhereEqIf that adds nothing is replaced" internal/search/replaced/replaced.go \
    's/!constant\.BoolVal\(value\)/!constant.BoolVal(value) \&\& false/' \
    go test -count=1 ./searchquery
control "an order is a condition" internal/search/replaced/replaced.go \
    's/strings\.HasPrefix\(where\.Name, "Where"\)/strings.HasPrefix(where.Name, "")/' \
    go test -count=1 ./searchquery
control "an option that a later one replaces is sent" internal/search/replaced/replaced.go \
    's/return later\.With\(option\) && maySet\(pass, later, key\)/return false/' \
    go test -count=1 ./searchquery
control "an option for some replaces one for all" internal/search/replaced/replaced.go \
    's/return later\.With\(option\) && /return /' \
    go test -count=1 ./searchquery
control "a Where method says an OR" internal/search/replaced/replaced.go \
    's/return !says\.one\.MatchString\(one\)/return false/' \
    go test -count=1 ./searchquery
control --in-place "a text in a filter isn't escaped" testdata/search/replaced/replaced.go \
    's/escaper\.Replace\(status\)/status/' \
    sh -c 'cd testdata && go test -count=1 -run TestATextInAFilterStaysAText ./oracle'
control --in-place "a limit that a paginator ignores has no want" testdata/search/limited/limited.go \
    's/(Limit\(2\)\.Paginate\([^\n]*\}\)) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestAPaginatorIgnoresALimit ./oracle'
control --in-place "a limit that is kept has a want" testdata/search/limited/limited.go \
    's/(Limit\(2\)\.Get\(ctx\))/$1 \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestAPaginatorIgnoresALimit ./oracle'
control "a SearchIndexed of a struct with a builder is right" internal/search/declared/method.go \
    's/param := m\.methodEmbedsBuilder\(name\); param != nil/param := m.methodEmbedsBuilder(name); param == nil \&\& s == nil/' \
    go test -count=1 ./searchmodel
control "a struct that embeds two has the methods of the builder" internal/search/declared/method.go \
    's/len\(embedded\) != 1 \|\| /len(embedded) == 0 || /' \
    go test -count=1 ./searchmodel
control --in-place "a SearchIndexed that a search ignores has no want" testdata/search/filtered/filtered.go \
    's/(Hidden\{\}\}\}) \/\/ want[^\n]*/$1/' \
    sh -c 'cd testdata && go test -count=1 -run TestTheDatabaseEngineDoesNotCallASearchIndexedOfItsOwnBuilder ./oracle'
control --in-place "a SearchIndexed that a search calls has a want" testdata/search/filtered/filtered.go \
    's/(Shown\{\}\}\} \}),/$1, \/\/ want `x`/' \
    sh -c 'cd testdata && go test -count=1 -run TestTheDatabaseEngineDoesNotCallASearchIndexedOfItsOwnBuilder ./oracle'
control "a method that runs a search is not read" internal/search/chain/chain.go \
    's/, "SimplePaginate": true\}/}/' \
    go test -count=1 -run TestTerminalsAreTheFrameworks ./internal/search/chain
control "a When with a constant condition is a choice" internal/search/chain/chain.go \
    's/r\.info\.Types\[c\.Args\[0\]\]\.Value == nil && //' \
    go test -count=1 ./searchquery
control "a function that gives another search is read" internal/search/chain/chain.go \
    's/\t\treturn r\.when == nil\n/\t\treturn true\n/' \
    go test -count=1 ./searchquery
control "a method of a value is one of the builder" internal/search/chain/chain.go \
    's/if method == nil \|\| method\.Kind\(\) != types\.MethodExpr \{/if method == nil {/' \
    go test -count=1 ./searchquery
control "a function of several statements gives its last" internal/search/chain/chain.go \
    's/if len\(fn\.Body\.List\) != 1 \|\| len\(names\) == 0 \{/if len(names) == 0 {/; s/fn\.Body\.List\[0\]/fn.Body.List[len(fn.Body.List)-1]/' \
    go test -count=1 ./searchquery
control "a variable that changes holds its first value" internal/search/chain/chain.go \
    's/ \|\| variable\.Changed\(info, file, v\) \{/ || variable.Changed(info, file.Name, v) {/' \
    go test -count=1 ./searchquery
control "a variable of the package never changes" internal/search/chain/chain.go \
    's/ \|\| v\.Parent\(\) == v\.Pkg\(\)\.Scope\(\)//' \
    go test -count=1 ./searchquery
control "a look after search.Query comes too late" internal/search/rank/rank.go \
    's/s\.Run\.Selector\.Pos\(\)/s.Terms.Pos()/' \
    go test -count=1 ./searchquery
control "a function runs where it is written" internal/search/rank/rank.go \
    's/ \|\| around != nil && around\.End\(\) < use\.Pos\(\)//' \
    go test -count=1 ./searchquery
control "a function with the variable in it is around the search" internal/search/rank/rank.go \
    's/ && \(v\.Pos\(\) < lit\.Pos\(\) \|\| lit\.End\(\) < v\.Pos\(\)\)//' \
    go test -count=1 ./searchquery
control "a form with an Authorize may lack its terms" internal/search/rank/rank.go \
    's/has\(v, "Authorize"\)/has(v, "Authorized")/' \
    go test -count=1 ./searchquery
control "a look at the request of a form does not count" internal/search/rank/rank.go \
    's/s\.parameter\(request\) && !s\.seen\(request, ""\) && !s\.seen\(x/request != nil \&\& !s.seen(x/' \
    go test -count=1 ./searchquery
control "the hint adds an option that the function has" internal/search/rank/rank.go \
    's/other\.Name == step\.Name && other\.When == when/false/' \
    go test -count=1 ./searchquery
control "an order that a report removes has another for its column" internal/search/column/column.go \
    's/ \|\| removed\[c\.Selector\.Pos\(\)\]//' \
    go test -count=1 ./searchquery
control "an order that may stay has no report for its column" internal/search/rank/rank.go \
    's/return r\.With\(step\) \}/return true || r.With(step) }/' \
    go test -count=1 ./searchquery
control "an order that another search uses has no report for its column" internal/search/rank/rank.go \
    's/sorts && !step\.Shared && /sorts \&\& /' \
    go test -count=1 ./searchquery
# The SITES.md controls also fix its Counts table, so that only the check
# of the sites can catch them.
control "a site has no row in SITES.md" proof/SITES.md \
    's/^\| `model\/relation\.go:952` .*\n//m; s/^(\| `model` \| )(\d+)( \| \d+ \| \d+ \| \d+ \| )(\d+)/$1.($2-1).$3.($4-1)/me; s/^(\| total \| )(\d+)( \| \d+ \| \d+ \| \d+ \| )(\d+)/$1.($2-1).$3.($4-1)/me' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
control "SITES.md has a row for a site that isn't there" proof/SITES.md \
    's/^(\| `model\/relation\.go:952` .*\n)/$1| `model\/relation.go:953` | panic | `"x"` | Internal | none |\n/m; s/^(\| `model` \| \d+ \| \d+ \| \d+ \| )(\d+)( \| )(\d+)/$1.($2+1).$3.($4+1)/me; s/^(\| total \| \d+ \| \d+ \| \d+ \| )(\d+)( \| )(\d+)/$1.($2+1).$3.($4+1)/me' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
control "a want is the words of no row of SITES.md" proof/SITES.md \
    's/^(\| `db\/scan\.go:115` .*\| )Reported \| modeltag: A6 \|$/$1Missed | #10 |/m; s/^(\| `db` \| )(\d+)( \| )(\d+)/$1.($2-1).$3.($4+1)/me; s/^(\| total \| )(\d+)( \| )(\d+)/$1.($2-1).$3.($4+1)/me' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
control "the site list leaves out the imported packages" internal/sites/sites_test.go \
    's/deps = append\(deps, imported\(p, seen\)\.\.\.\)/_ = p/' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
control "the site list leaves out the root package" internal/sites/sites_test.go \
    's/deps := \[\]\*packages\.Package\{root\}/deps := []*packages.Package{}/' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
control "a recorder's call isn't a site" internal/sites/sites_test.go \
    's/if i < len\(n\.Args\) \{/if false \&\& i < len(n.Args) {/' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
control "a recorder of another package isn't found" internal/sites/sites_test.go \
    's/(s, w, e := enumerate\(pkg, words\))/words = wordsOf([]*packages.Package{pkg})\n\t\t$1/' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
control "a recorder of a format parameter isn't found" internal/sites/sites_test.go \
    's/formatters = \[\]string\{[^}]*\}/formatters = []string{}/' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
control "an Error method's words aren't sites" internal/sites/sites_test.go \
    's/if errorMethod && message\(r\)/if false \&\& errorMethod \&\& message(r)/' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
control "a message an Error method returns in a variable isn't a site" internal/sites/sites_test.go \
    's/holder \|\| returned\[types\.ExprString\(lhs\)\]/holder/' \
    go test -count=1 -run TestEnumerateFindsRecorders ./internal/sites
control "a local declaration ends a function's holders" internal/sites/sites_test.go \
    's/(\t+)case \*ast\.ValueSpec:\n/$1case *ast.DeclStmt:\n$1\tholders = nil\n$1case *ast.ValueSpec:\n/' \
    go test -count=1 -run TestEnumerateFindsRecorders ./internal/sites
control "a var declaration doesn't start a holder" internal/sites/sites_test.go \
    's/assign\(n, id, n\.Values\[i\]\)/_ = id/' \
    go test -count=1 -run TestEnumerateFindsRecorders ./internal/sites
control "a variable that starts empty isn't a holder" internal/sites/sites_test.go \
    's/ \|\| carried\[types\.ExprString\(lhs\)\] && empty\(rhs\)//' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
control "a verb with words after it takes words" internal/sites/sites_test.go \
    's/message\(e\) && !lastVerbRE/false \&\& !lastVerbRE/' \
    go test -count=1 -run TestEnumerateFindsRecorders ./internal/sites
control "a pattern the framework compiles isn't a site" internal/sites/sites_test.go \
    's/case callee == "regexp\.MustCompile" && /case false \&\& /' \
    go test -count=1 -run TestEnumerateFindsRecorders ./internal/sites
control "a literal pattern of the framework's own is a site" internal/sites/sites_test.go \
    's/ && !literal\(n\.Args\[0\]\)/ \&\& (true || !literal(n.Args[0]))/' \
    go test -count=1 -run TestEnumerateFindsRecorders ./internal/sites
control "a report leaves out the prefix of regexp's panic" internal/sites/sites_test.go \
    's/if format != mustCompile && /if /' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
control "an Elem that reflect panics in isn't a site" internal/sites/sites_test.go \
    's/case bare\[/case false \&\& bare[/' \
    go test -count=1 -run TestEnumerateFindsRecorders ./internal/sites
control "a variable that holds a parameter's value isn't followed" internal/sites/sites_test.go \
    's/out\[types\.ExprString\(n\.Lhs\[0\]\)\] = true/_ = n/' \
    go test -count=1 -run TestEnumerateFindsRecorders ./internal/sites
control "an Elem behind a check of the kind is a site" internal/sites/sites_test.go \
    's/n\.Sel\.Name == "Kind" \|\| //' \
    go test -count=1 -run TestEnumerateFindsRecorders ./internal/sites
control "an Elem behind a check of the type is a site" internal/sites/sites_test.go \
    's/ \|\| n\.Sel\.Name == "Type"//' \
    go test -count=1 -run TestEnumerateFindsRecorders ./internal/sites
control "an Elem behind a check of the parameter's type is a site" internal/sites/sites_test.go \
    's/if types\.ExprString\(n\.Fun\) == "reflect\.TypeOf" /if false /' \
    go test -count=1 -run TestEnumerateFindsRecorders ./internal/sites
control "a report leaves out the prefix of reflect's panic" internal/sites/sites_test.go \
    's/ && format != bareElem / /' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
control "a recorder's format doesn't wrap an err" internal/sites/sites_test.go \
    's/append\(holders, "err"\)/holders/' \
    go test -count=1 -run TestEnumerateFindsRecorders ./internal/sites
control --in-place "a recorder's wrapper counts without its inner words" testdata/schedule/cron/cron.go \
    's/(\/\/ want `the task emails:send "unclosed: the command line [^`]*" )has an unmatched quote or escape`/$1unlisted words`/' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
control "fmt.Errorf or errors.New as a value is allowed" internal/sites/sites_test.go \
    's/if fun := types\.ExprString\(n\); !called\[n\] && /if fun := types.ExprString(n); false \&\& !called[n] \&\& /' \
    go test -count=1 -run TestEnumerateFindsRecorders ./internal/sites
control "a multiple assignment to a recorder's field is allowed" internal/sites/sites_test.go \
    's/(\t+)(case \*ast\.AssignStmt:\n)/$1$2$1\tif len(n.Lhs) != 1 {\n$1\t\tbreak\n$1\t}\n/' \
    go test -count=1 -run TestEnumerateFindsRecorders ./internal/sites
control "a composite literal may set a recorder's field" internal/sites/sites_test.go \
    's/case w\.fields\[key\] && !inRecorder:/case false \&\& w.fields[key] \&\& !inRecorder:/' \
    go test -count=1 -run TestEnumerateFindsRecorders ./internal/sites
control --in-place "a want's second pattern isn't read" testdata/model/column/column.go \
    's/(\/\/ want `User has no column "emal"[^`]*` )`User has no column "nme"[^`]*`/$1`Unlisted words`/' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
control --in-place "a wrapper's inner words aren't checked" testdata/schedule/cron/receiver.go \
    's/(\/\/ want `the task emails:send: )the cron expression[^`]*`/$1unlisted words`/' \
    go test -count=1 -run TestEverySiteHasARow ./internal/sites
}

controls
in_all=$place
# With LGL_CONTROLS_LIST, control printed each control for plan-controls.py: its
# kind and its arguments, a \037 after each, and a \036 at the end.
if [ -n "${LGL_CONTROLS_LIST:-}" ]; then
    exit
fi

# The controls to run, by kind, each in the order it was asked for.
heavies=() lights=() alones=() total=0
for p in ${places:-$(seq "$in_all")}; do
    if [ -z "${kinds[p]:-}" ]; then
        if [ -z "$filter" ]; then
            echo "LGL_CONTROLS_PLACES has $p, but there are $in_all controls" >&2
            exit 2
        fi
        continue
    fi
    total=$((total + 1))
    case ${kinds[p]} in
    heavy) heavies+=("$p") ;;
    light) lights+=("$p") ;;
    alone) alones+=("$p") ;;
    esac
done
if [ "$total" -eq 0 ]; then
    echo "no control ran in shard $shard" >&2
    exit 2
fi

# A free slot goes to the next heavy control when no other heavy one runs, and
# else to the next light one, so that no slot waits for a heavy one to end.
h=0 l=0 heavy_place=
while [ "$h" -lt "${#heavies[@]}" ] || [ "$l" -lt "${#lights[@]}" ]; do
    print_finished
    if [ "$(jobs -rp | wc -l)" -ge "$jobs_max" ]; then
        sleep 0.2
    elif [ "$h" -lt "${#heavies[@]}" ] && { [ -z "$heavy_place" ] || [ -f "$work/$heavy_place.secs" ]; }; then
        heavy_place=${heavies[h]}
        h=$((h + 1))
        running+=("$heavy_place")
        begin "$heavy_place" &
    elif [ "$l" -lt "${#lights[@]}" ]; then
        running+=("${lights[l]}")
        begin "${lights[l]}" &
        l=$((l + 1))
    else
        sleep 0.2
    fi
done
while [ ${#running[@]} -gt 0 ]; do
    print_finished
    sleep 0.2
done
wait
for p in ${alones[@]+"${alones[@]}"}; do
    running+=("$p")
    begin "$p"
    print_finished
done
# The verify.sh controls build the proofs with their bug. Leave lglmodel
# built from the real files.
rebuild_lean

echo
echo "== $total controls, in file order"
missed=0
for ((p = 1; p <= in_all; p++)); do
    [ -f "$work/$p" ] || continue
    while IFS= read -r line; do
        printf '%s  %s\n' "$(colored "${line%% *}")" "${line#* }"
    done <"$work/$p"
    if grep -qv '^caught ' "$work/$p"; then
        missed=$((missed + 1))
    fi
done
if [ "$missed" -ne 0 ]; then
    echo "$missed of $total controls not caught (shard $shard, $in_all controls in all)"
    exit 1
fi
echo "all $total controls caught (shard $shard, $in_all controls in all)"

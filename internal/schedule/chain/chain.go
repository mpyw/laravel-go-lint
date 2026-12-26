// Package chain reads a go.laravel.com/schedule task built in one
// statement, such as s.Command("emails:send").Cron("0 0 * * 8"), and
// reports the problem that Schedule.Check gives it, in the framework's
// words. It is the Go side of proof/LaravelGoLint/Schedule/Analyze.lean:
// it replays the chain from its constructor, as a table of steps per
// method, tracks what it can't read, and reports only what it knows is
// check's first problem.
package chain

import (
	"fmt"
	"go/ast"
	"go/types"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/schedule/boot"
	"github.com/mpyw/laravel-go-lint/internal/schedule/cron"
)

const pkgPath = "go.laravel.com/schedule"

// taskFormat is Task.check's message (schedule/task.go:287), without the
// "schedule: " that names the package, as the model area's reports leave
// out "model: ".
const taskFormat = "the task %s: %s"

// Run reports each task chain of a schedule function that Schedule.Check
// rejects. laravel.New calls each schedule function once, then Check once
// (schedule_commands.go:58-68), so Check sees the tasks of the calls that
// boot.Calls gives.
func Run(pass *analysis.Pass) {
	boot.Calls(pass, scheduleParam, func(s *types.Var, call *ast.CallExpr) { check(pass, s, call) })
}

// check reports the chain whose last call is call, when it is a task built on s that Check
// rejects, or one that never runs or is due at other times than it reads.
func check(pass *analysis.Pass, s *types.Var, call *ast.CallExpr) {
	calls, st, ok := taskOf(pass, s, call)
	if !ok || refused(pass, calls, st) {
		return
	}
	if at, expr, day, ok := st.never(); ok {
		pass.ReportRangef(selector(calls[at]).Sel, "the task %s never runs, since no month of the cron expression %q has a day %d or later", st.name.v, expr, day)
	} else if at, message, ok := dueElsewhere(pass.TypesInfo, st, calls); ok {
		pass.ReportRangef(selector(calls[at]).Sel, "%s", message)
	}
}

// taskOf are the calls of the chain whose last call is call, and the task that they build,
// when it is built on s.
func taskOf(pass *analysis.Pass, s *types.Var, call *ast.CallExpr) ([]*ast.CallExpr, state, bool) {
	calls, ok := read(pass.TypesInfo, call)
	if !ok || receiver(pass.TypesInfo, calls[0]) != s {
		return nil, state{}, false
	}
	return calls, replay(pass.TypesInfo, calls), true
}

// refused reports a task that Check rejects, and says whether it did. The Lean model holds
// these reports, and no others of the package.
func refused(pass *analysis.Pass, calls []*ast.CallExpr, st state) bool {
	at, name, p, ok := st.report()
	if ok {
		pass.ReportRangef(selector(calls[at]).Sel, taskFormat, name, hint.Add(p.message(), p.hint()))
	}
	return ok
}

// scheduleParam is the schedule parameter of a function shaped
// func(context.Context, *schedule.Schedule), the shape that
// Options.Schedule and Registrar.Schedule take, or nil. laravel.New calls
// those with the schedule it then checks (schedule_commands.go:30-69). A
// schedule made by schedule.New, or held anywhere else, may never be
// checked, and is left alone.
func scheduleParam(sig *types.Signature) *types.Var {
	params := sig.Params()
	if params.Len() != 2 || sig.Results().Len() != 0 ||
		!boot.IsNamed(params.At(0).Type(), "context", "Context") ||
		!boot.IsPointerTo(params.At(1).Type(), pkgPath, "Schedule") {
		return nil
	}

	return params.At(1)
}

// receiver is the variable a chain's constructor is called on, as in
// s.Command or (s).Command, or nil.
func receiver(info *types.Info, ctor *ast.CallExpr) *types.Var {
	id, ok := ast.Unparen(selector(ctor).X).(*ast.Ident)
	if !ok {
		return nil
	}
	v, _ := info.Uses[id].(*types.Var)

	return v
}

// read returns the calls of a chain whose last call is call: the
// constructor, a method of *schedule.Schedule, then each method of
// *schedule.Task in order. ok is false for anything else, such as a chain
// on a *Task held in a variable, which other code may configure, or a
// call whose arguments are one call of several results.
func read(info *types.Info, call *ast.CallExpr) ([]*ast.CallExpr, bool) {
	var calls []*ast.CallExpr
	for {
		recv, ok := method(info, call)
		if !ok || boot.Spread(info, call) {
			return nil, false
		}
		calls = append([]*ast.CallExpr{call}, calls...)
		if recv == "Schedule" {
			return calls, ctors[methodName(call)]
		}
		next, ok := ast.Unparen(selector(call).X).(*ast.CallExpr)
		if !ok {
			return nil, false
		}
		call = next
	}
}

// method returns the type name, Schedule or Task, whose method call calls
// as a method value, or false.
func method(info *types.Info, call *ast.CallExpr) (string, bool) {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	s, ok := info.Selections[sel]
	if !ok || s.Kind() != types.MethodVal {
		return "", false
	}
	recv := s.Obj().(*types.Func).Signature().Recv().Type()
	if p, ok := recv.(*types.Pointer); ok {
		recv = p.Elem()
	}
	named, ok := recv.(*types.Named)
	if !ok || named.Obj().Pkg() == nil || named.Obj().Pkg().Path() != pkgPath {
		return "", false
	}
	name := named.Obj().Name()

	return name, name == "Schedule" || name == "Task"
}

// selector is the selector of a call that method accepts, which may be
// in parentheses, as in (task.HourlyAt)(60).
func selector(call *ast.CallExpr) *ast.SelectorExpr {
	return ast.Unparen(call.Fun).(*ast.SelectorExpr)
}

func methodName(call *ast.CallExpr) string {
	return selector(call).Sel.Name
}

// ctors are the methods of *schedule.Schedule that make a task.
var ctors = map[string]bool{"Call": true, "Command": true, "Exec": true, "Shell": true, "Job": true}

// analyze replays the calls and returns the call to report at, the task's
// name, and the problem, when it knows them. It is Analyze.analyze.
func analyze(info *types.Info, calls []*ast.CallExpr) (int, string, problem, bool) {
	st := replay(info, calls)

	return st.report()
}

// replay is what the analyzer knows of the task after the calls. It knows
// nothing, not its name either, after a method that its table doesn't hold.
func replay(info *types.Info, calls []*ast.CallExpr) state {
	a := args{info}
	st := start(a, calls[0])
	for i, call := range calls[1:] {
		steps, ok := opsOf(a, call)
		if !ok {
			return state{}
		}
		for _, s := range steps {
			st.step(i+1, s)
		}
	}

	return st
}

// A problemKind is what a problem gets wrong: a cron field or a time,
// which the cron package words, or the task's kind and options.
type problemKind int

const (
	cronProblem problemKind = iota
	// overlapProblem is WithoutOverlappingFor's lifetime that isn't
	// positive (schedule/task.go:147-150).
	overlapProblem
	// lineProblem is Command's line with an unmatched quote or escape
	// (schedule/schedule.go:151-152, :280).
	lineProblem
	// emptyLineProblem is Command's line without a word
	// (schedule/schedule.go:153-154).
	emptyLineProblem
	// The kind checks, in check's order (schedule/task.go:270-277).
	needsNameProblem
	outputProblem
	queueProblem
	schedulerProblem
)

// The framework's words, which TestTaskMessagesAreTheFrameworks reads
// from its source.
const (
	overlapFormat = "the overlap lock needs a lifetime longer than zero, but it was given %s"
	lineFormat    = "the command line %q %v"
	unmatched     = "has an unmatched quote or escape"
)

// kindMessages are the problems whose words hold no value.
var kindMessages = map[problemKind]string{
	emptyLineProblem: "the command line is empty",
	needsNameProblem: "a function needs a name",
	outputProblem:    "only commands, programs, and shell commands have output to send to a file: log from a function or job instead",
	queueProblem:     "OnQueue and OnConnection only apply to jobs scheduled with Schedule.Job",
	schedulerProblem: "the scheduler's commands can't be scheduled",
}

// A problem is why Check rejects a task, Analyze.lean's Problem.
type problem struct {
	kind problemKind
	// cron is the problem of a cron field or a time, for cronProblem.
	cron cron.Problem
	// line is the trimmed command line, for lineProblem and emptyLineProblem.
	line string
	// d is the lifetime in nanoseconds, for overlapProblem.
	d int64
}

// message is the problem in the framework's words.
func (p problem) message() string {
	switch p.kind {
	case cronProblem:
		return p.cron.Message()
	case overlapProblem:
		return fmt.Sprintf(overlapFormat, time.Duration(p.d))
	case lineProblem:
		return fmt.Sprintf(lineFormat, p.line, unmatched)
	}

	return kindMessages[p.kind]
}

// hint is what hint.Add adds to the message, or "".
func (p problem) hint() string {
	// Only a comment has no words, once the spaces around the line are gone.
	if p.kind == emptyLineProblem && p.line != "" {
		return "put the command before the #, which starts a comment"
	}

	return p.cron.Hint
}

// emptied are the hints for the two fields that a method writes a list of days into, which
// is empty when it is given none.
var emptied = map[int]string{
	2: "give DaysOfMonth a day, such as 1",
	4: "give Days a day, such as time.Monday",
}

// A maybe is a value the analyzer may not know.
type maybe[T any] struct {
	v     T
	known bool
}

func known[T any](v T) maybe[T] { return maybe[T]{v, true} }

// A val is a field's text, and the call that wrote it: 0 for the
// constructor, i for the chain's ith method.
type val struct {
	text maybe[string]
	call int
}

// failKind is how the analyzer knows the task's first fail.
type failKind int

const (
	// noFail is a task no method failed on.
	noFail failKind = iota
	// oursFail is a first fail of this area, at a known call.
	oursFail
	// silentFail is a fail that may have happened, with an argument the
	// analyzer can't read.
	silentFail
)

// kind is what a task runs (schedule/task.go:15-23).
type kind int

const (
	runFunc kind = iota
	runCommand
	runProgram
	runShell
	runJob
)

// state is what the analyzer knows of the task, with the call that last
// wrote the name, the output, the queue, and the connection, where a kind
// check on them reports.
type state struct {
	kind     kind
	command  maybe[string]
	fields   [5]val
	fail     failKind
	problem  problem
	failCall int
	name     maybe[string]
	output   maybe[string]
	queue    maybe[string]
	conn     maybe[string]
	nameAt   int
	outputAt int
	queueAt  int
	connAt   int
}

// fresh is a task its constructor made.
func fresh(k kind, name maybe[string]) state {
	st := state{kind: k, name: name, output: known(""), queue: known(""), conn: known("")}
	for i := range st.fields {
		st.fields[i] = val{known("*"), 0}
	}

	return st
}

// failWith keeps the first fail (schedule/task.go:76-82).
func (st *state) failWith(f failKind, p problem, call int) {
	if st.fail == noFail {
		st.fail, st.problem, st.failCall = f, p, call
	}
}

// opKind is a step of a method, in the analyzer's table.
type opKind int

const (
	// setOp writes a field.
	setOp opKind = iota
	// timeOp parses a time, fails on it, and with writes writes its
	// minute and hour.
	timeOp
	// cronOp is Cron: five fields, or fail.
	cronOp
	// overlapOp is WithoutOverlappingFor: it fails on a lifetime that
	// isn't positive.
	overlapOp
	nameOp
	outputOp
	queueOp
	connOp
)

type op struct {
	kind   opKind
	field  int
	s      maybe[string]
	d      maybe[int64]
	writes bool
}

func (st *state) step(call int, o op) {
	switch o.kind {
	case setOp:
		st.fields[o.field] = val{o.s, call}
	case timeOp:
		st.time(call, o.s, o.writes)
	case cronOp:
		if !o.s.known {
			st.failWith(silentFail, problem{}, 0)
			for i := range st.fields {
				st.fields[i] = val{maybe[string]{}, call}
			}

			return
		}
		fs, p := cron.Split(o.s.v)
		if p != nil {
			st.failWith(oursFail, problem{cron: *p}, call)

			return
		}
		for i, f := range fs {
			st.fields[i] = val{known(f), call}
		}
	case overlapOp:
		switch {
		case !o.d.known:
			st.failWith(silentFail, problem{}, 0)
		case o.d.v <= 0:
			st.failWith(oursFail, problem{kind: overlapProblem, d: o.d.v}, call)
		}
	case nameOp:
		st.name, st.nameAt = o.s, call
	case outputOp:
		st.output, st.outputAt = o.s, call
	case queueOp:
		st.queue, st.queueAt = o.s, call
	case connOp:
		st.conn, st.connAt = o.s, call
	}
}

func (st *state) time(call int, s maybe[string], writes bool) {
	if !s.known {
		st.failWith(silentFail, problem{}, 0)
		if writes {
			st.fields[0], st.fields[1] = val{maybe[string]{}, call}, val{maybe[string]{}, call}
		}

		return
	}
	m, p := cron.ParseTime(s.v)
	if p != nil {
		st.failWith(oursFail, problem{cron: *p}, call)

		return
	}
	if writes {
		st.fields[0] = val{known(strconv.Itoa(m % 60)), call}
		st.fields[1] = val{known(strconv.Itoa(m / 60)), call}
	}
}

// A kindTest is one of check's kind checks as far as the analyzer knows:
// the call to report at, the problem, and whether the check fails,
// unknown when the analyzer can't tell.
type kindTest struct {
	call  int
	kind  problemKind
	fails maybe[bool]
}

// kindTests are check's kind checks, in order (schedule/task.go:270-277),
// all but the command registry, which Analyze.sound takes as holding a
// parse problem's command, and which comes after them. It is
// Analyze.kindTests. A function's name is reported at the call that last
// named it, the output at the call that last wrote it, the queue's check
// at the call that wrote a queue that isn't empty, else the connection's,
// and the scheduler's command at the constructor.
func (st *state) kindTests() []kindTest {
	nonEmpty := func(s maybe[string]) maybe[bool] { return maybe[bool]{s.v != "", s.known} }
	tests := []kindTest{
		{st.nameAt, needsNameProblem, known(st.kind == runFunc && st.name.v == "")},
		{st.outputAt, outputProblem, known(false)},
		{st.connAt, queueProblem, known(false)},
		{0, schedulerProblem, known(false)},
	}
	if st.kind == runFunc || st.kind == runJob {
		tests[1].fails = nonEmpty(st.output)
	}
	if st.queue.known && st.queue.v != "" {
		tests[2].call = st.queueAt
	}
	if st.kind != runJob {
		// queue != "" || connection != "", true when either is known
		// true, false when both are known false.
		switch q, c := nonEmpty(st.queue), nonEmpty(st.conn); {
		case q == known(true) || c == known(true):
			tests[2].fails = known(true)
		case !q.known || !c.known:
			tests[2].fails = maybe[bool]{}
		}
	}
	if st.kind == runCommand {
		tests[3].fails = maybe[bool]{strings.HasPrefix(st.command.v, "schedule:"), st.command.known}
	}

	return tests
}

// report is Analyze.report: the call, the task's name, and the problem.
func (st *state) report() (int, string, problem, bool) {
	if !st.name.known {
		return 0, "", problem{}, false
	}
	switch st.fail {
	case silentFail:
		return 0, "", problem{}, false
	case oursFail:
		return st.failCall, st.name.v, st.problem, true
	}
	// Analyze.firstKind: the first test that fails, unless one the
	// analyzer can't tell comes first.
	for _, t := range st.kindTests() {
		switch {
		case !t.fails.known:
			return 0, "", problem{}, false
		case t.fails.v:
			return t.call, st.name.v, problem{kind: t.kind}, true
		}
	}
	var texts [5]string
	for i, f := range st.fields {
		if !f.text.known {
			return 0, "", problem{}, false
		}
		texts[i] = f.text.v
	}
	at, p, ok := cron.Expression(texts)
	if !ok || p == nil {
		return 0, "", problem{}, false
	}
	if p.Kind == cron.Fields {
		p.Hint = emptied[at]
	}

	return st.fields[at].call, st.name.v, problem{cron: *p}, true
}

// accepted is the five fields of a task that the analyzer knows Check accepts.
func (st *state) accepted() ([5]string, bool) {
	var texts [5]string
	if !st.name.known || st.fail != noFail {
		return texts, false
	}
	for _, t := range st.kindTests() {
		// report gives a test that fails for certain.
		if !t.fails.known {
			return texts, false
		}
	}
	// A field that isn't known is empty, which Expression gives as a problem.
	for i, f := range st.fields {
		texts[i] = f.text.v
	}
	_, p, ok := cron.Expression(texts)

	return texts, ok && p == nil
}

// never is a task that the analyzer knows Check accepts, and that runs on no day: the call
// that wrote the day of the month, the expression, and the first day that it names.
func (st *state) never() (int, string, int, bool) {
	texts, ok := st.accepted()
	if !ok {
		return 0, "", 0, false
	}
	day, ok := cron.Never(texts)

	return st.fields[2].call, strings.Join(texts[:], " "), day, ok
}

// args reads a call's arguments: a constant, or unknown.
type args struct{ info *types.Info }

// str is the string constant e, when it is valid UTF-8, which every
// string of the Lean model is.
func (a args) str(e ast.Expr) maybe[string] {
	s, ok := boot.String(a.info, e)

	return maybe[string]{s, ok}
}

// int is the integer constant e.
func (a args) int(e ast.Expr) maybe[int64] {
	n, ok := boot.Int(a.info, e)

	return maybe[int64]{n, ok}
}

// itoa is strconv.Itoa of the integer constant e, as a field's text.
func (a args) itoa(e ast.Expr) maybe[string] {
	n := a.int(e)
	if !n.known {
		return maybe[string]{}
	}

	return known(strconv.FormatInt(n.v, 10))
}

// list is the framework's list (schedule/frequencies.go:23-30) of the
// integer constants es, or unknown for a spread or any other value.
func (a args) list(call *ast.CallExpr, es []ast.Expr) maybe[string] {
	if call.Ellipsis.IsValid() {
		return maybe[string]{}
	}
	text := make([]string, len(es))
	for i, e := range es {
		t := a.itoa(e)
		if !t.known {
			return maybe[string]{}
		}
		text[i] = t.v
	}

	return known(strings.Join(text, ","))
}

// strs is the variadic string constants es, or unknown.
func (a args) strs(call *ast.CallExpr, es []ast.Expr) maybe[[]string] {
	if call.Ellipsis.IsValid() {
		return maybe[[]string]{}
	}
	out := make([]string, len(es))
	for i, e := range es {
		s := a.str(e)
		if !s.known {
			return maybe[[]string]{}
		}
		out[i] = s.v
	}

	return known(out)
}

// start is what the analyzer knows of the task its constructor makes
// (schedule/schedule.go:128-198). A command line it can't read may fail,
// and one it reads fails as Command does, at call 0.
func start(a args, call *ast.CallExpr) state {
	switch methodName(call) {
	case "Call":
		return fresh(runFunc, a.str(call.Args[0]))
	case "Command":
		line := a.str(call.Args[0])
		if !line.known {
			st := fresh(runCommand, maybe[string]{})
			st.fail = silentFail

			return st
		}
		l := strings.TrimSpace(line.v)
		var name maybe[string]
		switch rest := a.strs(call, call.Args[1:]); {
		case rest.known && len(rest.v) == 0:
			name = known(l)
		case rest.known:
			if q, ok := quotedAll(rest.v); ok {
				name = known(strings.TrimSpace(l + " " + q))
			}
		}
		st := fresh(runCommand, name)
		switch words, ok := split(l); {
		case !ok:
			st.fail, st.problem = oursFail, problem{kind: lineProblem, line: l}
		case len(words) == 0:
			st.fail, st.problem = oursFail, problem{kind: emptyLineProblem, line: l}
		default:
			st.command = known(words[0])
		}

		return st
	case "Exec":
		var name maybe[string]
		program, rest := a.str(call.Args[0]), a.strs(call, call.Args[1:])
		if program.known && rest.known {
			if q, ok := quotedAll(append([]string{program.v}, rest.v...)); ok {
				name = known(q)
			}
		}

		return fresh(runProgram, name)
	case "Shell":
		return fresh(runShell, a.str(call.Args[0]))
	default: // Job, the last constructor read keeps
		return fresh(runJob, typeName(a.info.TypeOf(call.Args[0])))
	}
}

// typeName is %T of a value of the static type t, when it is a type that
// fmt names the same whatever the value: a package-level defined type
// that isn't generic, or a pointer to one, which reflect writes as its
// package's name and its own.
func typeName(t types.Type) maybe[string] {
	star := ""
	if p, ok := types.Unalias(t).(*types.Pointer); ok {
		star, t = "*", p.Elem()
	}
	named, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return maybe[string]{}
	}
	obj := named.Obj()
	if obj.Pkg() == nil || obj.Parent() != obj.Pkg().Scope() || named.TypeArgs().Len() > 0 || types.IsInterface(named) {
		return maybe[string]{}
	}

	return known(star + obj.Pkg().Name() + "." + obj.Name())
}

// quotedAll is the framework's quoted (schedule/schedule.go:290-303) of
// args, joined with spaces, when every arg is ASCII. On ASCII,
// unicode.IsLetter and unicode.IsDigit are the ASCII letters and digits,
// which Analyze.asciiCls is.
func quotedAll(args []string) (string, bool) {
	out := make([]string, len(args))
	for i, arg := range args {
		for _, r := range arg {
			if r >= utf8.RuneSelf {
				return "", false
			}
		}
		if arg != "" && !strings.ContainsFunc(arg, func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune("-_./:=,@%+", r)
		}) {
			out[i] = arg

			continue
		}
		out[i] = "'" + strings.ReplaceAll(arg, "'", `'\''`) + "'"
	}

	return strings.Join(out, " "), true
}

// split is the framework's split (schedule/schedule.go:231-287): a
// command line's words, as a POSIX shell splits it, or false on an
// unmatched quote or escape.
func split(line string) ([]string, bool) {
	var words []string
	var word strings.Builder
	inWord := false
	var quote rune
	escaped := false
	for _, r := range line {
		switch {
		case escaped:
			if quote == '"' && !strings.ContainsRune("$`\"\\\n", r) {
				word.WriteRune('\\')
			}
			word.WriteRune(r)
			escaped = false
		case quote == '\'':
			if r == '\'' {
				quote = 0
			} else {
				word.WriteRune(r)
			}
		case quote == '"':
			switch r {
			case '"':
				quote = 0
			case '\\':
				escaped = true
			default:
				word.WriteRune(r)
			}
		case r == '\\':
			escaped, inWord = true, true
		case r == '\'' || r == '"':
			quote, inWord = r, true
		case unicode.IsSpace(r):
			if inWord {
				words = append(words, word.String())
				word.Reset()
				inWord = false
			}
		case r == '#' && !inWord:
			return words, true
		default:
			word.WriteRune(r)
			inWord = true
		}
	}
	if quote != 0 || escaped {
		return nil, false
	}
	if inWord {
		words = append(words, word.String())
	}

	return words, true
}

// plainWrites are the writes of the methods that take no argument
// (schedule/frequencies.go), each as the methods it calls write. The
// methods that write nothing that check reads are listed with none.
var plainWrites = map[string][][2]string{
	"EveryMinute": {{"0", "*"}}, "EverySecond": {{"0", "*"}}, "EveryTwoSeconds": {{"0", "*"}},
	"EveryFiveSeconds": {{"0", "*"}}, "EveryTenSeconds": {{"0", "*"}}, "EveryFifteenSeconds": {{"0", "*"}},
	"EveryTwentySeconds": {{"0", "*"}}, "EveryThirtySeconds": {{"0", "*"}},
	"EveryTwoMinutes": {{"0", "*/2"}}, "EveryThreeMinutes": {{"0", "*/3"}}, "EveryFourMinutes": {{"0", "*/4"}},
	"EveryFiveMinutes": {{"0", "*/5"}}, "EveryTenMinutes": {{"0", "*/10"}}, "EveryFifteenMinutes": {{"0", "*/15"}},
	"EveryThirtyMinutes": {{"0", "*/30"}},
	"Hourly":             {{"0", "0"}, {"1", "*"}},
	"EveryTwoHours":      {{"0", "0"}, {"1", "*/2"}}, "EveryThreeHours": {{"0", "0"}, {"1", "*/3"}},
	"EveryFourHours": {{"0", "0"}, {"1", "*/4"}}, "EverySixHours": {{"0", "0"}, {"1", "*/6"}},
	"Daily":    {{"0", "0"}, {"1", "0"}},
	"Weekly":   {{"0", "0"}, {"1", "0"}, {"4", "0"}},
	"Weekdays": {{"4", "1-5"}}, "Weekends": {{"4", "0,6"}},
	"Mondays": {{"4", "1"}}, "Tuesdays": {{"4", "2"}}, "Wednesdays": {{"4", "3"}}, "Thursdays": {{"4", "4"}},
	"Fridays": {{"4", "5"}}, "Saturdays": {{"4", "6"}}, "Sundays": {{"4", "0"}},
	"Monthly":   {{"2", "1"}, {"0", "0"}, {"1", "0"}},
	"Quarterly": {{"2", "1"}, {"0", "0"}, {"1", "0"}, {"3", "1,4,7,10"}},
	"Yearly":    {{"2", "1"}, {"0", "0"}, {"1", "0"}, {"3", "1"}},
	// WithoutOverlapping's lifetime is 24 hours, so it never fails.
	"WithoutOverlapping": nil,
	"Blocking":           nil, "OnOneRunner": nil, "Environments": nil, "When": nil, "Skip": nil,
	"Before": nil, "After": nil, "OnSuccess": nil, "OnFailure": nil,
}

// opsOf is a method call's steps, in the analyzer's table, Analyze.ops.
// ok is false for a method the table doesn't hold.
func opsOf(a args, call *ast.CallExpr) ([]op, bool) {
	x := call.Args
	set := func(i int, s maybe[string]) op { return op{kind: setOp, field: i, s: s} }
	timeOf := func(e ast.Expr) op { return op{kind: timeOp, s: a.str(e), writes: true} }
	switch methodName(call) {
	case "Name":
		return []op{{kind: nameOp, s: a.str(x[0])}}, true
	case "OnQueue":
		return []op{{kind: queueOp, s: a.str(x[0])}}, true
	case "OnConnection":
		return []op{{kind: connOp, s: a.str(x[0])}}, true
	case "SendOutputTo", "AppendOutputTo":
		return []op{{kind: outputOp, s: a.str(x[0])}}, true
	case "WithoutOverlappingFor":
		return []op{{kind: overlapOp, d: a.int(x[0])}}, true
	case "Between", "UnlessBetween":
		return []op{{kind: timeOp, s: a.str(x[0])}, {kind: timeOp, s: a.str(x[1])}}, true
	case "Cron":
		return []op{{kind: cronOp, s: a.str(x[0])}}, true
	case "At", "DailyAt":
		return []op{timeOf(x[0])}, true
	case "HourlyAt":
		return []op{set(0, a.itoa(x[0])), set(1, known("*"))}, true
	case "TwiceDaily":
		return []op{set(0, known("0")), set(1, a.list(call, x))}, true
	case "TwiceDailyAt":
		return []op{set(0, a.itoa(x[2])), set(1, a.list(call, x[:2]))}, true
	case "WeeklyOn":
		return []op{set(4, a.itoa(x[0])), timeOf(x[1])}, true
	case "Days":
		return []op{set(4, a.list(call, x))}, true
	case "MonthlyOn":
		return []op{set(2, a.itoa(x[0])), timeOf(x[1])}, true
	case "DaysOfMonth":
		return []op{set(0, known("0")), set(1, known("0")), set(2, a.list(call, x))}, true
	case "TwiceMonthly":
		return []op{set(0, known("0")), set(1, known("0")), set(2, a.list(call, x[:2])), timeOf(x[2])}, true
	case "LastDayOfMonth":
		return []op{set(2, known("L")), timeOf(x[0])}, true
	case "QuarterlyOn":
		return []op{set(2, a.itoa(x[0])), timeOf(x[1]), set(3, known("1,4,7,10"))}, true
	case "YearlyOn":
		return []op{set(2, a.itoa(x[1])), timeOf(x[2]), set(3, a.itoa(x[0]))}, true
	}
	// A method of neither, which the framework doesn't have today, has no
	// writes, and isn't ok.
	writes, ok := plainWrites[methodName(call)]
	steps := make([]op, len(writes))
	for i, w := range writes {
		steps[i] = set(int(w[0][0]-'0'), known(w[1]))
	}

	return steps, ok
}

// The reports below are of a task that Check accepts, and that is due at other times than
// its chain reads, so their words are ours. Line numbers are those of go.laravel.com v0.5.0.

// dueWeekdayMethods are the methods that pick a day of the week.
var dueWeekdayMethods = []string{
	"Mondays", "Tuesdays", "Wednesdays", "Thursdays", "Fridays", "Saturdays", "Sundays",
	"Days", "Weekdays", "Weekends", "WeeklyOn", "Weekly",
}

// dueSingleDays are the methods whose name says on which days a task runs, and nothing of
// how often. Weekdays and Weekends read as a limit on a task of each minute, so they
// aren't among them.
var dueSingleDays = []string{
	"Mondays", "Tuesdays", "Wednesdays", "Thursdays", "Fridays", "Saturdays", "Sundays", "Days",
}

// duePeriods are the methods whose name promises one run in a period.
var duePeriods = []string{
	"Monthly", "MonthlyOn", "LastDayOfMonth", "Quarterly", "QuarterlyOn", "Yearly", "YearlyOn",
}

// dueChosen are, for each field, the methods that the caller gives the field's value to,
// or whose name it is.
var dueChosen = [5][]string{
	{"At", "DailyAt", "WeeklyOn", "MonthlyOn", "QuarterlyOn", "YearlyOn", "TwiceMonthly", "LastDayOfMonth", "TwiceDaily", "TwiceDailyAt", "HourlyAt"},
	{"At", "DailyAt", "WeeklyOn", "MonthlyOn", "QuarterlyOn", "YearlyOn", "TwiceMonthly", "LastDayOfMonth", "TwiceDaily", "TwiceDailyAt"},
	{"MonthlyOn", "QuarterlyOn", "YearlyOn", "TwiceMonthly", "DaysOfMonth", "LastDayOfMonth"},
	{"YearlyOn"},
	{"Mondays", "Tuesdays", "Wednesdays", "Thursdays", "Fridays", "Saturdays", "Sundays", "Days", "Weekdays", "Weekends", "WeeklyOn"},
}

var dueFields = [5]string{"time", "time", "day of the month", "month", "day of the week"}

// dueFrequencies are the methods without an argument that set a time again, each with
// whether calling the replaced method after it keeps both.
var dueFrequencies = map[string]bool{
	"Daily": true, "Weekly": true, "Monthly": true, "Quarterly": true, "Yearly": true,
	"Hourly": false, "EveryTwoHours": false, "EveryThreeHours": false, "EveryFourHours": false, "EverySixHours": false,
}

// dueElsewhere is the call of an accepted task to report at, and the report.
func dueElsewhere(info *types.Info, st state, calls []*ast.CallExpr) (int, string, bool) {
	texts, ok := st.accepted()
	if !ok {
		return 0, "", false
	}
	for _, find := range []func(*types.Info, state, []*ast.CallExpr, [5]string) (int, string, bool){
		dueNever, dueEither, dueReplaced, dueEveryMinute,
	} {
		if at, message, ok := find(info, st, calls, texts); ok {
			return at, message, true
		}
	}

	return 0, "", false
}

// dueNever is a task whose windows let it run at none of the times at which it is due. A
// window is asked at the due minute only (schedule/run.go:356-374).
func dueNever(info *types.Info, st state, calls []*ast.CallExpr, texts [5]string) (int, string, bool) {
	type window struct {
		start, end int
		inside     bool
	}
	var windows []window
	var written []string
	var start string
	last := 0
	for i, call := range calls {
		name := methodName(call)
		if name != "Between" && name != "UnlessBetween" {
			continue
		}
		// The task is accepted, so both are constants that the framework parses.
		from, to := args{info}.str(call.Args[0]).v, args{info}.str(call.Args[1]).v
		a, _ := cron.ParseTime(from)
		b, _ := cron.ParseTime(to)
		windows = append(windows, window{a, b, name == "Between"})
		written = append(written, fmt.Sprintf("%s(%q, %q)", name, from, to))
		start, last = from, i
	}
	if windows == nil {
		return 0, "", false
	}
	minutes, hours := cron.Values(0, texts[0]), cron.Values(1, texts[1])
	for _, hour := range hours {
		for _, minute := range minutes {
			at := hour*60 + minute
			if !slices.ContainsFunc(windows, func(w window) bool {
				within := w.start <= at && at <= w.end
				if w.start > w.end {
					within = at >= w.start || at <= w.end
				}

				return within != w.inside
			}) {
				return 0, "", false
			}
		}
	}
	shut := strings.Join(written, " and ")
	why := shut + " let it run at no time at which it is due"
	if len(windows) == 1 {
		why = shut + " lets it run at no time at which it is due"
	}
	if len(minutes) == 1 && len(hours) == 1 {
		switch {
		case len(windows) > 1:
			why = fmt.Sprintf("it is due at %02d:%02d only, and %s don't let it run then", hours[0], minutes[0], shut)
		case windows[0].inside:
			why = fmt.Sprintf("it is due at %02d:%02d, outside %s", hours[0], minutes[0], shut)
		default:
			why = fmt.Sprintf("it is due at %02d:%02d, inside %s", hours[0], minutes[0], shut)
		}
	}
	message := fmt.Sprintf("the task %s never runs, since %s", st.name.v, why)
	if len(windows) == 1 && windows[0].inside {
		message += fmt.Sprintf(": give it a time inside, such as At(%q)", start)
	}

	return last, message, true
}

// A dueWrite is a value that a method writes into a field.
type dueWrite struct {
	field int
	value string
}

// dueWrites are what a method of an accepted task writes. Each value of it is known, and
// the table holds each method.
func dueWrites(info *types.Info, call *ast.CallExpr) []dueWrite {
	var writes []dueWrite
	steps, _ := opsOf(args{info}, call)
	for _, s := range steps {
		switch {
		case s.kind == setOp:
			writes = append(writes, dueWrite{s.field, s.s.v})
		case s.kind == timeOp && s.writes:
			m, _ := cron.ParseTime(s.s.v)
			writes = append(writes, dueWrite{0, strconv.Itoa(m % 60)}, dueWrite{1, strconv.Itoa(m / 60)})
		case s.kind == cronOp:
			parts, _ := cron.Split(s.s.v)
			for i, part := range parts {
				writes = append(writes, dueWrite{i, part})
			}
		}
	}

	return writes
}

// dueReplaced is a value that the caller chose, and that a later frequency method writes
// over (schedule/frequencies.go:128-229).
func dueReplaced(info *types.Info, st state, calls []*ast.CallExpr, texts [5]string) (int, string, bool) {
	var fields [5]dueWrite
	// at is the call that last wrote each field, or 0.
	var at [5]int
	for i := range fields {
		fields[i] = dueWrite{i, "*"}
	}
	for i := 1; i < len(calls); i++ {
		name := methodName(calls[i])
		keeps, frequency := dueFrequencies[name]
		for _, w := range dueWrites(info, calls[i]) {
			before, was := fields[w.field], at[w.field]
			fields[w.field], at[w.field] = w, i
			// A later call that writes the field again makes this one's value moot.
			if !frequency || was == 0 || before.value == w.value || st.fields[w.field].call != i {
				continue
			}
			chosen := methodName(calls[was])
			if !slices.Contains(dueChosen[w.field], chosen) {
				continue
			}
			message := fmt.Sprintf("%s replaces the %s that %s gives the task %s, since the last call wins", name, dueFields[w.field], chosen, st.name.v)
			// The other way round, a task of days of the month and of the week still runs on
			// both, and one of HourlyAt runs every hour.
			if keeps && chosen != "HourlyAt" && (texts[2] == "*" || texts[4] == "*") {
				message += fmt.Sprintf(": call %s after %s", chosen, name)
			}

			return i, message, true
		}
	}

	return 0, "", false
}

// dueEither is a task of a period whose day of the week is picked too. Cron then runs it
// on a day that matches either (schedule/cron.go:158-170).
func dueEither(_ *types.Info, st state, calls []*ast.CallExpr, texts [5]string) (int, string, bool) {
	day, weekday := st.fields[2].call, st.fields[4].call
	if texts[2] == "*" || texts[4] == "*" {
		return 0, "", false
	}
	period, days := methodName(calls[day]), methodName(calls[weekday])
	if !slices.Contains(duePeriods, period) || !slices.Contains(dueWeekdayMethods, days) {
		return 0, "", false
	}

	return max(day, weekday), fmt.Sprintf("the task %s runs on the days of %s and also on those of %s, since cron runs a task when either matches", st.name.v, period, days), true
}

// dueEveryMinute is a task whose days are picked and no time, which keeps the minute and
// the hour at *, the default (schedule/frequencies.go:159-189). A window, a When, or a
// Skip may pick the minutes, so a task with one is left alone.
func dueEveryMinute(_ *types.Info, st state, calls []*ast.CallExpr, _ [5]string) (int, string, bool) {
	day := st.fields[4].call
	if st.fields[0].call != 0 || st.fields[1].call != 0 || day == 0 {
		return 0, "", false
	}
	name := methodName(calls[day])
	if !slices.Contains(dueSingleDays, name) || slices.ContainsFunc(calls, func(call *ast.CallExpr) bool {
		return slices.Contains([]string{"Between", "UnlessBetween", "When", "Skip"}, methodName(call))
	}) {
		return 0, "", false
	}
	on := "every " + strings.TrimSuffix(name, "s")
	if name == "Days" {
		on = "each of its Days"
	}

	return day, fmt.Sprintf(`the task %s runs every minute of %s, since %s picks no time: add one, such as At("08:00"), or call EveryMinute if you mean each minute`, st.name.v, on, name), true
}

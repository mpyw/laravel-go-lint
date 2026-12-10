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
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/schedule/cron"
)

const pkgPath = "go.laravel.com/schedule"

// taskFormat is Task.check's message (schedule/task.go:287), without the
// "schedule: " that names the package, as the model area's reports leave
// out "model: ".
const taskFormat = "the task %s: %s"

// Run reports each task chain of a schedule function that Schedule.Check
// rejects.
//
// laravel.New calls each schedule function once, then Check once
// (schedule_commands.go:59-69). So Check sees the tasks the function adds
// before it returns: its own statements, and the calls it defers, which
// run as it returns. A closure in it, such as a task's run function, a
// hook, or a goroutine, may add its task after Check, which then never
// sees it, so the analyzer reads no statement inside one.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.FuncDecl)(nil), (*ast.FuncLit)(nil)}, func(n ast.Node) {
		var typ *ast.FuncType
		var body *ast.BlockStmt
		switch f := n.(type) {
		case *ast.FuncDecl:
			typ, body = f.Type, f.Body
		case *ast.FuncLit:
			typ, body = f.Type, f.Body
		}
		s := scheduleParam(pass.TypesInfo, typ, body)
		if s == nil {
			return
		}
		ast.Inspect(body, func(n ast.Node) bool {
			var call *ast.CallExpr
			switch n := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.ExprStmt:
				call, _ = ast.Unparen(n.X).(*ast.CallExpr)
			case *ast.DeferStmt:
				call = n.Call
			}
			if call != nil {
				check(pass, s, call)
			}

			return true
		})
	})
}

// check reports the chain whose last call is call, when it is a task
// built on s that Check rejects.
func check(pass *analysis.Pass, s *types.Var, call *ast.CallExpr) {
	calls, ok := read(pass.TypesInfo, call)
	if !ok || receiver(pass.TypesInfo, calls[0]) != s {
		return
	}
	if at, name, p, ok := analyze(pass.TypesInfo, calls); ok {
		pass.ReportRangef(selector(calls[at]).Sel, taskFormat, name, p.message())
	}
}

// scheduleParam is the schedule that laravel.New checks, as far as the
// analyzer can tell, of a function with the type typ and the body body,
// or nil: its *schedule.Schedule parameter when it is shaped
// func(context.Context, *schedule.Schedule), the shape that
// Options.Schedule and Registrar.Schedule take. laravel.New calls those
// with the schedule it then checks (schedule_commands.go:31-70). A
// parameter the function assigns, or takes the address of, may be
// another schedule by the time a chain uses it, so it isn't one.
//
// Whether the function is registered can't be seen from its package, so
// the analyzer takes the shape as a schedule function. A schedule made by
// schedule.New, or held anywhere else, may never be checked, and is left
// alone.
func scheduleParam(info *types.Info, typ *ast.FuncType, body *ast.BlockStmt) *types.Var {
	var names []*ast.Ident
	for _, field := range typ.Params.List {
		names = append(names, field.Names...)
	}
	if len(names) != 2 || body == nil || typ.Results.NumFields() != 0 {
		return nil
	}
	v, ok := info.Defs[names[1]].(*types.Var)
	if !ok || !isNamed(info.TypeOf(typ.Params.List[0].Type), "context", "Context") {
		return nil
	}
	ptr, ok := types.Unalias(v.Type()).(*types.Pointer)
	if !ok || !isNamed(ptr.Elem(), pkgPath, "Schedule") || changes(info, body, v) {
		return nil
	}

	return v
}

// isNamed reports whether t is the type path.name.
func isNamed(t types.Type, path, name string) bool {
	named, ok := types.Unalias(t).(*types.Named)

	return ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == path && named.Obj().Name() == name
}

// changes reports whether body assigns v, assigns the schedule it points
// to (*v = ...), which drops the tasks added before, or takes v's
// address, which lets other code assign it.
func changes(info *types.Info, body *ast.BlockStmt, v *types.Var) bool {
	is := func(e ast.Expr) bool {
		id, ok := ast.Unparen(e).(*ast.Ident)

		return ok && info.Uses[id] == v
	}
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			found = found || slices.ContainsFunc(n.Lhs, func(e ast.Expr) bool {
				if star, ok := ast.Unparen(e).(*ast.StarExpr); ok {
					e = star.X
				}

				return is(e)
			})
		case *ast.RangeStmt:
			found = found || n.Tok == token.ASSIGN && (n.Key != nil && is(n.Key) || n.Value != nil && is(n.Value))
		case *ast.UnaryExpr:
			found = found || n.Op == token.AND && is(n.X)
		}

		return !found
	})

	return found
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
		if !ok || spread(info, call) {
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

// spread reports whether call's arguments are one call of several
// results, as in Between(two()). Then call.Args doesn't hold one
// expression per parameter, which start and opsOf index by.
func spread(info *types.Info, call *ast.CallExpr) bool {
	if len(call.Args) != 1 {
		return false
	}
	_, ok := info.TypeOf(call.Args[0]).(*types.Tuple)

	return ok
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
	a := args{info}
	st := start(a, calls[0])
	for i, call := range calls[1:] {
		steps, ok := opsOf(a, call)
		if !ok {
			return 0, "", problem{}, false
		}
		for _, s := range steps {
			st.step(i+1, s)
		}
	}

	return st.report()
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
	// line is the trimmed command line, for lineProblem.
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

	return st.fields[at].call, st.name.v, problem{cron: *p}, true
}

// args reads a call's arguments: a constant, or unknown.
type args struct{ info *types.Info }

// str is the string constant e, when it is valid UTF-8, which every
// string of the Lean model is.
func (a args) str(e ast.Expr) maybe[string] {
	tv := a.info.Types[e]
	if tv.Value == nil || tv.Value.Kind() != constant.String {
		return maybe[string]{}
	}
	s := constant.StringVal(tv.Value)
	if !utf8.ValidString(s) {
		return maybe[string]{}
	}

	return known(s)
}

// int is the integer constant e.
func (a args) int(e ast.Expr) maybe[int64] {
	tv := a.info.Types[e]
	if tv.Value == nil {
		return maybe[int64]{}
	}
	// The argument is an int or a time.Duration, so a constant that
	// compiles is a whole number that fits in an int64.
	n, _ := constant.Int64Val(constant.ToInt(tv.Value))

	return known(n)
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
			st.fail, st.problem = oursFail, problem{kind: emptyLineProblem}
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

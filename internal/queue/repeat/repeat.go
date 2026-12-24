// Package repeat reports the operations of a workflow that are certain to reach one
// name twice in a run: a step, a named sleep, a wait for a token, or the first read
// of a token's inbox. The run then fails (reach, workflow/run.go:839). Line numbers
// are those of go.laravel.com v0.5.0.
package repeat

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/hint"
)

const (
	workflow = "go.laravel.com/workflow"
	run      = "(*" + workflow + ".Run)."
	inbox    = "(*" + workflow + ".Inbox[T])."

	step  = "the step `%s` runs twice: give each step its own name"
	sleep = "the sleep `%s` is reached twice: give each sleep its own name"
	wait  = "the token `%s` is waited for twice: give each wait its own token"
	read  = "the inbox read `%s` is reached twice: read each token's inbox once"
)

// loops are the hints for an operation that is written once, and that a loop repeats. The
// words of the framework read as if there were two. The first read of each inbox has one
// name, so a new inbox in each pass repeats it.
var loops = map[string]string{
	step:  "it is in a loop: put the index of each loop around it in the name",
	sleep: "it is in a loop: put the index of each loop around it in the name",
	wait:  "it is in a loop: put the index of each loop around it in the token, here and where the run is resumed",
	read:  once,
}

// once is the hint for the first read of a second inbox. What the framework says reads as if
// a token could give one value only.
const once = "open the inbox once, before any loop, and read each value from it"

// operations are the methods that reach a name, with the error for a second one of
// the same name. Those with one error share their names.
var operations = map[string]string{
	run + "Step":         step,
	run + "Do":           step,
	run + "Go":           step,
	run + "Sleep":        sleep,
	run + "SleepUntil":   sleep,
	run + "WaitFor":      wait,
	run + "WaitWithin":   wait,
	inbox + "Next":       read,
	inbox + "NextWithin": read,
}

// An operation is a call that reaches a name that is known.
type operation struct {
	reached
	call *ast.CallExpr
}

// A reached is what may be reached once: a name of one kind, which the error tells,
// in the run of a variable.
type reached struct {
	run          *types.Var
	format, name string
}

// Run reports each operation that repeats one before it in the same statements, and
// each in a loop that is certain to run twice. The words are the framework's, but for
// the workflow's name before them.
func Run(pass *analysis.Pass) {
	if !slices.ContainsFunc(pass.Pkg.Imports(), func(pkg *types.Package) bool { return pkg.Path() == workflow }) {
		return
	}
	r := reader{pass.TypesInfo}
	report := func(o operation, fix string) {
		pass.ReportRangef(o.call, "%s", hint.Add(fmt.Sprintf(o.format, o.name), fix))
	}
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.BlockStmt)(nil), (*ast.CaseClause)(nil), (*ast.CommClause)(nil), (*ast.RangeStmt)(nil)}, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.BlockStmt:
			r.sequence(n.List, report)
		case *ast.CaseClause:
			r.sequence(n.Body, report)
		case *ast.CommClause:
			r.sequence(n.Body, report)
		case *ast.RangeStmt:
			r.loop(n, report)
		}
	})
}

type reader struct{ info *types.Info }

// sequence reports each operation of statements that repeats one before it, with
// nothing between the two that may leave the statements.
func (r reader) sequence(statements []ast.Stmt, report func(o operation, fix string)) {
	seen := map[reached]bool{}
	for _, statement := range statements {
		for _, o := range r.operations(statement) {
			if seen[o.reached] {
				fix := ""
				if o.format == read {
					fix = once
				}
				report(o, fix)
			}
			seen[o.reached] = true
		}
		if r.leaves(statement) {
			clear(seen)
		}
	}
}

// loop reports each operation that every pass of a loop reaches, when the loop is
// certain to have a second pass. One that repeats another in the same pass is
// sequence's to report.
func (r reader) loop(loop *ast.RangeStmt, report func(o operation, fix string)) {
	if !r.twice(loop.X) || slices.ContainsFunc(loop.Body.List, r.leaves) {
		return
	}
	var all []operation
	times := map[reached]int{}
	for _, statement := range loop.Body.List {
		for _, o := range r.operations(statement) {
			all = append(all, o)
			times[o.reached]++
		}
	}
	for _, o := range all {
		if times[o.reached] == 1 {
			report(o, loops[o.format])
		}
	}
}

// twice reports whether a range over e has two passes or more, unless one leaves the
// loop: over a constant number, or a literal of a list.
func (r reader) twice(e ast.Expr) bool {
	if value := r.info.Types[e].Value; value != nil && value.Kind() == constant.Int {
		return constant.Compare(value, token.GEQ, constant.MakeInt64(2))
	}
	literal, ok := ast.Unparen(e).(*ast.CompositeLit)
	if !ok || len(literal.Elts) < 2 {
		return false
	}
	_, keyed := r.info.TypeOf(literal).Underlying().(*types.Map)

	return !keyed
}

// operations gives the operations that a statement always runs, in the order of the
// source: those of a statement without a block, or of an if before its block. One in a
// function literal, or beside && or ||, may not run.
func (r reader) operations(statement ast.Stmt) (all []operation) {
	collect := func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.BinaryExpr:
			return n.Op != token.LAND && n.Op != token.LOR
		case *ast.CallExpr:
			if o, ok := r.operation(n); ok {
				all = append(all, o)
			}
		}

		return true
	}
	switch statement := statement.(type) {
	case *ast.ExprStmt, *ast.AssignStmt, *ast.DeclStmt, *ast.ReturnStmt:
		ast.Inspect(statement, collect)
	case *ast.IfStmt:
		if statement.Init != nil {
			ast.Inspect(statement.Init, collect)
		}
		ast.Inspect(statement.Cond, collect)
	}

	return all
}

// leaves reports whether a statement may leave the statements around it, or skip
// some of them, but for an error check: if err != nil { ... }, whose statements run
// only when something else failed.
func (r reader) leaves(statement ast.Stmt) bool {
	found := false
	ast.Inspect(statement, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.IfStmt:
			if n.Else == nil && r.failed(n.Cond) {
				return false
			}
		case *ast.ReturnStmt, *ast.BranchStmt:
			found = true
		case *ast.CallExpr:
			id, ok := ast.Unparen(n.Fun).(*ast.Ident)
			found = found || ok && r.info.Uses[id] == types.Universe.Lookup("panic")
		}

		return !found
	})

	return found
}

// failed reports whether condition is err != nil, for any error.
func (r reader) failed(condition ast.Expr) bool {
	binary, ok := ast.Unparen(condition).(*ast.BinaryExpr)

	return ok && binary.Op == token.NEQ && r.info.Types[binary.Y].IsNil() &&
		types.Identical(r.info.TypeOf(binary.X), types.Universe.Lookup("error").Type())
}

// operation gives the operation of call, when it is one of a run in a variable and
// its name is a constant.
func (r reader) operation(call *ast.CallExpr) (operation, bool) {
	fn := typeutil.StaticCallee(r.info, call)
	if fn == nil {
		return operation{}, false
	}
	format, on := operations[fn.Origin().FullName()], call
	var name string
	var known bool
	switch format {
	case "":
	case sleep:
		name, known = r.named(call)
	case read:
		// Only the first read of an inbox has a number that is known.
		if opened, ok := receiver(call).(*ast.CallExpr); ok && r.calls(opened, run+"Inbox") {
			on = opened
			name, known = r.text(opened.Args[0])
			name += " #1"
		}
	default:
		name, known = r.text(call.Args[0])
	}
	if !known {
		return operation{}, false
	}
	id, ok := receiver(on).(*ast.Ident)
	if !ok {
		return operation{}, false
	}
	v, ok := r.info.Uses[id].(*types.Var)

	return operation{reached{v, format, name}, call}, ok
}

// calls reports whether call calls the function called name.
func (r reader) calls(call *ast.CallExpr, name string) bool {
	fn := typeutil.StaticCallee(r.info, call)

	return fn != nil && fn.Origin().FullName() == name
}

// receiver gives the x of a call x.Method(...) of a method, also with its type
// argument, as in run.Step[string](...).
func receiver(call *ast.CallExpr) ast.Expr {
	fun := ast.Unparen(call.Fun)
	if instance, ok := fun.(*ast.IndexExpr); ok {
		fun = instance.X
	}

	return ast.Unparen(fun.(*ast.SelectorExpr).X)
}

// named gives the name of a sleep, which the last of its options sets. One without a
// name gets a number of its own.
func (r reader) named(call *ast.CallExpr) (string, bool) {
	option, ok := ast.Unparen(call.Args[len(call.Args)-1]).(*ast.CallExpr)
	if !ok || !r.calls(option, workflow+".Named") {
		return "", false
	}
	name, ok := r.text(option.Args[0])

	return name, ok && name != ""
}

// text gives the string that e always is, such as that of
// workflow.Token[string]("approved").
func (r reader) text(e ast.Expr) (string, bool) {
	value := r.info.Types[e].Value
	if value == nil {
		return "", false
	}

	return constant.StringVal(value), true
}

// Package bare reports the operations of a run that a workflow's Handle leaves to a
// goroutine of its own, after which Handle does nothing more with the run. An operation
// suspends the run by marking it and ending its goroutine (workflow/run.go:890-898). A
// Handle that waits for a task of run.Go ends too (:575-577), and so does one that reaches
// another operation (:841-844). One that does neither returns, and the run is completed
// (workflow/advance.go:138-160), so nothing tries the operation again. Line numbers are
// those of go.laravel.com v0.5.0.
package bare

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/edge"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

const (
	workflow = "go.laravel.com/workflow"
	run      = "(*" + workflow + ".Run)."
	start    = run + "Go"
	inbox    = run + "Inbox"
	wait     = "(*" + workflow + ".Task[T]).Wait"

	step = "start the step with run.Go, and wait for it in Handle"
	call = "call it outside the goroutine"
)

// suspending are the operations that may suspend the run, each with what to do instead.
var suspending = map[string]string{
	run + "Step":                        step,
	run + "Do":                          step,
	run + "Sleep":                       call,
	run + "SleepUntil":                  call,
	run + "WaitFor":                     call,
	run + "WaitWithin":                  call,
	"(*" + workflow + ".Inbox[T]).Next": call,
	"(*" + workflow + ".Inbox[T]).NextWithin": call,
	wait: call,
}

// Run reports each such operation in the Handle method of a workflow. Another method may
// be called by a Handle that goes on, and so may a Handle that the package calls itself.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	for c := range in.Root().Preorder((*ast.FuncDecl)(nil)) {
		fd := c.Node().(*ast.FuncDecl)
		if fd.Recv == nil || fd.Name.Name != jobtype.Handle {
			continue
		}
		handle := pass.TypesInfo.Defs[fd.Name].(*types.Func)
		if !jobtype.IsWorkflow(handle.Signature().Recv().Type()) || jobtype.Called(pass, handle) {
			continue
		}
		for _, op := range left(pass.TypesInfo, c, handle.Signature().Params().At(0)) {
			pass.ReportRangef(op.call, "the run can't suspend at this %s, since it runs on a goroutine of its own: %s", op.name, suspending[op.fullName])
		}
	}
}

// An operation is a call that may suspend the run, on a goroutine.
type operation struct {
	call           *ast.CallExpr
	name, fullName string
	// from is where the code begins that may run after the goroutine starts.
	from token.Pos
}

// left gives the operations of a Handle that it leaves to goroutines. It gives none when
// the run, or an inbox or a task of it, is used in any way but to call its method: then
// other code may reach an operation.
func left(info *types.Info, handle inspector.Cursor, run *types.Var) []operation {
	// carriers are the run, its inboxes, and its tasks. A task that is never tried again
	// is false, since a Wait for it suspends nothing.
	carriers := map[types.Object]bool{run: true}
	var operations []operation
	// last is the last use of a carrier on Handle's own goroutine.
	last := token.NoPos
	for c := range handle.Preorder((*ast.Ident)(nil), (*ast.BranchStmt)(nil)) {
		if branch, ok := c.Node().(*ast.BranchStmt); ok {
			if branch.Tok == token.GOTO {
				return nil
			}

			continue
		}
		used := info.Uses[c.Node().(*ast.Ident)]
		again, ok := carriers[used]
		if !ok {
			continue
		}
		made, ok := calledOn(c)
		if !ok {
			return nil
		}
		call := made.Node().(*ast.CallExpr)
		fn := typeutil.Callee(info, call).(*types.Func)
		name := fn.Origin().FullName()
		if name == start || name == inbox {
			v, ok := held(info, made)
			if !ok {
				return nil
			}
			if v != nil {
				carriers[v] = name == inbox || triedAgain(info, call)
			}
		}
		from, ok := goroutine(info, made)
		switch {
		case !ok:
			return nil
		case from == token.NoPos:
			last = call.Pos()
		case suspending[name] == step && !triedAgain(info, call), name == wait && !again:
			// It ends without suspending the run.
		case suspending[name] != "":
			operations = append(operations, operation{call, fn.Name(), name, from})
		}
	}

	return slices.DeleteFunc(operations, func(op operation) bool { return last > op.from })
}

// calledOn gives the call of a method on the identifier at c, if it is there for one.
func calledOn(c inspector.Cursor) (inspector.Cursor, bool) {
	c = c.UnparenEnclosing()
	if c.ParentEdgeKind() != edge.SelectorExpr_X {
		return c, false
	}
	c = c.Parent().UnparenEnclosing()
	if c.ParentEdgeKind() == edge.IndexExpr_X {
		// The type argument of a generic method.
		c = c.Parent().UnparenEnclosing()
	}

	return c.Parent(), c.ParentEdgeKind() == edge.CallExpr_Fun
}

// held gives the new variable that holds what the call at c returns. The call may be a
// statement of its own, which drops it, and gives nil.
func held(info *types.Info, c inspector.Cursor) (types.Object, bool) {
	switch parent := c.Parent().Node().(type) {
	case *ast.ExprStmt:
		return nil, true
	case *ast.AssignStmt:
		id, _ := parent.Lhs[0].(*ast.Ident)

		return info.Defs[id], info.Defs[id] != nil && len(parent.Lhs) == 1
	}

	return nil, false
}

// triedAgain reports whether a step of call, one of Step, Do, and Go, is tried again when
// it fails: it has the framework's three tries (workflow/run.go:187-193), since each of
// its options is known to be another one.
func triedAgain(info *types.Info, call *ast.CallExpr) bool {
	if len(call.Args) < 2 {
		// One call gives all the arguments.
		return false
	}

	return !slices.ContainsFunc(call.Args[2:], func(option ast.Expr) bool {
		made, ok := ast.Unparen(option).(*ast.CallExpr)
		if !ok {
			return true
		}
		fn := typeutil.StaticCallee(info, made)

		return fn == nil || fn.FullName() != workflow+".Backoff" && fn.FullName() != workflow+".Timeout"
	})
}

// goroutine tells where the call at c runs. On a goroutine that Handle starts, it gives
// the place from which code may run after that start: the start, or the first of the
// loops around it. On Handle's own, it gives NoPos. It is false for a call that is
// deferred, or in a function literal that anything may call.
func goroutine(info *types.Info, c inspector.Cursor) (token.Pos, bool) {
	from := token.NoPos
	if c.ParentEdgeKind() == edge.GoStmt_Call {
		from = c.Node().Pos()
	}
	for ; c.ParentEdgeKind() != edge.FuncDecl_Body; c = c.Parent() {
		switch n := c.Node().(type) {
		case *ast.FuncLit:
			if !started(info, c) {
				return token.NoPos, false
			}
			from = n.Pos()
		case *ast.DeferStmt:
			return token.NoPos, false
		case *ast.ForStmt, *ast.RangeStmt:
			if from != token.NoPos {
				from = n.Pos()
			}
		}
	}

	return from, true
}

// started reports whether the function literal at c runs on a goroutine of its own: a go
// statement calls it, or (*sync.WaitGroup).Go is given it.
func started(info *types.Info, c inspector.Cursor) bool {
	c = c.UnparenEnclosing()
	switch c.ParentEdgeKind() {
	case edge.CallExpr_Fun:
		return c.Parent().ParentEdgeKind() == edge.GoStmt_Call
	case edge.CallExpr_Args:
		fn := typeutil.StaticCallee(info, c.Parent().Node().(*ast.CallExpr))

		return fn != nil && fn.FullName() == "(*sync.WaitGroup).Go"
	}

	return false
}

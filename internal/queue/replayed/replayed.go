// Package replayed reports the mail and the texts that a workflow's Handle sends outside a
// step and before a run.Sleep. Each advance of a run calls Handle from the top, and only the
// operations of the run are remembered (workflow/run.go:42-52), so the advance that goes on
// after the sleep sends them again. Line numbers are those of go.laravel.com v0.5.0.
//
// A send with nothing to send returns an error (mail/mail.go:524, mail/queue.go:102, sms/message.go:54), so one
// whose error Handle returns either sends again or fails the run. No other work is certain
// to be done twice: a step may have changed what a query finds, and an email from
// mail.Render keeps its ID, by which a provider knows it.
package replayed

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

// sends are the functions that send, each with the name that a report gives it.
var sends = map[string]string{
	"go.laravel.com/mail.Send":           "mail.Send",
	"go.laravel.com/mail.Queue":          "mail.Queue",
	"(*go.laravel.com/sms.Texter).Send":  "sms.Texter.Send",
	"(*go.laravel.com/sms.Texter).Queue": "sms.Texter.Queue",
}

// Run reports each such call in the Handle method of a workflow. A Handle that the
// package calls itself may be another's step. One that names its result may change its
// error in a deferred function.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	for c := range in.Root().Preorder((*ast.FuncDecl)(nil)) {
		fd := c.Node().(*ast.FuncDecl)
		if fd.Recv == nil || fd.Name.Name != jobtype.Handle || fd.Body == nil {
			continue
		}
		handle := pass.TypesInfo.Defs[fd.Name].(*types.Func)
		if !jobtype.IsWorkflow(handle.Signature().Recv().Type()) || jobtype.Called(pass, handle) || jumps(fd.Body) || handle.Signature().Results().At(0).Name() != "" {
			continue
		}
		h := handler{info: pass.TypesInfo, run: handle.Signature().Params().At(0), given: map[types.Object]bool{}}
		h.walk(pass, fd.Body.List)
	}
}

// A handler is the Handle method of a workflow.
type handler struct {
	info *types.Info
	// run is its parameter.
	run *types.Var
	// given are the variables that hold what an operation of the run gave, or what
	// is made of it, and run itself once it is changed.
	given map[types.Object]bool
}

// walk reads the statements of a Handle in order, up to the first that may end it for
// another cause than an error.
func (h *handler) walk(pass *analysis.Pass, statements []ast.Stmt) {
	var pending []*ast.CallExpr
	for i, statement := range statements {
		h.follow(statement)
		if call := direct(statement); call != nil {
			switch {
			case h.sleeps(call):
				for _, send := range pending {
					pass.ReportRangef(send, "%s runs again when the run goes on after run.Sleep, since each advance calls Handle from the top and only a step is remembered: call it in a step of run.Do, with the context of the step", h.sent(send))
				}
				pending = nil
			case h.sent(call) != "" && h.returned(statements[i:]):
				pending = append(pending, call)
			}
		}
		if !h.goesOn(statement) {
			return
		}
	}
}

// follow adds the variables that statement gives what an operation of the run gave. What a
// step sets is there in one advance only, and run.ID may be a key that keeps a transport
// from sending twice.
func (h *handler) follow(statement ast.Stmt) {
	operates := h.uses(statement)
	ast.Inspect(statement, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for _, to := range n.Lhs {
				h.set(to, operates)
			}
		case *ast.ValueSpec:
			for _, name := range n.Names {
				h.set(name, operates)
			}
		case *ast.RangeStmt:
			h.set(n.Key, operates)
			h.set(n.Value, operates)
		case *ast.UnaryExpr:
			h.set(n.X, operates && n.Op == token.AND)
		}

		return true
	})
}

// set notes that the variable of e, or a part of it, has a value, which is of the run when
// operates.
func (h *handler) set(e ast.Expr, operates bool) {
	for {
		switch x := ast.Unparen(e).(type) {
		case *ast.SelectorExpr:
			e = x.X
		case *ast.IndexExpr:
			e = x.X
		case *ast.StarExpr:
			e = x.X
		case *ast.Ident:
			if object := h.info.ObjectOf(x); object != nil && (operates || object == h.run) {
				h.given[object] = true
			}

			return
		default:
			return
		}
	}
}

// uses reports whether n selects an operation of the run, or has what one gave.
func (h *handler) uses(n ast.Node) bool {
	return slices.ContainsFunc(slices.Collect(ast.Preorder(n)), func(n ast.Node) bool {
		if selector, ok := n.(*ast.SelectorExpr); ok {
			return h.is(selector.X)
		}
		id, ok := n.(*ast.Ident)

		return ok && h.given[h.info.Uses[id]]
	})
}

// has reports whether e has the run, or what an operation of it gave.
func (h *handler) has(e ast.Expr) bool {
	return slices.ContainsFunc(slices.Collect(ast.Preorder(e)), func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)

		return ok && (h.given[h.info.Uses[id]] || h.info.Uses[id] == h.run)
	})
}

// is reports whether e is the run as Handle got it.
func (h *handler) is(e ast.Expr) bool {
	id, ok := ast.Unparen(e).(*ast.Ident)

	return ok && h.info.Uses[id] == h.run && !h.given[h.run]
}

// direct is the call that a statement always makes first: the call that it is, that it
// assigns, or that begins an if.
func direct(statement ast.Stmt) *ast.CallExpr {
	var x ast.Expr
	switch s := statement.(type) {
	case *ast.ExprStmt:
		x = s.X
	case *ast.ReturnStmt:
		if len(s.Results) == 1 {
			x = s.Results[0]
		}
	case *ast.AssignStmt:
		if len(s.Rhs) == 1 {
			x = s.Rhs[0]
		}
	case *ast.IfStmt:
		if s.Init != nil {
			return direct(s.Init)
		}
	}
	call, _ := ast.Unparen(x).(*ast.CallExpr)

	return call
}

// sent is the name of the function that call sends with, or "". One with another context
// than the run may be undone with a transaction, and one that is given something of the run
// may be one that a transport doesn't send twice.
func (h *handler) sent(call *ast.CallExpr) string {
	fn := typeutil.StaticCallee(h.info, call)
	if fn == nil || len(call.Args) != 2 || !h.is(call.Args[0]) || h.has(call.Fun) || h.has(call.Args[1]) {
		return ""
	}

	return sends[fn.FullName()]
}

// sleeps reports whether call is a run.Sleep of a positive time, which suspends each run
// that reaches it first.
func (h *handler) sleeps(call *ast.CallExpr) bool {
	fn := typeutil.StaticCallee(h.info, call)
	selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if fn == nil || !ok || fn.FullName() != "(*go.laravel.com/workflow.Run).Sleep" || !h.is(selector.X) {
		return false
	}
	value := h.info.Types[call.Args[0]].Value

	return value != nil && constant.Sign(value) > 0
}

// returned reports whether the error of the call that the first of statements makes is
// returned: by the if that it begins, or by the next statement.
func (h *handler) returned(statements []ast.Stmt) bool {
	assign, ok := statements[0].(*ast.AssignStmt)
	check, begins := statements[0].(*ast.IfStmt)
	switch {
	case begins:
		assign, ok = check.Init.(*ast.AssignStmt)
	case len(statements) > 1:
		check, begins = statements[1].(*ast.IfStmt)
		begins = begins && check.Init == nil
	}
	if !ok || !begins || len(check.Body.List) == 0 {
		return false
	}
	_, last := check.Body.List[len(check.Body.List)-1].(*ast.ReturnStmt)
	to, _ := assign.Lhs[0].(*ast.Ident)
	err := h.failure(check)

	return last && to != nil && err != nil && h.info.ObjectOf(to) == err
}

// goesOn reports whether a run that reaches statement goes on to the next, or returns an
// error that it got.
func (h *handler) goesOn(statement ast.Stmt) bool {
	if s, ok := statement.(*ast.IfStmt); ok && h.failure(s) != nil {
		return true
	}
	returns := false
	ast.Inspect(statement, func(n ast.Node) bool {
		if _, ok := n.(*ast.ReturnStmt); ok {
			returns = true
		}
		_, literal := n.(*ast.FuncLit)

		return !literal
	})

	return !returns
}

// failure is the err of s, an if err != nil, when each return in it gives err as it is, or
// what fmt.Errorf makes, and nil for any other if. Another return may end the run without
// an error, as one for no row left does.
func (h *handler) failure(s *ast.IfStmt) types.Object {
	b, ok := ast.Unparen(s.Cond).(*ast.BinaryExpr)
	if !ok || s.Else != nil || b.Op != token.NEQ || !h.info.Types[b.Y].IsNil() || !types.Identical(h.info.TypeOf(b.X), types.Universe.Lookup("error").Type()) {
		return nil
	}
	id, ok := ast.Unparen(b.X).(*ast.Ident)
	if !ok {
		return nil
	}
	err := h.info.Uses[id]
	is := func(e ast.Expr) bool {
		id, ok := ast.Unparen(e).(*ast.Ident)

		return ok && h.info.Uses[id] == err
	}
	if slices.ContainsFunc(slices.Collect(ast.Preorder(s.Body)), func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			return slices.ContainsFunc(n.Lhs, is)
		case *ast.UnaryExpr:
			return n.Op == token.AND && is(n.X)
		case *ast.ReturnStmt:
			if len(n.Results) == 0 {
				return true
			}
			if made, ok := ast.Unparen(n.Results[0]).(*ast.CallExpr); ok {
				fn := typeutil.StaticCallee(h.info, made)

				return fn == nil || fn.FullName() != "fmt.Errorf"
			}

			return !is(n.Results[0])
		}

		return false
	}) {
		return nil
	}

	return err
}

// jumps reports whether body has a goto, so that its statements don't run in order.
func jumps(body *ast.BlockStmt) bool {
	return slices.ContainsFunc(slices.Collect(ast.Preorder(body)), func(n ast.Node) bool {
		b, ok := n.(*ast.BranchStmt)

		return ok && b.Tok == token.GOTO
	})
}

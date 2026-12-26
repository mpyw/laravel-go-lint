// Package replayed reports the mail and the texts that a workflow's Handle sends outside a
// step and before a run.Sleep. Each advance of a run calls Handle from the top, and only the
// operations of the run are remembered (workflow/run.go:42-52), so the advance that goes on
// after the sleep sends them again. Line numbers are those of go.laravel.com v0.5.0.
//
// A send with nothing to send returns an error (mail/mail.go:524, mail/queue.go:102,
// sms/message.go:54), so one whose error Handle returns either sends again or fails the
// run. No other work is certain to be done twice: a step may have changed what a query
// finds, and an email from mail.Render keeps its ID, by which a provider knows it.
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
		h := handler{info: pass.TypesInfo, run: handle.Signature().Params().At(0)}
		if h.keeps(fd.Body) {
			h.walk(pass, fd.Body.List)
		}
	}
}

// A handler is the Handle method of a workflow.
type handler struct {
	info *types.Info
	// run is its parameter.
	run *types.Var
	// operated reports that the walk has come past an operation of the run.
	operated bool
}

// walk reads the statements of a Handle in order, up to the first that may end it for
// another cause than an error.
func (h *handler) walk(pass *analysis.Pass, statements []ast.Stmt) {
	pending := map[*ast.CallExpr]string{}
	for i, statement := range statements {
		if call := direct(statement); call != nil {
			switch {
			case h.sleeps(call):
				for send, name := range pending {
					pass.ReportRangef(send, "%s runs again when the run goes on after run.Sleep, since each advance calls Handle from the top and only a step is remembered: call it in a step of run.Do, with the context of the step", name)
				}
				clear(pending)
			case h.sent(call) != "" && h.returned(statements[i:]):
				pending[call] = h.sent(call)
			}
		}
		if !h.goesOn(statement) {
			return
		}
		h.operated = h.operated || h.operates(statement)
	}
}

// keeps reports whether body only calls the methods of the run and gives it to functions
// that take an interface, such as a context. Any other code may give the run the context of
// a transaction, or use it under another name.
func (h *handler) keeps(body *ast.BlockStmt) bool {
	fine := map[ast.Expr]bool{}

	return !slices.ContainsFunc(slices.Collect(ast.Preorder(body)), func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			_, method := h.info.Uses[n.Sel].(*types.Func)
			fine[ast.Unparen(n.X)] = method
		case *ast.CallExpr:
			signature, ok := h.info.TypeOf(n.Fun).Underlying().(*types.Signature)
			for i, arg := range n.Args {
				if ok && i < signature.Params().Len() && types.IsInterface(signature.Params().At(i).Type()) {
					fine[ast.Unparen(arg)] = true
				}
			}
		case *ast.Ident:
			return h.is(n) && !fine[n]
		}

		return false
	})
}

// operates reports whether n has a method of the run.
func (h *handler) operates(n ast.Node) bool {
	return slices.ContainsFunc(slices.Collect(ast.Preorder(n)), func(n ast.Node) bool {
		selector, ok := n.(*ast.SelectorExpr)

		return ok && h.is(selector.X)
	})
}

// tied reports whether e has the run, or a variable that may hold what an operation of the
// run gave, such as its ID. A transport may know a message by that, and not send it twice.
func (h *handler) tied(e ast.Expr) bool {
	return slices.ContainsFunc(slices.Collect(ast.Preorder(e)), func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok {
			return false
		}
		variable, ok := h.info.Uses[id].(*types.Var)

		return ok && (h.operated || variable == h.run)
	})
}

// is reports whether e is the run.
func (h *handler) is(e ast.Expr) bool {
	id, ok := ast.Unparen(e).(*ast.Ident)

	return ok && h.info.Uses[id] == h.run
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
	if fn == nil || len(call.Args) != 2 || !h.is(call.Args[0]) || h.tied(call.Fun) || h.tied(call.Args[1]) {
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

// Package committed reports a failed response that rolls no transaction back: the function
// given to db.Transaction answers a failed write with web.Fail, and returns a nil error.
//
// A transaction rolls back for an error or a panic of its function alone
// (db/tx.go:81-96). A failed response is neither, so the transaction is committed. SQLite
// and MySQL keep what an earlier write wrote. PostgreSQL refuses the commit after a failed
// statement, so the call gives that error in place of the response, unless
// db.Config.StatementSavepoints keeps the transaction usable: then it keeps the
// write too. Line numbers are those of go.laravel.com v0.7.0.
package committed

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

const words = "the transaction isn't rolled back here, since its function returns a nil error: return %s, and call web.Fail outside the transaction"

// transactions are the functions that run the function that is their last argument in a
// transaction.
var transactions = map[string]bool{
	"go.laravel.com/db.Transaction":                  true,
	"go.laravel.com/db.TransactionValue":             true,
	"go.laravel.com/db.TransactionWithAttempts":      true,
	"go.laravel.com/db.TransactionValueWithAttempts": true,
}

// writes are the functions and methods that write to the database with the context that is
// their first argument.
var writes = map[string]bool{
	"go.laravel.com/model.Create": true, "go.laravel.com/model.CreateMany": true,
	"go.laravel.com/model.CreateRelated": true, "go.laravel.com/model.CreateManyRelated": true,
	"go.laravel.com/model.Save": true, "go.laravel.com/model.Update": true,
	"go.laravel.com/model.Increment": true, "go.laravel.com/model.Decrement": true,
	"go.laravel.com/model.Delete": true, "go.laravel.com/model.Upsert": true,
	"go.laravel.com/model.UpdateJoinRow": true,

	"(*go.laravel.com/model.Builder[T]).Update": true, "(*go.laravel.com/model.Builder[T]).Delete": true,
	"(*go.laravel.com/model.Builder[T]).UpdateFrom": true,
	"(*go.laravel.com/model.Builder[T]).Increment":  true, "(*go.laravel.com/model.Builder[T]).Decrement": true,

	"(*go.laravel.com/db.Query).Insert": true, "(*go.laravel.com/db.Query).InsertOrIgnore": true,
	"(*go.laravel.com/db.Query).InsertGetID": true, "(*go.laravel.com/db.Query).Upsert": true,
	"(*go.laravel.com/db.Query).Update": true, "(*go.laravel.com/db.Query).Delete": true,
	"(*go.laravel.com/db.Query).UpdateFrom": true,
}

// starts are the functions that a chain of a query starts with, on the connection of the
// context that a method is given.
var starts = map[string]bool{"go.laravel.com/db.Table": true, "go.laravel.com/model.Query": true}

// Run reports each such response. It is silent unless all is certain: an earlier statement
// of the function wrote with its context, and the response stands for the failure of a
// later write with it, so that the transaction holds a half of the work. A failure of
// anything else may be what the function records, as a count of attempts is. The
// transaction starts with a request, since any other context may be that of a transaction
// around it, which may roll back. A test says nothing of what a transaction is for.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		fn := typeutil.StaticCallee(pass.TypesInfo, call)
		if fn == nil || !transactions[fn.Origin().FullName()] || dispatch.InTest(pass, call.Pos()) || !isRequest(pass.TypesInfo.TypeOf(call.Args[0])) {
			return
		}
		literal, ok := ast.Unparen(call.Args[len(call.Args)-1]).(*ast.FuncLit)
		if !ok {
			return
		}
		tx := transaction{pass.TypesInfo, literal, contextOf(pass.TypesInfo, literal)}
		if tx.ctx == nil || tx.assigns(tx.ctx) {
			return
		}
		for i, stmt := range literal.Body.List {
			branch, ok := stmt.(*ast.IfStmt)
			if !ok {
				continue
			}
			// The statements before the write that the branch checks.
			earlier, before := literal.Body.List[:i], ast.Stmt(nil)
			if branch.Init == nil && i > 0 {
				earlier, before = literal.Body.List[:i-1], literal.Body.List[i-1]
			}
			if !slices.ContainsFunc(earlier, tx.writes) {
				continue
			}
			if response := tx.commits(branch, before); response != nil {
				failure := types.ExprString(response.Args[0])
				if strings.Contains(failure, "…") {
					failure = "the error"
				}
				pass.ReportRangef(response, words, failure)
			}
		}
	})
}

// isRequest reports whether t is a *web.Request.
func isRequest(t types.Type) bool {
	return typename.Is(t, "*go.laravel.com/web.Request")
}

// A transaction is a function literal that runs in one, and its context.
type transaction struct {
	info    *types.Info
	literal *ast.FuncLit
	ctx     types.Object
}

// contextOf is the parameter of the literal, or nil when it has no name.
func contextOf(info *types.Info, literal *ast.FuncLit) types.Object {
	params := literal.Type.Params.List
	if len(params[0].Names) != 1 {
		return nil
	}

	return info.Defs[params[0].Names[0]]
}

// assigns reports whether the literal assigns obj, or takes its address.
func (t transaction) assigns(obj types.Object) bool {
	found := false
	ast.Inspect(t.literal.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for _, left := range n.Lhs {
				found = found || t.is(left, obj)
			}
		case *ast.UnaryExpr:
			found = found || n.Op == token.AND && t.is(n.X, obj)
		}

		return true
	})

	return found
}

// is reports whether e is the variable obj.
func (t transaction) is(e ast.Expr, obj types.Object) bool {
	ident, ok := ast.Unparen(e).(*ast.Ident)

	return ok && obj != nil && t.info.Uses[ident] == obj
}

// write is e when it is a call that writes with the context of the transaction.
func (t transaction) write(e ast.Expr) bool {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return false
	}
	fn := typeutil.StaticCallee(t.info, call)
	if fn == nil || !writes[fn.Origin().FullName()] || len(call.Args) == 0 || !t.is(call.Args[0], t.ctx) {
		return false
	}

	return fn.Signature().Recv() == nil || t.chained(call.Fun)
}

// chained reports whether the receiver of the method that e names is built from one of
// starts, with no On, which gives it a connection that the transaction isn't on.
func (t transaction) chained(e ast.Expr) bool {
	for {
		selector, ok := ast.Unparen(e).(*ast.SelectorExpr)
		if !ok {
			return false
		}
		call, ok := ast.Unparen(selector.X).(*ast.CallExpr)
		if !ok {
			return false
		}
		fn := typeutil.StaticCallee(t.info, call)
		switch {
		case fn == nil || fn.Name() == "On":
			return false
		case starts[fn.Origin().FullName()]:
			return true
		}
		e = call.Fun
	}
}

// writes reports whether stmt writes each time that it runs: it is the call, assigns what
// it gives, or is an if that starts with that.
func (t transaction) writes(stmt ast.Stmt) bool {
	switch stmt := stmt.(type) {
	case *ast.ExprStmt:
		return t.write(stmt.X)
	case *ast.AssignStmt:
		return len(stmt.Rhs) == 1 && t.write(stmt.Rhs[0])
	case *ast.IfStmt:
		return stmt.Init != nil && t.writes(stmt.Init)
	}

	return false
}

// commits is the web.Fail of branch, when branch is if err != nil for the error of a write,
// and does nothing but answer it with a nil error.
func (t transaction) commits(branch *ast.IfStmt, before ast.Stmt) *ast.CallExpr {
	condition, ok := ast.Unparen(branch.Cond).(*ast.BinaryExpr)
	if !ok || condition.Op != token.NEQ || !t.info.Types[condition.Y].IsNil() || branch.Else != nil {
		return nil
	}
	ident, ok := ast.Unparen(condition.X).(*ast.Ident)
	if !ok {
		return nil
	}
	err := t.info.Uses[ident]
	from := branch.Init
	if from == nil {
		from = before
	}
	assignment, ok := from.(*ast.AssignStmt)
	if !ok || len(assignment.Rhs) != 1 || !t.write(assignment.Rhs[0]) {
		return nil
	}
	last, ok := ast.Unparen(assignment.Lhs[len(assignment.Lhs)-1]).(*ast.Ident)
	if !ok || t.info.ObjectOf(last) != err {
		return nil
	}

	return t.answer(branch.Body.List, err)
}

// answer is the web.Fail of err in body, when body is return web.Fail(err), nil, or res =
// web.Fail(err) of a variable outside the literal and then return nil.
func (t transaction) answer(body []ast.Stmt, err types.Object) *ast.CallExpr {
	if len(body) == 0 || len(body) > 2 {
		return nil
	}
	last, ok := body[len(body)-1].(*ast.ReturnStmt)
	if !ok || len(last.Results) == 0 || !t.info.Types[last.Results[len(last.Results)-1]].IsNil() {
		return nil
	}
	var response ast.Expr
	switch {
	case len(body) == 1 && len(last.Results) == 2:
		response = last.Results[0]
	case len(body) == 2 && len(last.Results) == 1:
		assignment, ok := body[0].(*ast.AssignStmt)
		if !ok || assignment.Tok != token.ASSIGN || len(assignment.Lhs) != 1 || len(assignment.Rhs) != 1 || !t.outside(assignment.Lhs[0]) {
			return nil
		}
		response = assignment.Rhs[0]
	default:
		return nil
	}

	return t.failure(response, err)
}

// outside reports whether e is a variable that is declared outside the literal.
func (t transaction) outside(e ast.Expr) bool {
	ident, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return false
	}
	obj, ok := t.info.Uses[ident].(*types.Var)

	return ok && (obj.Pos() < t.literal.Pos() || obj.Pos() >= t.literal.End())
}

// failure is e when it is web.Fail of a value that reads err.
func (t transaction) failure(e ast.Expr, err types.Object) *ast.CallExpr {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return nil
	}
	fn := typeutil.StaticCallee(t.info, call)
	if fn == nil || fn.FullName() != "go.laravel.com/web.Fail" {
		return nil
	}
	reads := false
	ast.Inspect(call.Args[0], func(n ast.Node) bool {
		ident, ok := n.(*ast.Ident)
		reads = reads || ok && t.info.Uses[ident] == err

		return true
	})
	if !reads {
		return nil
	}

	return call
}

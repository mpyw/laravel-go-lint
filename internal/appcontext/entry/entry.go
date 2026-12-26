// Package entry reports the calls of go.laravel.com's functions that are given a
// context without the application that they need.
package entry

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/app/ended"
	"github.com/mpyw/laravel-go-lint/internal/appcontext/receiver"
	"github.com/mpyw/laravel-go-lint/internal/appcontext/root"
	"github.com/mpyw/laravel-go-lint/internal/appcontext/startup"
	"github.com/mpyw/laravel-go-lint/internal/appcontext/table"
	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/typename"
	"github.com/mpyw/laravel-go-lint/internal/variable"
)

// seeding is what CallSeeder's panic says after its name.
const seeding = " needs a seeding run's context: call it from a seeder, with the ctx that its Run received"

// Run reports each context that has no application and is given to a function
// that panics on one.
func Run(pass *analysis.Pass) {
	roots := root.New(pass)
	receivers := receiver.New(pass, roots)
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	for cur := range in.Root().Preorder((*ast.CallExpr)(nil)) {
		call := cur.Node().(*ast.CallExpr)
		var name, why string
		ok := false
		words := table.Words
		if fn := typeutil.StaticCallee(pass.TypesInfo, call); fn != nil {
			if name, ok = table.Needs[fn.FullName()]; ok && name[strings.LastIndex(name, ".")+1:] != fn.Name() {
				why = "the call here is " + ended.Name(fn)
			}
			// CallSeeder reads the seeding run of its context, not the application
			// (seed.go:208).
			if fn.FullName() == "go.laravel.com.CallSeeder" {
				name, ok, words = "laravel.CallSeeder", true, seeding
			}
		}
		if !ok {
			if name, why, ok = receivers.Needs(call); !ok {
				continue
			}
		}
		// The type of a method expression has the receiver as a parameter, as
		// the call has it as an argument. One call may give all the arguments.
		params := pass.TypesInfo.TypeOf(call.Fun).Underlying().(*types.Signature).Params()
		for i, arg := range call.Args {
			if i >= params.Len() || !typename.Is(params.At(i).Type(), "context.Context") {
				continue
			}
			start, holder := roots.Bare(arg)
			if start == nil {
				if startup.Empty(pass, cur, arg) {
					pass.ReportRangef(arg, "%s", hint.Add(name+words, why, startup.Hint))
				}

				continue
			}
			hints := []string{why}
			if words == seeding {
				// The words say what to pass.
				hints = nil
			} else if own := joined(pass, cur, name, arg); own != "" {
				hints = append(hints, own)
			} else if inMain(pass, cur) {
				hints = append(hints, "in main, pass app.Context(ctx), with the app of laravel.New")
			} else {
				if holder != "" {
					hints = append(hints, holder+" starts from "+types.ExprString(start))
				}
				if roots.OfTest(start) {
					hints = append(hints, "client is what laraveltest.New returns")
				}
			}
			pass.ReportRangef(arg, "%s", hint.Add(name+words, hints...))
		}
	}
}

// inMain reports whether call is right in the main function of a command, which gets no
// context from Laravel. A function literal there may be a handler, which gets one.
func inMain(pass *analysis.Pass, call inspector.Cursor) bool {
	for at := range call.Enclosing((*ast.FuncDecl)(nil), (*ast.FuncLit)(nil)) {
		decl, ok := at.Node().(*ast.FuncDecl)

		return ok && decl.Recv == nil && decl.Name.Name == "main" && pass.Pkg.Name() == "main"
	}

	return false
}

// joined is the hint for arg, a context given to the function or the query of the db
// package that a panic calls name, right in the function of a db.Transaction: that
// function's own context, or "" when arg can't name it. The request, which the panic
// tells to pass, has the application, but not the transaction.
func joined(pass *analysis.Pass, call inspector.Cursor, name string, arg ast.Expr) string {
	if name != table.Query && !strings.HasPrefix(name, "db.") {
		return ""
	}
	at := call
	for at.Node() != nil {
		if _, ok := at.Node().(*ast.FuncLit); ok {
			break
		}
		// The transaction may end before a goroutine's query.
		if _, ok := at.Node().(*ast.GoStmt); ok {
			return ""
		}
		at = at.Parent()
	}
	work, ok := at.Node().(*ast.FuncLit)
	if !ok {
		return ""
	}
	opener, ok := at.Parent().Node().(*ast.CallExpr)
	if !ok {
		return ""
	}
	fn := typeutil.StaticCallee(pass.TypesInfo, opener)
	if fn == nil || !strings.HasPrefix(fn.FullName(), "go.laravel.com/db.Transaction") {
		return ""
	}
	own := work.Type.Params.List[0].Names
	if len(own) == 0 || !variable.Names(pass, work.Body, own[0], arg.Pos()) {
		return ""
	}

	return "pass " + own[0].Name + ", the context of the transaction"
}

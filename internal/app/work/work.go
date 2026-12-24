// Package work reports background work that uses the request that started it, in
// place of the context that the work is given. Line numbers are those of
// go.laravel.com v0.5.0.
//
// The kernel cancels a request's context as soon as its handler has answered
// (web/kernel.go:173), and net/http does too. The work's own context keeps the
// values of the request's, but not its end (web/background.go:77, background.go:140).
// So a query of the work with the request runs when it wins the race with the
// response, and fails when it doesn't. The visitor has the response by then.
package work

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/app/ended"
	"github.com/mpyw/laravel-go-lint/internal/validation/entry"
)

// A taker is a function that runs work after the response: the place of the work
// in its arguments, and whether it is a function of the cache. That one runs the
// work at once when the cache has no value.
type taker struct {
	place int
	cache bool
}

// takers are the functions that run work after the response. db.AfterCommit and
// laravel.OnFinish run it before that, while the request is live.
var takers = map[string]taker{
	"go.laravel.com.Background":                {1, false},
	"(*go.laravel.com/web.Request).Background": {0, false},
	"go.laravel.com/cache.Flexible":            {4, true},
	"(*go.laravel.com/cache.Cache).Flexible":   {4, true},
}

// Run reports each use of the request in background work that is a function
// literal.
func Run(pass *analysis.Pass) {
	functions := pass.ResultOf[ended.Analyzer].(*ended.Functions)
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.WithStack([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		if !push {
			return true
		}
		work, cached := given(pass.TypesInfo, n.(*ast.CallExpr))
		if work == nil {
			return true
		}
		// Work that starts a variable of the package is in no function.
		body, transaction := around(functions, pass.TypesInfo, stack)
		if body == nil {
			return true
		}
		c := check{pass, functions, body, token.NoPos, work.Pos()}
		if cached {
			c.from = transaction
		}
		c.run(work, contextOf(pass.TypesInfo, work.Type))

		return true
	})
}

// given returns the function literal that call gives to run after the response,
// or nil, and whether it gives it to the cache.
func given(info *types.Info, call *ast.CallExpr) (work *ast.FuncLit, cached bool) {
	fn := typeutil.StaticCallee(info, call)
	if fn == nil {
		return nil, false
	}
	taker, ok := takers[fn.Origin().FullName()]
	args := entry.Args(info, call)
	// One call may give all the arguments.
	if !ok || taker.place >= len(args) {
		return nil, false
	}
	work, _ = ast.Unparen(args[taker.place]).(*ast.FuncLit)

	return work, taker.cache
}

// around returns the body of the outermost function of stack, and the place of the
// innermost function that runs in a transaction opened with a request. That place
// is token.NoPos when there is none, or when the function starts background work,
// which is outside the transaction.
func around(functions *ended.Functions, info *types.Info, stack []ast.Node) (body *ast.BlockStmt, transaction token.Pos) {
	for i, n := range stack {
		switch n := n.(type) {
		case *ast.FuncDecl:
			body = n.Body
		case *ast.FuncLit:
			if body == nil {
				body = n.Body
			}
			call, ok := stack[i-1].(*ast.CallExpr)
			if !ok {
				continue
			}
			if work, cached := given(info, call); work == n && !cached {
				transaction = token.NoPos
			}
			if opensWithRequest(functions, info, body, call) {
				transaction = n.Pos()
			}
		}
	}

	return body, transaction
}

// opensWithRequest reports whether call is one of db.Transaction, or a function
// like it, whose context is a request.
func opensWithRequest(functions *ended.Functions, info *types.Info, body *ast.BlockStmt, call *ast.CallExpr) bool {
	fn := typeutil.StaticCallee(info, call)
	if fn == nil || !strings.HasPrefix(fn.FullName(), "go.laravel.com/db.Transaction") {
		return false
	}
	r := functions.Source(body, call.Args[0])

	return r != nil && ended.Is(r.Type(), ended.Request)
}

// contextOf returns the parameter of a function that is its context, or nil.
func contextOf(info *types.Info, typ *ast.FuncType) *ast.Field {
	for _, field := range typ.Params.List {
		if ended.Is(info.TypeOf(field.Type), ended.Context) {
			return field
		}
	}

	return nil
}

// A check reads one work. Body is that of the outermost function around it. Only
// a request that is declared after from, and before the work, is reported. From is
// token.NoPos, but for a function given to the cache in a transaction that a
// request opens: dbtransaction reports the request there.
type check struct {
	pass      *analysis.Pass
	functions *ended.Functions
	body      *ast.BlockStmt
	from, to  token.Pos
}

// run reports each call in fn that fails once the request has ended. Own is the
// context that the call can use: that of the innermost function that has one, such
// as the function that db.Transaction runs.
func (c check) run(fn *ast.FuncLit, own *ast.Field) {
	info := c.pass.TypesInfo
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			if inner := contextOf(info, n.Type); inner != nil {
				c.run(n, inner)
				return false
			}
		case *ast.CallExpr:
			// Run reads work that is started here.
			if work, _ := given(info, n); work != nil {
				return false
			}
			for _, given := range c.functions.Given(n) {
				r := c.functions.Source(c.body, given.Arg)
				if r == nil || !ended.Is(r.Type(), ended.Request) || r.Pos() < c.from || r.Pos() > c.to {
					continue
				}
				c.pass.ReportRangef(given.Arg, "%s is canceled once the response is sent, and this work may still run then, so %s fails: use %s instead",
					types.ExprString(given.Arg), called(given), live(own, given))
				// dbtransaction reports the request again in a transaction that is
				// opened with it.
				return false
			}
		}

		return true
	})
}

// called names the call that fails, and the function of the application that
// makes it, if any.
func called(given ended.Given) string {
	if name := ended.Name(given.To); name != given.Call {
		return given.Call + " in " + name
	}

	return given.Call
}

// live writes what a call can be given in place of the request.
func live(own *ast.Field, given ended.Given) string {
	switch {
	case len(own.Names) == 0 || own.Names[0].Name == "_":
		return "the context that the function is given"
	case ended.Is(given.To.Signature().Params().At(given.Param).Type(), ended.Request):
		return types.ExprString(given.Arg) + ".WithContext(" + own.Names[0].Name + ")"
	}

	return own.Names[0].Name
}

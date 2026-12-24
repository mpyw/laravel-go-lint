// Package work reports work that runs later, with a context that is over by then,
// in place of the context that the work is given. Line numbers are those of
// go.laravel.com v0.5.0.
//
// The kernel cancels a request's context as soon as its handler has answered
// (web/kernel.go:173), and net/http does too. The work's own context keeps the
// values of the request's, but not its end (web/background.go:77, background.go:140).
// So a query of the work with the request runs when it wins the race with the
// response, and fails when it doesn't. The visitor has the response by then. The
// functions of AfterResponse run after that cancel (web/kernel.go:174), so there
// the query always fails.
//
// Work that a transaction's callback starts with its context waits for the commit
// (db/tx.go:336), and the transaction has ended by then (:326). So a query of the
// work with that context always fails.
package work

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

	"github.com/mpyw/laravel-go-lint/internal/app/ended"
	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/validation/entry"
	"github.com/mpyw/laravel-go-lint/internal/variable"
)

// A moment is when work runs, as a report on a request says it. It is empty for
// work that runs while the request is live.
type moment string

const (
	later   moment = "canceled once the response is sent, and this work may still run then"
	cleanup moment = "canceled before this function runs"
)

// A taker is a function that runs work later: the place of the work in its
// arguments, and when it runs.
type taker struct {
	place int
	runs  moment
	// Waits says that the work waits for the commit of the transaction that the
	// first argument carries.
	waits bool
	// Inside says that dbtransaction reads the work as a part of the transaction
	// around it. A function of the cache runs at once when the cache has no value.
	inside bool
}

// takers are the functions that run work later. laravel.OnFinish runs it before
// the response, while the request is live.
var takers = map[string]taker{
	"go.laravel.com/db.AfterCommit":               {place: 1, waits: true},
	"go.laravel.com.Background":                   {place: 1, runs: later, waits: true},
	"(*go.laravel.com/web.Request).Background":    {place: 0, runs: later},
	"(*go.laravel.com/web.Request).AfterResponse": {place: 0, runs: cleanup, inside: true},
	"go.laravel.com/cache.Flexible":               {place: 4, runs: later, inside: true},
	"(*go.laravel.com/cache.Cache).Flexible":      {place: 4, runs: later, inside: true},
}

// errTransactionEnded is the framework's error of a query on a transaction that has
// ended (db/tx.go:270).
const errTransactionEnded = "the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db.Outside(ctx), or run it after the commit with db.AfterCommit"

// Run reports each use of a context that is over in work that is a function
// literal.
func Run(pass *analysis.Pass) {
	functions := pass.ResultOf[ended.Analyzer].(*ended.Functions)
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.WithStack([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		if !push {
			return true
		}
		work, _ := given(pass.TypesInfo, n.(*ast.CallExpr))
		if work == nil {
			return true
		}
		c := check{pass: pass, functions: functions, lent: map[token.Pos]bool{}}
		c.enter(stack)
		// Work that starts a variable of the package is in no function.
		if c.body != nil {
			c.run(work, contextOf(pass.TypesInfo, work.Type))
		}

		return true
	})
}

// given returns the function literal that call gives to run later, or nil, and
// what the function called does with it.
func given(info *types.Info, call *ast.CallExpr) (*ast.FuncLit, taker) {
	fn := typeutil.StaticCallee(info, call)
	if fn == nil {
		return nil, taker{}
	}
	to, ok := takers[fn.Origin().FullName()]
	args := entry.Args(info, call)
	// One call may give all the arguments.
	if !ok || to.place >= len(args) {
		return nil, taker{}
	}
	work, _ := ast.Unparen(args[to.place]).(*ast.FuncLit)

	return work, to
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

// A check reads one work.
type check struct {
	pass      *analysis.Pass
	functions *ended.Functions
	// Body is that of the outermost function around the work.
	body *ast.BlockStmt
	// Runs is when the work runs, by the innermost work, it or one around it, that
	// may outlive the request. That one starts at start, and only a request that is
	// declared before it is over. Without such work, start is token.NoPos, and none is.
	runs  moment
	start token.Pos
	// Over are the contexts of the transactions that have ended when the work runs.
	over []*types.Var
	// Openers are the contexts that open the transactions around the work, as
	// dbtransaction reads them. It reports most uses of one.
	openers []opener
	// Lent holds where each parameter starts that is a context without an ended
	// transaction, given by the framework to a function around a call or in the work.
	lent map[token.Pos]bool
}

// An opener is the context that opens a transaction, and where the function that
// runs in the transaction starts.
type opener struct {
	ended.Origin
	callback token.Pos
}

// bypasses reports whether dbtransaction reports a use of o in the transaction, or
// the call in it that made o. It compares values: a ctx that r.Context() gave before
// the transaction isn't r.
func (o opener) bypasses(use ended.Origin) bool {
	return use == o.Origin || use.Param == o.Param && o.Call == nil && use.Call.Pos() > o.callback
}

// enter reads the calls and the functions of stack, which ends with the call that
// is given the work.
func (c *check) enter(stack []ast.Node) {
	info := c.pass.TypesInfo
	// The context of each transaction's function, by the context that opens it.
	opened := map[*types.Var]*types.Var{}
	for i, n := range stack {
		switch n := n.(type) {
		case *ast.FuncDecl:
			c.body = n.Body
		case *ast.CallExpr:
			// A call outside any function is in no transaction.
			if c.body == nil {
				continue
			}
			c.lend(n)
			work, to := given(info, n)
			if work == nil {
				continue
			}
			if to.runs != "" {
				c.runs, c.start = to.runs, work.Pos()
			}
			if !to.inside {
				c.openers = nil
			}
			if to.waits {
				c.wait(opened, entry.Args(info, n)[0])
			}
		case *ast.FuncLit:
			if c.body == nil {
				c.body = n.Body
			}
			call, ok := stack[i-1].(*ast.CallExpr)
			if !ok || !opensTransaction(info, call) {
				continue
			}
			by := c.functions.Origin(c.body, call.Args[0])
			c.openers = append(c.openers, opener{by, n.Pos()})
			for _, name := range contextOf(info, n.Type).Names {
				opened[info.Defs[name].(*types.Var)] = by.Param
			}
		}
	}
}

// lend notes the context that call gives its function literal, when that has no ended
// transaction. The framework takes the transaction out of the context of work that waits
// for a commit, and of a request's. A transaction, and a function of the cache, which may
// run at once, pass on the context that they are given: it has to be a lent one, or a
// request. A context given to any other function may be passed on too, and isn't lent.
func (c *check) lend(call *ast.CallExpr) {
	info := c.pass.TypesInfo
	work, to := given(info, call)
	if opens := opensTransaction(info, call); opens || to.inside {
		args := entry.Args(info, call)
		from := c.functions.Source(c.body, args[0])
		if from == nil || slices.Contains(c.over, from) || !c.lent[from.Pos()] && !ended.Is(from.Type(), ended.Request) {
			return
		}
		if opens {
			work, _ = ast.Unparen(args[len(args)-1]).(*ast.FuncLit)
		}
	}
	if work == nil {
		return
	}
	if own := contextOf(info, work.Type); own != nil {
		c.lent[own.Pos()] = true
	}
}

// wait adds to c.over the transaction whose commit the work waits for, that of
// ctx, and each one that it is a savepoint of: the work waits for the outermost
// commit.
func (c *check) wait(opened map[*types.Var]*types.Var, ctx ast.Expr) {
	tx := c.functions.Source(c.body, ctx)
	for {
		opener, ok := opened[tx]
		if !ok {
			return
		}
		c.over = append(c.over, tx)
		tx = opener
	}
}

// opensTransaction reports whether call is one of db.Transaction, or a function
// like it.
func opensTransaction(info *types.Info, call *ast.CallExpr) bool {
	fn := typeutil.StaticCallee(info, call)

	return fn != nil && strings.HasPrefix(fn.FullName(), "go.laravel.com/db.Transaction")
}

// run reports each call in fn that fails with a context that is over. Own is the
// context that the call can use: that of the innermost function that has one, such
// as the function that db.Transaction runs. It is nil in a function of
// AfterResponse, which is given none.
func (c *check) run(fn *ast.FuncLit, own *ast.Field) {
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
			c.lend(n)
			for _, given := range c.functions.Given(n) {
				if message := c.message(own, given); message != "" {
					c.pass.ReportRangef(given.Arg, "%s", message)
					// dbtransaction reports the context again in a transaction that
					// is opened with it.
					return false
				}
			}
		}

		return true
	})
}

// message is the report on a call that is given a context that is over, or "".
func (c *check) message(own *ast.Field, given ended.Given) string {
	from := c.functions.Origin(c.body, given.Arg)
	v := from.Param
	switch {
	case v == nil:
		return ""
	case !takesRequest(given) && slices.ContainsFunc(c.openers, func(o opener) bool { return o.bypasses(from) }):
		return ""
	case given.Joins && slices.Contains(c.over, v):
		return hint.Add(errTransactionEnded, c.outlives(own, given.Arg))
	case !ended.Is(v.Type(), ended.Request) || v.Pos() > c.start:
		return ""
	}

	return types.ExprString(given.Arg) + " is " + string(c.runs) + ", so " + called(given) + " fails: " + live(own, given)
}

// outlives is the hint for arg, the context of a transaction that has ended, in work
// that runs after the commit: the context that the work can use. The framework says to
// run the work after the commit, which it does. There is no hint when own is nil, as in a
// function of AfterResponse, when it may have the ended transaction too, or when its name
// stands for another context at arg.
func (c *check) outlives(own *ast.Field, arg ast.Expr) string {
	switch {
	case own == nil || !c.lent[own.Pos()]:
		return ""
	case unnamed(own):
		return "name the context of this function literal, and use it instead of " + types.ExprString(arg)
	case !variable.Names(c.pass, c.body, own.Names[0], arg.Pos()):
		return ""
	}

	return "use " + own.Names[0].Name + " instead of " + types.ExprString(arg) + ", whose transaction has ended"
}

// unnamed reports whether a function can't use its parameter own.
func unnamed(own *ast.Field) bool {
	return len(own.Names) == 0 || own.Names[0].Name == "_"
}

// called names the call that fails, and the function of the application that
// makes it, if any.
func called(given ended.Given) string {
	if name := ended.Name(given.To); name != given.Call {
		return given.Call + " in " + name
	}

	return given.Call
}

// takesRequest reports whether the function called takes a request, not a context.
// dbtransaction doesn't report what it is given.
func takesRequest(given ended.Given) bool {
	return ended.Is(given.To.Signature().Params().At(given.Param).Type(), ended.Request)
}

// live says what to give a call in place of the request. The context of a function
// needs a name first.
func live(own *ast.Field, given ended.Given) string {
	arg := types.ExprString(given.Arg)
	name, ctx := "", "context.WithoutCancel("+arg+")"
	switch {
	case own == nil:
	case unnamed(own):
		name, ctx = "name the context of this function literal, such as ctx, and ", "it"
	default:
		ctx = own.Names[0].Name
	}
	if takesRequest(given) {
		if name != "" {
			ctx = "ctx"
		}
		ctx = arg + ".WithContext(" + ctx + ")"
	}

	return name + "use " + ctx + " instead"
}

// Package work reports work that runs later, with a context that is over by then,
// in place of the context that the work is given. Line numbers are those of
// go.laravel.com v0.7.0.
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
// (db/tx.go:358), and the transaction has ended by then (:346). So a query of the
// work with that context always fails. The same holds of a function that runs when
// the request or the job finishes, as that of laravel.OnFinish does, or when the
// response is made or sent, as that of web.Stream: the function around it has
// returned, and with it each transaction that it opened.
//
// A context that a function cancels as it returns, with defer cancel(), is over for
// the same work. It is over for a stream of go.laravel.com/ai too, when the function
// returns the response that the stream is answered with: the run starts from
// web.EventStream, after the handler has returned (ai/stream.go:217, :242, :456).
package work

import (
	"fmt"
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
	"github.com/mpyw/laravel-go-lint/internal/typename"
	"github.com/mpyw/laravel-go-lint/internal/validation/entry"
	"github.com/mpyw/laravel-go-lint/internal/variable"
)

// A moment is when work runs, as a report on a request says it: how the call fails, and
// when the request is canceled. It is empty for work that runs while the request is live.
type moment string

const (
	later   moment = "fails when it runs after the response, since %s is canceled then"
	cleanup moment = "fails here, since %s is canceled before this function runs"
)

// A taker is a function that runs work later: the place of the work in its
// arguments, and when it runs.
type taker struct {
	place int
	runs  moment
	// Waits says that the work waits for the commit of the transaction that the
	// first argument carries.
	waits bool
	// After says that the work runs once the handler, the job, or the command has
	// returned, so that each function around the call has.
	after bool
	// Finish says that the handler's request may be canceled when the work runs: a route
	// cancels its own as the handler answers, unless with a stream (web/web.go:181), and
	// each route has a timeout that makes it do so (routing/limits.go:83).
	finish bool
	// Inside says that dbtransaction reads the work as a part of the transaction
	// around it. A function of the cache runs at once when the cache has no value.
	inside bool
}

// takers are the functions that run work later. What makes or sends the response runs it
// while the request is live. txbypass has the same list, but for the cache's.
var takers = map[string]taker{
	"go.laravel.com/db.AfterCommit":               {place: 1, waits: true},
	"go.laravel.com.Background":                   {place: 1, runs: later, waits: true},
	"(*go.laravel.com/web.Request).Background":    {place: 0, runs: later},
	"(*go.laravel.com/web.Request).AfterResponse": {place: 0, runs: cleanup, after: true},
	"go.laravel.com/cache.Flexible":               {place: 4, runs: later, inside: true},
	"(*go.laravel.com/cache.Cache).Flexible":      {place: 4, runs: later, inside: true},
	"go.laravel.com.OnFinish":                     {place: 1, after: true, finish: true},
	"go.laravel.com.OnFinishFor":                  {place: 2, after: true, finish: true},
	"(*go.laravel.com/web.Response).Then":         {place: 0, after: true},
	"go.laravel.com/web.Stream":                   {place: 0, after: true},
	"go.laravel.com/web.StreamDownload":           {place: 1, after: true},
	"go.laravel.com/web.StreamEvents":             {place: 0, after: true},
	"go.laravel.com/web.StreamJSON":               {place: 0, after: true},
	"go.laravel.com/web.Events":                   {place: 0, after: true},
	"go.laravel.com/inertia.Lazy":                 {place: 0, after: true},
	"go.laravel.com/inertia.Optional":             {place: 0, after: true},
	"go.laravel.com/inertia.Defer":                {place: 0, after: true},
}

// errTransactionEnded is the framework's error of a query on a transaction that has
// ended (db/tx.go:288).
const errTransactionEnded = "the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db.Outside(ctx), or run it after the commit with db.AfterCommit"

// Run reports each use of a context that is over in work that is a function
// literal, in the call or in a variable that only the call uses.
func Run(pass *analysis.Pass) {
	functions := pass.ResultOf[ended.Analyzer].(*ended.Functions)
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	works := find(pass.TypesInfo, in)
	in.WithStack([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		if !push {
			return true
		}
		answered(pass, functions, stack)
		work, _ := works.given(n.(*ast.CallExpr))
		if work == nil {
			return true
		}
		c := check{pass: pass, functions: functions, works: works, opened: map[*types.Var]*types.Var{}, lent: map[token.Pos]*types.Var{}, made: map[*types.Var]lapse{}, lapsed: map[*types.Var]lapse{}}
		c.enter(stack)
		// Work that starts a variable of the package is in no function.
		if c.body != nil {
			c.run(work, contextOf(pass.TypesInfo, work.Type))
		}

		return true
	})
}

// answers are the methods of a stream that make a response, which starts the run when
// it is sent.
var answers = []string{"(*go.laravel.com/ai.Stream[T]).AGUI", "(*go.laravel.com/ai.Stream[T]).Response", "(*go.laravel.com/ai.Stream[T]).Vercel"}

// answered reports a stream whose context the function cancels as it returns, when the
// call that ends stack makes a response of the stream that the function returns.
func answered(pass *analysis.Pass, functions *ended.Functions, stack []ast.Node) {
	info := pass.TypesInfo
	call := stack[len(stack)-1].(*ast.CallExpr)
	if fn := typeutil.StaticCallee(info, call); fn == nil || !slices.Contains(answers, fn.Origin().FullName()) {
		return
	}
	if !returned(info, stack) {
		return
	}
	// The blocks of the function that returns the response. One around it returns
	// later, or not at all, and the cancel of its context does so too.
	first := len(stack) - 1
	for ; first > 0; first-- {
		if _, ok := stack[first].(*ast.FuncDecl); ok {
			break
		}
		if _, ok := stack[first].(*ast.FuncLit); ok {
			break
		}
	}
	c := check{pass: pass, functions: functions, made: map[*types.Var]lapse{}}
	var params *ast.FieldList
	// A return stands in a function.
	switch fn := stack[first].(type) {
	case *ast.FuncDecl:
		c.body, params = fn.Body, fn.Type.Params
	case *ast.FuncLit:
		c.body, params = fn.Body, fn.Type.Params
	}
	for i := first; i < len(stack)-1; i++ {
		if block, ok := stack[i].(*ast.BlockStmt); ok {
			c.lapse(block, stack[i+1])
		}
	}
	arg := c.streamed(call)
	if arg == nil {
		return
	}
	l, ok := c.made[variableOf(info, ast.Unparen(arg))]
	if !ok {
		return
	}
	words := "the visitor gets no answer, since defer " + l.by + " cancels " + types.ExprString(arg) + " before the stream runs"
	from := variableOf(info, ast.Unparen(l.from.Args[0]))
	// A context may be of a transaction, as that of a function that db.TransactionValue
	// runs is, which has ended when the stream runs. A request has none.
	if from != nil && from != variableOf(info, ast.Unparen(arg)) && variable.Seen(pass, from, arg.Pos()) && parameter(info, params, from) && typename.Is(from.Type(), ended.Request) {
		words += ": pass " + from.Name() + " to Stream"
	}
	pass.ReportRangef(arg, "%s", words)
}

// returned reports whether the response of the call that ends stack is what a return
// gives, itself or through methods of the response that give it on. A function that is
// given the response may read the stream before the return, as a test does.
func returned(info *types.Info, stack []ast.Node) bool {
	for i := len(stack) - 2; ; i-- {
		switch n := stack[i].(type) {
		case *ast.ParenExpr:
		case *ast.SelectorExpr:
			// Cause and Cookies give no response, WithBody takes the stream away, and the
			// function of Then may do so too.
			call, ok := stack[i-1].(*ast.CallExpr)
			if !ok || call.Fun != n || slices.Contains([]string{"Then", "WithBody"}, n.Sel.Name) || !typename.Is(info.TypeOf(call), "*go.laravel.com/web.Response") {
				return false
			}
			i--
		case *ast.ReturnStmt:
			return true
		default:
			return false
		}
	}
}

// parameter reports whether v is one of params.
func parameter(info *types.Info, params *ast.FieldList, v *types.Var) bool {
	return slices.ContainsFunc(params.List, func(f *ast.Field) bool {
		return slices.ContainsFunc(f.Names, func(n *ast.Ident) bool { return info.Defs[n] == v })
	})
}

// streamed is the context that gave the stream that call makes a response of: that of
// Pending.Stream in the chain, or in the statement that starts the variable of the stream.
func (c *check) streamed(call *ast.CallExpr) ast.Expr {
	info := c.pass.TypesInfo
	e := call.Fun
	for {
		// The methods of a stream aren't generic, so a selector calls each.
		x := ast.Unparen(ast.Unparen(e).(*ast.SelectorExpr).X)
		if v := variableOf(info, x); v != nil {
			x = c.started(v)
		}
		on, ok := x.(*ast.CallExpr)
		if !ok {
			return nil
		}
		fn := typeutil.StaticCallee(info, on)
		if fn == nil {
			return nil
		}
		switch fn.Origin().FullName() {
		case "(go.laravel.com/ai.Pending[T]).Stream":
			return on.Args[0]
		case "(*go.laravel.com/ai.Stream[T]).OnAbort", "(*go.laravel.com/ai.Stream[T]).OnError", "(*go.laravel.com/ai.Stream[T]).OnFinish",
			"(*go.laravel.com/ai.Stream[T]).RunID", "(*go.laravel.com/ai.Stream[T]).ThreadID":
			e = on.Fun
		default:
			return nil
		}
	}
}

// started is what v is declared with, when nothing changes it after.
func (c *check) started(v *types.Var) ast.Expr {
	var value ast.Expr
	ast.Inspect(c.body, func(n ast.Node) bool {
		if s, ok := n.(*ast.AssignStmt); ok && s.Tok == token.DEFINE && len(s.Lhs) == len(s.Rhs) {
			for i, lhs := range s.Lhs {
				if id, ok := lhs.(*ast.Ident); ok && c.pass.TypesInfo.Defs[id] == v && !variable.Changed(c.pass.TypesInfo, c.body, v, s) {
					value = ast.Unparen(s.Rhs[i])
				}
			}
		}

		return true
	})

	return value
}

// A works finds the function literals of a package that run later. Kept are those whose
// variable has one use, by the variable, as txbypass reads them. Apart are all that run
// later, which the function around them doesn't call.
type works struct {
	info  *types.Info
	kept  map[types.Object]*ast.FuncLit
	apart map[*ast.FuncLit]bool
}

func find(info *types.Info, in *inspector.Inspector) works {
	w := works{info, map[types.Object]*ast.FuncLit{}, map[*ast.FuncLit]bool{}}
	in.Preorder([]ast.Node{(*ast.AssignStmt)(nil)}, func(n ast.Node) {
		start := n.(*ast.AssignStmt)
		if lit, ok := start.Rhs[0].(*ast.FuncLit); ok && start.Tok == token.DEFINE && len(start.Lhs) == 1 {
			w.kept[info.Defs[start.Lhs[0].(*ast.Ident)]] = lit
		}
	})
	uses := map[types.Object]int{}
	for _, v := range info.Uses {
		if w.kept[v] != nil {
			uses[v]++
		}
	}
	for v, n := range uses {
		if n > 1 {
			delete(w.kept, v)
		}
	}
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		if work, _ := w.given(n.(*ast.CallExpr)); work != nil {
			w.apart[work] = true
		}
	})

	return w
}

// given returns the function literal that call gives to run later, or nil, and
// what the function called does with it.
func (w works) given(call *ast.CallExpr) (*ast.FuncLit, taker) {
	info := w.info
	fn := typeutil.StaticCallee(info, call)
	if fn == nil {
		return nil, taker{}
	}
	to, ok := takers[typename.Function(fn.Origin())]
	args := entry.Args(info, call)
	// One call may give all the arguments.
	if !ok || to.place >= len(args) {
		return nil, taker{}
	}
	work, _ := ast.Unparen(args[to.place]).(*ast.FuncLit)
	if id, ok := args[to.place].(*ast.Ident); ok {
		work = w.kept[info.Uses[id]]
	}

	return work, to
}

// contextOf returns the parameter of a function that is its context, or nil. That
// of a function of Then is its request.
func contextOf(info *types.Info, typ *ast.FuncType) *ast.Field {
	for _, field := range typ.Params.List {
		if t := info.TypeOf(field.Type); typename.Is(t, ended.Context) || typename.Is(t, ended.Request) {
			return field
		}
	}

	return nil
}

// A check reads one work.
type check struct {
	pass      *analysis.Pass
	functions *ended.Functions
	works     works
	// Body is that of the outermost function around the work.
	body *ast.BlockStmt
	// Runs is when the work runs, by the innermost work, it or one around it, that
	// may outlive the request. That one starts at start, and only a request that is
	// declared before it is over. Without such work, start is token.NoPos, and none is.
	runs  moment
	start token.Pos
	// Finish says that the work is, or is in, a function of laravel.OnFinish.
	finish bool
	// Apart says that the end of the request may come before the call: in that work, and in
	// a function literal that isn't known to run where it stands. Background is the context
	// of that work, when it has a name.
	apart      bool
	background *types.Var
	// Opened holds the context of each transaction's function, by the context that
	// opens it.
	opened map[*types.Var]*types.Var
	// Around are the contexts of the transactions that are opened around the call, in the
	// innermost such work or function literal.
	around []*types.Var
	// Over are the contexts of the transactions that have ended when the work runs.
	over []*types.Var
	// Made are the contexts that a function around the call cancels as it returns, up to
	// the innermost function literal that isn't known to run where it stands, and lapsed
	// those that may be canceled when the work runs.
	made, lapsed map[*types.Var]lapse
	// Alone says that a go statement is around the call, so that what starts it may
	// return first.
	alone bool
	// Openers are the contexts that open the transactions around the work, as
	// dbtransaction reads them. It reports most uses of one.
	openers []opener
	// Lent holds where each parameter starts that is a context without an ended
	// transaction, given by the framework to a function around a call or in the work, and
	// what it has its values from, by base: nil when that isn't known, or visit.
	lent map[token.Pos]*types.Var
}

// visit stands for the request that a response is made for, as inertia.Defer and Then
// give it: the one that the handler has.
var visit = types.NewParam(token.NoPos, nil, "", nil)

// A lapse is a context that the function that makes it cancels as it returns:
//
//	ctx, cancel := context.WithTimeout(ctx, time.Second)
//	defer cancel()
type lapse struct {
	// Pos is where it is made, by the call from.
	pos  token.Pos
	from *ast.CallExpr
	// By is the deferred call, as it is written.
	by string
	// Stops says that the context has no deadline, so that the function may cancel it
	// to stop the work that it starts.
	stops bool
	when  lapsing
}

// A lapsing is when a function has canceled a context, for work that it starts: how the
// call fails, by the deferred call and the context.
type lapsing string

const (
	before lapsing = "fails here, since defer %s cancels %s before this function runs"
	during lapsing = "fails when it runs after the function around it returns, since defer %s cancels %s then"
)

// cancels are the functions that give a context, and the function that cancels it.
var cancels = []string{"context.WithCancel", "context.WithCancelCause", "context.WithDeadline", "context.WithDeadlineCause", "context.WithTimeout", "context.WithTimeoutCause"}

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
	for i, n := range stack {
		switch n := n.(type) {
		case *ast.FuncDecl:
			c.body = n.Body
		case *ast.BlockStmt:
			if c.body != nil {
				c.lapse(n, stack[i+1])
			}
		case *ast.GoStmt:
			c.alone = true
		case *ast.CallExpr:
			// A call outside any function is in no transaction.
			if c.body == nil {
				continue
			}
			c.lend(n)
			work, to := c.works.given(n)
			if work == nil {
				continue
			}
			if !to.inside {
				c.openers = nil
			}
			c.finish = c.finish || to.finish
			args := entry.Args(info, n)
			c.end(to, args[0])
			if to.waits {
				c.wait(args[0])
			}
			switch to.runs {
			case "":
				continue
			case later:
				c.cancel(token.NoPos, during)
			}
			c.runs, c.start = to.runs, work.Pos()
			c.apart, c.background, c.around = true, nil, nil
			if own := contextOf(info, work.Type); own != nil && len(own.Names) > 0 {
				c.background = info.Defs[own.Names[0]].(*types.Var)
			}
		case *ast.FuncLit:
			call, _ := stack[i-1].(*ast.CallExpr)
			switch {
			case c.body == nil:
				c.body = n.Body
			case call == nil || !c.runsHere(call, n):
				// A handler has a request of its own.
				own := contextOf(info, n.Type)
				c.apart = own == nil || !typename.Is(info.TypeOf(own.Type), ended.Request)
				c.background, c.around, c.made = nil, nil, map[*types.Var]lapse{}
			}
			if call == nil || !opensTransaction(info, call) {
				continue
			}
			by := c.functions.Origin(c.body, call.Args[0])
			c.openers = append(c.openers, opener{by, n.Pos()})
			for _, name := range contextOf(info, n.Type).Names {
				tx := info.Defs[name].(*types.Var)
				c.opened[tx] = c.source(call.Args[0])
				c.around = append(c.around, tx)
			}
		}
	}
}

// runsHere reports whether lit, which stands in call, is known to run before the function
// around it goes on, or to be work that enter knows. A route or a listener keeps its
// function, which runs while the function around it still does.
func (c *check) runsHere(call *ast.CallExpr, lit *ast.FuncLit) bool {
	info := c.pass.TypesInfo
	if work, _ := c.works.given(call); work == lit || ast.Unparen(call.Fun) == lit || opensTransaction(info, call) {
		return true
	}
	fn := typeutil.StaticCallee(info, call)

	return fn != nil && slices.Contains([]string{"go.laravel.com/cache.Remember", "(*go.laravel.com/cache.Cache).Remember"}, fn.Origin().FullName())
}

// base is the parameter that e has its values from, such as its connection and its user,
// or nil when it isn't known. A transaction and a deadline add none, and the framework
// gives work the values of the context that comes with it.
func (c *check) base(e ast.Expr) *types.Var {
	v := c.source(e)
	if v == nil {
		if v = variableOf(c.pass.TypesInfo, ast.Unparen(e)); c.made[v].from == nil {
			return nil
		}
	}
	for c.opened[v] != nil {
		v = c.opened[v]
	}
	if from := c.lent[v.Pos()]; from != nil {
		return from
	}

	return v
}

// replaces reports whether own is known to have the values of the context arg. In place
// of one of another connection, it would run the query on the wrong database. Two bases
// that aren't known may differ, so nil is never the same as nil.
func (c *check) replaces(own *ast.Field, arg ast.Expr) bool {
	from, to := c.base(arg), c.lent[own.Pos()]

	return from != nil && to != nil && (to == from || to == visit && typename.Is(from.Type(), ended.Request))
}

// lend notes the context that call gives its function literal, when that has no ended
// transaction. The framework takes the transaction out of the context of work that waits
// for a commit, and of a request's. A transaction, and a function of the cache, which may
// run at once, pass on the context that they are given: it has to be a lent one, or a
// request. A context given to any other function may be passed on too, and isn't lent.
func (c *check) lend(call *ast.CallExpr) {
	info := c.pass.TypesInfo
	work, to := c.works.given(call)
	if opens := opensTransaction(info, call); opens || to.inside {
		args := entry.Args(info, call)
		from := c.functions.Source(c.body, args[0])
		if from == nil || slices.Contains(c.over, from) {
			return
		}
		if _, ok := c.lent[from.Pos()]; !ok && !typename.Is(from.Type(), ended.Request) {
			return
		}
		if opens {
			work, _ = ast.Unparen(args[len(args)-1]).(*ast.FuncLit)
		}
	}
	if work == nil {
		return
	}
	own := contextOf(info, work.Type)
	if own == nil {
		return
	}
	from := visit
	if !to.after || to.place > 0 {
		from = c.base(c.first(call, to))
	}
	c.lent[own.Pos()] = from
}

// first is the context that call gives with its work: the request that Background is
// called on, or the first argument.
func (c *check) first(call *ast.CallExpr, to taker) ast.Expr {
	args := entry.Args(c.pass.TypesInfo, call)
	if on, ok := call.Fun.(*ast.SelectorExpr); ok && to.runs == later && to.place == 0 && len(args) == len(call.Args) {
		return on.X
	}

	return call.Args[0]
}

// end adds to c.over the transactions around a call that is given work for the end of
// something, and to c.lapsed the contexts, when that is certain to come after the
// functions around the call. Background work has an end of its own, which only a context
// that comes from its own waits for. The request may have ended before it, so that
// AfterResponse runs its function at once (web/request.go:771).
func (c *check) end(to taker, first ast.Expr) {
	if !to.after || c.alone {
		return
	}
	if c.apart {
		from := c.root(c.source(first))
		if from == nil || from != c.background {
			return
		}
	}
	c.over = append(c.over, c.around...)
	c.cancel(token.NoPos, before)
}

// root is the context that opens the outermost of the transactions that v is a
// savepoint in, or v itself when it is no transaction's. It is nil when it isn't known.
func (c *check) root(v *types.Var) *types.Var {
	for {
		opener, ok := c.opened[v]
		if !ok {
			return v
		}
		v = opener
	}
}

// wait adds to c.over the transaction whose commit the work waits for, that of
// ctx, and each one that it is a savepoint of: the work waits for the outermost
// commit.
func (c *check) wait(ctx ast.Expr) {
	tx := c.source(ctx)
	for {
		opener, ok := c.opened[tx]
		if !ok {
			return
		}
		c.over = append(c.over, tx)
		c.cancel(tx.Pos(), before)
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
			// Run reads work that is started here with the call that is given it.
			if c.works.apart[n] {
				return false
			}
			if inner := contextOf(info, n.Type); inner != nil {
				c.run(n, inner)
				return false
			}
		case *ast.CallExpr:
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
		return c.canceled(own, given)
	case !takesRequest(given) && slices.ContainsFunc(c.openers, func(o opener) bool { return o.bypasses(from) }):
		return ""
	case given.Joins && slices.Contains(c.over, v):
		return hint.Add(errTransactionEnded, c.outlives(own, given.Arg, v))
	case !typename.Is(v.Type(), ended.Request) || v.Pos() > c.start:
		return ""
	}

	// A transaction in the work is what a query in it has to use.
	if own != nil {
		if _, ok := c.lent[own.Pos()]; ok && !c.replaces(own, given.Arg) {
			own = nil
		}
	}

	return called(given) + " " + fmt.Sprintf(string(c.runs), types.ExprString(given.Arg)) + ": " + live(own, given)
}

// lapse adds to c.made the contexts that block makes and cancels in two statements,
// one after the other, before the statement next.
func (c *check) lapse(block *ast.BlockStmt, next ast.Node) {
	info := c.pass.TypesInfo
	for i, stmt := range block.List {
		if stmt == next {
			return
		}
		made, ok := stmt.(*ast.AssignStmt)
		if !ok {
			continue
		}
		from, ok := ast.Unparen(made.Rhs[0]).(*ast.CallExpr)
		if !ok {
			continue
		}
		deferred, ok := block.List[i+1].(*ast.DeferStmt)
		fn := typeutil.StaticCallee(info, from)
		if !ok || fn == nil || !slices.Contains(cancels, fn.FullName()) {
			continue
		}
		ctx, cancel := variableOf(info, made.Lhs[0]), variableOf(info, made.Lhs[1])
		if ctx == nil || cancel == nil || variableOf(info, deferred.Call.Fun) != cancel || variable.Changed(info, c.body, ctx, made) {
			continue
		}
		c.made[ctx] = lapse{pos: made.Pos(), from: from, by: types.ExprString(deferred.Call), stops: strings.HasPrefix(fn.Name(), "WithCancel")}
	}
}

// source returns the parameter that e comes from, or nil. A context of c.made has the
// values of the one that it is made of, the transaction included.
func (c *check) source(e ast.Expr) *types.Var {
	v := variableOf(c.pass.TypesInfo, ast.Unparen(e))
	l, ok := c.made[v]
	if !ok {
		return c.functions.Source(c.body, e)
	}
	// It may take the place of the parameter that it is made of.
	if v.Kind() == types.ParamVar && variableOf(c.pass.TypesInfo, l.from.Args[0]) == v {
		return v
	}

	return c.functions.Source(c.body, l.from.Args[0])
}

// variableOf returns the variable that e names, or nil.
func variableOf(info *types.Info, e ast.Expr) *types.Var {
	id, ok := e.(*ast.Ident)
	if !ok {
		return nil
	}
	v, _ := info.ObjectOf(id).(*types.Var)

	return v
}

// cancel adds to c.lapsed the contexts of c.made that are made after start, and that it
// doesn't have.
func (c *check) cancel(start token.Pos, when lapsing) {
	for ctx, l := range c.made {
		if _, ok := c.lapsed[ctx]; !ok && l.pos > start && (when != during || !l.stops) {
			l.when = when
			c.lapsed[ctx] = l
		}
	}
}

// canceled is the report on a call that is given a context of c.made, or "". The framework
// looks at the transaction of one first (db/tx.go:291). Where the cache may run the function
// at once, in a transaction, dbtransaction reports one of another context.
func (c *check) canceled(own *ast.Field, given ended.Given) string {
	if tx := c.source(given.Arg); given.Joins && slices.Contains(c.over, tx) {
		return hint.Add(errTransactionEnded, c.outlives(own, given.Arg, tx))
	}
	l, ok := c.lapsed[variableOf(c.pass.TypesInfo, ast.Unparen(given.Arg))]
	if !ok || len(c.openers) > 0 {
		return ""
	}
	message := called(given) + " " + fmt.Sprintf(string(l.when), l.by, types.ExprString(given.Arg))
	if fix := c.revives(own, given); fix != "" {
		message += ": " + fix
	}

	return message
}

// revives says what to give a call in place of a context that is canceled: own, or the
// request that it is made of while that is live, which end when the visitor leaves, or
// else the canceled one without its end. It is "" when that may have the ended
// transaction, which makes it no fix for a query.
func (c *check) revives(own *ast.Field, given ended.Given) string {
	if own != nil && c.replaces(own, given.Arg) && (unnamed(own) || variable.Names(c.pass, c.body, own.Names[0], given.Arg.Pos())) {
		return live(own, given)
	}
	from := c.source(given.Arg)
	switch {
	case from == nil && given.Joins && len(c.over) > 0:
		return ""
	case from != nil && c.serves() && typename.Is(from.Type(), ended.Request) && variable.Seen(c.pass, from, given.Arg.Pos()):
		return "use " + from.Name()
	}

	return live(nil, given)
}

// outlives is the hint for arg, a context of tx, a transaction that has ended, in work
// that runs after the commit: the context that the work can use. The framework says to
// run the work after the commit, which it does. There is no hint when own may have the
// ended transaction too, or other values, such as another connection, or when its name
// stands for another context at arg.
func (c *check) outlives(own *ast.Field, arg ast.Expr, tx *types.Var) string {
	switch {
	case own == nil:
		return c.request(arg, tx)
	case !c.replaces(own, arg):
		return ""
	case unnamed(own):
		what := "context"
		if typename.Is(c.pass.TypesInfo.TypeOf(own.Type), ended.Request) {
			what = "request"
		}

		return "name the " + what + " of this function literal, and use it instead of " + types.ExprString(arg)
	case !variable.Names(c.pass, c.body, own.Names[0], arg.Pos()):
		return ""
	}

	return "use " + own.Names[0].Name + ": the transaction of " + types.ExprString(arg) + " has ended"
}

// request is the hint of outlives in work without a context: the request that opened
// the transactions around tx. It is live while the response is made and sent, and over
// in a function of AfterResponse, where db.Outside of the framework's words is too.
func (c *check) request(arg ast.Expr, tx *types.Var) string {
	r := c.root(tx)
	if r == nil || !typename.Is(r.Type(), ended.Request) || !variable.Seen(c.pass, r, arg.Pos()) {
		return ""
	}
	name := r.Name()
	if !c.serves() {
		name = "context.WithoutCancel(" + name + ")"
	}

	return "use " + name + ": the transaction of " + types.ExprString(arg) + " has ended"
}

// serves reports whether the request of the handler is live when the work runs.
func (c *check) serves() bool { return c.start == token.NoPos && !c.finish }

// unnamed reports whether a function can't use its parameter own.
func unnamed(own *ast.Field) bool {
	return len(own.Names) == 0 || own.Names[0].Name == "_"
}

// called names the call that fails, and the function of the application that
// makes it, if any. http.NewRequestWithContext only keeps the context for that call.
func called(given ended.Given) string {
	if name := ended.Name(given.To); name != given.Call && name != "http.NewRequestWithContext" {
		return given.Call + " in " + name
	}

	return given.Call
}

// takesRequest reports whether the function called takes a request, not a context.
// dbtransaction doesn't report what it is given.
func takesRequest(given ended.Given) bool {
	return typename.Is(given.To.Signature().Params().At(given.Param).Type(), ended.Request)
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

	return name + "use " + ctx
}

// Package replayed reports the messages that a workflow's Handle sends, and the counters
// that it changes, outside a step and before a sleep or a wait. Each advance of a run
// calls Handle from the top, and only the operations of the run are remembered
// (workflow/run.go:42-52), so the advance that goes on after the sleep does them again. A
// deferred call runs at the end of every advance. Line numbers are those of
// go.laravel.com v0.5.0.
package replayed

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

const (
	framework = "go.laravel.com/"
	run       = "(*" + framework + "workflow.Run)."
)

// writes are the calls that do something again each time, each with the name that a
// report gives it.
var writes = map[string]string{}

func init() {
	// add takes the functions or the methods of one type, which a report names after said.
	add := func(prefix, said string, names ...string) {
		for _, name := range names {
			writes[prefix+name] = said + name
		}
	}
	add(framework+"mail.", "mail.", "Send", "Queue")
	add("(*"+framework+"mail.Mailer).", "mail.", "Send", "Queue", "SendEmail", "QueueEmail")
	add(framework+"notification.", "notification.", "Send", "Queue", "SendAll", "QueueAll")
	add("(*"+framework+"notification.Notifier).", "notification.", "Send", "Queue", "SendAll", "QueueAll")
	add("(*"+framework+"sms.Texter).", "sms.", "Send", "Queue")
	add(framework+"model.", "model.", "Increment", "Decrement")
	add("(*"+framework+"model.Builder[T]).", "", "Increment", "Decrement")
	add("(*"+framework+"db.Query).", "", "Increment", "Decrement")
}

// Run reports each such call in the Handle method of a workflow. A Handle that the
// package calls itself may be another's step.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	declared := map[types.Object]*ast.BlockStmt{}
	for c := range in.Root().Preorder((*ast.FuncDecl)(nil)) {
		if fd := c.Node().(*ast.FuncDecl); fd.Body != nil {
			declared[pass.TypesInfo.Defs[fd.Name]] = fd.Body
		}
	}
	for c := range in.Root().Preorder((*ast.FuncDecl)(nil)) {
		fd := c.Node().(*ast.FuncDecl)
		if fd.Recv == nil || fd.Name.Name != jobtype.Handle || fd.Body == nil {
			continue
		}
		handle := pass.TypesInfo.Defs[fd.Name].(*types.Func)
		if !jobtype.IsWorkflow(handle.Signature().Recv().Type()) || jobtype.Called(pass, handle) || jumps(fd.Body) {
			continue
		}
		walk(pass, fd.Body.List, handle.Signature().Params().At(0), changed(pass.TypesInfo, declared, fd.Body))
	}
}

// A write is a call that may be done again.
type write struct {
	call     *ast.CallExpr
	name     string
	deferred bool
}

// walk reads the statements of a Handle in order, up to the first that may end it for
// another cause than an error.
func walk(pass *analysis.Pass, statements []ast.Stmt, r *types.Var, changed map[string]bool) {
	info := pass.TypesInfo
	var pending []write
	// An inbox claims its token at once, so that a wait for it may have its value.
	claimed := false
	for _, statement := range statements {
		ast.Inspect(statement, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if ok {
				// The method may be called through a value of it.
				fn, ok := info.Uses[id].(*types.Func)
				claimed = claimed || ok && fn.Origin().FullName() == run+"Inbox"
			}

			return true
		})
	}
	for _, statement := range statements {
		if d, ok := statement.(*ast.DeferStmt); ok {
			pending = append(pending, deferredWrites(info, d.Call, changed)...)

			continue
		}
		call := direct(statement)
		if call != nil {
			if until := suspends(info, call, r); until != "" && (until == "run.Sleep" || !claimed) {
				for _, w := range pending {
					report(pass, w, until)
				}
				pending = nil
			} else if name := written(info, call, changed); name != "" {
				pending = append(pending, write{call: call, name: name})
			}
		}
		if !goesOn(info, statement) {
			return
		}
	}
}

// deferredWrites are the writes that a deferred call is certain to make: itself, or each
// that the function literal that it calls gets to.
func deferredWrites(info *types.Info, deferred *ast.CallExpr, changed map[string]bool) []write {
	if name := written(info, deferred, changed); name != "" {
		return []write{{deferred, name, true}}
	}
	literal, ok := ast.Unparen(deferred.Fun).(*ast.FuncLit)
	if !ok {
		return nil
	}
	var writes []write
	for _, statement := range literal.Body.List {
		if call := direct(statement); call != nil {
			if name := written(info, call, changed); name != "" {
				writes = append(writes, write{call, name, true})
			}
		}
		if !goesOn(info, statement) {
			break
		}
	}

	return writes
}

func report(pass *analysis.Pass, w write, until string) {
	if w.deferred {
		pass.ReportRangef(w.call, "the deferred %s runs at the end of every advance of the run, such as the one that %s suspends, since a suspended run runs its deferred calls: call it in a step of run.Do after %[2]s", w.name, until)

		return
	}
	pass.ReportRangef(w.call, "%s runs again when the run goes on after %s, since each advance calls Handle from the top and only a step is remembered: call it in a step of run.Do, with the context of the step", w.name, until)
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

// changed are the columns that a db.Values writes in body, its steps included, and
// in the package's functions that it names, directly or not.
func changed(info *types.Info, declared map[types.Object]*ast.BlockStmt, body *ast.BlockStmt) map[string]bool {
	columns := map[string]bool{}
	seen := map[*ast.BlockStmt]bool{}
	var read func(*ast.BlockStmt)
	read = func(body *ast.BlockStmt) {
		if body == nil || seen[body] {
			return
		}
		seen[body] = true
		ast.Inspect(body, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.Ident:
				read(declared[info.Uses[n]])
			case *ast.CompositeLit:
				if types.TypeString(types.Unalias(info.TypeOf(n)), nil) != framework+"db.Values" {
					return true
				}
				for _, element := range n.Elts {
					// A map's literal has a key in each element.
					if key := info.Types[element.(*ast.KeyValueExpr).Key].Value; key != nil {
						columns[constant.StringVal(key)] = true
					}
				}
			}

			return true
		})
	}
	read(body)

	return columns
}

// written is the name of the write that call is, or "". A query that may ask for the column
// that it counts in, or for a mark that is made later, may find no row the second time.
func written(info *types.Info, call *ast.CallExpr, changed map[string]bool) string {
	fn := typeutil.StaticCallee(info, call)
	if fn == nil {
		return ""
	}
	name := writes[fn.Origin().FullName()]
	if (name == "Increment" || name == "Decrement") && mayAskForCounted(info, call, changed) {
		return ""
	}

	return name
}

// mayAskForCounted reports whether the query that call counts with isn't certain to leave
// the counted column alone: one that isn't built in the call, or one with that column, with
// a column or a function that isn't written out, or with a condition that marks may answer.
func mayAskForCounted(info *types.Info, call *ast.CallExpr, changed map[string]bool) bool {
	if len(call.Args) < 2 {
		// The arguments are the results of one call.
		return true
	}
	counted := info.Types[call.Args[1]].Value
	if counted == nil {
		return true
	}
	query := calledOn(call)
	if !builtHere(info, query) {
		return true
	}
	column := constant.StringVal(counted)
	column = column[strings.LastIndex(column, ".")+1:]

	return slices.ContainsFunc(slices.Collect(ast.Preorder(query)), func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if ok && mayBeMark(info, c, changed) {
			return true
		}

		return ok && slices.ContainsFunc(c.Args, func(arg ast.Expr) bool {
			t := info.Types[arg]
			if t.Value != nil {
				return t.Value.Kind() == constant.String && strings.Contains(constant.StringVal(t.Value), column)
			}
			switch t.Type.Underlying().(type) {
			case *types.Signature:
				_, literal := ast.Unparen(arg).(*ast.FuncLit)

				return !literal
			case *types.Pointer:
				// Another query, which is read too when it is built here.
				return !builtHere(info, arg)
			case *types.Basic:
				// A column that isn't a constant may be the counted one.
				return arg == c.Args[0] && types.Identical(t.Type, types.Typ[types.String])
			}

			return false
		})
	})
}

// mayBeMark reports whether a condition of a query may ask for a mark that stops
// the same rows from being found again: a null, a flag, or a state that is written
// out, a range, raw SQL, or a column that the workflow writes. An id, or a column
// whose name ends in _id, names the rows.
func mayBeMark(info *types.Info, call *ast.CallExpr, changed map[string]bool) bool {
	fn := typeutil.StaticCallee(info, call)
	if fn == nil {
		return false
	}
	name := strings.TrimPrefix(fn.Name(), "Or")
	if !strings.HasPrefix(name, "Where") || len(call.Args) < 2 && !strings.Contains(name, "Null") && !strings.Contains(name, "Raw") {
		return false
	}
	if strings.Contains(name, "Null") || strings.Contains(name, "Raw") {
		return true
	}
	first := info.Types[call.Args[0]].Value
	if first == nil || first.Kind() != constant.String {
		return false
	}
	column := constant.StringVal(first)
	column = column[strings.LastIndex(column, ".")+1:]
	if changed[column] {
		return true
	}
	if column == "id" || strings.HasSuffix(column, "_id") {
		return false
	}
	// Where takes an operator before its value, and a range, such as < or !=, is
	// no equality.
	if name == "Where" && len(call.Args) == 3 {
		if op := info.Types[call.Args[1]].Value; op == nil || op.Kind() != constant.String || constant.StringVal(op) != "=" {
			return true
		}
	}
	value := info.Types[call.Args[len(call.Args)-1]]

	return value.Value != nil || value.IsNil()
}

// builtHere reports whether query is a chain of calls that begins with a function of the
// framework, such as db.Table, so that each of its conditions is in it.
func builtHere(info *types.Info, query ast.Expr) bool {
	for {
		call, ok := ast.Unparen(query).(*ast.CallExpr)
		if !ok {
			return false
		}
		fn := typeutil.StaticCallee(info, call)
		if fn == nil {
			return false
		}
		if fn.Signature().Recv() == nil {
			return strings.HasPrefix(fn.FullName(), framework)
		}
		query = calledOn(call)
	}
}

// calledOn is what the method of call is called on. A method is only called through a
// selector, once its type arguments are off.
func calledOn(call *ast.CallExpr) ast.Expr {
	fun := ast.Unparen(call.Fun)
	switch instance := fun.(type) {
	case *ast.IndexExpr:
		fun = ast.Unparen(instance.X)
	case *ast.IndexListExpr:
		fun = ast.Unparen(instance.X)
	}

	return fun.(*ast.SelectorExpr).X
}

// suspends is the name of the operation of r that call is, when it is certain to suspend
// a run that reaches it first: a sleep or a wait of a positive time, or WaitFor.
func suspends(info *types.Info, call *ast.CallExpr, r *types.Var) string {
	fn := typeutil.StaticCallee(info, call)
	if fn == nil {
		return ""
	}
	selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	if id, ok := ast.Unparen(selector.X).(*ast.Ident); !ok || info.Uses[id] != r {
		return ""
	}
	positive := func(i int) bool {
		if i >= len(call.Args) {
			// The arguments are the results of one call.
			return false
		}
		value := info.Types[call.Args[i]].Value

		return value != nil && constant.Sign(value) > 0
	}
	switch fn.Origin().FullName() {
	case run + "Sleep":
		if positive(0) {
			return "run.Sleep"
		}
	case run + "WaitFor":
		return "run.WaitFor"
	case run + "WaitWithin":
		if positive(1) {
			return "run.WaitWithin"
		}
	}

	return ""
}

// goesOn reports whether a run that reaches statement goes on to the next, or returns an
// error that it got.
func goesOn(info *types.Info, statement ast.Stmt) bool {
	if s, ok := statement.(*ast.IfStmt); ok && s.Else == nil && failed(info, s.Cond) {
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

// failed reports whether cond is err != nil.
func failed(info *types.Info, cond ast.Expr) bool {
	b, ok := ast.Unparen(cond).(*ast.BinaryExpr)

	return ok && b.Op == token.NEQ && info.Types[b.Y].IsNil() && types.Identical(info.TypeOf(b.X), types.Universe.Lookup("error").Type())
}

// jumps reports whether body has a goto, so that its statements don't run in order.
func jumps(body *ast.BlockStmt) bool {
	return slices.ContainsFunc(slices.Collect(ast.Preorder(body)), func(n ast.Node) bool {
		b, ok := n.(*ast.BranchStmt)

		return ok && b.Tok == token.GOTO
	})
}

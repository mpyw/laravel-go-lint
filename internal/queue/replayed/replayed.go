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

	"github.com/mpyw/laravel-go-lint/internal/database/call"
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
	for c := range in.Root().Preorder((*ast.FuncDecl)(nil)) {
		fd := c.Node().(*ast.FuncDecl)
		if fd.Recv == nil || fd.Name.Name != jobtype.Handle || fd.Body == nil {
			continue
		}
		handle := pass.TypesInfo.Defs[fd.Name].(*types.Func)
		if !jobtype.IsWorkflow(handle.Signature().Recv().Type()) || jobtype.Called(pass, handle) || jumps(fd.Body) {
			continue
		}
		h := handler{info: pass.TypesInfo, run: handle.Signature().Params().At(0), flow: handle.Signature().Recv()}
		h.changed = h.changes(fd.Body)
		h.walk(pass, fd.Body.List)
	}
}

// A handler is the Handle method of a workflow.
type handler struct {
	info *types.Info
	// run is its parameter, and flow its receiver.
	run, flow *types.Var
	// changed reports that a field of the workflow may change in it.
	changed bool
}

// A write is a call that may be done again.
type write struct {
	call     *ast.CallExpr
	name     string
	deferred bool
}

// walk reads the statements of a Handle in order, up to the first that may end it for
// another cause than an error.
func (h *handler) walk(pass *analysis.Pass, statements []ast.Stmt) {
	info := h.info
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
			pending = append(pending, h.deferredWrites(d.Call)...)

			continue
		}
		var until, name string
		call := direct(statement)
		if call != nil {
			until, name = suspends(info, call, h.run), h.written(call)
		}
		switch {
		case until == "run.Sleep" || until != "" && !claimed:
			for _, w := range pending {
				report(pass, w, until)
			}
			pending = nil
		case name != "":
			pending = append(pending, write{call: call, name: name})
		case works(info, statement):
			// A step may delete the row, so that the next advance counts none.
			pending = slices.DeleteFunc(pending, func(w write) bool { return counter(w.name) })
		}
		if !goesOn(info, statement) {
			return
		}
	}
}

// deferredWrites are the messages that a deferred call is certain to send: itself, or each
// that the function literal that it calls gets to. A deferred counter runs after what comes
// behind the sleep, which may have deleted its row.
func (h *handler) deferredWrites(deferred *ast.CallExpr) []write {
	if name := h.sent(deferred); name != "" {
		return []write{{deferred, name, true}}
	}
	literal, ok := ast.Unparen(deferred.Fun).(*ast.FuncLit)
	if !ok {
		return nil
	}
	var writes []write
	for _, statement := range literal.Body.List {
		if call := direct(statement); call != nil {
			if name := h.sent(call); name != "" {
				writes = append(writes, write{call, name, true})
			}
		}
		if !goesOn(h.info, statement) {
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

// counter reports whether name, of a write, is that of an Increment or a Decrement.
func counter(name string) bool { return strings.HasSuffix(name, "crement") }

// works reports whether statement calls something, but for the return of an error.
func works(info *types.Info, statement ast.Stmt) bool {
	if s, ok := statement.(*ast.IfStmt); ok && s.Init == nil && fails(info, s) {
		return false
	}

	return slices.ContainsFunc(slices.Collect(ast.Preorder(statement)), func(n ast.Node) bool {
		_, ok := n.(*ast.CallExpr)

		return ok
	})
}

// sent is the name of the message that expr sends, or "".
func (h *handler) sent(expr *ast.CallExpr) string {
	if name := h.written(expr); !counter(name) {
		return name
	}

	return ""
}

// written is the name of the write that expr is, or "". One that may find nothing to write
// the second time, since a step has marked what it wrote to, isn't known to write again.
func (h *handler) written(expr *ast.CallExpr) string {
	fn := typeutil.StaticCallee(h.info, expr)
	if fn == nil {
		return ""
	}
	name := writes[fn.Origin().FullName()]
	c := call.Of(h.info, expr)
	if counter(name) && !h.counts(c) || strings.HasPrefix(name, "notification.") && !h.notifies(c) {
		return ""
	}

	return name
}

// counts reports whether c, an Increment or a Decrement, changes the same rows by the same
// amount each time.
func (h *handler) counts(c call.Call) bool {
	args := c.Args
	one := c.Owner == call.Model
	if one && len(args) > 1 {
		// The model comes before the column.
		args = args[1:]
	}
	if len(args) < 3 {
		// The arguments are the results of one call.
		return false
	}
	if counted, ok := call.Text(h.info, args[1]); !ok || bare(counted) == "id" {
		return false
	}
	amount := h.info.Types[args[2]].Value
	if !h.fixed(args[2]) || amount != nil && constant.Sign(amount) == 0 {
		return false
	}
	if one {
		return h.given(args[0])
	}

	return h.countsByID(c)
}

// countsByID reports whether c, an Increment or a Decrement of a query, counts the rows of
// certain IDs, and nothing else narrows the query. A step may change any other column, in a
// way that isn't seen here, and so may another program. An ID that comes from elsewhere may
// be that of a row without a mark.
func (h *handler) countsByID(c call.Call) bool {
	conditions := 0
	for {
		expr, ok := ast.Unparen(c.Receiver).(*ast.CallExpr)
		if !ok {
			return false
		}
		c = call.Of(h.info, expr)
		switch {
		case (c.Owner == call.Builder || c.Owner == call.Query) && h.byID(c):
			conditions++
		case c.Owner == call.Model && c.Name == "Query":
			return conditions > 0
		case c.Owner == call.DB && c.Name == "Table":
			return conditions > 0 && h.info.Types[c.Args[0]].Value != nil
		default:
			return false
		}
	}
}

// byID reports whether c is a condition that a row has one of certain IDs.
func (h *handler) byID(c call.Call) bool {
	if !slices.Contains([]string{"WhereEq", "Where", "WhereIn"}, c.Name) || len(c.Args) < 2 {
		return false
	}
	if column, ok := call.Text(h.info, c.Args[0]); !ok || bare(column) != "id" {
		return false
	}
	switch c.Name {
	case "WhereEq":
		return h.fixed(c.Args[1])
	case "Where":
		operator, ok := call.Text(h.info, c.Args[1])

		return ok && operator == "=" && h.fixed(c.Args[2])
	}
	ids, ok := ast.Unparen(c.Args[1]).(*ast.CompositeLit)

	return ok && len(ids.Elts) > 0 && !slices.ContainsFunc(ids.Elts, func(id ast.Expr) bool { return !h.fixed(id) })
}

// bare is the name of a column without its table.
func bare(column string) string { return column[strings.LastIndex(column, ".")+1:] }

// notifies reports whether c, a call of the notification package, is certain to have someone
// to notify each time, of the same. A slice, or a number in the notification, may come from
// a query for those without a mark, and then the notification may have no message.
func (h *handler) notifies(c call.Call) bool {
	if len(c.Args) < 3 || slices.ContainsFunc(c.Args[1:], func(arg ast.Expr) bool { return !h.given(arg) }) {
		return false
	}
	literal, ok := ast.Unparen(c.Args[2]).(*ast.CompositeLit)

	return !ok || len(literal.Elts) > 0 || !c.Spread() && !strings.HasSuffix(c.Name, "All")
}

// given reports whether e is the same in each advance: a fixed value, a field of the
// workflow, or a literal of such values, or a pointer to one.
func (h *handler) given(e ast.Expr) bool {
	switch x := ast.Unparen(e).(type) {
	case *ast.UnaryExpr:
		literal, ok := ast.Unparen(x.X).(*ast.CompositeLit)

		return ok && h.given(literal)
	case *ast.CompositeLit:
		return !slices.ContainsFunc(x.Elts, func(element ast.Expr) bool {
			if pair, ok := element.(*ast.KeyValueExpr); ok {
				element = pair.Value
			}

			return !h.given(element)
		})
	}

	return h.fixed(e) || h.field(e)
}

// fixed reports whether e is the same in each advance: a constant, or a text or a number
// that the workflow holds.
func (h *handler) fixed(e ast.Expr) bool {
	t := h.info.Types[e]
	if t.Value != nil {
		return true
	}
	// An element with a key, as in []int{0: 1}, has no type.
	if t.Type == nil {
		return false
	}
	if _, ok := t.Type.Underlying().(*types.Basic); !ok {
		return false
	}
	if conversion, ok := ast.Unparen(e).(*ast.CallExpr); ok && h.info.Types[conversion.Fun].IsType() {
		return h.fixed(conversion.Args[0])
	}

	return h.field(e)
}

// field reports whether e is a field of the workflow that Handle doesn't change, or a part of
// one. What a pointer in it points to may be changed elsewhere.
func (h *handler) field(e ast.Expr) bool {
	selector, ok := ast.Unparen(e).(*ast.SelectorExpr)
	if !ok || h.changed {
		return false
	}
	selection := h.info.Selections[selector]
	if selection == nil || selection.Kind() != types.FieldVal || len(selection.Index()) > 1 {
		return false
	}
	if h.is(selector.X) {
		return true
	}
	_, pointer := h.info.TypeOf(selector.X).Underlying().(*types.Pointer)

	return !pointer && h.field(selector.X)
}

// is reports whether e is the workflow.
func (h *handler) is(e ast.Expr) bool {
	id, ok := ast.Unparen(e).(*ast.Ident)

	return ok && h.info.Uses[id] == h.flow
}

// changes reports whether body may change a field of the workflow: it assigns one or takes
// its address, as a method with a pointer receiver does, or gives a pointer to the workflow
// away.
func (h *handler) changes(body *ast.BlockStmt) bool {
	found := false
	// read are the uses of the workflow for one of its fields.
	read := map[ast.Expr]bool{}
	set := func(e ast.Expr) { found = found || h.part(e) }
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for _, to := range n.Lhs {
				set(to)
			}
		case *ast.IncDecStmt:
			set(n.X)
		case *ast.RangeStmt:
			set(n.Key)
			set(n.Value)
		case *ast.UnaryExpr:
			if n.Op == token.AND {
				set(n.X)
			}
		case *ast.SelectorExpr:
			read[ast.Unparen(n.X)] = true
			if method, ok := h.info.Uses[n.Sel].(*types.Func); ok && isPointer(method.Signature().Recv()) {
				set(n.X)
			}
		case *ast.Ident:
			found = found || h.is(n) && !read[n] && isPointer(h.flow)
		}

		return !found
	})

	return found
}

// part reports whether e is the workflow or a part of it.
func (h *handler) part(e ast.Expr) bool {
	switch x := ast.Unparen(e).(type) {
	case *ast.SelectorExpr:
		return h.part(x.X)
	case *ast.IndexExpr:
		return h.part(x.X)
	case *ast.StarExpr:
		return h.part(x.X)
	case *ast.Ident:
		return h.is(x)
	}

	return false
}

// isPointer reports whether v holds a pointer. A function of a package has no receiver.
func isPointer(v *types.Var) bool {
	if v == nil {
		return false
	}
	_, pointer := v.Type().Underlying().(*types.Pointer)

	return pointer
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
	if s, ok := statement.(*ast.IfStmt); ok && fails(info, s) {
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

// fails reports whether s is if err != nil, and each return in it gives err, or what
// fmt.Errorf makes. Another may end the run without an error, as one for no row left does.
func fails(info *types.Info, s *ast.IfStmt) bool {
	b, ok := ast.Unparen(s.Cond).(*ast.BinaryExpr)
	if !ok || s.Else != nil || b.Op != token.NEQ || !info.Types[b.Y].IsNil() || !types.Identical(info.TypeOf(b.X), types.Universe.Lookup("error").Type()) {
		return false
	}

	return !slices.ContainsFunc(slices.Collect(ast.Preorder(s.Body)), func(n ast.Node) bool {
		result, ok := n.(*ast.ReturnStmt)
		if !ok || len(result.Results) == 0 {
			return ok
		}
		if made, ok := ast.Unparen(result.Results[0]).(*ast.CallExpr); ok {
			fn := typeutil.StaticCallee(info, made)

			return fn == nil || fn.FullName() != "fmt.Errorf"
		}

		return types.ExprString(ast.Unparen(result.Results[0])) != types.ExprString(ast.Unparen(b.X))
	})
}

// jumps reports whether body has a goto, so that its statements don't run in order.
func jumps(body *ast.BlockStmt) bool {
	return slices.ContainsFunc(slices.Collect(ast.Preorder(body)), func(n ast.Node) bool {
		b, ok := n.(*ast.BranchStmt)

		return ok && b.Tok == token.GOTO
	})
}

// Package paged reports the writes in a loop over Chunk that take rows out of what
// the query matches, such as
//
//	for posts, err := range model.Query[Post]().WhereEq("notified", false).Chunk(ctx, 100) {
//		for i := range posts {
//			model.Update(ctx, &posts[i], db.Values{"notified": true})
//		}
//	}
//
// Chunk reads each page with an offset (db/read.go:1137, model/query.go:757), so a
// page skips as many rows as the last one took out of the match. Nothing fails, and
// a table with fewer rows than a page passes. ChunkByID filters past the last key
// instead. Line numbers are those of go.laravel.com v0.5.0.
//
// A write counts only when it takes the page's own row out of the match for certain:
// a delete of it, or an update of a column that a condition of the query compares
// with a constant, or with NULL, to a value that no longer passes. Both must have the
// same context, since another may be of another database, or of a transaction that is
// rolled back.
//
// Nor may the loop do anything after the write but what is certain to put no row back.
// Any later write may do so, also one of another table: a hook or a listener of its
// model, a trigger, a view, or a partition reaches the query's. So only calls that write
// nothing are certain.
package paged

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"maps"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/database/call"
	"github.com/mpyw/laravel-go-lint/internal/typename"
	"github.com/mpyw/laravel-go-lint/internal/variable"
)

const (
	report = "Chunk skips rows here, since this write takes rows out of its query, which moves the next page"
	fix    = ": range over ChunkByID"
)

// Run reports each such write in each loop over Chunk.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	r := reader{
		info:   pass.TypesInfo,
		values: assigned(pass.TypesInfo, in),
		bodies: map[*types.Func]*ast.BlockStmt{},
	}
	in.Preorder([]ast.Node{(*ast.FuncDecl)(nil)}, func(n ast.Node) {
		decl := n.(*ast.FuncDecl)
		if fn, ok := pass.TypesInfo.Defs[decl.Name].(*types.Func); ok && decl.Body != nil {
			r.bodies[fn] = decl.Body
		}
	})
	in.WithStack([]ast.Node{(*ast.RangeStmt)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		if push && !slices.ContainsFunc(stack[:len(stack)-1], isLoop) {
			// A loop around this one may run it again, until no row is left.
			r.loop(pass, n.(*ast.RangeStmt), stack)
		}

		return true
	})
}

func isLoop(n ast.Node) bool {
	switch n.(type) {
	case *ast.ForStmt, *ast.RangeStmt:
		return true
	}

	return false
}

type reader struct {
	info *types.Info
	// values are what each variable of the package is given, nil for one that
	// isn't a value written for it, such as a range's.
	values map[types.Object][]ast.Expr
	// bodies are those of the functions that the package declares.
	bodies map[*types.Func]*ast.BlockStmt
}

// assigned reads what the package gives its variables.
func assigned(info *types.Info, in *inspector.Inspector) map[types.Object][]ast.Expr {
	values := map[types.Object][]ast.Expr{}
	add := func(to ast.Expr, value ast.Expr) {
		if name, ok := ast.Unparen(to).(*ast.Ident); ok {
			if v := info.ObjectOf(name); v != nil {
				values[v] = append(values[v], value)
			}
		}
	}
	in.Preorder([]ast.Node{(*ast.AssignStmt)(nil), (*ast.ValueSpec)(nil), (*ast.RangeStmt)(nil)}, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.RangeStmt:
			if n.Tok == token.ASSIGN {
				add(n.Key, nil)
				add(n.Value, nil)
			}
		case *ast.AssignStmt:
			for i, to := range n.Lhs {
				if len(n.Lhs) == len(n.Rhs) {
					add(to, n.Rhs[i])
				} else {
					add(to, nil)
				}
			}
		case *ast.ValueSpec:
			for i, name := range n.Names {
				if len(n.Names) == len(n.Values) {
					add(name, n.Values[i])
				} else {
					add(name, nil)
				}
			}
		}
	})

	return values
}

// A query is a chain of the methods of a query, from what it starts at.
type query struct {
	links []call.Call
	// owner is call.Builder or call.Query.
	owner string
	// model is T of model.Query[T], and table is the name that db.Table is given.
	model types.Type
	table string
}

// chain reads e as a query that starts at model.Query or at db.Table.
func (r reader) chain(e ast.Expr, seen map[types.Object]bool) (query, bool) {
	var links []call.Call
	for {
		switch expr := ast.Unparen(e).(type) {
		case *ast.Ident:
			v := r.info.Uses[expr]
			if v == nil || seen[v] || len(r.values[v]) != 1 || r.values[v][0] == nil {
				return query{}, false
			}
			seen[v] = true
			q, ok := r.chain(r.values[v][0], seen)
			q.links = append(q.links, reversed(links)...)

			return q, ok
		case *ast.CallExpr:
			c := call.Of(r.info, expr)
			switch {
			case c.Owner == call.Builder || c.Owner == call.Query:
				links = append(links, c)
				e = c.Receiver
			case c.Owner == call.Model && c.Name == "Query":
				model := r.info.TypeOf(expr).(*types.Pointer).Elem().(*types.Named).TypeArgs().At(0)

				return query{reversed(links), call.Builder, model, ""}, true
			case c.Owner == call.DB && c.Name == "Table":
				name, ok := call.Text(r.info, c.Args[0])

				return query{reversed(links), call.Query, nil, name}, ok
			default:
				return query{}, false
			}
		default:
			return query{}, false
		}
	}
}

func reversed(links []call.Call) []call.Call {
	slices.Reverse(links)

	return links
}

// kept reports whether a method of a query leaves it a plain select of rows of one
// table, so that a row that is deleted leaves the match. Select may give the ID of
// another table's row, or leave out a column that model.Update compares.
func kept(name string) bool {
	return slices.ContainsFunc([]string{"Where", "OrWhere", "Has", "OrHas", "DoesntHave", "OrDoesntHave", "OrderBy", "With"}, func(prefix string) bool {
		return strings.HasPrefix(name, prefix)
	}) || name == "Latest" || name == "Oldest"
}

// loop reads a loop over the pages of Chunk, which stack leads to.
func (r reader) loop(pass *analysis.Pass, loop *ast.RangeStmt, stack []ast.Node) {
	expr, ok := ast.Unparen(loop.X).(*ast.CallExpr)
	if !ok {
		return
	}
	c := call.Of(r.info, expr)
	if c.Name != "Chunk" || c.Owner != call.Builder && c.Owner != call.Query {
		return
	}
	page, ok := loop.Key.(*ast.Ident)
	if !ok || r.info.Defs[page] == nil {
		return
	}
	q, ok := r.chain(c.Receiver, map[types.Object]bool{})
	if !ok || slices.ContainsFunc(q.links, func(l call.Call) bool { return !kept(l.Name) }) || r.leaves(loop.Body) {
		return
	}
	ctx := r.context(pass, c.Args[0], stack)
	b := body{reader: r, query: q, ctx: ctx, page: r.info.Defs[page], rows: map[types.Object]bool{}, pointers: map[types.Object]bool{}}
	if ctx == nil || len(r.values[b.page]) > 0 {
		// The page is given other rows.
		return
	}
	b.read(loop.Body)
	b.unsure = b.unsureIn(loop.Body, nil)
	message := report
	if !slices.ContainsFunc(q.links, b.reorders) {
		message += fix
	}
	ast.Inspect(loop.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
			// It may run after the loop.
			return false
		case *ast.CallExpr:
			if b.leaves(n) {
				pass.ReportRangef(n, "%s", message)
			}
		}

		return true
	})
}

// context gives the variable that e, the context of the loop that stack leads to,
// names, or nil when it isn't one, or may be another context during the loop.
func (r reader) context(pass *analysis.Pass, e ast.Expr, stack []ast.Node) *types.Var {
	name, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return nil
	}
	v, ok := r.info.Uses[name].(*types.Var)
	if !ok {
		return nil
	}
	if v.Parent() == pass.Pkg.Scope() {
		if v.Exported() || slices.ContainsFunc(pass.Files, func(f *ast.File) bool { return variable.Changed(r.info, f, v) }) {
			return nil
		}

		return v
	}
	changed := variable.Changed(r.info, stack[len(stack)-1], v)
	ast.Inspect(stack[1], func(n ast.Node) bool {
		// The loop may call a function that is written before it.
		if literal, ok := n.(*ast.FuncLit); ok && !slices.Contains(stack, n) {
			changed = changed || variable.Changed(r.info, literal, v)
		}

		return !changed
	})
	if changed {
		return nil
	}

	return v
}

// leaves reports whether the body may stop before the next page, as with break, or a
// return that isn't for an error.
func (r reader) leaves(block *ast.BlockStmt) bool {
	found := false
	var failures []*ast.BlockStmt
	ast.Inspect(block, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.IfStmt:
			if r.failed(n.Cond) {
				failures = append(failures, n.Body)
			}
		case *ast.BranchStmt:
			found = found || n.Tok == token.BREAK || n.Tok == token.GOTO
		case *ast.ReturnStmt:
			found = found || !slices.ContainsFunc(failures, func(b *ast.BlockStmt) bool {
				return b.Pos() <= n.Pos() && n.End() <= b.End()
			})
		}

		return !found
	})

	return found
}

// failed reports whether e is err != nil.
func (r reader) failed(e ast.Expr) bool {
	binary, ok := ast.Unparen(e).(*ast.BinaryExpr)

	return ok && binary.Op == token.NEQ && r.info.Types[binary.Y].IsNil() &&
		isError(r.info.TypeOf(binary.X))
}

// A body is the body of one loop.
type body struct {
	reader
	query query
	// ctx is the variable of the context that Chunk is given.
	ctx *types.Var
	// page is the variable of the page, and rows are those of its rows. pointers are
	// the rows that hold the address of one, as p := &posts[i] does.
	page           types.Object
	rows, pointers map[types.Object]bool
	// touched are the places that may change a field of a row, and moved those
	// that may make it another row.
	touched, moved []ast.Node
	// unsure are the ends of what may put a row back, when it has run.
	unsure []token.Pos
}

// read finds the rows of the page, and what the loop does with them.
func (b *body) read(block *ast.BlockStmt) {
	// harmless are the uses of the page and the addresses of a row that change nothing.
	harmless := map[ast.Node]bool{}
	// kept are the arguments of functions that change fields of a row, and not its ID.
	kept := map[ast.Node]bool{}
	set := func(to ast.Expr) {
		if b.within(to) {
			b.touched = append(b.touched, to)
			if b.identifies(to) {
				b.moved = append(b.moved, to)
			}
		}
	}
	ast.Inspect(block, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.RangeStmt:
			harmless[ast.Unparen(n.X)] = true
			if row, ok := n.Value.(*ast.Ident); ok && b.is(n.X) && b.info.Defs[row] != nil {
				b.rows[b.info.Defs[row]] = true
			}
			if n.Tok == token.ASSIGN {
				set(n.Key)
				set(n.Value)
			}
		case *ast.AssignStmt:
			for i, to := range n.Lhs {
				set(to)
				if name, ok := to.(*ast.Ident); ok && n.Tok == token.DEFINE && len(n.Lhs) == len(n.Rhs) {
					b.name(name, n.Rhs[i], harmless)
				}
			}
		case *ast.IncDecStmt:
			set(n.X)
		case *ast.IndexExpr:
			harmless[ast.Unparen(n.X)] = true
		case *ast.CallExpr:
			b.called(n, harmless, kept)
		case *ast.StarExpr:
			harmless[ast.Unparen(n.X)] = true
		case *ast.UnaryExpr:
			if n.Op == token.AND && b.within(n.X) && !harmless[n] {
				b.touched = append(b.touched, n)
				// Who has the address may make the row another one.
				if b.identifies(n.X) && !kept[n] {
					b.moved = append(b.moved, n)
				}
			}
		case *ast.SelectorExpr:
			harmless[ast.Unparen(n.X)] = true
			// A method with a pointer receiver takes the row's address.
			if method, ok := b.info.Uses[n.Sel].(*types.Func); ok && b.within(n.X) && isPointer(method.Signature().Recv().Type()) {
				b.touched = append(b.touched, n)
				if b.identifies(n.X) {
					b.moved = append(b.moved, n)
				}
			}
		case *ast.Ident:
			if (b.is(n) || b.pointer(n)) && !harmless[n] {
				b.touched = append(b.touched, n)
				if !kept[n] {
					b.moved = append(b.moved, n)
				}
			}
		}

		return true
	})
}

// identifies reports whether e, a row or a part of one, holds the row's ID.
func (b *body) identifies(e ast.Expr) bool {
	if field, ok := ast.Unparen(e).(*ast.SelectorExpr); ok && field.Sel.Name == "ID" {
		return true
	}
	id, _, _ := types.LookupFieldOrMethod(b.info.TypeOf(e), true, nil, "ID")

	return b.row(e) || id != nil
}

// name reads name := value. A variable that is given a row, or its address, and nothing
// else, is a row too.
func (b *body) name(name *ast.Ident, value ast.Expr, harmless map[ast.Node]bool) {
	v := b.info.Defs[name]
	if v == nil || len(b.values[v]) != 1 || !b.row(value) {
		return
	}
	b.rows[v] = true
	if isPointer(v.Type()) {
		b.pointers[v] = true
		harmless[ast.Unparen(value)] = true
	}
}

// called finds the arguments that a call in the loop leaves as they are.
func (b *body) called(expr *ast.CallExpr, harmless, kept map[ast.Node]bool) {
	if name, ok := ast.Unparen(expr.Fun).(*ast.Ident); ok && b.info.Uses[name] == types.Universe.Lookup("len") {
		harmless[ast.Unparen(expr.Args[0])] = true
	}
	c := call.Of(b.info, expr)
	if c.Owner == call.Model {
		for _, arg := range c.Args {
			kept[ast.Unparen(arg)] = true
		}
	}
	if c.Owner == call.Model && (c.Name == "Update" || c.Name == "Delete") && len(c.Args) > 1 {
		harmless[ast.Unparen(c.Args[1])] = true
	}
}

// unsureIn gives the ends of what may put a row back in code, and in the functions of the
// package that it calls, but for those in seen, which is nil for the loop itself.
func (r reader) unsureIn(code ast.Node, seen map[*types.Func]bool) (ends []token.Pos) {
	ast.Inspect(code, func(n ast.Node) bool {
		unsure := false
		switch n := n.(type) {
		case *ast.CallExpr:
			unsure = !r.quiet(n, seen)
		case *ast.SendStmt:
			// Who receives it may write.
			unsure = true
		case *ast.UnaryExpr:
			// So may who sends it.
			unsure = n.Op == token.ARROW
		case *ast.RangeStmt:
			// So may an iterator, after each turn.
			_, channel := r.info.TypeOf(n.X).Underlying().(*types.Chan)
			made, called := ast.Unparen(n.X).(*ast.CallExpr)
			unsure = channel || r.unread(n.X) || called && isFunc(r.info.TypeOf(n.X)) && !r.quiet(made, maps.Clone(seen))
		case *ast.ForStmt:
			// These run after the body too.
			for _, part := range []ast.Node{n.Cond, n.Post} {
				unsure = unsure || part != nil && len(r.unsureIn(part, seen)) > 0
			}
		}
		if unsure {
			ends = append(ends, n.End())
		}

		return true
	})

	return ends
}

// Packages whose functions write no row, whatever they are given. A log, an email, or a
// text goes to a handler or a transport of the application, which may store it, as a
// Mailable may do anything. One that puts back a row of the loop isn't one of those, and
// most loops that have this mistake log or send something.
var quiet = []string{
	"context", "errors", "log", "log/slog",
	"go.laravel.com/console", "go.laravel.com/crypt", "go.laravel.com/date", "go.laravel.com/hash", "go.laravel.com/lang",
	"go.laravel.com/log", "go.laravel.com/number", "go.laravel.com/numeric", "go.laravel.com/str", "go.laravel.com/tracing",
}

// Packages of the standard library whose functions write no row by themselves, but for
// what they are given, such as an io.Writer. sync isn't one, since it lets others go on.
var local = []string{
	"bufio", "bytes", "cmp", "crypto/sha256", "encoding/base64", "encoding/csv", "encoding/hex", "encoding/json", "fmt", "io",
	"maps", "math", "net/url", "os", "path", "path/filepath", "regexp", "slices", "sort", "strconv", "strings", "sync/atomic",
	"time", "unicode", "unicode/utf8",
}

// Packages of the framework whose functions run no SQL without a context.
var framework = []string{"go.laravel.com", "go.laravel.com/mail", "go.laravel.com/sms", call.DB, call.Model}

// Their functions that are given a context and write no row. The reads run no hook, and
// dispatch no event. db.Select isn't one, since its SQL may write, nor is Commit, which
// runs callbacks.
var reads = []string{
	"Report", "ServicesOf", "Send", "From", "Context",
	"Get", "GetInto", "First", "FirstInto", "Find", "FindInto", "FindMany", "Sole", "SoleInto", "Value", "Pluck", "Exists",
	"Count", "CountDistinct", "Sum", "Avg", "Min", "Max", "Chunk", "ChunkByID", "ChunkByIDDesc", "LazyByID", "LazyByIDDesc",
	"Refresh", "Load", "LoadMany", "LoadMissing", "LoadManyMissing", "LoadCount", "LoadExists",
}

// quiet reports whether expr is certain to put no row back. The functions in seen are
// read already.
func (r reader) quiet(expr *ast.CallExpr, seen map[*types.Func]bool) bool {
	fn, named := typeutil.Callee(r.info, expr).(*types.Func)
	_, literal := ast.Unparen(expr.Fun).(*ast.FuncLit)
	fun := r.info.Types[expr.Fun]
	switch {
	case literal || fun.IsType() || fun.IsBuiltin():
		return true
	case !named:
		// A function in a variable may do anything.
		return false
	}
	if code := r.bodies[fn.Origin()]; code != nil {
		if seen[fn.Origin()] {
			return true
		}
		if seen == nil {
			seen = map[*types.Func]bool{}
		}
		seen[fn.Origin()] = true

		return len(r.unsureIn(code, seen)) == 0
	}

	given := slices.Clone(expr.Args)
	if method, ok := ast.Unparen(expr.Fun).(*ast.SelectorExpr); ok && r.info.Selections[method] != nil {
		given = append(given, method.X)
	}
	switch {
	case slices.ContainsFunc(given, r.unread):
		return false
	case fn.Pkg() == nil || slices.Contains(quiet, fn.Pkg().Path()):
		// The error interface has no package.
		return true
	case slices.Contains(framework, fn.Pkg().Path()):
		return slices.Contains(reads, fn.Name()) || !slices.ContainsFunc(slices.Collect(fn.Signature().Params().Variables()), func(v *types.Var) bool {
			return typename.Is(v.Type(), "context.Context")
		})
	}

	// os.StartProcess and the methods of an os.Process reach another program, and os.Exit
	// ends the loop.
	return slices.Contains(local, fn.Pkg().Path()) && fn.Name() != "Exit" && !strings.Contains(fn.FullName(), "Process") &&
		!slices.ContainsFunc(given, func(e ast.Expr) bool {
			return !isFunc(r.info.TypeOf(e)) && holds(r.info.TypeOf(e), map[types.Type]bool{})
		})
}

// unread reports whether e is a function that may do anything. What a literal does is
// read where it is written, and one that another package makes, as maps.Keys does, does
// no more than the call that gives it.
func (r reader) unread(e ast.Expr) bool {
	switch e := ast.Unparen(e).(type) {
	case *ast.FuncLit:
		return false
	case *ast.CallExpr:
		if fn, named := typeutil.Callee(r.info, e).(*types.Func); named && r.bodies[fn.Origin()] == nil {
			return false
		}
	}

	return isFunc(r.info.TypeOf(e))
}

// holds reports whether a value of t may hold a context or a connection, as an interface
// or a function may.
func holds(t types.Type, seen map[types.Type]bool) bool {
	if seen[t] || isError(t) {
		return false
	}
	seen[t] = true
	switch u := t.Underlying().(type) {
	case *types.Basic:
		return false
	case *types.Struct:
		return slices.ContainsFunc(slices.Collect(u.Fields()), func(f *types.Var) bool { return holds(f.Type(), seen) })
	case *types.Pointer:
		return holds(u.Elem(), seen)
	case *types.Slice:
		return holds(u.Elem(), seen)
	case *types.Array:
		return holds(u.Elem(), seen)
	case *types.Map:
		return holds(u.Key(), seen) || holds(u.Elem(), seen)
	}

	return true
}

func isError(t types.Type) bool { return types.Identical(t, types.Universe.Lookup("error").Type()) }

func isFunc(t types.Type) bool {
	_, ok := t.Underlying().(*types.Signature)

	return ok
}

func isPointer(t types.Type) bool {
	_, ok := types.Unalias(t).(*types.Pointer)

	return ok
}

// within reports whether e is a row of the page, or a part of one.
func (b *body) within(e ast.Expr) bool {
	for {
		if b.row(e) {
			return true
		}
		switch part := ast.Unparen(e).(type) {
		case *ast.SelectorExpr:
			e = part.X
		case *ast.IndexExpr:
			e = part.X
		case *ast.StarExpr:
			e = part.X
		default:
			return false
		}
	}
}

// before reports whether one of nodes comes before the end of expr.
func before(nodes []ast.Node, expr *ast.CallExpr) bool {
	return slices.ContainsFunc(nodes, func(n ast.Node) bool { return n.Pos() < expr.End() })
}

// reorders reports whether l orders the rows by something other than their ID, which
// ChunkByID would drop.
func (b *body) reorders(l call.Call) bool {
	if l.Name == "Latest" || l.Name == "Oldest" {
		return true
	}
	if !strings.HasPrefix(l.Name, "OrderBy") {
		return false
	}
	column, ok := call.Text(b.info, l.Args[0])

	return l.Name != "OrderBy" || !ok || column != "id"
}

// is reports whether e is the page.
func (b *body) is(e ast.Expr) bool {
	name, ok := ast.Unparen(e).(*ast.Ident)

	return ok && b.info.Uses[name] == b.page
}

// pointer reports whether e is a variable that holds the address of a row.
func (b *body) pointer(e ast.Expr) bool {
	name, ok := ast.Unparen(e).(*ast.Ident)

	return ok && b.pointers[b.info.Uses[name]]
}

// row reports whether e is a row of the page, or its address.
func (b *body) row(e ast.Expr) bool {
	switch e := ast.Unparen(e).(type) {
	case *ast.UnaryExpr:
		return e.Op == token.AND && b.row(e.X)
	case *ast.StarExpr:
		return b.row(e.X)
	case *ast.IndexExpr:
		return b.is(e.X)
	case *ast.Ident:
		return b.rows[b.info.Uses[e]]
	}

	return false
}

// leaves reports whether expr takes a row of the page out of what the query matches.
func (b *body) leaves(expr *ast.CallExpr) bool {
	c := call.Of(b.info, expr)
	// The arguments may be one call of several results.
	if c.Name != "Update" && c.Name != "Delete" || len(expr.Args) == 1 && isTuple(b.info.TypeOf(expr.Args[0])) {
		return false
	}
	if name, ok := ast.Unparen(c.Args[0]).(*ast.Ident); !ok || b.info.Uses[name] != b.ctx || before(b.moved, expr) {
		return false
	}
	var values ast.Expr
	switch c.Owner {
	case call.Model:
		if b.query.owner != call.Builder || !b.row(c.Args[1]) {
			return false
		}
		if c.Name == "Update" {
			// Update leaves a column whose field already holds the value.
			if before(b.touched, expr) {
				return false
			}
			// An Updating hook may change the values.
			if updating, _, _ := types.LookupFieldOrMethod(b.query.model, true, nil, "Updating"); updating != nil {
				return false
			}
			values = c.Args[2]
		}
	case b.query.owner:
		q, ok := b.chain(c.Receiver, map[types.Object]bool{})
		if !ok || q.table != b.query.table || !types.Identical(orNil(q.model), orNil(b.query.model)) || len(q.links) != 1 || !b.byID(q.links[0]) {
			return false
		}
		if c.Name == "Update" {
			values = c.Args[1]
		}
	default:
		return false
	}

	return !slices.ContainsFunc(b.unsure, func(end token.Pos) bool { return end > expr.End() }) && (c.Name == "Delete" || b.unmatches(values))
}

// isTuple reports whether t is that of a call of several results.
func isTuple(t types.Type) bool {
	_, ok := t.(*types.Tuple)

	return ok
}

// orNil gives t, or a type for none, so that types.Identical may compare them.
func orNil(t types.Type) types.Type {
	if t == nil {
		return types.Typ[types.UntypedNil]
	}

	return t
}

// byID reports whether l is WhereEq("id", row.ID) or Where("id", "=", row.ID).
func (b *body) byID(l call.Call) bool {
	column, value, ok := b.equality(l)
	if !ok || column != "id" {
		return false
	}
	field, ok := ast.Unparen(value).(*ast.SelectorExpr)

	return ok && field.Sel.Name == "ID" && b.row(field.X)
}

// equality reads l as a condition that a column equals a value.
func (b *body) equality(l call.Call) (column string, value ast.Expr, ok bool) {
	if len(l.Args) < 2 {
		return "", nil, false
	}
	switch l.Name {
	case "WhereEq":
		value = l.Args[1]
	case "Where":
		if operator, ok := call.Text(b.info, l.Args[1]); !ok || operator != "=" {
			return "", nil, false
		}
		value = l.Args[2]
	default:
		return "", nil, false
	}
	column, ok = call.Text(b.info, l.Args[0])

	return column, value, ok
}

// unmatches reports whether values, which an update of a row writes, leave the row
// outside a condition that every row of the query passes.
func (b *body) unmatches(values ast.Expr) bool {
	if slices.ContainsFunc(b.query.links, func(l call.Call) bool {
		// Then a row may match without passing each condition.
		return strings.HasPrefix(l.Name, "OrWhere") || strings.HasPrefix(l.Name, "OrHas") || l.Name == "OrDoesntHave" || l.Name == "WhereRaw"
	}) {
		return false
	}
	written := b.columns(values)

	return slices.ContainsFunc(b.query.links, func(l call.Call) bool { return b.refuses(l, written) })
}

// columns gives what values, a db.Values, is seen to hold for each column.
func (b *body) columns(values ast.Expr) map[string]ast.Expr {
	written := map[string]ast.Expr{}
	if literal, ok := ast.Unparen(values).(*ast.CompositeLit); ok {
		for _, element := range literal.Elts {
			entry := element.(*ast.KeyValueExpr)
			if column, ok := call.Text(b.info, entry.Key); ok {
				written[column] = entry.Value
			}
		}
	}

	return written
}

// refuses reports whether a row that holds written fails l, a condition.
func (b *body) refuses(l call.Call, written map[string]ast.Expr) bool {
	if l.Name == "WhereNull" || l.Name == "WhereNotNull" {
		column, _ := call.Text(b.info, l.Args[0])
		value := written[column]
		if l.Name == "WhereNotNull" {
			return b.info.Types[value].IsNil()
		}

		return value != nil && b.notNull(value)
	}
	column, compared, ok := b.equality(l)

	return ok && differ(b.info.Types[compared].Value, b.info.Types[written[column]].Value)
}

// notNull reports whether value is certain to be written as something other than NULL.
func (b *body) notNull(value ast.Expr) bool {
	if address, ok := ast.Unparen(value).(*ast.UnaryExpr); ok && address.Op == token.AND {
		return true
	}

	return b.info.Types[value].Value != nil || typename.Is(b.info.TypeOf(value), "time.Time")
}

// differ reports whether a column that equals a can't equal b in any database. Text
// is compared without regard to case or to spaces at its end, as some collations do.
func differ(a, b constant.Value) bool {
	if a == nil || b == nil || a.Kind() != b.Kind() {
		return false
	}
	if a.Kind() == constant.String {
		return !strings.EqualFold(strings.TrimRight(constant.StringVal(a), " "), strings.TrimRight(constant.StringVal(b), " "))
	}

	return !constant.Compare(a, token.EQL, b)
}

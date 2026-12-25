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
package paged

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
	"github.com/mpyw/laravel-go-lint/internal/variable"
)

const (
	report = "the next page of Chunk skips rows, since this write takes a row out of what the query matches, and Chunk pages with an offset"
	fix    = ": range over ChunkByID instead"
)

// Run reports each such write in each loop over Chunk.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	r := reader{pass.TypesInfo, assigned(pass.TypesInfo, in)}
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
	b := body{reader: r, query: q, ctx: ctx, page: r.info.Defs[page], rows: map[types.Object]bool{}}
	if ctx == nil || len(r.values[b.page]) > 0 {
		// The page is given other rows.
		return
	}
	b.read(loop.Body)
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
		types.Identical(r.info.TypeOf(binary.X), types.Universe.Lookup("error").Type())
}

// A body is the body of one loop.
type body struct {
	reader
	query query
	// ctx is the variable of the context that Chunk is given.
	ctx *types.Var
	// page is the variable of the page, and rows are those of its rows.
	page types.Object
	rows map[types.Object]bool
	// touched are the places that may change a field of a row, and moved those
	// that may make it another row.
	touched, moved []ast.Node
	// writes are the calls that write a row, or rows of its table, or may do so.
	writes []write
}

// A write is a call that writes rows. One without an Owner calls the value of a
// variable, a field, or an expression, and may write anything.
type write struct {
	call.Call
	at token.Pos
}

// read finds the rows of the page, and what the loop does with them.
func (b *body) read(block *ast.BlockStmt) {
	// harmless are the uses of the page and the addresses of a row that change nothing.
	harmless := map[ast.Node]bool{}
	set := func(to ast.Expr) {
		if b.within(to) {
			b.touched = append(b.touched, to)
			if field, ok := ast.Unparen(to).(*ast.SelectorExpr); b.row(to) || ok && field.Sel.Name == "ID" {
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
			for _, to := range n.Lhs {
				set(to)
			}
		case *ast.IncDecStmt:
			set(n.X)
		case *ast.IndexExpr:
			harmless[ast.Unparen(n.X)] = true
		case *ast.CallExpr:
			b.called(n, harmless)
		case *ast.UnaryExpr:
			if n.Op == token.AND && b.within(n.X) && !harmless[n] {
				b.touched = append(b.touched, n)
			}
		case *ast.SelectorExpr:
			// A method with a pointer receiver takes the row's address.
			if method, ok := b.info.Uses[n.Sel].(*types.Func); ok && b.within(n.X) && isPointer(method.Signature().Recv().Type()) {
				b.touched = append(b.touched, n)
			}
		case *ast.Ident:
			if b.info.Uses[n] == b.page && !harmless[n] {
				b.touched = append(b.touched, n)
			}
		}

		return true
	})
}

// called reads a call in the loop: what it writes, and which of its arguments it
// leaves as they are.
func (b *body) called(expr *ast.CallExpr, harmless map[ast.Node]bool) {
	if name, ok := ast.Unparen(expr.Fun).(*ast.Ident); ok && b.info.Uses[name] == types.Universe.Lookup("len") {
		harmless[ast.Unparen(expr.Args[0])] = true
	}
	c := call.Of(b.info, expr)
	_, named := typeutil.Callee(b.info, expr).(*types.Func)
	_, literal := ast.Unparen(expr.Fun).(*ast.FuncLit)
	fun := b.info.Types[expr.Fun]
	switch {
	case !named && !literal && !fun.IsType() && !fun.IsBuiltin():
		b.writes = append(b.writes, write{call.Call{}, expr.Lparen})
	case c.Owner == call.Model && (c.Name == "Update" || c.Name == "Delete"):
		if len(c.Args) > 1 {
			harmless[ast.Unparen(c.Args[1])] = true
		}
		b.writes = append(b.writes, write{c, expr.Lparen})
	case c.Owner == call.Model && slices.Contains([]string{"Save", "Create", "CreateMany"}, c.Name),
		(c.Owner == call.Builder || c.Owner == call.Query) && strings.HasPrefix(c.Name, "Update"):
		b.writes = append(b.writes, write{c, expr.Lparen})
	}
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

// row reports whether e is a row of the page, or its address.
func (b *body) row(e ast.Expr) bool {
	switch e := ast.Unparen(e).(type) {
	case *ast.UnaryExpr:
		return e.Op == token.AND && b.row(e.X)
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

	later := slices.DeleteFunc(slices.Clone(b.writes), func(w write) bool { return w.at < expr.End() })
	if c.Name == "Delete" {
		return !slices.ContainsFunc(later, b.stores)
	}

	return b.unmatches(values, later)
}

// stores reports whether w may write each column of a row, as model.Create does.
func (b *body) stores(w write) bool {
	if w.Owner != call.Model || w.Name == "Update" || w.Name == "Delete" {
		return w.Owner == ""
	}

	return len(w.Args) < 2 || !b.other(w)
}

// other reports whether w writes rows of another model than the query's. Without one,
// as for a query of db.Table, that isn't known.
func (b *body) other(w write) bool {
	m := b.updated(w)

	return m != nil && b.query.model != nil && !types.Identical(m, b.query.model)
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
// outside a condition that every row of the query passes, and none of later, the
// writes after it, may put it back.
func (b *body) unmatches(values ast.Expr, later []write) bool {
	if slices.ContainsFunc(b.query.links, func(l call.Call) bool {
		// Then a row may match without passing each condition.
		return strings.HasPrefix(l.Name, "OrWhere") || strings.HasPrefix(l.Name, "OrHas") || l.Name == "OrDoesntHave" || l.Name == "WhereRaw"
	}) {
		return false
	}
	written, _ := b.columns(values)

	return slices.ContainsFunc(b.query.links, func(l call.Call) bool {
		return b.refuses(l, written) && !slices.ContainsFunc(later, func(w write) bool { return b.restores(l, w) })
	})
}

// columns gives what values, a db.Values, holds for each column, and false when it
// may hold others.
func (b *body) columns(values ast.Expr) (written map[string]ast.Expr, all bool) {
	literal, ok := ast.Unparen(values).(*ast.CompositeLit)
	if !ok {
		return nil, false
	}
	written, all = map[string]ast.Expr{}, true
	for _, element := range literal.Elts {
		entry := element.(*ast.KeyValueExpr)
		column, ok := call.Text(b.info, entry.Key)
		if all = all && ok; ok {
			written[column] = entry.Value
		}
	}

	return written, all
}

// refuses reports whether a row that holds written fails l, a condition.
func (b *body) refuses(l call.Call, written map[string]ast.Expr) bool {
	column, compared, ok := b.condition(l)
	value := written[column]
	switch {
	case !ok || value == nil:
		return false
	case l.Name == "WhereNotNull":
		return b.info.Types[value].IsNil()
	case l.Name == "WhereNull":
		return b.notNull(value)
	}

	return differ(b.info.Types[compared].Value, b.info.Types[value].Value)
}

// condition reads l as a condition on one column, and gives the value that it is
// compared with, or nil for NULL.
func (b *body) condition(l call.Call) (column string, compared ast.Expr, ok bool) {
	if l.Name == "WhereNull" || l.Name == "WhereNotNull" {
		column, ok = call.Text(b.info, l.Args[0])

		return column, nil, ok
	}

	return b.equality(l)
}

// restores reports whether w, a later write, may let the row pass l again.
func (b *body) restores(l call.Call, w write) bool {
	if w.Name == "Delete" {
		return false
	}
	if w.Name != "Update" || len(w.Args) < 2 {
		// Another update of a query, such as UpdateOrInsert, may write any column.
		return b.stores(w) || w.Owner != call.Model || w.Name == "Update"
	}
	if b.other(w) {
		return false
	}
	columns, all := b.columns(w.Args[len(w.Args)-1])
	column, _, _ := b.condition(l)

	return !all || columns[column] != nil && !b.refuses(l, columns)
}

// updated is the model whose rows w writes, or nil when it isn't known, as for an
// update of db.Table.
func (b *body) updated(w write) types.Type {
	if w.Owner == call.Builder {
		return w.Model()
	}
	if rows, ok := b.info.TypeOf(w.Args[1]).Underlying().(interface{ Elem() types.Type }); ok && w.Owner == call.Model {
		return rows.Elem()
	}

	return nil
}

// notNull reports whether value is certain to be written as something other than NULL.
func (b *body) notNull(value ast.Expr) bool {
	if address, ok := ast.Unparen(value).(*ast.UnaryExpr); ok && address.Op == token.AND {
		return true
	}

	return b.info.Types[value].Value != nil || types.TypeString(types.Unalias(b.info.TypeOf(value)), nil) == "time.Time"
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

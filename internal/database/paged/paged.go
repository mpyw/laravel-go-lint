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
// with a constant, or with NULL, to a value that no longer passes.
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

	"github.com/mpyw/laravel-go-lint/internal/database/call"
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
			r.loop(pass, n.(*ast.RangeStmt))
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
	in.Preorder([]ast.Node{(*ast.AssignStmt)(nil), (*ast.ValueSpec)(nil)}, func(n ast.Node) {
		switch n := n.(type) {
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
// table, so that a row that is deleted leaves the match.
func kept(name string) bool {
	return slices.ContainsFunc([]string{"Where", "OrWhere", "Has", "OrHas", "DoesntHave", "OrDoesntHave", "OrderBy", "With"}, func(prefix string) bool {
		return strings.HasPrefix(name, prefix)
	}) || name == "Latest" || name == "Oldest" || name == "Select"
}

// loop reads a loop over the pages of Chunk.
func (r reader) loop(pass *analysis.Pass, loop *ast.RangeStmt) {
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
	b := body{reader: r, query: q, page: r.info.Defs[page], rows: map[types.Object]bool{}}
	if len(r.values[b.page]) > 0 {
		// The page is given other rows.
		return
	}
	message := report
	if !slices.ContainsFunc(q.links, b.reorders) {
		message += fix
	}
	ast.Inspect(loop.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
			// It may run after the loop.
			return false
		case *ast.RangeStmt:
			if row, ok := n.Value.(*ast.Ident); ok && b.is(n.X) && r.info.Defs[row] != nil {
				b.rows[r.info.Defs[row]] = len(r.values[r.info.Defs[row]]) == 0
			}
		case *ast.AssignStmt:
			b.sets = b.sets || slices.ContainsFunc(n.Lhs, func(to ast.Expr) bool {
				field, ok := ast.Unparen(to).(*ast.SelectorExpr)

				return ok && b.row(field.X)
			})
		case *ast.CallExpr:
			if b.leaves(n) {
				pass.ReportRangef(n, "%s", message)
			}
		}

		return true
	})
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
	// page is the variable of the page, and rows are those of its rows.
	page types.Object
	rows map[types.Object]bool
	// sets reports that the loop assigns a field of a row.
	sets bool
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
	var values ast.Expr
	switch c.Owner {
	case call.Model:
		if b.query.owner != call.Builder || !b.row(c.Args[1]) {
			return false
		}
		if c.Name == "Update" {
			// A field that the loop sets first is one that Update may leave.
			if b.sets {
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

	return c.Name == "Delete" || b.unmatches(values)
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
	literal, ok := ast.Unparen(values).(*ast.CompositeLit)
	if !ok || slices.ContainsFunc(b.query.links, func(l call.Call) bool {
		// Then a row may match without passing each condition.
		return strings.HasPrefix(l.Name, "OrWhere") || strings.HasPrefix(l.Name, "OrHas") || l.Name == "OrDoesntHave" || l.Name == "WhereRaw"
	}) {
		return false
	}
	written := map[string]ast.Expr{}
	for _, element := range literal.Elts {
		entry := element.(*ast.KeyValueExpr)
		if column, ok := call.Text(b.info, entry.Key); ok {
			written[column] = entry.Value
		}
	}

	return slices.ContainsFunc(b.query.links, func(l call.Call) bool {
		if l.Name == "WhereNull" || l.Name == "WhereNotNull" {
			column, ok := call.Text(b.info, l.Args[0])
			value := written[column]
			if !ok || value == nil {
				return false
			}
			if l.Name == "WhereNotNull" {
				return b.info.Types[value].IsNil()
			}

			return b.notNull(value)
		}
		column, compared, ok := b.equality(l)

		return ok && written[column] != nil && differ(b.info.Types[compared].Value, b.info.Types[written[column]].Value)
	})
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

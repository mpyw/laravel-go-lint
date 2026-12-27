// Package doubt tells whether a function is certain to get to a call, whatever the application
// is set up with.
package doubt

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/ast/edge"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/app/removed"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

const configPath = "go.laravel.com/config"

// A doubter tells whether a condition may keep a call from running because of how the
// application is set up. One on the input of the request, or on an error, doesn't.
type doubter struct {
	info *types.Info
	// function is the one around the call, and body what it runs.
	function inspector.Cursor
	body     *ast.BlockStmt
	seen     map[types.Object]bool
}

// On reports whether the node at cur is behind a condition that the application's settings
// may decide, in the function around it, or in no function.
func On(info *types.Info, cur inspector.Cursor) bool {
	d := doubter{info: info, seen: map[types.Object]bool{}}
	for c := range cur.Enclosing((*ast.FuncDecl)(nil), (*ast.FuncLit)(nil)) {
		switch fn := c.Node().(type) {
		case *ast.FuncDecl:
			d.function, d.body = c, fn.Body
		case *ast.FuncLit:
			d.function, d.body = c, fn.Body
		}

		break
	}
	if d.body == nil {
		return true
	}
	for c := cur; c.Parent() != d.function; c = c.Parent() {
		kind, i := c.ParentEdge()
		switch parent := c.Parent().Node().(type) {
		case *ast.IfStmt:
			if (kind == edge.IfStmt_Body || kind == edge.IfStmt_Else) && d.depends(parent.Cond) {
				return true
			}
		case *ast.BinaryExpr:
			if kind == edge.BinaryExpr_Y && d.depends(parent.X) {
				return true
			}
		case *ast.ForStmt:
			if parent.Cond != nil && d.depends(parent.Cond) {
				return true
			}
		case *ast.RangeStmt:
			if kind == edge.RangeStmt_Body && d.depends(parent.X) {
				return true
			}
		case *ast.SwitchStmt:
			if kind == edge.SwitchStmt_Body && d.branches(parent) {
				return true
			}
		case *ast.TypeSwitchStmt, *ast.SelectStmt:
			return true
		case *ast.BlockStmt:
			if slices.ContainsFunc(parent.List[:i], d.leaves) {
				return true
			}
		case *ast.CaseClause:
			if kind == edge.CaseClause_Body && slices.ContainsFunc(parent.Body[:i], d.leaves) {
				return true
			}
		}
	}

	return false
}

// leaves reports whether stmt may leave the block that holds it, for a condition that
// depends on the application.
func (d *doubter) leaves(stmt ast.Stmt) bool {
	leaves, depends := false, false
	ast.Inspect(stmt, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.ReturnStmt, *ast.BranchStmt:
			leaves = true
		case *ast.IfStmt:
			depends = depends || d.depends(n.Cond)
		case *ast.SwitchStmt:
			depends = depends || d.branches(n)
		case *ast.TypeSwitchStmt, *ast.SelectStmt:
			depends = true
		}

		return true
	})

	return leaves && depends
}

// branches reports whether the choice of a case depends on the application.
func (d *doubter) branches(s *ast.SwitchStmt) bool {
	if s.Tag != nil && d.depends(s.Tag) {
		return true
	}

	return slices.ContainsFunc(s.Body.List, func(clause ast.Stmt) bool {
		return slices.ContainsFunc(clause.(*ast.CaseClause).List, func(e ast.Expr) bool {
			// A case is most often a constant.
			return (s.Tag == nil || d.info.Types[e].Value == nil) && d.depends(e)
		})
	})
}

// depends reports whether e may be what it is because of how the application is set up.
func (d *doubter) depends(e ast.Expr) bool {
	e = ast.Unparen(e)
	if d.info.Types[e].Value != nil {
		// A build may choose a constant.
		return true
	}
	if b, ok := e.(*ast.BinaryExpr); ok {
		if b.Op == token.LAND || b.Op == token.LOR {
			return d.depends(b.X) || d.depends(b.Y)
		}
		if d.info.Types[ast.Unparen(b.Y)].IsNil() {
			return d.reads(b.X, true)
		}
	}

	return d.reads(e, false)
}

// reads reports whether e reads the application's own state. With found, only whether e is
// nil matters, as with a user that a function of the program looks up.
func (d *doubter) reads(e ast.Expr, found bool) bool {
	reads := false
	ast.Inspect(e, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			reads = reads || d.asks(n, found)
		case *ast.SelectorExpr:
			// Its field or method says nothing, but for a variable of another package.
			if _, selected := d.info.Selections[n]; !selected {
				reads = reads || d.state(n.Sel, found)
			}
			reads = reads || d.reads(n.X, found)

			return false
		case *ast.Ident:
			reads = reads || d.state(n, found)
		}

		return !reads
	})

	return reads
}

// state reports whether id names a variable that isn't the function's own, or one that is
// given what depends on the application.
func (d *doubter) state(id *ast.Ident, found bool) bool {
	v, ok := d.info.Uses[id].(*types.Var)
	if !ok || types.Identical(v.Type(), types.Universe.Lookup("error").Type()) || d.seen[v] {
		return false
	}
	if removed.Named(v.Type(), configPath) != "" {
		return true
	}
	if fn, ok := d.function.Node().(*ast.FuncDecl); ok && fn.Recv != nil && v.Pos() < fn.Name.Pos() && fn.Pos() <= v.Pos() {
		return true
	}
	if v.Pos() < d.function.Node().Pos() || v.Pos() >= d.function.Node().End() {
		return true
	}
	d.seen[v] = true
	defer delete(d.seen, v)
	reads := false
	is := func(e ast.Expr) bool {
		id, ok := ast.Unparen(e).(*ast.Ident)

		return ok && d.info.ObjectOf(id) == v
	}
	ast.Inspect(d.body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for i, e := range n.Lhs {
				reads = reads || is(e) && d.given(n.Rhs[min(i, len(n.Rhs)-1)], found)
			}
		case *ast.ValueSpec:
			for i, name := range n.Names {
				reads = reads || len(n.Values) > 0 && is(name) && d.given(n.Values[min(i, len(n.Values)-1)], found)
			}
		case *ast.RangeStmt:
			reads = reads || (n.Key != nil && is(n.Key) || n.Value != nil && is(n.Value)) && d.reads(n.X, found)
		}

		return !reads
	})

	return reads
}

// given reports whether a variable that is given e depends on the application. A constant is
// a start value here.
func (d *doubter) given(e ast.Expr, found bool) bool {
	return d.info.Types[e].Value == nil && d.reads(e, found)
}

// plain are the packages of Go whose functions read what they are given.
var plain = []string{"bytes", "cmp", "errors", "fmt", "maps", "math", "net/http", "net/mail", "net/url", "regexp", "slices", "sort", "strconv", "strings", "time", "unicode", "unicode/utf8"}

// asks reports whether a call may give what the application is set up with: any but one of a
// function that reads its arguments alone, or the request.
func (d *doubter) asks(call *ast.CallExpr, found bool) bool {
	if fun := d.info.Types[call.Fun]; fun.IsType() || fun.IsBuiltin() {
		return false
	}
	fn := typeutil.StaticCallee(d.info, call)
	if fn == nil || fn.Pkg() == nil {
		// The Error method of an error is declared in no package.
		return fn == nil && !found
	}
	path := fn.Pkg().Path()
	switch typename.Function(fn.Origin()) {
	case "":
		return !found && !slices.Contains(plain, path)
	case "(*go.laravel.com/web.Request).HasSession", "go.laravel.com/auth.ID":
		return true
	}

	return path == "go.laravel.com" || path == configPath || path == "go.laravel.com/feature"
}

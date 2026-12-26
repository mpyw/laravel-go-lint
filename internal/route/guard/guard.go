// Package guard finds what may guard a route: a middleware that may refuse a
// visitor, such as auth.Authenticate, on the route, or on a router that it is
// registered on.
package guard

import (
	"go/ast"
	"go/types"
	"slices"

	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/route/registration"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

// A Finder finds what may guard the routes of a package. When it can't tell, it
// takes a route for guarded, which leaves it without a report.
type Finder struct {
	info *types.Info
	// values are the expressions that each variable is given.
	values map[*types.Var][]ast.Expr
}

// New reads the variables of a package.
func New(info *types.Info, in *inspector.Inspector) *Finder {
	return &Finder{info, values(info, in)}
}

// A Given is a router that the function From gives to those whose names end in
// To, and whether something that From shows may guard its routes.
type Given struct {
	From, To string
	Guarded  bool
}

func values(info *types.Info, in *inspector.Inspector) map[*types.Var][]ast.Expr {
	found := map[*types.Var][]ast.Expr{}
	give := func(e, value ast.Expr) {
		if id, ok := ast.Unparen(e).(*ast.Ident); ok {
			if v, ok := info.ObjectOf(id).(*types.Var); ok {
				found[v] = append(found[v], value)
			}
		}
	}
	in.Preorder([]ast.Node{(*ast.AssignStmt)(nil), (*ast.ValueSpec)(nil), (*ast.RangeStmt)(nil)}, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for i, e := range n.Lhs {
				give(e, n.Rhs[min(i, len(n.Rhs)-1)])
			}
		case *ast.RangeStmt:
			give(n.Value, n.X)
		case *ast.ValueSpec:
			for i, id := range n.Names {
				if len(n.Values) > 0 {
					give(id, n.Values[min(i, len(n.Values)-1)])
				}
			}
		}
	})

	return found
}

// Function is the name of the declared function around the nodes of stack.
func (g *Finder) Function(stack []ast.Node) string {
	for _, n := range stack {
		if decl, ok := n.(*ast.FuncDecl); ok {
			return g.info.Defs[decl.Name].(*types.Func).FullName()
		}
	}

	return ""
}

// Around reports whether something may guard the route or the router that the
// last node of stack makes: a call around it that is a route's or a router's, as
// Group is, or that is given a router. A route whose call is a part of another
// statement is kept, and may get a middleware later. So may a function literal in
// a variable be given any router. With kept, the last node is a route.
func (g *Finder) Around(stack []ast.Node, kept bool) bool {
	for i, n := range slices.Backward(stack) {
		switch n := n.(type) {
		case *ast.ExprStmt:
			kept = false
		case *ast.FuncLit:
			switch stack[i-1].(type) {
			case *ast.AssignStmt, *ast.ValueSpec:
				return true
			}
		case *ast.CallExpr:
			if g.of(n) != nil && g.guarded(n, map[*types.Var]bool{}) || slices.ContainsFunc(g.routers(n), func(e ast.Expr) bool { return g.guarded(e, map[*types.Var]bool{}) }) {
				return true
			}
		}
	}

	return kept
}

// isRouter reports whether t is a *routing.Router, also through aliases.
func isRouter(t types.Type) bool {
	pointer, ok := types.Unalias(t).(*types.Pointer)

	return ok && typename.Is(pointer.Elem(), "go.laravel.com/routing.Router")
}

// routers are the arguments of a call that are routers.
func (g *Finder) routers(call *ast.CallExpr) []ast.Expr {
	return slices.DeleteFunc(slices.Clone(call.Args), func(e ast.Expr) bool {
		return !isRouter(g.info.TypeOf(e))
	})
}

// of is the router or the route that call calls a method of, or nil.
func (g *Finder) of(call *ast.CallExpr) ast.Expr {
	if _, on := registration.RouterMethod(g.info, call); on != nil {
		return on
	}
	_, on := registration.RouteMethod(g.info, call)

	return on
}

// guarded reports whether a middleware that may be a guard is given to the
// router or the route e, or to one that it is derived from.
func (g *Finder) guarded(e ast.Expr, seen map[*types.Var]bool) bool {
	for {
		call, ok := ast.Unparen(e).(*ast.CallExpr)
		if !ok {
			break
		}
		on := g.of(call)
		if on == nil {
			fn := typeutil.StaticCallee(g.info, call)

			return fn == nil || fn.FullName() != "go.laravel.com/routing.New"
		}
		if ast.Unparen(call.Fun).(*ast.SelectorExpr).Sel.Name == "Middleware" && slices.ContainsFunc(call.Args, g.guard) {
			return true
		}
		e = on
	}
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return true
	}
	v, ok := g.info.Uses[id].(*types.Var)
	if !ok || seen[v] {
		return false
	}
	// A route may get its middleware in another statement, and a list of routers
	// has some that aren't known.
	if !isRouter(v.Type()) {
		return true
	}
	seen[v] = true

	return slices.ContainsFunc(g.values[v], func(e ast.Expr) bool { return g.guarded(e, seen) })
}

// guard reports whether a middleware may refuse a visitor: any but those of the
// framework that ask for no user, such as middleware.Throttle.
func (g *Finder) guard(e ast.Expr) bool {
	t := types.Unalias(g.info.TypeOf(e))
	if pointer, ok := t.(*types.Pointer); ok {
		t = types.Unalias(pointer.Elem())
	}
	named, ok := t.(*types.Named)

	return !ok || named.Obj().Pkg().Path() != "go.laravel.com/middleware" && named.Obj().Pkg().Path() != "go.laravel.com/inertia"
}

// Given is the function that a call gives a router, or that a Group calls with
// its own.
func (g *Finder) Given(call *ast.CallExpr, stack []ast.Node) (Given, bool) {
	fn, _ := typeutil.Callee(g.info, call).(*types.Func)
	if name, _ := registration.RouterMethod(g.info, call); name == "Group" {
		var id *ast.Ident
		switch e := ast.Unparen(call.Args[0]).(type) {
		case *ast.Ident:
			id = e
		case *ast.SelectorExpr:
			id = e.Sel
		}
		fn, _ = g.info.Uses[id].(*types.Func)
	} else if len(g.routers(call)) == 0 {
		return Given{}, false
	}
	if fn == nil {
		return Given{}, false
	}

	return Given{g.Function(stack), called(fn), g.Around(stack, false)}, true
}

// called is the end of the names of the functions that a call of fn may run: for
// a method of an interface, that of any type's.
func called(fn *types.Func) string {
	if recv := fn.Signature().Recv(); recv != nil && types.IsInterface(recv.Type()) {
		return ")." + fn.Name()
	}

	return fn.Origin().FullName()
}

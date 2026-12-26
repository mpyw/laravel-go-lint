// Package outside reports a route that the function of a group registers on a
// router outside the group, as route.Get does in the literal of
// route.Prefix("/admin").Group(func(admin *routing.Router)). Prefix, Middleware,
// and Domain give a derived router and leave the first as it was
// (routing/router.go:250-291), and Group only calls the function with it
// (:346-348). So the route has none of them. Line numbers are those of
// go.laravel.com v0.5.0.
package outside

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

	"github.com/mpyw/laravel-go-lint/internal/route/registration"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

// registers are the methods of *routing.Router that register a route that a
// group's author means to be in the group. A redirect from an old path and a
// fallback for every path may be left out of it on purpose.
var registers = map[string]bool{
	"Get": true, "Post": true, "Put": true, "Patch": true, "Delete": true, "Options": true,
	"Any": true, "Match": true, "Handle": true, "View": true, "Inertia": true,
	"Resource": true, "Singleton": true,
}

// Run reports each such route.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	f := &finder{pass: pass, values: map[*types.Var]ast.Expr{}, assigned: map[*types.Var][]token.Pos{}, own: map[*ast.CallExpr][]ast.Expr{}, whole: map[*ast.CallExpr]bool{}}
	// A package that reads or writes a router through its pointer can change one
	// in place, so that the routers of a variable aren't what its value shows.
	inPlace := false
	in.Preorder([]ast.Node{(*ast.StarExpr)(nil), (*ast.AssignStmt)(nil), (*ast.ValueSpec)(nil), (*ast.RangeStmt)(nil), (*ast.UnaryExpr)(nil), (*ast.ExprStmt)(nil), (*ast.CallExpr)(nil)}, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.StarExpr:
			inPlace = inPlace || typename.Is(pass.TypesInfo.TypeOf(n), routerType)
		case *ast.AssignStmt:
			for i, e := range n.Lhs {
				if id, ok := e.(*ast.Ident); ok && pass.TypesInfo.Defs[id] != nil {
					if len(n.Lhs) == len(n.Rhs) {
						f.values[pass.TypesInfo.Defs[id].(*types.Var)] = n.Rhs[i]
					}
				} else {
					f.assign(e)
				}
			}
		case *ast.ValueSpec:
			if len(n.Names) == len(n.Values) {
				for i, id := range n.Names {
					if v, ok := pass.TypesInfo.Defs[id].(*types.Var); ok {
						f.values[v] = n.Values[i]
					}
				}
			}
		case *ast.RangeStmt:
			f.assign(n.Key)
			f.assign(n.Value)
		case *ast.UnaryExpr:
			if n.Op == token.AND {
				f.assign(n.X)
			}
		case *ast.ExprStmt:
			if _, route := registration.Registering(pass.TypesInfo, n.X); route != nil {
				f.whole[route] = true
			}
		case *ast.CallExpr:
			if name, on := registration.RouterMethod(pass.TypesInfo, n); name == "Group" {
				if literal, parameter := f.literal(n.Args[0]); parameter != nil {
					f.values[parameter] = on
					f.groups = append(f.groups, group{literal, parameter})
				}
			} else if name, on := registration.RouteMethod(pass.TypesInfo, n); name == "Middleware" {
				if _, route := registration.Registering(pass.TypesInfo, on); route != nil {
					f.own[route] = append(f.own[route], n.Args...)
				}
			}
		}
	})
	if inPlace {
		return
	}
	for _, g := range f.groups {
		f.check(g)
	}
}

const routerType = "go.laravel.com/routing.Router"

// A group is a literal that Group is given, with the router that it is called
// with.
type group struct {
	literal   *ast.FuncLit
	parameter *types.Var
}

type finder struct {
	pass *analysis.Pass
	// values has the expression that each variable starts with, and that of the
	// router that each group's parameter is.
	values map[*types.Var]ast.Expr
	// assigned has the places where a variable is set again, or its address
	// taken.
	assigned map[*types.Var][]token.Pos
	// own has the middleware that each route adds itself, by the call that
	// registers it.
	own map[*ast.CallExpr][]ast.Expr
	// whole has the calls whose statement shows all that the route is given. A
	// route that is kept may get the group's middleware elsewhere.
	whole  map[*ast.CallExpr]bool
	groups []group
}

func (f *finder) assign(e ast.Expr) {
	if id, ok := ast.Unparen(e).(*ast.Ident); ok {
		if v, ok := f.pass.TypesInfo.Uses[id].(*types.Var); ok {
			f.assigned[v] = append(f.assigned[v], id.Pos())
		}
	}
}

// literal is the function literal e with the variable of its parameter, nil when
// e is no literal, or doesn't name the router.
func (f *finder) literal(e ast.Expr) (*ast.FuncLit, *types.Var) {
	literal, ok := ast.Unparen(e).(*ast.FuncLit)
	if !ok {
		return nil, nil
	}
	names := literal.Type.Params.List[0].Names
	if len(names) == 0 || names[0].Name == "_" {
		return nil, nil
	}
	v, _ := f.pass.TypesInfo.Defs[names[0]].(*types.Var)

	return literal, v
}

// check reports the routes that the literal of a group registers on a router
// that its own is derived from. The literals in it are left to their own group,
// if they are one: any other may run at another time.
func (f *finder) check(g group) {
	if len(f.assigned[g.parameter]) > 0 || strings.HasSuffix(f.pass.Fset.Position(g.literal.Pos()).Filename, "_test.go") {
		return
	}
	ast.Inspect(g.literal.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			f.route(g, n)
		}

		return true
	})
}

// route reports call when it registers a route on a variable from which the
// group's router is derived, with a prefix, a middleware, or a domain between.
func (f *finder) route(g group, call *ast.CallExpr) {
	name, on := registration.RouterMethod(f.pass.TypesInfo, call)
	if !registers[name] || !f.whole[call] {
		return
	}
	id, ok := ast.Unparen(on).(*ast.Ident)
	if !ok {
		return
	}
	v, ok := f.pass.TypesInfo.Uses[id].(*types.Var)
	if !ok {
		return
	}
	lost, middleware, first, ok := f.between(g.parameter, v)
	if !ok || len(lost) == 0 || f.shares(middleware, f.own[call]) {
		return
	}
	// The variable must still be the router that the group's is derived from.
	for _, at := range f.assigned[v] {
		if at >= first {
			return
		}
	}
	what, it := "this route gets", "it is"
	if name == "Resource" || name == "Singleton" {
		what, it = "these routes get", "they are"
	}
	f.pass.ReportRangef(id, "%s none of the group's %s, since %s registered on %s, not on %s: register on %s, or move this out of the Group",
		what, list(lost), it, id.Name, g.parameter.Name(), g.parameter.Name())
}

// shares reports whether a route's own middleware may be one of its group's, so
// that the route is outside the group on purpose: they have one type, or that of
// the route's isn't known.
func (f *finder) shares(group, own []ast.Expr) bool {
	kind := func(e ast.Expr) types.Type {
		t := types.Unalias(f.pass.TypesInfo.TypeOf(e))
		if pointer, ok := t.(*types.Pointer); ok {
			t = pointer.Elem()
		}

		return t
	}

	return slices.ContainsFunc(own, func(e ast.Expr) bool {
		t := kind(e)
		_, spread := t.Underlying().(*types.Slice)

		return spread || types.IsInterface(t) || slices.ContainsFunc(group, func(e ast.Expr) bool {
			return types.IsInterface(kind(e)) || types.Identical(kind(e), t)
		})
	})
}

// between are what the router of the variable from adds to that of to, by the
// calls that derive it, the middleware among it, and the first place where that
// derivation starts. It is false when from isn't shown to be derived from to.
func (f *finder) between(from, to *types.Var) (lost map[string]bool, middleware []ast.Expr, first token.Pos, ok bool) {
	lost = map[string]bool{}
	at := f.values[from]
	for {
		switch e := ast.Unparen(at).(type) {
		case *ast.Ident:
			v, isVar := f.pass.TypesInfo.Uses[e].(*types.Var)
			if !isVar {
				return nil, nil, 0, false
			}
			if v == to {
				return lost, middleware, e.Pos(), true
			}
			if len(f.assigned[v]) > 0 {
				return nil, nil, 0, false
			}
			at = f.values[v]
		case *ast.CallExpr:
			name, on := registration.RouterMethod(f.pass.TypesInfo, e)
			switch {
			case name == "":
				return nil, nil, 0, false
			case name == "Middleware" && len(e.Args) > 0 && !e.Ellipsis.IsValid():
				lost["middleware"] = true
				middleware = append(middleware, e.Args...)
			case name == "Prefix":
				if prefix, ok := registration.Text(f.pass.TypesInfo, e.Args[0]); ok && strings.Trim(prefix, "/") != "" {
					lost["prefix"] = true
				}
			case name == "Domain":
				if domain, ok := registration.Text(f.pass.TypesInfo, e.Args[0]); ok && domain != "" {
					lost["domain"] = true
				}
			}
			at = on
		default:
			// A parameter of a function, a field, or a variable that no value
			// is written for.
			return nil, nil, 0, false
		}
	}
}

// list names what a route loses, in one order.
func list(lost map[string]bool) string {
	var names []string
	for _, name := range []string{"domain", "prefix", "middleware"} {
		if lost[name] {
			names = append(names, name)
		}
	}
	if len(names) == 1 {
		return names[0]
	}

	return fmt.Sprintf("%s and %s", strings.Join(names[:len(names)-1], ", "), names[len(names)-1])
}

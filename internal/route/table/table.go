// Package table reads the routes that are certain to be registered on one
// router table of go.laravel.com/routing: those that the statements of one
// function register one after the other, with every part a constant.
package table

import (
	"go/ast"
	"go/token"
	"go/types"
	"net/http"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/route/registration"
	"github.com/mpyw/laravel-go-lint/internal/route/uri"
)

// A Table is routes of one router table, in the order of their
// registration. A run that registers one has registered all those before it.
// The router table may have more routes than these.
type Table struct {
	Routes []*Route
}

// A Route is a route whose path, domain, redirect, and constraints the
// framework accepts. The router that a function is given may add a prefix to
// the path, one to the name, and a domain when the route has none. The
// fields don't have those.
type Route struct {
	// Methods are in upper case, and empty for every method.
	Methods []string
	Domain  string
	URI     string
	// Redirect is whether the route is a redirect, which answers every method though its
	// call doesn't say so.
	Redirect bool
	// Name is the full name, "" when the route has none or it isn't a
	// constant.
	Name string
	// Path is the argument that holds the route's own path, and Named the
	// one that holds its own name, nil for none and for one that isn't a
	// constant.
	Path, Named ast.Expr
	// Needs are the parameters that a URL of the route can't leave out, those
	// of the path first. A prefix or a domain that the router adds may have
	// more.
	Needs []string
	// Router is the variable whose first value, such as the argument of the
	// function, gives the router all that the fields don't have. It is nil for
	// a router that the function gets in another way.
	Router *types.Var
}

// String formats the route as the framework's Route.String does
// (routing/router.go:429-436).
func (r *Route) String() string {
	methods := "ANY"
	if len(r.Methods) > 0 {
		methods = strings.Join(r.Methods, "|")
	}

	return methods + " " + r.Domain + r.URI
}

// Whole has the parameters of each route, by the call that registers it, whose
// router the function makes with routing.New. No other prefix or domain adds
// to them. The framework accepts the route, unless one of its constraints is
// on a parameter that it lacks.
type Whole map[*ast.CallExpr][]string

// Of returns the tables that the functions of a package register routes on,
// and the routes whose parameters are all known. Two routers have one table
// only when the same function derives them from one router.
func Of(pass *analysis.Pass) ([]*Table, Whole) {
	w := &walk{info: pass.TypesInfo, whole: Whole{}, inlined: map[*ast.FuncLit]bool{}, routers: map[*types.Var]*router{}, lost: map[*types.Var]bool{}}
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	// A package that reads or writes a router through its pointer, as in
	// *route = *route.Prefix("/admin"), can change one in place, and any
	// variable may hold it. Nothing else in the package can: a router's
	// fields aren't exported.
	inPlace := false
	in.Preorder([]ast.Node{(*ast.StarExpr)(nil)}, func(n ast.Node) {
		inPlace = inPlace || types.TypeString(types.Unalias(pass.TypesInfo.TypeOf(n.(ast.Expr))), nil) == routerType
	})
	if inPlace {
		return nil, nil
	}
	in.Preorder([]ast.Node{(*ast.FuncDecl)(nil), (*ast.FuncLit)(nil)}, func(n ast.Node) {
		var body *ast.BlockStmt
		switch n := n.(type) {
		case *ast.FuncDecl:
			body = n.Body
		case *ast.FuncLit:
			if !w.inlined[n] {
				body = n.Body
			}
		}
		if body != nil {
			w.function = n
			w.block(body)
		}
	})

	return w.tables, w.whole
}

const (
	routerType = "go.laravel.com/routing.Router"
	newRouter  = "go.laravel.com/routing.New"
)

// A router is what is known of a *routing.Router: its table, and what it
// adds to the routes registered on it. It is whole when it adds nothing else.
type router struct {
	table                 *Table
	prefix, names, domain string
	whole                 bool
	// from is the variable whose first value the router is, or is derived
	// from.
	from *types.Var
}

// A walk follows the statements of one function after the other. It enters a
// block, and the literal that a Group is given, which run once where they
// are written. Any other statement may run many times or not at all, so the
// walk only looks for the variables that it may set.
type walk struct {
	info   *types.Info
	tables []*Table
	whole  Whole
	// function is the one that the walk is in, and inlined are the literals
	// of the groups that it has entered.
	function ast.Node
	inlined  map[*ast.FuncLit]bool
	// routers are the values of the function's variables at this statement.
	// lost are the variables that another statement than the ones the walk
	// follows may set.
	routers map[*types.Var]*router
	lost    map[*types.Var]bool
}

// block follows a block, and reports whether it surely reaches the end. What
// comes after a statement that may leave the function may not run, but it may
// still set a variable.
func (w *walk) block(block *ast.BlockStmt) bool {
	for i, stmt := range block.List {
		if !w.statement(stmt) {
			for _, rest := range block.List[i+1:] {
				w.skip(rest)
			}

			return false
		}
	}

	return true
}

// statement follows one statement, and reports whether the next one surely
// runs after it.
func (w *walk) statement(stmt ast.Stmt) bool {
	switch stmt := stmt.(type) {
	case *ast.BlockStmt:
		return w.block(stmt)
	case *ast.AssignStmt:
		w.assign(stmt)

		return true
	case *ast.ExprStmt:
		if call, ok := ast.Unparen(stmt.X).(*ast.CallExpr); ok {
			if !w.group(call) {
				w.skip(call)
				w.route(call)
			}

			return true
		}
	}

	return w.skip(stmt)
}

// skip marks the variables that a node may set as lost, now or when a
// function literal in it runs. It reports whether the function surely goes
// on after the node.
func (w *walk) skip(n ast.Node) bool {
	goesOn := true
	ast.Inspect(n, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			w.skip(n.Body)

			return false
		case *ast.ReturnStmt:
			goesOn = false
		case *ast.BranchStmt:
			goesOn = goesOn && n.Tok != token.GOTO
		case *ast.AssignStmt:
			w.lose(n.Lhs...)
		case *ast.RangeStmt:
			w.lose(n.Key, n.Value)
		case *ast.UnaryExpr:
			if n.Op == token.AND {
				w.lose(n.X)
			}
		}

		return true
	})

	return goesOn
}

func (w *walk) lose(exprs ...ast.Expr) {
	for _, e := range exprs {
		if v := w.variable(e); v != nil {
			w.lost[v] = true
		}
	}
}

// variable is the variable that e names, or nil for any other expression.
func (w *walk) variable(e ast.Expr) *types.Var {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return nil
	}
	v, _ := w.info.ObjectOf(id).(*types.Var)

	return v
}

// assign sets the variables of an assignment to the routers it gives them.
func (w *walk) assign(stmt *ast.AssignStmt) {
	// One call may give several values. The walk can't read any of them.
	values := make([]*router, len(stmt.Lhs))
	for i := range values {
		values[i] = &router{table: &Table{}}
	}
	for i, e := range stmt.Rhs {
		w.skip(e)
		values[i] = w.router(e)
	}
	for i, e := range stmt.Lhs {
		if v := w.variable(e); v != nil {
			w.routers[v] = values[i]
		}
	}
}

// router reads the router that e gives. When the walk can't tell, it is one
// of a new table. A variable of the function keeps it until the function
// sets the variable again. One from outside may change between two uses, and
// so may the router that a struct embeds, whose methods the struct has, so
// each use gives a new one.
func (w *walk) router(e ast.Expr) *router {
	unknown := &router{table: &Table{}}
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		v := w.variable(e)
		if v == nil || types.TypeString(types.Unalias(v.Type()), nil) != "*"+routerType || w.lost[v] || v.Pos() < w.function.Pos() || v.Pos() >= w.function.End() {
			return unknown
		}
		if w.routers[v] == nil {
			unknown.from = v
			w.routers[v] = unknown
		}

		return w.routers[v]
	}

	name, on := registration.RouterMethod(w.info, call)
	if name == "" {
		fn := typeutil.StaticCallee(w.info, call)
		unknown.whole = fn != nil && fn.FullName() == newRouter

		return unknown
	}
	// Each method of a router that gives a router gives a copy of the same
	// table (routing/router.go:350-352). Only these three set what is read
	// here.
	scoped := *w.router(on)
	if name != "Prefix" && name != "Name" && name != "Domain" {
		return &scoped
	}
	value, ok := registration.Text(w.info, call.Args[0])
	switch {
	case !ok:
		return unknown
	case name == "Prefix":
		scoped.prefix = uri.Joined(scoped.prefix, value)
	case name == "Name":
		scoped.names += value
	case value == "":
		// It drops a domain that the function may not know of.
		return unknown
	default:
		scoped.domain = value
	}

	return &scoped
}

// group follows the literal of a call of Group, which runs it once, with the
// call's router (routing/router.go:346-348). It returns false for any other
// call.
func (w *walk) group(call *ast.CallExpr) bool {
	name, on := registration.RouterMethod(w.info, call)
	if name != "Group" {
		return false
	}
	fn, ok := ast.Unparen(call.Args[0]).(*ast.FuncLit)
	if !ok {
		return false
	}
	w.skip(on)
	for _, parameter := range fn.Type.Params.List[0].Names {
		w.routers[w.variable(parameter)] = w.router(on)
	}
	w.inlined[fn] = true
	w.block(fn.Body)

	return true
}

// route adds the route that call registers, when the framework accepts it by
// itself. The methods of *routing.Route change the route in place. Of them,
// only Name sets the name, where the last one counts, and only Where can make
// the framework reject the route.
func (w *walk) route(call *ast.CallExpr) {
	var named ast.Expr
	var restricted []string
	for {
		name, on := registration.RouteMethod(w.info, call)
		if name == "" {
			break
		}
		if name == "Name" && named == nil {
			named = call.Args[0]
		}
		if name == "Where" {
			// One that isn't a constant is "", which no route has.
			parameter, _ := registration.Text(w.info, call.Args[0])
			restricted = append(restricted, parameter)
		}
		var ok bool
		if call, ok = ast.Unparen(on).(*ast.CallExpr); !ok {
			return
		}
	}

	r, ok := registration.Of(w.info, call)
	// The framework keeps the fallbacks and their names apart from the other
	// routes (routing/table.go:43-47).
	if !ok || r.Method == "Fallback" {
		return
	}
	methods, ok := w.methods(r.Method, call)
	if !ok {
		return
	}
	on := w.router(r.Router)
	added := &Route{Methods: methods, Domain: on.domain, URI: uri.Joined(on.prefix, r.Path), Path: r.At, Router: on.from}
	added.Redirect = r.Method == "Redirect" || r.Method == "PermanentRedirect"
	paths, params, ok := uri.Paths(added.Domain, added.URI)
	if !ok {
		return
	}
	// The first path has every parameter, and the last none of the optional
	// ones. No path has those of the domain, which a URL needs too
	// (urls/urls.go:444-455, :476-480).
	added.Needs = slices.DeleteFunc(slices.Clone(params), func(name string) bool {
		segment := "/{" + name + "}/"

		return strings.Contains(paths[0]+"/", segment) && !strings.Contains(paths[len(paths)-1]+"/", segment)
	})
	if added.Redirect {
		if to, ok := registration.Text(w.info, call.Args[1]); !ok || !uri.Fills(to, params) {
			return
		}
	}
	if on.whole {
		w.whole[call] = params
	}
	if slices.ContainsFunc(restricted, func(name string) bool { return !slices.Contains(params, name) }) {
		return
	}
	if named != nil {
		if name, ok := registration.Text(w.info, named); ok {
			added.Name, added.Named = on.names+name, named
		}
	}
	if len(on.table.Routes) == 0 {
		w.tables = append(w.tables, on.table)
	}
	on.table.Routes = append(on.table.Routes, added)
}

// methods are the HTTP methods of the route that a call of name, a method of
// *routing.Router, registers (routing/router.go:94-231). It returns false
// for a call of Match that doesn't show them.
func (w *walk) methods(name string, call *ast.CallExpr) (methods []string, ok bool) {
	switch name {
	case "Get", "View", "Inertia":
		return []string{http.MethodGet}, true
	case "Any", "Redirect", "PermanentRedirect":
		return nil, true
	case "Handle":
		pattern, _ := registration.Text(w.info, call.Args[0])
		if method, _, ok := strings.Cut(pattern, " "); ok {
			return []string{strings.ToUpper(method)}, true
		}

		return nil, true
	case "Match":
		list, ok := ast.Unparen(call.Args[0]).(*ast.CompositeLit)
		if !ok {
			return nil, w.info.Types[call.Args[0]].IsNil()
		}
		for _, e := range list.Elts {
			method, ok := registration.Text(w.info, e)
			if !ok {
				return nil, false
			}
			methods = append(methods, strings.ToUpper(method))
		}

		return methods, true
	}

	return []string{strings.ToUpper(name)}, true
}

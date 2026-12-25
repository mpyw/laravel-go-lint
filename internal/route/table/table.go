// Package table reads the routes that are certain to be registered on one
// router table of go.laravel.com/routing: those that the statements of one
// function register one after the other, with every part a constant.
package table

import (
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"net/http"
	"slices"
	"strings"

	"go.laravel.com/str"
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
	// fallbacks are the domain and the path of each fallback.
	fallbacks map[[2]string]bool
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

// A Place is where a function registers something: the path and the domain that it shows.
// A function that is given the router doesn't show what that one adds before them. When
// the function makes the router with routing.New, that is nothing, and the place is Whole.
type Place struct {
	Domain, Path string
	// Router is the variable whose first value is the router that the function is
	// given, or nil.
	Router *types.Var
	Whole  bool
}

// A Served is a handler that a route is certain to be registered with.
type Served struct {
	Place
	// Methods are those of the route, as a Route has them.
	Methods []string
	Handler ast.Expr
}

// A Passed is a call that gives a router to the parameter at Index of a function, once.
type Passed struct {
	Place
	Function *types.Func
	Index    int
	// Name is what names the function, in the call or in that of Group.
	Name ast.Expr
}

// Registered is what the functions of a package register on routers.
type Registered struct {
	// Tables are the tables that they register routes on. Two routers have one table
	// only when the same function derives them from one router.
	Tables []*Table
	Whole  Whole
	// Served has the handlers of a Resource too, whose routes Tables doesn't have.
	Served []Served
	Passed []Passed
	// Unanswered are the calls of Fallback whose paths an earlier fallback of
	// the same table has.
	Unanswered []*ast.CallExpr
}

// Of reads what the functions of a package register.
func Of(pass *analysis.Pass) Registered {
	w := &walk{info: pass.TypesInfo, Registered: Registered{Whole: Whole{}}, inlined: map[*ast.FuncLit]bool{}, routers: map[*types.Var]*router{}, lost: map[*types.Var]bool{}}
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
		return Registered{}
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

	return w.Registered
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
	Registered
	info *types.Info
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
				w.resource(call)
				w.pass(call)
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
			for _, e := range n.Lhs {
				// A variable that starts here had no value before, and the walk
				// of the literal that holds it follows it.
				if id, ok := e.(*ast.Ident); !ok || w.info.Defs[id] == nil {
					w.lose(e)
				}
			}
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
	if !ok {
		return
	}
	if r.Method == "Fallback" {
		w.fallback(call, w.router(r.Router))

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
		w.Whole[call] = params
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
		w.Tables = append(w.Tables, on.table)
	}
	on.table.Routes = append(on.table.Routes, added)
	if r.Handler != nil {
		w.serve(on, r.Path, methods, r.Handler)
	}
}

// fallback adds the fallback that call registers on on. It answers the
// router's prefix and every path under it, and the first of a prefix keeps it
// (routing/table.go:159-173).
func (w *walk) fallback(call *ast.CallExpr, on *router) {
	at := [2]string{on.domain, on.prefix}
	if on.table.fallbacks[at] {
		w.Unanswered = append(w.Unanswered, call)

		return
	}
	if on.table.fallbacks == nil {
		on.table.fallbacks = map[[2]string]bool{}
	}
	on.table.fallbacks[at] = true
}

// serve adds a handler that on registers with the path own.
func (w *walk) serve(on *router, own string, methods []string, handler ast.Expr) {
	w.Served = append(w.Served, Served{Place: on.place(own), Methods: methods, Handler: handler})
}

func (r *router) place(own string) Place {
	return Place{Domain: r.domain, Path: uri.Joined(r.prefix, own), Router: r.from, Whole: r.whole}
}

// An action is a route that a Resource or a Singleton registers for the handler in one of
// its fields (routing/resource.go:55-63, :95-102).
type action struct {
	methods []string
	// path follows the name of the resource. A * stands for its parameter.
	path string
}

// actions are the actions of Resource and of Singleton, by their fields.
// TestActionsAreTheFrameworks compares them with the framework's source.
var actions = map[string]map[string]action{
	"Resource": {
		"Index":   {[]string{http.MethodGet}, ""},
		"Create":  {[]string{http.MethodGet}, "/create"},
		"Store":   {[]string{http.MethodPost}, ""},
		"Show":    {[]string{http.MethodGet}, "/*"},
		"Edit":    {[]string{http.MethodGet}, "/*/edit"},
		"Update":  {[]string{http.MethodPut, http.MethodPatch}, "/*"},
		"Destroy": {[]string{http.MethodDelete}, "/*"},
	},
	"Singleton": {
		"Create":  {[]string{http.MethodGet}, "/create"},
		"Store":   {[]string{http.MethodPost}, ""},
		"Show":    {[]string{http.MethodGet}, ""},
		"Edit":    {[]string{http.MethodGet}, "/edit"},
		"Update":  {[]string{http.MethodPut, http.MethodPatch}, ""},
		"Destroy": {[]string{http.MethodDelete}, ""},
	},
}

// resource adds the handlers that a call of Resource or Singleton registers, when it
// shows the resource's name and its fields.
func (w *walk) resource(call *ast.CallExpr) {
	method, on := registration.RouterMethod(w.info, call)
	if actions[method] == nil || len(call.Args) != 2 {
		return
	}
	name, ok := registration.Text(w.info, call.Args[0])
	fields, literal := ast.Unparen(call.Args[1]).(*ast.CompositeLit)
	if !ok || !literal {
		return
	}
	name = strings.Trim(name, "/")
	parameter := ""
	given := map[string]ast.Expr{}
	for _, e := range fields.Elts {
		if field, ok := e.(*ast.KeyValueExpr); ok {
			given[field.Key.(*ast.Ident).Name] = field.Value
		}
	}
	if e := given["Parameter"]; e != nil {
		if parameter, ok = registration.Text(w.info, e); !ok {
			return
		}
	}
	if parameter == "" {
		parameter = strings.ReplaceAll(str.Singular(name), "-", "_")
	}
	router := w.router(on)
	for _, field := range slices.Sorted(maps.Keys(given)) {
		// A field without a handler is skipped.
		if action, ok := actions[method][field]; ok && !w.info.Types[given[field]].IsNil() {
			w.serve(router, "/"+name+strings.Replace(action.path, "*", "{"+parameter+"}", 1), action.methods, given[field])
		}
	}
}

// pass adds the functions that a call gives a router to: the one that it calls, and one
// that Group calls with its router.
func (w *walk) pass(call *ast.CallExpr) {
	if name, on := registration.RouterMethod(w.info, call); name == "Group" {
		if fn := Function(w.info, call.Args[0]); fn != nil {
			w.Passed = append(w.Passed, Passed{w.router(on).place(""), fn, 0, call.Args[0]})
		}

		return
	}
	fn := Function(w.info, call.Fun)
	// A method expression has the receiver among the arguments, and one call may give
	// them all.
	if fn == nil || typeutil.StaticCallee(w.info, call) == nil || len(call.Args) != fn.Signature().Params().Len() {
		return
	}
	for i, e := range call.Args {
		if types.TypeString(types.Unalias(w.info.TypeOf(e)), nil) == "*"+routerType {
			w.Passed = append(w.Passed, Passed{w.router(e).place(""), fn, i, call.Fun})
		}
	}
}

// Function is the function, or the method of a value, that e names, or nil.
func Function(info *types.Info, e ast.Expr) *types.Func {
	id := Named(e)
	if id == nil {
		return nil
	}
	fn, _ := info.Uses[id].(*types.Func)
	if fn == nil {
		return nil
	}

	return fn.Origin()
}

// Named is the identifier that names the function e, or nil.
func Named(e ast.Expr) *ast.Ident {
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		return e
	case *ast.SelectorExpr:
		return e.Sel
	case *ast.IndexExpr:
		return Named(e.X)
	}

	return nil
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

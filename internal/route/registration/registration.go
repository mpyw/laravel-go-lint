// Package registration reads the registrations of routes on a
// *routing.Router, of go.laravel.com/routing, also for package table, and
// reports the constant paths that the framework can't read.
// (*routing.Router).Handler returns an error for such a route, which stops
// the application from booting.
package registration

import (
	"go/ast"
	"go/constant"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/route/uri"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

const (
	router = "(*go.laravel.com/routing.Router)."
	route  = "(*go.laravel.com/routing.Route)."
)

// A method is how a method of *routing.Router registers a route.
type method struct {
	// path is the place of the route's path in the arguments, or -1 for
	// Fallback, whose path is its router's prefix alone.
	path int
	// handler is whether the last argument is the route's web.Handler. The
	// framework rejects a route without one before it reads the path
	// (routing/table.go:191-195).
	handler bool
}

// methods are the methods of *routing.Router that return the route they
// register, which TestMethodsAreTheFrameworks reads from its source.
// Resource and Singleton, which register several, aren't read, nor is
// MountDisk, which is given a prefix.
var methods = map[string]method{
	"Get":               {0, true},
	"Post":              {0, true},
	"Put":               {0, true},
	"Patch":             {0, true},
	"Delete":            {0, true},
	"Options":           {0, true},
	"Any":               {0, true},
	"Match":             {1, true},
	"Handle":            {0, false},
	"Redirect":          {0, false},
	"PermanentRedirect": {0, false},
	"View":              {0, false},
	"Inertia":           {0, false},
	"Fallback":          {-1, true},
}

// A Registration is a call that registers one route.
type Registration struct {
	// Method is the name of the method of *routing.Router that it calls, and
	// Router the router it calls it on.
	Method string
	Router ast.Expr
	// Path is the route's own path, which the argument At holds. For a
	// fallback, it is "/", and At is the call.
	Path string
	At   ast.Expr
	// Handler is the argument that holds the route's web.Handler, or nil for a
	// method that takes none.
	Handler ast.Expr
}

// Of reads call as a registration of a route with a constant path. It
// returns false for any other call, and for a route whose handler is a
// literal nil, which the framework rejects before it reads the path.
func Of(info *types.Info, call *ast.CallExpr) (Registration, bool) {
	name, on := RouterMethod(info, call)
	m, ok := methods[name]
	if !ok || m.handler && info.Types[call.Args[len(call.Args)-1]].IsNil() {
		return Registration{}, false
	}
	// A fallback answers its prefix, joined with "/"
	// (routing/table.go:162).
	own, path := ast.Expr(call), "/"
	if m.path >= 0 {
		// The arguments may be one call of several results, as in
		// Match(route()).
		if m.path >= len(call.Args) {
			return Registration{}, false
		}
		own = call.Args[m.path]
		if path, ok = Text(info, own); !ok {
			return Registration{}, false
		}
		if name == "Handle" {
			path = handled(path)
		}
	}

	r := Registration{Method: name, Router: on, Path: path, At: own}
	if m.handler {
		r.Handler = call.Args[len(call.Args)-1]
	}

	return r, true
}

// Run reports each registration whose constant path, with the constant
// prefixes written before it in the same expression, has a problem. No
// router can serve such a route, so where the call is, and whether it runs,
// doesn't matter.
//
// The report leaves out the start of the framework's line, such as
// "routes/web.go:12: GET /admin/users/user-{id}: ". It holds the whole
// path, and a routes function can't see the prefix of the router it is
// given, such as the API's.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		r, ok := Of(pass.TypesInfo, n.(*ast.CallExpr))
		if !ok {
			return
		}
		args, parts := prefixes(pass.TypesInfo, r.Router)
		args, parts = append(args, r.At), append(parts, r.Path)
		problem := uri.Problem(parts...)
		if problem == "" {
			return
		}
		// The argument that holds the problem is the first by whose end the
		// path has it. A space comes before every other problem, so the path
		// may have another one before.
		at := 0
		for uri.Problem(parts[:at+1]...) != problem {
			at++
		}
		pass.ReportRangef(args[at], "%s", problem)
	})
}

// handled is the path in Handle's pattern, which may start with a method
// (routing/router.go:155).
func handled(pattern string) string {
	if _, path, ok := strings.Cut(pattern, " "); ok {
		return strings.TrimSpace(path)
	}

	return pattern
}

// prefixes reads the constant prefixes at the end of the chain of calls that
// makes a router, as in route.Prefix("/admin").Middleware(m), in their
// order. A prefix that isn't a constant ends the reading, as a router in a
// variable does. Every other method keeps the router's prefix.
func prefixes(info *types.Info, router ast.Expr) (args []ast.Expr, parts []string) {
	for {
		call, ok := ast.Unparen(router).(*ast.CallExpr)
		if !ok {
			break
		}
		name, on := RouterMethod(info, call)
		if name == "" {
			break
		}
		if name == "Prefix" {
			prefix, ok := Text(info, call.Args[0])
			if !ok {
				break
			}
			args, parts = append(args, call.Args[0]), append(parts, prefix)
		}
		router = on
	}
	slices.Reverse(args)
	slices.Reverse(parts)

	return args, parts
}

// RouterMethod is the name of the method of *routing.Router that call calls,
// and the router it calls it on, or "" for any other call. A method
// expression, as in (*routing.Router).Get(route, "/", home), has the router
// where the method has its path, so it has no constant there.
func RouterMethod(info *types.Info, call *ast.CallExpr) (name string, on ast.Expr) {
	return methodOf(info, call, router)
}

// RouteMethod is the same for the methods of *routing.Route.
func RouteMethod(info *types.Info, call *ast.CallExpr) (name string, on ast.Expr) {
	return methodOf(info, call, route)
}

// Registering is the call that registers the route e, and the name of the
// method of *routing.Router that it calls, when e is that call, or calls of
// *routing.Route's methods on it, as in route.Get("/", home).Name("home").
// The name is "" for any other route, such as one in a variable.
func Registering(info *types.Info, e ast.Expr) (name string, call *ast.CallExpr) {
	for {
		call, ok := ast.Unparen(e).(*ast.CallExpr)
		if !ok {
			return "", nil
		}
		if _, e = RouteMethod(info, call); e == nil {
			name, _ = RouterMethod(info, call)

			return name, call
		}
	}
}

func methodOf(info *types.Info, call *ast.CallExpr, receiver string) (name string, on ast.Expr) {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return "", nil
	}
	fn, ok := info.Uses[sel.Sel].(*types.Func)
	if !ok {
		return "", nil
	}
	name, ok = strings.CutPrefix(typename.Function(fn), receiver)
	if !ok {
		return "", nil
	}

	return name, sel.X
}

// Text is the constant string e.
func Text(info *types.Info, e ast.Expr) (string, bool) {
	value := info.Types[e].Value
	if value == nil {
		return "", false
	}

	return constant.StringVal(value), true
}

// SetsPrefix reports whether a package names the APIPrefix of a laravel.Routes outside its
// literals and its tests, as in options.Routes.APIPrefix = "/v1". The prefix that a literal
// has, or leaves out, may then be another one when the application boots.
func SetsPrefix(pass *analysis.Pass) bool {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	for n := range in.PreorderSeq((*ast.SelectorExpr)(nil)) {
		field, ok := pass.TypesInfo.Uses[n.(*ast.SelectorExpr).Sel].(*types.Var)
		if ok && field.IsField() && field.Name() == "APIPrefix" && field.Pkg().Path() == "go.laravel.com" && !strings.HasSuffix(pass.Fset.Position(n.Pos()).Filename, "_test.go") {
			return true
		}
	}

	return false
}
